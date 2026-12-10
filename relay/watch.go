package main

import (
	"context"
	"path/filepath"
	"time"
)

// watchFiles signals when any of the named files in dir is written, replaced, created or
// removed. On Linux it uses inotify, so the relay sleeps until something changes; where that
// is not available (another OS, a missing folder) it falls back to a tick every `fallback`.
// Signals coalesce: a burst of changes wakes the reader once. The channel closes with ctx, or
// when the watched folder itself goes away.
func watchFiles(ctx context.Context, dir string, names []string, fallback time.Duration) <-chan struct{} {
	if ch, err := notifyFiles(ctx, filepath.Clean(dir), names); err == nil {
		return ch
	}
	ch := make(chan struct{}, 1)
	go func() {
		defer close(ch)
		t := time.NewTicker(fallback)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				signal(ch)
			}
		}
	}()
	return ch
}

func signal(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}
