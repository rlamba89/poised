//go:build integration

package httpapi_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// A trust's own clinical record boxes and lines (plan C11, session S74):
// GET/POST /api/o/{oid}/record-boxes and PATCH /api/o/{oid}/record-boxes/{bid}. Everyone in the
// trust reads them; whole-trust admins change them. Not audited: no patient data.

func boxesPath(org uuid.UUID, p string) string { return orgPath(org, "/record-boxes"+p) }

// recordLineView is one line as the page reads it.
type recordLineView struct {
	ID       string
	Label    string
	Type     string
	Unit     string
	Decimals int
	HardMin  float64
	HardMax  float64
	Usual    *struct{ Min, Max float64 }
	Options  []struct {
		ID       string
		Label    string
		Abnormal bool
	}
	Retired  bool
	Used     bool
	Platform bool
}

type recordBoxView struct {
	ID           *uuid.UUID
	Platform     string
	Name         string
	HospitalID   *uuid.UUID
	HospitalName string
	Lines        []recordLineView
	OnSummary    bool
	Revision     int32
	Retired      bool
}

type recordBoxesView struct {
	Boxes      []recordBoxView
	Hospitals  []struct{ ID uuid.UUID }
	CanChange  bool
	MaxLines   int
	MaxOptions int
}

func listBoxes(t *testing.T, c *apitest.Client, org uuid.UUID) recordBoxesView {
	t.Helper()
	r := c.Do("GET", boxesPath(org, ""), nil)
	r.Want(t, http.StatusOK)
	var got recordBoxesView
	r.Decode(t, &got)
	return got
}

func findBox(v recordBoxesView, name string) *recordBoxView {
	for i := range v.Boxes {
		if v.Boxes[i].Name == name {
			return &v.Boxes[i]
		}
	}
	return nil
}

func lineNamed(b *recordBoxView, label string) *recordLineView {
	for i := range b.Lines {
		if b.Lines[i].Label == label {
			return &b.Lines[i]
		}
	}
	return nil
}

// mrsaLines is the seed's example box: a date, a choice and a yes/no, plus text and a number.
const mrsaLines = `[
	{"label": "Date taken", "type": "date"},
	{"label": "Site", "type": "text"},
	{"label": "Result", "type": "choice", "options": [{"label": "Negative"}, {"label": "Positive", "abnormal": true}]},
	{"label": "Decolonisation started", "type": "yesno", "options": [{"id": "no", "abnormal": true}]},
	{"label": "Swabs taken", "type": "number", "decimals": 0, "hardMin": 0, "hardMax": 20, "usual": {"min": 1, "max": 4}}]`

// addBox makes one of the trust's own boxes and returns its id.
func addBox(t *testing.T, c *apitest.Client, org uuid.UUID, body map[string]any) uuid.UUID {
	t.Helper()
	r := c.Do("POST", boxesPath(org, ""), body)
	r.Want(t, http.StatusCreated)
	var got struct{ ID uuid.UUID }
	r.Decode(t, &got)
	return got.ID
}

// recordsAt is GET …/observations at one hospital, read by c.
func recordsAt(t *testing.T, c *apitest.Client, h apitest.Hospital, e apitest.Episode) obsView {
	t.Helper()
	r := c.Do("GET", obsPath(h, e, ""), nil)
	r.Want(t, http.StatusOK)
	var v obsView
	r.Decode(t, &v)
	return v
}

// obsReading is one value of GET …/observations.
type obsReading = struct {
	ID            uuid.UUID
	Kind          string
	Value, Value2 *float64
	Unit, Note    *string
	Choice        *string
	ValueDate     *string
	EnteredByName string
	Corrects      *uuid.UUID
	Reason        *string
	SupersededBy  *uuid.UUID
	ErrorAt       *time.Time
	ErrorByName   *string
	ErrorReason   *string
}

// readingOf is the value of one line that still counts.
func readingOf(t *testing.T, w *clinic, e apitest.Episode, kind string) obsReading {
	t.Helper()
	for _, r := range recordsAt(t, w.clinician, w.a, e).Readings {
		if r.Kind == kind && r.SupersededBy == nil && r.ErrorAt == nil {
			return r
		}
	}
	t.Fatalf("no value of %q counts", kind)
	return obsReading{}
}

// hasBox says whether the boxes sent with an episode hold one of this name.
func hasBox(boxes []struct {
	Key, Label string
	Kinds      []string
	Trust      bool
	OnSummary  bool
	Retired    bool
}, name string) bool {
	for _, b := range boxes {
		if b.Label == name {
			return true
		}
	}
	return false
}

// recordWorld is a clinic with a whole-trust admin of A and an admin of A1 only.
type recordWorld struct {
	*clinic
	ada      *apitest.Client // a whole-trust admin of A
	siteAdm  *apitest.Client // an admin of hospital A only
	otherAdm *apitest.Client // a whole-trust admin of B
}

func newRecordWorld(t *testing.T) *recordWorld {
	t.Helper()
	w := &recordWorld{clinic: newClinic(t)}
	w.ada = w.anon.LoginAs(t, w.fx.TrustUser(t, w.a.Org, "admin"))
	w.siteAdm = w.anon.LoginAs(t, w.fx.User(t, w.a, "admin"))
	w.otherAdm = w.anon.LoginAs(t, w.fx.TrustUser(t, w.b.Org, "admin"))
	return w
}

func TestRecordBoxes(t *testing.T) {
	t.Parallel()
	w := newRecordWorld(t)

	t.Run("happy path: a box of every type, read back by a clinician", func(t *testing.T) {
		id := addBox(t, w.ada, w.a.Org, map[string]any{"name": "MRSA screening", "lines": json.RawMessage(mrsaLines), "onSummary": true})
		got := listBoxes(t, w.clinician, w.a.Org) // everyone in the trust reads them
		box := findBox(got, "MRSA screening")
		if box == nil || box.ID == nil || *box.ID != id || !box.OnSummary || box.Revision != 1 || len(box.Lines) != 5 {
			t.Fatalf("box = %+v", box)
		}
		if box.Lines[0].Type != "date" || box.Lines[0].ID == "" || strings.HasPrefix(box.Lines[0].ID, "0") {
			t.Errorf("the date line = %+v", box.Lines[0])
		}
		result := lineNamed(box, "Result")
		if result == nil || len(result.Options) != 2 || !result.Options[1].Abnormal || result.Options[0].ID == "" {
			t.Errorf("the choice line = %+v", result)
		}
		if yn := lineNamed(box, "Decolonisation started"); yn == nil || len(yn.Options) != 2 ||
			yn.Options[0].ID != "yes" || yn.Options[0].Label != "Yes" || !yn.Options[1].Abnormal {
			t.Errorf("the yes/no line = %+v", yn)
		}
		if got.CanChange != false {
			t.Errorf("a clinician may not change them")
		}
		if !listBoxes(t, w.ada, w.a.Org).CanChange {
			t.Errorf("a whole-trust admin may")
		}
		// Preopsis's two come first, with their own lines marked, and the trust's own after.
		if got.Boxes[0].Name != "Vital signs" || got.Boxes[1].Name != "Blood results" || got.Boxes[0].Platform != "vitals" {
			t.Fatalf("boxes = %+v", got.Boxes)
		}
		if !got.Boxes[0].Lines[0].Platform || got.Boxes[0].Lines[0].Label != "Height" {
			t.Errorf("Preopsis's first line = %+v", got.Boxes[0].Lines[0])
		}
	})

	t.Run("CRP is added to Blood results and comes after Preopsis's lines", func(t *testing.T) {
		addBox(t, w.ada, w.a.Org, map[string]any{"platformBox": "bloods",
			"lines": json.RawMessage(`[{"label": "CRP", "type": "number", "unit": "mg/L", "decimals": 1, "hardMin": 0, "hardMax": 500, "usual": {"min": 0, "max": 5}}]`)})
		bloods := findBox(listBoxes(t, w.ada, w.a.Org), "Blood results")
		if bloods == nil || bloods.Platform != "bloods" || bloods.ID == nil {
			t.Fatalf("Blood results = %+v", bloods)
		}
		last := bloods.Lines[len(bloods.Lines)-1]
		if last.Label != "CRP" || last.Platform || last.Unit != "mg/L" {
			t.Errorf("the last line of Blood results = %+v", last)
		}
		// One row per trust per box of ours.
		w.ada.Do("POST", boxesPath(w.a.Org, ""), map[string]any{"platformBox": "bloods", "lines": json.RawMessage(`[]`)}).
			Want(t, http.StatusConflict)
		// Preopsis's own box can't be renamed, retired or kept off the Summary.
		r := w.ada.Do("PATCH", boxesPath(w.a.Org, "/"+bloods.ID.String()), map[string]any{"retired": true, "revision": bloods.Revision})
		r.Want(t, http.StatusBadRequest)
		if !strings.Contains(r.Message(), "Preopsis's own boxes") {
			t.Errorf("message = %q", r.Message())
		}
		// And its lines are never for one hospital.
		w.ada.Do("POST", boxesPath(w.a.Org, ""), map[string]any{"platformBox": "vitals", "hospitalId": w.a.ID.String(),
			"lines": json.RawMessage(`[]`)}).Want(t, http.StatusBadRequest)
	})

	t.Run("a stale save is refused", func(t *testing.T) {
		id := addBox(t, w.ada, w.a.Org, map[string]any{"name": "Stale box", "lines": json.RawMessage(`[{"label": "A", "type": "text"}]`)})
		path := boxesPath(w.a.Org, "/"+id.String())
		w.ada.Do("PATCH", path, map[string]any{"name": "Stale box two", "revision": 1}).Want(t, http.StatusNoContent)
		r := w.ada.Do("PATCH", path, map[string]any{"name": "Stale box three", "revision": 1})
		r.Want(t, http.StatusConflict)
		if !strings.Contains(r.String(), `"stale"`) || strings.Contains(r.String(), "episode") {
			t.Errorf("a stale save answered %s", r.String())
		}
	})

	// The other tab took a line away, so this tab's lines name one that isn't there: still "reload",
	// never "couldn't be read" (S74 verification 1, note 2).
	t.Run("a stale save of a line taken away elsewhere is refused as stale", func(t *testing.T) {
		name := "Stale lines box"
		id := addBox(t, w.ada, w.a.Org, map[string]any{"name": name, "lines": json.RawMessage(`[{"label": "A", "type": "text"}, {"label": "B", "type": "text"}]`)})
		path := boxesPath(w.a.Org, "/"+id.String())
		was := findBox(listBoxes(t, w.ada, w.a.Org), name)
		a := map[string]any{"id": was.Lines[0].ID, "label": "A", "type": "text"}
		b := map[string]any{"id": was.Lines[1].ID, "label": "B", "type": "text"}
		w.ada.Do("PATCH", path, map[string]any{"revision": 1, "lines": []any{a}}).Want(t, http.StatusNoContent)
		r := w.ada.Do("PATCH", path, map[string]any{"revision": 1, "lines": []any{a, b}})
		r.Want(t, http.StatusConflict)
		if !strings.Contains(r.String(), `"stale"`) {
			t.Errorf("a stale save answered %s", r.String())
		}
		if now := findBox(listBoxes(t, w.ada, w.a.Org), name); len(now.Lines) != 1 || now.Revision != 2 {
			t.Errorf("the refused save changed the box: %+v", now)
		}
	})

	t.Run("no sign-in", func(t *testing.T) {
		w.anon.Do("GET", boxesPath(w.a.Org, ""), nil).Want(t, http.StatusUnauthorized)
		w.anon.Do("POST", boxesPath(w.a.Org, ""), map[string]any{"name": "No"}).Want(t, http.StatusUnauthorized)
		w.anon.Do("PATCH", boxesPath(w.a.Org, "/"+uuid.New().String()), map[string]any{"name": "No", "revision": 1}).
			Want(t, http.StatusUnauthorized)
	})

	t.Run("wrong role: a clinician, a trust super clinician and one hospital's admin read but can't change", func(t *testing.T) {
		id := addBox(t, w.ada, w.a.Org, map[string]any{"name": "Role box", "lines": json.RawMessage(`[{"label": "A", "type": "text"}]`)})
		path := boxesPath(w.a.Org, "/"+id.String())
		for _, c := range []*apitest.Client{w.clinician, w.author, w.siteAdm} {
			listBoxes(t, c, w.a.Org) // reading is everyone's
			c.Do("POST", boxesPath(w.a.Org, ""), map[string]any{"name": "Theirs", "lines": json.RawMessage(`[]`)}).Want(t, http.StatusForbidden)
			c.Do("PATCH", path, map[string]any{"name": "Theirs", "revision": 1}).Want(t, http.StatusForbidden)
		}
		if after := findBox(listBoxes(t, w.ada, w.a.Org), "Role box"); after == nil || after.Revision != 1 {
			t.Errorf("a refused change saved: %+v", after)
		}
	})

	t.Run("another trust's: Bea's admin sees none of A's and can't change one", func(t *testing.T) {
		id := addBox(t, w.ada, w.a.Org, map[string]any{"name": "A's box", "lines": json.RawMessage(`[{"label": "A", "type": "text"}]`)})
		w.otherAdm.Do("GET", boxesPath(w.a.Org, ""), nil).Want(t, http.StatusNotFound)
		w.otherAdm.Do("PATCH", boxesPath(w.a.Org, "/"+id.String()), map[string]any{"name": "Bea's", "revision": 1}).Want(t, http.StatusNotFound)
		// Nor by its id from her own trust: a box is only ever found in the trust that owns it.
		w.otherAdm.Do("PATCH", boxesPath(w.b.Org, "/"+id.String()), map[string]any{"name": "Bea's", "revision": 1}).Want(t, http.StatusNotFound)
		if boxes := listBoxes(t, w.otherAdm, w.b.Org); findBox(boxes, "A's box") != nil {
			t.Errorf("trust B can see A's box")
		}
	})

	t.Run("invalid input: the refusal names the line", func(t *testing.T) {
		for body, want := range map[string]string{
			`{"name": "  ", "lines": []}`:                                                                 "Enter the box's name.",
			`{"name": "Vital Signs", "lines": []}`:                                                        "A box can't be called “Vital Signs”: Preopsis already has one with that name.",
			`{"name": "Bad 1", "lines": [{"label": "CRP", "type": "number"}]}`:                            "CRP: give the hard limits, so a slipped decimal point is caught.",
			`{"name": "Bad 2", "lines": [{"label": "X", "type": "choice", "options": [{"label": "a"}]}]}`: "X: give 2 to 20 choices.",
			`{"name": "Bad 3", "lines": [{"label": "X", "type": "elephant"}]}`:                            "X: “elephant” isn't a kind of line.",
			`{"name": "Bad 4", "lines": {}}`:                                                              "The box's lines couldn't be read.",
		} {
			var in map[string]any
			if err := json.Unmarshal([]byte(body), &in); err != nil {
				t.Fatal(err)
			}
			r := w.ada.Do("POST", boxesPath(w.a.Org, ""), in)
			r.Want(t, http.StatusBadRequest)
			if r.Message() != want {
				t.Errorf("%s: message = %q, want %q", body, r.Message(), want)
			}
		}
		// A name the trust already has is a 409, retired ones included.
		addBox(t, w.ada, w.a.Org, map[string]any{"name": "Taken", "lines": json.RawMessage(`[]`)})
		w.ada.Do("POST", boxesPath(w.a.Org, ""), map[string]any{"name": " taken ", "lines": json.RawMessage(`[]`)}).
			Want(t, http.StatusConflict)
	})
}

// A line a clinician has used is locked: its name, type, unit and decimals are fixed, and it can't be taken
// away (S74 answers 2). The decision is made with the row held, so a first entry saved at the same
// moment can't slip past it.
func TestRecordBoxLockedLine(t *testing.T) {
	t.Parallel()
	w := newRecordWorld(t)
	id := addBox(t, w.ada, w.a.Org, map[string]any{"name": "Echo", "lines": json.RawMessage(
		`[{"label": "Left knee", "type": "text"}, {"label": "Spare", "type": "text"}]`)})
	path := boxesPath(w.a.Org, "/"+id.String())
	box := findBox(listBoxes(t, w.ada, w.a.Org), "Echo")
	knee, spare := box.Lines[0], box.Lines[1]

	// Nothing has been used yet, so it may be renamed and the spare taken away.
	w.ada.Do("PATCH", path, map[string]any{"revision": box.Revision, "lines": []any{
		map[string]any{"id": knee.ID, "label": "Left knee", "type": "text"}}}).Want(t, http.StatusNoContent)

	// A clinician fills it in. Now it's locked.
	save(t, w.clinic, w.ep, map[string]any{"box": id.String(), "takenAt": time.Now().Add(-time.Hour).Format(time.RFC3339),
		"values": []any{map[string]any{"kind": knee.ID, "note": "Made-up: no effusion"}}})
	box = findBox(listBoxes(t, w.ada, w.a.Org), "Echo")
	if !box.Lines[0].Used {
		t.Fatalf("the line isn't marked used: %+v", box.Lines[0])
	}
	for _, c := range []struct {
		name, want string
		lines      []any
	}{
		{"renamed", "Left knee: a clinician has already used this line, so its name can't change.",
			[]any{map[string]any{"id": knee.ID, "label": "Right knee", "type": "text"}}},
		{"retyped", "Right knee: a clinician has already used this line, so its type can't change.",
			[]any{map[string]any{"id": knee.ID, "label": "Right knee", "type": "date"}}},
		{"taken away", "Left knee: a clinician has already used this line. Retire it instead of taking it away.", []any{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := w.ada.Do("PATCH", path, map[string]any{"revision": box.Revision, "lines": c.lines})
			r.Want(t, http.StatusConflict) // not a 400: the request is fine, the line has been used
			if !strings.Contains(r.Message(), "already used this line") {
				t.Errorf("message = %q", r.Message())
			}
		})
	}
	// Retiring it is allowed, and the patient's value stays.
	w.ada.Do("PATCH", path, map[string]any{"revision": box.Revision, "lines": []any{
		map[string]any{"id": knee.ID, "label": "Left knee", "type": "text", "retired": true}}}).Want(t, http.StatusNoContent)
	view := recordsAt(t, w.clinician, w.a, w.ep)
	if len(view.Readings) != 1 || view.Readings[0].Note == nil || *view.Readings[0].Note != "Made-up: no effusion" {
		t.Errorf("the value went with the retired line: %+v", view.Readings)
	}
	// A retired line takes no new value, and a retired box no new entry.
	r := addObs(w.clinician, w.a, w.ep, map[string]any{"box": id.String(), "takenAt": time.Now().Add(-time.Hour).Format(time.RFC3339),
		"values": []any{map[string]any{"kind": knee.ID, "note": "Again"}}})
	r.Want(t, http.StatusBadRequest)
	if !strings.Contains(r.Message(), "has been retired") {
		t.Errorf("message = %q", r.Message())
	}
	_ = spare
}

// An entry of every type of line, and a correction of each (S74).
func TestRecordBoxEntries(t *testing.T) {
	t.Parallel()
	w := newRecordWorld(t)
	id := addBox(t, w.ada, w.a.Org, map[string]any{"name": "MRSA screening", "lines": json.RawMessage(mrsaLines)})
	box := findBox(listBoxes(t, w.ada, w.a.Org), "MRSA screening")
	line := func(label string) string { return lineNamed(box, label).ID }
	yesNo := lineNamed(box, "Decolonisation started")

	ids := save(t, w.clinic, w.ep, map[string]any{"box": id.String(), "takenAt": time.Now().Add(-time.Hour).Format(time.RFC3339),
		"values": []any{
			map[string]any{"kind": line("Date taken"), "date": "2026-12-01"},
			map[string]any{"kind": line("Site"), "note": "Made-up: nose"},
			map[string]any{"kind": line("Result"), "choice": lineNamed(box, "Result").Options[1].ID},
			map[string]any{"kind": yesNo.ID, "choice": "no"},
			map[string]any{"kind": line("Swabs taken"), "value": 2},
		}})
	if len(ids.IDs) != 5 {
		t.Fatalf("saved %d values", len(ids.IDs))
	}
	byKind := map[string]obsReading{}
	for _, r := range recordsAt(t, w.clinician, w.a, w.ep).Readings {
		byKind[r.Kind] = r
	}
	// A choice is stored as the option's id with the words it had when it was typed (answers 2).
	if got := byKind[line("Result")]; got.Choice == nil || got.Note == nil || *got.Note != "Positive" {
		t.Errorf("the choice = %+v", got)
	}
	if got := byKind[yesNo.ID]; got.Choice == nil || *got.Choice != "no" || got.Note == nil || *got.Note != "No" {
		t.Errorf("the yes/no = %+v", got)
	}
	if got := byKind[line("Date taken")]; got.ValueDate == nil || *got.ValueDate != "2026-12-01" {
		t.Errorf("the date = %+v", got)
	}
	// A later change to the choices leaves the stored words alone.
	box = findBox(listBoxes(t, w.ada, w.a.Org), "MRSA screening")
	lines := []any{}
	for _, l := range box.Lines {
		item := map[string]any{"id": l.ID, "label": l.Label, "type": l.Type}
		if l.Type == "number" {
			item["unit"], item["decimals"], item["hardMin"], item["hardMax"] = l.Unit, l.Decimals, l.HardMin, l.HardMax
		}
		if l.Label == "Result" {
			item["options"] = []any{
				map[string]any{"id": l.Options[0].ID, "label": "Negative"},
				map[string]any{"id": l.Options[1].ID, "label": "Positive"},
				map[string]any{"label": "Not done"},
			}
		} else if len(l.Options) > 0 {
			opts := []any{}
			for _, o := range l.Options {
				opts = append(opts, map[string]any{"id": o.ID, "label": o.Label, "abnormal": o.Abnormal})
			}
			item["options"] = opts
		}
		lines = append(lines, item)
	}
	w.ada.Do("PATCH", boxesPath(w.a.Org, "/"+id.String()), map[string]any{"revision": box.Revision, "lines": lines}).
		Want(t, http.StatusNoContent)
	if got := readingOf(t, w.clinic, w.ep, line("Result")); got.Note == nil || *got.Note != "Positive" {
		t.Errorf("the stored words changed with the choices: %+v", got)
	}

	// Each type can be corrected, with a reason; the old value stays, superseded.
	for _, c := range []struct {
		kind string
		body map[string]any
	}{
		{line("Date taken"), map[string]any{"date": "2026-12-02", "reason": "Made-up: the swab was taken the next day"}},
		{line("Site"), map[string]any{"note": "Made-up: groin", "reason": "Made-up: typed the wrong site"}},
		{line("Result"), map[string]any{"choice": lineNamed(box, "Result").Options[0].ID, "reason": "Made-up: the lab corrected it"}},
		{line("Swabs taken"), map[string]any{"value": 3, "reason": "Made-up: three swabs"}},
	} {
		was := readingOf(t, w.clinic, w.ep, c.kind)
		w.clinician.Do("POST", obsPath(w.a, w.ep, "/"+was.ID.String()+"/correct"), c.body).Want(t, http.StatusCreated)
		now := readingOf(t, w.clinic, w.ep, c.kind)
		if now.ID == was.ID || now.Corrects == nil || *now.Corrects != was.ID {
			t.Errorf("%s: the correction = %+v", c.kind, now)
		}
	}

	t.Run("invalid values are refused and save nothing", func(t *testing.T) {
		for _, c := range []struct {
			name, want string
			value      map[string]any
		}{
			{"an unknown choice", "Result: choose one of its choices.", map[string]any{"kind": line("Result"), "choice": "nope"}},
			{"a date in the future", "Date taken: the date can't be in the future.",
				map[string]any{"kind": line("Date taken"), "date": time.Now().AddDate(1, 0, 0).Format(time.DateOnly)}},
			{"a number over the limits", "Swabs taken must be from 0 to 20.", map[string]any{"kind": line("Swabs taken"), "value": 99}},
			{"a value on a line of another box", fmt.Sprintf("%q isn't part of Vital signs.", line("Site")),
				map[string]any{"kind": line("Site"), "note": "x"}},
		} {
			t.Run(c.name, func(t *testing.T) {
				box := id.String()
				if strings.Contains(c.want, "Vital signs") {
					box = "vitals"
				}
				r := addObs(w.clinician, w.a, w.ep, map[string]any{"box": box,
					"takenAt": time.Now().Add(-time.Hour).Format(time.RFC3339), "values": []any{c.value}})
				r.Want(t, http.StatusBadRequest)
				if r.Message() != c.want {
					t.Errorf("message = %q, want %q", r.Message(), c.want)
				}
			})
		}
	})

	t.Run("another trust's box, and one hospital's box at the other hospital, aren't there", func(t *testing.T) {
		theirs := addBox(t, w.otherAdm, w.b.Org, map[string]any{"name": "Theirs", "lines": json.RawMessage(`[{"label": "A", "type": "text"}]`)})
		r := addObs(w.clinician, w.a, w.ep, map[string]any{"box": theirs.String(),
			"takenAt": time.Now().Add(-time.Hour).Format(time.RFC3339), "values": []any{map[string]any{"kind": "x1", "note": "x"}}})
		r.Want(t, http.StatusBadRequest)
		// A box for hospital A only isn't at A2.
		mine := addBox(t, w.ada, w.a.Org, map[string]any{"name": "A only", "hospitalId": w.a.ID.String(),
			"lines": json.RawMessage(`[{"label": "A", "type": "text"}]`)})
		if findBox(listBoxes(t, w.ada, w.a.Org), "A only") == nil {
			t.Fatal("the hospital's box isn't listed for the trust")
		}
		ep2 := w.fx.EpisodeAt(t, w.hq, w.a2, w.cara)
		r = addObs(w.site2, w.a2, ep2, map[string]any{"box": mine.String(),
			"takenAt": time.Now().Add(-time.Hour).Format(time.RFC3339), "values": []any{map[string]any{"kind": "x1", "note": "x"}}})
		r.Want(t, http.StatusBadRequest)
		// And it is in the boxes at hospital A itself.
		if boxes := recordsAt(t, w.clinician, w.a, w.ep).Boxes; !hasBox(boxes, "A only") {
			t.Errorf("the hospital's own box isn't in its episode's boxes: %+v", boxes)
		}
		if boxes := recordsAt(t, w.site2, w.a2, ep2).Boxes; hasBox(boxes, "A only") {
			t.Errorf("another hospital's box is in A2's boxes: %+v", boxes)
		}
	})
}
