//go:build integration

package httpapi_test

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
	"github.com/rlamba89/poised/apps/api/internal/episode"
	"github.com/rlamba89/poised/apps/api/internal/files"
	"github.com/rlamba89/poised/apps/api/internal/storage"
)

// Deleting old records (S64, EPI-06): the daily retention job at each hospital deletes the episodes
// episode.DeleteDue says are due — the stored files first, then the row, then a tombstone — and the
// patient's record with their last episode at the trust. Driven here through the testers' "run the
// jobs as of" (POST /api/qa/jobs/run), as S22's auto-archive is.

// archivedOn marks the episode archived, as of day (YYYY-MM-DD) at noon UTC: what the retention
// clock counts from.
func archivedOn(t *testing.T, w *clinic, e apitest.Episode, day string) {
	t.Helper()
	at, err := time.Parse(time.DateOnly, day)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.db.Exec(t.Context(), `UPDATE episodes SET status = 'archived', archived_from = 'poa_complete',
		archived_at = $2 WHERE id = $1`, e.ID, at.Add(12*time.Hour)); err != nil {
		t.Fatal(err)
	}
}

// addStoredFile records a file on the episode and puts its object in storage, as S50's upload does.
func addStoredFile(t *testing.T, w *clinic, h apitest.Hospital, e apitest.Episode, by apitest.User) string {
	t.Helper()
	key := files.Key(h.Org, e.ID, uuid.New())
	w.anon.Storage.Store(key, "application/pdf", []byte("%PDF-1.7 a letter"))
	if _, err := w.db.Exec(t.Context(), `INSERT INTO files (org_id, episode_id, storage_key, name, content_type, size,
		visibility, uploaded_by_user) VALUES ($1, $2, $3, 'letter.pdf', 'application/pdf', 17, 'hospital', $4)`,
		h.Org, e.ID, key, by.ID); err != nil {
		t.Fatal(err)
	}
	return key
}

// tombstone is one episode_tombstones row.
type tombstone struct {
	OrgID, HospitalID, PatientID uuid.UUID
	PatientDeleted               bool
	Reason                       string
	RetentionYears               int
	Files                        int
	DeletedAt                    time.Time
}

func readTombstone(t *testing.T, w *clinic, id uuid.UUID) *tombstone {
	t.Helper()
	var ts tombstone
	err := w.db.QueryRow(t.Context(), `SELECT org_id, hospital_id, patient_id, patient_deleted, reason, retention_years,
		files, deleted_at FROM episode_tombstones WHERE episode_id = $1`, id).Scan(&ts.OrgID, &ts.HospitalID, &ts.PatientID,
		&ts.PatientDeleted, &ts.Reason, &ts.RetentionYears, &ts.Files, &ts.DeletedAt)
	if err != nil {
		return nil
	}
	return &ts
}

func exists(t *testing.T, w *clinic, table string, id uuid.UUID) bool {
	t.Helper()
	return count(t, w.db, `SELECT count(*) FROM `+table+` WHERE id = $1`, id) == 1
}

// runJobsAsOf runs every due job (and every retention and auto-archive) as of day at noon UTC.
func runJobsAsOf(t *testing.T, w *clinic, day string) map[string]any {
	t.Helper()
	at, err := time.Parse(time.DateOnly, day)
	if err != nil {
		t.Fatal(err)
	}
	r := w.anon.Do("POST", "/api/qa/jobs/run", map[string]string{"asOf": at.Add(12 * time.Hour).Format(time.RFC3339)})
	r.Want(t, http.StatusOK)
	var sum map[string]any
	r.Decode(t, &sum)
	return sum
}

func TestRetentionDeletesWhatIsDue(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	ctx := t.Context()

	due := w.fx.Episode(t, w.hq, w.cara)
	key := addStoredFile(t, w, w.a, due, w.cara)
	w.clinician.Do("POST", at(w.a, "/episodes/"+due.ID.String()+"/notes"), map[string]string{"text": "Seen in clinic"}).
		Want(t, http.StatusCreated)
	var rev int32
	if err := w.db.QueryRow(ctx, `SELECT revision FROM episodes WHERE id = $1`, due.ID).Scan(&rev); err != nil {
		t.Fatal(err)
	}
	w.clinician.Do("POST", at(w.a, "/episodes/"+due.ID.String()+"/tasks"),
		map[string]any{"title": "Bloods", "team": "nurse", "revision": rev}).Want(t, http.StatusCreated)
	archivedOn(t, w, due, "2027-04-10")

	notYet := w.fx.Episode(t, w.hq, w.cara)
	archivedOn(t, w, notYet, "2030-01-01")
	held := w.fx.Episode(t, w.hq, w.cara)
	archivedOn(t, w, held, "2027-04-10")
	w.anon.LoginAs(t, w.fx.TrustUser(t, w.a.Org, "admin")).
		Do("POST", "/api/o/"+w.a.Org.String()+"/retention/"+held.ID.String()+"/hold",
			map[string]string{"reason": "A complaint is open"}).Want(t, http.StatusNoContent)
	live := w.fx.Episode(t, w.hq, w.cara) // never archived: the clock hasn't started

	auditBefore := count(t, w.db, `SELECT count(*) FROM audit_log WHERE org_id = $1`, w.a.Org)

	sum := runJobsAsOf(t, w, "2035-04-10")
	if sum["deleted"] != float64(1) {
		t.Errorf("summary %+v", sum)
	}

	t.Run("the episode and everything under it are gone", func(t *testing.T) {
		if exists(t, w, "episodes", due.ID) {
			t.Error("the episode is still there")
		}
		for _, table := range []string{"episode_forms", "episode_events", "episode_status_events", "tasks", "files", "login_links"} {
			if n := count(t, w.db, `SELECT count(*) FROM `+table+` WHERE episode_id = $1`, due.ID); n != 0 {
				t.Errorf("%s: %d rows left", table, n)
			}
		}
	})
	t.Run("the stored file went with it", func(t *testing.T) {
		if w.anon.Storage.Has(key) {
			t.Error("the object is still in storage")
		}
	})
	t.Run("the tombstone says what went", func(t *testing.T) {
		ts := readTombstone(t, w, due.ID)
		if ts == nil {
			t.Fatal("no tombstone")
		}
		if ts.OrgID != w.a.Org || ts.HospitalID != w.a.ID || ts.PatientID != due.PatientID ||
			!ts.PatientDeleted || ts.Files != 1 || ts.RetentionYears != 8 ||
			ts.Reason != "Retention: 8 years after it was archived" {
			t.Errorf("tombstone %+v", ts)
		}
	})
	t.Run("the patient's record goes with their last episode here", func(t *testing.T) {
		if exists(t, w, "patients", due.PatientID) {
			t.Error("the record is still there")
		}
	})
	t.Run("the audit log is untouched", func(t *testing.T) {
		if n := count(t, w.db, `SELECT count(*) FROM audit_log WHERE org_id = $1`, w.a.Org); n < auditBefore {
			t.Errorf("audit rows %d, were %d", n, auditBefore)
		}
		if n := count(t, w.db, `SELECT count(*) FROM audit_log WHERE $1 = ANY (episode_ids)`, due.ID); n == 0 {
			t.Error("the deleted episode's audit rows have gone")
		}
	})
	t.Run("nothing else was touched", func(t *testing.T) {
		for _, e := range []apitest.Episode{notYet, held, live} {
			if !exists(t, w, "episodes", e.ID) {
				t.Errorf("episode %s was deleted", e.ID)
			}
			if readTombstone(t, w, e.ID) != nil {
				t.Errorf("episode %s has a tombstone", e.ID)
			}
		}
	})
	t.Run("a tombstone can't be changed or deleted", func(t *testing.T) {
		if _, err := w.db.Exec(ctx, `DELETE FROM episode_tombstones WHERE episode_id = $1`, due.ID); err == nil {
			t.Error("the tombstone was deleted")
		}
		if _, err := w.db.Exec(ctx, `UPDATE episode_tombstones SET files = 9 WHERE episode_id = $1`, due.ID); err == nil {
			t.Error("the tombstone was changed")
		}
	})
	t.Run("stopping the hold lets it go on the next run", func(t *testing.T) {
		admin := w.anon.LoginAs(t, w.fx.TrustUser(t, w.a.Org, "admin"))
		admin.Do("DELETE", "/api/o/"+w.a.Org.String()+"/retention/"+held.ID.String()+"/hold", nil).Want(t, http.StatusNoContent)
		runJobsAsOf(t, w, "2035-04-11")
		if exists(t, w, "episodes", held.ID) {
			t.Error("the record stayed after the hold was lifted")
		}
	})
}

// The trust's own years: trust B keeps records for one year, so its episode goes while trust A's
// archived on the same day stays.
func TestRetentionUsesTheTrustsYears(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	if _, err := w.db.Exec(t.Context(), `UPDATE orgs SET settings = '{"retentionYears": 1}' WHERE id = $1`, w.b.Org); err != nil {
		t.Fatal(err)
	}
	theirs := w.fx.Episode(t, w.fx.PublishedHQ(t, w.b, w.bea, "workflow.json"), w.bob)
	archivedOn(t, w, theirs, "2027-04-10")
	ours := w.fx.Episode(t, w.hq, w.cara)
	archivedOn(t, w, ours, "2027-04-10")

	runJobsAsOf(t, w, "2029-01-01")
	if exists(t, w, "episodes", theirs.ID) {
		t.Error("trust B's record stayed past its own year")
	}
	if !exists(t, w, "episodes", ours.ID) {
		t.Error("trust A's record went before its eight years")
	}
	if ts := readTombstone(t, w, theirs.ID); ts == nil || ts.RetentionYears != 1 ||
		ts.Reason != "Retention: 1 year after it was archived" {
		t.Errorf("tombstone %+v", ts)
	}
}

// Un-archiving stops the clock (Rahul, 24 Dec): the years run again from the next archive.
func TestUnarchivingStopsTheClock(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	e := w.fx.Episode(t, w.hq, w.cara)
	setStatus(t, w, e, episode.POAComplete)
	super := w.anon.LoginAs(t, w.fx.TrustUser(t, w.a.Org, "super_clinician"))
	rev := func() int32 {
		var n int32
		if err := w.db.QueryRow(t.Context(), `SELECT revision FROM episodes WHERE id = $1`, e.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	super.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/archive"), map[string]any{"revision": rev()}).Want(t, http.StatusNoContent)
	var archived *time.Time
	if err := w.db.QueryRow(t.Context(), `SELECT archived_at FROM episodes WHERE id = $1`, e.ID).Scan(&archived); err != nil {
		t.Fatal(err)
	}
	if archived == nil {
		t.Fatal("archiving didn't start the clock")
	}
	super.Do("POST", at(w.a, "/episodes/"+e.ID.String()+"/unarchive"),
		map[string]any{"reason": "The patient is coming back", "revision": rev()}).Want(t, http.StatusNoContent)
	if err := w.db.QueryRow(t.Context(), `SELECT archived_at FROM episodes WHERE id = $1`, e.ID).Scan(&archived); err != nil {
		t.Fatal(err)
	}
	if archived != nil {
		t.Errorf("un-archiving left the clock running: %v", archived)
	}
	runJobsAsOf(t, w, "2099-01-01")
	if !exists(t, w, "episodes", e.ID) {
		t.Error("an un-archived episode was deleted")
	}
}

// A patient with a newer episode keeps their record; their Preopsis account goes only when no
// trust has a record left (Rahul's answer 2).
func TestRetentionKeepsAPatientWithAnotherEpisode(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	ctx := t.Context()
	patient := w.fx.Patient(t, w.a.Org, apitest.PatientRecord{FirstName: "Pat", LastName: "Keeper",
		DateOfBirth: "1980-01-01", Mobile: "+447700900555"})
	var account uuid.UUID
	if err := w.db.QueryRow(ctx, `INSERT INTO patient_accounts (mobile, date_of_birth, first_name_key, last_name_key)
		VALUES ('+447700900555', '1980-01-01', 'pat', 'keeper') RETURNING id`).Scan(&account); err != nil {
		t.Fatal(err)
	}
	if _, err := w.db.Exec(ctx, `UPDATE patients SET account_id = $2 WHERE id = $1`, patient, account); err != nil {
		t.Fatal(err)
	}
	old := w.fx.EpisodeOf(t, w.hq, w.a, patient, w.cara, "A1")
	recent := w.fx.EpisodeOf(t, w.hq, w.a, patient, w.cara, "A2")
	archivedOn(t, w, old, "2027-04-10")
	archivedOn(t, w, recent, "2032-04-10")

	runJobsAsOf(t, w, "2035-04-10")
	if exists(t, w, "episodes", old.ID) {
		t.Error("the old episode stayed")
	}
	if !exists(t, w, "patients", patient) || !exists(t, w, "patient_accounts", account) {
		t.Error("the record or the account went while another episode was left")
	}
	if ts := readTombstone(t, w, old.ID); ts == nil || ts.PatientDeleted {
		t.Errorf("tombstone %+v", ts)
	}

	runJobsAsOf(t, w, "2040-04-10")
	if exists(t, w, "patients", patient) {
		t.Error("the record stayed after their last episode went")
	}
	if exists(t, w, "patient_accounts", account) {
		t.Error("the account stayed with no record anywhere")
	}
}

// A run that failed after it deleted the files runs again cleanly: a missing object is no error.
func TestRetentionRunsAgainAfterAHalfDoneRun(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	e := w.fx.Episode(t, w.hq, w.cara)
	key := addStoredFile(t, w, w.a, e, w.cara)
	archivedOn(t, w, e, "2027-04-10")
	// As a run that died between the files and the row would leave it.
	if err := w.anon.Storage.Delete(t.Context(), key); err != nil {
		t.Fatal(err)
	}
	runJobsAsOf(t, w, "2035-04-10")
	if exists(t, w, "episodes", e.ID) {
		t.Error("the episode stayed")
	}
	if ts := readTombstone(t, w, e.ID); ts == nil || ts.Files != 1 {
		t.Errorf("tombstone %+v", ts)
	}
}

// A record that changes while the run is under way (Keep this record, or un-archived and archived
// again) loses nothing, its files included: the job decides again under the episode's lock, before
// it deletes the first file (S64 verification 2). The test holds the lock with the change not yet
// committed, so the run has already read the episode as due.
func TestRetentionDecidesAgainBeforeDeletingFiles(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]string{
		"kept": `UPDATE episodes SET retention_hold_at = now(), retention_hold_by = $2, retention_hold_reason = 'A complaint'
			WHERE id = $1`,
		"archived again": `UPDATE episodes SET archived_at = '2035-04-09T12:00:00Z' WHERE id = $1 AND $2::uuid IS NOT NULL`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newClinic(t)
			e := w.fx.Episode(t, w.hq, w.cara)
			key := addStoredFile(t, w, w.a, e, w.cara)
			archivedOn(t, w, e, "2027-04-10")

			tx, err := w.db.Begin(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(context.Background())
			if _, err := tx.Exec(t.Context(), change, e.ID, w.cara.ID); err != nil {
				t.Fatal(err)
			}
			ran := make(chan map[string]any, 1)
			go func() { defer close(ran); ran <- runJobsAsOf(t, w, "2035-04-10") }()
			waiting := false
			for i := 0; i < 200 && !waiting; i++ {
				time.Sleep(50 * time.Millisecond)
				waiting = count(t, w.db, `SELECT count(*) FROM pg_stat_activity
					WHERE datname = current_database() AND wait_event_type = 'Lock'`) > 0
			}
			if !waiting {
				t.Fatal("the run never waited for the episode's lock")
			}
			if err := tx.Commit(t.Context()); err != nil {
				t.Fatal(err)
			}
			if sum := <-ran; sum["deleted"] != float64(0) {
				t.Errorf("summary %+v", sum)
			}
			if !exists(t, w, "episodes", e.ID) {
				t.Error("the episode was deleted")
			}
			if !w.anon.Storage.Has(key) {
				t.Error("the episode's file was deleted")
			}
		})
	}
}

// Nothing is deleted while the trust or the hospital is suspended (ORG-03), as nothing is archived.
func TestRetentionWaitsForASuspendedTrust(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	e := w.fx.Episode(t, w.hq, w.cara)
	archivedOn(t, w, e, "2027-04-10")
	if _, err := w.db.Exec(t.Context(), `UPDATE orgs SET status = 'suspended' WHERE id = $1`, w.a.Org); err != nil {
		t.Fatal(err)
	}
	runJobsAsOf(t, w, "2035-04-10")
	if !exists(t, w, "episodes", e.ID) {
		t.Error("a suspended trust's record was deleted")
	}
}

// Housekeeping (S53's gap and S63's): objects in storage with no files row, over a day old, and the
// staff_sessions rows nothing would accept any more.
func TestHousekeepingClearsOrphansAndDeadSessions(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	ctx := t.Context()
	e := w.fx.Episode(t, w.hq, w.cara)
	kept := addStoredFile(t, w, w.a, e, w.cara)
	orphan := files.Key(w.a.Org, e.ID, uuid.New())
	staging := files.StagingKey(w.a.Org, e.ID, uuid.New())
	export := storage.ExportKey(w.a.Org, uuid.New())
	for _, k := range []string{orphan, staging, export} {
		w.anon.Storage.Store(k, "application/pdf", []byte("%PDF-"))
	}
	// Nothing younger than a day is touched: an upload being recorded right now has no row yet.
	runJobsAsOf(t, w, time.Now().Format(time.DateOnly))
	for _, k := range []string{kept, orphan, staging, export} {
		if !w.anon.Storage.Has(k) {
			t.Errorf("%s was removed while it was less than a day old", k)
		}
	}

	if count(t, w.db, `SELECT count(*) FROM staff_sessions`) == 0 {
		t.Fatal("the signed-in clients left no sessions")
	}
	if _, err := w.db.Exec(ctx, `UPDATE staff_sessions SET ended_at = now()`); err != nil {
		t.Fatal(err)
	}

	runJobsAsOf(t, w, time.Now().AddDate(0, 0, 2).Format(time.DateOnly))

	if !w.anon.Storage.Has(kept) {
		t.Error("a recorded file's object was removed")
	}
	for _, k := range []string{orphan, staging, export} {
		if w.anon.Storage.Has(k) {
			t.Errorf("%s is still in storage", k)
		}
	}
	if n := count(t, w.db, `SELECT count(*) FROM staff_sessions`); n != 0 {
		t.Errorf("%d dead sessions left", n)
	}
}

// A tester's "run the jobs as of 2035" must not sign them out: a staff session is judged by the
// real clock, as requireUser judges it.
func TestHousekeepingLeavesALiveStaffSession(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	admin := w.anon.LoginAs(t, w.fx.TrustUser(t, w.a.Org, "admin"))
	runJobsAsOf(t, w, "2035-04-10")
	admin.Do("GET", "/api/me", nil).Want(t, http.StatusOK)
}

// The "Due for deletion" screen and the hold: whole-trust admins only, the trust's own episodes
// only (the five cases).
func TestRetentionScreen(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	admin := w.anon.LoginAs(t, w.fx.TrustUser(t, w.a.Org, "admin"))
	soon := w.fx.Episode(t, w.hq, w.cara)
	archivedOn(t, w, soon, "2027-04-10")
	later := w.fx.Episode(t, w.hq, w.cara)
	archivedOn(t, w, later, "2030-01-01")
	path := "/api/o/" + w.a.Org.String() + "/retention"

	type row struct {
		EpisodeID    uuid.UUID `json:"episodeId"`
		PatientName  string    `json:"patientName"`
		HospitalName string    `json:"hospitalName"`
		DueOn        string    `json:"dueOn"`
		Overdue      bool      `json:"overdue"`
		Held         bool      `json:"held"`
		HoldReason   string    `json:"holdReason"`
		Files        int       `json:"files"`
	}
	type page struct {
		Years   int   `json:"years"`
		Days    int   `json:"days"`
		All     bool  `json:"all"`
		More    bool  `json:"more"`
		Matched int   `json:"matched"`
		Limit   int   `json:"limit"`
		Rows    []row `json:"rows"`
	}

	t.Run("a whole-trust admin sees what is due in the next 90 days", func(t *testing.T) {
		var p page
		r := admin.Do("GET", path+"?asOf=2035-04-01T00:00:00Z", nil)
		r.Want(t, http.StatusOK)
		r.Decode(t, &p)
		if p.Years != 8 || p.Days != episode.DueSoonDays {
			t.Errorf("page %+v", p)
		}
		if len(p.Rows) != 1 || p.Rows[0].EpisodeID != soon.ID || p.Rows[0].DueOn != "2035-04-10" ||
			p.Rows[0].Overdue || p.Rows[0].HospitalName == "" || p.Rows[0].PatientName == "" {
			t.Errorf("rows %+v", p.Rows)
		}
		// One row is under the cap, so the list isn't cut (TestCapRetention has the cap itself);
		// it is told how many matched either way (verification 1, F-2).
		if p.More || p.Matched != 1 {
			t.Errorf("the default list: more %v, matched %d", p.More, p.Matched)
		}
	})
	t.Run("every archived episode, for a record kept long before its years are up", func(t *testing.T) {
		var p page
		r := admin.Do("GET", path+"?all=true", nil)
		r.Want(t, http.StatusOK)
		r.Decode(t, &p)
		if !p.All || p.More || p.Matched != 2 || p.Limit == 0 || len(p.Rows) != 2 {
			t.Fatalf("page %+v", p)
		}
		// Newest archive first here, because an admin who ticks the box has just archived the
		// record they want to keep; the default list is closest to deletion first.
		if p.Rows[0].EpisodeID != later.ID || p.Rows[1].EpisodeID != soon.ID {
			t.Errorf("order %+v", p.Rows)
		}
		// A record not due for years can be kept from here.
		admin.Do("POST", path+"/"+later.ID.String()+"/hold", map[string]string{"reason": "Claim pending"}).
			Want(t, http.StatusNoContent)
		r = admin.Do("GET", path+"?asOf=2027-01-01T00:00:00Z", nil)
		r.Want(t, http.StatusOK)
		r.Decode(t, &p)
		if len(p.Rows) != 1 || p.Rows[0].EpisodeID != later.ID || !p.Rows[0].Held {
			t.Errorf("a kept record is listed whatever its date: %+v", p.Rows)
		}
		admin.Do("DELETE", path+"/"+later.ID.String()+"/hold", nil).Want(t, http.StatusNoContent)
	})
	t.Run("the Patient box finds one record among the trust's archived episodes", func(t *testing.T) {
		var name string
		if err := w.db.QueryRow(t.Context(), `SELECT last_name FROM patients WHERE id = $1`, later.PatientID).Scan(&name); err != nil {
			t.Fatal(err)
		}
		var p page
		r := admin.Do("GET", path+"?all=true&q="+url.QueryEscape(name), nil)
		r.Want(t, http.StatusOK)
		r.Decode(t, &p)
		if len(p.Rows) != 1 || p.Rows[0].EpisodeID != later.ID {
			t.Errorf("searching for %q gave %+v", name, p.Rows)
		}
		r = admin.Do("GET", path+"?all=true&q=nobody-of-that-name", nil)
		r.Want(t, http.StatusOK)
		r.Decode(t, &p)
		if len(p.Rows) != 0 {
			t.Errorf("rows %+v", p.Rows)
		}
	})
	t.Run("keeping a record shows its reason and keeps it listed", func(t *testing.T) {
		admin.Do("POST", path+"/"+soon.ID.String()+"/hold", map[string]string{"reason": "Court case 42"}).
			Want(t, http.StatusNoContent)
		var p page
		r := admin.Do("GET", path+"?asOf=2035-04-01T00:00:00Z", nil)
		r.Want(t, http.StatusOK)
		r.Decode(t, &p)
		if len(p.Rows) != 1 || !p.Rows[0].Held || p.Rows[0].HoldReason != "Court case 42" {
			t.Errorf("rows %+v", p.Rows)
		}
		// Keeping it twice is refused: the reason on the record is the one that stands.
		refused(t, admin.Do("POST", path+"/"+soon.ID.String()+"/hold", map[string]string{"reason": "again"}), http.StatusConflict)
	})
	t.Run("without a reason it is refused", func(t *testing.T) {
		refused(t, admin.Do("POST", path+"/"+later.ID.String()+"/hold", map[string]string{"reason": "  "}), http.StatusUnprocessableEntity)
	})
	t.Run("a reason of 1000 characters is kept and 1001 is refused, in those words", func(t *testing.T) {
		r := admin.Do("POST", path+"/"+later.ID.String()+"/hold", map[string]string{"reason": strings.Repeat("x", 1001)})
		refused(t, r, http.StatusUnprocessableEntity)
		// The limit is 1000 or fewer, so the words have to say so (S64 test report 3).
		if want := "Keep the reason to 1000 characters or fewer."; r.Message() != want {
			t.Errorf("message %q, want %q", r.Message(), want)
		}
		admin.Do("POST", path+"/"+later.ID.String()+"/hold", map[string]string{"reason": strings.Repeat("x", 1000)}).
			Want(t, http.StatusNoContent)
		admin.Do("DELETE", path+"/"+later.ID.String()+"/hold", nil).Want(t, http.StatusNoContent)
	})
	t.Run("no sign-in", func(t *testing.T) {
		refused(t, w.anon.Do("GET", path, nil), http.StatusUnauthorized)
		refused(t, w.anon.Do("POST", path+"/"+later.ID.String()+"/hold", map[string]string{"reason": "x"}), http.StatusUnauthorized)
	})
	t.Run("the wrong role", func(t *testing.T) {
		refused(t, w.clinician.Do("GET", path, nil), http.StatusForbidden)
		refused(t, w.author.Do("POST", path+"/"+later.ID.String()+"/hold", map[string]string{"reason": "x"}), http.StatusForbidden)
	})
	t.Run("another trust's data", func(t *testing.T) {
		theirAdmin := w.anon.LoginAs(t, w.fx.TrustUser(t, w.b.Org, "admin"))
		refused(t, theirAdmin.Do("GET", path, nil), http.StatusNotFound)
		refused(t, theirAdmin.Do("POST", "/api/o/"+w.b.Org.String()+"/retention/"+later.ID.String()+"/hold",
			map[string]string{"reason": "x"}), http.StatusNotFound)
	})
	t.Run("invalid input", func(t *testing.T) {
		refused(t, admin.Do("GET", path+"?asOf=yesterday", nil), http.StatusBadRequest)
		refused(t, admin.Do("GET", path+"?q="+strings.Repeat("x", 101), nil), http.StatusBadRequest)
		refused(t, admin.Do("POST", path+"/not-a-uuid/hold", map[string]string{"reason": "x"}), http.StatusNotFound)
		refused(t, admin.Do("DELETE", path+"/"+later.ID.String()+"/hold", nil), http.StatusConflict) // it isn't held
	})
}

// A deleted episode fills nothing (S64): its answers went with it, so a later HQ at the same trust
// opens empty where it would have been pre-filled.
func TestDeletedEpisodeFillsNothing(t *testing.T) {
	t.Parallel()
	w := newPrefillWorld(t)
	first := w.ep
	w.answered(t, first, "o_yes")
	// A second episode keeps the patient's record, so only the answers are gone, not the record.
	// The auto-archive is off here, or the run eight years on would archive the second episode too.
	if _, err := w.db.Exec(t.Context(), `UPDATE hospitals SET settings = '{"autoArchive.inactiveMonths": 0}' WHERE id = $1`,
		w.a.ID); err != nil {
		t.Fatal(err)
	}
	keeps := w.fx.EpisodeOf(t, w.later, w.a, first.PatientID, w.cara, "")
	archivedOn(t, w.clinic, first, "2027-04-10")
	runJobsAsOf(t, w.clinic, "2035-04-10")
	if exists(t, w.clinic, "episodes", first.ID) {
		t.Fatal("the earlier episode stayed")
	}
	patient := w.anon.NewBrowser(t).AsPatient(t, keeps.Link, keeps.DateOfBirth)
	f := getForm(t, patient, patientPath(keeps, ""))
	if len(f.Prefill) != 0 || len(f.Answers) != 0 {
		t.Errorf("pre-filled from a deleted episode: answers %v, prefill %v", f.Answers, f.Prefill)
	}
}

// A PROMs review task names the form it came from (S59), and a pathway step's task the step. The
// brief asks whether an episode's delete can hit tasks.created_by_proms's old ON DELETE SET NULL,
// which would break tasks_creator_check ("a person, a rule, the PROMs results or a pathway step")
// in the same statement. It can: the task and the form both go with the episode, and the form may
// go first. Migration 00053 makes it ON DELETE CASCADE.
func TestRetentionDeletesAnEpisodeWithEveryKindOfTask(t *testing.T) {
	t.Parallel()
	w := newClinic(t)
	ctx := t.Context()
	e := w.fx.Episode(t, w.hq, w.cara)
	for _, creator := range []string{
		`created_by_proms, (SELECT id FROM episode_forms WHERE episode_id = $1)`,
		`created_by_rule, 'Low risk'`,
		`created_by_step, gen_random_uuid()`,
		`created_by, (SELECT created_by FROM episodes WHERE id = $1)`,
	} {
		column, value, _ := strings.Cut(creator, ", ")
		if _, err := w.db.Exec(ctx, `INSERT INTO tasks (episode_id, title, team, `+column+
			`) VALUES ($1, 'Look again', 'nurse', `+value+`)`, e.ID); err != nil {
			t.Fatalf("%s: %v", creator, err)
		}
	}
	archivedOn(t, w, e, "2027-04-10")
	runJobsAsOf(t, w, "2035-04-10")
	if exists(t, w, "episodes", e.ID) {
		t.Error("the episode stayed: an episode's delete still runs into one of its tasks")
	}
	if n := count(t, w.db, `SELECT count(*) FROM tasks WHERE episode_id = $1`, e.ID); n != 0 {
		t.Errorf("%d tasks left", n)
	}
}

// The brief asked whether an episode's delete can hit tasks.created_by_proms's old ON DELETE SET
// NULL. Tried on Postgres 17 with the old key put back: it does not. Postgres queues a statement's
// cascades first in, first out, so deleting the episode queues the forms delete (migration 00019)
// before the tasks delete (00022); the forms delete then queues the SET NULL at the end of the
// queue, by which time the task row has already gone, and the update finds nothing. That order
// holds only while the forms foreign key is older than the tasks one, which nothing promises, so
// 00053 makes the key ON DELETE CASCADE: a PROMs review task belongs to its form.
