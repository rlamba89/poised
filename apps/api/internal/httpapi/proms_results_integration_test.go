//go:build integration

package httpapi_test

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
	"github.com/rlamba89/poised/apps/api/internal/httpapi"
	"github.com/rlamba89/poised/apps/api/internal/proms"
)

// PROMs results, the review task and the report (plan C9, session S59; PRM-05, PRM-06).
//
// A follow-up much worse than the patient's baseline — a fall of the trust's threshold or more —
// adds one task for the hospital's review team, with an automatic General notes line. The change
// itself, and the threshold, are internal/proms's (unit-tested against the browser's own cases);
// these check the writes, the panel and the report.

// oxfordResult is a stored Oxford score, as packages/clinical's promsResult gives it.
func oxfordResult(score int) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(`{"kind":"oxford","score":%d,"max":48}`, score))
}

// incompleteOxford is a completed form whose score can't be worked out (an item missing).
var incompleteOxford = json.RawMessage(`{"kind":"oxford","max":48,"missing":["Question 1"]}`)

// resultsSteps asks both instruments before the operation and again 7 days after discharge, so a
// whole baseline-and-follow-up pair can be run through in one test (the follow-up world's own
// quickSteps has no Oxford baseline).
const resultsSteps = `[{"kind":"form","anchor":"baseline","instrument":"oxfordhip"},
	{"kind":"form","anchor":"baseline","instrument":"eq5d5l"},
	{"kind":"form","anchor":"discharge","instrument":"oxfordhip","days":7,"window":3},
	{"kind":"form","anchor":"discharge","instrument":"eq5d5l","days":7,"window":3}]`

// eq5dResult is a stored EQ-5D-5L result with the index given.
func eq5dResult(index float64) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(`{"kind":"eq5d5l","profile":"11111","index":%v,"vas":50}`, index))
}

// resultsWorld is the follow-up world on resultsSteps, with both hospitals opted in to everything,
// so an episode's baselines and follow-ups can be sent with scores of the test's choosing.
type resultsWorld struct {
	*followupWorld
	procedure uuid.UUID
}

func newResultsWorld(t *testing.T) *resultsWorld {
	t.Helper()
	w := &resultsWorld{followupWorld: newFollowupWorld(t)}
	w.optIn(t, &w.a2, map[string]any{"instrument.oxfordHip": true}) // the follow-up world opts it out
	w.procedure = w.procedureWith(t, resultsSteps)
	return w
}

// baselineFormOf is the episode's baseline form for an instrument.
func (w *resultsWorld) baselineFormOf(t *testing.T, e uuid.UUID, instrument string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := w.db.QueryRow(t.Context(), `SELECT id FROM episode_forms WHERE episode_id = $1 AND kind = 'proms'
		AND proms_at = 'baseline' AND proms = $2`, e, instrument).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// sendForm sends one of the episode's PROMs forms with the score given, on the patient's behalf.
func (w *resultsWorld) sendForm(t *testing.T, h apitest.Hospital, c *apitest.Client, e, form uuid.UUID, result json.RawMessage) {
	t.Helper()
	w.anon.Evaluator.PromsResultFor(form, result)
	c.Do("POST", at(h, fmt.Sprintf("/episodes/%s/patient-form/proms/%s/submit", e, form)), nil).Want(t, http.StatusNoContent)
}

// sendBaseline sends a baseline form at Hospital A1 with the score given.
func (w *resultsWorld) sendBaseline(t *testing.T, e apitest.Episode, instrument string, result json.RawMessage) {
	t.Helper()
	w.sendForm(t, w.a, w.cara, e.ID, w.baselineFormOf(t, e.ID, instrument), result)
}

// sendFollowup sends an opened follow-up with the score given.
func (w *resultsWorld) sendFollowup(t *testing.T, e apitest.Episode, form uuid.UUID, result json.RawMessage, h apitest.Hospital, c *apitest.Client) {
	t.Helper()
	w.sendForm(t, h, c, e.ID, form, result)
}

// followupFormOf is the episode's follow-up form for an instrument.
func (w *resultsWorld) followupFormOf(t *testing.T, e uuid.UUID, instrument string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := w.db.QueryRow(t.Context(), `SELECT id FROM episode_forms WHERE episode_id = $1 AND kind = 'proms'
		AND proms_at = 'discharge' AND proms = $2`, e, instrument).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// reviewTasks are the episode's tasks made from the PROMs results, oldest first.
type reviewTask struct {
	Title, Team string
	FromProms   bool
}

func (w *resultsWorld) tasksOf(t *testing.T, e uuid.UUID) []reviewTask {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT title, team, created_by_proms IS NOT NULL FROM tasks
		WHERE episode_id = $1 ORDER BY created_at, id`, e)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := []reviewTask{}
	for rows.Next() {
		var x reviewTask
		if err := rows.Scan(&x.Title, &x.Team, &x.FromProms); err != nil {
			t.Fatal(err)
		}
		out = append(out, x)
	}
	return out
}

// setThreshold sets the trust's threshold for one instrument, as Ada would.
func (w *resultsWorld) setThreshold(t *testing.T, instrument string, value any) {
	t.Helper()
	w.admin.Do("PATCH", settingsPath(w.a.Org), map[string]any{"hospitalId": nil,
		"values": map[string]any{proms.ThresholdsKey: map[string]any{instrument: value}}}).Want(t, http.StatusOK)
}

// discharged is an episode with its baselines sent at the scores given and its follow-ups opened.
func (w *resultsWorld) discharged(t *testing.T, baselines map[string]json.RawMessage) apitest.Episode {
	t.Helper()
	e := w.admitted(t, w.cara, w.a, w.procedure)
	for instrument, result := range baselines {
		w.sendBaseline(t, e, instrument, result)
	}
	w.discharge(t, w.cara, w.a, e)
	runJobs(t, w.anon, w.at24(7)) // the due day: both follow-ups open
	return e
}

func TestPromsReviewTask(t *testing.T) {
	t.Parallel()
	w := newResultsWorld(t)

	t.Run("a follow-up much worse than baseline adds one task for the review team, with its note", func(t *testing.T) {
		e := w.discharged(t, map[string]json.RawMessage{"oxfordhip": oxfordResult(30)})
		form := w.followupFormOf(t, e.ID, "oxfordhip")
		w.sendFollowup(t, e, form, oxfordResult(18), w.a, w.cara)

		got := w.tasksOf(t, e.ID)
		want := reviewTask{Title: "Review PROMs: Oxford Hip Score fell by 12 since baseline", Team: "nurse", FromProms: true}
		if len(got) != 1 || got[0] != want {
			t.Errorf("tasks = %+v, want one %+v", got, want)
		}
		if n := w.notes(t, e.ID); !hasNote(n, "Task added from the PROMs results for the Nurse team: Oxford Hip Score fell by 12 since baseline.") {
			t.Errorf("notes = %q", n)
		}
		// It's on the open-tasks worklist like any other task.
		if w.worklistCount(t, "open_tasks") == 0 {
			t.Error("the review task isn't on the open tasks worklist")
		}
	})

	t.Run("a fall just inside the threshold asks for nothing", func(t *testing.T) {
		e := w.discharged(t, map[string]json.RawMessage{"oxfordhip": oxfordResult(30)})
		w.sendFollowup(t, e, w.followupFormOf(t, e.ID, "oxfordhip"), oxfordResult(23), w.a, w.cara)
		if got := w.tasksOf(t, e.ID); len(got) != 0 {
			t.Errorf("tasks = %+v, want none (Preopsis's threshold is a fall of 8)", got)
		}
	})

	t.Run("no baseline: the score is kept, nothing is worked out and no task is made (question 3)", func(t *testing.T) {
		e := w.discharged(t, nil) // the baselines are never sent
		w.sendFollowup(t, e, w.followupFormOf(t, e.ID, "oxfordhip"), oxfordResult(2), w.a, w.cara)
		if got := w.tasksOf(t, e.ID); len(got) != 0 {
			t.Errorf("tasks = %+v, want none without a baseline", got)
		}
		if n := count(t, w.db, `SELECT count(*) FROM form_outputs o JOIN episode_forms f ON f.id = o.episode_form_id
			WHERE f.episode_id = $1 AND f.proms_at = 'discharge' AND o.result IS NOT NULL`, e.ID); n == 0 {
			t.Error("the follow-up's own result wasn't stored")
		}
	})

	t.Run("an Incomplete score on either side asks for nothing", func(t *testing.T) {
		e := w.discharged(t, map[string]json.RawMessage{"oxfordhip": oxfordResult(30)})
		w.sendFollowup(t, e, w.followupFormOf(t, e.ID, "oxfordhip"), incompleteOxford, w.a, w.cara)
		if got := w.tasksOf(t, e.ID); len(got) != 0 {
			t.Errorf("tasks = %+v, want none for an Incomplete follow-up", got)
		}
		other := w.discharged(t, map[string]json.RawMessage{"oxfordhip": incompleteOxford})
		w.sendFollowup(t, other, w.followupFormOf(t, other.ID, "oxfordhip"), oxfordResult(2), w.a, w.cara)
		if got := w.tasksOf(t, other.ID); len(got) != 0 {
			t.Errorf("tasks = %+v, want none for an Incomplete baseline", got)
		}
	})

	t.Run("a baseline is never compared with anything, so it never makes a task", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.procedure)
		w.sendBaseline(t, e, "oxfordhip", oxfordResult(2))
		if got := w.tasksOf(t, e.ID); len(got) != 0 {
			t.Errorf("tasks = %+v, want none from a baseline", got)
		}
	})

	t.Run("the evaluate service failing leaves the send alone and makes no task", func(t *testing.T) {
		e := w.discharged(t, map[string]json.RawMessage{"oxfordhip": oxfordResult(30)})
		form := w.followupFormOf(t, e.ID, "oxfordhip")
		w.anon.Evaluator.Fail(fmt.Errorf("evaluate is down"))
		w.cara.Do("POST", at(w.a, fmt.Sprintf("/episodes/%s/patient-form/proms/%s/submit", e.ID, form)), nil).Want(t, http.StatusNoContent)
		w.anon.Evaluator.Fail(nil)
		if got := w.tasksOf(t, e.ID); len(got) != 0 {
			t.Errorf("tasks = %+v, want none when the score couldn't be worked out", got)
		}
		if s := formStatus(t, w, form); s != proms.FormSubmitted {
			t.Errorf("status = %q: the send still goes through", s)
		}
	})
}

func TestPromsReviewTaskUsesTheTrustsThresholdAndTeam(t *testing.T) {
	t.Parallel()
	w := newResultsWorld(t)
	w.setThreshold(t, "oxfordhip", 4)
	w.admin.Do("PATCH", settingsPath(w.a.Org), map[string]any{"hospitalId": w.a.ID,
		"values": map[string]any{proms.ReviewTeamKey: "anaesthetist"}}).Want(t, http.StatusOK)

	e := w.discharged(t, map[string]json.RawMessage{"oxfordhip": oxfordResult(30)})
	w.sendFollowup(t, e, w.followupFormOf(t, e.ID, "oxfordhip"), oxfordResult(26), w.a, w.cara)

	got := w.tasksOf(t, e.ID)
	want := reviewTask{Title: "Review PROMs: Oxford Hip Score fell by 4 since baseline", Team: "anaesthetist", FromProms: true}
	if len(got) != 1 || got[0] != want {
		t.Errorf("tasks = %+v, want one %+v", got, want)
	}
	if n := w.notes(t, e.ID); !hasNote(n, "for the Anaesthetist team:") {
		t.Errorf("notes = %q, want the chosen team", n)
	}
}

// The panel carries the thresholds in force and the review team, so it can mark a follow-up much
// worse than baseline and say who was asked to look (S59).
func TestPromsPanelCarriesTheThresholds(t *testing.T) {
	t.Parallel()
	w := newResultsWorld(t)
	e := w.admitted(t, w.cara, w.a, w.procedure)
	read := func() (map[string]float64, string) {
		r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()+"/proms"), nil)
		r.Want(t, http.StatusOK)
		var got struct {
			Thresholds map[string]float64
			ReviewTeam string
		}
		r.Decode(t, &got)
		return got.Thresholds, got.ReviewTeam
	}
	th, team := read()
	hip, _ := proms.MeasureOf("oxfordhip")
	if th["oxfordhip"] != hip.Default || team != "nurse" {
		t.Errorf("thresholds %v, team %q: want Preopsis's figures and the nurse team", th, team)
	}
	w.setThreshold(t, "oxfordhip", 5)
	th, _ = read()
	knee, _ := proms.MeasureOf("oxfordknee")
	if th["oxfordhip"] != 5 || th["oxfordknee"] != knee.Default {
		t.Errorf("thresholds %v: want the trust's for the hip and Preopsis's for the knee", th)
	}
}

func formStatus(t *testing.T, w *resultsWorld, form uuid.UUID) string {
	t.Helper()
	var s string
	if err := w.db.QueryRow(t.Context(), `SELECT status FROM episode_forms WHERE id = $1`, form).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

// ---------------------------------------------------------------- The report (PRM-06)

type reportRow struct {
	HospitalID                                  uuid.UUID
	Hospital, Instrument, Name                  string
	At                                          string
	Days                                        int
	Suppressed                                  bool
	Patients, Sent, Completed, Missed, OptedOut *int
	NotSent, Scored                             *int
	Rate, AvgBaseline, AvgFollowUp, AvgChange   *float64
}

type reportView struct {
	Procedure, From, To string
	MinGroup            int
	Rows                []reportRow
}

func reportPath(org uuid.UUID, procedure uuid.UUID, from, to string) string {
	return fmt.Sprintf("/api/o/%s/proms/report?procedureId=%s&from=%s&to=%s", org, procedure, from, to)
}

func (w *resultsWorld) report(t *testing.T, c *apitest.Client, procedure uuid.UUID) reportView {
	t.Helper()
	day := func(d int) string { return w.dischargeDay.AddDate(0, 0, d).Format(time.DateOnly) }
	r := c.Do("GET", reportPath(w.a.Org, procedure, day(-30), day(30)), nil)
	r.Want(t, http.StatusOK)
	var got reportView
	r.Decode(t, &got)
	return got
}

func (v reportView) row(t *testing.T, hospital uuid.UUID, instrument string, days int) reportRow {
	t.Helper()
	for _, row := range v.Rows {
		if row.HospitalID == hospital && row.Instrument == instrument && row.Days == days {
			return row
		}
	}
	t.Fatalf("no row for %s %s %d days: %+v", hospital, instrument, days, v.Rows)
	return reportRow{}
}

// episodesFor makes n discharged episodes at h, each with the baseline and follow-up scores given
// (a nil follow-up score means the patient never answers it).
func (w *resultsWorld) episodesFor(t *testing.T, h apitest.Hospital, c *apitest.Client, n int, baseline int, followUp *int) {
	t.Helper()
	for range n {
		e := w.admitted(t, c, h, w.procedure)
		w.sendForm(t, h, c, e.ID, w.baselineFormOf(t, e.ID, "eq5d5l"), eq5dResult(0.5))
		w.sendForm(t, h, c, e.ID, w.baselineFormOf(t, e.ID, "oxfordhip"), oxfordResult(baseline))
		w.dischargeOn(t, c, h, e, w.dischargeDay)
		runJobs(t, w.anon, w.at24(7))
		if followUp != nil {
			w.sendForm(t, h, c, e.ID, w.followupFormOf(t, e.ID, "oxfordhip"), oxfordResult(*followUp))
		}
	}
}

func TestPromsReport(t *testing.T) {
	t.Parallel()
	w := newResultsWorld(t)
	// Five patients at A1: four answer (scores 30 → 38, 34, 42, 30), one never does.
	for _, score := range []int{38, 34, 42, 30} {
		w.episodesFor(t, w.a, w.cara, 1, 30, &score)
	}
	w.episodesFor(t, w.a, w.cara, 1, 30, nil)

	t.Run("happy path: the counts, the rate and the averages per hospital and time point", func(t *testing.T) {
		v := w.report(t, w.admin, w.procedure)
		if v.MinGroup != httpapi.MinReportGroup || v.Procedure == "" {
			t.Errorf("view = %+v", v)
		}
		row := v.row(t, w.a.ID, "oxfordhip", 7)
		if row.Suppressed {
			t.Fatalf("five patients should not be suppressed: %+v", row)
		}
		// 5 patients, all asked; 4 completed; the fifth is still open (not Missed yet).
		want := map[string]int{"patients": 5, "sent": 5, "completed": 4, "missed": 0, "optedOut": 0, "notSent": 0, "scored": 4}
		got := map[string]int{"patients": *row.Patients, "sent": *row.Sent, "completed": *row.Completed,
			"missed": *row.Missed, "optedOut": *row.OptedOut, "notSent": *row.NotSent, "scored": *row.Scored}
		for k, n := range want {
			if got[k] != n {
				t.Errorf("%s = %d, want %d (row %+v)", k, got[k], n, row)
			}
		}
		if row.Rate == nil || *row.Rate != 80 {
			t.Errorf("rate = %v, want 80 (4 of 5)", row.Rate)
		}
		// The averages are over the four with both scores: baseline 30, follow-ups 38+34+42+30 = 144/4 = 36.
		if row.AvgBaseline == nil || *row.AvgBaseline != 30 || *row.AvgFollowUp != 36 || *row.AvgChange != 6 {
			t.Errorf("averages = %v, %v, %v; want 30, 36, +6", row.AvgBaseline, row.AvgFollowUp, row.AvgChange)
		}
		// EQ-5D-5L's own time point is a row of its own, suppressed on its own count.
		eq := v.row(t, w.a.ID, "eq5d5l", 7)
		if !eq.Suppressed && eq.Patients != nil && *eq.Patients != 5 {
			t.Errorf("the EQ-5D-5L row = %+v", eq)
		}
	})

	t.Run("fewer than five patients: the numbers are suppressed in Go, not hidden in the browser", func(t *testing.T) {
		other := w.procedureWith(t, quickSteps)
		small := 20
		w.episodesFor(t, w.a, w.cara, 3, 30, &small)
		v := w.report(t, w.admin, other)
		if len(v.Rows) != 0 {
			t.Errorf("another procedure's report holds %+v", v.Rows)
		}
		v = w.report(t, w.admin, w.procedure)
		// A2 has nothing, so the suppressed group is made at A2 instead.
		three := 20
		w.episodesFor(t, w.a2, w.val, 3, 30, &three)
		v = w.report(t, w.admin, w.procedure)
		row := v.row(t, w.a2.ID, "eq5d5l", 7)
		if !row.Suppressed {
			t.Fatalf("three patients should be suppressed: %+v", row)
		}
		for name, n := range map[string]*int{"patients": row.Patients, "sent": row.Sent, "completed": row.Completed, "scored": row.Scored} {
			if n != nil {
				t.Errorf("a suppressed row still carries %s = %d", name, *n)
			}
		}
		if row.Rate != nil || row.AvgBaseline != nil || row.AvgChange != nil {
			t.Errorf("a suppressed row still carries its averages: %+v", row)
		}
	})

	// S62: S60's pathways ask questionnaires before the operation too, and the report listed them as
	// "-21 days after discharge".
	t.Run("only what is asked after the operation, each named by the date it counts from", func(t *testing.T) {
		at := func(anchor string, days int) {
			t.Helper()
			if _, err := w.db.Exec(t.Context(), `UPDATE episode_forms SET proms_at = $1, proms_days = $2
				WHERE kind = 'proms' AND proms = 'eq5d5l' AND proms_at <> 'baseline'`, anchor, days); err != nil {
				t.Fatal(err)
			}
		}
		defer at("discharge", 7)
		for _, before := range []struct {
			anchor string
			days   int
		}{{"operation", -21}, {"operation", 0}, {"poa", 3}, {"listing", 3}} {
			at(before.anchor, before.days)
			for _, row := range w.report(t, w.admin, w.procedure).Rows {
				if row.Instrument == "eq5d5l" {
					t.Errorf("%s %d is in the report: %+v", before.anchor, before.days, row)
				}
			}
		}
		at("operation", 180)
		if row := w.report(t, w.admin, w.procedure).row(t, w.a.ID, "eq5d5l", 180); row.At != "operation" {
			t.Errorf("at = %q, want operation", row.At)
		}
	})

	t.Run("no sign-in: 401", func(t *testing.T) {
		day := w.dischargeDay.Format(time.DateOnly)
		w.anon.Do("GET", reportPath(w.a.Org, w.procedure, day, day), nil).Want(t, http.StatusUnauthorized)
	})

	t.Run("wrong role: a hospital-scoped clinician can't open it", func(t *testing.T) {
		day := w.dischargeDay.Format(time.DateOnly)
		r := w.cara.Do("GET", reportPath(w.a.Org, w.procedure, day, day), nil)
		r.Want(t, http.StatusForbidden)
		w.val.Do("GET", reportPath(w.a.Org, w.procedure, day, day), nil).Want(t, http.StatusForbidden)
		// A whole-trust clinician is below super clinician, so they're refused too.
		w.trustClin.Do("GET", reportPath(w.a.Org, w.procedure, day, day), nil).Want(t, http.StatusForbidden)
		if strings.Contains(string(r.Body), "Oxford") {
			t.Error("the refusal carries numbers")
		}
	})

	t.Run("another trust's data: its own procedure isn't found, and its report holds nothing of ours", func(t *testing.T) {
		day := w.dischargeDay.Format(time.DateOnly)
		// Trust B's admin asking for trust A's report gets a 404 on the trust itself.
		bea := w.anon.LoginAs(t, w.fx.TrustUser(t, w.fx.Hospital(t).Org, "admin"))
		bea.Do("GET", reportPath(w.a.Org, w.procedure, day, day), nil).Want(t, http.StatusNotFound)
		// Trust A's admin naming a procedure that isn't the trust's: 404, no numbers.
		w.admin.Do("GET", reportPath(w.a.Org, uuid.New(), day, day), nil).Want(t, http.StatusNotFound)
	})

	t.Run("invalid input: a bad procedure, bad dates and a range the wrong way round", func(t *testing.T) {
		day := w.dischargeDay.Format(time.DateOnly)
		for name, path := range map[string]string{
			"no procedure":  fmt.Sprintf("/api/o/%s/proms/report?from=%s&to=%s", w.a.Org, day, day),
			"a bad id":      fmt.Sprintf("/api/o/%s/proms/report?procedureId=nope&from=%s&to=%s", w.a.Org, day, day),
			"no dates":      fmt.Sprintf("/api/o/%s/proms/report?procedureId=%s", w.a.Org, w.quick),
			"a bad date":    reportPath(w.a.Org, w.procedure, "2026-13-45", day),
			"the wrong way": reportPath(w.a.Org, w.procedure, day, w.dischargeDay.AddDate(0, 0, -1).Format(time.DateOnly)),
			"too wide":      reportPath(w.a.Org, w.procedure, "2000-01-01", day),
		} {
			r := w.admin.Do("GET", path, nil)
			r.Want(t, http.StatusBadRequest)
			if r.Message() == "" {
				t.Errorf("%s: no message", name)
			}
		}
	})

	t.Run("a date range with nothing in it is an empty report, not an error", func(t *testing.T) {
		old := w.dischargeDay.AddDate(-3, 0, 0).Format(time.DateOnly)
		r := w.admin.Do("GET", reportPath(w.a.Org, w.procedure, old, old), nil)
		r.Want(t, http.StatusOK)
		var v reportView
		r.Decode(t, &v)
		if len(v.Rows) != 0 {
			t.Errorf("rows = %+v, want none", v.Rows)
		}
	})

	t.Run("reading it is an audit row, and names no patient", func(t *testing.T) {
		if n := count(t, w.db, `SELECT count(*) FROM audit_log WHERE action = 'proms.report' AND org_id = $1`, w.a.Org); n == 0 {
			t.Error("no proms.report audit row")
		}
		if n := count(t, w.db, `SELECT count(*) FROM audit_log WHERE action = 'proms.report' AND patient_ids <> '{}'`); n != 0 {
			t.Error("a proms.report row names a patient")
		}
	})
}

func TestPromsReportCSV(t *testing.T) {
	t.Parallel()
	w := newResultsWorld(t)
	// Baseline 40, follow-ups 38+34+42+30+36 = 180/5 = 36: the average change is -4.0, so the
	// column a reader totals is negative, as a real "worse" row is.
	for _, score := range []int{38, 34, 42, 30, 36} {
		w.episodesFor(t, w.a, w.cara, 1, 40, &score)
	}
	three := 20
	w.episodesFor(t, w.a2, w.val, 3, 30, &three)

	day := func(d int) string { return w.dischargeDay.AddDate(0, 0, d).Format(time.DateOnly) }
	r := w.admin.Do("GET", fmt.Sprintf("/api/o/%s/proms/report.csv?procedureId=%s&from=%s&to=%s", w.a.Org, w.procedure, day(-30), day(30)), nil)
	r.Want(t, http.StatusOK)
	if ct := r.Header("Content-Type"); !strings.HasPrefix(ct, "text/csv") {
		t.Errorf("content type %q", ct)
	}
	if cd := r.Header("Content-Disposition"); !strings.Contains(cd, "attachment") || !strings.Contains(cd, "proms-report-") {
		t.Errorf("content disposition %q", cd)
	}
	rows, err := csv.NewReader(strings.NewReader(string(r.Body))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 3 {
		t.Fatalf("%d rows: %+v", len(rows), rows)
	}
	if rows[0][0] != "Procedure" || rows[0][3] != "Hospital" || rows[0][len(rows[0])-1] != "Average change" {
		t.Errorf("header = %+v", rows[0])
	}
	if rows[0][5] != "Time point" || rows[1][5] != "7 days after discharge" {
		t.Errorf("time point = %q: %q", rows[0][5], rows[1][5])
	}
	small := fmt.Sprintf("fewer than %d", httpapi.MinReportGroup)
	var found, suppressed bool
	for _, row := range rows[1:] {
		switch {
		case row[3] == "Hospital A1" || strings.Contains(row[4], "Oxford"):
			found = true
		}
		if strings.Contains(strings.Join(row, "|"), small) {
			suppressed = true
			// Every number of a suppressed row says "fewer than 5": nothing leaks through the CSV.
			for i := 6; i < len(row); i++ {
				if row[i] != small {
					t.Errorf("a suppressed row's column %d = %q, want %q", i, row[i], small)
				}
			}
		}
	}
	if !found || !suppressed {
		t.Errorf("rows = %+v (found %v, suppressed %v)", rows, found, suppressed)
	}
	// Every number is a number, minus sign and all: no apostrophe from the formula guard, or a
	// spreadsheet holds the column as text and it can't be totalled or charted (S59 report 1, F-2).
	var worse bool
	for _, row := range rows[1:] {
		if strings.Contains(strings.Join(row, "|"), small) {
			continue
		}
		for i := 6; i < len(row); i++ {
			if row[i] == "" {
				continue
			}
			if _, err := strconv.ParseFloat(row[i], 64); err != nil {
				t.Errorf("%s %s column %d = %q, which isn't a number", row[3], row[4], i, row[i])
			}
		}
		if strings.Contains(row[4], "Oxford") && row[len(row)-1] == "-4.0" {
			worse = true
		}
	}
	if !worse {
		t.Errorf("no row with the average change -4.0: %+v", rows)
	}
	// Never a patient: no name, no identifier, no episode id.
	if strings.Contains(string(r.Body), "Followup") {
		t.Error("the CSV names the patient")
	}
}
