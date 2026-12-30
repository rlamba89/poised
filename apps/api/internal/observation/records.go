package observation

// Clinical records (plan C11, session S73): what a hospital measures or finds, as often as needed,
// beside the HQ, which is what the patient tells us once (decisions.md, 30 Dec).
//
//   - A box has a name and lines. A clinician adds an entry to a box: a date and time, and any of
//     its lines. Every entry stays, and the box is read as a table: a row per line, a column per
//     entry. Vital signs (S46's observations) and Blood results are the platform's two boxes;
//     S74 lets a trust make its own, which is why a box is a value here and not a switch.
//   - An entry is a group of observations rows saved together (observations.entry_id, migration
//     00056), so the data stays one row per value: today's rows, triggers, corrections and the
//     assessments' pre-fill are untouched, and each old reading is an entry of its own.
//   - A value outside the line's usual range is marked High or Low and holds nothing up
//     (decisions.md, 30 Dec). A line may have its own usual range for men and for women (S73
//     answers 2); a patient whose recorded sex is neither gets no High or Low on that line.

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Box is a group of lines read together, in the order the table shows them.
type Box struct {
	Key   string   `json:"key"`
	Label string   `json:"label"`
	Kinds []string `json:"kinds"`
}

// Boxes are the platform's boxes. Every kind belongs to exactly one.
var Boxes = []Box{
	{Key: "vitals", Label: "Vital signs", Kinds: []string{
		"height", "weight", "bp", "heartRate", "spo2", "temperature", "respiratoryRate", "glucose", "peakFlow", "ecg", "urinalysis"}},
	{Key: "bloods", Label: "Blood results", Kinds: []string{
		"haemoglobin", "whiteCells", "platelets", "hba1c", "ferritin", "sodium", "potassium", "urea", "creatinine", "egfr"}},
}

// BoxOf finds a box by key.
func BoxOf(key string) (Box, bool) {
	i := slices.IndexFunc(Boxes, func(b Box) bool { return b.Key == key })
	if i < 0 {
		return Box{}, false
	}
	return Boxes[i], true
}

// BoxOfKind finds the box a line belongs to.
func BoxOfKind(kind string) (Box, bool) {
	for _, b := range Boxes {
		if slices.Contains(b.Kinds, kind) {
			return b, true
		}
	}
	return Box{}, false
}

// Level is where a value sits against the usual range that applies to it.
type Level string

const (
	// Usual: inside the usual range.
	Usual Level = "usual"
	// High, Low: outside it. Shown in words, never by colour alone (WCAG 2.2 AA, S67).
	High Level = "high"
	Low  Level = "low"
	// NoRange: the line's usual range is one per sex and the patient's recorded sex is neither
	// male nor female (S73 answers 2), so neither range applies.
	NoRange Level = "noRange"
)

// LevelOf says whether v is High, Low or usual for the range that applies. sex is the patient's as
// recorded ("male", "female", "other", "unknown"). The cases are shared with packages/clinical's
// levelOf (testdata/levels.json), so the table marks what Go would mark.
func LevelOf(r Range, v float64, sex string) Level {
	min, max := r.SoftMin, r.SoftMax
	if r.MaleMin != nil {
		switch sex {
		case "male":
			min, max = *r.MaleMin, *r.MaleMax
		case "female":
			min, max = *r.FemaleMin, *r.FemaleMax
		default:
			return NoRange
		}
	}
	switch {
	case v < min:
		return Low
	case v > max:
		return High
	}
	return Usual
}

// Limits are the limits a line's range holds, in the order the Settings table shows them: a line
// with a usual range per sex has a band for men and one for women in place of the plain one.
func Limits(m Measure) []string {
	if m.BySex {
		return []string{"maleMin", "maleMax", "femaleMin", "femaleMax", "hardMin", "hardMax"}
	}
	return []string{"softMin", "softMax", "hardMin", "hardMax"}
}

// Normalise sets the plain usual range of every line that has one per sex to the two bands
// together, so anything reading only SoftMin and SoftMax sees a sensible range. It's called
// wherever ranges are read or stored (Effective, and the setting's own check).
func Normalise(r Ranges) {
	for k, v := range r {
		if v.MaleMin == nil || v.MaleMax == nil || v.FemaleMin == nil || v.FemaleMax == nil {
			continue
		}
		v.SoftMin = min(*v.MaleMin, *v.FemaleMin)
		v.SoftMax = max(*v.MaleMax, *v.FemaleMax)
		r[k] = v
	}
}

// CheckEntry refuses an entry of a box (all or nothing, in one transaction): an unknown box, no
// line filled in, a line that isn't the box's or is given twice, or a value outside its hard
// limits. takenAt is the whole entry's, checked once. It returns the values as stored (each with
// the entry's time, a note trimmed) and "" when the entry can be saved.
func CheckEntry(box string, values []Reading, rg Ranges, takenAt, born, now time.Time) ([]Reading, string) {
	b, ok := BoxOf(box)
	if !ok {
		return nil, "The request could not be read."
	}
	if len(values) == 0 {
		return nil, "Fill in at least one line."
	}
	out := make([]Reading, 0, len(values))
	seen := map[string]bool{}
	for _, rd := range values {
		k, known := KindOf(rd.Kind)
		switch {
		case !known || !slices.Contains(b.Kinds, rd.Kind):
			return nil, fmt.Sprintf("%q isn't part of %s.", rd.Kind, b.Label)
		case seen[rd.Kind]:
			return nil, fmt.Sprintf("Fill in %s once.", strings.ToLower(k.Label))
		}
		seen[rd.Kind] = true
		rd.TakenAt = takenAt
		checked, msg := Check(rd, rg, now, born)
		if msg != "" {
			return nil, msg
		}
		out = append(out, checked)
	}
	return out, ""
}
