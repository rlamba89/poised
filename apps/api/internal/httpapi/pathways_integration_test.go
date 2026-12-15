//go:build integration

package httpapi_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// The trust's care pathways (session S60; PB-741): a library of timed steps, managed by whoever
// manages the procedures (S19 answers 1), with each procedure pointing at one in place of S57's
// PROMs plan.

// hipSteps is §11's PROMs for a hip replacement, as a pathway's steps: EQ-5D-5L and the Oxford Hip
// Score with the HQ and 180 days after discharge.
const hipSteps = `[{"kind":"form","anchor":"baseline","instrument":"eq5d5l"},
	{"kind":"form","anchor":"baseline","instrument":"oxfordhip"},
	{"kind":"form","anchor":"discharge","days":180,"window":28,"instrument":"eq5d5l"},
	{"kind":"form","anchor":"discharge","days":180,"window":28,"instrument":"oxfordhip"}]`

func pathwaysPath(org uuid.UUID, p string) string { return orgPath(org, "/pathways"+p) }

// pathwayView is a pathway as the trust's page reads it.
type pathwayView struct {
	ID             uuid.UUID
	Name           string
	Steps          json.RawMessage
	PromsWithHq    bool
	Revision       int32
	Retired        bool
	ProcedureNames []string
}

// addPathway creates a pathway and returns its id.
func addPathway(t *testing.T, c *apitest.Client, org uuid.UUID, name, steps string) uuid.UUID {
	t.Helper()
	r := c.Do("POST", pathwaysPath(org, ""), map[string]any{"name": name, "steps": json.RawMessage(steps)})
	r.Want(t, http.StatusCreated)
	var got struct{ ID uuid.UUID }
	r.Decode(t, &got)
	return got.ID
}

func listPathways(t *testing.T, c *apitest.Client, org uuid.UUID) []pathwayView {
	t.Helper()
	r := c.Do("GET", pathwaysPath(org, ""), nil)
	r.Want(t, http.StatusOK)
	var got []pathwayView
	r.Decode(t, &got)
	return got
}

func findPathway(ws []pathwayView, name string) *pathwayView {
	for i := range ws {
		if ws[i].Name == name {
			return &ws[i]
		}
	}
	return nil
}

func TestPathways(t *testing.T) {
	t.Parallel()
	w := newProcedureWorld(t)
	checkIn := w.fx.CheckIn(t, w.a1, w.alex, "published", "basic.json")
	draftCheckIn := w.fx.CheckIn(t, w.a1, w.alex, "draft", "basic.json")
	otherCheckIn := w.fx.CheckIn(t, w.b1, w.bea, "published", "basic.json")
	video := w.fx.ContentItem(t, w.a1.Org, "Getting fit for surgery")
	otherVideo := w.fx.ContentItem(t, w.b1.Org, "Another trust's video")
	id := addPathway(t, w.alexC, w.a1.Org, "Hip pathway", hipSteps)
	path := pathwaysPath(w.a1.Org, "/"+id.String())

	t.Run("happy path: Alex builds a pathway of all three kinds and the list reads it back", func(t *testing.T) {
		got := findPathway(listPathways(t, w.alexC, w.a1.Org), "Hip pathway")
		if got == nil || got.Revision != 1 || !got.PromsWithHq {
			t.Fatalf("listed %+v", got)
		}
		steps := fmt.Sprintf(`[{"kind":"form","anchor":"operation","days":-14,"window":14,"checkIn":%q},
			{"kind":"information","anchor":"operation","days":-7,"content":%q},
			{"kind":"task","anchor":"discharge","days":2,"team":"nurse","title":"Ring the patient"},
			{"kind":"form","anchor":"discharge","days":180,"window":28,"instrument":"eq5d5l"}]`, checkIn.ID, video)
		w.alexC.Do("PATCH", path, map[string]any{"steps": json.RawMessage(steps), "revision": got.Revision,
			"promsWithHq": false}).Want(t, http.StatusNoContent)
		got = findPathway(listPathways(t, w.cara, w.a1.Org), "Hip pathway")
		var stored []map[string]any
		json.Unmarshal(got.Steps, &stored)
		if len(stored) != 4 || got.Revision != 2 || got.PromsWithHq {
			t.Fatalf("stored %s, revision %d, with the HQ %v", got.Steps, got.Revision, got.PromsWithHq)
		}
		if stored[0]["id"] == nil || stored[0]["days"] != float64(-14) {
			t.Errorf("the first step is %v", stored[0])
		}
		// A rename leaves the steps as they are, and an admin may rename it too.
		w.adaC.Do("PATCH", path, map[string]any{"name": "Total hip pathway", "revision": got.Revision}).Want(t, http.StatusNoContent)
		if after := findPathway(listPathways(t, w.alexC, w.a1.Org), "Total hip pathway"); after == nil || !strings.Contains(string(after.Steps), "Ring the patient") {
			t.Errorf("a rename changed the steps: %+v", after)
		}
	})

	t.Run("a procedure points at a pathway; a retired one isn't offered but stays", func(t *testing.T) {
		hip := w.addProcedure(t, w.alexC, w.a1.Org, map[string]any{"name": "Hip replacement", "code": "", "specialty": "",
			"pathwayId": id.String()})
		p := findProcedure(listProcedures(t, w.cara, proceduresPath(w.a1.Org, "")), "Hip replacement")
		if p.PathwayID == nil || *p.PathwayID != id || p.PathwayName == nil {
			t.Fatalf("procedure %+v", p)
		}
		if names := findPathway(listPathways(t, w.alexC, w.a1.Org), "Total hip pathway").ProcedureNames; len(names) != 1 {
			t.Errorf("procedures using it: %v", names)
		}
		// Retiring it leaves it on the procedure, but another procedure can't be pointed at it.
		rev := findPathway(listPathways(t, w.alexC, w.a1.Org), "Total hip pathway").Revision
		w.alexC.Do("PATCH", path, map[string]any{"retired": true, "revision": rev}).Want(t, http.StatusNoContent)
		r := w.alexC.Do("POST", proceduresPath(w.a1.Org, ""), map[string]any{"name": "Knee replacement", "code": "", "specialty": "",
			"pathwayId": id.String()})
		r.Want(t, http.StatusBadRequest)
		if r.Message() != "Care pathway: choose one of the trust's pathways that isn't retired." {
			t.Errorf("message = %q", r.Message())
		}
		if p := findProcedure(listProcedures(t, w.cara, proceduresPath(w.a1.Org, "")), "Hip replacement"); p.PathwayID == nil {
			t.Errorf("retiring it took it off the procedure: %+v", p)
		}
		// A rename of the procedure still works while its pathway is retired.
		w.alexC.Do("PATCH", proceduresPath(w.a1.Org, "/"+hip.String()), map[string]any{"name": "Total hip replacement"}).Want(t, http.StatusNoContent)
		w.alexC.Do("PATCH", path, map[string]any{"retired": false, "revision": rev + 1}).Want(t, http.StatusNoContent)
	})

	t.Run("a stale save is refused", func(t *testing.T) {
		got := findPathway(listPathways(t, w.alexC, w.a1.Org), "Total hip pathway")
		w.alexC.Do("PATCH", path, map[string]any{"name": "Hips", "revision": got.Revision}).Want(t, http.StatusNoContent)
		r := w.alexC.Do("PATCH", path, map[string]any{"name": "Hips again", "revision": got.Revision})
		r.Want(t, http.StatusConflict)
		if !strings.Contains(r.String(), `"stale"`) {
			t.Errorf("a stale save answered %s, want code \"stale\"", r.String())
		}
		// The words are about the pathway, not about an episode (test report 1, F6).
		if !strings.Contains(r.String(), "care pathway was changed") || strings.Contains(r.String(), "episode") {
			t.Errorf("a stale save said %s", r.String())
		}
		w.alexC.Do("PATCH", path, map[string]any{"name": "Total hip pathway", "revision": got.Revision + 1}).Want(t, http.StatusNoContent)
	})

	t.Run("no sign-in", func(t *testing.T) {
		w.c.Do("GET", pathwaysPath(w.a1.Org, ""), nil).Want(t, http.StatusUnauthorized)
		w.c.Do("POST", pathwaysPath(w.a1.Org, ""), map[string]any{"name": "No"}).Want(t, http.StatusUnauthorized)
		w.c.Do("PATCH", path, map[string]any{"name": "No", "revision": 1}).Want(t, http.StatusUnauthorized)
	})

	t.Run("wrong role: a clinician, and a super clinician of one hospital only, may read but not change", func(t *testing.T) {
		before := findPathway(listPathways(t, w.cara, w.a1.Org), "Total hip pathway")
		for _, c := range []*apitest.Client{w.cara, w.sue, w.trustClin} {
			c.Do("POST", pathwaysPath(w.a1.Org, ""), map[string]any{"name": "Theirs"}).Want(t, http.StatusForbidden)
			c.Do("PATCH", path, map[string]any{"name": "Theirs", "revision": before.Revision}).Want(t, http.StatusForbidden)
		}
		if after := findPathway(listPathways(t, w.alexC, w.a1.Org), "Total hip pathway"); after.Revision != before.Revision {
			t.Errorf("a refused change saved: revision %d", after.Revision)
		}
	})

	t.Run("another trust: Bea sees none of A's, and can't name A's check-in or video", func(t *testing.T) {
		w.beaC.Do("GET", pathwaysPath(w.a1.Org, ""), nil).Want(t, http.StatusNotFound)
		w.beaC.Do("PATCH", path, map[string]any{"name": "Bea's", "revision": 1}).Want(t, http.StatusNotFound)
		if ws := listPathways(t, w.beaC, w.b1.Org); len(ws) != 0 {
			t.Errorf("trust B has %d pathways", len(ws))
		}
		rev := findPathway(listPathways(t, w.alexC, w.a1.Org), "Total hip pathway").Revision
		for steps, want := range map[string]string{
			`[{"kind":"form","anchor":"discharge","days":7,"window":14,"checkIn":"` + otherCheckIn.ID.String() + `"}]`: "Pathway, step 1: choose one of the trust's published check-ins.",
			`[{"kind":"information","anchor":"operation","days":-7,"content":"` + otherVideo.String() + `"}]`:          "Pathway, step 1: choose a video or leaflet from the trust's content library.",
		} {
			r := w.alexC.Do("PATCH", path, map[string]any{"steps": json.RawMessage(steps), "revision": rev})
			r.Want(t, http.StatusBadRequest)
			if r.Message() != want {
				t.Errorf("%s: message = %q, want %q", steps, r.Message(), want)
			}
		}
		// Bea can't point her procedure at A's pathway either.
		r := w.beaC.Do("POST", proceduresPath(w.b1.Org, ""), map[string]any{"name": "Hip", "code": "", "specialty": "",
			"pathwayId": id.String()})
		r.Want(t, http.StatusBadRequest)
	})

	t.Run("invalid input: the message names the step", func(t *testing.T) {
		rev := findPathway(listPathways(t, w.alexC, w.a1.Org), "Total hip pathway").Revision
		for steps, want := range map[string]string{
			`[{"kind":"form","anchor":"baseline","instrument":"eq5d5l"},{"kind":"form","anchor":"baseline","instrument":"eq5d5l"}]`: "Pathway, step 2: the same as step 1.",
			`[{"kind":"form","anchor":"discharge","days":900,"window":28,"instrument":"eq5d5l"}]`:                                   "Pathway, step 1: the days must be from 730 before to 730 after.",
			`[{"kind":"form","anchor":"discharge","days":180,"instrument":"eq5d5l"}]`:                                               "Pathway, step 1: the window must be from 1 to 90 days.",
			`[{"kind":"form","anchor":"baseline","checkIn":"` + checkIn.ID.String() + `"}]`:                                         "Pathway, step 1: a check-in is asked after the operation, not with the HQ.",
			`[{"kind":"form","anchor":"discharge","days":7,"window":14,"checkIn":"` + draftCheckIn.ID.String() + `"}]`:              "Pathway, step 1: choose one of the trust's published check-ins.",
			`[{"kind":"form","anchor":"baseline","instrument":"sf36"}]`:                                                             "Pathway, step 1: choose an instrument or one of the trust's check-ins.",
			`[{"kind":"task","anchor":"discharge","days":2,"team":"nurse","title":"  "}]`:                                           "Pathway, step 1: enter what the task says.",
			`[{"kind":"task","anchor":"baseline","team":"nurse","title":"x"}]`:                                                      "Pathway, step 1: only a questionnaire can be asked with the HQ; choose a date to count from.",
			`{"steps":[]}`: "Pathway: the request could not be read.",
		} {
			r := w.alexC.Do("PATCH", path, map[string]any{"steps": json.RawMessage(steps), "revision": rev})
			r.Want(t, http.StatusBadRequest)
			if r.Message() != want {
				t.Errorf("%s: message = %q, want %q", steps, r.Message(), want)
			}
		}
		w.alexC.Do("PATCH", path, map[string]any{"name": "  ", "revision": rev}).Want(t, http.StatusBadRequest)
		w.alexC.Do("PATCH", path, map[string]any{"name": "No revision"}).Want(t, http.StatusBadRequest)
		w.alexC.Do("POST", pathwaysPath(w.a1.Org, ""), map[string]any{"name": ""}).Want(t, http.StatusBadRequest)
		// A name the trust already has, retired ones included.
		w.alexC.Do("POST", pathwaysPath(w.a1.Org, ""), map[string]any{"name": "Total hip pathway"}).Want(t, http.StatusConflict)
		w.alexC.Do("PATCH", pathwaysPath(w.a1.Org, "/"+uuid.New().String()), map[string]any{"name": "x", "revision": 1}).Want(t, http.StatusNotFound)
	})
}
