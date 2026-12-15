package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/pathway"
	"github.com/rlamba89/poised/apps/api/internal/proms"
	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// The pathway job (plan C9, session S58 as the PROMs follow-up job; widened in S60, PB-741): one
// per episode. It opens each scheduled questionnaire form on its due day and asks the patient to
// answer it, reminds them once 7 days later, marks the window's end Missed, and makes each task
// step's task on its own day (S60).
//
// What to do is internal/proms.Decide, a pure function over the forms' dates and what has been
// sent; this job only carries it out, in the same shape as the HQ's reminders above: each step is
// taken on the form's own row before any message is sent, so nothing goes twice even if two
// runners decide together, and a message that fails is reported in the General notes, never
// retried (staff can ring: the episode is on the PROMs follow-up worklist).
//
// A run sends the patient at most one due message and one reminder, however many follow-ups they
// cover (verification 2, finding 1): the templates may not name the procedure or the instrument
// (answers 3), so a message per form would be the same message two or three times over.
//
// It ends (returns a zero next) when nothing is left: every follow-up answered, Missed, opted out
// or closed. Cancelling or archiving the episode, and the patient closing their account, end it
// from the other side (internal/httpapi).

// pathwayJob runs one episode's pathway job and returns when to look again.
func (r Runner) pathwayJob(ctx context.Context, episodeID uuid.UUID, now time.Time, sum *Summary) (time.Time, error) {
	q := db.New(r.Pool)
	e, err := q.GetPathwayEpisode(ctx, episodeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, nil // cancelled or archived: its follow-ups have already been closed
	}
	if err != nil {
		return time.Time{}, err
	}
	if !e.Open { // the trust or the hospital is suspended (ORG-03): nothing is sent; look again tomorrow
		return now.Add(24 * time.Hour), nil
	}
	rows, err := q.ListFollowupForms(ctx, episodeID)
	if err != nil {
		return time.Time{}, err
	}
	v, err := effective(e.OrgSettings, e.HospitalSettings)
	if err != nil {
		return time.Time{}, err
	}
	ask, hold := splitAllowed(rows, v)
	acts, next := proms.Decide(followupsOf(ask), e.PromsOptedOutAt.Valid, now)
	byID := map[uuid.UUID]db.ListFollowupFormsRow{}
	for _, f := range rows {
		byID[f.ID] = f
	}
	// One message a run, however many follow-ups it covers (verification 2, finding 1): the
	// templates may not name the procedure or the instrument (answers 3), so a message per form
	// would be the same message twice over. The per-form steps are taken first, so nothing is
	// asked for twice; then the due ones get one message between them, and the reminded ones one.
	var opened, reminded []db.ListFollowupFormsRow
	for _, a := range acts {
		f := byID[a.ID]
		did, err := r.doFollowup(ctx, q, e.ID, f, a, now, sum)
		if err != nil {
			return time.Time{}, err
		}
		switch did {
		case stepOpened:
			opened = append(opened, f)
		case stepReminded:
			reminded = append(reminded, f)
		}
	}
	if err := r.sendFollowup(ctx, q, e.ID, opened, false, now); err != nil {
		return time.Time{}, err
	}
	if err := r.sendFollowup(ctx, q, e.ID, reminded, true, now); err != nil {
		return time.Time{}, err
	}
	// A form the hospital may not use now isn't asked for and isn't Missed either (PRM-08): it
	// waits, in case the opt-in comes back, and is closed when its window ends. While one waits we
	// look again the next morning at the place, not only at the window's end (verification 4,
	// finding 1): nothing else ever wakes this job, so sleeping through the window lost the whole
	// time point over an instrument switched off for a day, which the opt-ins invite (ORG-05).
	if len(hold) > 0 {
		zone, err := r.zone(e.Timezone)
		if err != nil {
			return time.Time{}, err
		}
		look := proms.NextSend(now, zone)
		for _, f := range hold {
			if !now.Before(f.ClosesAt.Time) {
				if err := r.closeNotAllowed(ctx, q, e.ID, f, now, sum); err != nil {
					return time.Time{}, err
				}
				continue
			}
			at := look
			if f.ClosesAt.Time.Before(at) {
				at = f.ClosesAt.Time
			}
			if next.IsZero() || at.Before(next) {
				next = at
			}
		}
	}
	// The task steps (S60): each one makes its task on its own day, once. A step whose anchor date
	// isn't known yet waits, and is looked at again when the date is set (the episode PATCH
	// schedules the steps again).
	taskNext, err := r.stepTasks(ctx, q, e, now, sum)
	if err != nil {
		return time.Time{}, err
	}
	if !taskNext.IsZero() && (next.IsZero() || taskNext.Before(next)) {
		next = taskNext
	}
	return next, nil
}

// stepTasks makes the task of every task step whose day has come and that has no task yet, and
// returns when the next one is due (zero: none is left, or none has a date yet).
func (r Runner) stepTasks(ctx context.Context, q *db.Queries, e db.GetPathwayEpisodeRow, now time.Time, sum *Summary) (time.Time, error) {
	var steps []pathway.EpisodeStep
	if err := json.Unmarshal(e.Pathway, &steps); err != nil {
		return time.Time{}, fmt.Errorf("pathway: %w", err)
	}
	tasks := pathway.Allowed(steps, pathway.Task)
	if len(tasks) == 0 {
		return time.Time{}, nil
	}
	zone, err := r.zone(e.Timezone)
	if err != nil {
		return time.Time{}, err
	}
	anchors := pathway.Anchors{Listing: dateOf(e.CreatedAt.In(zone)), Poa: e.PoaDate.Time,
		Operation: e.PlannedDate.Time, Discharge: e.DischargedAt.Time}
	var next time.Time
	for _, step := range tasks {
		due, _, known := anchors.Dates(step, zone)
		if !known {
			continue
		}
		if now.Before(due) {
			if next.IsZero() || due.Before(next) {
				next = due
			}
			continue
		}
		n, err := q.AddStepTask(ctx, db.AddStepTaskParams{EpisodeID: e.ID, Title: step.Title, Team: step.Team,
			Step: uuid.NullUUID{UUID: step.ID, Valid: true}})
		if err != nil {
			return time.Time{}, err
		}
		if n == 0 {
			continue // the step has already made its task
		}
		sum.StepTasks++
		if err := r.note(ctx, q, e.ID, fmt.Sprintf("Task added from the pathway (%s): %s",
			pathway.TimeWords(step.Anchor, step.Days), step.Title), now); err != nil {
			return time.Time{}, err
		}
	}
	return next, nil
}

// dateOf is a moment's date at the place, as a date (midnight UTC), to count a step's days from.
func dateOf(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// splitAllowed divides the episode's follow-ups into the ones the hospital may ask for now
// (PRM-08: the instrument's opt-in, or PROMs for a check-in) and the ones it may not, which are
// held back. A form that has already ended is in neither: Decide leaves it alone anyway.
func splitAllowed(rows []db.ListFollowupFormsRow, v settings.Values) (ask, hold []db.ListFollowupFormsRow) {
	for _, f := range rows {
		switch {
		case proms.AllowedKey(v, f.Proms):
			ask = append(ask, f)
		case f.Status == proms.FormOpen:
			hold = append(hold, f)
		}
	}
	return ask, hold
}

// followupsOf turns the stored rows into what proms.Decide reads.
func followupsOf(rows []db.ListFollowupFormsRow) []proms.Followup {
	out := make([]proms.Followup, 0, len(rows))
	for _, f := range rows {
		out = append(out, proms.Followup{ID: f.ID, Status: f.Status, DueAt: f.DueAt.Time, ClosesAt: f.ClosesAt.Time,
			OpenedAt: f.OpenedAt.Time, RemindedAt: f.RemindedAt.Time})
	}
	return out
}

// step is what doFollowup did to one form, so its caller knows which message it belongs in.
type step int

const (
	stepNone step = iota
	stepOpened
	stepReminded
)

// doFollowup carries out one of Decide's actions on one form. The form's own step is taken here,
// before any message is sent, so nothing goes twice if two runners decide together; the message
// itself is the caller's, once for all the forms it covers.
func (r Runner) doFollowup(ctx context.Context, q *db.Queries, episodeID uuid.UUID, f db.ListFollowupFormsRow,
	a proms.Action, now time.Time, sum *Summary) (step, error) {
	switch {
	case a.Miss:
		// A follow-up the patient was never asked for says so, rather than "without an answer":
		// nobody could have answered it (test report 1, F-1), and staff may want to ring.
		reason := proms.ReasonMissed
		if !f.OpenedAt.Valid {
			reason = proms.ReasonNotAsked
		}
		n, err := q.MissFollowupForm(ctx, db.MissFollowupFormParams{ID: f.ID, Reason: &reason})
		if err != nil || n == 0 {
			return stepNone, err
		}
		sum.PromsMissed++
		return stepNone, r.note(ctx, q, episodeID, followupName(f)+" missed: "+reason, now)
	case a.Open:
		n, err := q.OpenFollowupForm(ctx, db.OpenFollowupFormParams{ID: f.ID, Now: now, Reminded: a.Reminded})
		if err != nil || n == 0 {
			return stepNone, err // another runner took this step: it sends the message
		}
		sum.PromsDue++
		return stepOpened, r.note(ctx, q, episodeID, followupName(f)+" opened.", now)
	case a.Reminded:
		n, err := q.RemindFollowupForm(ctx, db.RemindFollowupFormParams{ID: f.ID, Now: now})
		if err != nil || n == 0 {
			return stepNone, err
		}
		sum.PromsReminders++
		return stepReminded, nil
	}
	return stepNone, nil
}

// sendFollowup asks the patient to answer the follow-ups, by text and email (S58 answers 3), and
// notes in the General notes how it went. It is one message for all of them, named in the note,
// because the templates can't name an instrument (verification 2, finding 1). Their steps are
// already taken, so a message that fails is noted, never retried: "Not told" (answers 5) tells
// staff to ring. A patient with neither a mobile nor an email is told nothing, and the forms
// still open.
func (r Runner) sendFollowup(ctx context.Context, q *db.Queries, episodeID uuid.UUID,
	forms []db.ListFollowupFormsRow, reminder bool, now time.Time) error {
	if len(forms) == 0 {
		return nil
	}
	// The line names every questionnaire the message covers: an episode has several, and "the
	// message was sent" doesn't say which (S58 test report 1, "found while exploring" 4). It
	// doesn't call them follow-ups, because a pathway asks some before the operation (test
	// report 2, "found while exploring" 2); each one's own time point is in namesOf.
	what := "The message for " + namesOf(forms)
	if reminder {
		what = "The reminder for " + namesOf(forms)
	}
	res, _, err := r.Inviter.SendPromsFollowUp(ctx, episodeID, reminder)
	if err != nil {
		log.Printf("jobs: PROMs follow-up for episode %s: %v", episodeID, err)
		return r.note(ctx, q, episodeID, what+" wasn't sent: something went wrong.", now)
	}
	if res.Sent {
		for _, f := range forms {
			if err := q.TellFollowupForm(ctx, db.TellFollowupFormParams{ID: f.ID, Now: now}); err != nil {
				return err
			}
		}
	}
	return r.note(ctx, q, episodeID, res.Note(what+" was sent", what+" wasn't sent"), now)
}

// namesOf is the follow-ups in words for a General notes line: "EQ-5D-5L (180 days after
// discharge) and Oxford Hip Score (180 days after discharge)".
func namesOf(forms []db.ListFollowupFormsRow) string {
	names := make([]string, 0, len(forms))
	for _, f := range forms {
		names = append(names, followupName(f))
	}
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// closeNotAllowed ends a follow-up whose window closed while the hospital couldn't ask for it
// (PRM-08): it isn't the patient's miss, so it's Closed, with the reason in words.
func (r Runner) closeNotAllowed(ctx context.Context, q *db.Queries, episodeID uuid.UUID, f db.ListFollowupFormsRow,
	now time.Time, sum *Summary) error {
	reason := proms.ReasonNotUsedHere
	n, err := q.CloseFollowupForm(ctx, db.CloseFollowupFormParams{ID: f.ID, Reason: &reason})
	if err != nil || n == 0 {
		return err
	}
	sum.PromsClosed++
	return r.note(ctx, q, episodeID, followupName(f)+" closed: "+reason, now)
}

// followupName is a scheduled questionnaire in words for the General notes: "Oxford Hip Score
// (180 days after discharge)", "EQ-5D-5L (14 days before the operation)".
func followupName(f db.ListFollowupFormsRow) string {
	days := int32(0)
	if f.PromsDays != nil {
		days = *f.PromsDays
	}
	return fmt.Sprintf("%s (%s)", f.Name, pathway.TimeWords(f.PromsAt, int(days)))
}

// note writes one automatic General notes line, dated at the run's time, so a run "as of" a later
// time reads in order (S22 test report 1).
func (r Runner) note(ctx context.Context, q *db.Queries, episodeID uuid.UUID, text string, at time.Time) error {
	return q.AddAutomaticEpisodeEvent(ctx, db.AddAutomaticEpisodeEventParams{EpisodeID: episodeID, Text: text, At: at})
}
