//go:build darwin && !ios

package darwin

import (
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	cfRunLoopGetMain      func() uintptr
	cfRunLoopSourceCreate func(alloc uintptr, order int, ctx unsafe.Pointer) uintptr
	cfRunLoopAddSource    func(rl, src, mode uintptr)
	cfRelease             func(obj uintptr)
	kCFRunLoopCommonModes uintptr
)
var cfRunLoopSourceSignalFn, cfRunLoopWakeUpFn uintptr

func loadCF() {
	purego.RegisterLibFunc(&cfRunLoopGetMain, libCF, "CFRunLoopGetMain")
	purego.RegisterLibFunc(&cfRunLoopSourceCreate, libCF, "CFRunLoopSourceCreate")
	purego.RegisterLibFunc(&cfRunLoopAddSource, libCF, "CFRunLoopAddSource")
	cfRunLoopSourceSignalFn = mustDlsym(libCF, "CFRunLoopSourceSignal")
	cfRunLoopWakeUpFn = mustDlsym(libCF, "CFRunLoopWakeUp")
	purego.RegisterLibFunc(&cfRelease, libCF, "CFRelease")
	p, err := purego.Dlsym(libCF, "kCFRunLoopCommonModes")
	if err != nil {
		panic(err)
	}
	kCFRunLoopCommonModes = **(**uintptr)(unsafe.Pointer(&p))

}
