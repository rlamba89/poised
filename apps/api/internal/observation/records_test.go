package observation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// S73: the boxes hold every kind once, in the order the table shows them.
func TestBoxes(t *testing.T) {
	want := []string{"vitals", "bloods"}
	if len(Boxes) != len(want) {
		t.Fatalf("%d boxes, want %d", len(Boxes), len(want))
	}
	seen := map[string]string{}
	for i, b := range Boxes {
		if b.Key != want[i] {
			t.Errorf("box %d = %q, want %q", i, b.Key, want[i])
		}
		if b.Label == "" {
			t.Errorf("%s: no label", b.Key)
		}
		for _, k := range b.Kinds {
			if _, ok := KindOf(k); !ok {
				t.Errorf("%s: %q isn't a kind", b.Key, k)
			}
			if other, dup := seen[k]; dup {
				t.Errorf("%q is in both %s and %s", k, other, b.Key)
			}
			seen[k] = b.Key
		}
	}
	for _, k := range Kinds {
		if seen[k.Key] == "" {
			t.Errorf("%q is in no box", k.Key)
		}
	}
	if b, ok := BoxOf("bloods"); !ok || b.Label != "Blood results" {
		t.Errorf("BoxOf(bloods) = %+v, %v", b, ok)
	}
	if _, ok := BoxOf("made-up"); ok {
		t.Error("BoxOf: an unknown box must not be found")
	}
	if b, ok := BoxOfKind("haemoglobin"); !ok || b.Key != "bloods" {
		t.Errorf("BoxOfKind(haemoglobin) = %+v, %v", b, ok)
	}
	if _, ok := BoxOfKind("pulse"); ok {
		t.Error("BoxOfKind: an unknown kind must not be found")
	}
}

// Answers 1: the ten blood tests, each one line with its own stored unit and default range.
func TestBloodLines(t *testing.T) {
	want := []string{"haemoglobin", "whiteCells", "platelets", "hba1c", "ferritin", "sodium", "potassium", "urea", "creatinine", "egfr"}
	b, _ := BoxOf("bloods")
	if len(b.Kinds) != len(want) {
		t.Fatalf("%d blood lines, want %d: %v", len(b.Kinds), len(want), b.Kinds)
	}
	d := Defaults()
	for i, key := range want {
		if b.Kinds[i] != key {
			t.Errorf("line %d = %q, want %q", i, b.Kinds[i], key)
		}
		k, ok := KindOf(key)
		if !ok {
			continue
		}
		if k.Type == LineText || len(k.Measures) != 1 || k.Measures[0] != key {
			t.Errorf("%s: a blood result is one measure of its own name, got %+v", key, k)
		}
		m, ok := MeasureOf(key)
		if !ok {
			t.Fatalf("%s: no measure", key)
		}
		if m.Unit == "" || m.Label == "" {
			t.Errorf("%s: unit %q, label %q", key, m.Unit, m.Label)
		}
		if _, ok := d[key]; !ok {
			t.Errorf("%s: no default range", key)
		}
	}
	// Answers 2: haemoglobin, ferritin and creatinine have a range per sex; nothing else does.
	bySex := map[string]bool{"haemoglobin": true, "ferritin": true, "creatinine": true}
	for _, m := range Measures {
		if m.BySex != bySex[m.Key] {
			t.Errorf("%s: BySex = %v, want %v", m.Key, m.BySex, bySex[m.Key])
		}
		r := d[m.Key]
		if m.BySex != (r.MaleMin != nil) {
			t.Errorf("%s: a line by sex has a band for men, and only it: %+v", m.Key, r)
		}
	}
}

// S73: one helper says High, Low, usual or no range, from the ranges that apply and the sex.
// The cases are shared with packages/clinical's levelOf (testdata/levels.json).
func TestLevelOfSharedCases(t *testing.T) {
	raw, err := os.ReadFile("testdata/levels.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name  string `json:"name"`
		Range Range  `json:"range"`
		Value float64
		Sex   string
		Want  Level `json:"level"`
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 12 {
		t.Fatalf("%d shared cases, want the edges of both kinds of range", len(cases))
	}
	for _, c := range cases {
		if got := LevelOf(c.Range, c.Value, c.Sex); got != c.Want {
			t.Errorf("%s: %q, want %q", c.Name, got, c.Want)
		}
	}
}

func TestCheckRangesBySex(t *testing.T) {
	hb := func(mutate func(*Range)) Ranges {
		r := Defaults()["haemoglobin"]
		mutate(&r)
		return Ranges{"haemoglobin": r}
	}
	for _, c := range []struct {
		name string
		r    Ranges
		want string
	}{
		{"the platform's own", Ranges{"haemoglobin": Defaults()["haemoglobin"]}, ""},
		{"a trust's own bands", hb(func(r *Range) { r.MaleMin, r.MaleMax = f(135), f(175) }), ""},
		{"a band missing", hb(func(r *Range) { r.MaleMin = nil }), "a usual range for men and one for women"},
		{"a band upside down", hb(func(r *Range) { r.FemaleMin, r.FemaleMax = f(150), f(120) }), "lowest first"},
		{"a band outside the hard limits", hb(func(r *Range) { r.MaleMax = f(9999) }), "lowest first"},
		{"a band with too many decimals", hb(func(r *Range) { r.MaleMin = f(130.5) }), "whole number"},
		{"a band on a line that has none", Ranges{"weight": {SoftMin: 40, SoftMax: 150, HardMin: 2, HardMax: 350, MaleMin: f(50), MaleMax: f(90), FemaleMin: f(40), FemaleMax: f(80)}},
			"doesn't have a usual range per sex"},
	} {
		got := CheckRanges(c.r)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// Normalise keeps the plain usual range of a line by sex as the two bands together, so anything
// reading only SoftMin and SoftMax (the old shape) still sees a sensible range.
func TestNormaliseSpansTheBands(t *testing.T) {
	r := Ranges{"haemoglobin": {HardMin: 20, HardMax: 250, MaleMin: f(130), MaleMax: f(170), FemaleMin: f(120), FemaleMax: f(150)}}
	Normalise(r)
	if got := r["haemoglobin"]; got.SoftMin != 120 || got.SoftMax != 170 {
		t.Errorf("usual = %v to %v, want 120 to 170", got.SoftMin, got.SoftMax)
	}
	if msg := CheckRanges(r); msg != "" {
		t.Errorf("normalised ranges must pass the fixed rules: %s", msg)
	}
}

func TestLimitsOfAMeasure(t *testing.T) {
	plain, _ := MeasureOf("weight")
	if got := Limits(plain); strings.Join(got, ",") != "softMin,softMax,hardMin,hardMax" {
		t.Errorf("weight's limits = %v", got)
	}
	sexed, _ := MeasureOf("haemoglobin")
	if got := Limits(sexed); strings.Join(got, ",") != "maleMin,maleMax,femaleMin,femaleMax,hardMin,hardMax" {
		t.Errorf("haemoglobin's limits = %v", got)
	}
}

// An entry is a box's values saved together: all or nothing (S73).
func TestCheckEntry(t *testing.T) {
	for _, c := range []struct {
		name   string
		box    string
		values []Reading
		want   string
	}{
		{"several blood results", "bloods", []Reading{{Kind: "haemoglobin", Value: f(128)}, {Kind: "sodium", Value: f(140)}}, ""},
		{"one line only", "bloods", []Reading{{Kind: "ferritin", Value: f(20)}}, ""},
		{"a blood pressure and a note", "vitals", []Reading{{Kind: "bp", Value: f(128), Value2: f(82)}, {Kind: "ecg", Note: "Made-up: sinus rhythm"}}, ""},
		{"an unknown box", "made-up", []Reading{{Kind: "sodium", Value: f(140)}}, "could not be read"},
		{"nothing filled in", "bloods", nil, "Fill in at least one"},
		{"a line from another box", "bloods", []Reading{{Kind: "weight", Value: f(80)}}, "isn't part of Blood results"},
		{"the same line twice", "bloods", []Reading{{Kind: "sodium", Value: f(140)}, {Kind: "sodium", Value: f(141)}}, "once"},
		{"one value outside the hard limits", "bloods", []Reading{{Kind: "sodium", Value: f(140)}, {Kind: "potassium", Value: f(99)}}, "Potassium"},
	} {
		_, got := NewSet(nil, nil).CheckEntry(c.box, c.values, now, born, now)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	// The values come back as stored: the entry's time on each, and a note trimmed.
	got, msg := NewSet(nil, nil).CheckEntry("vitals", []Reading{{Kind: "ecg", Note: "  Made-up: sinus rhythm  "}}, now, born, now)
	if msg != "" || len(got) != 1 || got[0].Note != "Made-up: sinus rhythm" || !got[0].TakenAt.Equal(now) {
		t.Errorf("checked = %+v (%q)", got, msg)
	}
	// Every value takes the entry's own time, and the time is checked once.
	if _, got := NewSet(nil, nil).CheckEntry("bloods", []Reading{{Kind: "sodium", Value: f(140)}}, now.Add(time.Hour), born, now); !strings.Contains(got, "future") {
		t.Errorf("a time in the future: %q", got)
	}
	if _, got := NewSet(nil, nil).CheckEntry("bloods", []Reading{{Kind: "sodium", Value: f(140)}}, time.Time{}, born, now); !strings.Contains(got, "When was it measured") {
		t.Errorf("no time: %q", got)
	}
}
