package main

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"battbuddy/internal/bluetooth"
	"github.com/egoist/mygo"
	"golang.org/x/sys/windows"
)

// The optional test uses the real Windows renderer, device scan and IPC.
// Run this test alone with BATTBUDDY_UI_TEST=1 in a desktop session.
func TestMain(m *testing.M) {
	if os.Getenv("BATTBUDDY_UI_TEST") != "1" {
		os.Exit(m.Run())
	}
	dir, err := os.MkdirTemp("", "battbuddy-ui-")
	if err != nil {
		panic(err)
	}
	mygo.App.SetPath(mygo.PathUserData, dir)
	data := defaults()
	data.Preferences.Alerts = false
	if err := data.save(filepath.Join(dir, "state.json")); err != nil {
		panic(err)
	}
	exit := 1
	mygo.App.WhenReady(func() {
		go func() {
			exit = m.Run()
			mygo.App.Quit()
		}()
	})
	if err := run("BattBuddyTest"); err != nil {
		panic(err)
	}
	_ = os.RemoveAll(dir)
	os.Exit(exit)
}

func TestPanel(t *testing.T) {
	if os.Getenv("BATTBUDDY_UI_TEST") != "1" {
		t.Skip("optional desktop test")
	}
	wait := func(condition func() bool) {
		t.Helper()
		limit := time.Now().Add(10 * time.Second)
		for !condition() {
			if time.Now().After(limit) {
				t.Fatal("window state timed out")
			}
			time.Sleep(60 * time.Millisecond)
		}
	}
	wait(func() bool { return len(mygo.Windows()) == 1 })
	w := mygo.Windows()[0]
	eval := func(js string) any {
		t.Helper()
		v, err := w.Page().Eval(js)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	prefs := mygo.Theme.Preferences()
	wantGlass := windows.RtlGetVersion().BuildNumber >= 22621 && !prefs.ReduceTransparency && !prefs.HighContrast
	check := func(name, selector string) {
		t.Helper()
		wait(func() bool { return eval("return !!document.querySelector('"+selector+"')") == true })
		time.Sleep(200 * time.Millisecond)
		t.Log(name, eval("return [innerWidth,innerHeight,document.body.scrollWidth,document.body.scrollHeight,document.body.innerText]"))
		if eval("return document.body.scrollWidth>innerWidth+1") == true {
			t.Error("panel overflows")
		}
		// CapturePage returns just the WebView layer, before it is composed
		// over DWM. Sample the clear part of the title bar on every page.
		b, err := w.CapturePage()
		if err != nil {
			t.Fatal(err)
		}
		frame, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		width := frame.Bounds().Dx()
		_, _, _, alpha := frame.At(width/2, width*56/424).RGBA()
		if wantGlass && (alpha == 0 || alpha == 65535) || !wantGlass && alpha != 65535 {
			t.Errorf("%s: title bar alpha %d, want glass=%v", name, alpha, wantGlass)
		}
		if dir := os.Getenv("BATTBUDDY_CAPTURES"); dir != "" {
			if err = os.WriteFile(filepath.Join(dir, name+".png"), b, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	wait(w.IsVisible)
	check("panel", "[data-action=refresh]")
	if eval("return !!document.querySelector('[data-action=alerts], [data-action=threshold], [data-action=test]')") == true {
		t.Fatal("reminder controls should only appear in settings")
	}
	if w.Bounds().Width != 318 || w.Page().ZoomFactor() != 0.75 {
		t.Fatalf("unexpected panel size %+v at zoom %v", w.Bounds(), w.Page().ZoomFactor())
	}
	t.Log("scaled window", w.Bounds())
	checkGlass := func(want bool) {
		t.Helper()
		native := hasAcrylic(w)
		glass := eval("return document.querySelector('#surface').classList.contains('glass')")
		t.Logf("Acrylic on HWND: %v, glass in WebView: %v", native, glass)
		if native != want || glass != want {
			t.Fatalf("unexpected panel material, want glass=%v", want)
		}
	}
	checkGlass(wantGlass)
	if eval("return !!document.querySelector('.device')") == true {
		eval("document.querySelector('.device').click()")
		check("detail", ".chart")
		eval("document.querySelector('[data-action=back]').click()")
	}
	eval("document.querySelector('[data-action=settings]').click()")
	check("settings", ".choices")
	if eval(`return document.querySelectorAll('[data-action=alerts]').length === 1 &&
		document.querySelectorAll('[data-action=threshold]').length === 5 &&
		!!document.querySelector('[data-action=test]')`) != true {
		t.Fatal("missing reminder controls in settings")
	}
	if os.Getenv("BATTBUDDY_NOTIFY_TEST") == "1" {
		eval("document.querySelector('[data-action=test]').click()")
		wait(func() bool {
			return eval("return document.querySelector('#toast')?.textContent==='已发送测试通知'") == true
		})
		t.Log("Windows accepted the test notification")
	}
	eval("document.querySelector('[data-value=\"25\"]').click()")
	wait(func() bool {
		return eval("return document.querySelector('[data-value=\"25\"]').ariaPressed==='true'") == true
	})
	eval("document.querySelector('[data-action=close]').click()")
	wait(func() bool { return !w.IsVisible() })
	time.Sleep(450 * time.Millisecond)
	t.Log("WebView suspended:", w.Page().IsSuspended())
	w.Show()
	wait(w.IsVisible)
	check("reopen", "[data-action=refresh]")

	if eval("return getComputedStyle(document.querySelector('.brand')).getPropertyValue('--app-region').trim()") != "drag" ||
		eval("return getComputedStyle(document.querySelector('.round')).getPropertyValue('--app-region').trim()") != "no-drag" {
		t.Fatal("title or button drag region is missing")
	}
	// Drive WebView2's real caption bridge, then intercept its request at
	// our HWND before Windows can capture the user's physical mouse.
	var captionDrags atomic.Int32
	probe := windows.NewCallback(func(hwnd, msg, wp, lp, id, ref uintptr) uintptr {
		if msg == 0x00a1 && wp == 2 { // WM_NCLBUTTONDOWN, HTCAPTION
			captionDrags.Add(1)
			return 0
		}
		result, _, _ := nextMessage.Call(hwnd, msg, wp, lp)
		return result
	})
	mygo.RunOnMain(func() { subclass.Call(w.NativeHandle(), probe, 2, 0) })
	eval(`for (const sel of ['header [data-action="settings"] svg','.brand']) {
		document.querySelector(sel).dispatchEvent(new MouseEvent('mousedown',{button:0,bubbles:true,cancelable:true}))
	}`)
	wait(func() bool { return captionDrags.Load() > 0 })
	mygo.RunOnMain(func() { removeSubclass.Call(w.NativeHandle(), probe, 2) })
	if captionDrags.Load() != 1 {
		t.Fatal("a header button started a drag")
	}
	t.Log("native caption request received from the title area")
	// Deliver the same move-loop notifications as a caption drag without
	// taking over the desktop cursor. Test the side away from the pointer.
	send := user32.NewProc("SendMessageW")
	drag := func(x, y int) {
		mygo.RunOnMain(func() {
			hwnd := w.NativeHandle()
			send.Call(hwnd, enterSizeMove, 0, 0)
			w.SetPosition(x, y)
			send.Call(hwnd, exitSizeMove, 0, 0)
		})
	}
	area := mygo.Screen.PrimaryDisplay().WorkArea
	b := w.Bounds()
	edge, x := "left", area.X
	if mygo.Screen.CursorScreenPoint().X < area.X+area.Width/2 {
		edge, x = "right", area.X+area.Width-b.Width
	}
	if area.Width < 2*b.Width+32 {
		t.Skip("requires room for edge test away from cursor")
	}
	offset := 8
	if edge == "right" {
		offset = -8
	}
	// Stretch the first exit well past the former 190ms cutoff. The OS
	// window must stay visible until this particular transition finishes.
	eval(`const panel = document.getElementById("panel");
		const style = document.createElement("style");
		style.id = "slow-exit";
		style.textContent = "#surface.rolled #panel { transition-duration: 420ms; }";
		document.head.append(style);
		window.exitCompleted = matchMedia("(prefers-reduced-motion: reduce)").matches;
		panel.addEventListener("transitionend", function done(e) {
			if (e.target !== panel || e.propertyName !== "transform") return;
			window.exitCompleted = !document.hidden && e.elapsedTime >= 0.4;
			panel.removeEventListener("transitionend", done);
		})`)
	drag(x+offset, area.Y+max(30, (area.Height-b.Height)/2))
	if got := w.Bounds().X; got != x {
		t.Fatalf("snap to %s failed, got %d, expected %d", edge, got, x)
	}
	wait(func() bool {
		return eval("return document.getElementById('surface').classList.contains('rolled')") == true
	})
	// WebView captures exclude the DWM shadow. Check the actual host while
	// it is sliding: even DisableShadow keeps a caption with a fixed radius.
	const wsPopup, wsCaption = 0x80000000, 0x00c00000
	style, _, _ := user32.NewProc("GetWindowLongW").Call(w.NativeHandle(), ^uintptr(15)) // GWL_STYLE
	if style&(wsPopup|wsCaption) != wsPopup || w.HasShadow() || w.CornerRadius() != 0 || hasAcrylic(w) {
		t.Fatalf("stationary frame during slide, window style %#x", style)
	}
	if !prefs.ReduceMotion && !w.IsVisible() {
		t.Fatal("missed the sliding window before hide")
	}
	t.Logf("sliding without native frame or material, window style %#x", style)
	wait(func() bool { return !w.IsVisible() })
	if eval("document.getElementById('slow-exit').remove(); return window.exitCompleted") != true {
		t.Fatal("main window disappeared before the slide completed")
	}
	checkGlass(false)
	var rail *mygo.Window
	for _, candidate := range mygo.Windows() {
		if candidate != w && candidate.IsVisible() {
			rail = candidate
		}
	}
	if rail == nil || rail.Page() != nil || rail.Bounds() != railBounds(w.Bounds(), edge) {
		t.Fatal("no standalone native edge rail")
	}
	t.Log("rolled main window visible", w.IsVisible(), "rail", rail.Bounds())
	if dir := os.Getenv("BATTBUDDY_CAPTURES"); dir != "" {
		b, err := rail.CapturePage()
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, "native-rail.png"), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	// MyGo delivers mouse events to the content child of the native rail.
	childClass, _ := windows.UTF16PtrFromString("MyGoSurface")
	child, _, _ := user32.NewProc("FindWindowExW").Call(rail.NativeHandle(), 0, uintptr(unsafe.Pointer(childClass)), 0)
	if child == 0 {
		t.Fatal("rail has no interactive surface")
	}
	// Ignore OS leave messages during the simulated hover. The user's
	// actual pointer is elsewhere and should stay there.
	hold := windows.NewCallback(func(hwnd, msg, wp, lp, id, ref uintptr) uintptr {
		if msg == 0x02a3 { // WM_MOUSELEAVE
			return 0
		}
		r, _, _ := nextMessage.Call(hwnd, msg, wp, lp)
		return r
	})
	mygo.RunOnMain(func() {
		subclass.Call(child, hold, 3, 0)
		send.Call(child, 0x0200, 0, 2|2<<16) // WM_MOUSEMOVE
	})
	expanded := func() bool {
		return w.IsVisible() && !rail.IsVisible() && w.HasShadow() &&
			eval("return !document.getElementById('panel').inert && !document.querySelector('#surface.revealing')") == true
	}
	wait(expanded)
	mygo.RunOnMain(func() {
		removeSubclass.Call(child, hold, 3)
		send.Call(child, 0x02a3, 0, 0)
	})
	checkGlass(wantGlass)
	// After a second roll the same strip can be clicked to reopen.
	wait(func() bool { return !w.IsVisible() && rail.IsVisible() })
	mygo.RunOnMain(func() {
		send.Call(child, 0x0201, 1, 2|100<<16) // WM_LBUTTONDOWN
		send.Call(child, 0x0202, 0, 2|100<<16) // WM_LBUTTONUP
	})
	wait(expanded)
	checkGlass(wantGlass)
	eval("document.querySelector('[data-action=settings]').click()")
	wait(func() bool { return eval("return !!document.querySelector('[data-action=reset-position]')") == true })
	eval("document.querySelector('[data-action=auto-hide]').click()")
	wait(func() bool {
		return eval("return document.querySelector('[data-action=auto-hide]').getAttribute('aria-checked')==='false'") == true
	})
	time.Sleep(800 * time.Millisecond)
	if eval("return document.getElementById('panel').inert") == true {
		t.Fatal("disabled auto-hide still rolled up")
	}
	drag(area.X+area.Width/3, area.Y+area.Height-w.Bounds().Height-4)
	wait(func() bool { return eval("return document.getElementById('surface').dataset.edge==='bottom'") == true })
	eval("document.querySelector('[data-action=back]').click()")
	wait(func() bool { return w.Bounds().Height == b.Height })
	if r := w.Bounds(); r.Y+r.Height != area.Y+area.Height {
		t.Fatalf("lost bottom after resize %+v", r)
	}
	checkDeviceGrid(t, w, area, eval, wait)
	drag(area.X+80, area.Y+70)
	wait(func() bool { return eval("return document.getElementById('surface').dataset.edge===''") == true })
	eval("document.querySelector('[data-action=settings]').click()")
	wait(func() bool { return eval("return !!document.querySelector('[data-action=reset-position]')") == true })
	eval("document.querySelector('[data-action=reset-position]').click()")
	wait(func() bool { return eval("return !document.querySelector('[data-action=reset-position]')") == true })
}

// Deliver synthetic scans to the bottom-docked panel without writing history.
func checkDeviceGrid(t *testing.T, w *mygo.Window, area mygo.Rectangle, eval func(string) any, wait func(func() bool)) {
	t.Helper()
	width := w.Bounds().Width
	view := Snapshot{Preferences: defaults().Preferences, History: map[string][]Reading{}}
	devices := make([]bluetooth.Device, 10)
	for i := range devices {
		level := 90 - i*7
		devices[i] = bluetooth.Device{
			ID: fmt.Sprint(i), Name: fmt.Sprintf("测试设备 %d", i+1),
			State: "connected", Kind: "mouse", Level: &level,
		}
	}
	heights := map[int]int{}
	for _, count := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 6, 2} {
		view.Devices = devices[:count]
		if err := updates.Emit(w, view); err != nil {
			t.Fatal(err)
		}
		// FitContent rounds up to DIPs, then Windows rounds to physical
		// pixels. At 125% scale a 355px panel can have a 357px viewport.
		wait(func() bool {
			return eval(fmt.Sprintf(`return document.querySelectorAll('.device').length === %d &&
				Math.abs(document.querySelector('#panel').offsetHeight - innerHeight) <= 2`, count)) == true
		})
		r := w.Bounds()
		rows := min((count+1)/2, 3)
		t.Logf("%d devices, %d rows, %d x %d", count, rows, r.Width, r.Height)
		if r.Width != width || r.Y+r.Height != area.Y+area.Height || r.Y < area.Y {
			t.Fatalf("lost bounds on device update %+v", r)
		}
		if h, ok := heights[rows]; ok && h != r.Height {
			t.Fatalf("unexpected height change for %d rows: %d -> %d", rows, h, r.Height)
		}
		heights[rows] = r.Height
		if eval(`const g = document.querySelector('.devices'), cards = g.children;
			const rows = Math.min(3, Math.ceil(cards.length / 2));
			const gap = parseFloat(getComputedStyle(g).rowGap);
			const stride = cards[0].getBoundingClientRect().height + gap;
			return Math.abs(g.clientHeight - (stride * rows - gap)) < 1 &&
				(g.scrollHeight > g.clientHeight) === (cards.length > 6) &&
				(g.offsetWidth > g.clientWidth) === (cards.length > 6) &&
				document.body.scrollHeight <= innerHeight + 1`) != true {
			t.Fatalf("wrong scroll region with %d devices", count)
		}
		if count == 10 {
			eval("const g=document.querySelector('.devices'); g.scrollTop=g.scrollHeight; g.lastElementChild.click()")
			wait(func() bool { return eval("return !!document.querySelector('.detail')") == true })
			eval("document.querySelector('[data-action=back]').click()")
			wait(func() bool {
				return eval("const g=document.querySelector('.devices'); return !!g && g.scrollTop>0 && g.scrollHeight-g.clientHeight-g.scrollTop<1") == true
			})
		}
	}
	if !(heights[1] < heights[2] && heights[2] < heights[3]) {
		t.Fatalf("rows did not grow the panel: %v", heights)
	}
}
