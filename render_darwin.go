package main

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo/objc"
)

type id = objc.ID
type pair struct{ X, Y float64 }

// Floating point arguments and struct return values use separate registers
// on arm64. Bind those selectors with their exact signatures.
var (
	bitmapData func(id, objc.SEL) *byte
	newBitmap  func(id, objc.SEL, uintptr, int, int, int, int, bool, bool, id, int, int) id
	systemFont func(id, objc.SEL, float64, float64) id
	metric     func(id, objc.SEL) float64
	measure    func(id, objc.SEL, id) pair
	draw       func(id, objc.SEL, pair, id)
	scale      func(id, float64, float64)
	newString  func(id, objc.SEL, string) id
	newImage   func(id, objc.SEL, pair) id
	setSize    func(id, objc.SEL, pair)
)

func init() {
	if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		panic(err)
	}
	for _, fn := range []any{&bitmapData, &newBitmap, &systemFont, &metric, &measure, &draw, &newImage, &setSize, &newString} {
		purego.RegisterLibFunc(fn, purego.RTLD_DEFAULT, "objc_msgSend")
	}
	purego.RegisterLibFunc(&scale, purego.RTLD_DEFAULT, "CGContextScaleCTM")
}

// Only constant selector and class names are cached, never speed strings.
var selectors, classes sync.Map

func sel(s string) objc.SEL {
	if v, ok := selectors.Load(s); ok {
		return v.(objc.SEL)
	}
	v := objc.RegisterName(s)
	selectors.Store(s, v)
	return v
}
func class(s string) id {
	if v, ok := classes.Load(s); ok {
		return v.(id)
	}
	v := objc.GetClass(s)
	if v == 0 {
		panic("missing class " + s)
	}
	classes.Store(s, v)
	return v
}
func ns(s string) id { return newString(class("NSString"), sel("stringWithUTF8String:"), s) }

// The template is always black. AppKit applies the current menu bar tint.
// Retain one fixed set of attributes and symbols for the app lifetime.
type drawingStyle struct {
	attrs          id
	baseline       float64
	symbols        map[string]id
	colorSpace     id
	paint, measure objc.SEL
}

var style = sync.OnceValue(func() drawingStyle {
	font := systemFont(class("NSFont"), sel("monospacedDigitSystemFontOfSize:weight:"), 8, 0)
	attrs := class("NSMutableDictionary").Send(sel("dictionary"))
	attrs.Send(sel("setObject:forKey:"), font, ns("NSFont"))
	attrs.Send(sel("setObject:forKey:"), class("NSColor").Send(sel("blackColor")), ns("NSColor"))
	baseline := (9-metric(font, sel("capHeight")))/2 + metric(font, sel("descender"))

	symbols := make(map[string]id)
	for _, symbol := range "↑↓BKMGTPE–" {
		text := string(symbol)
		symbols[text] = ns(text).Send(sel("retain"))
	}
	return drawingStyle{
		attrs: attrs.Send(sel("retain")), baseline: baseline, symbols: symbols,
		colorSpace: ns("NSDeviceRGBColorSpace").Send(sel("retain")),
		paint:      sel("drawAtPoint:withAttributes:"), measure: sel("sizeWithAttributes:"),
	}
})

func bitmap() id {
	st := style()
	return newBitmap(class("NSBitmapImageRep").Send(sel("alloc")),
		sel("initWithBitmapDataPlanes:pixelsWide:pixelsHigh:bitsPerSample:samplesPerPixel:hasAlpha:isPlanar:colorSpaceName:bytesPerRow:bitsPerPixel:"),
		0, 60, 36, 8, 4, true, false, st.colorSpace, 0, 0)
}

func template(rep id) id {
	size := pair{30, 18}
	setSize(rep, sel("setSize:"), size)
	img := newImage(class("NSImage").Send(sel("alloc")), sel("initWithSize:"), size)
	img.Send(sel("addRepresentation:"), rep)
	img.Send(sel("setTemplate:"), 1)
	return img
}

// Draw with the system font at launch. Tests also use this path as the
// reference for the composited templates.
func drawText(rep id, d display, arrows bool) {
	st := style()
	graphics := class("NSGraphicsContext")
	graphics.Send(sel("saveGraphicsState"))
	context := graphics.Send(sel("graphicsContextWithBitmapImageRep:"), rep)
	graphics.Send(sel("setCurrentContext:"), context)
	scale(context.Send(sel("CGContext")), 2, 2)

	row := func(arrow string, r rate, y float64) {
		digits := st.symbols[r.number]
		if digits == 0 {
			digits = ns(r.number)
		}
		width := measure(digits, st.measure, st.attrs).X
		if arrows {
			draw(st.symbols[arrow], st.paint, pair{0, y}, st.attrs)
		}
		draw(digits, st.paint, pair{22.5 - width, y}, st.attrs)
		if unit := st.symbols[r.unit]; unit != 0 {
			draw(unit, st.paint, pair{22.5, y}, st.attrs)
		}
	}
	row("↑", d.up, st.baseline+9)
	row("↓", d.down, st.baseline)
	graphics.Send(sel("restoreGraphicsState"))
}

func bitmapBytes(rep id) ([]byte, int) {
	stride := int(rep.Send(sel("bytesPerRow")))
	return unsafe.Slice(bitmapData(rep, sel("bitmapData")), 36*stride), stride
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
