package main

import (
	"bytes"
	"runtime"
	"strconv"
	"testing"
)

func TestAtlasMatchesSystemFont(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	for i := -1; i < 1100; i++ {
		n := strconv.Itoa(i)
		if i < 0 {
			n = "–"
		} else if i >= 1000 {
			n = strconv.Itoa((i-1000)/10) + "." + strconv.Itoa(i%10)
		}
		for _, unit := range []string{"", "B", "K", "M", "G", "T", "P", "E"} {
			r := rate{n, unit}
			checkPixels(t, display{r, r})
		}
	}
}

func checkPixels(t *testing.T, d display) {
	t.Helper()
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer pool.Send(sel("drain"))
	img := render(d)
	defer img.Send(sel("release"))
	rep := bitmap()
	defer rep.Send(sel("release"))
	drawText(rep, d, true)
	a, sa := bitmapBytes(img.Send(sel("representations")).Send(sel("firstObject")))
	b, sb := bitmapBytes(rep)
	for y := 0; y < 36; y++ {
		if !bytes.Equal(a[y*sa:y*sa+240], b[y*sb:y*sb+240]) {
			t.Fatalf("%v differs from AppKit on row %d", d, y)
		}
	}
}
