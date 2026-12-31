package reach

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
	"time"

	"tailscale.com/ipn"
	"tailscale.com/tsnet"
)

// What the real service does before anyone signs in: is the address to sign in at always the same?
func TestRealAddress(t *testing.T) {
	short := func(s string) string {
		if s == "" {
			return "-"
		}
		return fmt.Sprintf("%x", sha256.Sum256([]byte(s)))[:6]
	}
	began := time.Now()
	say := func(f string, a ...any) { fmt.Printf("%6.2fs %s\n", time.Since(began).Seconds(), fmt.Sprintf(f, a...)) }
	mask := func(f string, a ...any) string {
		s := fmt.Sprintf(f, a...)
		if i := strings.Index(s, "https://login.tailscale.com/a/"); i >= 0 {
			s = s[:i] + "URL " + short(strings.Fields(s[i:])[0])
		}
		return s
	}
	ts := &tsnet.Server{Hostname: "atrilo-try", Dir: t.TempDir(), UserLogf: func(f string, a ...any) { say("user: %s", mask(f, a...)) },
		Logf: func(f string, a ...any) {
			s := mask(f, a...)
			l := strings.ToLower(s)
			if strings.Contains(l, "auth") || strings.Contains(l, "login") || strings.Contains(l, "register") || strings.Contains(l, "state") {
				if len(s) > 220 {
					s = s[:220]
				}
				say("log: %s", s)
			}
		}}
	if err := ts.Start(); err != nil {
		t.Fatal(err)
	}
	defer ts.Close()
	say("started")
	lc, _ := ts.LocalClient()
	last := ""
	for time.Since(began) < 100*time.Second {
		st, err := lc.StatusWithoutPeers(context.Background())
		now := fmt.Sprint(err)
		if err == nil {
			now = st.BackendState + " " + short(st.AuthURL)
		}
		if now != last {
			say("STATUS %s", now)
			last = now
		}
		time.Sleep(20 * time.Millisecond)
	}
	_ = ipn.Running
}
