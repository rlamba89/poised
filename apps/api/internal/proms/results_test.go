package proms

import (
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// The shared cases (testdata/results.json): packages/clinical's promsReview reads them too
// (promsResults.test.ts), so the browser and Go agree on when a follow-up needs a clinician's eye.
func TestReviewAgreesWithTheBrowserOnTheSharedCases(t *testing.T) {
	b, err := os.ReadFile("testdata/results.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name       string
		Instrument string
		Baseline   *float64
		FollowUp   *float64 `json:"followUp"`
		Threshold  float64
		Review     string
	}
	if err := json.Unmarshal(b, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 8 {
		t.Fatalf("%d cases", len(cases))
	}
	for _, c := range cases {
		got, what := Review(c.Instrument, c.Baseline, c.FollowUp, c.Threshold)
		if got != c.Review {
			t.Errorf("%s: Review = %q, want %q", c.Name, got, c.Review)
		}
		if want := strings.TrimPrefix(c.Review, "Review PROMs: "); what != want {
			t.Errorf("%s: the notes line's words = %q, want %q", c.Name, what, want)
		}
	}
}

func TestMeasuresAreTheBrowsersOwn(t *testing.T) {
	if len(Measures) != 3 {
		t.Fatalf("%d measures", len(Measures))
	}
	for _, want := range []string{"eq5d5l", "oxfordhip", "oxfordknee"} {
		m, ok := MeasureOf(want)
		if !ok || m.Worse != "down" || m.Default <= 0 || m.Min <= 0 || m.Max < m.Default || m.Source == "" {
			t.Errorf("%s: %+v (ok %v)", want, m, ok)
		}
		if _, known := Lookup(want); !known {
			t.Errorf("%s has a measure but isn't an instrument", want)
		}
	}
	if _, ok := MeasureOf(CheckInPrefix + "abc"); ok {
		t.Error("a trust's check-in has no measure: it is never compared with a baseline")
	}
}

func TestValueReadsTheComparedNumberFromAStoredResult(t *testing.T) {
	for _, c := range []struct {
		name, instrument, result string
		want                     *float64
	}{
		{"an Oxford score", "oxfordhip", `{"kind":"oxford","score":31,"max":48}`, ptr(31)},
		{"a zero score counts", "oxfordknee", `{"kind":"oxford","score":0,"max":48}`, ptr(0)},
		{"EQ-5D-5L's index", "eq5d5l", `{"kind":"eq5d5l","profile":"11111","index":0.812,"vas":80}`, ptr(0.812)},
		{"a negative index counts", "eq5d5l", `{"kind":"eq5d5l","profile":"55555","index":-0.321,"vas":5}`, ptr(-0.321)},
		{"an Incomplete Oxford score", "oxfordhip", `{"kind":"oxford","max":48,"missing":["Question 1"]}`, nil},
		{"no value set, so no index", "eq5d5l", `{"kind":"eq5d5l","profile":"11111","vas":80}`, nil},
		{"the wrong kind for the instrument", "oxfordhip", `{"kind":"eq5d5l","index":0.5}`, nil},
		{"a check-in has no measure", CheckInPrefix + "abc", `{"kind":"oxford","score":10,"max":48}`, nil},
		{"nothing stored", "oxfordhip", ``, nil},
		{"the evaluate service's error, not a result", "oxfordhip", `null`, nil},
		{"unreadable", "oxfordhip", `{`, nil},
	} {
		got, ok := Value(c.instrument, json.RawMessage(c.result))
		switch {
		case c.want == nil && ok:
			t.Errorf("%s: Value = %v, want none", c.name, got)
		case c.want != nil && (!ok || got != *c.want):
			t.Errorf("%s: Value = %v (ok %v), want %v", c.name, got, ok, *c.want)
		}
	}
}

func TestThresholdsAreThePlatformsWithTheTrustsOverThem(t *testing.T) {
	platform := Thresholds(settings.Platform())
	for _, m := range Measures {
		if platform[m.Instrument] != m.Default {
			t.Errorf("%s: %v, want the platform's %v", m.Instrument, platform[m.Instrument], m.Default)
		}
	}
	v := settings.Platform()
	v[ThresholdsKey] = json.RawMessage(`{"oxfordhip":5,"shoeSize":9,"eq5d5l":"x"}`)
	got := Thresholds(v)
	if got["oxfordhip"] != 5 {
		t.Errorf("the trust's figure: %v", got["oxfordhip"])
	}
	if got["eq5d5l"] != platform["eq5d5l"] {
		t.Errorf("anything that isn't a number keeps the platform's: %v", got["eq5d5l"])
	}
	if _, ok := got["shoeSize"]; ok {
		t.Error("an unknown key is ignored")
	}
	v[ThresholdsKey] = json.RawMessage(`"nonsense"`)
	if n := Thresholds(v); n["oxfordhip"] != platform["oxfordhip"] {
		t.Errorf("an unreadable setting keeps the platform's: %v", n)
	}
}

func TestCheckThresholdsRefusesWhatATrustMayNotSet(t *testing.T) {
	for raw, want := range map[string]string{
		`{}`:                                 "",
		`{"oxfordhip":8}`:                    "",
		`{"oxfordhip":1,"oxfordknee":48}`:    "",
		`{"eq5d5l":0.035}`:                   "",
		`{"oxfordhip":0}`:                    "Oxford Hip Score: enter a number from 1 to 48.",
		`{"oxfordhip":49}`:                   "Oxford Hip Score: enter a number from 1 to 48.",
		`{"oxfordhip":-3}`:                   "Oxford Hip Score: enter a number from 1 to 48.",
		`{"oxfordhip":8.5}`:                  "Oxford Hip Score: enter a number from 1 to 48, as a whole number.",
		`{"eq5d5l":0}`:                       "EQ-5D-5L: enter a number from 0.01 to 1.",
		`{"eq5d5l":0.0712}`:                  "EQ-5D-5L: enter a number from 0.01 to 1, to 3 decimal places.",
		`{"shoeSize":9}`:                     "“shoeSize” isn't an instrument with a threshold.",
		`{"oxfordhip":"8"}`:                  "Oxford Hip Score: enter a number from 1 to 48, as a whole number.",
		`{"oxfordhip":null}`:                 "Oxford Hip Score: enter a number from 1 to 48, as a whole number.",
		`[]`:                                 "Much worse than baseline: give a number for each instrument.",
		`"x"`:                                "Much worse than baseline: give a number for each instrument.",
		`{"oxfordhip":8,"oxfordknee":"bad"}`: "Oxford Knee Score: enter a number from 1 to 48, as a whole number.",
	} {
		if got := CheckThresholds(json.RawMessage(raw)); got != want {
			t.Errorf("CheckThresholds(%s) = %q, want %q", raw, got, want)
		}
	}
}

func TestReviewTeamIsTheHospitalsChoice(t *testing.T) {
	if got := ReviewTeam(settings.Platform()); got != "nurse" {
		t.Errorf("the platform's default = %q, want nurse", got)
	}
	v := settings.Platform()
	v[ReviewTeamKey] = json.RawMessage(`"anaesthetist"`)
	if got := ReviewTeam(v); got != "anaesthetist" {
		t.Errorf("the hospital's choice = %q", got)
	}
	v[ReviewTeamKey] = json.RawMessage(`"porters"`)
	if got := ReviewTeam(v); got != "nurse" {
		t.Errorf("a team that isn't one of the three falls back to nurse, got %q", got)
	}
}

func TestChangeRoundsAsTheNumberIsWritten(t *testing.T) {
	// The panel shows the change; it must be the same number Review decided on.
	if got, ok := Change("eq5d5l", ptr(0.57), ptr(0.5)); !ok || math.Abs(got-(-0.07)) > 1e-9 {
		t.Errorf("Change = %v (ok %v), want -0.07", got, ok)
	}
	if got, ok := Change("oxfordhip", ptr(20), ptr(38)); !ok || got != 18 {
		t.Errorf("Change = %v (ok %v), want 18", got, ok)
	}
	if _, ok := Change("oxfordhip", nil, ptr(38)); ok {
		t.Error("no baseline, no change")
	}
}

func TestReviewNoteNamesTheTeam(t *testing.T) {
	_, what := Review("oxfordhip", ptr(30), ptr(18), 8)
	if got := ReviewNote(what, "nurse"); got != "Task added from the PROMs results for the Nurse team: Oxford Hip Score fell by 12 since baseline." {
		t.Errorf("ReviewNote = %q", got)
	}
	if got := ReviewNote(what, "anaesthetist"); !strings.Contains(got, "the Anaesthetist team") {
		t.Errorf("ReviewNote = %q", got)
	}
}

// The setting's label is settings' and its refusals are this package's: they must say the same thing.
func TestThresholdsLabelMatchesTheSetting(t *testing.T) {
	d, ok := settings.Lookup(ThresholdsKey)
	if !ok || d.Label != ThresholdsLabel {
		t.Errorf("settings label %q, proms label %q", d.Label, ThresholdsLabel)
	}
	if _, ok := settings.Lookup(ReviewTeamKey); !ok {
		t.Errorf("%s isn't a setting", ReviewTeamKey)
	}
}

func ptr(f float64) *float64 { return &f }
