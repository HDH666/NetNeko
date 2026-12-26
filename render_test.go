package main

import (
	"bytes"
	"image/png"
	"runtime"
	"testing"
)

func TestTemplate(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	img, err := png.Decode(bytes.NewReader(render(display{formatRate(999), formatRate(1536)})))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 60 || img.Bounds().Dy() != 36 {
		t.Fatal(img.Bounds())
	}
	for _, y := range []int{0, 18} {
		for _, col := range [][2]int{{0, 13}, {13, 45}, {45, 60}} {
			var ink int
			for i := y; i < y+18; i++ {
				for x := col[0]; x < col[1]; x++ {
					_, _, _, a := img.At(x, i).RGBA()
					if a > 0 {
						ink++
					}
				}
			}
			if ink == 0 {
				t.Errorf("empty column %v at %d", col, y)
			}
		}
	}
}
