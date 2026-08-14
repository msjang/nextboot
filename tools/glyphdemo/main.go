// Command glyphdemo renders each candidate menu-bar glyph so they can be
// compared side by side before one is settled on.
//
//	go run ./tools/glyphdemo [outdir]
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/msjang/nextboot/internal/trayicon"
)

func main() {
	out := "."
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	glyphs := []struct {
		name string
		g    trayicon.Glyph
	}{
		{"ring", trayicon.GlyphRing},
		{"swap", trayicon.GlyphSwap},
		{"arrow", trayicon.GlyphArrow},
		{"inline", trayicon.GlyphInline},
	}
	states := []struct {
		name      string
		cur, next int
		mode      trayicon.Mode
	}{
		{"persist-1to2", 1, 2, trayicon.Persistent},
		{"once-1to2", 1, 2, trayicon.OneTime},
		{"once-3to4", 3, 4, trayicon.OneTime},
		{"persist-same", 2, 2, trayicon.Persistent},
	}

	for _, g := range glyphs {
		for _, s := range states {
			for _, sz := range []struct {
				tag  string
				size int
			}{{"real", 44}, {"big", 264}} {
				p := filepath.Join(out, fmt.Sprintf("%s.%s.%s.png", g.name, s.name, sz.tag))
				b := trayicon.PNGStyle(s.cur, s.next, s.mode, sz.size, g.g)
				if err := os.WriteFile(p, b, 0o644); err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
			}
		}
		fmt.Printf("  %s\n", g.name)
	}
}
