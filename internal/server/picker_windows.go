package server

import (
	"fmt"
	"runtime"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// OPENFILENAMEW from the Windows SDK (commdlg.h).
type openFileName struct {
	size                         uint32
	owner, instance              uintptr
	filter, customFilter         *uint16
	maxCustomFilter, filterIndex uint32
	file                         *uint16
	maxFile                      uint32
	fileTitle                    *uint16
	maxFileTitle                 uint32
	initialDir, title            *uint16
	flags                        uint32
	fileOffset, fileExtension    uint16
	defaultExt                   *uint16
	customData, hook             uintptr
	template                     *uint16
	reserved                     uintptr
	reservedDWORD, flagsEx       uint32
}

func init() { nativePicker = windowsMovie }

func windowsMovie() (string, error) {
	// The common dialog and its extended error belong to the same OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil && err != windows.Errno(1) {
		return "", fmt.Errorf("cannot open the Windows file picker: %w", err)
	}
	defer windows.CoUninitialize()
	dll := windows.NewLazySystemDLL("comdlg32.dll")
	open := dll.NewProc("GetOpenFileNameW")
	extendedError := dll.NewProc("CommDlgExtendedError")
	title, _ := windows.UTF16PtrFromString("Choose a movie for FILM2GETHER")
	filter := utf16.Encode([]rune("Movies\x00*.mkv;*.mp4;*.mov;*.m4v;*.avi;*.webm;*.ts;*.m2ts;*.mpg;*.mpeg\x00\x00"))
	file := make([]uint16, 32768)
	const (
		hideReadOnly    = 0x4
		noChangeDir     = 0x8
		pathMustExist   = 0x800
		fileMustExist   = 0x1000
		explorer        = 0x80000
		dontAddToRecent = 0x02000000
	)
	dialog := openFileName{filter: &filter[0], filterIndex: 1, file: &file[0], maxFile: uint32(len(file)), title: title, flags: hideReadOnly | noChangeDir | pathMustExist | fileMustExist | explorer | dontAddToRecent}
	dialog.size = uint32(unsafe.Sizeof(dialog))
	ok, _, _ := open.Call(uintptr(unsafe.Pointer(&dialog)))
	if ok == 0 {
		code, _, _ := extendedError.Call()
		if code == 0 {
			return "", nil
		}
		return "", fmt.Errorf("Windows file picker error 0x%x", code)
	}
	return windows.UTF16ToString(file), nil
}
