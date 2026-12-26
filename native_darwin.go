package main

// #cgo LDFLAGS: -framework AppKit
// #include "native.h"
import "C"
import (
	"bytes"
	"encoding/binary"
	"time"
	"unsafe"
)

type reader struct{ buf []byte }

func (r *reader) sample() (links, time.Duration) {
	if r.buf == nil {
		r.buf = make([]byte, 16384)
	}
	for {
		size := C.size_t(len(r.buf))
		err := C.snapshot(unsafe.Pointer(&r.buf[0]), &size)
		if err == 0 {
			return parse(r.buf[:size]), time.Duration(C.continuousTime())
		}
		if err != C.ENOMEM || len(r.buf) >= 1<<20 {
			return nil, 0
		}
		r.buf = make([]byte, len(r.buf)*2)
	}
}

// Use SDK offsets because Darwin can pack 64-bit fields on 4-byte boundaries.
const (
	recordSize  = C.sizeof_struct_ifmibdata
	flagsOffset = C.flagsOffset
	txOffset    = C.txOffset
	rxOffset    = C.rxOffset
	active      = C.IFF_UP | C.IFF_RUNNING
)

func parse(buf []byte) links {
	if len(buf) == 0 || len(buf)%recordSize != 0 {
		return nil
	}
	out := links{}
	for len(buf) > 0 {
		rec := buf[:recordSize]
		buf = buf[recordSize:]
		n := bytes.IndexByte(rec[:C.IFNAMSIZ], 0)
		if n < 0 {
			return nil
		}
		if binary.NativeEndian.Uint32(rec[flagsOffset:])&active != active || !physical(rec[:n]) {
			continue
		}
		out[string(rec[:n])] = counters{binary.NativeEndian.Uint64(rec[txOffset:]), binary.NativeEndian.Uint64(rec[rxOffset:])}
	}
	return out
}

func physical(name []byte) bool {
	if len(name) < 3 || name[0] != 'e' || name[1] != 'n' {
		return false
	}
	for _, b := range name[2:] {
		if b < '0' || b > '9' {
			return false
		}
	}
	return true
}

func render(d display) []byte {
	a, b, c, e := C.CString(d.up.number), C.CString(d.up.unit), C.CString(d.down.number), C.CString(d.down.unit)
	defer C.free(unsafe.Pointer(a))
	defer C.free(unsafe.Pointer(b))
	defer C.free(unsafe.Pointer(c))
	defer C.free(unsafe.Pointer(e))
	var n C.int
	data := C.drawRates(a, b, c, e, &n)
	defer C.free(data)
	return C.GoBytes(data, n)
}

func showLoginError(err error) {
	s := C.CString(err.Error())
	defer C.free(unsafe.Pointer(s))
	C.loginError(s)
}
