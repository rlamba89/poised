package storage

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Put and List are S64's: the audit log's export is written by the API (Put) under its own prefix,
// and the daily housekeeping lists what's in storage (List) to find objects with no files row.

func exportKey() string { return ExportPrefix + uuid.NewString() + "/" + uuid.NewString() }

func TestLocalPutThenHeadAndDownload(t *testing.T) {
	ls := newLocal(t)
	ctx := context.Background()
	key := exportKey()
	body := "Time,Who\n2026-12-24T09:00:00Z,Ada Admin\n"
	if err := ls.Put(ctx, key, "text/csv; charset=utf-8", int64(len(body)), strings.NewReader(body)); err != nil {
		t.Fatal(err)
	}
	o, err := ls.Head(ctx, key, 8)
	if err != nil {
		t.Fatal(err)
	}
	if o.Size != int64(len(body)) || o.ContentType != "text/csv; charset=utf-8" || string(o.Head) != "Time,Who" {
		t.Errorf("Head = %+v", o)
	}
	link, err := ls.SignDownload(ctx, key, "audit.csv", 5*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	// The link is served by the store's own routes, as a file's download is.
	got, err := ls.srv.Client().Get(ls.srv.URL + link)
	if err != nil {
		t.Fatal(err)
	}
	defer got.Body.Close()
	read, _ := io.ReadAll(got.Body)
	if got.StatusCode != 200 || string(read) != body {
		t.Errorf("download %d %q", got.StatusCode, read)
	}
	if cd := got.Header.Get("Content-Disposition"); cd != `attachment; filename=audit.csv` {
		t.Errorf("Content-Disposition %q", cd)
	}
}

// A size the body doesn't match is refused, so a half-written export is never left behind.
func TestLocalPutShortBody(t *testing.T) {
	ls := newLocal(t)
	key := exportKey()
	err := ls.Put(context.Background(), key, "text/csv", 100, strings.NewReader("only ten!!"))
	if err == nil {
		t.Fatal("want an error")
	}
	if _, err := ls.Head(context.Background(), key, 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("after a refused Put: %v", err)
	}
}

func TestLocalList(t *testing.T) {
	ls := newLocal(t)
	ctx := context.Background()
	org, episode := uuid.NewString(), uuid.NewString()
	keys := []string{org + "/" + episode + "/" + uuid.NewString(), org + "/" + episode + "/" + uuid.NewString()}
	for _, k := range keys {
		if err := ls.Put(ctx, k, "application/pdf", 5, strings.NewReader("%PDF-")); err != nil {
			t.Fatal(err)
		}
	}
	export := exportKey()
	if err := ls.Put(ctx, export, "text/csv", 3, strings.NewReader("a,b")); err != nil {
		t.Fatal(err)
	}
	all, err := ls.List(ctx, "", "", 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("all = %v", all)
	}
	for i := 1; i < len(all); i++ { // key order, so a caller can page with `after`
		if all[i-1].Key >= all[i].Key {
			t.Errorf("out of order: %v", all)
		}
	}
	// The type's beside each file in the folder (".type"), and is never listed as an object.
	for _, e := range all {
		if strings.HasSuffix(e.Key, ".type") {
			t.Errorf("listed %q", e.Key)
		}
		if e.Size == 0 || e.Modified.IsZero() {
			t.Errorf("entry %+v", e)
		}
	}
	only, err := ls.List(ctx, ExportPrefix, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(only) != 1 || only[0].Key != export {
		t.Errorf("exports = %v", only)
	}
	page, err := ls.List(ctx, "", "", 2)
	if err != nil || len(page) != 2 {
		t.Fatalf("page = %v, %v", page, err)
	}
	rest, err := ls.List(ctx, "", page[1].Key, 2)
	if err != nil || len(rest) != 1 || rest[0].Key != all[2].Key {
		t.Fatalf("rest = %v, %v", rest, err)
	}
}

func TestRecorderPutAndList(t *testing.T) {
	r := &Recorder{}
	ctx := context.Background()
	if err := r.Put(ctx, "a/b/c", "application/pdf", 5, strings.NewReader("%PDF-")); err != nil {
		t.Fatal(err)
	}
	if err := r.Put(ctx, ExportPrefix+"x/y", "text/csv", 3, strings.NewReader("a,b")); err != nil {
		t.Fatal(err)
	}
	if !r.Has("a/b/c") || string(r.Object(ExportPrefix+"x/y")) != "a,b" {
		t.Errorf("stored %q", r.Object(ExportPrefix+"x/y"))
	}
	got, err := r.List(ctx, ExportPrefix, "", 10)
	if err != nil || len(got) != 1 || got[0].Key != ExportPrefix+"x/y" {
		t.Fatalf("list = %v, %v", got, err)
	}
	// FailPut makes the next write fail, for "storage failing is an error, not an empty file".
	r.FailPut(errors.New("no room"))
	if err := r.Put(ctx, "a/b/d", "application/pdf", 5, strings.NewReader("%PDF-")); err == nil || r.Has("a/b/d") {
		t.Errorf("err %v, stored %v", err, r.Has("a/b/d"))
	}
}

func TestS3PutAndList(t *testing.T) {
	f := &fakeS3{}
	b := testS3(f)
	ctx := context.Background()
	if err := b.Put(ctx, ExportPrefix+"o/u", "text/csv; charset=utf-8", 3, strings.NewReader("a,b")); err != nil {
		t.Fatal(err)
	}
	if len(f.puts) != 1 || f.puts[0] != ExportPrefix+"o/u text/csv; charset=utf-8 3 a,b" {
		t.Errorf("puts %v", f.puts)
	}
	f.listed = []string{"a/b/c", "a/b/d"}
	got, err := b.List(ctx, "a/", "a/b/b", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Key != "a/b/c" || got[1].Key != "a/b/d" {
		t.Errorf("list %v", got)
	}
	if f.listArgs != "prefix a/ after a/b/b max 2" {
		t.Errorf("list args %q", f.listArgs)
	}
}
