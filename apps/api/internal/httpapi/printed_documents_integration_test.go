//go:build integration

package httpapi_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// Documents on paper (plan C9, session S55; DOC-02, D-3):
//   - the hospital setting documents.default: the template the POA Summary's Print opens (S55
//     answers 2), Preopsis's "Full POA" until an admin chooses one; a retired or missing one falls
//     back to it. The default is always offered at the hospital, with `default: true`;
//   - POST …/episodes/{eid}/documents/{tid}/printed: one audit row (document.print) each time a
//     clinician presses Print or Download PDF (S55 answers 3), naming the episode and template.

type offeredTemplate struct {
	ID       uuid.UUID
	Platform bool
	Name     string
	Default  bool
}

func offeredList(t *testing.T, c *apitest.Client, h apitest.Hospital) []offeredTemplate {
	t.Helper()
	r := c.Do("GET", h.Path("/document-templates"), nil)
	r.Want(t, http.StatusOK)
	var got []offeredTemplate
	r.Decode(t, &got)
	return got
}

// defaultName is the offered template marked default, or "" if none is.
func defaultName(t *testing.T, c *apitest.Client, h apitest.Hospital) string {
	t.Helper()
	name := ""
	for _, x := range offeredList(t, c, h) {
		if x.Default {
			if name != "" {
				t.Errorf("two defaults offered: %q and %q", name, x.Name)
			}
			name = x.Name
		}
	}
	return name
}

// markPlatformDefault marks Preopsis's default document, as the seed marks "Full POA"
// (verification 1, V-2: it's found by this mark, not by its name).
func markPlatformDefault(t *testing.T, w *docWorld, id uuid.UUID) {
	t.Helper()
	if _, err := w.c.DB.Exec(t.Context(), `UPDATE document_templates SET platform_default = true WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
}

func setDefaultDocument(c *apitest.Client, org uuid.UUID, hospital *uuid.UUID, id any) *apitest.Resp {
	return c.Do("PATCH", settingsPath(org), map[string]any{"hospitalId": hospital, "values": map[string]any{"documents.default": id}})
}

func TestDefaultDocument(t *testing.T) {
	t.Parallel()
	w := newDocWorld(t)
	path := templatesPath(w.a1.Org, "")
	full := addTemplate(t, w.sam, adminTemplates, template("Full POA", nil))
	markPlatformDefault(t, w, full)
	gp := addTemplate(t, w.sam, adminTemplates, template("GP letter", nil))

	t.Run("Preopsis's Full POA until one is chosen, and always offered", func(t *testing.T) {
		if got := defaultName(t, w.cara, w.a1); got != "Full POA" {
			t.Errorf("default = %q, want Preopsis's Full POA", got)
		}
		// A1's own template means Preopsis's aren't offered there (S54), but the default still is.
		own := addTemplate(t, w.hank, path, template("A1 summary", &w.a1.ID))
		got := offeredList(t, w.cara, w.a1)
		if names := templateNamesOf(got); !slices.Equal(names, []string{"A1 summary", "Full POA"}) {
			t.Errorf("A1 is offered %q, want its own and the default", names)
		}
		if defaultName(t, w.cara, w.a1) != "Full POA" {
			t.Error("Full POA should still be A1's default")
		}

		// The hospital's own setting wins, and Preopsis's then go.
		setDefaultDocument(w.ada, w.a1.Org, &w.a1.ID, own.String()).Want(t, http.StatusOK)
		if names := templateNamesOf(offeredList(t, w.cara, w.a1)); !slices.Equal(names, []string{"A1 summary"}) {
			t.Errorf("A1 is offered %q", names)
		}
		if got := defaultName(t, w.cara, w.a1); got != "A1 summary" {
			t.Errorf("default = %q", got)
		}
		// A2 follows the trust, which has nothing set: Full POA.
		if got := defaultName(t, w.val, w.a2); got != "Full POA" {
			t.Errorf("A2's default = %q", got)
		}
		// The trust's default for every hospital: A2 follows it; A1 keeps its own.
		setDefaultDocument(w.ada, w.a1.Org, nil, gp.String()).Want(t, http.StatusOK)
		if got := defaultName(t, w.val, w.a2); got != "GP letter" {
			t.Errorf("A2's default = %q, want the trust's", got)
		}
		if got := defaultName(t, w.cara, w.a1); got != "A1 summary" {
			t.Errorf("A1's default = %q, want its own", got)
		}

		// Retired: back to Preopsis's Full POA.
		w.hank.Do("PATCH", path+"/"+own.String(), map[string]any{"retired": true, "revision": 1}).Want(t, http.StatusOK)
		if got := defaultName(t, w.cara, w.a1); got != "Full POA" {
			t.Errorf("with its default retired, A1's default = %q", got)
		}
		// Null: A1 follows the trust again.
		setDefaultDocument(w.ada, w.a1.Org, &w.a1.ID, nil).Want(t, http.StatusOK)
		if got := defaultName(t, w.cara, w.a1); got != "GP letter" {
			t.Errorf("following the trust, A1's default = %q", got)
		}
		setDefaultDocument(w.ada, w.a1.Org, nil, "").Want(t, http.StatusOK)
		if got := defaultName(t, w.cara, w.a1); got != "Full POA" {
			t.Errorf("with the trust's set to none, A1's default = %q", got)
		}
	})

	t.Run("the Settings page offers the templates", func(t *testing.T) {
		r := w.ada.Do("GET", settingsPath(w.a1.Org), nil)
		r.Want(t, http.StatusOK)
		var got struct {
			Defs []struct {
				Key, Kind, Level string
			}
			DocumentTemplates []struct {
				ID         uuid.UUID
				Name       string
				Platform   bool
				HospitalID *uuid.UUID
			}
		}
		r.Decode(t, &got)
		i := slices.IndexFunc(got.Defs, func(d struct{ Key, Kind, Level string }) bool { return d.Key == "documents.default" })
		if i < 0 || got.Defs[i].Kind != "documentTemplate" || got.Defs[i].Level != "hospital" {
			t.Fatalf("documents.default isn't a hospital setting of its own kind: %+v", got.Defs)
		}
		names := []string{}
		for _, d := range got.DocumentTemplates {
			names = append(names, d.Name)
			if d.ID == full && !d.Platform {
				t.Error("Full POA isn't marked Preopsis's")
			}
		}
		// Active ones only: A1 summary was retired above.
		if !slices.Equal(names, []string{"Full POA", "GP letter"}) {
			t.Errorf("choices = %q", names)
		}
	})

	t.Run("Preopsis's default is the template marked, whatever its name (verification 1, V-2)", func(t *testing.T) {
		// A platform admin renames it, and makes another called "Full POA".
		w.sam.Do("PATCH", adminTemplates+"/"+full.String(), map[string]any{"name": "Full POA (2026)", "revision": 1}).Want(t, http.StatusOK)
		other := addTemplate(t, w.sam, adminTemplates, template("Full POA", nil))
		if got := defaultName(t, w.val, w.a2); got != "Full POA (2026)" {
			t.Errorf("default = %q, want the marked one under its new name", got)
		}
		r := w.ada.Do("GET", settingsPath(w.a1.Org), nil)
		r.Want(t, http.StatusOK)
		var got struct {
			DocumentTemplates []struct {
				ID              uuid.UUID
				PlatformDefault bool
			}
		}
		r.Decode(t, &got)
		marked := []uuid.UUID{}
		for _, d := range got.DocumentTemplates {
			if d.PlatformDefault {
				marked = append(marked, d.ID)
			}
		}
		if !slices.Equal(marked, []uuid.UUID{full}) {
			t.Errorf("Settings marks %v as Preopsis's default, want only %s (not %s)", marked, full, other)
		}
	})

	t.Run("wrong role: only the trust's admins set it", func(t *testing.T) {
		refused(t, setDefaultDocument(w.hank, w.a1.Org, &w.a1.ID, full.String()), http.StatusForbidden)
		refused(t, setDefaultDocument(w.alex, w.a1.Org, nil, full.String()), http.StatusForbidden)
	})
	t.Run("no sign-in", func(t *testing.T) {
		refused(t, setDefaultDocument(w.c, w.a1.Org, nil, full.String()), http.StatusUnauthorized)
	})

	t.Run("invalid input and another trust's: a template the hospital can't use is refused", func(t *testing.T) {
		a2Only := addTemplate(t, w.ada, path, template("A2 only", &w.a2.ID))
		theirs := addTemplate(t, w.bAdmin, templatesPath(w.b1.Org, ""), template("Trust B letter", nil))
		retired := addTemplate(t, w.ada, path, template("Retired one", nil))
		w.ada.Do("PATCH", path+"/"+retired.String(), map[string]any{"retired": true, "revision": 1}).Want(t, http.StatusOK)
		for name, c := range map[string]struct {
			hospital *uuid.UUID
			id       any
		}{
			"another hospital's, for A1":    {&w.a1.ID, a2Only.String()},
			"one hospital's, for the trust": {nil, a2Only.String()},
			"another trust's":               {nil, theirs.String()},
			"a retired one":                 {&w.a1.ID, retired.String()},
			"no such template":              {nil, uuid.NewString()},
			"not an id":                     {nil, "Full POA"},
			"not text":                      {nil, 7},
		} {
			r := setDefaultDocument(w.ada, w.a1.Org, c.hospital, c.id)
			refused(t, r, http.StatusBadRequest)
			if !strings.Contains(r.Message(), "Default document") {
				t.Errorf("%s: message %q doesn't name the setting", name, r.Message())
			}
		}
		// A2's own is fine for A2.
		setDefaultDocument(w.ada, w.a1.Org, &w.a2.ID, a2Only.String()).Want(t, http.StatusOK)
		if got := defaultName(t, w.val, w.a2); got != "A2 only" {
			t.Errorf("A2's default = %q", got)
		}
		// Trust B's admin can't set trust A's.
		refused(t, setDefaultDocument(w.bAdmin, w.a1.Org, nil, full.String()), http.StatusNotFound)
	})
}

func templateNamesOf(ts []offeredTemplate) []string {
	out := []string{}
	for _, x := range ts {
		out = append(out, x.Name)
	}
	return out
}

func TestDocumentPrinted(t *testing.T) {
	t.Parallel()
	w := newDocWorld(t)
	path := templatesPath(w.a1.Org, "")
	full := addTemplate(t, w.sam, adminTemplates, template("Full POA", nil))
	markPlatformDefault(t, w, full)
	hq := w.fx.PublishedHQ(t, w.a1, w.alexUser, "workflow.json")
	ep := w.fx.Episode(t, hq, w.caraUser)
	printed := func(c *apitest.Client, eid, tid string) *apitest.Resp {
		return c.Do("POST", w.a1.Path("/episodes/"+eid+"/documents/"+tid+"/printed"), nil)
	}
	type row struct {
		Action, Route string
		User          *uuid.UUID
		Status        int
		Patients      []uuid.UUID
		Episodes      []uuid.UUID
		Template      *uuid.UUID
	}
	rowsAfter := func(after int64) []row {
		rs, err := w.c.DB.Query(t.Context(), `SELECT action, route, user_id, status, patient_ids, episode_ids, document_template_id
			FROM audit_log WHERE id > $1 ORDER BY id`, after)
		if err != nil {
			t.Fatal(err)
		}
		defer rs.Close()
		var out []row
		for rs.Next() {
			var x row
			if err := rs.Scan(&x.Action, &x.Route, &x.User, &x.Status, &x.Patients, &x.Episodes, &x.Template); err != nil {
				t.Fatal(err)
			}
			out = append(out, x)
		}
		return out
	}
	last := func() int64 {
		var id int64
		if err := w.c.DB.QueryRow(t.Context(), `SELECT coalesce(max(id), 0) FROM audit_log`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}

	t.Run("happy path: one audit row naming who, the episode and the template", func(t *testing.T) {
		before := last()
		printed(w.cara, ep.ID.String(), full.String()).Want(t, http.StatusNoContent)
		got := rowsAfter(before)
		if len(got) != 1 {
			t.Fatalf("rows = %+v, want one", got)
		}
		r := got[0]
		if r.Action != "document.print" || r.Status != 204 || r.User == nil || *r.User != w.caraUser.ID ||
			!slices.Equal(r.Episodes, []uuid.UUID{ep.ID}) || !slices.Equal(r.Patients, []uuid.UUID{ep.PatientID}) ||
			r.Template == nil || *r.Template != full {
			t.Errorf("row = %+v", r)
		}
		// No General notes line (S55 answers 3).
		var notes int
		if err := w.c.DB.QueryRow(t.Context(), `SELECT count(*) FROM episode_events WHERE episode_id = $1`, ep.ID).Scan(&notes); err != nil {
			t.Fatal(err)
		} else if notes != 0 {
			t.Errorf("a print added %d General notes lines", notes)
		}
		// The trust's admins read it in the audit log, with the template's name.
		a := w.ada.Do("GET", orgPath(w.a1.Org, "/audit"), nil)
		a.Want(t, http.StatusOK)
		var log struct {
			Rows []struct{ Action, ActionLabel string }
		}
		a.Decode(t, &log)
		i := slices.IndexFunc(log.Rows, func(x struct{ Action, ActionLabel string }) bool { return x.Action == "document.print" })
		if i < 0 || log.Rows[i].ActionLabel != "Printed or downloaded “Full POA”" {
			t.Errorf("audit log rows = %+v", log.Rows)
		}
		// So does the export (S64: Go writes it to storage and answers with a link).
		_, file, _ := exportAudit(t, w.c.Storage, w.ada, w.a1.Org, nil)
		if !strings.Contains(string(file), "Printed or downloaded “Full POA”") {
			t.Errorf("the CSV doesn't name the template: %.400s", file)
		}
	})
	t.Run("the default document may be printed though the hospital has its own", func(t *testing.T) {
		addTemplate(t, w.hank, path, template("A1 summary", &w.a1.ID))
		printed(w.cara, ep.ID.String(), full.String()).Want(t, http.StatusNoContent)
	})
	t.Run("no sign-in", func(t *testing.T) {
		before := last()
		refused(t, printed(w.c, ep.ID.String(), full.String()), http.StatusUnauthorized)
		if got := rowsAfter(before); len(got) != 0 {
			t.Errorf("a refused sign-in wrote %+v", got)
		}
	})
	t.Run("wrong role: a clinician of another hospital of the trust", func(t *testing.T) {
		refused(t, printed(w.val, ep.ID.String(), full.String()), http.StatusNotFound)
	})
	t.Run("another trust: its staff, its episode, its template", func(t *testing.T) {
		refused(t, printed(w.bAdmin, ep.ID.String(), full.String()), http.StatusNotFound)
		theirHQ := w.fx.PublishedHQ(t, w.b1, w.fx.User(t, w.b1, "super_clinician"), "workflow.json")
		theirEp := w.fx.Episode(t, theirHQ, w.fx.User(t, w.b1, "clinician"))
		refused(t, printed(w.cara, theirEp.ID.String(), full.String()), http.StatusNotFound)
		theirs := addTemplate(t, w.bAdmin, templatesPath(w.b1.Org, ""), template("Trust B letter", nil))
		refused(t, printed(w.cara, ep.ID.String(), theirs.String()), http.StatusNotFound)
	})
	t.Run("invalid input: a template the hospital may not use, or no such thing", func(t *testing.T) {
		a2Only := addTemplate(t, w.ada, path, template("A2 only", &w.a2.ID))
		retired := addTemplate(t, w.ada, path, template("Retired one", nil))
		w.ada.Do("PATCH", path+"/"+retired.String(), map[string]any{"retired": true, "revision": 1}).Want(t, http.StatusOK)
		gp := addTemplate(t, w.sam, adminTemplates, template("GP letter", nil)) // Preopsis's, but A1 has its own and it isn't the default
		for _, tid := range []string{a2Only.String(), retired.String(), gp.String(), uuid.NewString(), "not-an-id"} {
			refused(t, printed(w.cara, ep.ID.String(), tid), http.StatusNotFound)
		}
		refused(t, printed(w.cara, uuid.NewString(), full.String()), http.StatusNotFound)
		refused(t, printed(w.cara, "not-an-id", full.String()), http.StatusNotFound)
		// A refusal is still recorded, with its status, as every audited route's is.
		before := last()
		refused(t, printed(w.cara, ep.ID.String(), a2Only.String()), http.StatusNotFound)
		if got := rowsAfter(before); len(got) != 1 || got[0].Status != 404 || got[0].Action != "document.print" {
			t.Errorf("rows = %+v", got)
		}
	})
}

// The hospital's list, with the default document added, is in the database's order, as the rest of
// the list is (verification 1, V-4: Go re-sorted it by bytes, putting "Éclair" after "Zebra").
func TestDefaultDocumentInTheListsOrder(t *testing.T) {
	t.Parallel()
	w := newDocWorld(t)
	path := templatesPath(w.a1.Org, "")
	markPlatformDefault(t, w, addTemplate(t, w.sam, adminTemplates, template("Full POA", nil)))
	addTemplate(t, w.hank, path, template("Zebra summary", &w.a1.ID))
	addTemplate(t, w.hank, path, template("Éclair summary", &w.a1.ID))
	if names := templateNamesOf(offeredList(t, w.cara, w.a1)); !slices.Equal(names, []string{"Éclair summary", "Full POA", "Zebra summary"}) {
		t.Errorf("A1 is offered %q, want them in the database's order", names)
	}
}
