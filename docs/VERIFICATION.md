# Verification record

[Unreleased preparation work and reproducible measurements](PREPARATION.md)

## FILM2GETHER 2.2.0

[Release builds and checks](https://github.com/nousername451445/film2gether/actions/workflows/release.yml) include a Windows x64 upgrade from the checksum-pinned Cinelink 2.1.1 installer, shortcut and registry checks, and removal. The measurements below describe earlier builds. See the [Windows Arm runs](https://github.com/nousername451445/film2gether/actions/workflows/arm.yml) for version-specific coverage.

## Cinelink 2.1.1

[Published packages](https://github.com/nousername451445/film2gether/releases/tag/v2.1.1) · [Source commit](https://github.com/nousername451445/film2gether/commit/a27d4ece42553aa2bf9bff66d53fa106e406594a) · 15 December 2026 UTC

| Check | Evidence and scope |
| --- | --- |
| Build and browser coverage | [Release workflow](https://github.com/nousername451445/film2gether/actions/runs/49620200589) passed the build, Go tests and race detector, frontend checks, dependency audit, Chromium tests and packaging. The browser tests used a local TLS guest endpoint, synthetic media and simulated cameras. |
| Windows x64 | The release job silently installed the application, checked the executable and shortcut targets, uninstalled it and checked removal. The public installer downloaded without authentication and matched the verified draft. |
| Windows ARM64 | [Hosted Windows 11 Arm test](https://github.com/nousername451445/film2gether/actions/runs/49623043047) verified the published installer digest, installed it, checked the executable architecture, ran the x64 FFmpeg tools under emulation, loaded the native server’s host page and removed the app. This covered startup only. |
| Distribution | Nine packages matched the published SHA-256 manifest. The seven archives included the guide. Both Windows installers were unsigned. macOS and Linux archives were cross-compiled. |

## Local 2.1.1 tests

The Windows x64 Go build, vet and Go tests passed, including FFmpeg rendition decoding, descendant cleanup, guest revocation after stopping sharing and guest revocation on movie change. The web build, formatting checks, TypeScript and five Vitest tests passed. After upgrading Vitest, npm audit reported zero known vulnerabilities in the dependency tree at review time. After adding the creator credit, the final local web build measured 34,542 bytes gzipped excluding HLS.js.

Three Edge browser tests passed against a local HTTPS guest endpoint. They covered two viewers with track selection and call controls, a five-person room with moderation and synthetic camera streams, and duplicate-tab takeover with socket recovery. In the two-person test the guest profile used 90 ms latency, 16 Mbps down and 4 Mbps up. The largest of twelve position differences was 16 ms. The server used 0.20% of one core over eight seconds and ended at 19 MiB working set. These measurements use a 48-second 320Ã—180 synthetic clip on one machine.

The five-browser scenario exercised group chat, incoming video, the guest limit, co-host permissions, removal, replacement admission and resetting seats. A duplicate-tab scenario checked takeover and socket recovery.

## Field evidence and remaining gaps

The creator reported smooth playback with a laptop and phone over Wi-Fi and mobile data. One mobile camera went black. A remote viewer in another city watched a short MP4 with a working call. These earlier reports have no measured drift or confirmed release build. Prior automated public tunnel attempts encountered DNS and allocation failures.

A 90–120 minute remote screening, physical Windows Arm playback, five real devices, Internet TURN, native macOS playback, Safari, Firefox and hardware encoders still need field coverage. The short local measurements cannot establish sustained Internet reliability. Use the [field test procedure](FIELD-TEST.md) to record results.

## Implementation decisions and limits

* HLS.js is built from pinned source with the light feature switches and alternate audio enabled. Its stock light bundle excludes alternate audio.
* Renditions share cuts from a single FFmpeg HLS muxer. Copied video keyframes determine actual duration, so six seconds is a target. AAC sample boundaries can differ slightly from video frame boundaries. The integration checks actual timestamps as well as identical EXTINF values.
* Windows desktop launches can download missing tools after consent and verify them against pinned SHA-256 digests. Command-line runs with `--open=false`, macOS and Linux use tools on PATH.
* Conversion picks the first encoder that passes a trial. A later source-specific hardware failure is reported to the host. HDR tone mapping and preservation of advanced ASS styling are outside this implementation.
* Unix process groups are cleaned on managed cancellation and normal shutdown. Uncatchable termination such as SIGKILL can leave descendants and files for OS or startup cleanup.
* The two listeners bind to loopback. LAN or tailnet access needs the documented proxy/serve feature. Public Internet use depends on a tunnel or reverse proxy and its current streaming limits.
* Rejoining from the same browser retains the guest seat. A different browser occupies a new seat. Remove offline seats in People when needed.
