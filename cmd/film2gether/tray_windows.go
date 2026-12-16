package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var user = windows.NewLazySystemDLL("user32.dll")
var shell = windows.NewLazySystemDLL("shell32.dll")
var notify = shell.NewProc("Shell_NotifyIconW")
var postMessage = user.NewProc("PostMessageW")
var showWindow = user.NewProc("ShowWindow")
var windowProc = windows.NewCallback(dispatch)
var current *tray // accessed only by the window thread

const (
	trayEvent = 0x8001 + iota
	updateWindow
	quitWindow
)

type windowClass struct {
	style                              uint32
	callback                           uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
}
type point struct{ x, y int32 }
type message struct {
	hwnd    uintptr
	id      uint32
	w, l    uintptr
	time    uint32
	pos     point
	private uint32
}
type notification struct {
	size                uint32
	hwnd                uintptr
	id, flags, callback uint32
	icon                uintptr
	tip                 [128]uint16
	state, mask         uint32
	info                [256]uint16
	version             uint32
	title               [64]uint16
	infoFlags           uint32
	guid                windows.GUID
	balloon             uintptr
}
type tray struct {
	event                        windows.Handle
	stop                         context.CancelFunc
	done                         chan struct{}
	hwnd, label, button, restart uintptr
	icon                         notification
	added                        bool
	mu                           sync.Mutex
	text, url                    string
	stopShare                    func()
}

func newTray(event windows.Handle, stop context.CancelFunc) (*tray, error) {
	t := &tray{event: event, stop: stop, done: make(chan struct{})}
	started := make(chan error, 1)
	go t.loop(started)
	return t, <-started
}
func (t *tray) close() {
	postMessage.Call(t.hwnd, quitWindow, 0, 0)
	<-t.done
}
func (t *tray) progress(s string) {
	t.mu.Lock()
	t.text = s
	t.mu.Unlock()
	postMessage.Call(t.hwnd, updateWindow, 0, 0)
}
func (t *tray) ready(url string, stopShare func()) {
	t.mu.Lock()
	t.url, t.stopShare = url, stopShare
	t.mu.Unlock()
	postMessage.Call(t.hwnd, updateWindow, 1, 0)
}
func (t *tray) loop(started chan<- error) {
	runtime.LockOSThread()
	defer close(t.done)
	current = t
	exe, _ := os.Executable()
	icon, _, _ := shell.NewProc("ExtractIconW").Call(0, uintptr(unsafe.Pointer(wide(exe))), 0)
	if icon <= 1 {
		icon, _, _ = user.NewProc("LoadIconW").Call(0, 32512)
	}
	cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
	instance, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	class := windowClass{callback: windowProc, instance: instance, icon: icon, cursor: cursor, background: 16, name: wide("FILM2GETHERTrayWindow")}
	atom, _, err := user.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&class)))
	if atom == 0 {
		started <- fmt.Errorf("Cannot register the desktop window: %w", err)
		return
	}
	create := user.NewProc("CreateWindowExW")
	width, _, _ := user.NewProc("GetSystemMetrics").Call(0)
	height, _, _ := user.NewProc("GetSystemMetrics").Call(1)
	hwnd, _, err := create.Call(0, atom, uintptr(unsafe.Pointer(wide("FILM2GETHER "+version))), 0x00c80000, (width-460)/2, (height-148)/2, 460, 148, 0, 0, instance, 0)
	if hwnd == 0 {
		started <- fmt.Errorf("Cannot create the desktop window: %w", err)
		return
	}
	t.hwnd = hwnd
	t.label, _, _ = create.Call(0, uintptr(unsafe.Pointer(wide("STATIC"))), uintptr(unsafe.Pointer(wide("Starting FILM2GETHER…"))), 0x50000001, 6, 22, 430, 40, hwnd, 0, instance, 0)
	t.button, _, _ = create.Call(0, uintptr(unsafe.Pointer(wide("BUTTON"))), uintptr(unsafe.Pointer(wide("Open FILM2GETHER"))), 0x40010000, 132, 62, 180, 32, hwnd, 1, instance, 0)
	t.icon = notification{size: uint32(unsafe.Sizeof(t.icon)), hwnd: hwnd, id: 1, flags: 7, callback: trayEvent, icon: icon}
	tip, _ := windows.UTF16FromString("FILM2GETHER " + version + " • Right-click for options")
	copy(t.icon.tip[:], tip)
	t.restart, _, _ = user.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	user.NewProc("SetTimer").Call(hwnd, 1, 400, 0)
	started <- nil
	var msg message
	for {
		r, _, _ := user.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		user.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&msg)))
		user.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&msg)))
	}
	if t.added {
		notify.Call(2, uintptr(unsafe.Pointer(&t.icon)))
	}
	user.NewProc("DestroyWindow").Call(hwnd)
	t.stop()
}
func (t *tray) menu(url string, stopShare func()) {
	menu, _, _ := user.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	defer user.NewProc("DestroyMenu").Call(menu)
	appendItem := user.NewProc("AppendMenuW")
	appendItem.Call(menu, 0, 1, uintptr(unsafe.Pointer(wide("Open FILM2GETHER"))))
	appendItem.Call(menu, 0, 2, uintptr(unsafe.Pointer(wide("Stop sharing"))))
	appendItem.Call(menu, 0x800, 0, 0)
	appendItem.Call(menu, 0, 3, uintptr(unsafe.Pointer(wide("Exit FILM2GETHER"))))
	var p point
	user.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p)))
	user.NewProc("SetForegroundWindow").Call(t.hwnd)
	choice, _, _ := user.NewProc("TrackPopupMenu").Call(menu, 0x102, uintptr(p.x), uintptr(p.y), 0, t.hwnd, 0)
	postMessage.Call(t.hwnd, 0, 0, 0)
	switch choice {
	case 1:
		go openRoom(url)
	case 2:
		go stopShare()
	case 3:
		t.stop()
	}
}
func dispatch(hwnd, id, w, l uintptr) uintptr {
	t := current
	if id == 0x10 || id == 0x16 && w != 0 {
		t.stop()
		return 0
	} // WM_CLOSE or session ending
	if id == quitWindow {
		user.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	if id == updateWindow || id == trayEvent || id == 0x111 || id == 0x113 || id == t.restart && id != 0 {
		t.mu.Lock()
		url, text, stopShare := t.url, t.text, t.stopShare
		t.mu.Unlock()
		switch id {
		case 0x113: // WM_TIMER, including relaunch from a second process
			if result, err := windows.WaitForSingleObject(t.event, 0); err == nil && result == 0 {
				if url != "" {
					go openRoom(url)
				} else {
					user.NewProc("SetForegroundWindow").Call(hwnd)
				}
			}
		case 0x111:
			if w == 1 && url != "" {
				go openRoom(url)
			}
		case trayEvent:
			if url != "" {
				if l == 0x202 {
					go openRoom(url)
				}
				if l == 0x205 {
					t.menu(url, stopShare)
				}
			}
		case updateWindow, t.restart:
			if url == "" {
				user.NewProc("SetWindowTextW").Call(t.label, uintptr(unsafe.Pointer(wide(text))))
				showWindow.Call(hwnd, 5)
			} else {
				if id == t.restart {
					t.added = false
				}
				if !t.added {
					ok, _, _ := notify.Call(0, uintptr(unsafe.Pointer(&t.icon)))
					t.added = ok != 0
				}
				if t.added {
					showWindow.Call(hwnd, 0)
				} else {
					user.NewProc("SetWindowTextW").Call(t.label, uintptr(unsafe.Pointer(wide("FILM2GETHER is running. Close this window to exit."))))
					showWindow.Call(t.button, 5)
					showWindow.Call(hwnd, 5)
				}
				if id == updateWindow && w == 1 {
					go openRoom(url)
				}
			}
		}
		return 0
	}
	result, _, _ := user.NewProc("DefWindowProcW").Call(hwnd, id, w, l)
	return result
}
