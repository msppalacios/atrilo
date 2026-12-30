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

// Host is what the computer has.
type Host struct {
	CPUs   int   `json:"cpus"`
	Memory int64 `json:"memory"` // bytes, 0 when it cannot be told
	Free   int64 `json:"free"`   // bytes on the disk that holds the library
}

// How a host suits a model.
const (
	Well   = "well"
	Slowly = "slowly" // works, with waits
	Not    = "not"
)

const gb = 1 << 30

// Voice says how the built-in voice would run here, with download bytes still
// to fetch. It holds about 0.65 GB while it reads, and one processor of a plain
// server makes speech three times faster than it is heard.
func (h Host) Voice(download int64) string {
	switch {
	case h.Free > 0 && h.Free < download+gb/4, h.Memory > 0 && h.Memory < 9*gb/8:
		return Not
	case h.CPUs < 2, h.Memory > 0 && h.Memory < 5*gb/2:
		return Slowly
	}
	return Well
}

// Chat says how a chat model of a useful size would run here. One takes 5 to 8
// GB on top of what everything else uses.
func (h Host) Chat() string {
	switch {
	case h.Memory > 0 && h.Memory < 15*gb/2:
		return Not
	case h.CPUs < 8, h.Memory > 0 && h.Memory < 15*gb:
		return Slowly
	}
	return Well
}

// Measure looks at the processors, the memory and the free space at dir.
func Measure(dir string) Profile {
	return size(runtime.NumCPU(), memory(), free(dir))
}

// Look measures the host again, since its disk fills up.
func Look(dir string) Host {
	return Host{CPUs: runtime.NumCPU(), Memory: memory(), Free: free(dir)}
}

func free(dir string) int64 {
	var st syscall.Statfs_t
	if syscall.Statfs(dir, &st) != nil {
		return 0
	}
	return int64(uint64(st.Bavail) * uint64(st.Bsize))
}

func size(cpus int, ram, free int64) Profile {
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
