//go:build integration

package httpapi_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
	"github.com/rlamba89/poised/apps/api/internal/episode"
	"github.com/rlamba89/poised/apps/api/internal/proms"
)

// PROMs follow-ups after discharge (plan C9, session S58; PRM-03, PRM-04): discharging an episode
// schedules one form per follow-up line its hospital may use that day, the job opens each one on
// its due day with a text and an email, reminds once after 7 days, and marks the window's end
// Missed. Undoing the discharge removes the ones nobody started; the patient or staff can stop
// them; cancelling or archiving the episode ends them; and auto-archive waits for the last one.
//
// The schedule itself is internal/proms.Dates and Decide, unit-tested; these check the writes.

// quickPlan has one follow-up 7 days after discharge, open for 3 days, beside a baseline, so a
// whole follow-up can be run through in one test without months of clock.
const quickPlan = `[{"instrument":"eq5d5l","at":"baseline"},
	{"instrument":"eq5d5l","at":"after_discharge","days":7,"window":3},
	{"instrument":"oxfordhip","at":"after_discharge","days":7,"window":3}]`

// followupWorld is trust A with PROMs and all three instruments on, Hospital A2 opted out of the
// Oxford Hip Score, a procedure with the quick plan, and a patient who can be texted and emailed.
type followupWorld struct {
	*promsWorld
	hq           apitest.HQ
	cara, val    *apitest.Client // clinicians at A1 and at A2
	quick        uuid.UUID       // the procedure with quickPlan
	patient      uuid.UUID
	mobile       string
	email        string
	dateOfBirth  string
	dischargeDay time.Time // the discharge date, as a date: two days ago, so the windows are still open
	oldDay       time.Time // a discharge long enough ago that its windows have closed
}

func newFollowupWorld(t *testing.T) *followupWorld {
	t.Helper()
	// A discharge date can't be in the future, and the windows are measured against the real clock
	// when the forms are reopened, so the dates are counted back from today.
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	w := &followupWorld{promsWorld: newPromsWorld(t), mobile: "+447700900555", email: "pat.followup@example.test",
		dateOfBirth: "1958-07-19", dischargeDay: today.AddDate(0, 0, -2), oldDay: today.AddDate(0, 0, -60)}
	w.optIn(t, nil, map[string]any{"feature.proms": true, "instrument.eq5d5l": true, "instrument.oxfordHip": true, "instrument.oxfordKnee": true})
	w.optIn(t, &w.a2, map[string]any{"instrument.oxfordHip": false})
	w.hq = w.fx.PublishedHQ(t, w.a, w.alex, "workflow.json")
	w.cara = w.anon.LoginAs(t, w.fx.User(t, w.a, "clinician"))
	w.val = w.anon.LoginAs(t, w.fx.User(t, w.a2, "clinician"))
	w.fx.Member(t, w.alex, w.a2, "super_clinician")
	w.patient = w.fx.Patient(t, w.a.Org, apitest.PatientRecord{FirstName: "Pat", LastName: "Followup",
		DateOfBirth: w.dateOfBirth, Mobile: w.mobile, Email: w.email})
	// An episode each at A1 and A2 makes them one of both hospitals' patients, so a new episode can
	// name the record rather than typing the details again.
	w.fx.EpisodeOf(t, w.hq, w.a, w.patient, w.alex, "")
	w.fx.EpisodeOf(t, w.hq, w.a2, w.patient, w.alex, "")
	r := w.author.Do("POST", proceduresPath(w.a.Org, ""), map[string]any{"name": "Quick hip " + uuid.NewString()[:6],
		"code": "", "specialty": "", "promsPlan": json.RawMessage(quickPlan)})
	r.Want(t, http.StatusCreated)
	var got struct{ ID uuid.UUID }
	r.Decode(t, &got)
	w.quick = got.ID
	return w
}

// admitted makes an episode at h on the quick procedure, Admitted, ready to be discharged through
// the real route. Every episode is of the same patient record, so each has the same contacts.
func (w *followupWorld) admitted(t *testing.T, c *apitest.Client, h apitest.Hospital, procedure uuid.UUID) apitest.Episode {
	return w.admittedOn(t, c, h, procedure, w.dischargeDay)
}

// admittedOn is admitted with the admission two days before day.
func (w *followupWorld) admittedOn(t *testing.T, c *apitest.Client, h apitest.Hospital, procedure uuid.UUID, day time.Time) apitest.Episode {
	return w.admittedWith(t, c, h, w.hq, procedure, day)
}

// admittedWith is admittedOn on another published HQ, for a follow-up that asks the HQ's own
// questions again (verification 1, finding 1).
func (w *followupWorld) admittedWith(t *testing.T, c *apitest.Client, h apitest.Hospital, hq apitest.HQ, procedure uuid.UUID, day time.Time) apitest.Episode {
	t.Helper()
	body := map[string]any{"patientId": w.patient, "versionId": hq.VersionID}
	if procedure != uuid.Nil {
		body["procedureId"] = procedure
	}
	r := c.Do("POST", at(h, "/episodes"), body)
	r.Want(t, http.StatusCreated)
	var made struct{ ID uuid.UUID }
	r.Decode(t, &made)
	e := apitest.Episode{ID: made.ID, PatientID: w.patient, DateOfBirth: w.dateOfBirth}
	if err := w.db.QueryRow(t.Context(), `SELECT id FROM episode_forms WHERE episode_id = $1 AND kind = 'hq'`, e.ID).Scan(&e.FormID); err != nil {
		t.Fatal(err)
	}
	if _, err := w.db.Exec(t.Context(), `UPDATE episodes SET status = 'admitted', admitted_at = $2::date - 2 WHERE id = $1`,
		e.ID, day.Format(time.DateOnly)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.db.Exec(t.Context(), `UPDATE episode_forms SET status = 'submitted', submitted_at = now() WHERE id = $1`, e.FormID); err != nil {
		t.Fatal(err)
	}
	return e
}

// revisionOf is the episode's revision, which every status route needs.
func (w *followupWorld) revisionOf(t *testing.T, id uuid.UUID) int32 {
	t.Helper()
	var n int32
	if err := w.db.QueryRow(t.Context(), `SELECT revision FROM episodes WHERE id = $1`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// statusOf is the episode's status, for a check that a move really happened.
func (w *followupWorld) statusOf(t *testing.T, id uuid.UUID) string {
	t.Helper()
	var s string
	if err := w.db.QueryRow(t.Context(), `SELECT status FROM episodes WHERE id = $1`, id).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

// discharge discharges the episode through PATCH …/status, on the world's discharge date.
func (w *followupWorld) discharge(t *testing.T, c *apitest.Client, h apitest.Hospital, e apitest.Episode) {
	t.Helper()
	w.dischargeOn(t, c, h, e, w.dischargeDay)
}

// dischargeOn discharges the episode on day.
func (w *followupWorld) dischargeOn(t *testing.T, c *apitest.Client, h apitest.Hospital, e apitest.Episode, day time.Time) {
	t.Helper()
	c.Do("PATCH", at(h, "/episodes/"+e.ID.String()+"/status"), map[string]any{"to": episode.Discharged,
		"date": day.Format(time.DateOnly), "revision": w.revisionOf(t, e.ID)}).Want(t, http.StatusNoContent)
}

// followupRow is one scheduled follow-up as the database holds it.
type followupRow struct {
	ID                           uuid.UUID
	Proms                        string
	Days                         int32
	Status                       string
	ClosedReason                 *string
	DueAt, ClosesAt              time.Time
	OpenedAt, RemindedAt, ToldAt *time.Time
}

func (w *followupWorld) followups(t *testing.T, e uuid.UUID) []followupRow {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT id, proms, proms_days, status, closed_reason, due_at, closes_at, opened_at, reminded_at, told_at
		FROM episode_forms WHERE episode_id = $1 AND kind = 'proms' AND proms_at = 'after_discharge' ORDER BY due_at, proms`, e)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []followupRow
	for rows.Next() {
		var f followupRow
		if err := rows.Scan(&f.ID, &f.Proms, &f.Days, &f.Status, &f.ClosedReason, &f.DueAt, &f.ClosesAt, &f.OpenedAt, &f.RemindedAt, &f.ToldAt); err != nil {
			t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}

func followupKeys(fs []followupRow) []string {
	out := []string{}
	for _, f := range fs {
		out = append(out, f.Proms)
	}
	slices.Sort(out)
	return out
}

// openJobs is how many follow-up jobs the episode has waiting.
func (w *followupWorld) openJobs(t *testing.T, e uuid.UUID) int {
	t.Helper()
	var n int
	if err := w.db.QueryRow(t.Context(), `SELECT count(*) FROM jobs WHERE episode_id = $1 AND kind = 'proms_followup' AND done_at IS NULL`, e).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// notes are the episode's General notes lines, oldest first.
func (w *followupWorld) notes(t *testing.T, e uuid.UUID) []string {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT text FROM episode_events WHERE episode_id = $1 ORDER BY created_at, seq`, e)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

func hasNote(notes []string, want string) bool {
	return slices.ContainsFunc(notes, func(s string) bool { return strings.Contains(s, want) })
}

// at24 is noon UTC on the discharge date plus days: the same local date at a UK hospital, and
// past proms.SendHour there, so a run then is a run on that day with everything due.
func (w *followupWorld) at24(days int) time.Time {
	return w.dischargeDay.AddDate(0, 0, days).Add(12 * time.Hour)
}

// procedureWith is another of the trust's procedures, with its own PROMs plan.
func (w *followupWorld) procedureWith(t *testing.T, plan string) uuid.UUID {
	t.Helper()
	r := w.author.Do("POST", proceduresPath(w.a.Org, ""), map[string]any{"name": "Quick other " + uuid.NewString()[:6],
		"code": "", "specialty": "", "promsPlan": json.RawMessage(plan)})
	r.Want(t, http.StatusCreated)
	var got struct{ ID uuid.UUID }
	r.Decode(t, &got)
	return got.ID
}

// changeProcedure moves the episode to another procedure (uuid.Nil: none) through the episode PATCH.
func (w *followupWorld) changeProcedure(t *testing.T, c *apitest.Client, h apitest.Hospital, e, procedure uuid.UUID) {
	t.Helper()
	id := any("")
	if procedure != uuid.Nil {
		id = procedure
	}
	c.Do("PATCH", at(h, "/episodes/"+e.String()), map[string]any{"procedureId": id,
		"revision": w.revisionOf(t, e), "anaesthetic": "", "consultant": ""}).Want(t, http.StatusNoContent)
}

// startAnswering is the patient saving an answer in a follow-up's first Question Set, so the form
// counts as started and no longer goes with a change of discharge date or procedure.
func (w *followupWorld) startAnswering(t *testing.T, form uuid.UUID) {
	t.Helper()
	var chapter uuid.UUID
	if err := w.db.QueryRow(t.Context(), `SELECT c.id FROM chapters c JOIN episode_forms f ON f.version_id = c.version_id
		WHERE f.id = $1 ORDER BY c.position LIMIT 1`, form).Scan(&chapter); err != nil {
		t.Fatal(err)
	}
	if _, err := w.db.Exec(t.Context(), `INSERT INTO episode_answers (episode_form_id, chapter_id, actor, data, revision)
		VALUES ($1, $2, 'patient', '{"started":"yes"}', 1)`, form, chapter); err != nil {
		t.Fatal(err)
	}
}

// dueMoment is when a follow-up days after day opens: proms.SendHour at the hospital (answer 10,
// verification 3 finding 2). These hospitals have no zone of their own, so it's the deployment's.
func dueMoment(t *testing.T, day time.Time, days int) time.Time {
	t.Helper()
	d := day.AddDate(0, 0, days)
	return time.Date(d.Year(), d.Month(), d.Day(), proms.SendHour, 0, 0, 0, mustZone(t, "Europe/London"))
}

// closesMoment is the local start of the day a window closes, days after day.
func closesMoment(t *testing.T, day time.Time, days int) time.Time {
	t.Helper()
	d := day.AddDate(0, 0, days)
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, mustZone(t, "Europe/London"))
}

func TestDischargeSchedulesFollowups(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)

	t.Run("discharge makes one form per follow-up line, with its due and closing dates and a note", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		if fs := w.followups(t, e.ID); len(fs) != 0 {
			t.Fatalf("before discharge: %+v", fs)
		}
		w.discharge(t, w.cara, w.a, e)
		fs := w.followups(t, e.ID)
		if !slices.Equal(followupKeys(fs), []string{"eq5d5l", "oxfordhip"}) {
			t.Fatalf("follow-ups = %+v", fs)
		}
		for _, f := range fs {
			if f.Status != proms.FormOpen || f.Days != 7 || f.OpenedAt != nil || f.ClosedReason != nil {
				t.Errorf("%+v: want an open follow-up nobody has been asked for yet", f)
			}
			if want := dueMoment(t, w.dischargeDay, 7); !f.DueAt.Equal(want) {
				t.Errorf("due at %s, want %s (discharge + 7 days, at 09:00 at the hospital)", f.DueAt, want)
			}
			if want := closesMoment(t, w.dischargeDay, 10); !f.ClosesAt.Equal(want) {
				t.Errorf("closes at %s, want %s (the 3-day window)", f.ClosesAt, want)
			}
		}
		if w.openJobs(t, e.ID) != 1 {
			t.Error("want one PROMs follow-up job")
		}
		// Two instruments at the same time point are one time point, said once, with how many
		// forms were scheduled (verification 6, finding 2).
		if !hasNote(w.notes(t, e.ID), "2 PROMs follow-ups scheduled: 7 days after discharge") {
			t.Errorf("notes = %q", w.notes(t, e.ID))
		}
	})

	t.Run("undoing the discharge removes them, and the job", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/undo"), map[string]any{"reason": "wrong patient",
			"revision": w.revisionOf(t, e.ID)}).Want(t, http.StatusNoContent)
		if fs := w.followups(t, e.ID); len(fs) != 0 {
			t.Errorf("after the undo: %+v", fs)
		}
		if w.openJobs(t, e.ID) != 0 {
			t.Error("want no follow-up job left")
		}
		if !hasNote(w.notes(t, e.ID), "removed with the discharge") {
			t.Errorf("notes = %q", w.notes(t, e.ID))
		}
	})

	t.Run("discharging again on a later date moves them", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/undo"), map[string]any{"reason": "the date was wrong",
			"revision": w.revisionOf(t, e.ID)}).Want(t, http.StatusNoContent)
		later := w.dischargeDay.AddDate(0, 0, 1)
		w.cara.Do("PATCH", at(w.a, "/episodes/"+e.ID.String()+"/status"), map[string]any{"to": episode.Discharged,
			"date": later.Format(time.DateOnly), "revision": w.revisionOf(t, e.ID)}).Want(t, http.StatusNoContent)
		for _, f := range w.followups(t, e.ID) {
			if want := dueMoment(t, later, 7); !f.DueAt.Equal(want) {
				t.Errorf("due at %s, want %s", f.DueAt, want)
			}
		}
	})

	t.Run("only the lines the hospital may use on the day of discharge", func(t *testing.T) {
		e := w.admitted(t, w.val, w.a2, w.quick) // A2 is opted out of the Oxford Hip Score
		w.discharge(t, w.val, w.a2, e)
		if got := followupKeys(w.followups(t, e.ID)); !slices.Equal(got, []string{"eq5d5l"}) {
			t.Errorf("at A2 = %v, want only EQ-5D-5L", got)
		}
	})

	t.Run("no plan lines after discharge: no forms and no job", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, uuid.Nil) // no procedure, so no plan
		w.discharge(t, w.cara, w.a, e)
		if fs := w.followups(t, e.ID); len(fs) != 0 || w.openJobs(t, e.ID) != 0 {
			t.Errorf("follow-ups %+v, jobs %d", fs, w.openJobs(t, e.ID))
		}
	})

	t.Run("cancelling ends the open follow-ups; un-archiving doesn't bring them back", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		// A discharged episode can't be cancelled (S20), so this one is archived and un-archived.
		w.author.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/archive"), map[string]any{"reason": "a duplicate",
			"revision": w.revisionOf(t, e.ID)}).Want(t, http.StatusNoContent)
		for _, f := range w.followups(t, e.ID) {
			if f.Status != proms.FormClosed || f.ClosedReason == nil || *f.ClosedReason != proms.ReasonArchived {
				t.Errorf("%+v: want closed because the episode was archived", f)
			}
		}
		if w.openJobs(t, e.ID) != 0 {
			t.Error("want the follow-up job stopped")
		}
		w.author.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/unarchive"), map[string]any{"reason": "back again",
			"revision": w.revisionOf(t, e.ID)}).Want(t, http.StatusNoContent)
		for _, f := range w.followups(t, e.ID) {
			if f.Status != proms.FormClosed {
				t.Errorf("%+v: un-archiving doesn't reopen a closed follow-up (S58 question 6)", f)
			}
		}
		if w.openJobs(t, e.ID) != 0 {
			t.Error("want no follow-up job after un-archiving")
		}
	})
}

func TestFollowupJob(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	e := w.admitted(t, w.cara, w.a, w.quick)
	w.discharge(t, w.cara, w.a, e)
	sent := func() int { return len(w.anon.Messages.To(w.mobile)) + len(w.anon.Messages.To(w.email)) }
	before := sent()

	t.Run("before the due day nothing is sent, and the forms stay shut", func(t *testing.T) {
		runJobs(t, w.anon, w.at24(6))
		for _, f := range w.followups(t, e.ID) {
			if f.OpenedAt != nil {
				t.Errorf("%+v: opened before its due day", f)
			}
		}
		if sent() != before {
			t.Errorf("messages %+v", w.anon.Messages.Sent())
		}
	})

	t.Run("on the due day both open, with one text and one email between them, and General notes lines", func(t *testing.T) {
		s := runJobs(t, w.anon, w.at24(7))
		if s.PromsDue != 2 || s.Failed != 0 {
			t.Errorf("summary %+v", s)
		}
		for _, f := range w.followups(t, e.ID) {
			if f.OpenedAt == nil || f.ToldAt == nil || f.RemindedAt != nil || f.Status != proms.FormOpen {
				t.Errorf("%+v: want opened and told, with no reminder yet", f)
			}
		}
		// One message a run, however many follow-ups are due (verification 2, finding 1): the
		// message can't name the instrument, so one per form would be the same message twice.
		if got := sent() - before; got != 2 {
			t.Errorf("%d messages, want 2 (one text and one email): %+v", got, w.anon.Messages.Sent())
		}
		body := w.anon.Messages.To(w.mobile)[len(w.anon.Messages.To(w.mobile))-1].Body
		if !strings.Contains(body, "/signin") {
			t.Errorf("text %q: want the sign-in link", body)
		}
		for _, no := range []string{"Quick hip", "EQ-5D-5L", "Oxford"} {
			if strings.Contains(body, no) {
				t.Errorf("text %q names %q: a follow-up message never names the procedure or the instrument", body, no)
			}
		}
		n := w.notes(t, e.ID)
		for _, want := range []string{"EQ-5D-5L (7 days after discharge) opened.", "Oxford Hip Score (7 days after discharge) opened."} {
			if !hasNote(n, want) {
				t.Errorf("notes = %q, want %q", n, want)
			}
		}
		if !hasNote(n, "The follow-up message for EQ-5D-5L (7 days after discharge) and Oxford Hip Score (7 days after discharge) was sent by text message and email.") {
			t.Errorf("notes = %q: want one send line naming both follow-ups", n)
		}
	})

	t.Run("a second run on the same day sends nothing again", func(t *testing.T) {
		at := sent()
		runJobs(t, w.anon, w.at24(7).Add(time.Hour))
		if sent() != at {
			t.Errorf("messages %+v", w.anon.Messages.Sent())
		}
	})

	t.Run("the window closes with no answer: Missed, and nothing more is sent", func(t *testing.T) {
		at := sent()
		s := runJobs(t, w.anon, w.at24(10))
		if s.PromsMissed != 2 {
			t.Errorf("summary %+v", s)
		}
		for _, f := range w.followups(t, e.ID) {
			if f.Status != proms.FormMissed || f.ClosedReason == nil || *f.ClosedReason != proms.ReasonMissed {
				t.Errorf("%+v: want Missed", f)
			}
		}
		if sent() != at {
			t.Errorf("messages %+v", w.anon.Messages.Sent())
		}
		if w.openJobs(t, e.ID) != 0 {
			t.Error("nothing left to follow up: want the job finished")
		}
		if n := w.notes(t, e.ID); !hasNote(n, "missed: "+proms.ReasonMissed) {
			t.Errorf("notes = %q", n)
		}
	})
}

// Verification 2, finding 1: two follow-ups at the same time point are one text and one email,
// on the due day and again on the reminder day. The templates may not name the procedure or the
// instrument (answers 3), so a message per form would be the same message twice — and the seed's
// own hip and knee plan asks two at every time point, so it is the default, not an edge case.
func TestFollowupMessagesAreOncePerRun(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	r := w.author.Do("POST", proceduresPath(w.a.Org, ""), map[string]any{"name": "Two hip " + uuid.NewString()[:6],
		"code": "", "specialty": "", "promsPlan": json.RawMessage(`[{"instrument":"eq5d5l","at":"after_discharge","days":30,"window":28},
			{"instrument":"oxfordhip","at":"after_discharge","days":30,"window":28}]`)})
	r.Want(t, http.StatusCreated)
	var proc struct{ ID uuid.UUID }
	r.Decode(t, &proc)
	e := w.admitted(t, w.cara, w.a, proc.ID)
	w.discharge(t, w.cara, w.a, e)
	texts := func() int { return len(w.anon.Messages.To(w.mobile)) }
	emails := func() int { return len(w.anon.Messages.To(w.email)) }
	const both = "EQ-5D-5L (30 days after discharge) and Oxford Hip Score (30 days after discharge)"

	t.Run("the due day: one text and one email for both", func(t *testing.T) {
		wasT, wasE := texts(), emails()
		s := runJobs(t, w.anon, w.at24(30))
		if s.PromsDue != 2 {
			t.Errorf("summary %+v, want both opened", s)
		}
		if texts() != wasT+1 || emails() != wasE+1 {
			t.Errorf("%d texts and %d emails, want one each: %+v", texts()-wasT, emails()-wasE, w.anon.Messages.Sent())
		}
		for _, f := range w.followups(t, e.ID) {
			if f.ToldAt == nil {
				t.Errorf("%+v: every follow-up the one message covered is told", f)
			}
		}
		if n := w.notes(t, e.ID); !hasNote(n, "The follow-up message for "+both+" was sent by text message and email.") {
			t.Errorf("notes = %q: want one send line naming both", n)
		}
	})

	t.Run("the reminder day: one text and one email for both", func(t *testing.T) {
		wasT, wasE := texts(), emails()
		s := runJobs(t, w.anon, w.at24(37))
		if s.PromsReminders != 2 {
			t.Errorf("summary %+v, want both reminded", s)
		}
		if texts() != wasT+1 || emails() != wasE+1 {
			t.Errorf("%d texts and %d emails, want one each: %+v", texts()-wasT, emails()-wasE, w.anon.Messages.Sent())
		}
		if n := w.notes(t, e.ID); !hasNote(n, "The follow-up reminder for "+both+" was sent by text message and email.") {
			t.Errorf("notes = %q: want one reminder line naming both", n)
		}
	})
}

// Test report 1, F-1: the job's first look at a follow-up can come long after its due day (a
// stopped runner, a long outage, a QA clock jumped forward). With less than a day of its window
// left the patient isn't asked at all — they would be sent to a questionnaire that shuts before
// they could answer it — so it's Missed, with no message.
func TestFollowupNotAskedWhenTheWindowIsAlmostOver(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	e := w.admitted(t, w.cara, w.a, w.quick)
	w.discharge(t, w.cara, w.a, e)
	sent := func() int { return len(w.anon.Messages.To(w.mobile)) + len(w.anon.Messages.To(w.email)) }
	before := sent()
	// Due on day 7, open for three days: the first run is on day 9, hours before it closes.
	s := runJobs(t, w.anon, w.at24(9))
	if s.PromsMissed != 2 || s.PromsDue != 0 || s.PromsReminders != 0 {
		t.Errorf("summary %+v, want both Missed and nothing asked for", s)
	}
	for _, f := range w.followups(t, e.ID) {
		if f.Status != proms.FormMissed || f.OpenedAt != nil || f.ToldAt != nil ||
			f.ClosedReason == nil || *f.ClosedReason != proms.ReasonNotAsked {
			t.Errorf("%+v: want Missed, never opened, with the reason it was never asked for", f)
		}
	}
	if sent() != before {
		t.Errorf("messages %+v: want none", w.anon.Messages.Sent())
	}
	if w.openJobs(t, e.ID) != 0 {
		t.Error("nothing left to follow up: want the job finished")
	}
	if n := w.notes(t, e.ID); !hasNote(n, "missed: "+proms.ReasonNotAsked) {
		t.Errorf("notes = %q", n)
	}
}

// The one reminder, 7 days after the due day, needs a window longer than 7 days: this uses the
// 180-day plan's 28-day window.
func TestFollowupReminder(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	r := w.author.Do("POST", proceduresPath(w.a.Org, ""), map[string]any{"name": "Long hip " + uuid.NewString()[:6],
		"code": "", "specialty": "", "promsPlan": json.RawMessage(`[{"instrument":"eq5d5l","at":"after_discharge","days":30,"window":28}]`)})
	r.Want(t, http.StatusCreated)
	var proc struct{ ID uuid.UUID }
	r.Decode(t, &proc)
	e := w.admitted(t, w.cara, w.a, proc.ID)
	w.discharge(t, w.cara, w.a, e)
	sent := func() int { return len(w.anon.Messages.To(w.mobile)) }

	runJobs(t, w.anon, w.at24(30))
	at := sent()
	t.Run("six days later, no reminder", func(t *testing.T) {
		runJobs(t, w.anon, w.at24(36))
		if sent() != at {
			t.Errorf("messages %+v", w.anon.Messages.Sent())
		}
	})
	t.Run("seven days later, one reminder", func(t *testing.T) {
		s := runJobs(t, w.anon, w.at24(37))
		if s.PromsReminders != 1 || sent() != at+1 {
			t.Errorf("summary %+v, texts %d", s, sent())
		}
		if f := w.followups(t, e.ID)[0]; f.RemindedAt == nil {
			t.Errorf("%+v: want the reminder recorded", f)
		}
	})
	t.Run("and never a second", func(t *testing.T) {
		runJobs(t, w.anon, w.at24(44))
		if sent() != at+1 {
			t.Errorf("texts %d, want one reminder only: %+v", sent(), w.anon.Messages.Sent())
		}
	})
	t.Run("a run that misses both days sends one message, not two", func(t *testing.T) {
		other := w.admitted(t, w.cara, w.a, proc.ID)
		w.discharge(t, w.cara, w.a, other)
		was := sent()
		runJobs(t, w.anon, w.at24(45)) // past the due day and the reminder day
		if sent() != was+1 {
			t.Errorf("texts %d, want one: %+v", sent()-was, w.anon.Messages.Sent())
		}
		if f := w.followups(t, other.ID)[0]; f.OpenedAt == nil || f.RemindedAt == nil {
			t.Errorf("%+v: want the reminder counted as dealt with", f)
		}
	})
}

// A patient with no mobile and no email is never told; the form still opens, and the episode is
// on the PROMs follow-up worklist so staff can ring (S58 question 5).
func TestFollowupNotTold(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	quiet := w.fx.Patient(t, w.a.Org, apitest.PatientRecord{FirstName: "Quiet", LastName: "Patient", DateOfBirth: "1949-02-02"})
	w.fx.EpisodeOf(t, w.hq, w.a, quiet, w.alex, "")
	r := w.cara.Do("POST", at(w.a, "/episodes"), map[string]any{"patientId": quiet, "versionId": w.hq.VersionID, "procedureId": w.quick})
	r.Want(t, http.StatusCreated)
	var made struct{ ID uuid.UUID }
	r.Decode(t, &made)
	if _, err := w.db.Exec(t.Context(), `UPDATE episodes SET status = 'admitted', admitted_at = $2::date - 2 WHERE id = $1`,
		made.ID, w.dischargeDay.Format(time.DateOnly)); err != nil {
		t.Fatal(err)
	}
	w.cara.Do("PATCH", at(w.a, "/episodes/"+made.ID.String()+"/status"), map[string]any{"to": episode.Discharged,
		"date": w.dischargeDay.Format(time.DateOnly), "revision": w.revisionOf(t, made.ID)}).Want(t, http.StatusNoContent)
	runJobs(t, w.anon, w.at24(7))
	for _, f := range w.followups(t, made.ID) {
		if f.OpenedAt == nil || f.ToldAt != nil {
			t.Errorf("%+v: want it open but nobody told", f)
		}
	}
	if n := w.notes(t, made.ID); !hasNote(n, "The patient has no mobile or email.") {
		t.Errorf("notes = %q", n)
	}
	if got := w.worklistCount(t, "proms_followup"); got < 1 {
		t.Errorf("PROMs follow-up worklist = %d, want the episode on it", got)
	}
}

// worklistCount is the hospital's count for one worklist.
func (w *followupWorld) worklistCount(t *testing.T, key string) int {
	t.Helper()
	r := w.cara.Do("GET", at(w.a, "/worklists"), nil)
	r.Want(t, http.StatusOK)
	var lists []struct {
		Key   string
		Label string
		Count int
	}
	r.Decode(t, &lists)
	for _, l := range lists {
		if l.Key == key {
			return l.Count
		}
	}
	t.Fatalf("no %s worklist in %+v", key, lists)
	return 0
}

// A hospital that has opted out of the instrument since the episode was made asks for nothing:
// the follow-up waits, in case the opt-in comes back, and closes when its window ends (PRM-08).
func TestFollowupStopsWhenTheHospitalOptsOut(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	e := w.admitted(t, w.cara, w.a, w.quick)
	w.discharge(t, w.cara, w.a, e)
	w.optIn(t, &w.a, map[string]any{"instrument.eq5d5l": false, "instrument.oxfordHip": false})
	sent := func() int { return len(w.anon.Messages.To(w.mobile)) }
	was := sent()
	runJobs(t, w.anon, w.at24(7))
	if sent() != was {
		t.Errorf("messages %+v, want none", w.anon.Messages.Sent())
	}
	for _, f := range w.followups(t, e.ID) {
		if f.OpenedAt != nil || f.Status != proms.FormOpen {
			t.Errorf("%+v: want it left alone while the hospital may not ask for it", f)
		}
	}
	s := runJobs(t, w.anon, w.at24(10))
	if s.PromsClosed != 2 || s.PromsMissed != 0 {
		t.Errorf("summary %+v, want both closed and neither Missed", s)
	}
	for _, f := range w.followups(t, e.ID) {
		if f.Status != proms.FormClosed || f.ClosedReason == nil || *f.ClosedReason != proms.ReasonNotUsedHere {
			t.Errorf("%+v: want closed because the hospital no longer uses it", f)
		}
	}
}

// The opt-in coming back inside the window asks the patient after all (PRM-08; verification 4,
// finding 1). A held follow-up is looked at again the next morning, not only at the window's end:
// the opt-ins are meant to be switched (ORG-05) and nothing else wakes this job, so an instrument
// switched off for the one due day used to lose the whole time point, silently.
func TestFollowupAsksWhenTheOptInComesBack(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	e := w.admitted(t, w.cara, w.a, w.quick)
	w.discharge(t, w.cara, w.a, e)
	w.optIn(t, &w.a, map[string]any{"instrument.eq5d5l": false, "instrument.oxfordHip": false})
	runJobs(t, w.anon, w.at24(7)) // the due day, with the instruments off: nothing is asked for
	for _, f := range w.followups(t, e.ID) {
		if f.OpenedAt != nil || f.Status != proms.FormOpen {
			t.Errorf("%+v: want it held while the hospital may not ask for it", f)
		}
	}
	w.optIn(t, &w.a, map[string]any{"instrument.eq5d5l": true, "instrument.oxfordHip": true})
	was := len(w.anon.Messages.To(w.mobile))
	s := runJobs(t, w.anon, w.at24(8)) // the next day, with two of the three days still open
	if s.PromsDue != 2 || s.PromsMissed != 0 || s.PromsClosed != 0 {
		t.Errorf("summary %+v, want both opened the day after the opt-in came back", s)
	}
	for _, f := range w.followups(t, e.ID) {
		if f.Status != proms.FormOpen || f.OpenedAt == nil || f.ToldAt == nil {
			t.Errorf("%+v: want it open, asked for and the patient told", f)
		}
	}
	if got := len(w.anon.Messages.To(w.mobile)); got != was+1 {
		t.Errorf("texts to the patient = %d, want one more for both follow-ups: %+v", got, w.anon.Messages.Sent())
	}
}

// Auto-archive waits for the last follow-up (S58 question 1): there is no `recovery` status.
func TestAutoArchiveWaitsForTheFollowups(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	if _, err := w.db.Exec(t.Context(), `UPDATE hospitals SET settings = settings || '{"autoArchive.afterDischargeDays": 5}' WHERE id = $1`, w.a.ID); err != nil {
		t.Fatal(err)
	}
	e := w.admitted(t, w.cara, w.a, w.quick)
	w.discharge(t, w.cara, w.a, e)
	status := func() string {
		t.Helper()
		var s string
		if err := w.db.QueryRow(t.Context(), `SELECT status FROM episodes WHERE id = $1`, e.ID).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	runJobs(t, w.anon, w.at24(6)) // past the 5 days, but a follow-up is still open
	if got := status(); got != episode.Discharged {
		t.Fatalf("status %s, want it still Discharged while a follow-up is open", got)
	}
	// The hospitals' auto-archives are claimed first in a run (S22 test report 1), so the run that
	// marks the last follow-up Missed looked at the episode while it was still open; the next one
	// archives it, as the next night's 02:00 does in real life.
	runJobs(t, w.anon, w.at24(10))
	if got := status(); got != episode.Discharged {
		t.Errorf("status %s, want it still Discharged in the run that marks the follow-ups Missed", got)
	}
	runJobs(t, w.anon, w.at24(10).Add(time.Hour))
	if got := status(); got != episode.Archived {
		t.Errorf("status %s, want it archived once the last follow-up ended", got)
	}
}

// Opting out (PRM-04, S58 question 4), for the patient and for staff, with the five cases on each
// route.
func TestFollowupOptOut(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)

	t.Run("staff stop them with a reason: the open ones are Opted out and nothing more is sent", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		path := at(w.a, "/episodes/"+e.ID.String()+"/proms/opt-out")
		w.cara.Do("POST", path, map[string]any{"reason": "the patient asked us to stop"}).Want(t, http.StatusNoContent)
		for _, f := range w.followups(t, e.ID) {
			if f.Status != proms.FormOptedOut || f.ClosedReason == nil || *f.ClosedReason != proms.ReasonStaffOptOut {
				t.Errorf("%+v: want Opted out", f)
			}
		}
		if w.openJobs(t, e.ID) != 0 {
			t.Error("want the follow-up job stopped")
		}
		sent := len(w.anon.Messages.To(w.mobile))
		runJobs(t, w.anon, w.at24(7))
		if len(w.anon.Messages.To(w.mobile)) != sent {
			t.Errorf("messages %+v, want none after the opt-out", w.anon.Messages.Sent())
		}
		if n := w.notes(t, e.ID); !hasNote(n, "Follow-up questionnaires stopped: the patient asked us to stop") {
			t.Errorf("notes = %q", n)
		}
		// Stopping twice is a conflict, and the reason is required.
		w.cara.Do("POST", path, map[string]any{"reason": "again"}).Want(t, http.StatusConflict)
		w.cara.Do("POST", at(w.a, "/episodes/"+w.admitted(t, w.cara, w.a, w.quick).ID.String()+"/proms/opt-out"),
			map[string]any{"reason": "  "}).Want(t, http.StatusBadRequest)
	})

	t.Run("staff start them again: the ones whose window is still open come back, with no repeated message", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		runJobs(t, w.anon, w.at24(7)) // opened and told
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/proms/opt-out"), map[string]any{"reason": "stop for now"}).Want(t, http.StatusNoContent)
		sent := len(w.anon.Messages.To(w.mobile))
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/proms/resume"), map[string]any{"reason": "the patient changed their mind"}).Want(t, http.StatusNoContent)
		for _, f := range w.followups(t, e.ID) {
			if f.Status != proms.FormOpen || f.OpenedAt == nil || f.ToldAt == nil {
				t.Errorf("%+v: want it open again, keeping what was already sent", f)
			}
		}
		if w.openJobs(t, e.ID) != 1 {
			t.Error("want the follow-up job back")
		}
		runJobs(t, w.anon, w.at24(8))
		if len(w.anon.Messages.To(w.mobile)) != sent {
			t.Errorf("messages %+v, want no repeat of the due message", w.anon.Messages.Sent())
		}
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/proms/resume"), map[string]any{"reason": "again"}).Want(t, http.StatusConflict)
	})

	t.Run("a window that closed while they were stopped doesn't come back", func(t *testing.T) {
		e := w.admittedOn(t, w.cara, w.a, w.quick, w.oldDay)
		w.dischargeOn(t, w.cara, w.a, e, w.oldDay)
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/proms/opt-out"), map[string]any{"reason": "stop"}).Want(t, http.StatusNoContent)
		// Its window closed weeks ago, so a resume leaves it alone.
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/proms/resume"), map[string]any{"reason": "start again"}).Want(t, http.StatusNoContent)
		for _, f := range w.followups(t, e.ID) {
			if f.Status != proms.FormOptedOut {
				t.Errorf("%+v: want it to stay Opted out, its window having closed", f)
			}
		}
	})

	t.Run("the patient stops them from their home, with no reason", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		runJobs(t, w.anon, w.at24(7))
		link := w.fx.InviteLink(t, apitest.Episode{ID: e.ID, PatientID: w.patient})
		pat := w.anon.AsPatient(t, link, w.dateOfBirth)
		pat.Do("POST", "/api/p/episodes/"+e.ID.String()+"/proms/opt-out", nil).Want(t, http.StatusNoContent)
		for _, f := range w.followups(t, e.ID) {
			if f.Status != proms.FormOptedOut || *f.ClosedReason != proms.ReasonPatientOptOut {
				t.Errorf("%+v: want Opted out by the patient", f)
			}
		}
		var by *uuid.UUID
		if err := w.db.QueryRow(t.Context(), `SELECT proms_opted_out_by FROM episodes WHERE id = $1`, e.ID).Scan(&by); err != nil {
			t.Fatal(err)
		}
		if by != nil {
			t.Errorf("stopped by %v, want nobody: the patient themselves", by)
		}
		pat.Do("POST", "/api/p/episodes/"+e.ID.String()+"/proms/opt-out", nil).Want(t, http.StatusConflict)
		// The patient can't start them again: only staff can, at their request, so there's no route.
		pat.Do("POST", "/api/p/episodes/"+e.ID.String()+"/proms/resume", nil).Want(t, http.StatusMethodNotAllowed)
	})

	// Verification 3, finding 3: a cancelled episode is read-only, so neither route may touch it.
	// The opted-out forms survive an undo of the discharge, so without this a resume after the
	// cancellation reopened them for ever: nothing would ever be asked for (GetPromsFollowup
	// leaves cancelled episodes out), and the episode wore the "PROMs follow-up" mark.
	t.Run("a cancelled episode's follow-ups can't be stopped or started again", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/proms/opt-out"),
			map[string]any{"reason": "stop for now"}).Want(t, http.StatusNoContent)
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/undo"), map[string]any{"reason": "the wrong patient",
			"revision": w.revisionOf(t, e.ID)}).Want(t, http.StatusNoContent)
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/cancel"), map[string]any{"reason": "patient_withdrew",
			"revision": w.revisionOf(t, e.ID)}).Want(t, http.StatusNoContent)
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/proms/resume"),
			map[string]any{"reason": "the patient changed their mind"}).Want(t, http.StatusConflict)
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/proms/opt-out"),
			map[string]any{"reason": "stop again"}).Want(t, http.StatusConflict)
		for _, f := range w.followups(t, e.ID) {
			if f.Status != proms.FormOptedOut {
				t.Errorf("%+v: want it left Opted out on a cancelled episode", f)
			}
		}
		if w.openJobs(t, e.ID) != 0 {
			t.Error("want no follow-up job on a cancelled episode")
		}
	})

	t.Run("not signed in, another trust's, another hospital's, and PROMs off", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		path := at(w.a, "/episodes/"+e.ID.String()+"/proms/opt-out")
		body := map[string]any{"reason": "stop"}
		w.anon.Do("POST", path, body).Want(t, http.StatusUnauthorized)
		w.other.Do("POST", path, body).Want(t, http.StatusNotFound)                                                // Bea, in trust B
		w.val.Do("POST", at(w.a2, "/episodes/"+e.ID.String()+"/proms/opt-out"), body).Want(t, http.StatusNotFound) // A1's episode at A2
		w.optIn(t, nil, map[string]any{"feature.proms": false})
		defer w.optIn(t, nil, map[string]any{"feature.proms": true})
		w.cara.Do("POST", path, body).Want(t, http.StatusForbidden)
		w.anon.Do("POST", "/api/p/episodes/"+e.ID.String()+"/proms/opt-out", nil).Want(t, http.StatusUnauthorized)
	})
}

// The patient's side (S58): a follow-up appears on their home only once the job has opened it,
// can be filled in from there, and a Missed one says so and can't be opened.
func TestFollowupOnThePatientsHome(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	e := w.admitted(t, w.cara, w.a, w.quick)
	w.discharge(t, w.cara, w.a, e)
	link := w.fx.InviteLink(t, apitest.Episode{ID: e.ID, PatientID: w.patient})
	pat := w.anon.AsPatient(t, link, w.dateOfBirth)
	home := func() []homeEpisode {
		t.Helper()
		r := pat.Do("GET", "/api/p/home", nil)
		r.Want(t, http.StatusOK)
		var got struct{ Episodes []homeEpisode }
		r.Decode(t, &got)
		return got.Episodes
	}
	card := func() homeEpisode {
		t.Helper()
		for _, x := range home() {
			if x.ID == e.ID {
				return x
			}
		}
		t.Fatalf("no card for episode %s", e.ID)
		return homeEpisode{}
	}
	// The plan also has a baseline, which the card lists once the HQ is sent: the follow-ups are
	// the ones with days after discharge.
	followUps := func() []struct {
		ID       uuid.UUID
		Name     string
		State    string
		Days     *int32
		ClosesAt *time.Time
	} {
		t.Helper()
		var out []struct {
			ID       uuid.UUID
			Name     string
			State    string
			Days     *int32
			ClosesAt *time.Time
		}
		for _, p := range card().Proms {
			if p.Days != nil {
				out = append(out, p)
			}
		}
		return out
	}

	t.Run("before its due day it isn't on the home, and its link is refused", func(t *testing.T) {
		got := card()
		if len(followUps()) != 0 {
			t.Errorf("PROMs = %+v, want no follow-up before its due day", got.Proms)
		}
		if !got.PromsFollowUps || got.PromsStopped {
			t.Errorf("card %+v: want it to offer stopping the follow-ups", got)
		}
		f := w.followups(t, e.ID)[0]
		pat.Do("GET", fmt.Sprintf("/api/p/episodes/%s/proms/%s", e.ID, f.ID), nil).Want(t, http.StatusForbidden)
	})

	t.Run("once the job opens it, it's on the home to do, with the day its window closes", func(t *testing.T) {
		runJobs(t, w.anon, w.at24(7))
		got := followUps()
		if len(got) != 2 {
			t.Fatalf("PROMs = %+v, want the two follow-ups", card().Proms)
		}
		for _, p := range got {
			if p.State != "to_do" || *p.Days != 7 || p.ClosesAt == nil {
				t.Errorf("%+v: want it to do, 7 days after discharge, with its closing date", p)
			}
		}
		f := w.followups(t, e.ID)[0]
		pat.Do("GET", fmt.Sprintf("/api/p/episodes/%s/proms/%s", e.ID, f.ID), nil).Want(t, http.StatusOK)
	})

	t.Run("a Missed one says so and can't be opened", func(t *testing.T) {
		runJobs(t, w.anon, w.at24(10))
		for _, p := range followUps() {
			if p.State != "missed" {
				t.Errorf("%+v: want missed", p)
			}
		}
		// Nothing is waiting any more, so there's nothing to stop (test report 1, "found while
		// exploring" 3).
		if card().PromsFollowUps {
			t.Error("every follow-up is over: want no offer to stop them")
		}
		f := w.followups(t, e.ID)[0]
		r := pat.Do("GET", fmt.Sprintf("/api/p/episodes/%s/proms/%s", e.ID, f.ID), nil)
		r.Want(t, http.StatusForbidden)
		if !strings.Contains(string(r.Body), "has passed") {
			t.Errorf("refusal %s", r)
		}
	})
}

// The episode's PROMs panel (S58): every time point with its state and dates, the mark while one
// is open, and the opt-out.
func TestFollowupPanel(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	e := w.admitted(t, w.cara, w.a, w.quick)
	w.discharge(t, w.cara, w.a, e)
	panel := func() struct {
		Forms []struct {
			Instrument, State         string
			Days                      *int32
			Told                      bool
			DueAt, ClosesAt, OpenedAt *time.Time
			ClosedReason              *string
		}
		OptedOut *struct {
			Reason string
			ByName *string
		}
	} {
		t.Helper()
		r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()+"/proms"), nil)
		r.Want(t, http.StatusOK)
		var got struct {
			Forms []struct {
				Instrument, State         string
				Days                      *int32
				Told                      bool
				DueAt, ClosesAt, OpenedAt *time.Time
				ClosedReason              *string
			}
			OptedOut *struct {
				Reason string
				ByName *string
			}
		}
		r.Decode(t, &got)
		return got
	}
	followUpMark := func() bool {
		t.Helper()
		r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()), nil)
		r.Want(t, http.StatusOK)
		var got struct {
			Episode struct{ PromsFollowUp bool }
		}
		r.Decode(t, &got)
		return got.Episode.PromsFollowUp
	}

	t.Run("not due before its day, with its dates, and the episode is marked", func(t *testing.T) {
		p := panel()
		n := 0
		for _, f := range p.Forms {
			if f.Days == nil {
				continue // the baseline
			}
			n++
			if f.State != "not_due" || f.DueAt == nil || f.ClosesAt == nil || f.OpenedAt != nil || f.Told {
				t.Errorf("%+v: want Not due with its dates", f)
			}
		}
		if n != 2 {
			t.Errorf("%d follow-ups on the panel, want 2", n)
		}
		if !followUpMark() {
			t.Error("want the episode marked PROMs follow-up")
		}
	})

	t.Run("once asked for, it's due and told; the worklist counts it", func(t *testing.T) {
		runJobs(t, w.anon, w.at24(7))
		for _, f := range panel().Forms {
			if f.Days != nil && (f.State != "not_started" || f.OpenedAt == nil || !f.Told) {
				t.Errorf("%+v: want it open and the patient told", f)
			}
		}
		if got := w.worklistCount(t, "proms_followup"); got < 1 {
			t.Errorf("worklist = %d", got)
		}
	})

	t.Run("staff's opt-out shows who, when and why; the mark goes", func(t *testing.T) {
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/proms/opt-out"), map[string]any{"reason": "too unwell"}).Want(t, http.StatusNoContent)
		p := panel()
		if p.OptedOut == nil || p.OptedOut.Reason != "too unwell" || p.OptedOut.ByName == nil {
			t.Fatalf("optedOut = %+v", p.OptedOut)
		}
		for _, f := range p.Forms {
			if f.Days != nil && (f.State != "opted_out" || f.ClosedReason == nil) {
				t.Errorf("%+v: want Opted out with its reason", f)
			}
		}
		if followUpMark() {
			t.Error("want the PROMs follow-up mark gone once nothing is open")
		}
	})
}

// The patient closing their account closes the follow-ups waiting for them (S58 question 6).
func TestFollowupsEndWhenTheAccountCloses(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	e := w.admitted(t, w.cara, w.a, w.quick)
	w.discharge(t, w.cara, w.a, e)
	runJobs(t, w.anon, w.at24(7))
	link := w.fx.InviteLink(t, apitest.Episode{ID: e.ID, PatientID: w.patient})
	pat := w.anon.AsPatient(t, link, w.dateOfBirth)
	pat.Do("POST", "/api/p/account/close", nil).Want(t, http.StatusNoContent)
	for _, f := range w.followups(t, e.ID) {
		if f.Status != proms.FormClosed || f.ClosedReason == nil || *f.ClosedReason != proms.ReasonAccountClosed {
			t.Errorf("%+v: want closed because the account closed", f)
		}
	}
	if w.openJobs(t, e.ID) != 0 {
		t.Error("want the follow-up job stopped")
	}
	// One line per episode, not one per form: two identical lines don't say which follow-up
	// (test report 1, "found while exploring" 4).
	n := w.notes(t, e.ID)
	if !hasNote(n, "2 PROMs follow-ups closed: "+proms.ReasonAccountClosed) {
		t.Errorf("notes = %q", n)
	}
	lines := 0
	for _, line := range n {
		if strings.Contains(line, proms.ReasonAccountClosed) {
			lines++
		}
	}
	if lines != 1 {
		t.Errorf("%d lines about the account closing, want one: %q", lines, n)
	}
}

// The "PROMs follow-up" mark is a PROMs thing, so it goes when the hospital stops using PROMs
// (test report 1, "found while exploring" 2), as the worklist and the panel already do.
func TestFollowupMarkGoesWithPromsOff(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	e := w.admitted(t, w.cara, w.a, w.quick)
	w.discharge(t, w.cara, w.a, e)
	mark := func() bool {
		t.Helper()
		r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()), nil)
		r.Want(t, http.StatusOK)
		var got struct {
			Episode struct{ PromsFollowUp bool }
		}
		r.Decode(t, &got)
		return got.Episode.PromsFollowUp
	}
	if !mark() {
		t.Fatal("want the episode marked PROMs follow-up while one is open")
	}
	// Verification 6, finding 3: the list behind the tab goes with it. The tab was already hidden
	// where PROMs are off, but ?worklist=proms_followup typed by hand still listed the episodes.
	onList := func(path string) bool {
		t.Helper()
		return slices.Contains(listIDs(t, w.cara, path), e.ID)
	}
	runJobs(t, w.anon, w.at24(7)) // asked for: the worklist is of follow-ups the patient has been asked for
	hospital := at(w.a, "/episodes?worklist=proms_followup")
	trust := orgPath(w.a.Org, "/episodes?worklist=proms_followup")
	if !onList(hospital) || !onList(trust) {
		t.Fatal("want the episode on the PROMs follow-up list while PROMs are on")
	}
	w.optIn(t, nil, map[string]any{"feature.proms": false})
	if mark() {
		t.Error("PROMs are off at the hospital: want no PROMs follow-up mark")
	}
	if onList(hospital) {
		t.Error("PROMs are off at the hospital: want the PROMs follow-up list empty")
	}
	if onList(trust) {
		t.Error("PROMs are off for the trust: want the PROMs follow-up list empty there too")
	}
}

// --- Verification 1's findings (6 Dec) ---

// checkInWorld is a follow-up that is one of the trust's own recovery check-ins (S56), built from
// the same questions as the episode's HQ: the case the licensed instruments never reach, because
// their keys and wording can't collide with an HQ's.
type checkInWorld struct {
	*followupWorld
	hq      apitest.HQ // the episode's HQ: the same Question Sets as the check-in
	checkIn apitest.HQ
	proc    uuid.UUID
	sets    []uuid.UUID // the check-in's patient Question Sets, in order
}

func newCheckInWorld(t *testing.T) *checkInWorld {
	t.Helper()
	w := &checkInWorld{followupWorld: newFollowupWorld(t)}
	w.hq = w.fx.PublishedHQ(t, w.a, w.alex, "checkin2.json")
	w.checkIn = w.fx.CheckIn(t, w.a, w.alex, "published", "checkin2.json")
	plan := fmt.Sprintf(`[{"checkIn":%q,"at":"after_discharge","days":7,"window":3}]`, w.checkIn.ID)
	r := w.author.Do("POST", proceduresPath(w.a.Org, ""), map[string]any{"name": "Check-in hip " + uuid.NewString()[:6],
		"code": "", "specialty": "", "promsPlan": json.RawMessage(plan)})
	r.Want(t, http.StatusCreated)
	var got struct{ ID uuid.UUID }
	r.Decode(t, &got)
	w.proc = got.ID
	w.sets = w.chaptersOf(t, w.checkIn.VersionID)
	return w
}

// chaptersOf are a version's Question Sets, in order.
func (w *checkInWorld) chaptersOf(t *testing.T, version uuid.UUID) []uuid.UUID {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT id FROM chapters WHERE version_id = $1 ORDER BY position`, version)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		out = append(out, id)
	}
	return out
}

// answeredHq is an episode on the check-in world's HQ, with the patient's answers to its first
// Question Set already there, discharged, with its follow-up opened by the job.
func (w *checkInWorld) answeredHq(t *testing.T) (apitest.Episode, followupRow) {
	t.Helper()
	e := w.admittedWith(t, w.cara, w.a, w.hq, w.proc, w.dischargeDay)
	set := w.chaptersOf(t, w.hq.VersionID)[0]
	if _, err := w.db.Exec(t.Context(), `INSERT INTO episode_answers (episode_form_id, chapter_id, actor, data, revision)
		VALUES ($1, $2, 'patient', '{"q_wound":"o_red","q_pain":false}'::jsonb, 1)`, e.FormID, set); err != nil {
		t.Fatal(err)
	}
	w.discharge(t, w.cara, w.a, e)
	runJobs(t, w.anon, w.at24(7))
	fs := w.followups(t, e.ID)
	if len(fs) != 1 || fs[0].OpenedAt == nil {
		t.Fatalf("follow-ups = %+v, want one, opened", fs)
	}
	return e, fs[0]
}

// Verification 1, finding 1: a follow-up asks how the patient is now, so it is never pre-filled
// from the pre-operative HQ (PRM-03), however many keys the two share. Carrying answers forward is
// right for the next HQ (S25) and wrong for a measure of recovery.
func TestFollowupIsNotPrefilledFromTheHq(t *testing.T) {
	t.Parallel()
	w := newCheckInWorld(t)
	e, f := w.answeredHq(t)
	link := w.fx.InviteLink(t, apitest.Episode{ID: e.ID, PatientID: w.patient})
	pat := w.anon.AsPatient(t, link, w.dateOfBirth)
	path := fmt.Sprintf("/api/p/episodes/%s/proms/%s", e.ID, f.ID)
	r := pat.Do("GET", path, nil)
	r.Want(t, http.StatusOK)
	var got struct {
		Answers  map[string]json.RawMessage
		Prefill  map[string]json.RawMessage
		Chapters []struct{ ID uuid.UUID }
	}
	r.Decode(t, &got)
	if len(got.Chapters) != 2 {
		t.Fatalf("chapters = %+v, want the check-in's two patient sets", got.Chapters)
	}
	if len(got.Answers) != 0 || len(got.Prefill) != 0 {
		t.Errorf("answers %v, prefill %v: want a follow-up to open empty", got.Answers, got.Prefill)
	}
	if n := count(t, w.db, `SELECT count(*) FROM episode_answers WHERE episode_form_id = $1`, f.ID); n != 0 {
		t.Errorf("%d answer rows for the follow-up, want none", n)
	}
	// Staff filling it in on the patient's behalf see the same empty form.
	rs := w.cara.Do("GET", at(w.a, fmt.Sprintf("/episodes/%s/patient-form/proms/%s", e.ID, f.ID)), nil)
	rs.Want(t, http.StatusOK)
	rs.Decode(t, &got)
	if len(got.Answers) != 0 {
		t.Errorf("answers %v on the staff route: want a follow-up to open empty", got.Answers)
	}
}

// Verification 2, finding 2: PRM-03's window is what makes a "6-month" score a 6-month score, so
// a follow-up can't be answered once it has closed — not even in the gap between the hospital's
// local midnight and the job's next run (a backoff, a stopped runner, an outage).
func TestFollowupCantBeAnsweredAfterItsWindowCloses(t *testing.T) {
	t.Parallel()
	w := newCheckInWorld(t)
	e, f := w.answeredHq(t)
	link := w.fx.InviteLink(t, apitest.Episode{ID: e.ID, PatientID: w.patient})
	pat := w.anon.AsPatient(t, link, w.dateOfBirth)
	path := fmt.Sprintf("/api/p/episodes/%s/proms/%s", e.ID, f.ID)
	pat.Do("GET", path, nil).Want(t, http.StatusOK) // open while its window is

	// The window closes; the job hasn't looked yet, so the form is still 'open'.
	if _, err := w.db.Exec(t.Context(), `UPDATE episode_forms SET due_at = now() - interval '8 days', closes_at = now() - interval '1 hour' WHERE id = $1`, f.ID); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		what, method, path string
		body               any
	}{
		{"open it", "GET", path, nil},
		{"save an answer", "PUT", path + "/answers/" + w.sets[0].String(), map[string]any{"answers": map[string]any{"q_stairs": true}, "revision": 0}},
		{"send it", "POST", path + "/submit", nil},
	} {
		r := pat.Do(c.method, c.path, c.body)
		r.Want(t, http.StatusForbidden)
		if !strings.Contains(string(r.Body), "has passed") {
			t.Errorf("%s: refusal %s, want the time for answering has passed", c.what, r)
		}
	}
	// Staff filling it in on the patient's behalf are refused by the same check.
	w.cara.Do("GET", at(w.a, fmt.Sprintf("/episodes/%s/patient-form/proms/%s", e.ID, f.ID)), nil).Want(t, http.StatusForbidden)
	if n := count(t, w.db, `SELECT count(*) FROM episode_answers WHERE episode_form_id = $1`, f.ID); n != 0 {
		t.Errorf("%d answer rows after the window closed, want none", n)
	}
	var status string
	if err := w.db.QueryRow(t.Context(), `SELECT status FROM episode_forms WHERE id = $1`, f.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != proms.FormOpen {
		t.Errorf("status = %q: want it left for the job to mark Missed", status)
	}
}

// Verification 1, finding 4: a check-in can have more than one Question Set, so a form is started
// once any of its sets is — not only its first (a licensed instrument has one set, which is why
// this never showed before).
func TestMultiSetFollowupIsStartedByAnyOfItsSets(t *testing.T) {
	t.Parallel()
	w := newCheckInWorld(t)
	e, f := w.answeredHq(t)
	link := w.fx.InviteLink(t, apitest.Episode{ID: e.ID, PatientID: w.patient})
	pat := w.anon.AsPatient(t, link, w.dateOfBirth)
	// The patient answers the second set, leaving the first untouched.
	pat.Do("PUT", fmt.Sprintf("/api/p/episodes/%s/proms/%s/answers/%s", e.ID, f.ID, w.sets[1]),
		map[string]any{"answers": map[string]any{"q_stairs": true}, "revision": 0}).Want(t, http.StatusOK)

	r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()+"/proms"), nil)
	r.Want(t, http.StatusOK)
	var panel struct {
		Forms []struct {
			ID    uuid.UUID
			State string
		}
	}
	r.Decode(t, &panel)
	if len(panel.Forms) != 1 || panel.Forms[0].State != "started" {
		t.Errorf("panel = %+v, want the one follow-up Started", panel.Forms)
	}

	rh := pat.Do("GET", "/api/p/home", nil)
	rh.Want(t, http.StatusOK)
	var home struct {
		Episodes []struct {
			ID    uuid.UUID
			Proms []struct {
				ID    uuid.UUID
				State string
			}
		}
	}
	rh.Decode(t, &home)
	for _, c := range home.Episodes {
		if c.ID != e.ID {
			continue
		}
		if len(c.Proms) != 1 || c.Proms[0].State != "in_progress" {
			t.Errorf("home = %+v, want the follow-up in progress", c.Proms)
		}
	}
	// An undo keeps a form whose later set has answers (DeleteUnstartedFollowupForms).
	w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/undo"), map[string]any{"reason": "the date was wrong",
		"revision": w.revisionOf(t, e.ID)}).Want(t, http.StatusNoContent)
	if fs := w.followups(t, e.ID); len(fs) != 1 {
		t.Errorf("follow-ups after the undo = %+v, want the started one kept with its answers", fs)
	}
}

// Verification 1, finding 2: a discharge while the episode's follow-ups are stopped (PRM-04) makes
// them Opted out, not open: an open form nobody can ever be asked for would block the auto-archive
// for ever, stay off the worklist and never come back on a resume.
func TestDischargeWhileTheFollowupsAreStopped(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	e := w.admitted(t, w.cara, w.a, w.quick)
	w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/proms/opt-out"),
		map[string]any{"reason": "the patient asked us before the operation"}).Want(t, http.StatusNoContent)
	w.discharge(t, w.cara, w.a, e)

	fs := w.followups(t, e.ID)
	if len(fs) != 2 {
		t.Fatalf("follow-ups = %+v, want one per line, made but stopped", fs)
	}
	for _, f := range fs {
		if f.Status != proms.FormOptedOut || f.ClosedReason == nil || *f.ClosedReason != proms.ReasonStaffOptOut {
			t.Errorf("%+v: want Opted out, so a resume can bring it back", f)
		}
	}
	if w.openJobs(t, e.ID) != 0 {
		t.Error("nothing can be asked for: want no follow-up job")
	}
	if n := w.notes(t, e.ID); !hasNote(n, "stopped") {
		t.Errorf("notes = %q, want the discharge's line to say they won't be asked for", n)
	}
	sent := len(w.anon.Messages.To(w.mobile))
	runJobs(t, w.anon, w.at24(7))
	if len(w.anon.Messages.To(w.mobile)) != sent {
		t.Errorf("messages %+v, want none", w.anon.Messages.Sent())
	}
	for _, f := range w.followups(t, e.ID) {
		if f.OpenedAt != nil || f.Status != proms.FormOptedOut {
			t.Errorf("%+v: want it left stopped", f)
		}
	}

	t.Run("starting them again brings back the ones whose window is still open", func(t *testing.T) {
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/proms/resume"),
			map[string]any{"reason": "the patient changed their mind"}).Want(t, http.StatusNoContent)
		for _, f := range w.followups(t, e.ID) {
			if f.Status != proms.FormOpen {
				t.Errorf("%+v: want it open again", f)
			}
		}
		if w.openJobs(t, e.ID) != 1 {
			t.Error("want the follow-up job back")
		}
	})
}

// Verification 5, finding 1: a follow-up the patient was never asked for belongs to the discharge
// that dated it, not to its status. Stopping the follow-ups turns them Opted out, and a discharge
// made while they're stopped writes them that way from the start; if only `open` rows could be
// removed or re-dated, those rows outlived the discharge they were counted from — an undo left
// them behind for a resume to revive, and a corrected discharge date could never reach them.
func TestFollowupsNobodyWasAskedForFollowTheirDischarge(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	stop := func(t *testing.T, e uuid.UUID) {
		t.Helper()
		w.cara.Do("POST", at(w.a, "/episodes/"+e.String()+"/proms/opt-out"),
			map[string]any{"reason": "the patient asked us to stop"}).Want(t, http.StatusNoContent)
	}
	resume := func(t *testing.T, e uuid.UUID) {
		t.Helper()
		w.cara.Do("POST", at(w.a, "/episodes/"+e.String()+"/proms/resume"),
			map[string]any{"reason": "the patient changed their mind"}).Want(t, http.StatusNoContent)
	}
	undo := func(t *testing.T, e uuid.UUID) {
		t.Helper()
		w.cara.Do("POST", at(w.a, "/episodes/"+e.String()+"/undo"), map[string]any{"reason": "the date was wrong",
			"revision": w.revisionOf(t, e)}).Want(t, http.StatusNoContent)
	}

	t.Run("undoing the discharge removes the stopped ones too, so a resume revives nothing", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		stop(t, e.ID)
		undo(t, e.ID)
		if fs := w.followups(t, e.ID); len(fs) != 0 {
			t.Fatalf("after the undo = %+v, want none: nobody was asked for any of them", fs)
		}
		resume(t, e.ID)
		if fs := w.followups(t, e.ID); len(fs) != 0 {
			t.Errorf("after the resume = %+v, want none on an un-discharged episode", fs)
		}
		if w.openJobs(t, e.ID) != 0 {
			t.Error("want no follow-up job: there is no discharge to count from")
		}
		if got := w.statusOf(t, e.ID); got != episode.Admitted {
			t.Errorf("status = %q, want %q", got, episode.Admitted)
		}
	})

	t.Run("correcting the discharge date while they're stopped re-dates them, and a resume opens them", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		stop(t, e.ID)
		undo(t, e.ID)
		right := w.dischargeDay.AddDate(0, 0, 1) // the date it should have been
		before := len(w.notes(t, e.ID))
		w.dischargeOn(t, w.cara, w.a, e, right)

		fs := w.followups(t, e.ID)
		if len(fs) != 2 {
			t.Fatalf("follow-ups = %+v, want one per line again", fs)
		}
		for _, f := range fs {
			if want := dueMoment(t, right, 7); !f.DueAt.Equal(want) {
				t.Errorf("due at %s, want %s (the corrected discharge date + 7 days)", f.DueAt, want)
			}
			if f.Status != proms.FormOptedOut || f.ClosedReason == nil || *f.ClosedReason != proms.ReasonStaffOptOut {
				t.Errorf("%+v: want Opted out, so a resume can bring it back", f)
			}
		}
		if n := w.notes(t, e.ID)[before:]; !hasNote(n, "stopped") {
			t.Errorf("notes = %q, want the discharge's line to say they were made but stopped", n)
		}
		if w.openJobs(t, e.ID) != 0 {
			t.Error("want no follow-up job while they're stopped")
		}

		resume(t, e.ID)
		for _, f := range w.followups(t, e.ID) {
			if f.Status != proms.FormOpen {
				t.Errorf("%+v: want it open on the corrected date", f)
			}
			if want := dueMoment(t, right, 7); !f.DueAt.Equal(want) {
				t.Errorf("due at %s, want %s", f.DueAt, want)
			}
		}
		if w.openJobs(t, e.ID) != 1 {
			t.Error("want the follow-up job for the corrected dates")
		}
	})

	t.Run("a change of procedure while they're stopped swaps them, so a resume can't revive the old plan", func(t *testing.T) {
		knee := w.procedureWith(t, `[{"instrument":"oxfordknee","at":"after_discharge","days":14,"window":5}]`)
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		stop(t, e.ID)
		w.changeProcedure(t, w.cara, w.a, e.ID, knee)
		if got := followupKeys(w.followups(t, e.ID)); !slices.Equal(got, []string{"oxfordknee"}) {
			t.Fatalf("follow-ups = %v, want the new procedure's only", got)
		}
		resume(t, e.ID)
		fs := w.followups(t, e.ID)
		if !slices.Equal(followupKeys(fs), []string{"oxfordknee"}) {
			t.Fatalf("after the resume = %+v, want the new plan's only", fs)
		}
		if fs[0].Days != 14 || fs[0].Status != proms.FormOpen {
			t.Errorf("%+v: want the new plan's time point, open", fs[0])
		}
	})

	t.Run("a follow-up the patient has started keeps its dates, and isn't counted", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		runJobs(t, w.anon, w.at24(7)) // both open, and the patient has been asked
		asked := w.followups(t, e.ID)
		for _, f := range asked {
			w.startAnswering(t, f.ID)
		}
		undo(t, e.ID)
		if fs := w.followups(t, e.ID); len(fs) != 2 {
			t.Fatalf("after the undo = %+v, want both kept: the patient has answered them", fs)
		}
		right := w.dischargeDay.AddDate(0, 0, 1)
		before := len(w.notes(t, e.ID))
		w.dischargeOn(t, w.cara, w.a, e, right)
		for _, f := range w.followups(t, e.ID) {
			old := slices.IndexFunc(asked, func(a followupRow) bool { return a.ID == f.ID })
			if old < 0 {
				t.Errorf("%+v: a new form was made beside the one already asked for", f)
				continue
			}
			if !f.DueAt.Equal(asked[old].DueAt) {
				t.Errorf("due at %s, want %s kept: the patient has already answered", f.DueAt, asked[old].DueAt)
			}
		}
		for _, line := range w.notes(t, e.ID)[before:] {
			if strings.Contains(line, "PROMs follow-up") && strings.Contains(line, "scheduled") {
				t.Errorf("note %q: nothing was scheduled, both having been answered already", line)
			}
		}
	})
}

// Verification 1, finding 3: the PROMs block on the patient's home follows the episode's state and
// whether PROMs are on at the hospital, as the staff mark and the worklist do.
func TestTheHomesPromsBlockFollowsTheEpisodeAndProms(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	e := w.admitted(t, w.cara, w.a, w.quick)
	w.discharge(t, w.cara, w.a, e)
	link := w.fx.InviteLink(t, apitest.Episode{ID: e.ID, PatientID: w.patient})
	pat := w.anon.AsPatient(t, link, w.dateOfBirth)
	card := func() homeEpisode {
		t.Helper()
		r := pat.Do("GET", "/api/p/home", nil)
		r.Want(t, http.StatusOK)
		var got struct{ Episodes []homeEpisode }
		r.Decode(t, &got)
		for _, x := range got.Episodes {
			if x.ID == e.ID {
				return x
			}
		}
		t.Fatalf("no card for episode %s", e.ID)
		return homeEpisode{}
	}
	pat.Do("POST", "/api/p/episodes/"+e.ID.String()+"/proms/opt-out", nil).Want(t, http.StatusNoContent)
	if got := card(); !got.PromsStopped || got.PromsFollowUps {
		t.Fatalf("card %+v: want it to say the follow-ups are stopped", got)
	}

	t.Run("with PROMs off at the hospital the block is gone", func(t *testing.T) {
		w.optIn(t, nil, map[string]any{"feature.proms": false})
		defer w.optIn(t, nil, map[string]any{"feature.proms": true})
		if got := card(); got.PromsStopped || got.PromsFollowUps {
			t.Errorf("card %+v: want no PROMs block while PROMs are off there", got)
		}
	})

	t.Run("on an archived episode the block is gone", func(t *testing.T) {
		w.author.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/archive"), map[string]any{"reason": "finished",
			"revision": w.revisionOf(t, e.ID)}).Want(t, http.StatusNoContent)
		if got := card(); got.PromsStopped || got.PromsFollowUps {
			t.Errorf("card %+v: want no PROMs block on a read-only episode", got)
		}
	})
}

// Verification 4, finding 2: the patient's home never says a word about a follow-up the hospital
// never asked them for. A follow-up that ends before the job opens it has no opened_at, and all
// three ways that happens — Missed because the window was nearly over, Opted out from a discharge
// while they were stopped, Closed because the hospital stopped using the instrument — used to be
// listed as "The time for answering this has passed." about a questionnaire the patient never saw.
func TestTheHomeNeverNamesAFollowupThePatientWasntAskedFor(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	first := w.admitted(t, w.cara, w.a, w.quick)
	link := w.fx.InviteLink(t, apitest.Episode{ID: first.ID, PatientID: w.patient})
	pat := w.anon.AsPatient(t, link, w.dateOfBirth)
	// The follow-ups the card lists (those with days after discharge), as "<name>: <state>".
	followUps := func(t *testing.T, id uuid.UUID) []string {
		t.Helper()
		r := pat.Do("GET", "/api/p/home", nil)
		r.Want(t, http.StatusOK)
		var got struct{ Episodes []homeEpisode }
		r.Decode(t, &got)
		for _, x := range got.Episodes {
			if x.ID != id {
				continue
			}
			out := []string{}
			for _, p := range x.Proms {
				if p.Days != nil {
					out = append(out, p.Name+": "+p.State)
				}
			}
			return out
		}
		t.Fatalf("no card for episode %s", id)
		return nil
	}
	// Every follow-up ended without ever opening, which is what each case is about.
	neverAsked := func(t *testing.T, id uuid.UUID, status string) {
		t.Helper()
		fs := w.followups(t, id)
		if len(fs) != 2 {
			t.Fatalf("follow-ups = %+v, want the two the quick plan schedules", fs)
		}
		for _, f := range fs {
			if f.Status != status || f.OpenedAt != nil {
				t.Fatalf("%+v: want %s with no opened_at", f, status)
			}
		}
	}

	t.Run("Missed because the window was nearly over when the job first looked", func(t *testing.T) {
		w.discharge(t, w.cara, w.a, first)
		runJobs(t, w.anon, w.at24(9)) // less than a day of the window left: never asked for
		neverAsked(t, first.ID, proms.FormMissed)
		if got := followUps(t, first.ID); len(got) != 0 {
			t.Errorf("the card lists %q, want nothing about a follow-up the patient never saw", got)
		}
	})

	t.Run("Opted out by a discharge while the follow-ups were stopped", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/proms/opt-out"),
			map[string]any{"reason": "the patient asked us before the operation"}).Want(t, http.StatusNoContent)
		w.discharge(t, w.cara, w.a, e)
		neverAsked(t, e.ID, proms.FormOptedOut)
		if got := followUps(t, e.ID); len(got) != 0 {
			t.Errorf("the card lists %q, want nothing about a follow-up the patient never saw", got)
		}
	})

	t.Run("Closed because the hospital stopped using the instrument", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		w.optIn(t, &w.a, map[string]any{"instrument.eq5d5l": false, "instrument.oxfordHip": false})
		runJobs(t, w.anon, w.at24(10)) // the window ends while it may not be asked for
		w.optIn(t, &w.a, map[string]any{"instrument.eq5d5l": true, "instrument.oxfordHip": true})
		neverAsked(t, e.ID, proms.FormClosed)
		if got := followUps(t, e.ID); len(got) != 0 {
			t.Errorf("the card lists %q, want nothing about a follow-up the patient never saw", got)
		}
	})
}

// Verification 1, finding 5: the last day a follow-up can be answered is the hospital's own day,
// worked out here. A window closes at the hospital's local midnight, so a browser in another time
// zone can't turn that moment into the right date — the patient would be told the wrong day.
func TestFollowupLastDayIsTheHospitalsDay(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	// A hospital a long way from the deployment's own zone: the closing moment's UTC date and its
	// local date are different days.
	if _, err := w.db.Exec(t.Context(), `UPDATE hospitals SET timezone = 'Pacific/Auckland' WHERE id = $1`, w.a.ID); err != nil {
		t.Fatal(err)
	}
	e := w.admitted(t, w.cara, w.a, w.quick)
	w.discharge(t, w.cara, w.a, e)
	runJobs(t, w.anon, w.at24(7))
	want := w.dischargeDay.AddDate(0, 0, 9).Format(time.DateOnly) // due + the 3-day window, less a day

	r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()+"/proms"), nil)
	r.Want(t, http.StatusOK)
	var panel struct {
		Forms []struct {
			Days    *int32
			LastDay *string
		}
	}
	r.Decode(t, &panel)
	for _, f := range panel.Forms {
		if f.Days == nil {
			continue // the baseline has no window
		}
		if f.LastDay == nil || *f.LastDay != want {
			t.Errorf("panel last day = %v, want %s", f.LastDay, want)
		}
	}

	link := w.fx.InviteLink(t, apitest.Episode{ID: e.ID, PatientID: w.patient})
	pat := w.anon.AsPatient(t, link, w.dateOfBirth)
	rh := pat.Do("GET", "/api/p/home", nil)
	rh.Want(t, http.StatusOK)
	var home struct {
		Episodes []struct {
			ID    uuid.UUID
			Proms []struct {
				Days    *int32
				LastDay *string
			}
		}
	}
	rh.Decode(t, &home)
	seen := 0
	for _, c := range home.Episodes {
		if c.ID != e.ID {
			continue
		}
		for _, p := range c.Proms {
			if p.Days == nil {
				continue
			}
			seen++
			if p.LastDay == nil || *p.LastDay != want {
				t.Errorf("home last day = %v, want %s", p.LastDay, want)
			}
		}
	}
	if seen == 0 {
		t.Error("no follow-up on the home to check")
	}
}

// --- Verification 3's findings (7 Dec) ---

// Verification 3, finding 1 (answer 9): a change of procedure on a discharged episode remakes its
// follow-ups. Correcting the procedure after the operation — "it was a hip, not a knee" — is
// exactly when someone changes it, and the plan's instruments depend on it, so the old
// procedure's follow-ups nobody has started go, the new procedure's are scheduled from the stored
// discharge date, and a General notes line says so. A started or finished one stays.
func TestProcedureChangeRemakesTheFollowups(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	knee := w.procedureWith(t, `[{"instrument":"oxfordknee","at":"after_discharge","days":14,"window":5}]`)

	t.Run("the old procedure's follow-ups go and the new procedure's are scheduled", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		w.changeProcedure(t, w.cara, w.a, e.ID, knee)
		fs := w.followups(t, e.ID)
		if !slices.Equal(followupKeys(fs), []string{"oxfordknee"}) {
			t.Fatalf("follow-ups = %+v, want the new procedure's only", fs)
		}
		if fs[0].Days != 14 || fs[0].Status != proms.FormOpen || fs[0].OpenedAt != nil {
			t.Errorf("%+v: want an open follow-up 14 days after discharge", fs[0])
		}
		if want := dueMoment(t, w.dischargeDay, 14); !fs[0].DueAt.Equal(want) {
			t.Errorf("due at %s, want %s (the stored discharge date + 14 days)", fs[0].DueAt, want)
		}
		if w.openJobs(t, e.ID) != 1 {
			t.Error("want one PROMs follow-up job for the new plan")
		}
		n := w.notes(t, e.ID)
		if !hasNote(n, "2 PROMs follow-ups removed with the change of procedure") {
			t.Errorf("notes = %q: want the removal said", n)
		}
		if !hasNote(n, "PROMs follow-up scheduled: 14 days after discharge") {
			t.Errorf("notes = %q: want the new one said", n)
		}
	})

	t.Run("a follow-up the patient has started stays, with its answers", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		runJobs(t, w.anon, w.at24(7)) // both follow-ups open and the patient is asked
		started := w.followups(t, e.ID)[0]
		w.startAnswering(t, started.ID)
		w.changeProcedure(t, w.cara, w.a, e.ID, knee)
		after := w.followups(t, e.ID)
		if !slices.ContainsFunc(after, func(f followupRow) bool { return f.ID == started.ID }) {
			t.Errorf("follow-ups = %+v: the started one was removed", after)
		}
		if got := followupKeys(after); !slices.Equal(got, []string{started.Proms, "oxfordknee"}) {
			t.Errorf("follow-ups = %v, want the started one and the new procedure's", got)
		}
	})

	// Verification 6, finding 1: the change of procedure must not destroy a follow-up the patient
	// has already been asked for and ask them again. The seed's own hip and knee plans both ask
	// EQ-5D-5L at 180 days, so correcting hip → knee inside the window does exactly this: the
	// delete used to take every open row, losing opened_at and told_at and sending a second text
	// and email for the same questionnaire days later.
	t.Run("a follow-up the patient has been asked for stays when the new plan asks the same line", func(t *testing.T) {
		same := w.procedureWith(t, `[{"instrument":"eq5d5l","at":"after_discharge","days":7,"window":3}]`)
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		runJobs(t, w.anon, w.at24(7)) // both open, and the patient is texted and emailed
		var was followupRow
		for _, f := range w.followups(t, e.ID) {
			if f.Proms == "eq5d5l" {
				was = f
			}
		}
		if was.OpenedAt == nil || was.ToldAt == nil {
			t.Fatalf("%+v: want the patient asked for it before the change", was)
		}
		sent := func() int { return len(w.anon.Messages.To(w.mobile)) + len(w.anon.Messages.To(w.email)) }
		before := sent()
		w.changeProcedure(t, w.cara, w.a, e.ID, same)
		fs := w.followups(t, e.ID)
		if !slices.Equal(followupKeys(fs), []string{"eq5d5l"}) {
			t.Fatalf("follow-ups = %+v, want the asked-for one the new plan still asks for", fs)
		}
		if fs[0].ID != was.ID {
			t.Errorf("follow-up id %s, want %s: the one the patient was asked for was replaced", fs[0].ID, was.ID)
		}
		if fs[0].OpenedAt == nil || !fs[0].OpenedAt.Equal(*was.OpenedAt) || fs[0].ToldAt == nil || !fs[0].ToldAt.Equal(*was.ToldAt) {
			t.Errorf("%+v: want the record that the patient was asked kept (%+v)", fs[0], was)
		}
		if !fs[0].DueAt.Equal(was.DueAt) || !fs[0].ClosesAt.Equal(was.ClosesAt) {
			t.Errorf("%+v: want the window the patient was given kept", fs[0])
		}
		runJobs(t, w.anon, w.at24(7).Add(time.Hour))
		if got := sent() - before; got != 0 {
			t.Errorf("%d more messages: the patient was asked again for the same questionnaire: %+v", got, w.anon.Messages.Sent())
		}
		n := w.notes(t, e.ID)
		if !hasNote(n, "PROMs follow-up removed with the change of procedure") {
			t.Errorf("notes = %q: want the one the new plan drops said", n)
		}
		if hasNote(n, "PROMs follow-up scheduled: 7 days after discharge") {
			t.Errorf("notes = %q: nothing was scheduled, so nothing may say it was", n)
		}
	})
	t.Run("a procedure with no follow-up lines, or none at all: they go, the job ends, and it's noted", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.discharge(t, w.cara, w.a, e)
		w.changeProcedure(t, w.cara, w.a, e.ID, uuid.Nil)
		if fs := w.followups(t, e.ID); len(fs) != 0 {
			t.Errorf("follow-ups = %+v, want none: the episode has no procedure now", fs)
		}
		if w.openJobs(t, e.ID) != 0 {
			t.Error("nothing left to follow up: want the job finished")
		}
		if n := w.notes(t, e.ID); !hasNote(n, "2 PROMs follow-ups removed with the change of procedure") {
			t.Errorf("notes = %q", n)
		}
	})

	t.Run("before the discharge nothing is scheduled: the forms are made at discharge", func(t *testing.T) {
		e := w.admitted(t, w.cara, w.a, w.quick)
		w.changeProcedure(t, w.cara, w.a, e.ID, knee)
		if fs := w.followups(t, e.ID); len(fs) != 0 {
			t.Errorf("follow-ups = %+v, want none before the discharge", fs)
		}
		if w.openJobs(t, e.ID) != 0 {
			t.Error("want no follow-up job before the discharge")
		}
		w.discharge(t, w.cara, w.a, e)
		if got := followupKeys(w.followups(t, e.ID)); !slices.Equal(got, []string{"oxfordknee"}) {
			t.Errorf("follow-ups = %v, want the new procedure's", got)
		}
	})
}

// Verification 3, finding 3: the auto-archive closes an episode's open follow-ups, as a super
// clinician's Archive does. The discharge rule waits for them (ArchiveFacts.PromsOpen), but the
// "months without activity" rule covers a cancelled episode and doesn't, so without this the
// episode was archived with its follow-ups still open and no reason recorded.
func TestAutoArchiveClosesTheFollowups(t *testing.T) {
	t.Parallel()
	w := newFollowupWorld(t)
	e := w.admitted(t, w.cara, w.a, w.quick)
	w.discharge(t, w.cara, w.a, e)
	// The state an episode cancelled with follow-ups still waiting leaves behind: nothing will ever
	// be asked for (the job leaves cancelled episodes out), and only the auto-archive comes next.
	if _, err := w.db.Exec(t.Context(), `UPDATE episodes SET status = 'cancelled', cancel_reason = 'patient_withdrew',
		last_activity_at = now() - interval '13 months' WHERE id = $1`, e.ID); err != nil {
		t.Fatal(err)
	}
	runJobs(t, w.anon, time.Now().UTC())
	var status string
	if err := w.db.QueryRow(t.Context(), `SELECT status FROM episodes WHERE id = $1`, e.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != episode.Archived {
		t.Fatalf("status %s, want it auto-archived after months without activity", status)
	}
	for _, f := range w.followups(t, e.ID) {
		if f.Status != proms.FormClosed || f.ClosedReason == nil || *f.ClosedReason != proms.ReasonArchived {
			t.Errorf("%+v: want closed because the episode was archived", f)
		}
	}
	if w.openJobs(t, e.ID) != 0 {
		t.Error("want the follow-up job stopped")
	}
	if n := w.notes(t, e.ID); !hasNote(n, "2 PROMs follow-ups closed: "+proms.ReasonArchived) {
		t.Errorf("notes = %q", n)
	}
}
