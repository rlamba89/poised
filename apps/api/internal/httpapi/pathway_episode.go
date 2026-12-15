package httpapi

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/pathway"
	"github.com/rlamba89/poised/apps/api/internal/proms"
	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// An episode's care pathway (session S60; PB-741). It replaces S57's copy of the PROMs plan and
// S58's follow-ups-only scheduling, which could time only PROMs, and only from discharge.
//
//   - The steps of its procedure's pathway are **copied onto the episode when it's made** (S57
//     answers 2, which the library keeps: a change of a pathway reaches new episodes only), each
//     form step marked where its hospital can't use the questionnaire (answers 3).
//   - Everything with a date is then **scheduled** by scheduleSteps: a form becomes an
//     episode_forms row with its due and closing moments, information an episode_info_items row
//     shown from its day (answers 4), and a task waits for the job to make it on its day.
//   - A step whose anchor date isn't known yet (no operation date) **waits**: nothing is written
//     for it, and the panel says "Waits for the operation date" from the steps themselves.
//   - scheduleSteps runs again whenever an anchor date moves — the POA and planned dates on the
//     episode PATCH, the discharge and its undo on their moves — and on a change of procedure,
//     inside that change's own transaction. Steps not yet done move with the date; a form the
//     patient has already been asked for, or started, stays where it is (S58's rules).

// causes of a re-scheduling, named in the General notes line for anything it removed.
const (
	causeCreate    = ""
	causeDischarge = "removed with the discharge"
	causeProcedure = "removed with the change of procedure"
	causeDates     = "removed with the change of dates"
)

// copyPathway gives the episode the steps of its procedure's pathway (none without a procedure, or
// without a pathway on it) and the forms of its baselines, in the transaction q.
func copyPathway(ctx context.Context, q *db.Queries, org, hospital, episodeID uuid.UUID, procedure uuid.NullUUID) error {
	var steps []pathway.Step
	withHQ := true
	if procedure.Valid {
		row, err := q.ProcedurePathway(ctx, db.ProcedurePathwayParams{ID: procedure.UUID, OrgID: org})
		if err != nil {
			return fmt.Errorf("procedure pathway: %w", err)
		}
		if err := json.Unmarshal(row.Steps, &steps); err != nil {
			return fmt.Errorf("procedure pathway: %w", err)
		}
		withHQ = row.PromsWithHq
	}
	v, err := settingsIn(ctx, q, org, hospital)
	if err != nil {
		return err
	}
	episodeSteps := pathway.ForEpisode(steps, v)
	raw, err := json.Marshal(episodeSteps)
	if err != nil {
		return err
	}
	if err := q.SetEpisodePathway(ctx, db.SetEpisodePathwayParams{ID: episodeID, Steps: raw, WithHq: withHQ}); err != nil {
		return err
	}
	// Publishing an instrument locks it for every trust until this transaction ends, so the locks are
	// always taken in the same order, whatever the pathway's (S57 verification 2, finding 2).
	baselines := pathway.Baselines(episodeSteps)
	slices.SortFunc(baselines, func(a, b pathway.Step) int { return cmp.Compare(a.Instrument, b.Instrument) })
	for _, s := range baselines {
		def, ok := proms.Lookup(s.Instrument)
		if !ok { // the shape check allows only known instruments at baseline; one gone since is skipped
			continue
		}
		version, err := publishedProms(ctx, q, def)
		if err != nil {
			return fmt.Errorf("publish %s: %w", def.ID, err)
		}
		if err := q.AddPromsForm(ctx, db.AddPromsFormParams{EpisodeID: episodeID, VersionID: version,
			Proms: &def.ID, At: ptrTo(pathway.Baseline)}); err != nil {
			return err
		}
	}
	return nil
}

// swapPathway is a change of procedure: the baseline PROMs forms nobody started go, and the new
// procedure's steps and baselines come (a started form stays, and its step isn't added again).
//
// Everything with a date is left to scheduleSteps, which the caller runs once the new steps are
// stored: those are a schedule, not a copy, and a form the patient has already been asked for that
// the new pathway still asks for keeps its row (S58 verification 6, finding 1).
func swapPathway(ctx context.Context, q *db.Queries, org, hospital, episodeID uuid.UUID, procedure uuid.NullUUID) error {
	if err := q.DeleteUnstartedBaselineForms(ctx, episodeID); err != nil {
		return err
	}
	return copyPathway(ctx, q, org, hospital, episodeID, procedure)
}

// publishedProms is the instrument's platform version with its content as Go holds it (as
// publishedAssessment): any version with that content, else a new one, the others retired. The
// version nearly always exists, so it's looked for first: the lock, shared by every trust, is taken
// only to publish one, and then it's looked for again, as another request may have published it
// meanwhile. A caller needing several takes them in order of instrument.
func publishedProms(ctx context.Context, q *db.Queries, def proms.Def) (uuid.UUID, error) {
	match := db.MatchingPromsVersionParams{Instrument: &def.ID, Content: def.Content}
	same, err := q.MatchingPromsVersion(ctx, match)
	if !errors.Is(err, pgx.ErrNoRows) {
		return same, err
	}
	if err := q.LockPromsDefinition(ctx, def.ID); err != nil {
		return uuid.Nil, err
	}
	same, err = q.MatchingPromsVersion(ctx, match)
	if !errors.Is(err, pgx.ErrNoRows) {
		return same, err
	}
	qid, err := q.PromsQuestionnaire(ctx, db.PromsQuestionnaireParams{Instrument: &def.ID, Name: def.Name})
	if err != nil {
		return uuid.Nil, err
	}
	if err := q.RetireAssessmentVersions(ctx, qid); err != nil {
		return uuid.Nil, err
	}
	return q.PublishPromsVersion(ctx, db.PublishPromsVersionParams{QuestionnaireID: qid, Name: def.Name, Content: def.Content})
}

// --- Scheduling the steps ---

// episodePathway is an episode's steps with its anchor dates and its hospital's zone, as every
// caller of scheduleSteps reads them.
type episodePathway struct {
	row     db.EpisodePathwayRow
	steps   []pathway.EpisodeStep
	anchors pathway.Anchors
	zone    *time.Location
}

// loadPathway reads the episode's own copy of the steps and its anchor dates, inside q.
func (s *server) loadPathway(ctx context.Context, q db.Querier, episodeID uuid.UUID) (episodePathway, error) {
	row, err := q.EpisodePathway(ctx, episodeID)
	if err != nil {
		return episodePathway{}, fmt.Errorf("pathway: %w", err)
	}
	var steps []pathway.EpisodeStep
	if err := json.Unmarshal(row.Pathway, &steps); err != nil {
		return episodePathway{}, fmt.Errorf("pathway: %w", err)
	}
	return episodePathway{row: row, steps: steps, zone: s.location(row.Timezone), anchors: pathway.Anchors{
		Listing:   dateToday(row.CreatedAt.In(s.location(row.Timezone))),
		Poa:       row.PoaDate.Time,
		Operation: row.PlannedDate.Time,
		Discharge: row.DischargedAt.Time,
	}}, nil
}

// scheduleSteps writes everything the episode's steps say to write now, in the transaction q: the
// scheduled forms with their dates, the information items with the day they appear from, and the
// pathway job at the earliest moment something is due. It returns the General notes line for what
// it did, or "" for nothing. cause names what caused it, for anything it removes.
//
// A step whose anchor date isn't known waits: nothing is written for it, and anything written for
// it before (the date was cleared, or its pathway changed) is removed unless the patient has
// already been asked for it or started it.
func (s *server) scheduleSteps(ctx context.Context, q *db.Queries, org, hospital, episodeID uuid.UUID, cause string) (string, error) {
	e, err := s.loadPathway(ctx, q, episodeID)
	if err != nil {
		return "", err
	}
	v, err := settingsIn(ctx, q, org, hospital)
	if err != nil {
		return "", err
	}
	formNote, err := s.scheduleForms(ctx, q, org, hospital, episodeID, e, v, cause)
	if err != nil {
		return "", err
	}
	infoNote, err := scheduleInfo(ctx, q, org, episodeID, e)
	if err != nil {
		return "", err
	}
	if err := s.pointPathwayJob(ctx, q, episodeID, e.row.PromsOptedOutAt.Valid, s.clock.Now()); err != nil {
		return "", err
	}
	return joinNotes(formNote, infoNote), nil
}

// pointPathwayJob gives the episode its pathway job at the next moment something is due, or ends
// it when nothing is left to do. It is what every change calls: a re-scheduling, the opt-out and
// the resume (PRM-04).
func (s *server) pointPathwayJob(ctx context.Context, q *db.Queries, episodeID uuid.UUID, optedOut bool, now time.Time) error {
	next, err := s.nextPathwayWork(ctx, q, episodeID, optedOut, now)
	if err != nil {
		return err
	}
	if next.IsZero() {
		return q.FinishPathwayJob(ctx, uuid.NullUUID{UUID: episodeID, Valid: true})
	}
	return q.AddPathwayJob(ctx, db.AddPathwayJobParams{
		EpisodeID: uuid.NullUUID{UUID: episodeID, Valid: true}, RunAt: next})
}

// nextPathwayWork is when the pathway job should look again: the earliest of what the schedule
// still has to do with the episode's questionnaire forms (internal/proms.Decide — nothing while
// they are stopped, PRM-04) and the first task step that hasn't made its task yet. A moment
// already past is now, so the next run finds it. Zero: nothing is left to do.
//
// The questionnaires being stopped never stops the tasks or the information (S60 answers 5): a
// task is the hospital's own work, so the job stays alive for it.
func (s *server) nextPathwayWork(ctx context.Context, q *db.Queries, episodeID uuid.UUID, optedOut bool, now time.Time) (time.Time, error) {
	rows, err := q.ListFollowupForms(ctx, episodeID)
	if err != nil {
		return time.Time{}, err
	}
	acts, next := proms.Decide(followupsOf(rows), optedOut, now)
	if len(acts) > 0 {
		next = now
	}
	e, err := s.loadPathway(ctx, q, episodeID)
	if err != nil {
		return time.Time{}, err
	}
	at, err := s.taskDue(ctx, q, episodeID, e)
	if err != nil {
		return time.Time{}, err
	}
	if !at.IsZero() {
		if at.Before(now) {
			at = now
		}
		if next.IsZero() || at.Before(next) {
			next = at
		}
	}
	return next, nil
}

// scheduledForm is one form step the episode's dates place in time.
type scheduledForm struct {
	step pathway.Step
	due  time.Time
}

// scheduleForms makes, moves and removes the episode's scheduled questionnaire forms (every anchor
// but the baseline, which is asked with the HQ) and returns the General notes line for what it did.
//
// Only steps proms.Allowed at the hospital **now** count: one the hospital couldn't use when the
// episode was made may be allowed by the day it falls due, and the other way round (S58 brief).
// While the episode's questionnaires are stopped (PRM-04), the forms are made Opted out with their
// reason, and proms.Decide then gives the job nothing to do for them: an open form nobody may be
// asked for would hold up the auto-archive for ever. A resume brings back the ones whose window is
// still open. The job itself stays alive for the task steps (S60 answers 5).
func (s *server) scheduleForms(ctx context.Context, q *db.Queries, org, hospital, episodeID uuid.UUID,
	e episodePathway, v settings.Values, cause string) (string, error) {
	wanted := []scheduledForm{}
	for _, step := range pathway.FormSteps(pathway.ForEpisode(stepsOf(e.steps), v)) {
		due, _, known := e.anchors.Dates(step, e.zone)
		if known {
			wanted = append(wanted, scheduledForm{step: step, due: due})
		}
	}
	gone, err := q.DeleteUnstartedFollowupForms(ctx, db.DeleteUnstartedFollowupFormsParams{
		EpisodeID: episodeID, Keep: formKeepKeys(wanted)})
	if err != nil {
		return "", err
	}
	removed := make([]pathway.Step, 0, len(gone))
	for _, r := range gone {
		removed = append(removed, pathway.Step{Kind: pathway.Form, Anchor: r.PromsAt, Days: int(r.PromsDays)})
	}
	stopped := e.row.PromsOptedOutAt.Valid
	status, reason := proms.FormOpen, (*string)(nil)
	if stopped {
		why := proms.ReasonPatientOptOut
		if e.row.PromsOptedOutBy.Valid {
			why = proms.ReasonStaffOptOut
		}
		status, reason = proms.FormOptedOut, &why
	}
	// Publishing an instrument locks it for every trust until the transaction ends, so the locks
	// are taken in the same order whatever the pathway's (as copyPathway does, S57 verification 2).
	byKey := map[string]uuid.UUID{}
	inOrder := slices.Clone(wanted)
	slices.SortFunc(inOrder, func(a, b scheduledForm) int { return cmp.Compare(a.step.Key(), b.step.Key()) })
	for _, f := range inOrder {
		if _, done := byKey[f.step.Key()]; done {
			continue
		}
		version, found, err := s.formVersion(ctx, q, org, hospital, f.step)
		if err != nil {
			return "", err
		}
		if found {
			byKey[f.step.Key()] = version
		}
	}
	made := []pathway.Step{}
	for _, f := range wanted {
		version, ok := byKey[f.step.Key()]
		if !ok {
			continue // an instrument gone from the platform's list, or a check-in with no published version
		}
		_, closes, _ := e.anchors.Dates(f.step, e.zone)
		days := int32(f.step.Days)
		key := f.step.Key()
		n, err := q.AddFollowupForm(ctx, db.AddFollowupFormParams{EpisodeID: episodeID, VersionID: version,
			Proms: &key, At: ptrTo(f.step.Anchor), Days: &days,
			DueAt:    pgtype.Timestamptz{Time: f.due, Valid: true},
			ClosesAt: pgtype.Timestamptz{Time: closes, Valid: true},
			Status:   status, Reason: reason})
		if err != nil {
			return "", err
		}
		if n > 0 {
			made = append(made, f.step)
		}
	}
	return formsNote(removed, made, stopped, cause), nil
}

// formVersion is the published questionnaire a form step is asked on: an instrument's platform
// version (publishedProms), or the trust's check-in's newest published version. found is false for
// a step that can't be asked at all: an instrument no longer in the platform's list, or a check-in
// with no published version.
func (s *server) formVersion(ctx context.Context, q *db.Queries, org, hospital uuid.UUID, step pathway.Step) (uuid.UUID, bool, error) {
	if step.CheckIn != nil {
		row, err := q.PublishedCheckInVersion(ctx, db.PublishedCheckInVersionParams{ID: *step.CheckIn, OrgID: org, HospitalID: hospital})
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, false, nil
		}
		return row.VersionID, err == nil, err
	}
	def, ok := proms.Lookup(step.Instrument)
	if !ok {
		return uuid.Nil, false, nil
	}
	version, err := publishedProms(ctx, q, def)
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("publish %s: %w", def.ID, err)
	}
	return version, true, nil
}

// scheduleInfo gives the episode one information item per information step whose day is known,
// shown from that day and not before (S60 answers 4), and takes away the items of steps that are
// no longer scheduled. It returns the General notes line, or "".
func scheduleInfo(ctx context.Context, q *db.Queries, org, episodeID uuid.UUID, e episodePathway) (string, error) {
	steps := pathway.Allowed(e.steps, pathway.Information)
	keep := []uuid.UUID{}
	type shown struct {
		step pathway.Step
		day  time.Time
	}
	var wanted []shown
	for _, step := range steps {
		if day, known := e.anchors.Day(step); known {
			keep = append(keep, step.ID)
			wanted = append(wanted, shown{step: step, day: day})
		}
	}
	removed, err := q.DeletePathwayInfoExcept(ctx, db.DeletePathwayInfoExceptParams{EpisodeID: episodeID, Keep: keep})
	if err != nil {
		return "", err
	}
	for _, w := range wanted {
		if err := q.AddPathwayInfo(ctx, db.AddPathwayInfoParams{EpisodeID: episodeID,
			Step:          uuid.NullUUID{UUID: w.step.ID, Valid: true},
			ShownFrom:     pgtype.Date{Time: w.day, Valid: true},
			ContentItemID: *w.step.Content,
			OrgID:         uuid.NullUUID{UUID: org, Valid: true}}); err != nil {
			return "", err
		}
	}
	if removed == 0 {
		return "", nil
	}
	return fmt.Sprintf("%s no longer in the pathway, so %s taken out of the patient's Information",
		count(removed, "video or leaflet", "videos or leaflets"), itThey(removed)), nil
}

// taskDue is the earliest moment a task step of the episode falls due that hasn't made its task
// yet, or zero if there is none: every task step's anchor date is unknown, or every one has its
// task. A step makes its task once (tasks.created_by_step), so once they all have one the job has
// nothing left to do for them.
func (s *server) taskDue(ctx context.Context, q *db.Queries, episodeID uuid.UUID, e episodePathway) (time.Time, error) {
	steps := pathway.Allowed(e.steps, pathway.Task)
	if len(steps) == 0 {
		return time.Time{}, nil
	}
	made, err := q.EpisodeStepTasks(ctx, episodeID)
	if err != nil {
		return time.Time{}, err
	}
	var next time.Time
	for _, step := range steps {
		due, _, known := e.anchors.Dates(step, e.zone)
		if !known || slices.ContainsFunc(made, func(id uuid.NullUUID) bool { return id.Valid && id.UUID == step.ID }) {
			continue
		}
		if next.IsZero() || due.Before(next) {
			next = due
		}
	}
	return next, nil
}

// askedDays is the day each of the episode's scheduled questionnaires the patient has already been
// asked for falls on, at the hospital, by formRowKey. A form nobody has been asked for yet isn't
// there: it moves with its anchor date, so its step's own day is right.
func askedDays(rows []db.ListEpisodePromsFormsRow, zone *time.Location) map[string]string {
	out := map[string]string{}
	for _, r := range rows {
		if !pathway.Scheduled(r.PromsAt) || !r.OpenedAt.Valid || !r.DueAt.Valid {
			continue
		}
		days := int32(0)
		if r.PromsDays != nil {
			days = *r.PromsDays
		}
		out[fmt.Sprintf("%s:%s:%d", r.Proms, r.PromsAt, days)] = r.DueAt.Time.In(zone).Format(time.DateOnly)
	}
	return out
}

// formRowKey is a form step's stored row key: "<proms key>:<anchor>:<days>".
func formRowKey(s pathway.Step) string {
	return fmt.Sprintf("%s:%s:%d", s.Key(), s.Anchor, s.Days)
}

// formKeepKeys names the steps scheduleForms is about to write for
// DeleteUnstartedFollowupForms's keep: "<proms key>:<anchor>:<days>", which is the stored row's own
// proms, proms_at and proms_days.
func formKeepKeys(forms []scheduledForm) []string {
	out := make([]string, 0, len(forms))
	for _, f := range forms {
		out = append(out, formRowKey(f.step))
	}
	return out
}

// stepsOf is the steps alone, for marking them against the hospital's settings again.
func stepsOf(steps []pathway.EpisodeStep) []pathway.Step {
	out := make([]pathway.Step, 0, len(steps))
	for _, s := range steps {
		out = append(out, s.Step)
	}
	return out
}

// joinNotes is the parts of a General notes line, each a sentence.
func joinNotes(parts ...string) string {
	kept := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, ". ")
}

// joinWords is "a", "a and b", "a, b and c".
func joinWords(words []string) string {
	switch len(words) {
	case 0:
		return ""
	case 1:
		return words[0]
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

func count(n int64, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

func itThey(n int64) string {
	if n == 1 {
		return "it was"
	}
	return "they were"
}

// formsNote is the General notes line for the questionnaire forms a re-scheduling has just removed
// and written: "2 PROMs follow-ups scheduled: 180 days after discharge", with anything removed
// before it. stopped: the forms were made, but the episode's questionnaires are stopped (PRM-04),
// so nothing will be asked for until they're started again.
//
// Where every one of them is after discharge the wording is S58's own, so a discharge reads exactly
// as it always has; a questionnaire at another anchor is called a questionnaire instead, and its
// time point is said in full ("14 days before the operation"). That goes for the ones removed too
// (test report 1, F7): clearing the operation date doesn't remove a "PROMs follow-up".
func formsNote(removed, made []pathway.Step, stopped bool, cause string) string {
	gone := ""
	if len(removed) > 0 && cause != causeCreate {
		gone = pathway.FormsNote(int64(len(removed)), allAfterDischarge(removed), cause)
	}
	if len(made) == 0 {
		return gone
	}
	afterDischarge := allAfterDischarge(made)
	what := "scheduled"
	if stopped {
		what = "made, but stopped, so nothing will be asked for"
	}
	return joinNotes(gone, pathway.FormsNote(int64(len(made)), afterDischarge, what)+": "+timePoints(made, afterDischarge))
}

// allAfterDischarge says whether every one of the steps is a PROMs follow-up after discharge, which
// is the only case S58's own wording fits.
func allAfterDischarge(steps []pathway.Step) bool {
	for _, step := range steps {
		if step.Anchor != pathway.Discharge || step.Days <= 0 {
			return false
		}
	}
	return true
}

// timePoints lists the time points of the forms just scheduled, each once (S58 verification 6,
// finding 2: two instruments at the same time point — the seed's own Total hip pathway, EQ-5D-5L
// and the Oxford Hip Score both at 180 days — used to read "180 and 180 days after discharge",
// which looks like a mistake).
//
// All after discharge: S58's own compact form, "7, 90 and 180 days after discharge". Otherwise each
// time point is said in full, in the pathway's own order through time.
func timePoints(made []pathway.Step, afterDischarge bool) string {
	words := []string{}
	add := func(w string) {
		if !slices.Contains(words, w) {
			words = append(words, w)
		}
	}
	if afterDischarge {
		days := []int{}
		for _, step := range made {
			if !slices.Contains(days, step.Days) {
				days = append(days, step.Days)
			}
		}
		slices.Sort(days)
		for _, d := range days {
			add(strconv.Itoa(d))
		}
		// "1 day after discharge", not "1 days": the compact form puts one unit after the
		// whole list, and a lone 1 is the only list that takes the singular (test report 2,
		// "found while exploring" 1 — the Pathway card beside it says "1 day").
		unit := " days after discharge"
		if len(days) == 1 && days[0] == 1 {
			unit = " day after discharge"
		}
		return joinWords(words) + unit
	}
	for _, anchor := range pathway.AnchorOrder {
		at := []pathway.Step{}
		for _, step := range made {
			if step.Anchor == anchor {
				at = append(at, step)
			}
		}
		slices.SortStableFunc(at, func(a, b pathway.Step) int { return a.Days - b.Days })
		for _, step := range at {
			add(pathway.TimeWords(step.Anchor, step.Days))
		}
	}
	return joinWords(words)
}

// --- The episode's Pathway panel (S60) ---

// pathwayStepView is one step of an episode's pathway as the Pathway panel reads it: what it is,
// when it falls (the hospital's own date), or that it waits for a date not known yet.
type pathwayStepView struct {
	ID         uuid.UUID  `json:"id"`
	Kind       string     `json:"kind"`
	Anchor     string     `json:"anchor"`
	Days       int        `json:"days"`
	Window     int        `json:"window,omitempty"`
	NotAllowed bool       `json:"notAllowed,omitempty"`
	Instrument string     `json:"instrument,omitempty"`
	CheckIn    *uuid.UUID `json:"checkIn,omitempty"`
	Content    *uuid.UUID `json:"content,omitempty"`
	Team       string     `json:"team,omitempty"`
	Title      string     `json:"title,omitempty"`
	// Day is the date the step falls on at the hospital (YYYY-MM-DD), or null while it waits for an
	// anchor date that isn't known yet (S60 answers 3).
	Day *string `json:"day"`
	// Information: the content item's title and whether it's retired, so the panel can name it
	// without another request. Task: whether its task has been made (the job makes it on its day).
	Name    string `json:"name,omitempty"`
	Retired bool   `json:"retired,omitempty"`
	Done    bool   `json:"done,omitempty"`
}

// pathwayStepViews is the episode's steps for its Pathway panel, in time order within each anchor,
// as the pathway itself reads (anchor by anchor, earliest offset first).
//
// asked are the days the questionnaires the patient has already been asked for really fall on, by
// form key (askedDays): those stay where they are when an anchor date moves (S58's rule), so the
// step must show the form's own day, not the one its anchor would give now (test report 1, F8).
func (s *server) pathwayStepViews(ctx context.Context, org, episodeID uuid.UUID, e episodePathway,
	asked map[string]string) ([]pathwayStepView, error) {
	items, err := s.contentTitles(ctx, org, e)
	if err != nil {
		return nil, err
	}
	made, err := s.q.EpisodeStepTasks(ctx, episodeID)
	if err != nil {
		return nil, err
	}
	out := []pathwayStepView{}
	for _, anchor := range pathway.AnchorOrder {
		for _, step := range inOrder(e.steps, anchor) {
			v := pathwayStepView{ID: step.ID, Kind: step.Kind, Anchor: step.Anchor, Days: step.Days, Window: step.Window,
				NotAllowed: step.NotAllowed, Instrument: step.Instrument, CheckIn: step.CheckIn, Content: step.Content,
				Team: step.Team, Title: step.Title}
			if day, known := e.anchors.Day(step.Step); known {
				d := day.Format(time.DateOnly)
				v.Day = &d
			}
			if step.Kind == pathway.Form {
				if d, ok := asked[formRowKey(step.Step)]; ok {
					v.Day = &d
				}
			}
			switch step.Kind {
			case pathway.Information:
				if item, ok := items[*step.Content]; ok {
					v.Name, v.Retired = item.Title, item.Status != "active"
				}
			case pathway.Task:
				v.Done = slices.ContainsFunc(made, func(id uuid.NullUUID) bool { return id.Valid && id.UUID == step.ID })
			}
			out = append(out, v)
		}
	}
	return out, nil
}

// inOrder is the episode's steps at one anchor, earliest offset first, keeping the pathway's own
// order within a day.
func inOrder(steps []pathway.EpisodeStep, anchor string) []pathway.EpisodeStep {
	out := []pathway.EpisodeStep{}
	for _, s := range steps {
		if s.Anchor == anchor {
			out = append(out, s)
		}
	}
	slices.SortStableFunc(out, func(a, b pathway.EpisodeStep) int { return a.Days - b.Days })
	return out
}

// contentTitles are the content library items the episode's information steps name, by id: only
// Preopsis's and the trust's own are ever found.
func (s *server) contentTitles(ctx context.Context, org uuid.UUID, e episodePathway) (map[uuid.UUID]db.TrustContentItemsRow, error) {
	ids := []uuid.UUID{}
	for _, step := range e.steps {
		if step.Kind == pathway.Information && step.Content != nil && !slices.Contains(ids, *step.Content) {
			ids = append(ids, *step.Content)
		}
	}
	out := map[uuid.UUID]db.TrustContentItemsRow{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.q.TrustContentItems(ctx, db.TrustContentItemsParams{Ids: ids, OrgID: uuid.NullUUID{UUID: org, Valid: true}})
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.ID] = row
	}
	return out, nil
}
