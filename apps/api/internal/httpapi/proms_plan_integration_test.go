//go:build integration

package httpapi_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// A procedure's PROMs plan (plan C9, session S57; PRM-01): set by whoever manages procedures
// (S57 answers 1) on the procedures POST and PATCH, with how the baseline is asked (answers 4).

const hipPlan = `[{"instrument":"eq5d5l","at":"baseline"},{"instrument":"oxfordhip","at":"baseline"},
	{"instrument":"eq5d5l","at":"after_discharge","days":180,"window":28},{"instrument":"oxfordhip","at":"after_discharge","days":180,"window":28}]`

func TestProcedurePromsPlan(t *testing.T) {
	t.Parallel()
	w := newProcedureWorld(t)
	path := proceduresPath(w.a1.Org, "")
	hip := w.addProcedure(t, w.alexC, w.a1.Org, map[string]any{"name": "Hip replacement", "code": "", "specialty": ""})
	hipPath := proceduresPath(w.a1.Org, "/"+hip.String())
	checkIn := w.fx.CheckIn(t, w.a1, w.alex, "published", "basic.json")
	draftCheckIn := w.fx.CheckIn(t, w.a1, w.alex, "draft", "basic.json")
	otherCheckIn := w.fx.CheckIn(t, w.b1, w.bea, "published", "basic.json")
	plan := func(lines string) map[string]any { return map[string]any{"promsPlan": json.RawMessage(lines)} }
	stored := func(t *testing.T) (string, bool) {
		t.Helper()
		var lines string
		var withHQ bool
		w.c.DB.QueryRow(t.Context(), `SELECT proms_plan::text, proms_with_hq FROM procedures WHERE id = $1`, hip).Scan(&lines, &withHQ)
		return lines, withHQ
	}

	t.Run("happy path: Alex sets the plan and asks separately; the list shows it", func(t *testing.T) {
		if _, withHQ := stored(t); !withHQ {
			t.Fatal("a new procedure asks the baseline with the HQ by default")
		}
		body := plan(hipPlan)
		body["promsWithHq"] = false
		w.alexC.Do("PATCH", hipPath, body).Want(t, http.StatusNoContent)
		lines, withHQ := stored(t)
		var got []map[string]any
		json.Unmarshal([]byte(lines), &got)
		if len(got) != 4 || got[2]["days"] != float64(180) || got[0]["days"] != nil || withHQ {
			t.Fatalf("stored %s, with the HQ %v", lines, withHQ)
		}
		p := findProcedure(listProcedures(t, w.cara, path), "Hip replacement")
		var listed []map[string]any
		json.Unmarshal(p.PromsPlan, &listed)
		if len(listed) != 4 || p.PromsWithHq {
			t.Errorf("listed %s, with the HQ %v", p.PromsPlan, p.PromsWithHq)
		}
		// A rename leaves the plan as it is; a check-in line after discharge is taken.
		w.adaC.Do("PATCH", hipPath, map[string]any{"name": "Total hip replacement"}).Want(t, http.StatusNoContent)
		if lines, _ := stored(t); !strings.Contains(lines, "oxfordhip") {
			t.Errorf("a rename changed the plan: %s", lines)
		}
		w.adaC.Do("PATCH", hipPath, plan(`[{"checkIn":"`+checkIn.ID.String()+`","at":"after_discharge","days":7,"window":14}]`)).Want(t, http.StatusNoContent)
		// The POST takes a plan too.
		knee := w.addProcedure(t, w.alexC, w.a1.Org, map[string]any{"name": "Knee replacement", "code": "", "specialty": "",
			"promsPlan": json.RawMessage(`[{"instrument":"oxfordknee","at":"baseline"}]`), "promsWithHq": true})
		var kneePlan string
		w.c.DB.QueryRow(t.Context(), `SELECT proms_plan::text FROM procedures WHERE id = $1`, knee).Scan(&kneePlan)
		if !strings.Contains(kneePlan, "oxfordknee") {
			t.Errorf("POST stored %s", kneePlan)
		}
	})

	t.Run("no sign-in", func(t *testing.T) {
		w.c.Do("PATCH", hipPath, plan(hipPlan)).Want(t, http.StatusUnauthorized)
	})

	t.Run("wrong role: a clinician, and a super clinician of one hospital only", func(t *testing.T) {
		before, _ := stored(t)
		for _, c := range []*apitest.Client{w.cara, w.sue, w.trustClin} {
			c.Do("PATCH", hipPath, plan(`[]`)).Want(t, http.StatusForbidden)
		}
		if after, _ := stored(t); after != before {
			t.Errorf("a refused PATCH changed the plan: %s", after)
		}
	})

	t.Run("another trust: Bea can't change it, or name her trust's check-in", func(t *testing.T) {
		w.beaC.Do("PATCH", hipPath, plan(`[]`)).Want(t, http.StatusNotFound)
		r := w.alexC.Do("PATCH", hipPath, plan(`[{"checkIn":"`+otherCheckIn.ID.String()+`","at":"after_discharge","days":7,"window":14}]`))
		r.Want(t, http.StatusBadRequest)
		if r.Message() != "PROMs plan, line 1: choose one of the trust's published check-ins." {
			t.Errorf("message = %q", r.Message())
		}
	})

	t.Run("invalid input: the message names the line", func(t *testing.T) {
		for body, want := range map[string]string{
			`[{"instrument":"eq5d5l","at":"baseline"},{"instrument":"eq5d5l","at":"baseline"}]`:            "PROMs plan, line 2: the same as line 1.",
			`[{"instrument":"eq5d5l","at":"after_discharge","days":0,"window":28}]`:                        "PROMs plan, line 1: the days after discharge must be from 1 to 730.",
			`[{"checkIn":"` + draftCheckIn.ID.String() + `","at":"after_discharge","days":7,"window":14}]`: "PROMs plan, line 1: choose one of the trust's published check-ins.",
			`[{"checkIn":"` + checkIn.ID.String() + `","at":"baseline"}]`:                                  "PROMs plan, line 1: a check-in is asked after discharge, not before the operation.",
			`{"lines":[]}`: "PROMs plan: the request could not be read.",
		} {
			r := w.alexC.Do("PATCH", hipPath, plan(body))
			r.Want(t, http.StatusBadRequest)
			if r.Message() != want {
				t.Errorf("%s: message = %q, want %q", body, r.Message(), want)
			}
		}
		w.alexC.Do("PATCH", hipPath, map[string]any{"promsWithHq": nil}).Want(t, http.StatusBadRequest)
		r := w.alexC.Do("POST", path, map[string]any{"name": "Odd", "code": "", "specialty": "", "promsPlan": json.RawMessage(`[{"instrument":"sf36","at":"baseline"}]`)})
		r.Want(t, http.StatusBadRequest)
	})
}
