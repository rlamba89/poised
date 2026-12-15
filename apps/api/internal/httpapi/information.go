package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/db"
)

// The patient's Information for an episode (plan C5, session S36; INF-04): videos and leaflets from
// the content library (S33), and the hospital's phone and email.
//   - The procedure's list (procedures.info_content, set on the procedure: procedures.go) is copied
//     onto the episode when it's made (S36 answers 2), and swapped when its procedure is changed.
//   - GET, POST and DELETE /api/o/{oid}/h/{hid}/episodes/{eid}/information[/{cid}]: the episode's
//     list for anyone at the hospital, who may add the library's active items to it or remove any.
//     Each is audited (patient data), and a change is in the General notes. Removing one that came
//     from a pathway's information step takes that step off this episode too (S60), so a change of
//     date doesn't bring it back.
//   - GET /api/p/episodes/{eid}/information: the patient's, for their own episodes only, with the
//     active items only (a retired item disappears from every patient's Information), and only
//     those whose day has come (S60: an information step's item is shown from its own day).
// Every read joins only Preopsis's items and the episode's own trust's, so another trust's item
// never shows even if one were in a list.

const (
	infoNotOnEpisode = "That video or leaflet isn't in this episode's Information."
	infoChoose       = "Choose a video or leaflet from the content library."
)

// episodeInfoItem is one item of an episode's list, as staff see it.
type episodeInfoItem struct {
	ID            uuid.UUID `json:"id"`
	Kind          string    `json:"kind"`
	Title         string    `json:"title"`
	URL           string    `json:"url"`
	LengthSeconds *int32    `json:"lengthSeconds"`
	Status        string    `json:"status"`        // a retired one isn't shown to the patient
	FromProcedure bool      `json:"fromProcedure"` // copied from the procedure, or added for this episode
	AddedByName   *string   `json:"addedByName"`
	// S60: an information step's item appears on the patient's home from this day and not before
	// (answers 4), so staff see "Shown from 3 Mar"; null is shown at once, as S36's items are.
	ShownFrom *string `json:"shownFrom"`
}

// listEpisodeInfo is the episode's list, and the library's active items a clinician may add.
func (s *server) listEpisodeInfo(w http.ResponseWriter, r *http.Request) {
	e, ok := s.loadEpisode(w, r)
	if !ok {
		return
	}
	ctx, org := r.Context(), uuid.NullUUID{UUID: orgID(r), Valid: true}
	rows, err := s.q.ListEpisodeInfo(ctx, db.ListEpisodeInfoParams{EpisodeID: e.ID, OrgID: org})
	if err != nil {
		serverError(w, "list information", err)
		return
	}
	library, err := s.q.SearchContent(ctx, db.SearchContentParams{OrgID: org})
	if err != nil {
		serverError(w, "content library", err)
		return
	}
	items := []episodeInfoItem{}
	for _, i := range rows {
		item := episodeInfoItem{ID: i.ID, Kind: i.Kind, Title: i.Title, URL: i.Url, LengthSeconds: i.LengthSeconds,
			Status: i.Status, FromProcedure: i.FromProcedure, AddedByName: i.AddedByName}
		if i.ShownFrom.Valid {
			day := i.ShownFrom.Time.Format(time.DateOnly)
			item.ShownFrom = &day
		}
		items = append(items, item)
	}
	type offered struct {
		ID            uuid.UUID `json:"id"`
		Kind          string    `json:"kind"`
		Title         string    `json:"title"`
		LengthSeconds *int32    `json:"lengthSeconds"`
		Tags          []string  `json:"tags"`
	}
	lib := []offered{}
	for _, c := range library {
		lib = append(lib, offered{ID: c.ID, Kind: c.Kind, Title: c.Title, LengthSeconds: c.LengthSeconds, Tags: c.Tags})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "library": lib})
}

// addEpisodeInfo adds one of the library's active items (Preopsis's or the trust's) to the episode's
// list, last; {"contentId": id}.
func (s *server) addEpisodeInfo(w http.ResponseWriter, r *http.Request) {
	e, ok := s.loadEpisode(w, r)
	if !ok {
		return
	}
	var in struct {
		ContentID string `json:"contentId"`
	}
	if !readJSON(w, r, 1<<10, &in) {
		return
	}
	id, err := uuid.Parse(in.ContentID)
	if err != nil {
		writeError(w, http.StatusBadRequest, infoChoose)
		return
	}
	if msg := readOnly(e.Status); msg != "" {
		writeError(w, http.StatusConflict, msg)
		return
	}
	ctx := r.Context()
	found, err := s.q.TrustContentItems(ctx, db.TrustContentItemsParams{Ids: []uuid.UUID{id}, OrgID: uuid.NullUUID{UUID: orgID(r), Valid: true}})
	if err != nil {
		serverError(w, "content item", err)
		return
	}
	if len(found) == 0 || found[0].Status != "active" {
		writeError(w, http.StatusBadRequest, infoChoose)
		return
	}
	n, err := s.q.AddEpisodeInfo(ctx, db.AddEpisodeInfoParams{EpisodeID: e.ID, ContentItemID: id, AddedBy: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true}})
	if err != nil {
		serverError(w, "add information", err)
		return
	}
	if n == 0 {
		writeError(w, http.StatusConflict, "That video or leaflet is already in this episode's Information.")
		return
	}
	s.event(r, e.ID, "Information added: "+found[0].Title, currentUser(r).ID)
	w.WriteHeader(http.StatusNoContent)
}

// removeEpisodeInfo removes an item from the episode's list, whether it came from the procedure or
// a clinician added it.
func (s *server) removeEpisodeInfo(w http.ResponseWriter, r *http.Request) {
	e, ok := s.loadEpisode(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "cid", infoNotOnEpisode)
	if !ok {
		return
	}
	if msg := readOnly(e.Status); msg != "" {
		writeError(w, http.StatusConflict, msg)
		return
	}
	title := ""
	ok = s.inTx(w, r, func(q *db.Queries) bool {
		var err error
		title, err = q.RemoveEpisodeInfo(r.Context(), db.RemoveEpisodeInfoParams{EpisodeID: e.ID, ContentItemID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, infoNotOnEpisode)
			return false
		}
		if err != nil {
			serverError(w, "remove information", err)
			return false
		}
		// S60: an information step that named it goes from the episode's own steps too, so a later
		// change of date doesn't put it back. The trust's pathway itself is untouched.
		if err := q.DropPathwayInfoSteps(r.Context(), db.DropPathwayInfoStepsParams{EpisodeID: e.ID, ContentItemID: id.String()}); err != nil {
			serverError(w, "remove information", err)
			return false
		}
		return true
	})
	if !ok {
		return
	}
	s.event(r, e.ID, "Information removed: "+title, currentUser(r).ID)
	w.WriteHeader(http.StatusNoContent)
}

// patientInfoItem is one item as the patient gets it: what to show, nothing about who added it.
type patientInfoItem struct {
	ID            uuid.UUID `json:"id"`
	Kind          string    `json:"kind"`
	Title         string    `json:"title"`
	URL           string    `json:"url"`
	LengthSeconds *int32    `json:"lengthSeconds"`
}

// patientInfo is GET /api/p/episodes/{eid}/information: the episode's active items, and the
// hospital's phone and email for patients (its settings, S10; "" when not set).
func (s *server) patientInfo(w http.ResponseWriter, r *http.Request) {
	f, ok := s.loadPatientForm(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	rows, err := s.q.ListEpisodeInfo(ctx, db.ListEpisodeInfoParams{EpisodeID: f.ID, OrgID: uuid.NullUUID{UUID: f.OrgID, Valid: true}})
	if err != nil {
		serverError(w, "list information", err)
		return
	}
	settings, err := s.hospitalSettings(ctx, f.OrgID, f.HospitalID)
	if err != nil {
		serverError(w, "hospital settings", err)
		return
	}
	// An information step's item appears on its day and not before (S60 answers 4): quietly, with no
	// text and no email. The day is the hospital's own (A-20), so a patient in another time zone
	// sees it on the hospital's date, not theirs.
	today := dateToday(s.today(f.Timezone))
	items := []patientInfoItem{}
	for _, i := range rows {
		if i.Status != "active" || (i.ShownFrom.Valid && i.ShownFrom.Time.After(today)) {
			continue
		}
		items = append(items, patientInfoItem{ID: i.ID, Kind: i.Kind, Title: i.Title, URL: i.Url, LengthSeconds: i.LengthSeconds})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"hospital": f.HospitalName,
		"phone":    text(settings, "contact.phone"),
		"email":    text(settings, "contact.email"),
		"items":    items,
	})
}
