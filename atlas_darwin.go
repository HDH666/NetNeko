package main

import (
	"strings"
	"sync"
)

// Each 60x18 pixel row is a black template, so only alpha needs storing.
type ink struct{ x, y, alpha byte }
type mask []ink
type glyphs struct {
	fixed map[string][2]mask
	dash  mask
	// One-, two-, three-digit and decimal layouts have different subpixel
	// origins. Rasterize each position in its own layout.
	digits [4][3][10]mask
}

func capture(r rate, arrows bool) [2]mask {
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer pool.Send(sel("drain"))
	rep := bitmap()
	defer rep.Send(sel("release"))
	drawText(rep, display{r, r}, arrows)
	buf, stride := bitmapBytes(rep)
	var rows [2]mask
	for y := 0; y < 36; y++ {
		for x := 0; x < 60; x++ {
			if a := buf[y*stride+x*4+3]; a != 0 {
				rows[y/18] = append(rows[y/18], ink{byte(x), byte(y % 18), a})
			}
		}
	}
	return rows
}

// Build on the main thread before the sampling worker starts. The cache
// is independent of traffic and never grows after startup.
var atlas = sync.OnceValue(func() *glyphs {
	g := &glyphs{fixed: make(map[string][2]mask)}
	for _, unit := range []string{"", "B", "K", "M", "G", "T", "P", "E"} {
		g.fixed[unit] = capture(rate{unit: unit}, true)
	}
	g.dash = capture(rate{number: "–"}, false)[0]
	st := style()
	advance := 2 * measure(ns("0"), st.measure, st.attrs).X
	// The right edge is 22.5 pt at 2x. The decimal point stays with
	// the first digit and the last digit always occupies the same cell.
	last, middle := byte(45-advance), byte(45-2*advance)
	for layout, form := range []string{"0", "00", "000", "0.0"} {
		for digit := 0; digit < 10; digit++ {
			n := strings.ReplaceAll(form, "0", string(rune('0'+digit)))
			for _, p := range capture(rate{number: n}, false)[0] {
				col := 0
				if p.x >= last {
					col = len(form) - 1
				} else if layout == 2 && p.x >= middle {
					col = 1
				}
				slot := &g.digits[layout][col][digit]
				*slot = append(*slot, p)
			}
		}
	}
	return g
})

func (m mask) paint(buf []byte, stride int) {
	for _, p := range m {
		buf[int(p.y)*stride+int(p.x)*4+3] = p.alpha
	}
}

func (g *glyphs) paint(buf []byte, stride, row int, r rate) {
	g.fixed[r.unit][row].paint(buf, stride)
	if r.number == "–" {
		g.dash.paint(buf, stride)
		return
	}
	layout := len(r.number) - 1
	if len(r.number) == 3 && r.number[1] == '.' {
		layout = 3
	}
	for col, digit := range r.number {
		if digit != '.' {
			g.digits[layout][col][digit-'0'].paint(buf, stride)
		}
	}
}

// The caller releases the image after AppKit has queued its update.
func render(d display) id {
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer pool.Send(sel("drain"))
	g := atlas()
	rep := bitmap()
	defer rep.Send(sel("release"))
	buf, stride := bitmapBytes(rep)
	clear(buf)
	g.paint(buf, stride, 0, d.up)
	g.paint(buf[18*stride:], stride, 1, d.down)
	return template(rep)
}
