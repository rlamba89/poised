//go:build integration

package httpapi_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
	"github.com/rlamba89/poised/apps/api/internal/auth"
)

// Staff sessions held in the database (session S63; NFR-04, NFR-05). A staff session is a
// staff_sessions row and the cookie carries a random token, so Sign out, an admin's "Sign out
// everywhere" and losing the last access all end it at once, even for a cookie someone copied.
// The limits are Rahul's (22 Dec, answers 1): 30 minutes idle, 12 hours at most.

// openSessions is how many sessions the person has open.
func openSessions(t *testing.T, w *staffWorld, u apitest.User) int {
	t.Helper()
	return count(t, w.c.DB, `SELECT count(*) FROM staff_sessions WHERE user_id = $1 AND ended_at IS NULL`, u.ID)
}

func TestStaffSessionIsARow(t *testing.T) {
	t.Parallel()
	w := newStaffWorld(t)

	t.Run("signing in writes a row, and the cookie's token is nowhere in it", func(t *testing.T) {
		zoe := w.fx.User(t, w.a1, "clinician")
		theirs := w.c.LoginAs(t, zoe)
		token := theirs.Cookie(auth.CookieName, "/")
		if token == "" {
			t.Fatal("no session cookie after signing in")
		}
		var hash []byte
		var created, lastSeen, expires time.Time
		if err := w.c.DB.QueryRow(t.Context(),
			`SELECT token_hash, created_at, last_seen_at, expires_at FROM staff_sessions WHERE user_id = $1`,
			zoe.ID).Scan(&hash, &created, &lastSeen, &expires); err != nil {
			t.Fatal(err)
		}
		if string(hash) != string(auth.HashSessionToken(token)) {
			t.Error("token_hash isn't the cookie's token hashed")
		}
		if string(hash) == token {
			t.Error("the row holds the token itself")
		}
		if got := expires.Sub(created); got != auth.StaffLife {
			t.Errorf("the session ends %v after it started, want %v", got, auth.StaffLife)
		}
		// Every request counts as activity.
		w.c.Clock.Add(5 * time.Minute)
		theirs.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
		var after time.Time
		if err := w.c.DB.QueryRow(t.Context(),
			`SELECT last_seen_at FROM staff_sessions WHERE user_id = $1`, zoe.ID).Scan(&after); err != nil {
			t.Fatal(err)
		}
		if !after.After(lastSeen) {
			t.Error("last_seen_at didn't move: an idle session would end while the person is working")
		}
	})

	t.Run("a copied cookie stops working once that session is signed out", func(t *testing.T) {
		theirs := w.c.LoginAs(t, w.cara)
		copied := w.c.WithCookie(t, auth.CookieName, theirs.Cookie(auth.CookieName, "/"), "/")
		copied.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
		theirs.Do("POST", "/api/logout", nil).Want(t, http.StatusNoContent)
		refused(t, copied.Do("GET", "/api/me", nil), http.StatusUnauthorized)
	})

	t.Run("a made-up token is refused, and no row is written for it", func(t *testing.T) {
		before := count(t, w.c.DB, `SELECT count(*) FROM staff_sessions`)
		made, err := auth.NewSessionToken()
		if err != nil {
			t.Fatal(err)
		}
		refused(t, w.c.WithCookie(t, auth.CookieName, made, "/").Do("GET", "/api/me", nil), http.StatusUnauthorized)
		refused(t, w.c.WithCookie(t, auth.CookieName, "", "/").Do("GET", "/api/me", nil), http.StatusUnauthorized)
		if after := count(t, w.c.DB, `SELECT count(*) FROM staff_sessions`); after != before {
			t.Errorf("sessions went from %d to %d: a made-up cookie wrote a row", before, after)
		}
	})

	t.Run("signing out ends only that browser's session", func(t *testing.T) {
		one, two := w.c.LoginAs(t, w.sup), w.c.LoginAs(t, w.sup)
		one.Do("POST", "/api/logout", nil).Want(t, http.StatusNoContent)
		refused(t, one.Do("GET", "/api/me", nil), http.StatusUnauthorized)
		two.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
	})
}

func TestStaffSessionExpiry(t *testing.T) {
	t.Parallel()
	w := newStaffWorld(t)

	t.Run("30 minutes without a request ends it", func(t *testing.T) {
		theirs := w.c.LoginAs(t, w.cara)
		w.c.Clock.Add(auth.StaffIdle - time.Minute)
		theirs.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
		w.c.Clock.Add(auth.StaffIdle + time.Minute)
		refused(t, theirs.Do("GET", "/api/me", nil), http.StatusUnauthorized)
	})

	t.Run("12 hours ends it however busy it is", func(t *testing.T) {
		theirs := w.c.LoginAs(t, w.cara)
		for range 25 { // a request every 25 minutes, so it is never idle for 30
			w.c.Clock.Add(25 * time.Minute)
			theirs.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
		}
		w.c.Clock.Add(auth.StaffLife) // well past the absolute end
		refused(t, theirs.Do("GET", "/api/me", nil), http.StatusUnauthorized)
	})

	t.Run("an ended session can't be revived by signing in again in another browser", func(t *testing.T) {
		theirs := w.c.LoginAs(t, w.cara)
		w.c.Clock.Add(auth.StaffIdle + time.Minute)
		w.c.LoginAs(t, w.cara).Do("GET", "/api/me", nil).Want(t, http.StatusOK)
		refused(t, theirs.Do("GET", "/api/me", nil), http.StatusUnauthorized)
	})
}

// The five cases for POST /api/o/{oid}/staff/{uid}/sign-out.
func TestSignOutStaffEverywhere(t *testing.T) {
	t.Parallel()
	w := newStaffWorld(t)
	// A person of their own, so signing them out everywhere doesn't end the world's own clients.
	zoe := w.fx.User(t, w.a1, "clinician")
	path := staffPath(w.a1.Org, "/"+zoe.ID.String()+"/sign-out")

	t.Run("happy path: every session that person has open ends", func(t *testing.T) {
		one, two := w.c.LoginAs(t, zoe), w.c.LoginAs(t, zoe)
		one.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
		r := w.adaC.Do("POST", path, nil)
		r.Want(t, http.StatusOK)
		var out struct{ Ended int }
		r.Decode(t, &out)
		if out.Ended != 2 {
			t.Errorf("ended = %d, want 2", out.Ended)
		}
		refused(t, one.Do("GET", "/api/me", nil), http.StatusUnauthorized)
		refused(t, two.Do("GET", "/api/me", nil), http.StatusUnauthorized)
		if n := openSessions(t, w, zoe); n != 0 {
			t.Errorf("%d sessions are still open", n)
		}
		// Their access is untouched: they sign in again.
		w.c.LoginAs(t, zoe).Do("GET", "/api/me", nil).Want(t, http.StatusOK)
		// It is audited, as the admin acting on someone else's sign-in.
		if n := count(t, w.c.DB, `SELECT count(*) FROM audit_log WHERE action = 'session.end_all' AND org_id = $1 AND user_id = $2`,
			w.a1.Org, w.ada.ID); n == 0 {
			t.Error("no session.end_all row in the audit log")
		}
	})

	t.Run("no sign-in", func(t *testing.T) {
		refused(t, w.c.Do("POST", path, nil), http.StatusUnauthorized)
	})

	t.Run("wrong role: a super clinician, a clinician and an admin of one hospital can't", func(t *testing.T) {
		theirs := w.c.LoginAs(t, zoe)
		for _, c := range []*apitest.Client{w.supC, w.caraC, w.hosAdminC} {
			refused(t, c.Do("POST", path, nil), http.StatusForbidden)
		}
		theirs.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
	})

	t.Run("another trust's data: trust B's admin can't sign trust A's staff out", func(t *testing.T) {
		theirs := w.c.LoginAs(t, zoe)
		// Trust B's admin asking about trust A is not a member of it: 404 on the trust.
		refused(t, w.beaC.Do("POST", path, nil), http.StatusNotFound)
		// Trust A's admin asking about someone who isn't on trust A's staff: 404 on the person.
		refused(t, w.adaC.Do("POST", staffPath(w.a1.Org, "/"+w.bea.ID.String()+"/sign-out"), nil), http.StatusNotFound)
		theirs.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
	})

	t.Run("invalid input", func(t *testing.T) {
		refused(t, w.adaC.Do("POST", staffPath(w.a1.Org, "/not-a-uuid/sign-out"), nil), http.StatusNotFound)
		refused(t, w.adaC.Do("POST", staffPath(w.a1.Org, "/"+uuid.New().String()+"/sign-out"), nil), http.StatusNotFound)
		refused(t, w.adaC.Do("POST", "/api/o/not-a-uuid/staff/"+zoe.ID.String()+"/sign-out", nil), http.StatusNotFound)
	})
}

// Removing someone's last access ends every session they have at once (Rahul, 22 Dec: answers 2).
func TestRemovingAccessEndsSessions(t *testing.T) {
	t.Parallel()
	w := newStaffWorld(t)

	t.Run("removing the person from the trust signs them out at once", func(t *testing.T) {
		zoe := w.fx.User(t, w.a1, "clinician")
		theirs := w.c.LoginAs(t, zoe)
		theirs.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
		w.adaC.Do("DELETE", staffPath(w.a1.Org, "/"+zoe.ID.String()), nil).Want(t, http.StatusNoContent)
		refused(t, theirs.Do("GET", "/api/me", nil), http.StatusUnauthorized)
	})

	t.Run("removing their last single access signs them out at once", func(t *testing.T) {
		zoe := w.fx.User(t, w.a1, "clinician")
		theirs := w.c.LoginAs(t, zoe)
		w.adaC.Do("DELETE", staffPath(w.a1.Org, "/"+zoe.ID.String()+"/access/"+w.a1.ID.String()), nil).Want(t, http.StatusNoContent)
		refused(t, theirs.Do("GET", "/api/me", nil), http.StatusUnauthorized)
	})

	t.Run("one of two accesses: they keep working, with the change at their next click", func(t *testing.T) {
		zoe := w.fx.User(t, w.a1, "clinician")
		w.fx.Member(t, zoe, w.a2, "clinician")
		theirs := w.c.LoginAs(t, zoe)
		w.adaC.Do("DELETE", staffPath(w.a1.Org, "/"+zoe.ID.String()+"/access/"+w.a1.ID.String()), nil).Want(t, http.StatusNoContent)
		theirs.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
		refused(t, theirs.Do("GET", at(w.a1, "/episodes"), nil), http.StatusNotFound) // A1 is gone for them
		theirs.Do("GET", at(w.a2, "/episodes"), nil).Want(t, http.StatusOK)
	})

	t.Run("a member of another trust too keeps working there", func(t *testing.T) {
		max := w.fx.User(t, w.a1, "clinician")
		w.fx.Member(t, max, w.b1, "clinician")
		theirs := w.c.LoginAs(t, max)
		w.adaC.Do("DELETE", staffPath(w.a1.Org, "/"+max.ID.String()), nil).Want(t, http.StatusNoContent)
		theirs.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
		theirs.Do("GET", at(w.b1, "/episodes"), nil).Want(t, http.StatusOK)
	})

	t.Run("a platform admin with no membership left keeps their session (A-21)", func(t *testing.T) {
		sam := w.fx.PlatformAdmin(t)
		w.fx.Member(t, sam, w.a1, "clinician")
		theirs := w.c.LoginAs(t, sam)
		w.adaC.Do("DELETE", staffPath(w.a1.Org, "/"+sam.ID.String()), nil).Want(t, http.StatusNoContent)
		theirs.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
		theirs.Do("GET", "/api/admin/orgs", nil).Want(t, http.StatusOK)
	})

	t.Run("a role change is not a removal: the session stays", func(t *testing.T) {
		zoe := w.fx.User(t, w.a1, "clinician")
		theirs := w.c.LoginAs(t, zoe)
		w.adaC.Do("PATCH", staffPath(w.a1.Org, "/"+zoe.ID.String()+"/access/"+w.a1.ID.String()),
			map[string]any{"hospitalId": w.a1.ID, "role": "super_clinician"}).Want(t, http.StatusOK)
		theirs.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
	})

	t.Run("a refused removal leaves the session alone", func(t *testing.T) {
		// Trust A's only whole-trust admin can't be removed (lastAdmin), so nothing happens at all.
		theirs := w.c.LoginAs(t, w.ada)
		refused(t, w.adaC.Do("DELETE", staffPath(w.a1.Org, "/"+w.ada.ID.String()), nil), http.StatusConflict)
		theirs.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
	})
}

// The number an admin is shown is how many browsers were really signed in, not how many rows were
// left behind (test report 2, F-1). A session that dies of the 30-minute idle limit or the 12-hour
// limit is never marked ended_at — tidying those rows is S64 — so counting every open row told an
// admin "171 browsers" for someone who was signed in nowhere, and "wasn't signed in anywhere."
// could never appear for anyone who had ever used the system.
func TestSignOutEverywhereCountsLiveSessionsOnly(t *testing.T) {
	t.Parallel()
	w := newStaffWorld(t)
	zoe := w.fx.User(t, w.a1, "clinician")
	path := staffPath(w.a1.Org, "/"+zoe.ID.String()+"/sign-out")

	// ended is what signing zoe out everywhere reports, as a freshly signed-in Ada sees it.
	ended := func(t *testing.T) int {
		t.Helper()
		r := w.c.LoginAs(t, w.ada).Do("POST", path, nil)
		r.Want(t, http.StatusOK)
		var out struct{ Ended int }
		r.Decode(t, &out)
		return out.Ended
	}

	t.Run("sessions that died of the idle limit aren't counted", func(t *testing.T) {
		w.c.LoginAs(t, zoe)
		w.c.LoginAs(t, zoe)
		w.c.Clock.Add(auth.StaffIdle + time.Minute)
		if n := ended(t); n != 0 {
			t.Errorf("ended = %d, want 0: they were signed in nowhere", n)
		}
		// The rows are still closed, so nothing is left to count next time either.
		if n := openSessions(t, w, zoe); n != 0 {
			t.Errorf("%d sessions are still open", n)
		}
	})

	t.Run("a session past the 12-hour limit isn't counted either", func(t *testing.T) {
		theirs := w.c.LoginAs(t, zoe)
		// Busy all day: a request every 25 minutes, so it is never idle for 30.
		elapsed := time.Duration(0)
		for elapsed+25*time.Minute < auth.StaffLife {
			w.c.Clock.Add(25 * time.Minute)
			elapsed += 25 * time.Minute
			theirs.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
		}
		w.c.Clock.Add(auth.StaffLife - elapsed + time.Minute) // past its end, seen minutes ago
		refused(t, theirs.Do("GET", "/api/me", nil), http.StatusUnauthorized)
		if n := ended(t); n != 0 {
			t.Errorf("ended = %d, want 0: the session had already run out of time", n)
		}
	})

	t.Run("only the live ones are counted, and they really end", func(t *testing.T) {
		w.c.LoginAs(t, zoe) // dies of the idle limit
		w.c.Clock.Add(auth.StaffIdle + time.Minute)
		live := w.c.LoginAs(t, zoe)
		live.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
		if n := ended(t); n != 1 {
			t.Errorf("ended = %d, want 1: one browser was signed in", n)
		}
		refused(t, live.Do("GET", "/api/me", nil), http.StatusUnauthorized)
		if n := openSessions(t, w, zoe); n != 0 {
			t.Errorf("%d sessions are still open", n)
		}
	})
}
