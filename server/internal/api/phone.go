package api

import (
	"net/http"

	"atrilo/internal/reach"
	"rsc.io/qr"
)

// Phone is the address a computer's library has for phones.
type Phone interface {
	State() reach.State
	Set(on bool) error
}

func (s *Server) phone(w http.ResponseWriter, _ *http.Request, _ *User) error {
	if s.Phone == nil {
		return errNotFound
	}
	return reply(w, s.Phone.State())
}

func (s *Server) setPhone(w http.ResponseWriter, r *http.Request, _ *User) error {
	var in struct {
		On bool `json:"on"`
	}
	if err := read(w, r, &in); err != nil {
		return err
	}
	if s.Phone == nil {
		return errNotFound
	}
	if err := s.Phone.Set(in.On); err != nil {
		return err
	}
	return reply(w, s.Phone.State())
}

// phoneCode is the address as a picture a phone's camera reads.
func (s *Server) phoneCode(w http.ResponseWriter, _ *http.Request, _ *User) error {
	if s.Phone == nil {
		return errNotFound
	}
	address := s.Phone.State().Address
	if address == "" {
		return errNotFound
	}
	code, err := qr.Encode(address, qr.M)
	if err != nil {
		return err
	}
	code.Scale = 8
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, err = w.Write(code.PNG())
	return err
}
