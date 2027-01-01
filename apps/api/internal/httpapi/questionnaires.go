package httpapi

import (
	"errors"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/asarules"
	"github.com/rlamba89/poised/apps/api/internal/chapter"
	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/evaluate"
	"github.com/rlamba89/poised/apps/api/internal/keys"
	"github.com/rlamba89/poised/apps/api/internal/role"
)

const pageSize = 20

// listQuestionnaires is FRM-01: the questionnaires this hospital uses (its trust's and its own), searchable by name
// and description, newest change first, 20 per page.
func (s *server) listQuestionnaires(w http.ResponseWriter, r *http.Request) {
	page := pageNumber(r.URL.Query().Get("page"))
	rows, err := s.q.ListQuestionnaires(r.Context(), db.ListQuestionnairesParams{
		OrgID:      orgID(r),
		HospitalID: hospitalID(r),
		Search:     strings.TrimSpace(r.URL.Query().Get("q")),
		PageSize:   pageSize,
		PageOffset: int32((page - 1) * pageSize),
	})
	if err != nil {
		serverError(w, "list questionnaires", err)
		return
	}
	var total int64
	if len(rows) > 0 {
		total = rows[0].Total
	}
	// New check-in (S56): for those who may create the trust's questionnaires, while PROMs are on for
	// the trust or one of its hospitals.
	newCheckIn := false
	if canChange(r, uuid.NullUUID{}, role.SuperClinician) {
		if newCheckIn, err = s.promsOnInTrust(r.Context(), orgID(r)); err != nil {
			serverError(w, "proms on", err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": rows, "total": total, "page": page, "pageSize": pageSize, "newCheckIn": newCheckIn})
}

// pageNumber reads ?page=. Anything that isn't a page number is page 1, and a huge one is
// capped so the row offset, (page-1)*pageSize, fits the query's int32.
func pageNumber(s string) int {
	page, _ := strconv.Atoi(s)
	return min(max(page, 1), math.MaxInt32/pageSize)
}

type questionnaireInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Kind        string `json:"kind"` // "" or "hq": an HQ; "checkin": a recovery check-in (S56)
}

// validate trims the fields and returns a plain-language problem, or "".
func (in *questionnaireInput) validate() string {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	switch {
	case in.Kind != "" && in.Kind != "hq" && in.Kind != "checkin":
		return "Choose a health questionnaire or a check-in."
	case in.Name == "":
		return "Enter a name for the questionnaire."
	case in.Description == "":
		return "Enter a description for the questionnaire."
	}
	return ""
}

// noCheckIns refuses a new check-in while PROMs are off for the whole trust (S56).
const noCheckIns = "PROMs aren't switched on for this trust, so it can't have check-ins. Ask Preopsis's platform admin."

const draftNameTaken = "A draft questionnaire with this name already exists."

// contentRole refuses a change to a questionnaire. The trust's shared ones need a whole-trust
// super clinician or admin; a hospital's own ones, one at that hospital (S08 answers, 5).
const contentRole = "Only super clinicians and admins of the whole trust can change the trust's questionnaires."

// createQuestionnaire is FRM-04: a questionnaire and its draft version 1, for every hospital of
// the trust. Two drafts in one trust can't share a name.
func (s *server) createQuestionnaire(w http.ResponseWriter, r *http.Request) {
	if !canChange(r, uuid.NullUUID{}, role.SuperClinician) { // a new questionnaire is the trust's
		writeError(w, http.StatusForbidden, contentRole)
		return
	}
	var in questionnaireInput
	if !readJSON(w, r, 16<<10, &in) {
		return
	}
	if msg := in.validate(); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	ctx, oid, uid := r.Context(), orgID(r), currentUser(r).ID
	checkIn := in.Kind == "checkin"
	rules := asarules.Defaults()
	if checkIn {
		on, err := s.promsOnInTrust(ctx, oid)
		if err != nil {
			serverError(w, "proms on", err)
			return
		}
		if !on {
			writeError(w, http.StatusForbidden, noCheckIns)
			return
		}
		rules = nil // a check-in has no ASA rules
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		serverError(w, "begin", err)
		return
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)
	if err := q.LockOrgQuestionnaires(ctx, oid); err != nil {
		serverError(w, "lock", err)
		return
	}
	taken, err := q.DraftNameExists(ctx, db.DraftNameExistsParams{OrgID: oid, Name: in.Name, ExcludeID: uuid.Nil})
	if err != nil {
		serverError(w, "check name", err)
		return
	}
	if taken {
		writeError(w, http.StatusConflict, draftNameTaken)
		return
	}
	id, err := q.CreateQuestionnaire(ctx, db.CreateQuestionnaireParams{OrgID: oid, Name: in.Name, Description: in.Description, CreatedBy: uid, Checkin: checkIn})
	if err != nil {
		serverError(w, "create questionnaire", err)
		return
	}
	if _, err := q.CreateVersion(ctx, db.CreateVersionParams{QuestionnaireID: id, VersionNo: 1, UpdatedBy: uid, Rules: rules}); err != nil {
		serverError(w, "create version", err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		serverError(w, "commit", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
}

// loadQuestionnaire fetches {qid} among the questionnaires this hospital uses, answering 404 itself.
func (s *server) loadQuestionnaire(w http.ResponseWriter, r *http.Request) (db.GetQuestionnaireRow, bool) {
	qid, ok := pathID(w, r, "qid", "Questionnaire not found.")
	if !ok {
		return db.GetQuestionnaireRow{}, false
	}
	row, err := s.q.GetQuestionnaire(r.Context(), db.GetQuestionnaireParams{ID: qid, OrgID: orgID(r), HospitalID: hospitalID(r)})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Questionnaire not found.")
		return row, false
	}
	if err != nil {
		serverError(w, "get questionnaire", err)
		return row, false
	}
	return row, true
}

func (s *server) getQuestionnaire(w http.ResponseWriter, r *http.Request) {
	row, ok := s.loadQuestionnaire(w, r)
	if !ok {
		return
	}
	chapters, err := s.q.ListChapters(r.Context(), row.VersionID)
	if err != nil {
		serverError(w, "list chapters", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"questionnaire": row, "chapters": chapters})
}

// deleteQuestionnaire is FRM-06: drafts only, by their creator or an admin.
func (s *server) deleteQuestionnaire(w http.ResponseWriter, r *http.Request) {
	row, ok := s.loadQuestionnaire(w, r)
	if !ok {
		return
	}
	mine := row.CreatedBy == currentUser(r).ID && canChange(r, row.HospitalID, role.SuperClinician)
	if !mine && !canChange(r, row.HospitalID, role.Admin) {
		writeError(w, http.StatusForbidden, "Only the person who created this questionnaire or an admin of the whole trust can delete it.")
		return
	}
	published, err := s.q.HasNonDraftVersion(r.Context(), row.ID)
	if err != nil {
		serverError(w, "check versions", err)
		return
	}
	if published {
		writeError(w, http.StatusConflict, "Only drafts can be deleted. Published versions can be retired instead.")
		return
	}
	if err := s.q.DeleteQuestionnaire(r.Context(), db.DeleteQuestionnaireParams{ID: row.ID, OrgID: row.OrgID}); err != nil {
		serverError(w, "delete questionnaire", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// publishQuestionnaire publishes the latest version, which must be a draft (LCY-01). There is
// no sign-off yet (SGN comes later). The browser has already checked logic problems and test
// cases (plan 2.1). `versionId` is the version it checked, so a newer one isn't published by mistake.
// Go checks the question keys itself (S23): a key used twice in the HQ, or a published keyed
// question's options changed, is a 422 with the list of problems.
func (s *server) publishQuestionnaire(w http.ResponseWriter, r *http.Request) {
	row, ok := s.loadQuestionnaire(w, r)
	if !ok {
		return
	}
	if !canChange(r, row.HospitalID, role.SuperClinician) {
		writeError(w, http.StatusForbidden, contentRole)
		return
	}
	var in struct {
		VersionID uuid.UUID `json:"versionId"`
	}
	if !readJSON(w, r, 1<<10, &in) {
		return
	}
	if in.VersionID != row.VersionID || row.Status != "draft" {
		writeError(w, http.StatusConflict, "This version has changed since you opened it. Reload and try again.")
		return
	}
	ctx := r.Context()
	// One publish at a time in a trust, so two HQs can't each pass the key checks against the other's old options.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		serverError(w, "begin", err)
		return
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)
	if err := q.LockOrgQuestionnaires(ctx, row.OrgID); err != nil {
		serverError(w, "lock", err)
		return
	}
	// What's checked is what's published (S44a): the version, its rules and its Question Sets are
	// read again under the version's lock, which rules and Question Set saves wait for.
	version, err := q.LockVersionForPublish(ctx, row.VersionID)
	if err != nil {
		serverError(w, "lock version", err)
		return
	}
	if version.Status != "draft" {
		writeError(w, http.StatusConflict, "This version has changed since you opened it. Reload and try again.")
		return
	}
	rows, err := q.ListVersionContents(ctx, row.VersionID)
	if err != nil {
		serverError(w, "list contents", err)
		return
	}
	if len(rows) == 0 {
		writeError(w, http.StatusBadRequest, "Add at least one Question Set before publishing.")
		return
	}
	draft, err := versionQuestions(rows)
	if err != nil {
		serverError(w, "walk questionnaire", err)
		return
	}
	versions, err := s.trustVersions(ctx, q, row.OrgID)
	if err != nil {
		serverError(w, "walk trust questionnaires", err)
		return
	}
	// The browser's publish checks, run by the evaluate service (S41): logic, summaries, videos, test
	// cases and the rules with their whole-HQ test cases. Nothing is published unchecked.
	sets := make([]evaluate.PublishSet, len(rows))
	for i, c := range rows {
		sets[i] = evaluate.PublishSet{Name: c.Name, Audience: c.Audience, Content: c.Content}
	}
	found, err := s.eval.PublishProblems(ctx, evaluate.PublishInput{Sets: sets, Rules: version.Rules})
	if err != nil {
		log.Printf("%s publish checks, version %s: %v", evaluate.FailedMarker, row.VersionID, err)
		writeError(w, http.StatusServiceUnavailable, "The checks couldn't run. Try again in a minute.")
		return
	}
	problems := make([]keys.Problem, 0, len(found))
	for _, p := range found {
		problems = append(problems, keys.Problem{Set: p.Set, Message: p.Message})
	}
	if row.Checkin { // a recovery check-in is for patients only (S56)
		for _, c := range rows {
			for _, msg := range chapter.CheckInProblems(c.Audience, c.Content) {
				problems = append(problems, keys.Problem{Set: c.Name, Message: msg})
			}
		}
	}
	if problems = append(problems, keyProblems(draft, versions)...); len(problems) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
			"error":    "This version can't be published until these problems are fixed.",
			"problems": problems,
		})
		return
	}
	// The version is stamped with the clinical logic number this build works results out with (S66):
	// it keeps that logic until the trust publishes again, so a later release of ours can't quietly
	// change what this HQ gives.
	n, err := q.PublishVersion(ctx, db.PublishVersionParams{VersionID: row.VersionID, Logic: int32(s.logic()), UpdatedBy: currentUser(r).ID})
	if err != nil {
		serverError(w, "publish", err)
		return
	}
	if n == 0 {
		writeError(w, http.StatusConflict, "This version has changed since you opened it. Reload and try again.")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		serverError(w, "commit", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// createVersion starts a new draft from the latest published version (LCY-06/07). Its chapters
// are copied unchanged, so stable IDs and test cases carry over; so are its ASA rules, or the
// platform's defaults when it had none (S40 answers 1).
func (s *server) createVersion(w http.ResponseWriter, r *http.Request) {
	row, ok := s.loadQuestionnaire(w, r)
	if !ok {
		return
	}
	if !canChange(r, row.HospitalID, role.SuperClinician) {
		writeError(w, http.StatusForbidden, contentRole)
		return
	}
	if row.Status == "draft" {
		writeError(w, http.StatusConflict, "This questionnaire already has a draft.")
		return
	}
	ctx := r.Context()
	taken, err := s.q.DraftNameExists(ctx, db.DraftNameExistsParams{OrgID: row.OrgID, Name: row.Name, ExcludeID: row.ID})
	if err != nil {
		serverError(w, "check name", err)
		return
	}
	if taken {
		writeError(w, http.StatusConflict, draftNameTaken)
		return
	}
	defaults := asarules.Defaults()
	if row.Checkin {
		defaults = nil // a check-in has no ASA rules (S56)
	}
	id, err := s.q.CreateNextVersion(ctx, db.CreateNextVersionParams{FromVersionID: row.VersionID, UpdatedBy: currentUser(r).ID, DefaultRules: defaults})
	if err != nil {
		serverError(w, "create version", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
}
