//go:build integration

package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// What an episode's PROMs do to requests made at the same moment (S57 verification 2).

// withOneConnection makes the request while the test holds every connection of the server's pool but
// one, so a transaction that waits for a second connection never finishes: it then fails the test.
func withOneConnection(t *testing.T, db *pgxpool.Pool, request func() *apitest.Resp) *apitest.Resp {
	t.Helper()
	var held []*pgxpool.Conn
	release := func() {
		for _, c := range held {
			c.Release()
		}
		held = nil
	}
	defer release()
	for range db.Config().MaxConns - 1 {
		c, err := db.Acquire(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		held = append(held, c)
	}
	done := make(chan *apitest.Resp, 1)
	go func() { done <- request() }()
	select {
	case r := <-done:
		return r
	case <-time.After(5 * time.Second):
		release()
		<-done
		t.Fatal("the request waits for a second database connection while its transaction holds one")
		return nil
	}
}

func TestPromsTransactionsUseOneConnection(t *testing.T) {
	t.Parallel()
	w := newBaselineWorld(t)
	t.Run("a new episode, with a procedure and without", func(t *testing.T) {
		for _, procedure := range []any{w.hip, ""} {
			body := map[string]any{"patientId": w.patientA, "versionId": w.hq.VersionID, "procedureId": procedure}
			withOneConnection(t, w.db, func() *apitest.Resp { return w.cara.Do("POST", at(w.a, "/episodes"), body) }).Want(t, http.StatusCreated)
		}
	})
	t.Run("a change of procedure", func(t *testing.T) {
		id := w.newEpisode(t, w.cara, w.a, w.hip)
		body := map[string]any{"procedureId": w.knee, "revision": w.revision(t, id), "anaesthetic": "", "consultant": ""}
		withOneConnection(t, w.db, func() *apitest.Resp { return w.cara.Do("PATCH", at(w.a, "/episodes/"+id.String()), body) }).Want(t, http.StatusNoContent)
	})
	t.Run("the HQ's send", func(t *testing.T) {
		eid, pat := w.patientEpisode(t, w.cara, w.a)
		withOneConnection(t, w.db, func() *apitest.Resp { return pat.Do("POST", "/api/p/episodes/"+eid.String()+"/submit", nil) }).Want(t, http.StatusNoContent)
	})
}

// Publishing an instrument's version takes a lock shared by every trust (S57 verification 2, finding 2).
func TestPromsVersionLocks(t *testing.T) {
	t.Parallel()
	const held = `SELECT pg_advisory_xact_lock(hashtext('proms:' || $1::text))`
	create := func(w *baselineWorld, procedure uuid.UUID) chan *apitest.Resp {
		done := make(chan *apitest.Resp, 1)
		body := map[string]any{"patientId": w.patientA, "versionId": w.hq.VersionID, "procedureId": procedure}
		go func() { done <- w.cara.Do("POST", at(w.a, "/episodes"), body) }()
		return done
	}
	reversed := func(t *testing.T, w *baselineWorld) uuid.UUID {
		r := w.author.Do("POST", proceduresPath(w.a.Org, ""), map[string]any{"name": "Hip, the other way round", "code": "", "specialty": "",
			"pathwayId": addPathway(t, w.author, w.a.Org, "Both baselines "+uuid.NewString()[:6],
				`[{"kind":"form","anchor":"baseline","instrument":"oxfordhip"},{"kind":"form","anchor":"baseline","instrument":"eq5d5l"}]`).String()})
		r.Want(t, http.StatusCreated)
		var got struct{ ID uuid.UUID }
		r.Decode(t, &got)
		return got.ID
	}
	versions := func(t *testing.T, w *baselineWorld) {
		for _, instrument := range []string{"eq5d5l", "oxfordhip"} {
			if n := count(t, w.db, `SELECT count(*) FROM questionnaire_versions v JOIN questionnaires q ON q.id = v.questionnaire_id WHERE q.proms = $1`, instrument); n != 1 {
				t.Errorf("%s has %d versions", instrument, n)
			}
		}
	}

	t.Run("a new episode never waits for it once the versions exist", func(t *testing.T) {
		w := newBaselineWorld(t)
		w.newEpisode(t, w.cara, w.a, w.hip)
		tx, err := w.db.Begin(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(context.Background())
		if _, err := tx.Exec(t.Context(), held, "eq5d5l"); err != nil {
			t.Fatal(err)
		}
		done := create(w, w.hip)
		select {
		case r := <-done:
			r.Want(t, http.StatusCreated)
		case <-time.After(3 * time.Second):
			tx.Rollback(t.Context())
			<-done
			t.Error("New episode waited for another one's lock")
		}
		versions(t, w)
	})

	// Both instruments' versions are still to be published: each request locks both, and must take
	// the locks in the same order whatever its plan's.
	t.Run("plans listing the instruments in opposite orders, at once", func(t *testing.T) {
		w := newBaselineWorld(t)
		back := reversed(t, w)
		tx, err := w.db.Begin(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(context.Background())
		if _, err := tx.Exec(t.Context(), held, "eq5d5l"); err != nil {
			t.Fatal(err)
		}
		one, two := create(w, w.hip), create(w, back)
		const waiting = `SELECT count(*) FROM pg_locks WHERE locktype = 'advisory' AND NOT granted
			AND database = (SELECT oid FROM pg_database WHERE datname = current_database())`
		for deadline := time.Now().Add(5 * time.Second); count(t, w.db, waiting) < 2; time.Sleep(5 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatal("the two requests never both waited")
			}
		}
		if err := tx.Commit(t.Context()); err != nil {
			t.Fatal(err)
		}
		(<-one).Want(t, http.StatusCreated)
		(<-two).Want(t, http.StatusCreated)
		versions(t, w)
	})

	t.Run("the same, many times", func(t *testing.T) {
		w := newBaselineWorld(t)
		back := reversed(t, w)
		for range 25 {
			one, two := create(w, w.hip), create(w, back)
			(<-one).Want(t, http.StatusCreated)
			(<-two).Want(t, http.StatusCreated)
		}
		versions(t, w)
	})
}
