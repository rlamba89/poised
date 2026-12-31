//go:build integration

package httpapi_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// Document templates (plan C9, session S54; DOC-01, DOC-03):
//   - /api/admin/document-templates: Preopsis's ready-made ones (org_id NULL), platform admins only;
//   - /api/o/{oid}/document-templates: the trust's own. A whole-trust admin builds them for every
//     hospital or for one; an admin of one hospital builds that hospital's (S54 answers 1);
//   - /api/o/{oid}/h/{hid}/document-templates: what anyone at the hospital may open a document
//     with: the trust's active ones for it, or Preopsis's while it has none.
// No patient data, so none of it is audited.

type docTemplate struct {
	ID            uuid.UUID
	Platform      bool
	HospitalID    *uuid.UUID
	HospitalName  string
	Name          string
	Blocks        []map[string]any
	Revision      int
	Retired       bool
	Editable      bool
	UpdatedByName string
}

type docTemplateList struct {
	Templates []docTemplate
	Hospitals []struct {
		ID   uuid.UUID
		Name string
	}
	EveryHospital bool
	// S74: the trust's own clinical record boxes the Clinical records block may name.
	RecordBoxes []struct {
		Value, Label string
		HospitalID   *uuid.UUID
	}
}

// docWorld is trust A (Hospitals A1 and A2) and trust B, a platform admin, and trust A's people.
type docWorld struct {
	c              *apitest.Client // not signed in
	a1, a2, b1     apitest.Hospital
	sam, ada, alex *apitest.Client // the platform admin; A's whole-trust admin; A's whole-trust super clinician
	hank           *apitest.Client // an admin of Hospital A1 only
	cara, val      *apitest.Client // a clinician at A1; a clinician at A2
	bAdmin         *apitest.Client // trust B's admin
	adaUser        apitest.User
	fx             *apitest.Fixtures
	caraUser       apitest.User
	alexUser       apitest.User
}

func newDocWorld(t *testing.T) *docWorld {
	t.Helper()
	c, fx := apitest.New(t)
	w := &docWorld{c: c, a1: fx.Hospital(t), b1: fx.Hospital(t), fx: fx}
	w.a2 = fx.HospitalIn(t, w.a1.Org)
	w.sam = c.LoginAs(t, fx.PlatformAdmin(t))
	w.adaUser = fx.TrustUser(t, w.a1.Org, "admin")
	w.ada = c.LoginAs(t, w.adaUser)
	w.alexUser = fx.TrustUser(t, w.a1.Org, "super_clinician")
	w.alex = c.LoginAs(t, w.alexUser)
	w.hank = c.LoginAs(t, fx.User(t, w.a1, "admin"))
	w.caraUser = fx.User(t, w.a1, "clinician")
	w.cara = c.LoginAs(t, w.caraUser)
	w.val = c.LoginAs(t, fx.User(t, w.a2, "clinician"))
	w.bAdmin = c.LoginAs(t, fx.TrustUser(t, w.b1.Org, "admin"))
	return w
}

const adminTemplates = "/api/admin/document-templates"

func templatesPath(org uuid.UUID, p string) string { return orgPath(org, "/document-templates"+p) }

var twoBlocks = []map[string]any{{"kind": "header"}, {"kind": "patientDetails", "fields": []string{"name", "age"}}}

func template(name string, hospital *uuid.UUID) map[string]any {
	return map[string]any{"name": name, "hospitalId": hospital, "blocks": twoBlocks}
}

func addTemplate(t *testing.T, c *apitest.Client, path string, body map[string]any) uuid.UUID {
	t.Helper()
	r := c.Do("POST", path, body)
	r.Want(t, http.StatusCreated)
	var got struct{ ID uuid.UUID }
	r.Decode(t, &got)
	return got.ID
}

func getTemplates(t *testing.T, c *apitest.Client, path string) docTemplateList {
	t.Helper()
	r := c.Do("GET", path, nil)
	r.Want(t, http.StatusOK)
	var got docTemplateList
	r.Decode(t, &got)
	return got
}

// offered is the hospital's list: the names a clinician there may open a document with.
func offered(t *testing.T, c *apitest.Client, h apitest.Hospital) []string {
	t.Helper()
	r := c.Do("GET", h.Path("/document-templates"), nil)
	r.Want(t, http.StatusOK)
	var got []docTemplate
	r.Decode(t, &got)
	return templateNames(got)
}

func templateNames(ts []docTemplate) []string {
	out := []string{}
	for _, x := range ts {
		out = append(out, x.Name)
	}
	return out
}

func findTemplate(ts []docTemplate, name string) *docTemplate {
	for i := range ts {
		if ts[i].Name == name {
			return &ts[i]
		}
	}
	return nil
}

func templateRow(t *testing.T, c *apitest.Client, id uuid.UUID) (name string, kinds []string, revision int, retired bool) {
	t.Helper()
	var blocks json.RawMessage
	if err := c.DB.QueryRow(t.Context(), `SELECT name, blocks, revision, retired FROM document_templates WHERE id = $1`, id).Scan(&name, &blocks, &revision, &retired); err != nil {
		t.Fatal(err)
	}
	var bs []struct{ Kind string }
	if err := json.Unmarshal(blocks, &bs); err != nil {
		t.Fatal(err)
	}
	for _, b := range bs {
		kinds = append(kinds, b.Kind)
	}
	return name, kinds, revision, retired
}

func TestAdminDocumentTemplates(t *testing.T) {
	t.Parallel()
	w := newDocWorld(t)

	t.Run("happy path: a platform admin adds a template, changes it and retires it", func(t *testing.T) {
		id := addTemplate(t, w.sam, adminTemplates, template("  Full POA ", nil))
		var orgSet bool
		if err := w.c.DB.QueryRow(t.Context(), `SELECT org_id IS NOT NULL FROM document_templates WHERE id = $1`, id).Scan(&orgSet); err != nil || orgSet {
			t.Fatalf("org set = %v, %v", orgSet, err)
		}
		if name, kinds, rev, retired := templateRow(t, w.c, id); name != "Full POA" || !slices.Equal(kinds, []string{"header", "patientDetails"}) || rev != 1 || retired {
			t.Errorf("row = %q %v rev %d retired %v", name, kinds, rev, retired)
		}
		got := getTemplates(t, w.sam, adminTemplates)
		if x := findTemplate(got.Templates, "Full POA"); x == nil || !x.Platform || !x.Editable || x.Revision != 1 || len(x.Blocks) != 2 || x.UpdatedByName == "" {
			t.Errorf("listed = %+v", x)
		}

		r := w.sam.Do("PATCH", adminTemplates+"/"+id.String(), map[string]any{
			"name": "Full POA document", "blocks": []map[string]any{{"kind": "files"}, {"kind": "header"}, {"kind": "tasks"}}, "revision": 1,
		})
		r.Want(t, http.StatusOK)
		var saved struct{ Revision int }
		r.Decode(t, &saved)
		if name, kinds, rev, _ := templateRow(t, w.c, id); saved.Revision != 2 || name != "Full POA document" || !slices.Equal(kinds, []string{"files", "header", "tasks"}) || rev != 2 {
			t.Errorf("after the change: answered %d; row %q %v rev %d", saved.Revision, name, kinds, rev)
		}
		w.sam.Do("PATCH", adminTemplates+"/"+id.String(), map[string]any{"retired": true, "revision": 2}).Want(t, http.StatusOK)
		if name, kinds, rev, retired := templateRow(t, w.c, id); !retired || rev != 3 || name != "Full POA document" || len(kinds) != 3 {
			t.Errorf("after retiring: %q %v rev %d retired %v", name, kinds, rev, retired)
		}
		// …and offers it again.
		w.sam.Do("PATCH", adminTemplates+"/"+id.String(), map[string]any{"retired": false, "revision": 3}).Want(t, http.StatusOK)
	})
	t.Run("no sign-in", func(t *testing.T) {
		refused(t, w.c.Do("GET", adminTemplates, nil), http.StatusUnauthorized)
		refused(t, w.c.Do("POST", adminTemplates, template("X", nil)), http.StatusUnauthorized)
		refused(t, w.c.Do("PATCH", adminTemplates+"/"+uuid.NewString(), map[string]any{"retired": true, "revision": 1}), http.StatusUnauthorized)
	})
	t.Run("wrong role: a trust admin isn't a platform admin", func(t *testing.T) {
		id := addTemplate(t, w.sam, adminTemplates, template("Platform only", nil))
		refused(t, w.ada.Do("GET", adminTemplates, nil), http.StatusForbidden)
		refused(t, w.ada.Do("POST", adminTemplates, template("X", nil)), http.StatusForbidden)
		refused(t, w.ada.Do("PATCH", adminTemplates+"/"+id.String(), map[string]any{"retired": true, "revision": 1}), http.StatusForbidden)
		if n := count(t, w.c.DB, `SELECT count(*) FROM document_templates WHERE name = 'X' OR (id = $1 AND retired)`, id); n != 0 {
			t.Errorf("%d rows changed by a refused request", n)
		}
	})
	t.Run("a trust's template: not found here, and not listed", func(t *testing.T) {
		own := addTemplate(t, w.ada, templatesPath(w.a1.Org, ""), template("Trust A's", nil))
		refused(t, w.sam.Do("PATCH", adminTemplates+"/"+own.String(), map[string]any{"retired": true, "revision": 1}), http.StatusNotFound)
		if _, _, rev, retired := templateRow(t, w.c, own); retired || rev != 1 {
			t.Error("a platform admin changed a trust's template")
		}
		if findTemplate(getTemplates(t, w.sam, adminTemplates).Templates, "Trust A's") != nil {
			t.Error("a trust's template is on the platform's list")
		}
	})
	t.Run("invalid input", func(t *testing.T) {
		id := addTemplate(t, w.sam, adminTemplates, template("To change", nil))
		for name, body := range map[string]map[string]any{
			"no name":              {"name": " ", "blocks": twoBlocks},
			"a name too long":      {"name": string(make([]rune, 101)), "blocks": twoBlocks},
			"no blocks":            {"name": "N1"},
			"an empty list":        {"name": "N2", "blocks": []any{}},
			"an unknown block":     {"name": "N3", "blocks": []map[string]any{{"kind": "logo"}}},
			"an unknown option":    {"name": "N4", "blocks": []map[string]any{{"kind": "header", "colour": "red"}}},
			"a hospital":           {"name": "N5", "blocks": twoBlocks, "hospitalId": w.a1.ID},
			"retired from the off": {"name": "N6", "blocks": twoBlocks, "retired": true},
		} {
			refused(t, w.sam.Do("POST", adminTemplates, body), http.StatusBadRequest)
			_ = name
		}
		refused(t, w.sam.Do("PATCH", adminTemplates+"/not-an-id", map[string]any{"retired": true, "revision": 1}), http.StatusNotFound)
		refused(t, w.sam.Do("PATCH", adminTemplates+"/"+uuid.NewString(), map[string]any{"retired": true, "revision": 1}), http.StatusNotFound)
		refused(t, w.sam.Do("PATCH", adminTemplates+"/"+id.String(), map[string]any{"retired": true}), http.StatusBadRequest) // no revision
		refused(t, w.sam.Do("PATCH", adminTemplates+"/"+id.String(), map[string]any{"name": "", "revision": 1}), http.StatusBadRequest)
		refused(t, w.sam.Do("PATCH", adminTemplates+"/"+id.String(), map[string]any{"blocks": []map[string]any{{"kind": "logo"}}, "revision": 1}), http.StatusBadRequest)
		refused(t, w.sam.Do("PATCH", adminTemplates+"/"+id.String(), map[string]any{"blocks": nil, "revision": 1}), http.StatusBadRequest)
		if n := count(t, w.c.DB, `SELECT count(*) FROM document_templates WHERE name LIKE 'N_' OR (id = $1 AND (revision <> 1 OR retired))`, id); n != 0 {
			t.Errorf("%d rows written by refused requests", n)
		}
		// A name already used, in any case, by the platform's own (a trust may use the same name).
		refused(t, w.sam.Do("POST", adminTemplates, template("to CHANGE", nil)), http.StatusConflict)
		addTemplate(t, w.ada, templatesPath(w.a1.Org, ""), template("To change", nil))
	})
	t.Run("a template whose stored blocks no longer pass the check can still be retired and renamed (verification 1, F3)", func(t *testing.T) {
		id := addTemplate(t, w.sam, adminTemplates, template("Old kinds", nil))
		if _, err := w.c.DB.Exec(t.Context(), `UPDATE document_templates SET blocks = '[{"kind":"logo"}]' WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
		w.sam.Do("PATCH", adminTemplates+"/"+id.String(), map[string]any{"retired": true, "revision": 1}).Want(t, http.StatusOK)
		w.sam.Do("PATCH", adminTemplates+"/"+id.String(), map[string]any{"name": "Old kinds, retired", "revision": 2}).Want(t, http.StatusOK)
		if name, kinds, rev, retired := templateRow(t, w.c, id); !retired || rev != 3 || name != "Old kinds, retired" || !slices.Equal(kinds, []string{"logo"}) {
			t.Errorf("row = %q %v rev %d retired %v", name, kinds, rev, retired)
		}
		// Blocks sent are still checked.
		refused(t, w.sam.Do("PATCH", adminTemplates+"/"+id.String(), map[string]any{"blocks": []map[string]any{{"kind": "logo"}}, "revision": 3}), http.StatusBadRequest)
	})
	t.Run("a stale save is refused, and says so", func(t *testing.T) {
		id := addTemplate(t, w.sam, adminTemplates, template("Two tabs", nil))
		w.sam.Do("PATCH", adminTemplates+"/"+id.String(), map[string]any{"name": "Two tabs, first", "revision": 1}).Want(t, http.StatusOK)
		r := w.sam.Do("PATCH", adminTemplates+"/"+id.String(), map[string]any{"name": "Two tabs, second", "revision": 1})
		refused(t, r, http.StatusConflict)
		var got struct{ Code string }
		r.Decode(t, &got)
		if name, _, rev, _ := templateRow(t, w.c, id); got.Code != "stale" || name != "Two tabs, first" || rev != 2 {
			t.Errorf("code %q; row %q rev %d", got.Code, name, rev)
		}
	})
}

func TestTrustDocumentTemplates(t *testing.T) {
	t.Parallel()
	w := newDocWorld(t)
	path := templatesPath(w.a1.Org, "")
	platform := addTemplate(t, w.sam, adminTemplates, template("Full POA", nil))
	retiredPlatform := addTemplate(t, w.sam, adminTemplates, template("Old platform", nil))
	w.sam.Do("PATCH", adminTemplates+"/"+retiredPlatform.String(), map[string]any{"retired": true, "revision": 1}).Want(t, http.StatusOK)

	t.Run("happy path: a whole-trust admin builds one for every hospital and one for a hospital", func(t *testing.T) {
		everywhere := addTemplate(t, w.ada, path, template("GP letter", nil))
		a2Only := addTemplate(t, w.ada, path, template("A2 summary", &w.a2.ID))
		var org, updatedBy uuid.UUID
		var hospital uuid.NullUUID
		if err := w.c.DB.QueryRow(t.Context(), `SELECT org_id, hospital_id, updated_by FROM document_templates WHERE id = $1`, a2Only).Scan(&org, &hospital, &updatedBy); err != nil {
			t.Fatal(err)
		}
		if org != w.a1.Org || hospital.UUID != w.a2.ID || updatedBy != w.adaUser.ID {
			t.Errorf("row = org %s hospital %v by %s", org, hospital, updatedBy)
		}
		got := getTemplates(t, w.ada, path)
		if names := templateNames(got.Templates); !slices.Equal(names, []string{"A2 summary", "GP letter", "Full POA"}) {
			t.Errorf("listed %q, want the trust's own then Preopsis's active ones", names)
		}
		if x := findTemplate(got.Templates, "A2 summary"); x == nil || x.Platform || !x.Editable || x.HospitalID == nil || *x.HospitalID != w.a2.ID || x.HospitalName == "" {
			t.Errorf("A2's = %+v", x)
		}
		if x := findTemplate(got.Templates, "Full POA"); x == nil || !x.Platform || x.Editable {
			t.Errorf("Preopsis's = %+v", x)
		}
		if !got.EveryHospital || len(got.Hospitals) != 2 {
			t.Errorf("a whole-trust admin may build for every hospital and each of the 2: got %v, %+v", got.EveryHospital, got.Hospitals)
		}
		r := w.ada.Do("PATCH", path+"/"+everywhere.String(), map[string]any{"name": "Letter to the GP", "blocks": []map[string]any{{"kind": "questionSet", "answers": "both", "set": "Your heart"}}, "revision": 1})
		r.Want(t, http.StatusOK)
		if name, kinds, rev, _ := templateRow(t, w.c, everywhere); name != "Letter to the GP" || !slices.Equal(kinds, []string{"questionSet"}) || rev != 2 {
			t.Errorf("row = %q %v rev %d", name, kinds, rev)
		}
		w.ada.Do("PATCH", path+"/"+a2Only.String(), map[string]any{"retired": true, "revision": 1}).Want(t, http.StatusOK)
		if x := findTemplate(getTemplates(t, w.ada, path).Templates, "A2 summary"); x == nil || !x.Retired {
			t.Errorf("a retired template is still listed for its builders, marked: %+v", x)
		}
	})
	t.Run("happy path: an admin of one hospital builds that hospital's only (S54 answers 1)", func(t *testing.T) {
		trustWide := addTemplate(t, w.ada, path, template("Trust-wide", nil))
		a2s := addTemplate(t, w.ada, path, template("A2's own", &w.a2.ID))
		mine := addTemplate(t, w.hank, path, template("A1's own", &w.a1.ID))
		w.hank.Do("PATCH", path+"/"+mine.String(), map[string]any{"name": "A1's own, renamed", "revision": 1}).Want(t, http.StatusOK)

		got := getTemplates(t, w.hank, path)
		if x := findTemplate(got.Templates, "A1's own, renamed"); x == nil || !x.Editable {
			t.Errorf("their own = %+v", x)
		}
		if x := findTemplate(got.Templates, "Trust-wide"); x == nil || x.Editable {
			t.Errorf("the trust's, to look at and copy = %+v", x)
		}
		if findTemplate(got.Templates, "A2's own") != nil {
			t.Error("another hospital's template is listed")
		}
		if got.EveryHospital || len(got.Hospitals) != 1 || got.Hospitals[0].ID != w.a1.ID {
			t.Errorf("may build for %v, %+v; want Hospital A1 only", got.EveryHospital, got.Hospitals)
		}
		refused(t, w.hank.Do("POST", path, template("For everyone", nil)), http.StatusForbidden)
		refused(t, w.hank.Do("POST", path, template("For A2", &w.a2.ID)), http.StatusForbidden)
		refused(t, w.hank.Do("PATCH", path+"/"+trustWide.String(), map[string]any{"retired": true, "revision": 1}), http.StatusForbidden)
		refused(t, w.hank.Do("PATCH", path+"/"+a2s.String(), map[string]any{"retired": true, "revision": 1}), http.StatusForbidden)
		if n := count(t, w.c.DB, `SELECT count(*) FROM document_templates WHERE name IN ('For everyone', 'For A2') OR (id IN ($1, $2) AND retired)`, trustWide, a2s); n != 0 {
			t.Errorf("%d rows changed by refused requests", n)
		}
		// A whole-trust admin changes a hospital's own too.
		w.ada.Do("PATCH", path+"/"+mine.String(), map[string]any{"retired": true, "revision": 2}).Want(t, http.StatusOK)
	})
	t.Run("no sign-in", func(t *testing.T) {
		refused(t, w.c.Do("GET", path, nil), http.StatusUnauthorized)
		refused(t, w.c.Do("POST", path, template("X", nil)), http.StatusUnauthorized)
		refused(t, w.c.Do("PATCH", path+"/"+uuid.NewString(), map[string]any{"retired": true, "revision": 1}), http.StatusUnauthorized)
	})
	t.Run("wrong role: clinicians and super clinicians don't build templates", func(t *testing.T) {
		own := addTemplate(t, w.ada, path, template("Admins only", nil))
		for _, c := range []*apitest.Client{w.cara, w.alex} {
			refused(t, c.Do("GET", path, nil), http.StatusForbidden)
			refused(t, c.Do("POST", path, template("X", nil)), http.StatusForbidden)
			refused(t, c.Do("POST", path, template("X", &w.a1.ID)), http.StatusForbidden)
			refused(t, c.Do("PATCH", path+"/"+own.String(), map[string]any{"retired": true, "revision": 1}), http.StatusForbidden)
		}
		if n := count(t, w.c.DB, `SELECT count(*) FROM document_templates WHERE name = 'X' OR (id = $1 AND retired)`, own); n != 0 {
			t.Errorf("%d rows changed by refused requests", n)
		}
	})
	t.Run("another trust", func(t *testing.T) {
		own := addTemplate(t, w.ada, path, template("Trust A only", nil))
		bs := addTemplate(t, w.bAdmin, templatesPath(w.b1.Org, ""), template("Trust B only", nil))
		// Trust B's admin on trust A's routes: no such trust.
		refused(t, w.bAdmin.Do("GET", path, nil), http.StatusNotFound)
		refused(t, w.bAdmin.Do("POST", path, template("X", nil)), http.StatusNotFound)
		refused(t, w.bAdmin.Do("PATCH", path+"/"+own.String(), map[string]any{"retired": true, "revision": 1}), http.StatusNotFound)
		// Trust A's template through trust B's own route, and the other way round: not found.
		refused(t, w.bAdmin.Do("PATCH", templatesPath(w.b1.Org, "/"+own.String()), map[string]any{"retired": true, "revision": 1}), http.StatusNotFound)
		refused(t, w.ada.Do("PATCH", path+"/"+bs.String(), map[string]any{"retired": true, "revision": 1}), http.StatusNotFound)
		// A template for another trust's hospital.
		refused(t, w.ada.Do("POST", path, template("For B1", &w.b1.ID)), http.StatusBadRequest)
		if findTemplate(getTemplates(t, w.ada, path).Templates, "Trust B only") != nil || findTemplate(getTemplates(t, w.bAdmin, templatesPath(w.b1.Org, "")).Templates, "Trust A only") != nil {
			t.Error("a trust lists another trust's template")
		}
		if n := count(t, w.c.DB, `SELECT count(*) FROM document_templates WHERE name IN ('X', 'For B1') OR (id IN ($1, $2) AND retired)`, own, bs); n != 0 {
			t.Errorf("%d rows changed by refused requests", n)
		}
	})
	t.Run("Preopsis's templates can't be changed by a trust, retired ones aren't listed", func(t *testing.T) {
		refused(t, w.ada.Do("PATCH", path+"/"+platform.String(), map[string]any{"retired": true, "revision": 1}), http.StatusForbidden)
		if _, _, rev, retired := templateRow(t, w.c, platform); retired || rev != 1 {
			t.Error("a trust changed Preopsis's template")
		}
		if findTemplate(getTemplates(t, w.ada, path).Templates, "Old platform") != nil {
			t.Error("a retired platform template is listed for a trust")
		}
	})
	t.Run("invalid input", func(t *testing.T) {
		id := addTemplate(t, w.ada, path, template("Taken", nil))
		refused(t, w.ada.Do("POST", path, map[string]any{"name": "", "blocks": twoBlocks}), http.StatusBadRequest)
		refused(t, w.ada.Do("POST", path, map[string]any{"name": "Bad blocks", "blocks": []map[string]any{{"kind": "patientDetails", "fields": []string{"shoeSize"}}}}), http.StatusBadRequest)
		refused(t, w.ada.Do("POST", path, map[string]any{"name": "Bad hospital", "blocks": twoBlocks, "hospitalId": "nope"}), http.StatusBadRequest)
		refused(t, w.ada.Do("POST", path, map[string]any{"name": "No hospital", "blocks": twoBlocks, "hospitalId": uuid.New()}), http.StatusBadRequest)
		refused(t, w.ada.DoRaw("POST", path, "application/json", nil), http.StatusBadRequest)
		refused(t, w.ada.Do("PATCH", path+"/"+id.String(), map[string]any{"retired": true, "revision": 0}), http.StatusBadRequest)
		// The name is unique in the trust, whichever hospital it's for: an admin of A1 can't take it either.
		refused(t, w.ada.Do("POST", path, template("taken", &w.a1.ID)), http.StatusConflict)
		refused(t, w.hank.Do("POST", path, template("TAKEN", &w.a1.ID)), http.StatusConflict)
		other := addTemplate(t, w.ada, path, template("Other", nil))
		refused(t, w.ada.Do("PATCH", path+"/"+other.String(), map[string]any{"name": "Taken", "revision": 1}), http.StatusConflict)
		// A stale save.
		w.ada.Do("PATCH", path+"/"+id.String(), map[string]any{"name": "Taken, first", "revision": 1}).Want(t, http.StatusOK)
		refused(t, w.ada.Do("PATCH", path+"/"+id.String(), map[string]any{"name": "Taken, second", "revision": 1}), http.StatusConflict)
		if name, _, rev, _ := templateRow(t, w.c, id); name != "Taken, first" || rev != 2 {
			t.Errorf("after a stale save: %q rev %d", name, rev)
		}
		if n := count(t, w.c.DB, `SELECT count(*) FROM document_templates WHERE name IN ('Bad blocks', 'Bad hospital', 'No hospital')`); n != 0 {
			t.Errorf("%d rows written by refused requests", n)
		}
	})
}

func TestHospitalDocumentTemplates(t *testing.T) {
	t.Parallel()
	w := newDocWorld(t)
	path := templatesPath(w.a1.Org, "")
	markPlatformDefault(t, w, addTemplate(t, w.sam, adminTemplates, template("Full POA", nil))) // as the seed does
	addTemplate(t, w.sam, adminTemplates, template("GP letter", nil))
	old := addTemplate(t, w.sam, adminTemplates, template("Old platform", nil))
	w.sam.Do("PATCH", adminTemplates+"/"+old.String(), map[string]any{"retired": true, "revision": 1}).Want(t, http.StatusOK)

	t.Run("happy path: Preopsis's while the hospital has none; then its own (DOC-03)", func(t *testing.T) {
		if got := offered(t, w.cara, w.a1); !slices.Equal(got, []string{"Full POA", "GP letter"}) {
			t.Errorf("with none of its own, A1 is offered %q", got)
		}
		r := w.cara.Do("GET", w.a1.Path("/document-templates"), nil)
		var first []docTemplate
		r.Decode(t, &first)
		if !first[0].Platform || len(first[0].Blocks) != 2 || first[0].Blocks[0]["kind"] != "header" {
			t.Errorf("a template comes with its blocks: %+v", first[0])
		}

		// One for Hospital A1 only: A1 sees its own, and its default document, Preopsis's Full POA
		// until one is chosen (S55 answers 2); A2 still has none, so Preopsis's.
		a1Only := addTemplate(t, w.hank, path, template("A1 anaesthetist summary", &w.a1.ID))
		if got := offered(t, w.cara, w.a1); !slices.Equal(got, []string{"A1 anaesthetist summary", "Full POA"}) {
			t.Errorf("A1 is offered %q", got)
		}
		if got := offered(t, w.val, w.a2); !slices.Equal(got, []string{"Full POA", "GP letter"}) {
			t.Errorf("A2 is offered %q", got)
		}
		// One for every hospital: both see it; A2 no longer sees Preopsis's, but for its default.
		everywhere := addTemplate(t, w.ada, path, template("Trust letter", nil))
		if got := offered(t, w.cara, w.a1); !slices.Equal(got, []string{"A1 anaesthetist summary", "Full POA", "Trust letter"}) {
			t.Errorf("A1 is offered %q", got)
		}
		if got := offered(t, w.val, w.a2); !slices.Equal(got, []string{"Full POA", "Trust letter"}) {
			t.Errorf("A2 is offered %q", got)
		}
		// Trust B never sees trust A's.
		if got := offered(t, w.bAdmin, w.b1); !slices.Equal(got, []string{"Full POA", "GP letter"}) {
			t.Errorf("trust B is offered %q", got)
		}
		// Retired ones aren't offered; with none left, Preopsis's are again.
		w.ada.Do("PATCH", path+"/"+everywhere.String(), map[string]any{"retired": true, "revision": 1}).Want(t, http.StatusOK)
		w.ada.Do("PATCH", path+"/"+a1Only.String(), map[string]any{"retired": true, "revision": 1}).Want(t, http.StatusOK)
		if got := offered(t, w.cara, w.a1); !slices.Equal(got, []string{"Full POA", "GP letter"}) {
			t.Errorf("with its own retired, A1 is offered %q", got)
		}
	})
	t.Run("no sign-in", func(t *testing.T) {
		refused(t, w.c.Do("GET", w.a1.Path("/document-templates"), nil), http.StatusUnauthorized)
	})
	t.Run("wrong role: a clinician of another hospital of the trust", func(t *testing.T) {
		refused(t, w.val.Do("GET", w.a1.Path("/document-templates"), nil), http.StatusNotFound)
	})
	t.Run("another trust", func(t *testing.T) {
		refused(t, w.bAdmin.Do("GET", w.a1.Path("/document-templates"), nil), http.StatusNotFound)
	})
	t.Run("invalid input: no such hospital", func(t *testing.T) {
		refused(t, w.cara.Do("GET", orgPath(w.a1.Org, "/h/not-an-id/document-templates"), nil), http.StatusNotFound)
		refused(t, w.cara.Do("GET", orgPath(w.a1.Org, "/h/"+uuid.NewString()+"/document-templates"), nil), http.StatusNotFound)
	})
}

// The Clinical records block may name the trust's own boxes (S74): Go checks each one is a box of
// that trust the template's hospital may use, and a Preopsis template offers ours only.
func TestTemplateRecordBoxes(t *testing.T) {
	t.Parallel()
	w := newDocWorld(t)
	trustBox := addBox(t, w.ada, w.a1.Org, map[string]any{"name": "MRSA screening",
		"lines": json.RawMessage(`[{"label": "Result", "type": "choice", "options": [{"label": "Negative"}, {"label": "Positive"}]}]`)})
	siteBox := addBox(t, w.ada, w.a1.Org, map[string]any{"name": "A1 echo", "hospitalId": w.a1.ID.String(),
		"lines": json.RawMessage(`[{"label": "Finding", "type": "text"}]`)})
	theirBox := addBox(t, w.bAdmin, w.b1.Org, map[string]any{"name": "Theirs",
		"lines": json.RawMessage(`[{"label": "Finding", "type": "text"}]`)})
	records := func(boxes ...string) []map[string]any {
		return []map[string]any{{"kind": "header"}, {"kind": "observations", "boxes": boxes}}
	}

	t.Run("the trust's own boxes are offered and taken", func(t *testing.T) {
		got := getTemplates(t, w.ada, templatesPath(w.a1.Org, ""))
		names := []string{}
		for _, b := range got.RecordBoxes {
			names = append(names, b.Label)
		}
		if !slices.Contains(names, "MRSA screening") || !slices.Contains(names, "A1 echo") {
			t.Errorf("the boxes offered = %v", names)
		}
		addTemplate(t, w.ada, templatesPath(w.a1.Org, ""), map[string]any{"name": "With the trust's box", "hospitalId": nil,
			"blocks": records("vitals", trustBox.String())})
		id := addTemplate(t, w.ada, templatesPath(w.a1.Org, ""), map[string]any{"name": "With A1's box", "hospitalId": w.a1.ID.String(),
			"blocks": records("bloods", siteBox.String())})
		// A rename still works, and the blocks can be changed again.
		w.ada.Do("PATCH", templatesPath(w.a1.Org, "/"+id.String()), map[string]any{"blocks": records(siteBox.String()), "revision": 1}).
			Want(t, http.StatusOK)
	})

	t.Run("another trust's box, one hospital's box in a trust-wide template, and a Preopsis template are refused", func(t *testing.T) {
		for _, c := range []struct {
			name     string
			path     string
			client   *apitest.Client
			body     map[string]any
			wantPart string
		}{
			{"another trust's", templatesPath(w.a1.Org, ""), w.ada,
				map[string]any{"name": "Theirs 1", "hospitalId": nil, "blocks": records(theirBox.String())}, theirBox.String()},
			{"one hospital's, in a template for every hospital", templatesPath(w.a1.Org, ""), w.ada,
				map[string]any{"name": "Theirs 2", "hospitalId": nil, "blocks": records(siteBox.String())}, siteBox.String()},
			{"a made-up key", templatesPath(w.a1.Org, ""), w.ada,
				map[string]any{"name": "Theirs 3", "hospitalId": nil, "blocks": records("made-up")}, "made-up"},
			{"Preopsis's own template", adminTemplates, w.sam,
				map[string]any{"name": "Platform with a trust's box", "blocks": records(trustBox.String())}, trustBox.String()},
		} {
			t.Run(c.name, func(t *testing.T) {
				r := c.client.Do("POST", c.path, c.body)
				r.Want(t, http.StatusBadRequest)
				if !strings.Contains(r.Message(), c.wantPart) {
					t.Errorf("message = %q, want it to name %q", r.Message(), c.wantPart)
				}
			})
		}
	})

	t.Run("a retired box is no longer offered, and a template already naming it keeps it", func(t *testing.T) {
		id := addTemplate(t, w.ada, templatesPath(w.a1.Org, ""), map[string]any{"name": "Keeps a retired box", "hospitalId": nil,
			"blocks": records(trustBox.String())})
		box := findBox(listBoxes(t, w.ada, w.a1.Org), "MRSA screening")
		w.ada.Do("PATCH", boxesPath(w.a1.Org, "/"+box.ID.String()), map[string]any{"retired": true, "revision": box.Revision}).
			Want(t, http.StatusNoContent)
		for _, b := range getTemplates(t, w.ada, templatesPath(w.a1.Org, "")).RecordBoxes {
			if b.Label == "MRSA screening" {
				t.Errorf("a retired box is still offered")
			}
		}
		// The template still holds it, and can still be renamed.
		w.ada.Do("PATCH", templatesPath(w.a1.Org, "/"+id.String()), map[string]any{"name": "Still keeps it", "revision": 1}).
			Want(t, http.StatusOK)
		got := getTemplates(t, w.ada, templatesPath(w.a1.Org, ""))
		for _, tpl := range got.Templates {
			if tpl.Name == "Still keeps it" && len(tpl.Blocks) != 2 {
				t.Errorf("the template lost its blocks: %+v", tpl.Blocks)
			}
		}
	})
}
