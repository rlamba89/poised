//go:build integration

package httpapi_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// Files on an episode (plan C8, session S50; FIL-01, FIL-03, FIL-05). Storage is the recording fake
// (storage.Recorder): a test plays the browser's upload with Storage.Put.
//
//   - GET  …/episodes/{eid}/files;
//   - POST …/episodes/{eid}/files/upload-url {name, contentType, size};
//   - POST …/episodes/{eid}/files {key, name, contentType, size, visibility};
//   - GET  …/episodes/{eid}/files/{fid}/download;
//   - PUT  …/episodes/{eid}/files/{fid}/visibility {visibility};
//   - POST …/episodes/{eid}/files/{fid}/remove {reason}.

const (
	pdfType  = "application/pdf"
	pngType  = "image/png"
	filesOff = "Files aren't turned on at this hospital."
)

var (
	pdfBytes = []byte("%PDF-1.7\nmade-up letter for testing")
	pngBytes = []byte("\x89PNG\r\n\x1a\nmade-up image")
)

func filesPath(h apitest.Hospital, e apitest.Episode, rest string) string {
	return epPath(h, e, "/files"+rest)
}

func fileReq(name, contentType string, size int) map[string]any {
	return map[string]any{"name": name, "contentType": contentType, "size": size}
}

// signUpload asks for an upload form as c and returns its key.
func signUpload(t *testing.T, c *apitest.Client, h apitest.Hospital, e apitest.Episode, name, contentType string, size int) string {
	t.Helper()
	r := c.Do("POST", filesPath(h, e, "/upload-url"), fileReq(name, contentType, size))
	r.Want(t, http.StatusOK)
	var out struct {
		Key, Name, URL string
		Fields         map[string]string
	}
	r.Decode(t, &out)
	return out.Key
}

func recordReq(key, name, contentType string, size int, visibility string) map[string]any {
	return map[string]any{"key": key, "name": name, "contentType": contentType, "size": size, "visibility": visibility}
}

// addFile uploads data as Cara (the form, the browser's upload, the record) and returns the file's id.
func addFile(t *testing.T, w *clinic, e apitest.Episode, name, contentType string, data []byte, visibility string) uuid.UUID {
	t.Helper()
	key := signUpload(t, w.clinician, w.a, e, name, contentType, len(data))
	w.anon.Storage.Store(key, contentType, data)
	r := w.clinician.Do("POST", filesPath(w.a, e, ""), recordReq(key, name, contentType, len(data), visibility))
	r.Want(t, http.StatusCreated)
	var out struct{ ID uuid.UUID }
	r.Decode(t, &out)
	return out.ID
}

// fileRow is a files row.
type fileRow struct {
	ID                       uuid.UUID
	OrgID                    uuid.UUID
	Key, Name, ContentType   string
	Size                     int64
	Visibility               string
	UploadedBy, VisChangedBy *uuid.UUID
	VisChangedAt, RemovedAt  *time.Time
	RemovedBy                *uuid.UUID
	RemovedReason            *string
	UploadedByPatient        *uuid.UUID
}

func filesOf(t *testing.T, w *clinic, episode uuid.UUID) []fileRow {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT id, org_id, storage_key, name, content_type, size, visibility, uploaded_by_user,
		visibility_changed_by, visibility_changed_at, removed_at, removed_by, removed_reason, uploaded_by_patient
		FROM files WHERE episode_id = $1 ORDER BY created_at, id`, episode)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []fileRow
	for rows.Next() {
		var f fileRow
		if err := rows.Scan(&f.ID, &f.OrgID, &f.Key, &f.Name, &f.ContentType, &f.Size, &f.Visibility, &f.UploadedBy,
			&f.VisChangedBy, &f.VisChangedAt, &f.RemovedAt, &f.RemovedBy, &f.RemovedReason, &f.UploadedByPatient); err != nil {
			t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}

func noFiles(t *testing.T, w *clinic, e apitest.Episode) {
	t.Helper()
	if got := filesOf(t, w, e.ID); len(got) != 0 {
		t.Errorf("%d files were recorded, want none", len(got))
	}
}

// eventLines are the episode's General notes lines written by the system for a change ("event"),
// with who.
func eventLines(t *testing.T, w *clinic, episode uuid.UUID) []string {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT ev.text || ' | ' || coalesce(u.name, '-') FROM episode_events ev
		LEFT JOIN users u ON u.id = ev.user_id WHERE ev.episode_id = $1 AND ev.kind = 'event' AND ev.text LIKE 'File %' ORDER BY ev.seq`, episode)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	return out
}

func turnFilesOff(t *testing.T, w *clinic) {
	t.Helper()
	sqlExec(t, w, `UPDATE hospitals SET settings = settings || '{"feature.files": false}' WHERE id = $1`, w.a.ID)
}

func TestFileUploadURL(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	e := w.fx.Episode(t, w.hq, w.cara)
	path := filesPath(w.a, e, "/upload-url")
	signed := func() int { return len(w.anon.Storage.Uploads()) }
	t.Run("happy path: a form for a key under the trust and episode, pinned to the type and 25 MB", func(t *testing.T) {
		r := w.clinician.Do("POST", path, fileReq("  ECG trace.pdf ", pdfType, 1200))
		r.Want(t, http.StatusOK)
		var out struct {
			Key, Name, URL string
			Fields         map[string]string
		}
		r.Decode(t, &out)
		prefix := "uploads/" + w.a.Org.String() + "/" + e.ID.String() + "/" // a staging key (verification 1)
		if !strings.HasPrefix(out.Key, prefix) || out.Name != "ECG trace.pdf" || out.URL == "" || out.Fields["key"] != out.Key {
			t.Errorf("got %+v", out)
		}
		u := w.anon.Storage.Uploads()
		if len(u) != 1 || u[0].Key != out.Key || u[0].ContentType != pdfType || u[0].MaxSize != 25_000_000 || u[0].Expires != 15*time.Minute {
			t.Errorf("signed %+v", u)
		}
		noFiles(t, w, e) // nothing is recorded until the upload is
	})
	t.Run("no sign-in: 401", func(t *testing.T) {
		before := signed()
		refused(t, w.anon.Do("POST", path, fileReq("a.pdf", pdfType, 10)), http.StatusUnauthorized)
		if signed() != before {
			t.Error("signed a form")
		}
	})
	t.Run("the role: a clinician at the trust's other hospital (404)", func(t *testing.T) {
		before := signed()
		refused(t, w.site2.Do("POST", path, fileReq("a.pdf", pdfType, 10)), http.StatusNotFound)
		refused(t, w.site2.Do("POST", filesPath(w.a2, e, "/upload-url"), fileReq("a.pdf", pdfType, 10)), http.StatusNotFound)
		if signed() != before {
			t.Error("signed a form")
		}
	})
	t.Run("another trust's: 404", func(t *testing.T) {
		before := signed()
		refused(t, w.otherClin.Do("POST", path, fileReq("a.pdf", pdfType, 10)), http.StatusNotFound)
		refused(t, w.otherClin.Do("POST", filesPath(w.b, e, "/upload-url"), fileReq("a.pdf", pdfType, 10)), http.StatusNotFound)
		if signed() != before {
			t.Error("signed a form")
		}
	})
	t.Run("invalid input: a type not on the list, a mismatch, too large, empty: 400 with why", func(t *testing.T) {
		before := signed()
		for _, c := range []struct {
			body any
			want string
		}{
			{fileReq("setup.exe", "application/x-msdownload", 10), "Only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added."},
			{fileReq("notes.txt", "text/plain", 10), "Only PDF"},
			{fileReq("scan.pdf", pngType, 10), "Only PDF"},
			{fileReq("scan.pdf", pdfType, 25_000_001), "larger than 25 MB"},
			{fileReq("scan.pdf", pdfType, 0), "empty"},
			{fileReq("", pdfType, 10), "Give the file a name"},
			{"not an object", "could not be read"},
		} {
			r := w.clinician.Do("POST", path, c.body)
			refused(t, r, http.StatusBadRequest)
			if !strings.Contains(r.Message(), c.want) {
				t.Errorf("%v: %q, want %q", c.body, r.Message(), c.want)
			}
		}
		if signed() != before {
			t.Error("signed a form for a refused file")
		}
	})
	t.Run("a cancelled or archived episode takes no files (409)", func(t *testing.T) {
		for _, status := range []string{"cancelled", "archived"} {
			e := w.fx.Episode(t, w.hq, w.cara)
			setStatus(t, w, e, status)
			refused(t, w.clinician.Do("POST", filesPath(w.a, e, "/upload-url"), fileReq("a.pdf", pdfType, 10)), http.StatusConflict)
		}
	})
	t.Run("files off at the hospital: 403", func(t *testing.T) {
		w := newClinic(t)
		turnFilesOff(t, w)
		e := w.fx.Episode(t, w.hq, w.cara)
		r := w.clinician.Do("POST", filesPath(w.a, e, "/upload-url"), fileReq("a.pdf", pdfType, 10))
		refused(t, r, http.StatusForbidden)
		if r.Message() != filesOff {
			t.Errorf("message %q", r.Message())
		}
	})
}

func TestRecordFile(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	t.Run("happy path: a PDF hospital only and a PNG shared, each with a General notes line", func(t *testing.T) {
		e := w.fx.Episode(t, w.hq, w.cara)
		pdf := addFile(t, w, e, "ECG.pdf", pdfType, pdfBytes, "hospital")
		png := addFile(t, w, e, "Wound photo.png", pngType, pngBytes, "shared")
		got := filesOf(t, w, e.ID)
		if len(got) != 2 {
			t.Fatalf("%d files", len(got))
		}
		if f := got[0]; f.ID != pdf || f.OrgID != w.a.Org || f.Name != "ECG.pdf" || f.ContentType != pdfType || f.Size != int64(len(pdfBytes)) ||
			f.Visibility != "hospital" || f.UploadedBy == nil || *f.UploadedBy != w.cara.ID || f.UploadedByPatient != nil || f.RemovedAt != nil {
			t.Errorf("pdf = %+v", f)
		}
		if f := got[1]; f.ID != png || f.Visibility != "shared" || f.ContentType != pngType {
			t.Errorf("png = %+v", f)
		}
		want := []string{"File added (hospital only): ECG.pdf | " + w.cara.Name, "File added (shared with the patient): Wound photo.png | " + w.cara.Name}
		if lines := eventLines(t, w, e.ID); !slices.Equal(lines, want) {
			t.Errorf("notes %q, want %q", lines, want)
		}
		if len(w.anon.Storage.Deleted()) != 0 {
			t.Errorf("deleted %v", w.anon.Storage.Deleted())
		}
		// Each was moved from its staging key to its final one (S50 verification 1).
		for _, f := range got {
			if strings.HasPrefix(f.Key, "uploads/") || !w.anon.Storage.Has(f.Key) || w.anon.Storage.Has("uploads/"+f.Key) {
				t.Errorf("%s: kept at %s; staging still there: %v", f.Name, f.Key, w.anon.Storage.Has("uploads/"+f.Key))
			}
		}
	})
	t.Run("recorded twice: 409, one row; the form posted again can't change the recorded file", func(t *testing.T) {
		e := w.fx.Episode(t, w.hq, w.cara)
		key := signUpload(t, w.clinician, w.a, e, "ECG.pdf", pdfType, len(pdfBytes))
		if !strings.HasPrefix(key, "uploads/") {
			t.Fatalf("the form's key %s isn't a staging key", key)
		}
		w.anon.Storage.Store(key, pdfType, pdfBytes)
		body := recordReq(key, "ECG.pdf", pdfType, len(pdfBytes), "hospital")
		w.clinician.Do("POST", filesPath(w.a, e, ""), body).Want(t, http.StatusCreated)
		final := filesOf(t, w, e.ID)[0].Key
		// The still-valid form posted again, with other bytes: it lands in staging, never on the recorded file.
		w.anon.Storage.Store(key, pdfType, []byte("swapped text"))
		refused(t, w.clinician.Do("POST", filesPath(w.a, e, ""), body), http.StatusConflict)
		if len(filesOf(t, w, e.ID)) != 1 || !w.anon.Storage.Has(final) || w.anon.Storage.Has(key) {
			t.Error("want one file, still in storage, and the second upload deleted")
		}
	})
	t.Run("a form posted again while the record runs: the bytes moved are checked again, refused, nothing kept", func(t *testing.T) {
		e := w.fx.Episode(t, w.hq, w.cara)
		key := signUpload(t, w.clinician, w.a, e, "ECG.pdf", pdfType, len(pdfBytes))
		w.anon.Storage.Store(key, pdfType, pdfBytes)
		// Between the first check and the move, the same form posted again with other bytes of the
		// same size (verification 2, finding 1).
		swapped := []byte("not a pdf, swap!!" + strings.Repeat("x", len(pdfBytes)-17))
		w.anon.Storage.OnMove(func(from, to string) { w.anon.Storage.Store(from, pdfType, swapped) })
		defer w.anon.Storage.OnMove(nil)
		r := w.clinician.Do("POST", filesPath(w.a, e, ""), recordReq(key, "ECG.pdf", pdfType, len(pdfBytes), "hospital"))
		refused(t, r, http.StatusBadRequest)
		if !strings.Contains(r.Message(), "what's inside doesn't match its name") {
			t.Errorf("message %q", r.Message())
		}
		noFiles(t, w, e)
		final := strings.TrimPrefix(key, "uploads/")
		if w.anon.Storage.Has(key) || w.anon.Storage.Has(final) {
			t.Errorf("left in storage: staging %v, final %v", w.anon.Storage.Has(key), w.anon.Storage.Has(final))
		}
		if lines := eventLines(t, w, e.ID); len(lines) != 0 {
			t.Errorf("notes %q", lines)
		}
	})
	t.Run("the move's reply lost after the copy: 500, and the copy is deleted too (no object without its row)", func(t *testing.T) {
		e := w.fx.Episode(t, w.hq, w.cara)
		key := signUpload(t, w.clinician, w.a, e, "ECG.pdf", pdfType, len(pdfBytes))
		w.anon.Storage.Store(key, pdfType, pdfBytes)
		// S3's CopyObject made the copy, then its answer never came (S50 verification 3).
		w.anon.Storage.FailAfterMove(context.Canceled)
		defer w.anon.Storage.FailAfterMove(nil)
		r := w.clinician.Do("POST", filesPath(w.a, e, ""), recordReq(key, "ECG.pdf", pdfType, len(pdfBytes), "hospital"))
		refused(t, r, http.StatusInternalServerError)
		noFiles(t, w, e)
		final := strings.TrimPrefix(key, "uploads/")
		if w.anon.Storage.Has(key) || w.anon.Storage.Has(final) {
			t.Errorf("left in storage: staging %v, final %v", w.anon.Storage.Has(key), w.anon.Storage.Has(final))
		}
	})
	// uploaded is a signed and uploaded PDF on e, not yet recorded.
	uploaded := func(t *testing.T, e apitest.Episode) string {
		key := signUpload(t, w.clinician, w.a, e, "ECG.pdf", pdfType, len(pdfBytes))
		w.anon.Storage.Store(key, pdfType, pdfBytes)
		return key
	}
	t.Run("no sign-in: 401", func(t *testing.T) {
		e := w.fx.Episode(t, w.hq, w.cara)
		key := uploaded(t, e)
		refused(t, w.anon.Do("POST", filesPath(w.a, e, ""), recordReq(key, "ECG.pdf", pdfType, len(pdfBytes), "hospital")), http.StatusUnauthorized)
		noFiles(t, w, e)
	})
	t.Run("the role: a clinician at the trust's other hospital (404)", func(t *testing.T) {
		e := w.fx.Episode(t, w.hq, w.cara)
		key := uploaded(t, e)
		body := recordReq(key, "ECG.pdf", pdfType, len(pdfBytes), "hospital")
		refused(t, w.site2.Do("POST", filesPath(w.a, e, ""), body), http.StatusNotFound)
		refused(t, w.site2.Do("POST", filesPath(w.a2, e, ""), body), http.StatusNotFound)
		noFiles(t, w, e)
	})
	t.Run("another trust's: 404, and it can't record trust A's upload on its own episode", func(t *testing.T) {
		e := w.fx.Episode(t, w.hq, w.cara)
		key := uploaded(t, e)
		body := recordReq(key, "ECG.pdf", pdfType, len(pdfBytes), "hospital")
		refused(t, w.otherClin.Do("POST", filesPath(w.a, e, ""), body), http.StatusNotFound)
		refused(t, w.otherClin.Do("POST", filesPath(w.b, e, ""), body), http.StatusNotFound)
		theirHQ := w.fx.PublishedHQ(t, w.b, w.bea, "workflow.json")
		theirs := w.fx.Episode(t, theirHQ, w.bob)
		r := w.otherClin.Do("POST", filesPath(w.b, theirs, ""), body)
		refused(t, r, http.StatusBadRequest) // the key isn't under trust B's episode
		noFiles(t, w, e)
		noFiles(t, w, theirs)
		if !w.anon.Storage.Has(key) {
			t.Error("trust A's upload was deleted")
		}
	})
	t.Run("invalid input: the upload missing, a size or type that isn't the one chosen", func(t *testing.T) {
		e := w.fx.Episode(t, w.hq, w.cara)
		missing := signUpload(t, w.clinician, w.a, e, "ECG.pdf", pdfType, len(pdfBytes))
		r := w.clinician.Do("POST", filesPath(w.a, e, ""), recordReq(missing, "ECG.pdf", pdfType, len(pdfBytes), "hospital"))
		refused(t, r, http.StatusBadRequest)
		if !strings.Contains(r.Message(), "didn't arrive") {
			t.Errorf("missing: %q", r.Message())
		}
		key := uploaded(t, e)
		r = w.clinician.Do("POST", filesPath(w.a, e, ""), recordReq(key, "ECG.pdf", pdfType, len(pdfBytes)+1, "hospital"))
		refused(t, r, http.StatusBadRequest)
		if w.anon.Storage.Has(key) {
			t.Error("a refused upload was left in storage")
		}
		for _, c := range []struct {
			name, contentType string
			data              []byte
			stored            string
		}{
			{"letter.pdf", pdfType, []byte("Just some text, renamed .pdf"), pdfType}, // S50 answers 3: the second check
			{"photo.png", pngType, pdfBytes, pngType},
			{"ECG.pdf", pdfType, pdfBytes, "text/html"}, // stored as another type than declared
		} {
			key := signUpload(t, w.clinician, w.a, e, c.name, c.contentType, len(c.data))
			w.anon.Storage.Store(key, c.stored, c.data)
			r := w.clinician.Do("POST", filesPath(w.a, e, ""), recordReq(key, c.name, c.contentType, len(c.data), "hospital"))
			refused(t, r, http.StatusBadRequest)
			if !strings.Contains(r.Message(), "what's inside doesn't match its name") {
				t.Errorf("%s: %q", c.name, r.Message())
			}
			if w.anon.Storage.Has(key) || !slices.Contains(w.anon.Storage.Deleted(), key) {
				t.Errorf("%s: a refused upload was left in storage", c.name)
			}
		}
		other := w.fx.Episode(t, w.hq, w.cara)
		key = uploaded(t, other)
		for _, body := range []map[string]any{
			recordReq(key, "ECG.pdf", pdfType, len(pdfBytes), "hospital"),                      // another episode's upload
			recordReq("../../etc/passwd", "ECG.pdf", pdfType, len(pdfBytes), "hospital"),       // not a key
			recordReq(uploaded(t, e), "ECG.pdf", pdfType, len(pdfBytes), "public"),             // no such visibility
			recordReq(uploaded(t, e), "setup.exe", "application/x-msdownload", 10, "hospital"), // not on the list
		} {
			refused(t, w.clinician.Do("POST", filesPath(w.a, e, ""), body), http.StatusBadRequest)
		}
		refused(t, w.clinician.Do("POST", filesPath(w.a, e, ""), "not an object"), http.StatusBadRequest)
		noFiles(t, w, e)
		noFiles(t, w, other)
	})
	t.Run("a cancelled or archived episode: 409", func(t *testing.T) {
		for _, status := range []string{"cancelled", "archived"} {
			e := w.fx.Episode(t, w.hq, w.cara)
			key := uploaded(t, e)
			setStatus(t, w, e, status) // between the upload and the record
			refused(t, w.clinician.Do("POST", filesPath(w.a, e, ""), recordReq(key, "ECG.pdf", pdfType, len(pdfBytes), "hospital")), http.StatusConflict)
			noFiles(t, w, e)
			if w.anon.Storage.Has(key) {
				t.Errorf("%s: the refused upload was left in storage with no row (verification 1, finding 2)", status)
			}
		}
	})
	t.Run("files off: 403", func(t *testing.T) {
		w := newClinic(t)
		e := w.fx.Episode(t, w.hq, w.cara)
		key := signUpload(t, w.clinician, w.a, e, "ECG.pdf", pdfType, len(pdfBytes))
		w.anon.Storage.Store(key, pdfType, pdfBytes)
		turnFilesOff(t, w)
		refused(t, w.clinician.Do("POST", filesPath(w.a, e, ""), recordReq(key, "ECG.pdf", pdfType, len(pdfBytes), "hospital")), http.StatusForbidden)
		noFiles(t, w, e)
	})
}

// filesList is GET …/files.
type filesList struct {
	Files []struct {
		ID                      uuid.UUID
		Name, ContentType       string
		Size                    int64
		Visibility              string
		CreatedAt               time.Time
		UploadedByName          *string
		UploadedByPatient       bool
		VisibilityChangedAt     *time.Time
		VisibilityChangedByName *string
		RemovedAt               *time.Time
		RemovedByName           *string
		RemovedReason           *string
	}
	Types []struct {
		Label, ContentType string
		Extensions         []string
	}
	MaxSize int64
}

func TestListFiles(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	e := w.fx.Episode(t, w.hq, w.cara)
	first := addFile(t, w, e, "ECG.pdf", pdfType, pdfBytes, "hospital")
	second := addFile(t, w, e, "Photo.png", pngType, pngBytes, "shared")
	removeFile(w.clinician, w.a, e, second, map[string]any{"reason": "Made-up: the wrong patient's photo"}).Want(t, http.StatusNoContent)
	t.Run("happy path: newest first, removed ones too, with the types and the limit", func(t *testing.T) {
		r := w.clinician.Do("GET", filesPath(w.a, e, ""), nil)
		r.Want(t, http.StatusOK)
		var v filesList
		r.Decode(t, &v)
		if len(v.Files) != 2 || v.Files[0].ID != second || v.Files[1].ID != first {
			t.Fatalf("files = %+v", v.Files)
		}
		f := v.Files[1]
		if f.Name != "ECG.pdf" || f.Size != int64(len(pdfBytes)) || f.Visibility != "hospital" || f.UploadedByName == nil || *f.UploadedByName != w.cara.Name ||
			f.UploadedByPatient || f.RemovedAt != nil {
			t.Errorf("pdf = %+v", f)
		}
		g := v.Files[0]
		if g.RemovedAt == nil || g.RemovedByName == nil || *g.RemovedByName != w.cara.Name || *g.RemovedReason != "Made-up: the wrong patient's photo" {
			t.Errorf("removed = %+v", g)
		}
		if len(v.Types) != 6 || v.MaxSize != 25_000_000 || v.Types[0].Label != "PDF" || !slices.Equal(v.Types[1].Extensions, []string{".jpg", ".jpeg"}) {
			t.Errorf("types %+v, max %d", v.Types, v.MaxSize)
		}
	})
	t.Run("no sign-in: 401", func(t *testing.T) {
		refused(t, w.anon.Do("GET", filesPath(w.a, e, ""), nil), http.StatusUnauthorized)
	})
	t.Run("the role: a clinician at the trust's other hospital (404)", func(t *testing.T) {
		refused(t, w.site2.Do("GET", filesPath(w.a, e, ""), nil), http.StatusNotFound)
		refused(t, w.site2.Do("GET", filesPath(w.a2, e, ""), nil), http.StatusNotFound)
	})
	t.Run("another trust's: 404", func(t *testing.T) {
		refused(t, w.otherClin.Do("GET", filesPath(w.a, e, ""), nil), http.StatusNotFound)
		refused(t, w.otherClin.Do("GET", filesPath(w.b, e, ""), nil), http.StatusNotFound)
	})
	t.Run("invalid input: a malformed episode id is 404", func(t *testing.T) {
		refused(t, w.clinician.Do("GET", at(w.a, "/episodes/not-an-id/files"), nil), http.StatusNotFound)
	})
	t.Run("another episode's list is its own", func(t *testing.T) {
		other := w.fx.Episode(t, w.hq, w.cara)
		r := w.clinician.Do("GET", filesPath(w.a, other, ""), nil)
		r.Want(t, http.StatusOK)
		var v filesList
		r.Decode(t, &v)
		if len(v.Files) != 0 {
			t.Errorf("files %+v", v.Files)
		}
	})
	t.Run("files off: 403", func(t *testing.T) {
		w := newClinic(t)
		turnFilesOff(t, w)
		refused(t, w.clinician.Do("GET", filesPath(w.a, w.ep, ""), nil), http.StatusForbidden)
	})
}

func download(c *apitest.Client, h apitest.Hospital, e apitest.Episode, id uuid.UUID) *apitest.Resp {
	return c.Do("GET", filesPath(h, e, "/"+id.String()+"/download"), nil)
}

func TestDownloadFile(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	e := w.fx.Episode(t, w.hq, w.cara)
	id := addFile(t, w, e, "Pre-op letter.pdf", pdfType, pdfBytes, "hospital")
	key := filesOf(t, w, e.ID)[0].Key
	signed := func() int { return len(w.anon.Storage.Downloads()) }
	t.Run("happy path: a short-lived link that downloads it under its name", func(t *testing.T) {
		r := download(w.clinician, w.a, e, id)
		r.Want(t, http.StatusOK)
		var out struct{ URL string }
		r.Decode(t, &out)
		d := w.anon.Storage.Downloads()
		if out.URL == "" || len(d) != 1 || d[0].Key != key || d[0].Name != "Pre-op letter.pdf" || d[0].Expires != 5*time.Minute {
			t.Errorf("url %q, signed %+v", out.URL, d)
		}
	})
	t.Run("no sign-in: 401", func(t *testing.T) {
		before := signed()
		refused(t, download(w.anon, w.a, e, id), http.StatusUnauthorized)
		if signed() != before {
			t.Error("signed a link")
		}
	})
	t.Run("the role: a clinician at the trust's other hospital (404)", func(t *testing.T) {
		before := signed()
		refused(t, download(w.site2, w.a, e, id), http.StatusNotFound)
		refused(t, download(w.site2, w.a2, e, id), http.StatusNotFound)
		if signed() != before {
			t.Error("signed a link")
		}
	})
	t.Run("another trust's: 404, at A's address and at its own with A's ids", func(t *testing.T) {
		before := signed()
		refused(t, download(w.otherClin, w.a, e, id), http.StatusNotFound)
		refused(t, download(w.otherClin, w.b, e, id), http.StatusNotFound)
		theirHQ := w.fx.PublishedHQ(t, w.b, w.bea, "workflow.json")
		theirs := w.fx.Episode(t, theirHQ, w.bob)
		refused(t, download(w.otherClin, w.b, theirs, id), http.StatusNotFound)
		if signed() != before {
			t.Error("signed a link")
		}
	})
	t.Run("invalid input: a malformed id, or another episode's file, is 404", func(t *testing.T) {
		refused(t, w.clinician.Do("GET", filesPath(w.a, e, "/not-an-id/download"), nil), http.StatusNotFound)
		other := w.fx.Episode(t, w.hq, w.cara)
		refused(t, download(w.clinician, w.a, other, id), http.StatusNotFound)
	})
	t.Run("a removed file can't be downloaded (409)", func(t *testing.T) {
		gone := addFile(t, w, e, "Wrong.pdf", pdfType, pdfBytes, "hospital")
		removeFile(w.clinician, w.a, e, gone, map[string]any{"reason": "Made-up: wrong patient"}).Want(t, http.StatusNoContent)
		refused(t, download(w.clinician, w.a, e, gone), http.StatusConflict)
	})
	t.Run("a cancelled episode's file still downloads", func(t *testing.T) {
		e := w.fx.Episode(t, w.hq, w.cara)
		id := addFile(t, w, e, "ECG.pdf", pdfType, pdfBytes, "hospital")
		setStatus(t, w, e, "cancelled")
		download(w.clinician, w.a, e, id).Want(t, http.StatusOK)
	})
	t.Run("files off: 403", func(t *testing.T) {
		w := newClinic(t)
		e := w.fx.Episode(t, w.hq, w.cara)
		id := addFile(t, w, e, "ECG.pdf", pdfType, pdfBytes, "hospital")
		turnFilesOff(t, w)
		refused(t, download(w.clinician, w.a, e, id), http.StatusForbidden)
	})
}

func setVisibility(c *apitest.Client, h apitest.Hospital, e apitest.Episode, id uuid.UUID, body any) *apitest.Resp {
	return c.Do("PUT", filesPath(h, e, "/"+id.String()+"/visibility"), body)
}

func TestFileVisibility(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	t.Run("happy path: share a hospital-only file, then stop sharing it; each a General notes line", func(t *testing.T) {
		e := w.fx.Episode(t, w.hq, w.cara)
		id := addFile(t, w, e, "ECG.pdf", pdfType, pdfBytes, "hospital")
		setVisibility(w.clinician, w.a, e, id, map[string]any{"visibility": "shared"}).Want(t, http.StatusNoContent)
		f := filesOf(t, w, e.ID)[0]
		if f.Visibility != "shared" || f.VisChangedBy == nil || *f.VisChangedBy != w.cara.ID || f.VisChangedAt == nil {
			t.Errorf("shared = %+v", f)
		}
		setVisibility(w.clinician, w.a, e, id, map[string]any{"visibility": "hospital"}).Want(t, http.StatusNoContent)
		if f := filesOf(t, w, e.ID)[0]; f.Visibility != "hospital" {
			t.Errorf("unshared = %+v", f)
		}
		want := []string{"File added (hospital only): ECG.pdf | " + w.cara.Name, "File shared with the patient: ECG.pdf | " + w.cara.Name,
			"File no longer shared with the patient: ECG.pdf | " + w.cara.Name}
		if lines := eventLines(t, w, e.ID); !slices.Equal(lines, want) {
			t.Errorf("notes %q, want %q", lines, want)
		}
	})
	t.Run("already so: 409, no line", func(t *testing.T) {
		e := w.fx.Episode(t, w.hq, w.cara)
		id := addFile(t, w, e, "ECG.pdf", pdfType, pdfBytes, "shared")
		r := setVisibility(w.clinician, w.a, e, id, map[string]any{"visibility": "shared"})
		refused(t, r, http.StatusConflict)
		if r.Message() != "This file is already shared with the patient." {
			t.Errorf("message %q", r.Message())
		}
		if n := len(eventLines(t, w, e.ID)); n != 1 {
			t.Errorf("%d lines", n)
		}
	})
	e := w.fx.Episode(t, w.hq, w.cara)
	id := addFile(t, w, e, "ECG.pdf", pdfType, pdfBytes, "hospital")
	share := map[string]any{"visibility": "shared"}
	unchanged := func(t *testing.T) {
		t.Helper()
		if f := filesOf(t, w, e.ID)[0]; f.Visibility != "hospital" || f.VisChangedBy != nil {
			t.Errorf("changed: %+v", f)
		}
	}
	t.Run("no sign-in: 401", func(t *testing.T) {
		refused(t, setVisibility(w.anon, w.a, e, id, share), http.StatusUnauthorized)
		unchanged(t)
	})
	t.Run("the role: a clinician at the trust's other hospital (404)", func(t *testing.T) {
		refused(t, setVisibility(w.site2, w.a, e, id, share), http.StatusNotFound)
		refused(t, setVisibility(w.site2, w.a2, e, id, share), http.StatusNotFound)
		unchanged(t)
	})
	t.Run("another trust's: 404", func(t *testing.T) {
		refused(t, setVisibility(w.otherClin, w.a, e, id, share), http.StatusNotFound)
		refused(t, setVisibility(w.otherClin, w.b, e, id, share), http.StatusNotFound)
		unchanged(t)
	})
	t.Run("invalid input: no such visibility, a malformed id", func(t *testing.T) {
		refused(t, setVisibility(w.clinician, w.a, e, id, map[string]any{"visibility": "public"}), http.StatusBadRequest)
		refused(t, setVisibility(w.clinician, w.a, e, id, "not an object"), http.StatusBadRequest)
		refused(t, w.clinician.Do("PUT", filesPath(w.a, e, "/not-an-id/visibility"), share), http.StatusNotFound)
		unchanged(t)
	})
	t.Run("a removed file can't be shared (409)", func(t *testing.T) {
		e := w.fx.Episode(t, w.hq, w.cara)
		id := addFile(t, w, e, "ECG.pdf", pdfType, pdfBytes, "hospital")
		removeFile(w.clinician, w.a, e, id, map[string]any{"reason": "x"}).Want(t, http.StatusNoContent)
		refused(t, setVisibility(w.clinician, w.a, e, id, share), http.StatusConflict)
	})
	t.Run("a cancelled or archived episode: 409", func(t *testing.T) {
		for _, status := range []string{"cancelled", "archived"} {
			e := w.fx.Episode(t, w.hq, w.cara)
			id := addFile(t, w, e, "ECG.pdf", pdfType, pdfBytes, "hospital")
			setStatus(t, w, e, status)
			refused(t, setVisibility(w.clinician, w.a, e, id, share), http.StatusConflict)
		}
	})
	t.Run("files off: 403", func(t *testing.T) {
		w := newClinic(t)
		e := w.fx.Episode(t, w.hq, w.cara)
		id := addFile(t, w, e, "ECG.pdf", pdfType, pdfBytes, "hospital")
		turnFilesOff(t, w)
		refused(t, setVisibility(w.clinician, w.a, e, id, share), http.StatusForbidden)
	})
}

func removeFile(c *apitest.Client, h apitest.Hospital, e apitest.Episode, id uuid.UUID, body any) *apitest.Resp {
	return c.Do("POST", filesPath(h, e, "/"+id.String()+"/remove"), body)
}

func TestRemoveFile(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	t.Run("happy path: marked removed with who and why; kept in storage; a General notes line", func(t *testing.T) {
		e := w.fx.Episode(t, w.hq, w.cara)
		id := addFile(t, w, e, "Photo.png", pngType, pngBytes, "shared")
		removeFile(w.clinician, w.a, e, id, map[string]any{"reason": "  Made-up: the wrong patient's photo  "}).Want(t, http.StatusNoContent)
		f := filesOf(t, w, e.ID)[0]
		if f.RemovedAt == nil || f.RemovedBy == nil || *f.RemovedBy != w.cara.ID || *f.RemovedReason != "Made-up: the wrong patient's photo" {
			t.Errorf("removed = %+v", f)
		}
		if !w.anon.Storage.Has(f.Key) {
			t.Error("a removed file was deleted from storage (S50 answers 2: it's kept until the retention period ends)")
		}
		if lines := eventLines(t, w, e.ID); len(lines) != 2 || lines[1] != "File removed: Photo.png: Made-up: the wrong patient's photo | "+w.cara.Name {
			t.Errorf("notes %q", lines)
		}
		refused(t, removeFile(w.clinician, w.a, e, id, map[string]any{"reason": "again"}), http.StatusConflict)
	})
	e := w.fx.Episode(t, w.hq, w.cara)
	id := addFile(t, w, e, "ECG.pdf", pdfType, pdfBytes, "hospital")
	why := map[string]any{"reason": "Made-up"}
	kept := func(t *testing.T) {
		t.Helper()
		if f := filesOf(t, w, e.ID)[0]; f.RemovedAt != nil {
			t.Errorf("removed: %+v", f)
		}
	}
	t.Run("no sign-in: 401", func(t *testing.T) {
		refused(t, removeFile(w.anon, w.a, e, id, why), http.StatusUnauthorized)
		kept(t)
	})
	t.Run("the role: a clinician at the trust's other hospital (404)", func(t *testing.T) {
		refused(t, removeFile(w.site2, w.a, e, id, why), http.StatusNotFound)
		refused(t, removeFile(w.site2, w.a2, e, id, why), http.StatusNotFound)
		kept(t)
	})
	t.Run("another trust's: 404", func(t *testing.T) {
		refused(t, removeFile(w.otherClin, w.a, e, id, why), http.StatusNotFound)
		refused(t, removeFile(w.otherClin, w.b, e, id, why), http.StatusNotFound)
		kept(t)
	})
	t.Run("invalid input: no reason is 422; too long or unreadable is 400", func(t *testing.T) {
		for _, body := range []any{map[string]any{}, map[string]any{"reason": "   "}} {
			r := removeFile(w.clinician, w.a, e, id, body)
			refused(t, r, http.StatusUnprocessableEntity)
			if r.Message() != "Say why the file is removed." {
				t.Errorf("message %q", r.Message())
			}
		}
		refused(t, removeFile(w.clinician, w.a, e, id, map[string]any{"reason": strings.Repeat("x", 1001)}), http.StatusBadRequest)
		refused(t, removeFile(w.clinician, w.a, e, id, "not an object"), http.StatusBadRequest)
		kept(t)
	})
	t.Run("a cancelled or archived episode: 409", func(t *testing.T) {
		for _, status := range []string{"cancelled", "archived"} {
			e := w.fx.Episode(t, w.hq, w.cara)
			id := addFile(t, w, e, "ECG.pdf", pdfType, pdfBytes, "hospital")
			setStatus(t, w, e, status)
			refused(t, removeFile(w.clinician, w.a, e, id, why), http.StatusConflict)
		}
	})
	t.Run("files off: 403", func(t *testing.T) {
		w := newClinic(t)
		e := w.fx.Episode(t, w.hq, w.cara)
		id := addFile(t, w, e, "ECG.pdf", pdfType, pdfBytes, "hospital")
		turnFilesOff(t, w)
		refused(t, removeFile(w.clinician, w.a, e, id, why), http.StatusForbidden)
	})
}

func TestFilesNeverEditedOrDeleted(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	e := w.fx.Episode(t, w.hq, w.cara)
	id := addFile(t, w, e, "ECG.pdf", pdfType, pdfBytes, "hospital")
	for _, sql := range []string{
		`UPDATE files SET name = 'Other.pdf' WHERE id = $1`,
		`UPDATE files SET size = 10 WHERE id = $1`,
		`DELETE FROM files WHERE id = $1`,
	} {
		if _, err := w.db.Exec(t.Context(), sql, id); err == nil {
			t.Errorf("%s: allowed", sql)
		}
	}
	removeFile(w.clinician, w.a, e, id, map[string]any{"reason": "x"}).Want(t, http.StatusNoContent)
	for _, sql := range []string{
		`UPDATE files SET removed_at = NULL, removed_by = NULL, removed_reason = NULL WHERE id = $1`,
		`UPDATE files SET visibility = 'shared' WHERE id = $1`,
	} {
		if _, err := w.db.Exec(t.Context(), sql, id); err == nil {
			t.Errorf("%s: allowed on a removed file", sql)
		}
	}
	sqlExec(t, w, `DELETE FROM login_links WHERE episode_id = $1`, e.ID)
	sqlExec(t, w, `DELETE FROM episodes WHERE id = $1`, e.ID) // the episode's own deletion takes them (C10)
	if len(filesOf(t, w, e.ID)) != 0 {
		t.Error("the episode's files should go with it")
	}
}

func TestEpisodeSaysWhetherFilesAreOn(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	on := func() bool {
		var v struct {
			FilesOn *bool `json:"filesOn"`
		}
		r := w.clinician.Do("GET", epPath(w.a, w.ep, ""), nil)
		r.Want(t, http.StatusOK)
		r.Decode(t, &v)
		if v.FilesOn == nil {
			t.Fatalf("no filesOn: %s", r)
		}
		return *v.FilesOn
	}
	if !on() {
		t.Error("on by default")
	}
	turnFilesOff(t, w)
	if on() {
		t.Error("off at this hospital")
	}
}

// Each route writes one audit row naming the episode (S11): files are patient data.
func TestFilesAudited(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	e := w.fx.Episode(t, w.hq, w.cara)
	var key string
	fileID := func() uuid.UUID { return filesOf(t, w, e.ID)[0].ID }
	for _, c := range []struct {
		action string
		req    func() *apitest.Resp
		want   int
	}{
		{"file.upload_url", func() *apitest.Resp {
			r := w.clinician.Do("POST", filesPath(w.a, e, "/upload-url"), fileReq("ECG.pdf", pdfType, len(pdfBytes)))
			var out struct{ Key string }
			r.Decode(t, &out)
			key = out.Key
			w.anon.Storage.Store(key, pdfType, pdfBytes)
			return r
		}, http.StatusOK},
		{"file.upload", func() *apitest.Resp {
			return w.clinician.Do("POST", filesPath(w.a, e, ""), recordReq(key, "ECG.pdf", pdfType, len(pdfBytes), "hospital"))
		}, http.StatusCreated},
		{"file.list", func() *apitest.Resp { return w.clinician.Do("GET", filesPath(w.a, e, ""), nil) }, http.StatusOK},
		{"file.download", func() *apitest.Resp { return download(w.clinician, w.a, e, fileID()) }, http.StatusOK},
		{"file.visibility", func() *apitest.Resp {
			return setVisibility(w.clinician, w.a, e, fileID(), map[string]any{"visibility": "shared"})
		}, http.StatusNoContent},
		{"file.remove", func() *apitest.Resp { return removeFile(w.clinician, w.a, e, fileID(), map[string]any{"reason": "x"}) }, http.StatusNoContent},
	} {
		a := oneAudit(t, w, c.action, c.req, c.want)
		if !slices.Contains(a.Episodes, e.ID) {
			t.Errorf("%s: audit = %+v", c.action, a)
		}
	}
}

// The local store (STORAGE=local, make dev) through the real router: the browser's upload to the
// signed form, the record, and the download link, as an attachment under the file's name.
func TestFilesWithTheLocalStore(t *testing.T) {
	t.Parallel()
	c, fx := apitest.NewWith(t, apitest.Options{LocalFiles: true})
	h := fx.Hospital(t)
	hq := fx.PublishedHQ(t, h, fx.TrustUser(t, h.Org, "super_clinician"), "workflow.json")
	cara := fx.User(t, h, "clinician")
	e := fx.Episode(t, hq, cara)
	clin := c.LoginAs(t, cara)
	// browserUpload signs a form for name and posts data to it as a browser does: fields, then the file.
	// declared is the size the form is asked for: what the browser said before sending.
	// repost posts the same form again with other bytes.
	browserUpload := func(t *testing.T, name, contentType string, data []byte, declared int) (string, *apitest.Resp, func([]byte) *apitest.Resp) {
		t.Helper()
		r := clin.Do("POST", filesPath(h, e, "/upload-url"), fileReq(name, contentType, declared))
		r.Want(t, http.StatusOK)
		var form struct {
			Key, URL string
			Fields   map[string]string
		}
		r.Decode(t, &form)
		post := func(data []byte) *apitest.Resp {
			var body bytes.Buffer
			mw := multipart.NewWriter(&body)
			for _, k := range []string{"key", "Content-Type", "policy", "x-signature"} {
				mw.WriteField(k, form.Fields[k])
			}
			part, _ := mw.CreateFormFile("file", name)
			part.Write(data)
			mw.Close()
			return c.NewBrowser(t).DoRaw("POST", form.URL, mw.FormDataContentType(), &body) // no sign-in: the form is signed
		}
		return form.Key, post(data), post
	}
	key, up, repost := browserUpload(t, "Pre-op letter.pdf", pdfType, pdfBytes, len(pdfBytes))
	up.Want(t, http.StatusNoContent)
	r := clin.Do("POST", filesPath(h, e, ""), recordReq(key, "Pre-op letter.pdf", pdfType, len(pdfBytes), "shared"))
	r.Want(t, http.StatusCreated)
	var rec struct{ ID uuid.UUID }
	r.Decode(t, &rec)
	downloaded := func(t *testing.T) []byte {
		t.Helper()
		r := download(clin, h, e, rec.ID)
		r.Want(t, http.StatusOK)
		var link struct{ URL string }
		r.Decode(t, &link)
		got := c.NewBrowser(t).Do("GET", link.URL, nil)
		got.Want(t, http.StatusOK)
		if got.Header("Content-Disposition") != `attachment; filename="Pre-op letter.pdf"` || got.Header("X-Content-Type-Options") != "nosniff" {
			t.Errorf("download headers: %q", got.Header("Content-Disposition"))
		}
		return got.Body
	}
	if got := downloaded(t); !bytes.Equal(got, pdfBytes) {
		t.Errorf("download: %q", got)
	}
	// The same signed form posted again with other bytes (verification 1, finding 1): the store takes
	// it (into staging), but the recorded file is unchanged, and recording it again is refused.
	repost([]byte("swapped plain text")).Want(t, http.StatusNoContent)
	if got := downloaded(t); !bytes.Equal(got, pdfBytes) {
		t.Errorf("the recorded file's bytes changed: %q", got)
	}
	refused(t, clin.Do("POST", filesPath(h, e, ""), recordReq(key, "Pre-op letter.pdf", pdfType, len("swapped plain text"), "shared")), http.StatusConflict)
	// A text file renamed .pdf arrives, is refused, and is gone from the store.
	key, up, _ = browserUpload(t, "Letter.pdf", pdfType, []byte("just text"), 9)
	up.Want(t, http.StatusNoContent)
	body := recordReq(key, "Letter.pdf", pdfType, len("just text"), "hospital")
	refused(t, clin.Do("POST", filesPath(h, e, ""), body), http.StatusBadRequest)
	if r := clin.Do("POST", filesPath(h, e, ""), body); r.Code != http.StatusBadRequest || !strings.Contains(r.Message(), "didn't arrive") {
		t.Errorf("after the refusal: %s", r)
	}
	// A file over 25 MB sent to a form asked for a small one is refused by the store itself (the policy's limit).
	_, up, _ = browserUpload(t, "Big.pdf", pdfType, append([]byte("%PDF-"), make([]byte, 25_000_000)...), 100)
	refused(t, up, http.StatusBadRequest)
}
