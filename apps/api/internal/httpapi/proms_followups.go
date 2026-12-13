package httpapi

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/episode"
	"github.com/rlamba89/poised/apps/api/internal/proms"
)

// PROMs follow-ups after discharge (plan C9, session S58; PRM-03, PRM-04).
//
// The forms are made when the episode is discharged (S58 question 2), one per plan line the
// hospital may use **on the day of discharge**, each with the due and closing dates
// internal/proms.Dates works out from the discharge date at the hospital. Undoing the discharge
// removes the ones nobody has started, including one a stop or a closed window had already
// finished unasked (verification 5, finding 1); discharging again with another date moves those
// the patient has never been asked for, with the new discharge's own status.
//
// The episode keeps its status (question 1): no `recovery` status. It stays Discharged, marked
// "PROMs follow-up" while one is open, on the worklist of that name, and auto-archive waits for
// the last one.
//
// internal/jobs then opens each form on its due day, sends its message, reminds once after 7 days
// and marks the window's end Missed. This file is the writes a request makes: discharge and its
// undo, cancel, archive and the account closing, and the opt-out (PRM-04).

// makeFollowups makes (or moves) the episode's follow-up forms for a discharge on discharged, in
// the transaction q, and gives the episode its follow-up job, due at the earliest one. It returns
// the General notes line for what it did, or "" for nothing.
//
// Only lines proms.Allowed at the hospital now count: a line the hospital couldn't use when the
// episode was made may be allowed by the day of discharge, and the other way round (S58 brief).
// A check-in line needs one of the trust's published check-ins; one retired or never published is
// skipped, as an instrument gone from the platform's list is.
//
// While the episode's follow-ups are stopped (PRM-04, verification 1 finding 2), the forms are
// made **Opted out** and no job is given: an open form nobody may be asked for would hold up the
// auto-archive for ever and never show on the worklist. A resume brings back the ones whose window
// is still open, as it does for an opt-out after the discharge.
func (s *server) makeFollowups(ctx context.Context, q *db.Queries, org, hospital, episodeID uuid.UUID,
	discharged pgtype.Date, zone *time.Location) (string, error) {
	allowed, plan, err := s.followupLines(ctx, q, org, hospital, episodeID)
	if err != nil || len(allowed) == 0 {
		return "", err
	}
	stopped := plan.PromsOptedOutAt.Valid
	status, reason := proms.FormOpen, (*string)(nil)
	if stopped {
		why := proms.ReasonPatientOptOut
		if plan.PromsOptedOutBy.Valid {
			why = proms.ReasonStaffOptOut
		}
		status, reason = proms.FormOptedOut, &why
	}
	// Publishing an instrument locks it for every trust until the transaction ends, so the locks
	// are taken in the same order whatever the plan's (as copyPromsPlan does, S57 verification 2).
	byKey := map[string]uuid.UUID{}
	inOrder := slices.Clone(allowed)
	slices.SortFunc(inOrder, func(a, b proms.Line) int { return cmp.Compare(a.Key(), b.Key()) })
	for _, l := range inOrder {
		if _, done := byKey[l.Key()]; done {
			continue
		}
		version, found, err := s.followupVersion(ctx, q, org, hospital, l)
		if err != nil {
			return "", err
		}
		if found {
			byKey[l.Key()] = version
		}
	}
	var made []int
	earliest := time.Time{}
	for _, l := range allowed {
		version, ok := byKey[l.Key()]
		if !ok {
			continue
		}
		due, closes := proms.Dates(discharged.Time, l.Days, l.Window, zone)
		key := l.Key()
		days := int32(l.Days)
		n, err := q.AddFollowupForm(ctx, db.AddFollowupFormParams{EpisodeID: episodeID, VersionID: version,
			Proms: &key, Days: &days,
			DueAt:    pgtype.Timestamptz{Time: due, Valid: true},
			ClosesAt: pgtype.Timestamptz{Time: closes, Valid: true},
			Status:   status, Reason: reason})
		if err != nil {
			return "", err
		}
		if n == 0 {
			continue // the patient has already been asked for it, or answered it: left as it is
		}
		made = append(made, l.Days)
		if earliest.IsZero() || due.Before(earliest) {
			earliest = due
		}
	}
	if len(made) == 0 || stopped {
		return followupsScheduledNote(made, stopped), nil
	}
	// The job looks again at the earliest due moment; if a form is already due (a discharge date
	// in the past), the next run finds it.
	return followupsScheduledNote(made, stopped), q.AddPromsFollowupJob(ctx, db.AddPromsFollowupJobParams{
		EpisodeID: uuid.NullUUID{UUID: episodeID, Valid: true}, RunAt: earliest})
}

// followupLines are the episode's follow-up plan lines its hospital may use now, with the plan
// row the caller needs for the opt-out. Only lines proms.Allowed at the hospital count: one the
// hospital couldn't use when the episode was made may be allowed by the day of discharge, and the
// other way round (S58 brief).
//
// A change of procedure asks for them before it deletes anything (verification 6, finding 1), so
// that a follow-up the patient has already been asked for and the new plan still asks for is left
// where it is.
func (s *server) followupLines(ctx context.Context, q *db.Queries, org, hospital, episodeID uuid.UUID) ([]proms.Line, db.EpisodePromsPlanRow, error) {
	plan, err := q.EpisodePromsPlan(ctx, episodeID)
	if err != nil {
		return nil, plan, fmt.Errorf("PROMs plan: %w", err)
	}
	var lines []proms.EpisodeLine
	if err := json.Unmarshal(plan.PromsPlan, &lines); err != nil {
		return nil, plan, fmt.Errorf("PROMs plan: %w", err)
	}
	wanted := proms.FollowupLines(lines)
	if len(wanted) == 0 {
		return nil, plan, nil
	}
	v, err := settingsIn(ctx, q, org, hospital)
	if err != nil {
		return nil, plan, err
	}
	allowed := make([]proms.Line, 0, len(wanted))
	for _, l := range wanted {
		if proms.AllowedKey(v, l.Key()) {
			allowed = append(allowed, l)
		}
	}
	return allowed, plan, nil
}

// followupVersion is the published questionnaire a follow-up line is asked on: an instrument's
// platform version (publishedProms), or the trust's check-in's newest published version. found is
// false for a line that can't be asked at all: an instrument no longer in the platform's list, or
// a check-in with no published version.
func (s *server) followupVersion(ctx context.Context, q *db.Queries, org, hospital uuid.UUID, l proms.Line) (uuid.UUID, bool, error) {
	if l.CheckIn != nil {
		row, err := q.PublishedCheckInVersion(ctx, db.PublishedCheckInVersionParams{ID: *l.CheckIn, OrgID: org, HospitalID: hospital})
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, false, nil
		}
		return row.VersionID, err == nil, err
	}
	def, ok := proms.Lookup(l.Instrument)
	if !ok {
		return uuid.Nil, false, nil
	}
	version, err := publishedProms(ctx, q, def)
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("publish %s: %w", def.ID, err)
	}
	return version, true, nil
}

// dropFollowups is undoing the discharge (S58 question 2): the follow-up forms nobody has started
// go, and the job ends if nothing is left open. A started one stays, with its answers. It returns
// the General notes line, or "" if there was nothing to remove.
//
// "Nobody has started" takes a form the patient was never asked for whatever its status, not only
// an open one (verification 5, finding 1): a follow-up is "N days after **this** discharge", so
// one left Opted out by a stop, or Closed or Missed before it could be asked, goes with the
// discharge that dated it. Otherwise it outlived the undo, a resume months later revived it, and
// no new discharge date could ever reach it.
func dropFollowups(ctx context.Context, q *db.Queries, episodeID uuid.UUID) (string, error) {
	n, err := q.DeleteUnstartedFollowupForms(ctx, db.DeleteUnstartedFollowupFormsParams{
		EpisodeID: episodeID, Keep: []string{}}) // the undo keeps none: the discharge never happened
	if err != nil {
		return "", err
	}
	if err := finishIfNothingOpen(ctx, q, episodeID); err != nil {
		return "", err
	}
	if n == 0 {
		return "", nil
	}
	return followupNote(n, "removed with the discharge"), nil
}

// remakeFollowups is a change of procedure on a discharged episode (verification 3, finding 1;
// Rahul, 7 Dec, answer 9): the old procedure's follow-ups nobody has started go, and the new
// plan's are scheduled from the stored discharge date. A started or finished one stays, with its
// answers, and a line the new plan asks at the same time point keeps the form it already has.
// The job follows: brought forward to the earliest new one, or ended if nothing is left open.
//
// "Keeps the form it already has" holds for one the patient has **already been asked for** too
// (verification 6, finding 1): the lines the new plan is about to write are read first and passed
// to the delete, so an asked-for row the new plan still asks for is never thrown away and remade.
// Otherwise the patient was texted and emailed a second time for the same questionnaire, and
// opened_at, told_at, the reminder clock and the window they were given all restarted. One the
// new plan does **not** ask for still goes, asked for or not (answer 9).
//
// It returns the General notes line, or "" if there was nothing to remove and nothing to make: a
// follow-up the patient has been asked for can't disappear without a word.
func (s *server) remakeFollowups(ctx context.Context, q *db.Queries, org, hospital, episodeID uuid.UUID,
	discharged pgtype.Date, zone *time.Location) (string, error) {
	keep, _, err := s.followupLines(ctx, q, org, hospital, episodeID)
	if err != nil {
		return "", err
	}
	removed, err := q.DeleteUnstartedFollowupForms(ctx, db.DeleteUnstartedFollowupFormsParams{
		EpisodeID: episodeID, Keep: followupKeepKeys(keep)})
	if err != nil {
		return "", err
	}
	made, err := s.makeFollowups(ctx, q, org, hospital, episodeID, discharged, zone)
	if err != nil {
		return "", err
	}
	if err := finishIfNothingOpen(ctx, q, episodeID); err != nil {
		return "", err
	}
	gone := ""
	if removed > 0 {
		gone = followupNote(removed, "removed with the change of procedure")
	}
	switch {
	case gone == "":
		return made, nil
	case made == "":
		return gone, nil
	}
	return gone + ". " + made, nil
}

// followupKeepKeys names lines for DeleteUnstartedFollowupForms's keep: "<proms key>:<days>",
// which is the stored row's own proms and proms_days.
func followupKeepKeys(lines []proms.Line) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		out = append(out, fmt.Sprintf("%s:%d", l.Key(), l.Days))
	}
	return out
}

// finishIfNothingOpen ends the episode's follow-up job once no follow-up is open: there's nothing
// left to send, remind or miss.
func finishIfNothingOpen(ctx context.Context, q *db.Queries, episodeID uuid.UUID) error {
	n, err := q.CountOpenFollowups(ctx, episodeID)
	if err != nil || n > 0 {
		return err
	}
	return q.FinishPromsFollowupJob(ctx, uuid.NullUUID{UUID: episodeID, Valid: true})
}

// closeFollowups ends every open follow-up without an answer (S58 question 6: the episode was
// cancelled or archived) and returns the General notes line to write, or "" if there was none.
// The caller stops the job itself (FinishEpisodeJobs stops all of the episode's).
func closeFollowups(ctx context.Context, q *db.Queries, episodeID uuid.UUID, reason string) (string, error) {
	n, err := q.CloseOpenFollowups(ctx, db.CloseOpenFollowupsParams{EpisodeID: episodeID,
		Status: proms.FormClosed, Reason: &reason})
	if err != nil {
		return "", err
	}
	return proms.ClosedNote(n, reason), nil
}

// followupsScheduledNote is the General notes line for the follow-ups a discharge has just made:
// "3 PROMs follow-ups scheduled: 7, 90 and 180 days after discharge." stopped: they were made,
// but the episode's follow-ups are stopped, so nothing will be asked for until they're started
// again.
//
// days holds one entry per form, so how many were scheduled is said as proms.FormsNote says it
// everywhere else, and the time points themselves are listed once each (verification 6, finding
// 2): two instruments at the same time point — the seed's own Total hip plan — used to read "180
// and 180 days after discharge", which looks like a mistake.
func followupsScheduledNote(days []int, stopped bool) string {
	if len(days) == 0 {
		return ""
	}
	words := make([]string, 0, len(days))
	for _, d := range slices.Sorted(slices.Values(days)) {
		if w := strconv.Itoa(d); !slices.Contains(words, w) {
			words = append(words, w)
		}
	}
	what := "scheduled"
	if stopped {
		what = "made, but stopped, so nothing will be asked for"
	}
	return proms.FormsNote(int64(len(days)), what) + ": " + joinWords(words) + " days after discharge"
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

// followupNote is a General notes line about n follow-ups at once (internal/proms holds the
// wording, which the auto-archive job writes too).
func followupNote(n int64, what string) string { return proms.FormsNote(n, what) }

// followupStatusReason is why a status change ends the episode's follow-ups, or "" if it doesn't.
func followupStatusReason(move episode.Move) string {
	switch move {
	case episode.Cancel:
		return proms.ReasonCancelled
	case episode.Archive:
		return proms.ReasonArchived
	}
	return ""
}

// --- The opt-out (PRM-04, S58 question 4) ---

const (
	promsHospitalOff    = "PROMs aren't switched on at this hospital."
	promsAlreadyStopped = "These follow-up questionnaires are already stopped."
	promsNotStopped     = "These follow-up questionnaires aren't stopped."
)

// optOutProms stops an episode's follow-ups, in one transaction: the episode's opt-out (who, when
// and, for staff, why), its open follow-ups ended as Opted out, its job finished, and a General
// notes line. by is uuid.Nil for the patient. It answers 409 itself if they're already stopped.
func (s *server) optOutProms(w http.ResponseWriter, r *http.Request, episodeID, by uuid.UUID, reason string) bool {
	ctx := r.Context()
	why, status := proms.ReasonPatientOptOut, proms.FormOptedOut
	if by != uuid.Nil {
		why = proms.ReasonStaffOptOut
	}
	note := ""
	ok := s.inTx(w, r, func(q *db.Queries) bool {
		if _, err := q.LockEpisode(ctx, episodeID); err != nil {
			serverError(w, "lock episode", err)
			return false
		}
		n, err := q.OptOutEpisodeProms(ctx, db.OptOutEpisodePromsParams{ID: episodeID, Now: s.clock.Now(),
			UserID: uuid.NullUUID{UUID: by, Valid: by != uuid.Nil}, Reason: reason})
		if err != nil {
			serverError(w, "stop follow-ups", err)
			return false
		}
		if n == 0 {
			writeError(w, http.StatusConflict, promsAlreadyStopped)
			return false
		}
		closed, err := q.CloseOpenFollowups(ctx, db.CloseOpenFollowupsParams{EpisodeID: episodeID, Status: status, Reason: &why})
		if err != nil {
			serverError(w, "stop follow-ups", err)
			return false
		}
		if err := q.FinishPromsFollowupJob(ctx, uuid.NullUUID{UUID: episodeID, Valid: true}); err != nil {
			serverError(w, "stop follow-ups", err)
			return false
		}
		note = withReason("Follow-up questionnaires stopped", reason)
		if closed > 0 {
			note += ". " + followupNote(closed, "still waiting: now Opted out")
		}
		return true
	})
	if !ok {
		return false
	}
	s.event(r, episodeID, note, by)
	return true
}

// resumeProms turns an episode's follow-ups back on at the patient's request (staff only, S58
// question 4): the opt-out goes, the ones whose window hasn't closed are open again keeping what
// was already sent, and the job runs again from the earliest thing left to do.
func (s *server) resumeProms(w http.ResponseWriter, r *http.Request, episodeID, by uuid.UUID, reason string) bool {
	ctx := r.Context()
	note := ""
	ok := s.inTx(w, r, func(q *db.Queries) bool {
		if _, err := q.LockEpisode(ctx, episodeID); err != nil {
			serverError(w, "lock episode", err)
			return false
		}
		n, err := q.ResumeEpisodeProms(ctx, episodeID)
		if err != nil {
			serverError(w, "start follow-ups", err)
			return false
		}
		if n == 0 {
			writeError(w, http.StatusConflict, promsNotStopped)
			return false
		}
		now := s.clock.Now()
		back, err := q.ReopenFollowups(ctx, db.ReopenFollowupsParams{EpisodeID: episodeID, Now: now})
		if err != nil {
			serverError(w, "start follow-ups", err)
			return false
		}
		if back > 0 && !s.scheduleFollowupJob(ctx, w, q, episodeID, now) {
			return false
		}
		note = withReason("Follow-up questionnaires started again", reason)
		if back > 0 {
			note += ". " + followupNote(back, "open again")
		}
		return true
	})
	if !ok {
		return false
	}
	s.event(r, episodeID, note, by)
	return true
}

// scheduleFollowupJob gives the episode its follow-up job again, due at the earliest moment the
// schedule still has something to do (proms.Decide), or now if something is already due.
func (s *server) scheduleFollowupJob(ctx context.Context, w http.ResponseWriter, q *db.Queries, episodeID uuid.UUID, now time.Time) bool {
	rows, err := q.ListFollowupForms(ctx, episodeID)
	if err != nil {
		serverError(w, "follow-ups", err)
		return false
	}
	acts, next := proms.Decide(followupsOf(rows), false, now)
	if len(acts) > 0 {
		next = now
	}
	if next.IsZero() {
		return true
	}
	if err := q.AddPromsFollowupJob(ctx, db.AddPromsFollowupJobParams{
		EpisodeID: uuid.NullUUID{UUID: episodeID, Valid: true}, RunAt: next}); err != nil {
		serverError(w, "follow-up job", err)
		return false
	}
	return true
}

// followupsOf turns the stored rows into what proms.Decide reads.
func followupsOf(rows []db.ListFollowupFormsRow) []proms.Followup {
	out := make([]proms.Followup, 0, len(rows))
	for _, r := range rows {
		out = append(out, proms.Followup{ID: r.ID, Status: r.Status, DueAt: r.DueAt.Time, ClosesAt: r.ClosesAt.Time,
			OpenedAt: r.OpenedAt.Time, RemindedAt: r.RemindedAt.Time})
	}
	return out
}

// patientOptOutProms is POST /api/p/episodes/{eid}/proms/opt-out: the patient's "Stop these
// follow-up questionnaires" on their home (S58 question 4). No reason is asked.
func (s *server) patientOptOutProms(w http.ResponseWriter, r *http.Request) {
	e, ok := s.loadPatientEpisodeForProms(w, r)
	if !ok {
		return
	}
	if s.optOutProms(w, r, e, uuid.Nil, "") {
		w.WriteHeader(http.StatusNoContent)
	}
}

// staffOptOutProms is POST …/episodes/{eid}/proms/opt-out {reason}: staff stop an episode's
// follow-ups on the patient's behalf. The reason is required.
func (s *server) staffOptOutProms(w http.ResponseWriter, r *http.Request) {
	e, in, ok := s.readPromsOptOut(w, r, "Say why the follow-up questionnaires are being stopped.")
	if !ok {
		return
	}
	if s.optOutProms(w, r, e.ID, currentUser(r).ID, in) {
		w.WriteHeader(http.StatusNoContent)
	}
}

// staffResumeProms is POST …/episodes/{eid}/proms/resume {reason}: staff start them again at the
// patient's request.
func (s *server) staffResumeProms(w http.ResponseWriter, r *http.Request) {
	e, in, ok := s.readPromsOptOut(w, r, "Say why the follow-up questionnaires are being started again.")
	if !ok {
		return
	}
	if s.resumeProms(w, r, e.ID, currentUser(r).ID, in) {
		w.WriteHeader(http.StatusNoContent)
	}
}

// readPromsOptOut loads the episode at the caller's hospital (404 otherwise), refuses it while
// PROMs are off there (403), and reads the reason, which is required. A cancelled or archived
// episode is read-only, so both routes refuse it (409, verification 3 finding 3): a resume on a
// cancelled episode used to reopen its follow-ups for ever, because nothing is ever asked for
// there. The patient's own route is refused earlier, by loadForm.
func (s *server) readPromsOptOut(w http.ResponseWriter, r *http.Request, missing string) (db.GetEpisodeRow, string, bool) {
	e, ok := s.loadEpisode(w, r)
	if !ok {
		return e, "", false
	}
	if !s.promsOnHere(w, r) {
		return e, "", false
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if !readJSON(w, r, 8<<10, &in) {
		return e, "", false
	}
	reason, msg := requiredReason(in.Reason, missing)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return e, "", false
	}
	if msg := readOnly(e.Status); msg != "" {
		writeError(w, http.StatusConflict, msg)
		return e, "", false
	}
	return e, reason, true
}

// promsOnHere answers 403 itself while PROMs are off at the caller's hospital.
func (s *server) promsOnHere(w http.ResponseWriter, r *http.Request) bool {
	v, err := s.hospitalSettings(r.Context(), orgID(r), hospitalID(r))
	if err != nil {
		serverError(w, "settings", err)
		return false
	}
	if !proms.Allowed(v, proms.CheckIn) {
		writeError(w, http.StatusForbidden, promsHospitalOff)
		return false
	}
	return true
}

// loadPatientEpisodeForProms is {eid} for the patient's session: an episode of one of their own
// records, whose hospital has PROMs on. It returns the episode's id.
func (s *server) loadPatientEpisodeForProms(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	f, ok := s.loadPatientForm(w, r)
	if !ok {
		return uuid.Nil, false
	}
	v, err := s.hospitalSettings(r.Context(), f.OrgID, f.HospitalID)
	if err != nil {
		serverError(w, "settings", err)
		return uuid.Nil, false
	}
	if !proms.Allowed(v, proms.CheckIn) {
		writeError(w, http.StatusForbidden, promsHospitalOff)
		return uuid.Nil, false
	}
	return f.ID, true
}
