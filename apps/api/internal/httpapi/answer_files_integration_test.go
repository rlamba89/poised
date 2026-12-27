//go:build integration

package httpapi_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// The HQ's "Upload a file" question (plan C8, session S52; FIL-02, FIL-03, A-14). Its file goes into
// the episode's files as the patient's own upload (the S51 routes; staff filling in for the patient
// use …/patient-form/files), and its answer is [{fileId, name}]. Every save of HQ answers checks the
// files named: only this episode's patient's own, under their names (400 otherwise); a file the
// patient's answers no longer hold is marked removed, by the patient or the staff member entering
// them. The clinician's copy keeps only the patient's files.

// recordUpload is the upload's id, from patientUpload's (or the on-behalf) record.
func recordUpload(t *testing.T, r *apitest.Resp) uuid.UUID {
	t.Helper()
	r.Want(t, http.StatusCreated)
	var out struct{ ID uuid.UUID }
	r.Decode(t, &out)
	return out.ID
}

func fileAnswer(files ...any) []map[string]any {
	out := []map[string]any{}
	for i := 0; i < len(files); i += 2 {
		out = append(out, map[string]any{"fileId": files[i], "name": files[i+1]})
	}
	return out
}

// saveSet saves a Question Set's answers as c (the patient, or staff at path's form) with the
// set's current revision, and returns the response.
func saveSet(t *testing.T, w *clinic, c *apitest.Client, e apitest.Episode, base string, chapter uuid.UUID, data map[string]any) *apitest.Resp {
	t.Helper()
	var rev int
	_ = w.db.QueryRow(t.Context(), `SELECT revision FROM episode_answers WHERE episode_form_id = $1 AND chapter_id = $2 AND actor = 'patient'`,
		e.FormID, chapter).Scan(&rev)
	return c.Do("PUT", base+"/answers/"+chapter.String(), map[string]any{"data": data, "revision": rev})
}

type staffFile struct {
	ID                                  uuid.UUID
	Name                                string
	UploadedByPatient, RemovedByPatient bool
	EnteredByName, RemovedByName        *string
	RemovedReason                       *string
}

func staffFiles(t *testing.T, w *clinic, e apitest.Episode) map[string]staffFile {
	t.Helper()
	r := w.clinician.Do("GET", filesPath(w.a, e, ""), nil)
	r.Want(t, http.StatusOK)
	var got struct{ Files []staffFile }
	r.Decode(t, &got)
	out := map[string]staffFile{}
	for _, f := range got.Files {
		out[f.Name] = f
	}
	return out
}

func TestHQFileAnswers(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	hq := w.fx.PublishedHQ(t, w.a, w.alex, "files.json")
	set := hq.Chapters[0]
	e := w.fx.Episode(t, hq, w.cara)
	p := w.anon.AsPatient(t, e.Link, e.DateOfBirth)
	base := patientPath(e, "")

	t.Run("the form sends the file question's rules", func(t *testing.T) {
		r := p.Do("GET", base, nil)
		r.Want(t, http.StatusOK)
		var got struct {
			Files struct {
				On      bool
				Types   []struct{ Label string }
				MaxSize int64
			}
		}
		r.Decode(t, &got)
		if !got.Files.On || len(got.Files.Types) != 6 || got.Files.MaxSize != 25_000_000 {
			t.Errorf("files = %+v", got.Files)
		}
	})

	photo := recordUpload(t, patientUpload(t, w, p, e, "IMG_2041.jpg", "image/jpeg", jpgBytes))
	t.Run("happy path: the patient's upload in the answer, stored as its id and name", func(t *testing.T) {
		data := map[string]any{"q_wound": "o_yes", "q_photo": fileAnswer(photo, "IMG_2041.jpg")}
		saveSet(t, w, p, e, base, set, data).Want(t, http.StatusOK)
		var saved map[string]json.RawMessage
		if err := json.Unmarshal([]byte(patientAnswers(t, w, e, set)), &saved); err != nil {
			t.Fatal(err)
		}
		if string(saved["q_photo"]) != `[{"name": "IMG_2041.jpg", "fileId": "`+photo.String()+`"}]` {
			t.Errorf("saved %s", saved["q_photo"])
		}
		f := staffFiles(t, w, e)["IMG_2041.jpg"]
		if !f.UploadedByPatient || f.RemovedByPatient || f.EnteredByName != nil {
			t.Errorf("the file %+v", f)
		}
	})

	before := patientAnswers(t, w, e, set)
	staffShared := addFile(t, w, e, "Leaflet.pdf", pdfType, pdfBytes, "shared")
	other := w.fx.Episode(t, hq, w.cara) // another person's, at the same trust
	po := w.anon.AsPatient(t, other.Link, other.DateOfBirth)
	theirs := recordUpload(t, patientUpload(t, w, po, other, "Theirs.jpg", "image/jpeg", jpgBytes))
	t.Run("invalid input: a file that isn't the patient's own on this episode, or another shape: 400, nothing saved", func(t *testing.T) {
		for name, answer := range map[string]any{
			"staff's shared file":      fileAnswer(staffShared, "Leaflet.pdf"),
			"another person's":         fileAnswer(theirs, "Theirs.jpg"),
			"an unknown id":            fileAnswer(uuid.New(), "IMG_2041.jpg"),
			"another name":             fileAnswer(photo, "Consent form.pdf"),
			"the old base64 answer":    []map[string]any{{"name": "IMG.jpg", "type": "image/jpeg", "content": "data:image/jpeg;base64,AAAA"}},
			"a file id that isn't one": fileAnswer("abc", "IMG_2041.jpg"),
		} {
			r := saveSet(t, w, p, e, base, set, map[string]any{"q_wound": "o_yes", "q_photo": answer})
			if r.Code != http.StatusBadRequest {
				t.Errorf("%s: %d %s", name, r.Code, r.Body)
			}
		}
		if got := patientAnswers(t, w, e, set); got != before {
			t.Errorf("answers changed: %s", got)
		}
		// Only a file question's answer names files (verification 1, N1): a "fileId" elsewhere is
		// just data, never a file of the episode's (nothing shows it as one).
		saveSet(t, w, p, e, base, set, map[string]any{"q_wound": map[string]any{"fileId": theirs.String(), "name": "Theirs.jpg"},
			"q_photo": fileAnswer(photo, "IMG_2041.jpg")}).Want(t, http.StatusOK)
		saveSet(t, w, p, e, base, set, map[string]any{"q_wound": "o_yes", "q_photo": fileAnswer(photo, "IMG_2041.jpg")}).Want(t, http.StatusOK)
	})
	t.Run("another trust's patient can't name this trust's file: 400", func(t *testing.T) {
		bhq := w.fx.PublishedHQ(t, w.b, w.bea, "files.json")
		be := w.fx.Episode(t, bhq, w.bob)
		pb := w.anon.AsPatient(t, be.Link, be.DateOfBirth)
		refused(t, saveSet(t, w, pb, be, patientPath(be, ""), bhq.Chapters[0], map[string]any{"q_letter": fileAnswer(photo, "IMG_2041.jpg")}), http.StatusBadRequest)
	})
	t.Run("no sign-in 401; staff aren't the patient 401", func(t *testing.T) {
		refused(t, saveSet(t, w, w.anon, e, base, set, map[string]any{}), http.StatusUnauthorized)
		refused(t, saveSet(t, w, w.clinician, e, base, set, map[string]any{}), http.StatusUnauthorized)
	})

	letter := recordUpload(t, patientUpload(t, w, p, e, "Letter.pdf", pdfType, pdfBytes))
	// S52 answers 2 (Rahul): the patient may change or remove the file until they send; taking it out
	// marks it removed in the record, with no General notes line (they're still deciding).
	t.Run("a file taken out of the answer is removed, by the patient, with no notes line", func(t *testing.T) {
		notesBefore := len(readEvents(t, w, e.ID))
		saveSet(t, w, p, e, base, set, map[string]any{"q_wound": "o_yes", "q_photo": fileAnswer(photo, "IMG_2041.jpg"),
			"q_letter": fileAnswer(letter, "Letter.pdf")}).Want(t, http.StatusOK)
		saveSet(t, w, p, e, base, set, map[string]any{"q_wound": "o_yes", "q_photo": fileAnswer(photo, "IMG_2041.jpg")}).Want(t, http.StatusOK)
		f := staffFiles(t, w, e)["Letter.pdf"]
		if !f.RemovedByPatient || f.RemovedByName != nil || f.RemovedReason == nil || *f.RemovedReason != "Taken out of the answer to “Your letter”." {
			t.Errorf("the letter %+v", f)
		}
		if photo := staffFiles(t, w, e)["IMG_2041.jpg"]; photo.RemovedByPatient {
			t.Errorf("the photo kept in the answer was removed: %+v", photo)
		}
		if events := readEvents(t, w, e.ID); len(events) != notesBefore {
			t.Errorf("notes added: %+v", events[notesBefore:])
		}
		if got := fileNames(listPatientFiles(t, p, e).Files); slices.Contains(got, "Letter.pdf") {
			t.Errorf("the patient still sees it: %v", got)
		}
		// It can't go back into the answer.
		r := saveSet(t, w, p, e, base, set, map[string]any{"q_wound": "o_yes", "q_photo": fileAnswer(photo, "IMG_2041.jpg"), "q_letter": fileAnswer(letter, "Letter.pdf")})
		refused(t, r, http.StatusBadRequest)
		if !strings.Contains(string(r.Body), "has been removed") {
			t.Errorf("body %s", r.Body)
		}
	})
	t.Run("a question a condition hides clears its answer: the file is removed too, with no notes line", func(t *testing.T) {
		notesBefore := len(readEvents(t, w, e.ID))
		saveSet(t, w, p, e, base, set, map[string]any{"q_wound": "o_no"}).Want(t, http.StatusOK)
		if events := readEvents(t, w, e.ID); len(events) != notesBefore {
			t.Errorf("notes added: %+v", events[notesBefore:])
		}
		if f := staffFiles(t, w, e)["IMG_2041.jpg"]; !f.RemovedByPatient || *f.RemovedReason != "Taken out of the answer to “A photo of your wound”." {
			t.Errorf("the photo %+v", f)
		}
	})
	t.Run("staff removing a file the answer holds doesn't stop the patient's saves", func(t *testing.T) {
		kept := recordUpload(t, patientUpload(t, w, p, e, "Scan.pdf", pdfType, pdfBytes))
		saveSet(t, w, p, e, base, set, map[string]any{"q_wound": "o_no", "q_letter": fileAnswer(kept, "Scan.pdf")}).Want(t, http.StatusOK)
		w.clinician.Do("POST", filesPath(w.a, e, "/"+kept.String()+"/remove"), map[string]string{"reason": "Made-up: wrong patient"}).Want(t, http.StatusNoContent)
		saveSet(t, w, p, e, base, set, map[string]any{"q_wound": "o_yes", "q_letter": fileAnswer(kept, "Scan.pdf")}).Want(t, http.StatusOK)
	})
	t.Run("a stale save removes nothing", func(t *testing.T) {
		one := recordUpload(t, patientUpload(t, w, p, e, "One.pdf", pdfType, pdfBytes))
		saveSet(t, w, p, e, base, set, map[string]any{"q_letter": fileAnswer(one, "One.pdf")}).Want(t, http.StatusOK)
		refused(t, p.Do("PUT", base+"/answers/"+set.String(), map[string]any{"data": map[string]any{}, "revision": 1}), http.StatusConflict)
		if f := staffFiles(t, w, e)["One.pdf"]; f.RemovedByPatient {
			t.Errorf("removed by a refused save: %+v", f)
		}
	})
	t.Run("once sent, the answers are frozen: a file can't be taken out", func(t *testing.T) {
		sent := w.fx.Episode(t, hq, w.cara)
		ps := w.anon.AsPatient(t, sent.Link, sent.DateOfBirth)
		kept := recordUpload(t, patientUpload(t, w, ps, sent, "Kept.pdf", pdfType, pdfBytes))
		saveSet(t, w, ps, sent, patientPath(sent, ""), set, map[string]any{"q_letter": fileAnswer(kept, "Kept.pdf")}).Want(t, http.StatusOK)
		ps.Do("POST", patientPath(sent, "/submit"), nil).Want(t, http.StatusNoContent)
		refused(t, saveSet(t, w, ps, sent, patientPath(sent, ""), set, map[string]any{}), http.StatusConflict)
		if f := staffFiles(t, w, sent)["Kept.pdf"]; f.RemovedByPatient || f.RemovedReason != nil {
			t.Errorf("removed after sending: %+v", f)
		}
	})
}

func TestHQFileOnBehalf(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	hq := w.fx.PublishedHQ(t, w.a, w.alex, "files.json")
	set := hq.Chapters[0]
	e := w.fx.Episode(t, hq, w.cara)
	form := func(h apitest.Hospital, ep apitest.Episode, rest string) string {
		return at(h, "/episodes/"+ep.ID.String()+"/patient-form"+rest)
	}
	upload := func(c *apitest.Client, h apitest.Hospital, ep apitest.Episode, name, contentType string, data []byte) *apitest.Resp {
		t.Helper()
		r := c.Do("POST", form(h, ep, "/files/upload-url"), fileReq(name, contentType, len(data)))
		if r.Code != http.StatusOK {
			return r
		}
		var signed struct{ Key string }
		r.Decode(t, &signed)
		w.anon.Storage.Store(signed.Key, contentType, data)
		return c.Do("POST", form(h, ep, "/files"), map[string]any{"key": signed.Key, "name": name, "contentType": contentType, "size": len(data)})
	}

	var photo uuid.UUID
	t.Run("happy path: the patient's own upload, entered by staff; audited", func(t *testing.T) {
		before := lastAuditID(t, w)
		photo = recordUpload(t, upload(w.clinician, w.a, e, "IMG_7.jpg", "image/jpeg", jpgBytes))
		var actions []string
		for _, a := range auditRows(t, w, before) {
			actions = append(actions, a.Action)
		}
		if !slices.Equal(actions, []string{"behalf.file_upload_url", "behalf.file_upload"}) {
			t.Errorf("audit %v", actions)
		}
		rows := filesOf(t, w, e.ID)
		if len(rows) != 1 || rows[0].UploadedByPatient == nil || *rows[0].UploadedByPatient != e.PatientID || rows[0].UploadedBy != nil ||
			rows[0].Visibility != "shared" {
			t.Errorf("rows %+v", rows)
		}
		f := staffFiles(t, w, e)["IMG_7.jpg"]
		if !f.UploadedByPatient || f.EnteredByName == nil || *f.EnteredByName != w.cara.Name {
			t.Errorf("listed %+v", f)
		}
		events := readEvents(t, w, e.ID)
		if last := events[len(events)-1]; last.Text != "File added on the patient's behalf: IMG_7.jpg" || last.User == nil || *last.User != w.cara.ID {
			t.Errorf("note %+v", last)
		}
		// The answer names it; taken out by staff, it's removed by them.
		saveSet(t, w, w.clinician, e, form(w.a, e, ""), set, map[string]any{"q_letter": fileAnswer(photo, "IMG_7.jpg")}).Want(t, http.StatusOK)
		saveSet(t, w, w.clinician, e, form(w.a, e, ""), set, map[string]any{}).Want(t, http.StatusOK)
		if f := staffFiles(t, w, e)["IMG_7.jpg"]; f.RemovedByPatient || f.RemovedByName == nil || *f.RemovedByName != w.cara.Name {
			t.Errorf("removed %+v", f)
		}
		// Staff taking it out keep their General notes line (only the patient's own take-out has none).
		events = readEvents(t, w, e.ID)
		if last := events[len(events)-1]; last.Text != "File removed: IMG_7.jpg: Taken out of the answer to “Your letter”." || last.User == nil || *last.User != w.cara.ID {
			t.Errorf("note %+v", last)
		}
	})
	t.Run("no sign-in 401; the patient's session isn't staff 401", func(t *testing.T) {
		refused(t, w.anon.Do("POST", form(w.a, e, "/files/upload-url"), fileReq("a.jpg", "image/jpeg", 10)), http.StatusUnauthorized)
		p := w.anon.AsPatient(t, e.Link, e.DateOfBirth)
		refused(t, p.Do("POST", form(w.a, e, "/files"), map[string]any{}), http.StatusUnauthorized)
	})
	t.Run("another hospital's or trust's staff: 404, nothing signed", func(t *testing.T) {
		signed := len(w.anon.Storage.Uploads())
		refused(t, w.site2.Do("POST", form(w.a2, e, "/files/upload-url"), fileReq("a.jpg", "image/jpeg", 10)), http.StatusNotFound)
		refused(t, w.otherClin.Do("POST", form(w.b, e, "/files/upload-url"), fileReq("a.jpg", "image/jpeg", 10)), http.StatusNotFound)
		if n := len(w.anon.Storage.Uploads()); n != signed {
			t.Errorf("signed %d more", n-signed)
		}
	})
	t.Run("invalid input: another type, too large, not what's inside: 400", func(t *testing.T) {
		refused(t, w.clinician.Do("POST", form(w.a, e, "/files/upload-url"), fileReq("setup.exe", "application/octet-stream", 10)), http.StatusBadRequest)
		refused(t, w.clinician.Do("POST", form(w.a, e, "/files/upload-url"), fileReq("Big.pdf", pdfType, 25_000_001)), http.StatusBadRequest)
		refused(t, upload(w.clinician, w.a, e, "Letter.pdf", pdfType, []byte("just text")), http.StatusBadRequest)
	})
	t.Run("once the HQ is sent, no more uploads for its answers: 409 (verification 1, N4)", func(t *testing.T) {
		sent := w.fx.Episode(t, hq, w.cara)
		w.clinician.Do("GET", form(w.a, sent, ""), nil).Want(t, http.StatusOK)
		w.clinician.Do("POST", form(w.a, sent, "/submit"), nil).Want(t, http.StatusNoContent)
		signed := len(w.anon.Storage.Uploads())
		refused(t, w.clinician.Do("POST", form(w.a, sent, "/files/upload-url"), fileReq("a.jpg", "image/jpeg", 10)), http.StatusConflict)
		refused(t, w.clinician.Do("POST", form(w.a, sent, "/files"), map[string]any{"key": "x", "name": "a.jpg", "contentType": "image/jpeg", "size": 10}), http.StatusConflict)
		if n := len(w.anon.Storage.Uploads()); n != signed {
			t.Errorf("signed %d more", n-signed)
		}
	})
	t.Run("archived: 409; files off: 403", func(t *testing.T) {
		off := w.fx.Episode(t, hq, w.cara)
		setStatus(t, w, off, "archived")
		refused(t, w.clinician.Do("POST", form(w.a, off, "/files/upload-url"), fileReq("a.jpg", "image/jpeg", 10)), http.StatusConflict)
		on := w.fx.Episode(t, hq, w.cara)
		sqlExec(t, w, `UPDATE hospitals SET settings = settings || '{"feature.files": false}' WHERE id = $1`, w.a.ID) // last: it stays off
		refused(t, w.clinician.Do("POST", form(w.a, on, "/files/upload-url"), fileReq("a.jpg", "image/jpeg", 10)), http.StatusForbidden)
	})
}

func TestHQFileClinicianCopy(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	hq := w.fx.PublishedHQ(t, w.a, w.alex, "files.json")
	set := hq.Chapters[0]
	e := w.fx.Episode(t, hq, w.cara)
	p := w.anon.AsPatient(t, e.Link, e.DateOfBirth)
	photo := recordUpload(t, patientUpload(t, w, p, e, "IMG_1.jpg", "image/jpeg", jpgBytes))
	answers := map[string]any{"q_wound": "o_yes", "q_photo": fileAnswer(photo, "IMG_1.jpg")}
	saveSet(t, w, p, e, patientPath(e, ""), set, answers).Want(t, http.StatusOK)
	p.Do("POST", patientPath(e, "/submit"), nil).Want(t, http.StatusNoContent)
	staff := addFile(t, w, e, "Leaflet.pdf", pdfType, pdfBytes, "shared")
	path := epPath(w.a, e, "/answers/"+set.String())
	save := func(data map[string]any, rev int) *apitest.Resp {
		return w.clinician.Do("PUT", path, map[string]any{"data": data, "validated": false, "revision": rev})
	}

	t.Run("happy path: the clinician's copy keeps the patient's file", func(t *testing.T) {
		save(answers, 0).Want(t, http.StatusOK)
	})
	t.Run("invalid input: staff's file, an unknown one, another shape: 400", func(t *testing.T) {
		for name, a := range map[string]any{
			"staff's file": fileAnswer(staff, "Leaflet.pdf"), "unknown": fileAnswer(uuid.New(), "IMG_1.jpg"),
			"base64": []map[string]any{{"name": "x.jpg", "type": "image/jpeg", "content": "data:,"}},
		} {
			if r := save(map[string]any{"q_wound": "o_yes", "q_photo": a}, 1); r.Code != http.StatusBadRequest {
				t.Errorf("%s: %d %s", name, r.Code, r.Body)
			}
		}
	})
	t.Run("removed by staff since, it's still the patient's answer", func(t *testing.T) {
		w.clinician.Do("POST", filesPath(w.a, e, "/"+photo.String()+"/remove"), map[string]string{"reason": "Made-up: blurred"}).Want(t, http.StatusNoContent)
		save(answers, 1).Want(t, http.StatusOK)
	})
	t.Run("another trust's clinician 404", func(t *testing.T) {
		refused(t, w.otherClin.Do("PUT", epPath(w.b, e, "/answers/"+set.String()), map[string]any{"data": answers, "validated": false, "revision": 2}), http.StatusNotFound)
	})
}

// S52 verification 1, F1: pre-fill never copies a file answer, even inside a repeating group's rows
// (another episode's file id would make every save of the set a 400); the rest of the row is copied,
// and the pre-filled set saves.
func TestHQFilePrefill(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	hq := w.fx.PublishedHQ(t, w.a, w.alex, "files.json")
	set := hq.Chapters[0]
	first := w.fx.Episode(t, hq, w.cara)
	p := w.anon.NewBrowser(t).AsPatient(t, first.Link, first.DateOfBirth)
	note := recordUpload(t, patientUpload(t, w, p, first, "Note.pdf", pdfType, pdfBytes))
	saveSet(t, w, p, first, patientPath(first, ""), set, map[string]any{"q_wound": "o_no",
		"q_docs": []any{map[string]any{"q_docs_what": "GP letter", "q_docs_file": fileAnswer(note, "Note.pdf")}}}).Want(t, http.StatusOK)
	p.Do("POST", patientPath(first, "/submit"), nil).Want(t, http.StatusNoContent)

	later := w.fx.EpisodeOf(t, hq, w.a, first.PatientID, w.cara, "")
	p2 := w.anon.NewBrowser(t).AsPatient(t, later.Link, later.DateOfBirth)
	form := getForm(t, p2, patientPath(later, ""))
	got := answersJSON(t, form.Answers[set.String()])
	if got != `{"q_docs":[{"q_docs_what":"GP letter"}],"q_wound":"o_no"}` {
		t.Errorf("pre-filled %s", got)
	}
	if strings.Contains(got, note.String()) {
		t.Errorf("the earlier file was copied: %s", got)
	}
	r := p2.Do("PUT", patientPath(later, "/answers/"+set.String()), map[string]any{
		"data": form.Answers[set.String()], "revision": form.Revisions[set.String()]})
	r.Want(t, http.StatusOK)
}
