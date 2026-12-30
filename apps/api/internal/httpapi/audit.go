package httpapi

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/role"
	"github.com/rlamba89/poised/apps/api/internal/storage"
)

// The audit log (plan C1, session S11; STF-06, AUD-01). Every route that reads or changes patient
// data is wrapped in audited, which writes one audit_log row per request (S11 answers 1, Rahul,
// 12 Oct): who (the staff member, or the patient through their link), when, the trust, the
// hospital, the action, the route pattern, the status answered, and the IDs of the patients and
// episodes the request touched. Never patient values: names are looked up when the log is read.
//
// No row, no data: the handler's response is held until its row is written, and if the row
// can't be written the caller gets a 500 instead. A change the handler already saved stays saved.
//
// Rows are written only for requests that passed the sign-in and membership checks (they're
// the trust's to read); a refusal after that, such as an episode id from another hospital, is
// written with its status. The patient's link writes a row once its token names an episode.

// auditActions are the actions written to audit_log.action, and how people read them.
var auditActions = map[string]string{
	"patient.search":         "Searched patients",
	"patient.view":           "Opened a patient",
	"patient.list":           "Listed patients", // before S13
	"patient.create":         "Added a patient", // before S13: now with the episode (episode.create)
	"episode.list":           "Listed episodes",
	"episode.list_trust":     "Listed episodes (all hospitals)",
	"episode.create":         "Created an episode",
	"episode.view":           "Opened an episode",
	"episode.update":         "Changed an episode",
	"episode.note":           "Added a note",
	"episode.status":         "Changed an episode's status", // S20
	"episode.cancel":         "Cancelled an episode",
	"episode.reopen":         "Re-opened the HQ review",
	"episode.undo":           "Undid a status change",
	"episode.archive":        "Archived an episode", // S22
	"episode.unarchive":      "Un-archived an episode",
	"task.list":              "Opened an episode's tasks", // S21
	"task.create":            "Added a task",
	"task.update":            "Completed or re-opened a task",
	"asa.add":                "Added the anaesthetist's ASA grade", // S44b
	"asa.error":              "Marked an anaesthetist's ASA grade entered in error",
	"observation.list":       "Opened an episode's clinical records", // S46, renamed in S73
	"observation.add":        "Recorded a clinical record entry",
	"observation.correct":    "Corrected a clinical record value",
	"observation.error":      "Marked a clinical record value entered in error",
	"observation.entryError": "Marked a clinical record entry entered in error",
	"proms.list":             "Opened an episode's PROMs",             // S57
	"proms.opt_out":          "Stopped an episode's PROMs follow-ups", // S58, PRM-04
	"proms.resume":           "Started an episode's PROMs follow-ups again",
	"proms.report":           "Opened the PROMs report",         // S59, PRM-06
	"assessment.list":        "Opened an episode's assessments", // S47
	"assessment.add":         "Added an assessment",
	"assessment.save":        "Saved an assessment's answers",
	"assessment.confirm":     "Confirmed an assessment",
	"information.list":       "Opened an episode's Information", // S36
	"information.add":        "Added Information to an episode",
	"information.remove":     "Removed Information from an episode",
	"file.list":              "Opened an episode's files", // S50
	"file.upload_url":        "Started uploading a file",
	"file.upload":            "Added a file",
	"file.download":          "Downloaded a file",
	"file.visibility":        "Shared or stopped sharing a file",
	"file.remove":            "Removed a file",
	"document.print":         "Printed or downloaded a document", // S55; the row names the template: printedLabel
	"answers.view":           "Opened the answers",
	"answers.save":           "Saved the clinician's answers",
	"review.complete":        "Completed the HQ review",
	"invite.resend":          "Resent the patient's invite",
	"invite.send":            "Sent the patient's invite early", // S61: the care pathway was still to send it
	"behalf.view":            "Opened the patient's HQ to fill in for them",
	"behalf.save":            "Saved answers for the patient",
	"behalf.submit":          "Sent the HQ for the patient",
	"behalf.prefill":         "Checked pre-filled answers with the patient", // S25–S28: the opening card's button, before S29
	// S29: each of the opening card's buttons has its own action (prefillChoice), by staff and by the patient.
	"behalf.prefill_check_each":    "Checked each pre-filled answer with the patient",
	"behalf.prefill_still_correct": "Confirmed pre-filled answers with the patient",
	"behalf.prefill_start_fresh":   "Started a Question Set fresh for the patient",
	"behalf.file_upload_url":       "Started uploading a file for the patient", // S52: the HQ's file question
	"behalf.file_upload":           "Added a file for the patient",
	"behalf.proms_view":            "Opened a PROMs questionnaire to fill in for the patient", // S57
	"behalf.proms_save":            "Saved PROMs answers for the patient",
	"behalf.proms_submit":          "Sent a PROMs questionnaire for the patient",
	"link.open":                    "Patient opened their link", // S14: Continue
	"link.dob":                     "Patient entered their date of birth",
	"link.view":                    "Patient opened their questionnaire",
	"link.save":                    "Patient saved answers",
	"link.submit":                  "Patient sent their answers",
	"link.prefill":                 "Patient checked pre-filled answers", // S25–S28, before S29
	"link.prefill_check_each":      "Patient chose to check each pre-filled answer",
	"link.prefill_still_correct":   "Patient confirmed pre-filled answers",
	"link.prefill_start_fresh":     "Patient started a Question Set fresh",
	"link.information":             "Patient opened their Information", // S36
	"link.files":                   "Patient opened their files",       // S51
	"link.file_upload_url":         "Patient started uploading a file",
	"link.file_upload":             "Patient added a file",
	"link.file_download":           "Patient downloaded a file",
	"link.proms_view":              "Patient opened a PROMs questionnaire", // S57
	"link.proms_save":              "Patient saved PROMs answers",
	"link.proms_submit":            "Patient sent a PROMs questionnaire",
	"link.proms_opt_out":           "Patient stopped their PROMs follow-ups", // S58, PRM-04
	"home.view":                    "Patient opened their home",              // S15: a row per hospital it listed
	"account.join":                 "Patient's record joined their sign-in account",
	"contact.update":               "Patient changed their contact details",
	"account.close":                "Patient closed their account", // S22: a row per trust whose records it unlinked
	"procedure.create":             "Added a procedure",            // S19: the trust's procedure list
	"procedure.update":             "Changed a procedure",
	"session.end_all":              "Signed a staff member out everywhere", // S63
	"retention.list":               "Opened what's due for deletion",       // S64
	"retention.hold":               "Kept a record past the retention period",
	"retention.release":            "Stopped keeping a record past the retention period",
	"audit.view":                   "Viewed the audit log",
	"audit.export":                 "Exported the audit log",
	// S65 (OPS-06): Preopsis support may look but not change, and a refused change is recorded
	// too, so a trust can see that we tried. The route pattern on the row says what it was.
	supportRefused: "Preopsis support tried to change something",

	// S26: pre-fill from another trust. prefill.read is written under the trust whose answers
	// were read (the source), beside the request's own row under the form's trust. It's a read:
	// the form's own trust's answers may have covered every question (S26 test report 1, found 4).
	// Since S27 nobody is asked first, and staff filling in for the patient read them too (the row's
	// actor says who). link.prefill_consent's route went in S27; its label stays for the old rows.
	"link.prefill_consent": "Patient answered whether to use another trust's answers",
	"prefill.read":         "Patient's answers read to pre-fill their HQ at another trust",
}

// supportActions are the reads whose usual words would tell a trust that Preopsis support did more
// than look (S65 test report 1, finding 3): support fills nothing in.
var supportActions = map[string]string{
	"behalf.view":       "Looked at the patient's HQ",
	"behalf.proms_view": "Looked at a PROMs questionnaire of the patient's",
}

// supportRefused is the action of the row written when Preopsis support is refused a change
// (S65): the access check writes it, so it names no handler's own action.
const supportRefused = "support.refused"

// supportLabel is how a trust reads a row of ours: Preopsis support, and who (S65). The person is
// named because the trust must be able to say who opened a patient's record.
func supportLabel(name string) string {
	if name == "" {
		return "Preopsis support"
	}
	return "Preopsis support: " + name
}

// printedLabel is a document.print row's action, naming the template (S55): its name now, as the
// log holds only its id.
func printedLabel(template string) string { return "Printed or downloaded “" + template + "”" }

// The "Who" filter's value for staff of another trust (?user=trust:<id>), and how a row names them
// (S28): the trust only, never the person.
const auditTrustPrefix = "trust:"

// auditSupportWho is the "Who" filter's value for Preopsis support (?user=support, S65): one
// option for all of us, as "patient" is one for every patient's link.
const auditSupportWho = "support"

func staffAt(trust string) string { return "Staff at " + trust }

const auditKey ctxKey = 100

// auditEntry is what a request's row will say. audited starts it; the handler adds the records
// it touches (and, on the patient's link, the trust and hospital).
type auditEntry struct {
	action   string
	org      uuid.UUID
	hospital uuid.UUID // uuid.Nil: a trust route
	patients idSet
	episodes idSet
	// template is the document template printed (document.print, S55), or uuid.Nil.
	template uuid.UUID
	// more are the request's further rows: a patient's request can read or change records in
	// several trusts and hospitals (their home, a contact change, S15), and each trust's log
	// gets its own row.
	more []*auditEntry
}

// also is the request's row for another trust (and hospital, uuid.Nil for none), and action:
// the one already started, or a new one.
func (e *auditEntry) also(action string, org, hospital uuid.UUID) *auditEntry {
	for _, m := range e.more {
		if m.action == action && m.org == org && m.hospital == hospital {
			return m
		}
	}
	m := &auditEntry{action: action, org: org, hospital: hospital}
	e.more = append(e.more, m)
	return m
}

// rows are the entries to write: this one if it has a trust, and the further ones.
func (e *auditEntry) rows() []*auditEntry {
	var out []*auditEntry
	if e.org != uuid.Nil {
		out = append(out, e)
	}
	return append(out, e.more...)
}

// idSet is a list of IDs without repeats, in the order first added. A list screen can touch every
// patient in the trust, so the repeat check is a map, not a scan.
type idSet struct {
	ids  []uuid.UUID
	seen map[uuid.UUID]struct{}
}

func (s *idSet) add(id uuid.UUID) {
	if _, ok := s.seen[id]; ok {
		return
	}
	if s.seen == nil {
		s.seen = map[uuid.UUID]struct{}{}
	}
	s.seen[id] = struct{}{}
	s.ids = append(s.ids, id)
}

// list is the IDs, never nil (a NULL array would break the NOT NULL column).
func (s *idSet) list() []uuid.UUID {
	if s.ids == nil {
		return []uuid.UUID{}
	}
	return s.ids
}

// auditOf is the request's audit entry. Outside an audited route it's a throwaway one, so
// helpers shared with other routes can note records without checking.
func auditOf(r *http.Request) *auditEntry {
	if e, ok := r.Context().Value(auditKey).(*auditEntry); ok {
		return e
	}
	return &auditEntry{}
}

// touched notes a patient and (if not Nil) an episode the request read or changed.
func (e *auditEntry) touched(patient, episode uuid.UUID) {
	if patient != uuid.Nil {
		e.patients.add(patient)
	}
	if episode != uuid.Nil {
		e.episodes.add(episode)
	}
}

// audited wraps a handler that reads or changes patient data. On a staff route it runs inside
// requireHospital or requireOrg, which give it the trust and hospital.
func (s *server) audited(action string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := here(r)
		e := &auditEntry{action: action, org: p.Org, hospital: p.Hospital}
		held := &heldResponse{header: http.Header{}}
		next(held, r.WithContext(context.WithValue(r.Context(), auditKey, e)))
		// None: the patient's link with a token that names no episode, or a patient request that
		// touched no trust's records.
		status := auditStatus(r.Context(), held.code())
		for _, row := range e.rows() {
			if err := s.writeAudit(r, row, status); err != nil {
				serverError(w, "audit "+row.action, err)
				return
			}
		}
		held.sendTo(w)
	}
}

// statusCallerLeft is the row's status for a caller who left mid-request (a browser moving to
// another page): the usual code for it, as no status fits and nobody receives this one.
const statusCallerLeft = 499

// auditStatus is the status a row records: what the handler answered, unless it failed because
// the caller had gone, which is no failure of ours. A timeout still is (S46 test report 5).
func auditStatus(ctx context.Context, code int) int {
	if code >= http.StatusInternalServerError && errors.Is(ctx.Err(), context.Canceled) {
		return statusCallerLeft
	}
	return code
}

func (s *server) writeAudit(r *http.Request, e *auditEntry, status int) error {
	arg := db.InsertAuditParams{
		At: s.clock.Now(), OrgID: e.org, HospitalID: uuid.NullUUID{UUID: e.hospital, Valid: e.hospital != uuid.Nil},
		Actor: "patient", Action: e.action, Route: r.Pattern, Status: int16(status),
		PatientIds: e.patients.list(), EpisodeIds: e.episodes.list(),
		DocumentTemplateID: uuid.NullUUID{UUID: e.template, Valid: e.template != uuid.Nil},
		// S65: Preopsis support, in this trust's own log, under the trust it is looking at.
		Support: here(r).Support && e.org == here(r).Org,
	}
	if u := currentUser(r); u.ID != uuid.Nil {
		arg.Actor, arg.UserID = "staff", uuid.NullUUID{UUID: u.ID, Valid: true}
		// A row in another trust's log (prefill.read when staff fill in for the patient) names only
		// the staff member's trust (S28; Rahul, 24 Oct). Their own trust's row names them.
		if own := here(r).Org; own != uuid.Nil && e.org != own {
			arg.UserID, arg.ActorOrgID = uuid.NullUUID{}, uuid.NullUUID{UUID: own, Valid: true}
		}
	}
	// Written even if the caller has gone: a change they asked for may already be saved.
	return s.q.InsertAudit(context.WithoutCancel(r.Context()), arg)
}

// heldResponse holds a handler's response until its audit row is written.
type heldResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (h *heldResponse) Header() http.Header { return h.header }

func (h *heldResponse) WriteHeader(code int) {
	if h.status == 0 {
		h.status = code
	}
}

func (h *heldResponse) Write(b []byte) (int, error) {
	h.WriteHeader(http.StatusOK)
	return h.body.Write(b)
}

func (h *heldResponse) code() int {
	if h.status == 0 {
		return http.StatusOK
	}
	return h.status
}

func (h *heldResponse) sendTo(w http.ResponseWriter) {
	for k, v := range h.header {
		w.Header()[k] = v
	}
	w.WriteHeader(h.code())
	w.Write(h.body.Bytes())
}

// --- GET /api/o/{oid}/audit: the trust's log, for its whole-trust admins ---

// auditPageSize is how many rows the screen shows; the export has them all.
const auditPageSize = 500

// auditRowPatients is how many patients (and episode ids) a row gives the screen, with their
// counts. A list screen's row can touch every patient in the trust, so naming them all would make
// the page grow with the trust (S11 verification 1). The CSV names them all.
const auditRowPatients = 10

// auditAdmin answers 403 unless the caller is an admin of the whole trust (as for Staff and
// Settings). It runs before audited, so a refused read of the log writes no row.
func auditAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !here(r).TrustRole.AtLeast(role.Admin) {
			writeError(w, http.StatusForbidden, "Only the trust's admins can see the audit log.")
			return
		}
		next(w, r)
	}
}

// auditFilter is the list's and the CSV's query string.
type auditFilter struct {
	params  db.ListAuditParams
	patient string         // the Patient filter as typed
	csv     bool           // format=csv
	zone    *time.Location // the CSV's times: tz, or the deployment's
}

// parseAuditFilter reads ?user=&from=&to=&patient=&format=&tz=, or returns a plain-language
// problem. user is a staff member's id or "patient" (the patient's link); from and to are
// RFC 3339 times (the browser turns the days chosen into its own midnight), from inclusive, to not.
func (s *server) parseAuditFilter(r *http.Request) (auditFilter, string) {
	q := r.URL.Query()
	f := auditFilter{params: db.ListAuditParams{OrgID: orgID(r), MaxRows: auditPageSize + 1}}
	switch user := q.Get("user"); user {
	case "":
	case "patient":
		f.params.PatientsOnly = true
	case auditSupportWho: // S65: Preopsis support, whoever of us it was
		f.params.SupportOnly = true
	default:
		if trust, ok := strings.CutPrefix(user, auditTrustPrefix); ok {
			id, err := uuid.Parse(trust)
			if err != nil {
				return f, "Choose someone from the list."
			}
			f.params.ActorOrgID = uuid.NullUUID{UUID: id, Valid: true}
			break
		}
		id, err := uuid.Parse(user)
		if err != nil {
			return f, "Choose someone from the list."
		}
		f.params.UserID = uuid.NullUUID{UUID: id, Valid: true}
	}
	for _, t := range []struct {
		name string
		dest *pgtype.Timestamptz
	}{{"from", &f.params.FromAt}, {"to", &f.params.ToAt}} {
		if v := q.Get(t.name); v != "" {
			at, err := time.Parse(time.RFC3339Nano, v)
			if err != nil {
				return f, "Enter valid dates."
			}
			*t.dest = pgtype.Timestamptz{Time: at, Valid: true}
		}
	}
	if f.params.FromAt.Valid && f.params.ToAt.Valid && !f.params.FromAt.Time.Before(f.params.ToAt.Time) {
		return f, "The start date must be before the end date."
	}
	f.patient = strings.TrimSpace(q.Get("patient"))
	if len(f.patient) > 100 {
		return f, "The patient search is too long."
	}
	switch q.Get("format") {
	case "", "json":
	case "csv":
		f.csv = true
	default:
		return f, "Choose JSON or CSV."
	}
	// The CSV's times are in the browser's zone (tz), so they match the screen; without one, the
	// deployment's (A-20: checked at start-up). "Local" would be the server's own, which means
	// nothing to the reader.
	tz := q.Get("tz")
	if tz == "" {
		tz = s.cfg.Country.TimeZone
	}
	zone, err := time.LoadLocation(tz)
	if err != nil || tz == "Local" {
		return f, "Choose a valid time zone."
	}
	f.zone = zone
	return f, ""
}

// auditListRow is one row of the list, with the names read now.
type auditListRow struct {
	ID           int64          `json:"id"`
	At           time.Time      `json:"at"`
	Actor        string         `json:"actor"` // staff or patient
	UserID       uuid.NullUUID  `json:"userId"`
	UserName     string         `json:"userName"`   // staff of another trust: "Staff at <trust>" (S28)
	UserEmail    string         `json:"userEmail"`  // "" for staff of another trust
	ActorTrust   string         `json:"actorTrust"` // staff of another trust: its name, else ""
	HospitalID   uuid.NullUUID  `json:"hospitalId"`
	HospitalName string         `json:"hospitalName"` // "" on a trust route
	Action       string         `json:"action"`
	ActionLabel  string         `json:"actionLabel"`
	Route        string         `json:"route"`
	Status       int16          `json:"status"`
	Support      bool           `json:"support"`      // Preopsis support's own row (S65)
	Patients     []auditPatient `json:"patients"`     // on the screen, the first auditRowPatients
	PatientCount int            `json:"patientCount"` // every patient the request touched
	EpisodeIDs   []uuid.UUID    `json:"episodeIds"`   // on the screen, the first auditRowPatients
	EpisodeCount int            `json:"episodeCount"` // every episode the request touched
}

type auditPatient struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	NationalID string    `json:"nationalId"` // "" if none
}

func (s *server) listAudit(w http.ResponseWriter, r *http.Request) {
	// An export is logged as one even when its filters are refused (S11 test report 2).
	if r.URL.Query().Get("format") == "csv" {
		auditOf(r).action = "audit.export"
		if supportCannotExport(w, r) { // S65: support reads the log, never downloads it
			return
		}
	}
	f, msg := s.parseAuditFilter(r)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	ctx := r.Context()
	if f.patient != "" {
		ids, err := s.q.MatchAuditPatients(ctx, db.MatchAuditPatientsParams{OrgID: orgID(r), Query: f.patient,
			NationalID: s.cfg.Country.NationalID().Normalise(f.patient)})
		if err != nil {
			serverError(w, "match patients", err)
			return
		}
		f.params.ByPatient, f.params.PatientIds = true, ids
		// Looking up a patient's history reads their data (STF-06), so this view or export is
		// recorded against the patients found. An unfiltered view names none: it would copy every
		// name shown into the log.
		for _, id := range ids {
			auditOf(r).touched(id, uuid.Nil)
		}
	}
	if f.params.PatientIds == nil {
		f.params.PatientIds = []uuid.UUID{}
	}
	if f.csv {
		s.exportAudit(w, r, f)
		return
	}
	rows, err := s.q.ListAudit(ctx, f.params)
	if err != nil {
		serverError(w, "list audit", err)
		return
	}
	more := len(rows) > auditPageSize
	if more {
		rows = rows[:auditPageSize]
	}
	list, err := s.auditListRows(ctx, orgID(r), rows, auditRowPatients)
	if err != nil {
		serverError(w, "audit names", err)
		return
	}
	people, err := s.q.ListAuditUsers(ctx, orgID(r))
	if err != nil {
		serverError(w, "audit users", err)
		return
	}
	trusts, err := s.q.ListAuditTrusts(ctx, orgID(r))
	if err != nil {
		serverError(w, "audit trusts", err)
		return
	}
	type who struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	users := make([]who, 0, len(people)+len(trusts))
	for _, u := range people {
		users = append(users, who{ID: u.ID.String(), Name: u.Name, Email: u.Email})
	}
	for _, t := range trusts { // after the people: "Staff at Trust A", with no name or email (S28)
		users = append(users, who{ID: auditTrustPrefix + t.ID.String(), Name: staffAt(t.Name)})
	}
	// S65: one option for Preopsis support, offered only once we have looked at this trust.
	hasSupport, err := s.q.AuditHasSupport(ctx, orgID(r))
	if err != nil {
		serverError(w, "audit support", err)
		return
	}
	if hasSupport {
		users = append(users, who{ID: auditSupportWho, Name: supportLabel("")})
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": list, "more": more, "limit": auditPageSize, "users": users})
}

// auditListRows adds the patients' names, read now from the trust's records: the first perRow
// of each row's patients, or all of them when perRow is 0.
func (s *server) auditListRows(ctx context.Context, org uuid.UUID, rows []db.ListAuditRow, perRow int) ([]auditListRow, error) {
	shown := func(row db.ListAuditRow) []uuid.UUID {
		if perRow > 0 && len(row.PatientIds) > perRow {
			return row.PatientIds[:perRow]
		}
		return row.PatientIds
	}
	var all idSet
	for _, row := range rows {
		for _, id := range shown(row) {
			all.add(id)
		}
	}
	names := map[uuid.UUID]auditPatient{}
	if len(all.ids) > 0 {
		found, err := s.q.AuditPatientNames(ctx, db.AuditPatientNamesParams{OrgID: org, Ids: all.ids})
		if err != nil {
			return nil, err
		}
		for _, p := range found {
			names[p.ID] = auditPatient{ID: p.ID, Name: p.FirstName + " " + p.LastName, NationalID: p.NationalID}
		}
	}
	out := make([]auditListRow, 0, len(rows))
	for _, row := range rows {
		l := auditListRow{
			ID: row.ID, At: row.At, Actor: row.Actor, UserID: row.UserID, HospitalID: row.HospitalID,
			Action: row.Action, ActionLabel: auditActions[row.Action], Route: row.Route, Status: row.Status,
			Support:  row.Support,
			Patients: []auditPatient{}, PatientCount: len(row.PatientIds),
			EpisodeIDs: row.EpisodeIds, EpisodeCount: len(row.EpisodeIds),
		}
		if perRow > 0 && len(l.EpisodeIDs) > perRow {
			l.EpisodeIDs = l.EpisodeIDs[:perRow]
		}
		if l.ActionLabel == "" {
			l.ActionLabel = row.Action
		}
		if row.TemplateName != nil {
			l.ActionLabel = printedLabel(*row.TemplateName)
		}
		if row.UserName != nil {
			l.UserName, l.UserEmail = *row.UserName, *row.UserEmail
		}
		if row.Support { // S65: who, and that it was us, in the one column the CSV has too
			l.UserName = supportLabel(l.UserName)
			if did, ok := supportActions[row.Action]; ok {
				l.ActionLabel = did
			}
		}
		if row.ActorOrgName != nil {
			l.ActorTrust, l.UserName = *row.ActorOrgName, staffAt(*row.ActorOrgName)
		}
		if row.HospitalName != nil {
			l.HospitalName = *row.HospitalName
		}
		for _, id := range shown(row) {
			p, ok := names[id]
			if !ok {
				p = auditPatient{ID: id, Name: "(record not found)"}
			}
			l.Patients = append(l.Patients, p)
		}
		out = append(out, l)
	}
	return out, nil
}

// --- The export (NFR-07) ---
//
// Go writes the CSV to the private file storage and answers with a link that downloads it as an
// attachment and stops working after five minutes, exactly as a file's Download does (S50).
// Until S64 the whole file was built in memory and returned: a Lambda can't answer more than 6 MB,
// so a real trust's export ended as a 500 on QA (found 22 Dec; the log said status 413, then the
// function restarted).
//
// The rows are read a page at a time (ListAudit's after_at/after_id) and written as they come,
// into a temporary file, so neither the API nor the Lambda ever holds the whole log. The export's
// own key prefix keeps it away from the episodes' files (storage.ExportPrefix), and it is removed
// after a day: a lifecycle rule on S3 (infra/files_stack.py), the daily housekeeping job for a
// local store. It holds patients' names, so it is never kept longer.

// auditExportPage is how many rows one read of the log takes.
const auditExportPage = 2000

// auditExportMax is the largest file one request makes: 400 MB, under a Lambda's 512 MB /tmp and
// far above any real trust's whole log (the figures are in audit_test.go). Past it the caller is
// asked to narrow the filters, rather than the request timing out at API Gateway's 30 seconds or
// the disk filling up. Nothing is written to storage.
const auditExportMax int64 = 400 << 20

// exportTooLarge: the file has passed what one request can make.
func exportTooLarge(size int64) bool { return size > auditExportMax }

// exportNarrowFilters is what a caller is told then. It names the filters the screen has.
const exportNarrowFilters = "This export is too large to make in one go. Narrow the dates, the person or the patient and try again."

// exportAudit writes the filtered rows to storage and answers with the link.
func (s *server) exportAudit(w http.ResponseWriter, r *http.Request, f auditFilter) {
	ctx := r.Context()
	tmp, err := os.CreateTemp("", "audit-export-*.csv")
	if err != nil {
		serverError(w, "audit export file", err)
		return
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	cw := csv.NewWriter(tmp)
	cw.Write(auditCSVHeader)
	f.params.MaxRows = auditExportPage
	rows := 0
	for {
		page, err := s.q.ListAudit(ctx, f.params)
		if err != nil {
			serverError(w, "list audit", err)
			return
		}
		if len(page) == 0 {
			break
		}
		list, err := s.auditListRows(ctx, orgID(r), page, 0) // 0: every patient named
		if err != nil {
			serverError(w, "audit names", err)
			return
		}
		for _, row := range list {
			writeAuditCSVRow(cw, row, f.zone)
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			serverError(w, "audit csv", err)
			return
		}
		rows += len(page)
		if size, err := tmp.Seek(0, io.SeekCurrent); err != nil {
			serverError(w, "audit export file", err)
			return
		} else if exportTooLarge(size) {
			writeError(w, http.StatusUnprocessableEntity, exportNarrowFilters)
			return
		}
		if len(page) < auditExportPage {
			break
		}
		last := page[len(page)-1]
		f.params.AfterAt = pgtype.Timestamptz{Time: last.At, Valid: true}
		f.params.AfterID = &last.ID
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		serverError(w, "audit csv", err)
		return
	}
	size, err := tmp.Seek(0, io.SeekCurrent)
	if err == nil {
		_, err = tmp.Seek(0, io.SeekStart)
	}
	if err != nil {
		serverError(w, "audit export file", err)
		return
	}
	name := fmt.Sprintf("audit-%s.csv", s.clock.Now().In(f.zone).Format("2006-01-02-150405"))
	key := storage.ExportKey(orgID(r), uuid.New())
	if err := s.storage.Put(ctx, key, auditCSVType, size, tmp); err != nil {
		serverError(w, "audit export", err)
		return
	}
	link, err := s.storage.SignDownload(ctx, key, name, storage.ExportLife)
	if err != nil {
		serverError(w, "audit export link", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"url": link, "name": name, "rows": rows, "bytes": size,
		"expiresInSeconds": int(storage.ExportLife / time.Second)})
}

const auditCSVType = "text/csv; charset=utf-8"

var auditCSVHeader = []string{"Time", "Who", "Email", "Action", "Hospital", "Patients", "Patient record IDs",
	"Episode IDs", "Route", "Result"}

// writeAuditCSVRow writes one row of the log, times in zone.
func writeAuditCSVRow(cw *csv.Writer, row auditListRow, zone *time.Location) {
	who := row.UserName
	if row.Actor == "patient" {
		who = "Patient (their link)"
	}
	var names, pids, eids []string
	for _, p := range row.Patients {
		names = append(names, p.Name)
		pids = append(pids, p.ID.String())
	}
	for _, id := range row.EpisodeIDs {
		eids = append(eids, id.String())
	}
	// A list of hundreds of episodes doesn't fit one spreadsheet cell (S49a): the request's
	// ids go across as many rows as they need, the same request on each, "part 1 of N".
	pParts, eParts := cellParts(names, pids), cellParts(eids)
	parts := max(len(pParts), len(eParts), 1)
	for n := range parts {
		action := row.ActionLabel
		if parts > 1 {
			action = fmt.Sprintf("%s (part %d of %d)", action, n+1, parts)
		}
		var pn, pi, ei []string
		if n < len(pParts) {
			pn, pi = names[pParts[n][0]:pParts[n][1]], pids[pParts[n][0]:pParts[n][1]]
		}
		if n < len(eParts) {
			ei = eids[eParts[n][0]:eParts[n][1]]
		}
		cw.Write(csvSafe(
			row.At.In(zone).Format(time.RFC3339), who, row.UserEmail, action, row.HospitalName,
			strings.Join(pn, "; "), strings.Join(pi, "; "), strings.Join(ei, "; "), row.Route, strconv.Itoa(int(row.Status)),
		))
	}
}

// csvCellMax is the most characters (UTF-16 units) a spreadsheet cell holds (Excel's limit; LibreOffice's is
// larger). One less is used, for the apostrophe csvSafe may add.
const csvCellMax = 32767

// cellLen is a cell's length as a spreadsheet counts it: UTF-16 units, so a character outside the
// Basic Multilingual Plane (an emoji, some CJK) is two (S49a verification 1, finding 3).
func cellLen(s string) int {
	n := 0
	for _, r := range s {
		n += max(utf16.RuneLen(r), 1)
	}
	return n
}

// cellParts splits a row's list (one or more columns of the same length, side by side: the
// patients' names and their ids) into runs, [from, to), whose cells joined with "; " each fit in
// a spreadsheet cell. An empty list has no runs.
func cellParts(columns ...[]string) [][2]int {
	if len(columns) == 0 {
		return nil
	}
	var parts [][2]int
	from, lens := 0, make([]int, len(columns))
	for i := range columns[0] {
		fits := true
		for c, col := range columns {
			if lens[c] > 0 && lens[c]+2+cellLen(col[i]) > csvCellMax-1 {
				fits = false
			}
		}
		if !fits {
			parts = append(parts, [2]int{from, i})
			from = i
			clear(lens)
		}
		for c, col := range columns {
			if i > from {
				lens[c] += 2 // "; "
			}
			lens[c] += cellLen(col[i])
		}
	}
	if len(columns[0]) > from {
		parts = append(parts, [2]int{from, len(columns[0])})
	}
	return parts
}

// plainNumber is a cell that is only a number, minus sign and all: "-6.0", "-6", "48". A
// spreadsheet reads it as the number it is, never as a formula.
var plainNumber = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

// csvSafe defuses cells a spreadsheet would run as a formula (CSV injection): a cell starting
// with = + - @ (or a tab or carriage return) gets a leading apostrophe. Names and emails come
// from people, so they can't be trusted. A plain negative number is left alone (S59 test report 1,
// F-2): the PROMs report's average change is negative on every row a reader will want to total or
// chart, and an apostrophe makes a spreadsheet hold the whole column as text.
func csvSafe(cells ...string) []string {
	for i, c := range cells {
		if c != "" && strings.ContainsRune("=+-@\t\r", rune(c[0])) && !plainNumber.MatchString(c) {
			cells[i] = "'" + c
		}
	}
	return cells
}
