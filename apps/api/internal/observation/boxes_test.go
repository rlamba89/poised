package observation

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// ids makes predictable line ids, so a test can say which line it means.
func ids() func() string {
	n := 0
	return func() string {
		n++
		return fmt.Sprintf("x%032d", n)
	}
}

func lines(t *testing.T, in string, current []Line, used map[string]bool) ([]Line, string) {
	t.Helper()
	out, msg, _ := CheckLines(json.RawMessage(in), current, used, ids())
	return out, msg
}

// lockedChange is CheckLines's last result: whether the refusal is a locked change (409, not 400).
func lockedChange(t *testing.T, in string, current []Line, used map[string]bool) bool {
	t.Helper()
	_, _, locked := CheckLines(json.RawMessage(in), current, used, ids())
	return locked
}

func TestCheckLinesTakesEachType(t *testing.T) {
	got, msg := lines(t, `[
		{"label": "CRP", "type": "number", "unit": "mg/L", "decimals": 1, "hardMin": 0, "hardMax": 500,
		 "usual": {"min": 0, "max": 5}},
		{"label": "MRSA result", "type": "choice", "options": [{"label": "Negative"}, {"label": "Positive", "abnormal": true}]},
		{"label": "Swab taken", "type": "yesno", "options": [{"id": "no", "abnormal": true}]},
		{"label": "Site", "type": "text"},
		{"label": "Date taken", "type": "date"}]`, nil, nil)
	if msg != "" {
		t.Fatalf("CheckLines = %q", msg)
	}
	if len(got) != 5 {
		t.Fatalf("got %d lines", len(got))
	}
	if got[0].ID != "x"+strings.Repeat("0", 31)+"1" || got[0].Unit != "mg/L" || got[0].Usual == nil || got[0].Usual.Max != 5 {
		t.Errorf("number line = %+v", got[0])
	}
	if len(got[1].Options) != 2 || got[1].Options[0].ID == "" || got[1].Options[0].Label != "Negative" || !got[1].Options[1].Abnormal {
		t.Errorf("choice line = %+v", got[1])
	}
	// Yes/no's options are Go's own, in its own words: only Abnormal comes from the admin.
	if len(got[2].Options) != 2 || got[2].Options[0].ID != "yes" || got[2].Options[0].Label != "Yes" ||
		got[2].Options[1].ID != "no" || got[2].Options[1].Label != "No" || got[2].Options[0].Abnormal || !got[2].Options[1].Abnormal {
		t.Errorf("yes/no line = %+v", got[2])
	}
	if got[3].Type != LineText || got[4].Type != LineDate {
		t.Errorf("text/date = %+v %+v", got[3], got[4])
	}
}

func TestCheckLinesRefusals(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"not a list", `{}`, "couldn't be read"},
		{"no label", `[{"type": "number", "hardMin": 0, "hardMax": 1}]`, "Line 1: enter a name"},
		{"unknown type", `[{"label": "X", "type": "colour"}]`, `X: “colour” isn't a kind of line.`},
		{"no hard limits", `[{"label": "CRP", "type": "number"}]`, "CRP: give the hard limits"},
		{"limits in the wrong order", `[{"label": "CRP", "type": "number", "hardMin": 10, "hardMax": 1}]`, "CRP: give the hard limits, lowest first."},
		{"too many decimals", `[{"label": "CRP", "type": "number", "decimals": 4, "hardMin": 0, "hardMax": 1}]`, "CRP: use 0 to 3 decimal places."},
		{"usual outside the limits", `[{"label": "CRP", "type": "number", "hardMin": 0, "hardMax": 10, "usual": {"min": 1, "max": 20}}]`,
			"CRP: the usual range must be inside its hard limits, lowest first."},
		{"one band only", `[{"label": "CRP", "type": "number", "hardMin": 0, "hardMax": 10, "male": {"min": 1, "max": 2}}]`,
			"CRP: give a usual range for men and one for women."},
		{"a plain range and bands", `[{"label": "CRP", "type": "number", "hardMin": 0, "hardMax": 10, "usual": {"min": 1, "max": 2},
			"male": {"min": 1, "max": 2}, "female": {"min": 1, "max": 2}}]`,
			"CRP: give one usual range, or one for men and one for women, not both."},
		{"a unit on a choice", `[{"label": "X", "type": "choice", "unit": "mg", "options": [{"label": "a"}, {"label": "b"}]}]`,
			"X: only a number line has a unit."},
		{"one option", `[{"label": "X", "type": "choice", "options": [{"label": "a"}]}]`, "X: give 2 to 20 choices."},
		{"two choices alike", `[{"label": "X", "type": "choice", "options": [{"label": "a"}, {"label": " A "}]}]`, "X: “a” is a choice twice."},
		{"options on a text line", `[{"label": "X", "type": "text", "options": [{"label": "a"}, {"label": "b"}]}]`,
			"X: only a choice line has choices."},
		{"two lines alike", `[{"label": "Site", "type": "text"}, {"label": " site ", "type": "text"}]`, "The box has a line called “Site” twice."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, msg := lines(t, c.in, nil, nil)
			if !strings.Contains(msg, c.want) {
				t.Errorf("CheckLines = %q, want it to hold %q", msg, c.want)
			}
		})
	}
}

func TestCheckLinesTooMany(t *testing.T) {
	var in []string
	for i := 0; i < MaxLines+1; i++ {
		in = append(in, fmt.Sprintf(`{"label": "L%d", "type": "text"}`, i))
	}
	if _, msg := lines(t, "["+strings.Join(in, ",")+"]", nil, nil); !strings.Contains(msg, "40 lines at most") {
		t.Errorf("CheckLines = %q", msg)
	}
}

// A used line is locked (answers 2): its name, type, unit and decimals are fixed, and it can't be taken away.
func TestCheckLinesLocksAUsedLine(t *testing.T) {
	current := []Line{{ID: "x1", Label: "CRP", Type: LineNumber, Unit: "mg/L", HardMin: 0, HardMax: 500,
		Usual: &Band{Min: 0, Max: 5}}}
	used := map[string]bool{"x1": true}
	cases := []struct{ name, in, want string }{
		{"renamed", `[{"id": "x1", "label": "CRP (new)", "type": "number", "unit": "mg/L", "hardMin": 0, "hardMax": 500}]`,
			"CRP: a clinician has already used this line, so its name can't change."},
		{"retyped", `[{"id": "x1", "label": "CRP", "type": "text"}]`,
			"CRP: a clinician has already used this line, so its type can't change."},
		{"re-united", `[{"id": "x1", "label": "CRP", "type": "number", "unit": "mg/dL", "hardMin": 0, "hardMax": 500}]`,
			"CRP: a clinician has already used this line, so its unit can't change."},
		// An old result is drawn with its line's decimals, so 36.5 would read as 37 (S74 verification 1, note 1).
		{"other decimals", `[{"id": "x1", "label": "CRP", "type": "number", "unit": "mg/L", "decimals": 1, "hardMin": 0, "hardMax": 500}]`,
			"CRP: a clinician has already used this line, so its decimals can't change."},
		{"taken away", `[]`, "CRP: a clinician has already used this line. Retire it instead of taking it away."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, msg := lines(t, c.in, current, used); msg != c.want {
				t.Errorf("CheckLines = %q, want %q", msg, c.want)
			}
		})
	}
	if !lockedChange(t, cases[0].in, current, used) {
		t.Error("a locked change must say so, so the route answers 409")
	}
	if lockedChange(t, `[{"id": "x1", "label": "CRP", "type": "number", "unit": "mg/L", "hardMin": 10, "hardMax": 1}]`, current, used) {
		t.Error("a malformed line isn't a locked change")
	}
	// Its range, its order and retiring it can still change.
	got, msg := lines(t, `[{"id": "x1", "label": "CRP", "type": "number", "unit": "mg/L", "hardMin": 0, "hardMax": 600,
		"usual": {"min": 0, "max": 10}, "retired": true}]`, current, used)
	if msg != "" || got[0].HardMax != 600 || got[0].Usual.Max != 10 || !got[0].Retired {
		t.Errorf("CheckLines = %+v, %q", got, msg)
	}
}

// An unused line may still be renamed, retyped and taken away.
func TestCheckLinesFreesAnUnusedLine(t *testing.T) {
	current := []Line{{ID: "x1", Label: "CRP", Type: LineNumber, HardMin: 0, HardMax: 500}}
	got, msg := lines(t, `[{"id": "x1", "label": "Site", "type": "text"}]`, current, nil)
	if msg != "" || got[0].ID != "x1" || got[0].Type != LineText {
		t.Errorf("CheckLines = %+v, %q", got, msg)
	}
	if got, msg := lines(t, `[]`, current, nil); msg != "" || len(got) != 0 {
		t.Errorf("CheckLines = %+v, %q", got, msg)
	}
}

// A made-up id is refused: ids are Go's, so one that isn't the box's own can't be sent back.
func TestCheckLinesRefusesAnUnknownID(t *testing.T) {
	if _, msg := lines(t, `[{"id": "height", "label": "X", "type": "text"}]`, nil, nil); !strings.Contains(msg, "couldn't be read") {
		t.Errorf("CheckLines = %q", msg)
	}
}

// A used choice line keeps the choices it has, word for word, and may gain more (answers 2).
func TestCheckLinesChoicesOfAUsedLine(t *testing.T) {
	current := []Line{{ID: "x1", Label: "Result", Type: LineChoice, Options: []Option{{ID: "o1", Label: "Negative"}, {ID: "o2", Label: "Positive"}}}}
	used := map[string]bool{"x1": true}
	if _, msg := lines(t, `[{"id": "x1", "label": "Result", "type": "choice", "options": [{"id": "o1", "label": "Negative"}, {"label": "Not done"}]}]`,
		current, used); msg != "Result: a clinician has already used this line, so “Positive” can't be taken away." {
		t.Errorf("CheckLines = %q", msg)
	}
	if _, msg := lines(t, `[{"id": "x1", "label": "Result", "type": "choice", "options": [{"id": "o1", "label": "Clear"}, {"id": "o2", "label": "Positive"}]}]`,
		current, used); msg != "Result: a clinician has already used this line, so “Negative” can't be renamed." {
		t.Errorf("CheckLines = %q", msg)
	}
	got, msg := lines(t, `[{"id": "x1", "label": "Result", "type": "choice", "options": [
		{"id": "o1", "label": "Negative"}, {"id": "o2", "label": "Positive", "abnormal": true}, {"label": "Not done"}]}]`, current, used)
	if msg != "" || len(got[0].Options) != 3 || !got[0].Options[1].Abnormal || got[0].Options[2].Label != "Not done" {
		t.Errorf("CheckLines = %+v, %q", got, msg)
	}
}

func TestCheckBoxName(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"MRSA screening", ""},
		{"  ", "Enter the box's name."},
		{"vital signs", "A box can't be called “vital signs”: Preopsis already has one with that name."},
		{strings.Repeat("a", 201), "The name is too long (200 characters at most)."},
	} {
		if msg := CheckBoxName(c.in); msg != c.want {
			t.Errorf("CheckBoxName(%q) = %q, want %q", c.in, msg, c.want)
		}
	}
}

// --- The set of boxes at one hospital ---

func trustBox() Stored {
	return Stored{Key: "b1", Name: "MRSA screening", OnSummary: true, Lines: []Line{
		{ID: "x1", Label: "Date taken", Type: LineDate},
		{ID: "x2", Label: "Result", Type: LineChoice, Options: []Option{{ID: "o1", Label: "Negative"}, {ID: "o2", Label: "Positive", Abnormal: true}}},
	}}
}

func crp() Stored {
	return Stored{Key: "bloods", Platform: "bloods", Name: "Blood results", Lines: []Line{
		{ID: "x9", Label: "CRP", Type: LineNumber, Unit: "mg/L", Decimals: 1, HardMin: 0, HardMax: 500, Usual: &Band{Min: 0, Max: 5}},
	}}
}

func TestSetPutsOursFirstAndAddsTheTrustsLines(t *testing.T) {
	s := NewSet([]Stored{crp(), trustBox()}, nil)
	if len(s.Boxes) != 3 || s.Boxes[0].Key != "vitals" || s.Boxes[1].Key != "bloods" || s.Boxes[2].Key != "b1" {
		t.Fatalf("boxes = %+v", s.Boxes)
	}
	bloods, _ := s.Box("bloods")
	if last := bloods.Kinds[len(bloods.Kinds)-1]; last != "x9" {
		t.Errorf("the trust's line comes last: %v", bloods.Kinds)
	}
	if bloods.Trust || !s.Boxes[2].Trust || !s.Boxes[2].OnSummary {
		t.Errorf("trust flags = %+v", s.Boxes)
	}
	k, ok := s.Kind("x9")
	if !ok || k.Label != "CRP" || k.Type != LineNumber || len(k.Measures) != 1 || k.Measures[0] != "x9" {
		t.Errorf("kind = %+v, %v", k, ok)
	}
	m, ok := s.Measure("x9")
	if !ok || m.Unit != "mg/L" || m.Decimals != 1 {
		t.Errorf("measure = %+v, %v", m, ok)
	}
	if r, ok := s.Ranges["x9"]; !ok || r.SoftMax != 5 || r.HardMax != 500 {
		t.Errorf("range = %+v, %v", r, ok)
	}
	// A choice, a date and a text line have no measure and no range at all.
	if _, ok := s.Ranges["x2"]; ok {
		t.Errorf("a choice line has a range")
	}
	if k, _ := s.Kind("x2"); len(k.Measures) != 0 || len(k.Options) != 2 {
		t.Errorf("choice kind = %+v", k)
	}
}

// A number line with no usual range is never marked High or Low: it has no range to be marked by.
func TestSetLeavesOutARangeWithNoUsualBand(t *testing.T) {
	b := crp()
	b.Lines[0].Usual = nil
	s := NewSet([]Stored{b}, nil)
	if _, ok := s.Ranges["x9"]; ok {
		t.Errorf("a line with no usual range has one")
	}
	if _, ok := s.Line("x9"); !ok {
		t.Errorf("the line itself is missing")
	}
}

func TestSetKeepsTheTrustsRanges(t *testing.T) {
	s := NewSet(nil, Ranges{"heartRate": {SoftMin: 60, SoftMax: 100, HardMin: 30, HardMax: 200}})
	if s.Ranges["heartRate"].SoftMax != 100 || s.Ranges["spo2"].HardMax != 100 {
		t.Errorf("ranges = %+v", s.Ranges)
	}
}

// The admin's page draws a number line's Decimals, Refuse below and Refuse above from the JSON the
// route sends, so a limit of 0 has to be in it: omitempty left it out, and a line saved with
// decimals 0 and no lower limit re-opened with both boxes empty, reading as "no lower limit"
// (S74 test report 1, found while exploring 4).
func TestANumberLinesLimitsOfZeroAreSent(t *testing.T) {
	for _, l := range []Line{
		{ID: "x1", Label: "Ejection fraction", Type: LineNumber, Unit: "%", Decimals: 0, HardMin: 0, HardMax: 100},
		{ID: "x2", Label: "Base excess", Type: LineNumber, Unit: "mmol/L", Decimals: 1, HardMin: -30, HardMax: 0},
	} {
		b, err := json.Marshal(l)
		if err != nil {
			t.Fatalf("Marshal: %v", err)
		}
		for _, want := range []string{`"decimals":`, `"hardMin":`, `"hardMax":`} {
			if !strings.Contains(string(b), want) {
				t.Errorf("%s: %s is not in %s", l.Label, want, b)
			}
		}
	}
}

// --- An entry against the set ---

// at is when the entries below were measured: now and born are observation_test.go's.
var at = time.Date(2026, 10, 28, 9, 0, 0, 0, time.UTC)

func TestCheckEntryTakesEveryTypeOfTheTrustsBox(t *testing.T) {
	s := NewSet([]Stored{trustBox(), crp()}, nil)
	got, msg := s.CheckEntry("b1", []Reading{
		{Kind: "x1", Date: "2026-10-27"},
		{Kind: "x2", Choice: "o2"},
	}, at, born, now)
	if msg != "" {
		t.Fatalf("CheckEntry = %q", msg)
	}
	if got[0].Date != "2026-10-27" || got[1].Choice != "o2" || got[1].Note != "Positive" {
		t.Errorf("entry = %+v", got)
	}
}

func TestCheckEntryRefusals(t *testing.T) {
	s := NewSet([]Stored{trustBox(), crp()}, nil)
	cases := []struct {
		name string
		box  string
		in   []Reading
		want string
	}{
		{"an unknown choice", "b1", []Reading{{Kind: "x2", Choice: "o9"}}, "Result: choose one of its choices."},
		{"a choice with a value", "b1", []Reading{{Kind: "x2", Choice: "o1", Value: f(1)}}, "could not be read"},
		{"a date that isn't one", "b1", []Reading{{Kind: "x1", Date: "29/12/2026"}}, "could not be read"},
		{"a date in the future", "b1", []Reading{{Kind: "x1", Date: "2026-12-01"}}, "Date taken: the date can't be in the future."},
		{"a date before the patient was born", "b1", []Reading{{Kind: "x1", Date: "1969-01-01"}},
			"Date taken: the date can't be before the patient's date of birth."},
		{"another box's line", "bloods", []Reading{{Kind: "x1", Date: "2026-10-27"}}, `isn't part of Blood results`},
		{"over the hard limits", "bloods", []Reading{{Kind: "x9", Value: f(900)}}, "CRP must be from 0 to 500 mg/L."},
		{"too many decimals", "bloods", []Reading{{Kind: "x9", Value: f(1.25)}}, "CRP: use at most 1 decimal place."},
		{"nothing at all", "b1", nil, "Fill in at least one line."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, msg := s.CheckEntry(c.box, c.in, at, born, now); !strings.Contains(msg, c.want) {
				t.Errorf("CheckEntry = %q, want it to hold %q", msg, c.want)
			}
		})
	}
}

// A value below 0 is allowed on a trust's line (base excess), and still refused on ours.
func TestCheckEntryBelowZero(t *testing.T) {
	b := crp()
	b.Lines = []Line{{ID: "x9", Label: "Base excess", Type: LineNumber, Unit: "mmol/L", Decimals: 1, HardMin: -30, HardMax: 30}}
	s := NewSet([]Stored{b}, nil)
	if _, msg := s.CheckEntry("bloods", []Reading{{Kind: "x9", Value: f(-5)}}, at, born, now); msg != "" {
		t.Errorf("a trust's line below 0 = %q", msg)
	}
	if _, msg := s.CheckEntry("vitals", []Reading{{Kind: "weight", Value: f(-5)}}, at, born, now); msg == "" {
		t.Errorf("one of ours below 0 was taken")
	}
}

// The words for more decimals than the line takes are read by a clinician, so they are a sentence:
// a line taking two said "use at most 2 decimal place" (S74 test report 1, found while fixing
// exploring 3). Only a trust's line can take more than one, so nothing before S74 could say it.
func TestDecimalsTextCountsInWords(t *testing.T) {
	b := crp()
	b.Lines = []Line{{ID: "x9", Label: "CRP", Type: LineNumber, Unit: "mg/L", Decimals: 2, HardMin: 0, HardMax: 500}}
	s := NewSet([]Stored{b}, nil)
	_, msg := s.CheckEntry("bloods", []Reading{{Kind: "x9", Value: f(1.255)}}, at, born, now)
	if msg != "CRP: use at most 2 decimal places." {
		t.Errorf("CheckEntry = %q", msg)
	}
}

// A retired line takes no new entry; a retired box takes none at all.
func TestCheckEntryRefusesRetired(t *testing.T) {
	b := trustBox()
	b.Lines[0].Retired = true
	s := NewSet([]Stored{b}, nil)
	if _, msg := s.CheckEntry("b1", []Reading{{Kind: "x1", Date: "2026-10-27"}}, at, born, now); msg !=
		"Date taken has been retired, so it takes no new value. Reload the page." {
		t.Errorf("retired line = %q", msg)
	}
	b2 := trustBox()
	b2.Retired = true
	s2 := NewSet([]Stored{b2}, nil)
	if _, msg := s2.CheckEntry("b1", []Reading{{Kind: "x2", Choice: "o1"}}, at, born, now); msg !=
		"MRSA screening has been retired, so it takes no new entry. Reload the page." {
		t.Errorf("retired box = %q", msg)
	}
}

// A trust's line is never taken for one of ours (S74 brief): the id Go makes can't be one of our
// kinds, and nothing reads a line by its name, so a trust's "Haemoglobin" feeds no score, no
// assessment and no rule.
func TestATrustsLineIsNeverOneOfOurs(t *testing.T) {
	id := NewLineID("0191f2a4-1234-7abc-8def-0123456789ab")
	if _, ok := KindOf(id); ok {
		t.Errorf("%q is one of our kinds", id)
	}
	if !lineID.MatchString(id) {
		t.Errorf("%q doesn't fit observations.kind", id)
	}
	for _, k := range Kinds {
		if strings.HasPrefix(k.Key, "x") {
			t.Errorf("one of our kinds begins with x, so a line's id could collide: %q", k.Key)
		}
	}
	// A trust's line called Haemoglobin is its own line, with its own id and no measure of ours.
	s := NewSet([]Stored{{Key: "b1", Name: "Theirs", Lines: []Line{
		{ID: id, Label: "Haemoglobin", Type: LineNumber, Unit: "g/L", HardMin: 0, HardMax: 300}}}}, nil)
	if k, _ := s.Kind("haemoglobin"); k.Trust {
		t.Error("our haemoglobin was replaced by the trust's line")
	}
	if k, ok := s.Kind(id); !ok || !k.Trust || k.Measures[0] != id {
		t.Errorf("the trust's line = %+v", k)
	}
}
