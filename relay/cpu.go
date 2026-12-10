package main

import (
	"sync"
	"syscall"
	"time"
)

// cpuMeter reports the relay's own CPU use, in percent of one core, averaged over cpuWindow.
// It samples lazily when asked (the /events heartbeat asks every second), so it adds no timer.
// One-second windows, so the page's history shows short spikes.
type cpuMeter struct {
	mu   sync.Mutex
	t0   time.Time
	c0   time.Duration
	pct  float64
	have bool
}

const cpuWindow = time.Second

func cpuTime() time.Duration {
	var ru syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &ru) != nil {
		return 0
	}
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

// percent: the last full window's average, and false until one has passed.
func (m *cpuMeter) percent(now time.Time, used time.Duration) (float64, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.t0.IsZero() {
		m.t0, m.c0 = now, used
		return 0, false
	}
	if dt := now.Sub(m.t0); dt >= cpuWindow {
		m.pct = float64(used-m.c0) / float64(dt) * 100
		m.t0, m.c0, m.have = now, used, true
	}
	return m.pct, m.have
}
