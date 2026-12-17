# Your first movie night

Only the person with the movie sets up the host. Their computer needs free space for a prepared copy of the film and should remain awake for the screening. A typical 8 Mbps, two-hour movie uses about 7.2 GB before extra audio and temporary space.

## Upgrading from Cinelink

Exit Cinelink from the tray, then run FILM2GETHER Setup for your processor. The installer replaces the registered per-user installation, shortcuts and uninstall entry. Portable users should extract into a new folder. The old portable copy is left alone.

Previously downloaded tools under %LOCALAPPDATA%\Cinelink\tools can still be used after checksum verification. New downloads go to %LOCALAPPDATA%\FILM2GETHER\tools. The old directory is preserved for portable copies. Remove it manually if no longer needed.

Nonempty FILM2GETHER_PASSPHRASE and FILM2GETHER_ICE_SERVERS take precedence over CINELINK_PASSPHRASE and CINELINK_ICE_SERVERS. Language selections migrate on the same browser origin. A different hostname or port has separate storage. Room credentials never carry across restarts. Rejoin with a fresh invitation.

## Verify a Windows download

Download your installer or ZIP and the checksum file from the [same release](https://github.com/nousername451445/film2gether/releases/latest). For the 2.2.0 x64 installer, open PowerShell in your download folder and run the following. Substitute your filename for another package.

```powershell
Get-FileHash -Algorithm SHA256 .\FILM2GETHER-Setup-2.2.0-x64.exe
```

Compare all 64 characters with the entry for that filename, ignoring capitalization. If the values differ, stop and discard the download. The checksum detects a mismatch with the published file. It cannot establish publisher identity. The 2.2.0 Windows builds have no Authenticode signature.

## Windows

1. Choose x64 for most PCs or ARM64 for Windows 11 on Arm. Run the installer, or extract the portable ZIP and double-click **FILM2GETHER.exe**. The installer adds desktop and Start menu shortcuts for your Windows account.
2. FILM2GETHER checks your PATH and its private tools directory. Approve any missing downloads. Allow about 500 MB of free space during setup. FILM2GETHER verifies the downloads and adds tools only to its own process. FFmpeg and FFprobe are required. If only the Cloudflare tool is missing, you can decline it and watch locally. Exit and reopen to retry.
3. Enter your name in the browser tab that opens. Click **Choose movie → Browse this PC**, select the video and start preparation. Keep the drive connected. Changing movies stops sharing and requires a fresh invite.
4. Select **Start sharing**, then **Copy invite**. Send the entire link privately. The local browser address belongs to this computer. On connection loss FILM2GETHER gives Cloudflare time to restore the same link, then retries with a fresh tunnel. If the address changes, copy the new invite and resend it.
5. To return after closing the tab, launch the app again or click the tray icon. Use the tray menu to stop sharing or exit. To change movies in a running room, use **Host panel**. A second launch reopens that room even when you drop a different file on the executable.

### Tool downloads and removal

Both packages use the same per-user tools folder at `%LOCALAPPDATA%\FILM2GETHER\tools`. Automatic setup downloads the x64 [FFmpeg 9.1 essentials archive](https://www.gyan.dev/ffmpeg/builds/packages/ffmpeg-9.1-essentials_build.zip) and [cloudflared 2026.12.0](https://github.com/cloudflare/cloudflared/releases/tag/2026.12.0) as needed. Windows 11 on Arm uses x64 emulation for these downloads. If a publisher removes or replaces a pinned download, install a newer FILM2GETHER or supply compatible tools on PATH. Automatic setup checks pinned SHA-256 values before use.

Exit from the tray before upgrading or uninstalling. In **Settings → Apps → Installed apps**, choose **FILM2GETHER → Uninstall**. This removes the installed app, shortcuts and the current managed tools. A remaining portable copy may ask to download them again. For portable-only removal, delete the extracted application and its managed tools directory. Your movies remain in their original locations.

For scripted runs, `--open=false` skips the desktop launcher and requires tools on PATH. To build the Windows packages from the repository on Linux, install Go, Node.js, NSIS and zip, then run `make web` followed by `sh packaging/windows/build.sh`. Outputs are in `bin/windows`.

## macOS

1. In About This Mac, choose arm64 for Apple silicon or amd64 for Intel. Extract the matching archive.
2. With Homebrew installed, run `brew install ffmpeg cloudflared`.
3. In Terminal, change to the extracted folder and run `./film2gether --library "$HOME/Movies"`. For downloaded unsigned builds, review the source or build locally if your system requires a signed application.

## Linux

1. Extract the Linux archive matching `uname -m` (x86_64 means amd64, aarch64 means arm64).
2. Install FFmpeg from your distribution. On Ubuntu or Debian run `sudo apt install ffmpeg`. Install cloudflared from Cloudflare’s package repository or binary download.
3. From the archive folder run `./film2gether --library "$HOME/Videos"`.

## Invite your partner

Open the exact local URL printed by FILM2GETHER. Choose **Choose movie** to browse the configured library. The browser asks the server to open a file in that folder. Movies stay on the host during preparation. You can configure several folders by repeating `--library`.

Start preparation. If conversion is needed, review the encoder and the CPU warning, then check the conversion box. Movies with several audio languages take longer. Either person can enter the room while the progress bar advances. The finished movie must fit on the drive containing `--cache-dir`, which defaults to the OS temporary folder.

Start sharing and send the full invite link privately. The part beginning with `#t=` is the room key. A passphrase is optional. Set `FILM2GETHER_PASSPHRASE` before starting the host or use `--passphrase`. Send the phrase separately. Each launch creates a fresh room. Share the same full invite with up to four guests. The laptop owner occupies the fifth seat.

### People and group calls

* In **People**, choose **Make co-host** to give a viewer permission to remove regular guests. Use **Revoke co-host** to take that permission back. Only the original owner can remove a co-host, change the movie or manage sharing.
* **Remove** disconnects one viewer and invalidates their invite. Other viewers stay signed in. Use **Copy invite** again for future guests. Anyone who receives the new link and any required passphrase can join an open seat.
* Closing a tab reserves its seat for reconnects. An offline viewer can be removed to make space. **New invite**, **Stop sharing** and switching movies disconnect guests, clear chat and invalidate old invites. To watch again, share the fresh link.
* Each person who clicks **Join call** connects to every other caller. Five callers mean up to four outgoing and four incoming streams per device. Try **Audio only** or leave the call on slower phones. Each viewer still chooses their own movie tracks and volume.

On the watch page, each person selects their preferred language. Choose **Off** for no captions. Volume controls for the movie and the call act independently. Drag the name bar to dock the call at either top corner. On larger screens, use the resize handle to adjust its width. The minus button collapses the picture.

## Choose how to connect

| Setting | When to use it |
| --- | --- |
| Default, `--tunnel cloudflared` | Temporary public HTTPS address through a Cloudflare Quick Tunnel, without creating an account. |
| `--tunnel ngrok` | An installed ngrok v3 agent configured with an authtoken. Use the agent’s own setup guide to store the token. |
| `--tunnel none` | Test two isolated browser contexts on this computer with the generated loopback guest address. |
| `--tunnel none --public-url https://watch.example.org` | A reverse proxy you operate, including a tailnet HTTPS proxy. Forward HTTP and WebSocket traffic exclusively to the guest listener, normally 127.0.0.1:7891. |

Both listeners bind to loopback. A LAN or VPN consumer also needs a proxy or serving feature on the host that can reach the guest port. Set the public origin exactly, including a non-default port. To terminate TLS at the guest listener use `--tls-cert FILE --tls-key FILE` with a certificate trusted by the proxy or browser. The local host screen uses loopback HTTP. A public HTTP origin may play the movie but camera and microphone access requires a secure browser context.

Quick tunnels can change URL after a network outage. Copy the new invite from the host screen. Free providers may throttle sustained video, impose transfer caps or restrict streaming in their terms. Check your provider’s current limits before planning a long screening. A tailnet proxy, a permitted paid tunnel or your own reverse proxy offers alternatives. FILM2GETHER streams the movie through the selected bridge. [Cloudflare Quick Tunnels](https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/) · [ngrok agent setup](https://ngrok.com/docs/agent/)

## Calls and TURN

The browsers try local and public ICE candidates. The defaults use Google and Cloudflare STUN. If both networks restrict peer-to-peer traffic, add TURN credentials. These are delivered to the joined browsers. Use room-scoped or expiring credentials where available. The **Call · relayed** heading indicates an active relay candidate.

Set the following variable before starting FILM2GETHER. Replace the example host and credentials with your provider’s values.

```sh
export FILM2GETHER_ICE_SERVERS='[{"urls":["turns:turn.example.org:5349?transport=tcp"],"username":"room-user","credential":"room-password"}]'
```

In PowerShell use `$env:FILM2GETHER_ICE_SERVERS = '[...]'` with the same JSON.

* **Hosted TURN**. Create an application with a provider such as Open Relay, generate credentials, then copy the returned ICE server entries into the variable. Keep the provider’s management API key on your own computer. Check the remaining relay quota before the screening. [Open Relay setup](https://www.metered.ca/tools/openrelay/)
* **Coturn**. On an Internet-reachable server, install coturn. Configure a realm, long-term authentication, a user credential, a listening port and a restricted relay port range. For TLS, configure a certificate and matching private key. Allow the configured listening and relay ports on that server. If it sits behind NAT, configure its external address. Put those public URLs and the room credential in the variable above. [Coturn example configuration](https://github.com/coturn/coturn/blob/master/examples/etc/turnserver.conf)

## End the screening

Use **Exit FILM2GETHER** in the Windows tray or press Ctrl+C in the host terminal on macOS and Linux. FILM2GETHER stops preparation and its managed tunnel, closes the listeners and removes the temporary package. The original movie stays in your library.


## Changing links

If the tunnel restarts, copy and resend the latest invite. Refreshing the browser alone does not normally change the address. If the same current invite opens on Wi-Fi but fails on mobile data, keep the room running and check the exact browser error. DNS failures occur before the phone connects to FILM2GETHER. A carrier or resolver may be unable to reach the temporary domain.

## Return to a movie

These options and early playback are available in source builds after 2.2.0.

Choose the movie from the host panel and enable **Keep or reuse a prepared copy** before starting. Select the same file and option again to validate and reuse it. The command-line auto-start and unchecked option use temporary storage. On a shared computer others using your OS account may see retained media. The host panel shows the per-user location and estimated space. The 20 GiB store removes older inactive entries first. Only one retained screening can use the store at once.

After validation use Resume or Start over. The room stays paused until the host presses Play. Everyone can control playback after that. Invite guests with a fresh link. Clear progress removes the bookmark independently. Delete prepared copy ends sharing and removes only generated files. A surviving bookmark requires preparation again if the copy was deleted or evicted. A change to tracks, subtitles or source can invalidate reuse.

## Playback and quality options

In builds after 2.2.0, choose a movie in the host panel. Leave early playback off to prepare the full movie before watching. All preparation runs on the host.

* **Start early** is an experimental choice for copy-compatible H.264 movies at least 30 seconds long. It checks after two minutes of movie content or half a short clip, whichever comes first. Slow preparation can require a longer wait. This is a content threshold, not an estimate of elapsed time. The lighter part of the timeline shows prepared media. By default you can seek inside that range. Native HLS viewers should join before preparation or after completion.
* **Allow jumps ahead** appears after **Start early** for compatible movies at least 48 seconds long. Launch the app without a movie argument, choose the file in the host panel and select both options before preparing. Selecting a file from the command line starts full preparation automatically.
* Drag to the time you want and release. Everyone waits while a second local FFmpeg process prepares that section. Press the pause button to cancel, or choose another time. The latest accepted jump wins. Viewers keep their language choices. After a successful jump, a playing room resumes together and a paused room stays paused.
* Allow extra CPU and free disk space for a temporary copy of the remaining movie. The app checks space conservatively. Only the main copy can be saved for tomorrow. If the temporary job cannot safely start, try a point in the prepared range or let the main copy finish. A main preparation error may require retrying with Start early turned off.
* Guests watch at the prepared resolution. Each guest consumes host upload and possibly metered mobile data. The estimate excludes call traffic, retries and protocol overhead.

While keeping a copy, **Keep finishing locally** ends sharing and leaves the job running. Close the tab if desired, but leave the program and laptop running. **Save and stop** ends sharing and stops preparation. Exit the tray app separately. On another day select the same source and options. Only fully validated copies skip FFmpeg. Incomplete progressive jobs can reuse identical split segments on supported disks but still read and process the source from the start.
