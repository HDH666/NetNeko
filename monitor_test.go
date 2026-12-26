package main

import (
	"encoding/binary"
	"testing"
	"time"
)

func TestRates(t *testing.T) {
	for n, want := range map[uint64]string{0: "0B", 999: "999B", 1000: "1.0K", 1536: "1.5K", 10189: "10K", 1024 * 1000: "1.0M", 1 << 30: "1.0G", ^uint64(0): "16E"} {
		r := formatRate(n)
		if r.number+r.unit != want {
			t.Errorf("%d: %+v want %s", n, r, want)
		}
	}
	for n, want := range map[uint64]string{1023: "1023 B", 1536: "1.5 KB", 1 << 20: "1.00 MB", 1 << 30: "1.00 GB"} {
		if got := formatTotal(n); got != want {
			t.Errorf("%d: %s want %s", n, got, want)
		}
	}
}

func TestSampling(t *testing.T) {
	var m monitor
	const sec = time.Second
	check := func(at time.Duration, sample links, reset bool, up, down string, total counters) {
		t.Helper()
		d := m.record(sample, at, reset)
		if d.up.number+d.up.unit != up || d.down.number+d.down.unit != down || m.total != total {
			t.Fatalf("at %s: %+v total %+v", at, d, m.total)
		}
	}
	check(0, links{"en0": {100, 100}}, false, "–", "–", counters{})
	check(2*sec, links{"en0": {110, 200}, "en1": {900, 500}}, false, "5B", "50B", counters{10, 100})
	check(4*sec, nil, false, "–", "–", counters{10, 100})
	check(6*sec, links{"en0": {130, 202}, "en1": {960, 506}}, false, "20B", "2B", counters{90, 108})
	check(8*sec, links{"en0": {1, 206}}, false, "–", "2B", counters{90, 112})
	check(13*sec, links{"en0": {100, 210}}, false, "–", "–", counters{189, 116})
	check(14*sec, nil, true, "–", "–", counters{})
	check(16*sec, links{"en0": {200, 300}}, false, "–", "–", counters{})
	check(18*sec, links{"en0": {200, 300}}, false, "0B", "0B", counters{})
}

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
	t.Logf("active interfaces: %v", l)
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
