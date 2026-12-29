package machine

import (
	"testing"
	"time"
)

func TestStrongMachinesUseMore(t *testing.T) {
	const gb = 1 << 30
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
