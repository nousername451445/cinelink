# FILM2GETHER development status

Review branch **development/progressive-playback**. The [preserved experiment](https://github.com/nousername451445/film2gether/tree/feature/preparation-and-resume) ends at `1a6d994`. The public release stays at 2.2.0. Read [HANDOFF.md](HANDOFF.md) for navigation, reproduction and next assignments, and [DECISIONS.md](DECISIONS.md) for alternatives.

## Priorities

| Work | State | Next check |
| --- | --- | --- |
| Faster Original playback | Critical, opt-in earlier start implemented | Benchmark with the same 3.7 GB source on AC power |
| Progressive generation | Critical, continuous prefix only | Prototype isolated seek windows and cancellation |
| Connectivity and automatic recovery | Critical, supervising existing providers and tracking surviving edge connections | Test real DNS, an agent crash, link changes and a stable hostname |
| Local cache and bookmarks | High, opt-in, host chooses when to resume | Test next-day reuse on slower storage and after a power loss |
| CPU and disk | High, single production path, no extra resolution | Profile hashing, caption pass and intermediate writes separately |
| 720p and 480p | Shelved | 720p preserved on the other branch. No 480p renderer was built |

## Evidence as of 17 December 2026

* The local Windows Edge trial used two contexts and a synthetic 420-second, 320×180 H.264 clip with two audio tracks and captions. Test input pacing was set to 5.5×. At the first sample both players had crossed one second, with 126 seconds published instead of the old minimum of 210. Elapsed time from Prepare to that sample was 47.634 seconds. It includes the automated Play click and player startup. Fixture creation and the initial probe were outside the timer.
* The same run paused, sought, rejoined and reached the last second without replacing the mounted player at completion. Playback positions sampled after rejoin were 72.491024 and 72.491454 seconds. One reading does not establish a drift distribution. Range, unpublished files, shelved rendition names, wrong generation and revoked access were checked. The return-to-film test separately restored a verified copy paused at 13 seconds and played past 14.
* Frontend build, type and format checks and six Vitest tests passed. Assets excluding HLS.js were 36,071 bytes gzipped. Go vet and the uncached Go suite passed, including the new gate and simulated tunnel log events. A logged registration does not establish guest reachability.
* The [preserved branch workflow](https://github.com/nousername451445/film2gether/actions/runs/50056322955) passed Linux race detection, browser checks, Windows packaging and installer checks, and snapshot builds. Check the [active branch workflow](https://github.com/nousername451445/film2gether/actions/workflows/ci.yml?query=branch%3Adevelopment%2Fprogressive-playback) separately. The optional long browser trials are local checks.
* [Earlier preparation measurements](docs/PREPARATION.md) include 76 ms after probing for a 21-second verified cache hit. Full-file input and artifact validation can dominate a multi-GB hit. The previous 720p prototype had a startup timeout before a successful repeat.

## Goals without full-film measurements

Measure from movie selection through probe, first decoded frame, first synchronized play and final preparation separately. Seek latency ends when all participating players resume. Record cold and warm runs with the same tracks. Target full preparation under 15 minutes, first play within 3–5 minutes with a stretch goal under 60 seconds, and verified cache reopening under 10 seconds. Unprepared seeks under 10–20 seconds are a future experiment. No result here establishes those targets on a full movie.

A full-length remote session with a call, phone on cellular data, Safari native HLS, Chrome, Firefox, sleep/wake, physical Arm, unstable networks and hard disk failures remain outside the current evidence. Follow the [field matrix](docs/FIELD-TEST.md).
