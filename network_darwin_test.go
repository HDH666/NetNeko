package main

import (
	"encoding/binary"
	"testing"
)

func TestInterfaces(t *testing.T) {
	for _, name := range []string{"en", "en1a", "lo0", "utun1", "awdl0", "bridge0"} {
		if physical([]byte(name)) {
			t.Fatal(name)
		}
	}
	if !physical([]byte("en12")) {
		t.Fatal("missing ethernet")
	}
	for _, buf := range [][]byte{{1}, {0, 0, 0, 0}, {8, 0, 0, 0}, {4, 0, 0, 0x12}} {
		if parse(buf) != nil {
			t.Fatalf("accepted malformed record %x", buf)
		}
	}
	var r reader
	l, at := r.sample()
	if l == nil || at <= 0 {
		t.Fatal("cannot read network snapshot")
	}
}

func TestLargeCounters(t *testing.T) {
	buf := make([]byte, recordSize)
	copy(buf, "en0")
	binary.NativeEndian.PutUint32(buf[flagsOffset:], active)
	binary.NativeEndian.PutUint64(buf[txOffset:], 1<<34+7)
	binary.NativeEndian.PutUint64(buf[rxOffset:], 1<<33+9)
	if got := parse(buf)["en0"]; got != (counters{1<<34 + 7, 1<<33 + 9}) {
		t.Fatal(got)
	}
}
