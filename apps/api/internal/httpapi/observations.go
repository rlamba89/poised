package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/observation"
	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// Clinical records (plan C7, session S46; plan C11, session S73; OBS-01–03): what a clinician
// measures or finds on an episode, read as a table per box (Vital signs, Blood results).
//
//   - GET  …/episodes/{eid}/observations: every value, oldest first, with the boxes, the kinds,
//     the measures and the ranges that apply (the trust's own, else the platform's; S46 answers 1),
//     so the card can mark High and Low and warn outside the usual range before it saves;
//   - POST …/episodes/{eid}/observations {box, takenAt, values: [{kind, value, value2, note}]}:
//     one entry of a box, saved all or nothing in one transaction (S73). A value outside the hard
//     limits, or a malformed entry, is a 400 and saves nothing (internal/observation);
//   - POST …/episodes/{eid}/observations/{obsid}/correct {value, value2, note, takenAt, reason}:
//     a new reading of the same kind replaces it (the old one is kept, superseded). takenAt left
//     out keeps the original's time;
//   - POST …/episodes/{eid}/observations/{obsid}/entered-in-error {reason}: it no longer counts,
//     and stays in the history;
//   - POST …/episodes/{eid}/observations/entries/{entryid}/entered-in-error {reason} (S73): every
//     value of the entry that still counts, with one reason, in one transaction (the wrong
//     patient's results typed in).
//
// A reading is never changed or deleted (S46 answers 2; migration 00037 refuses it too), and
// only a reading that still counts can be corrected or marked (409). Any clinician at the hospital
// may record; a cancelled or archived episode takes nothing (409); with the hospital's
// feature.observations off, every route is a 403. Readings don't change the episode's revision or
// write General notes lines: they have their own history (who, when, why), and the panel saves
// each on its own, so a reading never makes another tab's episode edit stale.

// maxReadingBody fits the longest note in any script, with a reason.
const maxReadingBody = 16 << 10

const (
	observationNotFound = "Reading not found."
	obsNotCountingMsg   = "This reading has already been corrected or marked entered in error."
	observationsOff     = "Clinical records aren't turned on at this hospital."
	entryNotFound       = "Entry not found."
	entryNotCountingMsg = "No value of this entry still counts."
)

type observationsView struct {
	Readings []db.ListObservationsRow `json:"readings"`
	Boxes    []observation.Box        `json:"boxes"`
	Kinds    []observation.Kind       `json:"kinds"`
	Measures []observation.Measure    `json:"measures"`
	Ranges   observation.Ranges       `json:"ranges"`
	MaxNote  int                      `json:"maxNote"`
}

// observationsOn says whether the hospital has observations; the episode's GET sends it, so a
// hospital without them doesn't call the routes (and write a refused audit row) on each page open.
func observationsOn(v settings.Values) (bool, error) {
	var on bool
	err := settings.Get(v, "feature.observations", &on)
	return on, err
}

// observationRanges are the ranges at the hospital: the trust's own, else the platform's. With
// observations off there it answers 403 itself and returns false.
func (s *server) observationRanges(w http.ResponseWriter, r *http.Request) (observation.Ranges, bool) {
	v, err := s.hospitalSettings(r.Context(), orgID(r), hospitalID(r))
	if err != nil {
		serverError(w, "settings", err)
		return nil, false
	}
	on, err := observationsOn(v)
	if err != nil {
		serverError(w, "settings", err)
		return nil, false
	}
	if !on {
		writeError(w, http.StatusForbidden, observationsOff)
		return nil, false
	}
	var trust observation.Ranges
	if err := settings.Get(v, "observations.ranges", &trust); err != nil {
		serverError(w, "settings", err)
		return nil, false
	}
	return observation.Effective(trust), true
}

// recordSet is the clinical record boxes at the hospital (S74): Preopsis's two with the lines the
// trust added to them, then the trust's own. It is the one lookup the list, the entry, the
// correction, the documents and the summary all read, so none of them can disagree. lock holds the
// trust's rows for the transaction, so a change that locks a line (answers 2) can't be decided
// while an entry using it is being saved.
func recordSet(ctx context.Context, q db.Querier, org, hid uuid.UUID, ranges observation.Ranges, lock bool) (observation.Set, error) {
	var rows []db.RecordBoxesAtRow
	var err error
	if lock {
		var held []db.LockRecordBoxesAtRow
		held, err = q.LockRecordBoxesAt(ctx, db.LockRecordBoxesAtParams{OrgID: org, HospitalID: uuid.NullUUID{UUID: hid, Valid: true}})
		for _, h := range held {
			rows = append(rows, db.RecordBoxesAtRow(h))
		}
	} else {
		rows, err = q.RecordBoxesAt(ctx, db.RecordBoxesAtParams{OrgID: org, HospitalID: uuid.NullUUID{UUID: hid, Valid: true}})
	}
	if err != nil {
		return observation.Set{}, err
	}
	stored := make([]observation.Stored, 0, len(rows))
	for _, row := range rows {
		var lines []observation.Line
		if err := json.Unmarshal(row.Lines, &lines); err != nil {
			return observation.Set{}, fmt.Errorf("record box %s: %w", row.ID, err)
		}
		platform := ""
		if row.PlatformBox != nil {
			platform = *row.PlatformBox
		}
		stored = append(stored, observation.Stored{Key: row.ID.String(), Platform: platform, Name: row.Name,
			Lines: lines, OnSummary: row.OnSummary, Retired: row.Retired})
	}
	return observation.NewSet(stored, ranges), nil
}

// observationSet is recordSet for a request that has already passed observationRanges.
func (s *server) observationSet(w http.ResponseWriter, r *http.Request, q db.Querier, ranges observation.Ranges, lock bool) (observation.Set, bool) {
	set, err := recordSet(r.Context(), q, orgID(r), hospitalID(r), ranges, lock)
	if err != nil {
		serverError(w, "record boxes", err)
		return set, false
	}
	return set, true
}

func (s *server) listObservations(w http.ResponseWriter, r *http.Request) {
	e, ok := s.loadEpisode(w, r)
	if !ok {
		return
	}
	ranges, ok := s.observationRanges(w, r)
	if !ok {
		return
	}
	set, ok := s.observationSet(w, r, s.q, ranges, false)
	if !ok {
		return
	}
	rows, err := s.q.ListObservations(r.Context(), e.ID)
	if err != nil {
		serverError(w, "list observations", err)
		return
	}
	if rows == nil {
		rows = []db.ListObservationsRow{}
	}
	writeJSON(w, http.StatusOK, observationsView{Readings: rows, Boxes: set.Boxes, Kinds: set.Kinds,
		Measures: set.Measures, Ranges: set.Ranges, MaxNote: observation.MaxNote})
}

// readingIn is a reading as the panel sends it.
type readingIn struct {
	Kind   string   `json:"kind"`
	Value  *float64 `json:"value"`
	Value2 *float64 `json:"value2"`
	Note   string   `json:"note"`
	// S74: a trust's own choice line (the option chosen) and date line (YYYY-MM-DD).
	Choice  string  `json:"choice"`
	Date    string  `json:"date"`
	TakenAt *string `json:"takenAt"`
	Reason  string  `json:"reason"`
}

// reading checks in against the hard limits; "" means it's fine. A takenAt that isn't a time is
// "could not be read"; none at all is the observation package's "When was it measured?".
func (in readingIn) reading(set observation.Set, now, born time.Time) (observation.Reading, string) {
	rd := observation.Reading{Kind: in.Kind, Value: in.Value, Value2: in.Value2, Note: in.Note, Choice: in.Choice, Date: in.Date}
	if in.TakenAt != nil {
		t, err := time.Parse(time.RFC3339, *in.TakenAt)
		if err != nil {
			return rd, "The request could not be read."
		}
		rd.TakenAt = t
	}
	return set.Check(rd, now, born)
}

// valueIn is one line of an entry as the form sends it; the entry carries the time for all of them.
type valueIn struct {
	Kind   string   `json:"kind"`
	Value  *float64 `json:"value"`
	Value2 *float64 `json:"value2"`
	Note   string   `json:"note"`
	Choice string   `json:"choice"`
	Date   string   `json:"date"`
}

// entryIn is one entry of a box: when it was measured, and the lines filled in.
type entryIn struct {
	Box     string    `json:"box"`
	TakenAt *string   `json:"takenAt"`
	Values  []valueIn `json:"values"`
}

// maxEntryBody fits every line of the longest box, notes and all, with room to spare.
const maxEntryBody = 64 << 10

// addObservationEntry saves one entry of a box: every value in one transaction, or none (S73).
func (s *server) addObservationEntry(w http.ResponseWriter, r *http.Request) {
	e, ok := s.loadEpisode(w, r)
	if !ok {
		return
	}
	ranges, ok := s.observationRanges(w, r)
	if !ok {
		return
	}
	var in entryIn
	if !readJSON(w, r, maxEntryBody, &in) {
		return
	}
	var takenAt time.Time
	if in.TakenAt != nil {
		t, err := time.Parse(time.RFC3339, *in.TakenAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "The request could not be read.")
			return
		}
		takenAt = t
	}
	rds := make([]observation.Reading, len(in.Values))
	for i, v := range in.Values {
		rds[i] = observation.Reading{Kind: v.Kind, Value: v.Value, Value2: v.Value2, Note: v.Note, Choice: v.Choice, Date: v.Date}
	}
	var entryID uuid.UUID
	ids := make([]uuid.UUID, 0, len(rds))
	if !s.lockedObservations(w, r, e.ID, func(q *db.Queries) (bool, error) {
		// The boxes are read with the trust's rows held, so a box or line retired at the same
		// moment either refuses this entry or waits for it (S74).
		set, ok := s.observationSet(w, r, q, ranges, true)
		if !ok {
			return false, nil
		}
		checked, msg := set.CheckEntry(in.Box, rds, takenAt, e.DateOfBirth.Time, s.clock.Now())
		if msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return false, nil
		}
		entryID, ids = uuid.Nil, ids[:0]
		for _, rd := range checked {
			p := addParams(set, e.ID, currentUser(r).ID, rd, nil, nil)
			if entryID != uuid.Nil {
				p.EntryID = uuid.NullUUID{UUID: entryID, Valid: true} // the rest join the first row's entry
			}
			row, err := q.AddObservation(r.Context(), p)
			if err != nil {
				return false, err
			}
			entryID = row.EntryID
			ids = append(ids, row.ID)
		}
		return true, nil
	}) {
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"entryId": entryID, "ids": ids})
}

// markEntryInError marks every value of an entry that still counts (S73): one reason, one
// transaction. A value already corrected or marked keeps its own history.
func (s *server) markEntryInError(w http.ResponseWriter, r *http.Request) {
	e, ok := s.loadEpisode(w, r)
	if !ok {
		return
	}
	if _, ok := s.observationRanges(w, r); !ok {
		return
	}
	id, ok := pathID(w, r, "entryid", entryNotFound)
	if !ok {
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if !readJSON(w, r, 4<<10, &in) {
		return
	}
	reason, msg := optionalReason(in.Reason)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if reason == "" {
		writeError(w, http.StatusUnprocessableEntity, "Say why the entry was entered in error.")
		return
	}
	if !s.lockedObservations(w, r, e.ID, func(q *db.Queries) (bool, error) {
		counts, err := q.EntryCounts(r.Context(), db.EntryCountsParams{EpisodeID: e.ID, EntryID: id})
		if err != nil {
			return false, err
		}
		switch {
		case counts.Total == 0:
			writeError(w, http.StatusNotFound, entryNotFound)
			return false, nil
		case counts.Counting == 0:
			writeError(w, http.StatusConflict, entryNotCountingMsg)
			return false, nil
		}
		_, err = q.MarkEntryInError(r.Context(), db.MarkEntryInErrorParams{
			UserID: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true}, Reason: reason, EpisodeID: e.ID, EntryID: id})
		return err == nil, err
	}) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) correctObservation(w http.ResponseWriter, r *http.Request) {
	e, ok := s.loadEpisode(w, r)
	if !ok {
		return
	}
	ranges, ok := s.observationRanges(w, r)
	if !ok {
		return
	}
	set, ok := s.observationSet(w, r, s.q, ranges, false)
	if !ok {
		return
	}
	old, ok := s.loadObservation(w, r, e.ID)
	if !ok {
		return
	}
	var in readingIn
	if !readJSON(w, r, maxReadingBody, &in) {
		return
	}
	reason, msg := optionalReason(in.Reason)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	in.Kind = old.Kind
	if in.TakenAt == nil {
		t := old.TakenAt.Format(time.RFC3339Nano)
		in.TakenAt = &t
	}
	rd, msg := in.reading(set, s.clock.Now(), e.DateOfBirth.Time)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if reason == "" {
		writeError(w, http.StatusUnprocessableEntity, "Say why the reading is corrected.")
		return
	}
	var id uuid.UUID
	if !s.lockedObservations(w, r, e.ID, func(q *db.Queries) (bool, error) {
		// Read again under the lock: another correction may have won since loadObservation.
		cur, err := q.GetObservation(r.Context(), db.GetObservationParams{ID: old.ID, EpisodeID: e.ID})
		if err != nil {
			return false, err
		}
		if cur.SupersededBy.Valid || cur.ErrorAt.Valid {
			writeError(w, http.StatusConflict, obsNotCountingMsg)
			return false, nil
		}
		// The correction belongs to the entry it corrects, so the table shows it in the same column.
		p := addParams(set, e.ID, currentUser(r).ID, rd, &old.ID, &reason)
		p.EntryID = uuid.NullUUID{UUID: old.EntryID, Valid: true}
		row, err := q.AddObservation(r.Context(), p)
		if err != nil {
			return false, err
		}
		id = row.ID
		_, err = q.SupersedeObservation(r.Context(), db.SupersedeObservationParams{By: uuid.NullUUID{UUID: id, Valid: true}, ID: old.ID, EpisodeID: e.ID})
		return err == nil, err
	}) {
		return
	}
	writeJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
}

func (s *server) markObservationInError(w http.ResponseWriter, r *http.Request) {
	e, ok := s.loadEpisode(w, r)
	if !ok {
		return
	}
	if _, ok := s.observationRanges(w, r); !ok {
		return
	}
	old, ok := s.loadObservation(w, r, e.ID)
	if !ok {
		return
	}
	var in struct {
		Reason string `json:"reason"`
	}
	if !readJSON(w, r, 4<<10, &in) {
		return
	}
	reason, msg := optionalReason(in.Reason)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if reason == "" {
		writeError(w, http.StatusUnprocessableEntity, "Say why the reading was entered in error.")
		return
	}
	if !s.lockedObservations(w, r, e.ID, func(q *db.Queries) (bool, error) {
		n, err := q.MarkObservationInError(r.Context(), db.MarkObservationInErrorParams{
			UserID: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true}, Reason: reason, ID: old.ID, EpisodeID: e.ID})
		if err == nil && n == 0 {
			writeError(w, http.StatusConflict, obsNotCountingMsg)
		}
		return n > 0, err
	}) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// loadObservation fetches {obsid} on the episode, answering 404 itself, and 409 when it no longer
// counts (corrected or entered in error).
func (s *server) loadObservation(w http.ResponseWriter, r *http.Request, episodeID uuid.UUID) (db.GetObservationRow, bool) {
	id, ok := pathID(w, r, "obsid", observationNotFound)
	if !ok {
		return db.GetObservationRow{}, false
	}
	o, err := s.q.GetObservation(r.Context(), db.GetObservationParams{ID: id, EpisodeID: episodeID})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeError(w, http.StatusNotFound, observationNotFound)
		return o, false
	case err != nil:
		serverError(w, "get observation", err)
		return o, false
	case o.SupersededBy.Valid || o.ErrorAt.Valid:
		writeError(w, http.StatusConflict, obsNotCountingMsg)
		return o, false
	}
	return o, true
}

// lockedObservations runs change in a transaction holding the episode's lock (lockedEpisode).
func (s *server) lockedObservations(w http.ResponseWriter, r *http.Request, episodeID uuid.UUID, change func(q *db.Queries) (bool, error)) bool {
	return s.lockedEpisode(w, r, episodeID, "observation", change)
}

// lockedEpisode runs change in a transaction holding the episode's lock, after checking it isn't
// cancelled or archived (409). change returns false (having answered itself) to stop; what names
// it in a 500's log line. Observations (S46) and assessments (S47) use it.
func (s *server) lockedEpisode(w http.ResponseWriter, r *http.Request, episodeID uuid.UUID, what string, change func(q *db.Queries) (bool, error)) bool {
	return s.inTx(w, r, func(q *db.Queries) bool {
		now, err := q.LockEpisodeStatus(r.Context(), episodeID)
		if err != nil {
			serverError(w, "lock episode", err)
			return false
		}
		if msg := readOnly(now.Status); msg != "" {
			writeError(w, http.StatusConflict, msg)
			return false
		}
		ok, err := change(q)
		if err != nil {
			serverError(w, what, err)
			return false
		}
		return ok
	})
}

// addParams is a checked value as a row: a number with its line's stored unit, a text line's note,
// a choice's option id with the words it had when it was typed, or a date line's calendar date
// (S74). The line is the set's, ours or the trust's alike.
func addParams(set observation.Set, episodeID, userID uuid.UUID, rd observation.Reading, corrects *uuid.UUID, reason *string) db.AddObservationParams {
	p := db.AddObservationParams{EpisodeID: episodeID, Kind: rd.Kind, Value: rd.Value, Value2: rd.Value2,
		TakenAt: rd.TakenAt, UserID: userID, Reason: reason}
	if corrects != nil {
		p.Corrects = uuid.NullUUID{UUID: *corrects, Valid: true}
	}
	k, _ := set.Kind(rd.Kind)
	switch k.Type {
	case observation.LineText:
		p.Note = &rd.Note
	case observation.LineChoice, observation.LineYesNo:
		p.Note, p.Choice = &rd.Note, &rd.Choice
	case observation.LineDate:
		day, _ := time.Parse(time.DateOnly, rd.Date) // already checked
		p.ValueDate = pgtype.Date{Time: day, Valid: true}
	default:
		if m, ok := set.Measure(k.Measures[0]); ok && m.Unit != "" {
			p.Unit = &m.Unit
		}
	}
	return p
}
