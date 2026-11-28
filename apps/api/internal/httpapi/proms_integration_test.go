//go:build integration

package httpapi_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/apitest"
)

// The PROMs library (plan C9, session S56; PRM-07, PRM-08): each licensed instrument's licence
// note in the console, the trust's PROMs page and an instrument's preview, and the trust's own
// recovery check-ins.

type licenceView struct {
	Holder, Until string
	Expired       bool
}

// licenceTrust is the console's trust with its licence notes (S56 answers 4).
type licenceTrust struct {
	Licences          map[string]licenceView // set for the trust
	EffectiveLicences map[string]licenceView
	OptInDefs         []struct{ Key string }
	LicenceDefs       []struct{ Key, Label, For string }
	Hospitals         []struct {
		ID                uuid.UUID
		Licences          map[string]licenceView // set for this hospital
		EffectiveLicences map[string]licenceView
	}
}

func patchLicences(t *testing.T, c *apitest.Client, path string, body any, want int) licenceTrust {
	t.Helper()
	r := c.Do("PATCH", path, body)
	r.Want(t, want)
	var got licenceTrust
	if want == http.StatusOK {
		r.Decode(t, &got)
	}
	return got
}

func TestAdminLicenceNotes(t *testing.T) {
	w := newAdminWorld(t)
	a2 := w.fx.HospitalIn(t, w.a1.Org)
	trust := adminOrgPath(w.a1.Org, "")
	hosp := func(h apitest.Hospital) string { return adminOrgPath(w.a1.Org, "/hospitals/"+h.ID.String()) }
	day := func(days int) string { return w.c.Clock.Now().AddDate(0, 0, days).Format(time.DateOnly) }
	note := func(holder, until string) map[string]any { return map[string]any{"holder": holder, "until": until} }

	t.Run("happy path: the trust's note, a hospital's own, and back to following the trust", func(t *testing.T) {
		got := patchLicences(t, w.samC, trust, map[string]any{"licences": map[string]any{"licence.eq5d5l": note("  Trust A NHS  ", day(120))}}, http.StatusOK)
		if l := got.Licences["licence.eq5d5l"]; l.Holder != "Trust A NHS" || l.Until != day(120) || l.Expired {
			t.Errorf("trust's note = %+v", l)
		}
		h := got.Hospitals[0]
		if l := h.EffectiveLicences["licence.eq5d5l"]; l.Holder != "Trust A NHS" {
			t.Errorf("a hospital follows the trust's note: %+v", h)
		}
		got = patchLicences(t, w.samC, hosp(a2), map[string]any{"licences": map[string]any{"licence.eq5d5l": note("Hospital A2 itself", day(-1))}}, http.StatusOK)
		for _, h := range got.Hospitals {
			l := h.EffectiveLicences["licence.eq5d5l"]
			switch h.ID {
			case a2.ID:
				if l.Holder != "Hospital A2 itself" || !l.Expired || h.Licences["licence.eq5d5l"].Holder == "" {
					t.Errorf("A2's own, expired yesterday: %+v", h)
				}
			case w.a1.ID:
				if l.Holder != "Trust A NHS" || l.Expired {
					t.Errorf("A1 still follows the trust: %+v", h)
				}
			}
		}
		got = patchLicences(t, w.samC, hosp(a2), map[string]any{"licences": map[string]any{"licence.eq5d5l": nil}}, http.StatusOK)
		for _, h := range got.Hospitals {
			if h.ID == a2.ID && (h.Licences["licence.eq5d5l"].Holder != "" || h.EffectiveLicences["licence.eq5d5l"].Holder != "Trust A NHS") {
				t.Errorf("null: A2 follows the trust again: %+v", h)
			}
		}
		if n := count(t, w.c.DB, `SELECT count(*) FROM hospitals WHERE id = $1 AND settings ? 'licence.eq5d5l'`, a2.ID); n != 0 {
			t.Error("the hospital's note is still stored")
		}
	})
	t.Run("a date in the past only warns: the opt-in is untouched", func(t *testing.T) {
		got := patchAdmin(t, w, trust, map[string]any{"optIns": map[string]any{"feature.proms": true, "instrument.oxfordHip": true}}, http.StatusOK)
		if !got.EffectiveOptIns["instrument.oxfordHip"] {
			t.Fatal("set up")
		}
		lt := patchLicences(t, w.samC, trust, map[string]any{"licences": map[string]any{"licence.oxfordHip": note("Trust A", day(-30))}}, http.StatusOK)
		if !lt.EffectiveLicences["licence.oxfordHip"].Expired {
			t.Errorf("expired = %+v", lt.EffectiveLicences)
		}
		r := w.samC.Do("GET", trust, nil)
		r.Want(t, http.StatusOK)
		var after adminTrust
		r.Decode(t, &after)
		if !after.EffectiveOptIns["instrument.oxfordHip"] {
			t.Error("an expired licence switched the instrument off")
		}
	})
	t.Run("the opt-ins stay switches; the notes are listed apart", func(t *testing.T) {
		got := patchLicences(t, w.samC, trust, map[string]any{"status": "active"}, http.StatusOK)
		for _, d := range got.OptInDefs {
			if strings.HasPrefix(d.Key, "licence.") {
				t.Errorf("a licence note among the switches: %s", d.Key)
			}
		}
		if len(got.LicenceDefs) != 3 || got.LicenceDefs[0].For != "instrument.eq5d5l" {
			t.Errorf("licence defs = %+v", got.LicenceDefs)
		}
	})
	t.Run("no sign-in", func(t *testing.T) {
		refused(t, w.c.Do("PATCH", trust, map[string]any{"licences": map[string]any{"licence.eq5d5l": note("X", "")}}), http.StatusUnauthorized)
	})
	t.Run("wrong role: the trust's own admin can't set it, here or in Settings", func(t *testing.T) {
		refused(t, w.adaC.Do("PATCH", trust, map[string]any{"licences": map[string]any{"licence.eq5d5l": note("X", "")}}), http.StatusForbidden)
		refused(t, w.adaC.Do("PATCH", "/api/o/"+w.a1.Org.String()+"/settings",
			map[string]any{"hospitalId": nil, "values": map[string]any{"licence.eq5d5l": note("X", "")}}), http.StatusForbidden)
	})
	t.Run("another trust: trust B's hospital under trust A", func(t *testing.T) {
		refused(t, w.samC.Do("PATCH", adminOrgPath(w.a1.Org, "/hospitals/"+w.b1.ID.String()),
			map[string]any{"licences": map[string]any{"licence.eq5d5l": note("X", "")}}), http.StatusNotFound)
		if n := count(t, w.c.DB, `SELECT count(*) FROM hospitals WHERE id = $1 AND settings ? 'licence.eq5d5l'`, w.b1.ID); n != 0 {
			t.Error("written to trust B's hospital")
		}
	})
	t.Run("invalid input: nothing written", func(t *testing.T) {
		before := count(t, w.c.DB, `SELECT count(*) FROM orgs WHERE id = $1 AND settings ? 'licence.oxfordKnee'`, w.a1.Org)
		for _, b := range []map[string]any{
			{"licences": map[string]any{"licence.oxfordKnee": note("A", "31/03/2027")}},
			{"licences": map[string]any{"licence.oxfordKnee": note("A", "2027-02-30")}},
			{"licences": map[string]any{"licence.oxfordKnee": note(strings.Repeat("x", 201), "")}},
			{"licences": map[string]any{"licence.oxfordKnee": "Trust A"}},
			{"licences": map[string]any{"feature.proms": note("A", "")}},
			{"licences": map[string]any{"licence.nope": note("A", "")}},
			{"licences": map[string]any{}},
		} {
			patchLicences(t, w.samC, trust, b, http.StatusBadRequest)
		}
		if after := count(t, w.c.DB, `SELECT count(*) FROM orgs WHERE id = $1 AND settings ? 'licence.oxfordKnee'`, w.a1.Org); after != before {
			t.Error("written")
		}
	})
	t.Run("an empty note is no note", func(t *testing.T) {
		patchLicences(t, w.samC, trust, map[string]any{"licences": map[string]any{"licence.oxfordKnee": note("Trust A", "")}}, http.StatusOK)
		got := patchLicences(t, w.samC, trust, map[string]any{"licences": map[string]any{"licence.oxfordKnee": note(" ", "")}}, http.StatusOK)
		if _, ok := got.Licences["licence.oxfordKnee"]; ok {
			t.Errorf("an empty note was kept: %+v", got.Licences)
		}
	})
}

// promsWorld is trust A (hospitals A1 and A2) and trust B, with the platform admin to opt them in.
type promsWorld struct {
	*cast
	a2        apitest.Hospital
	sam       *apitest.Client
	admin     *apitest.Client // trust A's whole-trust admin
	trustClin *apitest.Client // a clinician of the whole of trust A
}

func newPromsWorld(t *testing.T) *promsWorld {
	t.Helper()
	w := &promsWorld{cast: newCast(t)}
	w.a2 = w.fx.HospitalIn(t, w.a.Org)
	w.sam = w.anon.LoginAs(t, w.fx.PlatformAdmin(t))
	w.admin = w.anon.LoginAs(t, w.fx.TrustUser(t, w.a.Org, "admin"))
	w.trustClin = w.anon.LoginAs(t, w.fx.TrustUser(t, w.a.Org, "clinician"))
	return w
}

func (w *promsWorld) optIn(t *testing.T, h *apitest.Hospital, optIns map[string]any) {
	t.Helper()
	path := adminOrgPath(w.a.Org, "")
	if h != nil {
		path = adminOrgPath(h.Org, "/hospitals/"+h.ID.String())
	}
	w.sam.Do("PATCH", path, map[string]any{"optIns": optIns}).Want(t, http.StatusOK)
}

type promsPage struct {
	Hospitals []struct {
		ID      uuid.UUID
		Name    string
		PromsOn bool
	}
	Instruments []struct {
		ID, Name, Owner, Licence, Source string
		Hospitals                        []struct {
			ID      uuid.UUID
			Allowed bool
			Licence *licenceView
		}
	}
	CheckIns []struct {
		ID         uuid.UUID
		Name       string
		Status     string
		HospitalID *uuid.UUID
	}
}

func (p promsPage) allowed(instrument string, h uuid.UUID) bool {
	for _, in := range p.Instruments {
		if in.ID == instrument {
			for _, x := range in.Hospitals {
				if x.ID == h {
					return x.Allowed
				}
			}
		}
	}
	return false
}

func getProms(t *testing.T, c *apitest.Client, org uuid.UUID) promsPage {
	t.Helper()
	r := c.Do("GET", "/api/o/"+org.String()+"/proms", nil)
	r.Want(t, http.StatusOK)
	var p promsPage
	r.Decode(t, &p)
	return p
}

func TestPromsPage(t *testing.T) {
	w := newPromsWorld(t)
	page := "/api/o/" + w.a.Org.String() + "/proms"

	promsOn := func(t *testing.T, c *apitest.Client) bool {
		t.Helper()
		r := c.Do("GET", "/api/me", nil)
		r.Want(t, http.StatusOK)
		var me struct {
			Trusts []struct {
				ID      uuid.UUID
				PromsOn bool
			}
		}
		r.Decode(t, &me)
		for _, tr := range me.Trusts {
			if tr.ID == w.a.Org {
				return tr.PromsOn
			}
		}
		t.Fatal("trust A isn't in /api/me")
		return false
	}
	t.Run("PROMs off for the whole trust: refused, and /api/me says so (the PROMs link is gone)", func(t *testing.T) {
		refused(t, w.author.Do("GET", page, nil), http.StatusForbidden)
		if promsOn(t, w.author) {
			t.Error("/api/me says PROMs are on")
		}
	})
	// Manual test 1: A1 opted in to EQ-5D-5L and the Oxford Hip Score, A2 not.
	w.optIn(t, &w.a, map[string]any{"feature.proms": true, "instrument.eq5d5l": true, "instrument.oxfordHip": true})
	w.sam.Do("PATCH", adminOrgPath(w.a.Org, ""), map[string]any{"licences": map[string]any{
		"licence.eq5d5l": map[string]any{"holder": "Trust A NHS", "until": "2020-01-01"}}}).Want(t, http.StatusOK)
	checkIn := w.fx.CheckIn(t, w.a, w.alex, "published", "checkin.json")
	w.fx.CheckIn(t, w.b, w.bea, "published", "checkin.json")
	hq := w.fx.PublishedHQ(t, w.a, w.alex, "basic.json")

	t.Run("/api/me: on for whole-trust super clinicians and admins once a hospital opts in; not for a clinician", func(t *testing.T) {
		if !promsOn(t, w.author) || !promsOn(t, w.admin) || promsOn(t, w.clin) {
			t.Error("promsOn is wrong")
		}
	})
	t.Run("happy path: each instrument with its owner, licence and who's opted in; the trust's check-ins", func(t *testing.T) {
		for _, c := range []*apitest.Client{w.author, w.admin} {
			p := getProms(t, c, w.a.Org)
			if len(p.Instruments) != 3 || p.Instruments[0].Owner == "" || p.Instruments[0].Licence == "" {
				t.Fatalf("instruments = %+v", p.Instruments)
			}
			if !p.allowed("eq5d5l", w.a.ID) || !p.allowed("oxfordhip", w.a.ID) || p.allowed("oxfordknee", w.a.ID) {
				t.Errorf("A1 = %+v", p.Instruments)
			}
			if p.allowed("eq5d5l", w.a2.ID) || p.allowed("oxfordhip", w.a2.ID) {
				t.Errorf("A2 isn't opted in: %+v", p.Instruments)
			}
			eq := p.Instruments[0].Hospitals
			for _, h := range eq {
				if h.Licence == nil || h.Licence.Holder != "Trust A NHS" || !h.Licence.Expired {
					t.Errorf("the trust's note, expired, at each hospital: %+v", h)
				}
			}
			if len(p.CheckIns) != 1 || p.CheckIns[0].ID != checkIn.ID || p.CheckIns[0].Status != "published" {
				t.Errorf("check-ins = %+v; want only trust A's, not its HQ %s", p.CheckIns, hq.ID)
			}
		}
	})
	t.Run("the hospital's own value wins over the trust's (ORG-05)", func(t *testing.T) {
		w.optIn(t, nil, map[string]any{"feature.proms": true, "instrument.oxfordKnee": true})
		w.optIn(t, &w.a, map[string]any{"instrument.oxfordKnee": false})
		p := getProms(t, w.author, w.a.Org)
		if p.allowed("oxfordknee", w.a.ID) || !p.allowed("oxfordknee", w.a2.ID) {
			t.Errorf("A1 opted out of the trust's yes; A2 follows it: %+v", p.Instruments)
		}
		w.optIn(t, nil, map[string]any{"feature.proms": nil, "instrument.oxfordKnee": nil})
		w.optIn(t, &w.a, map[string]any{"instrument.oxfordKnee": nil})
	})
	t.Run("no sign-in", func(t *testing.T) {
		refused(t, w.anon.Do("GET", page, nil), http.StatusUnauthorized)
	})
	t.Run("wrong role: a clinician, of a hospital or the whole trust", func(t *testing.T) {
		refused(t, w.clin.Do("GET", page, nil), http.StatusForbidden)
		refused(t, w.trustClin.Do("GET", page, nil), http.StatusForbidden)
	})
	t.Run("another trust: Bea can't read trust A's; her own trust has PROMs off", func(t *testing.T) {
		refused(t, w.other.Do("GET", page, nil), http.StatusNotFound)
		refused(t, w.other.Do("GET", "/api/o/"+w.b.Org.String()+"/proms", nil), http.StatusForbidden)
	})
	t.Run("invalid input: not a trust id", func(t *testing.T) {
		refused(t, w.author.Do("GET", "/api/o/nope/proms", nil), http.StatusNotFound)
	})
}

func TestPromsPreview(t *testing.T) {
	w := newPromsWorld(t)
	preview := func(c *apitest.Client, id string) *apitest.Resp {
		return c.Do("GET", "/api/o/"+w.a.Org.String()+"/proms/"+id, nil)
	}
	w.optIn(t, &w.a, map[string]any{"feature.proms": true, "instrument.eq5d5l": true})

	t.Run("happy path: the locked content, with its owner and licence", func(t *testing.T) {
		r := preview(w.author, "eq5d5l")
		r.Want(t, http.StatusOK)
		var got struct {
			ID, Name, Owner, Licence, Source string
			Content                          json.RawMessage
		}
		r.Decode(t, &got)
		if got.ID != "eq5d5l" || got.Owner == "" || !strings.Contains(string(got.Content), "eq5d_mobility") {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("refused for a trust with no hospital opted in to it (403)", func(t *testing.T) {
		refused(t, preview(w.author, "oxfordknee"), http.StatusForbidden)
	})
	t.Run("the hospital override wins: the trust on, every hospital off", func(t *testing.T) {
		w.optIn(t, nil, map[string]any{"feature.proms": true, "instrument.oxfordHip": true})
		w.optIn(t, &w.a, map[string]any{"instrument.oxfordHip": false})
		w.optIn(t, &w.a2, map[string]any{"instrument.oxfordHip": false})
		refused(t, preview(w.author, "oxfordhip"), http.StatusForbidden)
		w.optIn(t, &w.a2, map[string]any{"instrument.oxfordHip": nil}) // A2 follows the trust again
		preview(w.author, "oxfordhip").Want(t, http.StatusOK)
	})
	t.Run("no sign-in", func(t *testing.T) {
		refused(t, preview(w.anon, "eq5d5l"), http.StatusUnauthorized)
	})
	t.Run("wrong role", func(t *testing.T) {
		refused(t, preview(w.clin, "eq5d5l"), http.StatusForbidden)
	})
	t.Run("another trust", func(t *testing.T) {
		refused(t, preview(w.other, "eq5d5l"), http.StatusNotFound)
	})
	t.Run("invalid input: an instrument Preopsis hasn't", func(t *testing.T) {
		refused(t, preview(w.author, "nope"), http.StatusNotFound)
		refused(t, preview(w.author, "checkin"), http.StatusNotFound)
	})
}

func TestCheckIns(t *testing.T) {
	w := newPromsWorld(t)
	create := func(c *apitest.Client, body any) *apitest.Resp { return c.Do("POST", at(w.a, "/questionnaires"), body) }
	newCheckIn := map[string]any{"name": "Recovery at 7 days", "description": "How you're getting on.", "kind": "checkin"}

	t.Run("PROMs off for the whole trust: no new check-in (403)", func(t *testing.T) {
		refused(t, create(w.author, newCheckIn), http.StatusForbidden)
	})
	w.optIn(t, &w.a2, map[string]any{"feature.proms": true}) // on at one hospital is enough

	var id uuid.UUID
	t.Run("happy path: a check-in with no ASA rules; the list marks it", func(t *testing.T) {
		r := create(w.author, newCheckIn)
		r.Want(t, http.StatusCreated)
		var got struct{ ID uuid.UUID }
		r.Decode(t, &got)
		id = got.ID
		if n := count(t, w.db, `SELECT count(*) FROM questionnaires q JOIN questionnaire_versions v ON v.questionnaire_id = q.id
			WHERE q.id = $1 AND q.checkin AND v.rules IS NULL AND v.status = 'draft'`, id); n != 1 {
			t.Error("not stored as a check-in without rules")
		}
		r = w.author.Do("GET", at(w.a, "/questionnaires/"+id.String()), nil)
		r.Want(t, http.StatusOK)
		var q struct{ Questionnaire struct{ Checkin bool } }
		r.Decode(t, &q)
		if !q.Questionnaire.Checkin {
			t.Error("GET doesn't say it's a check-in")
		}
		r = w.author.Do("GET", at(w.a, "/questionnaires"), nil)
		r.Want(t, http.StatusOK)
		var l struct {
			Items []struct {
				ID      uuid.UUID
				Checkin bool
			}
			NewCheckIn bool
		}
		r.Decode(t, &l)
		if len(l.Items) != 1 || !l.Items[0].Checkin || !l.NewCheckIn {
			t.Errorf("list = %+v", l)
		}
	})
	t.Run("an HQ is still made as before, with the default rules", func(t *testing.T) {
		r := create(w.author, map[string]any{"name": "An HQ", "description": "d"})
		r.Want(t, http.StatusCreated)
		var got struct{ ID uuid.UUID }
		r.Decode(t, &got)
		if n := count(t, w.db, `SELECT count(*) FROM questionnaires q JOIN questionnaire_versions v ON v.questionnaire_id = q.id
			WHERE q.id = $1 AND NOT q.checkin AND v.rules IS NOT NULL`, got.ID); n != 1 {
			t.Error("an HQ lost its rules")
		}
	})
	t.Run("a check-in has no ASA rules to save", func(t *testing.T) {
		refused(t, w.author.Do("PUT", at(w.a, "/questionnaires/"+id.String()+"/rules"),
			map[string]any{"rules": map[string]any{"rules": []any{}}, "revision": 0}), http.StatusBadRequest)
	})
	t.Run("no sign-in", func(t *testing.T) {
		refused(t, create(w.anon, newCheckIn), http.StatusUnauthorized)
	})
	t.Run("wrong role: a clinician, or a super clinician of one hospital (A-5, S08)", func(t *testing.T) {
		refused(t, create(w.clin, newCheckIn), http.StatusForbidden)
		sue := w.anon.LoginAs(t, w.fx.User(t, w.a, "super_clinician"))
		refused(t, create(sue, newCheckIn), http.StatusForbidden)
	})
	t.Run("another trust: Bea can't see trust A's check-in (404)", func(t *testing.T) {
		refused(t, w.other.Do("GET", at(w.a, "/questionnaires/"+id.String()), nil), http.StatusNotFound)
		refused(t, w.other.Do("GET", at(w.b, "/questionnaires/"+id.String()), nil), http.StatusNotFound)
		r := w.other.Do("GET", at(w.b, "/questionnaires"), nil)
		r.Want(t, http.StatusOK)
		if strings.Contains(r.String(), id.String()) {
			t.Error("trust B's list holds trust A's check-in")
		}
	})
	t.Run("invalid input: an unknown kind", func(t *testing.T) {
		refused(t, create(w.author, map[string]any{"name": "X", "description": "d", "kind": "nope"}), http.StatusBadRequest)
	})
}

func TestPublishCheckIn(t *testing.T) {
	w := newPromsWorld(t)
	w.optIn(t, nil, map[string]any{"feature.proms": true})
	publish := func(hq apitest.HQ) *apitest.Resp {
		return w.author.Do("POST", at(w.a, "/questionnaires/"+hq.ID.String()+"/publish"), map[string]any{"versionId": hq.VersionID})
	}

	t.Run("patients' questions with an optional score publish", func(t *testing.T) {
		ci := w.fx.CheckIn(t, w.a, w.alex, "draft", "checkin.json")
		publish(ci).Want(t, http.StatusNoContent)
		// A new version keeps no rules.
		w.author.Do("POST", at(w.a, "/questionnaires/"+ci.ID.String()+"/versions"), nil).Want(t, http.StatusCreated)
		if n := count(t, w.db, `SELECT count(*) FROM questionnaire_versions WHERE questionnaire_id = $1 AND rules IS NOT NULL`, ci.ID); n != 0 {
			t.Error("a check-in's new version got ASA rules")
		}
	})
	t.Run("clinician-only content is refused: a clinicians' Question Set, a clinician-only question", func(t *testing.T) {
		ci := w.fx.CheckIn(t, w.a, w.alex, "draft", "basic.json") // its second set is the nurse's
		r := publish(ci)
		r.Want(t, http.StatusUnprocessableEntity)
		if !strings.Contains(r.String(), "Nurse checks") || versionStatus(t, w.db, ci.VersionID) != "draft" {
			t.Errorf("got %s", r.String())
		}
		ci = w.fx.CheckIn(t, w.a, w.alex, "draft", "checkin.json")
		if _, err := w.db.Exec(t.Context(), `UPDATE chapters SET content = jsonb_set(content, '{pages,0,elements,2,clinicianOnly}', 'true') WHERE version_id = $1`, ci.VersionID); err != nil {
			t.Fatal(err)
		}
		r = publish(ci)
		r.Want(t, http.StatusUnprocessableEntity)
		if !strings.Contains(r.String(), "Anything else?") {
			t.Errorf("got %s", r.String())
		}
	})
	t.Run("a check-in is never an HQ: not offered for an episode, a procedure or the default HQ", func(t *testing.T) {
		ci := w.fx.CheckIn(t, w.a, w.alex, "published", "checkin.json")
		r := w.author.Do("GET", at(w.a, "/published-hqs"), nil)
		r.Want(t, http.StatusOK)
		if strings.Contains(r.String(), ci.ID.String()) {
			t.Error("offered for a new episode")
		}
		refused(t, w.admin.Do("PATCH", "/api/o/"+w.a.Org.String()+"/settings",
			map[string]any{"hospitalId": nil, "values": map[string]any{"defaultHq": ci.ID.String()}}), http.StatusBadRequest)
		refused(t, w.author.Do("POST", "/api/o/"+w.a.Org.String()+"/procedures",
			map[string]any{"name": "Hip replacement", "defaultQuestionnaireId": ci.ID.String()}), http.StatusBadRequest)
		ep := w.fx.Episode(t, w.fx.PublishedHQ(t, w.a, w.alex, "basic.json"), w.alex)
		refused(t, w.author.Do("POST", at(w.a, "/episodes"), map[string]any{"patientId": ep.PatientID, "versionId": ci.VersionID}), http.StatusBadRequest)
		if n := count(t, w.db, `SELECT count(*) FROM episode_forms WHERE version_id = $1`, ci.VersionID); n != 0 {
			t.Error("an episode on a check-in")
		}
	})
}
