// Package proms is the PROMs library (plan C9, session S56; PRM-07, PRM-08): the licensed
// instruments (EQ-5D-5L and the Oxford Hip and Knee Scores) with locked wording, and the check of
// whether a hospital may use one.
//
// Each instrument's SurveyJS JSON and the list (id, name, opt-in, owner, licence, source) are
// written from packages/clinical (src/proms.ts) by `npm run proms -w packages/clinical`; the Vitest
// test proms.test.ts fails if this copy differs. Go never scores them: the browser does.
package proms

import (
	"bytes"
	"embed"
	"encoding/json"
	"slices"
	"strings"

	"github.com/rlamba89/poised/apps/api/internal/settings"
)

//go:embed *.json
var files embed.FS

// CheckIn names a trust's own recovery check-in to Allowed: free, no licence, so it needs only
// PROMs switched on (S56 brief).
const CheckIn = "checkin"

// Def is one instrument.
type Def struct {
	ID string `json:"id"`
	// Name is the official one, which staff always see.
	Name string `json:"name"`
	// PatientName is the plain name the patient is told (S67): "Your health today", because
	// "EQ-5D-5L" means nothing to them.
	PatientName string          `json:"patientName"`
	OptIn       string          `json:"optIn"` // the instrument's opt-in setting, e.g. instrument.eq5d5l
	Owner       string          `json:"owner"`
	Licence     string          `json:"licence"`
	Source      string          `json:"source"`
	Content     json.RawMessage `json:"-"`
}

// All are the instruments, in list.json's order.
var All = loadAll()

// ValueSets are the EQ-5D-5L value sets packages/clinical can score with (S56 answers 3), by the id
// a deployment's EQ5D5L_VALUE_SET names.
var ValueSets = func() []string {
	var ids []string
	b, err := files.ReadFile("valuesets.json")
	if err == nil {
		err = json.Unmarshal(b, &ids)
	}
	if err != nil {
		panic(err)
	}
	return ids
}()

func loadAll() []Def {
	b, err := files.ReadFile("list.json")
	if err != nil {
		panic(err)
	}
	var all []Def
	if err := json.Unmarshal(b, &all); err != nil {
		panic(err)
	}
	for i := range all {
		c, err := files.ReadFile(all[i].ID + ".json")
		if err != nil {
			panic(err)
		}
		all[i].Content = bytes.TrimSpace(c)
	}
	return all
}

// Lookup finds an instrument by its id.
func Lookup(id string) (Def, bool) {
	i := slices.IndexFunc(All, func(d Def) bool { return d.ID == id })
	if i < 0 {
		return Def{}, false
	}
	return All[i], true
}

// Allowed says whether a hospital may use an instrument (PRM-08; S57 and S58 call it): PROMs on
// there, and the instrument's own opt-in on (CheckIn needs only PROMs). v is the hospital's
// effective settings (settings.Effective), so the hospital's own value wins over the trust's
// (ORG-05).
func Allowed(v settings.Values, instrument string) bool {
	if !on(v, "feature.proms") {
		return false
	}
	if instrument == CheckIn {
		return true
	}
	d, ok := Lookup(instrument)
	return ok && on(v, d.OptIn)
}

// CheckInPrefix starts a check-in's key in episode_forms.proms and a plan line's Key().
const CheckInPrefix = "checkin:"

// AllowedKey is Allowed for a form's stored key (episode_forms.proms, a plan line's Key()): an
// instrument's id, or a check-in's "checkin:<id>", which needs only PROMs switched on.
func AllowedKey(v settings.Values, key string) bool {
	if strings.HasPrefix(key, CheckInPrefix) {
		return Allowed(v, CheckIn)
	}
	return Allowed(v, key)
}

// PatientName is what the patient is told a PROMs questionnaire is called (S67; Rahul, 29 Dec):
// a plain name on their home, their form and the thank-you page, because the official one means
// nothing to them. Staff keep the official name everywhere — the episode, the documents, the
// report and its CSV. key is the form's stored key (episode_forms.proms); name is the version's
// own name, which is what a trust's check-in keeps, since the trust wrote it for patients.
// Neither licence requires the official name in the respondent's view, and the instrument's own
// wording isn't touched (S67 build notes).
func PatientName(key, name string) string {
	if strings.HasPrefix(key, CheckInPrefix) {
		return name
	}
	if d, ok := Lookup(key); ok && d.PatientName != "" {
		return d.PatientName
	}
	return name
}

func on(v settings.Values, key string) bool {
	var b bool
	return settings.Get(v, key, &b) == nil && b
}
