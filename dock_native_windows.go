package main

import (
	"errors"
	"unsafe"

	"github.com/egoist/mygo"
	"golang.org/x/sys/windows"
)

var (
	controls              = windows.NewLazySystemDLL("comctl32.dll")
	subclass              = controls.NewProc("SetWindowSubclass")
	removeSubclass        = controls.NewProc("RemoveWindowSubclass")
	nextMessage           = controls.NewProc("DefSubclassProc")
	user32                = windows.NewLazySystemDLL("user32.dll")
	getAsyncKeyState      = user32.NewProc("GetAsyncKeyState")
	dwmGetWindowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
)

// Keep the page opaque when the desktop can't provide the blur. Query
// our actual HWND, including after a rail has been expanded again.
func hasAcrylic(w *mygo.Window) bool {
	prefs := mygo.Theme.Preferences()
	if prefs.ReduceTransparency || prefs.HighContrast {
		return false
	}
	const dwmwaSystemBackdropType = 38
	const dwmsbtTransientWindow = 3
	var backdrop int32
	hr, _, _ := dwmGetWindowAttribute.Call(w.NativeHandle(), dwmwaSystemBackdropType,
		uintptr(unsafe.Pointer(&backdrop)), unsafe.Sizeof(backdrop))
	return hr == 0 && backdrop == dwmsbtTransientWindow
}

const (
	enterSizeMove = 0x0231
	exitSizeMove  = 0x0232
	ncDestroy     = 0x0082
)

// The native caption drag runs Windows' modal move loop. Only its start and
// end count as a drag, never the fit-to-content or display-change callbacks.
// Installed once per window on the UI thread.
func watchDrag(w *mygo.Window, begin, end func()) error {
	var callback uintptr
	callback = windows.NewCallback(func(hwnd, msg, wp, lp, id, ref uintptr) uintptr {
		switch msg {
		case enterSizeMove:
			begin()
		case exitSizeMove:
			end()
		case ncDestroy:
			removeSubclass.Call(hwnd, callback, id)
		}
		result, _, _ := nextMessage.Call(hwnd, msg, wp, lp)
		return result
	})
	ok, _, _ := subclass.Call(w.NativeHandle(), callback, 1, 0)
	if ok == 0 {
		return errors.New("无法识别窗口拖动")
	}
	return nil
}

func mouseDown() bool {
	for _, key := range []uintptr{1, 2, 4} {
		value, _, _ := getAsyncKeyState.Call(key)
		if value&0x8000 != 0 {
			return true
		}
	}
	return false
}
