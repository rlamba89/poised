//go:build integration

package httpapi_test

import (
	"fmt"
	"net/http"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// Preopsis support (plan C10, session S65; OPS-06, Rahul 29 Dec 2026). A platform admin with no
// membership of a trust may view every trust and everything in it, at any time, without asking or
// telling the trust — view only, and every view is in that trust's own audit log as "Preopsis
// support". It replaces the rule since S10 that a platform admin sees no patient data.

// supportViewOnly and supportNoExport are what support is told; the words are asserted so that a
// change to them is a change to the test too.
const (
	supportViewOnly = "Preopsis support can look but not change anything."
	supportNoExport = "Preopsis support can't download exports."
)

type supportWorld struct {
	c    *apitest.Client
	fx   *apitest.Fixtures
	a1   apitest.Hospital // Trust A, hospital 1
	a2   apitest.Hospital // Trust A, hospital 2
	b1   apitest.Hospital // Trust B
	sam  apitest.User     // a platform admin in no trust
	ada  apitest.User     // Trust A's whole-trust admin
	bea  apitest.User     // Trust B's whole-trust admin
	cara apitest.User     // a clinician at Trust A's hospital 1 only

	samC, adaC, beaC, caraC *apitest.Client
	hq                      apitest.HQ
	ep                      apitest.Episode
}

func newSupportWorld(t *testing.T) *supportWorld {
	t.Helper()
	// LocalFiles: the audit log's export writes to the file store, and one test downloads it.
	c, fx := apitest.NewWith(t, apitest.Options{LocalFiles: true})
	w := &supportWorld{c: c, fx: fx, a1: fx.Hospital(t), b1: fx.Hospital(t)}
	w.a2 = fx.HospitalIn(t, w.a1.Org)
	w.sam = fx.PlatformAdmin(t)
	w.ada = fx.TrustUser(t, w.a1.Org, "admin")
	w.bea = fx.TrustUser(t, w.b1.Org, "admin")
	w.cara = fx.User(t, w.a1, "clinician")
	w.samC, w.adaC, w.beaC, w.caraC = c.LoginAs(t, w.sam), c.LoginAs(t, w.ada), c.LoginAs(t, w.bea), c.LoginAs(t, w.cara)
	w.hq = fx.PublishedHQ(t, w.a1, w.ada, "workflow.json")
	w.ep = fx.Episode(t, w.hq, w.ada)
	return w
}

// --- Reading -------------------------------------------------------------------------------

// The five cases, plus the brief's own: support reads at two trusts, and a member of one trust who
// isn't a platform admin still gets a 404 at another.
func TestSupportReadsEveryTrust(t *testing.T) {
	w := newSupportWorld(t)
	bHQ := w.fx.PublishedHQ(t, w.b1, w.bea, "basic.json")
	bEp := w.fx.Episode(t, bHQ, w.bea)

	t.Run("happy path: a platform admin reads a trust they aren't a member of", func(t *testing.T) {
		for _, p := range []string{
			orgPath(w.a1.Org, "/episodes"), orgPath(w.a1.Org, "/staff"), orgPath(w.a1.Org, "/settings"),
			orgPath(w.a1.Org, "/audit"), orgPath(w.a1.Org, "/procedures"), orgPath(w.a1.Org, "/retention"),
			at(w.a1, "/episodes"), at(w.a1, "/patients?q=Patient"), at(w.a1, "/questionnaires"),
			at(w.a1, "/episodes/"+w.ep.ID.String()), at(w.a1, "/episodes/"+w.ep.ID.String()+"/hq"),
			at(w.a1, "/episodes/"+w.ep.ID.String()+"/tasks"), at(w.a1, "/episodes/"+w.ep.ID.String()+"/files"),
			at(w.a1, "/patients/"+w.ep.PatientID.String()),
		} {
			if r := w.samC.Do("GET", p, nil); r.Code != http.StatusOK {
				t.Errorf("GET %s = %s, want 200", p, r)
			}
		}
	})
	t.Run("the same at a second trust", func(t *testing.T) {
		w.samC.Do("GET", at(w.b1, "/episodes/"+bEp.ID.String()), nil).Want(t, http.StatusOK)
		w.samC.Do("GET", orgPath(w.b1.Org, "/audit"), nil).Want(t, http.StatusOK)
	})
	t.Run("no sign-in", func(t *testing.T) {
		w.c.Do("GET", at(w.a1, "/episodes"), nil).Want(t, http.StatusUnauthorized)
	})
	t.Run("wrong role: a member of one trust is still a stranger at another", func(t *testing.T) {
		// Ada runs the whole of Trust A and is no platform admin, so Trust B stays hidden (NFR-04).
		for _, p := range []string{orgPath(w.b1.Org, "/episodes"), at(w.b1, "/episodes"), at(w.b1, "/episodes/"+bEp.ID.String())} {
			refused(t, w.adaC.Do("GET", p, nil), http.StatusNotFound)
		}
		refused(t, w.caraC.Do("GET", orgPath(w.b1.Org, "/audit"), nil), http.StatusNotFound)
	})
	t.Run("another trust's data: support in Trust A can't reach Trust B's episode", func(t *testing.T) {
		// Support is a whole-trust admin of the trust in the path, no more: the episode is read
		// with its trust, so another trust's id is a 404 as it is for the trust's own admins.
		refused(t, w.samC.Do("GET", at(w.a1, "/episodes/"+bEp.ID.String()), nil), http.StatusNotFound)
		refused(t, w.samC.Do("GET", at(w.a1, "/patients/"+bEp.PatientID.String()), nil), http.StatusNotFound)
	})
	t.Run("invalid input: a made-up trust or hospital is still not found", func(t *testing.T) {
		made := uuid.New()
		refused(t, w.samC.Do("GET", orgPath(made, "/episodes"), nil), http.StatusNotFound)
		refused(t, w.samC.Do("GET", "/api/o/"+w.a1.Org.String()+"/h/"+made.String()+"/episodes", nil), http.StatusNotFound)
		// A hospital of another trust, under this trust's path: not this trust's hospital.
		refused(t, w.samC.Do("GET", "/api/o/"+w.a1.Org.String()+"/h/"+w.b1.ID.String()+"/episodes", nil), http.StatusNotFound)
		for _, p := range badIDs(w.a1, "/episodes") {
			refused(t, w.samC.Do("GET", p, nil), http.StatusNotFound)
		}
	})
}

// A suspended trust can still be viewed: that's often when support is needed (the brief).
func TestSupportReadsASuspendedTrust(t *testing.T) {
	w := newSupportWorld(t)
	w.samC.Do("PATCH", "/api/admin/orgs/"+w.a1.Org.String(), map[string]any{"status": "suspended"}).Want(t, http.StatusOK)

	w.samC.Do("GET", at(w.a1, "/episodes/"+w.ep.ID.String()), nil).Want(t, http.StatusOK)
	w.samC.Do("GET", orgPath(w.a1.Org, "/audit"), nil).Want(t, http.StatusOK)
}

// A-21: losing the platform_admins row takes effect at the next click, as it does for the console.
func TestSupportEndsWhenThePlatformAdminRowGoes(t *testing.T) {
	w := newSupportWorld(t)
	w.samC.Do("GET", at(w.a1, "/episodes"), nil).Want(t, http.StatusOK)

	if _, err := w.c.DB.Exec(t.Context(), `DELETE FROM platform_admins WHERE user_id = $1`, w.sam.ID); err != nil {
		t.Fatal(err)
	}
	refused(t, w.samC.Do("GET", at(w.a1, "/episodes"), nil), http.StatusNotFound)
	refused(t, w.samC.Do("GET", orgPath(w.a1.Org, "/episodes"), nil), http.StatusNotFound)
}

// A platform admin who is also a member of a trust keeps that role there, changes included; support
// applies only where they have none (the brief).
func TestAPlatformAdminWhoIsAlsoAMemberKeepsTheirRole(t *testing.T) {
	w := newSupportWorld(t)
	w.fx.TrustMember(t, w.sam, w.a1.Org, "admin")

	// At Trust A he is its admin, so he may change things.
	w.samC.Do("POST", at(w.a1, "/episodes/"+w.ep.ID.String()+"/notes"),
		map[string]any{"text": "A note from a real membership."}).Want(t, http.StatusCreated)
	if n := count(t, w.c.DB, `SELECT count(*) FROM audit_log WHERE org_id = $1 AND support`, w.a1.Org); n != 0 {
		t.Errorf("%d support rows for a member's own request", n)
	}
	// At Trust B, where he has no membership, he is support and may change nothing.
	r := w.samC.Do("POST", at(w.b1, "/episodes"), map[string]any{"firstName": "No"})
	refused(t, r, http.StatusForbidden)
	if r.Message() != supportViewOnly {
		t.Errorf("message = %q, want %q", r.Message(), supportViewOnly)
	}
}

// A membership reaches only where it reaches: a platform admin who is a clinician at one hospital
// works there as that clinician, and is support at the trust's other hospitals. The browser decides
// the same way (apps/web/src/features/support/support.ts's supportNeeded).
func TestAPlatformAdminAtOneHospitalIsSupportAtTheOthers(t *testing.T) {
	w := newSupportWorld(t)
	w.fx.Member(t, w.sam, w.a1, "clinician")
	a2Ep := w.fx.EpisodeAt(t, w.hq, w.a2, w.ada)

	// At Hospital A1 he is its clinician: he may add a note, and no row says support.
	w.samC.Do("POST", at(w.a1, "/episodes/"+w.ep.ID.String()+"/notes"),
		map[string]any{"text": "His own hospital."}).Want(t, http.StatusCreated)
	// At Hospital A2 of the same trust he has no role, so he is support: read yes, change no.
	w.samC.Do("GET", at(w.a2, "/episodes/"+a2Ep.ID.String()), nil).Want(t, http.StatusOK)
	refused(t, w.samC.Do("POST", at(w.a2, "/episodes/"+a2Ep.ID.String()+"/notes"),
		map[string]any{"text": "Not his hospital."}), http.StatusForbidden)
	if n := count(t, w.c.DB, `SELECT count(*) FROM audit_log WHERE org_id = $1 AND support AND hospital_id = $2`,
		w.a1.Org, w.a1.ID); n != 0 {
		t.Errorf("%d support rows at his own hospital", n)
	}
	if n := count(t, w.c.DB, `SELECT count(*) FROM audit_log WHERE org_id = $1 AND support AND hospital_id = $2`,
		w.a1.Org, w.a2.ID); n == 0 {
		t.Error("no support rows at the trust's other hospital")
	}
}

// --- View only -----------------------------------------------------------------------------

// Every route that isn't a read is refused, walked from the router's own list so a new route can't
// be missed, and each refusal is in the trust's log.
func TestSupportIsRefusedEveryChange(t *testing.T) {
	w := newSupportWorld(t)
	routes := trustRoutes(t)
	changes := 0
	for _, rt := range routes {
		if rt.method == "GET" {
			continue
		}
		changes++
		path := rt.fill(w.a1)
		r := w.samC.Do(rt.method, path, map[string]any{})
		if r.Code != http.StatusForbidden || r.Message() != supportViewOnly {
			t.Errorf("%s %s = %s, want 403 %q", rt.method, rt.pattern, r, supportViewOnly)
		}
	}
	if changes < 40 { // a sanity check on the list itself, not on support
		t.Fatalf("only %d routes that change something were found in router.go", changes)
	}
	// One row per refusal, in the trust's own log, naming the route that was tried.
	if n := count(t, w.c.DB, `SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = 'support.refused' AND status = 403`,
		w.a1.Org); n != changes {
		t.Errorf("%d support.refused rows, want %d", n, changes)
	}
	if n := count(t, w.c.DB, `SELECT count(*) FROM audit_log WHERE action = 'support.refused' AND (NOT support OR user_id <> $1)`,
		w.sam.ID); n != 0 {
		t.Errorf("%d refusal rows that don't name Preopsis support and the person", n)
	}
}

// The bulk exports are refused: looking into a problem doesn't need them (the brief).
func TestSupportCannotExport(t *testing.T) {
	w := newSupportWorld(t)
	t.Run("the audit log's CSV", func(t *testing.T) {
		r := w.samC.Do("GET", orgPath(w.a1.Org, "/audit?format=csv"), nil)
		refused(t, r, http.StatusForbidden)
		if r.Message() != supportNoExport {
			t.Errorf("message = %q, want %q", r.Message(), supportNoExport)
		}
		// The screen itself is still open.
		w.samC.Do("GET", orgPath(w.a1.Org, "/audit"), nil).Want(t, http.StatusOK)
		// The refusal is recorded as the export it was.
		if n := count(t, w.c.DB, `SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = 'audit.export' AND status = 403 AND support`,
			w.a1.Org); n != 1 {
			t.Errorf("the refused export isn't in the log as one")
		}
	})
	t.Run("the PROMs report's CSV", func(t *testing.T) {
		// PROMs are off for this trust, so the report is 403 either way; with them on the CSV is
		// refused by name. Switching them on is the console's own route.
		w.samC.Do("PATCH", "/api/admin/orgs/"+w.a1.Org.String(),
			map[string]any{"optIns": map[string]any{"feature.proms": true}}).Want(t, http.StatusOK)
		r := w.samC.Do("GET", orgPath(w.a1.Org, "/proms/report.csv?procedureId="+uuid.New().String()+"&from=2026-01-01&to=2026-02-01"), nil)
		refused(t, r, http.StatusForbidden)
		if r.Message() != supportNoExport {
			t.Errorf("message = %q, want %q", r.Message(), supportNoExport)
		}
	})
}

// --- A read changes nothing ------------------------------------------------------------------

// Some GETs write: the first open of an HQ form joins the patient's account and pre-fills it. A
// support visit must leave every row as it was, except the audit log (the brief).
func TestSupportReadChangesNoRow(t *testing.T) {
	w := newSupportWorld(t)
	// An earlier submitted HQ at the same trust, so there is something to pre-fill from (S25).
	earlier := w.fx.EpisodeOf(t, w.hq, w.a1, w.ep.PatientID, w.ada, "")
	w.adaC.Do("PUT", at(w.a1, "/episodes/"+earlier.ID.String()+"/patient-form/answers/"+w.hq.Chapters[0].String()),
		map[string]any{"revision": 0, "data": map[string]any{}}).Want(t, http.StatusOK)

	before := tableHashes(t, w.c.DB)
	for _, p := range []string{
		at(w.a1, "/episodes/"+w.ep.ID.String()),
		at(w.a1, "/episodes/"+w.ep.ID.String()+"/hq"),
		at(w.a1, "/episodes/"+w.ep.ID.String()+"/patient-form"), // joins and pre-fills for the trust's own staff
		at(w.a1, "/episodes/"+w.ep.ID.String()+"/tasks"),
		at(w.a1, "/episodes/"+w.ep.ID.String()+"/files"),
		at(w.a1, "/episodes/"+w.ep.ID.String()+"/information"),
		at(w.a1, "/episodes/"+w.ep.ID.String()+"/observations"),
		at(w.a1, "/episodes/"+w.ep.ID.String()+"/assessments"),
		at(w.a1, "/patients/"+w.ep.PatientID.String()),
		at(w.a1, "/episodes"), at(w.a1, "/patients?q=Patient"), at(w.a1, "/worklists"),
		orgPath(w.a1.Org, "/episodes"), orgPath(w.a1.Org, "/audit"), orgPath(w.a1.Org, "/retention"),
		orgPath(w.a1.Org, "/settings"), orgPath(w.a1.Org, "/staff"),
	} {
		if r := w.samC.Do("GET", p, nil); r.Code != http.StatusOK {
			t.Errorf("GET %s = %s, want 200", p, r)
		}
	}
	for table, after := range tableHashes(t, w.c.DB) {
		if before[table] != after {
			t.Errorf("support's reads changed %s", table)
		}
	}
	// And the one that would have written: no pre-filled answers, no account joined.
	if n := count(t, w.c.DB, `SELECT count(*) FROM episode_answers WHERE episode_form_id = $1`, w.ep.FormID); n != 0 {
		t.Errorf("%d answer rows written by support's read of the patient's form", n)
	}
	if n := count(t, w.c.DB, `SELECT count(*) FROM episode_forms WHERE id = $1 AND prefilled_at IS NOT NULL`, w.ep.FormID); n != 0 {
		t.Error("support's read pre-filled the form")
	}
	// The trust's own staff still get the pre-fill: support's visit didn't use it up (S28).
	w.adaC.Do("GET", at(w.a1, "/episodes/"+w.ep.ID.String()+"/patient-form"), nil).Want(t, http.StatusOK)
	if n := count(t, w.c.DB, `SELECT count(*) FROM episode_forms WHERE id = $1 AND prefilled_at IS NOT NULL`, w.ep.FormID); n != 1 {
		t.Error("the trust's own staff no longer pre-fill the form")
	}
}

// tableHashes is one hash of every table's contents, so a test can say that a request changed
// nothing at all. The audit log is left out (support's reads are meant to be in it), and so are the
// staff sessions, which every request touches by design (S63).
func tableHashes(t *testing.T, pool *pgxpool.Pool) map[string]string {
	t.Helper()
	skip := []string{"audit_log", "goose_db_version", "staff_sessions"}
	rows, err := pool.Query(t.Context(),
		`SELECT tablename FROM pg_tables WHERE schemaname = 'public' AND NOT tablename = ANY($1::text[]) ORDER BY tablename`, skip)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(tables) < 30 {
		t.Fatalf("only %d tables found", len(tables))
	}
	out := map[string]string{}
	for _, name := range tables {
		var hash string
		q := fmt.Sprintf(`SELECT coalesce(md5(string_agg(x::text, '|' ORDER BY x::text)), '') FROM %q x`, name)
		if err := pool.QueryRow(t.Context(), q).Scan(&hash); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out[name] = hash
	}
	return out
}

// --- The trust's audit log --------------------------------------------------------------------

// Every view is in the trust's log as "Preopsis support" with the person's name, on the screen and
// in the export, and can be filtered by (the brief; Rahul's answer 4).
func TestSupportInTheTrustsAuditLog(t *testing.T) {
	w := newSupportWorld(t)
	w.samC.Do("GET", at(w.a1, "/episodes/"+w.ep.ID.String()), nil).Want(t, http.StatusOK)
	refused(t, w.samC.Do("POST", at(w.a1, "/episodes/"+w.ep.ID.String()+"/notes"), map[string]any{"text": "no"}), http.StatusForbidden)
	w.adaC.Do("GET", at(w.a1, "/episodes/"+w.ep.ID.String()), nil).Want(t, http.StatusOK) // the trust's own admin

	type row struct {
		Action, ActionLabel, UserName string
		Support                       bool
		Status                        int
	}
	type page struct {
		Rows  []row
		Users []struct{ ID, Name string }
	}
	read := func(c *apitest.Client, query string) page {
		t.Helper()
		r := c.Do("GET", orgPath(w.a1.Org, "/audit"+query), nil)
		r.Want(t, http.StatusOK)
		var p page
		r.Decode(t, &p)
		return p
	}

	t.Run("the trust's admin sees who it was and that it was us", func(t *testing.T) {
		p := read(w.adaC, "")
		var mine []row
		for _, r := range p.Rows {
			if r.Support {
				mine = append(mine, r)
			}
		}
		if len(mine) != 2 {
			t.Fatalf("support rows = %+v", p.Rows)
		}
		for _, r := range mine {
			if !strings.Contains(r.UserName, "Preopsis support") || !strings.Contains(r.UserName, w.sam.Name) {
				t.Errorf("row names %q, want Preopsis support and %q", r.UserName, w.sam.Name)
			}
		}
		// The refused change is there too, with its route and a 403.
		if !slices.ContainsFunc(mine, func(r row) bool { return r.Action == "support.refused" && r.Status == 403 }) {
			t.Errorf("the refused change isn't in the log: %+v", mine)
		}
		// Ada's own row is not support's.
		if slices.ContainsFunc(p.Rows, func(r row) bool { return r.Support && r.UserName == w.ada.Name }) {
			t.Error("the trust's own admin is marked as Preopsis support")
		}
	})
	t.Run("the Who filter has an option for us, and uses it", func(t *testing.T) {
		p := read(w.adaC, "")
		if !slices.ContainsFunc(p.Users, func(u struct{ ID, Name string }) bool { return u.ID == "support" && u.Name == "Preopsis support" }) {
			t.Errorf("the Who filter has no Preopsis support option: %+v", p.Users)
		}
		only := read(w.adaC, "?user=support")
		if len(only.Rows) != 2 {
			t.Fatalf("?user=support gave %d rows, want 2", len(only.Rows))
		}
		for _, r := range only.Rows {
			if !r.Support {
				t.Errorf("?user=support returned a row that isn't ours: %+v", r)
			}
		}
	})
	t.Run("the export names us in its Who column", func(t *testing.T) {
		r := w.adaC.Do("GET", orgPath(w.a1.Org, "/audit?format=csv&user=support"), nil)
		r.Want(t, http.StatusOK)
		var out struct{ URL, Name string }
		r.Decode(t, &out)
		csv := w.adaC.NewBrowser(t).Do("GET", out.URL, nil) // the link needs no sign-in, as S3's does not
		csv.Want(t, http.StatusOK)
		if !strings.Contains(string(csv.Body), "Preopsis support: "+w.sam.Name) {
			t.Errorf("the CSV doesn't name Preopsis support:\n%s", csv.Body)
		}
	})
	t.Run("a second trust's log holds only its own", func(t *testing.T) {
		r := w.beaC.Do("GET", orgPath(w.b1.Org, "/audit"), nil)
		r.Want(t, http.StatusOK)
		var p page
		r.Decode(t, &p)
		for _, row := range p.Rows {
			if row.Support {
				t.Errorf("Trust B's log holds a support row it shouldn't: %+v", row)
			}
		}
	})
}

// The trust's log says what was done (test report 1, finding 3): support opening the patient's form
// read it, and filled nothing in. The trust's own staff opening the same form keep S14's words.
func TestSupportOpeningThePatientsFormIsARead(t *testing.T) {
	w := newSupportWorld(t)
	form := at(w.a1, "/episodes/"+w.ep.ID.String()+"/patient-form")
	w.samC.Do("GET", form, nil).Want(t, http.StatusOK)
	w.caraC.Do("GET", form, nil).Want(t, http.StatusOK)

	r := w.adaC.Do("GET", orgPath(w.a1.Org, "/audit"), nil)
	r.Want(t, http.StatusOK)
	var p struct {
		Rows []struct {
			Action, ActionLabel string
			Support             bool
		}
	}
	r.Decode(t, &p)
	got := map[bool]string{}
	for _, row := range p.Rows {
		if row.Action == "behalf.view" {
			got[row.Support] = row.ActionLabel
		}
	}
	if want := "Looked at the patient's HQ"; got[true] != want {
		t.Errorf("support's row says %q, want %q", got[true], want)
	}
	if want := "Opened the patient's HQ to fill in for them"; got[false] != want {
		t.Errorf("the clinician's row says %q, want %q", got[false], want)
	}
}

// Support reads every one of the trust's document templates, each hospital's own too, and is told
// it may change none and make none (test report 1, finding 4). The trust's admin still may.
func TestSupportReadsDocumentTemplates(t *testing.T) {
	w := newSupportWorld(t)
	path := orgPath(w.a1.Org, "/document-templates")
	blocks := []map[string]any{{"kind": "header"}}
	for _, b := range []map[string]any{
		{"name": "Every hospital's", "blocks": blocks},
		{"name": "One hospital's", "blocks": blocks, "hospitalId": w.a2.ID},
	} {
		w.adaC.Do("POST", path, b).Want(t, http.StatusCreated)
	}
	type list struct {
		Templates []struct {
			Name     string
			Platform bool
			Editable bool
		}
		Hospitals     []struct{ ID string }
		EveryHospital bool
	}
	read := func(c *apitest.Client) (out list, own int, editable int) {
		t.Helper()
		r := c.Do("GET", path, nil)
		r.Want(t, http.StatusOK)
		r.Decode(t, &out)
		for _, x := range out.Templates {
			if !x.Platform {
				own++
			}
			if x.Editable {
				editable++
			}
		}
		return
	}
	if got, own, editable := read(w.samC); own != 2 || editable != 0 || got.EveryHospital || len(got.Hospitals) != 0 {
		t.Errorf("support: %d of the trust's own, %d editable, everyHospital %v, %d hospitals; want 2, 0, false, 0",
			own, editable, got.EveryHospital, len(got.Hospitals))
	}
	if got, own, editable := read(w.adaC); own != 2 || editable != 2 || !got.EveryHospital || len(got.Hospitals) != 2 {
		t.Errorf("the trust's admin: %d own, %d editable, everyHospital %v, %d hospitals; want 2, 2, true, 2",
			own, editable, got.EveryHospital, len(got.Hospitals))
	}
}

// No patient-data read of support's goes unrecorded: every audited route support reached has a row
// (the brief, "Check that no patient-data read goes unrecorded").
func TestSupportsReadsAreAllRecorded(t *testing.T) {
	w := newSupportWorld(t)
	reads := map[string]string{
		at(w.a1, "/episodes/"+w.ep.ID.String()):          "episode.view",
		at(w.a1, "/episodes/"+w.ep.ID.String()+"/hq"):    "answers.view",
		at(w.a1, "/episodes/"+w.ep.ID.String()+"/tasks"): "task.list",
		at(w.a1, "/episodes/"+w.ep.ID.String()+"/files"): "file.list",
		at(w.a1, "/patients/"+w.ep.PatientID.String()):   "patient.view",
		at(w.a1, "/patients?q=Patient"):                  "patient.search",
		at(w.a1, "/episodes"):                            "episode.list",
		orgPath(w.a1.Org, "/episodes"):                   "episode.list_trust",
		orgPath(w.a1.Org, "/audit"):                      "audit.view",
	}
	paths := make([]string, 0, len(reads))
	for p := range reads {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		action := reads[p]
		w.samC.Do("GET", p, nil).Want(t, http.StatusOK)
		if n := count(t, w.c.DB, `SELECT count(*) FROM audit_log WHERE org_id = $1 AND action = $2 AND support AND user_id = $3`,
			w.a1.Org, action, w.sam.ID); n == 0 {
			t.Errorf("GET %s wrote no %s row for Preopsis support", p, action)
		}
	}
}

// --- The router's own list ----------------------------------------------------------------

// Every route that reads or changes patient data writes its audit row (S11, STF-06), so support's
// reads are all recorded by construction — not route by route. This walks the router's own table
// and fails if a patient-data route is added without `audited`, which is what the brief asks
// ("Check that no patient-data read goes unrecorded").
func TestEveryPatientDataRouteIsAudited(t *testing.T) {
	src, err := os.ReadFile("router.go")
	if err != nil {
		t.Fatal(err)
	}
	// Patient data lives under an episode or a patient record. Everything else a hospital reads —
	// the HQs it may use, its worklists' labels and counts, its document templates — names no
	// patient and isn't audited, as S11 settled.
	patientData := regexp.MustCompile(`/(episodes|patients)\b`)
	checked := 0
	// A route's handlers may run onto the next line, so each match is read with what follows it,
	// up to the end of its own statement.
	for _, at := range routeLine.FindAllStringSubmatchIndex(string(src), -1) {
		method, pattern := string(src[at[2]:at[3]]), string(src[at[4]:at[5]])
		if !patientData.MatchString(pattern) {
			continue
		}
		checked++
		rest := string(src[at[1]:min(at[1]+300, len(src))])
		if statement, _, ok := strings.Cut(rest, "\n\tmux."); ok {
			rest = statement
		}
		if !strings.Contains(rest, "s.audited(") {
			t.Errorf("%s %s reads or changes patient data and isn't audited", method, pattern)
		}
	}
	if checked < 40 {
		t.Fatalf("only %d patient-data routes were checked: the list is being read wrongly", checked)
	}
}

// staffRoute is one line of the router's table: its method and pattern.
type staffRoute struct{ method, pattern string }

// fill turns the pattern into a path at h: the trust and hospital are real, every other id is
// made up, because a refusal in the access check comes before any handler looks at them.
func (rt staffRoute) fill(h apitest.Hospital) string {
	p := strings.ReplaceAll(rt.pattern, "{oid}", h.Org.String())
	p = strings.ReplaceAll(p, "{hid}", h.ID.String())
	return regexp.MustCompile(`\{[a-z]+\}`).ReplaceAllStringFunc(p, func(string) string { return uuid.New().String() })
}

var routeLine = regexp.MustCompile(`mux\.HandleFunc\("(GET|POST|PUT|PATCH|DELETE) (/api/o/[^"]+)"`)

// trustRoutes reads the router's own table, so a route added without a test is still walked. It
// reads router.go, where every route is one mux.HandleFunc line (the package's own directory is a
// test's working directory).
func trustRoutes(t *testing.T) []staffRoute {
	t.Helper()
	src, err := os.ReadFile("router.go")
	if err != nil {
		t.Fatal(err)
	}
	var out []staffRoute
	for _, m := range routeLine.FindAllStringSubmatch(string(src), -1) {
		out = append(out, staffRoute{method: m[1], pattern: m[2]})
	}
	if len(out) < 80 {
		t.Fatalf("only %d /api/o routes found in router.go: the list is being read wrongly", len(out))
	}
	return out
}
