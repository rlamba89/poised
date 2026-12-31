// Package observation holds the rules for a clinician's readings (plan C7, session S46; OBS-01–03):
// what can be measured, in which unit it's stored, the platform's plausible ranges and hard
// limits, and the checks a reading must pass before it's saved.
//
//   - A kind is what's recorded (Kinds, OBS-01): most have one measure (a weight), blood pressure
//     has two (systolic, then diastolic), and ECG and urinalysis are notes (text, no measure).
//     BMI isn't a kind: the web app works it out from the latest height and weight
//     (packages/clinical, the same bmi() as the HQ's).
//   - Each measure is stored in one unit (Measure.Unit). A country shows glucose and temperature in
//     the units its config names (GLUCOSE_UNIT, TEMPERATURE_UNIT; A-20); nothing converts yet, so
//     those must be the stored units (DisplayUnitOK).
//   - Each measure has a soft range (outside it the web app warns, and the reading can still be
//     saved) and hard limits (refused). Defaults are the platform's; a trust's whole-trust admins
//     may set their own (the trust setting observations.ranges, S46 answers 1), within the fixed
//     rules CheckRanges applies whatever a trust sets.
//
// The default ranges are made up for testing until a clinician checks them (before go-live, C10).
package observation

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Measure is one number a reading holds.
type Measure struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Unit     string `json:"unit"`     // the stored unit
	Decimals int    `json:"decimals"` // the most decimal places a value may have
	// BySex: the usual range differs for men and women (S73 answers 2), so the line's Range holds
	// a band for each in place of the plain one.
	BySex bool `json:"bySex,omitempty"`
}

// Kind is one line of a box: one thing a clinician records. Since S74 it is a line of ours or one
// of a trust's own (internal/observation's boxes.go builds the trust's from its Line), so the web
// app draws whatever it is sent without knowing which.
type Kind struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Measures []string `json:"measures"` // none but a number line's
	Type     LineType `json:"type"`
	// A choice or yes/no line's choices (S74 answers 3: one of them may be marked Abnormal).
	Options []Option `json:"options,omitempty"`
	// S74: the trust's own line, and whether it is retired (shown where it has values, taking no new one).
	Trust   bool `json:"trust,omitempty"`
	Retired bool `json:"retired,omitempty"`
}

// Measures are every measure, in the order screens show them.
var Measures = []Measure{
	{Key: "height", Label: "Height", Unit: "cm", Decimals: 1},
	{Key: "weight", Label: "Weight", Unit: "kg", Decimals: 1},
	{Key: "systolic", Label: "Systolic", Unit: "mmHg"},
	{Key: "diastolic", Label: "Diastolic", Unit: "mmHg"},
	{Key: "heartRate", Label: "Heart rate", Unit: "beats/min"},
	{Key: "spo2", Label: "SpO₂", Unit: "%"},
	{Key: "temperature", Label: "Temperature", Unit: "°C", Decimals: 1},
	{Key: "respiratoryRate", Label: "Respiratory rate", Unit: "breaths/min"},
	{Key: "glucose", Label: "Blood glucose", Unit: "mmol/L", Decimals: 1},
	{Key: "peakFlow", Label: "Peak flow", Unit: "L/min"},
	// Blood results (S73 answers 1), in the UK's stored units. Three have a usual range per sex.
	{Key: "haemoglobin", Label: "Haemoglobin", Unit: "g/L", BySex: true},
	{Key: "whiteCells", Label: "White cells", Unit: "×10⁹/L", Decimals: 1},
	{Key: "platelets", Label: "Platelets", Unit: "×10⁹/L"},
	{Key: "hba1c", Label: "HbA1c", Unit: "mmol/mol"},
	{Key: "ferritin", Label: "Ferritin", Unit: "µg/L", BySex: true},
	{Key: "sodium", Label: "Sodium", Unit: "mmol/L"},
	{Key: "potassium", Label: "Potassium", Unit: "mmol/L", Decimals: 1},
	{Key: "urea", Label: "Urea", Unit: "mmol/L", Decimals: 1},
	{Key: "creatinine", Label: "Creatinine", Unit: "µmol/L", BySex: true},
	{Key: "egfr", Label: "eGFR", Unit: "mL/min/1.73m²"},
}

// Kinds are what a clinician records (OBS-01), in the order the panel offers them.
var Kinds = []Kind{
	{Key: "height", Label: "Height", Measures: []string{"height"}},
	{Key: "weight", Label: "Weight", Measures: []string{"weight"}},
	{Key: "bp", Label: "Blood pressure", Measures: []string{"systolic", "diastolic"}},
	{Key: "heartRate", Label: "Heart rate", Measures: []string{"heartRate"}},
	{Key: "spo2", Label: "SpO₂", Measures: []string{"spo2"}},
	{Key: "temperature", Label: "Temperature", Measures: []string{"temperature"}},
	{Key: "respiratoryRate", Label: "Respiratory rate", Measures: []string{"respiratoryRate"}},
	{Key: "glucose", Label: "Blood glucose", Measures: []string{"glucose"}},
	{Key: "peakFlow", Label: "Peak flow", Measures: []string{"peakFlow"}},
	{Key: "ecg", Label: "ECG", Measures: []string{}, Type: LineText}, // [], never null: the web app reads a list
	{Key: "urinalysis", Label: "Urinalysis", Measures: []string{}, Type: LineText},
	// Blood results (S73): one measure each, of the same name.
	{Key: "haemoglobin", Label: "Haemoglobin", Measures: []string{"haemoglobin"}},
	{Key: "whiteCells", Label: "White cells", Measures: []string{"whiteCells"}},
	{Key: "platelets", Label: "Platelets", Measures: []string{"platelets"}},
	{Key: "hba1c", Label: "HbA1c", Measures: []string{"hba1c"}},
	{Key: "ferritin", Label: "Ferritin", Measures: []string{"ferritin"}},
	{Key: "sodium", Label: "Sodium", Measures: []string{"sodium"}},
	{Key: "potassium", Label: "Potassium", Measures: []string{"potassium"}},
	{Key: "urea", Label: "Urea", Measures: []string{"urea"}},
	{Key: "creatinine", Label: "Creatinine", Measures: []string{"creatinine"}},
	{Key: "egfr", Label: "eGFR", Measures: []string{"egfr"}},
}

// A kind with no type of its own is a number: the table above stays short, and only ECG and
// urinalysis (and, from S74, a trust's own lines) say otherwise.
func init() {
	for i, k := range Kinds {
		if k.Type == "" {
			Kinds[i].Type = LineNumber
		}
	}
}

// MaxNote is the most characters a text line may hold (an ECG or urinalysis note, or one of a
// trust's own text lines, S74).
const MaxNote = 2000

// Range is one measure's usual range (outside it a reading warns before it's saved, and the
// clinical record marks it High or Low) and hard limits (refused), in its stored unit.
type Range struct {
	SoftMin float64 `json:"softMin"`
	SoftMax float64 `json:"softMax"`
	HardMin float64 `json:"hardMin"`
	HardMax float64 `json:"hardMax"`
	// A line whose usual range differs by sex (Measure.BySex, S73 answers 2) carries one band for
	// men and one for women. All four are set together, and SoftMin and SoftMax are then the two
	// bands together (Normalise), so anything reading only those sees a sensible range.
	MaleMin   *float64 `json:"maleMin,omitempty"`
	MaleMax   *float64 `json:"maleMax,omitempty"`
	FemaleMin *float64 `json:"femaleMin,omitempty"`
	FemaleMax *float64 `json:"femaleMax,omitempty"`
}

// Ranges are ranges by measure key.
type Ranges map[string]Range

// defaults are the platform's ranges. Made up for testing: a clinician checks them before go-live.
var defaults = Ranges{
	"height":          {SoftMin: 120, SoftMax: 210, HardMin: 30, HardMax: 250},
	"weight":          {SoftMin: 35, SoftMax: 200, HardMin: 1, HardMax: 400},
	"systolic":        {SoftMin: 90, SoftMax: 180, HardMin: 40, HardMax: 300},
	"diastolic":       {SoftMin: 50, SoftMax: 110, HardMin: 20, HardMax: 200},
	"heartRate":       {SoftMin: 50, SoftMax: 120, HardMin: 20, HardMax: 300},
	"spo2":            {SoftMin: 94, SoftMax: 100, HardMin: 50, HardMax: 100},
	"temperature":     {SoftMin: 35.5, SoftMax: 38, HardMin: 25, HardMax: 45},
	"respiratoryRate": {SoftMin: 10, SoftMax: 24, HardMin: 4, HardMax: 80},
	"glucose":         {SoftMin: 4, SoftMax: 11, HardMin: 0.5, HardMax: 50},
	"peakFlow":        {SoftMin: 200, SoftMax: 700, HardMin: 50, HardMax: 1000},
	// The blood results (S73 answers 1 and 2). Made up for testing, like the rest, until a
	// clinician checks them (pending.md, S68's clinician's checklist).
	"haemoglobin": {HardMin: 20, HardMax: 250, MaleMin: p(130), MaleMax: p(170), FemaleMin: p(120), FemaleMax: p(150)},
	"whiteCells":  {SoftMin: 4, SoftMax: 11, HardMin: 0, HardMax: 200},
	"platelets":   {SoftMin: 150, SoftMax: 400, HardMin: 0, HardMax: 2000},
	"hba1c":       {SoftMin: 20, SoftMax: 41, HardMin: 10, HardMax: 200},
	"ferritin":    {HardMin: 1, HardMax: 10000, MaleMin: p(30), MaleMax: p(400), FemaleMin: p(15), FemaleMax: p(200)},
	"sodium":      {SoftMin: 133, SoftMax: 146, HardMin: 90, HardMax: 200},
	"potassium":   {SoftMin: 3.5, SoftMax: 5.3, HardMin: 1, HardMax: 10},
	"urea":        {SoftMin: 2.5, SoftMax: 7.8, HardMin: 0.5, HardMax: 60},
	"creatinine":  {HardMin: 10, HardMax: 2000, MaleMin: p(59), MaleMax: p(104), FemaleMin: p(45), FemaleMax: p(84)},
	"egfr":        {SoftMin: 60, SoftMax: 150, HardMin: 1, HardMax: 200},
}

// p is one band limit, which is a pointer so that a line without bands has none at all.
func p(v float64) *float64 { return &v }

// Defaults is a copy of the platform's ranges, with every line's plain usual range filled in.
func Defaults() Ranges {
	out := Ranges{}
	for k, v := range defaults {
		out[k] = v
	}
	Normalise(out)
	return out
}

// Effective is the ranges that apply: the trust's own for the measures it set, else the platform's.
func Effective(trust Ranges) Ranges {
	out := Defaults()
	for k, v := range trust {
		if _, ok := out[k]; ok {
			out[k] = v
		}
	}
	Normalise(out)
	return out
}

// MeasureOf finds a measure by key.
func MeasureOf(key string) (Measure, bool) {
	i := slices.IndexFunc(Measures, func(m Measure) bool { return m.Key == key })
	if i < 0 {
		return Measure{}, false
	}
	return Measures[i], true
}

// KindOf finds a kind by key.
func KindOf(key string) (Kind, bool) {
	i := slices.IndexFunc(Kinds, func(k Kind) bool { return k.Key == key })
	if i < 0 {
		return Kind{}, false
	}
	return Kinds[i], true
}

// CheckRanges applies the rules no trust can change to a trust's ranges (S46 answers 1): only known
// measures; no limit below 0; the soft range in order and inside the hard limits; SpO₂ at most
// 100; no more decimals than the measure takes. "" means they're fine.
func CheckRanges(r Ranges) string {
	for _, k := range slices.Sorted(maps.Keys(r)) {
		m, ok := MeasureOf(k)
		if !ok {
			return fmt.Sprintf("%q isn't a measurement.", k)
		}
		v := r[k]
		nums := []float64{v.SoftMin, v.SoftMax, v.HardMin, v.HardMax}
		bands := [4]*float64{v.MaleMin, v.MaleMax, v.FemaleMin, v.FemaleMax}
		some := slices.ContainsFunc(bands[:], func(b *float64) bool { return b != nil })
		switch {
		case some && !m.BySex:
			return m.Label + ": this line doesn't have a usual range per sex."
		case m.BySex && slices.Contains(bands[:], nil):
			return m.Label + ": give a usual range for men and one for women."
		}
		for _, b := range bands {
			if b != nil {
				nums = append(nums, *b)
			}
		}
		for _, n := range nums {
			switch {
			case math.IsNaN(n) || math.IsInf(n, 0):
				return m.Label + ": enter numbers."
			case n < 0:
				return m.Label + ": a limit can't be below 0."
			case !decimalsOK(n, m.Decimals):
				return m.Label + ": " + decimalsText(m.Decimals) + "."
			}
		}
		inside := func(lo, hi float64) bool { return v.HardMin <= lo && lo <= hi && hi <= v.HardMax }
		if !inside(v.SoftMin, v.SoftMax) || (m.BySex && (!inside(*v.MaleMin, *v.MaleMax) || !inside(*v.FemaleMin, *v.FemaleMax))) {
			return m.Label + ": the usual range must be inside its hard limits, lowest first."
		}
		if m.Key == "spo2" && v.HardMax > 100 {
			return m.Label + ": a limit can't be above 100%."
		}
	}
	return ""
}

// Reading is what a clinician enters on one line: Value (and Value2, the diastolic) for a number,
// Note for a text line, and, on a trust's own line (S74), Choice (the option chosen, whose words Go
// puts in Note) or Date (a calendar date, YYYY-MM-DD, with no time and no time zone shift).
type Reading struct {
	Kind    string
	Value   *float64
	Value2  *float64
	Note    string
	Choice  string
	Date    string
	TakenAt time.Time
}

// skew is how far ahead of the server's clock a reading's time may be (a browser's clock).
const skew = 5 * time.Minute

// aheadOfUTC is the most any time zone is ahead of UTC. A date of birth is a date, so that day
// starts this long before its midnight in UTC at the earliest, wherever the patient was measured.
const aheadOfUTC = 14 * time.Hour

// checkTime refuses an entry's time: none at all, one in the future, or one before the patient was
// born. It is every line's, ours and a trust's alike (S74).
func checkTime(takenAt, now, born time.Time) string {
	switch {
	case takenAt.IsZero():
		return "When was it measured? Enter the date and time."
	case takenAt.After(now.Add(skew)):
		return "The time it was measured can't be in the future."
	case takenAt.Before(born.Add(-aheadOfUTC)):
		return "The time it was measured can't be before the patient's date of birth."
	}
	return ""
}

// Check refuses a reading outside the hard limits in rg (the effective ranges), or otherwise
// malformed, with a plain reason; it returns the reading as stored (a note trimmed). born is the
// patient's date of birth, the earliest a reading can be: the panel can't change a saved time, so
// a mistyped year would otherwise stay (S46 verification).
func Check(rd Reading, rg Ranges, now, born time.Time) (Reading, string) {
	k, ok := KindOf(rd.Kind)
	if !ok {
		return rd, "Choose what was measured."
	}
	if msg := checkTime(rd.TakenAt, now, born); msg != "" {
		return rd, msg
	}
	if k.Type == LineText {
		if rd.Value != nil || rd.Value2 != nil {
			return rd, "The request could not be read."
		}
		rd.Note = strings.TrimSpace(rd.Note)
		switch {
		case rd.Note == "":
			return rd, "Enter the " + k.Label + " note."
		case utf8.RuneCountInString(rd.Note) > MaxNote:
			return rd, fmt.Sprintf("The note is too long (%d characters at most).", MaxNote)
		}
		return rd, ""
	}
	if rd.Note != "" || (len(k.Measures) == 1 && rd.Value2 != nil) {
		return rd, "The request could not be read."
	}
	values := []*float64{rd.Value, rd.Value2}
	for i, key := range k.Measures {
		m, _ := MeasureOf(key)
		v := values[i]
		if v == nil {
			return rd, "Enter the " + strings.ToLower(m.Label) + "."
		}
		if msg := within(m, *v, rg[key]); msg != "" {
			return rd, msg
		}
	}
	if len(k.Measures) == 2 && *rd.Value2 >= *rd.Value {
		return rd, "The diastolic must be lower than the systolic."
	}
	return rd, ""
}

// within checks one value against its measure's hard limits and decimals.
func within(m Measure, v float64, r Range) string {
	switch {
	case math.IsNaN(v) || math.IsInf(v, 0):
		return m.Label + ": enter a number."
	case !decimalsOK(v, m.Decimals):
		return m.Label + ": " + decimalsText(m.Decimals) + "."
	case v < r.HardMin || v > r.HardMax || v < 0:
		return fmt.Sprintf("%s must be from %s to %s %s.", m.Label, format(r.HardMin), format(r.HardMax), m.Unit)
	}
	return ""
}

func decimalsOK(v float64, decimals int) bool {
	scaled := v * math.Pow10(decimals)
	return math.Abs(scaled-math.Round(scaled)) < 1e-6
}

func decimalsText(decimals int) string {
	if decimals == 0 {
		return "enter a whole number"
	}
	if decimals == 1 {
		return "use at most 1 decimal place"
	}
	return fmt.Sprintf("use at most %d decimal places", decimals)
}

func format(v float64) string {
	return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
}

// displayUnits are the units a country's config may name for each configurable measure (A-20).
// Only the stored units for now: a second country's units come with their conversion.
var displayUnits = map[string][]string{
	"glucose":     {"mmol/L"},
	"temperature": {"°C"},
}

// DisplayUnitOK reports whether a country may show measure in unit.
func DisplayUnitOK(measure, unit string) bool {
	return slices.Contains(displayUnits[measure], unit)
}
