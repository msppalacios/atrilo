package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"atrilo/internal/ai"
)

type serviceRow struct {
	Kind     string `json:"kind"`
	Provider string `json:"provider"`
	URL      string `json:"url"`
	Model    string `json:"model"`
	HasKey   bool   `json:"hasKey"`
	Shared   bool   `json:"shared"`
	Mine     bool   `json:"mine"`
}

// serviceFor picks the person's own service, or the owner's shared one when the
// owner lets them use it. The key never leaves the server.
func (s *Server) serviceFor(u *User, kind string) (ai.Service, serviceRow, error) {
	row := s.Store.DB.QueryRow(`SELECT s.provider, s.url, s.key, s.model, s.shared, s.user_id = ?1, o.owner FROM services s JOIN users o ON o.id = s.user_id
		WHERE s.kind = ?2 AND (s.user_id = ?1 OR (s.shared = 1 AND o.owner = 1 AND ?3))
		ORDER BY s.user_id = ?1 DESC LIMIT 1`, u.ID, kind, u.MayShare)
	var svc ai.Service
	info := serviceRow{Kind: kind}
	var key []byte
	var fromOwner bool
	if err := row.Scan(&svc.Provider, &svc.URL, &key, &svc.Model, &info.Shared, &info.Mine, &fromOwner); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return svc, info, sql.ErrNoRows
		}
		return svc, info, err
	}
	var err error
	if svc.Key, err = s.Store.Unseal(key); err != nil {
		return svc, info, err
	}
	svc.Local = fromOwner
	info.Provider, info.URL, info.Model, info.HasKey = svc.Provider, svc.URL, svc.Model, len(key) > 0
	if !info.Mine {
		info.URL = "" // a member need not see the owner's address
	}
	return svc, info, nil
}

func (s *Server) services(w http.ResponseWriter, _ *http.Request, u *User) error {
	out := map[string]serviceRow{}
	for _, kind := range []string{"chat", "voice"} {
		_, info, err := s.serviceFor(u, kind)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		out[kind] = info
	}
	return reply(w, map[string]any{"providers": ai.Providers, "services": out})
}

type serviceInput struct {
	Kind, Provider, URL, Key, Model string
	Voice                           string // to try when checking
	Shared                          bool
}

// input fills in what the person left out from what they saved before.
func (s *Server) input(w http.ResponseWriter, r *http.Request, u *User, in *serviceInput) (ai.Service, error) {
	if err := read(w, r, in); err != nil {
		return ai.Service{}, err
	}
	if in.Kind == "" {
		in.Kind = r.PathValue("kind")
	}
	if in.Kind != "chat" && in.Kind != "voice" {
		return ai.Service{}, errNotFound
	}
	var preset *ai.Provider
	for i := range ai.Providers {
		p := &ai.Providers[i]
		if p.ID == in.Provider && (p.Chat && in.Kind == "chat" || p.Voice && in.Kind == "voice") {
			preset = p
		}
	}
	if preset == nil {
		return ai.Service{}, bad("choose a service")
	}
	if in.URL == "" {
		in.URL = preset.URL
	}
	if len(in.URL) > 500 || len(in.Key) > 1000 || len(in.Model) > 200 {
		return ai.Service{}, bad("that is too long")
	}
	svc := ai.Service{Provider: in.Provider, URL: in.URL, Key: in.Key, Model: in.Model, Local: u.Owner}
	if in.Key == "" {
		var key []byte
		// One key serves every job at an address. It is only ever reused for that
		// same address, so it cannot be sent elsewhere.
		err := s.Store.DB.QueryRow("SELECT key FROM services WHERE user_id = ? AND url = ? ORDER BY kind = ? DESC LIMIT 1", u.ID, in.URL, in.Kind).Scan(&key)
		if err == nil {
			if svc.Key, err = s.Store.Unseal(key); err != nil {
				return svc, err
			}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return svc, err
		}
	}
	if err := svc.Check(); err != nil {
		return svc, bad("%v", err)
	}
	return svc, nil
}

func (s *Server) putService(w http.ResponseWriter, r *http.Request, u *User) error {
	var in serviceInput
	svc, err := s.input(w, r, u, &in)
	if err != nil {
		return err
	}
	if in.Kind == "chat" && svc.Model == "" {
		return bad("choose a model")
	}
	_, err = s.Store.DB.Exec(`INSERT INTO services(user_id, kind, provider, url, key, model, shared) VALUES (?,?,?,?,?,?,?)
		ON CONFLICT(user_id, kind) DO UPDATE SET provider = excluded.provider, url = excluded.url, key = excluded.key, model = excluded.model, shared = excluded.shared`,
		u.ID, in.Kind, svc.Provider, svc.URL, s.Store.Seal(svc.Key), svc.Model, in.Shared && u.Owner)
	if err != nil {
		return err
	}
	if in.Key != "" { // a new key replaces the old one for every job at this address
		if _, err := s.Store.DB.Exec("UPDATE services SET key = ? WHERE user_id = ? AND url = ?", s.Store.Seal(svc.Key), u.ID, svc.URL); err != nil {
			return err
		}
	}
	return ok(w)
}

func (s *Server) deleteService(w http.ResponseWriter, r *http.Request, u *User) error {
	if err := changed(s.Store.DB.Exec("DELETE FROM services WHERE user_id = ? AND kind = ?", u.ID, r.PathValue("kind"))); err != nil {
		return err
	}
	return ok(w)
}

// checkService returns what can be picked, and tries the key on the job itself,
// because a key may be allowed one and not the other.
func (s *Server) checkService(w http.ResponseWriter, r *http.Request, u *User) error {
	var in serviceInput
	svc, err := s.input(w, r, u, &in)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	out := map[string]any{}
	// A key may be barred from listing and still do the job, so this is no verdict.
	models, listErr := svc.Models(ctx, in.Kind)
	out["models"] = models
	switch in.Kind {
	case "chat":
		if svc.Model == "" && len(models) > 0 && (models[0].Pick || len(models) == 1) {
			svc.Model = models[0].ID
		}
		if svc.Model == "" {
			if err = listErr; err == nil {
				out["message"] = "Pick a model."
			}
			break
		}
		out["model"] = svc.Model
		_, err = svc.Chat(ctx, []ai.Message{{Role: "user", Content: "Reply with OK."}}, func(string) {})
		out["works"] = err == nil
	case "voice":
		voices, err := svc.Voices(ctx)
		if err != nil {
			out["works"], out["message"] = false, err.Error()
			break
		}
		out["voices"] = voices
		name := in.Voice
		if name == "" && len(voices) > 0 {
			name = voices[0].ID
		}
		if name == "" {
			out["message"] = "Type the name of a voice, then check again."
			break
		}
		const hello = "Hello."
		_, err = svc.Speak(ctx, hello, name)
		if err == nil {
			s.count(u, "voice", len(hello))
		}
		out["works"] = err == nil
		if err != nil {
			out["message"] = err.Error()
		}
		return reply(w, out)
	}
	if err != nil {
		out["message"] = err.Error()
	}
	return reply(w, out)
}

func (s *Server) count(u *User, kind string, amount int) {
	s.Store.DB.Exec(`INSERT INTO usage(user_id, kind, day, amount) VALUES (?,?,?,?)
		ON CONFLICT(user_id, kind, day) DO UPDATE SET amount = amount + excluded.amount`, u.ID, kind, today(), amount)
}

// usage reports characters sent to services this month.
func (s *Server) usage(w http.ResponseWriter, r *http.Request, u *User) error {
	rows, err := s.Store.DB.Query(`SELECT p.name, k.kind, sum(k.amount) FROM usage k JOIN users p ON p.id = k.user_id
		WHERE substr(k.day, 1, 7) = ? AND (k.user_id = ? OR ?) GROUP BY p.name, k.kind ORDER BY p.name`, today()[:7], u.ID, u.Owner)
	if err != nil {
		return err
	}
	defer rows.Close()
	type row struct {
		Name   string `json:"name"`
		Kind   string `json:"kind"`
		Amount int64  `json:"amount"`
	}
	out := []row{}
	for rows.Next() {
		var x row
		if err := rows.Scan(&x.Name, &x.Kind, &x.Amount); err != nil {
			return err
		}
		out = append(out, x)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	// The same, day by day.
	rows, err = s.Store.DB.Query(`SELECT cast(substr(day, 9, 2) AS INTEGER), kind, sum(amount) FROM usage
		WHERE substr(day, 1, 7) = ? AND (user_id = ? OR ?) GROUP BY day, kind ORDER BY day`, today()[:7], u.ID, u.Owner)
	if err != nil {
		return err
	}
	defer rows.Close()
	type day struct {
		Day    int    `json:"day"`
		Kind   string `json:"kind"`
		Amount int64  `json:"amount"`
	}
	days := []day{}
	for rows.Next() {
		var x day
		if err := rows.Scan(&x.Day, &x.Kind, &x.Amount); err != nil {
			return err
		}
		days = append(days, x)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	plans, err := s.ownPlans(r.Context(), u)
	if err != nil {
		return err
	}
	return reply(w, map[string]any{"sent": out, "days": days, "plans": plans})
}

var settingKeys = map[string]bool{"talking": true, "voice": true, "serviceVoice": true, "useService": true, "sound": true, "soundLevel": true,
	"size": true, "theme": true, "speed": true, "streaks": true, "short": true, "onboarded": true, "spacing": true, "brightness": true,
	"warnNear": true, "stopAtLimit": true, "turn": true, "goal": true, "mark": true, "hiddenVoices": true}

func (s *Server) settings(uid int64) (map[string]string, error) {
	rows, err := s.Store.DB.Query("SELECT key, value FROM settings WHERE user_id = ?", uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

func (s *Server) getSettings(w http.ResponseWriter, _ *http.Request, u *User) error {
	m, err := s.settings(u.ID)
	if err != nil {
		return err
	}
	return reply(w, m)
}

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request, u *User) error {
	var in map[string]string
	if err := read(w, r, &in); err != nil {
		return err
	}
	for k, v := range in {
		most := 200
		if k == "hiddenVoices" { // a list, and a service can have hundreds
			most = 20_000
		}
		if !settingKeys[k] || len(v) > most {
			return bad("unknown setting")
		}
		if _, err := s.Store.DB.Exec("INSERT INTO settings(user_id, key, value) VALUES (?,?,?) ON CONFLICT DO UPDATE SET value = excluded.value", u.ID, k, v); err != nil {
			return err
		}
	}
	return ok(w)
}
