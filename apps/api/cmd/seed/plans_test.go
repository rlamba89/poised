package main

import (
	"encoding/json"
	"testing"

	"github.com/rlamba89/poised/apps/api/internal/proms"
)

// Every demo PROMs plan (S57) is one the procedures PATCH would take.
func TestDemoPlans(t *testing.T) {
	for _, p := range demoProcedures {
		if p.promsPlan == "" {
			continue
		}
		if _, problem := proms.ReadPlan(json.RawMessage(p.promsPlan), nil); problem != "" {
			t.Errorf("%s: %s", p.name, problem)
		}
	}
}
