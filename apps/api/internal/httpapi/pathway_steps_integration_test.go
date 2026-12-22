//go:build integration

package httpapi_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// The care-pathway timeline on an episode (session S60; PB-741): the steps are copied when the
// episode is made and scheduled from its own anchor dates — listing, the POA date, the planned
// operation and discharge (answers 3). A step whose anchor date isn't known yet waits; when the
// date is set, or moves, the steps that aren't done move with it.
//
// The schedule itself is internal/pathway and internal/proms, unit-tested; these check the writes.

// timelineWorld is the follow-up world with a pathway that uses every anchor and every kind.
type timelineWorld struct {
	*followupWorld
	video uuid.UUID
}

func newTimelineWorld(t *testing.T) *timelineWorld {
	t.Helper()
	w := &timelineWorld{followupWorld: newFollowupWorld(t)}
	w.video = w.fx.ContentItem(t, w.a.Org, "Getting fit for surgery "+uuid.NewString()[:6])
	return w
}

// procedureOn is a procedure of the trust on a pathway with these steps.
func (w *timelineWorld) procedureOn(t *testing.T, steps string) uuid.UUID {
	t.Helper()
	return w.procedureWith(t, steps)
}

// patientClient is the episode's patient, signed in on its link.
func (w *timelineWorld) patientClient(t *testing.T, e apitest.Episode) *apitest.Client {
	t.Helper()
	link := w.fx.InviteLink(t, apitest.Episode{ID: e.ID, PatientID: w.patient})
	return w.anon.AsPatient(t, link, w.dateOfBirth)
}

// episodeOn makes an episode at A1 on the procedure, with the dates given ("" for none), through
// the real route, and returns it.
func (w *timelineWorld) episodeOn(t *testing.T, procedure uuid.UUID, planned, poa string) apitest.Episode {
	t.Helper()
	body := map[string]any{"patientId": w.patient, "versionId": w.hq.VersionID, "procedureId": procedure,
		"plannedDate": planned, "poaDate": poa}
	r := w.cara.Do("POST", at(w.a, "/episodes"), body)
	r.Want(t, http.StatusCreated)
	var made struct{ ID uuid.UUID }
	r.Decode(t, &made)
	var formID uuid.UUID
	w.db.QueryRow(t.Context(), `SELECT id FROM episode_forms WHERE episode_id = $1 AND kind = 'hq'`, made.ID).Scan(&formID)
	return apitest.Episode{ID: made.ID, FormID: formID}
}

// setDates changes the episode's planned and POA dates through the episode PATCH ("" clears one).
func (w *timelineWorld) setDates(t *testing.T, e apitest.Episode, planned, poa string) {
	t.Helper()
	w.cara.Do("PATCH", at(w.a, "/episodes/"+e.ID.String()), map[string]any{"plannedDate": planned, "poaDate": poa,
		"revision": w.revisionOf(t, e.ID)}).Want(t, http.StatusNoContent)
}

// scheduled are the episode's scheduled questionnaire forms at every anchor, earliest first.
type scheduledRow struct {
	Proms, Anchor string
	Days          int32
	Status        string
	DueAt         time.Time
}

func (w *timelineWorld) scheduled(t *testing.T, e uuid.UUID) []scheduledRow {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT proms, proms_at, proms_days, status, due_at FROM episode_forms
		WHERE episode_id = $1 AND kind = 'proms' AND proms_at <> 'baseline' ORDER BY due_at, proms`, e)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := []scheduledRow{}
	for rows.Next() {
		var r scheduledRow
		if err := rows.Scan(&r.Proms, &r.Anchor, &r.Days, &r.Status, &r.DueAt); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

// infoItems are the episode's Information items, with the day each is shown from ("" for at once).
func (w *timelineWorld) infoItems(t *testing.T, e uuid.UUID) map[string]string {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT c.title, coalesce(i.shown_from::text, '') FROM episode_info_items i
		JOIN content_items c ON c.id = i.content_item_id WHERE i.episode_id = $1`, e)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var title, from string
		if err := rows.Scan(&title, &from); err != nil {
			t.Fatal(err)
		}
		out[title] = from
	}
	return out
}

// tasksOf are the episode's tasks made by a pathway step: the title and its team.
func (w *timelineWorld) stepTasks(t *testing.T, e uuid.UUID) []string {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT title || ' (' || team || ')' FROM tasks
		WHERE episode_id = $1 AND created_by_step IS NOT NULL ORDER BY created_at`, e)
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

// day is n days from today, as the hospital's own date.
func day(n int) string { return time.Now().UTC().AddDate(0, 0, n).Format(time.DateOnly) }

// midday is noon on that same day, whatever the time now: "now + n days + 12 hours" is the day
// after once it's past noon, so these tests passed only in the morning (22 Dec, the pipeline).
func midday(n int) time.Time {
	y, m, d := time.Now().UTC().AddDate(0, 0, n).Date()
	return time.Date(y, m, d, 12, 0, 0, 0, time.UTC)
}

// A questionnaire counted from the planned operation date is made when the episode is, and the
// job opens it on its own day — not months after discharge (S60 answers 3).
func TestStepBeforeTheOperation(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, `[{"kind":"form","anchor":"operation","days":-14,"window":14,"instrument":"eq5d5l"}]`)
	e := w.episodeOn(t, proc, day(20), "")

	got := w.scheduled(t, e.ID)
	if len(got) != 1 || got[0].Anchor != "operation" || got[0].Days != -14 || got[0].Status != "open" {
		t.Fatalf("scheduled = %+v", got)
	}
	if want := time.Now().UTC().AddDate(0, 0, 6).Format(time.DateOnly); got[0].DueAt.Format(time.DateOnly) != want {
		t.Errorf("due %s, want %s (14 days before the operation)", got[0].DueAt.Format(time.DateOnly), want)
	}
	if n := w.openJobs(t, e.ID); n != 1 {
		t.Errorf("%d pathway jobs, want 1", n)
	}
	if note := strings.Join(w.notes(t, e.ID), " | "); !strings.Contains(note, "14 days before the operation") {
		t.Errorf("notes = %s", note)
	}
	// Not due yet: the job leaves it closed, and the patient can't see it.
	runJobs(t, w.anon, time.Now().UTC())
	if got := w.scheduled(t, e.ID); got[0].Status != "open" {
		t.Errorf("status %s before its day", got[0].Status)
	}
	var opened *time.Time
	w.db.QueryRow(t.Context(), `SELECT opened_at FROM episode_forms WHERE episode_id = $1 AND proms_at = 'operation'`, e.ID).Scan(&opened)
	if opened != nil {
		t.Errorf("opened %v before its day", opened)
	}
	// On its day it opens and the patient is asked.
	runJobs(t, w.anon, midday(6))
	w.db.QueryRow(t.Context(), `SELECT opened_at FROM episode_forms WHERE episode_id = $1 AND proms_at = 'operation'`, e.ID).Scan(&opened)
	if opened == nil {
		t.Fatal("it didn't open on its day")
	}
	msgs := w.anon.Messages.To(w.mobile)
	if len(msgs) == 0 {
		t.Fatal("the patient wasn't asked")
	}
	// Nothing in the message may say the patient has had their operation: this one is asked a
	// fortnight before it (test report 1, F2), and what it tells them to choose must exist (F3).
	for _, m := range msgs {
		if strings.Contains(strings.ToLower(m.Body), "since your operation") {
			t.Errorf("the message says %q before the operation", m.Body)
		}
	}
	// Their home offers the stop, although this episode has no follow-up after discharge, and it
	// works: without it they were told to press a button that wasn't there (F3).
	pat := w.patientClient(t, e)
	r := pat.Do("GET", "/api/p/home", nil)
	r.Want(t, http.StatusOK)
	var home struct {
		Episodes []struct {
			ID             uuid.UUID
			PromsFollowUps bool
			PromsStoppable bool
			Proms          []struct{ At string }
		}
	}
	r.Decode(t, &home)
	found := false
	for _, ep := range home.Episodes {
		if ep.ID != e.ID {
			continue
		}
		found = true
		if !ep.PromsStoppable || ep.PromsFollowUps {
			t.Errorf("home episode = %+v, want stoppable with no follow-up after discharge", ep)
		}
		if len(ep.Proms) != 1 || ep.Proms[0].At != "operation" {
			t.Errorf("home questionnaires = %+v", ep.Proms)
		}
	}
	if !found {
		t.Fatalf("the episode isn't on the home: %+v", home.Episodes)
	}
	pat.Do("POST", "/api/p/episodes/"+e.ID.String()+"/proms/opt-out", nil).Want(t, http.StatusNoContent)
	if got := w.scheduled(t, e.ID); len(got) != 1 || got[0].Status != "opted_out" {
		t.Errorf("after the patient stopped them: %+v", got)
	}
}

// Moving the operation date moves the steps that aren't done; clearing it makes them wait, and
// setting it again schedules them afresh (S60 answers 3).
func TestMovingTheOperationDateMovesTheSteps(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, `[{"kind":"form","anchor":"operation","days":-14,"window":14,"instrument":"eq5d5l"}]`)
	e := w.episodeOn(t, proc, day(20), "")
	first := w.scheduled(t, e.ID)[0].DueAt

	w.setDates(t, e, day(40), "")
	moved := w.scheduled(t, e.ID)
	if len(moved) != 1 || !moved[0].DueAt.After(first) {
		t.Fatalf("due %v, was %v", moved, first)
	}
	if want := time.Now().UTC().AddDate(0, 0, 26).Format(time.DateOnly); moved[0].DueAt.Format(time.DateOnly) != want {
		t.Errorf("due %s, want %s", moved[0].DueAt.Format(time.DateOnly), want)
	}
	// Clearing it: nothing is scheduled, because the step has no date to count from.
	w.setDates(t, e, "", "")
	if got := w.scheduled(t, e.ID); len(got) != 0 {
		t.Errorf("with no operation date: %+v", got)
	}
	// Setting it again schedules it, and the episode's own steps still hold the step.
	w.setDates(t, e, day(30), "")
	if got := w.scheduled(t, e.ID); len(got) != 1 {
		t.Fatalf("after the date came back: %+v", got)
	}
	// A step the patient has already been asked for stays where it is.
	runJobs(t, w.anon, midday(16))
	asked := w.scheduled(t, e.ID)[0].DueAt
	w.setDates(t, e, day(60), "")
	if after := w.scheduled(t, e.ID); len(after) != 1 || !after[0].DueAt.Equal(asked) {
		t.Errorf("a step already asked for moved: %+v, was %v", after, asked)
	}
	// And the Pathway panel says that day, not the one the new operation date would give it, so the
	// step and the form under it don't read as two different dates (test report 1, F8).
	r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()+"/proms"), nil)
	r.Want(t, http.StatusOK)
	var panel struct {
		Steps []struct{ Day *string }
	}
	r.Decode(t, &panel)
	if len(panel.Steps) != 1 || panel.Steps[0].Day == nil || *panel.Steps[0].Day != asked.Format(time.DateOnly) {
		t.Errorf("panel step day = %+v, want %s", panel.Steps, asked.Format(time.DateOnly))
	}
}

// A step whose anchor date isn't known yet waits: nothing is written, and the Pathway panel says
// so from the episode's own steps (S60 answers 3).
func TestAStepWaitsForADateNotKnownYet(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, fmt.Sprintf(`[{"kind":"form","anchor":"poa","days":-7,"window":7,"instrument":"eq5d5l"},
		{"kind":"information","anchor":"operation","days":-7,"content":%q}]`, w.video))
	e := w.episodeOn(t, proc, "", "")

	if got := w.scheduled(t, e.ID); len(got) != 0 {
		t.Errorf("scheduled with no dates: %+v", got)
	}
	if got := w.infoItems(t, e.ID); len(got) != 0 {
		t.Errorf("information with no operation date: %v", got)
	}
	r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()+"/proms"), nil)
	r.Want(t, http.StatusOK)
	var panel struct {
		Steps []struct {
			Kind, Anchor string
			Day          *string
		}
	}
	r.Decode(t, &panel)
	if len(panel.Steps) != 2 {
		t.Fatalf("panel steps = %+v", panel.Steps)
	}
	for _, s := range panel.Steps {
		if s.Day != nil {
			t.Errorf("%s at %s has a day (%s) with no anchor date", s.Kind, s.Anchor, *s.Day)
		}
	}
	// The POA date arrives: its step is scheduled, the operation's still waits.
	w.setDates(t, e, "", day(10))
	if got := w.scheduled(t, e.ID); len(got) != 1 || got[0].Anchor != "poa" {
		t.Fatalf("after the POA date: %+v", got)
	}
	if got := w.infoItems(t, e.ID); len(got) != 0 {
		t.Errorf("information still waits for the operation date: %v", got)
	}
}

// An information step's item appears on the patient's home on its day and not before, quietly:
// no text and no email (S60 answers 4). Staff see the day it is shown from.
func TestInformationStepShowsOnItsDay(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, fmt.Sprintf(`[{"kind":"information","anchor":"operation","days":-7,"content":%q}]`, w.video))
	e := w.episodeOn(t, proc, day(20), "")
	texts := len(w.anon.Messages.To(w.mobile))

	items := w.infoItems(t, e.ID)
	if len(items) != 1 {
		t.Fatalf("items = %v", items)
	}
	var from string
	for _, f := range items {
		from = f
	}
	if want := day(13); from != want {
		t.Errorf("shown from %s, want %s", from, want)
	}
	if len(w.anon.Messages.To(w.mobile)) != texts {
		t.Error("an information step texted the patient")
	}
	// The patient doesn't see it yet.
	pat := w.patientClient(t, e)
	if got := patientInfoTitles(t, pat, e.ID); len(got) != 0 {
		t.Errorf("the patient sees %v before its day", got)
	}
	// Staff do, with the day.
	r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()+"/information"), nil)
	r.Want(t, http.StatusOK)
	var staff struct {
		Items []struct {
			Title     string
			ShownFrom *string
		}
	}
	r.Decode(t, &staff)
	if len(staff.Items) != 1 || staff.Items[0].ShownFrom == nil || *staff.Items[0].ShownFrom != day(13) {
		t.Fatalf("staff see %+v", staff.Items)
	}
	// Bring the operation forward so its day has come: now the patient sees it.
	w.setDates(t, e, day(3), "")
	if got := patientInfoTitles(t, pat, e.ID); len(got) != 1 {
		t.Errorf("the patient sees %v on its day", got)
	}
}

// An information item a clinician takes off the episode stays off: the step goes from the episode's
// own copy of the steps, so a later change of date doesn't bring it back (S36's Remove, S60).
func TestRemovedInformationStaysRemoved(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, fmt.Sprintf(`[{"kind":"information","anchor":"operation","days":-7,"content":%q}]`, w.video))
	e := w.episodeOn(t, proc, day(20), "")
	if got := w.infoItems(t, e.ID); len(got) != 1 {
		t.Fatalf("items = %v", got)
	}
	w.cara.Do("DELETE", at(w.a, "/episodes/"+e.ID.String()+"/information/"+w.video.String()), nil).Want(t, http.StatusNoContent)
	if got := w.infoItems(t, e.ID); len(got) != 0 {
		t.Fatalf("items after Remove = %v", got)
	}
	w.setDates(t, e, day(40), "")
	if got := w.infoItems(t, e.ID); len(got) != 0 {
		t.Errorf("a change of date brought it back: %v", got)
	}
	// The Pathway panel stops listing it too; the trust's pathway itself is untouched.
	r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()+"/proms"), nil)
	r.Want(t, http.StatusOK)
	var panel struct{ Steps []struct{ Kind string } }
	r.Decode(t, &panel)
	if len(panel.Steps) != 0 {
		t.Errorf("panel steps = %+v", panel.Steps)
	}
}

// A task step makes one task for its team on its day, and never a second one (S60).
func TestTaskStepMakesOneTask(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, `[{"kind":"task","anchor":"discharge","days":2,"team":"nurse","title":"Ring the patient"}]`)
	e := w.admitted(t, w.cara, w.a, proc)

	if got := w.stepTasks(t, e.ID); len(got) != 0 {
		t.Fatalf("a task before the discharge: %v", got)
	}
	w.discharge(t, w.cara, w.a, e) // two days ago, so the step is due today
	if got := w.stepTasks(t, e.ID); len(got) != 0 {
		t.Errorf("the discharge made the task itself: %v", got)
	}
	// at24 is past proms.SendHour at the hospital, so the step's day has really come wherever the
	// machine running the tests is (S58 test report 8).
	runJobs(t, w.anon, w.at24(2))
	if got := w.stepTasks(t, e.ID); !slices.Equal(got, []string{"Ring the patient (nurse)"}) {
		t.Fatalf("tasks = %v", got)
	}
	if note := strings.Join(w.notes(t, e.ID), " | "); !strings.Contains(note, "Task added from the pathway (2 days after discharge): Ring the patient") {
		t.Errorf("notes = %s", note)
	}
	// The Tasks panel names the pathway, not a person and not a rule (S61 test report 1, F3: it
	// read "Added by rule:" with nothing after it).
	var tasks []struct {
		CreatedByName, CreatedByRule *string
		FromProms, FromStep          bool
	}
	r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()+"/tasks"), nil)
	r.Want(t, http.StatusOK)
	r.Decode(t, &tasks)
	if len(tasks) != 1 || tasks[0].CreatedByName != nil || tasks[0].CreatedByRule != nil || tasks[0].FromProms || !tasks[0].FromStep {
		t.Errorf("the task = %+v, want one from the pathway's own step", tasks)
	}
	// Another run makes nothing more.
	runJobs(t, w.anon, w.at24(2).Add(time.Hour))
	if got := w.stepTasks(t, e.ID); len(got) != 1 {
		t.Errorf("tasks after a second run = %v", got)
	}
	// Undoing the discharge leaves the task (it is the hospital's own work, already created).
	w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/undo"),
		map[string]any{"reason": "wrong discharge date", "revision": w.revisionOf(t, e.ID)}).Want(t, http.StatusNoContent)
	if got := w.stepTasks(t, e.ID); len(got) != 1 {
		t.Errorf("tasks after the undo = %v", got)
	}
}

// The patient's opt-out stops the questionnaires only: an information step still appears and a
// task step still comes (S60 answers 5).
func TestOptOutStopsTheQuestionnairesOnly(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, fmt.Sprintf(`[{"kind":"form","anchor":"discharge","days":2,"window":14,"instrument":"eq5d5l"},
		{"kind":"information","anchor":"discharge","days":1,"content":%q},
		{"kind":"task","anchor":"discharge","days":2,"team":"nurse","title":"Ring the patient"}]`, w.video))
	e := w.admitted(t, w.cara, w.a, proc)
	w.discharge(t, w.cara, w.a, e)
	pat := w.patientClient(t, e)
	pat.Do("POST", "/api/p/episodes/"+e.ID.String()+"/proms/opt-out", nil).Want(t, http.StatusNoContent)

	if got := w.scheduled(t, e.ID); len(got) != 1 || got[0].Status != "opted_out" {
		t.Errorf("the questionnaire = %+v, want opted out", got)
	}
	if got := w.infoItems(t, e.ID); len(got) != 1 {
		t.Errorf("the information went with the opt-out: %v", got)
	}
	runJobs(t, w.anon, w.at24(2))
	if got := w.stepTasks(t, e.ID); !slices.Equal(got, []string{"Ring the patient (nurse)"}) {
		t.Errorf("the task went with the opt-out: %v", got)
	}
	if got := patientInfoTitles(t, pat, e.ID); len(got) != 1 {
		t.Errorf("the patient sees %v, want the video still", got)
	}
}

// patientInfoTitles are the Information titles the patient sees for an episode.
func patientInfoTitles(t *testing.T, c *apitest.Client, e uuid.UUID) []string {
	t.Helper()
	r := c.Do("GET", "/api/p/episodes/"+e.String()+"/information", nil)
	r.Want(t, http.StatusOK)
	var got struct {
		Items []struct{ Title string }
	}
	r.Decode(t, &got)
	out := []string{}
	for _, i := range got.Items {
		out = append(out, i.Title)
	}
	return out
}

// admittedWithDates is an episode on the procedure with a planned operation date, Admitted with
// its HQ sent, ready to be discharged through the real route (as followupWorld.admitted is, but
// with dates, so the pathway's steps before the operation are scheduled too).
func (w *timelineWorld) admittedWithDates(t *testing.T, procedure uuid.UUID, planned string) apitest.Episode {
	t.Helper()
	e := w.episodeOn(t, procedure, planned, "")
	e.PatientID, e.DateOfBirth = w.patient, w.dateOfBirth
	if _, err := w.db.Exec(t.Context(), `UPDATE episodes SET status = 'admitted', admitted_at = now() - interval '2 days' WHERE id = $1`, e.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := w.db.Exec(t.Context(), `UPDATE episode_forms SET status = 'submitted', submitted_at = now() WHERE id = $1`, e.FormID); err != nil {
		t.Fatal(err)
	}
	return e
}

// A discharge schedules its own steps and leaves the earlier ones exactly as they are (test report
// 1, F4 and F5): a questionnaire before the operation that the patient was never asked for is
// already over, and nothing about the operation moved, so it stays Missed and the discharge's
// General notes line counts only the follow-ups it really scheduled.
func TestADischargeLeavesTheEarlierQuestionnairesAlone(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, `[{"kind":"form","anchor":"operation","days":-14,"window":14,"instrument":"eq5d5l"},
		{"kind":"form","anchor":"discharge","days":180,"window":28,"instrument":"oxfordhip"},
		{"kind":"form","anchor":"discharge","days":180,"window":28,"instrument":"oxfordknee"}]`)
	// The operation was two days ago, so the questionnaire 14 days before it closed 2 days ago: the
	// job marks it Missed, nobody having been asked for it.
	e := w.admittedWithDates(t, proc, day(-2))
	runJobs(t, w.anon, time.Now().UTC())
	missed := w.scheduled(t, e.ID)
	if len(missed) != 1 || missed[0].Status != "missed" {
		t.Fatalf("before the discharge = %+v, want one missed", missed)
	}
	missedNotes := len(w.notes(t, e.ID))

	w.discharge(t, w.cara, w.a, e)

	after := w.scheduled(t, e.ID)
	if len(after) != 3 {
		t.Fatalf("after the discharge = %+v, want three", after)
	}
	for _, f := range after {
		if f.Anchor == "operation" && (f.Status != "missed" || !f.DueAt.Equal(missed[0].DueAt)) {
			t.Errorf("the questionnaire before the operation was revived: %+v", f)
		}
	}
	notes := w.notes(t, e.ID)[missedNotes:]
	if !hasNote(notes, "2 PROMs follow-ups scheduled: 180 days after discharge") {
		t.Errorf("the discharge's notes = %v", notes)
	}
	for _, n := range notes {
		if strings.Contains(n, "removed") || strings.Contains(n, "3 questionnaires") {
			t.Errorf("the discharge's note says %q", n)
		}
	}
	// The job has nothing more to do with the one before the operation: it is not marked again.
	runJobs(t, w.anon, time.Now().UTC().Add(time.Hour))
	again := w.notes(t, e.ID)
	if n := strings.Count(strings.Join(again, " | "), "the window closed before the patient could be asked"); n != 1 {
		t.Errorf("%d missed notes, want 1: %v", n, again)
	}
}

// Clearing the operation date takes its questionnaire off the episode, and says so in the words of
// a questionnaire, not of a PROMs follow-up (test report 1, F7).
func TestClearingTheOperationDateSaysQuestionnaire(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, `[{"kind":"form","anchor":"operation","days":-14,"window":14,"instrument":"eq5d5l"}]`)
	e := w.episodeOn(t, proc, day(20), "")
	before := len(w.notes(t, e.ID))

	w.setDates(t, e, "", "")

	notes := w.notes(t, e.ID)[before:]
	if !hasNote(notes, "Questionnaire removed with the change of dates") {
		t.Errorf("notes = %v", notes)
	}
	if hasNote(notes, "PROMs follow-up removed") {
		t.Errorf("a questionnaire before the operation is called a PROMs follow-up: %v", notes)
	}
}
