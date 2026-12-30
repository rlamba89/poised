//go:build integration

package main

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
	"github.com/rlamba89/poised/apps/api/internal/content"
)

func TestMain(m *testing.M) { os.Exit(apitest.Main(m)) }

// The pipeline runs the seed after every deploy to QA (plan F4 Step 2), so it must be safe to run
// twice: the second run must succeed and leave exactly the same rows, and it must put back what a
// tester changed in the demo data.
func TestSeedTwice(t *testing.T) {
	c, _ := apitest.New(t)
	ctx := context.Background()

	if err := seed(ctx, c.DB, "../../db/seed/codes"); err != nil {
		t.Fatalf("first run: %v", err)
	}
	first := counts(t, c)
	for table, n := range first {
		if n == 0 {
			t.Errorf("the first run left %s empty", table)
		}
	}

	// A tester suspends Trust A and renames a demo user between runs.
	if _, err := c.DB.Exec(ctx, `UPDATE orgs SET status = 'suspended' WHERE code = 'TA'`); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DB.Exec(ctx, `UPDATE users SET name = 'Changed' WHERE email = 'cara.clinician@hospital-a.example'`); err != nil {
		t.Fatal(err)
	}
	// …changes a platform library question, and adds one the seed doesn't have (S24)…
	if _, err := c.DB.Exec(ctx, `UPDATE library_questions SET title = 'Changed', tags = '{}' WHERE key = 'smoker' AND org_id IS NULL`); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DB.Exec(ctx, `INSERT INTO library_questions (key, title, element) VALUES ('q_gone', 'Gone', '{"type":"text","name":"q_gone"}')`); err != nil {
		t.Fatal(err)
	}
	// …retires a starter question and an example video, and renames another (S33)…
	if _, err := c.DB.Exec(ctx, `UPDATE library_questions SET retired = true WHERE key = 'smoker' AND org_id IS NULL`); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DB.Exec(ctx, `UPDATE content_items SET status = 'retired' WHERE id = $1`, exampleVideos[0].id); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DB.Exec(ctx, `UPDATE content_items SET title = 'Changed' WHERE id = $1`, exampleVideos[1].id); err != nil {
		t.Fatal(err)
	}
	// …and a platform admin changes one ready-made document template and retires another (S54).
	if _, err := c.DB.Exec(ctx, `UPDATE document_templates SET blocks = '[{"kind":"header"}]' WHERE name = 'GP letter' AND org_id IS NULL`); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DB.Exec(ctx, `UPDATE document_templates SET retired = true WHERE name = 'Full POA' AND org_id IS NULL`); err != nil {
		t.Fatal(err)
	}
	// …and retires a demo procedure and clears its default HQ (S19).
	if _, err := c.DB.Exec(ctx, `UPDATE procedures SET retired = true, default_questionnaire_id = NULL WHERE name = 'Total hip replacement'`); err != nil {
		t.Fatal(err)
	}

	if err := seed(ctx, c.DB, "../../db/seed/codes"); err != nil {
		t.Fatalf("second run: %v", err)
	}
	second := counts(t, c)
	for table, n := range first {
		if second[table] != n {
			t.Errorf("%s: %d rows after the first run, %d after the second", table, n, second[table])
		}
	}

	var status, name string
	if err := c.DB.QueryRow(ctx, `SELECT status FROM orgs WHERE code = 'TA'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "active" {
		t.Errorf("Trust A is %q after the second run, want active", status)
	}
	if err := c.DB.QueryRow(ctx, `SELECT name FROM users WHERE email = 'cara.clinician@hospital-a.example'`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Cara Clinician" {
		t.Errorf("Cara is named %q after the second run", name)
	}

	// S24: the platform's starter library is back as seeded: the 11 questions Rahul agreed, no others.
	var platform int
	var smoker string
	if err := c.DB.QueryRow(ctx, `SELECT count(*), max(title) FILTER (WHERE key = 'smoker') FROM library_questions WHERE org_id IS NULL`).Scan(&platform, &smoker); err != nil {
		t.Fatal(err)
	}
	if platform != 11 || smoker != "Do you smoke?" {
		t.Errorf("the platform library has %d questions (smoker: %q), want 11 as seeded", platform, smoker)
	}

	// S33: a retired starter question stays retired: the seed adds new ones, but a platform admin's
	// retirement is a real decision, not test data.
	var smokerRetired bool
	if err := c.DB.QueryRow(ctx, `SELECT retired FROM library_questions WHERE key = 'smoker' AND org_id IS NULL`).Scan(&smokerRetired); err != nil {
		t.Fatal(err)
	}
	if !smokerRetired {
		t.Error("the seed brought back a retired starter question")
	}
	// S33: the example videos are back as seeded: Preopsis's, active, YouTube or Vimeo links,
	// titled "Example: …", each with a length and a checklist tag.
	var examples, active, named int
	if err := c.DB.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE status = 'active' AND org_id IS NULL AND kind = 'video' AND length_seconds > 0),
			count(*) FILTER (WHERE title LIKE 'Example: %')
		FROM content_items`).Scan(&examples, &active, &named); err != nil {
		t.Fatal(err)
	}
	if examples != len(exampleVideos) || active != examples || named != examples || examples < 2 {
		t.Errorf("content items: %d, %d active platform videos, %d titled as examples; want the %d examples", examples, active, named, len(exampleVideos))
	}
	for _, v := range exampleVideos {
		if _, ok := content.CheckVideo(v.url); !ok {
			t.Errorf("example %q: %s isn't a YouTube or Vimeo link", v.title, v.url)
		}
	}

	// S54: Preopsis's three document templates are there, and the seed left the admin's changes alone.
	var templates, kept int
	if err := c.DB.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE (name = 'GP letter' AND jsonb_array_length(blocks) = 1) OR (name = 'Full POA' AND retired))
		FROM document_templates WHERE org_id IS NULL AND name IN ('Full POA', 'Anaesthetist summary', 'GP letter')`).Scan(&templates, &kept); err != nil {
		t.Fatal(err)
	}
	if templates != 3 || kept != 2 {
		t.Errorf("%d platform document templates, %d of the 2 changed ones kept; want 3 and 2", templates, kept)
	}
	// S55 verification 1, V-2: "Full POA" is marked Preopsis's default document, once (the mark
	// stays on it though it's retired: Print then falls back to the first template offered).
	var marked []string
	rows, err := c.DB.Query(ctx, `SELECT name FROM document_templates WHERE platform_default`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		marked = append(marked, n)
	}
	rows.Close()
	if !slices.Equal(marked, []string{"Full POA"}) {
		t.Errorf("marked as the default document: %q, want Full POA", marked)
	}

	// S19: each trust has a published demo HQ and a few procedures, most with it as their default
	// HQ, one for Hospital A1 only, none retired.
	var trustWide, a1Only, withDefault, retired, ofOtherTrust int
	if err := c.DB.QueryRow(ctx, `SELECT count(*) FILTER (WHERE p.hospital_id IS NULL), count(*) FILTER (WHERE h.name = 'Hospital A1'),
			count(*) FILTER (WHERE v.status = 'published'), count(*) FILTER (WHERE p.retired), count(*) FILTER (WHERE q.org_id <> p.org_id)
		FROM procedures p JOIN orgs o ON o.id = p.org_id LEFT JOIN hospitals h ON h.id = p.hospital_id
		LEFT JOIN questionnaires q ON q.id = p.default_questionnaire_id
		LEFT JOIN questionnaire_versions v ON v.questionnaire_id = q.id
		WHERE o.code = 'TA'`).Scan(&trustWide, &a1Only, &withDefault, &retired, &ofOtherTrust); err != nil {
		t.Fatal(err)
	}
	if trustWide < 3 || a1Only != 1 || withDefault < 3 || withDefault == trustWide+a1Only || retired != 0 || ofOtherTrust != 0 {
		t.Errorf("Trust A's procedures: %d trust-wide, %d A1-only, %d with a published default HQ, %d retired, %d with another trust's HQ",
			trustWide, a1Only, withDefault, retired, ofOtherTrust)
	}
	// S57, S60: Trust A's hip and knee replacements each follow a care pathway of their own, with
	// §11's default PROMs: EQ-5D-5L and the Oxford score with the HQ and 6 months after discharge.
	for name, oxford := range map[string]string{"Total hip replacement": "oxfordhip", "Total knee replacement": "oxfordknee"} {
		var steps string
		var withHQ bool
		var pathwayName string
		if err := c.DB.QueryRow(ctx, `SELECT w.steps::text, w.proms_with_hq, w.name FROM procedures p
			JOIN orgs o ON o.id = p.org_id JOIN pathways w ON w.id = p.pathway_id
			WHERE o.code = 'TA' AND p.name = $1`, name).Scan(&steps, &withHQ, &pathwayName); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if pathwayName != name || !withHQ {
			t.Errorf("%s follows %q (with the HQ %v)", name, pathwayName, withHQ)
		}
		for _, want := range []string{`"anchor": "baseline", "instrument": "eq5d5l"`,
			`"anchor": "baseline", "instrument": "` + oxford + `"`,
			`"days": 180, "kind": "form", "anchor": "discharge", "window": 28, "instrument": "eq5d5l"`,
			`"days": 180, "kind": "form", "anchor": "discharge", "window": 28, "instrument": "` + oxford + `"`} {
			if !strings.Contains(steps, want) {
				t.Errorf("%s's steps = %s, want one with %s", name, steps, want)
			}
		}
	}
	// S40: every demo HQ has the platform's default ASA rules, after both runs.
	var withoutRules int
	if err := c.DB.QueryRow(ctx, `SELECT count(*) FROM questionnaire_versions
		WHERE rules IS NULL OR jsonb_array_length(rules->'rules') <> 2`).Scan(&withoutRules); err != nil {
		t.Fatal(err)
	}
	if withoutRules != 0 {
		t.Errorf("%d demo versions lack the default rules", withoutRules)
	}
	var bProcedures int
	if err := c.DB.QueryRow(ctx, `SELECT count(*) FROM procedures p JOIN orgs o ON o.id = p.org_id
		JOIN questionnaires q ON q.id = p.default_questionnaire_id AND q.org_id = p.org_id WHERE o.code = 'TB'`).Scan(&bProcedures); err != nil {
		t.Fatal(err)
	}
	if bProcedures < 1 {
		t.Errorf("Trust B has %d procedures with its own default HQ, want some", bProcedures)
	}
}

func counts(t *testing.T, c *apitest.Client) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, table := range []string{"categories", "codes", "orgs", "hospitals", "users", "memberships", "platform_admins", "patients",
		"questionnaires", "questionnaire_versions", "chapters", "procedures", "library_questions", "content_items", "document_templates"} {
		var n int
		if err := c.DB.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
			t.Fatalf("%s: %v", table, err)
		}
		out[table] = n
	}
	return out
}

// A database seeded before a demo HQ changed gets the changed one as a new published version (QA
// and local kept the demo HQ from before S62, whose allergies and anaesthetic problems meant
// nothing, so everyone was auto-triaged). The old version stays, retired, for the episodes on it,
// and a draft a tester has open stays the latest version.
func TestSeedUpdatesAnOldDemoHQ(t *testing.T) {
	c, _ := apitest.New(t)
	ctx := context.Background()
	run := func() {
		t.Helper()
		if err := seed(ctx, c.DB, "../../db/seed/codes"); err != nil {
			t.Fatal(err)
		}
	}
	run()
	a, b := demoHQs[0], demoHQs[1]
	if _, err := c.DB.Exec(ctx, `UPDATE chapters SET content = '{"pages":[{"name":"p","elements":[{"type":"text","name":"q_old","title":"Old"}]}]}'
		WHERE version_id IN ($1, $2) AND position = 2`, a.version, b.version); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DB.Exec(ctx, `INSERT INTO questionnaire_versions (questionnaire_id, version_no, status, updated_by) VALUES ($1, 2, 'draft', $2)`,
		b.questionnaire, b.author); err != nil {
		t.Fatal(err)
	}

	versions := func(questionnaire string) (out []string) {
		t.Helper()
		rows, err := c.DB.Query(ctx, `SELECT version_no || ' ' || status || ' ' || (SELECT count(*) FROM chapters c WHERE c.version_id = v.id)
				|| CASE WHEN EXISTS (SELECT 1 FROM chapters c WHERE c.version_id = v.id AND c.content::text LIKE '%out_allergies%') THEN ' new' ELSE '' END
				|| CASE WHEN v.rules IS NULL THEN ' no rules' ELSE '' END
			FROM questionnaire_versions v WHERE questionnaire_id = $1 ORDER BY version_no`, questionnaire)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			out = append(out, s)
		}
		return out
	}
	for range 2 { // the second run finds nothing to change
		run()
		if got, want := versions(a.questionnaire), []string{"1 retired 3", "2 published 3 new"}; !slices.Equal(got, want) {
			t.Errorf("Trust A's versions: %q, want %q", got, want)
		}
		if got, want := versions(b.questionnaire), []string{"1 retired 3", "2 published 3 new", "3 draft 0 no rules"}; !slices.Equal(got, want) {
			t.Errorf("Trust B's versions: %q, want %q", got, want)
		}
	}
}
