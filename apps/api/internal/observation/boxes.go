package observation

// A trust's own clinical record boxes and lines (plan C11, session S74).
//
// S73 made the box a value rather than a switch; this file lets a trust define boxes of its own and
// add lines to Preopsis's two (answers 1). One row of record_boxes is one Stored: either lines the
// trust added to one of our boxes (Platform names it) or a box of its own.
//
//   - A line is a fixed id, a name and a type: a number (a unit, decimals, hard limits and an
//     optional usual range), a choice, yes/no, text or a date.
//   - Set is "the boxes at this hospital": ours with the trust's added lines, then the trust's own.
//     Everything that reads or writes a value goes through it — the list, the entry, the
//     correction, the documents and the summary — so none of them can disagree.
//   - A line's id is made by Go (newID), fits observations.kind, is never one of our kinds, and is
//     never used again. Once a clinician has used a line, its name, type, unit and decimals are fixed, and
//     its choices keep their words (answers 2): an old result must always say what it said.

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// LineType is what one line of a box holds.
type LineType string

const (
	LineNumber LineType = "number"
	LineText   LineType = "text"
	LineChoice LineType = "choice"
	LineYesNo  LineType = "yesno"
	LineDate   LineType = "date"
)

var lineTypes = []LineType{LineNumber, LineText, LineChoice, LineYesNo, LineDate}

// The sizes a box and a line are held to.
const (
	MaxLines       = 40
	MaxOptions     = 20
	MinOptions     = 2
	MaxLineLabel   = 100
	MaxUnit        = 20 // the observations.unit column's own limit
	MaxBoxName     = 200
	MaxLineDecimal = 3
)

// Option is one choice of a choice line, or Yes or No. Abnormal is shown in words beside the value,
// as High is for a number (answers 3); it holds nothing up.
type Option struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Abnormal bool   `json:"abnormal,omitempty"`
}

// Band is a usual range: outside it a value is marked High or Low and a new one warns first.
type Band struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

// Line is one line of a trust's box, as record_boxes.lines holds it.
type Line struct {
	ID    string   `json:"id"`
	Label string   `json:"label"`
	Type  LineType `json:"type"`
	// A number line: its unit (optional), how many decimal places a value may have, and the hard
	// limits, which are required so a slipped decimal point is caught. A limit below 0 is allowed
	// here (base excess), which our own lines still refuse. The three numbers are always sent, even
	// as 0: the admin's page draws its boxes from them, and omitempty re-opened a line saved with
	// decimals 0 and no lower limit with both boxes empty (S74 test report 1, found while exploring 4).
	Unit     string  `json:"unit,omitempty"`
	Decimals int     `json:"decimals"`
	HardMin  float64 `json:"hardMin"`
	HardMax  float64 `json:"hardMax"`
	// Usual is the usual range if the trust gave one, or Male and Female a band for each sex in its
	// place (as S73's haemoglobin has). With none, no value on the line is ever marked High or Low.
	Usual   *Band    `json:"usual,omitempty"`
	Male    *Band    `json:"male,omitempty"`
	Female  *Band    `json:"female,omitempty"`
	Options []Option `json:"options,omitempty"`
	// Retired: shown on a patient who has values on it, and taking no new one (answers 2).
	Retired bool `json:"retired,omitempty"`
}

// Range is the line's usual range and hard limits as the ranges map holds them, and false when the
// line has no usual range at all, so nothing is marked.
func (l Line) Range() (Range, bool) {
	r := Range{HardMin: l.HardMin, HardMax: l.HardMax}
	switch {
	case l.Male != nil && l.Female != nil:
		r.MaleMin, r.MaleMax, r.FemaleMin, r.FemaleMax = p(l.Male.Min), p(l.Male.Max), p(l.Female.Min), p(l.Female.Max)
		r.SoftMin, r.SoftMax = min(l.Male.Min, l.Female.Min), max(l.Male.Max, l.Female.Max)
	case l.Usual != nil:
		r.SoftMin, r.SoftMax = l.Usual.Min, l.Usual.Max
	default:
		return Range{}, false
	}
	return r, true
}

// Stored is one record_boxes row. Platform names the box of ours whose lines it adds to (answers
// 1), and is "" for a box of the trust's own; Key is then the row's id as text, which is what the
// box is called everywhere else (an episode's entry, a document template's Boxes).
type Stored struct {
	Key       string
	Platform  string
	Name      string
	Lines     []Line
	OnSummary bool
	Retired   bool
}

// Set is the clinical record boxes at one hospital, and the only place that says what a box holds.
type Set struct {
	Boxes    []Box
	Kinds    []Kind
	Measures []Measure
	Ranges   Ranges

	kind  map[string]Kind
	meas  map[string]Measure
	line  map[string]Line
	boxes map[string]int // the key's place in Boxes
}

// NewSet builds the boxes at one hospital: Preopsis's two with the trust's added lines, then the
// trust's own in the order given (by name). trust is the trust's own ranges for our lines (the
// observations.ranges setting), which only ours ever have.
func NewSet(stored []Stored, trust Ranges) Set {
	s := Set{Ranges: Effective(trust), kind: map[string]Kind{}, meas: map[string]Measure{}, line: map[string]Line{}, boxes: map[string]int{}}
	for _, b := range Boxes {
		s.Boxes = append(s.Boxes, Box{Key: b.Key, Label: b.Label, Kinds: slices.Clone(b.Kinds), OnSummary: true})
	}
	s.Kinds = slices.Clone(Kinds)
	s.Measures = slices.Clone(Measures)
	// Ours first: the trust's lines are added to a box of ours, and its own boxes come after.
	for _, row := range stored {
		if row.Platform == "" {
			continue
		}
		i := slices.IndexFunc(s.Boxes, func(b Box) bool { return b.Key == row.Platform })
		if i < 0 {
			continue // a box of ours that no longer exists: its lines are dropped, never guessed
		}
		for _, l := range row.Lines {
			s.Boxes[i].Kinds = append(s.Boxes[i].Kinds, l.ID)
			s.add(l)
		}
	}
	for _, row := range stored {
		if row.Platform != "" {
			continue
		}
		box := Box{Key: row.Key, Label: row.Name, Kinds: []string{}, Trust: true, OnSummary: row.OnSummary, Retired: row.Retired}
		for _, l := range row.Lines {
			box.Kinds = append(box.Kinds, l.ID)
			s.add(l)
		}
		s.Boxes = append(s.Boxes, box)
	}
	for i, b := range s.Boxes {
		s.boxes[b.Key] = i
	}
	for _, k := range s.Kinds {
		s.kind[k.Key] = k
	}
	for _, m := range s.Measures {
		s.meas[m.Key] = m
	}
	return s
}

// add puts one of the trust's lines among the kinds, measures and ranges, so everything reading
// those sees it exactly as it sees one of ours.
func (s *Set) add(l Line) {
	s.line[l.ID] = l
	k := Kind{Key: l.ID, Label: l.Label, Measures: []string{}, Type: l.Type, Options: l.Options, Retired: l.Retired, Trust: true}
	if l.Type == LineNumber {
		k.Measures = []string{l.ID}
		s.Measures = append(s.Measures, Measure{Key: l.ID, Label: l.Label, Unit: l.Unit, Decimals: l.Decimals})
		if r, ok := l.Range(); ok {
			s.Ranges[l.ID] = r
		}
	}
	s.Kinds = append(s.Kinds, k)
}

// Box finds a box by key.
func (s Set) Box(key string) (Box, bool) {
	i, ok := s.boxes[key]
	if !ok {
		return Box{}, false
	}
	return s.Boxes[i], true
}

// Kind finds a line by key, ours or the trust's.
func (s Set) Kind(key string) (Kind, bool) {
	k, ok := s.kind[key]
	return k, ok
}

// Measure finds a line's measure by key.
func (s Set) Measure(key string) (Measure, bool) {
	m, ok := s.meas[key]
	return m, ok
}

// Line finds one of the trust's lines by key; ours aren't lines.
func (s Set) Line(key string) (Line, bool) {
	l, ok := s.line[key]
	return l, ok
}

// BoxOfLine finds the box a line belongs to.
func (s Set) BoxOfLine(kind string) (Box, bool) {
	for _, b := range s.Boxes {
		if slices.Contains(b.Kinds, kind) {
			return b, true
		}
	}
	return Box{}, false
}

// CheckEntry refuses an entry of a box (all or nothing, in one transaction): an unknown or retired
// box, no line filled in, a line that isn't the box's, is retired or is given twice, or a value its
// line doesn't take. takenAt is the whole entry's, checked once. It returns the values as stored —
// a note trimmed, a choice's own words put on it — and "" when the entry can be saved.
func (s Set) CheckEntry(box string, values []Reading, takenAt, born, now time.Time) ([]Reading, string) {
	b, ok := s.Box(box)
	switch {
	case !ok:
		return nil, "The request could not be read."
	case b.Retired:
		return nil, b.Label + " has been retired, so it takes no new entry. Reload the page."
	case len(values) == 0:
		return nil, "Fill in at least one line."
	}
	out := make([]Reading, 0, len(values))
	seen := map[string]bool{}
	for _, rd := range values {
		k, known := s.Kind(rd.Kind)
		switch {
		case !known || !slices.Contains(b.Kinds, rd.Kind):
			return nil, fmt.Sprintf("%q isn't part of %s.", rd.Kind, b.Label)
		case k.Retired:
			return nil, k.Label + " has been retired, so it takes no new value. Reload the page."
		case seen[rd.Kind]:
			return nil, fmt.Sprintf("Fill in %s once.", strings.ToLower(k.Label))
		}
		seen[rd.Kind] = true
		rd.TakenAt = takenAt
		checked, msg := s.Check(rd, now, born)
		if msg != "" {
			return nil, msg
		}
		out = append(out, checked)
	}
	return out, ""
}

// Check refuses one value its line doesn't take, with a plain reason, and returns it as stored.
// Ours go through the package's own Check; the trust's are checked against their line.
func (s Set) Check(rd Reading, now, born time.Time) (Reading, string) {
	l, mine := s.Line(rd.Kind)
	if !mine {
		if rd.Choice != "" || rd.Date != "" {
			return rd, "The request could not be read."
		}
		return Check(rd, s.Ranges, now, born)
	}
	if msg := checkTime(rd.TakenAt, now, born); msg != "" {
		return rd, msg
	}
	switch l.Type {
	case LineNumber:
		if rd.Note != "" || rd.Choice != "" || rd.Date != "" || rd.Value2 != nil {
			return rd, "The request could not be read."
		}
		if rd.Value == nil {
			return rd, "Enter the " + strings.ToLower(l.Label) + "."
		}
		return rd, l.within(*rd.Value)
	case LineText:
		if rd.Value != nil || rd.Value2 != nil || rd.Choice != "" || rd.Date != "" {
			return rd, "The request could not be read."
		}
		rd.Note = strings.TrimSpace(rd.Note)
		switch {
		case rd.Note == "":
			return rd, "Enter the " + strings.ToLower(l.Label) + "."
		case utf8.RuneCountInString(rd.Note) > MaxNote:
			return rd, fmt.Sprintf("The note is too long (%d characters at most).", MaxNote)
		}
		return rd, ""
	case LineChoice, LineYesNo:
		if rd.Value != nil || rd.Value2 != nil || rd.Date != "" {
			return rd, "The request could not be read."
		}
		i := slices.IndexFunc(l.Options, func(o Option) bool { return o.ID == rd.Choice })
		if i < 0 {
			return rd, l.Label + ": choose one of its choices."
		}
		// The words are the option's own, not the caller's: a stored value says what it said when
		// it was typed, whatever the choices become later (answers 2).
		rd.Note = l.Options[i].Label
		return rd, ""
	case LineDate:
		if rd.Value != nil || rd.Value2 != nil || rd.Note != "" || rd.Choice != "" {
			return rd, "The request could not be read."
		}
		day, err := time.Parse(time.DateOnly, rd.Date)
		switch {
		case err != nil:
			return rd, "The request could not be read."
		case day.After(now.Add(aheadOfUTC)):
			return rd, l.Label + ": the date can't be in the future."
		case day.Before(born):
			return rd, l.Label + ": the date can't be before the patient's date of birth."
		}
		return rd, ""
	}
	return rd, "The request could not be read."
}

// within checks one value against the line's own hard limits and decimals.
func (l Line) within(v float64) string {
	switch {
	case math.IsNaN(v) || math.IsInf(v, 0):
		return l.Label + ": enter a number."
	case !decimalsOK(v, l.Decimals):
		return l.Label + ": " + decimalsText(l.Decimals) + "."
	case v < l.HardMin || v > l.HardMax:
		if l.Unit == "" {
			return fmt.Sprintf("%s must be from %s to %s.", l.Label, format(l.HardMin), format(l.HardMax))
		}
		return fmt.Sprintf("%s must be from %s to %s %s.", l.Label, format(l.HardMin), format(l.HardMax), l.Unit)
	}
	return ""
}

// CheckBoxName returns what's wrong with a box's (trimmed) name, or "". A name one of Preopsis's
// boxes already has is refused, so two boxes can't read alike.
func CheckBoxName(name string) string {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return "Enter the box's name."
	case utf8.RuneCountInString(name) > MaxBoxName:
		return fmt.Sprintf("The name is too long (%d characters at most).", MaxBoxName)
	}
	for _, b := range Boxes {
		if strings.EqualFold(b.Label, name) {
			return fmt.Sprintf("A box can't be called “%s”: Preopsis already has one with that name.", name)
		}
	}
	return ""
}

// lineIn is one line as the admin's page sends it: an id only for a line the box already has.
type lineIn struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Type     LineType `json:"type"`
	Unit     string   `json:"unit"`
	Decimals int      `json:"decimals"`
	HardMin  *float64 `json:"hardMin"`
	HardMax  *float64 `json:"hardMax"`
	Usual    *Band    `json:"usual"`
	Male     *Band    `json:"male"`
	Female   *Band    `json:"female"`
	Options  []struct {
		ID       string `json:"id"`
		Label    string `json:"label"`
		Abnormal bool   `json:"abnormal"`
	} `json:"options"`
	Retired bool `json:"retired"`
}

// CheckLines reads a box's lines as the page sends them and returns them as they will be stored,
// or a plain reason naming the line. current is the box's lines as stored, so an id the box already
// has keeps it and no other id is taken; used says which lines a clinician has already used, whose
// name, type, unit and decimals are then fixed and whose choices keep their words (answers 2); newID makes an
// id for a line that is new. The last result says the refusal is a locked change, which the route
// answers 409 rather than 400 (S74 brief): nothing about the request is malformed, the line has
// simply been used since the page was opened.
func CheckLines(raw json.RawMessage, current []Line, used map[string]bool, newID func() string) ([]Line, string, bool) {
	var in []lineIn
	if err := json.Unmarshal(raw, &in); err != nil || in == nil {
		return nil, "The box's lines couldn't be read.", false
	}
	if len(in) > MaxLines {
		return nil, fmt.Sprintf("A box holds %d lines at most.", MaxLines), false
	}
	was := map[string]Line{}
	for _, l := range current {
		was[l.ID] = l
	}
	out := make([]Line, 0, len(in))
	seenID, seenLabel := map[string]bool{}, map[string]string{}
	for i, item := range in {
		l, msg := readLine(item, was, newID, fmt.Sprintf("Line %d", i+1))
		if msg != "" {
			return nil, msg, false
		}
		if seenID[l.ID] {
			return nil, "The box's lines couldn't be read.", false
		}
		key := strings.ToLower(l.Label)
		if first, ok := seenLabel[key]; ok {
			return nil, fmt.Sprintf("The box has a line called “%s” twice.", first), false
		}
		seenID[l.ID], seenLabel[key] = true, l.Label
		if old, ok := was[l.ID]; ok && used[l.ID] {
			if msg := locked(old, l); msg != "" {
				return nil, msg, true
			}
		}
		out = append(out, l)
	}
	// A used line is never taken away: it's retired, so the patients who have values on it keep them.
	for _, old := range current {
		if used[old.ID] && !seenID[old.ID] {
			return nil, old.Label + ": a clinician has already used this line. Retire it instead of taking it away.", true
		}
	}
	return out, "", false
}

// readLine checks one line's own shape and returns it as stored. at names it until its own name is read.
func readLine(in lineIn, was map[string]Line, newID func() string, at string) (Line, string) {
	l := Line{ID: in.ID, Label: strings.TrimSpace(in.Label), Type: in.Type, Unit: strings.TrimSpace(in.Unit),
		Decimals: in.Decimals, Usual: in.Usual, Male: in.Male, Female: in.Female, Retired: in.Retired}
	if l.ID == "" {
		l.ID = newID()
	} else if _, ok := was[l.ID]; !ok {
		return l, "The box's lines couldn't be read." // an id the box doesn't have: ids are Go's own
	}
	switch {
	case l.Label == "":
		return l, at + ": enter a name for the line."
	case utf8.RuneCountInString(l.Label) > MaxLineLabel:
		return l, fmt.Sprintf("%s: the name is too long (%d characters at most).", l.Label, MaxLineLabel)
	case !slices.Contains(lineTypes, l.Type):
		return l, fmt.Sprintf("%s: “%s” isn't a kind of line.", l.Label, in.Type)
	}
	if l.Type != LineNumber {
		switch {
		case l.Unit != "":
			return l, l.Label + ": only a number line has a unit."
		case in.Decimals != 0 || in.HardMin != nil || in.HardMax != nil:
			return l, l.Label + ": only a number line has limits."
		case l.Usual != nil || l.Male != nil || l.Female != nil:
			return l, l.Label + ": only a number line has a usual range."
		}
	}
	if l.Type != LineChoice && l.Type != LineYesNo && len(in.Options) > 0 {
		return l, l.Label + ": only a choice line has choices."
	}
	switch l.Type {
	case LineNumber:
		if msg := l.readNumber(in); msg != "" {
			return l, msg
		}
	case LineChoice:
		opts, msg := l.readChoices(in, was[l.ID])
		if msg != "" {
			return l, msg
		}
		l.Options = opts
	case LineYesNo:
		// Yes and No are Go's own words; the admin only says which of them is abnormal (answers 3).
		l.Options = []Option{{ID: "yes", Label: "Yes"}, {ID: "no", Label: "No"}}
		for _, o := range in.Options {
			i := slices.IndexFunc(l.Options, func(x Option) bool { return x.ID == o.ID })
			if i < 0 {
				return l, l.Label + ": a yes/no line has only Yes and No."
			}
			l.Options[i].Abnormal = o.Abnormal
		}
	}
	return l, ""
}

// readNumber checks a number line's unit, decimals, hard limits and usual range.
func (l *Line) readNumber(in lineIn) string {
	if utf8.RuneCountInString(l.Unit) > MaxUnit {
		return fmt.Sprintf("%s: the unit is too long (%d characters at most).", l.Label, MaxUnit)
	}
	if l.Decimals < 0 || l.Decimals > MaxLineDecimal {
		return fmt.Sprintf("%s: use 0 to %d decimal places.", l.Label, MaxLineDecimal)
	}
	if in.HardMin == nil || in.HardMax == nil {
		return l.Label + ": give the hard limits, so a slipped decimal point is caught."
	}
	l.HardMin, l.HardMax = *in.HardMin, *in.HardMax
	bands := []*Band{l.Usual, l.Male, l.Female}
	switch {
	case l.Usual != nil && (l.Male != nil || l.Female != nil):
		return l.Label + ": give one usual range, or one for men and one for women, not both."
	case (l.Male == nil) != (l.Female == nil):
		return l.Label + ": give a usual range for men and one for women."
	}
	nums := []float64{l.HardMin, l.HardMax}
	for _, b := range bands {
		if b != nil {
			nums = append(nums, b.Min, b.Max)
		}
	}
	for _, n := range nums {
		switch {
		case math.IsNaN(n) || math.IsInf(n, 0):
			return l.Label + ": enter numbers."
		case !decimalsOK(n, l.Decimals):
			return fmt.Sprintf("%s: a limit must %s.", l.Label, decimalsText(l.Decimals))
		}
	}
	if l.HardMin >= l.HardMax {
		return l.Label + ": give the hard limits, lowest first."
	}
	for _, b := range bands {
		if b != nil && !(l.HardMin <= b.Min && b.Min <= b.Max && b.Max <= l.HardMax) {
			return l.Label + ": the usual range must be inside its hard limits, lowest first."
		}
	}
	return ""
}

// readChoices checks a choice line's options and returns them with their ids: one the line already
// has keeps its id, a new one gets "o" and its place, which is unique within the line for good
// because a used line's choices are never taken away.
func (l Line) readChoices(in lineIn, old Line) ([]Option, string) {
	if len(in.Options) < MinOptions || len(in.Options) > MaxOptions {
		return nil, fmt.Sprintf("%s: give %d to %d choices.", l.Label, MinOptions, MaxOptions)
	}
	out := make([]Option, 0, len(in.Options))
	seen, labels := map[string]bool{}, map[string]string{}
	next := 0
	for _, o := range in.Options {
		id, label := strings.TrimSpace(o.ID), strings.TrimSpace(o.Label)
		switch {
		case label == "":
			return nil, l.Label + ": enter words for every choice."
		case utf8.RuneCountInString(label) > MaxLineLabel:
			return nil, fmt.Sprintf("%s: a choice is too long (%d characters at most).", l.Label, MaxLineLabel)
		case labels[strings.ToLower(label)] != "":
			return nil, fmt.Sprintf("%s: “%s” is a choice twice.", l.Label, labels[strings.ToLower(label)])
		}
		labels[strings.ToLower(label)] = label
		if id == "" {
			for {
				next++
				id = fmt.Sprintf("o%d", next)
				if !slices.ContainsFunc(old.Options, func(x Option) bool { return x.ID == id }) && !seen[id] {
					break
				}
			}
		} else if !slices.ContainsFunc(old.Options, func(x Option) bool { return x.ID == id }) || seen[id] {
			return nil, l.Label + ": its choices couldn't be read."
		}
		seen[id] = true
		out = append(out, Option{ID: id, Label: label, Abnormal: o.Abnormal})
	}
	return out, ""
}

// locked is what a change to a line a clinician has already used may not do (answers 2): an old
// result must always say what it said when it was typed.
func locked(old, next Line) string {
	at := next.Label + ": a clinician has already used this line, so "
	switch {
	case old.Label != next.Label:
		return old.Label + ": a clinician has already used this line, so its name can't change."
	case old.Type != next.Type:
		return at + "its type can't change."
	case old.Unit != next.Unit:
		return at + "its unit can't change."
	case old.Decimals != next.Decimals:
		return at + "its decimals can't change." // a result typed as 36.5 would read as 37
	}
	for _, o := range old.Options {
		i := slices.IndexFunc(next.Options, func(x Option) bool { return x.ID == o.ID })
		switch {
		case i < 0:
			return fmt.Sprintf("%s“%s” can't be taken away.", at, o.Label)
		case next.Options[i].Label != o.Label:
			return fmt.Sprintf("%s“%s” can't be renamed.", at, o.Label)
		}
	}
	return ""
}

// lineID is the shape observations.kind holds a line's id to (migration 00037).
var lineID = regexp.MustCompile(`^[a-zA-Z0-9]{1,40}$`)

// NewLineID is one line's id: unique for good, within observations.kind's own shape, and never one
// of our kinds, which never begin with "x" (TestATrustsLineIsNeverOneOfOurs keeps it that way).
func NewLineID(uuid string) string {
	return "x" + strings.ReplaceAll(uuid, "-", "")
}
