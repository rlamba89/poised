//go:build integration

package httpapi_test

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// A baseline PROMs form filled in (plan C9, session S57; PRM-02, PRM-08): by the patient on
// /api/p/episodes/{eid}/proms/{fid}, or by staff on their behalf on
// …/episodes/{eid}/patient-form/proms/{fid} (S57 answers 6), through the same form screens as the
// HQ. Asked with the HQ (answers 4), the HQ's Send sends each one started. On send, its result is
// worked out by the evaluate service and stored.

// promsFormView is the form's GET, as the patient's screens read it.
type promsFormView struct {
	QuestionnaireName string
	// S67: the version's own name, for staff filling the form in on the patient's behalf.
	OfficialName string
	Submitted    bool
	Chapters     []struct {
		ID   uuid.UUID
		Name string
	}
	Answers   map[uuid.UUID]map[string]any
	Revisions map[uuid.UUID]int32
	Prefill   map[uuid.UUID]struct {
		Answers map[string]struct{ MatchedBy string }
	}
	Proms []struct { // the HQ's GET only: the PROMs asked with it
		FormID     uuid.UUID
		Instrument string
		Name       string
		Chapter    struct {
			ID   uuid.UUID
			Name string
		}
		Answers  map[string]any
		Revision int32
	}
}

// patientEpisode is a new hip episode at h for a new patient of trust A, with the patient signed
// in on its link.
func (w *baselineWorld) patientEpisode(t *testing.T, c *apitest.Client, h apitest.Hospital) (uuid.UUID, *apitest.Client) {
	t.Helper()
	pid := w.fx.Patient(t, h.Org, apitest.PatientRecord{FirstName: "Pia", LastName: "Proms " + uuid.NewString()[:6], DateOfBirth: "1958-09-10"})
	w.fx.EpisodeOf(t, w.hq, h, pid, w.alex, "") // one of h's patients
	r := c.Do("POST", at(h, "/episodes"), map[string]any{"patientId": pid, "versionId": w.hq.VersionID, "procedureId": w.hip})
	r.Want(t, http.StatusCreated)
	var got struct{ ID uuid.UUID }
	r.Decode(t, &got)
	link := w.fx.InviteLink(t, apitest.Episode{ID: got.ID, PatientID: pid})
	return got.ID, w.anon.AsPatient(t, link, "1958-09-10")
}

func (w *baselineWorld) formOf(t *testing.T, episode uuid.UUID, instrument string) uuid.UUID {
	t.Helper()
	for _, f := range w.forms(t, episode) {
		if f.Proms == instrument {
			return f.ID
		}
	}
	t.Fatalf("episode %s has no %s form", episode, instrument)
	return uuid.Nil
}

func getPromsForm(t *testing.T, c *apitest.Client, path string) promsFormView {
	t.Helper()
	r := c.Do("GET", path, nil)
	r.Want(t, http.StatusOK)
	var v promsFormView
	r.Decode(t, &v)
	return v
}

func promsPath(episode, form uuid.UUID, p string) string {
	return "/api/p/episodes/" + episode.String() + "/proms/" + form.String() + p
}

// oxfordAnswers answers every item but the ones left out, all "4".
func oxfordAnswers(prefix string, leaveOut ...int) map[string]any {
	out := map[string]any{}
	for i := 1; i <= 12; i++ {
		if !slices.Contains(leaveOut, i) {
			out[prefix+"_"+strconv.Itoa(i)] = "4"
		}
	}
	return out
}

func TestPatientPromsForm(t *testing.T) {
	t.Parallel()
	w := newBaselineWorld(t)
	// Ask separately, so the HQ's Send leaves the baselines alone here.
	w.author.Do("PATCH", proceduresPath(w.a.Org, "/"+w.hip.String()), map[string]any{"promsWithHq": false}).Want(t, http.StatusNoContent)
	eid, pat := w.patientEpisode(t, w.cara, w.a)
	hip := w.formOf(t, eid, "oxfordhip")

	t.Run("happy path: the patient fills in and sends the Oxford Hip Score; its result is stored", func(t *testing.T) {
		v := getPromsForm(t, pat, promsPath(eid, hip, ""))
		if v.QuestionnaireName != "Your hip" || len(v.Chapters) != 1 || v.Submitted { // S67: the patient's plain name
			t.Fatalf("form = %+v", v)
		}
		cid := v.Chapters[0].ID
		r := pat.Do("PUT", promsPath(eid, hip, "/answers/"+cid.String()), map[string]any{"data": oxfordAnswers("ohs"), "revision": v.Revisions[cid]})
		r.Want(t, http.StatusOK)
		pat.Do("POST", promsPath(eid, hip, "/submit"), nil).Want(t, http.StatusNoContent)
		if got := getPromsForm(t, pat, promsPath(eid, hip, "")); !got.Submitted || got.Answers[cid]["ohs_12"] != "4" {
			t.Errorf("after send: %+v", got)
		}
		in := w.anon.Evaluator.PromsInputs()
		if len(in) != 1 || in[0].FormID != hip || in[0].Instrument != "oxfordhip" || len(in[0].Answers) != 12 || in[0].ValueSet != w.anon.Config().Country.Eq5d5lValueSet {
			t.Errorf("evaluate service got %+v", in)
		}
		var result string
		w.db.QueryRow(t.Context(), `SELECT result::text FROM form_outputs WHERE episode_form_id = $1`, hip).Scan(&result)
		if !strings.Contains(result, `"fake": "oxfordhip"`) {
			t.Errorf("stored result %s", result)
		}
		if n := count(t, w.db, `SELECT count(*) FROM episode_events WHERE episode_id = $1 AND text = 'Oxford Hip Score (before the operation) completed by the patient'`, eid); n != 1 {
			t.Errorf("%d General notes lines", n)
		}
		// Sent: frozen.
		pat.Do("PUT", promsPath(eid, hip, "/answers/"+cid.String()), map[string]any{"data": map[string]any{}, "revision": 1}).Want(t, http.StatusConflict)
		pat.Do("POST", promsPath(eid, hip, "/submit"), nil).Want(t, http.StatusConflict)
	})

	t.Run("pre-filled by key from this episode's HQ, marked as pre-filled", func(t *testing.T) {
		eid2, pat2 := w.patientEpisode(t, w.cara, w.a)
		hq := getPromsForm(t, pat2, "/api/p/episodes/"+eid2.String())
		set := hq.Chapters[0].ID
		pat2.Do("PUT", "/api/p/episodes/"+eid2.String()+"/answers/"+set.String(), map[string]any{"data": map[string]any{"ohs_1": "2", "q_smokes": true}, "revision": 0}).Want(t, http.StatusOK)
		v := getPromsForm(t, pat2, promsPath(eid2, w.formOf(t, eid2, "oxfordhip"), ""))
		cid := v.Chapters[0].ID
		if v.Answers[cid]["ohs_1"] != "2" || len(v.Answers[cid]) != 1 || v.Prefill[cid].Answers["ohs_1"].MatchedBy != "key" || v.Revisions[cid] != 1 {
			t.Errorf("pre-fill: answers %v, prefill %+v, revision %d", v.Answers[cid], v.Prefill[cid], v.Revisions[cid])
		}
		// EQ-5D-5L asks nothing the HQ did.
		eq := getPromsForm(t, pat2, promsPath(eid2, w.formOf(t, eid2, "eq5d5l"), ""))
		if len(eq.Answers) != 0 {
			t.Errorf("EQ-5D-5L answers %v", eq.Answers)
		}
	})

	t.Run("no sign-in", func(t *testing.T) {
		w.anon.Do("GET", promsPath(eid, hip, ""), nil).Want(t, http.StatusUnauthorized)
		w.anon.Do("POST", promsPath(eid, hip, "/submit"), nil).Want(t, http.StatusUnauthorized)
	})

	t.Run("wrong person: another patient, and a form of another episode under this one", func(t *testing.T) {
		eid3, pat3 := w.patientEpisode(t, w.cara, w.a)
		refused(t, pat3.Do("GET", promsPath(eid, hip, ""), nil), http.StatusNotFound)
		refused(t, pat3.Do("POST", promsPath(eid, hip, "/submit"), nil), http.StatusNotFound)
		refused(t, pat3.Do("GET", promsPath(eid3, hip, ""), nil), http.StatusNotFound)
		// Staff can't use the patient's routes.
		w.cara.Do("GET", promsPath(eid, hip, ""), nil).Want(t, http.StatusUnauthorized)
	})

	t.Run("another trust's patient", func(t *testing.T) {
		bp := w.fx.Patient(t, w.b.Org, apitest.PatientRecord{FirstName: "Bo", LastName: "Other", DateOfBirth: "1970-01-02"})
		bhq := w.fx.PublishedHQ(t, w.b, w.bea, "basic.json")
		be := w.fx.EpisodeOf(t, bhq, w.b, bp, w.bea, "")
		pb := w.anon.AsPatient(t, be.Link, be.DateOfBirth)
		refused(t, pb.Do("GET", promsPath(eid, hip, ""), nil), http.StatusNotFound)
		refused(t, pb.Do("GET", promsPath(be.ID, hip, ""), nil), http.StatusNotFound)
	})

	t.Run("a hospital not opted in (any more) can't send the instrument: 403", func(t *testing.T) {
		eid4, pat4 := w.patientEpisode(t, w.cara, w.a)
		hip4 := w.formOf(t, eid4, "oxfordhip")
		w.optIn(t, &w.a, map[string]any{"instrument.oxfordHip": false})
		defer func() { w.optIn(t, &w.a, map[string]any{"instrument.oxfordHip": nil}) }()
		refused(t, pat4.Do("GET", promsPath(eid4, hip4, ""), nil), http.StatusForbidden)
		refused(t, pat4.Do("POST", promsPath(eid4, hip4, "/submit"), nil), http.StatusForbidden)
		// EQ-5D-5L is still allowed there.
		getPromsForm(t, pat4, promsPath(eid4, w.formOf(t, eid4, "eq5d5l"), ""))
	})

	t.Run("invalid input", func(t *testing.T) {
		refused(t, pat.Do("GET", "/api/p/episodes/"+eid.String()+"/proms/nope", nil), http.StatusNotFound)
		refused(t, pat.Do("GET", promsPath(eid, uuid.New(), ""), nil), http.StatusNotFound)
		eq := w.formOf(t, eid, "eq5d5l")
		v := getPromsForm(t, pat, promsPath(eid, eq, ""))
		refused(t, pat.Do("PUT", promsPath(eid, eq, "/answers/"+uuid.NewString()), map[string]any{"data": map[string]any{}, "revision": 0}), http.StatusNotFound)
		refused(t, pat.Do("PUT", promsPath(eid, eq, "/answers/"+v.Chapters[0].ID.String()), map[string]any{"data": "x"}), http.StatusBadRequest)
		// The HQ's own form id isn't a PROMs form.
		var hqForm uuid.UUID
		w.db.QueryRow(t.Context(), `SELECT id FROM episode_forms WHERE episode_id = $1 AND kind = 'hq'`, eid).Scan(&hqForm)
		refused(t, pat.Do("GET", promsPath(eid, hqForm, ""), nil), http.StatusNotFound)
	})
}

func behalfPromsPath(h apitest.Hospital, episode, form uuid.UUID, p string) string {
	return at(h, "/episodes/"+episode.String()+"/patient-form/proms/"+form.String()+p)
}

func TestStaffFillsInPromsForm(t *testing.T) {
	t.Parallel()
	w := newBaselineWorld(t)
	eid, _ := w.patientEpisode(t, w.cara, w.a)
	eq := w.formOf(t, eid, "eq5d5l")

	t.Run("happy path: Cara fills in EQ-5D-5L with the patient, recorded as on their behalf", func(t *testing.T) {
		v := getPromsForm(t, w.cara, behalfPromsPath(w.a, eid, eq, ""))
		cid := v.Chapters[0].ID
		answers := map[string]any{"eq5d_mobility": "3", "eq5d_selfcare": "2", "eq5d_activities": "4", "eq5d_pain": "3", "eq5d_anxiety": "2", "eq5d_vas": 70}
		w.cara.Do("PUT", behalfPromsPath(w.a, eid, eq, "/answers/"+cid.String()), map[string]any{"data": answers, "revision": 0}).Want(t, http.StatusOK)
		w.cara.Do("POST", behalfPromsPath(w.a, eid, eq, "/submit"), nil).Want(t, http.StatusNoContent)
		var by, entered uuid.UUID
		w.db.QueryRow(t.Context(), `SELECT f.submitted_by, a.updated_by FROM episode_forms f JOIN episode_answers a ON a.episode_form_id = f.id AND a.actor = 'patient'
			WHERE f.id = $1`, eq).Scan(&by, &entered)
		if by != w.carol.ID || entered != w.carol.ID {
			t.Errorf("sent by %v, entered by %v", by, entered)
		}
		if n := count(t, w.db, `SELECT count(*) FROM episode_events WHERE episode_id = $1 AND text = 'EQ-5D-5L (before the operation) completed on the patient''s behalf' AND user_id = $2`, eid, w.carol.ID); n != 1 {
			t.Errorf("%d General notes lines", n)
		}
		if n := count(t, w.db, `SELECT count(*) FROM audit_log WHERE action = 'behalf.proms_submit' AND $1 = ANY(episode_ids) AND user_id = $2`, eid, w.carol.ID); n != 1 {
			t.Errorf("%d audit rows", n)
		}
	})

	t.Run("no sign-in", func(t *testing.T) {
		w.anon.Do("GET", behalfPromsPath(w.a, eid, eq, ""), nil).Want(t, http.StatusUnauthorized)
	})

	t.Run("wrong hospital: Val at A2, and a user with no role here", func(t *testing.T) {
		refused(t, w.val.Do("GET", behalfPromsPath(w.a2, eid, eq, ""), nil), http.StatusNotFound)
		refused(t, w.val.Do("GET", behalfPromsPath(w.a, eid, eq, ""), nil), http.StatusNotFound)
	})

	t.Run("another trust", func(t *testing.T) {
		refused(t, w.other.Do("GET", behalfPromsPath(w.b, eid, eq, ""), nil), http.StatusNotFound)
		refused(t, w.other.Do("POST", behalfPromsPath(w.a, eid, eq, "/submit"), nil), http.StatusNotFound)
	})

	t.Run("invalid input, and PROMs switched off: 403", func(t *testing.T) {
		hip := w.formOf(t, eid, "oxfordhip")
		v := getPromsForm(t, w.cara, behalfPromsPath(w.a, eid, hip, ""))
		refused(t, w.cara.Do("PUT", behalfPromsPath(w.a, eid, hip, "/answers/"+v.Chapters[0].ID.String()), map[string]any{"data": "x", "revision": 0}), http.StatusBadRequest)
		w.optIn(t, &w.a, map[string]any{"feature.proms": false})
		defer func() { w.optIn(t, &w.a, map[string]any{"feature.proms": nil}) }()
		refused(t, w.cara.Do("GET", behalfPromsPath(w.a, eid, hip, ""), nil), http.StatusForbidden)
	})
}

// Asked with the HQ (S57 answers 4, the default): the HQ's form lists them, and its Send sends each
// one started; one not started stays open (answers 5: a baseline never holds up the episode).
func TestHQSendsItsProms(t *testing.T) {
	t.Parallel()
	w := newBaselineWorld(t)
	eid, pat := w.patientEpisode(t, w.cara, w.a)
	hqPath := "/api/p/episodes/" + eid.String()
	hq := getPromsForm(t, pat, hqPath)
	if len(hq.Proms) != 2 || hq.Proms[0].Instrument != "eq5d5l" || hq.Proms[1].Name != "Your hip" { // S67: the patient's plain name
		t.Fatalf("the HQ's PROMs = %+v", hq.Proms)
	}
	hip := hq.Proms[1]
	pat.Do("PUT", hqPath+"/answers/"+hq.Chapters[0].ID.String(), map[string]any{"data": map[string]any{"q_smokes": false}, "revision": 0}).Want(t, http.StatusOK)
	// Half the Oxford Hip Score: sent with the HQ, Incomplete (the result is the service's).
	pat.Do("PUT", promsPath(eid, hip.FormID, "/answers/"+hip.Chapter.ID.String()), map[string]any{"data": oxfordAnswers("ohs", 7, 8, 9, 10, 11, 12), "revision": hip.Revision}).Want(t, http.StatusOK)
	pat.Do("POST", hqPath+"/submit", nil).Want(t, http.StatusNoContent)

	var hipStatus, eqStatus string
	w.db.QueryRow(t.Context(), `SELECT status FROM episode_forms WHERE id = $1`, hip.FormID).Scan(&hipStatus)
	w.db.QueryRow(t.Context(), `SELECT status FROM episode_forms WHERE id = $1`, hq.Proms[0].FormID).Scan(&eqStatus)
	if hipStatus != "submitted" || eqStatus != "open" {
		t.Errorf("Oxford Hip %s, EQ-5D-5L %s", hipStatus, eqStatus)
	}
	if n := count(t, w.db, `SELECT count(*) FROM form_outputs WHERE episode_form_id = $1`, hip.FormID); n != 1 {
		t.Errorf("%d results", n)
	}
	var status string
	w.db.QueryRow(t.Context(), `SELECT status FROM episodes WHERE id = $1`, eid).Scan(&status)
	if status != "ready_for_review" {
		t.Errorf("status %s", status)
	}
	// Once the HQ is sent, the one not started is filled in on its own.
	if got := getPromsForm(t, pat, promsPath(eid, hq.Proms[0].FormID, "")); got.Submitted {
		t.Error("EQ-5D-5L was sent")
	}
	// Asked separately: the HQ's form lists none. S60: how the baseline is asked lives on the
	// pathway now, not the procedure.
	rev := findPathway(listPathways(t, w.author, w.a.Org), "Hip replacement pathway").Revision
	w.author.Do("PATCH", w.pathwayPath("Hip replacement"), map[string]any{"promsWithHq": false, "revision": rev}).Want(t, http.StatusNoContent)
	eid2, pat2 := w.patientEpisode(t, w.cara, w.a)
	if got := getPromsForm(t, pat2, "/api/p/episodes/"+eid2.String()); len(got.Proms) != 0 {
		t.Errorf("asked separately, the HQ lists %+v", got.Proms)
	}
}

// promsSent is a PROMs form's status, and how many results it has.
func (w *baselineWorld) promsSent(t *testing.T, formID uuid.UUID) (string, int) {
	t.Helper()
	var status string
	if err := w.db.QueryRow(t.Context(), `SELECT status FROM episode_forms WHERE id = $1`, formID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	return status, count(t, w.db, `SELECT count(*) FROM form_outputs WHERE episode_form_id = $1`, formID)
}

// A PROMs form pre-filled from the HQ counts as started only once the patient answers its card or
// saves it (S57 verification 1, finding 1): untouched, the HQ's Send leaves it open.
func TestHQSendLeavesAnUntouchedPrefilledPromsFormOpen(t *testing.T) {
	t.Parallel()
	w := newBaselineWorld(t)
	for _, c := range []struct {
		name, choice, status string
		results              int
	}{
		{"untouched: stays open", "", "open", 0},
		{"its card answered: sent too", "still_correct", "submitted", 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			eid, pat := w.patientEpisode(t, w.cara, w.a)
			hqPath := "/api/p/episodes/" + eid.String()
			hq := getPromsForm(t, pat, hqPath)
			pat.Do("PUT", hqPath+"/answers/"+hq.Chapters[0].ID.String(), map[string]any{"data": map[string]any{"ohs_1": "2", "q_smokes": false}, "revision": 0}).Want(t, http.StatusOK)
			hip := getPromsForm(t, pat, hqPath).Proms[1] // loaded again: pre-filled now
			if hip.Revision != 1 || hip.Answers["ohs_1"] != "2" {
				t.Fatalf("not pre-filled: %+v", hip)
			}
			if c.choice != "" {
				pat.Do("POST", promsPath(eid, hip.FormID, "/prefill/"+hip.Chapter.ID.String()), map[string]any{"choice": c.choice, "shown": hip.Answers}).Want(t, http.StatusNoContent)
			}
			pat.Do("POST", hqPath+"/submit", nil).Want(t, http.StatusNoContent)
			if status, results := w.promsSent(t, hip.FormID); status != c.status || results != c.results {
				t.Errorf("Oxford Hip %s with %d results, want %s with %d", status, results, c.status, c.results)
			}
		})
	}
}

// An untouched pre-filled baseline follows the HQ's answers each time it's loaded (Rahul, 30 Nov:
// S57 test report 3); once the patient saves it or answers its card, it's theirs and never changed.
func TestUntouchedPrefilledPromsFormFollowsTheHQ(t *testing.T) {
	t.Parallel()
	w := newBaselineWorld(t)
	// start is a new episode with the HQ's hip question answered, and a save of that question again
	// (nil: cleared).
	start := func(t *testing.T) (eid uuid.UUID, pat *apitest.Client, hqPath string, answer func(v any)) {
		eid, pat = w.patientEpisode(t, w.cara, w.a)
		hqPath = "/api/p/episodes/" + eid.String()
		set, revision := getPromsForm(t, pat, hqPath).Chapters[0].ID, 0
		answer = func(v any) {
			t.Helper()
			data := map[string]any{"q_smokes": false}
			if v != nil {
				data["ohs_1"] = v
			}
			pat.Do("PUT", hqPath+"/answers/"+set.String(), map[string]any{"data": data, "revision": revision}).Want(t, http.StatusOK)
			revision++
		}
		answer("2")
		return
	}
	// want checks the Oxford Hip Score inside the HQ's GET: its first answer (nil: none) and revision.
	want := func(t *testing.T, pat *apitest.Client, hqPath string, answer any, revision int32) {
		t.Helper()
		if hip := getPromsForm(t, pat, hqPath).Proms[1]; hip.Answers["ohs_1"] != answer || hip.Revision != revision {
			t.Errorf("Oxford Hip answers %v at revision %d, want ohs_1 %v at %d", hip.Answers, hip.Revision, answer, revision)
		}
	}

	t.Run("untouched: changed, cleared and answered again, on each load", func(t *testing.T) {
		eid, pat, hqPath, answer := start(t)
		want(t, pat, hqPath, "2", 1)
		answer("0")
		want(t, pat, hqPath, "0", 1)
		// Its own GET, and staff's Fill in for the patient, follow too.
		hip := w.formOf(t, eid, "oxfordhip")
		answer("1")
		v := getPromsForm(t, pat, promsPath(eid, hip, ""))
		cid := v.Chapters[0].ID
		if v.Answers[cid]["ohs_1"] != "1" || v.Prefill[cid].Answers["ohs_1"].MatchedBy != "key" {
			t.Errorf("its own GET: %v, %+v", v.Answers[cid], v.Prefill[cid])
		}
		answer("3")
		if v := getPromsForm(t, w.cara, behalfPromsPath(w.a, eid, hip, "")); v.Answers[cid]["ohs_1"] != "3" {
			t.Errorf("staff's GET: %v", v.Answers[cid])
		}
		// Nothing changed: nothing is written.
		updated := func() (at string) {
			w.db.QueryRow(t.Context(), `SELECT updated_at::text FROM episode_answers WHERE episode_form_id = $1`, hip).Scan(&at)
			return
		}
		before := updated()
		want(t, pat, hqPath, "3", 1)
		if got := updated(); got != before {
			t.Errorf("written again with nothing changed: %s, then %s", before, got)
		}
		answer(nil)
		want(t, pat, hqPath, nil, 0)
		answer("4")
		want(t, pat, hqPath, "4", 1)
	})
	t.Run("its card answered: never changed", func(t *testing.T) {
		eid, pat, hqPath, answer := start(t)
		hip := getPromsForm(t, pat, hqPath).Proms[1]
		pat.Do("POST", promsPath(eid, hip.FormID, "/prefill/"+hip.Chapter.ID.String()), map[string]any{"choice": "check_each", "shown": hip.Answers}).Want(t, http.StatusNoContent)
		answer("0")
		want(t, pat, hqPath, "2", 1)
		answer(nil)
		want(t, pat, hqPath, "2", 1)
	})
	t.Run("saved by the patient: never changed", func(t *testing.T) {
		eid, pat, hqPath, answer := start(t)
		hip := getPromsForm(t, pat, hqPath).Proms[1]
		pat.Do("PUT", promsPath(eid, hip.FormID, "/answers/"+hip.Chapter.ID.String()), map[string]any{"data": map[string]any{"ohs_1": "4"}, "revision": 1}).Want(t, http.StatusOK)
		answer("0")
		want(t, pat, hqPath, "4", 2)
	})
}

// The card's button on a PROMs form says which answers it showed (S57 test report 4, F1): the form may
// have been filled again from the HQ since that page loaded, so on an out-of-date page it's refused,
// also once another page has answered the card, and nothing is recorded or changed.
func TestPromsCardIsRefusedOnAnOutOfDatePage(t *testing.T) {
	t.Parallel()
	w := newBaselineWorld(t)
	for _, c := range []struct {
		name  string
		route func(eid, hip uuid.UUID, rest string) string
		by    func(pat *apitest.Client) *apitest.Client
	}{
		{"the patient", promsPath, func(pat *apitest.Client) *apitest.Client { return pat }},
		{"staff for them", func(eid, hip uuid.UUID, rest string) string { return behalfPromsPath(w.a, eid, hip, rest) },
			func(*apitest.Client) *apitest.Client { return w.cara }},
	} {
		t.Run(c.name, func(t *testing.T) {
			eid, pat := w.patientEpisode(t, w.cara, w.a)
			hqPath := "/api/p/episodes/" + eid.String()
			set := getPromsForm(t, pat, hqPath).Chapters[0].ID
			answer := func(v string, revision int) {
				pat.Do("PUT", hqPath+"/answers/"+set.String(), map[string]any{"data": map[string]any{"ohs_1": v, "q_smokes": false}, "revision": revision}).Want(t, http.StatusOK)
			}
			answer("2", 0)
			old := getPromsForm(t, pat, hqPath).Proms[1] // the page that goes out of date
			answer("0", 1)
			latest := getPromsForm(t, pat, hqPath).Proms[1] // filled again
			cid := old.Chapter.ID
			press := func(choice string, shown any) *apitest.Resp {
				return c.by(pat).Do("POST", c.route(eid, old.FormID, "/prefill/"+cid.String()), map[string]any{"choice": choice, "shown": shown})
			}
			row := func() (data, choice string) {
				if err := w.db.QueryRow(t.Context(), `SELECT data->>'ohs_1', coalesce(prefill_choice, '') FROM episode_answers WHERE episode_form_id = $1`, old.FormID).Scan(&data, &choice); err != nil {
					t.Fatal(err)
				}
				return
			}
			for _, choice := range []string{"still_correct", "check_each"} {
				refused(t, press(choice, old.Answers), http.StatusConflict)
			}
			refused(t, c.by(pat).Do("POST", c.route(eid, old.FormID, "/prefill/"+cid.String()), map[string]any{"choice": "check_each"}), http.StatusBadRequest)
			if data, choice := row(); data != "0" || choice != "" {
				t.Errorf("after the refusals: %q, choice %q", data, choice)
			}
			press("still_correct", latest.Answers).Want(t, http.StatusNoContent)
			refused(t, press("check_each", old.Answers), http.StatusConflict) // the first button is kept, but this page is still out of date
			press("check_each", latest.Answers).Want(t, http.StatusNoContent) // a second tab that's up to date, as before
			if data, choice := row(); data != "0" || choice != "still_correct" {
				t.Errorf("at the end: %q, choice %q", data, choice)
			}
		})
	}
}

// The card's button follows the HQ's answers itself: no page need have loaded the form since the HQ's
// answer changed (S57 verification 2, finding 1).
func TestPromsCardFollowsTheHQItself(t *testing.T) {
	t.Parallel()
	w := newBaselineWorld(t)
	for _, c := range []struct {
		name  string
		route func(eid, hip uuid.UUID, rest string) string
		by    func(pat *apitest.Client) *apitest.Client
	}{
		{"the patient", promsPath, func(pat *apitest.Client) *apitest.Client { return pat }},
		{"staff for them", func(eid, hip uuid.UUID, rest string) string { return behalfPromsPath(w.a, eid, hip, rest) },
			func(*apitest.Client) *apitest.Client { return w.cara }},
	} {
		t.Run(c.name, func(t *testing.T) {
			eid, pat := w.patientEpisode(t, w.cara, w.a)
			hqPath := "/api/p/episodes/" + eid.String()
			set := getPromsForm(t, pat, hqPath).Chapters[0].ID
			answer := func(data map[string]any, revision int) {
				pat.Do("PUT", hqPath+"/answers/"+set.String(), map[string]any{"data": data, "revision": revision}).Want(t, http.StatusOK)
			}
			answer(map[string]any{"ohs_1": "1", "q_smokes": false}, 0)
			old := getPromsForm(t, pat, hqPath).Proms[1]
			press := func(choice string, shown any) *apitest.Resp {
				return c.by(pat).Do("POST", c.route(eid, old.FormID, "/prefill/"+old.Chapter.ID.String()), map[string]any{"choice": choice, "shown": shown})
			}
			stored := func() []string { // the row's answer and button, if there's a row
				var data, choice string
				if err := w.db.QueryRow(t.Context(), `SELECT data->>'ohs_1', coalesce(prefill_choice, '') FROM episode_answers
					WHERE episode_form_id = $1`, old.FormID).Scan(&data, &choice); err != nil {
					return nil
				}
				return []string{data, choice}
			}

			answer(map[string]any{"ohs_1": "0", "q_smokes": false}, 1) // and nothing loads the form again
			for _, choice := range []string{"check_each", "still_correct"} {
				refused(t, press(choice, old.Answers), http.StatusConflict)
				if got := stored(); !slices.Equal(got, []string{"0", ""}) {
					t.Errorf("after %s: %v, want the HQ's latest answer and no button", choice, got)
				}
			}
			press("check_each", map[string]any{"ohs_1": "0"}).Want(t, http.StatusNoContent)

			// Once it's pressed, the form is the patient's: the HQ changes nothing in it.
			answer(map[string]any{"ohs_1": "3", "q_smokes": false}, 2)
			press("check_each", map[string]any{"ohs_1": "0"}).Want(t, http.StatusNoContent)
			if got := stored(); !slices.Equal(got, []string{"0", "check_each"}) {
				t.Errorf("after the button: %v", got)
			}
		})
	}
	t.Run("the HQ's answer taken away: nothing is left to confirm", func(t *testing.T) {
		eid, pat := w.patientEpisode(t, w.cara, w.a)
		hqPath := "/api/p/episodes/" + eid.String()
		set := getPromsForm(t, pat, hqPath).Chapters[0].ID
		pat.Do("PUT", hqPath+"/answers/"+set.String(), map[string]any{"data": map[string]any{"ohs_1": "1"}, "revision": 0}).Want(t, http.StatusOK)
		old := getPromsForm(t, pat, hqPath).Proms[1]
		pat.Do("PUT", hqPath+"/answers/"+set.String(), map[string]any{"data": map[string]any{"q_smokes": false}, "revision": 1}).Want(t, http.StatusOK)
		refused(t, pat.Do("POST", promsPath(eid, old.FormID, "/prefill/"+old.Chapter.ID.String()), map[string]any{"choice": "check_each", "shown": old.Answers}), http.StatusConflict)
		if n := count(t, w.db, `SELECT count(*) FROM episode_answers WHERE episode_form_id = $1`, old.FormID); n != 0 {
			t.Errorf("%d rows left", n)
		}
	})
	t.Run("a change to the HQ still being saved is waited for", func(t *testing.T) {
		eid, pat := w.patientEpisode(t, w.cara, w.a)
		hqPath := "/api/p/episodes/" + eid.String()
		set := getPromsForm(t, pat, hqPath).Chapters[0].ID
		pat.Do("PUT", hqPath+"/answers/"+set.String(), map[string]any{"data": map[string]any{"ohs_1": "1"}, "revision": 0}).Want(t, http.StatusOK)
		old := getPromsForm(t, pat, hqPath).Proms[1]
		r := meanwhile(t, w.db, `UPDATE episode_answers SET data = '{"ohs_1":"0"}', revision = 2 WHERE chapter_id = $1
			AND episode_form_id = (SELECT id FROM episode_forms WHERE episode_id = $2 AND kind = 'hq')`, []any{set, eid}, func() *apitest.Resp {
			return pat.Do("POST", promsPath(eid, old.FormID, "/prefill/"+old.Chapter.ID.String()), map[string]any{"choice": "still_correct", "shown": old.Answers})
		})
		refused(t, r, http.StatusConflict)
	})
	t.Run("it uses one connection", func(t *testing.T) {
		eid, pat := w.patientEpisode(t, w.cara, w.a)
		hqPath := "/api/p/episodes/" + eid.String()
		set := getPromsForm(t, pat, hqPath).Chapters[0].ID
		pat.Do("PUT", hqPath+"/answers/"+set.String(), map[string]any{"data": map[string]any{"ohs_1": "1"}, "revision": 0}).Want(t, http.StatusOK)
		old := getPromsForm(t, pat, hqPath).Proms[1]
		withOneConnection(t, w.db, func() *apitest.Resp {
			return pat.Do("POST", promsPath(eid, old.FormID, "/prefill/"+old.Chapter.ID.String()), map[string]any{"choice": "still_correct", "shown": old.Answers})
		}).Want(t, http.StatusNoContent)
	})
}

// A PROMs form someone else sends while the HQ is being sent (staff's Fill in for the patient) is
// skipped: the HQ is still sent, and the form's answers aren't worked out or noted twice (S57
// verification 1, finding 2).
func TestHQSendSkipsAPromsFormSentMeanwhile(t *testing.T) {
	t.Parallel()
	w := newBaselineWorld(t)
	eid, pat := w.patientEpisode(t, w.cara, w.a)
	hqPath := "/api/p/episodes/" + eid.String()
	hq := getPromsForm(t, pat, hqPath)
	eq, hip := hq.Proms[0], hq.Proms[1]
	pat.Do("PUT", hqPath+"/answers/"+hq.Chapters[0].ID.String(), map[string]any{"data": map[string]any{"q_smokes": false}, "revision": 0}).Want(t, http.StatusOK)
	pat.Do("PUT", promsPath(eid, hip.FormID, "/answers/"+hip.Chapter.ID.String()), map[string]any{"data": oxfordAnswers("ohs"), "revision": hip.Revision}).Want(t, http.StatusOK)
	pat.Do("PUT", promsPath(eid, eq.FormID, "/answers/"+eq.Chapter.ID.String()), map[string]any{"data": map[string]any{"eq5d_vas": 70}, "revision": eq.Revision}).Want(t, http.StatusOK)

	r := meanwhile(t, w.db, `UPDATE episode_forms SET status = 'submitted', submitted_at = now(), submitted_by = $2 WHERE id = $1`,
		[]any{hip.FormID, w.carol.ID}, func() *apitest.Resp { return pat.Do("POST", hqPath+"/submit", nil) })
	r.Want(t, http.StatusNoContent)
	var status string
	w.db.QueryRow(t.Context(), `SELECT status FROM episodes WHERE id = $1`, eid).Scan(&status)
	if status != "ready_for_review" {
		t.Errorf("episode %s", status)
	}
	if status, results := w.promsSent(t, hip.FormID); status != "submitted" || results != 0 {
		t.Errorf("Oxford Hip %s with %d results: the other send's to store", status, results)
	}
	if n := count(t, w.db, `SELECT count(*) FROM episode_events WHERE episode_id = $1 AND text LIKE 'Oxford Hip Score%completed%'`, eid); n != 0 {
		t.Errorf("%d General notes lines for the other send's form", n)
	}
	// The other started form still goes with the HQ.
	if status, results := w.promsSent(t, eq.FormID); status != "submitted" || results != 1 {
		t.Errorf("EQ-5D-5L %s with %d results", status, results)
	}
}

// The episode's Pathway panel (S57's PROMs panel, widened in S60): each baseline with its state and
// result, and the pathway's steps with their own day (or none while they wait for a date), those the
// hospital may not use marked (answers 3). Any clinician at the hospital; PROMs off there: 403, and
// the episode GET's promsOn is false.
type promsPanel struct {
	Hospital string
	WithHq   bool
	Steps    []struct {
		Kind       string
		Anchor     string
		Instrument string
		Days       int
		Window     int
		NotAllowed bool
		Day        *string
		Name       string
		Title      string
		Team       string
		Done       bool
	}
	Forms []struct {
		ID              uuid.UUID
		Instrument      string
		Name            string
		At              string
		State           string
		SubmittedByName *string
		Result          map[string]any
		ResultError     *string
	}
}

func TestEpisodePromsPanel(t *testing.T) {
	t.Parallel()
	w := newBaselineWorld(t)
	eid, pat := w.patientEpisode(t, w.cara, w.a)
	panelPath := at(w.a, "/episodes/"+eid.String()+"/proms")
	panel := func(t *testing.T, c *apitest.Client, path string) promsPanel {
		t.Helper()
		r := c.Do("GET", path, nil)
		r.Want(t, http.StatusOK)
		var p promsPanel
		r.Decode(t, &p)
		return p
	}

	t.Run("happy path: not started, started, completed with its result", func(t *testing.T) {
		p := panel(t, w.cara, panelPath)
		if len(p.Forms) != 2 || p.Forms[0].State != "not_started" || len(p.Steps) != 4 || !p.WithHq || p.Hospital != w.hospitalName(t, w.a) {
			t.Fatalf("panel = %+v", p)
		}
		hip := p.Forms[1]
		hq := getPromsForm(t, pat, promsPath(eid, hip.ID, ""))
		cid := hq.Chapters[0].ID
		pat.Do("PUT", promsPath(eid, hip.ID, "/answers/"+cid.String()), map[string]any{"data": map[string]any{"ohs_1": "3"}, "revision": hq.Revisions[cid]}).Want(t, http.StatusOK)
		if got := panel(t, w.cara, panelPath); got.Forms[1].State != "started" {
			t.Errorf("state %s", got.Forms[1].State)
		}
		pat.Do("POST", promsPath(eid, hip.ID, "/submit"), nil).Want(t, http.StatusNoContent)
		got := panel(t, w.cara, panelPath).Forms[1]
		if got.State != "completed" || got.Result["fake"] != "oxfordhip" || got.SubmittedByName != nil {
			t.Errorf("completed form %+v", got)
		}
		r := w.cara.Do("GET", at(w.a, "/episodes/"+eid.String()), nil)
		var ep struct{ PromsOn bool }
		r.Decode(t, &ep)
		if !ep.PromsOn {
			t.Error("promsOn = false")
		}
		if n := count(t, w.db, `SELECT count(*) FROM audit_log WHERE action = 'proms.list' AND $1 = ANY(episode_ids)`, eid); n == 0 {
			t.Error("not audited")
		}
		// A2: the Oxford Hip lines are marked, with no form.
		a2 := w.newEpisode(t, w.val, w.a2, w.hip)
		p2 := panel(t, w.val, at(w.a2, "/episodes/"+a2.String()+"/proms"))
		if len(p2.Forms) != 1 || !p2.Steps[1].NotAllowed || p2.Steps[0].NotAllowed || p2.Hospital != w.hospitalName(t, w.a2) {
			t.Errorf("A2's panel %+v", p2)
		}
	})

	t.Run("no sign-in", func(t *testing.T) {
		w.anon.Do("GET", panelPath, nil).Want(t, http.StatusUnauthorized)
	})

	t.Run("wrong hospital: Val at A2", func(t *testing.T) {
		refused(t, w.val.Do("GET", at(w.a2, "/episodes/"+eid.String()+"/proms"), nil), http.StatusNotFound)
		refused(t, w.val.Do("GET", panelPath, nil), http.StatusNotFound)
	})

	t.Run("another trust", func(t *testing.T) {
		refused(t, w.other.Do("GET", panelPath, nil), http.StatusNotFound)
		refused(t, w.other.Do("GET", at(w.b, "/episodes/"+eid.String()+"/proms"), nil), http.StatusNotFound)
	})

	t.Run("invalid input, and PROMs off: 403 and promsOn false", func(t *testing.T) {
		refused(t, w.cara.Do("GET", at(w.a, "/episodes/nope/proms"), nil), http.StatusNotFound)
		w.optIn(t, &w.a, map[string]any{"feature.proms": false})
		defer func() { w.optIn(t, &w.a, map[string]any{"feature.proms": nil}) }()
		refused(t, w.cara.Do("GET", panelPath, nil), http.StatusForbidden)
		r := w.cara.Do("GET", at(w.a, "/episodes/"+eid.String()), nil)
		var ep struct{ PromsOn bool }
		r.Decode(t, &ep)
		if ep.PromsOn {
			t.Error("promsOn = true")
		}
	})
}

// The patient's home (S57 answers 4): once the HQ is sent, the episode's card lists its PROMs:
// the ones still to do (asked separately, or not started inside the HQ) and the ones sent.
func TestHomeListsProms(t *testing.T) {
	t.Parallel()
	w := newBaselineWorld(t)
	eid, pat := w.patientEpisode(t, w.cara, w.a)
	home := func(t *testing.T) []struct {
		ID, Name, State string
	} {
		t.Helper()
		r := pat.Do("GET", "/api/p/home", nil)
		r.Want(t, http.StatusOK)
		var h struct {
			Episodes []struct {
				ID    uuid.UUID
				Proms []struct{ ID, Name, State string }
			}
		}
		r.Decode(t, &h)
		for _, e := range h.Episodes {
			if e.ID == eid {
				return e.Proms
			}
		}
		t.Fatal("episode not on the home")
		return nil
	}
	if got := home(t); len(got) != 0 {
		t.Fatalf("before the HQ is sent: %v (they're inside it)", got)
	}
	hq := getPromsForm(t, pat, "/api/p/episodes/"+eid.String())
	hip := hq.Proms[1]
	pat.Do("PUT", promsPath(eid, hip.FormID, "/answers/"+hip.Chapter.ID.String()), map[string]any{"data": oxfordAnswers("ohs"), "revision": hip.Revision}).Want(t, http.StatusOK)
	pat.Do("POST", "/api/p/episodes/"+eid.String()+"/submit", nil).Want(t, http.StatusNoContent)
	got := home(t)
	// S67: the patient's own plain name for it, never "EQ-5D-5L".
	if len(got) != 2 || got[0].Name != "Your health today" || got[0].State != "to_do" || got[1].State != "sent" {
		t.Errorf("after the HQ: %+v", got)
	}
}

func (w *baselineWorld) hospitalName(t *testing.T, h apitest.Hospital) string {
	t.Helper()
	var name string
	if err := w.db.QueryRow(t.Context(), `SELECT name FROM hospitals WHERE id = $1`, h.ID).Scan(&name); err != nil {
		t.Fatal(err)
	}
	return name
}
