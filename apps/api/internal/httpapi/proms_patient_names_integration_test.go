//go:build integration

package httpapi_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
)

// Plain names for patients (session S67; Rahul, 29 Dec): a patient is told "Your health today",
// never "EQ-5D-5L", which means nothing to them. Staff keep the official name everywhere — the
// episode's Pathway panel, the documents, the report and its CSV. One helper decides
// (proms.PatientName), and a trust's own check-in keeps the name the trust gave it.
func TestPatientsSeePlainPromsNames(t *testing.T) {
	t.Parallel()
	w := newBaselineWorld(t)
	eid, pat := w.patientEpisode(t, w.cara, w.a)
	eq := w.formOf(t, eid, "eq5d5l")
	hip := w.formOf(t, eid, "oxfordhip")

	t.Run("the HQ's PROMs sections, and the form's own page", func(t *testing.T) {
		hq := getPromsForm(t, pat, "/api/p/episodes/"+eid.String())
		var got []string
		for _, p := range hq.Proms {
			got = append(got, p.Name)
		}
		if len(got) != 2 || got[0] != "Your health today" || got[1] != "Your hip" {
			t.Errorf("the HQ's PROMs sections = %v", got)
		}
		if v := getPromsForm(t, pat, promsPath(eid, eq, "")); v.QuestionnaireName != "Your health today" {
			t.Errorf("the form's own page = %q", v.QuestionnaireName)
		}
		if v := getPromsForm(t, pat, promsPath(eid, hip, "")); v.QuestionnaireName != "Your hip" {
			t.Errorf("the form's own page = %q", v.QuestionnaireName)
		}
		// The HQ itself keeps its own name: only the platform's instruments get a plain one.
		if hq.QuestionnaireName == "Your health today" {
			t.Errorf("the HQ's name = %q", hq.QuestionnaireName)
		}
	})

	t.Run("the Question Set's own heading, which the patient reads when it's open", func(t *testing.T) {
		v := getPromsForm(t, pat, promsPath(eid, hip, ""))
		if len(v.Chapters) != 1 || v.Chapters[0].Name != "Your hip" {
			t.Errorf("the form's Question Sets = %+v", v.Chapters)
		}
		hq := getPromsForm(t, pat, "/api/p/episodes/"+eid.String())
		if len(hq.Proms) != 2 || hq.Proms[0].Chapter.Name != "Your health today" {
			t.Errorf("the HQ's PROMs Question Sets = %+v", hq.Proms)
		}
	})

	t.Run("staff filling it in for the patient read the patient's words, with the official name beside them", func(t *testing.T) {
		v := getPromsForm(t, w.cara, behalfPromsPath(w.a, eid, eq, ""))
		if v.OfficialName != "EQ-5D-5L" {
			t.Errorf("officialName = %q", v.OfficialName)
		}
		if v := getPromsForm(t, w.cara, behalfPromsPath(w.a, eid, eq, "")); v.QuestionnaireName != "Your health today" {
			t.Errorf("on the patient's behalf = %q", v.QuestionnaireName)
		}
	})

	t.Run("the patient's home", func(t *testing.T) {
		hq := getPromsForm(t, pat, "/api/p/episodes/"+eid.String())
		h := hq.Proms[1]
		pat.Do("PUT", promsPath(eid, h.FormID, "/answers/"+h.Chapter.ID.String()),
			map[string]any{"data": oxfordAnswers("ohs"), "revision": h.Revision}).Want(t, http.StatusOK)
		pat.Do("POST", "/api/p/episodes/"+eid.String()+"/submit", nil).Want(t, http.StatusNoContent)
		r := pat.Do("GET", "/api/p/home", nil)
		r.Want(t, http.StatusOK)
		var home struct {
			Episodes []struct {
				ID    uuid.UUID
				Proms []struct{ Name, State string }
			}
		}
		r.Decode(t, &home)
		var got []string
		for _, e := range home.Episodes {
			if e.ID == eid {
				for _, p := range e.Proms {
					got = append(got, p.Name)
				}
			}
		}
		if len(got) != 2 || got[0] != "Your health today" || got[1] != "Your hip" {
			t.Errorf("the home's card = %v", got)
		}
	})

	t.Run("staff keep the official name on the episode's Pathway panel", func(t *testing.T) {
		r := w.cara.Do("GET", at(w.a, "/episodes/"+eid.String()+"/proms"), nil)
		r.Want(t, http.StatusOK)
		var p promsPanel
		r.Decode(t, &p)
		var got []string
		for _, f := range p.Forms {
			got = append(got, f.Name)
		}
		if len(got) != 2 || got[0] != "EQ-5D-5L" || got[1] != "Oxford Hip Score" {
			t.Errorf("the staff panel = %v", got)
		}
	})
}
