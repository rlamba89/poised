package proms

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// A procedure's PROMs plan (S57, PRM-01): its lines' shape, checked when it's saved.
func TestReadPlan(t *testing.T) {
	ours, other := uuid.New(), uuid.New()
	checkIns := map[uuid.UUID]bool{ours: true}
	cases := []struct {
		name, plan, problem string
		lines               int
	}{
		{"empty", `[]`, "", 0},
		{"the default hip plan", `[{"instrument":"eq5d5l","at":"baseline"},{"instrument":"oxfordhip","at":"baseline"},
			{"instrument":"eq5d5l","at":"after_discharge","days":180,"window":28},{"instrument":"oxfordhip","at":"after_discharge","days":180,"window":28}]`, "", 4},
		{"a check-in after discharge", `[{"checkIn":"` + ours.String() + `","at":"after_discharge","days":7,"window":14}]`, "", 1},
		{"the same instrument at two times", `[{"instrument":"eq5d5l","at":"after_discharge","days":42,"window":28},{"instrument":"eq5d5l","at":"after_discharge","days":180,"window":28}]`, "", 2},
		{"not a list", `{}`, "PROMs plan: the request could not be read.", 0},
		{"null", `null`, "PROMs plan: the request could not be read.", 0},
		{"an unknown field", `[{"instrument":"eq5d5l","at":"baseline","note":"x"}]`, "PROMs plan, line 1: the line could not be read.", 0},
		{"neither", `[{"at":"baseline"}]`, "PROMs plan, line 1: choose an instrument or one of the trust's check-ins.", 0},
		{"both", `[{"instrument":"eq5d5l","checkIn":"` + ours.String() + `","at":"after_discharge","days":7,"window":28}]`, "PROMs plan, line 1: choose an instrument or one of the trust's check-ins.", 0},
		{"an unknown instrument", `[{"instrument":"sf36","at":"baseline"}]`, "PROMs plan, line 1: choose an instrument or one of the trust's check-ins.", 0},
		{"another trust's check-in", `[{"checkIn":"` + other.String() + `","at":"after_discharge","days":7,"window":28}]`, "PROMs plan, line 1: choose one of the trust's published check-ins.", 0},
		{"a check-in at baseline", `[{"checkIn":"` + ours.String() + `","at":"baseline"}]`, "PROMs plan, line 1: a check-in is asked after discharge, not before the operation.", 0},
		{"an unknown time point", `[{"instrument":"eq5d5l","at":"tomorrow"}]`, "PROMs plan, line 1: choose before the operation or days after discharge.", 0},
		{"a baseline with days", `[{"instrument":"eq5d5l","at":"baseline","days":3}]`, "PROMs plan, line 1: a baseline has no days or window.", 0},
		{"no days", `[{"instrument":"eq5d5l","at":"after_discharge","window":28}]`, "PROMs plan, line 1: the days after discharge must be from 1 to 730.", 0},
		{"731 days", `[{"instrument":"eq5d5l","at":"after_discharge","days":731,"window":28}]`, "PROMs plan, line 1: the days after discharge must be from 1 to 730.", 0},
		{"no window", `[{"instrument":"eq5d5l","at":"after_discharge","days":180}]`, "PROMs plan, line 1: the window must be from 1 to 90 days.", 0},
		{"91 days' window", `[{"instrument":"eq5d5l","at":"after_discharge","days":180,"window":91}]`, "PROMs plan, line 1: the window must be from 1 to 90 days.", 0},
		{"a line twice", `[{"instrument":"eq5d5l","at":"baseline"},{"instrument":"oxfordhip","at":"baseline"},{"instrument":"eq5d5l","at":"baseline"}]`,
			"PROMs plan, line 3: the same as line 1.", 0},
		{"a follow-up twice, other windows", `[{"instrument":"eq5d5l","at":"after_discharge","days":180,"window":28},{"instrument":"eq5d5l","at":"after_discharge","days":180,"window":14}]`,
			"PROMs plan, line 2: the same as line 1.", 0},
	}
	for _, c := range cases {
		lines, problem := ReadPlan(json.RawMessage(c.plan), checkIns)
		if problem != c.problem || (problem == "" && len(lines) != c.lines) {
			t.Errorf("%s: got %d lines, %q; want %d, %q", c.name, len(lines), problem, c.lines, c.problem)
		}
	}
	many := "["
	for i := range MaxPlanLines + 1 {
		if i > 0 {
			many += ","
		}
		many += fmt.Sprintf(`{"instrument":"eq5d5l","at":"after_discharge","days":%d,"window":28}`, i+1)
	}
	if _, problem := ReadPlan(json.RawMessage(many+"]"), checkIns); problem != "PROMs plan: 20 lines at most." {
		t.Errorf("too many lines: %q", problem)
	}
}

// ForEpisode copies a plan onto a new episode, marking each line the hospital may not use (S57
// answers 3), and its baselines are the forms made now.
func TestForEpisode(t *testing.T) {
	plan, problem := ReadPlan(json.RawMessage(`[{"instrument":"eq5d5l","at":"baseline"},{"instrument":"oxfordhip","at":"baseline"},
		{"instrument":"oxfordhip","at":"after_discharge","days":180,"window":28}]`), nil)
	if problem != "" {
		t.Fatal(problem)
	}
	on := json.RawMessage("true")
	v := settings.Values{"feature.proms": on, "instrument.eq5d5l": on}
	got := ForEpisode(plan, v)
	if len(got) != 3 || got[0].NotAllowed || !got[1].NotAllowed || !got[2].NotAllowed {
		t.Fatalf("copy: %+v", got)
	}
	if b := Baselines(got); len(b) != 1 || b[0].Instrument != "eq5d5l" {
		t.Errorf("baselines: %+v", b)
	}
	if b := Baselines(ForEpisode(plan, nil)); len(b) != 0 {
		t.Errorf("PROMs off: baselines %+v", b)
	}
}
