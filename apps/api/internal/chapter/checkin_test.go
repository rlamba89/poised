package chapter

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// A trust's recovery check-in is for patients only (S56): Publish refuses clinician-only content,
// but a Calculation (its optional score, clinician-only by default) is allowed (S56 answers 5).
// testdata/checkin.json is checked by packages/clinical's checkInProblems too, so the Publish
// window shows what Go refuses (S56 test report 1, F-1).
func TestCheckInProblems(t *testing.T) {
	raw, err := os.ReadFile("testdata/checkin.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name     string
		Audience string
		Content  json.RawMessage
		Problems []string
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 4 {
		t.Fatalf("only %d cases", len(cases))
	}
	for _, c := range cases {
		got := CheckInProblems(c.Audience, c.Content)
		if !slices.Equal(got, c.Problems) && !(len(got) == 0 && len(c.Problems) == 0) {
			t.Errorf("%s:\ngot  %q\nwant %q", c.Name, got, c.Problems)
		}
	}
}
