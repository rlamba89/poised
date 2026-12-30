package proms

import (
	"encoding/json"
	"testing"

	"github.com/rlamba89/poised/apps/api/internal/settings"
)

func TestTheLibrary(t *testing.T) {
	if len(All) != 3 || All[0].ID != "eq5d5l" || All[1].ID != "oxfordhip" || All[2].ID != "oxfordknee" {
		t.Fatalf("All = %+v", All)
	}
	for _, p := range All {
		if p.Name == "" || p.Owner == "" || p.Licence == "" || p.Source == "" || len(p.Content) == 0 {
			t.Errorf("%s is missing something: %+v", p.ID, p)
		}
		if d, ok := settings.Lookup(p.OptIn); !ok || !d.OptIn || d.Kind != settings.Bool {
			t.Errorf("%s: its opt-in %q isn't a setting", p.ID, p.OptIn)
		}
		if settings.LicenceKey(p.OptIn) == "" {
			t.Errorf("%s has no licence note", p.ID)
		}
		var doc struct {
			Pages []struct{ Elements []json.RawMessage } `json:"pages"`
		}
		if err := json.Unmarshal(p.Content, &doc); err != nil || len(doc.Pages) != 1 {
			t.Errorf("%s: content isn't one page: %v", p.ID, err)
		}
	}
	if _, ok := Lookup("oxfordhip"); !ok {
		t.Error("Lookup")
	}
	if _, ok := Lookup("nope"); ok {
		t.Error("Lookup of an unknown instrument")
	}
}

// The opt-in check (plan C9's unit test; S57 and S58 call it): PROMs on at the hospital, and the
// instrument's own opt-in on; a trust's check-in needs only PROMs.
func TestAllowed(t *testing.T) {
	on, off := json.RawMessage("true"), json.RawMessage("false")
	at := func(org, hospital settings.Values) settings.Values {
		return settings.Effective(settings.Platform(), org, hospital)
	}
	cases := []struct {
		name          string
		org, hospital settings.Values
		instrument    string
		want          bool
	}{
		{"nothing set: PROMs are off", nil, nil, "eq5d5l", false},
		{"nothing set: a check-in needs PROMs too", nil, nil, CheckIn, false},
		{"PROMs on, the instrument off", settings.Values{"feature.proms": on}, nil, "eq5d5l", false},
		{"PROMs on: a check-in is allowed", settings.Values{"feature.proms": on}, nil, CheckIn, true},
		{"both on for the trust", settings.Values{"feature.proms": on, "instrument.eq5d5l": on}, nil, "eq5d5l", true},
		{"the instrument on, PROMs off", settings.Values{"instrument.eq5d5l": on}, nil, "eq5d5l", false},
		{"another instrument's opt-in doesn't count", settings.Values{"feature.proms": on, "instrument.eq5d5l": on}, nil, "oxfordhip", false},
		{"the hospital opts out of the trust's yes", settings.Values{"feature.proms": on, "instrument.oxfordHip": on},
			settings.Values{"instrument.oxfordHip": off}, "oxfordhip", false},
		{"the hospital opts in where the trust says no", settings.Values{"feature.proms": off},
			settings.Values{"feature.proms": on, "instrument.oxfordKnee": on}, "oxfordknee", true},
		{"the hospital turns PROMs off", settings.Values{"feature.proms": on, "instrument.eq5d5l": on},
			settings.Values{"feature.proms": off}, "eq5d5l", false},
		{"an instrument Preopsis hasn't", settings.Values{"feature.proms": on}, nil, "nope", false},
	}
	for _, c := range cases {
		if got := Allowed(at(c.org, c.hospital), c.instrument); got != c.want {
			t.Errorf("%s: Allowed = %v, want %v", c.name, got, c.want)
		}
	}
}

// AllowedKey is the check for a form's stored key (episode_forms.proms), which is a check-in's
// "checkin:<id>" as well as an instrument's id (S58: a follow-up may be a check-in).
func TestAllowedKey(t *testing.T) {
	on := json.RawMessage("true")
	promsOn := settings.Effective(settings.Platform(), settings.Values{"feature.proms": on}, nil)
	both := settings.Effective(settings.Platform(), settings.Values{"feature.proms": on, "instrument.eq5d5l": on}, nil)
	cases := []struct {
		name string
		v    settings.Values
		key  string
		want bool
	}{
		{"a check-in with PROMs on", promsOn, "checkin:7bb2e8f4-6f1a-4a2a-9c0e-2a7b1c3d4e5f", true},
		{"a check-in with PROMs off", nil, "checkin:7bb2e8f4-6f1a-4a2a-9c0e-2a7b1c3d4e5f", false},
		{"an instrument not opted in", promsOn, "eq5d5l", false},
		{"an instrument opted in", both, "eq5d5l", true},
		{"the bare word isn't a key", promsOn, CheckIn, true},
	}
	for _, c := range cases {
		if got := AllowedKey(c.v, c.key); got != c.want {
			t.Errorf("%s: AllowedKey = %v, want %v", c.name, got, c.want)
		}
	}
}

// The plain name a patient is told (S67, Rahul 29 Dec): "EQ-5D-5L" means nothing to them, so
// their home, their form and the thank-you page say "Your health today". Staff keep the official
// name. A trust's own check-in keeps the name the trust gave it, because the trust wrote it for
// patients in the first place.
func TestPatientName(t *testing.T) {
	cases := []struct{ key, name, want string }{
		{"eq5d5l", "EQ-5D-5L", "Your health today"},
		{"oxfordhip", "Oxford Hip Score", "Your hip"},
		{"oxfordknee", "Oxford Knee Score", "Your knee"},
		{CheckInPrefix + "0f5f0b3a-0000-0000-0000-000000000000", "Six-week check-in", "Six-week check-in"},
		{"nope", "Something else", "Something else"},
		{"", "The health questionnaire", "The health questionnaire"},
	}
	for _, c := range cases {
		if got := PatientName(c.key, c.name); got != c.want {
			t.Errorf("PatientName(%q, %q) = %q, want %q", c.key, c.name, got, c.want)
		}
	}
	for _, p := range All {
		if p.PatientName == "" {
			t.Errorf("%s has no patient name", p.ID)
		}
	}
}
