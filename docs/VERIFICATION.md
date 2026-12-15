# Verification record

## Local 2.1.1 candidate, 15 December 2026

After the browser suite below, the creator credit and guide were added. The rebuilt app displayed the credit in the desktop lobby and phone-width settings. The production build and lint passed again. The credited web assets measured 34,542 bytes gzipped excluding HLS.js.

The starting point was the 2.1.0 source ZIP. Its SHA-256 digest and those of the two portable archives and two installers matched the supplied manifest. The two supplied installers had no Authenticode signature.

The Windows x64 Go build, vet and Go tests passed, including FFmpeg rendition decoding, descendant cleanup, guest revocation after stopping sharing and guest revocation on movie change. The web build, formatting checks, TypeScript and five Vitest tests passed. After upgrading Vitest, npm audit reported zero known vulnerabilities in the dependency tree at review time. The application assets measured 34,478 bytes gzipped excluding HLS.js.

Three Edge browser tests passed against a local HTTPS guest endpoint. They covered two viewers with track selection and call controls, a five-person room with moderation and synthetic camera streams, and duplicate-tab takeover with socket recovery. In the two-person test the guest profile used 90 ms latency, 16 Mbps down and 4 Mbps up. The largest of twelve position differences was 16 ms. The server used 0.20% of one core over eight seconds and ended at 19 MiB working set. These measurements use a 48-second 320×180 synthetic clip on one machine.

Actionlint 1.7.12 accepted both workflows. Hosted CI, the Windows installer round trip, public tunnel recovery, physical mobile devices and full-length screenings remain separate release checks. The results below describe previous builds.

## Five-person screening update

Linux Chromium tests used a synthetic 320×180 movie, fake cameras and microphones, a local TLS guest listener and a temporary loopback TURN relay. The five-browser run checked simultaneous playback, group chat, all four incoming videos per browser, the guest limit, co-host promotion and demotion, individual removal, a rejected old invite, replacement admission and resetting all seats. A separate two-browser regression run covered track selection, playback control, drift correction, calls, volume, reload and invite reset. Go tests cover host permission boundaries and playback release when the final buffering guest is removed.

These tests do not measure five-device 1080p playback, public tunnel bandwidth, or phone performance. The figures below describe earlier two-person builds.

## Earlier Windows run

The previous checkout was exercised on Windows on 14 December 2026 using Go 1.27.5, FFmpeg 9.0.2 and headless Microsoft Edge. Node was the installed 27.0.0 alpha build. CI uses Node 24.

The local two-context browser test passed with synthetic camera and microphone inputs and a guest network profile of 90 ms latency, 16 Mbps download and 4 Mbps upload. It exercised alternate audio, captions, play, pause, seek, soft rate correction, hard correction, buffer barriers, chat delivery, video calling, audio-only mode, reload/rejoin and invite rotation. Across twelve steady-state samples the largest measured difference was 18 ms. During a 9.1-second sample the Windows 386 server executable used 0.17% of one CPU core and 16 MiB working set. This short synthetic test does not establish performance for a full-length 1080p screening.

The Go suite and go vet passed. Integration generated seven-second GOPs, two audio languages and one subtitle track, compared exact playlist segment durations, decoded each rendition and compared actual packet starts. The subprocess test confirmed that cancellation terminates a managed FFmpeg descendant. Five Vitest tests cover offset estimation, sample eviction, scheduled position, all drift tiers, barrier readiness and the 80 ms initial H.264 frame-reordering gap. TypeScript, Prettier and the Vite production build passed. Application assets are 13,202 bytes gzipped excluding the 122,610-byte HLS.js bundle.

## Linux follow-up on 14 December 2026

The source ZIP was rebuilt on Debian 13 amd64 with Go 1.27.5, Node 24.22.3, FFmpeg 7.1.5 and Chromium 156. The production build, frontend budget, TypeScript, Prettier, five Vitest tests, gofmt, go vet, Go tests and the race detector passed. The integration suite generated a synthetic video, checked renditions and decoded timestamps, and confirmed FFmpeg descendant cleanup. The Linux cancellation test adopts and reaps the test grandchild even in containers where PID 1 leaves zombie processes behind.

### Public access

Public guest playback and calling remain unverified. The earlier Windows run reported that Cloudflare issued an address but Edge could not resolve it. On Linux, cloudflared 2026.12.0 could not connect to the allocation API on port 443. The public test therefore stopped before obtaining an invite.

A failed request included the provider API URL in the error message. Cinelink formerly mistook this URL for an invite, then went into a reconnect loop. It now recognizes the tunnel announcement row and rejects the API URL. Regression tests cover normal banner output and failure messages. The browser test checks the sharing response, then retries the guest session endpoint for up to 60 seconds. A proxy error page alone cannot satisfy the check. See [Contributing](../CONTRIBUTING.md) for the test modes.

### Two-browser HTTPS test

The host used local HTTP and the guest used local HTTPS and WSS. Playwright allowed a temporary self-signed certificate in the guest context only. The test checked the guest cookie flags, independent languages and captions, playback and drift correction, chat, independent volume controls, a synthetic video call, audio-only mode, reload and invite revocation.

The managed Chromium browser disallowed direct UDP and gathered no direct candidates. A temporary local Pion TURN v4.1.4 server on loopback provided TURN over TCP. Both peers displayed the relayed indicator. This tests the configured relay path on one computer. The relay is separate from Cinelink and is excluded from the release.

The final run sampled a 48-second 320×180 fixture at 25 fps with the guest profile set to 90 ms latency, 16 Mbps down and 4 Mbps up. The largest of 12 sampled position differences was 91 ms. Over 6.4 seconds the Linux server used 0.16% of one core with 14 MiB RSS at the end. The earlier HTTPS relay run measured 77 ms maximum drift. These short samples do not predict full-length 1080p performance across countries.

### Packaging

GoReleaser 2.20.6 produced unsigned snapshot archives for Windows, macOS and Linux on amd64 and arm64. The six SHA-256 digests were checked locally. Only Linux amd64 ran in this follow-up. The source archive excludes Git history, generated media, build outputs and dependency caches. A tagged release and hosted CI still require a repository remote.

## Remaining platform and deployment coverage

Desktop Safari, iOS Safari, Firefox, native macOS playback, real microphones/cameras, an Internet TURN relay, ngrok authentication and each hardware encoder need device-specific testing. GitHub Actions has been configured but requires a pushed repository to produce a hosted CI result.

## Implementation decisions and limits

* HLS.js is built from pinned source with the light feature switches and alternate audio enabled. Its stock light bundle excludes alternate audio.
* Renditions share cuts from a single FFmpeg HLS muxer. Copied video keyframes determine actual duration, so six seconds is a target. AAC sample boundaries can differ slightly from video frame boundaries. The integration checks actual timestamps as well as identical EXTINF values.
* Windows desktop launches can download missing tools after consent and verify them against pinned SHA-256 digests. Command-line runs with `--open=false`, macOS and Linux use tools on PATH.
* Conversion picks the first encoder that passes a trial. A later source-specific hardware failure is reported to the host. HDR tone mapping and preservation of advanced ASS styling are outside this implementation.
* Unix process groups are cleaned on managed cancellation and normal shutdown. Uncatchable termination such as SIGKILL can leave descendants and files for OS or startup cleanup.
* The two listeners bind to loopback. LAN or tailnet access needs the documented proxy/serve feature. Public Internet use depends on a tunnel or reverse proxy and its current streaming limits.
* Rejoining from the same browser retains the guest seat. A different browser occupies a new seat. Remove offline seats in People when needed.

## Windows desktop 2.1.0 preview

A Linux Wine test of the x64 desktop launcher downloaded and verified the two tool packages, opened Chromium, reused the first server on a second launch and stopped it via the tray menu. The final x64 executable also prepared a four-second synthetic MP4 with the managed tools. Linux Chromium passed the two-seat, group and duplicate-tab suites. Simulated tunnel tests cover startup fallback, same-address reconnection and replacement URLs.

Both installer payloads are checked against their corresponding portable executables. Wine failed to start the 32-bit NSIS bootstrapper in this environment. The Windows CI installation job, physical Windows desktops, ARM64 execution and live tunnel recovery still need confirmation.
