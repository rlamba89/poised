package main

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/pathway"
)

// Every demo care pathway (S60) is one the pathways PATCH would take, and every procedure's
// pathway is one the seed adds.
func TestDemoPathways(t *testing.T) {
	for _, w := range demoPathways {
		steps, problem := pathway.Read(json.RawMessage(w.steps), nil, nil)
		if problem != "" {
			t.Errorf("%s: %s", w.name, problem)
			continue
		}
		for i, s := range steps {
			if s.ID == uuid.Nil {
				t.Errorf("%s step %d has no id", w.name, i+1)
			}
		}
	}
	for _, p := range demoProcedures {
		if p.pathway == "" {
			continue
		}
		found := false
		for _, w := range demoPathways {
			found = found || (w.name == p.pathway && w.trust == p.trust)
		}
		if !found {
			t.Errorf("%s: pathway %s isn't one of the trust's demo pathways", p.name, p.pathway)
		}
	}
}
