package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/document"
	"github.com/rlamba89/poised/apps/api/internal/role"
	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// Document templates (plan C9, session S54; DOC-01, DOC-03): a POA document's layout, an ordered
// list of blocks from a fixed list. Go stores a template and checks only its shape
// (internal/document); the browser works out what a document shows (packages/clinical).
//   - /api/admin/document-templates: Preopsis's ready-made ones (org_id NULL), platform admins only.
//   - /api/o/{oid}/document-templates: the trust's own. A whole-trust admin builds them, each for
//     every hospital or for one; an admin of one hospital builds that hospital's (S54 answers 1).
//     Preopsis's active ones come with them, read-only, to copy.
//   - /api/o/{oid}/h/{hid}/document-templates: what anyone at the hospital may open a document
//     with: the trust's active ones for it, or Preopsis's while it has none of its own.
// A template is never deleted, only retired. A change sends the revision its page loaded; a stale
// one is a 409. No patient data, so not audited.

const (
	templateNotFound = "Template not found."
	templateRole     = "Only admins can build document templates."
	templatePlatform = "Preopsis's templates can't be changed by a trust. Copy it to make your own."
	templateStale    = "This template was changed somewhere else since you opened it. Reload to see the latest version."
	templateBodyMax  = 64 << 10
)

// docTemplate is one template as the Templates pages list it.
type docTemplate struct {
	ID            uuid.UUID       `json:"id"`
	Platform      bool            `json:"platform"`
	HospitalID    *uuid.UUID      `json:"hospitalId"` // nil: every hospital of the trust
	HospitalName  string          `json:"hospitalName"`
	Name          string          `json:"name"`
	Blocks        json.RawMessage `json:"blocks"`
	Revision      int32           `json:"revision"`
	Retired       bool            `json:"retired"`
	Editable      bool            `json:"editable"` // whether the caller may change it
	UpdatedAt     time.Time       `json:"updatedAt"`
	UpdatedByName string          `json:"updatedByName"`
}

// docTemplateList is a Templates page: the templates, whom the caller may build a new one for, and
// the trust's own clinical record boxes, which the Clinical records block may name (S74).
type docTemplateList struct {
	Templates     []docTemplate     `json:"templates"`
	Hospitals     []hospitalRef     `json:"hospitals"`
	EveryHospital bool              `json:"everyHospital"`
	RecordBoxes   []recordBoxChoice `json:"recordBoxes"`
}

// recordBoxChoice is one of the trust's own boxes as the Clinical records block offers it: a
// template for every hospital may name only the boxes for every hospital (HospitalID nil).
type recordBoxChoice struct {
	Value      string     `json:"value"`
	Label      string     `json:"label"`
	HospitalID *uuid.UUID `json:"hospitalId"`
}

type hospitalRef struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// canBuildTemplatesFor reports whether the caller may build or change a template for hospital
// (NULL: every hospital of the trust): a whole-trust admin any, an admin of one hospital its own.
func canBuildTemplatesFor(r *http.Request, hospital uuid.NullUUID) bool {
	p := here(r)
	if p.TrustRole.AtLeast(role.Admin) {
		return true
	}
	return hospital.Valid && p.HospitalRoles[hospital.UUID].AtLeast(role.Admin)
}

// buildsTemplates reports whether the caller builds any of the trust's templates.
func buildsTemplates(r *http.Request) bool {
	p := here(r)
	if p.TrustRole.AtLeast(role.Admin) {
		return true
	}
	for _, got := range p.HospitalRoles {
		if got.AtLeast(role.Admin) {
			return true
		}
	}
	return false
}

// trustBoxChoices are the trust's own clinical record boxes the Clinical records block may name,
// retired ones left out: a retired box is no longer offered, and a template already naming it keeps
// it (as a retired content item stays in a pathway).
func (s *server) trustBoxChoices(ctx context.Context, org uuid.UUID) ([]recordBoxChoice, error) {
	rows, err := s.q.ListRecordBoxes(ctx, org)
	if err != nil {
		return nil, err
	}
	out := []recordBoxChoice{}
	for _, row := range rows {
		if row.PlatformBox != nil || row.Retired {
			continue
		}
		item := recordBoxChoice{Value: row.ID.String(), Label: row.Name}
		if row.HospitalID.Valid {
			h := row.HospitalID.UUID
			item.HospitalID = &h
		}
		out = append(out, item)
	}
	return out, nil
}

// usableBoxKeys are the keys a template for hospital (NULL: every hospital of the trust) may name
// in its Clinical records block: the trust's own boxes it may use, beside Preopsis's two (S74).
func (s *server) usableBoxKeys(ctx context.Context, q db.Querier, org uuid.UUID, hospital uuid.NullUUID) ([]string, error) {
	ids, err := q.UsableRecordBoxes(ctx, db.UsableRecordBoxesParams{OrgID: org, HospitalID: hospital})
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out, nil
}

func (s *server) adminListTemplates(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListPlatformTemplates(r.Context())
	if err != nil {
		serverError(w, "list platform templates", err)
		return
	}
	out := docTemplateList{Templates: []docTemplate{}, Hospitals: []hospitalRef{}}
	for _, t := range rows {
		out.Templates = append(out.Templates, docTemplate{ID: t.ID, Platform: true, Name: t.Name, Blocks: t.Blocks, Revision: t.Revision,
			Retired: t.Retired, Editable: true, UpdatedAt: t.UpdatedAt, UpdatedByName: t.UpdatedByName})
	}
	writeJSON(w, http.StatusOK, out)
}

// listTrustTemplates is the trust's Templates page: for a whole-trust admin every template of the
// trust; for an admin of some hospitals those hospitals' own (to change) and the trust's for every
// hospital (to look at and copy). Preopsis's active ones come last, to copy. Preopsis support (S65)
// sees what a whole-trust admin does, with nothing to change and nowhere to make one.
func (s *server) listTrustTemplates(w http.ResponseWriter, r *http.Request) {
	if !buildsTemplates(r) {
		writeError(w, http.StatusForbidden, templateRole)
		return
	}
	rows, err := s.q.ListTrustTemplates(r.Context(), uuid.NullUUID{UUID: orgID(r), Valid: true})
	if err != nil {
		serverError(w, "list templates", err)
		return
	}
	hospitals, err := s.q.ListOrgHospitals(r.Context(), orgID(r))
	if err != nil {
		serverError(w, "list hospitals", err)
		return
	}
	boxes, err := s.trustBoxChoices(r.Context(), orgID(r))
	if err != nil {
		serverError(w, "record boxes", err)
		return
	}
	support := isSupportHere(r)
	out := docTemplateList{Templates: []docTemplate{}, Hospitals: []hospitalRef{}, RecordBoxes: boxes,
		EveryHospital: !support && canBuildTemplatesFor(r, uuid.NullUUID{})}
	for _, h := range hospitals {
		if !support && canBuildTemplatesFor(r, uuid.NullUUID{UUID: h.ID, Valid: true}) {
			out.Hospitals = append(out.Hospitals, hospitalRef{ID: h.ID, Name: h.Name})
		}
	}
	for _, t := range rows {
		own := !t.Platform && canBuildTemplatesFor(r, t.HospitalID)
		if !t.Platform && t.HospitalID.Valid && !own {
			continue // another hospital's own
		}
		editable := own && !support
		item := docTemplate{ID: t.ID, Platform: t.Platform, HospitalName: t.HospitalName, Name: t.Name, Blocks: t.Blocks, Revision: t.Revision,
			Retired: t.Retired, Editable: editable, UpdatedAt: t.UpdatedAt, UpdatedByName: t.UpdatedByName}
		if t.HospitalID.Valid {
			item.HospitalID = &t.HospitalID.UUID
		}
		out.Templates = append(out.Templates, item)
	}
	writeJSON(w, http.StatusOK, out)
}

// offeredTemplate is a template a clinician at the hospital may open a document with.
type offeredTemplate struct {
	ID       uuid.UUID       `json:"id"`
	Platform bool            `json:"platform"`
	Name     string          `json:"name"`
	Blocks   json.RawMessage `json:"blocks"`
	Default  bool            `json:"default"` // the hospital's default document: what the POA Summary's Print opens (S55)
}

// listHospitalTemplates is what anyone at the hospital may open a document with (DOC-03).
func (s *server) listHospitalTemplates(w http.ResponseWriter, r *http.Request) {
	out, err := s.hospitalTemplates(r.Context(), orgID(r), hospitalID(r))
	if err != nil {
		serverError(w, "list hospital templates", err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// hospitalTemplates is what anyone at the hospital may open a document with, by name: the trust's
// active templates for it, or Preopsis's while it has none of those (S54), and always its default
// document (S55), marked.
func (s *server) hospitalTemplates(ctx context.Context, org, hid uuid.UUID) ([]offeredTemplate, error) {
	def, err := s.defaultDocument(ctx, org, hid)
	if err != nil {
		return nil, err
	}
	// The default comes in the list, in the database's order, even where Preopsis's aren't offered.
	params := db.ListHospitalTemplatesParams{OrgID: org, HospitalID: hid}
	if def != nil {
		params.DefaultID = uuid.NullUUID{UUID: def.ID, Valid: true}
	}
	rows, err := s.q.ListHospitalTemplates(ctx, params)
	if err != nil {
		return nil, err
	}
	out := []offeredTemplate{}
	for _, t := range rows {
		out = append(out, offeredTemplate{ID: t.ID, Platform: t.Platform, Name: t.Name, Blocks: t.Blocks, Default: def != nil && t.ID == def.ID})
	}
	if def == nil && len(out) > 0 {
		out[0].Default = true // Preopsis's default retired too: the first offered, so Print still opens something
	}
	return out, nil
}

// defaultDocument is the hospital's default document (S55 answers 2): the template its
// documents.default names (its own, else its trust's) while the hospital may use it, else
// Preopsis's "Full POA"; nil if neither is there.
func (s *server) defaultDocument(ctx context.Context, org, hid uuid.UUID) (*offeredTemplate, error) {
	st, err := s.hospitalSettings(ctx, org, hid)
	if err != nil {
		return nil, err
	}
	var chosen string
	_ = settings.Get(st, defaultDocumentKey, &chosen) // not text: as if nothing were chosen
	if id, err := uuid.Parse(chosen); err == nil {
		t, err := s.q.GetUsableTemplate(ctx, db.GetUsableTemplateParams{ID: id, OrgID: org, HospitalID: uuid.NullUUID{UUID: hid, Valid: true}})
		if err == nil {
			return &offeredTemplate{ID: t.ID, Platform: t.Platform, Name: t.Name, Blocks: t.Blocks}, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	t, err := s.q.GetPlatformDefaultTemplate(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &offeredTemplate{ID: t.ID, Platform: t.Platform, Name: t.Name, Blocks: t.Blocks}, nil
}

const defaultDocumentKey = "documents.default"

// documentPrinted records that a clinician pressed Print or Download PDF on a document (S55
// answers 3): the audited wrapper writes the row (document.print), naming the episode and the
// template. Nothing else is written: no General notes line. The browser makes the PDF itself, so
// the row means "asked to print" (a print dialog may still be cancelled). A template the hospital
// may not use is a 404, as if it weren't there.
func (s *server) documentPrinted(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.loadEpisode(w, r); !ok {
		return
	}
	tid, err := uuid.Parse(r.PathValue("tid"))
	if err != nil {
		writeError(w, http.StatusNotFound, templateNotFound)
		return
	}
	offered, err := s.hospitalTemplates(r.Context(), orgID(r), hospitalID(r))
	if err != nil {
		serverError(w, "list hospital templates", err)
		return
	}
	if !slices.ContainsFunc(offered, func(t offeredTemplate) bool { return t.ID == tid }) {
		writeError(w, http.StatusNotFound, templateNotFound)
		return
	}
	auditOf(r).template = tid
	w.WriteHeader(http.StatusNoContent)
}

// checkTemplate trims the name and checks it and the blocks; it returns a plain-language problem, or
// "". boxes are the trust's own clinical record boxes this template may name (S74); none for
// Preopsis's own templates, which offer ours only.
func checkTemplate(name *string, blocks json.RawMessage, boxes []string) string {
	*name = strings.TrimSpace(*name)
	if msg := document.CheckName(*name); msg != "" {
		return msg
	}
	return document.CheckWith(blocks, boxes)
}

func templateNameTaken(name string) string {
	return fmt.Sprintf("A template called “%s” already exists. Choose another name.", name)
}

// addTemplate adds a template for owner (NULL: Preopsis's). may says whether the caller may build
// one for the hospital asked for.
func (s *server) addTemplate(w http.ResponseWriter, r *http.Request, owner uuid.NullUUID, may func(hospital uuid.NullUUID) bool) {
	var in struct {
		Name       string          `json:"name"`
		HospitalID uuid.NullUUID   `json:"hospitalId"`
		Blocks     json.RawMessage `json:"blocks"`
		Retired    bool            `json:"retired"`
	}
	if !readJSON(w, r, templateBodyMax, &in) {
		return
	}
	if !may(in.HospitalID) {
		writeError(w, http.StatusForbidden, "You can build templates only for a hospital you're an admin of.")
		return
	}
	var boxes []string // Preopsis's own templates offer our two boxes only
	if owner.Valid {
		var err error
		if boxes, err = s.usableBoxKeys(r.Context(), s.q, owner.UUID, in.HospitalID); err != nil {
			serverError(w, "record boxes", err)
			return
		}
	}
	switch msg := checkTemplate(&in.Name, in.Blocks, boxes); {
	case msg != "":
		writeError(w, http.StatusBadRequest, msg)
		return
	case in.Retired: // a new template is always offered; retire it afterwards
		writeError(w, http.StatusBadRequest, "A new template can't be retired.")
		return
	case in.HospitalID.Valid && !owner.Valid:
		writeError(w, http.StatusBadRequest, "Preopsis's templates aren't for one hospital.")
		return
	}
	var id uuid.UUID
	ok := s.inTx(w, r, func(q *db.Queries) bool {
		if owner.Valid && !checkHospital(w, r, q, in.HospitalID) {
			return false
		}
		var err error
		id, err = q.CreateDocumentTemplate(r.Context(), db.CreateDocumentTemplateParams{
			OrgID: owner, HospitalID: in.HospitalID, Name: in.Name, Blocks: in.Blocks, By: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true},
		})
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, templateNameTaken(in.Name))
			return false
		}
		if err != nil {
			serverError(w, "add template", err)
			return false
		}
		return true
	})
	if ok {
		writeJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
	}
}

// changeTemplate changes what's sent of one of owner's templates (NULL: Preopsis's): its name, its
// blocks, or retiring it and offering it again. The body carries the revision the page loaded.
func (s *server) changeTemplate(w http.ResponseWriter, r *http.Request, owner uuid.NullUUID, may func(hospital uuid.NullUUID) bool) {
	id, ok := pathID(w, r, "tid", templateNotFound)
	if !ok {
		return
	}
	var in struct {
		Name     *string         `json:"name"`
		Blocks   json.RawMessage `json:"blocks"` // nil: not sent
		Retired  *bool           `json:"retired"`
		Revision int32           `json:"revision"`
	}
	if !readJSON(w, r, templateBodyMax, &in) {
		return
	}
	var revision int32
	ok = s.inTx(w, r, func(q *db.Queries) bool {
		row, err := q.GetDocumentTemplate(r.Context(), db.GetDocumentTemplateParams{ID: id, Owner: owner})
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, templateNotFound)
			return false
		}
		if err != nil {
			serverError(w, "get template", err)
			return false
		}
		if row.OrgID != owner {
			writeError(w, http.StatusForbidden, templatePlatform)
			return false
		}
		if !may(row.HospitalID) {
			writeError(w, http.StatusForbidden, "You can change templates only for a hospital you're an admin of.")
			return false
		}
		if in.Revision < 1 {
			writeError(w, http.StatusBadRequest, "The request could not be read.")
			return false
		}
		next := db.UpdateDocumentTemplateParams{ID: id, Name: row.Name, Blocks: row.Blocks, Retired: row.Retired, By: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true}}
		// Only what's sent is checked (verification 1, F3): a stored template whose blocks a later
		// list no longer allows can still be renamed, retired or offered again.
		if in.Name != nil {
			next.Name = strings.TrimSpace(*in.Name)
			if msg := document.CheckName(next.Name); msg != "" {
				writeError(w, http.StatusBadRequest, msg)
				return false
			}
		}
		if in.Blocks != nil {
			var boxes []string
			if owner.Valid {
				if boxes, err = s.usableBoxKeys(r.Context(), q, owner.UUID, row.HospitalID); err != nil {
					serverError(w, "record boxes", err)
					return false
				}
			}
			if msg := document.CheckWith(in.Blocks, boxes); msg != "" {
				writeError(w, http.StatusBadRequest, msg)
				return false
			}
			next.Blocks = in.Blocks
		}
		if in.Retired != nil {
			next.Retired = *in.Retired
		}
		if in.Revision != row.Revision {
			writeJSON(w, http.StatusConflict, map[string]string{"error": templateStale, "code": "stale"})
			return false
		}
		if err := q.UpdateDocumentTemplate(r.Context(), next); isUniqueViolation(err) {
			writeError(w, http.StatusConflict, templateNameTaken(next.Name))
			return false
		} else if err != nil {
			serverError(w, "change template", err)
			return false
		}
		revision = row.Revision + 1
		return true
	})
	if ok {
		writeJSON(w, http.StatusOK, map[string]int32{"revision": revision})
	}
}

func anyHospital(uuid.NullUUID) bool { return true }

func (s *server) adminAddTemplate(w http.ResponseWriter, r *http.Request) {
	s.addTemplate(w, r, uuid.NullUUID{}, anyHospital)
}

func (s *server) adminChangeTemplate(w http.ResponseWriter, r *http.Request) {
	s.changeTemplate(w, r, uuid.NullUUID{}, anyHospital)
}

func (s *server) addTrustTemplate(w http.ResponseWriter, r *http.Request) {
	if !buildsTemplates(r) {
		writeError(w, http.StatusForbidden, templateRole)
		return
	}
	s.addTemplate(w, r, uuid.NullUUID{UUID: orgID(r), Valid: true}, func(h uuid.NullUUID) bool { return canBuildTemplatesFor(r, h) })
}

func (s *server) changeTrustTemplate(w http.ResponseWriter, r *http.Request) {
	if !buildsTemplates(r) {
		writeError(w, http.StatusForbidden, templateRole)
		return
	}
	s.changeTemplate(w, r, uuid.NullUUID{UUID: orgID(r), Valid: true}, func(h uuid.NullUUID) bool { return canBuildTemplatesFor(r, h) })
}
