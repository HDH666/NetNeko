package darwin

import (
	"errors"
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo/internal/platform"
	"math"
	"unicode/utf16"
	"unsafe"
)

var errInvalidImage = errors.New("mygo: invalid image data")

type Handler interface {
	Ready()
	Dispatch()
	MenuItemClicked(int)
}
type Backend struct {
	h                         Handler
	app, delegate, menuTarget id
	mainLoop, source          uintptr
	trays                     map[id]*tray
	quitAfterModal            bool
}
type appController struct{ b *Backend }

func (b *Backend) App() appController { return appController{b} }
func New() *Backend {
	load()
	return &Backend{trays: make(map[id]*tray)}
}

func (b *Backend) Init(h Handler, policy string) error {
	b.h = h
	theBackend = b
	registerMenuTarget()
	registerTrayTarget()
	classDef("MyGoAppDelegate", "NSObject", []string{"NSApplicationDelegate"}, []objc.MethodDef{
		method("applicationDidFinishLaunching:", func(self id, _ objc.SEL, n id) { b.h.Ready() }),
	})
	b.app = send(class("NSApplication"), "sharedApplication")
	send(b.app, "setActivationPolicy:", activationPolicy(policy))
	b.delegate = alloc("MyGoAppDelegate")
	send(b.app, "setDelegate:", uintptr(b.delegate))
	b.menuTarget = alloc("MyGoMenuTarget")
	// A run loop source drives the queue of functions posted from other
	// goroutines. It fires in every run loop mode, including while menus
	// are tracked, windows are resized and modal dialogs run.
	b.mainLoop = cfRunLoopGetMain()
	var ctx [10]uintptr // CFRunLoopSourceContext; perform is the last field
	ctx[9] = dispatchCallback
	b.source = cfRunLoopSourceCreate(0, 0, unsafe.Pointer(&ctx[0]))
	cfRunLoopAddSource(b.mainLoop, b.source, kCFRunLoopCommonModes)

	return nil
}

var theBackend *Backend

func (b *Backend) IsMainThread() bool {
	r, _, _ := purego.SyscallN(mainNPFn)
	return int32(r) != 0
}

const (
	nsApplicationActivationPolicyRegular    = 0
	nsApplicationActivationPolicyAccessory  = 1
	nsApplicationActivationPolicyProhibited = 2
)

func activationPolicy(p string) uintptr {
	switch p {
	case "accessory":
		return nsApplicationActivationPolicyAccessory
	case "prohibited":
		return nsApplicationActivationPolicyProhibited
	}
	return nsApplicationActivationPolicyRegular
}

var dispatchCallback = purego.NewCallback(func(info uintptr) {
	withPool(func() {

		theBackend.h.Dispatch()
	})
})

func (b *Backend) Run() error {
	send(b.app, "run")
	return nil
}

func (b *Backend) Quit() {
	if send(b.app, "modalWindow") != 0 {
		// stop: would end the modal session (an app-modal dialog) rather
		// than the event loop: abort the session, and stop once it has
		// unwound (see runPanel).
		b.quitAfterModal = true
		send(b.app, "abortModal")
		return
	}
	send(b.app, "stop:", 0)
	// stop: takes effect after the next event; make sure there is one.
	b.postEvent(0)
}

func (b *Backend) Signal() {
	if b.source != 0 {
		purego.SyscallN(cfRunLoopSourceSignalFn, b.source)
		purego.SyscallN(cfRunLoopWakeUpFn, b.mainLoop)
	}
}

const (
	nsEventTypeApplicationDefined = 15
	wakeSubtype                   = 0x6d67 // 'mg'
)

func (b *Backend) postEvent(subtype int16) {
	withPool(func() {
		ev := msgOtherEvent(class("NSEvent"), sel("otherEventWithType:location:modifierFlags:timestamp:windowNumber:context:subtype:data1:data2:"),
			nsEventTypeApplicationDefined, NSPoint{}, 0, 0, 0, 0, subtype, 0, 0)
		send(b.app, "postEvent:atStart:", uintptr(ev), 1)
	})
}

func inRect(p NSPoint, r NSRect) bool {
	return p.X >= r.Origin.X && p.Y >= r.Origin.Y && p.X < r.Origin.X+r.Size.Width && p.Y < r.Origin.Y+r.Size.Height
}
func units(runes []rune) int {
	n := 0
	for _, r := range runes {
		n += utf16.RuneLen(r)
	}
	return n
}
func nsColor(c platform.Color) id {
	return msgColor(class("NSColor"), sel("colorWithSRGBRed:green:blue:alpha:"),
		float64(c.R)/255, float64(c.G)/255, float64(c.B)/255, float64(c.A)/255)
}
func primaryScreenHeight() float64 {
	screens := send(class("NSScreen"), "screens")
	if sendInt(screens, "count") == 0 {
		return 0
	}
	return msgRect(send(screens, "objectAtIndex:", 0), sel("frame")).Size.Height
}
func rectFromMac(r NSRect) platform.Rect {
	h := primaryScreenHeight()
	return platform.Rect{
		X:      int(math.Round(r.Origin.X)),
		Y:      int(math.Round(h - r.Origin.Y - r.Size.Height)),
		Width:  int(math.Round(r.Size.Width)),
		Height: int(math.Round(r.Size.Height)),
	}
}
