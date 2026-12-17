# Testing early playback and seeking

Use a build from source. For host instructions, see [Playback and quality options](SETUP.md#playback-and-quality-options).

## Reproduce the checks

Run from the project root with Go, Node, Python 3, FFmpeg and FFprobe installed. The browser checks use two local sessions and generated media. No public tunnel is needed.

```sh
make check
npx --prefix web playwright install chromium
FILM2GETHER_TEST_EDGES=1 FILM2GETHER_TEST_RECOVERY=1 go test -race -count=1 ./...
FILM2GETHER_BROWSER_TRIAL=1 go test -v -count=1 -timeout 9m -run 'TestJumpBrowsers|TestEarlyStartBrowsers|TestReturnBrowser|TestProgressiveBrowsers' ./internal/server
```

Set `FILM2GETHER_BROWSER` to an installed Chromium or Edge executable to use it instead of the Playwright download. On Windows, set environment variables in PowerShell before running the commands.

| Check | Expected behavior |
| --- | --- |
| Early start | Both viewers play while FFmpeg is still writing. Completing the same playlist keeps the player mounted. |
| Jump ahead | A newer seek supersedes the previous request. The room starts together after the new section is ready. |
| Cancellation | Pause cancels the pending jump. Returning to the main timeline retires the temporary URL. |
| Access | Unauthenticated requests fail. Range requests work for authorized, published fragments. Staging files stay private. |
| Return | A verified package reopens at the confirmed bookmark. Interrupted work starts FFmpeg again and can reuse matching fragments. |

## Observations from local trials

Two Chromium sessions played a seven-minute synthetic clip while FFmpeg read at four times real time. A guest requested second 302 and the host immediately requested second 343. Both players reached second 344 in 11.6 seconds from the first request. The primary playlist had reached second 175. The viewers kept their track selections and could cancel a later jump and return to second 12.

A separate Linux trial used an 81-minute synthetic 1080p file with two six-channel audio tracks, a sidecar caption file and keyframes about 15.68 seconds apart. Both sessions reached 1:15:01 about 13.5 seconds after the first of two requests. Their sampled times differed by 31 ms. At that point the primary playlist covered about 173 seconds.

These are individual observations on local connections. The synthetic 1080p file used repeated static imagery and silent audio. Performance depends on the source, CPU, available disk space, upload speed and guest networks. The regular browser suite passed with a local TURN relay after a direct call timed out in that environment.

## Measure a local film

Set `FILM2GETHER_BENCH_FILE` to an absolute local path, then run `go test -count=1 -v -timeout 2h -run TestLocalPreparation ./internal/server`. This opt-in benchmark uses disposable storage and checks both preparation and reuse. Set `FILM2GETHER_BENCH_VOD=1` for a full preparation comparison. Allow space for staging and output.

Record the time to first decoded frame separately from full completion and from the time all browsers start together. Test a slow host, a phone on mobile data, late joins and repeated seeks. Follow the [field test](FIELD-TEST.md) for the full screening.
