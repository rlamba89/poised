package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/proms"
	"github.com/rlamba89/poised/apps/api/internal/role"
	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// Trust settings (plan C1, session S10; ORG-04): GET/PATCH /api/o/{oid}/settings, for the
// trust's whole-trust admins only (as Staff is, S09). They set the trust's values, which every
// hospital follows, and each hospital's own values where a hospital may override. Trust-only
// settings can't be set for a hospital, and the opt-ins are the platform admin's (PRM-08).

const (
	settingsRole  = "Only the trust's admins can change its settings."
	optInsRefused = "Features and opt-ins are set by Preopsis's platform admin. Ask them to change it."
)

type settingsHospitalView struct {
	ID        uuid.UUID       `json:"id"`
	Name      string          `json:"name"`
	Status    string          `json:"status"`
	Values    settings.Values `json:"values"`    // set for this hospital
	Effective settings.Values `json:"effective"` // what applies there
}

type questionnaireChoice struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// documentChoice is a template the default document may name (S55): Preopsis's, or the trust's for
// every hospital (HospitalID nil) or for one. PlatformDefault marks Preopsis's default document, the
// one used while none is chosen (verification 1, V-2), so the page names it.
type documentChoice struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	Platform        bool       `json:"platform"`
	HospitalID      *uuid.UUID `json:"hospitalId"`
	PlatformDefault bool       `json:"platformDefault"`
}

type settingsView struct {
	Defs              []settings.Def         `json:"defs"`
	Trust             settings.Values        `json:"trust"`     // set for the trust
	Effective         settings.Values        `json:"effective"` // the trust's, with the platform's defaults
	Hospitals         []settingsHospitalView `json:"hospitals"`
	Questionnaires    []questionnaireChoice  `json:"questionnaires"`    // the choices for the default HQ
	DocumentTemplates []documentChoice       `json:"documentTemplates"` // the choices for the default document (S55)
}

// settingsAdmin answers 403 unless the caller is an admin of the whole trust.
func settingsAdmin(w http.ResponseWriter, r *http.Request) bool {
	if !here(r).TrustRole.AtLeast(role.Admin) {
		writeError(w, http.StatusForbidden, settingsRole)
		return false
	}
	return true
}

// hospitalOnly keeps the values a hospital may set.
func hospitalOnly(v settings.Values) settings.Values {
	out := settings.Values{}
	for k, raw := range v {
		if d, ok := settings.Lookup(k); ok && d.Level == settings.Hospital {
			out[k] = raw
		}
	}
	return out
}

func (s *server) settingsView(ctx context.Context, org uuid.UUID) (settingsView, error) {
	o, err := s.q.GetOrgForAdmin(ctx, org)
	if err != nil {
		return settingsView{}, err
	}
	trust, err := settings.Decode(o.Settings)
	if err != nil {
		return settingsView{}, fmt.Errorf("trust settings: %w", err)
	}
	platform := settings.Platform()
	// The licence notes (S56) are shown on the PROMs page, not here: Settings draws a field per kind.
	out := settingsView{Defs: defsOf(func(d settings.Def) bool { return d.Kind != settings.Licence }), Trust: trust, Effective: settings.Effective(platform, trust, nil),
		Hospitals: []settingsHospitalView{}, Questionnaires: []questionnaireChoice{}, DocumentTemplates: []documentChoice{}}
	hospitals, err := s.q.ListOrgHospitals(ctx, org)
	if err != nil {
		return settingsView{}, err
	}
	for _, h := range hospitals {
		own, err := settings.Decode(h.Settings)
		if err != nil {
			return settingsView{}, fmt.Errorf("hospital settings: %w", err)
		}
		own = hospitalOnly(own)
		out.Hospitals = append(out.Hospitals, settingsHospitalView{ID: h.ID, Name: h.Name, Status: h.Status,
			Values: own, Effective: settings.Effective(platform, trust, own)})
	}
	hqs, err := s.q.PublishedQuestionnairesInOrg(ctx, org)
	if err != nil {
		return settingsView{}, err
	}
	for _, q := range hqs {
		out.Questionnaires = append(out.Questionnaires, questionnaireChoice{ID: q.ID, Name: q.Name})
	}
	docs, err := s.q.ListDefaultDocumentChoices(ctx, org)
	if err != nil {
		return settingsView{}, err
	}
	for _, d := range docs {
		c := documentChoice{ID: d.ID, Name: d.Name, Platform: d.Platform, PlatformDefault: d.PlatformDefault}
		if d.HospitalID.Valid {
			c.HospitalID = &d.HospitalID.UUID
		}
		out.DocumentTemplates = append(out.DocumentTemplates, c)
	}
	return out, nil
}

func (s *server) writeSettings(w http.ResponseWriter, r *http.Request) {
	v, err := s.settingsView(r.Context(), orgID(r))
	if err != nil {
		serverError(w, "read settings", err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *server) getTrustSettings(w http.ResponseWriter, r *http.Request) {
	if settingsAdmin(w, r) {
		s.writeSettings(w, r)
	}
}

// settingsPatch sets values for the trust (hospitalId null) or one hospital. A null value removes
// it: the hospital follows the trust again, or the trust uses the platform's default.
type settingsPatch struct {
	HospitalID json.RawMessage            `json:"hospitalId"`
	Values     map[string]json.RawMessage `json:"values"`
	Loaded     map[string]json.RawMessage `json:"loaded"` // a table setting as the page loaded it (null: not set); see staleTable
}

// check validates every change before anything is written: the first refusal wins, by key order.
func (p settingsPatch) check(hospital uuid.NullUUID) (map[string]json.RawMessage, int, string) {
	if len(p.Values) == 0 {
		return nil, http.StatusBadRequest, "Nothing to change."
	}
	out := map[string]json.RawMessage{}
	for _, k := range slices.Sorted(maps.Keys(p.Values)) {
		d, ok := settings.Lookup(k)
		switch {
		case !ok:
			return nil, http.StatusBadRequest, fmt.Sprintf("%q isn't a setting.", k)
		case d.OptIn:
			return nil, http.StatusForbidden, optInsRefused
		case hospital.Valid && d.Level == settings.TrustOnly:
			return nil, http.StatusBadRequest, d.Label + " is set for the whole trust only."
		}
		if strings.TrimSpace(string(p.Values[k])) == "null" {
			out[k] = nil
			continue
		}
		v, msg := settings.Validate(k, p.Values[k])
		if msg != "" {
			return nil, http.StatusBadRequest, msg
		}
		out[k] = v
	}
	return out, 0, ""
}

// staleTable names a table setting being changed that's no longer what the page loaded, or "".
// A table (the observation ranges, S46; the PROMs thresholds, S59) is one setting, so a page left
// open would otherwise put back every row as it last read them, the other admin's change included
// (S46 test report 5). Compared as values, as the database returns the keys in its own order.
func (p settingsPatch) staleTable(stored json.RawMessage, changes map[string]json.RawMessage) (string, error) {
	current, err := settings.Decode(stored)
	if err != nil {
		return "", err
	}
	for _, k := range slices.Sorted(maps.Keys(changes)) {
		if d, _ := settings.Lookup(k); d.Table() && !sameValue(current[k], p.Loaded[k]) {
			return d.Changed, nil
		}
	}
	return "", nil
}

// checkPromsThresholds answers 400 unless each PROMs threshold being set is within its
// instrument's limits (S59 answers 1). settings.Validate checks only the shape, because
// internal/proms reads that package, so the limits are applied here, as a default document's
// template is (S55).
func checkPromsThresholds(w http.ResponseWriter, changes map[string]json.RawMessage) bool {
	for _, k := range slices.Sorted(maps.Keys(changes)) {
		if d, _ := settings.Lookup(k); d.Kind != settings.PromsThresholds || changes[k] == nil {
			continue
		}
		if msg := proms.CheckThresholds(changes[k]); msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return false
		}
	}
	return true
}

// sameValue compares two JSON values, ignoring key order; a missing value is the same as null.
func sameValue(a, b json.RawMessage) bool {
	read := func(raw json.RawMessage) (v any) {
		_ = json.Unmarshal(raw, &v)
		return v
	}
	return reflect.DeepEqual(read(a), read(b))
}

// checkQuestionnaires answers 400 unless each questionnaire setting being set names one of the
// trust's published questionnaires.
func checkQuestionnaires(w http.ResponseWriter, r *http.Request, q *db.Queries, changes map[string]json.RawMessage) bool {
	for k, v := range changes {
		d, _ := settings.Lookup(k)
		var id string
		if d.Kind != settings.Questionnaire || v == nil || json.Unmarshal(v, &id) != nil || id == "" {
			continue
		}
		hqs, err := q.PublishedQuestionnairesInOrg(r.Context(), orgID(r))
		if err != nil {
			serverError(w, "questionnaires", err)
			return false
		}
		if !slices.ContainsFunc(hqs, func(h db.PublishedQuestionnairesInOrgRow) bool { return h.ID.String() == id }) {
			writeError(w, http.StatusBadRequest, d.Label+": choose one of the trust's published questionnaires.")
			return false
		}
	}
	return true
}

// checkDocumentTemplates answers 400 unless each document template setting being set names a
// template there may use (S55): an active one of Preopsis's, or of the trust's for every hospital,
// or (set for one hospital) for that hospital.
func checkDocumentTemplates(w http.ResponseWriter, r *http.Request, q *db.Queries, changes map[string]json.RawMessage, hospital uuid.NullUUID) bool {
	for k, v := range changes {
		d, _ := settings.Lookup(k)
		var id string
		if d.Kind != settings.DocumentTemplate || v == nil || json.Unmarshal(v, &id) != nil || id == "" {
			continue
		}
		where := "every hospital of the trust"
		if hospital.Valid {
			where = "this hospital"
		}
		tid, _ := uuid.Parse(id) // settings.Validate has checked it's an id
		_, err := q.GetUsableTemplate(r.Context(), db.GetUsableTemplateParams{ID: tid, OrgID: orgID(r), HospitalID: hospital})
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusBadRequest, d.Label+": choose a template "+where+" may use.")
			return false
		}
		if err != nil {
			serverError(w, "document template", err)
			return false
		}
	}
	return true
}

func (s *server) patchTrustSettings(w http.ResponseWriter, r *http.Request) {
	if !settingsAdmin(w, r) {
		return
	}
	var in settingsPatch
	if !readJSON(w, r, 64<<10, &in) {
		return
	}
	hospital, ok := parseHospitalID(in.HospitalID)
	if !ok {
		writeError(w, http.StatusBadRequest, hospitalNotHere)
		return
	}
	changes, status, msg := in.check(hospital)
	if msg != "" {
		writeError(w, status, msg)
		return
	}
	if !checkPromsThresholds(w, changes) {
		return
	}
	ctx, org := r.Context(), orgID(r)
	ok = s.inTx(w, r, func(q *db.Queries) bool {
		if !checkQuestionnaires(w, r, q, changes) || !checkDocumentTemplates(w, r, q, changes, hospital) {
			return false
		}
		var stored json.RawMessage
		var err error
		if hospital.Valid {
			stored, err = q.LockHospitalSettings(ctx, db.LockHospitalSettingsParams{OrgID: org, ID: hospital.UUID})
		} else {
			stored, err = q.LockOrgSettings(ctx, org)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusBadRequest, hospitalNotHere)
			return false
		}
		if err != nil {
			serverError(w, "lock settings", err)
			return false
		}
		if what, err := in.staleTable(stored, changes); err != nil {
			serverError(w, "read settings", err)
			return false
		} else if what != "" {
			// code "stale", as every other stale save's is, so the page offers a Reload button
			// rather than leaving the admin to reload by hand (S59 test report 1, F-1).
			writeJSON(w, http.StatusConflict, map[string]string{
				"error": "Someone else changed " + what + ". Reload to see them, then make your change again.",
				"code":  "stale",
			})
			return false
		}
		next, err := changeSettings(stored, changes)
		if err == nil && hospital.Valid {
			err = q.SetHospitalSettings(ctx, db.SetHospitalSettingsParams{OrgID: org, ID: hospital.UUID, Settings: next})
		} else if err == nil {
			err = q.SetOrgSettings(ctx, db.SetOrgSettingsParams{ID: org, Settings: next})
		}
		if err != nil {
			serverError(w, "save settings", err)
			return false
		}
		return true
	})
	if ok {
		s.writeSettings(w, r)
	}
}
