package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/document"
	"github.com/rlamba89/poised/apps/api/internal/role"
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

// docTemplateList is a Templates page: the templates, and whom the caller may build a new one for.
type docTemplateList struct {
	Templates     []docTemplate `json:"templates"`
	Hospitals     []hospitalRef `json:"hospitals"`
	EveryHospital bool          `json:"everyHospital"`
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
// hospital (to look at and copy). Preopsis's active ones come last, to copy.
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
	out := docTemplateList{Templates: []docTemplate{}, Hospitals: []hospitalRef{}, EveryHospital: canBuildTemplatesFor(r, uuid.NullUUID{})}
	for _, h := range hospitals {
		if canBuildTemplatesFor(r, uuid.NullUUID{UUID: h.ID, Valid: true}) {
			out.Hospitals = append(out.Hospitals, hospitalRef{ID: h.ID, Name: h.Name})
		}
	}
	for _, t := range rows {
		editable := !t.Platform && canBuildTemplatesFor(r, t.HospitalID)
		if !t.Platform && t.HospitalID.Valid && !editable {
			continue // another hospital's own
		}
		item := docTemplate{ID: t.ID, Platform: t.Platform, HospitalName: t.HospitalName, Name: t.Name, Blocks: t.Blocks, Revision: t.Revision,
			Retired: t.Retired, Editable: editable, UpdatedAt: t.UpdatedAt, UpdatedByName: t.UpdatedByName}
		if t.HospitalID.Valid {
			item.HospitalID = &t.HospitalID.UUID
		}
		out.Templates = append(out.Templates, item)
	}
	writeJSON(w, http.StatusOK, out)
}

// listHospitalTemplates is what anyone at the hospital may open a document with (DOC-03).
func (s *server) listHospitalTemplates(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListHospitalTemplates(r.Context(), db.ListHospitalTemplatesParams{OrgID: orgID(r), HospitalID: hospitalID(r)})
	if err != nil {
		serverError(w, "list hospital templates", err)
		return
	}
	type offered struct {
		ID       uuid.UUID       `json:"id"`
		Platform bool            `json:"platform"`
		Name     string          `json:"name"`
		Blocks   json.RawMessage `json:"blocks"`
	}
	out := []offered{}
	for _, t := range rows {
		out = append(out, offered{ID: t.ID, Platform: t.Platform, Name: t.Name, Blocks: t.Blocks})
	}
	writeJSON(w, http.StatusOK, out)
}

// checkTemplate trims the name and checks it and the blocks; it returns a plain-language problem, or "".
func checkTemplate(name *string, blocks json.RawMessage) string {
	*name = strings.TrimSpace(*name)
	if msg := document.CheckName(*name); msg != "" {
		return msg
	}
	return document.Check(blocks)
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
	switch msg := checkTemplate(&in.Name, in.Blocks); {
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
			if msg := document.Check(in.Blocks); msg != "" {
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
