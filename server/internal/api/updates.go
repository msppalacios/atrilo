package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Releases looks up the newest published version. It asks only when someone
// opens Settings, and keeps the answer for hours.
type Releases struct {
	// Latest is the address that describes the newest release. Empty: never ask.
	Latest string
	// Page is where a person downloads it.
	Page string

	mu      sync.Mutex
	version string
	until   time.Time
	asked   time.Time
	failed  bool
}

// again forgets how long the last answer holds, so someone who asks gets a new
// one. Once a minute at most.
func (c *Releases) again() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Since(c.asked) > time.Minute {
		c.until = time.Time{}
	}
}

func (c *Releases) lost() bool {
	if c == nil || c.Latest == "" {
		return true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.failed
}

func (c *Releases) newest() string {
	if c == nil || c.Latest == "" {
		return ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Now().Before(c.until) {
		return c.version
	}
	// Ask again soon if this fails, and keep the last answer meanwhile.
	c.asked = time.Now()
	c.until = c.asked.Add(30 * time.Minute)
	c.failed = true
	req, err := http.NewRequest(http.MethodGet, c.Latest, nil)
	if err != nil {
		return c.version
	}
	req.Header.Set("User-Agent", "Atrilo")
	res, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return c.version
	}
	defer res.Body.Close()
	var out struct {
		Tag string `json:"tag_name"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out) != nil {
		return c.version
	}
	if v := strings.TrimPrefix(out.Tag, "v"); parseVersion(v) != nil {
		c.version, c.until, c.failed = v, time.Now().Add(6*time.Hour), false
	}
	return c.version
}

// parseVersion reads 1.2.3, or nothing.
func parseVersion(v string) []int {
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return nil
	}
	out := make([]int, 3)
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil
		}
		out[i] = n
	}
	return out
}

func (s *Server) updates(w http.ResponseWriter, r *http.Request, u *User) error {
	if r.URL.Query().Has("now") {
		s.Releases.again()
	}
	out := map[string]string{"latest": s.Releases.newest()}
	if r.URL.Query().Has("now") && s.Releases.lost() {
		out["failed"] = "yes"
	}
	if s.Releases != nil {
		out["page"] = s.Releases.Page
	}
	// How this server was installed decides how the owner updates it.
	if u.Owner {
		out["server"] = s.Version
		out["install"] = s.Install
	}
	return reply(w, out)
}
