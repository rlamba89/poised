package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/proms"
	"github.com/rlamba89/poised/apps/api/internal/role"
	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// The trust's PROMs page (plan C9, session S56; PRM-07, PRM-08), read-only: each licensed
// instrument with its owner, licence, licence note and which hospitals may use it, a preview of
// each, and the trust's own recovery check-ins. For whole-trust super clinicians and admins, while
// PROMs are on for the trust or one of its hospitals. No patient data, so not audited.

const (
	promsRole = "Only super clinicians and admins of the whole trust can see its PROMs."
	promsOff  = "PROMs aren't switched on for this trust. Ask Preopsis's platform admin."
)

// trustPlaces are the trust's settings and each hospital's effective ones.
type trustPlaces struct {
	trust     settings.Values // the trust's own effective values
	hospitals []placeSettings
}

type placeSettings struct {
	ID       uuid.UUID
	Name     string
	TimeZone *string
	Values   settings.Values // effective at the hospital
}

func (s *server) trustPlaces(ctx context.Context, org uuid.UUID) (trustPlaces, error) {
	o, err := s.q.GetOrgForAdmin(ctx, org)
	if err != nil {
		return trustPlaces{}, err
	}
	orgValues, err := settings.Decode(o.Settings)
	if err != nil {
		return trustPlaces{}, fmt.Errorf("trust settings: %w", err)
	}
	platform := settings.Platform()
	out := trustPlaces{trust: settings.Effective(platform, orgValues, nil)}
	hospitals, err := s.q.ListOrgHospitals(ctx, org)
	if err != nil {
		return trustPlaces{}, err
	}
	for _, h := range hospitals {
		own, err := settings.Decode(h.Settings)
		if err != nil {
			return trustPlaces{}, fmt.Errorf("hospital settings: %w", err)
		}
		out.hospitals = append(out.hospitals, placeSettings{ID: h.ID, Name: h.Name, TimeZone: h.Timezone,
			Values: settings.Effective(platform, orgValues, own)})
	}
	return out, nil
}

// promsOn says whether PROMs are on for the trust or any of its hospitals ("on for the trust", S56):
// a hospital opted in on its own still needs the trust's check-ins and page.
func (p trustPlaces) promsOn() bool {
	if proms.Allowed(p.trust, proms.CheckIn) {
		return true
	}
	for _, h := range p.hospitals {
		if proms.Allowed(h.Values, proms.CheckIn) {
			return true
		}
	}
	return false
}

// promsOnInTrust is promsOn, read for the trust.
func (s *server) promsOnInTrust(ctx context.Context, org uuid.UUID) (bool, error) {
	p, err := s.trustPlaces(ctx, org)
	return p.promsOn(), err
}

// promsAccess answers 403 itself unless the caller may see the trust's PROMs and they're on, and
// returns the trust's places.
func (s *server) promsAccess(w http.ResponseWriter, r *http.Request) (trustPlaces, bool) {
	if !here(r).TrustRole.AtLeast(role.SuperClinician) {
		writeError(w, http.StatusForbidden, promsRole)
		return trustPlaces{}, false
	}
	p, err := s.trustPlaces(r.Context(), orgID(r))
	if err != nil {
		serverError(w, "trust settings", err)
		return p, false
	}
	if !p.promsOn() {
		writeError(w, http.StatusForbidden, promsOff)
		return p, false
	}
	return p, true
}

type promsHospital struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	PromsOn bool      `json:"promsOn"`
}

type promsInstrumentAt struct {
	ID      uuid.UUID    `json:"id"`
	Allowed bool         `json:"allowed"`
	Licence *licenceView `json:"licence"` // the note that applies there: its own, else the trust's
}

type promsInstrument struct {
	ID        string              `json:"id"`
	Name      string              `json:"name"`
	Owner     string              `json:"owner"`
	Licence   string              `json:"licence"`
	Source    string              `json:"source"`
	Hospitals []promsInstrumentAt `json:"hospitals"`
}

type checkInRow struct {
	ID         uuid.UUID     `json:"id"`
	Name       string        `json:"name"`
	HospitalID uuid.NullUUID `json:"hospitalId"`
	VersionNo  int32         `json:"versionNo"`
	Status     string        `json:"status"`
}

// getProms is the trust's PROMs page.
func (s *server) getProms(w http.ResponseWriter, r *http.Request) {
	p, ok := s.promsAccess(w, r)
	if !ok {
		return
	}
	out := struct {
		Hospitals   []promsHospital   `json:"hospitals"`
		Instruments []promsInstrument `json:"instruments"`
		CheckIns    []checkInRow      `json:"checkIns"`
	}{Hospitals: []promsHospital{}, Instruments: []promsInstrument{}, CheckIns: []checkInRow{}}
	for _, h := range p.hospitals {
		out.Hospitals = append(out.Hospitals, promsHospital{ID: h.ID, Name: h.Name, PromsOn: proms.Allowed(h.Values, proms.CheckIn)})
	}
	for _, d := range proms.All {
		in := promsInstrument{ID: d.ID, Name: d.Name, Owner: d.Owner, Licence: d.Licence, Source: d.Source, Hospitals: []promsInstrumentAt{}}
		key := settings.LicenceKey(d.OptIn)
		for _, h := range p.hospitals {
			at := promsInstrumentAt{ID: h.ID, Allowed: proms.Allowed(h.Values, d.ID)}
			if l, ok := settings.LicenceOf(h.Values, key); ok {
				at.Licence = &licenceView{LicenceNote: l, Expired: l.Expired(s.today(h.TimeZone).Format(time.DateOnly))}
			}
			in.Hospitals = append(in.Hospitals, at)
		}
		out.Instruments = append(out.Instruments, in)
	}
	rows, err := s.q.ListTrustCheckIns(r.Context(), orgID(r))
	if err != nil {
		serverError(w, "list check-ins", err)
		return
	}
	for _, c := range rows {
		out.CheckIns = append(out.CheckIns, checkInRow{ID: c.ID, Name: c.Name, HospitalID: c.HospitalID, VersionNo: c.VersionNo, Status: c.Status})
	}
	writeJSON(w, http.StatusOK, out)
}

// getPromsInstrument is one instrument's locked content, for the page's Preview: refused (403)
// unless a hospital of the trust may use it (PRM-08).
func (s *server) getPromsInstrument(w http.ResponseWriter, r *http.Request) {
	d, found := proms.Lookup(r.PathValue("pid"))
	p, ok := s.promsAccess(w, r)
	if !ok {
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, "Instrument not found.")
		return
	}
	allowed := false
	for _, h := range p.hospitals {
		allowed = allowed || proms.Allowed(h.Values, d.ID)
	}
	if !allowed {
		writeError(w, http.StatusForbidden, "No hospital of this trust has opted in to "+d.Name+". Ask Preopsis's platform admin.")
		return
	}
	writeJSON(w, http.StatusOK, struct {
		promsInstrumentInfo
		Content json.RawMessage `json:"content"`
	}{promsInstrumentInfo{d.ID, d.Name, d.Owner, d.Licence, d.Source}, d.Content})
}

type promsInstrumentInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Owner   string `json:"owner"`
	Licence string `json:"licence"`
	Source  string `json:"source"`
}
