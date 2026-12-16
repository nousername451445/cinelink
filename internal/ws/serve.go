package ws

import (
	"context"
	"encoding/json"
	"film2gether/internal/room"
	"github.com/coder/websocket"
	"net/http"
	"time"
)

// Register repeats the cookie check under the same lock used for revocation.
func Serve(parent context.Context, w http.ResponseWriter, r *http.Request, rm *room.Room, register func(*room.Peer) bool) {
	c, e := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true /* caller validates exact external origin before upgrade */})
	if e != nil {
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(64 << 10)
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	p := &room.Peer{Out: make(chan room.Event, 128), Stop: cancel}
	if !register(p) {
		// An older tab must not retry indefinitely or evict the current one.
		_ = c.Close(4001, "join no longer active")
		return
	}
	defer rm.Disconnect(p)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer cancel()
		for {
			select {
			case <-ctx.Done():
				return
			case msg := <-p.Out:
				b, err := json.Marshal(msg)
				if err != nil {
					return
				}
				write, stop := context.WithTimeout(ctx, 5*time.Second)
				err = c.Write(write, websocket.MessageText, b)
				stop()
				if err != nil {
					return
				}
			}
		}
	}()
	defer func() { cancel(); <-done }()
	window := time.Now()
	count := 0
	for {
		kind, b, err := c.Read(ctx)
		if err != nil {
			return
		}
		now := time.Now()
		if now.Sub(window) >= time.Second {
			window = now
			count = 0
		}
		count++
		if count > 120 || kind != websocket.MessageText {
			return
		}
		var m room.Message
		if json.Unmarshal(b, &m) != nil || m.V != room.Protocol {
			return
		}
		rm.Handle(p, m, now.UnixMilli())
	}
}
