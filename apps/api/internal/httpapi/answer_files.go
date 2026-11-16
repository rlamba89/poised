package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/chapter"
	"github.com/rlamba89/poised/apps/api/internal/db"
)

// The HQ's "Upload a file" question (plan C8, session S52; FIL-02, FIL-03, A-14). Its file goes into
// the episode's files as the patient's own upload (the S51 routes; staff filling in for the patient
// use …/patient-form/files, below), and the answer holds only [{fileId, name}]. So every save of HQ
// answers checks what files they name (chapter.FileRefs walks the JSON, never evaluates):
//
//   - only files on this episode that its patient added (or staff on their behalf), under their own
//     names; anything else is a 400, as is the old base64 answer;
//   - the patient's save (or staff's on their behalf) may not name a removed file it didn't already
//     hold; a file its answers no longer hold (taken out, or cleared because a condition hid the
//     question, S44c) is marked removed in the record (never deleted), by the patient (no user) or
//     the staff member. The patient may change or remove it until they send (S52 answers 2); their
//     own take-out adds no General notes line (they're still deciding), staff's does. Once sent, the
//     answers are frozen, so no file can be taken out;
//   - the clinician's Validate copy only keeps the patient's files (it may still name one removed
//     since: it's the patient's answer).

const (
	fileAnswerBad   = "A file answer isn't one this form sends. Reload the page and add the file again."
	fileAnswerNotOk = "This file isn't one added to this questionnaire. Remove it and add it again."
	fileAnswerGone  = "This file has been removed, so it can't be added to an answer again. Add the file again."
)

// answerFileCheck is one save's files: those named now, those the saved answers named, and the
// rows of both on this episode.
type answerFileCheck struct {
	questions map[string]string
	now, was  []chapter.FileRef
	rows      map[uuid.UUID]db.AnswerFilesRow
}

// fileRefsOf reads the files a save names, answering 400 itself for a bad shape.
func fileRefsOf(w http.ResponseWriter, content json.RawMessage, data map[string]json.RawMessage) (map[string]string, []chapter.FileRef, bool) {
	questions, err := chapter.FileQuestions(content)
	if err != nil {
		serverError(w, "file questions", err)
		return nil, nil, false
	}
	refs, err := chapter.FileRefs(data, questions)
	if err != nil {
		writeError(w, http.StatusBadRequest, fileAnswerBad)
		return nil, nil, false
	}
	return questions, refs, true
}

// loadAnswerFiles reads the rows of every file named now or before.
func loadAnswerFiles(r *http.Request, q db.Querier, org, episodeID uuid.UUID, c *answerFileCheck) error {
	var ids []uuid.UUID
	for _, ref := range append(append([]chapter.FileRef{}, c.now...), c.was...) {
		ids = append(ids, ref.ID)
	}
	c.rows = map[uuid.UUID]db.AnswerFilesRow{}
	if len(ids) == 0 {
		return nil
	}
	rows, err := q.AnswerFiles(r.Context(), db.AnswerFilesParams{EpisodeID: episodeID, OrgID: org, Ids: ids})
	for _, row := range rows {
		c.rows[row.ID] = row
	}
	return err
}

// problem is why the files named now can't be saved for this patient, or "". newOnly: a removed
// file may be named only if the saved answers held it already (the patient's form).
func (c *answerFileCheck) problem(patient uuid.UUID, newOnly bool) string {
	held := map[uuid.UUID]bool{}
	for _, ref := range c.was {
		held[ref.ID] = true
	}
	for _, ref := range c.now {
		row, ok := c.rows[ref.ID]
		if !ok || !row.UploadedByPatient.Valid || row.UploadedByPatient.UUID != patient || row.Name != ref.Name {
			return fileAnswerNotOk
		}
		if newOnly && row.Removed && !held[ref.ID] {
			return fileAnswerGone
		}
	}
	return ""
}

// dropped are the patient's files the saved answers held and these don't, still standing.
func (c *answerFileCheck) dropped(patient uuid.UUID) []chapter.FileRef {
	kept := map[uuid.UUID]bool{}
	for _, ref := range c.now {
		kept[ref.ID] = true
	}
	var out []chapter.FileRef
	for _, ref := range c.was {
		row, ok := c.rows[ref.ID]
		if !kept[ref.ID] && ok && row.UploadedByPatient.Valid && row.UploadedByPatient.UUID == patient && !row.Removed {
			out = append(out, ref)
		}
	}
	return out
}

// removedReason is the reason kept with a file taken out of an answer.
func (c *answerFileCheck) removedReason(ref chapter.FileRef) string {
	if title := c.questions[ref.Question]; title != "" {
		return "Taken out of the answer to “" + title + "”."
	}
	return "Taken out of the questionnaire's answers."
}

// savePatientFileAnswers is saveForm for a Question Set with file questions, or answers naming
// files: in one transaction, the saved answers are read (locked), the files checked, the answers
// saved, and the files no longer held marked removed. It answers itself; false if it refused.
func (s *server) savePatientFileAnswers(w http.ResponseWriter, r *http.Request, f form, cid uuid.UUID, raw []byte, in answersInput, c *answerFileCheck) (int32, bool) {
	var rev int32
	ok := s.inTx(w, r, func(q *db.Queries) bool {
		ctx := r.Context()
		old, err := q.PatientSetAnswers(ctx, db.PatientSetAnswersParams{FormID: f.FormID, ChapterID: cid})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			serverError(w, "saved answers", err)
			return false
		}
		if len(old) > 0 {
			var was map[string]json.RawMessage
			if json.Unmarshal(old, &was) == nil {
				c.was = chapter.HeldFileRefs(was, c.questions) // an item that isn't a file names none (N2)
			}
		}
		if err := loadAnswerFiles(r, q, f.OrgID, f.ID, c); err != nil {
			serverError(w, "answer files", err)
			return false
		}
		if msg := c.problem(f.PatientID, true); msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return false
		}
		rev, err = q.SavePatientAnswers(ctx, db.SavePatientAnswersParams{
			FormID: f.FormID, ChapterID: cid, Data: raw, Revision: *in.Revision, Cleared: in.Cleared,
			EnteredBy: uuid.NullUUID{UUID: f.enteredBy, Valid: f.enteredBy != uuid.Nil},
		})
		if errors.Is(err, pgx.ErrNoRows) {
			answerSaveConflict(w, f)
			return false
		}
		if err != nil {
			serverError(w, "save answers", err)
			return false
		}
		by := uuid.NullUUID{UUID: f.enteredBy, Valid: f.enteredBy != uuid.Nil} // NULL: the patient
		for _, ref := range c.dropped(f.PatientID) {
			reason := c.removedReason(ref)
			n, err := q.RemoveAnswerFile(ctx, db.RemoveAnswerFileParams{UserID: by, Reason: reason, ID: ref.ID, EpisodeID: f.ID,
				OrgID: f.OrgID, PatientID: uuid.NullUUID{UUID: f.PatientID, Valid: true}})
			// S52 answers 2 (Rahul): the patient's own take-out gets no General notes line (they're
			// still deciding until they send); staff's on their behalf keeps one.
			if err == nil && n > 0 && by.Valid {
				err = q.AddEpisodeEvent(ctx, db.AddEpisodeEventParams{EpisodeID: f.ID, Kind: "event",
					Text: "File removed: " + ref.Name + ": " + reason, UserID: by})
			}
			if err != nil {
				serverError(w, "remove answer file", err)
				return false
			}
		}
		return true
	})
	return rev, ok
}

// answerSaveConflict is the 409 of a patient's save that wasn't kept: sent already, or stale.
func answerSaveConflict(w http.ResponseWriter, f form) {
	if f.PatientSubmittedAt.Valid {
		writeError(w, http.StatusConflict, "These answers have already been sent, so they can't be changed here.")
	} else {
		writeError(w, http.StatusConflict, staleAnswersMsg)
	}
}

// Staff filling in the HQ for the patient (PAT-09) add the file question's file on their behalf:
//
//   - POST …/episodes/{eid}/patient-form/files/upload-url {name, contentType, size}: as the patient's;
//   - POST …/episodes/{eid}/patient-form/files {key, name, contentType, size}: recorded as the
//     patient's own upload (shared, uploaded_by_patient), entered by the staff member, with a
//     General notes line by them.
//
// Any clinician at the hospital, while the episode is open, the HQ isn't sent yet (409; verification
// 1, N4) and files are on (403 otherwise).

// behalfFileForm is {eid} at the staff member's hospital, open, with files on.
func (s *server) behalfFileForm(w http.ResponseWriter, r *http.Request) (form, bool) {
	f, ok := s.loadStaffForm(w, r)
	if !ok {
		return f, false
	}
	if msg := readOnly(f.Status); msg != "" {
		writeError(w, http.StatusConflict, msg)
		return f, false
	}
	// Only while the patient's answers can change: once sent, a file could be in no answer
	// (S52 verification 1, N4). Staff's own Files card is for anything after.
	if f.PatientSubmittedAt.Valid {
		writeError(w, http.StatusConflict, "These answers have already been sent, so no file can be added to them. Use the episode's Files card instead.")
		return f, false
	}
	return f, s.filesFeature(w, r, f.OrgID, f.HospitalID)
}

func (s *server) behalfFileUploadURL(w http.ResponseWriter, r *http.Request) {
	if f, ok := s.behalfFileForm(w, r); ok {
		s.signFileUpload(w, r, f.OrgID, f.ID, f.Status)
	}
}

func (s *server) behalfRecordFile(w http.ResponseWriter, r *http.Request) {
	f, ok := s.behalfFileForm(w, r)
	if !ok {
		return
	}
	var in fileIn
	if !readJSON(w, r, 4<<10, &in) {
		return
	}
	id, ok := s.keepUpload(w, r, upload{org: f.OrgID, episode: f.ID, status: f.Status, patient: f.PatientID, user: f.enteredBy}, in)
	if ok {
		writeJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
	}
}
