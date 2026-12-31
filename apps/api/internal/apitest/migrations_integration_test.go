//go:build integration

package apitest_test

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// oldShape is a database at migration 18, before episode forms (S18), holding one trust's made-up
// data: a published HQ, a patient with an account, and an episode with everything an episode
// has (answers, General notes, a message, a follow-up job, an invite link and a session opened
// with it), plus the account's own sign-in link and its session, which aren't the episode's.
const oldShape = `
INSERT INTO orgs (id, name, code) VALUES ('00000000-0000-0000-0000-00000000000a', 'Trust', 'MIG');
INSERT INTO hospitals (id, org_id, name) VALUES ('00000000-0000-0000-0000-00000000000b', '00000000-0000-0000-0000-00000000000a', 'Hospital');
INSERT INTO users (id, name, email) VALUES ('00000000-0000-0000-0000-00000000000c', 'Cara', 'cara@example.test');
INSERT INTO questionnaires (id, org_id, name, description, created_by)
VALUES ('00000000-0000-0000-0000-00000000000d', '00000000-0000-0000-0000-00000000000a', 'HQ', '', '00000000-0000-0000-0000-00000000000c');
INSERT INTO questionnaire_versions (id, questionnaire_id, version_no, status, updated_by)
VALUES ('00000000-0000-0000-0000-00000000000e', '00000000-0000-0000-0000-00000000000d', 1, 'published', '00000000-0000-0000-0000-00000000000c');
INSERT INTO chapters (id, version_id, position, name, updated_by)
VALUES ('00000000-0000-0000-0000-00000000000f', '00000000-0000-0000-0000-00000000000e', 1, 'About you', '00000000-0000-0000-0000-00000000000c');
INSERT INTO patient_accounts (id, mobile, date_of_birth, first_name_key, last_name_key)
VALUES ('00000000-0000-0000-0000-000000000010', '+447700900001', '1970-01-01', 'sam', 'smith');
INSERT INTO patients (id, org_id, first_name, last_name, date_of_birth, sex, mobile, account_id)
VALUES ('00000000-0000-0000-0000-000000000011', '00000000-0000-0000-0000-00000000000a', 'Sam', 'Smith', '1970-01-01', 'unknown',
        '+447700900001', '00000000-0000-0000-0000-000000000010');
INSERT INTO episodes (id, org_id, hospital_id, patient_id, version_id, status, patient_submitted_at, created_by)
VALUES ('00000000-0000-0000-0000-000000000012', '00000000-0000-0000-0000-00000000000a', '00000000-0000-0000-0000-00000000000b',
        '00000000-0000-0000-0000-000000000011', '00000000-0000-0000-0000-00000000000e', 'ready_for_review', now(),
        '00000000-0000-0000-0000-00000000000c');
INSERT INTO episode_answers (episode_id, chapter_id, actor, data, revision)
VALUES ('00000000-0000-0000-0000-000000000012', '00000000-0000-0000-0000-00000000000f', 'patient', '{"q": 1}', 3);
INSERT INTO episode_events (episode_id, kind, text) VALUES ('00000000-0000-0000-0000-000000000012', 'event', 'Episode created');
INSERT INTO episode_messages (episode_id, kind, channel, created_at) VALUES ('00000000-0000-0000-0000-000000000012', 'invite', 'sms', now());
INSERT INTO jobs (kind, episode_id, run_at) VALUES ('followup', '00000000-0000-0000-0000-000000000012', now());
INSERT INTO login_links (id, token_hash, kind, patient_id, episode_id)
VALUES ('00000000-0000-0000-0000-000000000013', '\x01', 'invite', '00000000-0000-0000-0000-000000000011', '00000000-0000-0000-0000-000000000012');
INSERT INTO patient_sessions (link_id, account_id, created_at, last_seen_at)
VALUES ('00000000-0000-0000-0000-000000000013', '00000000-0000-0000-0000-000000000010', now(), now());
INSERT INTO login_links (id, token_hash, kind, contact, expires_at)
VALUES ('00000000-0000-0000-0000-000000000014', '\x02', 'signin', '+447700900001', now() + interval '1 hour');
INSERT INTO patient_sessions (link_id, account_id, created_at, last_seen_at)
VALUES ('00000000-0000-0000-0000-000000000014', '00000000-0000-0000-0000-000000000010', now(), now());
`

// S18 reshapes the answers onto episode forms with no data migration (S18 answers 2, Rahul 20
// Oct): the migration removes the made-up episodes, and the seed puts back the demo data. It must
// still run on a database that holds episodes (QA, every developer's), and leave everything else.
func TestEpisodeFormsMigration(t *testing.T) {
	t.Parallel()
	m := apitest.NewMigrations(t, 18)
	if _, err := m.DB.Exec(t.Context(), oldShape); err != nil {
		t.Fatalf("old shape: %v", err)
	}
	m.Up(t)

	count := func(t *testing.T, sql string) int {
		t.Helper()
		var n int
		if err := m.DB.QueryRow(t.Context(), sql).Scan(&n); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return n
	}
	t.Run("the episodes and everything of theirs are gone", func(t *testing.T) {
		for _, table := range []string{"episodes", "episode_forms", "episode_answers", "episode_events", "episode_messages", "jobs"} {
			if n := count(t, "SELECT count(*) FROM "+table); n != 0 {
				t.Errorf("%s: %d rows, want 0", table, n)
			}
		}
		if n := count(t, "SELECT count(*) FROM login_links WHERE kind = 'invite'"); n != 0 {
			t.Errorf("invite links: %d, want 0", n)
		}
	})
	t.Run("everything else is kept", func(t *testing.T) {
		for table, want := range map[string]int{"orgs": 1, "hospitals": 1, "users": 1, "questionnaire_versions": 1, "chapters": 1,
			"patients": 1, "patient_accounts": 1, "login_links": 1, "patient_sessions": 1} {
			if n := count(t, "SELECT count(*) FROM "+table); n != want {
				t.Errorf("%s: %d rows, want %d", table, n, want)
			}
		}
	})
	t.Run("the old columns are gone", func(t *testing.T) {
		if n := count(t, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'episodes'
			AND column_name IN ('version_id', 'patient_submitted_at', 'patient_submitted_by')`); n != 0 {
			t.Errorf("episodes still has %d of the columns that moved to its form", n)
		}
		if n := count(t, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'episode_answers'
			AND column_name = 'episode_id'`); n != 0 {
			t.Error("episode_answers is still keyed by the episode")
		}
	})

	// The new shape: an episode, its HQ form, and the answers on the form.
	ep, form := uuid.New(), uuid.New()
	if _, err := m.DB.Exec(t.Context(), `
		INSERT INTO episodes (id, org_id, hospital_id, patient_id, created_by)
		VALUES ($1, '00000000-0000-0000-0000-00000000000a', '00000000-0000-0000-0000-00000000000b',
		        '00000000-0000-0000-0000-000000000011', '00000000-0000-0000-0000-00000000000c')`, ep); err != nil {
		t.Fatalf("episode: %v", err)
	}
	if _, err := m.DB.Exec(t.Context(), `INSERT INTO episode_forms (id, episode_id, version_id, kind)
		VALUES ($1, $2, '00000000-0000-0000-0000-00000000000e', 'hq')`, form, ep); err != nil {
		t.Fatalf("form: %v", err)
	}
	if _, err := m.DB.Exec(t.Context(), `INSERT INTO episode_answers (episode_form_id, chapter_id, actor, data)
		VALUES ($1, '00000000-0000-0000-0000-00000000000f', 'patient', '{}')`, form); err != nil {
		t.Fatalf("answers: %v", err)
	}
	t.Run("a new form is open, not submitted, with no dates", func(t *testing.T) {
		if n := count(t, `SELECT count(*) FROM episode_forms WHERE status = 'open' AND submitted_at IS NULL
			AND submitted_by IS NULL AND due_at IS NULL AND closes_at IS NULL`); n != 1 {
			t.Error("the new form isn't open with no dates")
		}
	})
	refused := map[string]string{
		"a second HQ form": `INSERT INTO episode_forms (episode_id, version_id, kind)
			VALUES ('` + ep.String() + `', '00000000-0000-0000-0000-00000000000e', 'hq')`,
		"an unknown kind": `INSERT INTO episode_forms (episode_id, version_id, kind)
			VALUES ('` + ep.String() + `', '00000000-0000-0000-0000-00000000000e', 'letter')`,
		"submitted with no time":   `UPDATE episode_forms SET status = 'submitted' WHERE id = '` + form.String() + `'`,
		"a submit time while open": `UPDATE episode_forms SET submitted_at = now() WHERE id = '` + form.String() + `'`,
		"an answers row twice": `INSERT INTO episode_answers (episode_form_id, chapter_id, actor, data)
			VALUES ('` + form.String() + `', '00000000-0000-0000-0000-00000000000f', 'patient', '{}')`,
	}
	for name, sql := range refused {
		t.Run("refused: "+name, func(t *testing.T) {
			if _, err := m.DB.Exec(t.Context(), sql); err == nil {
				t.Error("the database allowed it")
			}
		})
	}
	t.Run("an assessment and PROMs can join the HQ (C7, C9)", func(t *testing.T) {
		// An assessment names which it is (S47, migration 00038).
		// A PROMs form names its plan line (S57, migration 00047): the instrument and time point.
		if _, err := m.DB.Exec(t.Context(), `INSERT INTO episode_forms (episode_id, version_id, kind, assessment, proms, proms_at)
			VALUES ($1, '00000000-0000-0000-0000-00000000000e', 'assessment', 'stopbang', NULL, NULL),
			       ($1, '00000000-0000-0000-0000-00000000000e', 'proms', NULL, 'eq5d5l', 'baseline')`, ep); err != nil {
			t.Error(err)
		}
	})
	t.Run("deleting the episode deletes its forms and answers", func(t *testing.T) {
		if _, err := m.DB.Exec(t.Context(), `DELETE FROM episodes WHERE id = $1`, ep); err != nil {
			t.Fatal(err)
		}
		if n := count(t, "SELECT count(*) FROM episode_forms") + count(t, "SELECT count(*) FROM episode_answers"); n != 0 {
			t.Errorf("%d form and answers rows left", n)
		}
	})
	t.Run("it rolls back, and forward again", func(t *testing.T) {
		m.DownTo(t, 18)
		if n := count(t, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'episode_answers'
			AND column_name = 'episode_id'`); n != 1 {
			t.Error("rolled back, episode_answers isn't keyed by the episode")
		}
		m.Up(t)
	})
}

// S19 replaces the episode's free-text procedure with one from the trust's list (S19 answers 4a,
// Rahul 20 Oct): each trust's distinct texts become its procedures, trimmed and in any case once,
// and its episodes are linked to them. Episodes made since migration 00019 keep their procedure.
func TestProceduresMigration(t *testing.T) {
	t.Parallel()
	m := apitest.NewMigrations(t, 19)
	const (
		trustA, trustB = "00000000-0000-0000-0000-0000000000a0", "00000000-0000-0000-0000-0000000000b0"
		hosA, hosB     = "00000000-0000-0000-0000-0000000000a1", "00000000-0000-0000-0000-0000000000b1"
		user           = "00000000-0000-0000-0000-0000000000c0"
	)
	setup := `
INSERT INTO orgs (id, name, code) VALUES ('` + trustA + `', 'Trust A', 'MA'), ('` + trustB + `', 'Trust B', 'MB');
INSERT INTO hospitals (id, org_id, name) VALUES ('` + hosA + `', '` + trustA + `', 'A1'), ('` + hosB + `', '` + trustB + `', 'B1');
INSERT INTO users (id, name, email) VALUES ('` + user + `', 'Cara', 'cara@example.test');
INSERT INTO patients (id, org_id, first_name, last_name, date_of_birth, sex)
VALUES ('00000000-0000-0000-0000-0000000000d0', '` + trustA + `', 'Sam', 'Smith', '1970-01-01', 'unknown'),
       ('00000000-0000-0000-0000-0000000000d1', '` + trustB + `', 'Jo', 'Jones', '1970-01-01', 'unknown');
INSERT INTO episodes (id, org_id, hospital_id, patient_id, procedure, created_by) VALUES
  ('00000000-0000-0000-0000-0000000000e0', '` + trustA + `', '` + hosA + `', '00000000-0000-0000-0000-0000000000d0', 'Hip replacement', '` + user + `'),
  ('00000000-0000-0000-0000-0000000000e1', '` + trustA + `', '` + hosA + `', '00000000-0000-0000-0000-0000000000d0', ' hip REPLACEMENT ', '` + user + `'),
  ('00000000-0000-0000-0000-0000000000e2', '` + trustA + `', '` + hosA + `', '00000000-0000-0000-0000-0000000000d0', 'Knee scope', '` + user + `'),
  ('00000000-0000-0000-0000-0000000000e3', '` + trustA + `', '` + hosA + `', '00000000-0000-0000-0000-0000000000d0', '  ', '` + user + `'),
  ('00000000-0000-0000-0000-0000000000e4', '` + trustB + `', '` + hosB + `', '00000000-0000-0000-0000-0000000000d1', 'Hip replacement', '` + user + `');
`
	if _, err := m.DB.Exec(t.Context(), setup); err != nil {
		t.Fatalf("old shape: %v", err)
	}
	m.UpTo(t, 20)

	procedures := func(t *testing.T, org string) []string {
		t.Helper()
		rows, err := m.DB.Query(t.Context(), `SELECT name || '|' || code || '|' || specialty || '|' || coalesce(hospital_id::text, '') || '|' ||
			coalesce(default_questionnaire_id::text, '') || '|' || retired || '|' || info_content::text || '|' || proms_plan::text
			FROM procedures WHERE org_id = $1 ORDER BY lower(name)`, org)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			out = append(out, s)
		}
		return out
	}
	t.Run("each trust's distinct texts are its procedures, for every hospital, with no default HQ", func(t *testing.T) {
		if got, want := procedures(t, trustA), []string{"Hip replacement|||||false|[]|[]", "Knee scope|||||false|[]|[]"}; !slices.Equal(got, want) {
			t.Errorf("trust A = %q, want %q", got, want)
		}
		if got, want := procedures(t, trustB), []string{"Hip replacement|||||false|[]|[]"}; !slices.Equal(got, want) {
			t.Errorf("trust B = %q, want %q", got, want)
		}
	})
	t.Run("each episode names its trust's procedure; a blank one names none", func(t *testing.T) {
		rows, err := m.DB.Query(t.Context(), `SELECT e.id::text || '=' || coalesce(p.name, '') || coalesce('@' || p.org_id::text, '')
			FROM episodes e LEFT JOIN procedures p ON p.id = e.procedure_id ORDER BY e.id`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var got []string
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			got = append(got, s)
		}
		want := []string{
			"00000000-0000-0000-0000-0000000000e0=Hip replacement@" + trustA,
			"00000000-0000-0000-0000-0000000000e1=Hip replacement@" + trustA,
			"00000000-0000-0000-0000-0000000000e2=Knee scope@" + trustA,
			"00000000-0000-0000-0000-0000000000e3=",
			"00000000-0000-0000-0000-0000000000e4=Hip replacement@" + trustB,
		}
		if !slices.Equal(got, want) {
			t.Errorf("episodes = %q, want %q", got, want)
		}
	})
	t.Run("the free text is gone, and the dates start empty", func(t *testing.T) {
		var n int
		if err := m.DB.QueryRow(t.Context(), `SELECT count(*) FROM information_schema.columns
			WHERE table_name = 'episodes' AND column_name = 'procedure'`).Scan(&n); err != nil || n != 0 {
			t.Errorf("episodes.procedure columns = %d (%v), want 0", n, err)
		}
		if err := m.DB.QueryRow(t.Context(), `SELECT count(*) FROM episodes WHERE planned_date IS NOT NULL OR poa_date IS NOT NULL`).Scan(&n); err != nil || n != 0 {
			t.Errorf("episodes with dates = %d (%v), want 0", n, err)
		}
	})
	t.Run("a name is unique in the trust in any case, and the lists must be lists", func(t *testing.T) {
		if _, err := m.DB.Exec(t.Context(), `INSERT INTO procedures (org_id, name) VALUES ($1, 'KNEE SCOPE')`, trustA); err == nil {
			t.Error("a second 'Knee scope' in trust A was allowed")
		}
		if _, err := m.DB.Exec(t.Context(), `INSERT INTO procedures (org_id, name) VALUES ($1, 'Knee scope')`, trustB); err != nil {
			t.Errorf("trust B's own 'Knee scope': %v", err)
		}
		if _, err := m.DB.Exec(t.Context(), `INSERT INTO procedures (org_id, name, proms_plan) VALUES ($1, 'Odd', '{}')`, trustA); err == nil {
			t.Error("a PROMs plan that isn't a list was allowed")
		}
		if _, err := m.DB.Exec(t.Context(), `INSERT INTO procedures (org_id, hospital_id, name) VALUES ($1, $2, 'Elsewhere')`, trustA, hosB); err == nil {
			t.Error("a procedure for another trust's hospital was allowed")
		}
	})
	t.Run("down puts the text back, then up again", func(t *testing.T) {
		m.DownTo(t, 19)
		var text string
		if err := m.DB.QueryRow(t.Context(), `SELECT procedure FROM episodes WHERE id = '00000000-0000-0000-0000-0000000000e1'`).Scan(&text); err != nil || text != "Hip replacement" {
			t.Errorf("procedure after down = %q (%v), want the procedure's name", text, err)
		}
		m.Up(t)
	})
}

// S20 adds the statuses after the POA, the episode's revision and the status history. Episodes
// already there keep their status, at revision 0 with no history; going back down turns the new
// statuses into On hold, the nearest older one, rather than losing the episodes.
func TestEpisodeStatusesMigration(t *testing.T) {
	t.Parallel()
	m := apitest.NewMigrations(t, 20)
	const (
		trust, hos, user, pat = "00000000-0000-0000-0000-0000000000a0", "00000000-0000-0000-0000-0000000000a1",
			"00000000-0000-0000-0000-0000000000c0", "00000000-0000-0000-0000-0000000000d0"
	)
	setup := `
INSERT INTO orgs (id, name, code) VALUES ('` + trust + `', 'Trust A', 'MA');
INSERT INTO hospitals (id, org_id, name) VALUES ('` + hos + `', '` + trust + `', 'A1');
INSERT INTO users (id, name, email) VALUES ('` + user + `', 'Cara', 'cara@example.test');
INSERT INTO patients (id, org_id, first_name, last_name, date_of_birth, sex) VALUES ('` + pat + `', '` + trust + `', 'Sam', 'Smith', '1970-01-01', 'unknown');
INSERT INTO episodes (id, org_id, hospital_id, patient_id, status, created_by) VALUES
  ('00000000-0000-0000-0000-0000000000e0', '` + trust + `', '` + hos + `', '` + pat + `', 'on_hold', '` + user + `'),
  ('00000000-0000-0000-0000-0000000000e1', '` + trust + `', '` + hos + `', '` + pat + `', 'ready_for_admission', '` + user + `');
`
	if _, err := m.DB.Exec(t.Context(), setup); err != nil {
		t.Fatalf("old shape: %v", err)
	}
	m.UpTo(t, 21)
	var status string
	var rev, history int
	if err := m.DB.QueryRow(t.Context(), `SELECT status, revision, (SELECT count(*) FROM episode_status_events) FROM episodes
		WHERE id = '00000000-0000-0000-0000-0000000000e0'`).Scan(&status, &rev, &history); err != nil {
		t.Fatal(err)
	}
	if status != "on_hold" || rev != 0 || history != 0 {
		t.Errorf("after: %s, revision %d, %d history rows", status, rev, history)
	}
	if _, err := m.DB.Exec(t.Context(), `UPDATE episodes SET status = 'cancelled', cancel_reason = 'other'
		WHERE id = '00000000-0000-0000-0000-0000000000e1'`); err != nil {
		t.Fatalf("a new status: %v", err)
	}
	if _, err := m.DB.Exec(t.Context(), `UPDATE episodes SET cancel_reason = 'bored' WHERE id = '00000000-0000-0000-0000-0000000000e1'`); err == nil {
		t.Error("a cancel reason off the list was stored")
	}
	m.DownTo(t, 20)
	if err := m.DB.QueryRow(t.Context(), `SELECT status FROM episodes WHERE id = '00000000-0000-0000-0000-0000000000e1'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "on_hold" {
		t.Errorf("down: %s", status)
	}
}

// Migration 00022 (S21): tasks, the worklists' rule and status messages. Existing episode
// messages keep their kind; a status message must name its status; Down removes it all.
func TestTasksWorklistsMigration(t *testing.T) {
	t.Parallel()
	m := apitest.NewMigrations(t, 21)
	const (
		trust, hos, user, pat, ep = "00000000-0000-0000-0000-0000000000a0", "00000000-0000-0000-0000-0000000000a1",
			"00000000-0000-0000-0000-0000000000c0", "00000000-0000-0000-0000-0000000000d0", "00000000-0000-0000-0000-0000000000e0"
	)
	setup := `
INSERT INTO orgs (id, name, code) VALUES ('` + trust + `', 'Trust A', 'MA');
INSERT INTO hospitals (id, org_id, name) VALUES ('` + hos + `', '` + trust + `', 'A1');
INSERT INTO users (id, name, email) VALUES ('` + user + `', 'Cara', 'cara@example.test');
INSERT INTO patients (id, org_id, first_name, last_name, date_of_birth, sex) VALUES ('` + pat + `', '` + trust + `', 'Sam', 'Smith', '1970-01-01', 'unknown');
INSERT INTO episodes (id, org_id, hospital_id, patient_id, status, created_by) VALUES ('` + ep + `', '` + trust + `', '` + hos + `', '` + pat + `', 'on_hold', '` + user + `');
INSERT INTO episode_messages (episode_id, kind, channel, created_at) VALUES ('` + ep + `', 'invite', 'sms', now());
`
	if _, err := m.DB.Exec(t.Context(), setup); err != nil {
		t.Fatalf("old shape: %v", err)
	}
	m.UpTo(t, 22)
	exec := func(sql string) error {
		_, err := m.DB.Exec(t.Context(), sql)
		return err
	}
	if err := exec(`INSERT INTO tasks (episode_id, title, team, created_by) VALUES ('` + ep + `', 'Book review', 'anaesthetist', '` + user + `')`); err != nil {
		t.Fatalf("a task: %v", err)
	}
	for name, bad := range map[string]string{
		"a team off the list":         `INSERT INTO tasks (episode_id, title, team, created_by) VALUES ('` + ep + `', 'x', 'surgeon', '` + user + `')`,
		"no creator and no rule":      `INSERT INTO tasks (episode_id, title, team) VALUES ('` + ep + `', 'x', 'nurse')`,
		"an empty title":              `INSERT INTO tasks (episode_id, title, team, created_by) VALUES ('` + ep + `', '', 'nurse', '` + user + `')`,
		"done with nobody":            `UPDATE tasks SET done_at = now()`,
		"a status message, no status": `INSERT INTO episode_messages (episode_id, kind, channel, created_at) VALUES ('` + ep + `', 'status', 'sms', now())`,
		"an invite with a status":     `INSERT INTO episode_messages (episode_id, kind, status, channel, created_at) VALUES ('` + ep + `', 'invite', 'cancelled', 'sms', now())`,
	} {
		if err := exec(bad); err == nil {
			t.Errorf("%s was stored", name)
		}
	}
	if err := exec(`INSERT INTO episode_messages (episode_id, kind, status, channel, created_at) VALUES ('` + ep + `', 'status', 'cancelled', 'email', now())`); err != nil {
		t.Errorf("a status message: %v", err)
	}
	var onHold, openTasks, review bool
	if err := m.DB.QueryRow(t.Context(), `SELECT in_worklist('on_hold', id, status, not_responding_at, planned_date, current_date, 14),
		in_worklist('open_tasks', id, status, not_responding_at, planned_date, current_date, 14),
		in_worklist('ready_for_review', id, status, not_responding_at, planned_date, current_date, 14) FROM episodes`).Scan(&onHold, &openTasks, &review); err != nil {
		t.Fatal(err)
	}
	if !onHold || !openTasks || review {
		t.Errorf("in_worklist: on hold %v, open tasks %v, ready for review %v", onHold, openTasks, review)
	}
	m.DownTo(t, 21)
	var n int
	if err := m.DB.QueryRow(t.Context(), `SELECT count(*) FROM episode_messages`).Scan(&n); err != nil || n != 1 {
		t.Errorf("down: %d messages (%v), want the invite's only", n, err)
	}
	if err := exec(`SELECT 1 FROM tasks`); err == nil {
		t.Error("down: tasks is still there")
	}
}

// 00023 (S22): archive, last_activity_at and the auto-archive jobs.
func TestArchiveMigration(t *testing.T) {
	t.Parallel()
	m := apitest.NewMigrations(t, 22)
	const (
		trust, hos, user, pat, ep, ep2 = "00000000-0000-0000-0000-0000000000a0", "00000000-0000-0000-0000-0000000000a1",
			"00000000-0000-0000-0000-0000000000c0", "00000000-0000-0000-0000-0000000000d0", "00000000-0000-0000-0000-0000000000e0",
			"00000000-0000-0000-0000-0000000000e1"
	)
	setup := `
INSERT INTO orgs (id, name, code) VALUES ('` + trust + `', 'Trust A', 'MA');
INSERT INTO hospitals (id, org_id, name) VALUES ('` + hos + `', '` + trust + `', 'A1');
INSERT INTO users (id, name, email) VALUES ('` + user + `', 'Cara', 'cara@example.test');
INSERT INTO patients (id, org_id, first_name, last_name, date_of_birth, sex) VALUES ('` + pat + `', '` + trust + `', 'Sam', 'Smith', '1970-01-01', 'unknown');
INSERT INTO episodes (id, org_id, hospital_id, patient_id, status, created_by, created_at) VALUES
    ('` + ep + `', '` + trust + `', '` + hos + `', '` + pat + `', 'on_hold', '` + user + `', '2026-01-01T10:00:00Z'),
    ('` + ep2 + `', '` + trust + `', '` + hos + `', '` + pat + `', 'on_hold', '` + user + `', '2026-01-01T10:00:00Z');
INSERT INTO episode_events (episode_id, kind, text, created_at) VALUES ('` + ep + `', 'event', 'Episode created', '2026-02-01T10:00:00Z');
INSERT INTO tasks (episode_id, title, team, created_by, created_at, done_by, done_at) VALUES
    ('` + ep + `', 'Book review', 'anaesthetist', '` + user + `', '2026-02-02T10:00:00Z', '` + user + `', '2026-03-03T10:00:00Z');
`
	if _, err := m.DB.Exec(t.Context(), setup); err != nil {
		t.Fatalf("old shape: %v", err)
	}
	m.UpTo(t, 23)
	exec := func(sql string) error {
		_, err := m.DB.Exec(t.Context(), sql)
		return err
	}
	activity := func(id string) time.Time {
		var at time.Time
		if err := m.DB.QueryRow(t.Context(), `SELECT last_activity_at FROM episodes WHERE id = $1`, id).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	// The newest write each episode already had: a task completed, or only its creation.
	if got, want := activity(ep), time.Date(2026, 3, 3, 10, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("last activity carried over as %s, want %s (the task's completion)", got, want)
	}
	if got, want := activity(ep2), time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("last activity of an untouched episode %s, want its creation %s", got, want)
	}
	// A write moves it forward: a General notes line, a task, a status change, a message.
	for name, write := range map[string]string{
		"a note":          `INSERT INTO episode_events (episode_id, kind, text) VALUES ('` + ep2 + `', 'comment', 'Hello')`,
		"a task":          `INSERT INTO tasks (episode_id, title, team, created_by) VALUES ('` + ep2 + `', 'x', 'nurse', '` + user + `')`,
		"a status change": `INSERT INTO episode_status_events (episode_id, move, from_status, to_status) VALUES ('` + ep2 + `', 'set', 'on_hold', 'not_ready')`,
		"a message":       `INSERT INTO episode_messages (episode_id, kind, channel, created_at) VALUES ('` + ep2 + `', 'invite', 'sms', now())`,
	} {
		if err := exec(`UPDATE episodes SET last_activity_at = '2026-01-01T10:00:00Z' WHERE id = '` + ep2 + `'`); err != nil {
			t.Fatal(err)
		}
		if err := exec(write); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := activity(ep2); time.Since(got) > time.Minute {
			t.Errorf("%s left the last activity at %s", name, got)
		}
	}
	if err := exec(`UPDATE episodes SET status = 'archived', archived_from = 'on_hold' WHERE id = '` + ep + `'`); err != nil {
		t.Errorf("archive: %v", err)
	}
	for name, bad := range map[string]string{
		"archived, from nothing":     `UPDATE episodes SET status = 'archived', archived_from = NULL WHERE id = '` + ep2 + `'`,
		"archived from archived":     `UPDATE episodes SET status = 'archived', archived_from = 'archived' WHERE id = '` + ep2 + `'`,
		"not archived, with a from":  `UPDATE episodes SET archived_from = 'on_hold' WHERE id = '` + ep2 + `'`,
		"an auto-archive, no place":  `INSERT INTO jobs (kind, run_at) VALUES ('auto_archive', now())`,
		"two auto-archives for one":  `INSERT INTO jobs (kind, hospital_id, run_at) VALUES ('auto_archive', '` + hos + `', now()), ('auto_archive', '` + hos + `', now())`,
		"an unknown move in history": `INSERT INTO episode_status_events (episode_id, move, from_status, to_status) VALUES ('` + ep2 + `', 'bury', 'on_hold', 'archived')`,
	} {
		if err := exec(bad); err == nil {
			t.Errorf("%s was stored", name)
		}
	}
	if err := exec(`INSERT INTO jobs (kind, hospital_id, run_at) VALUES ('auto_archive', '` + hos + `', now());
		INSERT INTO episode_status_events (episode_id, move, from_status, to_status, rule) VALUES ('` + ep + `', 'archive', 'on_hold', 'archived', 'Auto-archive: 6 months without activity')`); err != nil {
		t.Errorf("an auto-archive job and its event: %v", err)
	}
	// An archived episode is in no worklist, even with an open task.
	if err := exec(`UPDATE tasks SET done_by = NULL, done_at = NULL WHERE episode_id = '` + ep + `'`); err != nil {
		t.Fatal(err)
	}
	var openTasks, anaesthetic bool
	if err := m.DB.QueryRow(t.Context(), `SELECT in_worklist('open_tasks', id, status, not_responding_at, planned_date, current_date, 14),
		in_worklist('anaesthetic_review', id, status, not_responding_at, planned_date, current_date, 14) FROM episodes WHERE id = $1`, ep).Scan(&openTasks, &anaesthetic); err != nil {
		t.Fatal(err)
	}
	if openTasks || anaesthetic {
		t.Errorf("an archived episode is in a worklist: open tasks %v, anaesthetic review %v", openTasks, anaesthetic)
	}
	m.DownTo(t, 22)
	var status string
	if err := m.DB.QueryRow(t.Context(), `SELECT status FROM episodes WHERE id = $1`, ep).Scan(&status); err != nil || status != "on_hold" {
		t.Errorf("down: the archived episode is %q (%v), want on_hold, where it was archived from", status, err)
	}
	var n int
	if err := m.DB.QueryRow(t.Context(), `SELECT count(*) FROM jobs`).Scan(&n); err != nil || n != 0 {
		t.Errorf("down: %d jobs (%v), want the auto-archives gone", n, err)
	}
	if err := exec(`SELECT last_activity_at FROM episodes`); err == nil {
		t.Error("down: last_activity_at is still there")
	}
}

// Migration 00026 (S26): pre-filled rows move from revision 0 to 1 (so a stale tab's 0 is refused),
// without counting as the episode's activity; "started" is one generated column; the consents
// table keeps one answer per account and trust. Down puts the revisions back.
func TestPrefillConsentsMigration(t *testing.T) {
	t.Parallel()
	m := apitest.NewMigrations(t, 25)
	const (
		trust, hos, user, pat, acc = "00000000-0000-0000-0000-0000000000a0", "00000000-0000-0000-0000-0000000000a1",
			"00000000-0000-0000-0000-0000000000c0", "00000000-0000-0000-0000-0000000000d0", "00000000-0000-0000-0000-0000000000d1"
		q, v, ep, form = "00000000-0000-0000-0000-0000000000b0", "00000000-0000-0000-0000-0000000000b1",
			"00000000-0000-0000-0000-0000000000e0", "00000000-0000-0000-0000-0000000000f0"
		untouched, saved, typed = "00000000-0000-0000-0000-0000000000c1", "00000000-0000-0000-0000-0000000000c2", "00000000-0000-0000-0000-0000000000c3"
	)
	setup := `
INSERT INTO orgs (id, name, code) VALUES ('` + trust + `', 'Trust A', 'MA');
INSERT INTO hospitals (id, org_id, name) VALUES ('` + hos + `', '` + trust + `', 'A1');
INSERT INTO users (id, name, email) VALUES ('` + user + `', 'Cara', 'cara@example.test');
INSERT INTO patient_accounts (id, mobile, date_of_birth, first_name_key, last_name_key) VALUES ('` + acc + `', '+447700900001', '1970-01-01', 'sam', 'smith');
INSERT INTO patients (id, org_id, first_name, last_name, date_of_birth, sex, account_id) VALUES ('` + pat + `', '` + trust + `', 'Sam', 'Smith', '1970-01-01', 'unknown', '` + acc + `');
INSERT INTO questionnaires (id, org_id, name, description, created_by) VALUES ('` + q + `', '` + trust + `', 'HQ', '', '` + user + `');
INSERT INTO questionnaire_versions (id, questionnaire_id, version_no, status, updated_by) VALUES ('` + v + `', '` + q + `', 1, 'published', '` + user + `');
INSERT INTO chapters (id, version_id, position, name, updated_by) VALUES
  ('` + untouched + `', '` + v + `', 1, 'One', '` + user + `'), ('` + saved + `', '` + v + `', 2, 'Two', '` + user + `'), ('` + typed + `', '` + v + `', 3, 'Three', '` + user + `');
INSERT INTO episodes (id, org_id, hospital_id, patient_id, status, created_by) VALUES ('` + ep + `', '` + trust + `', '` + hos + `', '` + pat + `', 'hq_not_complete', '` + user + `');
INSERT INTO episode_forms (id, episode_id, version_id, kind) VALUES ('` + form + `', '` + ep + `', '` + v + `', 'hq');
INSERT INTO episode_answers (episode_form_id, chapter_id, actor, data, prefill, revision) VALUES
  ('` + form + `', '` + untouched + `', 'patient', '{"a":1}', '{"a":{"value":1}}', 0),
  ('` + form + `', '` + saved + `', 'patient', '{"a":2}', '{"a":{"value":1}}', 2),
  ('` + form + `', '` + typed + `', 'patient', '{"a":3}', NULL, 1);
UPDATE episodes SET last_activity_at = '2026-01-01T10:00:00Z' WHERE id = '` + ep + `';
`
	if _, err := m.DB.Exec(t.Context(), setup); err != nil {
		t.Fatalf("old shape: %v", err)
	}
	m.UpTo(t, 26)
	state := func(chapter string) (int, bool) {
		var rev int
		var started bool
		if err := m.DB.QueryRow(t.Context(), `SELECT revision, started FROM episode_answers WHERE chapter_id = $1`, chapter).Scan(&rev, &started); err != nil {
			t.Fatal(err)
		}
		return rev, started
	}
	for _, c := range []struct {
		chapter string
		rev     int
		started bool
	}{{untouched, 1, false}, {saved, 3, true}, {typed, 1, true}} {
		if rev, started := state(c.chapter); rev != c.rev || started != c.started {
			t.Errorf("%s: revision %d started %v, want %d %v", c.chapter, rev, started, c.rev, c.started)
		}
	}
	var activity time.Time
	if err := m.DB.QueryRow(t.Context(), `SELECT last_activity_at FROM episodes WHERE id = $1`, ep).Scan(&activity); err != nil {
		t.Fatal(err)
	}
	if !activity.Equal(time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("the migration moved the episode's last activity to %s", activity)
	}
	if _, err := m.DB.Exec(t.Context(), `UPDATE episode_answers SET prefill_choice = 'still_correct', prefill_choice_at = now() WHERE chapter_id = $1`, untouched); err != nil {
		t.Fatal(err)
	}
	if _, started := state(untouched); !started {
		t.Error("a card answered isn't started")
	}
	if _, err := m.DB.Exec(t.Context(), `INSERT INTO patient_prefill_consents (account_id, org_id, agreed) VALUES ($1, $2, true)`, acc, trust); err != nil {
		t.Fatalf("a consent: %v", err)
	}
	if _, err := m.DB.Exec(t.Context(), `INSERT INTO patient_prefill_consents (account_id, org_id, agreed) VALUES ($1, $2, false)`, acc, trust); err == nil {
		t.Error("a second answer for the same trust was stored")
	}
	if _, err := m.DB.Exec(t.Context(), `UPDATE patients SET account_id = NULL; DELETE FROM patient_accounts`); err != nil {
		t.Errorf("closing the account: %v", err)
	}
	m.DownTo(t, 25)
	if rev, _ := func() (int, bool) {
		var rev int
		if err := m.DB.QueryRow(t.Context(), `SELECT revision FROM episode_answers WHERE chapter_id = $1`, saved).Scan(&rev); err != nil {
			t.Fatal(err)
		}
		return rev, false
	}(); rev != 2 {
		t.Errorf("down: revision %d", rev)
	}
}

// Migration 00027 (S27, Rahul 24 Oct): another trust's answers are copied without asking, so the
// trusts' crossTrustPrefill setting and the patients' consents (S26) go; answers already copied
// stay. The opening card gains "Start fresh" (prefill_choice start_fresh). Down puts the consents
// table back, empty, and turns a Start fresh into Check each answer (the old choices).
func TestPrefillWithoutAskingMigration(t *testing.T) {
	t.Parallel()
	m := apitest.NewMigrations(t, 26)
	const (
		trust, hos, user, pat, acc = "00000000-0000-0000-0000-0000000000a0", "00000000-0000-0000-0000-0000000000a1",
			"00000000-0000-0000-0000-0000000000c0", "00000000-0000-0000-0000-0000000000d0", "00000000-0000-0000-0000-0000000000d1"
		q, v, ep, form, set = "00000000-0000-0000-0000-0000000000b0", "00000000-0000-0000-0000-0000000000b1",
			"00000000-0000-0000-0000-0000000000e0", "00000000-0000-0000-0000-0000000000f0", "00000000-0000-0000-0000-0000000000c1"
	)
	setup := `
INSERT INTO orgs (id, name, code, settings) VALUES ('` + trust + `', 'Trust A', 'MA', '{"crossTrustPrefill": true, "retentionYears": 10}');
INSERT INTO hospitals (id, org_id, name, settings) VALUES ('` + hos + `', '` + trust + `', 'A1', '{"crossTrustPrefill": false, "contact.phone": "0100"}');
INSERT INTO users (id, name, email) VALUES ('` + user + `', 'Cara', 'cara@example.test');
INSERT INTO patient_accounts (id, mobile, date_of_birth, first_name_key, last_name_key) VALUES ('` + acc + `', '+447700900001', '1970-01-01', 'sam', 'smith');
INSERT INTO patients (id, org_id, first_name, last_name, date_of_birth, sex, account_id) VALUES ('` + pat + `', '` + trust + `', 'Sam', 'Smith', '1970-01-01', 'unknown', '` + acc + `');
INSERT INTO questionnaires (id, org_id, name, description, created_by) VALUES ('` + q + `', '` + trust + `', 'HQ', '', '` + user + `');
INSERT INTO questionnaire_versions (id, questionnaire_id, version_no, status, updated_by) VALUES ('` + v + `', '` + q + `', 1, 'published', '` + user + `');
INSERT INTO chapters (id, version_id, position, name, updated_by) VALUES ('` + set + `', '` + v + `', 1, 'One', '` + user + `');
INSERT INTO episodes (id, org_id, hospital_id, patient_id, status, created_by) VALUES ('` + ep + `', '` + trust + `', '` + hos + `', '` + pat + `', 'hq_not_complete', '` + user + `');
INSERT INTO episode_forms (id, episode_id, version_id, kind) VALUES ('` + form + `', '` + ep + `', '` + v + `', 'hq');
INSERT INTO episode_answers (episode_form_id, chapter_id, actor, data, prefill, revision) VALUES
  ('` + form + `', '` + set + `', 'patient', '{"a":1}', '{"a":{"value":1,"otherTrust":true}}', 1);
INSERT INTO patient_prefill_consents (account_id, org_id, agreed, episode_id) VALUES ('` + acc + `', '` + trust + `', true, '` + ep + `');
`
	if _, err := m.DB.Exec(t.Context(), setup); err != nil {
		t.Fatalf("old shape: %v", err)
	}
	m.UpTo(t, 27)
	var orgSettings, hospSettings, answers string
	if err := m.DB.QueryRow(t.Context(), `SELECT o.settings::text, h.settings::text FROM orgs o JOIN hospitals h ON h.org_id = o.id`).Scan(&orgSettings, &hospSettings); err != nil {
		t.Fatal(err)
	}
	if orgSettings != `{"retentionYears": 10}` || hospSettings != `{"contact.phone": "0100"}` {
		t.Errorf("settings: trust %s, hospital %s; want crossTrustPrefill gone and the rest kept", orgSettings, hospSettings)
	}
	var consents bool
	if err := m.DB.QueryRow(t.Context(), `SELECT to_regclass('patient_prefill_consents') IS NOT NULL`).Scan(&consents); err != nil || consents {
		t.Errorf("patient_prefill_consents still there: %v %v", consents, err)
	}
	if err := m.DB.QueryRow(t.Context(), `SELECT data::text FROM episode_answers WHERE chapter_id = $1`, set).Scan(&answers); err != nil || answers != `{"a": 1}` {
		t.Errorf("copied answers %s %v, want kept", answers, err)
	}
	// Start fresh is a choice now; anything else still isn't.
	if _, err := m.DB.Exec(t.Context(), `UPDATE episode_answers SET prefill_choice = 'start_fresh', prefill_choice_at = now() WHERE chapter_id = $1`, set); err != nil {
		t.Errorf("start_fresh refused: %v", err)
	}
	if _, err := m.DB.Exec(t.Context(), `UPDATE episode_answers SET prefill_choice = 'maybe' WHERE chapter_id = $1`, set); err == nil {
		t.Error("an unknown choice was stored")
	}
	m.DownTo(t, 26)
	var choice string
	if err := m.DB.QueryRow(t.Context(), `SELECT prefill_choice FROM episode_answers WHERE chapter_id = $1`, set).Scan(&choice); err != nil || choice != "check_each" {
		t.Errorf("down: choice %q %v, want check_each", choice, err)
	}
	if _, err := m.DB.Exec(t.Context(), `INSERT INTO patient_prefill_consents (account_id, org_id, agreed) VALUES ($1, $2, true)`, acc, trust); err != nil {
		t.Errorf("down: the consents table isn't back: %v", err)
	}
}

// S47: an assessment is a platform questionnaire (no trust, no author); a trust's keeps both. An
// episode has at most one of each assessment. Rolled back, the assessments and their forms go.
func TestAssessmentsMigration(t *testing.T) {
	t.Parallel()
	m := apitest.NewMigrations(t, 38)
	const setup = `
INSERT INTO orgs (id, name, code) VALUES ('00000000-0000-0000-0000-00000000000a', 'Trust', 'MIG');
INSERT INTO hospitals (id, org_id, name) VALUES ('00000000-0000-0000-0000-00000000000b', '00000000-0000-0000-0000-00000000000a', 'Hospital');
INSERT INTO users (id, name, email) VALUES ('00000000-0000-0000-0000-00000000000c', 'Cara', 'cara@example.test');
INSERT INTO questionnaires (id, assessment, name, description)
VALUES ('00000000-0000-0000-0000-00000000000d', 'stopbang', 'STOP-Bang', '');
INSERT INTO questionnaire_versions (id, questionnaire_id, version_no, status)
VALUES ('00000000-0000-0000-0000-00000000000e', '00000000-0000-0000-0000-00000000000d', 1, 'published');
INSERT INTO chapters (id, version_id, position, name, audience)
VALUES ('00000000-0000-0000-0000-00000000000f', '00000000-0000-0000-0000-00000000000e', 1, 'STOP-Bang', 'clinician');
INSERT INTO patients (id, org_id, first_name, last_name, date_of_birth, sex)
VALUES ('00000000-0000-0000-0000-000000000011', '00000000-0000-0000-0000-00000000000a', 'Sam', 'Smith', '1970-01-01', 'male');
INSERT INTO episodes (id, org_id, hospital_id, patient_id, created_by)
VALUES ('00000000-0000-0000-0000-000000000012', '00000000-0000-0000-0000-00000000000a', '00000000-0000-0000-0000-00000000000b',
        '00000000-0000-0000-0000-000000000011', '00000000-0000-0000-0000-00000000000c');
INSERT INTO episode_forms (id, episode_id, version_id, kind, assessment)
VALUES ('00000000-0000-0000-0000-000000000013', '00000000-0000-0000-0000-000000000012', '00000000-0000-0000-0000-00000000000e', 'assessment', 'stopbang');
INSERT INTO episode_answers (episode_form_id, chapter_id, actor, data, sources)
VALUES ('00000000-0000-0000-0000-000000000013', '00000000-0000-0000-0000-00000000000f', 'clinician', '{"stopbang_neck": "o_no"}', '{"stopbang_neck": "clinician"}');
`
	if _, err := m.DB.Exec(t.Context(), setup); err != nil {
		t.Fatalf("setup: %v", err)
	}
	refused := map[string]string{
		"a trust's questionnaire with no author": `INSERT INTO questionnaires (org_id, name, description)
			VALUES ('00000000-0000-0000-0000-00000000000a', 'HQ', '')`,
		"an assessment that's a trust's": `INSERT INTO questionnaires (org_id, assessment, name, description, created_by)
			VALUES ('00000000-0000-0000-0000-00000000000a', 'dasi', 'DASI', '', '00000000-0000-0000-0000-00000000000c')`,
		"an assessment twice": `INSERT INTO questionnaires (assessment, name, description) VALUES ('stopbang', 'Again', '')`,
		"an assessment form that doesn't say which": `INSERT INTO episode_forms (episode_id, version_id, kind)
			VALUES ('00000000-0000-0000-0000-000000000012', '00000000-0000-0000-0000-00000000000e', 'assessment')`,
		"one assessment twice on an episode": `INSERT INTO episode_forms (episode_id, version_id, kind, assessment)
			VALUES ('00000000-0000-0000-0000-000000000012', '00000000-0000-0000-0000-00000000000e', 'assessment', 'stopbang')`,
		"sources that aren't an object": `UPDATE episode_answers SET sources = '[]'`,
	}
	for name, sql := range refused {
		t.Run("refused: "+name, func(t *testing.T) {
			if _, err := m.DB.Exec(t.Context(), sql); err == nil {
				t.Error("the database allowed it")
			}
		})
	}
	t.Run("it rolls back, without the assessments, and forward again", func(t *testing.T) {
		m.DownTo(t, 37)
		var n int
		if err := m.DB.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM questionnaires) + (SELECT count(*) FROM episode_forms)
			+ (SELECT count(*) FROM episode_answers)`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("%d rows left", n)
		}
		m.Up(t)
	})
}

// Migration 00044 (S55, test report 1; Rahul, 21 Nov): the sign-off block is gone from the block
// list, so it's taken out of every saved template, keeping the other blocks, their order and
// options; each changed template's revision goes up (a page open on it gets "stale"). One left
// with no blocks is retired. Templates without it are left alone. Down can't put it back.
func TestRemoveSignOffMigration(t *testing.T) {
	t.Parallel()
	m := apitest.NewMigrations(t, 43)
	const setup = `
INSERT INTO orgs (id, name, code) VALUES ('00000000-0000-0000-0000-00000000000a', 'Trust', 'MIG');
INSERT INTO document_templates (id, org_id, name, blocks, revision) VALUES
  ('00000000-0000-0000-0000-0000000000f1', NULL, 'Full POA', '[{"kind":"header"},{"kind":"signOff"}]', 1),
  ('00000000-0000-0000-0000-0000000000f2', '00000000-0000-0000-0000-00000000000a', 'Letter',
   '[{"kind":"signOff"},{"kind":"patientDetails","fields":["name","age"]},{"kind":"questionSet","answers":"both","set":"A"}]', 3),
  ('00000000-0000-0000-0000-0000000000f3', '00000000-0000-0000-0000-00000000000a', 'Only a sign-off', '[{"kind":"signOff"}]', 2),
  ('00000000-0000-0000-0000-0000000000f4', '00000000-0000-0000-0000-00000000000a', 'No sign-off', '[{"kind":"tasks"}]', 5);
`
	if _, err := m.DB.Exec(t.Context(), setup); err != nil {
		t.Fatalf("setup: %v", err)
	}
	type row struct {
		blocks   string
		revision int
		retired  bool
	}
	read := func(t *testing.T) map[string]row {
		t.Helper()
		rows, err := m.DB.Query(t.Context(), `SELECT name, blocks::text, revision, retired FROM document_templates`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		out := map[string]row{}
		for rows.Next() {
			var name string
			var r row
			if err := rows.Scan(&name, &r.blocks, &r.revision, &r.retired); err != nil {
				t.Fatal(err)
			}
			out[name] = r
		}
		return out
	}
	m.UpTo(t, 44)
	want := map[string]row{
		"Full POA":        {`[{"kind": "header"}]`, 2, false},
		"Letter":          {`[{"kind": "patientDetails", "fields": ["name", "age"]}, {"set": "A", "kind": "questionSet", "answers": "both"}]`, 4, false},
		"Only a sign-off": {`[]`, 3, true},
		"No sign-off":     {`[{"kind": "tasks"}]`, 5, false},
	}
	if got := read(t); !maps.Equal(got, want) {
		t.Errorf("after:\n got %v\nwant %v", got, want)
	}
	m.DownTo(t, 43)
	if got := read(t); !maps.Equal(got, want) {
		t.Errorf("down changed the templates: %v", got)
	}
}

// Migration 00045 (S55 verification 1, V-2): Preopsis's default document is marked, not found by
// the name "Full POA" (a platform admin may rename it). The migration marks Preopsis's "Full POA";
// only one template is ever marked, and only one of Preopsis's. Down removes the mark.
func TestPlatformDefaultMigration(t *testing.T) {
	t.Parallel()
	m := apitest.NewMigrations(t, 44)
	const setup = `
INSERT INTO orgs (id, name, code) VALUES ('00000000-0000-0000-0000-00000000000a', 'Trust', 'MIG');
INSERT INTO document_templates (id, org_id, name, blocks) VALUES
  ('00000000-0000-0000-0000-0000000000f1', NULL, 'Full POA', '[{"kind":"header"}]'),
  ('00000000-0000-0000-0000-0000000000f2', NULL, 'GP letter', '[{"kind":"header"}]'),
  ('00000000-0000-0000-0000-0000000000f3', '00000000-0000-0000-0000-00000000000a', 'Full POA', '[{"kind":"header"}]');
`
	if _, err := m.DB.Exec(t.Context(), setup); err != nil {
		t.Fatalf("setup: %v", err)
	}
	m.UpTo(t, 45)
	var marked []string
	rows, err := m.DB.Query(t.Context(), `SELECT id::text FROM document_templates WHERE platform_default ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		marked = append(marked, id)
	}
	rows.Close()
	if !slices.Equal(marked, []string{"00000000-0000-0000-0000-0000000000f1"}) {
		t.Errorf("marked %v, want Preopsis's Full POA only", marked)
	}
	refused := map[string]string{
		"a second default": `UPDATE document_templates SET platform_default = true WHERE id = '00000000-0000-0000-0000-0000000000f2'`,
		"a trust's":        `UPDATE document_templates SET platform_default = true WHERE id = '00000000-0000-0000-0000-0000000000f3'`,
	}
	for name, sql := range refused {
		if _, err := m.DB.Exec(t.Context(), sql); err == nil {
			t.Errorf("refused: %s was allowed", name)
		}
	}
	m.DownTo(t, 44)
	if _, err := m.DB.Exec(t.Context(), `SELECT platform_default FROM document_templates`); err == nil {
		t.Error("down: the column is still there")
	}
}

// Migration 00050 (S60): each procedure with a PROMs plan gets a care pathway of its own, named
// after it, and points at it; every plan line becomes a form step, and each episode's copy of the
// plan becomes its copy of the steps. S58's after-discharge forms keep their dates under the
// 'discharge' anchor, and S57's baselines stay baselines.
func TestPathwaysMigration(t *testing.T) {
	t.Parallel()
	m := apitest.NewMigrations(t, 49)
	const setup = `
INSERT INTO orgs (id, name, code) VALUES ('00000000-0000-0000-0000-00000000000a', 'Trust', 'MIG');
INSERT INTO hospitals (id, org_id, name) VALUES ('00000000-0000-0000-0000-00000000000b', '00000000-0000-0000-0000-00000000000a', 'Hospital');
INSERT INTO users (id, name, email) VALUES ('00000000-0000-0000-0000-00000000000c', 'Cara', 'cara@example.test');
INSERT INTO questionnaires (id, org_id, name, description, created_by)
VALUES ('00000000-0000-0000-0000-00000000000d', '00000000-0000-0000-0000-00000000000a', 'HQ', '', '00000000-0000-0000-0000-00000000000c');
INSERT INTO questionnaire_versions (id, questionnaire_id, version_no, status, updated_by)
VALUES ('00000000-0000-0000-0000-00000000000e', '00000000-0000-0000-0000-00000000000d', 1, 'published', '00000000-0000-0000-0000-00000000000c');
INSERT INTO patients (id, org_id, first_name, last_name, date_of_birth, sex)
VALUES ('00000000-0000-0000-0000-000000000011', '00000000-0000-0000-0000-00000000000a', 'Sam', 'Smith', '1970-01-01', 'unknown');
INSERT INTO procedures (id, org_id, name, proms_plan, proms_with_hq) VALUES
  ('00000000-0000-0000-0000-000000000021', '00000000-0000-0000-0000-00000000000a', 'Total hip replacement',
   '[{"at":"baseline","instrument":"eq5d5l"},{"at":"after_discharge","days":180,"window":28,"instrument":"oxfordhip"}]', false),
  ('00000000-0000-0000-0000-000000000022', '00000000-0000-0000-0000-00000000000a', 'Knee arthroscopy', '[]', true);
INSERT INTO episodes (id, org_id, hospital_id, patient_id, status, procedure_id, discharged_at, proms_plan, created_by)
VALUES ('00000000-0000-0000-0000-000000000031', '00000000-0000-0000-0000-00000000000a', '00000000-0000-0000-0000-00000000000b',
        '00000000-0000-0000-0000-000000000011', 'discharged',
        '00000000-0000-0000-0000-000000000021', '2026-01-01',
        '[{"at":"baseline","instrument":"eq5d5l"},{"at":"after_discharge","days":180,"window":28,"instrument":"oxfordhip","notAllowed":true}]',
        '00000000-0000-0000-0000-00000000000c');
INSERT INTO episode_forms (id, episode_id, version_id, kind, proms, proms_at, proms_days, due_at, closes_at, status)
VALUES ('00000000-0000-0000-0000-000000000041', '00000000-0000-0000-0000-000000000031', '00000000-0000-0000-0000-00000000000e',
        'proms', 'oxfordhip', 'after_discharge', 180, '2026-06-30 09:00+00', '2026-07-28 00:00+00', 'open');
INSERT INTO jobs (kind, episode_id, run_at) VALUES ('proms_followup', '00000000-0000-0000-0000-000000000031', now());
`
	if _, err := m.DB.Exec(t.Context(), setup); err != nil {
		t.Fatalf("setup: %v", err)
	}
	m.UpTo(t, 50)

	t.Run("the procedure with a plan has its own pathway; the one without has none", func(t *testing.T) {
		var name, steps string
		var withHQ bool
		if err := m.DB.QueryRow(t.Context(), `SELECT w.name, w.steps::text, w.proms_with_hq FROM procedures p
			JOIN pathways w ON w.id = p.pathway_id WHERE p.id = '00000000-0000-0000-0000-000000000021'`).Scan(&name, &steps, &withHQ); err != nil {
			t.Fatalf("the hip pathway: %v", err)
		}
		if name != "Total hip replacement" || withHQ {
			t.Errorf("pathway %q, with the HQ %v", name, withHQ)
		}
		for _, want := range []string{`"kind": "form"`, `"anchor": "baseline"`, `"anchor": "discharge"`, `"days": 180`, `"window": 28`} {
			if !strings.Contains(steps, want) {
				t.Errorf("steps = %s, want %s in them", steps, want)
			}
		}
		var n int
		if err := m.DB.QueryRow(t.Context(), `SELECT count(*) FROM procedures WHERE id = '00000000-0000-0000-0000-000000000022' AND pathway_id IS NULL`).Scan(&n); err != nil || n != 1 {
			t.Errorf("the procedure with no plan has a pathway (%d, %v)", n, err)
		}
	})

	t.Run("the episode's plan becomes its steps, keeping notAllowed", func(t *testing.T) {
		var steps string
		if err := m.DB.QueryRow(t.Context(), `SELECT pathway::text FROM episodes WHERE id = '00000000-0000-0000-0000-000000000031'`).Scan(&steps); err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{`"anchor": "baseline"`, `"anchor": "discharge"`, `"notAllowed": true`} {
			if !strings.Contains(steps, want) {
				t.Errorf("steps = %s, want %s in them", steps, want)
			}
		}
	})

	t.Run("a follow-up form keeps its dates under the discharge anchor, and the job is renamed", func(t *testing.T) {
		var anchor string
		var days int
		if err := m.DB.QueryRow(t.Context(), `SELECT proms_at, proms_days FROM episode_forms
			WHERE id = '00000000-0000-0000-0000-000000000041'`).Scan(&anchor, &days); err != nil {
			t.Fatal(err)
		}
		if anchor != "discharge" || days != 180 {
			t.Errorf("form at %q, %d days", anchor, days)
		}
		var n int
		if err := m.DB.QueryRow(t.Context(), `SELECT count(*) FROM jobs WHERE kind = 'pathway'`).Scan(&n); err != nil || n != 1 {
			t.Errorf("%d pathway jobs (%v)", n, err)
		}
	})

	t.Run("a step before its anchor is allowed, and the worklist still reads the discharge anchor", func(t *testing.T) {
		if _, err := m.DB.Exec(t.Context(), `UPDATE episode_forms SET proms_at = 'operation', proms_days = -14
			WHERE id = '00000000-0000-0000-0000-000000000041'`); err != nil {
			t.Errorf("a negative offset was refused: %v", err)
		}
		var in bool
		if err := m.DB.QueryRow(t.Context(), `SELECT in_worklist('proms_followup', '00000000-0000-0000-0000-000000000031',
			'discharged', NULL, NULL, current_date, 7)`).Scan(&in); err != nil {
			t.Fatal(err)
		}
		if in {
			t.Error("a questionnaire before the operation is on the PROMs follow-up worklist")
		}
		if _, err := m.DB.Exec(t.Context(), `UPDATE episode_forms SET proms_at = 'discharge', proms_days = 180
			WHERE id = '00000000-0000-0000-0000-000000000041'`); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("down puts the plan back on the procedure and the episode", func(t *testing.T) {
		m.DownTo(t, 49)
		var plan string
		var withHQ bool
		if err := m.DB.QueryRow(t.Context(), `SELECT proms_plan::text, proms_with_hq FROM procedures
			WHERE id = '00000000-0000-0000-0000-000000000021'`).Scan(&plan, &withHQ); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(plan, `"at": "after_discharge"`) || withHQ {
			t.Errorf("plan after down = %s (with the HQ %v)", plan, withHQ)
		}
		var anchor string
		if err := m.DB.QueryRow(t.Context(), `SELECT proms_at FROM episode_forms
			WHERE id = '00000000-0000-0000-0000-000000000041'`).Scan(&anchor); err != nil || anchor != "after_discharge" {
			t.Errorf("the form's time point after down = %q (%v)", anchor, err)
		}
		m.UpTo(t, 50)
	})
}

// Migration 00051 (S61): the step messages table, the pathway kind on episode_messages, and the
// amber flag a pathway step raises — one per step, whatever its name, and never twice.
func TestPathwayMessagesMigration(t *testing.T) {
	t.Parallel()
	m := apitest.NewMigrations(t, 50)
	const setup = `
INSERT INTO orgs (id, name, code) VALUES ('00000000-0000-0000-0000-00000000005a', 'Trust', 'M51');
INSERT INTO hospitals (id, org_id, name) VALUES ('00000000-0000-0000-0000-00000000005b', '00000000-0000-0000-0000-00000000005a', 'Hospital');
INSERT INTO users (id, name, email) VALUES ('00000000-0000-0000-0000-00000000005c', 'Cara', 'cara51@example.test');
INSERT INTO patients (id, org_id, first_name, last_name, date_of_birth, sex)
VALUES ('00000000-0000-0000-0000-00000000005d', '00000000-0000-0000-0000-00000000005a', 'Sam', 'Smith', '1970-01-01', 'unknown');
INSERT INTO episodes (id, org_id, hospital_id, patient_id, status, created_by)
VALUES ('00000000-0000-0000-0000-00000000005e', '00000000-0000-0000-0000-00000000005a', '00000000-0000-0000-0000-00000000005b',
        '00000000-0000-0000-0000-00000000005d', 'hq_not_complete', '00000000-0000-0000-0000-00000000005c');
INSERT INTO episode_flags (episode_id, name, rule) VALUES ('00000000-0000-0000-0000-00000000005e', 'Anaesthetic review', 'r1');
`
	if _, err := m.DB.Exec(t.Context(), setup); err != nil {
		t.Fatalf("setup: %v", err)
	}
	m.UpTo(t, 51)
	const episode = "'00000000-0000-0000-0000-00000000005e'"
	const step = "'00000000-0000-0000-0000-00000000005f'"

	t.Run("a step's message is claimed once", func(t *testing.T) {
		if _, err := m.DB.Exec(t.Context(), `INSERT INTO episode_step_messages (episode_id, step) VALUES (`+episode+`, `+step+`)`); err != nil {
			t.Fatal(err)
		}
		var n int64
		tag, err := m.DB.Exec(t.Context(), `INSERT INTO episode_step_messages (episode_id, step) VALUES (`+episode+`, `+step+`)
			ON CONFLICT DO NOTHING`)
		if err != nil {
			t.Fatal(err)
		}
		if n = tag.RowsAffected(); n != 0 {
			t.Errorf("the second claim wrote %d rows", n)
		}
	})

	t.Run("a pathway message can be recorded", func(t *testing.T) {
		if _, err := m.DB.Exec(t.Context(), `INSERT INTO episode_messages (episode_id, kind, channel, created_at)
			VALUES (`+episode+`, 'pathway', 'sms', now())`); err != nil {
			t.Fatalf("a pathway message: %v", err)
		}
		if _, err := m.DB.Exec(t.Context(), `INSERT INTO episode_messages (episode_id, kind, channel, created_at)
			VALUES (`+episode+`, 'nonsense', 'sms', now())`); err == nil {
			t.Error("an unknown kind was allowed")
		}
	})

	t.Run("a step's flag is raised once, cleared or not", func(t *testing.T) {
		if _, err := m.DB.Exec(t.Context(), `INSERT INTO episode_flags (episode_id, name, pathway_step)
			VALUES (`+episode+`, 'Not answered: EQ-5D-5L', `+step+`)`); err != nil {
			t.Fatal(err)
		}
		// Cleared, and the step still can't raise another.
		if _, err := m.DB.Exec(t.Context(), `UPDATE episode_flags SET cleared_by = '00000000-0000-0000-0000-00000000005c',
			cleared_at = now(), cleared_reason = 'rung' WHERE pathway_step = `+step); err != nil {
			t.Fatal(err)
		}
		tag, err := m.DB.Exec(t.Context(), `INSERT INTO episode_flags (episode_id, name, pathway_step)
			VALUES (`+episode+`, 'Not answered: EQ-5D-5L', `+step+`) ON CONFLICT DO NOTHING`)
		if err != nil {
			t.Fatal(err)
		}
		if tag.RowsAffected() != 0 {
			t.Error("the step raised a second flag")
		}
		// A flag is a rule's or a step's, never both and never neither.
		for name, sql := range map[string]string{
			"both":    `INSERT INTO episode_flags (episode_id, name, rule, pathway_step) VALUES (` + episode + `, 'x', 'r', gen_random_uuid())`,
			"neither": `INSERT INTO episode_flags (episode_id, name) VALUES (` + episode + `, 'x')`,
		} {
			if _, err := m.DB.Exec(t.Context(), sql); err == nil {
				t.Errorf("a flag with %s was allowed", name)
			}
		}
	})

	t.Run("down takes the step's flags and messages away, keeping the rules'", func(t *testing.T) {
		m.DownTo(t, 50)
		var names []string
		rows, err := m.DB.Query(t.Context(), `SELECT name FROM episode_flags WHERE episode_id = `+episode)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			names = append(names, s)
		}
		rows.Close()
		if !slices.Equal(names, []string{"Anaesthetic review"}) {
			t.Errorf("flags after down = %v, want the rule's only", names)
		}
		if _, err := m.DB.Exec(t.Context(), `SELECT 1 FROM episode_step_messages`); err == nil {
			t.Error("down: the table is still there")
		}
		m.UpTo(t, 51)
	})
}

// Migration 00056 (S73): the readings a clinician saved together are grouped into an entry. Rows
// already saved one by one each become an entry of their own — except that **a correction belongs
// to the entry of the reading it corrects**, which is the rule the live code keeps
// (TestCorrectionKeepsItsEntry), so a value corrected before S73 stays in the column of its
// correction instead of being read as a reading entered in error (verification 2, F-2).
func TestObservationEntriesMigration(t *testing.T) {
	t.Parallel()
	m := apitest.NewMigrations(t, 55)
	const setup = `
INSERT INTO orgs (id, name, code) VALUES ('00000000-0000-0000-0000-00000000006a', 'Trust', 'M56');
INSERT INTO hospitals (id, org_id, name) VALUES ('00000000-0000-0000-0000-00000000006b', '00000000-0000-0000-0000-00000000006a', 'Hospital');
INSERT INTO users (id, name, email) VALUES ('00000000-0000-0000-0000-00000000006c', 'Cara', 'cara56@example.test');
INSERT INTO patients (id, org_id, first_name, last_name, date_of_birth, sex)
VALUES ('00000000-0000-0000-0000-00000000006d', '00000000-0000-0000-0000-00000000006a', 'Sam', 'Smith', '1970-01-01', 'unknown');
INSERT INTO episodes (id, org_id, hospital_id, patient_id, status, created_by)
VALUES ('00000000-0000-0000-0000-00000000006e', '00000000-0000-0000-0000-00000000006a', '00000000-0000-0000-0000-00000000006b',
        '00000000-0000-0000-0000-00000000006d', 'hq_not_complete', '00000000-0000-0000-0000-00000000006c');
-- A height on its own.
INSERT INTO observations (id, episode_id, kind, value, unit, taken_at, entered_by)
VALUES ('00000000-0000-0000-0000-000000000061', '00000000-0000-0000-0000-00000000006e', 'height', 170, 'cm', '2026-12-01T09:00:00Z', '00000000-0000-0000-0000-00000000006c');
-- A weight, corrected, and the correction corrected again.
INSERT INTO observations (id, episode_id, kind, value, unit, taken_at, entered_by)
VALUES ('00000000-0000-0000-0000-000000000062', '00000000-0000-0000-0000-00000000006e', 'weight', 60, 'kg', '2026-12-01T09:05:00Z', '00000000-0000-0000-0000-00000000006c');
INSERT INTO observations (id, episode_id, kind, value, unit, taken_at, entered_by, corrects, reason)
VALUES ('00000000-0000-0000-0000-000000000063', '00000000-0000-0000-0000-00000000006e', 'weight', 55, 'kg', '2026-12-01T09:05:00Z', '00000000-0000-0000-0000-00000000006c',
        '00000000-0000-0000-0000-000000000062', 'Made-up: weighed in outdoor clothes');
UPDATE observations SET superseded_by = '00000000-0000-0000-0000-000000000063' WHERE id = '00000000-0000-0000-0000-000000000062';
INSERT INTO observations (id, episode_id, kind, value, unit, taken_at, entered_by, corrects, reason)
VALUES ('00000000-0000-0000-0000-000000000064', '00000000-0000-0000-0000-00000000006e', 'weight', 56, 'kg', '2026-12-01T09:05:00Z', '00000000-0000-0000-0000-00000000006c',
        '00000000-0000-0000-0000-000000000063', 'Made-up: read the scale again');
UPDATE observations SET superseded_by = '00000000-0000-0000-0000-000000000064' WHERE id = '00000000-0000-0000-0000-000000000063';
-- One entered in error, which the no-edit trigger would refuse to change.
INSERT INTO observations (id, episode_id, kind, value, unit, taken_at, entered_by, error_by, error_at, error_reason)
VALUES ('00000000-0000-0000-0000-000000000065', '00000000-0000-0000-0000-00000000006e', 'heartRate', 72, 'bpm', '2026-12-01T09:10:00Z', '00000000-0000-0000-0000-00000000006c',
        '00000000-0000-0000-0000-00000000006c', '2026-12-01T10:00:00Z', 'Made-up: another patient''s reading');
`
	if _, err := m.DB.Exec(t.Context(), setup); err != nil {
		t.Fatalf("setup: %v", err)
	}
	m.UpTo(t, 56)

	const id = "00000000-0000-0000-0000-0000000000"
	// Each reading's entry: its own id, except the two corrections, which take the weight's.
	want := map[string]string{
		id + "61": id + "61", // the height, alone
		id + "62": id + "62", // the weight
		id + "63": id + "62", // its correction, in the weight's own entry
		id + "64": id + "62", // the correction of the correction, the same entry
		id + "65": id + "65", // the one entered in error, alone
	}
	rows, err := m.DB.Query(t.Context(), `SELECT id::text, entry_id::text FROM observations ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for rows.Next() {
		var obs, entry string
		if err := rows.Scan(&obs, &entry); err != nil {
			t.Fatal(err)
		}
		got[obs] = entry
	}
	rows.Close()
	if !maps.Equal(got, want) {
		t.Errorf("entries = %v,\nwant %v", got, want)
	}

	t.Run("down takes the column away", func(t *testing.T) {
		m.DownTo(t, 55)
		if _, err := m.DB.Exec(t.Context(), `SELECT entry_id FROM observations`); err == nil {
			t.Error("down: entry_id is still there")
		}
		m.UpTo(t, 56)
	})
}

// A trust's own clinical record boxes (migration 00057, session S74) widens what a value may be: a
// number below 0 and with no unit, a choice (the option's id with the words it had), and a calendar
// date. The migration is run over rows saved before it (S73 verification 2's lesson): every one of
// them must still be valid, and the no-edit trigger must know about the two new columns.
func TestRecordBoxesMigration(t *testing.T) {
	t.Parallel()
	m := apitest.NewMigrations(t, 56)
	const setup = `
INSERT INTO orgs (id, name, code) VALUES ('00000000-0000-0000-0000-00000000007a', 'Trust', 'M57');
INSERT INTO hospitals (id, org_id, name) VALUES ('00000000-0000-0000-0000-00000000007b', '00000000-0000-0000-0000-00000000007a', 'Hospital');
INSERT INTO users (id, name, email) VALUES ('00000000-0000-0000-0000-00000000007c', 'Cara', 'cara57@example.test');
INSERT INTO patients (id, org_id, first_name, last_name, date_of_birth, sex)
VALUES ('00000000-0000-0000-0000-00000000007d', '00000000-0000-0000-0000-00000000007a', 'Sam', 'Smith', '1970-01-01', 'unknown');
INSERT INTO episodes (id, org_id, hospital_id, patient_id, status, created_by)
VALUES ('00000000-0000-0000-0000-00000000007e', '00000000-0000-0000-0000-00000000007a', '00000000-0000-0000-0000-00000000007b',
        '00000000-0000-0000-0000-00000000007d', 'hq_not_complete', '00000000-0000-0000-0000-00000000007c');
-- A measured reading and a note, as S46 and S73 saved them.
INSERT INTO observations (id, episode_id, entry_id, kind, value, unit, taken_at, entered_by)
VALUES ('00000000-0000-0000-0000-000000000071', '00000000-0000-0000-0000-00000000007e', '00000000-0000-0000-0000-000000000071',
        'weight', 80.5, 'kg', '2026-12-01T09:00:00Z', '00000000-0000-0000-0000-00000000007c');
INSERT INTO observations (id, episode_id, entry_id, kind, note, taken_at, entered_by)
VALUES ('00000000-0000-0000-0000-000000000072', '00000000-0000-0000-0000-00000000007e', '00000000-0000-0000-0000-000000000071',
        'ecg', 'Made-up: sinus rhythm', '2026-12-01T09:00:00Z', '00000000-0000-0000-0000-00000000007c');
`
	if _, err := m.DB.Exec(t.Context(), setup); err != nil {
		t.Fatalf("setup: %v", err)
	}
	m.UpTo(t, 57)

	// Both rows are still there and still valid under the new constraint.
	var n int
	if err := m.DB.QueryRow(t.Context(), `SELECT count(*)::int FROM observations WHERE choice IS NULL AND value_date IS NULL`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("%d rows from before the migration, want 2", n)
	}

	// What the new columns now allow: a number below 0 with no unit, a choice with its words, a date.
	const after = `
INSERT INTO observations (episode_id, entry_id, kind, value, taken_at, entered_by)
VALUES ('00000000-0000-0000-0000-00000000007e', '00000000-0000-0000-0000-000000000073', 'x1', -5, '2026-12-01T09:00:00Z', '00000000-0000-0000-0000-00000000007c');
INSERT INTO observations (id, episode_id, entry_id, kind, note, choice, taken_at, entered_by)
VALUES ('00000000-0000-0000-0000-000000000074', '00000000-0000-0000-0000-00000000007e', '00000000-0000-0000-0000-000000000073', 'x2',
        'Positive', 'o2', '2026-12-01T09:00:00Z', '00000000-0000-0000-0000-00000000007c');
INSERT INTO observations (episode_id, entry_id, kind, value_date, taken_at, entered_by)
VALUES ('00000000-0000-0000-0000-00000000007e', '00000000-0000-0000-0000-000000000073', 'x3', '2026-11-30', '2026-12-01T09:00:00Z', '00000000-0000-0000-0000-00000000007c');
`
	if _, err := m.DB.Exec(t.Context(), after); err != nil {
		t.Fatalf("a trust's own values: %v", err)
	}
	// Still exactly one value per row, and a choice always carries its words.
	for _, bad := range []string{
		`INSERT INTO observations (episode_id, entry_id, kind, value, note, taken_at, entered_by)
		 VALUES ('00000000-0000-0000-0000-00000000007e', gen_random_uuid(), 'x4', 1, 'both', '2026-12-01T09:00:00Z', '00000000-0000-0000-0000-00000000007c')`,
		`INSERT INTO observations (episode_id, entry_id, kind, choice, taken_at, entered_by)
		 VALUES ('00000000-0000-0000-0000-00000000007e', gen_random_uuid(), 'x5', 'o1', '2026-12-01T09:00:00Z', '00000000-0000-0000-0000-00000000007c')`,
		`INSERT INTO observations (episode_id, entry_id, kind, taken_at, entered_by)
		 VALUES ('00000000-0000-0000-0000-00000000007e', gen_random_uuid(), 'x6', '2026-12-01T09:00:00Z', '00000000-0000-0000-0000-00000000007c')`,
	} {
		if _, err := m.DB.Exec(t.Context(), bad); err == nil {
			t.Errorf("the database took %s", bad)
		}
	}
	// The no-edit trigger knows about the two new columns.
	for _, edit := range []string{
		`UPDATE observations SET choice = 'o1' WHERE id = '00000000-0000-0000-0000-000000000074'`,
		`UPDATE observations SET value_date = '2026-01-01' WHERE id = '00000000-0000-0000-0000-000000000071'`,
	} {
		if _, err := m.DB.Exec(t.Context(), edit); err == nil {
			t.Errorf("the trigger took %s", edit)
		}
	}

	t.Run("down takes the columns and the table away, and the values only they could hold", func(t *testing.T) {
		m.DownTo(t, 56)
		if _, err := m.DB.Exec(t.Context(), `SELECT choice FROM observations`); err == nil {
			t.Error("down: choice is still there")
		}
		if _, err := m.DB.Exec(t.Context(), `SELECT id FROM record_boxes`); err == nil {
			t.Error("down: record_boxes is still there")
		}
		var left int
		if err := m.DB.QueryRow(t.Context(), `SELECT count(*)::int FROM observations`).Scan(&left); err != nil {
			t.Fatal(err)
		}
		if left != 2 {
			t.Errorf("%d rows left after down, want the 2 from before the migration", left)
		}
		m.UpTo(t, 57)
	})
}
