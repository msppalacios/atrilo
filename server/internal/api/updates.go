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
	c.until = time.Now().Add(30 * time.Minute)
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
		c.version, c.until = v, time.Now().Add(6*time.Hour)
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

func (s *Server) updates(w http.ResponseWriter, _ *http.Request, u *User) error {
	out := map[string]string{"latest": s.Releases.newest()}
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
