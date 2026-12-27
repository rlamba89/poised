package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// localServer is a Local store in a temporary folder, with its routes on a test server, and a
// clock the test moves.
type localServer struct {
	*Local
	srv *httptest.Server
	now time.Time
}

func newLocal(t *testing.T) *localServer {
	t.Helper()
	ls := &localServer{now: time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC)}
	ls.Local = &Local{Dir: t.TempDir(), Secret: []byte("local-test-secret"), Prefix: "/api/dev/storage", Now: func() time.Time { return ls.now }}
	mux := http.NewServeMux()
	ls.Routes(mux)
	ls.srv = httptest.NewServer(mux)
	t.Cleanup(ls.srv.Close)
	return ls
}

func testKey() string {
	return uuid.NewString() + "/" + uuid.NewString() + "/" + uuid.NewString()
}

// post sends the form as a browser does: the fields first (sorted, for a stable order), then the file.
func (ls *localServer) post(t *testing.T, f Form, fileField string, data []byte) *http.Response {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	names := make([]string, 0, len(f.Fields))
	for k := range f.Fields {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		if err := w.WriteField(k, f.Fields[k]); err != nil {
			t.Fatal(err)
		}
	}
	part, err := w.CreateFormFile(fileField, "upload.bin")
	if err != nil {
		t.Fatal(err)
	}
	part.Write(data)
	w.Close()
	if !strings.HasPrefix(f.URL, "/api/dev/storage/") {
		t.Fatalf("upload URL %q", f.URL)
	}
	res, err := http.Post(ls.srv.URL+f.URL, w.FormDataContentType(), &body)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { res.Body.Close() })
	return res
}

func (ls *localServer) sign(t *testing.T, key, contentType string, max int64) Form {
	t.Helper()
	f, err := ls.SignUpload(context.Background(), Upload{Key: key, ContentType: contentType, MaxSize: max, Expires: 15 * time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	if f.Fields["key"] != key || f.Fields["Content-Type"] != contentType {
		t.Fatalf("fields = %v", f.Fields)
	}
	return f
}

func wantStatus(t *testing.T, res *http.Response, code int) {
	t.Helper()
	if res.StatusCode != code {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("status %d, want %d: %s", res.StatusCode, code, b)
	}
}

func TestLocalUploadThenHead(t *testing.T) {
	ls := newLocal(t)
	key := testKey()
	data := []byte("%PDF-1.7 a made-up letter")
	wantStatus(t, ls.post(t, ls.sign(t, key, "application/pdf", 100), "file", data), http.StatusNoContent)
	o, err := ls.Head(context.Background(), key, 5)
	if err != nil {
		t.Fatal(err)
	}
	if o.Size != int64(len(data)) || o.ContentType != "application/pdf" || string(o.Head) != "%PDF-" {
		t.Errorf("Head = %+v", o)
	}
	all, err := ls.Head(context.Background(), key, 1000)
	if err != nil || !bytes.Equal(all.Head, data) {
		t.Errorf("Head(1000) = %q, %v", all.Head, err)
	}
}

func TestLocalUploadRefused(t *testing.T) {
	ls := newLocal(t)
	key := testKey()
	good := ls.sign(t, key, "application/pdf", 10)
	with := func(change func(f map[string]string)) Form {
		fields := map[string]string{}
		for k, v := range good.Fields {
			fields[k] = v
		}
		change(fields)
		return Form{URL: good.URL, Fields: fields}
	}
	for _, c := range []struct {
		name string
		form Form
		file string
		data []byte
		want int
	}{
		{"too large", good, "file", bytes.Repeat([]byte("x"), 11), http.StatusBadRequest},
		{"empty", good, "file", nil, http.StatusBadRequest},
		{"another key", with(func(f map[string]string) { f["key"] = testKey() }), "file", []byte("12345"), http.StatusForbidden},
		{"another type", with(func(f map[string]string) { f["Content-Type"] = "text/html" }), "file", []byte("12345"), http.StatusForbidden},
		{"a changed policy", with(func(f map[string]string) { f["policy"] = f["policy"][1:] }), "file", []byte("12345"), http.StatusForbidden},
		{"no signature", with(func(f map[string]string) { delete(f, "x-signature") }), "file", []byte("12345"), http.StatusForbidden},
		{"no file", good, "other", []byte("12345"), http.StatusBadRequest},
	} {
		t.Run(c.name, func(t *testing.T) {
			wantStatus(t, ls.post(t, c.form, c.file, c.data), c.want)
			if _, err := ls.Head(context.Background(), key, 4); !errors.Is(err, ErrNotFound) {
				t.Errorf("something was kept: %v", err)
			}
		})
	}
	t.Run("expired", func(t *testing.T) {
		ls.now = ls.now.Add(16 * time.Minute)
		wantStatus(t, ls.post(t, good, "file", []byte("12345")), http.StatusForbidden)
	})
	t.Run("a key that isn't a key", func(t *testing.T) {
		if _, err := ls.SignUpload(context.Background(), Upload{Key: "../../etc/passwd", ContentType: "application/pdf", MaxSize: 10, Expires: time.Minute}); err == nil {
			t.Error("signed a path outside the folder")
		}
		if _, err := ls.Head(context.Background(), "../x", 4); err == nil || errors.Is(err, ErrNotFound) {
			t.Errorf("Head(../x) = %v", err)
		}
	})
	if entries, _ := os.ReadDir(ls.Dir); len(entries) != 0 {
		var names []string
		filepath.WalkDir(ls.Dir, func(p string, d os.DirEntry, _ error) error {
			if !d.IsDir() {
				names = append(names, p)
			}
			return nil
		})
		if len(names) != 0 {
			t.Errorf("files left behind: %v", names)
		}
	}
}

func TestLocalDownload(t *testing.T) {
	ls := newLocal(t)
	key := testKey()
	data := []byte("\x89PNG\r\n\x1a\n made-up image")
	wantStatus(t, ls.post(t, ls.sign(t, key, "image/png", 100), "file", data), http.StatusNoContent)
	link, err := ls.SignDownload(context.Background(), key, "Chest X-ray, März.png", 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	get := func(link string) *http.Response {
		t.Helper()
		res, err := http.Get(ls.srv.URL + link)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { res.Body.Close() })
		return res
	}
	res := get(link)
	wantStatus(t, res, http.StatusOK)
	body, _ := io.ReadAll(res.Body)
	if !bytes.Equal(body, data) {
		t.Errorf("body = %q", body)
	}
	disp, params, err := mime.ParseMediaType(res.Header.Get("Content-Disposition"))
	if err != nil || disp != "attachment" || params["filename"] != "Chest X-ray, März.png" {
		t.Errorf("Content-Disposition %q: %s %v %v", res.Header.Get("Content-Disposition"), disp, params, err)
	}
	if res.Header.Get("X-Content-Type-Options") != "nosniff" || res.Header.Get("Content-Type") != "image/png" {
		t.Errorf("headers %v", res.Header)
	}
	t.Run("another name or key in the link is refused", func(t *testing.T) {
		wantStatus(t, get(strings.Replace(link, "Chest", "Other", 1)), http.StatusForbidden)
		other := testKey()
		wantStatus(t, get(strings.Replace(link, strings.ReplaceAll(key, "/", "%2F"), strings.ReplaceAll(other, "/", "%2F"), 1)), http.StatusForbidden)
	})
	t.Run("expired", func(t *testing.T) {
		ls.now = ls.now.Add(6 * time.Minute)
		wantStatus(t, get(link), http.StatusForbidden)
	})
}

func TestLocalDelete(t *testing.T) {
	ls := newLocal(t)
	key := testKey()
	wantStatus(t, ls.post(t, ls.sign(t, key, "application/pdf", 100), "file", []byte("%PDF-")), http.StatusNoContent)
	if err := ls.Delete(context.Background(), key); err != nil {
		t.Fatal(err)
	}
	if _, err := ls.Head(context.Background(), key, 4); !errors.Is(err, ErrNotFound) {
		t.Errorf("Head after Delete = %v", err)
	}
	if err := ls.Delete(context.Background(), key); err != nil {
		t.Errorf("deleting nothing: %v", err)
	}
}

func TestAttachment(t *testing.T) {
	for name, want := range map[string]string{
		"ECG.pdf":         `attachment; filename=ECG.pdf`,
		"my letter.pdf":   `attachment; filename="my letter.pdf"`,
		`quote".pdf`:      `attachment; filename="quote\".pdf"`,
		"Résumé.pdf":      `attachment; filename*=utf-8''R%C3%A9sum%C3%A9.pdf`,
		"semi;colon.docx": `attachment; filename="semi;colon.docx"`,
	} {
		if got := Attachment(name); got != want {
			t.Errorf("Attachment(%q) = %s, want %s", name, got, want)
		}
	}
}

// Recording moves the checked upload from its staging key to its final one, which no form writes
// to: a form posted again later lands in staging, never over the recorded file (S50 verification 1).
func TestLocalMove(t *testing.T) {
	ls := newLocal(t)
	final := testKey()
	staging := "uploads/" + final
	form := ls.sign(t, staging, "application/pdf", 100)
	wantStatus(t, ls.post(t, form, "file", []byte("%PDF-1.7 checked")), http.StatusNoContent)
	if err := ls.Move(context.Background(), staging, final); err != nil {
		t.Fatal(err)
	}
	if _, err := ls.Head(context.Background(), staging, 4); !errors.Is(err, ErrNotFound) {
		t.Errorf("staging after Move: %v", err)
	}
	o, err := ls.Head(context.Background(), final, 100)
	if err != nil || string(o.Head) != "%PDF-1.7 checked" || o.ContentType != "application/pdf" {
		t.Fatalf("final = %+v, %v", o, err)
	}
	// The same form again: it writes staging only; the recorded file is unchanged.
	wantStatus(t, ls.post(t, form, "file", []byte("swapped text")), http.StatusNoContent)
	if o, _ := ls.Head(context.Background(), final, 100); string(o.Head) != "%PDF-1.7 checked" {
		t.Errorf("the recorded file changed: %q", o.Head)
	}
	// Moving onto a recorded file is refused, and a missing staging object is ErrNotFound.
	if err := ls.Move(context.Background(), staging, final); err == nil {
		t.Error("moved over a recorded file")
	}
	if err := ls.Move(context.Background(), "uploads/"+testKey(), testKey()); !errors.Is(err, ErrNotFound) {
		t.Errorf("Move of nothing = %v", err)
	}
	if err := ls.Move(context.Background(), "../x", final); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("Move(../x) = %v", err)
	}
}

func TestRecorderMove(t *testing.T) {
	var r Recorder
	// OnMove runs just before a move, as a form posted again at that moment would (verification 2).
	r.OnMove(func(from, to string) { r.Store(from, "image/png", []byte("swapped")) })
	r.Store("uploads/m", "image/png", []byte("x"))
	if err := r.Move(context.Background(), "uploads/m", "m"); err != nil {
		t.Fatal(err)
	}
	if o, _ := r.Head(context.Background(), "m", 10); string(o.Head) != "swapped" {
		t.Errorf("OnMove's bytes weren't moved: %q", o.Head)
	}
	r.OnMove(nil)
	r.Store("uploads/k", "image/png", []byte("x"))
	if err := r.Move(context.Background(), "uploads/k", "k"); err != nil || r.Has("uploads/k") || !r.Has("k") {
		t.Errorf("Move: %v", err)
	}
	if err := r.Move(context.Background(), "uploads/k", "k"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Move of nothing = %v", err)
	}
	r.Store("uploads/j", "image/png", []byte("y"))
	if err := r.Move(context.Background(), "uploads/j", "k"); err == nil {
		t.Error("moved over an object")
	}
}
