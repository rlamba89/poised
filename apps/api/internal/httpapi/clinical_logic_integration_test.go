//go:build integration

package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
	"github.com/rlamba89/poised/apps/api/internal/evaluate"
	"github.com/rlamba89/poised/apps/api/internal/logic"
)

// The clinical logic number (plan C10, session S66; OPS-04, NFR-14). A published version is stamped
// at publish with the number of the logic it was published with, and is worked out with that number
// until its trust publishes again (Rahul, 27 Oct); a rule of ours found to be unsafe is the one
// exception, and is a release, not a setting (Rahul, 29 Dec). Nothing already stored is rewritten.
// No new routes: the number rides on the publish, the send and the episode's own GETs.

func versionLogic(t *testing.T, db *pgxpool.Pool, id uuid.UUID) int {
	t.Helper()
	var n int
	if err := db.QueryRow(t.Context(), "SELECT logic FROM questionnaire_versions WHERE id = $1", id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestPublishStampsTheLogicNumber(t *testing.T) {
	t.Parallel()
	w := newCast(t)
	publish := func(hq apitest.HQ, versionID uuid.UUID) *apitest.Resp {
		return w.author.Do("POST", at(w.a, "/questionnaires/"+hq.ID.String()+"/publish"), map[string]any{"versionId": versionID})
	}
	newVersion := func(hq apitest.HQ) uuid.UUID {
		r := w.author.Do("POST", at(w.a, "/questionnaires/"+hq.ID.String()+"/versions"), nil)
		r.Want(t, http.StatusCreated)
		var v struct{ ID uuid.UUID }
		r.Decode(t, &v)
		return v.ID
	}

	t.Run("happy path: a publish stamps this build's number", func(t *testing.T) {
		hq := w.fx.DraftHQ(t, w.a, w.alex, "basic.json")
		publish(hq, hq.VersionID).Want(t, http.StatusNoContent)
		if n := versionLogic(t, w.db, hq.VersionID); n != logic.Current() {
			t.Errorf("logic = %d, want this build's %d", n, logic.Current())
		}
	})

	t.Run("a new version of an old HQ gets the new number, and the old version keeps its own", func(t *testing.T) {
		hq := w.fx.DraftHQ(t, w.a, w.alex, "basic.json")
		publish(hq, hq.VersionID).Want(t, http.StatusNoContent)
		first := versionLogic(t, w.db, hq.VersionID)

		w.anon.Logic.Set(first + 1) // a release whose rules changed what a result can be
		v2 := newVersion(hq)
		if n := versionLogic(t, w.db, v2); n != first {
			t.Errorf("the draft copied %d; it is the publish that stamps the number", n)
		}
		publish(hq, v2).Want(t, http.StatusNoContent)
		if n := versionLogic(t, w.db, v2); n != first+1 {
			t.Errorf("version 2's logic = %d, want %d", n, first+1)
		}
		if n := versionLogic(t, w.db, hq.VersionID); n != first {
			t.Errorf("version 1's logic changed to %d; a release never restamps a published version", n)
		}
		w.anon.Logic.Set(first)
	})

	t.Run("a refused publish stamps nothing", func(t *testing.T) {
		hq := w.fx.DraftHQ(t, w.a, w.alex, "basic.json")
		w.anon.Logic.Set(logic.Current() + 5)
		refused(t, w.clin.Do("POST", at(w.a, "/questionnaires/"+hq.ID.String()+"/publish"),
			map[string]any{"versionId": hq.VersionID}), http.StatusForbidden)
		w.anon.Logic.Set(logic.Current())
		if n := versionLogic(t, w.db, hq.VersionID); n != logic.First() {
			t.Errorf("a draft nobody published has logic %d, want %d", n, logic.First())
		}
	})
}

func TestASentHQKeepsItsOwnLogicNumber(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	about := w.hq.Chapters[0]
	// The fixture's version stands for one published before S66: migration 00055 gave it 1.
	if n := versionLogic(t, w.db, w.hq.VersionID); n != logic.First() {
		t.Fatalf("the published fixture's logic = %d, want %d", n, logic.First())
	}
	e := w.fx.Episode(t, w.hq, w.cara)
	p := w.anon.AsPatient(t, e.Link, e.DateOfBirth)
	savedRevision(t, p.Do("PUT", patientPath(e, "/answers/"+about.String()), map[string]any{"data": map[string]any{"q_smokes": "o_yes"}, "revision": 0}))

	// A release that changed what a result can be: every new publish is 2, every live HQ stays 1.
	w.anon.Logic.Set(logic.First() + 1)

	t.Run("the evaluate service is told the version's number, not the build's", func(t *testing.T) {
		p.Do("POST", patientPath(e, "/submit"), nil).Want(t, http.StatusNoContent)
		calls := w.anon.Evaluator.Inputs()
		if len(calls) != 1 {
			t.Fatalf("calls = %d", len(calls))
		}
		if calls[0].Logic != logic.First() {
			t.Errorf("logic sent = %d, want the version's %d", calls[0].Logic, logic.First())
		}
	})

	t.Run("what was stored before the release is not rewritten", func(t *testing.T) {
		rows := formOutputs(t, w, e.FormID)
		if len(rows) != 1 {
			t.Fatalf("form_outputs = %d rows", len(rows))
		}
		before := string(rows[0].Result)
		// Another episode on the same version, sent after the release: it is still worked out at 1.
		e2 := w.fx.Episode(t, w.hq, w.cara)
		p2 := w.anon.AsPatient(t, e2.Link, e2.DateOfBirth)
		savedRevision(t, p2.Do("PUT", patientPath(e2, "/answers/"+about.String()), map[string]any{"data": map[string]any{"q_smokes": "o_no"}, "revision": 0}))
		p2.Do("POST", patientPath(e2, "/submit"), nil).Want(t, http.StatusNoContent)
		if rows := formOutputs(t, w, e.FormID); len(rows) != 1 || string(rows[0].Result) != before {
			t.Errorf("the first result changed: %+v", rows)
		}
		in := w.anon.Evaluator.Inputs()
		if n := in[len(in)-1].Logic; n != logic.First() {
			t.Errorf("the second send was worked out at %d, want the version's %d", n, logic.First())
		}
	})

	t.Run("the clinician's view and the patient's form are given the same number", func(t *testing.T) {
		r := w.clinician.Do("GET", epPath(w.a, e, "/hq"), nil)
		r.Want(t, http.StatusOK)
		var hq struct {
			Logic  int
			Checks *struct {
				Logic     int
				Evaluator string
			}
		}
		r.Decode(t, &hq)
		if hq.Logic != logic.First() {
			t.Errorf("the clinician's view got logic %d, want %d", hq.Logic, logic.First())
		}
		if hq.Checks == nil || hq.Checks.Evaluator != evaluate.FakeVersion {
			t.Fatalf("the stored result isn't named: %+v", hq.Checks)
		}
		if hq.Checks.Logic != logic.First() {
			t.Errorf("the stored result says logic %d, want %d", hq.Checks.Logic, logic.First())
		}

		e3 := w.fx.Episode(t, w.hq, w.cara)
		p3 := w.anon.AsPatient(t, e3.Link, e3.DateOfBirth)
		f := p3.Do("GET", patientPath(e3, ""), nil)
		f.Want(t, http.StatusOK)
		var form struct{ Logic int }
		f.Decode(t, &form)
		if form.Logic != logic.First() {
			t.Errorf("the patient's form got logic %d, want %d", form.Logic, logic.First())
		}
	})
	w.anon.Logic.Set(logic.First())
}

// A result, a validated answer or a grade already saved is never rewritten by a release: the only
// statement that touches form_outputs is its INSERT (S66 brief, "what is already stored doesn't change").
func TestNothingEverRewritesAStoredResult(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	e := w.fx.Episode(t, w.hq, w.cara)
	p := w.anon.AsPatient(t, e.Link, e.DateOfBirth)
	savedRevision(t, p.Do("PUT", patientPath(e, "/answers/"+w.hq.Chapters[0].String()), map[string]any{"data": map[string]any{"q_smokes": "o_yes"}, "revision": 0}))
	p.Do("POST", patientPath(e, "/submit"), nil).Want(t, http.StatusNoContent)
	rows := formOutputs(t, w, e.FormID)
	if len(rows) != 1 {
		t.Fatalf("form_outputs = %d rows", len(rows))
	}
	var before []byte
	if err := json.Unmarshal(rows[0].Result, new(map[string]any)); err != nil {
		t.Fatalf("the stored result isn't an object: %v", err)
	}
	before = rows[0].Result

	// What a clinician then does to the episode: read it, and validate a Question Set.
	w.clinician.Do("GET", epPath(w.a, e, "/hq"), nil).Want(t, http.StatusOK)
	savedRevision(t, w.clinician.Do("PUT", epPath(w.a, e, "/answers/"+w.hq.Chapters[0].String()),
		map[string]any{"data": map[string]any{"q_smokes": "o_no"}, "validated": true, "revision": 0}))
	if rows := formOutputs(t, w, e.FormID); len(rows) != 1 || string(rows[0].Result) != string(before) {
		t.Errorf("the stored result changed: %+v", rows)
	}
}

// outputLogic is the clinical logic number stored with a form's one result, and whether it is set.
func outputLogic(t *testing.T, pool *pgxpool.Pool, form uuid.UUID) (int, bool) {
	t.Helper()
	var n *int
	if err := pool.QueryRow(t.Context(),
		`SELECT logic FROM form_outputs WHERE episode_form_id = $1 ORDER BY id`, form).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n == nil {
		return 0, false
	}
	return *n, true
}

// A build of the evaluate service from before S66 answers no number at all, and on AWS that really
// happens: staff-api, patient-api and evaluate are separate Lambdas, updated one after another (and
// locally, apps/evaluate is often stale). What Go stores then is internal/logic's First — the number
// a result worked out before S66 was in fact worked out with — never 0, which the rest of the code
// says is impossible (logicVersion.ts: "never stored, so not trusted"). S66 verification 1, finding 2.
func TestAnOldEvaluateBuildNeverStoresLogicZero(t *testing.T) {
	t.Parallel()

	t.Run("a sent HQ", func(t *testing.T) {
		t.Parallel()
		w := newClinic(t)
		w.anon.Evaluator.OldBuild()
		e := w.fx.Episode(t, w.hq, w.cara)
		p := w.anon.AsPatient(t, e.Link, e.DateOfBirth)
		savedRevision(t, p.Do("PUT", patientPath(e, "/answers/"+w.hq.Chapters[0].String()),
			map[string]any{"data": map[string]any{"q_smokes": "o_yes"}, "revision": 0}))
		p.Do("POST", patientPath(e, "/submit"), nil).Want(t, http.StatusNoContent)
		if n, ok := outputLogic(t, w.db, e.FormID); !ok || n != logic.First() {
			t.Errorf("form_outputs.logic = %d (set: %v), want %d", n, ok, logic.First())
		}
	})

	t.Run("a sent PROMs form", func(t *testing.T) {
		t.Parallel()
		w := newBaselineWorld(t)
		w.anon.Evaluator.OldBuild()
		// Asked separately, so this send is the PROMs form's own.
		w.author.Do("PATCH", proceduresPath(w.a.Org, "/"+w.hip.String()), map[string]any{"promsWithHq": false}).Want(t, http.StatusNoContent)
		eid, pat := w.patientEpisode(t, w.cara, w.a)
		hip := w.formOf(t, eid, "oxfordhip")
		v := getPromsForm(t, pat, promsPath(eid, hip, ""))
		cid := v.Chapters[0].ID
		pat.Do("PUT", promsPath(eid, hip, "/answers/"+cid.String()),
			map[string]any{"data": oxfordAnswers("ohs"), "revision": v.Revisions[cid]}).Want(t, http.StatusOK)
		pat.Do("POST", promsPath(eid, hip, "/submit"), nil).Want(t, http.StatusNoContent)
		if n, ok := outputLogic(t, w.db, hip); !ok || n != logic.First() {
			t.Errorf("form_outputs.logic = %d (set: %v), want %d", n, ok, logic.First())
		}
	})
}
