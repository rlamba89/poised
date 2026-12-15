//go:build integration

package httpapi_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"sort"
	"testing"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// The baseline (plan C9, session S57; PRM-01, PRM-02, PRM-08): a new episode copies the steps of
// its procedure's care pathway (S57 answers 2, S60 answers 2) and gets one form per baseline step
// its hospital may use (answers 3); a change of procedure swaps the forms nobody has started.

// baselineWorld is trust A, whose PROMs are on with EQ-5D-5L and both Oxford scores, Hospital A1
// following the trust and Hospital A2 opted out of the Oxford Hip Score (its override wins), with
// a hip and a knee procedure; and trust B.
type baselineWorld struct {
	*promsWorld
	hip, knee    uuid.UUID
	pathways     map[string]uuid.UUID // the pathway behind each procedure, by the procedure's name
	hq           apitest.HQ
	cara, val    *apitest.Client // clinicians at A1 and A2
	patientA     uuid.UUID       // a patient of trust A
	carol, valia apitest.User
}

func newBaselineWorld(t *testing.T) *baselineWorld {
	t.Helper()
	w := &baselineWorld{promsWorld: newPromsWorld(t), pathways: map[string]uuid.UUID{}}
	w.optIn(t, nil, map[string]any{"feature.proms": true, "instrument.eq5d5l": true, "instrument.oxfordHip": true, "instrument.oxfordKnee": true})
	w.optIn(t, &w.a2, map[string]any{"instrument.oxfordHip": false})
	w.hq = w.fx.PublishedHQ(t, w.a, w.alex, "hip_hq.json")
	w.carol, w.valia = w.fx.User(t, w.a, "clinician"), w.fx.User(t, w.a2, "clinician")
	w.cara, w.val = w.anon.LoginAs(t, w.carol), w.anon.LoginAs(t, w.valia)
	w.patientA = w.fx.Patient(t, w.a.Org, apitest.PatientRecord{FirstName: "Pat", LastName: "Baseline", DateOfBirth: "1960-05-04"})
	w.fx.EpisodeOf(t, w.hq, w.a, w.patientA, w.alex, "") // so they're one of A1's patients
	w.fx.Member(t, w.alex, w.a2, "super_clinician")
	add := func(name, steps string) uuid.UUID {
		way := addPathway(t, w.author, w.a.Org, name+" pathway", steps)
		r := w.author.Do("POST", proceduresPath(w.a.Org, ""), map[string]any{"name": name, "code": "", "specialty": "",
			"pathwayId": way.String()})
		r.Want(t, http.StatusCreated)
		var got struct{ ID uuid.UUID }
		r.Decode(t, &got)
		w.pathways[name] = way
		return got.ID
	}
	w.hip = add("Hip replacement", hipSteps)
	w.knee = add("Knee replacement", `[{"kind":"form","anchor":"baseline","instrument":"eq5d5l"},
		{"kind":"form","anchor":"baseline","instrument":"oxfordknee"},
		{"kind":"form","anchor":"discharge","days":180,"window":28,"instrument":"oxfordknee"}]`)
	return w
}

// pathwayPath is the trust's pathway of that name, for a change.
func (w *baselineWorld) pathwayPath(name string) string {
	return pathwaysPath(w.a.Org, "/"+w.pathways[name].String())
}

// setSteps replaces a pathway's steps, sending the revision it has now.
func (w *baselineWorld) setSteps(t *testing.T, name, steps string) {
	t.Helper()
	rev := findPathway(listPathways(t, w.author, w.a.Org), name+" pathway").Revision
	body := map[string]any{"steps": json.RawMessage(steps), "revision": rev}
	w.author.Do("PATCH", w.pathwayPath(name), body).Want(t, http.StatusNoContent)
}

// newEpisode makes an episode at h, as c, on the procedure (uuid.Nil: none).
func (w *baselineWorld) newEpisode(t *testing.T, c *apitest.Client, h apitest.Hospital, procedure uuid.UUID) uuid.UUID {
	t.Helper()
	body := map[string]any{"patientId": w.patientA, "versionId": w.hq.VersionID, "procedureId": ""}
	if procedure != uuid.Nil {
		body["procedureId"] = procedure
	}
	if h != w.a { // the patient is A1's until an episode at A2 gives them a record there too
		body = map[string]any{"patient": map[string]any{"firstName": "Pat", "lastName": "Other " + uuid.NewString()[:6], "dateOfBirth": "1961-02-03",
			"sex": "female", "mobile": "", "email": "", "nationalId": ""}, "versionId": w.hq.VersionID, "procedureId": body["procedureId"]}
	}
	r := c.Do("POST", at(h, "/episodes"), body)
	r.Want(t, http.StatusCreated)
	var got struct{ ID uuid.UUID }
	r.Decode(t, &got)
	return got.ID
}

type baselineForm struct {
	ID        uuid.UUID
	Proms, At string
	VersionID uuid.UUID
	Status    string
}

func (w *baselineWorld) forms(t *testing.T, episode uuid.UUID) []baselineForm {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT f.id, f.proms, f.proms_at, f.version_id, f.status FROM episode_forms f
		JOIN questionnaire_versions v ON v.id = f.version_id JOIN questionnaires q ON q.id = v.questionnaire_id
		WHERE f.episode_id = $1 AND f.kind = 'proms' AND q.proms = f.proms AND v.status = 'published' ORDER BY f.proms`, episode)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []baselineForm
	for rows.Next() {
		var f baselineForm
		if err := rows.Scan(&f.ID, &f.Proms, &f.At, &f.VersionID, &f.Status); err != nil {
			t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}

func (w *baselineWorld) revision(t *testing.T, episode uuid.UUID) int32 {
	t.Helper()
	var n int32
	if err := w.db.QueryRow(t.Context(), `SELECT revision FROM episodes WHERE id = $1`, episode).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func formNames(fs []baselineForm) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Proms)
	}
	sort.Strings(out)
	return out
}

// episodePlan is the episode's copy of the pathway: each step's instrument, time point and whether
// the hospital may use it.
func (w *baselineWorld) episodePlan(t *testing.T, episode uuid.UUID) (lines []map[string]any, withHQ bool) {
	t.Helper()
	var raw []byte
	if err := w.db.QueryRow(t.Context(), `SELECT pathway, proms_with_hq FROM episodes WHERE id = $1`, episode).Scan(&raw, &withHQ); err != nil {
		t.Fatal(err)
	}
	json.Unmarshal(raw, &lines)
	return lines, withHQ
}

func TestEpisodeBaselineForms(t *testing.T) {
	t.Parallel()
	w := newBaselineWorld(t)

	t.Run("a hip episode at A1 has its two baselines, on the instruments' platform versions, and the plan's copy", func(t *testing.T) {
		id := w.newEpisode(t, w.cara, w.a, w.hip)
		fs := w.forms(t, id)
		if !slices.Equal(formNames(fs), []string{"eq5d5l", "oxfordhip"}) || fs[0].At != "baseline" || fs[0].Status != "open" {
			t.Fatalf("forms = %+v", fs)
		}
		lines, withHQ := w.episodePlan(t, id)
		if len(lines) != 4 || !withHQ {
			t.Fatalf("plan = %v, with the HQ %v", lines, withHQ)
		}
		for _, l := range lines {
			if l["notAllowed"] != nil {
				t.Errorf("A1 may use every line: %v", l)
			}
		}
		// A second episode reuses the platform versions.
		again := w.forms(t, w.newEpisode(t, w.cara, w.a, w.hip))
		if again[0].VersionID != fs[0].VersionID || again[1].VersionID != fs[1].VersionID {
			t.Errorf("versions %v, then %v", fs, again)
		}
		if n := count(t, w.db, `SELECT count(*) FROM questionnaires WHERE proms IS NOT NULL`); n != 2 {
			t.Errorf("%d platform PROMs questionnaires", n)
		}
	})

	t.Run("A2's own opt-out wins over the trust's: no Oxford Hip form, and the copy says why", func(t *testing.T) {
		id := w.newEpisode(t, w.val, w.a2, w.hip)
		if got := formNames(w.forms(t, id)); !slices.Equal(got, []string{"eq5d5l"}) {
			t.Fatalf("forms = %v", got)
		}
		lines, _ := w.episodePlan(t, id)
		for _, l := range lines {
			if (l["instrument"] == "oxfordhip") != (l["notAllowed"] == true) {
				t.Errorf("line %v", l)
			}
		}
	})

	t.Run("no procedure, or PROMs off at the hospital: no forms", func(t *testing.T) {
		if fs := w.forms(t, w.newEpisode(t, w.cara, w.a, uuid.Nil)); len(fs) != 0 {
			t.Errorf("no procedure: %v", fs)
		}
		w.optIn(t, &w.a2, map[string]any{"feature.proms": false})
		defer func() { w.optIn(t, &w.a2, map[string]any{"feature.proms": nil}) }()
		id := w.newEpisode(t, w.val, w.a2, w.hip)
		if fs := w.forms(t, id); len(fs) != 0 {
			t.Errorf("PROMs off: %v", fs)
		}
		lines, _ := w.episodePlan(t, id)
		for _, l := range lines {
			if l["notAllowed"] != true {
				t.Errorf("PROMs off, line %v", l)
			}
		}
	})

	t.Run("a later change to the procedure's plan leaves the episodes already made alone", func(t *testing.T) {
		id := w.newEpisode(t, w.cara, w.a, w.hip)
		rev := findPathway(listPathways(t, w.author, w.a.Org), "Hip replacement pathway").Revision
		w.author.Do("PATCH", w.pathwayPath("Hip replacement"), map[string]any{"steps": json.RawMessage(`[]`),
			"promsWithHq": false, "revision": rev}).Want(t, http.StatusNoContent)
		defer func() {
			w.author.Do("PATCH", w.pathwayPath("Hip replacement"), map[string]any{"steps": json.RawMessage(hipSteps),
				"promsWithHq": true, "revision": rev + 1}).Want(t, http.StatusNoContent)
		}()
		if got := formNames(w.forms(t, id)); len(got) != 2 {
			t.Errorf("forms = %v", got)
		}
		if lines, withHQ := w.episodePlan(t, id); len(lines) != 4 || !withHQ {
			t.Errorf("plan = %v, %v", lines, withHQ)
		}
		later := w.newEpisode(t, w.cara, w.a, w.hip)
		if fs := w.forms(t, later); len(fs) != 0 {
			t.Errorf("a new episode's forms = %v", fs)
		}
		if _, withHQ := w.episodePlan(t, later); withHQ {
			t.Error("a new episode didn't copy 'ask separately'")
		}
	})

	t.Run("a change of procedure swaps the forms nobody started and keeps a started one", func(t *testing.T) {
		id := w.newEpisode(t, w.cara, w.a, w.hip)
		before := w.forms(t, id)
		hipForm := before[slices.IndexFunc(before, func(f baselineForm) bool { return f.Proms == "oxfordhip" })]
		// The patient has started the Oxford Hip Score.
		var chapter uuid.UUID
		w.db.QueryRow(t.Context(), `SELECT c.id FROM chapters c WHERE c.version_id = $1`, hipForm.VersionID).Scan(&chapter)
		if _, err := w.db.Exec(t.Context(), `INSERT INTO episode_answers (episode_form_id, chapter_id, actor, data, revision)
			VALUES ($1, $2, 'patient', '{"ohs_1":"4"}', 1)`, hipForm.ID, chapter); err != nil {
			t.Fatal(err)
		}
		r := w.cara.Do("PATCH", at(w.a, "/episodes/"+id.String()), map[string]any{"procedureId": w.knee, "revision": w.revision(t, id),
			"anaesthetic": "", "consultant": ""})
		r.Want(t, http.StatusNoContent)
		after := w.forms(t, id)
		if !slices.Equal(formNames(after), []string{"eq5d5l", "oxfordhip", "oxfordknee"}) {
			t.Fatalf("forms = %v", formNames(after))
		}
		if !slices.ContainsFunc(after, func(f baselineForm) bool { return f.ID == hipForm.ID }) {
			t.Error("the started Oxford Hip form was replaced")
		}
		if lines, _ := w.episodePlan(t, id); len(lines) != 3 || lines[1]["instrument"] != "oxfordknee" {
			t.Errorf("plan = %v", lines)
		}
		// No procedure: the plan goes, the started form stays.
		w.cara.Do("PATCH", at(w.a, "/episodes/"+id.String()), map[string]any{"procedureId": "", "revision": w.revision(t, id),
			"anaesthetic": "", "consultant": ""}).Want(t, http.StatusNoContent)
		if got := formNames(w.forms(t, id)); !slices.Equal(got, []string{"oxfordhip"}) {
			t.Errorf("forms = %v", got)
		}
		if lines, _ := w.episodePlan(t, id); len(lines) != 0 {
			t.Errorf("plan = %v", lines)
		}
	})
}
