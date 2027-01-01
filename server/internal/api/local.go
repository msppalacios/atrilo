package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"atrilo/internal/ai"
	"atrilo/internal/machine"
	"atrilo/internal/voice"
)

// program is a model program already running on this computer.
type program struct {
	Provider string      `json:"provider"`
	Name     string      `json:"name"`
	Models   []ai.Option `json:"models"`
}

// localModels is where the usual programs listen: the presets that run here.
func localModels() (out []ai.Provider) {
	for _, p := range ai.Providers {
		if p.Plan == "here" {
			out = append(out, p)
		}
	}
	return out
}

// local lists the model programs on this computer, so their models are used
// and nothing is downloaded twice.
func (s *Server) local(w http.ResponseWriter, r *http.Request, _ *User) error {
	ctx, cancel := context.WithTimeout(r.Context(), 1500*time.Millisecond)
	defer cancel()
	programs := localModels()
	out := make([]*program, len(programs))
	var wait sync.WaitGroup
	for i, p := range programs {
		wait.Go(func() {
			if models := modelsAt(ctx, p.URL+"/models"); len(models) > 0 {
				out[i] = &program{p.ID, p.Name, models}
			}
		})
	}
	wait.Wait()
	list := []*program{}
	for _, f := range out {
		if f != nil {
			list = append(list, f)
		}
	}
	return reply(w, list)
}

func modelsAt(ctx context.Context, url string) []ai.Option {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	var in struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&in) != nil {
		return nil
	}
	var out []ai.Option
	for _, m := range in.Data {
		if len(out) < 200 {
			out = append(out, ai.Option{ID: m.ID, Name: m.ID})
		}
	}
	return out
}

// voiceStorage says what the built-in voice takes, or would take, on disk, and
// how it and a chat model would run on this computer.
func (s *Server) voiceStorage(w http.ResponseWriter, _ *http.Request, u *User) error {
	needed := int64(voice.Needed()) // in MB
	host := machine.Look(filepath.Dir(s.VoiceDir))
	out := map[string]any{"kept": voice.Kept(s.VoiceDir), "needed": needed, "voice": host.Voice(needed << 20), "chat": host.Chat()}
	if u.Owner {
		out["host"] = host
	}
	return reply(w, out)
}

func (s *Server) removeVoice(w http.ResponseWriter, _ *http.Request, _ *User) error {
	downloading.Lock()
	defer downloading.Unlock()
	s.Worker.Close()
	if err := voice.Remove(s.VoiceDir); err != nil {
		return err
	}
	return ok(w)
}
