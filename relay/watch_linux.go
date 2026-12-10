package main

import (
	"context"
	"encoding/binary"
	"os"
	"slices"
	"syscall"
)

const watchMask = syscall.IN_CLOSE_WRITE | syscall.IN_MOVED_TO | syscall.IN_CREATE |
	syscall.IN_DELETE | syscall.IN_MOVED_FROM | syscall.IN_DELETE_SELF | syscall.IN_MOVE_SELF

// notifyFiles watches dir with inotify and signals on events for the named files. Events
// arrive as struct inotify_event { int wd; uint32 mask, cookie, len; char name[len]; }.
func notifyFiles(ctx context.Context, dir string, names []string) (<-chan struct{}, error) {
	fd, err := syscall.InotifyInit1(syscall.IN_CLOEXEC | syscall.IN_NONBLOCK)
	if err != nil {
		return nil, err
	}
	if _, err := syscall.InotifyAddWatch(fd, dir, watchMask); err != nil {
		syscall.Close(fd)
		return nil, err
	}
	// Non-blocking, so Go's poller owns the reads and Close wakes a blocked Read (closing a
	// raw fd does not, and its number could then be reused under the stale reader).
	f := os.NewFile(uintptr(fd), "inotify")
	ch := make(chan struct{}, 1)
	go func() { <-ctx.Done(); f.Close() }()
	go func() {
		defer close(ch)
		defer f.Close()
		buf := make([]byte, 4096)
		const head = syscall.SizeofInotifyEvent
		for {
			n, err := f.Read(buf)
			if err != nil || n <= 0 {
				return
			}
			hit, gone := false, false
			for off := 0; off+head <= n; {
				mask := binary.NativeEndian.Uint32(buf[off+4:])
				size := int(binary.NativeEndian.Uint32(buf[off+12:]))
				name := buf[off+head : min(off+head+size, n)]
				if i := slices.Index(name, 0); i >= 0 {
					name = name[:i]
				}
				switch {
				case mask&syscall.IN_Q_OVERFLOW != 0:
					hit = true
				case mask&(syscall.IN_DELETE_SELF|syscall.IN_MOVE_SELF|syscall.IN_IGNORED) != 0:
					hit, gone = true, true
				case slices.Contains(names, string(name)):
					hit = true
				}
				off += head + size
			}
			if hit {
				signal(ch)
			}
			if gone {
				return
			}
		}
	}()
	return ch, nil
}
