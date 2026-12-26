package main

import (
	"fmt"
	"math"
	"time"
)

type counters struct{ up, down uint64 }
type links map[string]counters
type monitor struct {
	last  links
	at    time.Duration
	total counters
}

type rate struct{ number, unit string }
type display struct{ up, down rate }

func (m *monitor) record(now links, at time.Duration, reset bool) display {
	if reset {
		*m = monitor{}
	}
	missing := rate{"–", ""}
	result := display{missing, missing}
	// Keep the previous counters across transient sysctl failures.
	if now == nil {
		return result
	}
	var delta counters
	var up, down bool
	for id, c := range now {
		old, ok := m.last[id]
		if !ok {
			continue
		}
		if c.up >= old.up {
			delta.up += c.up - old.up
			up = true
		}
		if c.down >= old.down {
			delta.down += c.down - old.down
			down = true
		}
	}
	dt := at - m.at
	m.last, m.at = now, at
	m.total.up += delta.up
	m.total.down += delta.down
	if dt > time.Millisecond && dt < 5*time.Second {
		if up {
			result.up = formatRate(uint64(float64(delta.up) / dt.Seconds()))
		}
		if down {
			result.down = formatRate(uint64(float64(delta.down) / dt.Seconds()))
		}
	}
	return result
}

func formatRate(bytes uint64) rate {
	v, u := float64(bytes), "B"
	for _, unit := range "KMGTPE" {
		if v < 999.5 {
			break
		}
		v /= 1024
		u = string(unit)
	}
	if v < 9.95 && u != "B" {
		return rate{fmt.Sprintf("%.1f", math.Round(v*10)/10), u}
	}
	return rate{fmt.Sprintf("%.0f", math.Round(v)), u}
}

func formatTotal(b uint64) string {
	switch {
	case b < 1<<10:
		return fmt.Sprintf("%d B", b)
	case b < 1<<20:
		return fmt.Sprintf("%.1f KB", float64(b)/(1<<10))
	case b < 1<<30:
		return fmt.Sprintf("%.2f MB", float64(b)/(1<<20))
	default:
		return fmt.Sprintf("%.2f GB", float64(b)/(1<<30))
	}
}
