// FFmpeg owns all timing decisions. Its MOV muxer writes a self-relative
// moof/mdat pair per track at each HLS cut. Copy each pair without touching
// encoded packets, offsets or decode timestamps.
package pipeline

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

var be = binary.BigEndian

type box struct {
	kind string
	raw  []byte
}

func boxes(data []byte) ([]box, error) {
	var out []box
	for len(data) > 0 {
		if len(data) < 8 {
			return nil, io.ErrUnexpectedEOF
		}
		n := int64(be.Uint32(data))
		if n < 8 || n > int64(len(data)) {
			return nil, errors.New("invalid MP4 metadata box")
		}
		out = append(out, box{string(data[4:8]), data[:n]})
		data = data[n:]
	}
	return out, nil
}
func child(parent box, name string) (box, error) {
	list, e := boxes(parent.raw[8:])
	if e != nil {
		return box{}, e
	}
	for _, b := range list {
		if b.kind == name {
			return b, nil
		}
	}
	return box{}, fmt.Errorf("missing %s in %s", name, parent.kind)
}
func atom(kind string, payload []byte) []byte {
	h := make([]byte, 8, 8+len(payload))
	be.PutUint32(h, uint32(len(payload)+8))
	copy(h[4:], kind)
	return append(h, payload...)
}
func trackID(trak box) (uint32, error) {
	tk, e := child(trak, "tkhd")
	if e != nil {
		return 0, e
	}
	offset := 20
	if len(tk.raw) > 8 && tk.raw[8] == 1 {
		offset = 28
	}
	if len(tk.raw) < offset+4 {
		return 0, io.ErrUnexpectedEOF
	}
	return be.Uint32(tk.raw[offset:]), nil
}
func initSegments(dir string, count int) (map[uint32]string, string, error) {
	data, e := os.ReadFile(filepath.Join(dir, "init.mp4"))
	if e != nil {
		return nil, "", e
	}
	top, e := boxes(data)
	if e != nil {
		return nil, "", e
	}
	var ftyp, moov box
	for _, b := range top {
		switch b.kind {
		case "ftyp":
			ftyp = b
		case "moov":
			moov = b
		}
	}
	if moov.raw == nil || ftyp.raw == nil {
		return nil, "", errors.New("invalid movie header")
	}
	fields, e := boxes(moov.raw[8:])
	if e != nil {
		return nil, "", e
	}
	ids := map[uint32]string{}
	codec := ""
	for _, track := range fields {
		if track.kind != "trak" {
			continue
		}
		id, e := trackID(track)
		if e != nil {
			return nil, "", e
		}
		name := fmt.Sprintf("audio%d", len(ids)-1)
		if len(ids) == 0 {
			name = "video"
			p := bytes.Index(track.raw, []byte("avcC"))
			if p < 0 || p+8 > len(track.raw) {
				return nil, "", errors.New("missing AVC configuration")
			}
			codec = fmt.Sprintf("avc1.%02x%02x%02x", track.raw[p+5], track.raw[p+6], track.raw[p+7])
		}
		ids[id] = name
		var body bytes.Buffer
		for _, b := range fields {
			switch b.kind {
			case "trak":
				if bytes.Equal(b.raw, track.raw) {
					body.Write(b.raw)
				}
			case "mvex":
				list, e := boxes(b.raw[8:])
				if e != nil {
					return nil, "", e
				}
				var ext bytes.Buffer
				for _, entry := range list {
					if entry.kind != "trex" || (len(entry.raw) >= 16 && be.Uint32(entry.raw[12:]) == id) {
						ext.Write(entry.raw)
					}
				}
				body.Write(atom("mvex", ext.Bytes()))
			default:
				body.Write(b.raw)
			}
		}
		init := append(bytes.Clone(ftyp.raw), atom("moov", body.Bytes())...)
		if e = os.WriteFile(filepath.Join(dir, name+".mp4"), init, 0600); e != nil {
			return nil, "", e
		}
	}
	if len(ids) != count {
		return nil, "", errors.New("unexpected number of media tracks")
	}
	return ids, codec, nil
}
func splitSegment(dir, file string, seq int, ids map[uint32]string) (map[string]int64, error) {
	src, e := os.Open(filepath.Join(dir, file))
	if e != nil {
		return nil, e
	}
	defer src.Close()
	st, e := src.Stat()
	if e != nil {
		return nil, e
	}
	sizes := map[string]int64{}
	var out *os.File
	var current string
	defer func() {
		if out != nil {
			out.Close()
		}
	}()
	for pos := int64(0); pos < st.Size(); {
		var h [8]byte
		if _, e = io.ReadFull(src, h[:]); e != nil {
			return nil, e
		}
		n := int64(be.Uint32(h[:]))
		if n < 8 || n > st.Size()-pos {
			return nil, errors.New("invalid media fragment size")
		}
		pos += n
		switch string(h[4:]) {
		case "moof":
			if out != nil || n > 16<<20 {
				return nil, errors.New("unexpected movie fragment")
			}
			raw := make([]byte, n)
			copy(raw, h[:])
			if _, e = io.ReadFull(src, raw[8:]); e != nil {
				return nil, e
			}
			traf, e := child(box{"moof", raw}, "traf")
			if e != nil {
				return nil, e
			}
			tfhd, e := child(traf, "tfhd")
			if e != nil || len(tfhd.raw) < 16 {
				return nil, errors.New("invalid fragment header")
			}
			name, ok := ids[be.Uint32(tfhd.raw[12:])]
			if !ok {
				return nil, errors.New("unknown track")
			}
			out, e = os.OpenFile(filepath.Join(dir, fmt.Sprintf("%s-%d.m4s", name, seq)), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
			if e != nil {
				return nil, e
			}
			if _, e = out.Write(raw); e != nil {
				return nil, e
			}
			current = name
			sizes[current] += n
		case "mdat":
			if out == nil {
				return nil, errors.New("unpaired media data")
			}
			if _, e = out.Write(h[:]); e != nil {
				return nil, e
			}
			if _, e = io.CopyN(out, src, n-8); e != nil {
				return nil, e
			}
			sizes[current] += n
			if e = out.Close(); e != nil {
				return nil, e
			}
			out = nil
		default:
			if _, e = src.Seek(n-8, io.SeekCurrent); e != nil {
				return nil, e
			}
		}
	}
	if out != nil {
		return nil, errors.New("missing media data")
	}
	return sizes, nil
}
