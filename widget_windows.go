package main

import (
	"log"
	"path/filepath"

	"battbuddy/internal/bluetooth"
	"github.com/egoist/mygo"
)

// A separate non-activating tool window. All fields belong to the UI thread.
type desktopWidget struct {
	window                   *mygo.Window
	path                     string
	place                    placement
	size                     mygo.Rectangle
	ready, enabled, dragging bool
	layer                    desktopLayer
}

type widgetReading struct {
	Devices   []bluetooth.Device `json:"devices"`
	Threshold int                `json:"threshold"`
	Failed    bool               `json:"failed"`
}

var widgetUpdated = mygo.NewEvent[widgetReading]("batteries")

func newDesktopWidget(dir string) *desktopWidget {
	path := filepath.Join(dir, "widget.json")
	p, err := readPlacement(path)
	if err != nil {
		log.Print(err)
	}
	return &desktopWidget{path: path, place: p}
}

// Keep the full scan intact for the panel, including disconnected devices.
func widgetDevices(devices []bluetooth.Device) []bluetooth.Device {
	connected := make([]bluetooth.Device, 0, len(devices))
	for _, device := range devices {
		if device.State == "connected" {
			connected = append(connected, device)
		}
	}
	return connected
}

// One row for up to three devices, then two rows. More devices scroll.
func widgetSize(n int) mygo.Rectangle {
	r := mygo.Rectangle{Width: 318, Height: 146}
	switch n {
	case 1:
		r.Width = 144
	case 0, 2, 4:
		r.Width = 226
	}
	if n > 3 {
		r.Height = 276
	}
	return r
}

func (v *desktopWidget) update(s Snapshot) {
	v.enabled = s.Preferences.DesktopWidget
	w := v.window
	if !v.enabled {
		if w != nil && w.IsVisible() {
			v.layer.stop()
			w.Hide()
			w.Page().SetMemoryTarget(mygo.MemoryLow)
			w.Page().Suspend(nil)
		}
		return
	}
	devices := widgetDevices(s.Devices)
	v.size = widgetSize(len(devices))
	if w == nil {
		// MyGo panels share an owner. Lowering one also demotes the tray
		// panel and the edge rail, so this tool window must be unowned.
		w = mygo.NewWindow(mygo.WindowOptions{
			Title: "BattBuddy · 桌面组件", URL: "/widget.html",
			Width: v.size.Width, Height: v.size.Height, UseContentSize: true,
			SkipTaskbar: true, Frameless: true, Hidden: true, Transparent: true,
			DisableMinimize: true, DisableMaximize: true, DisableFullScreen: true,
			DisableResize: true, DisableFocus: true, DisableShadow: true,
		})
		v.window = w
		hideFromSwitcher(w.NativeHandle())
		if err := watchDrag(w, func() { v.dragging = true }, v.drop); err != nil {
			log.Print(err)
		}
		mygo.Screen.OnDisplaysChanged(v.position)
		w.OnReadyToShow(func() {
			v.ready = true
			v.position()
		})
	} else if v.ready && !w.IsVisible() {
		w.Page().SetMemoryTarget(mygo.MemoryNormal)
		w.Page().Resume()
	}
	err := widgetUpdated.Emit(w, widgetReading{
		Devices: devices, Threshold: s.Preferences.Threshold, Failed: s.Checked == "",
	})
	if err != nil {
		log.Print(err)
	}
	v.position()
}

func (v *desktopWidget) position() {
	if !v.enabled || !v.ready || v.dragging {
		return
	}
	w := v.window
	display := mygo.Screen.PrimaryDisplay()
	for _, candidate := range mygo.Screen.Displays() {
		if candidate.Label == v.place.Display {
			display = candidate
			break
		}
	}
	area := display.WorkArea
	r := v.size
	p := v.place
	if p.Display == "" {
		p.X, p.Y = area.Width-r.Width-24, 24
	}
	point := p.position(area, r)
	r.X, r.Y = point.X, point.Y
	if w.Bounds() != r {
		w.SetBounds(r)
	}
	if !w.IsVisible() {
		v.layer.start(w.NativeHandle())
		w.ShowInactive()
	}
	v.layer.place()
}

func (v *desktopWidget) drop() {
	v.dragging = false
	r := v.window.Bounds()
	display := mygo.Screen.DisplayMatching(r)
	v.place = placement{Display: display.Label, X: r.X - display.WorkArea.X, Y: r.Y - display.WorkArea.Y}
	v.position()
	if err := saveJSON(v.path, v.place); err != nil {
		log.Print(err)
	}
}
