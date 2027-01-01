//go:build integration

package main

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

func TestMain(m *testing.M) { os.Exit(apitest.Main(m)) }

const mark = " 3112 153816 89a1" // e2e/support.py's unique()

// What the journeys made goes, whatever hangs off it; what a person made stays, and so does
// anything of the journeys' that a person's record still uses. A preview changes nothing.
func TestClean(t *testing.T) {
	c, fx := apitest.New(t)
	ctx := context.Background()
	one := func(sql string, args ...any) int {
		t.Helper()
		var n int
		if err := c.DB.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatalf("%v\n%s", err, sql)
		}
		return n
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := c.DB.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%v\n%s", err, sql)
		}
	}
	id := func(sql string, args ...any) (out uuid.UUID) {
		t.Helper()
		if err := c.DB.QueryRow(ctx, sql, args...).Scan(&out); err != nil {
			t.Fatalf("%v\n%s", err, sql)
		}
		return out
	}
	h := fx.Hospital(t)
	alex := fx.User(t, h, "super_clinician")
	hq := func(name string) apitest.HQ {
		q := fx.PublishedHQ(t, h, alex, "workflow.json")
		exec(`UPDATE questionnaires SET name = $2 WHERE id = $1`, q.ID, name)
		return q
	}
	patient := func(last string) uuid.UUID {
		return fx.Patient(t, h.Org, apitest.PatientRecord{FirstName: "Sam", LastName: last, DateOfBirth: "1960-03-01"})
	}

	tested, shared, mine := hq("E2E Tasks"+mark), hq("E2E Shared"+mark), hq("My own HQ 2026")
	testPatient, myPatient := patient("Tasks"+mark), patient("Oakes")
	testEpisode := fx.EpisodeOf(t, tested, h, testPatient, alex, "")
	fx.EpisodeOf(t, shared, h, myPatient, alex, "") // a person tried the app on a journey's HQ
	// Records the database refuses to delete on their own: they go with their episode.
	exec(`INSERT INTO observations (episode_id, kind, value, unit, taken_at, entered_by, entry_id) VALUES ($1, 'weight', 82, 'kg', now(), $2, gen_random_uuid())`, testEpisode.ID, alex.ID)
	// The patient's account goes with their last record; one a person's record shares stays.
	account := func() uuid.UUID {
		return id(`INSERT INTO patient_accounts (date_of_birth, mobile, email, first_name_key, last_name_key)
			VALUES ('1960-03-01', '', $1, 'sam', 'x') RETURNING id`, uuid.NewString()+"@example.org")
	}
	gone, kept := account(), account()
	exec(`UPDATE patients SET account_id = $2 WHERE id = $1`, testPatient, gone)
	exec(`INSERT INTO login_links (token_hash, kind, account_id, contact, expires_at) VALUES ($1, 'verify', $2, 'made-up', now())`, []byte("a hash"), gone)
	sharing := patient("Sharing" + mark)
	exec(`UPDATE patients SET account_id = $2 WHERE id = ANY ($1)`, []uuid.UUID{sharing, myPatient}, kept)

	exec(`INSERT INTO pathways (org_id, name, steps) VALUES ($1, $2, '[]'), ($1, 'Hip', '[]')`, h.Org, "J15"+mark)
	exec(`INSERT INTO procedures (org_id, name) VALUES ($1, $2), ($1, 'Hip replacement')`, h.Org, "E2E hip"+mark)
	video, usedVideo := fx.ContentItem(t, h.Org, "E2E video"+mark), fx.ContentItem(t, h.Org, "E2E used"+mark)
	exec(`UPDATE procedures SET info_content = jsonb_build_array($2::text) WHERE org_id = $1 AND name = 'Hip replacement'`, h.Org, usedVideo.String())

	left := func() [5]int {
		return [5]int{one(`SELECT count(*) FROM patients`), one(`SELECT count(*) FROM episodes`), one(`SELECT count(*) FROM questionnaires WHERE org_id = $1`, h.Org),
			one(`SELECT count(*) FROM pathways`) + one(`SELECT count(*) FROM procedures`), one(`SELECT count(*) FROM content_items`)}
	}
	before := left()
	preview, err := clean(ctx, c.DB, false)
	if err != nil {
		t.Fatal(err)
	}
	if left() != before {
		t.Fatalf("a preview changed the database: %v, was %v", left(), before)
	}
	removed, err := clean(ctx, c.DB, true)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int64{"episodes": 1, "patients": 2, "patient accounts": 1, "questionnaires": 1, "procedures": 1, "pathways": 1, "content items": 1}
	for i, r := range removed {
		if r.Count != want[r.What] || preview[i].Count != r.Count {
			t.Errorf("%s: removed %d (the preview said %d), want %d", r.What, r.Count, preview[i].Count, want[r.What])
		}
	}
	for name, n := range map[string]int{
		"the person's patient":                one(`SELECT count(*) FROM patients WHERE id = $1`, myPatient),
		"the person's episode":                one(`SELECT count(*) FROM episodes WHERE patient_id = $1`, myPatient),
		"the person's HQ":                     one(`SELECT count(*) FROM questionnaires WHERE id = $1`, mine.ID),
		"the HQ the person's episode uses":    one(`SELECT count(*) FROM questionnaires WHERE id = $1`, shared.ID),
		"the account the person's record has": one(`SELECT count(*) FROM patient_accounts WHERE id = $1`, kept),
		"the video a procedure uses":          one(`SELECT count(*) FROM content_items WHERE id = $1`, usedVideo),
	} {
		if n != 1 {
			t.Errorf("%s is gone", name)
		}
	}
	if n := one(`SELECT count(*) FROM content_items WHERE id = $1`, video) + one(`SELECT count(*) FROM observations`); n != 0 {
		t.Errorf("%d of the journeys' own records are left", n)
	}
	again, err := clean(ctx, c.DB, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range again {
		if r.Count != 0 {
			t.Errorf("a second run removed %d %s", r.Count, r.What)
		}
	}
}

func TestOnlyOnQA(t *testing.T) {
	for stage, ok := range map[string]bool{"qa": true, "": false, "prod": false, "training": false, "QA": false} {
		if got := allowed(stage) == nil; got != ok {
			t.Errorf("stage %q allowed = %v, want %v", stage, got, ok)
		}
	}
}
