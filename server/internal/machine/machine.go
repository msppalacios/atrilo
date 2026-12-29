// Package machine sizes Atrilo to the computer it runs on: a strong one uses
// what it has, a small one is not crowded.
package machine

import (
	"runtime"
	"syscall"
	"time"
)

// Profile is what Atrilo lets itself use.
type Profile struct {
	CacheBytes int64         // saved speech
	Ahead      time.Duration // speech made before it is asked for
	Idle       time.Duration // how long the voice stays loaded after use
}

// Measure looks at the processors, the memory and the free space at dir.
func Measure(dir string) Profile {
	var free int64
	var st syscall.Statfs_t
	if syscall.Statfs(dir, &st) == nil {
		free = int64(uint64(st.Bavail) * uint64(st.Bsize))
	}
	return size(runtime.NumCPU(), memory(), free)
}

func size(cpus int, ram, free int64) Profile {
	const gb = 1 << 30
	p := Profile{CacheBytes: 2 * gb, Ahead: 2 * time.Minute, Idle: 3 * time.Minute}
	if free > 0 {
		// A tenth of what is free, and always room for a few books.
		p.CacheBytes = min(max(free/10, gb/2), 100*gb)
	}
	// The voice takes under 1 GB; keep it ready where that is a small share.
	switch {
	case ram >= 24*gb:
		p.Idle = time.Hour
	case ram >= 12*gb:
		p.Idle = 15 * time.Minute
	}
	switch {
	case cpus >= 12:
		p.Ahead = 30 * time.Minute
	case cpus >= 8:
		p.Ahead = 10 * time.Minute
	}
	return p
}
