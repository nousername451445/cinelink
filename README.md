# FILM2GETHER

Formerly **Cinelink**. [Upgrading from Cinelink](docs/SETUP.md#upgrading-from-cinelink)

[![Download FILM2GETHER 2.2.0 for Windows x64](docs/download.svg)](https://github.com/nousername451445/film2gether/releases/download/v2.2.0/FILM2GETHER-Setup-2.2.0-x64.exe)

[Portable Windows x64](https://github.com/nousername451445/film2gether/releases/download/v2.2.0/FILM2GETHER-Portable-2.2.0-x64.zip) · [Windows ARM64, macOS, Linux and latest release](https://github.com/nousername451445/film2gether/releases/latest) · [SHA-256 checksums](https://github.com/nousername451445/film2gether/releases/download/v2.2.0/FILM2GETHER-2.2.0-SHA256.txt)

Only the host needs a download. Guests open an invite in their browser. Windows builds are unsigned and may trigger an unknown-publisher warning. [Check your download](docs/SETUP.md#verify-a-windows-download).

Created by **[Ashirwad Upadhyay](https://github.com/nousername451445)** · [Complete project guide](docs/FILM2GETHER-Guide.txt) · [Changelog](CHANGELOG.md)

Watch a local movie together in up to five browsers. Everyone shares the same timeline and chooses their own audio, subtitles and volume. One person can listen in Hindi while another watches with English captions. Chat and video calls stay inside the player, including in fullscreen.

## Watch FILM2GETHER in 70 seconds

Watch the same scene on a laptop and a phone. The phone switches to Tamil while the laptop plays in Hindi, and both follow the same timeline.

https://github.com/user-attachments/assets/23219010-1b36-49bc-8493-116aa99d18f4

<details>
<summary>Demo chapters</summary>

| Time | What happens |
| --- | --- |
| 0:04 | The host chooses and prepares a movie. |
| 0:16 | Guests join with a private browser link. |
| 0:27 | Seeking on the laptop moves both players ahead. |
| 0:34 | The phone switches to Tamil and the laptop switches to Hindi. |
| 0:45 | A viewer uses English subtitles and adjusts movie and call volume separately. |
| 0:54 | The call controls and room chat stay inside the player. |

</details>

## Why I built FILM2GETHER

I wanted to watch a movie with someone far away, even when we preferred different languages. Sharing my screen would give both of us the same soundtrack. FILM2GETHER shares the playback position and lets each viewer pick their own tracks. My first tests used a laptop and phone on Wi-Fi, then a phone on mobile data and a viewer in another city.

I defined the product requirements, directed development and tested the experience across devices and networks. I used AI coding assistants for implementation, debugging and documentation. The [verification record](docs/VERIFICATION.md) describes the automated tests and their limits.

— Ashirwad Upadhyay

## Start a movie night

**Guests** open the complete private link in a browser, type a name and enter the room. Camera and microphone access are optional. On a phone, turn the device sideways for a larger picture.

**The host** runs FILM2GETHER on a computer, chooses a movie and keeps the computer awake. By default, FILM2GETHER prepares a temporary copy locally before playback. Check the free space on your temporary drive. Preparation can require space for two copies plus overhead. A two-hour movie at 8 Mbps uses about 7.2 GB before extra soundtracks and overhead.

**Coming in the next release** · If you build from source, you can [start watching during preparation, jump ahead and save a movie for later](docs/SETUP.md#playback-and-quality-options). The 2.2.0 downloads above use full preparation.

| Host computer | Choose from the release assets |
| --- | --- |
| Windows on Intel or AMD | Setup x64 or Portable x64 |
| Windows 11 on Arm | Setup ARM64 or Portable ARM64. The optional downloaded tools use x64 emulation. |
| Mac with Apple silicon or Intel | Darwin arm64 or amd64 archive |
| Linux on ARM or Intel/AMD | Linux arm64 or amd64 archive |

### Windows

Run Setup and use the desktop or Start menu shortcut. For the portable version, extract the ZIP and open **FILM2GETHER.exe**.

Approve any missing tools on first launch (up to 175 MB). FILM2GETHER opens your default browser. Enter your name, choose a movie, prepare it and select **Start sharing → Copy invite**. Send guests the full invitation. A 127.0.0.1 address opens the host page only on your computer.

Right-click the blue play icon in the Windows notification area to reopen the room, stop sharing or exit. Closing the browser tab leaves the server running. Launching the app again reopens the existing room. See [Windows setup](docs/SETUP.md) for downloads and removal.

### macOS and Linux

1. Install FFmpeg with FFprobe on the host. Install cloudflared for the default guest link.
2. Run the binary with a movie, or give it a library folder.

   ```sh
   ./film2gether "/path/to/Movie.mkv"
   ./film2gether --library "/path/to/Movies"
   ```

3. Open the host URL printed in the terminal, normally `http://127.0.0.1:7890`. Enter your name. A compatible command-line movie prepares automatically. For a library selection, review **Movie details** and click **Start preparation**.
4. Click **Start sharing**, then **Copy invite**. Share the same link privately with up to four guests. They enter a name and click **Enter screening room**. Anyone can click **Play** when the film is ready.
5. Click **Join call** to enable the microphone and camera. For voice alone, choose **Audio only** first. Close the room with Ctrl+C in the host terminal.

The host runs a single FILM2GETHER executable with an embedded browser client. FFmpeg, FFprobe and the selected tunnel agent are external programs. The guest installs nothing. FILM2GETHER has no account system or application telemetry. Internet access without port forwarding uses an external tunnel provider. A self-managed reverse proxy or private network can supply the guest origin. [Setup guide](docs/SETUP.md)

## Watch together

Use **Host panel** for the library and invitation. The gear opens sound, captions, volumes, audio-only calling and **People**. Use the phone icon to join a call. While playing, controls fade after three seconds. Move the pointer or tap the picture to bring them back. On phones, double-tap either side to skip ten seconds.

After joining, open **People**. The owner can choose **Make co-host**, **Revoke co-host** or **Remove**. Co-hosts can remove regular guests. The owner keeps control of files, the tunnel, invitations and host assignments. Keep the owner's computer running.

Removing one person frees their seat and changes the invite for future joins. Copy the updated link for new viewers. Offline seats stay reserved for reconnects until removed. **Stop sharing**, **New invite** and switching to another movie all end guest access and clear chat.

### Privacy and connectivity

Treat the invite like a password. Everyone who joins can receive the prepared media and read recent room chat. A managed tunnel gives guests a public HTTPS address without router setup. The provider can see the movie and chat traffic. Calls use WebRTC, optionally through a TURN relay. Free tunnels can throttle or restrict sustained streaming. See [connection options](docs/SETUP.md#choose-how-to-connect) and [security boundaries](SECURITY.md).

## Playback

H.264 Baseline, Main and High in 8-bit 4:2:0 are copied. Other formats require host consent for conversion. All audio renditions use AAC-LC. Text subtitles and matching sidecars are supported. The UI identifies image subtitles and estimates preparation time and disk requirements. Budget approximately one copy of the video and selected audio per guest. Four remote guests watching 8 Mbps video need about 32 Mbps of host upload before audio, calling and overhead. The host sees a warning above 15 Mbps.

All players use a shared server timeline, clock-offset samples and a buffer-ready barrier. The steady-state synchronization target is 300 ms. Buffering, device suspension, foreground scheduling and network changes affect achieved drift. [Architecture](docs/ARCHITECTURE.md) · [Protocol and schema](docs/PROTOCOL.md)

| Shortcut | Action |
| --- | --- |
| Space | Play or pause |
| Left / Right | Skip ten seconds |
| F | Fullscreen room |
| M | Mute movie locally |
| C | Toggle chat |

## Build from source

Use Go 1.27.5, Node 24 with npm, and Python 3 for generated integration fixtures. Run these commands from the repository root.

```sh
npm --prefix web ci
npm --prefix web run build
go build -trimpath -o bin/film2gether ./cmd/film2gether
./bin/film2gether --help
```

On Windows use `-o bin/film2gether.exe`. The web build must precede Go compilation because the executable embeds its output. A release archive pairs the binary with its license and third-party notices. The versioned GoReleaser configuration targets Windows, macOS and Linux on amd64 and arm64.

## Tests

```sh
make check
make build
cd web
npx playwright install chromium
npm run e2e
```

The integration test generates a synthetic video with seven-second keyframes, two tones and timed captions. It decodes the finished renditions, compares playlist durations, inspects encoded packet times and checks process cleanup. Browser tests cover two viewers, a full five-person room, moderation and reconnects. Set `FILM2GETHER_BROWSER` to an installed Chromium-family executable to use that browser for E2E. [Contributor guide](CONTRIBUTING.md)

[Verification record](docs/VERIFICATION.md) · [Help with playback and calls](docs/TROUBLESHOOTING.md) · [Security reports](SECURITY.md) · [MIT license](LICENSE)

## Star History

<a href="https://www.star-history.com/?repos=nousername451445%2Ffilm2gether&type=date&legend=top-left">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=nousername451445/film2gether&type=date&theme=dark&legend=top-left" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=nousername451445/film2gether&type=date&legend=top-left" />
   <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=nousername451445/film2gether&type=date&legend=top-left" />
 </picture>
</a>
