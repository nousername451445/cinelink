# Preparation work log

Branch feature/preparation-and-resume, clean main 0707b9652d3bf6aea7d9501e073c8707a0747a19, version 2.2.0. No release requested.

## 1. Baseline measured

Windows 11 Pro, Athlon Silver 3050U, Radeon graphics, NVMe SSD. Go 1.27.5 windows/386 targeting amd64, Node v27.0.0-alpha.0.3.0, FFmpeg/FFprobe 9.0.2 Essentials. CI uses Node 24. Production build 34,632 gzip bytes excluding HLS.js. Lint, six Vitest tests, vet, Go tests including integration and three local TLS Edge tests passed. Two seats sampled every 500 ms (12 samples), max 12 ms, zero samples above 300 ms. Server sample 57 MiB working set and 0.00% of a core rounded over 8.7 s. Five browser contexts and duplicate-tab recovery passed. These use synthetic calls and media on one machine.

Follow CONTRIBUTING.md. Set FILM2GETHER_MEASURE=1 then run go test -count=1 -v -run TestMeasureVOD ./internal/pipeline. Generates a 48 s 10,666,603 byte 320×180 H.264 25 fps MKV, 175-frame GOP, two PCM languages, one SRT. Video copied, audio encoded to AAC, 3,363,439 output bytes each run. First decode includes starting a separate FFmpeg decoder for one frame, not browser startup.

| Run | Probe s | FFmpeg s | Publish s | Decode s | Peak sampled bytes | Speed | Output MB/s |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| First | 2.138 | 13.015 | 0.208 | 0.181 | 3850379 | 3.63× | 0.25 |
| Repeat | 0.134 | 2.775 | 0.223 | 0.169 | 3566803 | 16.01× | 1.12 |

Both generated fresh packages. OS caches were not flushed. Directory samples every 50 ms can miss peaks. A PowerShell Get-Process sample loop at approximately 150 ms over the compiled test observed up to 48.2 MiB and 0.34 CPU seconds for the harness, 36.1 MiB and 4.10 CPU seconds maximum per FFmpeg process including fixture creation. No per-stage CPU attribution. FFmpeg was the longest measured stage. No inference about full-length wall time, Internet use or acceleration. Repeat on AC power using authorized media and the field matrix in FIELD-TEST.md. Record probe metadata without filenames, transfer bytes per viewer, drift distribution, stalls, call state, disk and CPU with one and four guests.

## Remaining checks

- [x] Complete retention and bookmarks. TestRetainedScreening on 21 s synthetic media took 3.91 s cold, 76 ms to reopen after probing, and 2.47 s for temporary generation. The test reopens after an unacknowledged seek, rejects stale credentials, clears the bookmark, deletes the copy and checks opt-out cleanup. TestStore checks writer exclusion, crash debris, changed inputs, corruption and eviction. One retained screening per OS user at a time. All inputs are read for validation. A different browser origin cannot transfer preferences.
- [x] Incremental Original prototype. TestEvent decoded a committed first frame before FFmpeg ended, checked append-only snapshots and decoded final video and both audio renditions. The intentionally paced 48 s test completed the pipeline in 20.32 s here. Run go test -v ./internal/pipeline -run TestEvent. Not evidence for a production start time. Remaining coverage includes VFR, gaps and uncommon GOPs.
- [x] Opt-in room trial. Build web first, set FILM2GETHER_BROWSER_TRIAL=1 and optionally FILM2GETHER_BROWSER, then go test -count=1 -v -run TestProgressiveBrowsers ./internal/server. Two local Edge contexts with an 84 s synthetic movie paced at 1.4× started at 42 s committed, paused, sought, rejoined, preserved the MSE URL through completion and reached the last second. Positions after rejoin differed by 20 ms in one sample. Checks include 206 Range, unauthorized, uncommitted, wrong generation and revoked requests. An earlier run attempted a near-end seek before completion. The harness now waits for the UI and verifies API completion. Slow lead recovery is covered separately in TestLeadPolicy. Native playback remains unverified.
- [x] Separate experimental Data Saver. Set FILM2GETHER_TEST_SAVER=1 and run go test -v -run TestSaver ./internal/pipeline. A 15 s 1080p synthetic clip used AMD AMF. Video bytes went from 9,348,160 to 3,076,520. Pair preparation took 12.13 s excluding fixture creation. With FILM2GETHER_BROWSER_TRIAL=1 run go test -v -run TestSaverBrowsers ./internal/server. A separate 24 s clip used 15,019,851 vs 4,925,484 video bytes. Two local Edge viewers used different quality, language and subtitle settings and switched quality by reload. Differences about 0.9 s after the 12 s and 4 s seeks were 10 and 31 ms. The guest requested 21,407,377 bytes including reloading Original. Synthetic content does not establish subjective quality or movie-length performance.
- [ ] Interrupted preparation and field verification
