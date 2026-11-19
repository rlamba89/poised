package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/files"
	"github.com/rlamba89/poised/apps/api/internal/settings"
	"github.com/rlamba89/poised/apps/api/internal/storage"
)

// Files on an episode (plan C8, session S50; FIL-01, FIL-03, FIL-05): a clinician's uploads, kept
// hospital only or shared with the patient. The file's bytes never pass through the API: the
// browser uploads straight to storage with a signed form, then asks the API to record it, and
// downloads with a short-lived signed link, always as an attachment (A-14).
//
//   - GET  …/episodes/{eid}/files: the files, newest first (removed ones too), with the types
//     allowed and the size limit, so the panel can explain a refusal before anything is sent;
//   - POST …/episodes/{eid}/files/upload-url {name, contentType, size}: a signed upload form. A
//     name, type or size that isn't allowed is a 400 (S50 answers 3, the first check);
//   - POST …/episodes/{eid}/files {key, name, contentType, size, visibility}: records the upload.
//     The form wrote it at a staging key (files.StagingKey); it must be there with the size and type
//     the client gave, and its first bytes must carry the type's signature (the second check). Then,
//     under the episode's lock, it's moved to its final key, which no form can write to, and checked
//     again there (the form may have been posted again meanwhile), so posting the form again can't
//     change a recorded file (S50 verifications 1 and 2). Any refusal deletes the upload (400; 409);
//   - GET  …/episodes/{eid}/files/{fid}/download: a short-lived download link ({url});
//   - PUT  …/episodes/{eid}/files/{fid}/visibility {visibility}: share a hospital-only file, or stop
//     sharing one (S50 answers 4);
//   - POST …/episodes/{eid}/files/{fid}/remove {reason}: marks it removed (S50 answers 2; 422
//     without a reason). It stays in storage and in the list, struck through; it can't be
//     downloaded, shared or removed again (409).
//
// Any clinician at the hospital may do all of it. A cancelled or archived episode's files are listed
// and downloaded, never changed (409). With the hospital's feature.files off, every route is a 403,
// and the episode's GET says filesOn: false. Adding, sharing, unsharing and removing each write a
// General notes line; like observations, they don't change the episode's revision.

const (
	fileNotFound   = "File not found."
	filesOff       = "Files aren't turned on at this hospital."
	fileRemovedMsg = "This file has been removed."
	// uploadExpires is how long an upload form works; downloadExpires a download link (the browser
	// follows it at once).
	uploadExpires   = 15 * time.Minute
	downloadExpires = 5 * time.Minute
)

// Visibility values (files.visibility).
const (
	visibilityHospital = "hospital"
	visibilityShared   = "shared"
)

// filesOn says whether the hospital has files; the episode's GET sends it.
func filesOn(v settings.Values) (bool, error) {
	var on bool
	err := settings.Get(v, "feature.files", &on)
	return on, err
}

// filesFeature answers 403 itself, and returns false, when files are off at the hospital.
func (s *server) filesFeature(w http.ResponseWriter, r *http.Request, org, hospital uuid.UUID) bool {
	v, err := s.hospitalSettings(r.Context(), org, hospital)
	if err != nil {
		serverError(w, "settings", err)
		return false
	}
	on, err := filesOn(v)
	if err != nil {
		serverError(w, "settings", err)
		return false
	}
	if !on {
		writeError(w, http.StatusForbidden, filesOff)
	}
	return on
}

// fileEpisode is loadEpisode with the files check.
func (s *server) fileEpisode(w http.ResponseWriter, r *http.Request) (db.GetEpisodeRow, bool) {
	e, ok := s.loadEpisode(w, r)
	if !ok || !s.filesFeature(w, r, orgID(r), hospitalID(r)) {
		return e, false
	}
	return e, true
}

type filesView struct {
	Files   []db.ListFilesRow `json:"files"`
	Types   []files.Type      `json:"types"`
	MaxSize int64             `json:"maxSize"`
}

func (s *server) listFiles(w http.ResponseWriter, r *http.Request) {
	e, ok := s.fileEpisode(w, r)
	if !ok {
		return
	}
	rows, err := s.q.ListFiles(r.Context(), db.ListFilesParams{EpisodeID: e.ID, OrgID: orgID(r)})
	if err != nil {
		serverError(w, "list files", err)
		return
	}
	if rows == nil {
		rows = []db.ListFilesRow{}
	}
	writeJSON(w, http.StatusOK, filesView{Files: rows, Types: files.Types, MaxSize: files.MaxSize})
}

// fileIn is a file as the panel describes it.
type fileIn struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	Visibility  string `json:"visibility"`
}

func (s *server) fileUploadURL(w http.ResponseWriter, r *http.Request) {
	e, ok := s.fileEpisode(w, r)
	if !ok {
		return
	}
	s.signFileUpload(w, r, orgID(r), e.ID, e.Status)
}

// signFileUpload answers an upload form for a file on the episode (staff's or the patient's).
func (s *server) signFileUpload(w http.ResponseWriter, r *http.Request, org, episodeID uuid.UUID, status string) {
	var in fileIn
	if !readJSON(w, r, 4<<10, &in) {
		return
	}
	name, msg := files.CheckUpload(in.Name, in.ContentType, in.Size)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if msg := readOnly(status); msg != "" {
		writeError(w, http.StatusConflict, msg)
		return
	}
	key := files.StagingKey(org, episodeID, uuid.New()) // moved to its final key once recorded
	form, err := s.storage.SignUpload(r.Context(), storage.Upload{Key: key, ContentType: in.ContentType, MaxSize: files.MaxSize, Expires: uploadExpires})
	if err != nil {
		serverError(w, "sign upload", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"key": key, "name": name, "url": form.URL, "fields": form.Fields})
}

func (s *server) recordFile(w http.ResponseWriter, r *http.Request) {
	e, ok := s.fileEpisode(w, r)
	if !ok {
		return
	}
	var in fileIn
	if !readJSON(w, r, 4<<10, &in) {
		return
	}
	user := currentUser(r).ID
	id, ok := s.keepUpload(w, r, upload{org: orgID(r), episode: e.ID, status: e.Status, user: user}, in)
	if !ok {
		return
	}
	if in.Visibility == visibilityShared {
		s.fileSharedMessage(r, e.ID, user) // FIL-01 (S51): after the commit; a failure is only noted
	}
	writeJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
}

// upload is whose upload is being recorded, on which episode: staff's (user), or the patient's own
// (patient, their record; always shared, S51), entered by staff on their behalf when user is set too (S52).
type upload struct {
	org, episode  uuid.UUID
	status        string
	user, patient uuid.UUID
}

// keepUpload records an upload (staff's or the patient's), answering any refusal itself.
func (s *server) keepUpload(w http.ResponseWriter, r *http.Request, up upload, in fileIn) (uuid.UUID, bool) {
	// in.Key is the form's staging key; the file is kept at its final key, which no form writes to.
	final, keyOK := files.FinalKeyOf(in.Key, up.org, up.episode)
	if !keyOK {
		writeError(w, http.StatusBadRequest, "The upload could not be found. Try again.")
		return uuid.Nil, false
	}
	// From here, a refusal deletes the upload (S50 verification 1, finding 2): a file is in storage
	// only with its row. kept: it was recorded; moved: it's at its final key.
	var kept, moved bool
	defer func() {
		if kept {
			return
		}
		ctx := context.WithoutCancel(r.Context()) // even if the caller left
		if err := s.storage.Delete(ctx, in.Key); err != nil {
			log.Printf("delete refused upload: %v", err)
		}
		if moved { // the record failed after the move: the object is this request's
			if err := s.storage.Delete(ctx, final); err != nil {
				log.Printf("delete refused upload: %v", err)
			}
		}
	}()
	byPatient := up.patient != uuid.Nil
	if byPatient {
		in.Visibility = visibilityShared // FIL-02: the hospital always sees a patient's upload
	}
	name, msg := files.CheckUpload(in.Name, in.ContentType, in.Size)
	if msg == "" && in.Visibility != visibilityHospital && in.Visibility != visibilityShared {
		msg = "Choose who can see the file."
	}
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return uuid.Nil, false
	}
	if msg := readOnly(up.status); msg != "" {
		writeError(w, http.StatusConflict, msg)
		return uuid.Nil, false
	}
	if !s.checkUploaded(w, r, in, up.org, final) {
		return uuid.Nil, false
	}
	var id uuid.UUID
	kept = s.lockedEpisode(w, r, up.episode, "record file", func(q *db.Queries) (bool, error) {
		var err error
		note := "File added (" + visibilityText(in.Visibility) + "): " + name
		if byPatient {
			// up.user: staff adding it on the patient's behalf (S52, Fill in for the patient).
			id, err = q.AddPatientFile(r.Context(), db.AddPatientFileParams{OrgID: up.org, EpisodeID: up.episode, StorageKey: final, Name: name,
				ContentType: in.ContentType, Size: in.Size, PatientID: uuid.NullUUID{UUID: up.patient, Valid: true},
				EnteredBy: uuid.NullUUID{UUID: up.user, Valid: up.user != uuid.Nil}})
			note = "File added by the patient: " + name
			if up.user != uuid.Nil {
				note = "File added on the patient's behalf: " + name
			}
		} else {
			id, err = q.AddFile(r.Context(), db.AddFileParams{OrgID: up.org, EpisodeID: up.episode, StorageKey: final, Name: name,
				ContentType: in.ContentType, Size: in.Size, Visibility: in.Visibility, UserID: uuid.NullUUID{UUID: up.user, Valid: true}})
		}
		if errors.Is(err, pgx.ErrNoRows) { // ON CONFLICT: already recorded
			writeError(w, http.StatusConflict, fileAddedMsg)
			return false, nil
		}
		if err != nil {
			return false, err
		}
		// By the staff member; the patient's line has no one (the notes show it as the patient's).
		if err := q.AddEpisodeEvent(r.Context(), db.AddEpisodeEventParams{EpisodeID: up.episode, Kind: "event", Text: note,
			UserID: uuid.NullUUID{UUID: up.user, Valid: up.user != uuid.Nil}}); err != nil {
			return false, err
		}
		// Last, so a refusal above leaves the upload where it was (and the deferred delete takes it).
		// Set first: S3's copy may be made and its reply lost (the caller left), and then the
		// deferred cleanup must delete the final key too (deleting one that isn't there is no
		// error, and no other row can hold it: AddFile ran under the lock). The move itself goes on
		// if the caller leaves, so it's never cut off halfway (S50 verification 3; S53 answers 2).
		moved = true
		if err := s.storage.Move(context.WithoutCancel(r.Context()), in.Key, final); err != nil {
			return false, err
		}
		// Checked again where it now is, which no form can write to: the form may have been posted
		// again since the first check, so these are the bytes kept (S50 verification 2).
		o, err := s.storage.Head(r.Context(), final, files.HeadSize)
		if err != nil {
			return false, err
		}
		if msg := uploadProblem(o, in); msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return false, nil
		}
		return true, nil
	})
	return id, kept
}

const fileAddedMsg = "This file has already been added."

// checkUploaded checks the upload at its staging key (S50 answers 3, the second check): not already
// recorded, there, with the size and type the client gave, and its first bytes the type's. A refusal
// is answered here (400; 409 when recorded already); recordFile then deletes the upload.
func (s *server) checkUploaded(w http.ResponseWriter, r *http.Request, in fileIn, org uuid.UUID, final string) bool {
	ctx := r.Context()
	if taken, err := s.q.FileKeyTaken(ctx, db.FileKeyTakenParams{StorageKey: final, OrgID: org}); err != nil {
		serverError(w, "file key", err)
		return false
	} else if taken {
		writeError(w, http.StatusConflict, fileAddedMsg)
		return false
	}
	o, err := s.storage.Head(ctx, in.Key, files.HeadSize)
	if errors.Is(err, storage.ErrNotFound) {
		writeError(w, http.StatusBadRequest, "The file didn't arrive. Try adding it again.")
		return false
	}
	if err != nil {
		serverError(w, "head file", err)
		return false
	}
	if msg := uploadProblem(o, in); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return false
	}
	return true
}

// uploadProblem is why an uploaded object isn't the file described (its size, its stored type, its
// first bytes' signature), or "".
func uploadProblem(o storage.Object, in fileIn) string {
	switch {
	case o.Size != in.Size:
		return "The file that arrived isn't the one chosen. Try adding it again."
	case o.ContentType != in.ContentType || !files.Matches(in.ContentType, o.Head):
		t, _ := files.TypeOf(in.Name)
		return "This file isn't really a " + t.Label + ": what's inside doesn't match its name. Only " + files.TypesText() + " files can be added."
	}
	return ""
}

// loadFile is {fid} on the episode, in the trust, answering 404 itself; a removed file is a 409.
func (s *server) loadFile(w http.ResponseWriter, r *http.Request, episodeID uuid.UUID) (db.GetFileRow, bool) {
	id, ok := pathID(w, r, "fid", fileNotFound)
	if !ok {
		return db.GetFileRow{}, false
	}
	f, err := s.q.GetFile(r.Context(), db.GetFileParams{ID: id, EpisodeID: episodeID, OrgID: orgID(r)})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeError(w, http.StatusNotFound, fileNotFound)
		return f, false
	case err != nil:
		serverError(w, "get file", err)
		return f, false
	case f.RemovedAt.Valid:
		writeError(w, http.StatusConflict, fileRemovedMsg)
		return f, false
	}
	return f, true
}

func (s *server) downloadFile(w http.ResponseWriter, r *http.Request) {
	e, ok := s.fileEpisode(w, r)
	if !ok {
		return
	}
	f, ok := s.loadFile(w, r, e.ID)
	if !ok {
		return
	}
	link, err := s.storage.SignDownload(r.Context(), f.StorageKey, f.Name, downloadExpires)
	if err != nil {
		serverError(w, "sign download", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": link})
}

func (s *server) changeFileVisibility(w http.ResponseWriter, r *http.Request) {
	e, ok := s.fileEpisode(w, r)
	if !ok {
		return
	}
	f, ok := s.loadFile(w, r, e.ID)
	if !ok {
		return
	}
	var in struct {
		Visibility string `json:"visibility"`
	}
	if !readJSON(w, r, 1<<10, &in) {
		return
	}
	if in.Visibility != visibilityHospital && in.Visibility != visibilityShared {
		writeError(w, http.StatusBadRequest, "Choose who can see the file.")
		return
	}
	if f.UploadedByPatient { // S51: the patient added it, so it's theirs to see
		writeError(w, http.StatusConflict, "This is the patient's own file, so it stays shared with them. Remove it if it shouldn't be kept.")
		return
	}
	already := "This file is already " + visibilityText(in.Visibility) + "."
	if f.Visibility == in.Visibility {
		writeError(w, http.StatusConflict, already)
		return
	}
	note := "File shared with the patient: " + f.Name
	if in.Visibility == visibilityHospital {
		note = "File no longer shared with the patient: " + f.Name
	}
	if !s.lockedEpisode(w, r, e.ID, "file visibility", func(q *db.Queries) (bool, error) {
		n, err := q.SetFileVisibility(r.Context(), db.SetFileVisibilityParams{Visibility: in.Visibility,
			UserID: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true}, ID: f.ID, EpisodeID: e.ID, OrgID: orgID(r)})
		if err == nil && n == 0 { // another tab changed or removed it meanwhile
			writeError(w, http.StatusConflict, already+" Reload the page to see the latest.")
		}
		if err != nil || n == 0 {
			return false, err
		}
		return true, fileNote(r, q, e.ID, note)
	}) {
		return
	}
	if in.Visibility == visibilityShared {
		s.fileSharedMessage(r, e.ID, currentUser(r).ID) // FIL-01 (S51)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) removeFile(w http.ResponseWriter, r *http.Request) {
	e, ok := s.fileEpisode(w, r)
	if !ok {
		return
	}
	f, ok := s.loadFile(w, r, e.ID)
	if !ok {
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if !readJSON(w, r, 4<<10, &in) {
		return
	}
	reason, msg := optionalReason(in.Reason)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if reason == "" {
		writeError(w, http.StatusUnprocessableEntity, "Say why the file is removed.")
		return
	}
	if !s.lockedEpisode(w, r, e.ID, "remove file", func(q *db.Queries) (bool, error) {
		n, err := q.RemoveFile(r.Context(), db.RemoveFileParams{UserID: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true},
			Reason: reason, ID: f.ID, EpisodeID: e.ID, OrgID: orgID(r)})
		if err == nil && n == 0 {
			writeError(w, http.StatusConflict, fileRemovedMsg)
		}
		if err != nil || n == 0 {
			return false, err
		}
		return true, fileNote(r, q, e.ID, "File removed: "+f.Name+": "+reason)
	}) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// visibilityText is how the notes and refusals say a visibility.
func visibilityText(v string) string {
	if v == visibilityShared {
		return "shared with the patient"
	}
	return "hospital only"
}

// fileNote writes a files change's General notes line, by the staff member, in the change's transaction.
func fileNote(r *http.Request, q *db.Queries, episodeID uuid.UUID, text string) error {
	return q.AddEpisodeEvent(r.Context(), db.AddEpisodeEventParams{EpisodeID: episodeID, Kind: "event", Text: text,
		UserID: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true}})
}
