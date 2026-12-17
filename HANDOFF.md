# FILM2GETHER review handoff

**Owner** Ashirwad Upadhyay · **Release** 2.2.0 · **Scope** independent review on a development branch. No merge, tag or public release is requested.

## Start here

1. Fetch and inspect `origin/development/progressive-playback`. The base is `0707b9652d3bf6aea7d9501e073c8707a0747a19` on main. Review the [full comparison](https://github.com/nousername451445/film2gether/compare/main...development/progressive-playback) or [changes since the preserved experiment](https://github.com/nousername451445/film2gether/compare/feature/preparation-and-resume...development/progressive-playback). Use a separate branch for edits.
2. Read [status, measurements and open tests](PROJECT_STATUS.md) and [decisions and alternatives](DECISIONS.md). The experimental 720p code remains on `feature/preparation-and-resume` at `1a6d994`. The current branch removes that path from the host, guest and API. Avoid merging it back. Never exchange credentials, personal movies, browser sessions or invitation links.
3. Test with generated fixtures. Run the app **without** a positional movie argument, select a movie through the host panel, choose **Start early** and optionally **Keep or reuse a prepared copy**. The CLI auto-start remains temporary full VOD. Use `--tunnel none` for local-only work. Leave early playback off for the fallback.

## Implementation and architectural decisions

The reviewed source is [920d5ff](https://github.com/nousername451445/film2gether/commit/920d5ff4522b1122e412b15aa231fa749ca5b0a4). The host selects the only source file. Up to four guests use the browser. The server owns the shared clock, commands and readiness barrier. Audio and caption choices stay local. Chat, calls, moderation and reconnects continue to use the existing room.

* **Original playback.** A single preparation job copies compatible H.264 video and produces independent audio and caption tracks. Incompatible video still needs explicit conversion consent. Full VOD remains the default and rollback path. Avoiding extra resolution encodes leaves more CPU and disk bandwidth for playback and calls.
* **Progressive playback.** The opt-in path publishes contiguous HLS EVENT snapshots only after every required track is readable. FFmpeg progress alone cannot establish this. The room can open after the lesser of 120 media seconds and half the film, subject to a positive conservative rate and sufficient lead from the intended position. Lead must cover 12 seconds plus any predicted shortfall at that rate. With seven seconds left, the room waits and resumes through a new readiness barrier. Each browser still needs its own buffer.
* **Storage and resume.** Temporary storage is the default. Opt-in reuse verifies the input, sidecars, preparation profile and output hashes. Saving the last confirmed room time separately protects it from rejected or unfinished seeks. The host chooses whether to resume paused or start over. Room secrets, chat and calls stay out of the saved package.
* **Connectivity.** Only the guest listener is tunneled. The supervisor tracks registered Cloudflare connections so one reported disconnect does not withdraw a surviving route. After complete loss it gives the process time to recover before replacement. Manual Stop sharing revokes guest access. Direct MP4 and WebRTC movie delivery remain research options because source exposure, track selection, authorization and HTTP fallback need independent validation.

## Test results for the reviewer

| Check | Evidence and scope |
| --- | --- |
| [GitHub Actions on 920d5ff](https://github.com/nousername451445/film2gether/actions/runs/50058004338) | Both jobs passed, including Linux race detection, browser tests, dependency audit, Windows packaging and installer checks, and cross-platform snapshots. GitHub warned that several actions targeting Node 20 ran on Node 24. |
| Local Windows checks | Go vet, uncached Go suite, frontend build, type and formatting checks and six Vitest tests passed. Assets excluding HLS.js totaled 36,071 bytes gzipped. Tunnel recovery coverage used simulated log lines. |
| Early playback with two Edge contexts | A 420-second 320×180 H.264 fixture with two audio tracks and captions was paced at 5.5×. Both players had passed one second after 47.634 seconds from Prepare, with 126 seconds published. This excludes the initial probe and includes the automated Play click. Pause, seek, rejoin, completion without remount, final-second playback and access checks passed. |
| Saved screening | The Edge test reopened a verified copy paused at 13 seconds and played past 14. An earlier 21-second fixture reopened in 76 ms after probing. Large-file validation time remains unmeasured. |

## Known issues and limits

* A seek beyond the published range is declined. Retrying full VOD may be necessary for long keyframe gaps or missing audio coverage. Native HLS viewers joining during an active trial must wait until completion.
* Interrupted preparation still restarts FFmpeg from zero. Verified matching hard links can avoid splitting some fragments again. No encoder checkpoint is restored.
* A Quick Tunnel may register successfully while a guest's carrier cannot resolve its name. A changed hostname requires a new link and cannot inherit the previous browser cookie. The reported black camera on mobile data has no confirmed cause.
* One mixed-quality startup timed out before a successful repeat on the shelved 720p branch. That path is absent here. A full-length 3.7 GB screening, physical Arm execution, Safari, mobile network changes and power-loss recovery remain unverified on this revision.

## Code map and review risks

| Files | What to inspect |
| --- | --- |
| `internal/probe/probe.go`, `internal/pipeline/prepare.go` | Probe, video copy rules, existing conversion consent, audio and captions. Progressive playback requires compatible H.264 and at least 30 seconds. The separate caption pass can delay startup. |
| `internal/pipeline/event.go`, `fragments.go`, `tail.go`, `playlist_windows.go` | Poll committed staging playlists, split closed fragments, publish immutable track snapshots, validate the VFR tail and flush ENDLIST. Watch staging backlog and large playlist copies. Unsafe gaps or keyframes over the trial bound can require a manual full VOD retry. |
| `internal/room/availability.go`, `room.go`, `internal/server/storage.go` | Speed and lead admission, old-version rejection, rebuffer hysteresis, confirmed bookmarks and first Play by the owner. Try a stale seek, abrupt slowdown and a late viewer. |
| `internal/retained/store.go`, `replay.go`, `lock_*.go` | One retained screening per OS user, 20 GiB limit, owned directories, atomic JSON, hashes, leases, eviction, completed-copy reuse and hard-linked replay. Interrupted preparation restarts FFmpeg at zero. Matching fragments may skip splitting. No frame-accurate encoder continuation. |
| `internal/server/app.go`, `http.go`, `traffic.go` | Movie switch, generation and reader lifetime, separate listeners, authenticated Range serving and guest byte counts. Keep raw source, manifests, staging and session credentials private. |
| `web/src/main.ts`, `player/player.ts`, `sync/client.ts`, `ui/dom.ts` | Host decisions, progress, late join, local track settings, stale playlist edge and no remount on completion. Native HLS seats present before preparation select VOD. Native joins during a trial must wait. |
| `internal/tunnel/tunnel.go`, `tunnel_test.go` | Registration, retry, per-connection log state and crash supervision. An unindexed failure is handled conservatively. Quick Tunnel addresses can change, so the host may have to resend an invite. A new hostname cannot read an old host's cookie. |
| `docs/PROTOCOL.md`, `docs/protocol-v1.schema.json`, `docs/SETUP.md` | Keep protocol fields, types, UI and user-facing behavior consistent. WebRTC currently carries calls only. |

## Reproduce

Install tools per [CONTRIBUTING.md](CONTRIBUTING.md). Use FFmpeg and FFprobe on PATH, Python 3, Go, Node and the pinned lockfile. Run from the repository root. For PowerShell on Windows use `npm.cmd` and set the installed browser executable as in [the trial instructions](docs/PREPARATION.md).

```sh
npm --prefix web ci
npm --prefix web run build
npm --prefix web run lint
npm --prefix web test
go vet ./...
go test -count=1 ./...
go test -race ./... # cgo-enabled runner
go build -trimpath -o bin/film2gether ./cmd/film2gether
(cd web && npx playwright install chromium)
FILM2GETHER_TEST_TLS=1 npm --prefix web run e2e
FILM2GETHER_BROWSER_TRIAL=1 go test -count=1 -v -timeout 9m -run 'TestReturnBrowser|TestProgressiveBrowsers|TestEarlyStartBrowsers' ./internal/server
FILM2GETHER_TEST_EDGES=1 FILM2GETHER_TEST_RECOVERY=1 go test -count=1 -v -timeout 10m -run 'TestEvent|TestInterruptedReplay' ./internal/pipeline
```

## Next work in order

- [ ] Measure a full-length screening and cache hit on the intended laptop. Capture disk reads, writes and peak space, per-stage CPU, p95 and maximum pairwise drift at 500 ms intervals, time over 300 ms, and recovery after stalls. Keep private logs local.
- [ ] Reproduce a carrier DNS failure separately from WebSocket loss and a tunnel process exit. Compare temporary and stable guest hostnames on Wi-Fi and mobile data. Verify Stop sharing invalidates access and never route the admin port.
- [ ] Prototype a priority seek from a 30-minute prefix to minute 75. Today the server declines that request and playback stays put. Validate a sparse window, cancellation and timestamp continuity with both soundtracks before opening it to the room. See [the proposed sequence](DECISIONS.md#prioritized-seek-is-the-next-playback-experiment).
- [ ] Benchmark input hashing and subtitle extraction before reducing I/O. Investigate direct MP4 and WebRTC delivery in isolation. Preserve the generated-only HTTP boundary, independent tracks and normal VOD fallback. Neither alternative ships here.

Update this checklist and PROJECT_STATUS.md after each verified change. Keep proposals separate from observed results.
