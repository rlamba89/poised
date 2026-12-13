package proms

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// A procedure's PROMs plan (plan C9, session S57; PRM-01): which instruments a patient is asked,
// and when. Each line is one instrument (or one of the trust's recovery check-ins) at one time
// point: before the operation (the baseline, asked with the HQ: S57 answers 4) or N days after
// discharge, open for a window of days (S58 sends those). The plan is stored on the procedure as
// a JSON list and copied onto each new episode (S57 answers 2).

const (
	Baseline       = "baseline"
	AfterDischarge = "after_discharge"
	// DefaultWindow is a follow-up's window when the editor adds a line (PRM-01: 28 days).
	DefaultWindow = 28
	MaxPlanLines  = 20
	MaxDays       = 730
	MaxWindow     = 90
)

// Line is one line of a plan. A baseline has no days or window.
type Line struct {
	Instrument string     `json:"instrument,omitempty"`
	CheckIn    *uuid.UUID `json:"checkIn,omitempty"`
	At         string     `json:"at"`
	Days       int        `json:"days,omitempty"`
	Window     int        `json:"window,omitempty"`
}

// Key names the line's questionnaire: the instrument's id, or "checkin:<id>".
func (l Line) Key() string {
	if l.CheckIn != nil {
		return CheckInPrefix + l.CheckIn.String()
	}
	return l.Instrument
}

// ReadPlan reads a plan sent to be saved and checks its shape, returning it, or the first problem
// in plain words, naming its line. checkIns are the trust's published check-ins.
func ReadPlan(raw json.RawMessage, checkIns map[uuid.UUID]bool) ([]Line, string) {
	var items []json.RawMessage
	if json.Unmarshal(raw, &items) != nil || items == nil {
		return nil, "PROMs plan: the request could not be read."
	}
	if len(items) > MaxPlanLines {
		return nil, fmt.Sprintf("PROMs plan: %d lines at most.", MaxPlanLines)
	}
	lines := make([]Line, 0, len(items))
	for i, item := range items {
		var l Line
		d := json.NewDecoder(bytes.NewReader(item))
		d.DisallowUnknownFields()
		if d.Decode(&l) != nil {
			return nil, lineProblem(i, "the line could not be read.")
		}
		if msg := l.problem(checkIns); msg != "" {
			return nil, lineProblem(i, msg)
		}
		for j, earlier := range lines {
			if earlier.Key() == l.Key() && earlier.At == l.At && earlier.Days == l.Days {
				return nil, lineProblem(i, fmt.Sprintf("the same as line %d.", j+1))
			}
		}
		lines = append(lines, l)
	}
	return lines, ""
}

func lineProblem(i int, msg string) string {
	return fmt.Sprintf("PROMs plan, line %d: %s", i+1, msg)
}

func (l Line) problem(checkIns map[uuid.UUID]bool) string {
	_, known := Lookup(l.Instrument)
	switch {
	case (l.Instrument == "") == (l.CheckIn == nil), l.Instrument != "" && !known:
		return "choose an instrument or one of the trust's check-ins."
	case l.CheckIn != nil && !checkIns[*l.CheckIn]:
		return "choose one of the trust's published check-ins."
	}
	switch l.At {
	case Baseline:
		if l.CheckIn != nil {
			return "a check-in is asked after discharge, not before the operation."
		}
		if l.Days != 0 || l.Window != 0 {
			return "a baseline has no days or window."
		}
	case AfterDischarge:
		if l.Days < 1 || l.Days > MaxDays {
			return fmt.Sprintf("the days after discharge must be from 1 to %d.", MaxDays)
		}
		if l.Window < 1 || l.Window > MaxWindow {
			return fmt.Sprintf("the window must be from 1 to %d days.", MaxWindow)
		}
	default:
		return "choose before the operation or days after discharge."
	}
	return ""
}

// EpisodeLine is a plan line as copied onto an episode: NotAllowed when the episode's hospital
// couldn't use it when the episode was made, or its procedure last changed (S57 answers 3).
type EpisodeLine struct {
	Line
	NotAllowed bool `json:"notAllowed,omitempty"`
}

// ForEpisode is the plan copied onto an episode at a hospital with these effective settings.
func ForEpisode(plan []Line, v settings.Values) []EpisodeLine {
	out := make([]EpisodeLine, 0, len(plan))
	for _, l := range plan {
		what := l.Instrument
		if l.CheckIn != nil {
			what = CheckIn
		}
		out = append(out, EpisodeLine{Line: l, NotAllowed: !Allowed(v, what)})
	}
	return out
}

// Baselines are the episode's baseline lines it may use: one form each, made with the episode.
func Baselines(lines []EpisodeLine) []Line {
	var out []Line
	for _, l := range lines {
		if l.At == Baseline && !l.NotAllowed {
			out = append(out, l.Line)
		}
	}
	return out
}
