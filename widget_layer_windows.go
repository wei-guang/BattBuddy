package main

import (
	"log"

	"golang.org/x/sys/windows"
)

var (
	setWindowPos        = user32.NewProc("SetWindowPos")
	getWindow           = user32.NewProc("GetWindow")
	getShellWindow      = user32.NewProc("GetShellWindow")
	getForegroundWindow = user32.NewProc("GetForegroundWindow")
	getWindowLong       = user32.NewProc("GetWindowLongW")
	setWindowLong       = user32.NewProc("SetWindowLongW")
	setWinEventHook     = user32.NewProc("SetWinEventHook")
	unhookWinEvent      = user32.NewProc("UnhookWinEvent")
)

func hideFromSwitcher(hwnd uintptr) {
	const toolWindow = 0x80
	const exStyle = ^uintptr(19) // GWL_EXSTYLE
	style, _, _ := getWindowLong.Call(hwnd, exStyle)
	setWindowLong.Call(hwnd, exStyle, style|toolWindow)
}

// Show Desktop can raise Explorer's desktop over even non-minimizable
// windows. Only reposition our own window, without parenting it to Explorer.
type desktopLayer struct {
	hwnd, callback, hook uintptr
	aboveShell           bool
}

func (l *desktopLayer) start(hwnd uintptr) {
	l.hwnd = hwnd
	if l.callback == 0 {
		// Out-of-context delivery runs on the registering UI thread.
		l.callback = windows.NewCallback(func(hook, event, foreground, object, child, thread, timestamp uintptr) uintptr {
			if hook == l.hook && (l.aboveShell || isShell(foreground)) {
				l.place()
			}
			return 0
		})
	}
	const eventSystemForeground = 3
	const outOfContext = 0
	hook, _, err := setWinEventHook.Call(eventSystemForeground, eventSystemForeground, 0, l.callback, 0, 0, outOfContext)
	l.hook = hook
	if hook == 0 {
		log.Print(err)
	}
}

func (l *desktopLayer) stop() {
	if l.hook != 0 {
		unhookWinEvent.Call(l.hook)
		l.hook = 0
	}
}

func isShell(hwnd uintptr) bool {
	shell, _, _ := getShellWindow.Call()
	return hwnd != 0 && hwnd == shell
}

func (l *desktopLayer) place() {
	const hwndBottom, hwndTop = 1, 0
	const gwHwndPrev = 3
	const wsExTopmost = 8
	const noSize, noMove, noActivate = 1, 2, 0x10
	after := uintptr(hwndBottom)
	fg, _, _ := getForegroundWindow.Call()
	l.aboveShell = isShell(fg)
	if l.aboveShell {
		// Insert just in front of the desktop, behind any other apps.
		after, _, _ = getWindow.Call(fg, gwHwndPrev)
		if after == l.hwnd {
			return
		}
		if after != 0 {
			style, _, _ := getWindowLong.Call(after, ^uintptr(19)) // GWL_EXSTYLE
			if style&wsExTopmost != 0 {
				after = hwndTop // Never inherit a topmost window's band.
			}
		}
	}
	if ok, _, err := setWindowPos.Call(l.hwnd, after, 0, 0, 0, 0, noSize|noMove|noActivate); ok == 0 {
		log.Print(err)
	}
}
