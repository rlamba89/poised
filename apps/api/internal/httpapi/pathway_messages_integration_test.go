//go:build integration

package httpapi_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// The care pathway's messages, the HQ on the timeline, the missed-questionnaire flag and the
// pathway's own switch (session S61; PB-741).
//
//   - answers 1: a pathway may hold one "Send the HQ" step. With one, the episode is made with no
//     invite; the job sends it on the step's day, and staff have **Send invite now**. S16's
//     reminders and "not responding" still count from the invite that went.
//   - answers 2: a message step carries its own text and email, sent on its day at the hospital.
//   - answers 4: a questionnaire before the operation may raise one amber flag when its window
//     closes unanswered.
//   - answers 5: feature.pathways. Off, nothing but the questionnaires runs.

const hqStep = `{"kind":"hq","anchor":"operation","days":-42}`

// messageStep is a message step's JSON at days from the operation.
func messageStep(days int) string {
	return fmt.Sprintf(`{"kind":"message","anchor":"operation","days":%d,
		"sms":"Hello {{firstName}}, {{hospital}} has a short video for you: {{link}}",
		"subject":"{{hospital}}: getting ready",
		"email":"Hello {{firstName}},\n\n{{hospital}} has a short video for you: {{link}}"}`, days)
}

// invitedAt is when the episode's first invite reached the patient, or nil.
func (w *timelineWorld) invitedAt(t *testing.T, e uuid.UUID) *time.Time {
	t.Helper()
	var at *time.Time
	if err := w.db.QueryRow(t.Context(), `SELECT invited_at FROM episodes WHERE id = $1`, e).Scan(&at); err != nil {
		t.Fatal(err)
	}
	return at
}

// stepMessages are the episode's step message rows: the step and whether it went.
func (w *timelineWorld) stepMessages(t *testing.T, e uuid.UUID) map[uuid.UUID]bool {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT step, sent FROM episode_step_messages WHERE episode_id = $1`, e)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[uuid.UUID]bool{}
	for rows.Next() {
		var id uuid.UUID
		var sent bool
		if err := rows.Scan(&id, &sent); err != nil {
			t.Fatal(err)
		}
		out[id] = sent
	}
	return out
}

// sent counts the episode's recorded messages by kind and channel ("invite/sms"), which is what
// the pathway's own sends can be told apart by: a run "as of" a future day also sends S16's
// reminders, because the invite that has just gone is stamped with the server's own clock.
func (w *timelineWorld) sent(t *testing.T, e uuid.UUID) map[string]int {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT kind || '/' || channel, count(*) FROM episode_messages
		WHERE episode_id = $1 GROUP BY 1`, e)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var key string
		var n int
		if err := rows.Scan(&key, &n); err != nil {
			t.Fatal(err)
		}
		out[key] = n
	}
	return out
}

// standingFlags are the episode's standing flags: the name and whether it came from a pathway step.
func (w *timelineWorld) standingFlags(t *testing.T, e uuid.UUID) map[string]bool {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT name, pathway_step IS NOT NULL FROM episode_flags
		WHERE episode_id = $1 AND cleared_at IS NULL`, e)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var name string
		var fromStep bool
		if err := rows.Scan(&name, &fromStep); err != nil {
			t.Fatal(err)
		}
		out[name] = fromStep
	}
	return out
}

// panelOf is the episode's Pathway card.
type panelView struct {
	PathwayOn, PromsOn bool
	Steps              []struct {
		ID                        uuid.UUID
		Kind, Anchor              string
		Days                      int
		Day                       *string
		Subject, SMS, Title       string
		SentOn                    *string
		Done, NotSent, NotAllowed bool
	}
}

func (w *timelineWorld) panelOf(t *testing.T, c *apitest.Client, h apitest.Hospital, e uuid.UUID) panelView {
	t.Helper()
	r := c.Do("GET", at(h, "/episodes/"+e.String()+"/proms"), nil)
	r.Want(t, http.StatusOK)
	var got panelView
	r.Decode(t, &got)
	return got
}

// --- The HQ step (answers 1) ---

// An episode on a pathway with a "Send the HQ" step 42 days before the operation is made with no
// invite; the job sends it on the step's day, and the reminders count from then.
func TestTheHQStepSendsTheInviteOnItsDay(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, "["+hqStep+"]")
	e := w.episodeOn(t, proc, day(50), "") // the step falls in 8 days
	var before int
	w.db.QueryRow(t.Context(), `SELECT count(*) FROM jobs WHERE episode_id = $1 AND kind = 'followup'`, e.ID).Scan(&before)
	if before != 0 {
		t.Errorf("%d follow-up jobs while the invite waits, want none", before)
	}

	if at := w.invitedAt(t, e.ID); at != nil {
		t.Fatalf("the invite went at once: %v", at)
	}
	if len(w.anon.Messages.To(w.mobile)) != 0 {
		t.Errorf("a message went: %+v", w.anon.Messages.To(w.mobile))
	}
	if notes := strings.Join(w.notes(t, e.ID), " | "); !strings.Contains(notes, "The invite will be sent by the care pathway, 42 days before the operation.") {
		t.Errorf("notes = %s", notes)
	}
	// The episode page says when it goes, and offers Send invite now.
	r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()), nil)
	r.Want(t, http.StatusOK)
	var page struct {
		InviteStep *struct {
			Day         *string
			When, Waits string
		}
	}
	r.Decode(t, &page)
	if page.InviteStep == nil || page.InviteStep.Day == nil || *page.InviteStep.Day != day(8) {
		t.Fatalf("inviteStep = %+v, want the day in 8 days (%s)", page.InviteStep, day(8))
	}
	if page.InviteStep.When != "42 days before the operation" || page.InviteStep.Waits != "" {
		t.Errorf("inviteStep = %+v", page.InviteStep)
	}
	// Before its day, nothing goes.
	runJobs(t, w.anon, time.Now().UTC())
	if at := w.invitedAt(t, e.ID); at != nil {
		t.Fatalf("the invite went before its day: %v", at)
	}
	// On its day the invite goes, by text and email, and the follow-up starts from then.
	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 8).Add(12*time.Hour))
	invited := w.invitedAt(t, e.ID)
	if invited == nil {
		t.Fatal("the invite didn't go on its day")
	}
	if got := w.sent(t, e.ID); got["invite/sms"] != 1 || got["invite/email"] != 1 {
		t.Errorf("messages = %v, want one invite by text and one by email", got)
	}
	if notes := strings.Join(w.notes(t, e.ID), " | "); !strings.Contains(notes, "Invite sent by the care pathway") {
		t.Errorf("notes = %s", notes)
	}
	// S16's reminders count from the invite that went: the episode gets its follow-up job only when
	// one reaches the patient (jobs.StartFollowup), and it had none while the invite waited.
	_ = invited
	var followups int
	w.db.QueryRow(t.Context(), `SELECT count(*) FROM jobs WHERE episode_id = $1 AND kind = 'followup'`, e.ID).Scan(&followups)
	if followups != 1 {
		t.Errorf("%d follow-up jobs after the invite, want 1", followups)
	}
	// It is never sent twice, however often the job runs.
	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 9).Add(12*time.Hour))
	if got := w.sent(t, e.ID); got["invite/sms"] != 1 {
		t.Errorf("messages after another run = %v, want one invite by text", got)
	}
}

// With no operation date the invite waits; setting the date schedules it, and a date already past
// sends it at once.
func TestTheHQStepWaitsForTheOperationDate(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, "["+hqStep+"]")
	e := w.episodeOn(t, proc, "", "")

	if at := w.invitedAt(t, e.ID); at != nil {
		t.Fatalf("the invite went with no operation date: %v", at)
	}
	if notes := strings.Join(w.notes(t, e.ID), " | "); !strings.Contains(notes, "Waits for the operation date") {
		t.Errorf("notes = %s", notes)
	}
	r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()), nil)
	r.Want(t, http.StatusOK)
	var page struct {
		InviteStep *struct {
			Day   *string
			Waits string
		}
	}
	r.Decode(t, &page)
	if page.InviteStep == nil || page.InviteStep.Day != nil || page.InviteStep.Waits != "Waits for the operation date" {
		t.Fatalf("inviteStep = %+v", page.InviteStep)
	}
	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 30))
	if at := w.invitedAt(t, e.ID); at != nil {
		t.Fatalf("the invite went while it waited: %v", at)
	}
	// The operation date is set: the step is dated, and the job sends it on its day.
	w.setDates(t, e, day(50), "")
	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 8).Add(12*time.Hour))
	if w.invitedAt(t, e.ID) == nil {
		t.Error("the invite didn't go once the date was set")
	}
}

// An HQ step whose day has already passed sends the invite at once, when the episode is made, and
// the job never sends a second one.
func TestAnHQStepAlreadyPastInvitesAtOnce(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, `[{"kind":"hq","anchor":"operation","days":-42}]`)
	e := w.episodeOn(t, proc, day(10), "") // 42 days before it is in the past

	if w.invitedAt(t, e.ID) == nil {
		t.Fatal("the invite didn't go at once")
	}
	if got := w.sent(t, e.ID); got["invite/sms"] != 1 {
		t.Fatalf("messages = %v, want one invite by text", got)
	}
	runJobs(t, w.anon, time.Now().UTC().Add(time.Hour))
	if got := w.sent(t, e.ID); got["invite/sms"] != 1 {
		t.Errorf("messages after the job ran = %v, want one invite by text", got)
	}
}

// Moving the operation date moves a waiting invite; one that has gone stays.
func TestMovingTheOperationDateMovesAWaitingInvite(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, "["+hqStep+"]")
	e := w.episodeOn(t, proc, day(50), "")

	w.setDates(t, e, day(80), "")
	r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()), nil)
	r.Want(t, http.StatusOK)
	var page struct {
		InviteStep *struct{ Day *string }
	}
	r.Decode(t, &page)
	if page.InviteStep == nil || page.InviteStep.Day == nil || *page.InviteStep.Day != day(38) {
		t.Fatalf("inviteStep = %+v, want %s", page.InviteStep, day(38))
	}
	// Once it has gone, the step is done: the page stops offering it.
	w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/send-invite"), nil).Want(t, http.StatusOK)
	r = w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()), nil)
	r.Want(t, http.StatusOK)
	r.Decode(t, &page)
	if page.InviteStep != nil {
		t.Errorf("inviteStep = %+v after the invite went", page.InviteStep)
	}
}

// A change of procedure to one whose pathway has no HQ step sends the waiting invite at once.
func TestAChangeOfProcedureSendsAWaitingInvite(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	withHQ := w.procedureOn(t, "["+hqStep+"]")
	plain := w.procedureOn(t, `[]`)
	e := w.episodeOn(t, withHQ, day(50), "")
	if w.invitedAt(t, e.ID) != nil {
		t.Fatal("the invite went at once")
	}
	w.changeProcedure(t, w.cara, w.a, e.ID, plain)
	if w.invitedAt(t, e.ID) == nil {
		t.Error("the invite didn't go with the change of procedure")
	}
	if got := w.sent(t, e.ID); got["invite/sms"] != 1 {
		t.Errorf("messages = %v, want one invite by text", got)
	}
}

// Cancelling an episode stops a waiting invite for good.
func TestCancellingStopsAWaitingInvite(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, "["+hqStep+"]")
	e := w.episodeOn(t, proc, day(50), "")
	w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/cancel"),
		map[string]any{"reason": "patient_withdrew", "revision": w.revisionOf(t, e.ID)}).Want(t, http.StatusNoContent)

	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 8).Add(12*time.Hour))
	if at := w.invitedAt(t, e.ID); at != nil {
		t.Errorf("the invite went for a cancelled episode: %v", at)
	}
	w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/send-invite"), nil).Want(t, http.StatusConflict)
}

// The five cases for POST …/episodes/{eid}/send-invite.
func TestSendInviteNowCases(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, "["+hqStep+"]")
	e := w.episodeOn(t, proc, day(50), "")
	path := at(w.a, "/episodes/"+e.ID.String()+"/send-invite")

	t.Run("happy path", func(t *testing.T) {
		w.cara.Do("POST", path, nil).Want(t, http.StatusOK)
		if w.invitedAt(t, e.ID) == nil {
			t.Error("no invite")
		}
		if got := w.sent(t, e.ID); got["invite/sms"] != 1 {
			t.Errorf("messages = %v, want one invite by text", got)
		}
		// Once it has gone, it is Resend invite's job: this route refuses a second one.
		w.cara.Do("POST", path, nil).Want(t, http.StatusConflict)
		// And the job never sends another.
		runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 8).Add(12*time.Hour))
		if got := w.sent(t, e.ID); got["invite/sms"] != 1 {
			t.Errorf("messages after the job ran = %v, want one invite by text", got)
		}
	})
	t.Run("no sign-in", func(t *testing.T) {
		w.anon.Do("POST", path, nil).Want(t, http.StatusUnauthorized)
	})
	t.Run("another hospital's clinician", func(t *testing.T) {
		// Every clinician at the hospital may send it (A-5), so the refusal is another hospital's.
		w.val.Do("POST", path, nil).Want(t, http.StatusNotFound)
	})
	t.Run("another trust", func(t *testing.T) {
		bea := w.anon.LoginAs(t, w.fx.TrustUser(t, w.fx.Org(t), "super_clinician"))
		bea.Do("POST", path, nil).Want(t, http.StatusNotFound)
	})
	t.Run("an episode that isn't there", func(t *testing.T) {
		w.cara.Do("POST", at(w.a, "/episodes/"+uuid.NewString()+"/send-invite"), nil).Want(t, http.StatusNotFound)
	})
}

// The Pathway card says the day a step's message really went, not the day it was due (test report
// 1, F1): "Send invite now" sends today although the step's day is weeks away, and the job may run
// days after a message's own day — and the due day itself moves when the operation date is edited,
// so "sent <due day>" named a day that could be in the future and changed afterwards.
func TestThePanelSaysTheDayTheStepsMessageWent(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, "["+hqStep+","+messageStep(-14)+"]")
	e := w.episodeOn(t, proc, day(50), "") // the HQ step's day is in 8 days, the message's in 36
	today := day(0)

	// Staff send the invite now, weeks before the step's own day.
	w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/send-invite"), nil).Want(t, http.StatusOK)
	hq := w.panelOf(t, w.cara, w.a, e.ID).Steps[0]
	if hq.Kind != "hq" || !hq.Done || hq.SentOn == nil || *hq.SentOn != today {
		t.Errorf("the HQ step = %+v (day %v), want sent today (%s)", hq, hq.Day, today)
	}
	if hq.Day == nil || *hq.Day == today {
		t.Errorf("the HQ step's own day = %v, want a day of its own to tell it apart from today", hq.Day)
	}

	// The job runs two days after the message's own day: the card says the day it really went.
	late := time.Now().UTC().AddDate(0, 0, 38).Add(12 * time.Hour)
	runJobs(t, w.anon, late)
	msg := w.panelOf(t, w.cara, w.a, e.ID).Steps[1]
	if msg.Kind != "message" || !msg.Done {
		t.Fatalf("the message step = %+v, want it sent", msg)
	}
	if want := day(38); msg.SentOn == nil || *msg.SentOn != want {
		t.Errorf("the message step's sentOn = %v, want %s (the day the job sent it)", msg.SentOn, want)
	}
	if msg.Day == nil || *msg.Day != day(36) {
		t.Errorf("the message step's own day = %v, want %s", msg.Day, day(36))
	}
}

// An invite the pathway tried and couldn't send says so on the card, and is never tried again
// (answers 1: a message to a patient is never retried; staff have Resend invite). The step view
// used to read its claim rows into a map of step → *sent* and then ask `tried[step]`, which is the
// `sent` flag rather than "there is a row", so this never showed at all (test report 1, F1's
// rewrite).
func TestAnInviteThePathwayCouldNotSendSaysSo(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, "["+hqStep+"]")
	e := w.episodeOn(t, proc, day(44), "") // the HQ step's day is in 2 days
	// The record has nobody to write to, so the send reaches no one.
	if _, err := w.db.Exec(t.Context(), `UPDATE patients SET mobile = '', email = '' WHERE id = $1`, w.patient); err != nil {
		t.Fatal(err)
	}

	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 2).Add(12*time.Hour))
	if at := w.invitedAt(t, e.ID); at != nil {
		t.Errorf("invited_at = %v, want none: nothing reached the patient", at)
	}
	step := w.panelOf(t, w.cara, w.a, e.ID).Steps[0]
	if step.Done || !step.NotSent {
		t.Errorf("the HQ step = %+v, want not sent", step)
	}
	// And the job never tries again.
	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 3).Add(12*time.Hour))
	if got := w.sent(t, e.ID); got["invite/sms"] != 0 {
		t.Errorf("messages after another run = %v, want none", got)
	}
}

// --- Message steps (answers 2) ---

// A message step goes once on its day, in the pathway's own words, by text and email.
func TestAMessageStepGoesOnceOnItsDay(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, "["+messageStep(-14)+"]")
	e := w.episodeOn(t, proc, day(20), "") // the message falls in 6 days

	runJobs(t, w.anon, time.Now().UTC())
	if got := w.sent(t, e.ID); got["pathway/sms"] != 0 {
		t.Fatalf("messages before its day = %v, want no pathway message", got)
	}
	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 6).Add(12*time.Hour))
	if got := w.sent(t, e.ID); got["pathway/sms"] != 1 || got["pathway/email"] != 1 {
		t.Fatalf("messages = %v, want the pathway's message by text and email", got)
	}
	texts := w.anon.Messages.To(w.mobile)
	body := texts[len(texts)-1].Body
	if !strings.Contains(body, "Pat") || !strings.Contains(body, "/signin") || strings.Contains(body, "{{") {
		t.Errorf("the text message = %q", body)
	}
	emails := w.anon.Messages.To(w.email)
	last := emails[len(emails)-1]
	if !strings.Contains(last.Subject, "getting ready") || strings.Contains(last.Subject, "{{") || !strings.Contains(last.Body, "Pat") {
		t.Errorf("the email = %+v", last)
	}
	if notes := strings.Join(w.notes(t, e.ID), " | "); !strings.Contains(notes, "The pathway's message (14 days before the operation) was sent") {
		t.Errorf("notes = %s", notes)
	}
	// Never twice, however often the job runs.
	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 7).Add(12*time.Hour))
	if got := w.sent(t, e.ID); got["pathway/sms"] != 1 {
		t.Errorf("messages after another run = %v, want one pathway text", got)
	}
	// The panel says it was sent.
	panel := w.panelOf(t, w.cara, w.a, e.ID)
	if len(panel.Steps) != 1 || panel.Steps[0].Kind != "message" || !panel.Steps[0].Done {
		t.Errorf("panel steps = %+v", panel.Steps)
	}
}

// Two messages on the same day each go, in their own words: one message for both would lose one.
func TestTwoMessagesOnOneDayBothGo(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	second := `{"kind":"message","anchor":"operation","days":-14,"sms":"A second word from {{hospital}}",
		"subject":"{{hospital}}: and another thing","email":"A second word from {{hospital}}"}`
	proc := w.procedureOn(t, "["+messageStep(-14)+","+second+"]")
	e := w.episodeOn(t, proc, day(20), "")

	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 6).Add(12*time.Hour))
	if got := w.sent(t, e.ID); got["pathway/sms"] != 2 {
		t.Fatalf("messages = %v, want two pathway texts", got)
	}
	bodies := ""
	for _, m := range w.anon.Messages.To(w.mobile) {
		bodies += m.Body + " | "
	}
	if !strings.Contains(bodies, "A second word") || !strings.Contains(bodies, "short video") {
		t.Errorf("the texts = %s", bodies)
	}
	if got := len(w.stepMessages(t, e.ID)); got != 2 {
		t.Errorf("%d step messages, want 2", got)
	}
}

// The patient's opt-out stops the questionnaires only: the pathway's messages and tasks carry on.
func TestTheOptOutDoesNotStopTheMessages(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, "["+messageStep(-14)+`,{"kind":"form","anchor":"operation","days":-14,"window":7,"instrument":"eq5d5l"}]`)
	e := w.episodeOn(t, proc, day(20), "")
	w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/proms/opt-out"),
		map[string]any{"reason": "the patient asked us to stop"}).Want(t, http.StatusNoContent)

	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 6).Add(12*time.Hour))
	if got := w.sent(t, e.ID); got["pathway/sms"] != 1 {
		t.Errorf("messages = %v, want the pathway's own message", got)
	}
	if got := w.scheduled(t, e.ID); len(got) != 1 || got[0].Status != "opted_out" {
		t.Errorf("the questionnaire = %+v, want opted out", got)
	}
}

// The General notes lines about stopping, starting and ending an episode's questionnaires don't
// call one asked *before the operation* a "PROMs follow-up" (test report 1, F4): S60 took that
// wording out of everything the patient reads and the panel says, and these four automatic lines
// were missed. A follow-up after discharge keeps S58's own words, which TestOptOutAndResume covers.
func TestTheNotesDoNotCallAQuestionnaireBeforeTheOperationAFollowUp(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, `[{"kind":"form","anchor":"operation","days":-14,"window":7,"instrument":"eq5d5l"}]`)
	e := w.episodeOn(t, proc, day(20), "")
	path := at(w.a, "/episodes/"+e.ID.String())

	w.cara.Do("POST", path+"/proms/opt-out", map[string]any{"reason": "the patient asked us to stop"}).Want(t, http.StatusNoContent)
	notes := strings.Join(w.notes(t, e.ID), " | ")
	if !strings.Contains(notes, "Questionnaire still waiting: now Opted out") || strings.Contains(notes, "PROMs follow-up") {
		t.Errorf("notes after stopping = %s", notes)
	}

	w.cara.Do("POST", path+"/proms/resume", map[string]any{"reason": "the patient changed their mind"}).Want(t, http.StatusNoContent)
	notes = strings.Join(w.notes(t, e.ID), " | ")
	if !strings.Contains(notes, "Questionnaire open again") || strings.Contains(notes, "PROMs follow-up") {
		t.Errorf("notes after starting them again = %s", notes)
	}

	w.cara.Do("POST", path+"/cancel", map[string]any{"reason": "patient_withdrew", "revision": w.revisionOf(t, e.ID)}).
		Want(t, http.StatusNoContent)
	notes = strings.Join(w.notes(t, e.ID), " | ")
	if !strings.Contains(notes, "Questionnaire closed: the episode was cancelled") || strings.Contains(notes, "PROMs follow-up") {
		t.Errorf("notes after cancelling = %s", notes)
	}
}

// --- The missed-questionnaire flag (answers 4) ---

// A questionnaire before the operation with "flag if not answered" raises one amber flag when its
// window closes, which a clinician clears with a reason — and it is never raised again.
func TestAMissedQuestionnaireBeforeTheOperationRaisesAFlag(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, `[{"kind":"form","anchor":"operation","days":-20,"window":2,"instrument":"eq5d5l","flagIfMissed":true}]`)
	e := w.episodeOn(t, proc, day(22), "") // due in 2 days, closed 2 days later

	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 2).Add(12*time.Hour))
	if got := w.standingFlags(t, e.ID); len(got) != 0 {
		t.Fatalf("a flag while it is still open: %v", got)
	}
	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 5).Add(12*time.Hour))
	flags := w.standingFlags(t, e.ID)
	if len(flags) != 1 {
		t.Fatalf("flags = %v, want one", flags)
	}
	fromStep, ok := flags["Not answered: EQ-5D-5L"]
	if !ok || !fromStep {
		t.Fatalf("flags = %v, want the pathway step's own", flags)
	}
	if notes := strings.Join(w.notes(t, e.ID), " | "); !strings.Contains(notes, "Flag added from the pathway: Not answered: EQ-5D-5L (20 days before the operation)") {
		t.Errorf("notes = %s", notes)
	}
	// The episode's list row shows it amber, apart from the rules' red ones.
	r := w.cara.Do("GET", at(w.a, "/episodes"), nil)
	r.Want(t, http.StatusOK)
	var list []struct {
		ID                uuid.UUID
		Flags, AmberFlags []string
	}
	r.Decode(t, &list)
	for _, row := range list {
		if row.ID != e.ID {
			continue
		}
		if len(row.Flags) != 0 || len(row.AmberFlags) != 1 {
			t.Errorf("list row flags = %v, amber = %v", row.Flags, row.AmberFlags)
		}
	}
	// Any clinician at the hospital clears it with a reason, and nothing raises it again.
	g := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()), nil)
	g.Want(t, http.StatusOK)
	var page struct {
		Flags []struct {
			ID          uuid.UUID
			Name        string
			PathwayStep *uuid.UUID
		}
	}
	g.Decode(t, &page)
	if len(page.Flags) != 1 || page.Flags[0].PathwayStep == nil {
		t.Fatalf("the episode's flags = %+v", page.Flags)
	}
	w.cara.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/flags/"+page.Flags[0].ID.String()+"/clear"),
		map[string]any{"reason": "the patient was rung", "revision": w.revisionOf(t, e.ID)}).Want(t, http.StatusNoContent)
	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 9).Add(12*time.Hour))
	if got := w.standingFlags(t, e.ID); len(got) != 0 {
		t.Errorf("the flag came back: %v", got)
	}
}

// Without "flag if not answered", a missed questionnaire raises none — and nothing is raised after
// discharge, where the PROMs follow-up worklist and Missed already cover it.
func TestAMissedQuestionnaireWithoutTheFlagRaisesNone(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	proc := w.procedureOn(t, `[{"kind":"form","anchor":"operation","days":-20,"window":2,"instrument":"eq5d5l"}]`)
	e := w.episodeOn(t, proc, day(22), "")
	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 5).Add(12*time.Hour))
	if got := w.scheduled(t, e.ID); len(got) != 1 || got[0].Status != "missed" {
		t.Fatalf("the questionnaire = %+v, want missed", got)
	}
	if got := w.standingFlags(t, e.ID); len(got) != 0 {
		t.Errorf("flags = %v, want none", got)
	}
}

// --- The pathway's switch (answers 5) ---

// With care pathways off at the hospital, the invite goes at once and no message, information or
// task step runs — while the PROMs questionnaires still do.
func TestWithCarePathwaysOffOnlyTheQuestionnairesRun(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	w.optIn(t, &w.a, map[string]any{"feature.pathways": false})
	proc := w.procedureOn(t, fmt.Sprintf(`[%s,%s,
		{"kind":"information","anchor":"operation","days":-7,"content":%q},
		{"kind":"task","anchor":"operation","days":-7,"team":"nurse","title":"Ring the patient"},
		{"kind":"form","anchor":"operation","days":-14,"window":7,"instrument":"eq5d5l","flagIfMissed":true}]`,
		hqStep, messageStep(-14), w.video))
	e := w.episodeOn(t, proc, day(20), "")

	// The invite goes at once: nothing would ever send it.
	if w.invitedAt(t, e.ID) == nil {
		t.Fatal("no invite with care pathways off")
	}
	if got := w.infoItems(t, e.ID); len(got) != 0 {
		t.Errorf("information = %v, want none", got)
	}
	// The questionnaire is still scheduled and still asked for.
	if got := w.scheduled(t, e.ID); len(got) != 1 {
		t.Fatalf("scheduled = %+v, want the questionnaire", got)
	}
	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 6).Add(12*time.Hour))
	if got := w.sent(t, e.ID); got["invite/sms"] != 1 || got["proms/sms"] != 1 || got["pathway/sms"] != 0 {
		t.Errorf("messages = %v, want the invite and the questionnaire's own message only", got)
	}
	if got := w.stepTasks(t, e.ID); len(got) != 0 {
		t.Errorf("tasks = %v, want none", got)
	}
	if got := w.stepMessages(t, e.ID); len(got) != 0 {
		t.Errorf("step messages = %v, want none", got)
	}
	// Its window closes with no answer: no flag either.
	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 14).Add(12*time.Hour))
	if got := w.standingFlags(t, e.ID); len(got) != 0 {
		t.Errorf("flags = %v, want none", got)
	}
	// The card shows the questionnaire steps only.
	panel := w.panelOf(t, w.cara, w.a, e.ID)
	if panel.PathwayOn || !panel.PromsOn {
		t.Errorf("panel switches: pathwayOn %v, promsOn %v", panel.PathwayOn, panel.PromsOn)
	}
	for _, s := range panel.Steps {
		if s.Kind != "form" {
			t.Errorf("the card shows a %s step with care pathways off", s.Kind)
		}
	}
	// And the episode page says the switch is off, with no HQ step to wait for.
	r := w.cara.Do("GET", at(w.a, "/episodes/"+e.ID.String()), nil)
	r.Want(t, http.StatusOK)
	var page struct {
		PathwayOn  bool
		InviteStep *struct{ Day *string }
	}
	r.Decode(t, &page)
	if page.PathwayOn || page.InviteStep != nil {
		t.Errorf("page = %+v", page)
	}
}

// With care pathways on and PROMs off, the card still shows the pathway: its message and task steps
// run, and its questionnaire steps say they aren't used here.
func TestWithPromsOffTheCardStillShowsThePathway(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	w.optIn(t, &w.a, map[string]any{"feature.proms": false})
	proc := w.procedureOn(t, fmt.Sprintf(`[{"kind":"hq","anchor":"operation","days":-14},%s,
		{"kind":"task","anchor":"operation","days":-14,"team":"nurse","title":"Ring the patient"},
		{"kind":"form","anchor":"operation","days":-14,"window":7,"instrument":"eq5d5l"}]`,
		messageStep(-14)))
	e := w.episodeOn(t, proc, day(20), "") // every step falls in 6 days

	panel := w.panelOf(t, w.cara, w.a, e.ID)
	if !panel.PathwayOn || panel.PromsOn {
		t.Errorf("panel switches: pathwayOn %v, promsOn %v", panel.PathwayOn, panel.PromsOn)
	}
	kinds := map[string]bool{}
	for _, s := range panel.Steps {
		kinds[s.Kind] = true
		if s.Kind == "form" && !s.NotAllowed {
			t.Errorf("the questionnaire step isn't marked unused with PROMs off: %+v", s)
		}
	}
	for _, kind := range []string{"message", "task", "hq", "form"} {
		if !kinds[kind] {
			t.Errorf("the card doesn't show the %s step: %+v", kind, panel.Steps)
		}
	}
	// No questionnaire is scheduled, but the message, the task and the invite all happen.
	if got := w.scheduled(t, e.ID); len(got) != 0 {
		t.Errorf("scheduled with PROMs off = %+v", got)
	}
	if w.invitedAt(t, e.ID) != nil {
		t.Fatal("the invite went at once, though the pathway sends it")
	}
	runJobs(t, w.anon, time.Now().UTC().AddDate(0, 0, 6).Add(12*time.Hour))
	if got := w.stepTasks(t, e.ID); len(got) != 1 {
		t.Errorf("tasks = %v, want one", got)
	}
	if got := w.sent(t, e.ID); got["pathway/sms"] != 1 {
		t.Errorf("messages = %v, want the pathway's message", got)
	}
}

// The switch is the platform admin's, like feature.proms: a trust's own admin can see it but not
// change it, and another trust's is not theirs to set.
func TestThePathwaySwitchIsThePlatformAdmins(t *testing.T) {
	t.Parallel()
	w := newTimelineWorld(t)
	t.Run("a trust admin can't change it", func(t *testing.T) {
		w.admin.Do("PATCH", adminOrgPath(w.a.Org, ""), map[string]any{"optIns": map[string]any{"feature.pathways": false}}).
			Want(t, http.StatusForbidden)
	})
	t.Run("the platform admin can", func(t *testing.T) {
		w.optIn(t, &w.a, map[string]any{"feature.pathways": false})
		w.optIn(t, &w.a, map[string]any{"feature.pathways": true})
	})
	t.Run("no sign-in", func(t *testing.T) {
		w.anon.Do("PATCH", adminOrgPath(w.a.Org, ""), map[string]any{"optIns": map[string]any{"feature.pathways": true}}).
			Want(t, http.StatusUnauthorized)
	})
	t.Run("a trust that isn't there", func(t *testing.T) {
		w.sam.Do("PATCH", adminOrgPath(uuid.New(), ""), map[string]any{"optIns": map[string]any{"feature.pathways": true}}).
			Want(t, http.StatusNotFound)
	})
	t.Run("not a switch value", func(t *testing.T) {
		w.sam.Do("PATCH", adminOrgPath(w.a.Org, ""), map[string]any{"optIns": map[string]any{"feature.pathways": "yes"}}).
			Want(t, http.StatusBadRequest)
	})
}
