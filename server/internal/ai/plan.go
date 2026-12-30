package ai

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

// Plan is how much of a key's allowance is gone, as its service reports it.
type Plan struct {
	Used   float64 `json:"used"`
	Limit  float64 `json:"limit"`
	Unit   string  `json:"unit"`             // "characters" or "usd"
	Resets int64   `json:"resets,omitempty"` // Unix time
}

// Plan asks the service. It is nil for services that do not report an
// allowance, and for keys that have none.
func (s Service) Plan(ctx context.Context) (*Plan, error) {
	base := strings.TrimSuffix(s.URL, "/")
	var address string
	switch s.Provider {
	case "elevenlabs":
		address = base + "/v1/user/subscription"
	case "openrouter":
		address = base + "/key"
	default:
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	res, err := s.do(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var out struct {
		Count int64 `json:"character_count"`
		Limit int64 `json:"character_limit"`
		Next  int64 `json:"next_character_count_reset_unix"`
		Data  struct {
			Limit     *float64 `json:"limit"`
			Remaining *float64 `json:"limit_remaining"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out); err != nil {
		return nil, err
	}
	if s.Provider == "elevenlabs" {
		if out.Limit <= 0 {
			return nil, nil
		}
		return &Plan{Used: float64(out.Count), Limit: float64(out.Limit), Unit: "characters", Resets: out.Next}, nil
	}
	if out.Data.Limit == nil || out.Data.Remaining == nil || *out.Data.Limit <= 0 {
		return nil, nil
	}
	return &Plan{Used: *out.Data.Limit - *out.Data.Remaining, Limit: *out.Data.Limit, Unit: "usd"}, nil
}
