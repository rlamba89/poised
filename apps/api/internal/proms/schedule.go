package proms

import (
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
)

// The follow-up schedule (plan C9, session S58; PRM-03, PRM-04). It is pure: the job reads the
// episode, asks Decide, then does what it says.
//
// It is written over **anchor + offset + window**, not over PROMs (Rahul, 5 Dec: PB-741, "PROMs
// now, timeline-ready"). A line says "this many days after that date, open for this many days";
// nothing here knows what is being asked (an instrument, a check-in) or which date the anchor is.
// Discharge is the only anchor built now; a later session adds the others (listing, the POA date,
// the planned operation) and other kinds (an HQ send, information, a task, a message) by naming
// them, without changing Dates or Decide.

// Anchor is the date a line counts from. Discharge is the only one now.
const Discharge = "discharge"

// A follow-up form's statuses (episode_forms.status, migration 00048). Open and Submitted are the
// HQ's too; the others are a follow-up's ways of ending without an answer.
const (
	FormOpen      = "open"
	FormSubmitted = "submitted"
	FormMissed    = "missed"    // its window closed with no answer (PRM-03)
	FormOptedOut  = "opted_out" // the patient (or staff for them) stopped the follow-ups (PRM-04)
	FormClosed    = "closed"    // the episode was cancelled or archived, or the account closed
)

// ReminderAfter is how many days after the due day a follow-up's one reminder goes (PRM-03).
const ReminderAfter = 7

// The words stored in episode_forms.closed_reason: why a follow-up ended without an answer. The
// panel and the patient's home say them, so they are written for a patient to read too.
const (
	ReasonMissed        = "the window closed without an answer"
	ReasonNotAsked      = "the window closed before the patient could be asked"
	ReasonPatientOptOut = "the patient stopped the follow-up questionnaires"
	ReasonStaffOptOut   = "the hospital stopped the follow-up questionnaires"
	ReasonCancelled     = "the episode was cancelled"
	ReasonArchived      = "the episode was archived"
	ReasonAccountClosed = "the patient closed their account"
	ReasonNotUsedHere   = "the hospital no longer uses this questionnaire"
)

// FormsNote is a General notes line about n follow-ups at once: "PROMs follow-up <what>" for one,
// "<n> PROMs follow-ups <what>" for more.
func FormsNote(n int64, what string) string {
	if n == 1 {
		return "PROMs follow-up " + what
	}
	return fmt.Sprintf("%d PROMs follow-ups %s", n, what)
}

// ClosedNote is the line for follow-ups ended because the episode was cancelled or archived, or
// the account closed (question 6), or "" for none. It is here, not in the handlers, because the
// auto-archive job writes the same line as a clinician's Archive does (verification 3, finding 3).
func ClosedNote(n int64, reason string) string {
	if n == 0 {
		return ""
	}
	return FormsNote(n, "closed: "+reason)
}

// SendHour is the hour of the due day, at the place, a follow-up opens and its message goes
// (Rahul, 7 Dec, answer 10; verification 3, finding 2). The due moment is when the patient is
// texted and emailed, so it is a working hour everywhere rather than the start of the day: at
// local midnight the "how are you getting on?" message woke them in the night. The one reminder
// follows ReminderAfter days later, at the same hour, because it counts from the due moment.
// It is deliberately not a setting: one decent hour everywhere, in the hospital's own zone.
const SendHour = 9

// Dates is when one line opens and closes: SendHour on the due day at the place (anchor + days)
// and the local start of the day its window closes (so the last day it can be answered is the day
// before). anchor is a date (midnight UTC, as Postgres reads a `date`); zone nil is UTC.
//
// Counting in local days, not in hours, keeps a due day on its date across a clock change, and the
// hour is the local one on that date (A-20: the zone is the hospital's, else the deployment's).
func Dates(anchor time.Time, days, window int, zone *time.Location) (due, closes time.Time) {
	if zone == nil {
		zone = time.UTC
	}
	y, m, d := anchor.Date()
	due = time.Date(y, m, d+days, SendHour, 0, 0, 0, zone)
	closes = time.Date(y, m, d+days+window, 0, 0, 0, 0, zone)
	return due, closes
}

// NextSend is the next SendHour moment at the place, always still to come. The follow-up job
// looks again then while one of an episode's follow-ups is held back because the hospital may not
// ask for its instrument now (PRM-08): the opt-ins are meant to be switched (ORG-05), and nothing
// else ever wakes the job, so looking only at the window's end lost the whole window over a day's
// "off" (verification 4, finding 1). zone nil is UTC.
func NextSend(now time.Time, zone *time.Location) time.Time {
	if zone == nil {
		zone = time.UTC
	}
	y, m, d := now.In(zone).Date()
	at := time.Date(y, m, d, SendHour, 0, 0, 0, zone)
	if !at.After(now) {
		at = time.Date(y, m, d+1, SendHour, 0, 0, 0, zone)
	}
	return at
}

// Followup is one scheduled follow-up form as the job reads it.
type Followup struct {
	ID         uuid.UUID
	Status     string    // FormOpen; any other status is finished and left alone
	DueAt      time.Time // when it opens for the patient
	ClosesAt   time.Time // when its window closes: Missed from then on
	OpenedAt   time.Time // when the job opened it (its message was dealt with then); zero: not yet
	RemindedAt time.Time // when the one reminder was dealt with; zero: not yet
}

// Message is the message a follow-up sends now.
type Message int

const (
	MessageNone     Message = iota
	MessageDue              // "your questionnaire is ready", on the due day
	MessageReminder         // the one reminder, 7 days later
)

// Action is what to do with one follow-up now. The job does them in order and records each.
type Action struct {
	ID uuid.UUID
	// Open: its due day has come, so it opens for the patient now.
	Open bool
	// Reminded: the reminder is dealt with now — sent, or passed before the form opened, so the
	// patient gets one message and not two.
	Reminded bool
	// Send is the message that goes now.
	Send Message
	// Miss: its window closed with no answer, so it's Missed (PRM-03).
	Miss bool
}

// Decide says what to do with an episode's follow-ups at now, and when to look again (zero:
// there's nothing left, so the job is finished).
//
//   - Once the patient has opted out (PRM-04) nothing is sent or opened again; the opt-out itself
//     closes the forms that were open.
//   - A form opens on its due day with its message. If runs were missed and the reminder day has
//     passed too, the reminder is counted as dealt with rather than sent, so only one message goes
//     (as the HQ's reminders send only the latest, once).
//   - The one reminder goes ReminderAfter days after the due day, while the form is still open.
//   - When the window closes it's Missed, whether or not it ever opened.
//   - A first look that comes so late that less than a day of the window is left doesn't open the
//     form either: the patient would be sent to a questionnaire that shuts before they could
//     answer it, so it's Missed (test report 1, F-1). A window of a day or less is meant to be
//     answered on its one day, so it still opens.
//   - A form sent, Missed, opted out or closed is finished: nothing is decided about it.
func Decide(fs []Followup, optedOut bool, now time.Time) ([]Action, time.Time) {
	var acts []Action
	var next time.Time
	soon := func(t time.Time) {
		if t.After(now) && (next.IsZero() || t.Before(next)) {
			next = t
		}
	}
	if optedOut {
		return nil, time.Time{}
	}
	for _, f := range fs {
		if f.Status != FormOpen {
			continue
		}
		reminderAt := f.DueAt.AddDate(0, 0, ReminderAfter)
		switch {
		case !now.Before(f.ClosesAt), f.OpenedAt.IsZero() && !now.Before(f.DueAt) && tooLateToAsk(f, now):
			acts = append(acts, Action{ID: f.ID, Miss: true})
		case f.OpenedAt.IsZero() && !now.Before(f.DueAt):
			a := Action{ID: f.ID, Open: true, Send: MessageDue}
			if !now.Before(reminderAt) {
				a.Reminded = true
			}
			acts = append(acts, a)
			soon(reminderAt)
			soon(f.ClosesAt)
		case !f.OpenedAt.IsZero() && f.RemindedAt.IsZero() && !now.Before(reminderAt):
			acts = append(acts, Action{ID: f.ID, Reminded: true, Send: MessageReminder})
			soon(f.ClosesAt)
		default:
			soon(f.DueAt)
			if f.RemindedAt.IsZero() {
				soon(reminderAt)
			}
			soon(f.ClosesAt)
		}
	}
	return acts, next
}

// aDay is the shortest window worth asking for: a follow-up never asked for with less than this
// left can't be answered in practice.
const aDay = 24 * time.Hour

// tooLateToAsk: the job's first look at this follow-up has come so late that less than a day of
// its window is left (a stopped runner, a long outage, a QA clock jumped forward). Asking the
// patient now would send them to a questionnaire that shuts before they could answer it, so it's
// Missed instead (test report 1, F-1). A window of a day or less is never too late: it is meant to
// be answered on its one day.
func tooLateToAsk(f Followup, now time.Time) bool {
	return f.ClosesAt.Sub(now) < aDay && f.ClosesAt.Sub(f.DueAt) > aDay
}

// FollowupLines are the lines of an episode's plan that a discharge opens: those after discharge,
// earliest first, keeping the plan's order on the same day. A line the hospital couldn't use when
// the episode was made is included: whether it may use it is decided again on the day of
// discharge (S58 brief), so the caller asks proms.Allowed then.
func FollowupLines(lines []EpisodeLine) []Line {
	out := []Line{}
	for _, l := range lines {
		if l.At == AfterDischarge {
			out = append(out, l.Line)
		}
	}
	slices.SortStableFunc(out, func(a, b Line) int { return a.Days - b.Days })
	return out
}
