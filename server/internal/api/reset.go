package api

import (
	"crypto/rand"
	"errors"

	"atrilo/internal/store"
)

// ResetPassword gives a forgotten account a new password and signs it out
// everywhere. Only someone who can run commands on the server can do this.
func ResetPassword(st *store.Store, name string) (string, error) {
	pass := rand.Text()[:16]
	res, err := st.DB.Exec("UPDATE users SET pass = ? WHERE name = ?", newHash(pass), name)
	if err != nil {
		return "", err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return "", errors.New("there is no account with that name")
	}
	_, err = st.DB.Exec("DELETE FROM sessions WHERE user_id = (SELECT id FROM users WHERE name = ?)", name)
	return pass, err
}
