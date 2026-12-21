// Package pathway is a trust's care pathway: a list of timed steps on top of one anchor date each
// (session S60; PB-741, "Configurable care pathways"). It replaces S57's PROMs plan
// (internal/proms.ReadPlan and its lines), which could time only PROMs, and only from discharge.
//
// A step is **anchor + offset + kind**: "14 days before the operation, show the 'Getting fit for
// surgery' video", "180 days after discharge, ask EQ-5D-5L, open for 28 days", "2 days after
// discharge, a task for the nurse team". The schedule itself — when a step opens, reminds, is
// Missed, and when the job looks again — is still internal/proms (Dates, Decide, NextSend, S58):
// it was written over anchor + offset + window and knows nothing about PROMs. This package adds
// the anchors and the kinds on top of it, and so imports internal/proms, not the other way round.
//
// A pathway belongs to the trust (a library: S60 answers 2) and a procedure points to one. An
// episode copies the steps when it's made, so a change of a pathway reaches new episodes only.
package pathway

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/proms"
	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// The anchors a step counts from (S60 answers 3). Baseline is not a date: it is S57's PROMs
// baseline, asked inside the HQ or once it's sent, and only a form may use it.
const (
	Baseline  = "baseline"  // with the HQ (procedures/pathways.proms_with_hq), or once it's sent
	Listing   = "listing"   // the episode was made
	Poa       = "poa"       // episodes.poa_date
	Operation = "operation" // episodes.planned_date, the planned operation
	Discharge = "discharge" // episodes.discharged_at
)

// Anchors in the order the editor and the panel list them: a pathway reads forwards in time.
var AnchorOrder = []string{Baseline, Listing, Poa, Operation, Discharge}

// The kinds of step (S60 answers 1, S61 answers 1 and 2).
const (
	Form        = "form"        // a PROMs instrument or one of the trust's check-ins (S56, S57)
	Information = "information" // a video or leaflet from the content library (S33), shown on its day
	Task        = "task"        // a task for one of the hospital's teams (S21)
	Message     = "message"     // S61: a text and an email to the patient, in the pathway's own words
	HQ          = "hq"          // S61: the HQ's invitation, sent on this step's day instead of at once
)

// Kinds in the order the editor offers them.
var Kinds = []string{Form, Information, Task, Message, HQ}

// The limits a step is checked against.
const (
	MaxSteps = 50
	// MaxDays is how far either side of its anchor a step may be (2 years).
	MaxDays = 730
	// A form's window: how many days it stays open for the patient.
	MaxWindow     = 90
	DefaultWindow = 28
	MaxTaskTitle  = 200
	// A message step's own words (S61 answers 2), the same limits as the hospital's templates.
	MaxSMS     = 600
	MaxSubject = 200
	MaxEmail   = 5000
)

// PlaceholderHelp is what a message step's words may use, for the editor and the refusals.
const PlaceholderHelp = "Use {{firstName}}, {{hospital}} and {{link}}."

// Teams a task step may be for (tasks.team, S21).
var Teams = []string{"nurse", "anaesthetist", "admin"}

// Step is one step of a pathway, as stored in pathways.steps and copied onto an episode.
type Step struct {
	// ID is the step's own id within the pathway, kept when the steps are copied onto an episode,
	// so an information item or a task can record the step it came from and never be made twice.
	ID     uuid.UUID `json:"id"`
	Kind   string    `json:"kind"`
	Anchor string    `json:"anchor"`
	// Days from the anchor: negative is before it ("14 days before the operation"), 0 is on the
	// day. A baseline has none.
	Days int `json:"days,omitempty"`
	// Window is how long a form stays open for the patient, in days (forms, not at baseline).
	Window int `json:"window,omitempty"`
	// A form step asks an instrument (internal/proms) or one of the trust's check-ins.
	Instrument string     `json:"instrument,omitempty"`
	CheckIn    *uuid.UUID `json:"checkIn,omitempty"`
	// An information step shows one content library item (S33).
	Content *uuid.UUID `json:"content,omitempty"`
	// A task step makes one task for a team, with its title (S21).
	Team  string `json:"team,omitempty"`
	Title string `json:"title,omitempty"`
	// A message step's own words (S61 answers 2): the text message, and the email's subject and
	// body, with {{firstName}}, {{hospital}} and an optional {{link}} (the sign-in page).
	SMS     string `json:"sms,omitempty"`
	Subject string `json:"subject,omitempty"`
	Email   string `json:"email,omitempty"`
	// FlagIfMissed: a questionnaire step before the operation raises one amber flag on the episode
	// when its window closes unanswered (S61 answers 4). After discharge there is nothing new: the
	// PROMs follow-up worklist and Missed already cover it.
	FlagIfMissed bool `json:"flagIfMissed,omitempty"`
}

// Key names a form step's questionnaire: the instrument's id, or "checkin:<id>" (the same key
// internal/proms stores in episode_forms.proms).
func (s Step) Key() string {
	if s.CheckIn != nil {
		return proms.CheckInPrefix + s.CheckIn.String()
	}
	return s.Instrument
}

// Scheduled says whether a form's time point is one with dates: every anchor but the baseline,
// which is asked with the HQ instead (S57).
func Scheduled(anchor string) bool { return anchor != "" && anchor != Baseline }

// EpisodeStep is a step as copied onto an episode: NotAllowed when its hospital can't use it — a
// questionnaire whose instrument it hasn't opted in to (S57 answers 3), or anything else while
// care pathways are off there (S61 answers 5).
type EpisodeStep struct {
	Step
	NotAllowed bool `json:"notAllowed,omitempty"`
}

// On says whether a hospital uses care pathways at all (feature.pathways, S61 answers 5). Off, the
// questionnaires still run — S60 moved every PROMs plan onto a pathway — but nothing else does: no
// HQ step (the invite goes at once, as before), no messages, no information, no tasks and no flags.
func On(v settings.Values) bool {
	var b bool
	return settings.Get(v, "feature.pathways", &b) == nil && b
}

// UsableAt says whether a step runs at a hospital with these settings now: a questionnaire needs
// PROMs and its instrument's opt-in (PRM-08), everything else needs care pathways on.
func UsableAt(s Step, v settings.Values) bool {
	if s.Kind == Form {
		return proms.AllowedKey(v, s.Key())
	}
	return On(v)
}

// ForEpisode is a pathway's steps copied onto an episode at a hospital with these settings.
func ForEpisode(steps []Step, v settings.Values) []EpisodeStep {
	out := make([]EpisodeStep, 0, len(steps))
	for _, s := range steps {
		out = append(out, EpisodeStep{Step: s, NotAllowed: !UsableAt(s, v)})
	}
	return out
}

// Remark is the episode's stored steps marked against a hospital's settings **now**: the opt-ins
// and the switch may both have changed since the episode was made, and every caller reads them at
// the moment the step falls due (S57 answers 3, S61 answers 5).
func Remark(steps []EpisodeStep, v settings.Values) []EpisodeStep {
	out := make([]EpisodeStep, 0, len(steps))
	for _, s := range steps {
		out = append(out, EpisodeStep{Step: s.Step, NotAllowed: !UsableAt(s.Step, v)})
	}
	return out
}

// HQStep is the episode's "Send the HQ" step, if it has one its hospital may use (S61 answers 1):
// at most one per pathway, so there is never a choice to make.
func HQStep(steps []EpisodeStep) (Step, bool) {
	hq := Allowed(steps, HQ)
	if len(hq) == 0 {
		return Step{}, false
	}
	return hq[0], true
}

// BeforeOperation says whether a step's time point is before the operation, which is what may be
// flagged when a questionnaire isn't answered (S61 answers 4) and how far the HQ step may go
// (answers 1). Listing and the POA date always come before it; the operation anchor itself only
// with a negative offset, because the day of the operation is not before it. A baseline has no
// date at all, so it is never "before" anything.
func BeforeOperation(anchor string, days int) bool {
	switch anchor {
	case Listing, Poa:
		return true
	case Operation:
		return days < 0
	}
	return false
}

// Allowed are the episode's steps of one kind its hospital may use, in time order (earliest
// offset first, keeping the pathway's own order within a day).
func Allowed(steps []EpisodeStep, kind string) []Step {
	out := []Step{}
	for _, s := range steps {
		if s.Kind == kind && !s.NotAllowed {
			out = append(out, s.Step)
		}
	}
	slices.SortStableFunc(out, func(a, b Step) int { return a.Days - b.Days })
	return out
}

// Baselines are the episode's baseline form steps it may use: one form each, made with the
// episode (S57).
func Baselines(steps []EpisodeStep) []Step {
	out := []Step{}
	for _, s := range Allowed(steps, Form) {
		if s.Anchor == Baseline {
			out = append(out, s)
		}
	}
	return out
}

// FormSteps are the episode's form steps with dates: every anchor but the baseline (S58's
// follow-ups after discharge are these with Anchor == Discharge).
func FormSteps(steps []EpisodeStep) []Step {
	out := []Step{}
	for _, s := range Allowed(steps, Form) {
		if Scheduled(s.Anchor) {
			out = append(out, s)
		}
	}
	return out
}

// Read reads a pathway's steps as they were sent to be saved and checks their shape, returning
// them with an id each, or the first problem in plain words, naming its step. checkIns are the
// trust's published check-ins and content the content items it may use (Preopsis's and its own).
func Read(raw json.RawMessage, checkIns, content map[uuid.UUID]bool) ([]Step, string) {
	var items []json.RawMessage
	if json.Unmarshal(raw, &items) != nil || items == nil {
		return nil, "Pathway: the request could not be read."
	}
	if len(items) > MaxSteps {
		return nil, fmt.Sprintf("Pathway: %d steps at most.", MaxSteps)
	}
	steps := make([]Step, 0, len(items))
	for i, item := range items {
		var s Step
		d := json.NewDecoder(bytes.NewReader(item))
		d.DisallowUnknownFields()
		if d.Decode(&s) != nil {
			return nil, stepProblem(i, "the step could not be read.")
		}
		if msg := s.problem(checkIns, content); msg != "" {
			return nil, stepProblem(i, msg)
		}
		if s.ID == uuid.Nil {
			s.ID = uuid.New()
		}
		for j, earlier := range steps {
			switch {
			case earlier.ID == s.ID:
				return nil, stepProblem(i, fmt.Sprintf("the same step as step %d.", j+1))
			case earlier.same(s):
				return nil, stepProblem(i, fmt.Sprintf("the same as step %d.", j+1))
			// The HQ is sent once, so a pathway holds one HQ step (S61 answers 1): with two, which
			// one sent the invite and which one did nothing would be unreadable.
			case earlier.Kind == HQ && s.Kind == HQ:
				return nil, stepProblem(i, "a pathway can send the HQ once only.")
			}
		}
		steps = append(steps, s)
	}
	return steps, ""
}

// same says whether two steps do the same thing at the same time, which is never worth storing
// twice (and, for a form, cannot be: one form per questionnaire per time point).
func (s Step) same(o Step) bool {
	return s.Kind == o.Kind && s.Anchor == o.Anchor && s.Days == o.Days && s.what() == o.what()
}

// what identifies what a step does, whatever its timing: the questionnaire, the content item, or
// the team and title.
func (s Step) what() string {
	switch s.Kind {
	case Form:
		return s.Key()
	case Information:
		return s.Content.String()
	case Message:
		return s.SMS + "\x00" + s.Subject + "\x00" + s.Email
	case HQ:
		return HQ // a pathway sends the HQ once only, whatever its timing
	default:
		return s.Team + ":" + s.Title
	}
}

func stepProblem(i int, msg string) string {
	return fmt.Sprintf("Pathway, step %d: %s", i+1, msg)
}

// problem is the step's own shape, in plain words, or "".
func (s *Step) problem(checkIns, content map[uuid.UUID]bool) string {
	if !slices.Contains(Kinds, s.Kind) {
		return "choose a questionnaire, information, a task, a message or the HQ."
	}
	if !slices.Contains(AnchorOrder, s.Anchor) {
		return "choose when it happens."
	}
	if s.Anchor == Baseline {
		if s.Kind != Form {
			return "only a questionnaire can be asked with the HQ; choose a date to count from."
		}
		if s.Days != 0 || s.Window != 0 {
			return "a questionnaire asked with the HQ has no days or window."
		}
	} else {
		if s.Days < -MaxDays || s.Days > MaxDays {
			return fmt.Sprintf("the days must be from %d before to %d after.", MaxDays, MaxDays)
		}
		if s.Kind == Form {
			if s.Window < 1 || s.Window > MaxWindow {
				return fmt.Sprintf("the window must be from 1 to %d days.", MaxWindow)
			}
		} else if s.Window != 0 {
			return "only a questionnaire stays open for a window of days."
		}
	}
	if s.FlagIfMissed && (s.Kind != Form || !BeforeOperation(s.Anchor, s.Days)) {
		return "only a questionnaire before the operation can be flagged when it isn't answered."
	}
	switch s.Kind {
	case Form:
		return s.formProblem(checkIns)
	case HQ:
		switch {
		case s.Content != nil || s.Instrument != "" || s.CheckIn != nil || s.Team != "" || s.Title != "" ||
			s.SMS != "" || s.Subject != "" || s.Email != "":
			return "the HQ step has a date only; its words are the hospital's invitation message."
		case !BeforeOperation(s.Anchor, s.Days) && !(s.Anchor == Operation && s.Days == 0):
			return "the HQ is sent before the operation, so choose the operation or earlier."
		}
	case Message:
		return s.messageProblem()
	case Information:
		switch {
		case s.Content == nil || s.Instrument != "" || s.CheckIn != nil || s.Team != "" || s.Title != "":
			return "choose one video or leaflet."
		case !content[*s.Content]:
			return "choose a video or leaflet from the trust's content library."
		}
	case Task:
		s.Title = strings.TrimSpace(s.Title)
		switch {
		case s.Content != nil || s.Instrument != "" || s.CheckIn != nil:
			return "a task has a team and a title only."
		case !slices.Contains(Teams, s.Team):
			return "choose the team the task is for."
		case s.Title == "":
			return "enter what the task says."
		case len([]rune(s.Title)) > MaxTaskTitle:
			return fmt.Sprintf("the task is too long (%d characters at most).", MaxTaskTitle)
		}
	}
	return ""
}

// messageProblem checks a message step's own words (S61 answers 2): a text message, a subject and
// an email, each within the hospital templates' limits, using the same placeholders. {{link}} is
// optional (the sign-in page), because not every message asks the patient to do something.
func (s *Step) messageProblem() string {
	if s.Content != nil || s.Instrument != "" || s.CheckIn != nil || s.Team != "" || s.Title != "" {
		return "a message has its own text message and email only."
	}
	s.SMS, s.Subject, s.Email = strings.TrimSpace(s.SMS), strings.TrimSpace(s.Subject), strings.TrimSpace(s.Email)
	if s.SMS == "" || s.Subject == "" || s.Email == "" {
		return "write the text message, the subject and the email."
	}
	for _, part := range []struct {
		text, what string
		max        int
	}{{s.SMS, "text message", MaxSMS}, {s.Subject, "subject", MaxSubject}, {s.Email, "email", MaxEmail}} {
		if len([]rune(part.text)) > part.max {
			return fmt.Sprintf("the %s is too long (%d characters at most).", part.what, part.max)
		}
		if bad := settings.BadPlaceholder(part.text); bad != "" {
			return fmt.Sprintf("{{%s}} isn't a placeholder. %s", bad, PlaceholderHelp)
		}
	}
	return ""
}

func (s Step) formProblem(checkIns map[uuid.UUID]bool) string {
	_, known := proms.Lookup(s.Instrument)
	switch {
	case s.Content != nil || s.Team != "" || s.Title != "":
		return "a questionnaire step asks an instrument or a check-in only."
	case (s.Instrument == "") == (s.CheckIn == nil), s.Instrument != "" && !known:
		return "choose an instrument or one of the trust's check-ins."
	case s.CheckIn != nil && !checkIns[*s.CheckIn]:
		return "choose one of the trust's published check-ins."
	case s.CheckIn != nil && s.Anchor == Baseline:
		return "a check-in is asked after the operation, not with the HQ."
	}
	return ""
}

// --- The dates (S60 answers 3) ---

// Anchors are an episode's own anchor dates, as midnight UTC dates (what Postgres gives for a
// `date`). A zero time is a date that isn't known yet, and every step on it waits.
type Anchors struct {
	Listing   time.Time
	Poa       time.Time
	Operation time.Time
	Discharge time.Time
}

// Date is the episode's date for one anchor, and whether it is known yet.
func (a Anchors) Date(anchor string) (time.Time, bool) {
	var d time.Time
	switch anchor {
	case Listing:
		d = a.Listing
	case Poa:
		d = a.Poa
	case Operation:
		d = a.Operation
	case Discharge:
		d = a.Discharge
	}
	return d, !d.IsZero()
}

// Dates is when a step's day comes and, for a form, when its window closes, at the hospital
// (internal/proms.Dates: proms.SendHour on the day, and the local start of the day after the
// window). known is false while the step's anchor date isn't known: it waits.
func (a Anchors) Dates(s Step, zone *time.Location) (due, closes time.Time, known bool) {
	d, ok := a.Date(s.Anchor)
	if !ok {
		return time.Time{}, time.Time{}, false
	}
	due, closes = proms.Dates(d, s.Days, s.Window, zone)
	return due, closes, true
}

// Day is the step's own day as a date: the anchor date plus its offset. It is what an information
// step is shown from (S60 answers 4), which is a date at the hospital, not a moment.
func (a Anchors) Day(s Step) (time.Time, bool) {
	d, ok := a.Date(s.Anchor)
	if !ok {
		return time.Time{}, false
	}
	return d.AddDate(0, 0, s.Days), true
}

// --- The words (the editor, the episode's Pathway panel and the General notes) ---

// AnchorWords names an anchor as a clinician reads it.
func AnchorWords(anchor string) string {
	switch anchor {
	case Baseline:
		return "with the HQ"
	case Listing:
		return "listing"
	case Poa:
		return "the POA date"
	case Operation:
		return "the operation"
	case Discharge:
		return "discharge"
	}
	return anchor
}

// KindWords is what a step is, in words: "Questionnaire", "Information", "Task", "Message",
// "The HQ" (packages/clinical's kindWords says the same in the browser).
func KindWords(kind string) string {
	switch kind {
	case Form:
		return "Questionnaire"
	case Information:
		return "Information"
	case Task:
		return "Task"
	case Message:
		return "Message"
	case HQ:
		return "The HQ"
	}
	return kind
}

// MaxFlagName is what episode_flags.name holds (migration 00034).
const MaxFlagName = 100

// FlagName is the amber flag a questionnaire before the operation raises when it isn't answered
// (S61 answers 4): "Not answered: Oxford Hip Score", cut to what a flag's name holds.
func FlagName(questionnaire string) string {
	name := "Not answered: " + questionnaire
	if r := []rune(name); len(r) > MaxFlagName {
		name = string(r[:MaxFlagName-1]) + "…"
	}
	return name
}

// WaitsFor is what the panel says about a step whose anchor date isn't known yet: "Waits for the
// operation date" (S60 answers 3).
func WaitsFor(anchor string) string {
	switch anchor {
	case Poa:
		return "Waits for the POA date"
	case Operation:
		return "Waits for the operation date"
	case Discharge:
		return "Waits for discharge"
	}
	return "Waits"
}

// TimeWords is a step's timing in words: "with the HQ", "on the operation date", "14 days before
// the operation", "180 days after discharge".
func TimeWords(anchor string, days int) string {
	if anchor == Baseline {
		return AnchorWords(Baseline)
	}
	switch {
	case days == 0:
		return "on the day of " + AnchorWords(anchor)
	case days < 0:
		return fmt.Sprintf("%s before %s", plural(-days, "day"), AnchorWords(anchor))
	}
	return fmt.Sprintf("%s after %s", plural(days, "day"), AnchorWords(anchor))
}

func plural(n int, one string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %ss", n, one)
}

// FormsNote is a General notes line about n of an episode's scheduled questionnaires at once.
// Where they are all after discharge it is S58's own wording ("2 PROMs follow-ups scheduled"), so
// a discharge reads exactly as it always has; a questionnaire at another anchor — before the
// operation, say — is a questionnaire, because "follow-up" would be wrong.
func FormsNote(n int64, afterDischarge bool, what string) string {
	if afterDischarge {
		return proms.FormsNote(n, what)
	}
	if n == 1 {
		return "Questionnaire " + what
	}
	return fmt.Sprintf("%d questionnaires %s", n, what)
}

// ClosedNote is the line for questionnaires ended without an answer because the episode was
// cancelled or archived, or the account closed (S58 question 6), or "" for none. It is here, not
// in the handlers, because the auto-archive job writes the same line as a clinician's Archive does
// (S58 verification 3, finding 3), and because a pathway asks some of them before the operation,
// where "PROMs follow-up" is wrong (S61 test report 1, F4).
func ClosedNote(n int64, afterDischarge bool, reason string) string {
	if n == 0 {
		return ""
	}
	return FormsNote(n, afterDischarge, "closed: "+reason)
}

// AfterDischarge says whether every one of the forms is a PROMs follow-up after discharge, which is
// the only case S58's own wording fits. anchors and offsets are read pairwise.
func AfterDischarge(steps []Step) bool {
	for _, step := range steps {
		if step.Anchor != Discharge || step.Days <= 0 {
			return false
		}
	}
	return true
}
