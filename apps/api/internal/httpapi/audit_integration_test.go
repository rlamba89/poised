//go:build integration

package httpapi_test

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
	"github.com/rlamba89/poised/apps/api/internal/storage"
)

// The audit log (plan C1, session S11; STF-06). One row per request that reads or changes
// patient data, list screens included (S11 answers 1): who, when, trust, hospital, the action and
// route, and the IDs of the records touched, never patient values. Whole-trust admins read it at
// GET /api/o/{oid}/audit, as JSON or CSV. It's append-only (NFR-06), and nothing is deleted.

// S64: the export is no longer the response's body. Go writes the CSV to the private file storage
// and answers with a link that downloads it as an attachment for five minutes, as a file's Download
// does; the browser follows it. exportAudit runs one and reads back what storage holds.

// auditExport is the answer to GET …/audit?format=csv.
type auditExport struct {
	URL              string `json:"url"`
	Name             string `json:"name"`
	Rows             int    `json:"rows"`
	Bytes            int64  `json:"bytes"`
	ExpiresInSeconds int    `json:"expiresInSeconds"`
}

// exportAudit asks for the export and returns its answer with the file storage now holds. store is
// the test server's recording storage (Client.Storage), whichever client asks.
func exportAudit(t *testing.T, store *storage.Recorder, c *apitest.Client, org uuid.UUID, q url.Values) (auditExport, []byte, storage.Download) {
	t.Helper()
	if q == nil {
		q = url.Values{}
	}
	q.Set("format", "csv")
	r := c.Do("GET", auditPath(org, q), nil)
	r.Want(t, http.StatusOK)
	var e auditExport
	r.Decode(t, &e)
	links := store.Downloads()
	if len(links) == 0 {
		t.Fatal("no download link was signed")
	}
	link := links[len(links)-1]
	file := store.Object(link.Key)
	if file == nil {
		t.Fatalf("storage holds nothing at %s", link.Key)
	}
	return e, file, link
}

// exportedCSV is the export's records (the header first).
func exportedCSV(t *testing.T, store *storage.Recorder, c *apitest.Client, org uuid.UUID, q url.Values) [][]string {
	t.Helper()
	_, file, _ := exportAudit(t, store, c, org, q)
	recs, err := csv.NewReader(strings.NewReader(string(file))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return recs
}

// auditRow is an audit_log row as the database holds it.
type auditRow struct {
	Org                  uuid.UUID
	Hospital             *uuid.UUID
	Actor, Action, Route string
	User                 *uuid.UUID
	Status               int
	Patients, Episodes   []uuid.UUID
	At                   time.Time
}

// auditRows reads the rows written after id `after`, oldest first.
func auditRows(t *testing.T, w *clinic, after int64) []auditRow {
	t.Helper()
	rows, err := w.db.Query(t.Context(), `SELECT org_id, hospital_id, actor, action, route, user_id, status,
		patient_ids, episode_ids, at FROM audit_log WHERE id > $1 ORDER BY id`, after)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []auditRow
	for rows.Next() {
		var a auditRow
		if err := rows.Scan(&a.Org, &a.Hospital, &a.Actor, &a.Action, &a.Route, &a.User, &a.Status,
			&a.Patients, &a.Episodes, &a.At); err != nil {
			t.Fatal(err)
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// lastAuditID is the newest row's id, or 0.
func lastAuditID(t *testing.T, w *clinic) int64 {
	t.Helper()
	var id int64
	if err := w.db.QueryRow(t.Context(), `SELECT coalesce(max(id), 0) FROM audit_log`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// audits sends a request and returns the audit rows it wrote.
func audits(t *testing.T, w *clinic, request func() *apitest.Resp, want int) []auditRow {
	t.Helper()
	before := lastAuditID(t, w)
	request().Want(t, want)
	return auditRows(t, w, before)
}

// oneAudit checks a request wrote exactly one row, with this action, and returns it.
func oneAudit(t *testing.T, w *clinic, action string, request func() *apitest.Resp, want int) auditRow {
	t.Helper()
	rows := audits(t, w, request, want)
	if len(rows) != 1 {
		t.Fatalf("%s: %d audit rows, want 1: %+v", action, len(rows), rows)
	}
	if rows[0].Action != action {
		t.Errorf("action = %q, want %q", rows[0].Action, action)
	}
	return rows[0]
}

func (a auditRow) at(t *testing.T, org uuid.UUID, hospital *uuid.UUID, user *apitest.User) {
	t.Helper()
	if a.Org != org {
		t.Errorf("%s: org = %s, want %s", a.Action, a.Org, org)
	}
	if (a.Hospital == nil) != (hospital == nil) || (hospital != nil && *a.Hospital != *hospital) {
		t.Errorf("%s: hospital = %v, want %v", a.Action, a.Hospital, hospital)
	}
	switch {
	case user == nil && (a.Actor != "patient" || a.User != nil):
		t.Errorf("%s: actor %s user %v, want the patient", a.Action, a.Actor, a.User)
	case user != nil && (a.Actor != "staff" || a.User == nil || *a.User != user.ID):
		t.Errorf("%s: actor %s user %v, want %s", a.Action, a.Actor, a.User, user.Name)
	}
}

func (a auditRow) touched(t *testing.T, patients, episodes []uuid.UUID) {
	t.Helper()
	sortIDs := func(ids []uuid.UUID) []uuid.UUID {
		s := slices.Clone(ids)
		slices.SortFunc(s, func(x, y uuid.UUID) int { return strings.Compare(x.String(), y.String()) })
		return s
	}
	if !slices.Equal(sortIDs(a.Patients), sortIDs(patients)) || !slices.Equal(sortIDs(a.Episodes), sortIDs(episodes)) {
		t.Errorf("%s: patients %v episodes %v, want %v %v", a.Action, a.Patients, a.Episodes, patients, episodes)
	}
}

func ids(xs ...uuid.UUID) []uuid.UUID { return xs }

// auditWorld is the clinic plus trust A's admins and trust B's admin.
type auditWorld struct {
	*clinic
	ada, hosAdmin, beaAdmin apitest.User
	adaC, supC, hosC, beaC  *apitest.Client
}

func newAuditWorld(t *testing.T) *auditWorld {
	t.Helper()
	w := &auditWorld{clinic: newClinic(t)}
	w.ada = w.fx.TrustUser(t, w.a.Org, "admin")
	w.hosAdmin = w.fx.User(t, w.a, "admin")
	w.beaAdmin = w.fx.TrustUser(t, w.b.Org, "admin")
	w.adaC, w.hosC, w.beaC = w.anon.LoginAs(t, w.ada), w.anon.LoginAs(t, w.hosAdmin), w.anon.LoginAs(t, w.beaAdmin)
	w.supC = w.author // Alex: a whole-trust super clinician of trust A
	return w
}

// C1: audit rows are written for patient-data reads and changes, one per request.
func TestAuditRowsWritten(t *testing.T) {
	t.Parallel()
	w := newAuditWorld(t)
	about, nurse := w.hq.Chapters[0], w.hq.Chapters[2]
	a, a2 := w.a.ID, w.a2.ID
	ep, pat := w.ep.ID, w.ep.PatientID
	atA2 := w.fx.EpisodeAt(t, w.hq, w.a2, w.ada) // at the trust's other hospital

	t.Run("searching the hospital's patients records every patient found", func(t *testing.T) {
		// Both fixture patients are "Patient …"; only A's is found at A.
		row := oneAudit(t, w.clinic, "patient.search", func() *apitest.Resp { return w.clinician.Do("GET", at(w.a, "/patients?q=Patient"), nil) }, 200)
		row.at(t, w.a.Org, &a, &w.cara)
		row.touched(t, ids(pat), nil)
		if row.Route != "GET /api/o/{oid}/h/{hid}/patients" || row.Status != 200 {
			t.Errorf("route %q status %d", row.Route, row.Status)
		}
	})
	t.Run("opening a patient records them and the episodes shown", func(t *testing.T) {
		row := oneAudit(t, w.clinic, "patient.view", func() *apitest.Resp { return w.clinician.Do("GET", at(w.a, "/patients/"+pat.String()), nil) }, 200)
		row.at(t, w.a.Org, &a, &w.cara)
		row.touched(t, ids(pat), ids(ep))
	})
	t.Run("a hospital's episode list records its episodes and their patients", func(t *testing.T) {
		row := oneAudit(t, w.clinic, "episode.list", func() *apitest.Resp { return w.clinician.Do("GET", at(w.a, "/episodes"), nil) }, 200)
		row.at(t, w.a.Org, &a, &w.cara)
		row.touched(t, ids(pat), ids(ep))
	})
	t.Run("All hospitals is a trust route: no hospital", func(t *testing.T) {
		row := oneAudit(t, w.clinic, "episode.list_trust", func() *apitest.Resp { return w.adaC.Do("GET", orgPath(w.a.Org, "/episodes"), nil) }, 200)
		row.at(t, w.a.Org, nil, &w.ada)
		row.touched(t, ids(pat, atA2.PatientID), ids(ep, atA2.ID))
	})
	t.Run("creating an episode records it and its patient", func(t *testing.T) {
		body := map[string]any{"patientId": pat, "versionId": w.hq.VersionID, "procedureId": w.knee}
		row := oneAudit(t, w.clinic, "episode.create", func() *apitest.Resp { return w.clinician.Do("POST", at(w.a, "/episodes"), body) }, 201)
		var id uuid.UUID
		if err := w.db.QueryRow(t.Context(), `SELECT id FROM episodes WHERE procedure_id = $1`, w.knee).Scan(&id); err != nil {
			t.Fatal(err)
		}
		row.touched(t, ids(pat), ids(id))
	})
	t.Run("creating an episode for a new patient records the new record", func(t *testing.T) {
		body := map[string]any{"versionId": w.hq.VersionID, "patient": map[string]string{
			"firstName": "Audit", "lastName": "Added", "dateOfBirth": "1980-02-03", "sex": "female"}}
		row := oneAudit(t, w.clinic, "episode.create", func() *apitest.Resp { return w.clinician.Do("POST", at(w.a, "/episodes"), body) }, 201)
		var id, eid uuid.UUID
		if err := w.db.QueryRow(t.Context(), `SELECT p.id, e.id FROM patients p JOIN episodes e ON e.patient_id = p.id
			WHERE p.last_name = 'Added'`).Scan(&id, &eid); err != nil {
			t.Fatal(err)
		}
		row.at(t, w.a.Org, &a, &w.cara)
		row.touched(t, ids(id), ids(eid))
	})
	t.Run("a possible duplicate names nobody known only elsewhere, so it records nobody", func(t *testing.T) {
		var first, last string
		if err := w.db.QueryRow(t.Context(), `SELECT first_name, last_name FROM patients WHERE id = $1`, atA2.PatientID).Scan(&first, &last); err != nil {
			t.Fatal(err)
		}
		body := map[string]any{"versionId": w.hq.VersionID, "patient": map[string]string{
			"firstName": first, "lastName": last, "dateOfBirth": "1970-01-01", "sex": "female"}}
		row := oneAudit(t, w.clinic, "episode.create", func() *apitest.Resp { return w.clinician.Do("POST", at(w.a, "/episodes"), body) }, 409)
		row.touched(t, nil, nil)
	})
	for _, c := range []struct {
		action, method, path string
		body                 any
		want                 int
	}{
		{"episode.view", "GET", "", nil, 200},
		{"answers.view", "GET", "/hq", nil, 200},
		{"episode.update", "PATCH", "", map[string]any{"procedureId": w.hip, "revision": 0}, 204},
		{"episode.note", "POST", "/notes", map[string]string{"text": "Rang the patient"}, 201},
		// S20: refused here (the episode waits for the patient; cancel has no reason), and audited all the same.
		{"episode.status", "PATCH", "/status", map[string]any{"to": "poa_complete", "revision": 1}, 409},
		{"episode.cancel", "POST", "/cancel", map[string]any{"reason": "", "revision": 1}, 400},
		{"episode.reopen", "POST", "/reopen", map[string]any{"reason": "Wrong", "revision": 1}, 409},
		{"episode.undo", "POST", "/undo", map[string]any{"reason": "Wrong", "revision": 1}, 409},
	} {
		t.Run("one episode: "+c.action, func(t *testing.T) {
			row := oneAudit(t, w.clinic, c.action, func() *apitest.Resp { return w.clinician.Do(c.method, epPath(w.a, w.ep, c.path), c.body) }, c.want)
			row.at(t, w.a.Org, &a, &w.cara)
			row.touched(t, ids(pat), ids(ep))
		})
	}
	t.Run("the patient's link: the patient is the actor, with the episode's trust and hospital", func(t *testing.T) {
		patient := w.anon.NewBrowser(t)
		row := oneAudit(t, w.clinic, "link.open", func() *apitest.Resp { return patient.Do("POST", linkPath(w.ep, "/continue"), nil) }, 200)
		row.at(t, w.a.Org, &a, nil)
		row.touched(t, ids(pat), ids(ep))
		if strings.Contains(row.Route, w.ep.Link) || row.Route != "POST /api/p/links/{token}/continue" {
			t.Errorf("route %q: the link's token must never be stored", row.Route)
		}
		// A wrong date of birth is recorded with its 401, then the right one.
		oneAudit(t, w.clinic, "link.dob", func() *apitest.Resp { return patient.Do("POST", linkPath(w.ep, "/dob"), dob("1999-09-09")) }, 401).
			touched(t, ids(pat), ids(ep))
		// The first right one also joins the record to the patient's account (S15): a second row,
		// account.join, for the trust's record (no hospital).
		rows := audits(t, w.clinic, func() *apitest.Resp { return patient.Do("POST", linkPath(w.ep, "/dob"), dob(w.ep.DateOfBirth)) }, 200)
		if len(rows) != 2 || rows[0].Action != "link.dob" || rows[1].Action != "account.join" {
			t.Fatalf("rows %+v", rows)
		}
		rows[0].at(t, w.a.Org, &a, nil)
		rows[1].at(t, w.a.Org, nil, nil)
		rows[1].touched(t, ids(pat), nil)
		row = oneAudit(t, w.clinic, "link.view", func() *apitest.Resp { return patient.Do("GET", patientPath(w.ep, ""), nil) }, 200)
		row.at(t, w.a.Org, &a, nil)
		row.touched(t, ids(pat), ids(ep))
		save := map[string]any{"data": map[string]any{"q_smokes": "o_yes"}, "revision": 0}
		oneAudit(t, w.clinic, "link.save", func() *apitest.Resp { return patient.Do("PUT", patientPath(w.ep, "/answers/"+about.String()), save) }, 200).
			touched(t, ids(pat), ids(ep))
		oneAudit(t, w.clinic, "link.submit", func() *apitest.Resp { return patient.Do("POST", patientPath(w.ep, "/submit"), nil) }, 204).
			at(t, w.a.Org, &a, nil)
	})
	t.Run("staff filling in for the patient, and resending the invite", func(t *testing.T) {
		other := w.fx.Episode(t, w.hq, w.cara)
		save := map[string]any{"data": map[string]any{"q_smokes": "o_no"}, "revision": 0}
		for _, c := range []struct {
			action, method, path string
			body                 any
			want                 int
		}{
			{"behalf.view", "GET", "/patient-form", nil, 200},
			{"behalf.save", "PUT", "/patient-form/answers/" + about.String(), save, 200},
			{"behalf.submit", "POST", "/patient-form/submit", nil, 204},
			{"invite.resend", "POST", "/resend-invite", nil, 409}, // already sent; the fixture's patient has no contacts anyway
		} {
			row := oneAudit(t, w.clinic, c.action, func() *apitest.Resp { return w.clinician.Do(c.method, epPath(w.a, other, c.path), c.body) }, c.want)
			row.at(t, w.a.Org, &a, &w.cara)
			row.touched(t, ids(other.PatientID), ids(other.ID))
		}
	})
	t.Run("validating: saving answers and completing the review", func(t *testing.T) {
		save := map[string]any{"data": map[string]any{"q_nurse": "fine"}, "validated": true, "revision": 0}
		oneAudit(t, w.clinic, "answers.save", func() *apitest.Resp {
			return w.clinician.Do("PUT", epPath(w.a, w.ep, "/answers/"+nurse.String()), save)
		}, 200).
			touched(t, ids(pat), ids(ep))
		validateAll(t, w.clinic, w.ep) // S44: every set shown is validated first
		oneAudit(t, w.clinic, "review.complete", func() *apitest.Resp { return w.clinician.Do("POST", epPath(w.a, w.ep, "/complete-review"), nil) }, 204).
			at(t, w.a.Org, &a, &w.cara)
	})
	t.Run("a refusal after the membership check is recorded with its status: probing for episodes shows", func(t *testing.T) {
		row := oneAudit(t, w.clinic, "episode.view", func() *apitest.Resp {
			return w.clinician.Do("GET", at(w.a, "/episodes/"+atA2.ID.String()), nil) // A2's episode at A's URL
		}, 404)
		row.at(t, w.a.Org, &a, &w.cara)
		row.touched(t, nil, nil)
		if row.Status != 404 {
			t.Errorf("status = %d", row.Status)
		}
		oneAudit(t, w.clinic, "episode.update", func() *apitest.Resp {
			return w.clinician.Do("PATCH", epPath(w.a, w.ep, ""), map[string]any{"nurseAsa": 9})
		}, 400).touched(t, ids(pat), ids(ep))
	})
	t.Run("requests refused before the membership check, or by an unknown link, write nothing", func(t *testing.T) {
		for _, r := range []func() *apitest.Resp{
			func() *apitest.Resp { return w.anon.Do("GET", epPath(w.a, w.ep, ""), nil) },         // no sign-in
			func() *apitest.Resp { return w.site2.Do("GET", epPath(w.a, w.ep, ""), nil) },        // another hospital's clinician
			func() *apitest.Resp { return w.otherClin.Do("GET", epPath(w.a, w.ep, ""), nil) },    // another trust
			func() *apitest.Resp { return w.beaC.Do("GET", orgPath(w.a.Org, "/episodes"), nil) }, // another trust's admin
			func() *apitest.Resp {
				return w.anon.Do("POST", "/api/p/links/"+strings.Repeat("A", 43)+"/continue", nil)
			}, // unknown link
			func() *apitest.Resp { return w.anon.Do("GET", patientPath(w.ep, ""), nil) },               // no patient session
			func() *apitest.Resp { return w.site2.Do("GET", epPath(w.a, w.ep, "/patient-form"), nil) }, // another hospital's clinician
		} {
			before := lastAuditID(t, w.clinic)
			if resp := r(); resp.Code < 400 {
				t.Errorf("not refused: %s", resp)
			}
			if rows := auditRows(t, w.clinic, before); len(rows) != 0 {
				t.Errorf("refused request wrote %+v", rows)
			}
		}
	})
	t.Run("routes without patient data write nothing", func(t *testing.T) {
		for _, p := range []string{"/api/me", at(w.a, "/questionnaires"), at(w.a, "/published-hqs"), orgPath(w.a.Org, "/staff"), orgPath(w.a.Org, "/settings")} {
			if rows := audits(t, w.clinic, func() *apitest.Resp { return w.adaC.Do("GET", p, nil) }, 200); len(rows) != 0 {
				t.Errorf("GET %s wrote %+v", p, rows)
			}
		}
	})
	t.Run("a hospital-scoped clinician's rows are at their hospital", func(t *testing.T) {
		row := oneAudit(t, w.clinic, "episode.list", func() *apitest.Resp { return w.site2.Do("GET", at(w.a2, "/episodes"), nil) }, 200)
		if row.Org != w.a.Org || row.Hospital == nil || *row.Hospital != a2 || row.Actor != "staff" || row.User == nil {
			t.Errorf("row = %+v", row)
		}
		row.touched(t, ids(atA2.PatientID), ids(atA2.ID))
	})
}

// No audit row, no data: if the row can't be written, the request fails and nothing is sent.
func TestAuditFailsClosed(t *testing.T) {
	t.Parallel()
	w := newAuditWorld(t)
	var last string
	if err := w.db.QueryRow(t.Context(), `SELECT last_name FROM patients WHERE id = $1`, w.ep.PatientID).Scan(&last); err != nil {
		t.Fatal(err)
	}
	patient := w.anon.AsPatient(t, w.ep.Link, w.ep.DateOfBirth) // signed in before the log fails
	_, err := w.db.Exec(t.Context(), `
		CREATE FUNCTION refuse_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'disk full'; END; $$;
		CREATE TRIGGER refuse_audit BEFORE INSERT ON audit_log FOR EACH ROW EXECUTE FUNCTION refuse_audit();`)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []*apitest.Resp{
		w.clinician.Do("GET", epPath(w.a, w.ep, ""), nil),
		w.clinician.Do("GET", at(w.a, "/patients?q="+url.QueryEscape(last)), nil),
		patient.Do("GET", patientPath(w.ep, ""), nil),
	} {
		refused(t, r, http.StatusInternalServerError)
		if strings.Contains(string(r.Body), last) {
			t.Errorf("patient data sent without an audit row: %s", r)
		}
	}
}

// S46 test report 5: a caller who leaves mid-request (a browser moving to another page) isn't a
// server failure. The row stays, as the request happened, with the status for "the caller left".
func TestAuditCallerLeft(t *testing.T) {
	t.Parallel()
	w := newAuditWorld(t)
	// Holds the list's query in the database, so the request is mid-way when it's dropped.
	tx, err := w.db.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(t.Context())
	if _, err := tx.Exec(t.Context(), `LOCK TABLE episodes IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan *apitest.Resp, 1)
	go func() { done <- w.clinician.DoContext(ctx, "GET", at(w.a, "/episodes"), nil) }()
	var waiting bool
	for range 200 {
		if err := w.db.QueryRow(t.Context(), `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE wait_event_type = 'Lock' AND datname = current_database())`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !waiting {
		t.Fatal("the request never reached the lock")
	}
	cancel()
	<-done
	var status int
	for range 200 {
		err := w.db.QueryRow(t.Context(), `SELECT status FROM audit_log WHERE action = 'episode.list'`).Scan(&status)
		if err == nil {
			break
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if status != 499 {
		t.Errorf("status = %d, want 499 (the caller left)", status)
	}
}

// NFR-06: nobody can change or delete an audit row, not even through the database.
func TestAuditLogIsAppendOnly(t *testing.T) {
	t.Parallel()
	w := newAuditWorld(t)
	w.clinician.Do("GET", epPath(w.a, w.ep, ""), nil).Want(t, 200)
	for _, sql := range []string{
		`UPDATE audit_log SET action = 'nothing'`,
		`UPDATE audit_log SET user_id = NULL, actor = 'patient'`,
		`DELETE FROM audit_log`,
		`TRUNCATE audit_log`,
	} {
		if _, err := w.db.Exec(t.Context(), sql); err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%s: err = %v, want the append-only refusal", sql, err)
		}
	}
	if n := count(t, w.db, `SELECT count(*) FROM audit_log WHERE action = 'episode.view'`); n != 1 {
		t.Errorf("%d rows left", n)
	}
}

// auditList is GET /api/o/{oid}/audit's JSON.
type auditList struct {
	Rows []struct {
		ID           int64
		At           time.Time
		Actor        string
		UserID       *uuid.UUID
		UserName     string
		UserEmail    string
		HospitalID   *uuid.UUID
		HospitalName string
		Action       string
		ActionLabel  string
		Route        string
		Status       int
		Patients     []struct {
			ID         uuid.UUID
			Name       string
			NationalID string
		}
		PatientCount int
		EpisodeIDs   []uuid.UUID
		EpisodeCount int
	}
	More  bool
	Limit int
	Users []struct {
		ID          uuid.UUID
		Name, Email string
	}
}

func (l auditList) actions() []string {
	var out []string
	for _, r := range l.Rows {
		out = append(out, r.Action)
	}
	return out
}

func auditPath(org uuid.UUID, query url.Values) string {
	p := orgPath(org, "/audit")
	if len(query) > 0 {
		p += "?" + query.Encode()
	}
	return p
}

func getAudit(t *testing.T, c *apitest.Client, org uuid.UUID, query url.Values) auditList {
	t.Helper()
	r := c.Do("GET", auditPath(org, query), nil)
	r.Want(t, http.StatusOK)
	var l auditList
	r.Decode(t, &l)
	return l
}

func TestListAudit(t *testing.T) {
	t.Parallel()
	w := newAuditWorld(t)
	var hospitalName, first, last string
	if err := w.db.QueryRow(t.Context(), `SELECT h.name, p.first_name, p.last_name FROM hospitals h, patients p
		WHERE h.id = $1 AND p.id = $2`, w.a.ID, w.ep.PatientID).Scan(&hospitalName, &first, &last); err != nil {
		t.Fatal(err)
	}
	// The hospital number is on the episode (S13); the record has the NHS number.
	if _, err := w.db.Exec(t.Context(), `UPDATE episodes SET hospital_number = 'HN-AUD-1' WHERE id = $1`, w.ep.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := w.db.Exec(t.Context(), `UPDATE patients SET national_id = '9434765919', national_id_type = 'nhs' WHERE id = $1`, w.ep.PatientID); err != nil {
		t.Fatal(err)
	}
	// Two days ago: Cara opens the episode list. Now: Cara opens the episode; the patient opens their link.
	// Coming back two days later, she signs in again: a staff session ends after 30 minutes idle (S63).
	w.anon.Clock.Add(-48 * time.Hour)
	w.clinician.Do("GET", at(w.a, "/episodes"), nil).Want(t, 200)
	w.anon.Clock.Add(48 * time.Hour)
	w.clinician = w.anon.LoginAs(t, w.cara)
	w.clinician.Do("GET", epPath(w.a, w.ep, ""), nil).Want(t, 200)
	w.anon.AsPatient(t, w.ep.Link, w.ep.DateOfBirth).Do("GET", patientPath(w.ep, ""), nil).Want(t, 200)
	now := w.anon.Clock.Now()
	// Trust B's own row.
	theirs := w.fx.Episode(t, w.fx.PublishedHQ(t, w.b, w.bea, "basic.json"), w.bea)
	w.otherClin.Do("GET", epPath(w.b, theirs, ""), nil).Want(t, 200)

	t.Run("happy path: newest first, with names read now", func(t *testing.T) {
		l := getAudit(t, w.adaC, w.a.Org, nil)
		if got := l.actions(); !slices.Equal(got, []string{"link.view", "account.join", "link.dob", "link.open", "episode.view", "episode.list"}) {
			t.Fatalf("actions = %v", got)
		}
		view := l.Rows[4]
		if view.UserName != w.cara.Name || view.UserID == nil || *view.UserID != w.cara.ID || view.Actor != "staff" ||
			view.HospitalName != hospitalName || view.ActionLabel == "" || view.Status != 200 ||
			view.Route != "GET /api/o/{oid}/h/{hid}/episodes/{eid}" {
			t.Errorf("row = %+v", view)
		}
		if len(view.Patients) != 1 || view.Patients[0].ID != w.ep.PatientID || view.Patients[0].Name != first+" "+last ||
			view.Patients[0].NationalID != "9434765919" || !slices.Equal(view.EpisodeIDs, ids(w.ep.ID)) {
			t.Errorf("records = %+v %v", view.Patients, view.EpisodeIDs)
		}
		if l.Rows[0].Actor != "patient" || l.Rows[0].UserID != nil {
			t.Errorf("link row = %+v", l.Rows[0])
		}
		if len(l.Users) != 1 || l.Users[0].ID != w.cara.ID || l.More || l.Limit != 500 {
			t.Errorf("users %+v more %v limit %d", l.Users, l.More, l.Limit)
		}
	})
	t.Run("reading the log is itself recorded, and shows next time", func(t *testing.T) {
		l := getAudit(t, w.adaC, w.a.Org, url.Values{"user": {w.ada.ID.String()}})
		if len(l.Rows) == 0 || l.Rows[0].Action != "audit.view" || l.Rows[0].HospitalID != nil || len(l.Rows[0].Patients) != 0 {
			t.Errorf("rows = %+v", l.Rows)
		}
	})
	t.Run("filter by user, and the patient's link", func(t *testing.T) {
		l := getAudit(t, w.adaC, w.a.Org, url.Values{"user": {w.cara.ID.String()}})
		if got := l.actions(); !slices.Equal(got, []string{"episode.view", "episode.list"}) {
			t.Errorf("Cara's = %v", got)
		}
		l = getAudit(t, w.adaC, w.a.Org, url.Values{"user": {"patient"}})
		if got := l.actions(); !slices.Equal(got, []string{"link.view", "account.join", "link.dob", "link.open"}) {
			t.Errorf("the patient's = %v", got)
		}
		if l := getAudit(t, w.adaC, w.a.Org, url.Values{"user": {w.bob.ID.String()}}); len(l.Rows) != 0 {
			t.Errorf("Bob (trust B) = %v", l.actions())
		}
	})
	t.Run("filter by time: from is inclusive, to is not", func(t *testing.T) {
		q := url.Values{"user": {w.cara.ID.String()}, "from": {now.Add(-time.Hour).Format(time.RFC3339)}}
		if got := getAudit(t, w.adaC, w.a.Org, q).actions(); !slices.Equal(got, []string{"episode.view"}) {
			t.Errorf("since an hour ago = %v", got)
		}
		q = url.Values{"user": {w.cara.ID.String()}, "to": {now.Add(-time.Hour).Format(time.RFC3339)}}
		if got := getAudit(t, w.adaC, w.a.Org, q).actions(); !slices.Equal(got, []string{"episode.list"}) {
			t.Errorf("before an hour ago = %v", got)
		}
		q = url.Values{"from": {now.Format(time.RFC3339Nano)}, "to": {now.Add(time.Second).Format(time.RFC3339Nano)}, "user": {"patient"}}
		if got := getAudit(t, w.adaC, w.a.Org, q).actions(); !slices.Equal(got, []string{"link.view", "account.join", "link.dob", "link.open"}) {
			t.Errorf("exactly now = %v", got)
		}
		q = url.Values{"from": {now.Add(-72 * time.Hour).Format(time.RFC3339)}, "to": {now.Add(-24 * time.Hour).Format(time.RFC3339)}}
		if got := getAudit(t, w.adaC, w.a.Org, q).actions(); !slices.Equal(got, []string{"episode.list"}) {
			t.Errorf("two days ago = %v", got)
		}
	})
	t.Run("filter by patient: name, either order, hospital number or record id", func(t *testing.T) {
		for _, q := range []string{last, strings.ToUpper(first + " " + last), last + " " + first, "hn-aud", "943 476 5919", w.ep.PatientID.String()} {
			got := getAudit(t, w.adaC, w.a.Org, url.Values{"patient": {q}, "user": {w.cara.ID.String()}}).actions()
			if !slices.Equal(got, []string{"episode.view", "episode.list"}) {
				t.Errorf("patient %q = %v", q, got)
			}
		}
		if l := getAudit(t, w.adaC, w.a.Org, url.Values{"patient": {"Nobody-Here"}}); len(l.Rows) != 0 {
			t.Errorf("unknown patient = %v", l.actions())
		}
		// Trust B's patient isn't trust A's, even by id.
		if l := getAudit(t, w.adaC, w.a.Org, url.Values{"patient": {theirs.PatientID.String()}}); len(l.Rows) != 0 {
			t.Errorf("trust B's patient = %v", l.actions())
		}
	})
	t.Run("searching the log for a patient is a read of their data: the row names the patients found", func(t *testing.T) {
		before := lastAuditID(t, w.clinic)
		getAudit(t, w.adaC, w.a.Org, url.Values{"patient": {last}})
		w.adaC.Do("GET", auditPath(w.a.Org, url.Values{"patient": {last}, "format": {"csv"}}), nil).Want(t, http.StatusOK)
		getAudit(t, w.adaC, w.a.Org, url.Values{"patient": {"Nobody-Here"}})
		rows := auditRows(t, w.clinic, before)
		if len(rows) != 3 {
			t.Fatalf("rows = %+v", rows)
		}
		rows[0].touched(t, ids(w.ep.PatientID), nil)
		rows[1].touched(t, ids(w.ep.PatientID), nil)
		if rows[1].Action != "audit.export" {
			t.Errorf("second = %s", rows[1].Action)
		}
		rows[2].touched(t, nil, nil) // nobody matched
		// A later search for the patient shows that their history was looked up.
		l := getAudit(t, w.adaC, w.a.Org, url.Values{"patient": {last}, "user": {w.ada.ID.String()}})
		// (The earlier patient searches above are there too, after these two.)
		if got := l.actions(); len(got) < 2 || !slices.Equal(got[:2], []string{"audit.export", "audit.view"}) {
			t.Errorf("Ada's lookups of the patient = %v", got)
		}
		// An unfiltered view names no patients (it would copy every name shown into the log).
		before = lastAuditID(t, w.clinic)
		getAudit(t, w.adaC, w.a.Org, nil)
		auditRows(t, w.clinic, before)[0].touched(t, nil, nil)
	})
	t.Run("no sign-in", func(t *testing.T) {
		refused(t, w.anon.Do("GET", auditPath(w.a.Org, nil), nil), http.StatusUnauthorized)
	})
	t.Run("wrong role: a clinician, a whole-trust super clinician and an admin of one hospital get 403", func(t *testing.T) {
		before := lastAuditID(t, w.clinic)
		for _, c := range []*apitest.Client{w.clinician, w.supC, w.hosC} {
			refused(t, c.Do("GET", auditPath(w.a.Org, nil), nil), http.StatusForbidden)
			refused(t, c.Do("GET", auditPath(w.a.Org, url.Values{"format": {"csv"}}), nil), http.StatusForbidden)
		}
		if rows := auditRows(t, w.clinic, before); len(rows) != 0 {
			t.Errorf("a refused read of the log wrote %+v", rows)
		}
	})
	t.Run("another trust: B's admin gets 404 for A, and sees none of A's rows in B's log", func(t *testing.T) {
		refused(t, w.beaC.Do("GET", auditPath(w.a.Org, nil), nil), http.StatusNotFound)
		l := getAudit(t, w.beaC, w.b.Org, nil)
		if got := l.actions(); !slices.Equal(got, []string{"episode.view"}) || l.Rows[0].UserID == nil || *l.Rows[0].UserID != w.bob.ID {
			t.Errorf("trust B's log = %+v", l.Rows)
		}
		for _, u := range l.Users {
			if u.ID == w.cara.ID {
				t.Errorf("trust B's users list Cara")
			}
		}
	})
	t.Run("invalid input", func(t *testing.T) {
		for _, q := range []url.Values{
			{"user": {"nope"}},
			{"from": {"yesterday"}},
			{"to": {"2026-13-01T00:00:00Z"}},
			{"from": {now.Format(time.RFC3339)}, "to": {now.Add(-time.Hour).Format(time.RFC3339)}},
			{"format": {"xml"}},
			{"format": {"csv"}, "tz": {"Mars/Olympus"}},
			{"format": {"csv"}, "tz": {"Local"}},
			{"patient": {strings.Repeat("x", 101)}},
		} {
			refused(t, w.adaC.Do("GET", auditPath(w.a.Org, q), nil), http.StatusBadRequest)
		}
		refused(t, w.adaC.Do("GET", "/api/o/abc/audit", nil), http.StatusNotFound)
	})
	t.Run("a refused export is logged as an export, a refused view as a view (S11 test report 2)", func(t *testing.T) {
		for _, c := range []struct {
			query  url.Values
			action string
		}{
			{url.Values{"format": {"csv"}, "patient": {strings.Repeat("x", 101)}}, "audit.export"},
			{url.Values{"format": {"csv"}, "user": {"nope"}}, "audit.export"},
			{url.Values{"patient": {strings.Repeat("x", 101)}}, "audit.view"},
		} {
			row := oneAudit(t, w.clinic, c.action, func() *apitest.Resp { return w.adaC.Do("GET", auditPath(w.a.Org, c.query), nil) }, 400)
			if row.Status != 400 {
				t.Errorf("%v: status %d", c.query, row.Status)
			}
		}
	})
}

// The list stops at its limit and says there's more; the CSV has every row.
// A list screen's row can touch every patient in the trust. The screen gets the count and the
// first ten names per row, so the page's size doesn't grow with the trust; the CSV has them all.
func TestAuditListCapsPatientsPerRow(t *testing.T) {
	t.Parallel()
	w := newAuditWorld(t)
	for range 40 { // 41 episodes at A, each with its own patient
		w.fx.Episode(t, w.hq, w.cara)
	}
	for range 2 { // two lists of every episode and its patient: 41 each
		w.clinician.Do("GET", at(w.a, "/episodes"), nil).Want(t, http.StatusOK)
	}
	r := w.adaC.Do("GET", auditPath(w.a.Org, nil), nil)
	r.Want(t, http.StatusOK)
	var l auditList
	r.Decode(t, &l)
	if len(l.Rows) != 2 {
		t.Fatalf("rows %d", len(l.Rows))
	}
	for _, row := range l.Rows {
		if row.PatientCount != 41 || len(row.Patients) != 10 || row.Patients[0].Name == "" ||
			row.EpisodeCount != 41 || len(row.EpisodeIDs) != 10 {
			t.Errorf("patients %d/%d episodes %d/%d", len(row.Patients), row.PatientCount, len(row.EpisodeIDs), row.EpisodeCount)
		}
	}
	if len(r.Body) > 12_000 {
		t.Errorf("the page is %d bytes for two rows: patients aren't capped", len(r.Body))
	}
	one := w.adaC.Do("GET", auditPath(w.a.Org, url.Values{"patient": {w.ep.PatientID.String()}, "user": {w.cara.ID.String()}}), nil)
	one.Want(t, http.StatusOK)
	var single auditList
	one.Decode(t, &single)
	if len(single.Rows) != 2 || single.Rows[1].PatientCount != 41 { // the two episode lists
		t.Errorf("filtered: %d rows", len(single.Rows))
	}

	recs := exportedCSV(t, w.anon.Storage, w.adaC, w.a.Org, url.Values{"user": {w.cara.ID.String()}})
	if len(recs) != 3 {
		t.Fatalf("records %d", len(recs))
	}
	if ids := strings.Split(recs[1][7], "; "); len(ids) != 41 {
		t.Errorf("the CSV's episode list row has %d episode ids, want 41", len(ids))
	}
	if names, pids := strings.Split(recs[2][5], "; "), strings.Split(recs[2][6], "; "); len(names) != 41 || len(pids) != 41 {
		t.Errorf("the CSV row has %d names and %d ids, want 41", len(names), len(pids))
	}
}

func TestAuditLimitAndCSV(t *testing.T) {
	t.Parallel()
	w := newAuditWorld(t)
	_, err := w.db.Exec(t.Context(), `INSERT INTO audit_log (at, org_id, hospital_id, actor, user_id, action, route, status, patient_ids, episode_ids)
		SELECT now() - interval '1 hour' - make_interval(secs => n), $1, $2, 'staff', $3, 'episode.view', 'GET /api/o/{oid}/h/{hid}/episodes/{eid}', 200, ARRAY[$4::uuid], ARRAY[$5::uuid]
		FROM generate_series(1, 510) AS n`, w.a.Org, w.a.ID, w.cara.ID, w.ep.PatientID, w.ep.ID)
	if err != nil {
		t.Fatal(err)
	}
	// Someone whose name a spreadsheet would run as a formula (CSV injection).
	if _, err := w.db.Exec(t.Context(), `UPDATE users SET name = '=HYPERLINK("http://x")' WHERE id = $1`, w.cara.ID); err != nil {
		t.Fatal(err)
	}
	l := getAudit(t, w.adaC, w.a.Org, nil)
	if len(l.Rows) != 500 || !l.More {
		t.Errorf("rows %d more %v", len(l.Rows), l.More)
	}

	t.Run("happy path: every row, times in the browser's zone, formulas defused, and the export recorded", func(t *testing.T) {
		before := lastAuditID(t, w.clinic)
		got, file, link := exportAudit(t, w.anon.Storage, w.adaC, w.a.Org, url.Values{"tz": {"America/New_York"}})
		// The link is the trust's own export, downloaded as an attachment for five minutes.
		if !strings.HasPrefix(link.Key, storage.ExportPrefix+w.a.Org.String()+"/") || link.Name != got.Name ||
			link.Expires != storage.ExportLife || got.ExpiresInSeconds != 300 {
			t.Errorf("link %+v, answer %+v", link, got)
		}
		if !strings.HasPrefix(got.Name, "audit-") || !strings.HasSuffix(got.Name, ".csv") || got.Bytes != int64(len(file)) {
			t.Errorf("answer %+v, file %d bytes", got, len(file))
		}
		recs, err := csv.NewReader(strings.NewReader(string(file))).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		if got.Rows != len(recs)-1 {
			t.Errorf("answer says %d rows, the file has %d", got.Rows, len(recs)-1)
		}
		// The header, the 510 rows and the earlier read of the log (written after its query).
		if len(recs) != 1+510+1 {
			t.Fatalf("%d records", len(recs))
		}
		head := strings.Join(recs[0], ",")
		if !strings.HasPrefix(head, "Time,Who,Email,Action,Hospital,Patients,Patient record IDs,Episode IDs,Route,Result") {
			t.Errorf("header %q", head)
		}
		if recs[1][3] != "Viewed the audit log" {
			t.Errorf("newest = %v", recs[1])
		}
		row := recs[2]
		if row[1] != `'=HYPERLINK("http://x")` || row[3] != "Opened an episode" || row[6] != w.ep.PatientID.String() ||
			row[7] != w.ep.ID.String() || row[9] != "200" {
			t.Errorf("row = %q", row)
		}
		at, err := time.Parse(time.RFC3339, row[0])
		if err != nil {
			t.Fatalf("time %q: %v", row[0], err)
		}
		if _, off := at.Zone(); off != -4*3600 && off != -5*3600 {
			t.Errorf("time %q is not New York's", row[0])
		}
		rows := auditRows(t, w.clinic, before)
		if len(rows) != 1 || rows[0].Action != "audit.export" || rows[0].Hospital != nil || *rows[0].User != w.ada.ID {
			t.Errorf("export rows = %+v", rows)
		}
	})
	t.Run("the CSV takes the list's filters", func(t *testing.T) {
		if recs := exportedCSV(t, w.anon.Storage, w.adaC, w.a.Org, url.Values{"user": {"patient"}}); len(recs) != 1 {
			t.Errorf("records %d", len(recs))
		}
	})
	t.Run("no time zone: the deployment's", func(t *testing.T) {
		_, file, _ := exportAudit(t, w.anon.Storage, w.adaC, w.a.Org, nil)
		if !strings.Contains(string(file), "Opened an episode") {
			t.Errorf("csv = %.200s", file)
		}
	})
	t.Run("storage failing is an error, not an empty file", func(t *testing.T) {
		w.anon.Storage.FailPut(errors.New("the bucket is away"))
		defer w.anon.Storage.FailPut(nil)
		before := lastAuditID(t, w.clinic)
		w.adaC.Do("GET", auditPath(w.a.Org, url.Values{"format": {"csv"}}), nil).Want(t, http.StatusInternalServerError)
		// It is still recorded as an export, with what went wrong as its status.
		rows := auditRows(t, w.clinic, before)
		if len(rows) != 1 || rows[0].Action != "audit.export" || rows[0].Status != 500 {
			t.Errorf("rows %+v", rows)
		}
	})
}

// S49a (Rahul, 14 Nov): the log keeps every id a list showed; the CSV splits a row whose ids pass
// a spreadsheet cell's 32,767 characters (about 860 ids) across rows, "part 1 of N", so the file
// opens whole in Excel and LibreOffice.
func TestAuditCSVSplitsALongList(t *testing.T) {
	t.Parallel()
	w := newAuditWorld(t)
	var rowID int64
	err := w.db.QueryRow(t.Context(), `INSERT INTO audit_log (at, org_id, hospital_id, actor, user_id, action, route, status, patient_ids, episode_ids)
		SELECT now() - interval '1 hour', $1, $2, 'staff', $3, 'episode.list', 'GET /api/o/{oid}/h/{hid}/episodes', 200,
			array_agg(gen_random_uuid()), array_agg(gen_random_uuid())
		FROM generate_series(1, 900)
		RETURNING id`, w.a.Org, w.a.ID, w.cara.ID).Scan(&rowID)
	if err != nil {
		t.Fatal(err)
	}
	var patients, episodes []uuid.UUID
	if err := w.db.QueryRow(t.Context(), `SELECT patient_ids, episode_ids FROM audit_log WHERE id = $1`, rowID).Scan(&patients, &episodes); err != nil {
		t.Fatal(err)
	}

	recs := exportedCSV(t, w.anon.Storage, w.adaC, w.a.Org, url.Values{"user": {w.cara.ID.String()}})
	// The header and the list's two parts (900 ids of 36 characters and "; " is 34,198).
	if len(recs) != 3 {
		t.Fatalf("%d records, want the header and 2 parts", len(recs))
	}
	seenP, seenE := map[string]int{}, map[string]int{}
	for n, rec := range recs[1:] {
		if want := fmt.Sprintf("Listed episodes (part %d of 2)", n+1); rec[3] != want {
			t.Errorf("action %q, want %q", rec[3], want)
		}
		if rec[0] != recs[1][0] || rec[1] != recs[1][1] || rec[2] != recs[1][2] || rec[4] != recs[1][4] || rec[8] != recs[1][8] || rec[9] != "200" {
			t.Errorf("part %d isn't the same request: %q", n+1, rec)
		}
		for _, c := range rec {
			if len([]rune(c)) > 32767 {
				t.Errorf("part %d has a cell of %d characters", n+1, len([]rune(c)))
			}
		}
		names, pids := strings.Split(rec[5], "; "), strings.Split(rec[6], "; ")
		if len(names) != len(pids) {
			t.Errorf("part %d: %d names beside %d ids", n+1, len(names), len(pids))
		}
		for _, id := range pids {
			seenP[id]++
		}
		for _, id := range strings.Split(rec[7], "; ") {
			seenE[id]++
		}
	}
	for what, c := range map[string]struct {
		ids  []uuid.UUID
		seen map[string]int
	}{"patient": {patients, seenP}, "episode": {episodes, seenE}} {
		if len(c.seen) != len(c.ids) {
			t.Errorf("%d %s ids in the CSV, want %d", len(c.seen), what, len(c.ids))
		}
		for _, id := range c.ids {
			if c.seen[id.String()] != 1 {
				t.Errorf("%s %s is in the CSV %d times", what, id, c.seen[id.String()])
			}
		}
	}

	// The log itself still holds every id on its one row.
	var nP, nE int
	if err := w.db.QueryRow(t.Context(), `SELECT cardinality(patient_ids), cardinality(episode_ids) FROM audit_log WHERE id = $1`, rowID).Scan(&nP, &nE); err != nil {
		t.Fatal(err)
	}
	if nP != 900 || nE != 900 {
		t.Errorf("the audit row holds %d patients and %d episodes, want 900 each", nP, nE)
	}
	// The screen's list is as before: one row, its counts whole.
	l := getAudit(t, w.adaC, w.a.Org, url.Values{"user": {w.cara.ID.String()}})
	if len(l.Rows) != 1 || l.Rows[0].EpisodeCount != 900 || l.Rows[0].PatientCount != 900 {
		t.Errorf("screen rows %+v", l.Rows)
	}
}

// The export over API Gateway's 6 MB answer limit, which is what S64 fixes: the file no longer
// comes back as the response, so its size is storage's business. This also measures how long one
// takes, against API Gateway's 30 seconds and the Lambda's 25 (the brief asks for the figure; it is
// in build-notes.md).
func TestAuditExportOverSixMegabytes(t *testing.T) {
	t.Parallel()
	w := newAuditWorld(t)
	const rows = 60_000
	_, err := w.db.Exec(t.Context(), `INSERT INTO audit_log (at, org_id, hospital_id, actor, user_id, action, route, status, patient_ids, episode_ids)
		SELECT now() - make_interval(secs => n), $1, $2, 'staff', $3, 'episode.view', 'GET /api/o/{oid}/h/{hid}/episodes/{eid}', 200,
			ARRAY[$4::uuid], ARRAY[$5::uuid]
		FROM generate_series(1, $6) AS n`, w.a.Org, w.a.ID, w.cara.ID, w.ep.PatientID, w.ep.ID, rows)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	got, file, _ := exportAudit(t, w.anon.Storage, w.adaC, w.a.Org, url.Values{"user": {w.cara.ID.String()}})
	took := time.Since(start)
	if got.Rows != rows || got.Bytes < 6<<20 {
		t.Errorf("answer %+v, want %d rows over 6 MB", got, rows)
	}
	if int64(len(file)) != got.Bytes {
		t.Errorf("storage holds %d bytes, the answer says %d", len(file), got.Bytes)
	}
	// Last-line check that nothing was lost between the pages (auditExportPage is 2000).
	recs, err := csv.NewReader(strings.NewReader(string(file))).ReadAll()
	if err != nil || len(recs) != rows+1 {
		t.Fatalf("%d records, err %v", len(recs), err)
	}
	for n, rec := range recs[1:] {
		if rec[3] != "Opened an episode" {
			t.Fatalf("record %d = %q", n+1, rec)
		}
	}
	t.Logf("%d rows, %d bytes, %s", got.Rows, got.Bytes, took.Round(time.Millisecond))
	if took > 25*time.Second {
		t.Errorf("the export took %s, past the Lambda's 25 seconds", took)
	}
}

// Another trust's admin can't reach a trust's export: each trust's exports are under its own key
// prefix, and the route itself is refused (the five cases above).
func TestAuditExportIsTheTrustsOwn(t *testing.T) {
	t.Parallel()
	w := newAuditWorld(t)
	_, _, ours := exportAudit(t, w.anon.Storage, w.adaC, w.a.Org, nil)
	_, _, theirs := exportAudit(t, w.anon.Storage, w.beaC, w.b.Org, nil)
	if !strings.HasPrefix(ours.Key, storage.ExportPrefix+w.a.Org.String()+"/") ||
		!strings.HasPrefix(theirs.Key, storage.ExportPrefix+w.b.Org.String()+"/") {
		t.Errorf("keys %s and %s", ours.Key, theirs.Key)
	}
	refused(t, w.beaC.Do("GET", auditPath(w.a.Org, url.Values{"format": {"csv"}}), nil), http.StatusNotFound)
}

// The export through the local store (STORAGE=local, make dev), end to end: the link its own dev
// route serves, as an attachment under the file's name.
func TestAuditExportWithTheLocalStore(t *testing.T) {
	t.Parallel()
	c, fx := apitest.NewWith(t, apitest.Options{LocalFiles: true})
	h := fx.Hospital(t)
	ada := fx.TrustUser(t, h.Org, "admin")
	cara := fx.User(t, h, "clinician")
	hq := fx.PublishedHQ(t, h, fx.TrustUser(t, h.Org, "super_clinician"), "workflow.json")
	e := fx.Episode(t, hq, cara)
	c.LoginAs(t, cara).Do("GET", h.Path("/episodes/"+e.ID.String()), nil).Want(t, http.StatusOK)

	r := c.LoginAs(t, ada).Do("GET", "/api/o/"+h.Org.String()+"/audit?format=csv", nil)
	r.Want(t, http.StatusOK)
	var got auditExport
	r.Decode(t, &got)
	if got.Rows == 0 || got.URL == "" {
		t.Fatalf("export %+v", got)
	}
	file := c.NewBrowser(t).Do("GET", got.URL, nil) // the link needs no sign-in, as S3's presigned one doesn't
	file.Want(t, http.StatusOK)
	if file.Header("Content-Disposition") != `attachment; filename=`+got.Name ||
		!strings.HasPrefix(file.Header("Content-Type"), "text/csv") {
		t.Errorf("headers %q %q", file.Header("Content-Disposition"), file.Header("Content-Type"))
	}
	if !strings.Contains(string(file.Body), "Opened an episode") || int64(len(file.Body)) != got.Bytes {
		t.Errorf("file (%d bytes, the answer says %d): %.200s", len(file.Body), got.Bytes, file.Body)
	}
}
