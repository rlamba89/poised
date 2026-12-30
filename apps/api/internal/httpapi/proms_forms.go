package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rlamba89/poised/apps/api/internal/chapter"
	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/evaluate"
	"github.com/rlamba89/poised/apps/api/internal/logic"
	"github.com/rlamba89/poised/apps/api/internal/pathway"
	"github.com/rlamba89/poised/apps/api/internal/prefill"
	"github.com/rlamba89/poised/apps/api/internal/proms"
	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// A baseline PROMs form filled in (plan C9, session S57; PRM-02, PRM-08). It's filled in through
// the HQ's own routes and handlers, with {pfid} naming the form: /api/p/episodes/{eid}/proms/{pfid}
// for the patient, …/episodes/{eid}/patient-form/proms/{pfid} for staff on their behalf (S57
// answers 6). Only the send differs: no status move; its result is worked out by the evaluate
// service and stored (form_outputs), and a General notes line says who sent it.
//
// The hospital must still be allowed the instrument (proms.Allowed, PRM-08): 403 otherwise, as
// when PROMs are switched off there.
//
// Asked with the HQ (S57 answers 4, episodes.proms_with_hq): the HQ's GET lists its open PROMs
// forms (hqProms), and the HQ's Send sends each one started; one not started stays open, never
// holding up the episode (answers 5).
//
// Pre-fill (PRM-02): a set with no answers yet takes what this episode's HQ answered, by key and
// then by exact wording (internal/prefill), on each open while the form is open: so asked with the
// HQ, a baseline opened after the HQ's sets were answered gets them.

const (
	promsFormNotFound = "Questionnaire not found."
	promsFormOff      = "This questionnaire isn't used at this hospital any more."
)

// promsAllowedHere answers 403 itself unless the form's hospital may use its instrument now.
func (s *server) promsAllowedHere(ctx context.Context, w http.ResponseWriter, f form) bool {
	v, err := s.hospitalSettings(ctx, f.OrgID, f.HospitalID)
	if err != nil {
		serverError(w, "settings", err)
		return false
	}
	if f.Proms == nil || !proms.AllowedKey(v, *f.Proms) {
		writeError(w, http.StatusForbidden, promsFormOff)
		return false
	}
	return true
}

// promsTimeWords is a form's time point in words for the General notes: "before the operation" for
// a baseline (S57's own words, which its notes have always used), else the step's own words —
// "14 days before the operation", "180 days after discharge" (S60: every anchor said "after
// discharge" before, so a questionnaire asked a fortnight before the operation was written up as
// one asked a fortnight after the discharge).
func promsTimeWords(at string, days *int32) string {
	if at == pathway.Baseline || days == nil {
		return "before the operation"
	}
	return pathway.TimeWords(at, int(*days))
}

// promsFormName is what the form's own page and its thank-you call it: a PROMs form in the plain
// words the patient knows (S67), the HQ and a check-in by their own name.
func promsFormName(f form) string {
	if f.Proms == nil {
		return f.QuestionnaireName
	}
	return proms.PatientName(*f.Proms, f.QuestionnaireName)
}

// lastAnswerDay is the last day a follow-up can be answered, as the hospital's own date: its
// window closes at the start of the next day there, so the day before it is the last. "" for a
// form with no window (a baseline). The patient is told this day, and a browser in another time
// zone would read the closing moment as a different date (verification 1, finding 5).
func lastAnswerDay(closes pgtype.Timestamptz, zone *time.Location) string {
	if !closes.Valid {
		return ""
	}
	return closes.Time.In(zone).AddDate(0, 0, -1).Format(time.DateOnly)
}

// prefillProms fills the PROMs form's sets that have no patient answers yet from this episode's HQ
// (the patient's answers there, sent or not), and fills an untouched pre-filled one again, so it
// follows the HQ's answers (Rahul, 30 Nov). Nothing typed is ever overwritten: the queries add a row
// only if the set has none, and change one only while it isn't started.
func (s *server) prefillProms(ctx context.Context, q db.Querier, f form, formID uuid.UUID, chapters []prefill.Chapter) error {
	saved, err := q.ListEpisodeAnswers(ctx, formID)
	if err != nil {
		return err
	}
	fill := map[string]bool{}
	for _, c := range chapters {
		fill[c.ID] = c.Audience == "patient"
	}
	untouched := map[string]bool{} // pre-filled, and not started: filled again
	for _, a := range saved {
		if a.Actor != "patient" {
			continue
		}
		if a.Started {
			delete(fill, a.ChapterID.String())
		} else if fill[a.ChapterID.String()] {
			untouched[a.ChapterID.String()] = true
		}
	}
	for id, ok := range fill {
		if !ok {
			delete(fill, id)
		}
	}
	if len(fill) == 0 {
		return nil
	}
	hqChapters, err := q.ListVersionChapters(ctx, f.HqVersionID)
	if err != nil {
		return err
	}
	hqSaved, err := q.ListEpisodeAnswers(ctx, f.HqFormID)
	if err != nil {
		return err
	}
	answered := f.HqSubmittedAt.Time
	if !f.HqSubmittedAt.Valid {
		answered = s.clock.Now()
	}
	src := prefill.Source{FormID: f.HqFormID.String(), SubmittedAt: answered, Questionnaire: f.HqName,
		Patient: map[string]json.RawMessage{}, Clinician: map[string]json.RawMessage{}}
	for _, c := range hqChapters {
		src.Chapters = append(src.Chapters, prefill.Chapter{ID: c.ID.String(), Audience: c.Audience, Content: c.Content})
	}
	for _, a := range hqSaved {
		if a.Actor == "patient" {
			src.Patient[a.ChapterID.String()] = a.Data
		}
	}
	if len(src.Patient) == 0 {
		return nil
	}
	filled, err := prefill.Fill(chapters, fill, []prefill.Source{src}, nil)
	if err != nil {
		return err
	}
	for cid := range untouched {
		if _, ok := filled[cid]; !ok {
			if err := q.ClearUntouchedPromsPrefill(ctx, db.ClearUntouchedPromsPrefillParams{FormID: formID, ChapterID: uuid.MustParse(cid)}); err != nil {
				return err
			}
		}
	}
	for cid, got := range filled {
		data, err := json.Marshal(got.Data)
		if err != nil {
			return err
		}
		meta, err := json.Marshal(got.Prefill)
		if err != nil {
			return err
		}
		if untouched[cid] {
			if err := q.RefillPromsAnswers(ctx, db.RefillPromsAnswersParams{FormID: formID, ChapterID: uuid.MustParse(cid), Data: data, Prefill: meta}); err != nil {
				return err
			}
			continue
		}
		if _, err := q.PrefillPatientAnswers(ctx, db.PrefillPatientAnswersParams{FormID: formID, ChapterID: uuid.MustParse(cid), Data: data, Prefill: meta}); err != nil {
			return err
		}
	}
	return nil
}

// hqPromsForm is one PROMs form asked with the HQ, as the HQ's form shows it: as one of its
// sections, after the HQ's own, saved and sent on the form's own routes (…/proms/{formId}/…).
type hqPromsForm struct {
	FormID     uuid.UUID       `json:"formId"`
	Instrument string          `json:"instrument"`
	Name       string          `json:"name"`
	Chapter    patientChapter  `json:"chapter"`
	Answers    json.RawMessage `json:"answers"`
	Revision   int32           `json:"revision"`
	Prefill    *setPrefill     `json:"prefill"`
}

// askedWithHq reports whether a PROMs form belongs with the HQ: a baseline still open. A
// follow-up after discharge (S58) is never part of the HQ: it's asked months later, on its own.
func askedWithHq(r db.ListEpisodePromsFormsRow) bool {
	return r.Status == proms.FormOpen && r.PromsAt == pathway.Baseline
}

// hqProms are the HQ's PROMs sections: its episode's open PROMs forms the hospital may use, while
// they're asked with the HQ and it isn't sent; each pre-filled from the HQ first.
func (s *server) hqProms(ctx context.Context, f form) ([]hqPromsForm, error) {
	out := []hqPromsForm{}
	if !f.PromsWithHq || f.PatientSubmittedAt.Valid {
		return out, nil
	}
	v, err := s.hospitalSettings(ctx, f.OrgID, f.HospitalID)
	if err != nil {
		return nil, err
	}
	rows, err := s.q.ListEpisodePromsForms(ctx, f.ID)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if !askedWithHq(r) || !proms.AllowedKey(v, r.Proms) {
			continue
		}
		if !r.Started { // no answers yet, or only pre-filled: the HQ's may fill some in, or have changed
			if err := s.prefillProms(ctx, s.q, f, r.ID, []prefill.Chapter{{ID: r.ChapterID.String(), Audience: "patient", Content: r.Content}}); err != nil {
				return nil, err
			}
		}
	}
	if rows, err = s.q.ListEpisodePromsForms(ctx, f.ID); err != nil {
		return nil, err
	}
	for _, r := range rows {
		if !askedWithHq(r) || !proms.AllowedKey(v, r.Proms) {
			continue
		}
		content, _, err := chapter.ForPatient(r.Content)
		if err != nil {
			return nil, err
		}
		item := hqPromsForm{FormID: r.ID, Instrument: r.Proms, Name: proms.PatientName(r.Proms, r.Name), Revision: r.Revision, Answers: r.Answers,
			Chapter: patientChapter{ID: r.ChapterID, Name: proms.PatientName(r.Proms, r.ChapterName), Content: content}}
		if item.Answers == nil {
			item.Answers = json.RawMessage("{}")
		}
		if len(r.Prefill) > 0 && string(r.Prefill) != "{}" {
			p := setPrefill{Answers: r.Prefill, Choice: r.PrefillChoice}
			if r.PrefillChoiceAt.Valid {
				p.ChoiceAt = &r.PrefillChoiceAt.Time
			}
			item.Prefill = &p
		}
		out = append(out, item)
	}
	return out, nil
}

// submitProms sends a PROMs form on its own: frozen, its result stored, and a General notes line.
func (s *server) submitProms(w http.ResponseWriter, r *http.Request, f form) {
	ctx := r.Context()
	var note string
	ok := s.inTx(w, r, func(q *db.Queries) bool {
		var err error
		note, err = s.sendProms(ctx, q, f, f.FormID, *f.Proms, f.QuestionnaireName, deref(f.PromsAt), f.PromsDays)
		if err == errAlreadySent {
			writeError(w, http.StatusConflict, "These answers have already been sent.")
			return false
		}
		if err != nil {
			serverError(w, "send PROMs", err)
			return false
		}
		return true
	})
	if !ok {
		return
	}
	s.event(r, f.ID, note, f.enteredBy)
	w.WriteHeader(http.StatusNoContent)
}

var errAlreadySent = fmt.Errorf("already sent")

// sendProms sends one PROMs form in the transaction q: frozen, with its result from the evaluate
// service (or the error, if it couldn't be worked out: the send still goes through, and the PROMs
// panel says so), and, for a follow-up much worse than the patient's baseline, the review task
// (S59, promsReviewTask). It returns the General notes line to write once it's saved; the task has
// its own automatic line, written here.
//
// f names the episode and its place (any PROMs form of the episode will do: the thresholds are the
// trust's and the review team is the hospital's).
func (s *server) sendProms(ctx context.Context, q *db.Queries, f form, formID uuid.UUID, instrument, name, at string, days *int32) (string, error) {
	enteredBy := f.enteredBy
	n, err := q.SubmitPromsForm(ctx, db.SubmitPromsFormParams{FormID: formID, SubmittedBy: uuid.NullUUID{UUID: enteredBy, Valid: enteredBy != uuid.Nil}})
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "", errAlreadySent
	}
	raw, err := q.PromsFormAnswers(ctx, formID)
	if err != nil {
		return "", err
	}
	answers := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &answers); err != nil {
		return "", err
	}
	res, err := s.eval.Proms(ctx, evaluate.PromsInput{FormID: formID, Instrument: instrument, Answers: answers,
		ValueSet: s.cfg.Country.Eq5d5lValueSet, Logic: logic.Of(int(f.VersionLogic))})
	var result json.RawMessage
	if err != nil {
		log.Printf("%s form %s: %v", evaluate.FailedMarker, formID, err)
		msg := err.Error()
		err = q.AddFormOutput(ctx, db.AddFormOutputParams{FormID: formID, Error: &msg})
	} else {
		result = res.Result
		stored := int32(logic.Of(res.Logic)) // never 0: a service from before S66 answers no number
		err = q.AddFormOutput(ctx, db.AddFormOutputParams{FormID: formID, Result: res.Result, EvaluatorVersion: &res.Evaluator, Logic: &stored})
	}
	if err != nil {
		return "", err
	}
	if err := s.promsReviewTask(ctx, q, f, formID, instrument, at, result); err != nil {
		return "", err
	}
	who := "by the patient"
	if enteredBy != uuid.Nil {
		who = "on the patient's behalf"
	}
	return fmt.Sprintf("%s (%s) completed %s", name, promsTimeWords(at, days), who), nil
}

// sendStartedProms is the HQ's Send asking its PROMs with it (S57 answers 4 and 5): each open
// PROMs form the patient (or staff for them) started is sent too, in the HQ's transaction; one not
// started stays open, to be filled in on its own. It returns the General notes lines.
func (s *server) sendStartedProms(ctx context.Context, q *db.Queries, f form) ([]string, error) {
	if !f.PromsWithHq {
		return nil, nil
	}
	v, err := settingsIn(ctx, q, f.OrgID, f.HospitalID)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListEpisodePromsForms(ctx, f.ID)
	if err != nil {
		return nil, err
	}
	var notes []string
	sent := map[uuid.UUID]bool{}
	for _, r := range rows {
		if !askedWithHq(r) || !r.Started || sent[r.ID] || !proms.AllowedKey(v, r.Proms) {
			continue
		}
		sent[r.ID] = true
		note, err := s.sendProms(ctx, q, f, r.ID, r.Proms, r.Name, r.PromsAt, r.PromsDays)
		if err == errAlreadySent {
			continue // sent on its own since the list was read (e.g. by staff): that send has its result and note
		}
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	return notes, nil
}

// promsReviewTask adds the review task a follow-up much worse than the patient's baseline needs
// (S59, PRM-05, answers 1 and 2), in the send's transaction, as S43's rule actions are: one task
// for the hospital's review team, naming the form so it can never be made twice, with an automatic
// General notes line.
//
// Nothing happens for a baseline, for a trust's own check-in (no measure, so no baseline to compare
// with), when the evaluate service couldn't work the score out, when the score is Incomplete, or
// when the patient never completed a baseline for the instrument (question 3: the score is shown,
// nothing is worked out and nothing is asked for).
func (s *server) promsReviewTask(ctx context.Context, q *db.Queries, f form, formID uuid.UUID, instrument, at string, result json.RawMessage) error {
	if !pathway.Scheduled(at) {
		return nil
	}
	value, ok := proms.Value(instrument, result)
	if !ok {
		return nil
	}
	raw, err := q.PromsBaselineResult(ctx, db.PromsBaselineResultParams{EpisodeID: f.ID, Proms: &instrument})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // no baseline: nothing to compare with
	}
	if err != nil {
		return err
	}
	baseline, ok := proms.Value(instrument, raw)
	if !ok {
		return nil // the baseline's score is Incomplete, or it has no index: as no baseline
	}
	v, err := settingsIn(ctx, q, f.OrgID, f.HospitalID)
	if err != nil {
		return err
	}
	title, what := proms.Review(instrument, &baseline, &value, proms.Thresholds(v)[instrument])
	if title == "" {
		return nil
	}
	team := proms.ReviewTeam(v)
	n, err := q.CreatePromsReviewTask(ctx, db.CreatePromsReviewTaskParams{EpisodeID: f.ID, Title: title, Team: team, FormID: uuid.NullUUID{UUID: formID, Valid: true}})
	if err != nil || n == 0 {
		return err
	}
	return q.AddAutomaticEpisodeEventNow(ctx, db.AddAutomaticEpisodeEventNowParams{EpisodeID: f.ID, Text: proms.ReviewNote(what, team)})
}

// promsFormView is one PROMs form on the episode's PROMs panel.
type promsFormView struct {
	ID              uuid.UUID       `json:"id"`
	Instrument      string          `json:"instrument"`
	Name            string          `json:"name"`
	At              string          `json:"at"`
	Days            *int32          `json:"days"`
	State           string          `json:"state"` // not_due, not_started, started, completed, missed, opted_out, closed
	SubmittedAt     *time.Time      `json:"submittedAt"`
	SubmittedByName *string         `json:"submittedByName"` // staff on the patient's behalf; null: the patient
	EnteredByName   *string         `json:"enteredByName"`   // staff who entered answers for them, if any
	Result          json.RawMessage `json:"result"`          // packages/clinical's promsResult, as stored
	ResultError     *string         `json:"resultError"`     // the evaluate service couldn't work it out
	// A follow-up's time point and where it has got to (S58): when it opens and closes, when the
	// job opened it and reminded, whether a message reached the patient ("Not told", answers 5),
	// and why it ended without an answer.
	DueAt    *time.Time `json:"dueAt"`
	ClosesAt *time.Time `json:"closesAt"`
	// The last day it can be answered, as the hospital's own date (YYYY-MM-DD): a window closes at
	// the hospital's local midnight, so only the server can turn that moment into the right day
	// (verification 1, finding 5).
	LastDay      *string    `json:"lastDay"`
	OpenedAt     *time.Time `json:"openedAt"`
	RemindedAt   *time.Time `json:"remindedAt"`
	Told         bool       `json:"told"`
	ClosedReason *string    `json:"closedReason"`
}

// followupView fills in a follow-up's dates and message state, with the last day it can be
// answered at the hospital (zone).
func followupView(v *promsFormView, f db.ListEpisodePromsFormsRow, zone *time.Location) {
	v.ClosedReason = f.ClosedReason
	v.Told = f.ToldAt.Valid
	if day := lastAnswerDay(f.ClosesAt, zone); day != "" {
		v.LastDay = &day
	}
	for _, d := range []struct {
		from pgtype.Timestamptz
		to   **time.Time
	}{{f.DueAt, &v.DueAt}, {f.ClosesAt, &v.ClosesAt}, {f.OpenedAt, &v.OpenedAt}, {f.RemindedAt, &v.RemindedAt}} {
		if d.from.Valid {
			t := d.from.Time
			*d.to = &t
		}
	}
}

// promsState is a form's state for staff and the patient's home. A baseline is not_started,
// started or completed; a follow-up (S58) is also not_due before its due day, and ends missed,
// opted_out or closed (internal/proms's statuses and reasons). started is the whole form's, not
// this row's: a check-in has a row per Question Set (verification 1, finding 4).
func promsState(r db.ListEpisodePromsFormsRow, started bool) string {
	switch r.Status {
	case proms.FormSubmitted:
		return "completed"
	case proms.FormMissed, proms.FormOptedOut, proms.FormClosed:
		return r.Status
	}
	switch {
	case pathway.Scheduled(r.PromsAt) && !r.OpenedAt.Valid:
		return "not_due" // the job opens it on its due day; until then nobody sees it
	case started:
		return "started"
	}
	return "not_started"
}

// formsStarted says, per form, whether any of its Question Sets has been started. A licensed
// instrument has one set, but a trust's check-in (S58's follow-ups) has as many as it was built
// with, so the first row's own `started` isn't the form's.
func formsStarted(rows []db.ListEpisodePromsFormsRow) map[uuid.UUID]bool {
	out := map[uuid.UUID]bool{}
	for _, r := range rows {
		out[r.ID] = out[r.ID] || r.Started
	}
	return out
}

// getEpisodeProms is the episode's **Pathway** panel (S57's PROMs panel, widened in S60): every
// step of the pathway it copied with its own day (or "Waits for the operation date" where the
// anchor date isn't known), those the hospital may not use marked (S57 answers 3), the
// questionnaire forms with their state and result, S58's follow-ups, and S59's thresholds and
// review team (PRM-05). Any clinician at the hospital; 403 while PROMs are off there.
func (s *server) getEpisodeProms(w http.ResponseWriter, r *http.Request) {
	e, ok := s.loadEpisode(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	v, err := s.hospitalSettings(ctx, orgID(r), hospitalID(r))
	if err != nil {
		serverError(w, "settings", err)
		return
	}
	// S61 answers 5: the card is the episode's pathway, not only its PROMs, so it shows wherever
	// care pathways are on — with PROMs off its questionnaire steps say "not used here". With both
	// off there is nothing to show.
	pathwayOn := pathway.On(v)
	if !proms.Allowed(v, proms.CheckIn) && !pathwayOn {
		writeError(w, http.StatusForbidden, promsHospitalOff)
		return
	}
	ep, err := s.loadPathway(ctx, s.q, e.ID)
	if err != nil {
		serverError(w, "pathway", err)
		return
	}
	// The opt-ins and the switch are read now, not as they were when the episode was made. With
	// care pathways off, the steps that aren't questionnaires are left out altogether: nothing will
	// ever happen for them here (S61 answers 5).
	ep.steps = pathway.Remark(ep.steps, v)
	if !pathwayOn {
		kept := []pathway.EpisodeStep{}
		for _, step := range ep.steps {
			if step.Kind == pathway.Form {
				kept = append(kept, step)
			}
		}
		ep.steps = kept
	}
	plan := ep.row
	rows, err := s.q.ListEpisodePromsForms(ctx, e.ID)
	if err != nil {
		serverError(w, "PROMs forms", err)
		return
	}
	// The forms first: a questionnaire the patient has already been asked for keeps its own day,
	// whatever its anchor date says now, so the steps are read with those days (test report 1, F8).
	steps, err := s.pathwayStepViews(ctx, orgID(r), e.ID, ep, askedDays(rows, ep.zone))
	if err != nil {
		serverError(w, "pathway steps", err)
		return
	}
	forms := []promsFormView{}
	started := formsStarted(rows)
	for _, f := range rows {
		if len(forms) > 0 && forms[len(forms)-1].ID == f.ID {
			continue // a form of more than one Question Set (a check-in, S58): once
		}
		view := promsFormView{ID: f.ID, Instrument: f.Proms, Name: f.Name, At: f.PromsAt, Days: f.PromsDays, State: promsState(f, started[f.ID]),
			SubmittedByName: f.SubmittedByName, EnteredByName: f.EnteredByName, Result: f.Result, ResultError: f.ResultError}
		if f.SubmittedAt.Valid {
			view.SubmittedAt = &f.SubmittedAt.Time
		}
		followupView(&view, f, ep.zone)
		forms = append(forms, view)
	}
	out := map[string]any{"hospital": plan.HospitalName, "withHq": plan.PromsWithHq, "steps": steps, "forms": forms,
		// S61 answers 5: which of the two switches is on, so the card says the right thing about a
		// questionnaire step it can't use, and offers Send invite now only where it means anything.
		"pathwayOn": pathwayOn, "promsOn": proms.Allowed(v, proms.CheckIn),
		// S59 (PRM-05): the thresholds in force (the trust's, over Preopsis's) and who a review task
		// goes to, so the panel can mark a follow-up much worse than baseline and say who was asked.
		"thresholds": proms.Thresholds(v), "reviewTeam": proms.ReviewTeam(v)}
	if plan.PromsOptedOutAt.Valid { // PRM-04 (S58 question 4): who stopped them, when and why
		out["optedOut"] = map[string]any{"at": plan.PromsOptedOutAt.Time, "reason": plan.PromsOptedOutReason,
			"byName": plan.PromsOptedOutByName}
	}
	writeJSON(w, http.StatusOK, out)
}

// homeProms are the PROMs an episode's card on the patient's home lists: its baselines once the
// HQ is sent (S57 answers 4), to do or sent; and each follow-up the job has opened (S58), to do,
// sent, or ended without an answer, with the last day it can be answered.
type homeProms struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	State string    `json:"state"` // to_do, in_progress, sent, missed, opted_out, closed
	// Its time point: the pathway step's anchor (S60). "baseline" is asked with the HQ, "discharge"
	// is a recovery follow-up, and the others are before the operation, so the card can tell them
	// apart rather than reading a step's days as "days after your operation".
	At string `json:"at"`
	// A follow-up's time point (S58): its days after discharge, and the day its window closes, so
	// the card can say "6 months after your operation" and "please answer by …".
	Days     *int32     `json:"days"`
	ClosesAt *time.Time `json:"closesAt"`
	// The last day it can be answered, as the hospital's own date (YYYY-MM-DD): "Please answer by
	// …" (verification 1, finding 5).
	LastDay *string `json:"lastDay"`
}

// homePromsOf lists the episode's PROMs for the patient's home. hqSent says whether they have
// sent their HQ: before that a baseline is inside the HQ, or not yet asked for.
func (s *server) homePromsOf(ctx context.Context, episode uuid.UUID, v settings.Values, hqSent bool, zone *time.Location) ([]homeProms, error) {
	out := []homeProms{}
	rows, err := s.q.ListEpisodePromsForms(ctx, episode)
	if err != nil {
		return nil, err
	}
	started := formsStarted(rows)
	for _, f := range rows {
		if (len(out) > 0 && out[len(out)-1].ID == f.ID) || !proms.AllowedKey(v, f.Proms) {
			continue
		}
		state := promsState(f, started[f.ID])
		// The patient hasn't been asked for it yet: a baseline is inside their HQ until they send
		// it, and a follow-up is nobody's business until the job opens it on its due day. That is
		// every follow-up without an opened_at, whatever its status (verification 4, finding 2):
		// one that ended first — Missed, Opted out or Closed — would otherwise be listed with
		// words about a questionnaire the patient was never shown.
		if (f.PromsAt == pathway.Baseline && !hqSent) || (pathway.Scheduled(f.PromsAt) && !f.OpenedAt.Valid) {
			continue
		}
		item := homeProms{ID: f.ID, Name: proms.PatientName(f.Proms, f.Name), At: f.PromsAt, Days: f.PromsDays,
			State: map[string]string{"completed": "sent", "started": "in_progress", "not_started": "to_do"}[state]}
		if item.State == "" {
			item.State = state // missed, opted_out, closed: ended without an answer (S58)
		}
		if pathway.Scheduled(f.PromsAt) && f.ClosesAt.Valid {
			t := f.ClosesAt.Time
			item.ClosesAt = &t
			day := lastAnswerDay(f.ClosesAt, zone)
			item.LastDay = &day
		}
		out = append(out, item)
	}
	return out, nil
}
