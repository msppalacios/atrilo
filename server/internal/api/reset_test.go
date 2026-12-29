package api

import (
	"testing"

	"atrilo/internal/store"
)

func TestResetPassword(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ana", "sam"} {
		if _, err := st.DB.Exec("INSERT INTO users(name, pass) VALUES (?, ?)", name, newHash("old password")); err != nil {
			t.Fatal(err)
		}
	}
	pass, err := ResetPassword(st, "ana")
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"ana": pass, "sam": "old password"} {
		var stored string
		if err := st.DB.QueryRow("SELECT pass FROM users WHERE name = ?", name).Scan(&stored); err != nil || !verify(want, stored) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if _, err := ResetPassword(st, "nobody"); err == nil {
		t.Fatal("reset an account that does not exist")
	}
}
