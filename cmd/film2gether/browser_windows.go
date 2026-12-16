package main

import (
	"context"
	"errors"
	"film2gether/internal/proc"
	"film2gether/internal/setup"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

func init() {
	startDesktop = launchWindows
	reportError = func(err error) { dialog("FILM2GETHER could not start.\n\n"+err.Error(), windows.MB_ICONERROR) }
}
func wide(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(s)
	return p
}
func dialog(text string, flags uint32) int32 {
	result, _ := windows.MessageBox(0, wide(text), wide("FILM2GETHER "+version), flags|windows.MB_SETFOREGROUND)
	return result
}
func openRoom(url string) {
	for {
		if err := windows.ShellExecute(0, nil, wide(url), nil, nil, windows.SW_SHOWNORMAL); err == nil {
			return
		}
		if dialog("Windows could not open the browser. Choose a default browser in Windows Settings and click Retry.\n\nYou can also open "+url, windows.MB_RETRYCANCEL|windows.MB_ICONWARNING) != 4 {
			return
		}
	}
}

func launchWindows(ctx context.Context, stop context.CancelFunc, provider string) (*desktop, error) {
	// An auto-reset event acts as both the single-instance guard and activation signal.
	event, err := windows.CreateEvent(nil, 0, 0, wide(`Local\FILM2GETHER.Cinema.Activate`))
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		defer windows.CloseHandle(event)
		return nil, windows.SetEvent(event)
	}
	if err != nil {
		return nil, err
	}
	// Reserve the legacy signal too so either launch order prevents duplicates.
	legacy, err := windows.CreateEvent(nil, 0, 0, wide("Local\\Cinelink.Cinema.Activate"))
	if err != nil {
		windows.CloseHandle(event)
		if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
			windows.CloseHandle(legacy)
			return nil, errors.New("Exit Cinelink from the tray before starting FILM2GETHER.")
		}
		return nil, err
	}
	tray, err := newTray(event, stop)
	if err != nil {
		windows.CloseHandle(legacy)
		windows.CloseHandle(event)
		return nil, err
	}
	d := &desktop{close: func() { tray.close(); windows.CloseHandle(legacy); windows.CloseHandle(event) }, ready: tray.ready}
	if err = ensureTools(ctx, tray, provider); err != nil {
		d.close()
		if errors.Is(err, context.Canceled) {
			return nil, nil
		}
		return nil, err
	}
	return d, nil
}

func available(ctx context.Context, b setup.Bundle) bool {
	for _, f := range b.Files {
		path, err := exec.LookPath(f.Name)
		if err != nil || !filepath.IsAbs(path) {
			return false
		}
		version := "-version"
		if f.Name == "cloudflared.exe" {
			version = "--version"
		}
		check, cancel := context.WithTimeout(ctx, 8*time.Second)
		err = proc.Run(check, "", path, []string{version}, false, nil, nil)
		cancel()
		if err != nil {
			return false
		}
	}
	return true
}

func enable(ctx context.Context, b setup.Bundle, root string) bool {
	if !b.Valid(root) {
		return false
	}
	before := os.Getenv("PATH")
	if os.Setenv("PATH", b.Dir(root)+";"+before) != nil {
		return false
	}
	if available(ctx, b) {
		return true
	}
	os.Setenv("PATH", before)
	return false
}

func ensureTools(ctx context.Context, t *tray, provider string) error {
	// Avoid implicit current-directory lookup when launched from a movie folder.
	os.Setenv("NoDefaultCurrentDirectoryInExePath", "1")
	data, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return err
	}
	root := filepath.Join(data, "FILM2GETHER", "tools")
	bundles := []setup.Bundle{setup.Media}
	if provider == "cloudflared" {
		bundles = append(bundles, setup.Sharing)
	}
	var missing []setup.Bundle
	var names []string
	var size int64
	t.progress("Checking movie and sharing tools…")
	for _, b := range bundles {
		if available(ctx, b) || enable(ctx, b, root) || enable(ctx, b, filepath.Join(data, "Cinelink", "tools")) {
			continue
		}
		missing = append(missing, b)
		names = append(names, b.Name)
		size += b.Size
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if len(missing) == 0 {
		return nil
	}
	prompt := fmt.Sprintf("Download %s (%.0f MB)?\n\nFILM2GETHER will verify the downloads and install them for your account only. Sources: Gyan.dev for media tools and Cloudflare on GitHub for sharing.\n\n%s", strings.Join(names, " and "), float64(size)/1e6, root)
	if missing[0].Version == setup.Media.Version {
		prompt += "\n\nChoose Yes to set up the required media tools or No to exit."
	} else {
		prompt += "\n\nChoose No to watch locally."
	}
	if dialog(prompt, windows.MB_YESNO|windows.MB_ICONINFORMATION) != 6 {
		if missing[0].Version == setup.Media.Version {
			return context.Canceled
		}
		return nil
	}
	for _, b := range missing {
		for {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			required := uint64(b.Size)
			if b.Version == setup.Media.Version {
				required += 230000000
			}
			if free, e := proc.Free(data); e == nil && free < required {
				if b.Version == setup.Sharing.Version {
					dialog("There is not enough disk space for internet sharing. Free 60 MB and reopen FILM2GETHER to enable sharing.", windows.MB_ICONWARNING)
					return nil
				}
				return errors.New("Free at least 400 MB on your Windows drive, then open FILM2GETHER again.")
			}
			t.progress("Connecting to download " + b.Name + "…")
			last := int64(-1)
			err = b.Install(ctx, root, func(n int64) {
				percent := 100 * n / b.Size
				if percent == last {
					return
				}
				last = percent
				if percent >= 100 {
					t.progress("Verifying " + b.Name + "…")
					return
				}
				t.progress(fmt.Sprintf("Downloading %s   %d%%", b.Name, percent))
			})
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err == nil {
				if enable(ctx, b, root) {
					break
				}
				err = errors.New("The tools could not run. Use Windows 10 or 11 x64, or Windows 11 on ARM with x64 support.")
			}
			text := "Could not set up " + b.Name + ".\n\n" + err.Error()
			optional := b.Version == setup.Sharing.Version
			if optional {
				text += "\n\nCancel continues with local playback."
			}
			if dialog(text, windows.MB_RETRYCANCEL|windows.MB_ICONWARNING) != 4 {
				if optional {
					return nil
				}
				return context.Canceled
			}
		}
	}
	return nil
}
