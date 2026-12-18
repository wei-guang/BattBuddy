package main

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/egoist/mygo"
)

// Window positions and distances are in MyGo's display-independent pixels.
// Store offsets from the work area so moving a display or taskbar is safe.
type placement struct {
	Display  string `json:"display"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Edge     string `json:"edge"`
	AutoHide bool   `json:"autoHide"`
}

func readPlacement(path string) (placement, error) {
	p := placement{AutoHide: true}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	if err = json.Unmarshal(b, &p); err != nil {
		return placement{AutoHide: true}, err
	}
	switch p.Edge {
	case "", "top", "left", "right", "bottom":
	default:
		p.Edge = ""
	}
	if p.Display == "" {
		p.Edge = ""
	}
	return p, nil
}

const snapDistance = 16
const railThickness = 5 // Keep the hover target easy to hit at any panel zoom.

// Use the same work-area coordinates as the panel, including on monitors
// with negative origins. The rail never extends onto the next display.
func railBounds(r mygo.Rectangle, edge string) mygo.Rectangle {
	switch edge {
	case "right":
		r.X += r.Width - railThickness
		fallthrough
	case "left":
		r.Width = railThickness
	case "bottom":
		r.Y += r.Height - railThickness
		fallthrough
	case "top":
		r.Height = railThickness
	}
	return r
}

// Snap only on release. Overshooting an edge still counts. At a corner the
// nearest edge wins, with the previous edge winning ties while sliding along it.
func dropped(r mygo.Rectangle, display mygo.Display, previous placement) placement {
	a := display.WorkArea
	p := placement{Display: display.Label, X: r.X - a.X, Y: r.Y - a.Y, AutoHide: previous.AutoHide}
	best := snapDistance + 1
	for _, v := range []struct {
		edge string
		gap  int
	}{
		{"top", p.Y}, {"left", p.X}, {"right", a.Width - p.X - r.Width}, {"bottom", a.Height - p.Y - r.Height},
	} {
		if v.gap <= snapDistance && (v.gap < best || v.gap == best && v.edge == previous.Edge) {
			p.Edge, best = v.edge, v.gap
		}
	}
	p.X = max(0, min(p.X, a.Width-r.Width))
	p.Y = max(0, min(p.Y, a.Height-r.Height))
	return p
}

func (p placement) position(a, window mygo.Rectangle) mygo.Point {
	xMax := max(0, a.Width-window.Width)
	yMax := max(0, a.Height-window.Height)
	x, y := min(xMax, max(0, p.X)), min(yMax, max(0, p.Y))
	switch p.Edge {
	case "left":
		x = 0
	case "right":
		x = xMax
	case "top":
		y = 0
	case "bottom":
		y = yMax
	}
	return mygo.Point{X: a.X + x, Y: a.Y + y}
}

// Before the first drag, open next to the tray. Explorer reports no icon
// rectangle when its overflow popup is closed, so use the lower right corner.
func trayPosition(a, window, tray mygo.Rectangle) mygo.Point {
	const gap = 12
	x, y := a.Width-window.Width-gap, a.Height-window.Height-gap
	if tray.Width > 0 && tray.Height > 0 {
		midX, midY := tray.X+tray.Width/2-a.X, tray.Y+tray.Height/2-a.Y
		switch {
		case midX < 0:
			x = gap
		case midX >= a.Width:
		case midY < 0:
			y = gap
		case midY < a.Height:
			y = tray.Y - a.Y - window.Height - gap
		}
		if midX >= 0 && midX < a.Width {
			x = min(x, tray.X+tray.Width-a.X-window.Width)
		}
	}
	return placement{X: max(gap, x), Y: max(gap, y)}.position(a, window)
}
