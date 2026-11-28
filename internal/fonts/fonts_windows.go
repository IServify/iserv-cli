//go:build windows

package fonts

import (
	"syscall"
	"unsafe"
)

const (
	hwndBroadcast = 0xFFFF
	wmFontChange  = 0x001D
)

// notifyWindowsFontChange registers newly extracted fonts with GDI for the
// current session and broadcasts WM_FONTCHANGE so terminals can pick them up.
func notifyWindowsFontChange(files []string) {
	gdi32 := syscall.NewLazyDLL("gdi32.dll")
	addFont := gdi32.NewProc("AddFontResourceW")
	added := false
	for _, p := range files {
		ptr, err := syscall.UTF16PtrFromString(p)
		if err != nil {
			continue
		}
		r1, _, _ := addFont.Call(uintptr(unsafe.Pointer(ptr))) // #nosec G103 -- Win32 AddFontResourceW UTF-16 path pointer
		if r1 > 0 {
			added = true
		}
	}
	if added {
		user32 := syscall.NewLazyDLL("user32.dll")
		sendNotify := user32.NewProc("SendNotifyMessageW")
		_, _, _ = sendNotify.Call(hwndBroadcast, wmFontChange, 0, 0)
	}
}
