// Package trayicon renders the menu-bar icon as PNG bytes.
//
// Layout (ADR-0005): the top half carries a circular-arrows glyph so the icon
// reads as "boot switching" at a glance; the bottom half carries two digits —
// left is the slot currently booted, right is the slot that boots next.
//
//	 ↻↺       circular arrows
//	1   2     current | next
//
// The right digit is colour-coded by how the next boot was selected: green for
// a persistent choice, amber for a one-time one. That is the whole point of the
// icon — you can tell at a glance whether the machine reverts after one reboot.
//
// Glyphs are drawn as plain shapes rather than text so the package carries no
// font dependency, matching the approach used elsewhere in these tools. Drawing
// happens at 4× and is box-downsampled, which is the cheapest way to get clean
// edges at menu-bar size.
package trayicon

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

// Mode mirrors boot.Mode without importing it, keeping this package pure.
type Mode int

const (
	Persistent Mode = iota
	OneTime
	Unknown
)

var (
	gray  = color.RGBA{0x8e, 0x8e, 0x93, 0xff} // arrows + current slot
	green = color.RGBA{0x34, 0xa8, 0x53, 0xff} // next boot is persistent
	amber = color.RGBA{0xf9, 0xab, 0x00, 0xff} // next boot is one-time
	red   = color.RGBA{0xea, 0x43, 0x35, 0xff} // next boot unknown
)

// defaultSize suits a Retina menu bar (≈22pt @2x).
const defaultSize = 44

// supersample is the factor the icon is drawn at before downsampling.
const supersample = 4

// NextColor is the colour the right-hand digit takes for a mode. Exposed so
// callers can describe the icon in text (menus, --help) without guessing.
func NextColor(m Mode) color.RGBA {
	switch m {
	case Persistent:
		return green
	case OneTime:
		return amber
	default:
		return red
	}
}

// Glyph selects the symbol that says "this is about switching boot targets".
type Glyph int

const (
	// GlyphRing is a circular-arrows loop above the digits.
	GlyphRing Glyph = iota
	// GlyphSwap is two opposed horizontal arrows above the digits (⇄).
	GlyphSwap
	// GlyphArrow is a single rightward arrow above the digits.
	GlyphArrow
	// GlyphInline drops the top row and sets the digits either side of a small
	// arrow, reading literally as "current → next".
	GlyphInline
)

// ParseGlyph maps a config string to a Glyph, defaulting to GlyphSwap.
func ParseGlyph(s string) Glyph {
	switch s {
	case "ring":
		return GlyphRing
	case "arrow":
		return GlyphArrow
	case "inline":
		return GlyphInline
	default:
		return GlyphSwap
	}
}

// Default is the glyph used by PNG and PNGSize.
var Default = GlyphSwap

// PNG renders the icon at the default size and glyph. cur and next are slot
// numbers; pass 0 for "unknown", which draws a dash.
func PNG(cur, next int, m Mode) []byte { return PNGSize(cur, next, m, defaultSize) }

// PNGSize renders the icon at size×size pixels using the default glyph.
func PNGSize(cur, next int, m Mode, size int) []byte {
	return PNGStyle(cur, next, m, size, Default)
}

// PNGStyle renders the icon with an explicit glyph.
func PNGStyle(cur, next int, m Mode, size int, g Glyph) []byte {
	img := render(cur, next, m, size, g)
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func render(cur, next int, m Mode, size int, g Glyph) *image.RGBA {
	s := size * supersample
	big := image.NewRGBA(image.Rect(0, 0, s, s))
	f := float64(s)
	nextC := NextColor(m)

	if g == GlyphInline {
		// One row: taller digits either side of a small arrow.
		top, bot := f*0.14, f*0.86
		t := f * 0.085
		digit(big, cur, f*0.01, top, f*0.29, bot, t, gray)
		hArrow(big, f*0.365, f*0.635, f*0.5, f*0.07, f*0.16, gray)
		digit(big, next, f*0.71, top, f*0.99, bot, t, nextC)
		return downsample(big, supersample)
	}

	// ── top half: the switching glyph ──────────────────────────────────────
	switch g {
	case GlyphRing:
		cx, cy := f*0.5, f*0.245
		r, stroke := f*0.200, f*0.088
		// Two arcs with a gap at each end, so the arrowheads have somewhere to sit.
		arc(big, cx, cy, r, stroke, 110, 340, gray)
		arc(big, cx, cy, r, stroke, 290, 160, gray)
		head(big, cx, cy, r, stroke*1.9, 110, true, gray)
		head(big, cx, cy, r, stroke*1.9, 290, true, gray)
	case GlyphArrow:
		hArrow(big, f*0.14, f*0.86, f*0.245, f*0.085, f*0.20, gray)
	default: // GlyphSwap
		hArrow(big, f*0.16, f*0.84, f*0.155, f*0.075, f*0.17, gray)
		hArrow(big, f*0.84, f*0.16, f*0.355, f*0.075, f*0.17, gray)
	}

	// ── bottom half: current | next ────────────────────────────────────────
	dTop, dBot := f*0.55, f*0.97
	dHalf := f * 0.15
	t := f * 0.075 // segment thickness

	digit(big, cur, f*0.25-dHalf, dTop, f*0.25+dHalf, dBot, t, gray)
	digit(big, next, f*0.75-dHalf, dTop, f*0.75+dHalf, dBot, t, nextC)

	return downsample(big, supersample)
}

// hArrow draws a horizontal arrow whose tip is at x1. x1 < x0 points left.
func hArrow(img *image.RGBA, x0, x1, y, t, headLen float64, c color.RGBA) {
	dir := 1.0
	if x1 < x0 {
		dir = -1
	}
	base := x1 - dir*headLen
	rect(img, math.Min(x0, base), y-t/2, math.Max(x0, base), y+t/2, c)
	triangle(img, x1, y, base, y-headLen*0.62, base, y+headLen*0.62, c)
}

// ── shape primitives ───────────────────────────────────────────────────────

// arc strokes a ring segment from a0 to a1 degrees, measured clockwise from
// 12 o'clock. Wrapping past 360 is allowed.
func arc(img *image.RGBA, cx, cy, r, stroke, a0, a1 float64, c color.RGBA) {
	inner, outer := r-stroke/2, r+stroke/2
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			d := math.Hypot(dx, dy)
			if d < inner || d > outer {
				continue
			}
			deg := math.Mod(math.Atan2(dx, -dy)*180/math.Pi+360, 360)
			if inSweep(deg, a0, a1) {
				img.SetRGBA(x, y, c)
			}
		}
	}
}

func inSweep(deg, a0, a1 float64) bool {
	if a0 <= a1 {
		return deg >= a0 && deg <= a1
	}
	return deg >= a0 || deg <= a1 // wraps through 0°
}

// head draws a triangular arrowhead centred on the ring at the given angle.
func head(img *image.RGBA, cx, cy, r, sz, deg float64, clockwise bool, c color.RGBA) {
	rad := deg * math.Pi / 180
	// Point on the ring, and the unit tangent there.
	px, py := cx+r*math.Sin(rad), cy-r*math.Cos(rad)
	tx, ty := math.Cos(rad), math.Sin(rad)
	if !clockwise {
		tx, ty = -tx, -ty
	}
	nx, ny := math.Sin(rad), -math.Cos(rad) // outward normal

	ax, ay := px+tx*sz*0.75, py+ty*sz*0.75 // tip
	bx, by := px+nx*sz*0.6, py+ny*sz*0.6   // outer corner
	dx, dy := px-nx*sz*0.6, py-ny*sz*0.6   // inner corner
	triangle(img, ax, ay, bx, by, dx, dy, c)
}

func triangle(img *image.RGBA, x0, y0, x1, y1, x2, y2 float64, c color.RGBA) {
	minX := int(math.Floor(math.Min(x0, math.Min(x1, x2))))
	maxX := int(math.Ceil(math.Max(x0, math.Max(x1, x2))))
	minY := int(math.Floor(math.Min(y0, math.Min(y1, y2))))
	maxY := int(math.Ceil(math.Max(y0, math.Max(y1, y2))))
	area := edge(x0, y0, x1, y1, x2, y2)
	if area == 0 {
		return
	}
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			w0 := edge(x1, y1, x2, y2, px, py) / area
			w1 := edge(x2, y2, x0, y0, px, py) / area
			w2 := edge(x0, y0, x1, y1, px, py) / area
			if w0 >= 0 && w1 >= 0 && w2 >= 0 {
				setIn(img, x, y, c)
			}
		}
	}
}

func edge(ax, ay, bx, by, px, py float64) float64 {
	return (bx-ax)*(py-ay) - (by-ay)*(px-ax)
}

// ── seven-segment digits ───────────────────────────────────────────────────
//
//	 aaa
//	f   b
//	 ggg
//	e   c
//	 ddd

var segments = map[int]string{
	0: "abcdef",
	1: "bc",
	2: "abged",
	3: "abgcd",
	4: "fgbc",
	5: "afgcd",
	6: "afgecd",
	7: "abc",
	8: "abcdefg",
	9: "abcdfg",
}

// digit draws n inside the box. n outside 0..9 draws a dash, which is how
// "unknown" and "unmapped volume" are shown.
func digit(img *image.RGBA, n int, x0, y0, x1, y1, t float64, c color.RGBA) {
	on, ok := segments[n]
	if !ok || n == 0 {
		// 0 is a valid glyph but nextboot uses it as the sentinel for unknown,
		// so slots start at 1 and 0 renders as a dash.
		ym := (y0 + y1) / 2
		rect(img, x0, ym-t/2, x1, ym+t/2, c)
		return
	}
	ym := (y0 + y1) / 2
	// A seven-segment "1" is just the two right-hand bars, which leaves it
	// hanging off-centre next to any other digit. Draw it centred instead —
	// with only two glyph positions on the icon, balance matters more than
	// segment fidelity.
	if n == 1 {
		cx := (x0 + x1) / 2
		rect(img, cx-t/2, y0, cx+t/2, y1, c)
		return
	}
	has := func(s byte) bool {
		for i := 0; i < len(on); i++ {
			if on[i] == s {
				return true
			}
		}
		return false
	}
	if has('a') {
		rect(img, x0, y0, x1, y0+t, c)
	}
	if has('g') {
		rect(img, x0, ym-t/2, x1, ym+t/2, c)
	}
	if has('d') {
		rect(img, x0, y1-t, x1, y1, c)
	}
	if has('f') {
		rect(img, x0, y0, x0+t, ym, c)
	}
	if has('b') {
		rect(img, x1-t, y0, x1, ym, c)
	}
	if has('e') {
		rect(img, x0, ym, x0+t, y1, c)
	}
	if has('c') {
		rect(img, x1-t, ym, x1, y1, c)
	}
}

func rect(img *image.RGBA, x0, y0, x1, y1 float64, c color.RGBA) {
	for y := int(math.Round(y0)); y < int(math.Round(y1)); y++ {
		for x := int(math.Round(x0)); x < int(math.Round(x1)); x++ {
			setIn(img, x, y, c)
		}
	}
}

func setIn(img *image.RGBA, x, y int, c color.RGBA) {
	if image.Pt(x, y).In(img.Bounds()) {
		img.SetRGBA(x, y, c)
	}
}

// downsample box-filters by n. image.RGBA is alpha-premultiplied, so plain
// averaging is correct here and produces no colour fringing on the edges.
func downsample(src *image.RGBA, n int) *image.RGBA {
	w, h := src.Bounds().Dx()/n, src.Bounds().Dy()/n
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	area := float64(n * n)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, b, a float64
			for dy := 0; dy < n; dy++ {
				for dx := 0; dx < n; dx++ {
					p := src.RGBAAt(x*n+dx, y*n+dy)
					r += float64(p.R)
					g += float64(p.G)
					b += float64(p.B)
					a += float64(p.A)
				}
			}
			dst.SetRGBA(x, y, color.RGBA{
				uint8(r/area + 0.5), uint8(g/area + 0.5),
				uint8(b/area + 0.5), uint8(a/area + 0.5),
			})
		}
	}
	return dst
}
