package proms

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"

	"github.com/rlamba89/poised/apps/api/internal/episode"
	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// PROMs results (plan C9, session S59; PRM-05): the change from baseline, and the rule that asks a
// clinician to look at a follow-up much worse than the patient's baseline.
//
// Each instrument has one number worth comparing (EQ-5D-5L's index, an Oxford score out of 48) and
// one direction that means "worse". The measures are packages/clinical's (src/promsResults.ts),
// written here by `npm run proms -w packages/clinical`, and the shared cases testdata/results.json
// keep the two sides in step: the browser shows the change, and Go makes the task when a follow-up
// is sent, because that has to happen in the send's transaction.
//
// A trust's own recovery check-in has no measure: it is only ever asked after discharge (S57), so
// there is never a baseline to compare it with.

// Measure is one instrument's comparable number and its threshold's limits.
type Measure struct {
	Instrument string  `json:"instrument"`
	Name       string  `json:"name"`
	TaskName   string  `json:"taskName"` // the name the review task uses ("EQ-5D-5L index")
	Label      string  `json:"label"`    // the number's own name ("Score", "Index")
	Places     int     `json:"places"`   // decimal places it's written to, and a threshold may have
	Worse      string  `json:"worse"`    // "down": a fall from baseline means worse
	Default    float64 `json:"default"`  // the platform's threshold (PRM-05)
	Min        float64 `json:"min"`
	Max        float64 `json:"max"`
	Source     string  `json:"source"` // where the platform's figure comes from
}

// Measures are the instruments that can be compared with a baseline, in list.json's order.
var Measures = loadMeasures()

func loadMeasures() []Measure {
	b, err := files.ReadFile("measures.json")
	if err != nil {
		panic(err)
	}
	var all []Measure
	if err := json.Unmarshal(b, &all); err != nil {
		panic(err)
	}
	return all
}

// MeasureOf finds an instrument's measure.
func MeasureOf(instrument string) (Measure, bool) {
	i := slices.IndexFunc(Measures, func(m Measure) bool { return m.Instrument == instrument })
	if i < 0 {
		return Measure{}, false
	}
	return Measures[i], true
}

const (
	// ThresholdsKey is the trust setting holding PRM-05's thresholds, one per instrument (S59
	// answers 1). An instrument it doesn't name keeps the platform's figure.
	ThresholdsKey = "proms.thresholds"
	// ThresholdsLabel is the setting's label, used in its refusals.
	ThresholdsLabel = "Much worse than baseline"
	// ReviewTeamKey is the hospital setting naming the team a review task goes to (answers 2).
	ReviewTeamKey = "proms.reviewTeam"
)

// Value is the number compared, read from a form's stored result (form_outputs.result, which is
// packages/clinical's promsResult). Not ok: the score is Incomplete, there's no value set for the
// index, the instrument has no measure, or nothing was stored (the evaluate service failed).
func Value(instrument string, result json.RawMessage) (float64, bool) {
	m, ok := MeasureOf(instrument)
	if !ok || len(result) == 0 {
		return 0, false
	}
	var r struct {
		Kind  string   `json:"kind"`
		Index *float64 `json:"index"`
		Score *float64 `json:"score"`
	}
	if json.Unmarshal(result, &r) != nil {
		return 0, false
	}
	var v *float64
	switch {
	case r.Kind == "eq5d5l" && m.Instrument == "eq5d5l":
		v = r.Index
	case r.Kind == "oxford" && m.Instrument != "eq5d5l":
		v = r.Score
	}
	if v == nil || math.IsNaN(*v) || math.IsInf(*v, 0) {
		return 0, false
	}
	return *v, true
}

// Thresholds is every instrument's threshold at a place: the platform's figure, with the trust's
// over it where it has set one. Anything that isn't a number for a known instrument is ignored, so
// a stored value keeps the platform's rather than making a task fire on nonsense.
func Thresholds(v settings.Values) map[string]float64 {
	var own map[string]json.RawMessage
	if raw, ok := v[ThresholdsKey]; ok {
		_ = json.Unmarshal(raw, &own) // not an object: every instrument keeps the platform's
	}
	out := make(map[string]float64, len(Measures))
	for _, m := range Measures {
		out[m.Instrument] = m.Default
		var n float64
		if json.Unmarshal(own[m.Instrument], &n) == nil && !math.IsNaN(n) && !math.IsInf(n, 0) {
			out[m.Instrument] = n
		}
	}
	return out
}

// CheckThresholds says what's wrong with a thresholds value a trust is saving, in plain words, or
// "". settings.Validate checks only its shape (it can't import this package), so the route calls
// this for each instrument's limits, as it checks a default document's template (S55).
func CheckThresholds(raw json.RawMessage) string {
	var in map[string]json.RawMessage
	if len(raw) == 0 || raw[0] != '{' || json.Unmarshal(raw, &in) != nil {
		return ThresholdsLabel + ": give a number for each instrument."
	}
	for _, key := range slices.Sorted(maps.Keys(in)) {
		m, ok := MeasureOf(key)
		if !ok {
			return fmt.Sprintf("“%s” isn't an instrument with a threshold.", key)
		}
		limits := fmt.Sprintf("%s: enter a number from %s to %s", m.Name, m.write(m.Min), m.write(m.Max))
		var n *float64 // a pointer, so null is "not a number" rather than zero
		if json.Unmarshal(in[key], &n) != nil || n == nil || math.IsNaN(*n) || math.IsInf(*n, 0) {
			return limits + ", " + m.precision() + "."
		}
		if *n < m.Min || *n > m.Max {
			return limits + "."
		}
		if m.round(*n) != *n {
			return limits + ", " + m.precision() + "."
		}
	}
	return ""
}

// precision finishes a refusal: how exact a threshold may be.
func (m Measure) precision() string {
	if m.Places == 0 {
		return "as a whole number"
	}
	return fmt.Sprintf("to %d decimal places", m.Places)
}

// write is the number as this measure is written.
func (m Measure) write(n float64) string { return strconv.FormatFloat(n, 'f', -1, 64) }

// round is n as this measure is written: the number staff read is the number compared.
func (m Measure) round(n float64) float64 {
	p := math.Pow(10, float64(m.Places))
	return math.Round(n*p) / p
}

// ReviewTeam is the team a review task goes to at a place (answers 2): the hospital's choice, else
// the nurse team. A value that isn't one of the three teams falls back to the nurse team, so a task
// is never lost to a setting nothing could have written.
func ReviewTeam(v settings.Values) string {
	var team string
	if settings.Get(v, ReviewTeamKey, &team) == nil && slices.Contains(episode.Teams, team) {
		return team
	}
	return episode.Nurse
}

// Change is a follow-up's change from baseline in the instrument's own units (a fall is negative),
// rounded as the number is written. Not ok without both numbers, or without a measure.
func Change(instrument string, baseline, followUp *float64) (float64, bool) {
	m, ok := MeasureOf(instrument)
	if !ok || baseline == nil || followUp == nil {
		return 0, false
	}
	return m.round(*followUp - *baseline), true
}

// Review is the review task a completed follow-up needs (PRM-05), or "" for none: the task's
// title, and the same thing said without its "Review PROMs:" opening, for the General notes line.
// threshold is the figure in force (Thresholds). There is no task without both numbers: question
// 3's "no baseline" shows the score and asks for nothing.
//
// packages/clinical's promsReview gives the title only (that is all the panel needs); the shared
// cases testdata/results.json compare it.
func Review(instrument string, baseline, followUp *float64, threshold float64) (title, what string) {
	m, ok := MeasureOf(instrument)
	if !ok || baseline == nil || followUp == nil {
		return "", ""
	}
	by := *baseline - *followUp
	word := "fell"
	if m.Worse == "up" {
		by, word = -by, "rose"
	}
	// Rounded as it's written before it's compared, so the decision matches the number staff read:
	// 0.57 − 0.5 is 0.06999999999999995 in binary, which would read "fell by 0.070" and make no task.
	if by = m.round(by); by < threshold {
		return "", ""
	}
	what = fmt.Sprintf("%s %s by %s since baseline", m.TaskName, word, strconv.FormatFloat(by, 'f', m.Places, 64))
	return "Review PROMs: " + what, what
}

// ReviewNote is the automatic General notes line when a review task is added (S59 answers 2), as
// S43's rule task has one. team is a task team's key.
func ReviewNote(what, team string) string {
	label, ok := episode.TeamLabels[team]
	if !ok {
		label = team
	}
	return fmt.Sprintf("Task added from the PROMs results for the %s team: %s.", label, what)
}
