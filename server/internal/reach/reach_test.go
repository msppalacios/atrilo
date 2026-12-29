package reach

import (
	"net"
	"os"
	"testing"
)

func TestChoiceIsKept(t *testing.T) {
	p := New(t.TempDir(), "atrilo-test", func(net.Listener) error { return nil }, func(string) {})
	if p.Background() {
		t.Fatal("running in the background must be off until chosen")
	}
	if err := p.SetBackground(true); err != nil || !p.Background() {
		t.Fatal(err)
	}
	if err := p.SetBackground(false); err != nil || p.Background() {
		t.Fatal(err)
	}
	p.Resume(false)
	if p.State().Step != "off" {
		t.Fatal(p.State())
	}
	if err := p.Set(false); err != nil {
		t.Fatal(err)
	}
	// Once someone has chosen off, asking at start does not turn it on.
	p.Resume(true)
	if p.State().Step != "off" {
		t.Fatal(p.State())
	}
	if b, _ := os.ReadFile(p.file()); string(b) != "off\n" {
		t.Fatalf("%q", b)
	}
}
