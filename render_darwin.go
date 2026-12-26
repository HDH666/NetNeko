package main

import (
	"bytes"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type id = objc.ID
type pair struct{ X, Y float64 }

// Floating point arguments and struct return values use separate registers
// on arm64. Bind those selectors with their exact signatures.
var (
	newBitmap  func(id, objc.SEL, uintptr, int, int, int, int, bool, bool, id, int, int) id
	systemFont func(id, objc.SEL, float64, float64) id
	metric     func(id, objc.SEL) float64
	measure    func(id, objc.SEL, id) pair
	draw       func(id, objc.SEL, pair, id)
	scale      func(id, float64, float64)
	dataBytes  func(id, objc.SEL) *byte
)

func init() {
	if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		panic(err)
	}
	for _, fn := range []any{&newBitmap, &systemFont, &metric, &measure, &draw, &dataBytes} {
		purego.RegisterLibFunc(fn, purego.RTLD_DEFAULT, "objc_msgSend")
	}
	purego.RegisterLibFunc(&scale, purego.RTLD_DEFAULT, "CGContextScaleCTM")
}

func sel(s string) objc.SEL { return objc.RegisterName(s) }
func class(s string) id     { return id(objc.GetClass(s)) }
func ns(s string) id        { return class("NSString").Send(sel("stringWithUTF8String:"), s) }

// MyGo scales the 2x monochrome template to 30 by 18 points.
func render(d display) []byte {
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer pool.Send(sel("drain"))
	rep := newBitmap(class("NSBitmapImageRep").Send(sel("alloc")),
		sel("initWithBitmapDataPlanes:pixelsWide:pixelsHigh:bitsPerSample:samplesPerPixel:hasAlpha:isPlanar:colorSpaceName:bytesPerRow:bitsPerPixel:"),
		0, 60, 36, 8, 4, true, false, ns("NSDeviceRGBColorSpace"), 0, 0)
	defer rep.Send(sel("release"))
	graphics := class("NSGraphicsContext")
	graphics.Send(sel("saveGraphicsState"))
	context := graphics.Send(sel("graphicsContextWithBitmapImageRep:"), rep)
	graphics.Send(sel("setCurrentContext:"), context)
	scale(context.Send(sel("CGContext")), 2, 2)
	font := systemFont(class("NSFont"), sel("monospacedDigitSystemFontOfSize:weight:"), 8, 0)
	attrs := class("NSMutableDictionary").Send(sel("dictionary"))
	attrs.Send(sel("setObject:forKey:"), font, ns("NSFont"))
	attrs.Send(sel("setObject:forKey:"), class("NSColor").Send(sel("blackColor")), ns("NSColor"))
	baseline := (9-metric(font, sel("capHeight")))/2 + metric(font, sel("descender"))
	row := func(arrow string, r rate, y float64) {
		digits := ns(r.number)
		width := measure(digits, sel("sizeWithAttributes:"), attrs).X
		paint := sel("drawAtPoint:withAttributes:")
		draw(ns(arrow), paint, pair{0, y}, attrs)
		draw(digits, paint, pair{22.5 - width, y}, attrs)
		draw(ns(r.unit), paint, pair{22.5, y}, attrs)
	}
	row("↑", d.up, baseline+9)
	row("↓", d.down, baseline)
	graphics.Send(sel("restoreGraphicsState"))
	png := rep.Send(sel("representationUsingType:properties:"), uintptr(4), class("NSDictionary").Send(sel("dictionary")))
	// NSData belongs to the local autorelease pool.
	return bytes.Clone(unsafe.Slice(dataBytes(png, sel("bytes")), int(png.Send(sel("length")))))
}

func showLoginError(err error) {
	pool := class("NSAutoreleasePool").Send(sel("new"))
	defer pool.Send(sel("drain"))
	alert := class("NSAlert").Send(sel("new"))
	defer alert.Send(sel("release"))
	alert.Send(sel("setMessageText:"), ns("无法更改开机自启设置"))
	alert.Send(sel("setInformativeText:"), ns(err.Error()))
	alert.Send(sel("addButtonWithTitle:"), ns("打开登录项设置"))
	alert.Send(sel("addButtonWithTitle:"), ns("取消"))
	if alert.Send(sel("runModal")) == 1000 {
		url := class("NSURL").Send(sel("URLWithString:"), ns("x-apple.systempreferences:com.apple.LoginItems-Settings.extension"))
		class("NSWorkspace").Send(sel("sharedWorkspace")).Send(sel("openURL:"), url)
	}
}
