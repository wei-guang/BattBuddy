package main

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *Dock) railVisible() bool {
	return d.rail != nil && d.rail.IsVisible()
}

// Create the strip while docked, before the first animated handoff.
func (d *Dock) prepareRail() {
	r := railBounds(d.window.Bounds(), d.place.Edge)
	if d.rail == nil {
		d.rail = mygo.NewWindow(mygo.WindowOptions{
			Panel: true, Frameless: true, DisableShadow: true, DisableResize: true,
			DisableFocus: true, Hidden: true, Width: r.Width, Height: r.Height,
			BackgroundColor: "#172a2f", Content: ui.View(d.railView),
		})
		d.rail.OnClose(func(e *mygo.CloseEvent) {
			if !d.quitting {
				e.PreventDefault()
			}
		})
	}
	if d.rail.Bounds() != r {
		d.rail.SetBounds(r)
	}
}

// Hide the full-size HWND completely, leaving only the shadowless strip.
func (d *Dock) finishRoll() {
	if !d.rolled || !d.window.IsVisible() {
		return
	}
	d.stopTimer()
	d.prepareRail()
	d.rail.ShowInactive()
	d.window.Hide()
}

func (d *Dock) railView() {
	ui.Box().Style(style.Grow(1), style.Background(style.Hex("#172a2f"))).
		Label("展开 BattBuddy").Role(ui.RoleButton).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W < r.H {
				r = ui.Rect{X: r.X + 1, Y: r.Y + r.H*0.38, W: r.W - 2, H: r.H * 0.24}
			} else {
				r = ui.Rect{X: r.X + r.W*0.38, Y: r.Y + 1, W: r.W * 0.24, H: r.H - 2}
			}
			p.Fill(r, style.Hex("#6debc4"), 1.5)
		}).
		OnHover(func(inside bool) {
			if !d.rolled || d.quitting {
				return
			}
			if inside && !mouseDown() {
				d.after(90*time.Millisecond, d.reveal)
			} else {
				d.stopTimer()
			}
		}).
		OnClick(d.reveal)
}
