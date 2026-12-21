package httpapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/episode"
	"github.com/rlamba89/poised/apps/api/internal/pathway"
	"github.com/rlamba89/poised/apps/api/internal/proms"
)

// Stopping and starting an episode's questionnaires (plan C9, session S58; PRM-04), and ending
// them when the episode does.
//
// Scheduling them is pathway_episode.go's (S60): the forms are written from the episode's own
// steps whenever one of its anchor dates moves. The episode keeps its status (S58 question 1):
// no `recovery` status. It stays Discharged, marked "PROMs follow-up" while one asked after
// discharge is open, on the worklist of that name, and auto-archive waits for the last one.
//
// The opt-out is per episode (question 4) and stops the **questionnaires only** (S60 answers 5):
// a pathway's information still appears on the patient's home and its tasks still come, because a
// task is the hospital's own work and information is something the patient opens themselves.

// closeFollowups ends every open follow-up without an answer (S58 question 6: the episode was
// cancelled or archived) and returns the General notes line to write, or "" if there was none.
// The caller stops the job itself (FinishEpisodeJobs stops all of the episode's).
func closeFollowups(ctx context.Context, q *db.Queries, episodeID uuid.UUID, reason string) (string, error) {
	rows, err := q.CloseOpenFollowups(ctx, db.CloseOpenFollowupsParams{EpisodeID: episodeID,
		Status: proms.FormClosed, Reason: &reason})
	if err != nil {
		return "", err
	}
	ended := make(endedForms, 0, len(rows))
	for _, r := range rows {
		ended = append(ended, formPoint(r.PromsAt, r.PromsDays))
	}
	return pathway.ClosedNote(int64(len(ended)), pathway.AfterDischarge(ended), reason), nil
}

// endedForms are the time points of the questionnaires a change has just ended or reopened: that
// is all the General notes line needs, because the only thing it turns on is whether every one of
// them is a PROMs follow-up after discharge (S61 test report 1, F4: a pathway asks some of them
// before the operation, where "PROMs follow-up" is wrong).
type endedForms []pathway.Step

// note is the line about them: "PROMs follow-up open again", "2 questionnaires open again".
func (f endedForms) note(what string) string {
	return pathway.FormsNote(int64(len(f)), pathway.AfterDischarge(f), what)
}

// formPoint is one ended questionnaire's time point as the wording reads it.
func formPoint(at string, days int32) pathway.Step {
	return pathway.Step{Kind: pathway.Form, Anchor: at, Days: int(days)}
}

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

// S60 verification 1, finding 2: none of these names a point in the care, because the opt-out
// covers every questionnaire the pathway asks for — some of them before the operation (the 15 Dec
// decision; the panel's own words, the templates and the closed reasons were fixed in S60).
const (
	promsHospitalOff    = "PROMs aren't switched on at this hospital."
	promsAlreadyStopped = "These questionnaires are already stopped."
	promsNotStopped     = "These questionnaires aren't stopped."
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
		rows, err := q.CloseOpenFollowups(ctx, db.CloseOpenFollowupsParams{EpisodeID: episodeID, Status: status, Reason: &why})
		if err != nil {
			serverError(w, "stop follow-ups", err)
			return false
		}
		closed := make(endedForms, 0, len(rows))
		for _, r := range rows {
			closed = append(closed, formPoint(r.PromsAt, r.PromsDays))
		}
		// The job keeps going for the information and the task steps, which the opt-out doesn't
		// touch (S60 answers 5); it ends only if nothing at all is left to do.
		if err := s.pointPathwayJob(ctx, q, episodeID, true, s.clock.Now()); err != nil {
			serverError(w, "stop follow-ups", err)
			return false
		}
		note = withReason("Questionnaires stopped", reason)
		if len(closed) > 0 {
			note += ". " + closed.note("still waiting: now Opted out")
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
		rows, err := q.ReopenFollowups(ctx, db.ReopenFollowupsParams{EpisodeID: episodeID, Now: now})
		if err != nil {
			serverError(w, "start follow-ups", err)
			return false
		}
		back := make(endedForms, 0, len(rows))
		for _, r := range rows {
			back = append(back, formPoint(r.PromsAt, r.PromsDays))
		}
		if err := s.pointPathwayJob(ctx, q, episodeID, false, now); err != nil {
			serverError(w, "start follow-ups", err)
			return false
		}
		note = withReason("Questionnaires started again", reason)
		if len(back) > 0 {
			note += ". " + back.note("open again")
		}
		return true
	})
	if !ok {
		return false
	}
	s.event(r, episodeID, note, by)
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
	e, in, ok := s.readPromsOptOut(w, r, "Say why the questionnaires are being stopped.")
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
	e, in, ok := s.readPromsOptOut(w, r, "Say why the questionnaires are being started again.")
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
