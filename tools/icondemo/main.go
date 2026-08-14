// Command icondemo renders every menu-bar icon state to PNGs so the layout can
// be eyeballed without launching the app.
//
//	go run ./tools/icondemo [outdir]
//
// Each state is written twice: at real menu-bar size (44px) to check legibility,
// and enlarged to inspect the drawing.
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

	cases := []struct {
		name      string
		cur, next int
		mode      trayicon.Mode
	}{
		{"persistent-1to2", 1, 2, trayicon.Persistent},
		{"onetime-1to2", 1, 2, trayicon.OneTime},
		{"persistent-same", 1, 1, trayicon.Persistent},
		{"onetime-2to1", 2, 1, trayicon.OneTime},
		{"unknown", 0, 0, trayicon.Unknown},
	}
	for _, c := range cases {
		for _, s := range []struct {
			suffix string
			size   int
		}{{"real", 44}, {"big", 264}} {
			p := filepath.Join(out, fmt.Sprintf("%s.%s.png", c.name, s.suffix))
			if err := os.WriteFile(p, trayicon.PNGSize(c.cur, c.next, c.mode, s.size), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
		fmt.Printf("  %-18s cur=%d next=%d %v\n", c.name, c.cur, c.next, c.mode)
	}
}
