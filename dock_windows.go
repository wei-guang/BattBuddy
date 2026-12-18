package main

import (
	"log"
	"math"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
)

const (
	panelZoom       = 0.75
	panelWidth      = int(424 * panelZoom)
	pointerInterval = 20 * time.Millisecond
	rollDelay       = 100 * time.Millisecond
)

type DockState struct {
	Edge       string `json:"edge"`
	Rolled     bool   `json:"rolled"`
	Revealing  bool   `json:"revealing"`
	RollID     int    `json:"rollId"`
	AutoHide   bool   `json:"autoHide"`
	Detached   bool   `json:"detached"`
	Glass      bool   `json:"glass"`
	WorkHeight int    `json:"workHeight"`
}

var dockChanged = mygo.NewEvent[DockState]("dock")

// Dock is owned by the MyGo UI thread. IPC handlers dispatch to it too.
type Dock struct {
	buddy                 *Buddy
	window                *mygo.Window
	rail                  *mygo.Window
	path                  string
	place                 placement
	ready, quitting       bool
	dragging, positioning bool
	start                 mygo.Rectangle
	rolled                bool
	rollID                int
	outsideSince          time.Time
	timer                 *time.Timer
	restoreTimer          *time.Timer
	generation            uint64
}

func newDock(s *Buddy, dir string) *Dock {
	path := filepath.Join(dir, "window.json")
	p, err := readPlacement(path)
	if err != nil {
		log.Print(err)
	}
	return &Dock{buddy: s, path: path, place: p}
}

func (d *Dock) attach() {
	s := d.buddy
	s.active.Store(true)
	// Leave CornerRadius unset. MyGo rounds an expanded panel by default.
	// A fixed radius would keep the DWM frame even with SetHasShadow(false).
	w := mygo.NewWindow(mygo.WindowOptions{
		Panel: true, Frameless: true, Transparent: true,
		Vibrancy:      mygo.VibrancyAcrylic,
		DisableResize: true, Hidden: true, UseContentSize: true,
		Width: panelWidth, Height: int(math.Ceil(355 * panelZoom)), FitContent: true,
		MinWidth: panelWidth, MaxWidth: panelWidth, Page: mygo.PageOptions{ZoomFactor: panelZoom},
		URL: "/",
	})
	d.window = w
	if err := watchDrag(w, d.beginDrag, d.endDrag); err != nil {
		log.Print(err)
	}
	w.OnResize(d.position)
	mygo.Screen.OnDisplaysChanged(func() {
		d.position()
		d.announce()
	})
	mygo.Theme.OnUpdated(d.announce)
	w.OnClose(func(e *mygo.CloseEvent) {
		if !d.quitting {
			e.PreventDefault()
			w.Hide()
		}
	})
	w.OnBlur(func() {
		// Keep the original tray behaviour until the user moves the window.
		if d.place.Display == "" && !d.dragging && !d.quitting && !inside(s.tray.Bounds(), mygo.Screen.CursorScreenPoint()) {
			w.Hide()
		}
	})
	w.OnHide(func() {
		s.active.Store(false)
		if d.railVisible() {
			// A roll preserves the current page and list position.
			return
		}
		d.stopTimer()
		d.expand()
		d.finishExpand()
		_ = resetPanel.Emit(w, true)
		w.Page().SetMemoryTarget(mygo.MemoryLow)
		w.Page().Suspend(nil)
	})
	w.OnShow(func() {
		w.Page().SetMemoryTarget(mygo.MemoryNormal)
		s.active.Store(true)
		d.announce()
		d.watchPointer(2 * time.Second)
		go s.Refresh()
	})
	w.OnReadyToShow(func() {
		d.ready = true
		d.position()
		w.Show()
	})
}

func (d *Dock) open() {
	if d.buddy.tray == nil || d.quitting {
		return
	}
	if d.window == nil {
		d.attach()
		return
	}
	if !d.ready {
		return
	}
	if d.rolled {
		d.expand()
		d.window.Focus()
		d.watchPointer(2 * time.Second)
		return
	}
	if !d.window.IsVisible() {
		d.position()
		d.window.Show()
		return
	}
	d.window.Focus()
	d.watchPointer(2 * time.Second)
	go d.buddy.Refresh()
}

func (d *Dock) toggle() {
	if d.window != nil && d.window.IsVisible() && !d.rolled {
		d.window.Hide()
	} else {
		d.open()
	}
}

func (d *Dock) position() {
	if !d.ready || d.positioning || d.dragging || d.quitting {
		return
	}
	d.positioning = true
	defer func() { d.positioning = false }()
	w := d.window
	bounds := w.Bounds()
	var target mygo.Point
	if d.place.Display == "" {
		icon := d.buddy.tray.Bounds()
		display := mygo.Screen.DisplayMatching(icon)
		target = trayPosition(display.WorkArea, bounds, icon)
	} else {
		area := mygo.Screen.PrimaryDisplay().WorkArea
		for _, display := range mygo.Screen.Displays() {
			if display.Label == d.place.Display {
				area = display.WorkArea
				break
			}
		}
		target = d.place.position(area, bounds)
	}
	if target.X != bounds.X || target.Y != bounds.Y {
		w.SetPosition(target.X, target.Y)
	}
	if d.railVisible() {
		d.rail.SetBounds(railBounds(w.Bounds(), d.place.Edge))
	}
}

func (d *Dock) beginDrag() {
	// A press can catch the title just as the slide starts.
	d.expand()
	d.dragging = true
	d.start = d.window.Bounds()
	d.stopTimer()
}

func (d *Dock) endDrag() {
	if !d.dragging {
		return
	}
	d.dragging = false
	r := d.window.Bounds()
	if r.X != d.start.X || r.Y != d.start.Y {
		d.place = dropped(r, mygo.Screen.DisplayMatching(r), d.place)
		if err := d.save(); err != nil {
			log.Print(err)
		}
	}
	d.position()
	d.announce()
	d.watchPointer(0)
}

func (d *Dock) save() error { return saveJSON(d.path, d.place) }

func (d *Dock) announce() {
	// FitContent changes the window height itself, so size the grid to the
	// monitor's work area instead of using the current WebView height.
	area := mygo.Screen.DisplayMatching(d.window.Bounds()).WorkArea
	_ = dockChanged.Emit(d.window, DockState{
		Edge: d.place.Edge, Rolled: d.rolled, Revealing: d.restoreTimer != nil, RollID: d.rollID,
		AutoHide: d.place.AutoHide, Detached: d.place.Display != "",
		Glass:      !d.rolled && hasAcrylic(d.window),
		WorkHeight: int(float64(area.Height) / panelZoom),
	})
}

func (d *Dock) stopTimer() {
	d.generation++
	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}
}

// A stopped timer may already be waiting for RunOnMain. Ignore stale ticks
// after a drag, an explicit show or a second change of direction.
func (d *Dock) after(delay time.Duration, f func()) {
	d.stopTimer()
	generation := d.generation
	d.timer = time.AfterFunc(delay, func() {
		mygo.RunOnMain(func() {
			if !d.quitting && generation == d.generation {
				f()
			}
		})
	})
}

func inside(r mygo.Rectangle, p mygo.Point) bool {
	return p.X >= r.X && p.X < r.X+r.Width && p.Y >= r.Y && p.Y < r.Y+r.Height
}

// Only watch while expanded and docked. The rail receives a normal hover
// event while rolled up, so a hidden panel needs no cursor polling.
func (d *Dock) watchPointer(grace time.Duration) {
	d.stopTimer()
	if d.rolled || !d.place.AutoHide || d.place.Edge == "" || !d.window.IsVisible() {
		return
	}
	d.prepareRail()
	d.outsideSince = time.Now().Add(grace)
	d.after(pointerInterval, d.checkPointer)
}

func (d *Dock) checkPointer() {
	if d.dragging || !d.window.IsVisible() {
		return
	}
	// Give the user the full delay after the reveal finishes.
	if d.restoreTimer != nil {
		d.after(pointerInterval, d.checkPointer)
		return
	}
	if inside(d.window.Bounds(), mygo.Screen.CursorScreenPoint()) || mouseDown() {
		d.outsideSince = time.Time{}
		d.after(pointerInterval, d.checkPointer)
		return
	}
	// Start on the first sample outside, never the last one inside.
	if d.outsideSince.IsZero() {
		d.outsideSince = time.Now()
	}
	if remaining := rollDelay - time.Since(d.outsideSince); remaining > 0 {
		d.after(min(pointerInterval, remaining), d.checkPointer)
		return
	}
	d.rolled = true
	d.rollID++
	// The page signals completion on its own frame clock. Only use a
	// timeout if a lost WebView event would strand a transparent HWND.
	d.after(time.Second, d.finishRoll)
	d.announce()
}

// Only accept callbacks for this slide. A tray click or hover can reverse it
// before the WebView finishes either of its transitions.
func (d *Dock) rolling(id int) bool {
	return !d.quitting && d.rolled && d.rollID == id && d.window.IsVisible()
}

// Once the page is opaque, drop the stationary native frame and its
// backdrop before letting WebView move the panel's own outline.
func (d *Dock) BeginSlide(id int) (ok bool) {
	mygo.RunOnMain(func() {
		if d.rolling(id) {
			d.window.SetHasShadow(false)
			d.window.SetVibrancy(mygo.VibrancyNone)
			ok = true
		}
	})
	return ok
}

func (d *Dock) FinishRoll(id int) {
	mygo.RunOnMain(func() {
		if d.rolling(id) {
			d.finishRoll()
		}
	})
}

func (d *Dock) expand() {
	if !d.rolled {
		return
	}
	d.stopTimer()
	d.rolled = false
	parked := d.railVisible()
	if parked {
		d.rail.Hide()
	}
	if !d.window.HasShadow() {
		// Keep the exposed part of the window clear on the way back, too.
		// This watchdog is independent of the pointer's auto-hide timer.
		id := d.rollID
		d.restoreTimer = time.AfterFunc(time.Second, func() { d.FinishExpand(id) })
	}
	if parked {
		d.position()
		d.window.ShowInactive() // OnShow also announces the expansion and refreshes.
		return
	}
	d.announce()
}

func (d *Dock) stopRestore() {
	if d.restoreTimer != nil {
		d.restoreTimer.Stop()
		d.restoreTimer = nil
	}
}

func (d *Dock) finishExpand() {
	if d.restoreTimer == nil {
		return
	}
	d.stopRestore()
	if now := time.Now(); d.outsideSince.Before(now) {
		d.outsideSince = now
	}
	d.window.SetVibrancy(mygo.VibrancyAcrylic)
	d.window.SetHasShadow(true)
	d.announce()
}

func (d *Dock) FinishExpand(id int) {
	mygo.RunOnMain(func() {
		if !d.quitting && !d.rolled && id == d.rollID {
			d.finishExpand()
		}
	})
}

// Reveal expands on hover without raising keyboard focus.
func (d *Dock) Reveal() {
	mygo.RunOnMain(d.reveal)
}

func (d *Dock) reveal() {
	if d.rolled && !d.quitting {
		d.expand()
		d.watchPointer(0)
	}
}

func (d *Dock) SetAutoHide(enabled bool) (err error) {
	mygo.RunOnMain(func() {
		d.place.AutoHide = enabled
		d.expand()
		d.announce()
		d.watchPointer(0)
		err = d.save()
	})
	return err
}

func (d *Dock) Reset() (err error) {
	mygo.RunOnMain(func() {
		d.stopTimer()
		d.place = placement{AutoHide: d.place.AutoHide}
		d.expand()
		if d.window != nil {
			d.position()
			d.announce()
		}
		err = d.save()
	})
	return err
}
