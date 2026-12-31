package child

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestPipes(t *testing.T) {
	big := strings.Repeat("a line of text\n", 100_000)
	cmd := Command("cat")
	cmd.Stdin = strings.NewReader(big)
	if out, err := cmd.Output(); err != nil || string(out) != big {
		t.Fatalf("got %d bytes of %d, %v", len(out), len(big), err)
	}

	cmd = Command("cat")
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"one\n", "two\n"} { // a conversation, not one go
		io.WriteString(in, s)
		b := make([]byte, 4)
		if _, err := io.ReadFull(out, b); err != nil || string(b) != s {
			t.Fatalf("%q, %v", b, err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	in.Close()
	if rest, err := io.ReadAll(out); err != nil || len(rest) > 0 {
		t.Fatalf("%q, %v", rest, err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestEndings(t *testing.T) {
	_, err := Command("/bin/sh", "-c", "echo why >&2; exit 3").Output()
	var exit *ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 3 || string(exit.Stderr) != "why\n" {
		t.Fatalf("%v", err)
	}
	if err := Command("/no/such/program").Run(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("%v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	began := time.Now()
	if err := CommandContext(ctx, "sleep", "20").Run(); !errors.Is(err, context.DeadlineExceeded) || time.Since(began) > 5*time.Second {
		t.Fatalf("%v after %v", err, time.Since(began))
	}

	// Something it left behind holds the pipe.
	var said bytes.Buffer
	cmd := Command("/bin/sh", "-c", "sleep 20 & echo done")
	cmd.Stdout, cmd.WaitDelay = &said, 200*time.Millisecond
	began = time.Now()
	if err := cmd.Run(); !errors.Is(err, exec.ErrWaitDelay) || said.String() != "done\n" || time.Since(began) > 5*time.Second {
		t.Fatalf("%v, %q after %v", err, said.String(), time.Since(began))
	}
}

func TestSurroundings(t *testing.T) {
	cmd := Command("/bin/sh", "-c", `echo "$HELLO"; read x || echo no input`)
	cmd.Env = []string{"HELLO=there"}
	if out, err := cmd.Output(); err != nil || string(out) != "there\nno input\n" {
		t.Fatalf("%q, %v", out, err)
	}
}
