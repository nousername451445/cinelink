# Troubleshooting

| Symptom | What to check |
| --- | --- |
| The terminal says a media tool is missing | Open a new terminal and run both `ffmpeg -version` and `ffprobe -version`. Ensure the folder containing both executables is on PATH. |
| The host page returns “unexpected host” | Open the exact loopback address and port printed at startup. The public URL must point at the guest listener. |
| The library is empty | Start with `--library "/absolute/folder"`. The chooser displays supported movie extensions and folders. Symlinks outside the library are excluded. |
| Preparation refuses to start | Check the reported free space. Use `--cache-dir` on a drive with room for all renditions and overhead. For an incompatible video, confirm conversion in Movie details. |
| Video conversion stops | Read the host-side FFmpeg diagnostic. Check hardware driver support, source integrity, pixel dimensions and available disk space. A codec being installed does not guarantee support for every resolution. |
| A language needs conversion | Unknown audio bitrate or profile causes AAC conversion. This is common with Matroska metadata. |
| Subtitles look different | ASS styling is flattened to plain WebVTT. Image captions need a separate text track. Put a file such as `Movie.hin.srt` next to `Movie.mkv`. |
| The invite opens but joining fails | Ask for the entire current invite including the fragment. Check the passphrase. If the room is full, use **People → Remove** on an offline viewer and copy the updated invite. Wait one minute after repeated bad attempts. |
| Sharing reports no public URL | Check that cloudflared is installed and can reach Cloudflare from the host. Retry **Start sharing** or use a different provider. An API address in a diagnostic is never an invite. |
| A new invite shows a DNS error or gateway page | Allow up to a minute for the new address to resolve, then reopen the full link. If sharing restarted, copy the latest invite. Check the host’s connection and try another provider if it persists. |
| The tunnel stops | Check host Internet access and the agent on PATH. Quick tunnels cannot coexist with certain cloudflared configuration files. Review Cloudflare’s Quick Tunnel requirements. Restart sharing or use your own proxy. |
| The guest loads a page but never connects | Forward WebSocket upgrades, preserve the external Origin, configure the exact public URL and point only at the guest port. After a quick tunnel restart copy its new address. |
| The seat moved to another tab | Keep only the latest tab open for your seat. To switch tabs, enter the room again in the tab you want. If two people share a computer, use separate browser profiles and the guest invite for the second person. |
| The players wait for buffering | Keep both tabs in the foreground. Confirm download speed exceeds the movie bitrate and leave headroom for calls. Large copied GOPs increase initial segment size. Try audio-only calling or a lower-bitrate source. |
| The movie is silent | Enter with the join button, click Play and check movie volume and the selected audio track. C controls chat, M mutes the movie. |
| Chat works but calls fail | Use HTTPS externally and grant camera or microphone access to that origin. Select Audio only if there is no camera. Restrictive NATs may require TURN. |
| Partner voice is quiet | Raise Partner volume. Use headphones to reduce feedback. Mobile Safari may give the device volume buttons control over volume. |
| A browser was closed accidentally | Reopen the guest page in the same browser profile and enter a name. Its session cookie preserves the seat. The host can reset the seat for a different device. |

For a reproducible report, generate the public test fixture and describe the OS, browser, FFmpeg version, selected tracks and observed result. Remove invite keys, passphrases, TURN credentials, personal paths and private movie names before sharing logs.

## Saved media and early playback

If a jump fails, choose a prepared point and press Play. To seek further ahead during preparation, enable **Start early** and **Allow jumps ahead** before starting. A jump uses extra temporary space and CPU. Preparing more video means producer lead ran low. It differs from a network stall. If the trial stops due to a track gap or unusually long keyframes, clear the trial checkbox and retry full preparation. Native HLS guests may have to rejoin after completion.

For storage contention close the other retained screening. If space is low, remove inactive prepared copies or choose temporary preparation. Never delete the original movie to clear a bookmark. Reuse requires matching movie, sidecars, track settings and profile. A hash mismatch triggers regeneration. The saved position is separate.
