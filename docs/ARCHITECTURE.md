# Architecture

```mermaid
flowchart LR
  H[Host browser] --> A[Loopback admin HTTP]
  G[Up to four guest browsers] --> T[HTTPS tunnel]
  T --> B[Loopback guest HTTP]
  A --> R[Authoritative room]
  B --> R
  A --> P[Probe and preparation]
  P --> D[Private VOD directory]
  A --> D
  B --> D
  H <-->|WebRTC call| G
```

Each pair of opted-in callers exchanges signaling via the server and uses its own WebRTC connection. Five callers establish ten connections in total.

## Media preparation

FFprobe emits a bounded JSON stream. FILM2GETHER selects the first real video stream, ignores attached cover art, records the available audio and subtitle streams, and discovers same-stem SRT, VTT and ASS sidecars. Unknown or image subtitle codecs remain visible as unsupported. ASS styling is discarded. A missing video bitrate uses the container average as an explicitly marked estimate.

The copy path accepts 8-bit 4:2:0 H.264 with Baseline (including Constrained Baseline), Main or High profile. A two-frame hardware trial distinguishes a compiled-in encoder from a usable device. Conversion preference is NVENC, Quick Sync, VideoToolbox, AMF, VAAPI, then veryfast libx264. Converted audio is 48 kHz, 160 kbps stereo AAC-LC. An existing stereo LC track with known bitrate at most 192 kbps keeps its original sample rate. Unknown bitrate triggers conversion.

In the standard VOD path, one FFmpeg packaging invocation maps video, all audio and supported subtitle outputs. It cuts a temporary multiplexed fMP4 HLS rendition at video keyframes, targeting six seconds. A copied GOP can exceed that duration. The MOV muxer writes self-relative, separate moof/mdat pairs. Go filters the initialization metadata to one track per rendition and streams each fragment pair to its track file. It copies the multiplexed playlist’s actual segment durations into every rendition. A short audio stream can produce a marked HLS gap. MPEG-4 sample durations and decode timestamps remain intact. AAC frames and reordered H.264 frames can begin at different sample times within the same logical segment. [FFmpeg HLS muxer](https://ffmpeg.org/ffmpeg-formats.html#hls-2)

The master references one video-only playlist, alternate audio playlists and one single-file WebVTT playlist per supported subtitle. During splitting there can briefly be a second copy of the current segment. Disk preflight budgets source size or the conversion ceiling, audio renditions and 10% headroom. Very long GOPs, other processes writing to disk and unusual encoder output can exhaust an initial estimate. Errors keep partial output private.

The browser uses a source build of HLS.js with the lightweight optional-feature configuration and alternate audio enabled. Stock light excludes the controller needed for alternate audio. HTML text tracks handle extracted WebVTT. Safari uses native HLS and native track lists. All application assets are embedded and served from the room origin. [HLS.js build variants](https://github.com/video-dev/hls.js/#build-tasks)

## Listener and session boundaries

The two loopback sockets use different handler trees. The host URL uses an exact Host check. Each mutation and WebSocket upgrade requires a matching Origin. The active public origin is configured or obtained from the managed tunnel. Forwarded headers never identify administrators. The guest can fetch the embedded SPA, public lobby status and the join endpoint. Media, detailed session data, WebRTC settings and the socket require a session cookie. Only the local owner can browse files, manage sharing or assign co-hosts. Session cookies map to separate public seat IDs. The room checks owner and co-host permissions on each management request.

A cryptographically random 128-bit fragment token becomes a separate random HttpOnly cookie at join. Each guest seat is reserved through reconnects. Removing a seat rotates the invite and revokes that seat. A full invite reset also clears chat and all guest sessions. A room-wide failed-join limit also works behind a tunnel where all requests can appear to originate at loopback. The package allowlist excludes sources, marker files, staging files, paths and directory listings. Content delivery uses a confined filesystem root and Range-capable ServeContent. [Go filesystem roots](https://pkg.go.dev/os#OpenRoot)

## Resource ownership

A single room mutex serializes commands, presence, playback versions and event enqueueing. Each socket has one writer and a bounded outbound queue. Slow consumers reconnect. A preparation operation owns its context and directory. Switching movies cancels and waits for the previous worker before removing its output. The UI can initiate a new tunnel for the next movie. Tunnel processes restart with backoff and report replacement public URLs.

Unix processes run in their own process group. Windows helpers start suspended, enter a kill-on-close Job Object, then resume. Media tools run at reduced priority. Normal signal shutdown cancels work, drains HTTP for up to five seconds and removes the temporary cache. Retained media survives normal shutdown. Startup sweeps only matching cache directories with an exact ownership marker and an inactive PID. Unix SIGKILL or power failure prevents normal cleanup. [Windows Job Objects](https://learn.microsoft.com/en-us/windows/win32/procthread/job-objects)

## Performance

The host serves packaged files directly during playback. In full VOD mode FFmpeg exits before viewers can stream. During an early start, FFmpeg continues generating media in the background. The server targets under 2% of one CPU core at idle and under 150 MB resident memory during playback. Measure the FILM2GETHER process separately from the browser, tunnel and FFmpeg. On Windows sample Get-Process CPU seconds twice, divide the difference by elapsed wall seconds and multiply by 100. WorkingSet64 gives resident bytes. On Linux use pidstat and RSS from ps. Measure with two joined foreground browsers and record the media size, bitrate, interval and transport alongside the result.

## Optional preparation paths

The default is temporary full VOD. With retention enabled the host acquires an OS file lock on a per-user store, validates content plus track/profile identity and every output digest, and holds that lease through the last HTTP reader. A JSON completion manifest is replaced only after verification. Selection changes cancel the process tree and drain readers before cleanup. Owner markers and generated keys limit deletion. Session state stays in memory. Bookmarks are separate per-identity files written on room changes and at ten-second intervals, including final shutdown. The store deliberately allows only one retained screening per OS user.

Experimental progressive Original extracts supported text captions before starting its continuous HLS producer. FFmpeg writes a private full-history staging list using temp_file. The publisher polls committed updates, splits each closed fragment once and publishes one immutable in-memory set of media playlists and names. The HTTP handler gates all early reads against that set. The trial has a fixed 16 s playlist target duration and 50 Mbps peak check. Track gaps, out-of-bounds fragments or invalid final duration stop the trial. The user can retry full VOD. The input-side staging backlog can reach the full film, so the free-space check conservatively reserves two packages plus headroom. Windows readers allow share-delete for atomic playlist replacement.

A retained trial keeps an atomic journal of common segment boundaries and hard links to finished fragments. The SHA-256 of each complete multiplexed source fragment covers its decode timing and payload. On restart a fresh job runs from the beginning, compares the init, sequence, end time, source bytes and individual output digests, and links only matching track sets into a fresh working directory. No truncated MP4 is appended. No encoder checkpoint or time savings are promised. A filesystem without hard links falls back to regeneration. Captions are always rebuilt for incomplete packages.

The Original-only trial requires at least min(120 seconds, half the duration) published, a positive conservative speed estimate and enough remaining lead. A slow producer must cover its expected deficit plus twelve seconds. Full VOD bypasses the gate. The six-second segment target can stretch to the next keyframe.

When a viewer jumps beyond the prepared range, the optional seek worker starts at a verified source keyframe. It shifts caption cues and publishes a separate playlist under a fresh window ID. The room tracks absolute movie time while the browser uses time relative to that keyframe. The primary job continues filling the intervening material. A new jump supersedes the previous request. The server retires temporary files after readers finish. See [the playback protocol](PROTOCOL.md#incremental-delivery-opt-in).
