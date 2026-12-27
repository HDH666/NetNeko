package main

import (
	"bytes"
	"image/png"
	"runtime"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo/objc"
)

func TestTemplate(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	img, err := png.Decode(bytes.NewReader(renderPNG(display{formatRate(999), formatRate(1536)})))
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

// Serialize only in tests, using the actual representation installed on NSImage.
func renderPNG(d display) []byte {
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer pool.Send(sel("drain"))
	img := render(d)
	defer img.Send(sel("release"))
	rep := img.Send(sel("representations")).Send(sel("firstObject"))
	png := rep.Send(sel("representationUsingType:properties:"), 4, class("NSDictionary").Send(sel("dictionary")))
	var dataBytes func(id, objc.SEL) *byte
	purego.RegisterLibFunc(&dataBytes, purego.RTLD_DEFAULT, "objc_msgSend")
	return bytes.Clone(unsafe.Slice(dataBytes(png, sel("bytes")), int(png.Send(sel("length")))))
}

func TestNativeTemplate(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer pool.Send(sel("drain"))
	var size func(id, objc.SEL) pair
	purego.RegisterLibFunc(&size, purego.RTLD_DEFAULT, "objc_msgSend")
	for _, d := range []display{{rate{"–", ""}, rate{"–", ""}}, {formatRate(0), formatRate(1024)}, {formatRate(999), formatRate(1 << 40)}} {
		img := render(d)
		if img == 0 {
			t.Fatal("missing native image")
		}
		if img.Send(sel("isTemplate"))&255 == 0 || size(img, sel("size")) != (pair{30, 18}) {
			t.Error("expected 30x18 pt template")
		}
		img.Send(sel("release"))
	}
}

func BenchmarkNativeTemplate(b *testing.B) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		img := render(display{formatRate(uint64(i)), formatRate(uint64(i + 13234))})
		img.Send(sel("release"))
	}
}
