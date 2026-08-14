// Command appicon renders the nextboot app icon — the menu-bar glyph on a
// rounded square — as a PNG. Used by scripts/make-icns.sh to build AppIcon.icns.
//
//	go run ./tools/appicon [size] [out.png]   (default 1024, appicon.png)
package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"strconv"

	"github.com/msjang/nextboot/internal/trayicon"
)

func main() {
	size := 1024
	out := "appicon.png"
	if len(os.Args) > 1 {
		if n, err := strconv.Atoi(os.Args[1]); err == nil {
			size = n
		}
	}
	if len(os.Args) > 2 {
		out = os.Args[2]
	}

	img := image.NewRGBA(image.Rect(0, 0, size, size))
	f := float64(size)

	// Rounded-square plate, dark so the coloured digits stay legible.
	plate := color.RGBA{0x2c, 0x2c, 0x2e, 0xff}
	inset := f * 0.06
	fillRoundRect(img, inset, inset, f-inset, f-inset, f*0.22, plate)

	// The tray glyph, scaled to sit inside the plate.
	glyph := decode(trayicon.PNGSize(1, 2, trayicon.Persistent, size))
	draw.Draw(img, img.Bounds(), glyph, image.Point{}, draw.Over)

	buf := new(bytes.Buffer)
	if err := png.Encode(buf, img); err != nil {
		panic(err)
	}
	if err := os.WriteFile(out, buf.Bytes(), 0o644); err != nil {
		panic(err)
	}
}

func decode(b []byte) image.Image {
	m, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		panic(err)
	}
	return m
}

func clamp(v float64) uint8 {
	switch {
	case v < 0:
		return 0
	case v > 255:
		return 255
	default:
		return uint8(v + 0.5)
	}
}

func blend(img *image.RGBA, x, y int, c color.RGBA, a float64) {
	o := img.RGBAAt(x, y)
	img.SetRGBA(x, y, color.RGBA{
		clamp(float64(c.R)*a + float64(o.R)*(1-a)),
		clamp(float64(c.G)*a + float64(o.G)*(1-a)),
		clamp(float64(c.B)*a + float64(o.B)*(1-a)),
		clamp(float64(c.A)*a + float64(o.A)*(1-a)),
	})
}

// coverage returns how much of the pixel at (px,py) falls inside the rounded
// rect, giving antialiased edges.
func coverage(px, py, x0, y0, x1, y1, r float64) float64 {
	corner := (px < x0+r || px > x1-r) && (py < y0+r || py > y1-r)
	var d float64
	if corner {
		dx := math.Max(x0+r-px, px-(x1-r))
		dy := math.Max(y0+r-py, py-(y1-r))
		d = math.Hypot(dx, dy) - r
	} else {
		d = math.Max(math.Max(x0-px, px-x1), math.Max(y0-py, py-y1))
	}
	switch {
	case d <= -0.5:
		return 1
	case d >= 0.5:
		return 0
	default:
		return 0.5 - d
	}
}

func fillRoundRect(img *image.RGBA, x0, y0, x1, y1, r float64, c color.RGBA) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if a := coverage(float64(x)+0.5, float64(y)+0.5, x0, y0, x1, y1, r); a > 0 {
				blend(img, x, y, c, a)
			}
		}
	}
}
