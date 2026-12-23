// Package auth holds the staff and patient session cookies. A staff cookie carries a random
// token; the server keeps only its SHA-256 in staff_sessions, and every request reads that row,
// so Sign out, an admin's "Sign out everywhere" and losing access all end the session at once,
// even for a cookie someone copied (S63). Hospitals and roles always come from the memberships
// table, read on every request.
package auth

import (
	"time"

	"github.com/google/uuid"
)

// CookieName is the httpOnly cookie that holds a staff session's token.
const CookieName = "sj_token"

// StaffIdle is how long a staff session survives without a request (Rahul, 22 Dec: S63 answers 1).
// The web app warns two minutes before.
const StaffIdle = 30 * time.Minute

// StaffLife is how long a staff session lasts however busy it is: signing in again is the only
// way past it (S63 answers 1; before S63 this was the cookie's whole life, auth.TTL).
const StaffLife = 12 * time.Hour

// User is who a staff session belongs to.
type User struct {
	ID   uuid.UUID
	Name string
}

// NewSessionToken returns the random token a staff session's cookie carries: 32 bytes, 43
// characters, like a patient's link token. Only its hash is stored (HashSessionToken).
func NewSessionToken() (string, error) { return NewLinkToken() }

// HashSessionToken is what staff_sessions.token_hash holds for a token: its SHA-256. A plain hash
// is enough, as the token is 32 random bytes and so can't be guessed from its hash.
func HashSessionToken(token string) []byte { return HashLinkToken(token) }
