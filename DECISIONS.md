# Playback and connection decisions

These decisions apply to `development/progressive-playback`. The [handoff](HANDOFF.md) lists code and tests. The host supplies a local file. Guests receive playback data as they watch and never need a separate copy, account or app.

## Use one Original video

Keep the existing H.264 copy path, independent AAC languages and WebVTT captions. Require consent for the existing compatibility conversion when video cannot be copied. Keep normal fully prepared VOD as the default. Store verified media only on explicit opt-in. A guest joining must never start another encoder. Retain the separate 720p experiment on [feature/preparation-and-resume](https://github.com/nousername451445/film2gether/tree/feature/preparation-and-resume). No 480p implementation is planned now.

An early start shortens waiting. It does not reduce the bytes transferred over a full screening. For example, a stream averaging 8 Mbps for video and 160 kbps for one soundtrack needs about 8.16 Mbps of host upload for one remote viewer and 32.64 Mbps for four before calls, retries and protocol overhead.

## Distinguish published media from a browser buffer

The server knows which seconds are readable across every required track. Each browser also needs its own local buffer and must acknowledge the current room version. In a two-hour film, the initial content threshold is now 120 seconds instead of 3,600. Older short clips still use half their duration. The threshold alone does not authorize playback.

For duration D, contiguous published end P, start x and conservative speed r, require a positive speed, P ≥ min(120, D/2), and P − x ≥ 12 + max(0, 1 − r) × (D − x). At 0.4× a two-hour film needs 4,332 seconds published from zero. The speed estimate needs at least two measurements and includes a discount. A drop to seven seconds of lead puts the room on hold. Resume uses the reserve and the readiness barrier. Finalized packages bypass the production check. This policy cannot guarantee sustained speed.

## Prioritized seek is the next playback experiment

At minute 30 a sequential HLS playlist can only reference the first 30 minutes. Asking a browser to buffer minute 75 cannot create it. A simple seek to that timestamp can also miss the preceding random-access frame. [FFmpeg's seek behavior](https://ffmpeg.org/ffmpeg.html#Main-options) differs for stream copy and decoding. An append-only [EVENT playlist](https://www.rfc-editor.org/rfc/rfc8216#section-6.2.1) cannot silently replace minute 30 with minute 75.

Proposed isolated experiment, disabled in this branch.

1. Retain verified ranges by track. Index safe preceding random-access points and record source timestamps, init identity and audio priming. Represent [0, 30) and [75, 85) minutes as two ranges. Never advertise the gap as buffered.
2. On the latest authorized seek, pause through the room, invalidate prior requests and stop the old worker cleanly. Use one worker to build a new window starting at the safe point. Preserve the previous window for cancellation and backward seeks. Avoid writing to any already-published URL.
3. Check 15–30 seconds of decoded coverage before resuming. Translate window time back to movie time, including preroll, captions spanning the seek and both audio languages. Use a new URL namespace and ignore late acknowledgments. Require every active viewer's ready message. If preparation fails, return paused to the prior confirmed position.
4. Continue ahead of the current position. Fill holes later only if quota and available throughput permit. Compare decoded timestamps and hashes against uninterrupted VOD before merging any windows. Test alternating jumps, cancellation, revoked invites, late join, sudden shutdown and a slow phone.

At a hypothetical 6× production rate ten media minutes require 100 seconds before fixed costs. A 15-second runway requires 2.5 seconds at that same rate. Seeking and buffering will add time. No jump-latency measurement exists yet.

## Direct MP4 and WebRTC evaluation

* **Direct MP4** could use [HTTP Range](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/Range_requests) for an indexed H.264/AAC file with one audio track. Native [audio track selection](https://developer.mozilla.org/en-US/docs/Web/API/HTMLMediaElement/audioTracks) is inconsistent across browsers. Sending the source also exposes its metadata, extra tracks and potentially the entire file. Current policy serves generated assets only. Do not add a source-file route. Benchmark locally first, including a metadata-stripped remux, slow random reads, multi-audio fallback and per-request revocation.
* **WebRTC** could carry the generated HLS bytes over a reliable data channel to a custom HLS.js loader. This preserves the picture and individual audio and caption requests, unlike sending one decoded player output. Keep signaling, session authority and HTTP fallback on the guest tunnel. Start with a separate media connection independent of camera permission and call participation. Bind requests to the authorized seat, generation and committed filename set. Stop delivery on revocation. Limit queued bytes and chunk sizes using [data channel flow control](https://developer.mozilla.org/en-US/docs/Web/API/WebRTC_API/Using_data_channels). Cancel duplicates on transport changes. Measure host CPU and upload with four guests, direct ICE versus TURN costs, stalled transfers and call quality. Native HLS remains on HTTPS. Neither transport eliminates host upload per guest.

## Public entry options

| Option | Fit and trade-offs |
| --- | --- |
| [Cloudflare Quick Tunnel](https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/) | Convenient temporary address. Registration cannot guarantee that a guest's resolver can reach it. Try same-process recovery before replacing an address. |
| [Named Cloudflare Tunnel](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/routing-to-tunnel/) | First stable-hostname trial if the host has a domain and account. Route a published hostname to the guest listener. Check applicable video delivery terms. |
| [ngrok](https://ngrok.com/docs/pricing-limits/free-plan-limits) | Existing provider. The free plan lists 1 GB of outbound data per month at review time. Unsuitable for a 3.7 GB delivery. Check quotas before use. |
| [Tailscale Funnel](https://tailscale.com/docs/features/tailscale-funnel) | Public HTTPS without guest installation. Host enrollment and non-configurable bandwidth limits apply. Test sustained throughput. |
| [FRP](https://github.com/fatedier/frp) or a VPS reverse proxy | Stable endpoint under host control. Requires a maintained public server, encrypted transport, TLS, WebSocket upgrades, Range support and a sufficient egress allowance. |

Externally managed options use `--tunnel none --public-url https://your-guest-host.example` with the external route already running. Forward **only** the guest listener. Keep the admin port on loopback. Prefer testing with synthetic media. Do not automatically send traffic to a different provider on failure. Recheck provider terms and limits before a field trial.
