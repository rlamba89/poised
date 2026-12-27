//go:build integration

package httpapi_test

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// The patient's files (plan C8, session S51; FIL-01, FIL-02, FIL-05), with their session:
//
//   - GET  /api/p/episodes/{eid}/files: the files shared with them and their own uploads, never a
//     hospital-only or removed one;
//   - POST /api/p/episodes/{eid}/files/upload-url {name, contentType, size};
//   - POST /api/p/episodes/{eid}/files {key, name, contentType, size}: always shared, by the patient;
//   - GET  /api/p/episodes/{eid}/files/{fid}/download.
//
// And the "file shared" message (FIL-01, S51 answers 1): sent when staff add a file as shared, or
// share one later; on by default; several within MessageWindow send one; it never names the file.

type patientFile struct {
	ID                uuid.UUID
	Name, ContentType string
	Size              int64
	SharedAt          time.Time
	UploadedByPatient bool
}

type patientFiles struct {
	Files   []patientFile
	Types   []struct{ Label string }
	MaxSize int64
}

func listPatientFiles(t *testing.T, p *apitest.Client, e apitest.Episode) patientFiles {
	t.Helper()
	r := p.Do("GET", patientPath(e, "/files"), nil)
	r.Want(t, http.StatusOK)
	var got patientFiles
	r.Decode(t, &got)
	return got
}

func fileNames(fs []patientFile) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Name)
	}
	return out
}

// patientUpload plays the patient's upload: the form, the browser's post, the record. It returns the
// record's response.
func patientUpload(t *testing.T, w *clinic, p *apitest.Client, e apitest.Episode, name, contentType string, data []byte) *apitest.Resp {
	t.Helper()
	r := p.Do("POST", patientPath(e, "/files/upload-url"), fileReq(name, contentType, len(data)))
	r.Want(t, http.StatusOK)
	var form struct{ Key string }
	r.Decode(t, &form)
	w.anon.Storage.Store(form.Key, contentType, data)
	return p.Do("POST", patientPath(e, "/files"), map[string]any{"key": form.Key, "name": name, "contentType": contentType, "size": len(data)})
}

func TestPatientFiles(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	e := w.fx.Episode(t, w.hq, w.cara)
	p := w.anon.AsPatient(t, e.Link, e.DateOfBirth)
	hidden := addFile(t, w, e, "Referral letter.pdf", pdfType, pdfBytes, "hospital")
	shared := addFile(t, w, e, "Fasting leaflet.pdf", pdfType, pdfBytes, "shared")
	gone := addFile(t, w, e, "Wrong patient.png", pngType, pngBytes, "shared")
	w.clinician.Do("POST", filesPath(w.a, e, "/"+gone.String()+"/remove"), map[string]string{"reason": "Made-up: not theirs"}).Want(t, http.StatusNoContent)
	other := w.fx.Episode(t, w.hq, w.cara) // another person's, at the same trust
	otherShared := addFile(t, w, other, "Theirs.pdf", pdfType, pdfBytes, "shared")
	theirs := w.fx.Episode(t, w.fx.PublishedHQ(t, w.b, w.bea, "basic.json"), w.bob) // another trust's

	t.Run("the list: happy path, only what's shared and not removed, nothing about staff; audited", func(t *testing.T) {
		before := lastAuditID(t, w)
		r := p.Do("GET", patientPath(e, "/files"), nil)
		r.Want(t, http.StatusOK)
		if r.Header("Cache-Control") != "no-store" {
			t.Errorf("Cache-Control %q", r.Header("Cache-Control"))
		}
		var got patientFiles
		r.Decode(t, &got)
		if len(got.Files) != 1 || got.Files[0].ID != shared || got.Files[0].Name != "Fasting leaflet.pdf" || got.Files[0].UploadedByPatient ||
			got.Files[0].Size != int64(len(pdfBytes)) || got.Files[0].SharedAt.IsZero() {
			t.Errorf("files = %+v", got.Files)
		}
		if len(got.Types) != 6 || got.MaxSize != 25_000_000 {
			t.Errorf("types %+v, max %d", got.Types, got.MaxSize)
		}
		for _, h := range []string{"Referral letter", "Wrong patient", "storageKey", "storage_key", e.ID.String() + "/", "Cara", "uploadedByName", "removed"} {
			if strings.Contains(string(r.Body), h) {
				t.Errorf("the patient's list holds %q: %s", h, r.Body)
			}
		}
		rows := auditRows(t, w, before)
		if len(rows) != 1 || rows[0].Action != "link.files" || rows[0].Actor != "patient" || !slices.Equal(rows[0].Episodes, []uuid.UUID{e.ID}) {
			t.Errorf("audit = %+v", rows)
		}
	})
	t.Run("a file shared later shows; stopped sharing, it goes", func(t *testing.T) {
		w.clinician.Do("PUT", filesPath(w.a, e, "/"+hidden.String()+"/visibility"), map[string]string{"visibility": "shared"}).Want(t, http.StatusNoContent)
		if got := fileNames(listPatientFiles(t, p, e).Files); !slices.Equal(got, []string{"Referral letter.pdf", "Fasting leaflet.pdf"}) {
			t.Errorf("files %v, want the newly shared one first", got)
		}
		w.clinician.Do("PUT", filesPath(w.a, e, "/"+hidden.String()+"/visibility"), map[string]string{"visibility": "hospital"}).Want(t, http.StatusNoContent)
		if got := fileNames(listPatientFiles(t, p, e).Files); !slices.Equal(got, []string{"Fasting leaflet.pdf"}) {
			t.Errorf("files %v", got)
		}
	})
	t.Run("the list: no session 401; staff aren't the patient 401", func(t *testing.T) {
		refused(t, w.anon.Do("GET", patientPath(e, "/files"), nil), http.StatusUnauthorized)
		refused(t, w.clinician.Do("GET", patientPath(e, "/files"), nil), http.StatusUnauthorized)
	})
	t.Run("the list: another person's episode, at this trust or another: 404", func(t *testing.T) {
		refused(t, p.Do("GET", patientPath(other, "/files"), nil), http.StatusNotFound)
		refused(t, p.Do("GET", patientPath(theirs, "/files"), nil), http.StatusNotFound)
	})
	t.Run("the list: invalid input: not an episode: 404", func(t *testing.T) {
		refused(t, p.Do("GET", "/api/p/episodes/abc/files", nil), http.StatusNotFound)
		refused(t, p.Do("GET", "/api/p/episodes/"+uuid.NewString()+"/files", nil), http.StatusNotFound)
	})

	dl := func(c *apitest.Client, ep apitest.Episode, id uuid.UUID) *apitest.Resp {
		return c.Do("GET", patientPath(ep, "/files/"+id.String()+"/download"), nil)
	}
	t.Run("download: happy path, a short-lived link to the file, as an attachment; audited", func(t *testing.T) {
		before, signed := lastAuditID(t, w), len(w.anon.Storage.Downloads())
		r := dl(p, e, shared)
		r.Want(t, http.StatusOK)
		var out struct{ URL string }
		r.Decode(t, &out)
		d := w.anon.Storage.Downloads()
		if out.URL == "" || len(d) != signed+1 || d[signed].Name != "Fasting leaflet.pdf" || d[signed].Expires != 5*time.Minute {
			t.Errorf("url %q, downloads %+v", out.URL, d)
		}
		if rows := auditRows(t, w, before); len(rows) != 1 || rows[0].Action != "link.file_download" || rows[0].Actor != "patient" {
			t.Errorf("audit = %+v", rows)
		}
	})
	t.Run("download: a hospital-only or removed file is 404, as an unknown one", func(t *testing.T) {
		signed := len(w.anon.Storage.Downloads())
		refused(t, dl(p, e, hidden), http.StatusNotFound)
		refused(t, dl(p, e, gone), http.StatusNotFound)
		refused(t, dl(p, e, uuid.New()), http.StatusNotFound)
		refused(t, p.Do("GET", patientPath(e, "/files/abc/download"), nil), http.StatusNotFound)
		if len(w.anon.Storage.Downloads()) != signed {
			t.Error("signed a link")
		}
	})
	t.Run("download: no session 401; staff 401; another person's or trust's 404", func(t *testing.T) {
		refused(t, dl(w.anon, e, shared), http.StatusUnauthorized)
		refused(t, dl(w.clinician, e, shared), http.StatusUnauthorized)
		refused(t, dl(p, other, otherShared), http.StatusNotFound)
		refused(t, dl(p, e, otherShared), http.StatusNotFound) // another episode's file under theirs
		refused(t, dl(p, theirs, shared), http.StatusNotFound)
	})

	t.Run("upload: happy path, always shared, by the patient's record, with its notes line; no message", func(t *testing.T) {
		sent := len(w.anon.Messages.Sent())
		r := patientUpload(t, w, p, e, "Wound photo.HEIC", "image/heic", heicBytes)
		r.Want(t, http.StatusCreated)
		var out struct{ ID uuid.UUID }
		r.Decode(t, &out)
		rows := filesOf(t, w, e.ID)
		f := rows[len(rows)-1]
		if f.ID != out.ID || f.Visibility != "shared" || f.UploadedBy != nil || f.UploadedByPatient == nil || *f.UploadedByPatient != e.PatientID ||
			f.Name != "Wound photo.HEIC" || !strings.HasPrefix(f.Key, w.a.Org.String()+"/"+e.ID.String()+"/") {
			t.Errorf("row %+v", f)
		}
		if got := eventLines(t, w, e.ID); got[len(got)-1] != "File added by the patient: Wound photo.HEIC | -" {
			t.Errorf("notes %v", got)
		}
		if got := listPatientFiles(t, p, e).Files; got[0].ID != out.ID || !got[0].UploadedByPatient {
			t.Errorf("the patient's list %+v", got)
		}
		var staff struct {
			Files []struct {
				ID                uuid.UUID
				UploadedByPatient bool
				UploadedByName    *string
			}
		}
		w.clinician.Do("GET", filesPath(w.a, e, ""), nil).Decode(t, &staff)
		if staff.Files[0].ID != out.ID || !staff.Files[0].UploadedByPatient || staff.Files[0].UploadedByName != nil {
			t.Errorf("staff's list %+v", staff.Files[0])
		}
		if len(w.anon.Messages.Sent()) != sent {
			t.Error("the patient's own upload sent them a message")
		}
	})
	t.Run("upload: a JPG from a phone camera, any visibility given is ignored", func(t *testing.T) {
		r := p.Do("POST", patientPath(e, "/files/upload-url"), fileReq("IMG_2041.jpg", "image/jpeg", len(jpgBytes)))
		r.Want(t, http.StatusOK)
		var form struct{ Key string }
		r.Decode(t, &form)
		w.anon.Storage.Store(form.Key, "image/jpeg", jpgBytes)
		p.Do("POST", patientPath(e, "/files"), map[string]any{"key": form.Key, "name": "IMG_2041.jpg", "contentType": "image/jpeg",
			"size": len(jpgBytes), "visibility": "hospital"}).Want(t, http.StatusCreated)
		rows := filesOf(t, w, e.ID)
		if f := rows[len(rows)-1]; f.Name != "IMG_2041.jpg" || f.Visibility != "shared" {
			t.Errorf("row %+v", f)
		}
	})
	t.Run("upload: no session 401; staff 401", func(t *testing.T) {
		for _, c := range []*apitest.Client{w.anon, w.clinician} {
			refused(t, c.Do("POST", patientPath(e, "/files/upload-url"), fileReq("a.pdf", pdfType, 10)), http.StatusUnauthorized)
			refused(t, c.Do("POST", patientPath(e, "/files"), map[string]any{"key": "x", "name": "a.pdf", "contentType": pdfType, "size": 10}), http.StatusUnauthorized)
		}
	})
	t.Run("upload: another person's or trust's episode: 404, nothing signed or recorded", func(t *testing.T) {
		signed := len(w.anon.Storage.Uploads())
		for _, ep := range []apitest.Episode{other, theirs} {
			refused(t, p.Do("POST", patientPath(ep, "/files/upload-url"), fileReq("a.pdf", pdfType, 10)), http.StatusNotFound)
			refused(t, p.Do("POST", patientPath(ep, "/files"), map[string]any{"key": "x", "name": "a.pdf", "contentType": pdfType, "size": 10}), http.StatusNotFound)
		}
		if len(w.anon.Storage.Uploads()) != signed {
			t.Error("signed a form")
		}
		if n := len(filesOf(t, w, other.ID)); n != 1 {
			t.Errorf("%d files on the other episode", n)
		}
	})
	t.Run("upload: invalid input: another type, too large, a renamed file, another episode's key: 400, the upload deleted", func(t *testing.T) {
		for _, c := range []struct {
			body any
			want string
		}{
			{fileReq("setup.exe", "application/x-msdownload", 10), "Only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added."},
			{fileReq("scan.pdf", pdfType, 26_000_000), "larger than 25 MB"},
			{"not an object", "could not be read"},
		} {
			r := p.Do("POST", patientPath(e, "/files/upload-url"), c.body)
			refused(t, r, http.StatusBadRequest)
			if !strings.Contains(r.Message(), c.want) {
				t.Errorf("%v: %q, want %q", c.body, r.Message(), c.want)
			}
		}
		before := len(filesOf(t, w, e.ID))
		r := patientUpload(t, w, p, e, "Letter.pdf", pdfType, []byte("made-up text renamed .pdf!!"))
		refused(t, r, http.StatusBadRequest)
		if !strings.Contains(r.Message(), "isn't really a PDF") {
			t.Errorf("message %q", r.Message())
		}
		// A key signed for another episode can't be recorded on this one.
		key := signUpload(t, w.clinician, w.a, other, "Theirs2.pdf", pdfType, len(pdfBytes))
		w.anon.Storage.Store(key, pdfType, pdfBytes)
		refused(t, p.Do("POST", patientPath(e, "/files"), map[string]any{"key": key, "name": "Theirs2.pdf", "contentType": pdfType, "size": len(pdfBytes)}),
			http.StatusBadRequest)
		if !w.anon.Storage.Has(key) {
			t.Error("deleted another episode's upload")
		}
		if n := len(filesOf(t, w, e.ID)); n != before {
			t.Errorf("%d files recorded, want %d", n, before)
		}
	})
	t.Run("upload: a cancelled or archived episode takes none (409 or 403), and lists none", func(t *testing.T) {
		for _, status := range []string{"cancelled", "archived"} {
			ep := w.fx.Episode(t, w.hq, w.cara)
			pp := w.anon.AsPatient(t, ep.Link, ep.DateOfBirth)
			setStatus(t, w, ep, status) // archived: sent first, so the patient can still view their form
			r := pp.Do("POST", patientPath(ep, "/files/upload-url"), fileReq("a.pdf", pdfType, 10))
			if r.Code != http.StatusConflict && r.Code != http.StatusForbidden {
				t.Errorf("%s: upload-url %d", status, r.Code)
			}
			if r := pp.Do("GET", patientPath(ep, "/files"), nil); r.Code != http.StatusConflict && r.Code != http.StatusForbidden {
				t.Errorf("%s: list %d", status, r.Code)
			}
			var home struct{ Episodes []struct{ FilesOn bool } }
			pp.Do("GET", "/api/p/home", nil).Decode(t, &home)
			if len(home.Episodes) != 1 || home.Episodes[0].FilesOn {
				t.Errorf("%s: home %+v, want no Files", status, home)
			}
		}
	})
	t.Run("files off at the hospital: 403, and the home says so", func(t *testing.T) {
		w := newClinic(t)
		e := w.fx.Episode(t, w.hq, w.cara)
		p := w.anon.AsPatient(t, e.Link, e.DateOfBirth)
		var home struct{ Episodes []struct{ FilesOn bool } }
		p.Do("GET", "/api/p/home", nil).Decode(t, &home)
		if len(home.Episodes) != 1 || !home.Episodes[0].FilesOn {
			t.Errorf("home %+v, want files on", home)
		}
		turnFilesOff(t, w)
		refused(t, p.Do("GET", patientPath(e, "/files"), nil), http.StatusForbidden)
		refused(t, p.Do("POST", patientPath(e, "/files/upload-url"), fileReq("a.pdf", pdfType, 10)), http.StatusForbidden)
		p.Do("GET", "/api/p/home", nil).Decode(t, &home)
		if home.Episodes[0].FilesOn {
			t.Error("the home says files are on")
		}
	})

	t.Run("staff: a patient's upload stays shared (409), and can be removed; the patient no longer sees it", func(t *testing.T) {
		r := patientUpload(t, w, p, e, "Photo.png", pngType, pngBytes)
		r.Want(t, http.StatusCreated)
		var out struct{ ID uuid.UUID }
		r.Decode(t, &out)
		r = w.clinician.Do("PUT", filesPath(w.a, e, "/"+out.ID.String()+"/visibility"), map[string]string{"visibility": "hospital"})
		refused(t, r, http.StatusConflict)
		if !strings.Contains(r.Message(), "patient's own") {
			t.Errorf("message %q", r.Message())
		}
		w.clinician.Do("POST", filesPath(w.a, e, "/"+out.ID.String()+"/remove"), map[string]string{"reason": "Made-up: blurred"}).Want(t, http.StatusNoContent)
		if got := fileNames(listPatientFiles(t, p, e).Files); slices.Contains(got, "Photo.png") {
			t.Errorf("the patient still sees it: %v", got)
		}
		refused(t, dl(p, e, out.ID), http.StatusNotFound)
	})
}

var (
	// A HEIC's first bytes (an ftyp box, brand heic) and a JPEG's: made up, real signatures.
	heicBytes = []byte("\x00\x00\x00\x18ftypheic\x00\x00\x00\x00mif1heicmade-up photo")
	jpgBytes  = []byte("\xff\xd8\xff\xe0made-up camera photo")
)

// fileMessages are the episode's "file shared" messages, as channel:failed.
func fileMessageRows(t *testing.T, w *clinic, id uuid.UUID) []string {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT channel || ':' || (failed_at IS NOT NULL)::text
		FROM episode_messages WHERE episode_id = $1 AND kind = 'file' ORDER BY created_at, channel`, id)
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

func TestFileSharedMessage(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	msgs := w.anon.Messages
	name := hospitalName(t, w, w.a)
	episode := func(last, mobile, email string) apitest.Episode {
		return apitest.Episode{ID: newPatientEpisode(t, w, last, mobile, email)}
	}

	t.Run("on by default: adding a shared file texts and emails the patient once, never naming it", func(t *testing.T) {
		e := episode("Shared", "07700 900501", "shared@example.org")
		addFile(t, w, e, "Fasting leaflet.pdf", pdfType, pdfBytes, "shared")
		sms, email := msgs.To("+447700900501"), msgs.To("shared@example.org")
		if len(sms) != 2 || sms[1].Body != "Hello Sam, "+name+" has shared a document with you. Sign in to see it: http://localhost:3000/signin" {
			t.Errorf("texts %+v", sms)
		}
		if len(email) != 2 || !strings.Contains(email[1].Body, name+" has shared a document with you") ||
			!strings.Contains(email[1].Body, "http://localhost:3000/signin") || email[1].Subject != name+": a document has been shared with you" {
			t.Errorf("emails %+v", email)
		}
		for _, m := range []string{sms[1].Body, email[1].Body, email[1].Subject} {
			if strings.Contains(m, "Fasting") || strings.Contains(m, ".pdf") {
				t.Errorf("the message names the file: %q", m)
			}
		}
		if got := fileMessageRows(t, w, e.ID); strings.Join(got, ",") != "email:false,sms:false" {
			t.Errorf("rows %v", got)
		}
		if n := lastNote(t, w, e.ID); n != `"File shared" message sent by text message and email.` {
			t.Errorf("note %q", n)
		}
	})
	t.Run("a hospital-only file sends nothing; sharing it later does", func(t *testing.T) {
		e := episode("Later", "07700 900502", "")
		id := addFile(t, w, e, "Letter.pdf", pdfType, pdfBytes, "hospital")
		if len(msgs.To("+447700900502")) != 1 || len(fileMessageRows(t, w, e.ID)) != 0 {
			t.Errorf("texts %+v", msgs.To("+447700900502"))
		}
		w.clinician.Do("PUT", filesPath(w.a, e, "/"+id.String()+"/visibility"), map[string]string{"visibility": "shared"}).Want(t, http.StatusNoContent)
		if sms := msgs.To("+447700900502"); len(sms) != 2 || !strings.Contains(sms[1].Body, "has shared a document") {
			t.Errorf("texts %+v", sms)
		}
		// Only the mobile: sent by text, and the missing email isn't a problem (whichever contacts they have).
		if n := lastNote(t, w, e.ID); n != `"File shared" message sent by text message.` {
			t.Errorf("note %q", n)
		}
		// Stopping sharing sends nothing.
		w.clinician.Do("PUT", filesPath(w.a, e, "/"+id.String()+"/visibility"), map[string]string{"visibility": "hospital"}).Want(t, http.StatusNoContent)
		if len(msgs.To("+447700900502")) != 2 {
			t.Error("stopping sharing sent a message")
		}
	})
	t.Run("several shared within 15 minutes send one; after that, another", func(t *testing.T) {
		e := episode("Several", "", "several@example.org")
		addFile(t, w, e, "One.pdf", pdfType, pdfBytes, "shared")
		addFile(t, w, e, "Two.pdf", pdfType, pdfBytes, "shared")
		id := addFile(t, w, e, "Three.pdf", pdfType, pdfBytes, "hospital")
		w.clinician.Do("PUT", filesPath(w.a, e, "/"+id.String()+"/visibility"), map[string]string{"visibility": "shared"}).Want(t, http.StatusNoContent)
		if got := msgs.To("several@example.org"); len(got) != 2 { // the invite, then one
			t.Errorf("emails %+v", got)
		}
		if n := lastNote(t, w, e.ID); n != `No new "file shared" message: one was sent less than 15 minutes ago.` {
			t.Errorf("note %q", n)
		}
		w.anon.Clock.Add(16 * time.Minute)
		w.clinician.Do("PUT", filesPath(w.a, e, "/"+id.String()+"/visibility"), map[string]string{"visibility": "hospital"}).Want(t, http.StatusNoContent)
		w.clinician.Do("PUT", filesPath(w.a, e, "/"+id.String()+"/visibility"), map[string]string{"visibility": "shared"}).Want(t, http.StatusNoContent)
		if got := msgs.To("several@example.org"); len(got) != 3 {
			t.Errorf("emails %+v", got)
		}
	})
	t.Run("a send that fails is noted, never refused, and the next share tries again", func(t *testing.T) {
		e := episode("Fails", "07700 900504", "fails@example.org")
		msgs.FailWith(errors.New("made-up outage"))
		key := signUpload(t, w.clinician, w.a, e, "A.pdf", pdfType, len(pdfBytes))
		w.anon.Storage.Store(key, pdfType, pdfBytes)
		w.clinician.Do("POST", filesPath(w.a, e, ""), recordReq(key, "A.pdf", pdfType, len(pdfBytes), "shared")).Want(t, http.StatusCreated)
		msgs.FailWith(nil)
		if n := lastNote(t, w, e.ID); n != `"File shared" message not sent. The text message couldn't be sent. The email couldn't be sent.` {
			t.Errorf("note %q", n)
		}
		if got := fileMessageRows(t, w, e.ID); strings.Join(got, ",") != "email:true,sms:true" {
			t.Errorf("rows %v", got)
		}
		addFile(t, w, e, "B.pdf", pdfType, pdfBytes, "shared")
		if len(msgs.To("+447700900504")) != 2 {
			t.Errorf("texts %+v, want the retry sent at once", msgs.To("+447700900504"))
		}
	})
	t.Run("no contact: noted", func(t *testing.T) {
		e := w.fx.Episode(t, w.hq, w.cara) // a made-up record with no mobile or email
		addFile(t, w, e, "A.pdf", pdfType, pdfBytes, "shared")
		if n := lastNote(t, w, e.ID); n != `"File shared" message not sent. The patient has no mobile or email.` {
			t.Errorf("note %q", n)
		}
	})
	t.Run("switched off at the hospital: nothing sent, nothing noted; each channel has its own switch", func(t *testing.T) {
		w := newClinic(t)
		setHospitalSettings(t, w, w.a, `{"fileMessages.sharedSms": false, "fileMessages.sharedEmail": false}`)
		e := apitest.Episode{ID: newPatientEpisode(t, w, "Off", "07700 900505", "off@example.org")}
		before := len(w.anon.Messages.Sent())
		addFile(t, w, e, "A.pdf", pdfType, pdfBytes, "shared")
		if len(w.anon.Messages.Sent()) != before || len(fileMessageRows(t, w, e.ID)) != 0 {
			t.Errorf("sent %+v", w.anon.Messages.Sent()[before:])
		}
		if n := lastNote(t, w, e.ID); strings.Contains(n, "message") {
			t.Errorf("note %q", n)
		}
		setHospitalSettings(t, w, w.a, `{"fileMessages.sharedSms": false}`)
		addFile(t, w, e, "B.pdf", pdfType, pdfBytes, "shared")
		if got := w.anon.Messages.Sent()[before:]; len(got) != 1 || got[0].Channel != "email" {
			t.Errorf("sent %+v, want the email only", got)
		}
	})
}
