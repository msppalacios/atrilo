// Package reach gives a computer's library an address a phone can reach, over
// Tailscale, and says what is left to do to get one.
package reach

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"tailscale.com/client/local"
	"tailscale.com/ipn"
	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tsnet"
)

// State is where setting up stands. Step is "off", "starting", "signin" (Link
// signs in), "allow" (Link turns on the web address), "ready" or "error".
type State struct {
	Step    string `json:"step"`
	Link    string `json:"link,omitempty"`
	Address string `json:"address,omitempty"`
	Error   string `json:"error,omitempty"`
}

// Phone is the address for phones. On or off is kept in the data folder.
type Phone struct {
	data, name string
	serve      func(net.Listener) error
	address    func(string) // told the address, or ""

	mu    sync.Mutex
	state State
	stop  context.CancelFunc
	done  chan struct{}
}

// New prepares the address. serve answers requests arriving at it.
func New(data, name string, serve func(net.Listener) error, address func(string)) *Phone {
	return &Phone{data: data, name: name, serve: serve, address: address, state: State{Step: "off"}}
}

func (p *Phone) file() string { return filepath.Join(p.data, "phone") }

// Resume turns the address on if it was left on. With ask, it is also turned on
// the first time, when nobody has chosen yet.
func (p *Phone) Resume(ask bool) {
	b, err := os.ReadFile(p.file())
	switch {
	case err == nil && strings.TrimSpace(string(b)) == "on", err != nil && ask:
		if err := p.Set(true); err != nil {
			log.Printf("phone address: %v", err)
		}
	}
}

func (p *Phone) background() string { return filepath.Join(p.data, "background") }

// Background reports whether the desktop app keeps running once it is closed.
// The apps read the same file.
func (p *Phone) Background() bool {
	b, err := os.ReadFile(p.background())
	return err == nil && strings.TrimSpace(string(b)) == "on"
}

// SetBackground chooses it. Off unless chosen.
func (p *Phone) SetBackground(on bool) error {
	if !on {
		if err := os.Remove(p.background()); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	return os.WriteFile(p.background(), []byte("on\n"), 0o600)
}

// State says where things stand.
func (p *Phone) State() State {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state
}

// Set turns the address on or off, and remembers it. Turning on again after a
// failure tries again.
func (p *Phone) Set(on bool) error {
	word := "off"
	if on {
		word = "on"
	}
	if err := os.WriteFile(p.file(), []byte(word+"\n"), 0o600); err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if on && p.stop != nil && p.state.Step != "error" {
		return nil
	}
	p.halt()
	if !on {
		p.state = State{Step: "off"}
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.stop, p.done = cancel, make(chan struct{})
	p.state = State{Step: "starting"}
	go p.run(ctx, p.done)
	return nil
}

// Close stops serving, leaving the choice as it is.
func (p *Phone) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.halt()
}

// halt stops the running attempt and waits for it. p.mu is held.
func (p *Phone) halt() {
	if p.stop == nil {
		return
	}
	p.stop()
	done := p.done
	p.mu.Unlock()
	<-done
	p.mu.Lock()
	p.stop = nil
	p.address("")
}

// report notes a new state, unless this attempt has been stopped.
func (p *Phone) report(ctx context.Context, s State) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if ctx.Err() != nil || s == p.state {
		return
	}
	p.state = s
	switch s.Step {
	case "signin":
		log.Printf("Phone address: sign in at %s", s.Link)
	case "allow":
		log.Printf("Phone address: allow it at %s", s.Link)
	case "ready":
		log.Printf("Atrilo is also at %s", s.Address)
	case "error":
		log.Printf("Phone address: %s", s.Error)
	}
}

func (p *Phone) run(ctx context.Context, done chan struct{}) {
	ts := &tsnet.Server{Hostname: p.name, Dir: filepath.Join(p.data, "tailscale"), Logf: func(string, ...any) {}, UserLogf: log.Printf}
	defer close(done)
	defer ts.Close()
	fail := func(err error) {
		p.report(ctx, State{Step: "error", Error: err.Error()})
		<-ctx.Done()
	}
	if err := ts.Start(); err != nil {
		fail(err)
		return
	}
	lc, err := ts.LocalClient()
	if err != nil {
		fail(err)
		return
	}
	if !p.wait(ctx, lc) {
		return
	}
	// Signed in. Opening the address takes a moment, and must not read as
	// still waiting for the sign-in.
	p.report(ctx, State{Step: "starting"})
	slow := time.AfterFunc(2*time.Minute, func() {
		p.report(ctx, State{Step: "error", Error: "Tailscale did not open the address. Try again."})
	})
	defer slow.Stop()
	ln, err := ts.ListenFunnel("tcp", ":443")
	if err != nil {
		fail(err)
		return
	}
	names := ts.CertDomains()
	if len(names) == 0 {
		fail(os.ErrNotExist)
		return
	}
	slow.Stop()
	address := "https://" + names[0]
	p.address(address)
	p.report(ctx, State{Step: "ready", Address: address})
	stopped := context.AfterFunc(ctx, func() { ln.Close() })
	defer stopped()
	if err := p.serve(ln); err != nil && ctx.Err() == nil && err != http.ErrServerClosed {
		fail(err)
	}
}

// wait follows the sign-in and the permission for a web address, until both are
// there. It reports false when stopped.
func (p *Phone) wait(ctx context.Context, lc *local.Client) bool {
	var allow string
	var asked time.Time
	for {
		st, err := lc.StatusWithoutPeers(ctx)
		if err == nil {
			switch {
			case st.BackendState == ipn.NeedsLogin.String() && st.AuthURL != "":
				p.report(ctx, State{Step: "signin", Link: st.AuthURL})
			case st.BackendState == ipn.NeedsMachineAuth.String():
				p.report(ctx, State{Step: "allow", Link: "https://login.tailscale.com/admin/machines"})
			case st.BackendState == ipn.Running.String():
				if funnels(st) {
					return true
				}
				if time.Since(asked) > 30*time.Second {
					asked = time.Now()
					if q, err := lc.QueryFeature(ctx, "funnel"); err == nil && q.URL != "" {
						allow = q.URL
					}
				}
				link := allow
				if link == "" {
					link = "https://login.tailscale.com/admin/dns"
				}
				p.report(ctx, State{Step: "allow", Link: link})
			case st.BackendState == ipn.Starting.String():
				p.report(ctx, State{Step: "starting"})
			}
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(time.Second):
		}
	}
}

func funnels(st *ipnstate.Status) bool {
	return st.Self != nil && ipn.CheckFunnelAccess(443, st.Self) == nil
}
