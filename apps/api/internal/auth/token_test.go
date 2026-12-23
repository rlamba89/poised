package auth

import (
	"testing"
	"time"
)

var (
	secret = []byte("test-secret")
	now    = time.Date(2026, 9, 30, 12, 0, 0, 0, time.UTC)
)

func TestNewSessionToken(t *testing.T) {
	a, err := NewSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := NewSessionToken()
	if len(a) != 43 || a == b {
		t.Errorf("tokens %q and %q: want two different 43-character tokens (32 random bytes)", a, b)
	}
}

func TestHashSessionToken(t *testing.T) {
	a, err := NewSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	h := HashSessionToken(a)
	if len(h) != 32 {
		t.Fatalf("hash is %d bytes, want 32", len(h))
	}
	if string(HashSessionToken(a)) != string(h) {
		t.Error("the same token hashes differently twice")
	}
	if string(h) == a {
		t.Error("the hash is the token itself: the database would hold the cookie")
	}
	b, _ := NewSessionToken()
	if string(HashSessionToken(b)) == string(h) {
		t.Error("two tokens hash the same")
	}
}

// The two limits Rahul chose on 22 Dec (S63 answers 1). They're in auth alone: the browser is told
// the idle one by GET /api/config, so it can't drift from the server's.
func TestStaffSessionLimits(t *testing.T) {
	if StaffIdle != 30*time.Minute {
		t.Errorf("StaffIdle is %v, want 30 minutes (S63 answers 1)", StaffIdle)
	}
	if StaffLife != 12*time.Hour {
		t.Errorf("StaffLife is %v, want 12 hours (S63 answers 1)", StaffLife)
	}
}
