package httpapi

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/google/uuid"
)

func TestAuditStatus(t *testing.T) {
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	timedOut, stop := context.WithTimeout(context.Background(), 0)
	defer stop()
	for _, c := range []struct {
		name string
		ctx  context.Context
		code int
		want int
	}{
		{"answered", context.Background(), http.StatusOK, http.StatusOK},
		{"a real failure", context.Background(), http.StatusInternalServerError, http.StatusInternalServerError},
		{"the caller left mid-request", gone, http.StatusInternalServerError, statusCallerLeft},
		{"the caller left after it was done: still done", gone, http.StatusOK, http.StatusOK},
		{"the caller left after a refusal: still refused", gone, http.StatusConflict, http.StatusConflict},
		{"a timeout is our failure, not the caller leaving", timedOut, http.StatusInternalServerError, http.StatusInternalServerError},
	} {
		if got := auditStatus(c.ctx, c.code); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
}

// S49a: a CSV cell holds 32,767 characters, so 862 ids ("; " between them) fit one and 863 don't.
func TestCellParts(t *testing.T) {
	ids := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = uuid.NewString()
		}
		return out
	}
	if got := cellParts(ids(0)); len(got) != 0 {
		t.Errorf("no ids: %v", got)
	}
	if got := cellParts(ids(862)); len(got) != 1 || got[0] != [2]int{0, 862} {
		t.Errorf("862 ids: %v", got)
	}
	if got := cellParts(ids(863)); len(got) != 2 || got[0] != [2]int{0, 862} || got[1] != [2]int{862, 863} {
		t.Errorf("863 ids: %v", got)
	}
	// Two columns side by side (names and ids): a run ends when either would pass the limit.
	names := make([]string, 100)
	for i := range names {
		names[i] = strings.Repeat("é", 1000) // characters, not bytes
	}
	got := cellParts(names, ids(100))
	if len(got) != 4 || got[0] != [2]int{0, 32} || got[3] != [2]int{96, 100} {
		t.Errorf("long names: %v", got)
	}
	for _, p := range got {
		if n := len([]rune(strings.Join(names[p[0]:p[1]], "; "))); n > csvCellMax-1 {
			t.Errorf("part %v is %d characters", p, n)
		}
	}
	// A spreadsheet counts UTF-16 units: a character outside the Basic Multilingual Plane (an emoji,
	// some CJK) is two (S49a verification 1, finding 3). 2,000 units a name: 16 names a part.
	wide := make([]string, 100)
	for i := range wide {
		wide[i] = strings.Repeat("😀", 1000)
	}
	got = cellParts(wide)
	if len(got) != 7 || got[0] != [2]int{0, 16} || got[6] != [2]int{96, 100} {
		t.Errorf("wide names: %v", got)
	}
	for _, p := range got {
		if n := len(utf16.Encode([]rune(strings.Join(wide[p[0]:p[1]], "; ")))); n > csvCellMax-1 {
			t.Errorf("part %v is %d UTF-16 units", p, n)
		}
	}
}

// csvSafe defuses a cell a spreadsheet would run as a formula, but a plain number is a number:
// the PROMs report's average change is negative on every row a reader wants to total, and an
// apostrophe makes a spreadsheet hold it as text (S59 test report 1, F-2).
func TestCsvSafe(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"Cara Clinician", "Cara Clinician"},
		{`=HYPERLINK("http://x")`, `'=HYPERLINK("http://x")`},
		{"+447700900123", "'+447700900123"},
		{"@someone", "'@someone"},
		{"\tindented", "'\tindented"},
		{"-6.0", "-6.0"},
		{"-6", "-6"},
		{"-0.070", "-0.070"},
		{"6.0", "6.0"},
		{"-6.0 (worse)", "'-6.0 (worse)"},
		{"-1+SUM(A1:A9)", "'-1+SUM(A1:A9)"},
		{"-6..0", "'-6..0"},
		{"-", "'-"},
	} {
		if got := csvSafe(c.in)[0]; got != c.want {
			t.Errorf("csvSafe(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// S64: an export is made in one request, so it has to fit in the time API Gateway allows (30
// seconds) and in a Lambda's own disk (/tmp, 512 MB). Measured on the local database (build-notes):
// ordinary rows go at about 80,000 a second (57,841 rows, 12.6 MB, 0.7 s; Trust B's whole log,
// 12,877 rows and 28 MB, 0.3 s), so a real trust's log is seconds. The one that doesn't fit is a
// log full of "Listed episodes" rows each naming thousands of episodes (S49a keeps every id):
// Trust A's local log is 311,179 rows and 3.25 GB, and took 52 seconds. Past the limit the caller
// is asked to narrow the filters, which is the truth, rather than the request timing out.
func TestExportTooLarge(t *testing.T) {
	for _, c := range []struct {
		size int64
		want bool
	}{
		{0, false},
		{12_580_082, false}, // 12.6 MB: well over API Gateway's 6 MB answer limit, and fine
		{auditExportMax, false},
		{auditExportMax + 1, true},
		{3_254_722_219, true}, // Trust A's whole local log
	} {
		if got := exportTooLarge(c.size); got != c.want {
			t.Errorf("exportTooLarge(%d) = %v, want %v", c.size, got, c.want)
		}
	}
	if auditExportMax >= 512<<20 {
		t.Errorf("the limit (%d) must stay under a Lambda's 512 MB /tmp", auditExportMax)
	}
}

// S73 renamed observations to clinical records everywhere a trust reads them, so the audit log
// should say the same: its old word was the last one left (S73 test report 1, found while
// exploring).
func TestObservationActionsSayClinicalRecords(t *testing.T) {
	for action, label := range auditActions {
		if !strings.HasPrefix(action, "observation.") {
			continue
		}
		if !strings.Contains(label, "clinical record") {
			t.Errorf("%s = %q, want it to say clinical record", action, label)
		}
		if strings.Contains(strings.ToLower(label), "observation") {
			t.Errorf("%s = %q, still says observation", action, label)
		}
	}
}
