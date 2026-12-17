# Preparation work log

The measurements through 11d5d80 describe the preserved branch feature/preparation-and-resume. For active scope and current checks see [project status](../PROJECT_STATUS.md). Data Saver tests in this historical record run only on the preserved branch.

Baseline was clean main 0707b9652d3bf6aea7d9501e073c8707a0747a19, version 2.2.0. No release requested.

## 1. Baseline measured

Windows 11 Pro, Athlon Silver 3050U, Radeon graphics, NVMe SSD. Go 1.27.5 windows/386 targeting amd64, Node v27.0.0-alpha.0.3.0, FFmpeg/FFprobe 9.0.2 Essentials. CI uses Node 24. Production build 34,632 gzip bytes excluding HLS.js. Lint, six Vitest tests, vet, Go tests including integration and three local TLS Edge tests passed. Two seats sampled every 500 ms (12 samples), max 12 ms, zero samples above 300 ms. Server sample 57 MiB working set and 0.00% of a core rounded over 8.7 s. Five browser contexts and duplicate-tab recovery passed. These use synthetic calls and media on one machine.

Follow CONTRIBUTING.md. Set FILM2GETHER_MEASURE=1 then run go test -count=1 -v -run TestMeasureVOD ./internal/pipeline. Generates a 48 s 10,666,603 byte 320×180 H.264 25 fps MKV, 175-frame GOP, two PCM languages, one SRT. Video copied, audio encoded to AAC, 3,363,439 output bytes each run. First decode includes starting a separate FFmpeg decoder for one frame, not browser startup.

| Run | Probe s | FFmpeg s | Publish s | Decode s | Peak sampled bytes | Speed | Output MB/s |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| First | 2.138 | 13.015 | 0.208 | 0.181 | 3850379 | 3.63× | 0.25 |
| Repeat | 0.134 | 2.775 | 0.223 | 0.169 | 3566803 | 16.01× | 1.12 |

Both generated fresh packages. OS caches were not flushed. Directory samples every 50 ms can miss peaks. A PowerShell Get-Process sample loop at approximately 150 ms over the compiled test observed up to 48.2 MiB and 0.34 CPU seconds for the harness, 36.1 MiB and 4.10 CPU seconds maximum per FFmpeg process including fixture creation. No per-stage CPU attribution. FFmpeg was the longest measured stage. No inference about full-length wall time, Internet use or acceleration. Repeat on AC power using authorized media and the field matrix in FIELD-TEST.md. Record probe metadata without filenames, transfer bytes per viewer, drift distribution, stalls, call state, disk and CPU with one and four guests.

## Implementation checklist

- [x] Complete retention and bookmarks. TestRetainedScreening on 21 s synthetic media took 3.91 s cold, 76 ms to reopen after probing, and 2.47 s for temporary generation. The test reopens after an unacknowledged seek, rejects stale credentials, clears the bookmark, deletes the copy and checks opt-out cleanup. TestStore checks writer exclusion, crash debris, changed inputs, corruption and eviction. One retained screening per OS user at a time. All inputs are read for validation. A different browser origin cannot transfer preferences.
- [x] Incremental Original prototype. TestEvent decoded a committed first frame before FFmpeg ended, checked append-only snapshots and decoded final video and both audio renditions. The intentionally paced 48 s test completed the pipeline in 20.32 s here. Run go test -v ./internal/pipeline -run TestEvent. Not evidence for a production start time. TestEventEdges passed on four further fixtures. A silent variable-frame-rate clip exposed a short final EXTINF. Both EVENT and VOD now check the tail against packet timestamps when duration disagrees. A four-second clip used VOD. Eighteen-second keyframe spacing and audio ending at 7 of 36 seconds each stopped the trial. Separate full VOD retries succeeded. Those retries do not repair a missing soundtrack.
- [x] Opt-in room trial. Build web first, set FILM2GETHER_BROWSER_TRIAL=1 and optionally FILM2GETHER_BROWSER, then go test -count=1 -v -run TestProgressiveBrowsers ./internal/server. Two local Edge contexts with an 84 s synthetic movie paced at 1.4× started at 42 s committed, paused, sought, rejoined, preserved the MSE URL through completion and reached the last second. Positions after rejoin differed by 20 ms in one sample. Checks include 206 Range, unauthorized, uncommitted, wrong generation and revoked requests. An earlier run attempted a near-end seek before completion. The harness now waits for the UI and verifies API completion. Slow lead recovery is covered separately in TestLeadPolicy. Native playback remains unverified.
- [x] Separate experimental Data Saver. Set FILM2GETHER_TEST_SAVER=1 and run go test -v -run TestSaver ./internal/pipeline. A 15 s 1080p synthetic clip used AMD AMF. Video bytes went from 9,348,160 to 3,076,520. Pair preparation took 12.13 s excluding fixture creation. With FILM2GETHER_BROWSER_TRIAL=1 run go test -v -run TestSaverBrowsers ./internal/server. A separate 24 s clip used 15,019,851 vs 4,925,484 video bytes. Two local Edge viewers used different quality, language and subtitle settings and switched quality by reload. Differences about 0.9 s after the 12 s and 4 s seeks were 10 and 31 ms. The guest requested 21,407,377 bytes including reloading Original. Synthetic content does not establish subjective quality or movie-length performance.
- [x] Verified split-fragment reuse for retained progressive Original on a local filesystem with hard links. Set FILM2GETHER_TEST_RECOVERY=1 and run go test -v -count=1 -run TestInterruptedReplay ./internal/pipeline. Cancelled at the 7 s and 21 s boundaries of the 48 s fixture. Three segment sets were reused. All 21 fragment files matched VOD byte for byte. FFmpeg framehash with -copyts matched decoded video and both audio tracks, and WebVTT was identical. Without -copyts FFmpeg normalized the two playlist types to different starting timestamps (two frames).
- [ ] Encoder input seeking with preroll is not implemented. Replay always regenerates from zero. Check abrupt OS termination and filesystem faults, native device playback, long-run performance and sustained Internet calls before wider rollout.

## Follow-up checks on Windows

The return-to-film browser test caught a collapsed host panel on reselection. After the fix, the host reopened the validated copy, resumed paused at 13 seconds and played past 14 seconds. A pending bookmark choice blocks transport commands. Only the host can start a restored screening. Ordinary shared controls resume after that first play. Pending, unacknowledged seeks do not replace confirmed playback progress.

On the repeat progressive run the browsers started at 42 of 84 seconds and differed by about 10 ms at one post-rejoin reading. One mixed-quality run timed out at startup. The separate repeat passed with differences of 22 ms and less than 1 ms at the two sampled seeks. The timeout cause remains unconfirmed. These spot checks do not measure long-run sync or isolate network jitter. The regular Edge suite uses a separate steady-state sample window. All three scenarios passed on the follow-up run, including a five-person room and socket recovery. At nominal 500 ms intervals, p95 and maximum were both 36 ms over 12 samples. None reached 300 ms. The server averaged 0.21% of one CPU core with a 58 MiB working set over 7.3 seconds. The sampling window cannot exclude shorter excursions. Formatting, type checks, six frontend tests, Go vet, Go tests and the embedded build passed. The production web assets totaled 36,669 bytes gzipped excluding HLS.js.

### Repeat the local trials

Use the repository root, FFmpeg and FFprobe on PATH, Python 3 and the pinned web dependencies. The example uses Windows PowerShell and installed Edge. Adjust the browser executable on other machines. Run one suite at a time on slower hosts. The tests generate their own media and the server trials use two loopback listeners.

```powershell
$env:GOARCH = 'amd64'
$env:FILM2GETHER_BROWSER = 'C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe'
npm.cmd --prefix web ci
npm.cmd --prefix web run build
$env:FILM2GETHER_TEST_EDGES = '1'
$env:FILM2GETHER_TEST_RECOVERY = '1'
go test -count=1 -v -timeout 10m -run 'TestEvent|TestInterruptedReplay' ./internal/pipeline
$env:FILM2GETHER_BROWSER_TRIAL = '1'
go test -count=1 -v -timeout 9m -run 'TestReturnBrowser|TestProgressiveBrowsers|TestEarlyStartBrowsers' ./internal/server
```

### Next validation

- [ ] Shelved on the preserved branch. Repeat the mixed-quality startup on a cold boot with and without hardware acceleration. Preserve the stage, elapsed time, warning and player state on failure. Keep a record of failed attempts.
- [ ] Follow [the field test](FIELD-TEST.md) on the owner's laptop with the same authorized full-length film on AC power. Compare temporary VOD, retained cold and warm, and Start early as separate runs. Record time to first decoded frame and to completion, byte totals by viewer, peak disk, CPU and memory. Report the steady-state sample interval, p95, maximum, time over 300 ms and any recovery separately. The 10–15 minute wait is a target without full-film evidence.
- [ ] Repeat with one and four remote guests, calls, mobile data, an unstable hotspot, Safari and iPhone, Firefox and Chrome. Include sleep and wake, low disk, next-day restoration, movie and tunnel changes. Keep early playback opt-in.
- [ ] Before changing recovery, interrupt generation and publication around multiple keyframes and validate decoded coverage against an uninterrupted run. Keep the rebuild path until frame timestamps, audio priming and cues can all be matched across a true restart boundary.

## Local build record

- [x] At commit 11d5d80 the dependency audit reported zero vulnerabilities. GoReleaser built a local snapshot in 93 seconds with publishing and announcements disabled. All six SHA-256 checksums matched. Each archive contained the expected executable, license and preparation guide. Go build metadata matched that commit and the intended OS and architecture for Windows, macOS and Linux on amd64 and arm64. Each archived executable matched its build output byte for byte.
- [ ] Run the race detector on a cgo-enabled runner with a C compiler. This local Windows installation has cgo disabled and no C compiler. Hosted CI results after the original local work are linked from PROJECT_STATUS.md. Run the NSIS installer, upgrade and removal checks on a packaging runner. NSIS was unavailable here. Cross-compilation leaves physical Arm, macOS and Linux execution unverified.
- [ ] Keep the release version unchanged until field testing and owner review. No remote workflow, version tag or public release was triggered by these local checks.
