package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/files"
)

// The patient's files (plan C8, session S51; FIL-01, FIL-02), with their session, under each
// episode's card on their home (S51 answers 2):
//
//   - GET  /api/p/episodes/{eid}/files: the files shared with them and their own uploads, newest
//     shared first, never a hospital-only or removed one, and nothing about staff or storage; with
//     the types allowed and the size limit, so the page can explain a refusal before sending;
//   - POST /api/p/episodes/{eid}/files/upload-url {name, contentType, size}: a signed upload form,
//     as staff's (the same checks);
//   - POST /api/p/episodes/{eid}/files {key, name, contentType, size}: records it, always shared
//     (the hospital sees it) and marked as the patient's (uploaded_by_patient, their record), with a
//     General notes line that's theirs. They can't remove it (S51 answers 3): staff can;
//   - GET  /api/p/episodes/{eid}/files/{fid}/download: a short-lived link, as staff's. A file that
//     isn't shared with them, or is removed, is a 404, as an unknown one.
//
// Only while the episode is open: once it's cancelled or archived the home shows no Files, and
// every route refuses (403 from loadPatientForm, or 409), as staff can't change its files either.
// With the hospital's feature.files off, every route is a 403 and the home's filesOn is false.

const patientFilesClosed = "The hospital has closed this, so its files aren't shown here any more. Please contact them if you need a copy."

// patientFileEpisode is {eid} for the patient's session, open and with files on, or answered.
func (s *server) patientFileEpisode(w http.ResponseWriter, r *http.Request) (form, bool) {
	f, ok := s.loadPatientForm(w, r)
	if !ok {
		return f, false
	}
	if readOnly(f.Status) != "" { // archived but sent: their form is still theirs to view, its files aren't
		writeError(w, http.StatusConflict, patientFilesClosed)
		return f, false
	}
	return f, s.filesFeature(w, r, f.OrgID, f.HospitalID)
}

// patientFileRow is a file as the patient sees it.
type patientFileRow struct {
	ID                uuid.UUID `json:"id"`
	Name              string    `json:"name"`
	ContentType       string    `json:"contentType"`
	Size              int64     `json:"size"`
	SharedAt          time.Time `json:"sharedAt"`
	UploadedByPatient bool      `json:"uploadedByPatient"`
}

func (s *server) patientFiles(w http.ResponseWriter, r *http.Request) {
	f, ok := s.patientFileEpisode(w, r)
	if !ok {
		return
	}
	rows, err := s.q.ListPatientFiles(r.Context(), db.ListPatientFilesParams{EpisodeID: f.ID, OrgID: f.OrgID})
	if err != nil {
		serverError(w, "list files", err)
		return
	}
	out := []patientFileRow{}
	for _, x := range rows {
		out = append(out, patientFileRow{ID: x.ID, Name: x.Name, ContentType: x.ContentType, Size: x.Size, SharedAt: x.SharedAt, UploadedByPatient: x.UploadedByPatient})
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": out, "types": files.Types, "maxSize": files.MaxSize})
}

func (s *server) patientFileUploadURL(w http.ResponseWriter, r *http.Request) {
	f, ok := s.patientFileEpisode(w, r)
	if !ok {
		return
	}
	s.signFileUpload(w, r, f.OrgID, f.ID, f.Status)
}

func (s *server) patientRecordFile(w http.ResponseWriter, r *http.Request) {
	f, ok := s.patientFileEpisode(w, r)
	if !ok {
		return
	}
	var in fileIn
	if !readJSON(w, r, 4<<10, &in) {
		return
	}
	id, ok := s.keepUpload(w, r, upload{org: f.OrgID, episode: f.ID, status: f.Status, patient: f.PatientID}, in)
	if ok {
		writeJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
	}
}

func (s *server) patientDownloadFile(w http.ResponseWriter, r *http.Request) {
	f, ok := s.patientFileEpisode(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "fid", fileNotFound)
	if !ok {
		return
	}
	file, err := s.q.GetPatientFile(r.Context(), db.GetPatientFileParams{ID: id, EpisodeID: f.ID, OrgID: f.OrgID})
	if errors.Is(err, pgx.ErrNoRows) { // not theirs to see: hospital only, removed, or another episode's
		writeError(w, http.StatusNotFound, fileNotFound)
		return
	}
	if err != nil {
		serverError(w, "get file", err)
		return
	}
	link, err := s.storage.SignDownload(r.Context(), file.StorageKey, file.Name, downloadExpires)
	if err != nil {
		serverError(w, "sign download", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": link})
}

// fileSharedMessage tells the patient the hospital has shared a document with them (FIL-01, S51
// answers 1): after staff add a file as shared, or share one later, once the change is saved. It
// goes by text and email to whichever contacts they have, if the hospital's switches are on (they
// are by default), and never names the file. Several shared within files.MessageWindow of the
// last message send no other (one claim per window, ClaimFileMessage). How it went is a General
// notes line by the staff member; a failure is noted and logged, never refused, and gives the
// claim back, so the next share tries again.
func (s *server) fileSharedMessage(r *http.Request, eid, by uuid.UUID) {
	ctx := context.WithoutCancel(r.Context()) // the change is saved: finish what's started
	note := func(text string) {
		if err := s.q.AddEpisodeEvent(ctx, db.AddEpisodeEventParams{EpisodeID: eid, Kind: "event", Text: text,
			UserID: uuid.NullUUID{UUID: by, Valid: true}}); err != nil {
			log.Printf("episode event: %v", err)
		}
	}
	const what = `"File shared" message`
	now := s.clock.Now().Truncate(time.Microsecond) // as Postgres keeps it, for the release's match
	n, err := s.q.ClaimFileMessage(ctx, db.ClaimFileMessageParams{EpisodeID: eid, Now: now, Since: now.Add(-files.MessageWindow)})
	if err != nil {
		log.Printf("file message for episode %s: %v", eid, err)
		note(what + " not sent: something went wrong.")
		return
	}
	if n == 0 {
		note(fmt.Sprintf(`No new "file shared" message: one was sent less than %d minutes ago.`, int(files.MessageWindow.Minutes())))
		return
	}
	res, on, err := s.inviter.SendFileShared(ctx, eid)
	if err != nil || !res.Sent {
		if err := s.q.ReleaseFileMessage(ctx, db.ReleaseFileMessageParams{EpisodeID: eid, Claimed: now}); err != nil {
			log.Printf("file message for episode %s: release: %v", eid, err)
		}
	}
	if err != nil {
		log.Printf("file message for episode %s: %v", eid, err)
		note(what + " not sent: something went wrong.")
		return
	}
	if on {
		note(res.Note(what+" sent", what+" not sent"))
	}
}
