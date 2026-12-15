package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/episode"
	"github.com/rlamba89/poised/apps/api/internal/role"
	"github.com/rlamba89/poised/apps/api/internal/triage"
)

// Every status, cancel, re-open and undo (plan C3, session S20; EPI-01, EPI-03, EPI-07). Which
// moves are allowed, and to whom, is internal/episode's transition table; these routes apply it:
//
//   - PATCH …/episodes/{eid}/status {to, reason, date, revision}: a clinician's pick among the
//     reviewed statuses, Admit (with the admission date) and Discharge (with the discharge date);
//   - POST …/cancel {reason, details, revision}: final; the patient's links, sessions and
//     follow-up end with it (S20 answers 5);
//   - POST …/reopen {reason, revision}: a super clinician re-opens the HQ review (answers 6);
//   - POST …/undo {reason, revision}: any clinician steps back the latest move made by hand
//     (answers 2), again to go further back;
//   - POST …/archive {reason, revision} and POST …/unarchive {reason, revision} (S22, EPI-04): a
//     super clinician archives from any status (the reason is optional), and un-archives back to
//     exactly the status it was archived from, with a reason (S22 answers 1). An archived
//     episode is read-only: every other write to it gets 409 (archivedMsg).
//
// Each sends the episode's revision its page loaded: a stale one gets 409, so a move made in an
// old tab is never applied to an episode that has changed. Each change is recorded in the status
// history (who, when, from, to, why) and as a readable line in the General notes.

const (
	staleEpisodeMsg = "This episode changed since you opened it. Reload to see the latest; your change was not saved."
	cancelledMsg    = "This episode is cancelled, so it can't be changed."
	archivedMsg     = "This episode is archived, so it can't be changed. A super clinician can un-archive it."
	maxReasonLen    = 1000
)

// writeStale answers a write sent with a stale revision: 409, with code "stale" so the page can
// offer Reload and keep what was typed.
func writeStale(w http.ResponseWriter) {
	writeJSON(w, http.StatusConflict, map[string]string{"error": staleEpisodeMsg, "code": "stale"})
}

// statusRequest is the body of every status route; each reads the fields it needs.
type statusRequest struct {
	To       string `json:"to"`
	Reason   string `json:"reason"`  // the reason's words; for cancel, the list's key
	Details  string `json:"details"` // cancel only: the sentence ("Other" needs one)
	Date     string `json:"date"`    // YYYY-MM-DD: the admission or discharge date
	Revision *int32 `json:"revision"`
}

// statusChange is one move to apply, worked out from the request before the episode is locked.
type statusChange struct {
	move     episode.Move
	to       string // "" for an undo: it depends on the history
	reason   string // as recorded
	date     pgtype.Date
	cancel   *string // the cancel reason's key
	revision int32
}

// changeStatus is PATCH …/episodes/{eid}/status.
func (s *server) changeStatus(w http.ResponseWriter, r *http.Request) {
	e, in, ok := s.readStatusRequest(w, r)
	if !ok {
		return
	}
	c := statusChange{move: episode.Set, to: in.To, revision: *in.Revision}
	switch in.To {
	case episode.Admitted:
		c.move = episode.Admit
	case episode.Discharged:
		c.move = episode.Discharge
	}
	msg := ""
	c.reason, msg = optionalReason(in.Reason)
	if msg == "" && (c.move == episode.Admit || c.move == episode.Discharge) {
		c.date, msg = statusDate(in.Date, c.move)
	}
	if _, known := episode.Labels[in.To]; msg == "" && !known { // not a status at all: bad input, not a conflict
		msg = "Choose a status."
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	s.applyStatus(w, r, e, c)
}

// cancelEpisode is POST …/episodes/{eid}/cancel.
func (s *server) cancelEpisode(w http.ResponseWriter, r *http.Request) {
	e, in, ok := s.readStatusRequest(w, r)
	if !ok {
		return
	}
	reason, msg := episode.CancelReason(in.Reason, in.Details)
	if msg == "" && len(reason) > maxReasonLen {
		msg = "The reason is too long (1,000 characters at most)."
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	key := in.Reason
	s.applyStatus(w, r, e, statusChange{move: episode.Cancel, to: episode.Cancelled, reason: reason, cancel: &key, revision: *in.Revision})
}

// reopenReview is POST …/episodes/{eid}/reopen.
func (s *server) reopenReview(w http.ResponseWriter, r *http.Request) {
	e, in, ok := s.readStatusRequest(w, r)
	if !ok {
		return
	}
	reason, msg := requiredReason(in.Reason, "Say why the HQ review is being re-opened.")
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	s.applyStatus(w, r, e, statusChange{move: episode.Reopen, to: episode.ReadyForReview, reason: reason, revision: *in.Revision})
}

// undoStatus is POST …/episodes/{eid}/undo.
func (s *server) undoStatus(w http.ResponseWriter, r *http.Request) {
	e, in, ok := s.readStatusRequest(w, r)
	if !ok {
		return
	}
	reason, msg := requiredReason(in.Reason, "Say why the status change is being undone.")
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	s.applyStatus(w, r, e, statusChange{move: episode.Undo, reason: reason, revision: *in.Revision})
}

// archiveEpisode is POST …/episodes/{eid}/archive.
func (s *server) archiveEpisode(w http.ResponseWriter, r *http.Request) {
	e, in, ok := s.readStatusRequest(w, r)
	if !ok {
		return
	}
	reason, msg := optionalReason(in.Reason)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	s.applyStatus(w, r, e, statusChange{move: episode.Archive, to: episode.Archived, reason: reason, revision: *in.Revision})
}

// unarchiveEpisode is POST …/episodes/{eid}/unarchive: back to the status it was archived from.
func (s *server) unarchiveEpisode(w http.ResponseWriter, r *http.Request) {
	e, in, ok := s.readStatusRequest(w, r)
	if !ok {
		return
	}
	reason, msg := requiredReason(in.Reason, "Say why the episode is being un-archived.")
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	s.applyStatus(w, r, e, statusChange{move: episode.Unarchive, reason: reason, revision: *in.Revision})
}

// readStatusRequest loads the episode (404 if it isn't this hospital's), then reads the body.
func (s *server) readStatusRequest(w http.ResponseWriter, r *http.Request) (db.GetEpisodeRow, statusRequest, bool) {
	var in statusRequest
	e, ok := s.loadEpisode(w, r)
	if !ok {
		return e, in, false
	}
	if !readJSON(w, r, 8<<10, &in) {
		return e, in, false
	}
	if in.Revision == nil || *in.Revision < 0 {
		writeError(w, http.StatusBadRequest, "The request could not be read.")
		return e, in, false
	}
	in.To = strings.TrimSpace(in.To)
	return e, in, true
}

// optionalReason trims a reason that may be left out (S20 answers 4: for the other moves by hand).
func optionalReason(s string) (string, string) {
	s = strings.TrimSpace(s)
	if len(s) > maxReasonLen {
		return "", "The reason is too long (1,000 characters at most)."
	}
	return s, ""
}

// requiredReason is a reason that must be given: for cancel, re-open and undo.
func requiredReason(s, missing string) (string, string) {
	s, msg := optionalReason(s)
	if msg == "" && s == "" {
		msg = missing
	}
	return s, msg
}

// statusDate reads the admission or discharge date: required, a real date.
func statusDate(s string, move episode.Move) (pgtype.Date, string) {
	what := "admission"
	if move == episode.Discharge {
		what = "discharge"
	}
	d, ok := optionalDate(s)
	if !ok || !d.Valid {
		return d, "Enter the " + what + " date as a date."
	}
	return d, ""
}

// applyStatus makes the change in one transaction: the episode is locked, its revision and the
// transition table checked against it as it is now, then the status, the history and the General
// notes are written, with what goes with the move (the dates, the patient's side of a cancel).
func (s *server) applyStatus(w http.ResponseWriter, r *http.Request, e db.GetEpisodeRow, c statusChange) {
	ctx := r.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		serverError(w, "begin", err)
		return
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)
	now, err := q.LockEpisodeStatus(ctx, e.ID)
	if err != nil {
		serverError(w, "lock episode", err)
		return
	}
	if now.Revision != c.revision {
		writeStale(w)
		return
	}
	from := now.Status
	// An archived episode is read-only: only un-archive changes it (S22 answers 2). Un-archive's
	// target is the status it was archived from, exactly.
	if from == episode.Archived && c.move != episode.Unarchive {
		writeError(w, http.StatusConflict, archivedMsg)
		return
	}
	if c.move == episode.Unarchive {
		if from != episode.Archived || now.ArchivedFrom == nil {
			writeError(w, http.StatusConflict, "This episode isn't archived.")
			return
		}
		c.to = *now.ArchivedFrom
	}
	var undo *db.LatestUndoableRow
	if c.move == episode.Undo {
		latest, err := q.LatestUndoable(ctx, e.ID)
		switch {
		case err == nil:
			undo = &latest
			c.to, _ = episode.UndoTarget(from, &episode.Event{Move: episode.Move(latest.Move), From: latest.FromStatus, To: latest.ToStatus})
		case !errors.Is(err, pgx.ErrNoRows):
			serverError(w, "latest status change", err)
			return
		}
		if c.to == "" {
			writeError(w, http.StatusConflict, "There's no status change to undo.")
			return
		}
	} else if _, err := episode.Check(from, c.to, c.move, here(r).Role); err != nil {
		writeStatusRefusal(w, err, from, c)
		return
	}
	// A rule asked for the anaesthetist's ASA grade before Ready for admission (S43). Un-archive
	// restores exactly the status the episode was archived from, so it isn't held back.
	if c.to == episode.ReadyForAdmission && c.move != episode.Unarchive && now.AnaesthetistAsaRequiredBy != nil {
		grade, err := countingGrade(ctx, q, e.ID) // S44b: the grade that counts
		if err != nil {
			serverError(w, "anaesthetist's grade", err)
			return
		}
		if needsAnaesthetistASA(now.AnaesthetistAsaRequiredBy, grade) {
			writeError(w, http.StatusConflict, triage.NeedsAnaesthetistASA)
			return
		}
	}

	set := db.SetEpisodeStatusParams{ID: e.ID, Status: c.to, AdmittedAt: now.AdmittedAt, DischargedAt: now.DischargedAt,
		CancelReason: c.cancel, Reopen: c.move == episode.Reopen,
		// A change that sends its own message ends a held one (S44a); others keep it (S44c).
		EndWait: episode.StatusMessage(c.move, c.to) != ""}
	note := ""
	switch c.move {
	case episode.Archive:
		set.ArchivedFrom, set.CancelReason = &from, now.CancelReason // a cancelled episode keeps its reason
		note = withReason("Episode archived", c.reason)
	case episode.Unarchive:
		set.CancelReason = now.CancelReason
		note = withReason("Episode un-archived, back to "+episode.Labels[c.to], c.reason)
	case episode.Admit:
		if c.date.Time.After(dateToday(s.today(now.Timezone))) {
			writeError(w, http.StatusBadRequest, "The admission date can't be in the future.")
			return
		}
		set.AdmittedAt = c.date
		note = "Status changed to Admitted (admission date " + dateString(c.date) + ")"
	case episode.Discharge:
		switch {
		case c.date.Time.After(dateToday(s.today(now.Timezone))):
			writeError(w, http.StatusBadRequest, "The discharge date can't be in the future.")
			return
		case now.AdmittedAt.Valid && c.date.Time.Before(now.AdmittedAt.Time):
			writeError(w, http.StatusBadRequest, "The discharge date can't be before the admission date ("+dateString(now.AdmittedAt)+").")
			return
		}
		set.DischargedAt = c.date
		note = "Status changed to Discharged (discharge date " + dateString(c.date) + ")"
	case episode.Cancel:
		note = "Episode cancelled: " + c.reason
	case episode.Reopen:
		note = "HQ review re-opened: " + c.reason
	case episode.Undo:
		// Stepping back an admission or a discharge takes its date away with it.
		if from == episode.Admitted {
			set.AdmittedAt = pgtype.Date{}
		}
		if from == episode.Discharged {
			set.DischargedAt = pgtype.Date{}
		}
		note = "Status change undone, back to " + episode.Labels[c.to] + ": " + c.reason
	default:
		note = withReason("Status changed to "+episode.Labels[c.to], c.reason)
	}
	uid := currentUser(r).ID
	if err := q.SetEpisodeStatus(ctx, set); err != nil {
		serverError(w, "set status", err)
		return
	}
	if undo != nil {
		if err := q.MarkUndone(ctx, undo.ID); err != nil {
			serverError(w, "mark undone", err)
			return
		}
	}
	if err := recordStatus(ctx, q, e.ID, c.move, from, c.to, c.reason, uid, note); err != nil {
		serverError(w, "status history", err)
		return
	}
	if c.move == episode.Cancel {
		if err := q.RevokeEpisodeInvites(ctx, uuid.NullUUID{UUID: e.ID, Valid: true}); err != nil {
			serverError(w, "revoke invites", err)
			return
		}
	}
	// Cancelling or archiving stops the follow-up (reminders, "not responding"); un-archiving
	// doesn't start it again (S22: staff can resend the invite). Archiving keeps the patient's
	// link, which opens nothing while the episode is archived, so un-archive restores it exactly.
	if c.move == episode.Cancel || c.move == episode.Archive {
		if err := q.FinishEpisodeJobs(ctx, uuid.NullUUID{UUID: e.ID, Valid: true}); err != nil {
			serverError(w, "stop follow-up", err)
			return
		}
	}
	// The PROMs follow-ups (S58, PRM-03): a discharge schedules them, its undo removes the ones
	// nobody started, and cancelling or archiving ends them (question 6; un-archive doesn't bring
	// them back). Each writes an automatic General notes line beside the move's own.
	if !s.followupsOnStatusChange(ctx, w, q, orgID(r), hospitalID(r), e.ID, c, from, now.Timezone) {
		return
	}
	if err := tx.Commit(ctx); err != nil {
		serverError(w, "commit", err)
		return
	}
	if stem := episode.StatusMessage(c.move, c.to); stem != "" {
		s.statusMessage(r, e.ID, stem, c.to) // EPI-08 (S21): a failure is noted, never refused
	}
	w.WriteHeader(http.StatusNoContent)
}

// followupsOnStatusChange does the pathway's side of a status change, in the move's own
// transaction (S58, widened in S60): a Discharge schedules the steps counted from it, an Undo from
// Discharged takes away the ones nobody has been asked for (the discharge date has just gone, so
// nothing counted from it has a date any more), and Cancel or Archive ends the open questionnaires.
// It answers the request itself on failure.
//
// Admission is not an anchor (S60 answers 3: listing, the POA date, the operation and discharge),
// so its move changes nothing here.
func (s *server) followupsOnStatusChange(ctx context.Context, w http.ResponseWriter, q *db.Queries,
	org, hospital, episodeID uuid.UUID, c statusChange, from string, zone *string) bool {
	note := ""
	switch {
	case c.move == episode.Discharge, c.move == episode.Undo && from == episode.Discharged:
		var err error
		if note, err = s.scheduleSteps(ctx, q, org, hospital, episodeID, causeDischarge); err != nil {
			serverError(w, "schedule the pathway", err)
			return false
		}
	default:
		if reason := followupStatusReason(c.move); reason != "" {
			var err error
			if note, err = closeFollowups(ctx, q, episodeID, reason); err != nil {
				serverError(w, "stop PROMs follow-ups", err)
				return false
			}
		}
	}
	if note == "" {
		return true
	}
	if err := q.AddAutomaticEpisodeEventNow(ctx, db.AddAutomaticEpisodeEventNowParams{EpisodeID: episodeID, Text: note}); err != nil {
		serverError(w, "note", err)
		return false
	}
	return true
}

// withReason is a General notes line with the reason after it, if one was given.
func withReason(note, reason string) string {
	if reason == "" {
		return note
	}
	return note + ": " + reason
}

// statusMessage sends the patient the hospital's message for the new status, if it's switched on
// there (S21 answers 4), and notes in the General notes how it went. The move is already saved, so
// a failure is noted and logged, never refused.
func (s *server) statusMessage(r *http.Request, eid uuid.UUID, stem, status string) {
	by, what := currentUser(r).ID, episode.Labels[status]+" message"
	res, on, err := s.inviter.SendStatus(context.WithoutCancel(r.Context()), eid, stem, status) // the move is saved: finish what's started
	if err != nil {
		log.Printf("status message for episode %s: %v", eid, err)
		s.event(r, eid, what+" not sent: something went wrong.", by)
		return
	}
	if on {
		s.event(r, eid, res.Note(what+" sent", what+" not sent"), by)
	}
}

// automaticStatusMessage is statusMessage for a move nobody made by hand (S42: auto-triage): the
// General notes lines are automatic, whoever sent the HQ.
func (s *server) automaticStatusMessage(ctx context.Context, eid uuid.UUID, status string) {
	what := episode.Labels[status] + " message"
	note := func(text string) {
		if err := s.q.AddAutomaticEpisodeEventNow(ctx, db.AddAutomaticEpisodeEventNowParams{EpisodeID: eid, Text: text}); err != nil {
			log.Printf("episode event: %v", err)
		}
	}
	ctx = context.WithoutCancel(ctx) // the move is saved: finish what's started
	res, on, err := s.inviter.SendStatus(ctx, eid, episode.StatusMessage(episode.AutoTriage, status), status)
	if err != nil {
		log.Printf("status message for episode %s: %v", eid, err)
		note(what + " not sent: something went wrong.")
		return
	}
	if on {
		note(res.Note(what+" sent", what+" not sent"))
	}
}

// triageChecked is POST …/episodes/{eid}/triage-checked {revision} (S42 answers 1): a clinician
// at the hospital has looked at an auto-triaged episode. Who and when are recorded, with a General
// notes line, and it leaves the Auto-triaged worklist. If the HQ held the patient's message for this
// (answers 2), it goes now, as long as the episode is still where the rule moved it.
func (s *server) triageChecked(w http.ResponseWriter, r *http.Request) {
	e, in, ok := s.readStatusRequest(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		serverError(w, "begin", err)
		return
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)
	now, err := q.LockEpisodeTriage(ctx, e.ID)
	if err != nil {
		serverError(w, "lock episode", err)
		return
	}
	switch {
	case now.TriageCheckedAt.Valid && now.Status != episode.Archived && now.Status != episode.Cancelled:
		// S44a (S42 test report 2): say what happened; "stale", so the page reloads to "Checked by…".
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Someone checked this while you had it open.", "code": "stale"})
		return
	case now.Revision != *in.Revision:
		writeStale(w)
		return
	case now.Status == episode.Archived:
		writeError(w, http.StatusConflict, archivedMsg)
		return
	case now.Status == episode.Cancelled:
		writeError(w, http.StatusConflict, cancelledMsg)
		return
	case !now.TriagedAt.Valid:
		writeError(w, http.StatusConflict, "This episode wasn't auto-triaged, so there's nothing to check.")
		return
	}
	uid := currentUser(r).ID
	if err := q.CheckEpisodeTriage(ctx, db.CheckEpisodeTriageParams{ID: e.ID, UserID: uuid.NullUUID{UUID: uid, Valid: true}}); err != nil {
		serverError(w, "check triage", err)
		return
	}
	if err := q.AddEpisodeEvent(ctx, db.AddEpisodeEventParams{EpisodeID: e.ID, Kind: "event", Text: "Auto-triage checked",
		UserID: uuid.NullUUID{UUID: uid, Valid: true}}); err != nil {
		serverError(w, "note", err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		serverError(w, "commit", err)
		return
	}
	// The held message fits only while the episode is still at the status it tells the patient about.
	if stem := episode.StatusMessage(episode.AutoTriage, now.Status); now.TriageMessagePending && stem != "" {
		s.statusMessage(r, e.ID, stem, now.Status)
	}
	w.WriteHeader(http.StatusNoContent)
}

// needsAnaesthetistASA reports whether a rule's requirement of the anaesthetist's ASA grade (S43) is
// unmet: a rule asked for it and no anaesthetist's grade counts (S44b: grade is countingGrade's).
func needsAnaesthetistASA(requiredBy *string, grade *int32) bool {
	return requiredBy != nil && grade == nil
}

// writeStatusRefusal answers a move the table refuses: 403 for a role too low, else 409.
func writeStatusRefusal(w http.ResponseWriter, err error, from string, c statusChange) {
	switch {
	case errors.Is(err, episode.ErrRole) && c.move == episode.Reopen:
		writeError(w, http.StatusForbidden, "Only a super clinician or an admin can re-open the HQ review.")
	case errors.Is(err, episode.ErrRole) && c.move == episode.Archive:
		writeError(w, http.StatusForbidden, "Only a super clinician or an admin can archive an episode.")
	case errors.Is(err, episode.ErrRole) && c.move == episode.Unarchive:
		writeError(w, http.StatusForbidden, "Only a super clinician or an admin can un-archive an episode.")
	case errors.Is(err, episode.ErrRole):
		writeError(w, http.StatusForbidden, "Your role can't make this change.")
	case from == episode.Cancelled:
		writeError(w, http.StatusConflict, cancelledMsg)
	case c.move == episode.Reopen:
		writeError(w, http.StatusConflict, "The HQ review can be re-opened only after it's complete and before admission.")
	case c.move == episode.Cancel:
		writeError(w, http.StatusConflict, "A discharged episode can't be cancelled.")
	default:
		writeError(w, http.StatusConflict, "This episode is "+labelOf(from)+", so its status can't be changed to "+labelOf(c.to)+".")
	}
}

func labelOf(status string) string {
	if l, ok := episode.Labels[status]; ok {
		return l
	}
	return "“" + status + "”"
}

// recordStatus writes one change to the status history (EPI-03) and its General notes line.
// user is uuid.Nil for the patient. from is "" for the first status (create).
func recordStatus(ctx context.Context, q *db.Queries, eid uuid.UUID, move episode.Move, from, to, reason string, user uuid.UUID, note string) error {
	var fromStatus *string
	if from != "" {
		fromStatus = &from
	}
	who := uuid.NullUUID{UUID: user, Valid: user != uuid.Nil}
	if err := q.AddStatusEvent(ctx, db.AddStatusEventParams{EpisodeID: eid, Move: string(move), FromStatus: fromStatus, ToStatus: to,
		Reason: reason, UserID: who}); err != nil {
		return err
	}
	if note == "" {
		return nil
	}
	return q.AddEpisodeEvent(ctx, db.AddEpisodeEventParams{EpisodeID: eid, Kind: "event", Text: note, UserID: who})
}

// statusView is what the episode page shows about the status: the moves this user may make
// from here (the status control offers only these), the undo if there's one, the un-archive if
// it's archived and this user may (S22), and the history.
type statusView struct {
	Moves     []episode.Option         `json:"moves"`
	Undo      *undoOption              `json:"undo"`
	Unarchive *undoOption              `json:"unarchive"`
	History   []db.ListStatusEventsRow `json:"statusHistory"`
}

// undoOption is the undo the control offers: back to `to`, from the current status. Blocked: why
// it's refused for now (S43: back to Ready for admission while the anaesthetist's ASA is required).
type undoOption struct {
	To      string `json:"to"`
	Label   string `json:"label"`
	Blocked string `json:"blocked,omitempty"`
}

func (s *server) statusView(ctx context.Context, e db.GetEpisodeRow, who role.Role) (statusView, error) {
	v := statusView{Moves: episode.Options(e.Status, who)}
	if v.Moves == nil {
		v.Moves = []episode.Option{}
	}
	for i, m := range v.Moves { // S43: offered, but refused until the rule's requirement is met; the control says why
		if m.To == episode.ReadyForAdmission && needsAnaesthetistASA(e.AnaesthetistAsaRequiredBy, e.AnaesthetistAsa) {
			v.Moves[i].Blocked = triage.NeedsAnaesthetistASA
		}
	}
	if e.ArchivedFrom != nil {
		if _, err := episode.Check(e.Status, *e.ArchivedFrom, episode.Unarchive, who); err == nil {
			v.Unarchive = &undoOption{To: *e.ArchivedFrom, Label: episode.Labels[*e.ArchivedFrom]}
		}
	}
	latest, err := s.q.LatestUndoable(ctx, e.ID)
	switch {
	case err == nil:
		if to, ok := episode.UndoTarget(e.Status, &episode.Event{Move: episode.Move(latest.Move), From: latest.FromStatus, To: latest.ToStatus}); ok && who.AtLeast(role.Clinician) {
			v.Undo = &undoOption{To: to, Label: episode.Labels[to]}
			if to == episode.ReadyForAdmission && needsAnaesthetistASA(e.AnaesthetistAsaRequiredBy, e.AnaesthetistAsa) {
				v.Undo.Blocked = triage.NeedsAnaesthetistASA // verification 1, finding 2
			}
		}
	case !errors.Is(err, pgx.ErrNoRows):
		return v, err
	}
	v.History, err = s.q.ListStatusEvents(ctx, e.ID)
	if v.History == nil {
		v.History = []db.ListStatusEventsRow{}
	}
	return v, err
}

// today's date at a hospital, as a date (midnight UTC), to compare entered dates with.
func dateToday(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
