package httpapi

import (
	"testing"

	"github.com/rlamba89/poised/apps/api/internal/pathway"
)

// The General notes line a re-scheduling writes about the questionnaire forms it made (S58's
// "follow-ups scheduled" line, widened in S60).
//
// S58 verification 6, finding 2: two instruments at the same time point — the seed's own Total hip
// pathway, EQ-5D-5L and the Oxford Hip Score both at 180 days — used to write "180 and 180 days
// after discharge", which reads as a mistake. The time points are said once each, and how many
// forms were scheduled is said as every other follow-up line says it (proms.FormsNote).
//
// S60: where they are all after discharge the wording is unchanged, so a discharge reads exactly as
// it always has. A questionnaire at another anchor is a "questionnaire", with its time point in
// full, because "follow-up" is wrong before the operation.
func TestFormsNote(t *testing.T) {
	after := func(days ...int) []pathway.Step {
		out := []pathway.Step{}
		for _, d := range days {
			out = append(out, pathway.Step{Kind: pathway.Form, Anchor: pathway.Discharge, Days: d, Window: 28})
		}
		return out
	}
	before := func(days ...int) []pathway.Step {
		out := []pathway.Step{}
		for _, d := range days {
			out = append(out, pathway.Step{Kind: pathway.Form, Anchor: pathway.Operation, Days: d, Window: 14})
		}
		return out
	}
	cases := []struct {
		name    string
		removed []pathway.Step
		made    []pathway.Step
		stopped bool
		cause   string
		want    string
	}{
		{"nothing at all", nil, nil, false, causeDischarge, ""},
		{"one", nil, after(14), false, causeDischarge, "PROMs follow-up scheduled: 14 days after discharge"},
		{"two at the same time point", nil, after(180, 180), false, causeDischarge,
			"2 PROMs follow-ups scheduled: 180 days after discharge"},
		// Test report 2, "found while exploring" 1: the compact after-discharge wording put
		// "days" after the one number it had, so a step at a day after discharge read
		// "1 days after discharge" beside a card that said "1 day after discharge".
		{"one day after discharge", nil, after(1), false, causeDischarge,
			"PROMs follow-up scheduled: 1 day after discharge"},
		{"one day and more", nil, after(1, 7), false, causeDischarge,
			"2 PROMs follow-ups scheduled: 1 and 7 days after discharge"},
		{"three time points", nil, after(7, 90, 180), false, causeDischarge,
			"3 PROMs follow-ups scheduled: 7, 90 and 180 days after discharge"},
		{"two time points, one of them twice", nil, after(7, 180, 180), false, causeDischarge,
			"3 PROMs follow-ups scheduled: 7 and 180 days after discharge"},
		{"made while they're stopped", nil, after(7, 7), true, causeDischarge,
			"2 PROMs follow-ups made, but stopped, so nothing will be asked for: 7 days after discharge"},
		{"removed with the discharge", after(180, 180), nil, false, causeDischarge, "2 PROMs follow-ups removed with the discharge"},
		{"removed and made", after(90), after(180), false, causeProcedure,
			"PROMs follow-up removed with the change of procedure. PROMs follow-up scheduled: 180 days after discharge"},
		{"nothing is removed when the episode is made", after(7, 90), nil, false, causeCreate, ""},
		{"before the operation", nil, before(-14), false, causeCreate,
			"Questionnaire scheduled: 14 days before the operation"},
		{"two anchors", nil, []pathway.Step{
			{Kind: pathway.Form, Anchor: pathway.Discharge, Days: 180, Window: 28},
			{Kind: pathway.Form, Anchor: pathway.Operation, Days: -14, Window: 14},
		}, false, causeCreate, "2 questionnaires scheduled: 14 days before the operation and 180 days after discharge"},
		// S60 test report 1, F7: a questionnaire asked before the operation isn't a "PROMs
		// follow-up", so clearing the operation date doesn't say one was removed.
		{"a questionnaire before the operation is removed", before(-14), nil, false, causeDates,
			"Questionnaire removed with the change of dates"},
		{"both kinds removed", append(before(-14), after(180)...), nil, false, causeDates,
			"2 questionnaires removed with the change of dates"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := formsNote(c.removed, c.made, c.stopped, c.cause); got != c.want {
				t.Errorf("formsNote = %q, want %q", got, c.want)
			}
		})
	}
}

// The General notes line for a questionnaire the patient has completed names its time point. A
// baseline keeps S57's "before the operation"; anything else says when it really is — "180 days
// after discharge" was written for one asked 14 days *before the operation* (the same slip as test
// report 1's F7, which the tester didn't reach because they never completed one).
func TestPromsTimeWords(t *testing.T) {
	days := func(n int32) *int32 { return &n }
	cases := []struct {
		at   string
		days *int32
		want string
	}{
		{pathway.Baseline, nil, "before the operation"},
		{pathway.Discharge, days(180), "180 days after discharge"},
		{pathway.Discharge, days(1), "1 day after discharge"},
		{pathway.Operation, days(-14), "14 days before the operation"},
		{pathway.Operation, days(0), "on the day of the operation"},
		{pathway.Poa, days(-7), "7 days before the POA date"},
		{pathway.Listing, days(30), "30 days after listing"},
		{pathway.Operation, nil, "before the operation"}, // no days stored: nothing better to say
	}
	for _, c := range cases {
		if got := promsTimeWords(c.at, c.days); got != c.want {
			t.Errorf("promsTimeWords(%s, %v) = %q, want %q", c.at, c.days, got, c.want)
		}
	}
}

// The General notes line about the questionnaires a change has just ended or reopened: stopping
// them, starting them again, and the episode being cancelled or archived (S58 question 4 and
// question 6).
//
// S61 test report 1, F4: these four lines still said "PROMs follow-up" about a questionnaire the
// pathway asks *before* the operation, which is exactly the wording S60 took out of everything
// else. Where every one of them really is after discharge, S58's own words stand.
func TestEndedFormsNote(t *testing.T) {
	after := func(days ...int32) endedForms {
		out := endedForms{}
		for _, d := range days {
			out = append(out, formPoint(pathway.Discharge, d))
		}
		return out
	}
	before := func(days ...int32) endedForms {
		out := endedForms{}
		for _, d := range days {
			out = append(out, formPoint(pathway.Operation, d))
		}
		return out
	}
	cases := []struct {
		name  string
		forms endedForms
		what  string
		want  string
	}{
		{"one after discharge, stopped", after(180), "still waiting: now Opted out", "PROMs follow-up still waiting: now Opted out"},
		{"two after discharge, stopped", after(90, 180), "still waiting: now Opted out", "2 PROMs follow-ups still waiting: now Opted out"},
		{"one after discharge, started again", after(180), "open again", "PROMs follow-up open again"},
		{"one before the operation, stopped", before(-14), "still waiting: now Opted out", "Questionnaire still waiting: now Opted out"},
		{"one before the operation, started again", before(-14), "open again", "Questionnaire open again"},
		{"two before the operation", before(-14, -7), "open again", "2 questionnaires open again"},
		{"both kinds", append(before(-14), after(180)...), "open again", "2 questionnaires open again"},
		{"on the day of the operation", before(0), "open again", "Questionnaire open again"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.forms.note(c.what); got != c.want {
				t.Errorf("note = %q, want %q", got, c.want)
			}
		})
	}
}

// The line for the questionnaires an episode's end closes, which the auto-archive job writes too.
func TestClosedNote(t *testing.T) {
	cases := []struct {
		name           string
		n              int64
		afterDischarge bool
		want           string
	}{
		{"none", 0, true, ""},
		{"one after discharge", 1, true, "PROMs follow-up closed: the episode was cancelled"},
		{"two after discharge", 2, true, "2 PROMs follow-ups closed: the episode was cancelled"},
		{"one before the operation", 1, false, "Questionnaire closed: the episode was cancelled"},
		{"two before the operation", 2, false, "2 questionnaires closed: the episode was cancelled"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := pathway.ClosedNote(c.n, c.afterDischarge, "the episode was cancelled"); got != c.want {
				t.Errorf("ClosedNote = %q, want %q", got, c.want)
			}
		})
	}
}
