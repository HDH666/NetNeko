package main

import (
	"bytes"
	"encoding/binary"
	"syscall"
	"time"

	"github.com/ebitengine/purego"
)

// Darwin net/if_mib.h: ifmibdata uses four-byte packing, including its
// nested if_data64. Read unaligned counters directly from the byte slice.
const (
	recordSize     = 180
	flagsOffset    = 20
	txOffset       = 124
	rxOffset       = 116
	active         = syscall.IFF_UP | syscall.IFF_RUNNING
	pfLink         = 18
	netlinkGeneric = 0
	ifMIBAllData   = 3
	ifDataGeneral  = 1
	clockMonotonic = 6 // Darwin CLOCK_MONOTONIC includes sleep.
)

var (
	sysctl     func(*int32, uint32, *byte, *uintptr, *byte, uintptr) int32
	clockNanos func(int32) uint64
)

func init() {
	purego.RegisterLibFunc(&sysctl, purego.RTLD_DEFAULT, "sysctl")
	purego.RegisterLibFunc(&clockNanos, purego.RTLD_DEFAULT, "clock_gettime_nsec_np")
}

type reader struct{ buf []byte }

func (r *reader) sample() (links, time.Duration) {
	if r.buf == nil {
		r.buf = make([]byte, 16384)
	}
	mib := [...]int32{syscall.CTL_NET, pfLink, netlinkGeneric, ifMIBAllData, 0, ifDataGeneral}
	for {
		size := uintptr(len(r.buf))
		if sysctl(&mib[0], uint32(len(mib)), &r.buf[0], &size, nil, 0) == 0 {
			return parse(r.buf[:size]), time.Duration(clockNanos(clockMonotonic))
		}
		// Ask the kernel for the required size only if the first read failed.
		if sysctl(&mib[0], uint32(len(mib)), nil, &size, nil, 0) != 0 || size <= uintptr(len(r.buf)) || size > 1<<20 {
			return nil, 0
		}
		r.buf = make([]byte, size)
	}
}

func parse(buf []byte) links {
	if len(buf) == 0 || len(buf)%recordSize != 0 {
		return nil
	}
	out := links{}
	for len(buf) > 0 {
		rec := buf[:recordSize]
		buf = buf[recordSize:]
		n := bytes.IndexByte(rec[:syscall.IFNAMSIZ], 0)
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
