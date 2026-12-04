package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/chapter"
	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/evaluate"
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
	if f.Proms == nil || !proms.Allowed(v, *f.Proms) {
		writeError(w, http.StatusForbidden, promsFormOff)
		return false
	}
	return true
}

// promsTimeWords is a line's time point in words: "before the operation", "180 days after discharge".
func promsTimeWords(at string, days *int32) string {
	if at == proms.Baseline || days == nil {
		return "before the operation"
	}
	return fmt.Sprintf("%d days after discharge", *days)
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
		if r.Status != "open" || !proms.Allowed(v, r.Proms) {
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
		if r.Status != "open" || !proms.Allowed(v, r.Proms) {
			continue
		}
		content, _, err := chapter.ForPatient(r.Content)
		if err != nil {
			return nil, err
		}
		item := hqPromsForm{FormID: r.ID, Instrument: r.Proms, Name: r.Name, Revision: r.Revision, Answers: r.Answers,
			Chapter: patientChapter{ID: r.ChapterID, Name: r.ChapterName, Content: content}}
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
		note, err = s.sendProms(ctx, q, f.FormID, *f.Proms, f.QuestionnaireName, deref(f.PromsAt), f.PromsDays, f.enteredBy)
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
// panel says so). It returns the General notes line to write once it's saved.
func (s *server) sendProms(ctx context.Context, q *db.Queries, formID uuid.UUID, instrument, name, at string, days *int32, enteredBy uuid.UUID) (string, error) {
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
	res, err := s.eval.Proms(ctx, evaluate.PromsInput{FormID: formID, Instrument: instrument, Answers: answers, ValueSet: s.cfg.Country.Eq5d5lValueSet})
	if err != nil {
		log.Printf("%s form %s: %v", evaluate.FailedMarker, formID, err)
		msg := err.Error()
		err = q.AddFormOutput(ctx, db.AddFormOutputParams{FormID: formID, Error: &msg})
	} else {
		err = q.AddFormOutput(ctx, db.AddFormOutputParams{FormID: formID, Result: res.Result, EvaluatorVersion: &res.Evaluator})
	}
	if err != nil {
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
		if r.Status != "open" || !r.Started || sent[r.ID] || !proms.Allowed(v, r.Proms) {
			continue
		}
		sent[r.ID] = true
		note, err := s.sendProms(ctx, q, r.ID, r.Proms, r.Name, r.PromsAt, r.PromsDays, f.enteredBy)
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

// promsFormView is one PROMs form on the episode's PROMs panel.
type promsFormView struct {
	ID              uuid.UUID       `json:"id"`
	Instrument      string          `json:"instrument"`
	Name            string          `json:"name"`
	At              string          `json:"at"`
	Days            *int32          `json:"days"`
	State           string          `json:"state"` // not_started, started, completed
	SubmittedAt     *time.Time      `json:"submittedAt"`
	SubmittedByName *string         `json:"submittedByName"` // staff on the patient's behalf; null: the patient
	EnteredByName   *string         `json:"enteredByName"`   // staff who entered answers for them, if any
	Result          json.RawMessage `json:"result"`          // packages/clinical's promsResult, as stored
	ResultError     *string         `json:"resultError"`     // the evaluate service couldn't work it out
}

// promsState is a form's state for staff and the patient's home.
func promsState(r db.ListEpisodePromsFormsRow) string {
	switch {
	case r.Status == "submitted":
		return "completed"
	case r.Started:
		return "started"
	}
	return "not_started"
}

// getEpisodeProms is the episode's PROMs panel (S57): its baselines with their state and result,
// and the plan's lines as copied, those the hospital may not use marked (S57 answers 3). Any
// clinician at the hospital; 403 while PROMs are off there.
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
	if !proms.Allowed(v, proms.CheckIn) {
		writeError(w, http.StatusForbidden, "PROMs aren't switched on at this hospital.")
		return
	}
	plan, err := s.q.EpisodePromsPlan(ctx, e.ID)
	if err != nil {
		serverError(w, "PROMs plan", err)
		return
	}
	rows, err := s.q.ListEpisodePromsForms(ctx, e.ID)
	if err != nil {
		serverError(w, "PROMs forms", err)
		return
	}
	forms := []promsFormView{}
	for _, f := range rows {
		if len(forms) > 0 && forms[len(forms)-1].ID == f.ID {
			continue // a form of more than one Question Set (a check-in, S58): once
		}
		view := promsFormView{ID: f.ID, Instrument: f.Proms, Name: f.Name, At: f.PromsAt, Days: f.PromsDays, State: promsState(f),
			SubmittedByName: f.SubmittedByName, EnteredByName: f.EnteredByName, Result: f.Result, ResultError: f.ResultError}
		if f.SubmittedAt.Valid {
			view.SubmittedAt = &f.SubmittedAt.Time
		}
		forms = append(forms, view)
	}
	writeJSON(w, http.StatusOK, map[string]any{"hospital": plan.HospitalName, "withHq": plan.PromsWithHq, "lines": plan.PromsPlan, "forms": forms})
}

// homeProms are the PROMs an episode's card on the patient's home lists (S57 answers 4): once its
// HQ is sent, each PROMs form the hospital may use, to do (open) or sent. Before that they're
// inside the HQ, or (asked separately) not yet asked.
type homeProms struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	State string    `json:"state"` // to_do, in_progress, sent
}

func (s *server) homePromsOf(ctx context.Context, episode uuid.UUID, v settings.Values) ([]homeProms, error) {
	out := []homeProms{}
	rows, err := s.q.ListEpisodePromsForms(ctx, episode)
	if err != nil {
		return nil, err
	}
	for _, f := range rows {
		if (len(out) > 0 && out[len(out)-1].ID == f.ID) || !proms.Allowed(v, f.Proms) {
			continue
		}
		state := map[string]string{"completed": "sent", "started": "in_progress", "not_started": "to_do"}[promsState(f)]
		out = append(out, homeProms{ID: f.ID, Name: f.Name, State: state})
	}
	return out, nil
}
