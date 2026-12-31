package voice

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"atrilo/internal/child"
)

// TestMain also plays the child: it answers each request with one sample, and
// goes silent on the first one when told to.
func TestMain(m *testing.M) {
	flag := os.Getenv("ATRILO_FAKE_CHILD")
	if flag == "" {
		os.Exit(m.Run())
	}
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		if _, err := os.Stat(flag); err != nil {
			os.WriteFile(flag, nil, 0o600)
			select {}
		}
		line, _ := json.Marshal(reply{Samples: 1})
		fmt.Printf("%s\n%s", line, []byte{1, 0})
	}
}

func fake(t *testing.T, hangs bool) *Worker {
	flag := filepath.Join(t.TempDir(), "hung")
	if !hangs {
		os.WriteFile(flag, nil, 0o600)
	}
	w := &Worker{Patience: 300 * time.Millisecond, spawn: func() (*child.Cmd, error) {
		cmd := child.Command(os.Args[0])
		cmd.Env = append(os.Environ(), "ATRILO_FAKE_CHILD="+flag)
		return cmd, nil
	}}
	t.Cleanup(w.Close)
	return w
}

func TestStuckVoiceIsStartedAgain(t *testing.T) {
	w := fake(t, true)
	pcm, _, err := w.Say(context.Background(), "Hello.", "af_heart", 1)
	if err != nil || len(pcm) != 1 {
		t.Fatal(pcm, err)
	}
}

func TestGivingUpOnAStuckVoiceIsImmediate(t *testing.T) {
	w := fake(t, true)
	w.Patience = time.Hour
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	for range 2 {
		at := time.Now()
		if _, _, err := w.Say(ctx, "Hello.", "af_heart", 1); !errors.Is(err, context.DeadlineExceeded) || time.Since(at) > time.Second {
			t.Fatal(err, time.Since(at))
		}
	}
	at := time.Now()
	w.Close()
	if time.Since(at) > 5*time.Second {
		t.Error("closing waited for the stuck voice")
	}
	if _, _, err := w.Say(context.Background(), "Again.", "af_heart", 1); err != nil {
		t.Error("the voice did not come back:", err)
	}
}
