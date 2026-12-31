package reach

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
<<<<<<< HEAD
	"runtime"
=======
>>>>>>> feature/after-040
	"testing"
	"time"

	"tailscale.com/derp/derpserver"
	"tailscale.com/net/netns"
	"tailscale.com/tailcfg"
	"tailscale.com/tstest/integration/testcontrol"
	"tailscale.com/types/key"
	"tailscale.com/types/logger"
)

// Signing in from the browser must be noticed by the app that is waiting.
func TestSignInIsNoticed(t *testing.T) {
	netns.SetEnabled(false)
	t.Cleanup(func() { netns.SetEnabled(true) })
	control := &testcontrol.Server{
		RequireAuth: true,
		DERPMap:     relay(t),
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
<<<<<<< HEAD
		buf := make([]byte, 1<<20)
		println(string(buf[:runtime.Stack(buf, true)]))
=======
>>>>>>> feature/after-040
		t.Fatalf("%s: still %+v", what, p.State())
		return State{}
	}
	s := until("asked to sign in", func(s State) bool { return s.Step == "signin" })
<<<<<<< HEAD
	time.Sleep(25 * time.Second) // a person signs in
	if !control.CompleteAuth(s.Link) {
		t.Fatal("the sign-in was not taken")
	}
	until("moved on", func(s State) bool { return s.Step == "allow" || s.Step == "error" })
=======
	if !control.CompleteAuth(s.Link) {
		t.Fatal("the sign-in was not taken")
	}
	until("moved on", func(s State) bool { return s.Step == "allow" })
>>>>>>> feature/after-040
}

// relay is a stand-in for Tailscale's own relays, which a computer must reach to
// count as connected.
func relay(t *testing.T) *tailcfg.DERPMap {
	d := derpserver.New(key.NewNode(), logger.Discard)
	srv := httptest.NewUnstartedServer(derpserver.Handler(d))
	srv.Config.ErrorLog = logger.StdLogger(logger.Discard)
	srv.Config.TLSNextProto = make(map[string]func(*http.Server, *tls.Conn, http.Handler))
	srv.StartTLS()
	t.Cleanup(func() {
		srv.CloseClientConnections()
		srv.Close()
		d.Close()
	})
<<<<<<< HEAD
	return &tailcfg.DERPMap{Regions: map[tailcfg.DERPRegionID]*tailcfg.DERPRegion{1: {RegionID: 1, RegionCode: "test", Nodes: []*tailcfg.DERPNode{{
=======
	return &tailcfg.DERPMap{Regions: map[int]*tailcfg.DERPRegion{1: {RegionID: 1, RegionCode: "test", Nodes: []*tailcfg.DERPNode{{
>>>>>>> feature/after-040
		Name: "t1", RegionID: 1, HostName: "127.0.0.1", IPv4: "127.0.0.1", IPv6: "none", STUNPort: -1,
		DERPPort: srv.Listener.Addr().(*net.TCPAddr).Port, InsecureForTests: true,
	}}}}}
}
