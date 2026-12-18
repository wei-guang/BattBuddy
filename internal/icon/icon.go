// Package icon draws a small high-contrast tray readout and the app mark.
package icon

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"math"
	"strconv"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:embed logo.png
var logo []byte

var (
	mint        = color.RGBA{97, 240, 194, 255}
	ink         = color.RGBA{12, 36, 36, 255}
	numerals, _ = opentype.Parse(gobold.TTF)
)

func encoded(src image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func round(x, y, w, h, r float64) bool {
	return math.Hypot(max(math.Abs(x)-w+r, 0), max(math.Abs(y)-h+r, 0)) <= r
}

func Logo() []byte { return logo }

func Tray(level int, low bool) []byte {
	if level < 0 {
		return Logo()
	}
	base := mint
	if low {
		base = color.RGBA{255, 180, 93, 255}
	}
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for x := range 64 {
		for y := range 64 {
			if round(float64(x)-31.5, float64(y)-31.5, 32, 30, 12) {
				img.SetRGBA(x, y, base)
			}
		}
	}
	text := strconv.Itoa(level)
	size := float64(52)
	if level == 100 {
		size = 36
	}
	face, err := opentype.NewFace(numerals, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return Logo()
	}
	defer face.Close()
	d := font.Drawer{Dst: img, Src: image.NewUniform(ink), Face: face}
	b, _ := d.BoundString(text)
	d.Dot = fixed.P(32, 32).Sub(b.Min.Add(b.Max).Div(fixed.I(2)))
	d.DrawString(text)
	return encoded(img)
}
