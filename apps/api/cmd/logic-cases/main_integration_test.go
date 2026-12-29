//go:build integration

package main

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
	"github.com/rlamba89/poised/apps/api/internal/db"
)

func TestMain(m *testing.M) { os.Exit(apitest.Main(m)) }

// What the release check is given (S66): every published and draft version that holds a test case,
// with its trust, its Question Sets and its rules, and nothing else.
func TestCollect(t *testing.T) {
	c, fx := apitest.New(t)
	q := db.New(c.DB)
	hospital := fx.Hospital(t)
	var trust string
	if err := c.DB.QueryRow(t.Context(), "SELECT name FROM orgs WHERE id = $1", hospital.Org).Scan(&trust); err != nil {
		t.Fatal(err)
	}
	author := fx.User(t, hospital, "super_clinician")

	withCase := fx.PublishedHQ(t, hospital, author, "basic.json")
	noCase := fx.PublishedHQ(t, hospital, author, "basic.json")
	draft := fx.DraftHQ(t, hospital, author, "basic.json")
	// A saved test case in the first HQ's first Question Set, and a whole-HQ one in the draft's rules.
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := c.DB.Exec(t.Context(), sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`UPDATE chapters SET content = jsonb_set(content, '{testCases}', $2::jsonb)
		WHERE version_id = $1 AND position = 1`, withCase.VersionID,
		`[{"id": "t1", "name": "Smoker", "viewer": "patient", "patient": {"name": "Sam"}, "answers": {"q_smokes": "o_yes"}, "expected": []}]`)
	exec(`UPDATE questionnaire_versions SET rules = $2::jsonb WHERE id = $1`, draft.VersionID,
		`{"noGradeAutoTriage": true, "rules": [], "testCases": [{"id": "h1", "name": "Whole HQ", "patient": {"name": "Sam"}, "answers": {}, "expected": []}]}`)

	got, err := collect(t.Context(), q)
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]version{}
	for _, v := range got {
		byName[v.Questionnaire] = v
	}
	if _, listed := byName[noCase.Name]; listed {
		t.Error("a version with no test case at all was sent; there is nothing to run for it")
	}
	v, ok := byName[withCase.Name]
	if !ok {
		t.Fatalf("the published HQ with a test case is missing: %v", byName)
	}
	if v.Trust != trust || v.Status != "published" || v.Version != 1 || v.Logic != 1 {
		t.Errorf("version = %+v", v)
	}
	if len(v.Sets) != 2 || v.Sets[0].Name == "" || v.Sets[0].Audience == "" {
		t.Fatalf("sets = %+v", v.Sets)
	}
	// The Question Set is sent whole, clinician-only parts too: a clinician score may use the
	// patient's answers, so the check must see what the evaluate service sees.
	var content map[string]any
	if err := json.Unmarshal(v.Sets[0].Content, &content); err != nil {
		t.Fatal(err)
	}
	if _, has := content["testCases"]; !has {
		t.Error("the Question Set came without its test cases")
	}
	d, ok := byName[draft.Name]
	if !ok || d.Status != "draft" || len(d.Rules) == 0 {
		t.Errorf("the draft with a whole-HQ test case in its rules is %+v (listed: %v)", d, ok)
	}
}
