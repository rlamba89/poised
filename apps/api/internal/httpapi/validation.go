package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/chapter"
	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/episode"
	"github.com/rlamba89/poised/apps/api/internal/evaluate"
	"github.com/rlamba89/poised/apps/api/internal/logic"
)

// Step 4 of plan-workflow.md: the clinician validates each Question Set, correcting the
// patient's answers and filling in their own questions, then completes the HQ review.

// episodeHQ returns every Question Set of the episode's version, in full, with both actors'
// answers: the patient's (frozen once submitted) and the clinician's (final). With them go the
// clinical logic number the version was published with and, once the HQ has been sent, what the
// stored result says about itself (S66): the build and the logic number that worked it out, which
// is how a clinician or Preopsis support can tell which of our rules gave this HQ its result.
func (s *server) episodeHQ(w http.ResponseWriter, r *http.Request) {
	e, ok := s.loadEpisode(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	chapters, err := s.q.ListVersionChapters(ctx, e.VersionID)
	if err != nil {
		serverError(w, "list chapters", err)
		return
	}
	answers, err := s.q.ListEpisodeAnswers(ctx, e.HqFormID)
	if err != nil {
		serverError(w, "list answers", err)
		return
	}
	out := map[string]any{"chapters": chapters, "answers": answers, "logic": logic.Of(int(e.VersionLogic))}
	checks, err := s.q.GetFormChecks(ctx, e.HqFormID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		serverError(w, "form checks", err)
		return
	} else if err == nil && checks.EvaluatorVersion != nil && checks.Logic != nil {
		out["checks"] = map[string]any{"evaluator": *checks.EvaluatorVersion, "logic": *checks.Logic}
	}
	writeJSON(w, http.StatusOK, out)
}

// staleAnswersMsg answers a save whose revision isn't the row's current one: another tab, device
// or person has saved the Question Set since this one loaded it (S02a).
const staleAnswersMsg = "These answers were changed somewhere else since you opened them. Reload to see the latest; your last change was not saved."

// answersInput is the body of an answers save, the clinician's or the patient's.
type answersInput struct {
	Data      map[string]json.RawMessage `json:"data"`
	Validated bool                       `json:"validated"` // the clinician's only
	// Cleared marks the patient's form's own save that only removes answers another set's change
	// hid (S44c, answer 8): it doesn't stop Start fresh. The patient's only.
	Cleared bool `json:"cleared"`
	// Revision is the one the browser loaded or last saved: 0 for a Question Set it has no row for.
	Revision *int32 `json:"revision"`
}

// validate returns a plain-language problem, or "".
func (in *answersInput) validate() string {
	if in.Revision == nil || *in.Revision < 0 {
		return "The request could not be read."
	}
	if in.Data == nil {
		in.Data = map[string]json.RawMessage{}
	}
	return ""
}

// saveClinicianAnswers saves the clinician's answers for one Question Set, and stamps it as
// validated when `validated` is true. The browser has checked required questions (plan 2.1).
// It answers with the new revision, or 409 if the revision sent is stale.
func (s *server) saveClinicianAnswers(w http.ResponseWriter, r *http.Request) {
	e, ok := s.loadEpisode(w, r)
	if !ok {
		return
	}
	cid, ok := pathID(w, r, "cid", chapterNotFound)
	if !ok {
		return
	}
	c, err := s.q.GetVersionChapter(r.Context(), db.GetVersionChapterParams{ID: cid, VersionID: e.VersionID})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, chapterNotFound)
		return
	} else if err != nil {
		serverError(w, "get chapter", err)
		return
	}
	var in answersInput
	if !readJSON(w, r, chapter.MaxContentBytes, &in) {
		return
	}
	if msg := in.validate(); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	// S52: the clinician's copy keeps only the patient's own files (answer_files.go).
	_, refs, ok := fileRefsOf(w, c.Content, in.Data)
	if !ok {
		return
	}
	if len(refs) > 0 {
		check := answerFileCheck{now: refs}
		if err := loadAnswerFiles(r, s.q, orgID(r), e.ID, &check); err != nil {
			serverError(w, "answer files", err)
			return
		}
		if msg := check.problem(e.PatientID, false); msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
	}
	raw, err := json.Marshal(in.Data)
	if err != nil {
		serverError(w, "encode answers", err)
		return
	}
	rev, err := s.q.SaveClinicianAnswers(r.Context(), db.SaveClinicianAnswersParams{
		FormID: e.HqFormID, ChapterID: cid, Data: raw, Validated: in.Validated, Revision: *in.Revision,
		UpdatedBy: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		// The status as it is now (S44c, S44a verification 3): a save that waited for a Complete
		// review is refused because the review is complete, not because someone else saved.
		status := e.Status
		if now, err := s.q.GetEpisode(r.Context(), db.GetEpisodeParams{ID: e.ID, HospitalID: hospitalID(r)}); err == nil {
			status = now.Status
		}
		if status != episode.ReadyForReview {
			writeError(w, http.StatusConflict, notInReview(status))
		} else {
			writeError(w, http.StatusConflict, staleAnswersMsg)
		}
		return
	}
	if err != nil {
		serverError(w, "save answers", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int32{"revision": rev})
}

// completeReview moves the episode to Ready for POA, through the transition table (S20). The
// browser enables it once every Question Set shown is validated; Go checks the same (S44): it asks
// the evaluate service which sets are shown for the answers that count now, and refuses while one
// has no validated copy. If the service can't be reached, it's allowed as before S44 (the browser's
// check stands), with an EVALUATE_FAILED line logged.
func (s *server) completeReview(w http.ResponseWriter, r *http.Request) {
	e, ok := s.loadEpisode(w, r)
	if !ok {
		return
	}
	if _, err := episode.Check(e.Status, episode.ReadyForPOA, episode.CompleteReview, here(r).Role); err != nil {
		writeError(w, http.StatusConflict, reviewNotOpen(e.Status, e.ReviewCompletedAt.Valid))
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
	uid := currentUser(r).ID
	n, err := q.CompleteReview(ctx, db.CompleteReviewParams{ID: e.ID, ReviewCompletedBy: uuid.NullUUID{UUID: uid, Valid: true}})
	if err != nil {
		serverError(w, "complete review", err)
		return
	}
	if n == 0 { // moved on meanwhile: say where to, as it is now (S44c)
		status, reviewed := episode.ReadyForPOA, true
		if now, err := s.q.GetEpisode(ctx, db.GetEpisodeParams{ID: e.ID, HospitalID: hospitalID(r)}); err == nil {
			status, reviewed = now.Status, now.ReviewCompletedAt.Valid
		}
		writeError(w, http.StatusConflict, reviewNotOpen(status, reviewed))
		return
	}
	// After the move, in its transaction (the episode's row is locked), so the stamps read are the
	// ones the review completes on; a refusal rolls the move back.
	if msg, err := s.unvalidatedSets(ctx, q, e); err != nil {
		serverError(w, "check validated", err)
		return
	} else if msg != "" {
		writeError(w, http.StatusConflict, msg)
		return
	}
	note := "HQ review completed by " + currentUser(r).Name
	if err := recordStatus(ctx, q, e.ID, episode.CompleteReview, episode.ReadyForReview, episode.ReadyForPOA, "", uid, note); err != nil {
		serverError(w, "status history", err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		serverError(w, "commit", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// reviewNotOpen is why Complete review is refused: notInReview's words, but a review already done
// says only that (S44a, S44 test report 1; "…so the answers can't be changed" is a save's wording),
// and an episode that moved on before anyone reviewed it (On hold, Not ready, or auto-triaged
// straight past Ready for review) says it isn't waiting any more (S44c, S44a verification 2).
func reviewNotOpen(status string, reviewed bool) string {
	switch {
	case status == episode.HQNotComplete || status == episode.Cancelled || status == episode.Archived:
		return notInReview(status)
	case reviewed:
		return "The HQ review is already complete."
	}
	return "This episode isn't waiting for review any more."
}

func notInReview(status string) string {
	switch status {
	case episode.HQNotComplete:
		return "The patient hasn't sent their answers yet."
	case episode.Cancelled:
		return cancelledMsg
	case episode.Archived:
		return archivedMsg
	}
	return "The HQ review is already complete, so the answers can't be changed."
}

// unvalidatedSets is why the review can't be completed yet, or "": a Question Set shown for the
// answers that count now (the clinician's copy where there is one, else the patient's: the episode
// page's allCurrentAnswers) has no validated copy (S44). Which sets are shown is the evaluate
// service's to say (Go never evaluates a condition); the patient is as on the day they sent, as
// the episode page's hqPatient. "" too when the service can't be reached (logged).
func (s *server) unvalidatedSets(ctx context.Context, q *db.Queries, e db.GetEpisodeRow) (string, error) {
	f, err := q.GetEpisodeForm(ctx, db.GetEpisodeFormParams{ID: e.ID})
	if err != nil {
		return "", err
	}
	chapters, err := q.ListVersionChapters(ctx, e.VersionID)
	if err != nil {
		return "", err
	}
	saved, err := q.ListEpisodeAnswers(ctx, e.HqFormID)
	if err != nil {
		return "", err
	}
	sent := s.clock.Now()
	if f.PatientSubmittedAt.Valid {
		sent = f.PatientSubmittedAt.Time
	}
	in := evaluate.ShownInput{FormID: e.HqFormID, Answers: map[uuid.UUID]json.RawMessage{},
		Patient: evaluate.Patient{Age: ageOn(e.DateOfBirth, s.inZone(f.Timezone, sent)), Sex: e.Sex}}
	for _, c := range chapters {
		in.Sets = append(in.Sets, evaluate.Set{ID: c.ID, Name: c.Name, Audience: c.Audience, Content: c.Content})
	}
	validated := map[uuid.UUID]bool{}
	for _, a := range saved {
		switch a.Actor {
		case "clinician":
			in.Answers[a.ChapterID] = a.Data
			validated[a.ChapterID] = a.ValidatedAt.Valid
		case "patient":
			if _, ok := in.Answers[a.ChapterID]; !ok {
				in.Answers[a.ChapterID] = a.Data
			}
		}
	}
	shown, err := s.eval.Shown(ctx, in)
	if err != nil {
		log.Printf("%s complete review, form %s: %v", evaluate.FailedMarker, e.HqFormID, err)
		return "", nil
	}
	var names []string
	for _, c := range chapters {
		if slices.Contains(shown, c.ID) && !validated[c.ID] {
			names = append(names, c.Name)
		}
	}
	switch len(names) {
	case 0:
		return "", nil
	case 1:
		return "Validate every Question Set first: " + quotedList(names) + " isn't validated.", nil
	}
	return "Validate every Question Set first: " + quotedList(names) + " aren't validated.", nil
}
