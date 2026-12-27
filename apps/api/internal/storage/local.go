package storage

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Local keeps the files in a folder on this computer (STORAGE=local; S50 answers 1): for building
// and testing locally only. Config refuses it with CONFIG_STRICT, so hosted environments always use
// S3 (S53). It behaves as S3 does for the browser:
//
//   - SignUpload's form posts to Prefix + "/upload" (a dev-only route, Routes), with a signed
//     policy holding the same rules S3's presigned POST enforces: the key, the Content-Type, at most
//     MaxSize bytes (and at least 1), and the expiry. Anything else is refused (403; 400 for the size);
//   - SignDownload's link (Prefix + "/download") sends the file with Content-Disposition:
//     attachment and its name, until it expires.
//
// Each file is kept at Dir/{key}, with its type beside it ({key}.type). The links are signed
// with Secret (HMAC-SHA256), so the routes need no sign-in, as S3's presigned links don't.
type Local struct {
	Dir    string
	Secret []byte
	Prefix string           // where Routes serves, e.g. /api/dev/storage
	Now    func() time.Time // nil: the system clock
}

// LocalPrefix is where the API serves the local store's routes (STORAGE=local).
const LocalPrefix = "/api/dev/storage"

// keyRe is a files.Key, or its staging key (files.StagingKey: uploads/ first): three lower-case
// uuids; or an export's key (ExportKey: exports/ and two). Nothing else is ever a path here.
const uuidRe = `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`

var keyRe = regexp.MustCompile(`^((uploads/)?` + uuidRe + `(/` + uuidRe + `){2}|` + ExportPrefix + uuidRe + `/` + uuidRe + `)$`)

var errBadKey = errors.New("storage: not a file key")

// maxUploadBody caps an upload request's body whatever its policy says: the largest file (25 MB)
// and its form fields fit.
const maxUploadBody = 32 << 20

func (l *Local) now() time.Time {
	if l.Now != nil {
		return l.Now()
	}
	return time.Now()
}

func (l *Local) path(key string) (string, error) {
	if !keyRe.MatchString(key) {
		return "", errBadKey
	}
	return filepath.Join(l.Dir, filepath.FromSlash(key)), nil
}

func (l *Local) sign(parts ...string) string {
	mac := hmac.New(sha256.New, l.Secret)
	for _, p := range parts {
		mac.Write([]byte(p))
		mac.Write([]byte{'\n'})
	}
	return hex.EncodeToString(mac.Sum(nil))
}

func (l *Local) verify(sig string, parts ...string) bool {
	return hmac.Equal([]byte(sig), []byte(l.sign(parts...)))
}

// localPolicy is what an upload form allows, signed into its "policy" field.
type localPolicy struct {
	Expiration  time.Time `json:"expiration"`
	Key         string    `json:"key"`
	ContentType string    `json:"contentType"`
	MaxSize     int64     `json:"maxSize"`
}

func (l *Local) SignUpload(_ context.Context, u Upload) (Form, error) {
	if _, err := l.path(u.Key); err != nil {
		return Form{}, err
	}
	p, err := json.Marshal(localPolicy{Expiration: l.now().Add(u.Expires).UTC(), Key: u.Key, ContentType: u.ContentType, MaxSize: u.MaxSize})
	if err != nil {
		return Form{}, err
	}
	policy := base64.StdEncoding.EncodeToString(p)
	return Form{URL: l.Prefix + "/upload", Fields: map[string]string{
		"key": u.Key, "Content-Type": u.ContentType, "policy": policy, "x-signature": l.sign("upload", policy),
	}}, nil
}

func (l *Local) Head(_ context.Context, key string, n int) (Object, error) {
	p, err := l.path(key)
	if err != nil {
		return Object{}, err
	}
	f, err := os.Open(p)
	if errors.Is(err, fs.ErrNotExist) {
		return Object{}, ErrNotFound
	}
	if err != nil {
		return Object{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return Object{}, err
	}
	head := make([]byte, n)
	got, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return Object{}, err
	}
	ct, err := os.ReadFile(p + ".type")
	if err != nil {
		return Object{}, err
	}
	return Object{Size: info.Size(), ContentType: string(ct), Head: head[:got]}, nil
}

func (l *Local) SignDownload(_ context.Context, key, name string, expires time.Duration) (string, error) {
	if _, err := l.path(key); err != nil {
		return "", err
	}
	exp := strconv.FormatInt(l.now().Add(expires).Unix(), 10)
	q := url.Values{"key": {key}, "name": {name}, "expires": {exp}, "signature": {l.sign("download", key, name, exp)}}
	return l.Prefix + "/download?" + q.Encode(), nil
}

func (l *Local) Move(_ context.Context, from, to string) error {
	src, err := l.path(from)
	if err != nil {
		return err
	}
	dst, err := l.path(to)
	if err != nil {
		return err
	}
	if _, err := os.Stat(src); errors.Is(err, fs.ErrNotExist) {
		return ErrNotFound
	}
	if _, err := os.Stat(dst); err == nil {
		return fmt.Errorf("storage: %s already holds a file", to)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	// The data first, then its type; if the type can't follow, the data goes back.
	if err := os.Rename(src, dst); err != nil {
		return err
	}
	if err := os.Rename(src+".type", dst+".type"); err != nil {
		if back := os.Rename(dst, src); back != nil {
			return errors.Join(err, back)
		}
		return err
	}
	return nil
}

// Put writes the object, replacing anything at the key: into a temporary file first, so a body
// that doesn't match its size leaves nothing behind.
func (l *Local) Put(_ context.Context, key, contentType string, size int64, body io.Reader) error {
	dest, err := l.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".put-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // gone once renamed, or on an error
	n, err := io.Copy(tmp, io.LimitReader(body, size+1))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if n != size {
		return fmt.Errorf("storage: %s got %d bytes, not the %d its size says", key, n, size)
	}
	if err := os.WriteFile(dest+".type", []byte(contentType), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dest)
}

// List walks the folder. The type kept beside each object (".type") is never an object itself.
func (l *Local) List(_ context.Context, prefix, after string, max int) ([]Entry, error) {
	var out []Entry
	err := filepath.WalkDir(l.Dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || strings.HasSuffix(path, ".type") || strings.Contains(d.Name(), ".put-") || strings.Contains(d.Name(), ".upload-") {
			return nil
		}
		rel, err := filepath.Rel(l.Dir, path)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		if !strings.HasPrefix(key, prefix) || key <= after {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		out = append(out, Entry{Key: key, Size: info.Size(), Modified: info.ModTime()})
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(out, func(a, b Entry) int { return strings.Compare(a.Key, b.Key) })
	if len(out) > max {
		out = out[:max]
	}
	return out, nil
}

func (l *Local) Delete(_ context.Context, key string) error {
	p, err := l.path(key)
	if err != nil {
		return err
	}
	for _, f := range []string{p, p + ".type"} {
		if err := os.Remove(f); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

// Routes adds the dev-only upload and download routes. They need no sign-in: each request carries
// its own signature, as S3's presigned ones do.
func (l *Local) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST "+l.Prefix+"/upload", l.upload)
	mux.HandleFunc("GET "+l.Prefix+"/download", l.download)
}

func refuse(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// upload takes the form SignUpload made: its fields, then the file. As on S3, nothing is kept
// unless every rule holds.
func (l *Local) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBody)
	mr, err := r.MultipartReader()
	if err != nil {
		refuse(w, http.StatusBadRequest, "The upload could not be read.")
		return
	}
	fields := map[string]string{}
	var file io.Reader
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			refuse(w, http.StatusBadRequest, "The upload could not be read.")
			return
		}
		if part.FormName() == "file" {
			file = part
			break // the file is last, as S3 requires: anything after it is ignored
		}
		v, err := io.ReadAll(io.LimitReader(part, 16<<10))
		if err != nil {
			refuse(w, http.StatusBadRequest, "The upload could not be read.")
			return
		}
		fields[part.FormName()] = string(v)
	}
	p, msg := l.checkPolicy(fields)
	if msg != "" {
		refuse(w, http.StatusForbidden, msg)
		return
	}
	if file == nil {
		refuse(w, http.StatusBadRequest, "The upload has no file.")
		return
	}
	if status, msg := l.keep(p, file); msg != "" {
		refuse(w, status, msg)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// checkPolicy checks the form's signed policy, and that its fields are the policy's.
func (l *Local) checkPolicy(fields map[string]string) (localPolicy, string) {
	var p localPolicy
	policy := fields["policy"]
	if policy == "" || !l.verify(fields["x-signature"], "upload", policy) {
		return p, "The upload's signature doesn't match its policy."
	}
	raw, err := base64.StdEncoding.DecodeString(policy)
	if err != nil || json.Unmarshal(raw, &p) != nil {
		return p, "The upload's policy could not be read."
	}
	switch {
	case !l.now().Before(p.Expiration):
		return p, "The upload's policy has expired."
	case fields["key"] != p.Key:
		return p, "The upload's key isn't the one its policy allows."
	case fields["Content-Type"] != p.ContentType:
		return p, "The upload's type isn't the one its policy allows."
	}
	return p, ""
}

// keep writes the file at its key, if its size is within the policy's: into a temporary file
// first, so a refused or broken upload leaves nothing.
func (l *Local) keep(p localPolicy, file io.Reader) (int, string) {
	dest, err := l.path(p.Key)
	if err != nil {
		return http.StatusForbidden, "The upload's key isn't a file key."
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return http.StatusInternalServerError, "The file could not be kept."
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".upload-*")
	if err != nil {
		return http.StatusInternalServerError, "The file could not be kept."
	}
	defer os.Remove(tmp.Name()) // gone once renamed, or on a refusal
	n, err := io.Copy(tmp, io.LimitReader(file, p.MaxSize+1))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	switch {
	case err != nil:
		return http.StatusBadRequest, "The upload could not be read."
	case n > p.MaxSize:
		return http.StatusBadRequest, fmt.Sprintf("The file is larger than the %d bytes its policy allows.", p.MaxSize)
	case n == 0:
		return http.StatusBadRequest, "The file is empty."
	}
	if err := os.WriteFile(dest+".type", []byte(p.ContentType), 0o600); err != nil {
		return http.StatusInternalServerError, "The file could not be kept."
	}
	if err := os.Rename(tmp.Name(), dest); err != nil {
		return http.StatusInternalServerError, "The file could not be kept."
	}
	return 0, ""
}

// download sends the file named by a SignDownload link, as an attachment.
func (l *Local) download(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	key, name, exp := q.Get("key"), q.Get("name"), q.Get("expires")
	if !l.verify(q.Get("signature"), "download", key, name, exp) {
		refuse(w, http.StatusForbidden, "The link's signature doesn't match.")
		return
	}
	if at, err := strconv.ParseInt(exp, 10, 64); err != nil || !l.now().Before(time.Unix(at, 0)) {
		refuse(w, http.StatusForbidden, "The link has expired.")
		return
	}
	p, err := l.path(key)
	if err != nil {
		refuse(w, http.StatusForbidden, "The link's key isn't a file key.")
		return
	}
	f, err := os.Open(p)
	if err != nil {
		refuse(w, http.StatusNotFound, "No such file.")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		refuse(w, http.StatusInternalServerError, "The file could not be read.")
		return
	}
	ct, err := os.ReadFile(p + ".type")
	if err != nil {
		refuse(w, http.StatusInternalServerError, "The file could not be read.")
		return
	}
	h := w.Header()
	h.Set("Content-Type", string(ct))
	h.Set("Content-Disposition", Attachment(name))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "private, no-store")
	h.Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	io.Copy(w, f)
}
