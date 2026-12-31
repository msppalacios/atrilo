package reach

import (
	"net"
	"net/http/httptest"
	"testing"
	"time"

	"tailscale.com/net/netns"
	"tailscale.com/tstest/integration"
	"tailscale.com/tstest/integration/testcontrol"
	"tailscale.com/types/logger"
)

// Signing in from the browser must be noticed by the app that is waiting.
func TestSignInIsNoticed(t *testing.T) {
	netns.SetEnabled(false)
	t.Cleanup(func() { netns.SetEnabled(true) })
	control := &testcontrol.Server{
		RequireAuth: true,
		DERPMap:     integration.RunDERPAndSTUN(t, logger.Discard, "127.0.0.1"),
		Logf:        logger.Discard,
	}
	control.HTTPTestServer = httptest.NewUnstartedServer(control)
	control.HTTPTestServer.Start()
	defer control.HTTPTestServer.Close()

	p := New(t.TempDir(), "atrilo-test", func(net.Listener) error { return nil }, func(string) {})
	p.control = control.HTTPTestServer.URL
	if err := p.Set(true); err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	until := func(what string, ok func(State) bool) State {
		t.Helper()
		began := time.Now()
		for time.Since(began) < 30*time.Second {
			if s := p.State(); ok(s) {
				t.Log(what, time.Since(began).Round(100*time.Millisecond), s)
				return s
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("%s: still %+v", what, p.State())
		return State{}
	}
	s := until("asked to sign in", func(s State) bool { return s.Step == "signin" })
	if !control.CompleteAuth(s.Link) {
		t.Fatal("the sign-in was not taken")
	}
	until("moved on", func(s State) bool { return s.Step == "allow" })
}
