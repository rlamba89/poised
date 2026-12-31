package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/observation"
	"github.com/rlamba89/poised/apps/api/internal/role"
)

// A trust's own clinical record boxes and lines (plan C11, session S74; migration 00057):
// GET/POST /api/o/{oid}/record-boxes and PATCH /api/o/{oid}/record-boxes/{bid}.
//
//   - Everyone in the trust reads them; **whole-trust admins** change them, as they set the ranges.
//   - A row is either the lines the trust added to one of Preopsis's boxes (answers 1) or a box of
//     its own, for every hospital or for one. A box and a line are retired, never deleted.
//   - Once a clinician has used a line, its name, type, unit and decimals are fixed and its choices keep
//     their words (answers 2): a locked change is a 409 naming the line, decided with the trust's
//     rows held, so a first entry saved at the same moment can't slip past it.
//   - A PATCH sends the revision its page loaded; a stale one is a 409 `code: "stale"`, as a care
//     pathway's and a document template's saves are.
//   - Not audited: a box holds no patient data.
//   - The page needs clinical records on for the trust or one of its hospitals (feature.observations).

const (
	recordBoxNotFound  = "Clinical record box not found."
	recordBoxRole      = "Only admins of the whole trust can change the trust's clinical record boxes."
	recordBoxNameTaken = "The trust already has a clinical record box with this name (retired ones included)."
	recordBoxStale     = "This box was changed somewhere else since you opened it. Reload to see the latest version."
	recordBoxPlatform  = "Preopsis's own boxes can't be renamed, retired or kept off the POA Summary."
	recordBoxesOff     = "Clinical records aren't turned on at any of this trust's hospitals."
	recordBoxBodyMax   = 128 << 10
)

// recordLine is one line as the admin's page reads it: the stored line, plus whether a clinician
// has used it (so it's locked) and whether it is one of Preopsis's own (never changed here).
type recordLine struct {
	observation.Line
	Used     bool `json:"used"`
	Platform bool `json:"platform,omitempty"`
}

// recordBoxRow is one box on the admin's page. ID is nil for a box of Preopsis's the trust hasn't
// added a line to yet: the page POSTs to make its row the first time.
type recordBoxRow struct {
	ID            *uuid.UUID   `json:"id"`
	Platform      string       `json:"platform"` // the box of ours this row adds lines to, else ""
	Name          string       `json:"name"`
	HospitalID    *uuid.UUID   `json:"hospitalId"` // nil: every hospital of the trust
	HospitalName  string       `json:"hospitalName"`
	Lines         []recordLine `json:"lines"`
	OnSummary     bool         `json:"onSummary"`
	Revision      int32        `json:"revision"`
	Retired       bool         `json:"retired"`
	UpdatedAt     *time.Time   `json:"updatedAt"`
	UpdatedByName string       `json:"updatedByName"`
}

// recordBoxesView is the Clinical record boxes page.
type recordBoxesView struct {
	Boxes      []recordBoxRow `json:"boxes"`
	Hospitals  []hospitalRef  `json:"hospitals"`
	CanChange  bool           `json:"canChange"`
	MaxLines   int            `json:"maxLines"`
	MaxOptions int            `json:"maxOptions"`
	MaxNote    int            `json:"maxNote"`
}

// observationsAnywhere says whether clinical records are on for the trust or any of its hospitals:
// the trust's boxes are worth managing as soon as one hospital uses them (as PROMs are, S56).
func (p trustPlaces) observationsAnywhere() bool {
	if on, err := observationsOn(p.trust); err == nil && on {
		return true
	}
	for _, h := range p.hospitals {
		if on, err := observationsOn(h.Values); err == nil && on {
			return true
		}
	}
	return false
}

// recordBoxAccess answers 403 itself with clinical records off everywhere in the trust.
func (s *server) recordBoxAccess(w http.ResponseWriter, r *http.Request) bool {
	p, err := s.trustPlaces(r.Context(), orgID(r))
	if err != nil {
		serverError(w, "trust settings", err)
		return false
	}
	if !p.observationsAnywhere() {
		writeError(w, http.StatusForbidden, recordBoxesOff)
		return false
	}
	return true
}

// changesRecordBoxes reports whether the caller may change the trust's boxes: a whole-trust admin,
// and never Preopsis support, which may look but not change anything (S65).
func changesRecordBoxes(r *http.Request) bool {
	return here(r).TrustRole.AtLeast(role.Admin) && !isSupportHere(r)
}

// listRecordBoxes is the trust's Clinical record boxes page: Preopsis's two with their own lines
// and any the trust added, then the trust's own boxes by name.
func (s *server) listRecordBoxes(w http.ResponseWriter, r *http.Request) {
	if !s.recordBoxAccess(w, r) {
		return
	}
	rows, err := s.q.ListRecordBoxes(r.Context(), orgID(r))
	if err != nil {
		serverError(w, "list record boxes", err)
		return
	}
	hospitals, err := s.q.ListOrgHospitals(r.Context(), orgID(r))
	if err != nil {
		serverError(w, "list hospitals", err)
		return
	}
	// Which lines a clinician has already used anywhere in the trust: those are locked (answers 2).
	var ids []string
	stored := map[string][]observation.Line{}
	for _, row := range rows {
		var lines []observation.Line
		if err := json.Unmarshal(row.Lines, &lines); err != nil {
			serverError(w, "record box lines", err)
			return
		}
		stored[row.ID.String()] = lines
		for _, l := range lines {
			ids = append(ids, l.ID)
		}
	}
	used := map[string]bool{}
	if len(ids) > 0 {
		kinds, err := s.q.UsedRecordLines(r.Context(), db.UsedRecordLinesParams{OrgID: orgID(r), Kinds: ids})
		if err != nil {
			serverError(w, "used record lines", err)
			return
		}
		for _, k := range kinds {
			used[k] = true
		}
	}
	out := recordBoxesView{Boxes: []recordBoxRow{}, Hospitals: []hospitalRef{}, CanChange: changesRecordBoxes(r),
		MaxLines: observation.MaxLines, MaxOptions: observation.MaxOptions, MaxNote: observation.MaxNote}
	for _, h := range hospitals {
		out.Hospitals = append(out.Hospitals, hospitalRef{ID: h.ID, Name: h.Name})
	}
	// Preopsis's boxes first, each with its own lines and then the trust's row for it, if any.
	byPlatform := map[string]db.ListRecordBoxesRow{}
	for _, row := range rows {
		if row.PlatformBox != nil {
			byPlatform[*row.PlatformBox] = row
		}
	}
	for _, b := range observation.Boxes {
		item := recordBoxRow{Platform: b.Key, Name: b.Label, Lines: platformLines(b), OnSummary: true}
		if row, ok := byPlatform[b.Key]; ok {
			id := row.ID
			item.ID, item.Revision, item.UpdatedByName = &id, row.Revision, row.UpdatedByName
			at := row.UpdatedAt
			item.UpdatedAt = &at
			item.Lines = append(item.Lines, trustLines(stored[id.String()], used)...)
		}
		out.Boxes = append(out.Boxes, item)
	}
	for _, row := range rows {
		if row.PlatformBox != nil {
			continue
		}
		id, at := row.ID, row.UpdatedAt
		item := recordBoxRow{ID: &id, Name: row.Name, HospitalName: row.HospitalName, Lines: trustLines(stored[id.String()], used),
			OnSummary: row.OnSummary, Revision: row.Revision, Retired: row.Retired, UpdatedAt: &at, UpdatedByName: row.UpdatedByName}
		if row.HospitalID.Valid {
			h := row.HospitalID.UUID
			item.HospitalID = &h
		}
		out.Boxes = append(out.Boxes, item)
	}
	writeJSON(w, http.StatusOK, out)
}

// platformLines are one of Preopsis's boxes' own lines, read only: the admin sees what the box
// already holds before adding to it. Their usual ranges are the Settings page's (S46 answers 1).
func platformLines(b observation.Box) []recordLine {
	out := make([]recordLine, 0, len(b.Kinds))
	for _, key := range b.Kinds {
		k, ok := observation.KindOf(key)
		if !ok {
			continue
		}
		line := observation.Line{ID: k.Key, Label: k.Label, Type: k.Type}
		if len(k.Measures) == 1 {
			if m, ok := observation.MeasureOf(k.Measures[0]); ok {
				line.Unit, line.Decimals = m.Unit, m.Decimals
			}
		}
		out = append(out, recordLine{Line: line, Used: true, Platform: true})
	}
	return out
}

func trustLines(lines []observation.Line, used map[string]bool) []recordLine {
	out := make([]recordLine, 0, len(lines))
	for _, l := range lines {
		out = append(out, recordLine{Line: l, Used: used[l.ID]})
	}
	return out
}

// recordBoxChange is a POST or PATCH body. A field left out keeps what the box has.
type recordBoxChange struct {
	PlatformBox string          `json:"platformBox"` // POST only: the box of ours to add lines to
	Name        *string         `json:"name"`
	HospitalID  uuid.NullUUID   `json:"hospitalId"` // POST only
	Lines       json.RawMessage `json:"lines"`
	OnSummary   *bool           `json:"onSummary"`
	Retired     *bool           `json:"retired"`
	Revision    *int32          `json:"revision"`
}

func (s *server) createRecordBox(w http.ResponseWriter, r *http.Request) {
	if !s.recordBoxAccess(w, r) {
		return
	}
	if !changesRecordBoxes(r) {
		writeError(w, http.StatusForbidden, recordBoxRole)
		return
	}
	var in recordBoxChange
	if !readJSON(w, r, recordBoxBodyMax, &in) {
		return
	}
	name := ""
	if in.Name != nil {
		name = strings.TrimSpace(*in.Name)
	}
	platform := strings.TrimSpace(in.PlatformBox)
	if platform != "" {
		b, ok := observation.BoxOf(platform)
		if !ok {
			writeError(w, http.StatusBadRequest, "The request could not be read.")
			return
		}
		// A row that adds to one of ours is our box with more lines: it carries our name, belongs
		// to the whole trust, is never retired and is always on the Summary.
		if in.HospitalID.Valid {
			writeError(w, http.StatusBadRequest, "Lines added to one of Preopsis's boxes are the whole trust's.")
			return
		}
		name = b.Label
	} else if msg := observation.CheckBoxName(name); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	lines, bad := s.readRecordLines(w, in.Lines, nil, nil)
	if bad {
		return
	}
	onSummary := true
	if in.OnSummary != nil && platform == "" {
		onSummary = *in.OnSummary
	}
	var id uuid.UUID
	ok := s.inTx(w, r, func(q *db.Queries) bool {
		if in.HospitalID.Valid && !checkHospital(w, r, q, in.HospitalID) {
			return false
		}
		var err error
		p := db.CreateRecordBoxParams{OrgID: orgID(r), HospitalID: in.HospitalID, Name: name, Lines: lines,
			OnSummary: onSummary, UpdatedBy: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true}}
		if platform != "" {
			p.PlatformBox = &platform
		}
		id, err = q.CreateRecordBox(r.Context(), p)
		return recordBoxSaved(w, err)
	})
	if ok {
		writeJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
	}
}

// updateRecordBox changes what's sent of one of the trust's boxes — a rename, its lines, whether it
// is on the POA Summary, retiring it or bringing it back — with the revision the page loaded.
func (s *server) updateRecordBox(w http.ResponseWriter, r *http.Request) {
	if !s.recordBoxAccess(w, r) {
		return
	}
	if !changesRecordBoxes(r) {
		writeError(w, http.StatusForbidden, recordBoxRole)
		return
	}
	id, ok := pathID(w, r, "bid", recordBoxNotFound)
	if !ok {
		return
	}
	var in recordBoxChange
	if !readJSON(w, r, recordBoxBodyMax, &in) {
		return
	}
	if in.Revision == nil {
		writeError(w, http.StatusBadRequest, "The request could not be read.")
		return
	}
	ok = s.inTx(w, r, func(q *db.Queries) bool {
		// FOR UPDATE: the used lines are read, and the change decided, with the row held, so an
		// entry saved at the same moment either comes first or waits (the entry takes FOR SHARE).
		row, err := q.GetRecordBox(r.Context(), db.GetRecordBoxParams{ID: id, OrgID: orgID(r)})
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, recordBoxNotFound)
			return false
		}
		if err != nil {
			serverError(w, "get record box", err)
			return false
		}
		// Before anything sent is checked: a page out of date may name a line that has since been taken
		// away, and what it needs to hear is "reload", not that its lines couldn't be read.
		if row.Revision != *in.Revision {
			writeJSON(w, http.StatusConflict, map[string]string{"error": recordBoxStale, "code": "stale"})
			return false
		}
		var current []observation.Line
		if err := json.Unmarshal(row.Lines, &current); err != nil {
			serverError(w, "record box lines", err)
			return false
		}
		next := db.UpdateRecordBoxParams{ID: id, OrgID: orgID(r), Name: row.Name, Lines: row.Lines,
			OnSummary: row.OnSummary, Retired: row.Retired, Revision: *in.Revision,
			UpdatedBy: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true}}
		platform := row.PlatformBox != nil
		if platform && (in.Name != nil && strings.TrimSpace(*in.Name) != row.Name ||
			in.Retired != nil && *in.Retired || in.OnSummary != nil && !*in.OnSummary) {
			writeError(w, http.StatusBadRequest, recordBoxPlatform)
			return false
		}
		if in.Name != nil && !platform {
			next.Name = strings.TrimSpace(*in.Name)
			if msg := observation.CheckBoxName(next.Name); msg != "" {
				writeError(w, http.StatusBadRequest, msg)
				return false
			}
		}
		if in.OnSummary != nil && !platform {
			next.OnSummary = *in.OnSummary
		}
		if in.Retired != nil && !platform {
			next.Retired = *in.Retired
		}
		if in.Lines != nil {
			used, err := s.usedLines(r, q, current)
			if err != nil {
				serverError(w, "used record lines", err)
				return false
			}
			lines, bad := s.readRecordLines(w, in.Lines, current, used)
			if bad {
				return false
			}
			next.Lines = lines
		}
		n, err := q.UpdateRecordBox(r.Context(), next)
		if !recordBoxSaved(w, err) {
			return false
		}
		if n == 0 {
			writeJSON(w, http.StatusConflict, map[string]string{"error": recordBoxStale, "code": "stale"})
			return false
		}
		return true
	})
	if ok {
		w.WriteHeader(http.StatusNoContent)
	}
}

// usedLines are the box's lines a clinician has already used anywhere in the trust.
func (s *server) usedLines(r *http.Request, q *db.Queries, current []observation.Line) (map[string]bool, error) {
	out := map[string]bool{}
	if len(current) == 0 {
		return out, nil
	}
	ids := make([]string, 0, len(current))
	for _, l := range current {
		ids = append(ids, l.ID)
	}
	kinds, err := q.UsedRecordLines(r.Context(), db.UsedRecordLinesParams{OrgID: orgID(r), Kinds: ids})
	for _, k := range kinds {
		out[k] = true
	}
	return out, err
}

// readRecordLines checks the lines sent and returns them as they will be stored; the second result
// says it answered the refusal itself (400, naming the line).
func (s *server) readRecordLines(w http.ResponseWriter, raw json.RawMessage, current []observation.Line, used map[string]bool) (json.RawMessage, bool) {
	if raw == nil {
		raw = json.RawMessage("[]")
	}
	lines, msg, locked := observation.CheckLines(raw, current, used, func() string { return observation.NewLineID(uuid.NewString()) })
	if msg != "" {
		// A locked change is a 409, not a 400 (S74 brief): the request is fine, the line has been
		// used since the page was opened.
		status := http.StatusBadRequest
		if locked {
			status = http.StatusConflict
		}
		writeError(w, status, msg)
		return nil, true
	}
	out, err := json.Marshal(lines)
	if err != nil {
		serverError(w, "record box lines", err)
		return nil, true
	}
	return out, false
}

// recordBoxSaved answers a failed save itself: a name the trust already has, or a second row for
// one of Preopsis's boxes, is a 409.
func recordBoxSaved(w http.ResponseWriter, err error) bool {
	switch {
	case isUniqueViolation(err):
		writeError(w, http.StatusConflict, recordBoxNameTaken)
	case err != nil:
		serverError(w, "save record box", err)
	default:
		return true
	}
	return false
}
