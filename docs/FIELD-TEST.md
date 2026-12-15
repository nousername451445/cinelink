# Remote screening field test

Use a film you have permission to share and a connection that allows sustained video. Allow 5.4 to 7.2 GB per remote viewer for 90 to 120 minutes at 8 Mbps, plus audio, calls and overhead. Check mobile data limits first.

## Test the release

1. Record the release number and installer checksum. Use two physical devices on different networks. Record OS, browser, CPU architecture, connection type, tunnel or proxy, codec, resolution, average bitrate and duration. For Windows Arm, verify the machine type in Settings > System > About and use the ARM64 build.
2. Start a 90 to 120 minute 1080p screening with two audio tracks and text captions. Select different languages. Enable captions on one device only. Start a call and confirm both people can see and hear each other. Record startup and preparation times separately.
3. Play through the end. Every ten minutes check picture, audio, captions and call in both directions. Record the start and end of each unexpected stall, black camera, disconnect, quality change or reload. Separate intentional pauses from stalls. Record whether the call is relayed.
4. Run a separate recovery trial. Seek from each side, switch audio, turn the camera off and back on, then change one network. Record how long playback and the call each take to recover. Check that a revoked invitation fails. Keep this disruption trial separate from uninterrupted viewing.

## Evaluate the result

Report elapsed minutes, number of unplanned stalls, total seconds stalled, longest stall, manual interventions, call interruptions and whether both viewers reached the end. Flag any forced reload, persistent black video, wrong language or failed recovery. Keep failed runs alongside successful runs.

To measure sync, compare media positions from both devices at the same reference times, using timestamped frames and synchronized clocks. Report sample count, clock uncertainty, median, 95th percentile, maximum and count at or above 300 ms. Exclude seeks and buffering from steady-state statistics and report those intervals separately. If only whole-second player counters or subjective impressions are available, mark subsecond drift unmeasured.

## Copy into a private test log

- Release, build checksum, date, device types and browsers
- Network types, relay status, call mode and host upload speed
- Media duration, dimensions, bitrate, languages and caption choices
- Preparation time, join to first frame, total viewing time
- Checkpoints and incidents with movie time, duration, affected viewer and recovery
- Sync measurements and uncertainty, or unmeasured
- End reached on both devices, required interventions and remaining issues

Remove names, media titles, invite URLs, addresses, credentials, private messages and camera images before sharing any results. One successful session describes only the configuration tested.
