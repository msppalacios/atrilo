package main

import (
	"bufio"
	"errors"
	"os"
	"os/exec"
	"slices"
	"testing"
	"time"

	"atrilo/internal/store"
)

// Run as another process: holds a library until it is stopped.
func TestHoldLibrary(t *testing.T) {
	dir := os.Getenv("ATRILO_TEST_HOLD")
	if dir == "" {
		return
	}
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	os.Stdout.WriteString("holding\n")
	time.Sleep(time.Minute)
}

func hold(t *testing.T, dir string, args ...string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], slices.Concat([]string{"-test.run=^TestHoldLibrary$"}, args)...)
	cmd.Env = append(os.Environ(), "ATRILO_TEST_HOLD="+dir)
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	if line, _ := bufio.NewReader(out).ReadString('\n'); line != "holding\n" {
		t.Fatalf("the other copy said %q", line)
	}
	return cmd
}

func TestTakeOver(t *testing.T) {
	// A desktop app's server is stopped.
	dir := t.TempDir()
	hold(t, dir, "--", "-stop-with-stdin")
	st, err := takeOver(dir)
	if err != nil {
		t.Fatal(err)
	}
	st.Close()

	// One started by hand is not.
	dir = t.TempDir()
	other := hold(t, dir)
	if _, err := takeOver(dir); !errors.Is(err, store.ErrInUse) {
		t.Fatalf("took over: %v", err)
	}
	if got := holders(dir + "/lock"); !slices.Contains(got, other.Process.Pid) {
		t.Fatalf("the other copy is gone: %v", got)
	}
}
