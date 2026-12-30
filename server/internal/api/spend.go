package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"atrilo/internal/ai"
)

// How long a service's answer about its allowance is good for.
const planFresh = 5 * time.Minute

type seenPlan struct {
	plan *ai.Plan
	at   time.Time
}

// plan is the key's allowance, asked for at most once in a while.
func (s *Server) plan(ctx context.Context, svc ai.Service) (*ai.Plan, error) {
	key := svc.Provider + "\n" + svc.URL + "\n" + svc.Key
	if v, ok := s.plans.Load(key); ok && time.Since(v.(seenPlan).at) < planFresh {
		return v.(seenPlan).plan, nil
	}
	p, err := svc.Plan(ctx)
	if err != nil {
		return nil, err
	}
	s.plans.Store(key, seenPlan{p, time.Now()})
	return p, nil
}

var errSpent = fail{http.StatusPaymentRequired, "this service's limit is used up. To keep using it, turn off Stop at the limit in Settings, Spending"}

// use is serviceFor, for work that costs.
func (s *Server) use(ctx context.Context, u *User, kind string) (ai.Service, error) {
	svc, info, err := s.serviceFor(u, kind)
	if err != nil {
		return svc, err
	}
	return svc, s.allowed(ctx, u, svc, info.Mine)
}

// allowed refuses a key whose allowance is gone, unless whoever pays for the
// key lets it run on.
func (s *Server) allowed(ctx context.Context, u *User, svc ai.Service, mine bool) error {
	payer := u.ID
	if !mine {
		if err := s.Store.DB.QueryRow("SELECT id FROM users WHERE owner = 1").Scan(&payer); err != nil {
			return err
		}
	}
	var stop string
	if err := s.Store.DB.QueryRow("SELECT value FROM settings WHERE user_id = ? AND key = 'stopAtLimit'", payer).Scan(&stop); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if stop == "no" {
		return nil
	}
	// A service that does not answer about its allowance still gets the request,
	// and refuses it itself if it must.
	if p, err := s.plan(ctx, svc); err == nil && p != nil && p.Used >= p.Limit {
		return errSpent
	}
	return nil
}

type planRow struct {
	Kind     string `json:"kind"`
	Provider string `json:"provider"`
	ai.Plan
}

// plans are the allowances of the person's own keys.
func (s *Server) ownPlans(ctx context.Context, u *User) ([]planRow, error) {
	out := []planRow{}
	seen := map[string]bool{}
	for _, kind := range []string{"voice", "chat"} {
		svc, info, err := s.serviceFor(u, kind)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		// One key used for both is one allowance.
		if !info.Mine || seen[svc.Provider+svc.Key] {
			continue
		}
		seen[svc.Provider+svc.Key] = true
		p, err := s.plan(ctx, svc)
		if err != nil || p == nil {
			continue
		}
		out = append(out, planRow{kind, svc.Provider, *p})
	}
	return out, nil
}
