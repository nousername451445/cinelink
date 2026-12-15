package auth

import (
	"errors"
	"testing"
)

func TestInviteLifecycle(t *testing.T) {
	a := New("phrase")
	token := a.Token()
	if len(token) != 22 {
		t.Fatal("token size")
	}
	if _, e := a.Join(false, token, "wrong", ""); !errors.Is(e, ErrInvite) {
		t.Fatal(e)
	}
	session, e := a.Join(false, token, "phrase", "")
	if e != nil {
		t.Fatal(e)
	}
	for range 3 {
		if _, err := a.Join(false, token, "phrase", ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, e = a.Join(false, token, "phrase", ""); !errors.Is(e, ErrBusy) {
		t.Fatal(e)
	}
	if _, e = a.Join(false, "", "", session); e != nil {
		t.Fatal(e)
	}
	a.Rotate()
	if a.Valid(false, session) || token == a.Token() {
		t.Fatal("old invite survived")
	}
	for range 12 {
		a.Join(false, "wrong", "", "")
	}
	if _, e = a.Join(false, a.Token(), "phrase", ""); !errors.Is(e, ErrRate) {
		t.Fatal("rate limit")
	}
}
