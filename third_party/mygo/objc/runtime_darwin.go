// Package objc binds the fixed set of Objective-C calls used by MyGo's
// macOS tray and its template renderer. No ivars or dynamic method inference.
package objc

import "github.com/ebitengine/purego"

type ID uintptr
type SEL uintptr

var (
	GetClass      func(string) ID
	RegisterName  func(string) SEL
	sendAddr      uintptr
	allocateClass func(ID, string, uintptr) ID
	registerClass func(ID)
	addMethod     func(ID, SEL, uintptr, string) bool
	getProtocol   func(string) uintptr
	addProtocol   func(ID, uintptr) bool
)

func init() {
	lib, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		panic(err)
	}
	purego.RegisterLibFunc(&GetClass, lib, "objc_getClass")
	purego.RegisterLibFunc(&RegisterName, lib, "sel_registerName")
	sendAddr, err = purego.Dlsym(lib, "objc_msgSend")
	if err != nil {
		panic(err)
	}
	purego.RegisterLibFunc(&allocateClass, lib, "objc_allocateClassPair")
	purego.RegisterLibFunc(&registerClass, lib, "objc_registerClassPair")
	purego.RegisterLibFunc(&addMethod, lib, "class_addMethod")
	purego.RegisterLibFunc(&getProtocol, lib, "objc_getProtocol")
	purego.RegisterLibFunc(&addProtocol, lib, "class_addProtocol")
}

// Send is for the renderer's zero-, one- and two-word messages only.
// Floats, structures and Go pointers require a typed function binding.
func (i ID) Send(cmd SEL, args ...ID) ID {
	var words [4]uintptr
	words[0], words[1] = uintptr(i), uintptr(cmd)
	for n, arg := range args {
		words[n+2] = uintptr(arg)
	}
	result, _, _ := purego.SyscallN(sendAddr, words[:len(args)+2]...)
	return ID(result)
}

type MethodDef struct {
	cmd      SEL
	callback uintptr
	encoding string
}

// Action binds a void method receiving a single object, e.g. an NSMenuItem.
func Action(selector string, fn func(ID, SEL, ID)) MethodDef {
	return MethodDef{RegisterName(selector), purego.NewCallback(fn), "v@:@"}
}

func Observer(fn func(ID, SEL, ID, ID, ID, uintptr)) MethodDef {
	return MethodDef{RegisterName("observeValueForKeyPath:ofObject:change:context:"), purego.NewCallback(fn), "v@:@@@^v"}
}

func Register(name string, protocol string, methods ...MethodDef) {
	c := allocateClass(GetClass("NSObject"), name, 0)
	if c == 0 {
		panic("cannot allocate " + name)
	}
	if protocol != "" {
		p := getProtocol(protocol)
		if p == 0 || !addProtocol(c, p) {
			panic("cannot attach " + protocol)
		}
	}
	for _, m := range methods {
		if !addMethod(c, m.cmd, m.callback, m.encoding) {
			panic("cannot bind method for " + name)
		}
	}
	registerClass(c)
}
