package storage

import (
	"context"
	"errors"
	"io"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

// Recorder is the storage of the integration tests (apitest): objects in memory, and a record
// of what it was asked to sign and delete. A test plays the browser's upload with Put.
type Recorder struct {
	mu        sync.Mutex
	objects   map[string]recorded
	uploads   []Upload
	downloads []Download
	deleted   []string
	onMove    func(from, to string)
	moveErr   error
	putErr    error
	// Now is the clock an object's stored time comes from (nil: the system clock).
	Now func() time.Time
}

// FailPut makes the next Put (and every one after it) answer err (nil: none), for "storage failing
// is an error, not an empty file" (S64).
func (r *Recorder) FailPut(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.putErr = err
}

// FailAfterMove makes each Move do the move and then answer err (nil: none), as S3's copy does
// when its reply is lost (the caller left mid-call; S50 verification 3).
func (r *Recorder) FailAfterMove(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.moveErr = err
}

// OnMove sets a function run just before each Move (nil: none), e.g. to play a form posted again
// while the API records the file.
func (r *Recorder) OnMove(f func(from, to string)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.onMove = f
}

type recorded struct {
	contentType string
	data        []byte
	at          time.Time // when it was stored, for List
}

// Now is the clock List's Modified comes from (nil: the system clock), so a test can age an object.
func (r *Recorder) at() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}

// Download is one SignDownload call.
type Download struct {
	Key, Name string
	Expires   time.Duration
}

// RecorderURL is where the Recorder's forms and links point; nothing serves it.
const RecorderURL = "https://storage.test"

// Store puts an object there, as the browser's upload with a signed form would. (Put is the
// Storage interface's own write, S64.)
func (r *Recorder) Store(key, contentType string, data []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.objects == nil {
		r.objects = map[string]recorded{}
	}
	r.objects[key] = recorded{contentType: contentType, data: append([]byte(nil), data...), at: r.at()}
}

// Has reports whether an object is stored at key.
func (r *Recorder) Has(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.objects[key]
	return ok
}

// Uploads are the upload forms signed, in order.
func (r *Recorder) Uploads() []Upload {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Upload(nil), r.uploads...)
}

// Downloads are the download links signed, in order.
func (r *Recorder) Downloads() []Download {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Download(nil), r.downloads...)
}

// Deleted are the keys deleted, in order.
func (r *Recorder) Deleted() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.deleted...)
}

func (r *Recorder) SignUpload(_ context.Context, u Upload) (Form, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.uploads = append(r.uploads, u)
	return Form{URL: RecorderURL + "/upload", Fields: map[string]string{"key": u.Key, "Content-Type": u.ContentType}}, nil
}

func (r *Recorder) Head(_ context.Context, key string, n int) (Object, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	o, ok := r.objects[key]
	if !ok {
		return Object{}, ErrNotFound
	}
	return Object{Size: int64(len(o.data)), ContentType: o.contentType, Head: append([]byte(nil), o.data[:min(n, len(o.data))]...)}, nil
}

func (r *Recorder) SignDownload(_ context.Context, key, name string, expires time.Duration) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.downloads = append(r.downloads, Download{Key: key, Name: name, Expires: expires})
	return RecorderURL + "/download/" + key + "?" + url.Values{"name": {name}}.Encode(), nil
}

func (r *Recorder) Move(_ context.Context, from, to string) error {
	r.mu.Lock()
	hook := r.onMove
	r.mu.Unlock()
	if hook != nil {
		hook(from, to)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	o, ok := r.objects[from]
	if !ok {
		return ErrNotFound
	}
	if _, taken := r.objects[to]; taken {
		return errors.New("storage: " + to + " already holds an object")
	}
	r.objects[to] = o
	delete(r.objects, from)
	return r.moveErr
}

func (r *Recorder) Put(_ context.Context, key, contentType string, size int64, body io.Reader) error {
	r.mu.Lock()
	fail := r.putErr
	r.mu.Unlock()
	if fail != nil {
		return fail
	}
	data, err := io.ReadAll(io.LimitReader(body, size+1))
	if err != nil {
		return err
	}
	if int64(len(data)) != size {
		return errors.New("storage: the body isn't the size it says")
	}
	r.Store(key, contentType, data)
	return nil
}

func (r *Recorder) List(_ context.Context, prefix, after string, max int) ([]Entry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Entry
	for key, o := range r.objects {
		if strings.HasPrefix(key, prefix) && key > after {
			out = append(out, Entry{Key: key, Size: int64(len(o.data)), Modified: o.at})
		}
	}
	slices.SortFunc(out, func(a, b Entry) int { return strings.Compare(a.Key, b.Key) })
	if len(out) > max {
		out = out[:max]
	}
	return out, nil
}

// Object is what is stored at key, or nil.
func (r *Recorder) Object(key string) []byte {
	r.mu.Lock()
	defer r.mu.Unlock()
	o, ok := r.objects[key]
	if !ok {
		return nil
	}
	return append([]byte(nil), o.data...)
}

func (r *Recorder) Delete(_ context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.objects, key)
	r.deleted = append(r.deleted, key)
	return nil
}
