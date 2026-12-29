package repocheck_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// What is already stored is never rewritten by a release (plan C10, session S66): our clinical
// logic lives in packages/clinical, so a release can change what a live HQ would give, but a
// result, a validated answer or an ASA grade saved before it stays exactly as it was saved. The
// guard is on the queries themselves: the only statement that touches form_outputs is its INSERT,
// so no release, migration or handler can go back over the stored results.
//
// A safety fix (Rahul, 29 Dec) is no exception: the safe rule applies from the release on, to what
// is worked out next. Nothing goes back and rewrites what a clinician has already read.
func TestNothingUpdatesOrDeletesAStoredResult(t *testing.T) {
	dir := filepath.Join("..", "..", "db", "queries")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	// "UPDATE form_outputs", "DELETE FROM form_outputs", or form_outputs in an UPDATE's FROM/USING.
	bad := regexp.MustCompile(`(?is)\b(update|delete\s+from)\s+form_outputs\b`)
	files := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		files++
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if m := bad.FindString(string(raw)); m != "" {
			t.Errorf("%s: %q — a stored result is never changed or deleted (S66)", e.Name(), m)
		}
	}
	if files == 0 {
		t.Fatal("no queries were scanned")
	}
}
