package main

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"battbuddy/internal/bluetooth"
	"github.com/egoist/mygo"
	"golang.org/x/sys/windows"
)

func TestWidgetDevices(t *testing.T) {
	scan := []bluetooth.Device{
		{ID: "offline", State: "offline"},
		sample("mouse", "mouse", 0),
		{ID: "unknown", State: "unknown"},
		{ID: "keyboard", State: "connected"},
	}
	got := widgetDevices(scan)
	if len(got) != 2 || got[0].ID != "mouse" || got[1].ID != "keyboard" {
		t.Fatalf("incorrect widget devices: %+v", got)
	}
	if scan[0].ID != "offline" || scan[1].ID != "mouse" {
		t.Fatal("widget filtering changed the main panel list")
	}
	if len(widgetDevices(scan[:1])) != 0 {
		t.Fatal("disconnected device left in widget")
	}
}

func TestWidgetSize(t *testing.T) {
	for n, width := range []int{226, 144, 226, 318, 226, 318, 318, 318, 318, 318, 318} {
		r := widgetSize(n)
		if r.Width != width || (n <= 3 && r.Height != 146) || (n > 3 && r.Height != 276) {
			t.Errorf("%d devices: %+v", n, r)
		}
	}
}

// Run in its own temporary MyGo session, just like TestPanel.
func TestDesktopWidget(t *testing.T) {
	if os.Getenv("BATTBUDDY_UI_TEST") != "1" {
		t.Skip("optional desktop test")
	}
	wait := func(name string, fn func() bool) {
		t.Helper()
		end := time.Now().Add(6 * time.Second)
		for !fn() {
			if time.Now().After(end) {
				t.Fatal("timed out waiting for", name)
			}
			time.Sleep(35 * time.Millisecond)
		}
	}
	wait("panel", func() bool { return len(mygo.Windows()) == 1 && mygo.Windows()[0].IsVisible() })
	p := mygo.Windows()[0]
	eval := func(w *mygo.Window, js string) any {
		t.Helper()
		result, err := w.Page().Eval(js)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	openSettings := func() {
		wait("settings button", func() bool { return eval(p, "return !!document.querySelector('[data-action=settings]')") == true })
		eval(p, "document.querySelector('[data-action=settings]').click()")
		wait("widget toggle", func() bool { return eval(p, "return !!document.querySelector('[data-action=widget]')") == true })
	}
	toggle := func() { eval(p, "document.querySelector('[data-action=widget]').click()") }
	openSettings()
	toggle()
	var w *mygo.Window
	wait("desktop widget", func() bool {
		for _, candidate := range mygo.Windows() {
			if candidate != p && candidate.IsVisible() {
				w = candidate
				return true
			}
		}
		return false
	})
	wait("device data", func() bool { return eval(w, "return !!document.querySelector('.battery-item')") == true })
	time.Sleep(200 * time.Millisecond)
	assertDesktop := func() {
		t.Helper()
		if !p.IsAlwaysOnTop() {
			t.Fatal("lowering the widget also lowered the tray panel")
		}
		style, _, _ := user32.NewProc("GetWindowLongW").Call(w.NativeHandle(), ^uintptr(19))
		const noActivate, toolWindow = 0x08000000, 0x80
		if w.IsAlwaysOnTop() || w.IsFocused() || style&(noActivate|toolWindow) != noActivate|toolWindow {
			t.Fatalf("expected inactive desktop tool window, exstyle %#x", style)
		}
	}
	assertDesktop()
	t.Log("widget", w.Bounds(), eval(w, "return [innerWidth,innerHeight,document.body.innerText]"))
	if dir := os.Getenv("BATTBUDDY_CAPTURES"); dir != "" {
		for name, win := range map[string]*mygo.Window{"desktop-widget": w, "widget-settings": p} {
			img, err := win.CapturePage()
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name+".png"), img, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := load(filepath.Join(dir, "state.json"))
	if err != nil || !saved.Preferences.DesktopWidget {
		t.Fatal("widget setting not persisted", err)
	}
	p.Hide()
	if !w.IsVisible() {
		t.Fatal("widget hidden with panel")
	}
	// Check MyGo's drag bridge without capturing the physical mouse.
	var drags atomic.Int32
	probe := windows.NewCallback(func(hwnd, msg, wp, lp, id, ref uintptr) uintptr {
		if msg == 0x00a1 && wp == 2 {
			drags.Add(1)
			return 0
		}
		r, _, _ := nextMessage.Call(hwnd, msg, wp, lp)
		return r
	})
	mygo.RunOnMain(func() { subclass.Call(w.NativeHandle(), probe, 2, 0) })
	eval(w, `document.querySelector(".battery-item svg").dispatchEvent(new MouseEvent("mousedown",{button:0,bubbles:true,cancelable:true}))`)
	wait("caption drag", func() bool { return drags.Load() > 0 })
	area := mygo.Screen.PrimaryDisplay().WorkArea
	send := user32.NewProc("SendMessageW")
	mygo.RunOnMain(func() {
		removeSubclass.Call(w.NativeHandle(), probe, 2)
		send.Call(w.NativeHandle(), enterSizeMove, 0, 0)
		w.SetPosition(area.X+132, area.Y+92)
		send.Call(w.NativeHandle(), exitSizeMove, 0, 0)
	})
	moved := w.Bounds()
	placed, err := readPlacement(filepath.Join(dir, "widget.json"))
	if err != nil || placed.Display == "" || placed.X != moved.X-area.X || placed.Y != moved.Y-area.Y {
		t.Fatal("widget position not saved", placed, err)
	}
	assertDesktop()
	// Force another real scan while the main WebView is hidden.
	eval(w, "document.querySelector('.battery-item strong').textContent='pending';window.mygo.call('Buddy.Refresh')")
	wait("background update", func() bool { return eval(w, "return !document.body.innerText.includes('pending')") == true })
	if p.IsVisible() {
		t.Fatal("widget refresh reopened the main panel")
	}
	p.Show()
	openSettings()
	toggle()
	wait("disabled", func() bool { return !w.IsVisible() })
	time.Sleep(250 * time.Millisecond)
	toggle()
	wait("re-enabled", func() bool { return w.IsVisible() && !w.Page().IsSuspended() })
	if w.Bounds() != moved {
		t.Fatal("lost position", w.Bounds(), moved)
	}
	assertDesktop()
	t.Log("restored", moved)
}
