package reach

import (
	"sync"

	"tailscale.com/safesocket"
)

// inside tells Tailscale's library that the Tailscale it asks is the one in this
// program. Left to find out by itself, it runs lsof before every question, and
// waits for it: a run that hangs then leaves the sign-in unnoticed for good. The
// questions stay in memory, so neither value is ever used.
var inside = sync.OnceFunc(func() { safesocket.SetCredentials("inside", 1, false) })
