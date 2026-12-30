package machine

import (
	"testing"
	"time"
)

func TestStrongMachinesUseMore(t *testing.T) {
	small := size(2, 2*gb, 8*gb)
	big := size(16, 64*gb, 800*gb)
	if small.CacheBytes >= big.CacheBytes || small.Ahead >= big.Ahead || small.Idle >= big.Idle {
		t.Errorf("small %+v, big %+v", small, big)
	}
	if got := size(4, 8*gb, gb); got.CacheBytes != gb/2 || got.Ahead != 2*time.Minute {
		t.Errorf("tight machine: %+v", got)
	}
	if p := Measure(t.TempDir()); p.CacheBytes <= 0 {
		t.Error("nothing measured")
	}
}

func TestWhatRunsHere(t *testing.T) {
	for _, c := range []struct {
		host        Host
		voice, chat string
	}{
		{Host{1, gb, 20 * gb}, Not, Not},
		{Host{1, 2 * gb, 20 * gb}, Slowly, Not},
		{Host{4, 4 * gb, 20 * gb}, Well, Not},
		{Host{8, 8 * gb, 100 * gb}, Well, Slowly},
		{Host{10, 16 * gb, 100 * gb}, Well, Well},
		{Host{10, 16 * gb, gb / 5}, Not, Well},
		{Host{4, 0, 0}, Well, Slowly},
	} {
		if v, m := c.host.Voice(130<<20), c.host.Chat(); v != c.voice || m != c.chat {
			t.Errorf("%+v: voice %s, chat %s", c.host, v, m)
		}
	}
}
