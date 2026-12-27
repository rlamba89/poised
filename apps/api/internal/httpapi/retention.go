package httpapi

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/episode"
	"github.com/rlamba89/poised/apps/api/internal/role"
	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// "Due for deletion" (plan C10, session S64; EPI-06). A trust's data is deleted by itself once its
// retentionYears are up, counted from the day each episode was archived; the job does it
// (internal/jobs). This screen is what Rahul asked for alongside (answer 3, 24 Dec): a whole-trust
// admin sees what is due in the next 90 days, and can keep one record, with a reason, for a
// complaint or a court case.
//
// It reads patients' names, so every route here is audited. The deletion itself writes no audit row
// (no request made it): the tombstone is its record.

// retentionAdmin answers 403 unless the caller is an admin of the whole trust, as the audit log
// and Settings do. It runs before audited, so a refused read writes no row.
func retentionAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !here(r).TrustRole.AtLeast(role.Admin) {
			writeError(w, http.StatusForbidden, "Only the trust's admins can see what's due for deletion.")
			return
		}
		next(w, r)
	}
}

// retentionRow is one archived episode on the screen.
type retentionRow struct {
	EpisodeID    uuid.UUID `json:"episodeId"`
	HospitalID   uuid.UUID `json:"hospitalId"`
	HospitalName string    `json:"hospitalName"`
	PatientID    uuid.UUID `json:"patientId"`
	PatientName  string    `json:"patientName"`
	NationalID   string    `json:"nationalId"`     // "" if none
	HospitalNum  string    `json:"hospitalNumber"` // "" if none
	ArchivedAt   time.Time `json:"archivedAt"`
	DueOn        string    `json:"dueOn"` // YYYY-MM-DD at the hospital
	Overdue      bool      `json:"overdue"`
	Held         bool      `json:"held"`
	HeldBy       string    `json:"heldBy"`
	HoldReason   string    `json:"holdReason"`
	Files        int       `json:"files"`
}

// retentionShowAll is how many rows either list gives at most. "Show every archived episode" is
// **newest archive first**: an admin who ticks it has just archived the record they want to keep,
// and the ones closest to deletion are in the list it replaces. The default list is closest to
// deletion first, so a cut one still holds the records about to go; the page is told how many
// matched in all either way, and sends the admin to the Patient box for the rest.
const retentionShowAll = 200

// listRetention is GET /api/o/{oid}/retention: what is due in the next 90 days, closest first, plus
// every record being kept, whatever its date. ?all=true lists every archived episode instead (up to
// retentionShowAll), so an admin can keep a record long before its years are up — a complaint or a
// court case rarely waits for the last 90 days — and ?q= narrows either list to a patient's name,
// identifier or hospital number, which is how a record is found among thousands. ?asOf= moves the
// day it is worked out from, for the testers who run the jobs as of a later time.
func (s *server) listRetention(w http.ResponseWriter, r *http.Request) {
	now := s.clock.Now()
	all := r.URL.Query().Get("all") == "true"
	find := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if len(find) > 100 {
		writeError(w, http.StatusBadRequest, "The search is too long.")
		return
	}
	if v := r.URL.Query().Get("asOf"); v != "" {
		at, err := time.Parse(time.RFC3339Nano, v)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Enter a valid date and time.")
			return
		}
		now = at
	}
	ctx := r.Context()
	raw, err := s.q.OrgSettings(ctx, orgID(r))
	if err != nil {
		serverError(w, "trust settings", err)
		return
	}
	own, err := settings.Decode(raw)
	if err != nil {
		serverError(w, "trust settings", err)
		return
	}
	var years int
	if err := settings.Get(settings.Effective(settings.Platform(), own, nil), "retentionYears", &years); err != nil {
		serverError(w, "retention years", err)
		return
	}
	rows, err := s.q.ListTrustRetention(ctx, orgID(r))
	if err != nil {
		serverError(w, "retention list", err)
		return
	}
	out := make([]retentionRow, 0, len(rows))
	for _, e := range rows {
		zone, err := s.zoneOf(e.Timezone)
		if err != nil {
			serverError(w, "time zone", err)
			return
		}
		if !e.ArchivedAt.Valid {
			continue // the check constraint makes this impossible; skip rather than guess a date
		}
		due := episode.DeleteDay(e.ArchivedAt.Time, years, zone)
		held := e.RetentionHoldAt.Valid
		if !all && !held && !episode.DueWithin(due, episode.DueSoonDays, now) {
			continue
		}
		if find != "" && !matchesRetention(find, e) {
			continue
		}
		row := retentionRow{EpisodeID: e.ID, HospitalID: e.HospitalID, HospitalName: e.HospitalName,
			PatientID: e.PatientID, PatientName: e.FirstName + " " + e.LastName, NationalID: e.NationalID,
			HospitalNum: e.HospitalNumber, ArchivedAt: e.ArchivedAt.Time, DueOn: due.Format(time.DateOnly),
			Overdue: !held && !due.After(dayOf(now, zone)), Held: held, Files: int(e.Files)}
		if held {
			row.HoldReason = *e.RetentionHoldReason
			if e.RetentionHoldByName != nil {
				row.HeldBy = *e.RetentionHoldByName
			}
		}
		out = append(out, row)
	}
	out, matched, more := capRetention(out, all)
	for _, row := range out {
		auditOf(r).touched(row.PatientID, row.EpisodeID)
	}
	writeJSON(w, http.StatusOK, map[string]any{"years": years, "days": episode.DueSoonDays, "rows": out,
		"all": all, "more": more, "matched": matched, "limit": retentionShowAll})
}

// capRetention trims either list to retentionShowAll rows and says **how many matched in all**, so
// the page's note can be honest about how many more there are and how to reach them (verification
// 1, F-2: the note described the "Show every archived episode" list whichever list it sat above,
// telling an admin of the 90-day list to untick a box that wasn't ticked). A big trust really can
// have more than retentionShowAll episodes due inside the 90 days, so both lists are capped; each
// keeps its own order, closest to deletion first by default and newest archive first with all.
func capRetention(out []retentionRow, all bool) (rows []retentionRow, matched int, more bool) {
	matched = len(out)
	if all {
		slices.Reverse(out) // newest archive first
	}
	if len(out) > retentionShowAll {
		return out[:retentionShowAll], matched, true
	}
	return out, matched, false
}

// matchesRetention: the search matches the patient's name (either way round), their identifier or
// the episode's hospital number, as the Audit page's own Patient filter does.
func matchesRetention(find string, e db.ListTrustRetentionRow) bool {
	first, last := strings.ToLower(e.FirstName), strings.ToLower(e.LastName)
	for _, in := range []string{first + " " + last, last + " " + first, strings.ToLower(e.NationalID),
		strings.ToLower(e.HospitalNumber)} {
		if in != "" && strings.Contains(in, find) {
			return true
		}
	}
	return false
}

// dayOf is at's date in zone, as midnight UTC (episode.DeleteDay's own form), so the two compare.
func dayOf(at time.Time, zone *time.Location) time.Time {
	y, m, d := at.In(zone).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// zoneOf is a hospital's time zone, or the deployment's when it has none (A-20).
func (s *server) zoneOf(tz *string) (*time.Location, error) {
	name := s.cfg.Country.TimeZone
	if tz != nil && *tz != "" {
		name = *tz
	}
	return time.LoadLocation(name)
}

// holdRetention is POST /api/o/{oid}/retention/{eid}/hold {reason}: "Keep this record".
func (s *server) holdRetention(w http.ResponseWriter, r *http.Request) {
	s.changeHold(w, r, true)
}

// releaseRetention is DELETE /api/o/{oid}/retention/{eid}/hold: "Stop keeping". The record goes
// with the next run if its years are up.
func (s *server) releaseRetention(w http.ResponseWriter, r *http.Request) {
	s.changeHold(w, r, false)
}

func (s *server) changeHold(w http.ResponseWriter, r *http.Request, hold bool) {
	id, ok := pathID(w, r, "eid", "This episode isn't in your trust.")
	if !ok {
		return
	}
	var reason string
	if hold {
		var in struct {
			Reason string `json:"reason"`
		}
		if !readJSON(w, r, 4<<10, &in) {
			return
		}
		reason = strings.TrimSpace(in.Reason)
		if reason == "" {
			writeError(w, http.StatusUnprocessableEntity, "Say why this record is being kept.")
			return
		}
		if len(reason) > 1000 {
			writeError(w, http.StatusUnprocessableEntity, "Keep the reason to 1000 characters or fewer.")
			return
		}
	}
	ctx := r.Context()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		serverError(w, "hold", err)
		return
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)
	e, err := q.LockEpisodeInTrust(ctx, db.LockEpisodeInTrustParams{ID: id, OrgID: orgID(r)})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "This episode isn't in your trust.")
		return
	}
	if err != nil {
		serverError(w, "episode", err)
		return
	}
	auditOf(r).touched(e.PatientID, e.ID)
	var rows int64
	if hold {
		rows, err = q.SetRetentionHold(ctx, db.SetRetentionHoldParams{ID: id, OrgID: orgID(r), Now: s.clock.Now(),
			UserID: uuid.NullUUID{UUID: currentUser(r).ID, Valid: true}, Reason: reason})
	} else {
		rows, err = q.ClearRetentionHold(ctx, db.ClearRetentionHoldParams{ID: id, OrgID: orgID(r)})
	}
	if err != nil {
		serverError(w, "hold", err)
		return
	}
	if rows == 0 {
		if hold {
			writeError(w, http.StatusConflict, "This record is already being kept.")
		} else {
			writeError(w, http.StatusConflict, "This record isn't being kept.")
		}
		return
	}
	if err := tx.Commit(ctx); err != nil {
		serverError(w, "hold", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// deletedMessage is what an episode's page says once its record has been deleted under the trust's
// retention rule: a 404 whose message says when and why, rather than "not found" (EPI-06). "" if
// there is no tombstone for it here.
func (s *server) deletedMessage(r *http.Request, id uuid.UUID) string {
	ts, err := s.q.GetTombstone(r.Context(), db.GetTombstoneParams{EpisodeID: id, OrgID: orgID(r),
		HospitalID: hospitalID(r)})
	if err != nil {
		return ""
	}
	zone, zerr := s.zoneOf(nil)
	if zerr != nil {
		zone = time.UTC
	}
	return "This record was deleted on " + ts.DeletedAt.In(zone).Format("2 January 2006") +
		" under the trust's retention rule (" + ts.Reason + ")."
}
