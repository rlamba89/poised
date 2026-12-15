package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/pathway"
	"github.com/rlamba89/poised/apps/api/internal/role"
)

// The trust's care pathways (session S60; PB-741): GET/POST /api/o/{oid}/pathways and
// PATCH /api/o/{oid}/pathways/{wid}.
//   - A pathway is a **library** of timed steps (S60 answers 2), so one can serve many procedures
//     and a change reaches them all. A procedure points at one (procedures.go), and an episode
//     copies the steps when it's made, so a change reaches new episodes only.
//   - Everyone in the trust reads them; **whole-trust super clinicians and admins** change them,
//     the same people who manage the procedures (S19 answers 1).
//   - A pathway is never deleted: it's retired, and a retired one stays on the procedures using it
//     but isn't offered for another.
//   - Not audited: a pathway holds no patient data, as the document templates don't (S54).
//   - A PATCH sends the revision its page loaded; a stale one is a 409 `code: "stale"`, as a
//     document template's save is.

const (
	pathwayNotFound  = "Pathway not found."
	pathwaysRole     = "Only super clinicians and admins of the whole trust can change the trust's care pathways."
	pathwayNameTaken = "The trust already has a pathway with this name (retired ones included)."
	// A stale save says what was changed: there is no episode on this page (test report 1, F6).
	pathwayStale   = "This care pathway was changed somewhere else since you opened it. Reload to see the latest version."
	maxPathwayName = 200
)

// listPathways is the trust's pathways, retired ones included, with the procedures using each.
func (s *server) listPathways(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListPathways(r.Context(), orgID(r))
	if err != nil {
		serverError(w, "list pathways", err)
		return
	}
	if rows == nil {
		rows = []db.ListPathwaysRow{}
	}
	writeJSON(w, http.StatusOK, rows)
}

// pathwayFields are a pathway's changeable fields.
type pathwayFields struct {
	Name    string
	Steps   json.RawMessage
	WithHQ  bool
	Retired bool
}

// pathwayChange is a POST or PATCH body, decoded over the current fields: a field left out keeps
// its value. revision is the one the page loaded (PATCH only).
type pathwayChange struct {
	Name        *string         `json:"name"`
	Steps       json.RawMessage `json:"steps"`
	PromsWithHq *bool           `json:"promsWithHq"`
	Retired     *bool           `json:"retired"`
	Revision    *int32          `json:"revision"`
}

// readPathwayChange checks the caller may change the trust's pathways, reads the body over
// current, checks the steps' shape (internal/pathway.Read, 400 naming the step) and returns the
// result, answering any refusal itself.
func (s *server) readPathwayChange(w http.ResponseWriter, r *http.Request, q *db.Queries, current pathwayFields) (pathwayFields, *int32, bool) {
	if !here(r).TrustRole.AtLeast(role.SuperClinician) {
		writeError(w, http.StatusForbidden, pathwaysRole)
		return current, nil, false
	}
	next := current
	in := pathwayChange{Name: &next.Name, PromsWithHq: &next.WithHQ, Retired: &next.Retired}
	if !readJSON(w, r, 64<<10, &in) {
		return current, nil, false
	}
	if in.Name == nil || in.PromsWithHq == nil || in.Retired == nil {
		writeError(w, http.StatusBadRequest, "The request could not be read.")
		return current, nil, false
	}
	next.Name, next.WithHQ, next.Retired = strings.TrimSpace(*in.Name), *in.PromsWithHq, *in.Retired
	switch {
	case next.Name == "":
		writeError(w, http.StatusBadRequest, "Enter the pathway's name.")
		return current, nil, false
	case len([]rune(next.Name)) > maxPathwayName:
		writeError(w, http.StatusBadRequest, "The name is too long (200 characters at most).")
		return current, nil, false
	}
	if in.Steps != nil {
		steps, msg := s.readSteps(w, r, q, in.Steps)
		if msg {
			return current, nil, false
		}
		next.Steps = steps
	}
	return next, in.Revision, true
}

// readSteps checks the steps sent against the trust's own published check-ins and content library,
// and returns them as they will be stored (each with its id). It answers 400 itself, naming the
// step; the second result says whether it did.
func (s *server) readSteps(w http.ResponseWriter, r *http.Request, q *db.Queries, raw json.RawMessage) (json.RawMessage, bool) {
	ctx, org := r.Context(), orgID(r)
	ids, err := q.TrustPublishedCheckIns(ctx, org)
	if err != nil {
		serverError(w, "check-ins", err)
		return nil, true
	}
	checkIns := map[uuid.UUID]bool{}
	for _, id := range ids {
		checkIns[id] = true
	}
	// The content items the steps name, so a step can only ever show Preopsis's or the trust's own.
	// A retired one may stay in a pathway, as it may in a procedure's Information list: the patient
	// isn't shown it while it's retired.
	wanted := []uuid.UUID{}
	var sent []struct {
		Content *uuid.UUID `json:"content"`
	}
	if json.Unmarshal(raw, &sent) == nil {
		for _, item := range sent {
			if item.Content != nil {
				wanted = append(wanted, *item.Content)
			}
		}
	}
	content := map[uuid.UUID]bool{}
	if len(wanted) > 0 {
		rows, err := q.TrustContentItems(ctx, db.TrustContentItemsParams{Ids: wanted, OrgID: uuid.NullUUID{UUID: org, Valid: true}})
		if err != nil {
			serverError(w, "content items", err)
			return nil, true
		}
		for _, row := range rows {
			content[row.ID] = true
		}
	}
	steps, msg := pathway.Read(raw, checkIns, content)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return nil, true
	}
	out, err := json.Marshal(steps)
	if err != nil {
		serverError(w, "pathway steps", err)
		return nil, true
	}
	return out, false
}

func (s *server) createPathway(w http.ResponseWriter, r *http.Request) {
	var id uuid.UUID
	ok := s.inTx(w, r, func(q *db.Queries) bool {
		in, _, ok := s.readPathwayChange(w, r, q, pathwayFields{Steps: json.RawMessage("[]"), WithHQ: true})
		if !ok {
			return false
		}
		var err error
		id, err = q.CreatePathway(r.Context(), db.CreatePathwayParams{OrgID: orgID(r), Name: in.Name, Steps: in.Steps,
			PromsWithHq: in.WithHQ, UpdatedBy: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true}})
		return pathwaySaved(w, err)
	})
	if ok {
		writeJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
	}
}

// updatePathway changes the fields sent — a rename, its steps, how its baseline is asked, retiring
// it or bringing it back — with the revision the page loaded (409 `code: "stale"` otherwise).
// Episodes already made keep the steps they copied.
func (s *server) updatePathway(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "wid", pathwayNotFound)
	if !ok {
		return
	}
	ok = s.inTx(w, r, func(q *db.Queries) bool {
		row, err := q.GetPathway(r.Context(), db.GetPathwayParams{ID: id, OrgID: orgID(r)})
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, pathwayNotFound)
			return false
		}
		if err != nil {
			serverError(w, "get pathway", err)
			return false
		}
		next, revision, ok := s.readPathwayChange(w, r, q, pathwayFields{Name: row.Name, Steps: row.Steps,
			WithHQ: row.PromsWithHq, Retired: row.Retired})
		if !ok {
			return false
		}
		if revision == nil {
			writeError(w, http.StatusBadRequest, "The request could not be read.")
			return false
		}
		n, err := q.UpdatePathway(r.Context(), db.UpdatePathwayParams{ID: id, OrgID: orgID(r), Name: next.Name,
			Steps: next.Steps, PromsWithHq: next.WithHQ, Retired: next.Retired, Revision: *revision,
			UpdatedBy: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true}})
		if !pathwaySaved(w, err) {
			return false
		}
		if n == 0 {
			writeJSON(w, http.StatusConflict, map[string]string{"error": pathwayStale, "code": "stale"})
			return false
		}
		return true
	})
	if ok {
		w.WriteHeader(http.StatusNoContent)
	}
}

// pathwaySaved answers a failed save itself: a name the trust already has is a 409.
func pathwaySaved(w http.ResponseWriter, err error) bool {
	switch {
	case isUniqueViolation(err):
		writeError(w, http.StatusConflict, pathwayNameTaken)
	case err != nil:
		serverError(w, "save pathway", err)
	default:
		return true
	}
	return false
}
