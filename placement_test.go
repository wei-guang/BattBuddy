package main

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
)

func TestRailBounds(t *testing.T) {
	panel := mygo.Rectangle{X: -1320, Y: 56, Width: 318, Height: 326}
	for edge, want := range map[string]mygo.Rectangle{
		"left":   {X: -1320, Y: 56, Width: 5, Height: 326},
		"right":  {X: -1007, Y: 56, Width: 5, Height: 326},
		"top":    {X: -1320, Y: 56, Width: 318, Height: 5},
		"bottom": {X: -1320, Y: 377, Width: 318, Height: 5},
	} {
		if got := railBounds(panel, edge); got != want {
			t.Errorf("%s: rail %+v, want %+v", edge, got, want)
		}
	}
}

func TestDropped(t *testing.T) {
	area := mygo.Rectangle{X: -1420, Y: 40, Width: 1400, Height: 900}
	screen := mygo.Display{Label: "second", WorkArea: area}
	for _, test := range []struct {
		name           string
		x, y           int
		previous, edge string
		wantX, wantY   int
	}{
		{"left", 16, 100, "", "left", 0, 100},
		{"right", 997, 290, "", "right", 1000, 290},
		{"top overshoot", 820, -62, "", "top", 820, 0},
		{"bottom taskbar", 380, 498, "", "bottom", 380, 500},
		{"free", 17, 120, "left", "", 17, 120},
		{"past right edge", 1190, 250, "", "right", 1000, 250},
		{"corner", 10, 7, "", "top", 10, 0},
		{"corner keeps side", 0, 0, "left", "left", 0, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := mygo.Rectangle{X: test.x + area.X, Y: test.y + area.Y, Width: 400, Height: 400}
			p := dropped(r, screen, placement{AutoHide: true, Edge: test.previous})
			got := p.position(area, r)
			if !p.AutoHide || p.Display != "second" || p.Edge != test.edge || got.X != test.wantX+area.X || got.Y != test.wantY+area.Y {
				t.Fatalf("placement %+v point %+v", p, got)
			}
		})
	}
}

func TestRestoreAndResize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.json")
	p, err := readPlacement(path)
	if err != nil || p.Display != "" || !p.AutoHide {
		t.Fatal("bad new window settings")
	}
	p = placement{Display: "gone", X: 1760, Y: 960, Edge: "bottom", AutoHide: false}
	if err := saveJSON(path, p); err != nil {
		t.Fatal(err)
	}
	saved, err := readPlacement(path)
	if err != nil || saved != p {
		t.Fatalf("saved %+v %v", saved, err)
	}
	area := mygo.Rectangle{X: 0, Y: 0, Width: 1280, Height: 720}
	r := mygo.Rectangle{Width: 424, Height: 529}
	for _, height := range []int{433, 529, 595, 680} {
		r.Height = height
		pt := saved.position(area, r)
		if pt.X != 856 || pt.Y+height != 720 {
			t.Fatalf("no longer docked %+v", pt)
		}
	}
	pt := trayPosition(area, r, mygo.Rectangle{})
	if pt.X != 844 || pt.Y != 28 {
		t.Fatal(pt)
	}
}
