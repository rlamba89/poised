// Package evaluate calls the evaluate service (plan C6, session S41; D-1): the one place the server
// runs SurveyJS. Go never evaluates SurveyJS expressions itself (CLAUDE.md's key rule); the service
// runs packages/clinical's evaluate() and checkPublish() (packages/clinical/src/evaluate.ts):
//   - Evaluate: when an HQ is sent, Go sends the published version, the patient's answers and the
//     patient context, and stores what comes back (form_outputs);
//   - PublishProblems: when a version is published, the browser's publish checks, so the API alone
//     can't publish a version whose test cases fail;
//   - Shown: on Complete review (S44), the sets shown for the answers that count now, so Go can
//     refuse while one of them isn't validated.
//
// Locally the service is `npm run evaluate` (apps/evaluate), which make dev starts, at EVALUATE_URL
// (HTTP); on AWS it's the evaluate Lambda named by EVALUATE_FUNCTION (Lambda, S45). Tests use Recorder. The shared fixtures in testdata are read by both this
// package's tests and the TypeScript tests, so the two sides stay in step.
//
// Nothing here logs, and no error holds an answer or the service's reply.
package evaluate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Evaluator is the evaluate service. Deps.Evaluator in internal/httpapi.
type Evaluator interface {
	Evaluate(ctx context.Context, in Input) (Result, error)
	PublishProblems(ctx context.Context, in PublishInput) ([]Problem, error)
	Shown(ctx context.Context, in ShownInput) ([]uuid.UUID, error)
	Proms(ctx context.Context, in PromsInput) (PromsResult, error)
}

// PromsInput is a sent PROMs form (S57): the instrument (internal/proms), the patient's answers as
// frozen, and the deployment's EQ-5D-5L value set (EQ5D5L_VALUE_SET).
type PromsInput struct {
	FormID     uuid.UUID                  `json:"formId"`
	Instrument string                     `json:"instrument"`
	Answers    map[string]json.RawMessage `json:"answers"`
	ValueSet   string                     `json:"valueSet"`
	Logic      int                        `json:"logic"` // the clinical logic number the form's version was published with (S66)
}

// PromsResult is packages/clinical's promsResult for the form, kept whole: Go stores it
// (form_outputs) and sends it to the episode's PROMs panel, never reading inside it.
type PromsResult struct {
	Evaluator string          `json:"evaluator"`
	Logic     int             `json:"logic"` // the clinical logic number it was worked out with (S66)
	Result    json.RawMessage `json:"result"`
}

// Set is one Question Set of the published version, as stored (clinician-only parts too).
type Set struct {
	ID       uuid.UUID       `json:"id"`
	Name     string          `json:"name"`
	Audience string          `json:"audience"`
	Content  json.RawMessage `json:"content"`
}

// Patient is all the service is told about the patient: their age on the day they sent their
// answers (at the hospital), and their sex. No name or other details.
type Patient struct {
	Age int    `json:"age"`
	Sex string `json:"sex"`
}

// Input is a sent HQ.
type Input struct {
	FormID uuid.UUID `json:"formId"` // the only thing the service's error log names
	// Logic is the clinical logic number the version was published with (S66,
	// questionnaire_versions.logic): the service works the answers out with that release's rules, so
	// a later release of ours can't quietly change what this HQ gives.
	Logic       int                           `json:"logic"`
	Sets        []Set                         `json:"sets"`
	Rules       json.RawMessage               `json:"rules"`   // the version's ASA rules as stored (S40); null before S40
	Answers     map[uuid.UUID]json.RawMessage `json:"answers"` // the patient's answers, by set
	Patient     Patient                       `json:"patient"`
	ProcedureID *uuid.UUID                    `json:"procedureId"`
}

// ShownInput is an HQ under review (S44): every set, the answers that count now by set (the
// clinician's copy where there is one, else the patient's), and the patient as on the day they sent.
type ShownInput struct {
	FormID  uuid.UUID                     `json:"formId"` // the only thing the service's error log names
	Sets    []Set                         `json:"sets"`
	Answers map[uuid.UUID]json.RawMessage `json:"answers"`
	Patient Patient                       `json:"patient"`
}

// Result is what a sent HQ's answers give: the same result the clinician's view shows for them
// before any validation. Raw is the whole reply, stored as it came; the fields are what Go reads.
type Result struct {
	Evaluator    string        `json:"evaluator"` // which build worked it out
	Logic        int           `json:"logic"`     // the clinical logic number it worked it out with (S66)
	Shown        []uuid.UUID   `json:"shown"`     // the Question Sets shown, in order
	Sets         []SetResult   `json:"sets"`      // each shown set's scores (S42: an Incomplete one stops auto-triage); its disclosures are in Raw
	SuggestedASA *SuggestedASA `json:"suggestedAsa"`
	Flags        []Flag        `json:"flags"`       // every red and amber flag
	Rules        []FiredRule   `json:"rules"`       // the rules that fire, in order (S42, S43 act on them)
	PatientSets  []PatientSet  `json:"patientSets"` // the sets the patient's own form shows (S44)
	// Sent is the patient's answers as their form showed them (S44a), by patient set: without the
	// answers to questions a condition hid, and {} for a set its condition hid. Go keeps only these
	// in the frozen answers. A set missing from it keeps its answers (a reply from before S44a).
	Sent map[uuid.UUID]json.RawMessage `json:"sent,omitempty"`
	Raw  json.RawMessage               `json:"-"`
}

// Stored is the reply as form_outputs keeps it: whole, but without Sent (S44a, verification 1):
// the answers sent are frozen in episode_answers, so the result holds no second copy of them. A
// reply that isn't an object is kept as it came.
func (r Result) Stored() json.RawMessage {
	var fields map[string]json.RawMessage
	if json.Unmarshal(r.Raw, &fields) != nil {
		return r.Raw
	}
	if _, ok := fields["sent"]; !ok {
		return r.Raw
	}
	delete(fields, "sent")
	out, err := json.Marshal(fields)
	if err != nil {
		return r.Raw
	}
	return out
}

// SetResult is one shown set's part of the result, as Go reads it.
type SetResult struct {
	ID     uuid.UUID `json:"id"`
	Scores []Score   `json:"scores"`
}

// Score is a Calculation's result; Incomplete while one of its inputs has no answer (S38).
type Score struct {
	QuestionID string `json:"questionId"`
	Incomplete bool   `json:"incomplete"`
}

// SuggestedASA is the suggested grade (I…VI), E for an emergency; its reasons are in Raw.
type SuggestedASA struct {
	Grade     string `json:"grade"`
	Emergency bool   `json:"emergency"`
}

// Flag is a disclosure with a review flag, in words.
type Flag struct {
	Level      string    `json:"level"` // "red" or "amber"
	SetID      uuid.UUID `json:"setId"`
	QuestionID string    `json:"questionId"`
	Text       string    `json:"text"`
}

// FiredRule is a rule that fires: its actions (as asarules stores them), held when its auto-triage
// was taken out (no ASA grade, and the HQ's setting says so), and the line test cases write.
type FiredRule struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Actions []json.RawMessage `json:"actions"`
	Held    bool              `json:"held"`
	// HeldReason says why its auto-triage was taken out (S42): noGrade (the HQ's setting), or one of
	// the guards every send applies: flag, incomplete, anaesthetistAsa.
	HeldReason string `json:"heldReason,omitempty"`
	Line       string `json:"line"`
}

// PatientSet is a set the patient's own form shows, and whether it's complete.
type PatientSet struct {
	ID       uuid.UUID `json:"id"`
	Complete bool      `json:"complete"`
}

// PublishSet is one Question Set of a version being published.
type PublishSet struct {
	Name     string          `json:"name"`
	Audience string          `json:"audience"` // the checks need it (S39: only a clinician set may test the suggested ASA)
	Content  json.RawMessage `json:"content"`
}

// PublishInput is a version's Question Sets, in order, and its ASA rules.
type PublishInput struct {
	Sets  []PublishSet    `json:"sets"`
	Rules json.RawMessage `json:"rules"`
}

// Problem blocks publishing, as the browser's Publish window lists it.
type Problem struct {
	Set     string `json:"set"`
	Message string `json:"message"`
}

// FailedMarker starts the log line written when a call fails (internal/httpapi), with the episode
// form's id or the version's and never an answer. S45's alarm counts these lines, as OPS-05's
// counts DELIVERY_FAILED.
const FailedMarker = "EVALUATE_FAILED"

// The calls' time limits: a patient waits on Evaluate, a clinician on Shown; PublishProblems runs
// every test case.
const (
	EvaluateTimeout = 5 * time.Second
	PublishTimeout  = 20 * time.Second
	maxReply        = 20 << 20
)

// HTTP calls the service at URL (EVALUATE_URL), e.g. http://127.0.0.1:8090.
type HTTP struct {
	URL     string
	Timeout time.Duration // 0: EvaluateTimeout or PublishTimeout
	Client  *http.Client  // nil: http.DefaultClient
}

func (h HTTP) Evaluate(ctx context.Context, in Input) (Result, error) {
	return evaluateVia(ctx, h.post, h.Timeout, in)
}

func (h HTTP) PublishProblems(ctx context.Context, in PublishInput) ([]Problem, error) {
	return publishProblemsVia(ctx, h.post, h.Timeout, in)
}

// Shown is the sets shown, in order, for the answers that count now (S44).
func (h HTTP) Shown(ctx context.Context, in ShownInput) ([]uuid.UUID, error) {
	return shownVia(ctx, h.post, h.Timeout, in)
}

// Proms is a sent PROMs form's result (S57).
func (h HTTP) Proms(ctx context.Context, in PromsInput) (PromsResult, error) {
	return promsVia(ctx, h.post, h.Timeout, in)
}

// The operations, by name: the HTTP service's paths (/evaluate…) and the Lambda's op (S45).
const (
	opProms           = "proms"
	opEvaluate        = "evaluate"
	opPublishProblems = "publish-problems"
	opShown           = "shown"
)

// caller sends one operation's input and returns its successful reply's body (HTTP's post, the
// Lambda's invoke). Its errors never hold the body.
type caller func(ctx context.Context, op string, timeout time.Duration, in any) ([]byte, error)

func evaluateVia(ctx context.Context, call caller, timeout time.Duration, in Input) (Result, error) {
	raw, err := call(ctx, opEvaluate, cmpDuration(timeout, EvaluateTimeout), in)
	if err != nil {
		return Result{}, err
	}
	return decodeResult(raw)
}

func publishProblemsVia(ctx context.Context, call caller, timeout time.Duration, in PublishInput) ([]Problem, error) {
	raw, err := call(ctx, opPublishProblems, cmpDuration(timeout, PublishTimeout), in)
	if err != nil {
		return nil, err
	}
	var out struct {
		Problems *[]Problem `json:"problems"`
	}
	if json.Unmarshal(raw, &out) != nil || out.Problems == nil {
		return nil, errors.New("evaluate: publish-problems: the reply isn't a list of problems")
	}
	return *out.Problems, nil
}

func shownVia(ctx context.Context, call caller, timeout time.Duration, in ShownInput) ([]uuid.UUID, error) {
	raw, err := call(ctx, opShown, cmpDuration(timeout, EvaluateTimeout), in)
	if err != nil {
		return nil, err
	}
	var out struct {
		Shown *[]uuid.UUID `json:"shown"`
	}
	if json.Unmarshal(raw, &out) != nil || out.Shown == nil {
		return nil, errors.New("evaluate: shown: the reply isn't a list of sets")
	}
	return *out.Shown, nil
}

func promsVia(ctx context.Context, call caller, timeout time.Duration, in PromsInput) (PromsResult, error) {
	raw, err := call(ctx, opProms, cmpDuration(timeout, EvaluateTimeout), in)
	if err != nil {
		return PromsResult{}, err
	}
	var out PromsResult
	if json.Unmarshal(raw, &out) != nil || out.Evaluator == "" || len(out.Result) == 0 || string(out.Result) == "null" {
		return PromsResult{}, errors.New("evaluate: proms: the reply isn't a result")
	}
	return out, nil
}

// decodeResult checks the reply is a result (it names its evaluator) and keeps it whole.
func decodeResult(raw []byte) (Result, error) {
	var res Result
	if json.Unmarshal(raw, &res) != nil || res.Evaluator == "" {
		return Result{}, errors.New("evaluate: evaluate: the reply isn't a result")
	}
	res.Raw = raw
	return res, nil
}

func cmpDuration(d, def time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return def
}

// post sends in as JSON to /<op> and returns the 200 reply's body. Its errors never hold the body.
func (h HTTP) post(ctx context.Context, op string, timeout time.Duration, in any) ([]byte, error) {
	path := "/" + op
	body, err := json.Marshal(in)
	if err != nil {
		return nil, fmt.Errorf("evaluate: %s: %w", path, err)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(h.URL, "/")+path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("evaluate: %s: %w", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	client := h.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("evaluate: %s: %w", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("evaluate: %s: status %d", path, resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxReply+1))
	if err != nil {
		return nil, fmt.Errorf("evaluate: %s: reading the reply: %w", path, err)
	}
	if len(raw) > maxReply {
		return nil, fmt.Errorf("evaluate: %s: the reply is too big", path)
	}
	return raw, nil
}

// FakeVersion is the Recorder's evaluator version.
const FakeVersion = "fake"

// Recorder is the fake for tests: it records each call and answers as told. By default Evaluate
// answers like the service for an HQ that gives nothing (every set shown, no disclosures, no rule
// fires, every patient set complete, every answer sent: HideAnswers changes that), PublishProblems
// finds none and Shown gives every set.
type Recorder struct {
	mu        sync.Mutex
	inputs    []Input
	published []PublishInput
	reviewed  []ShownInput
	result    *Result
	problems  []Problem
	hidden    []uuid.UUID
	unshown   map[uuid.UUID][]string // HideAnswers: a set's keys left out of Sent; nil: all of them
	err       error
	promsIn   []PromsInput
	promsOut  map[uuid.UUID]json.RawMessage // PromsResultFor: a real result for one form (S59)
	oldBuild  bool                          // OldBuild: a reply with no logic number (S66)
}

// OldBuild makes every reply leave the clinical logic number out, as a build of the evaluate
// service from before S66 does: on AWS the Lambdas are updated one after another, so Go can be
// asked to store a result by a service that knows nothing of the number. What Go stores then is
// internal/logic's First, never 0 (S66 verification 1, finding 2).
func (r *Recorder) OldBuild() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.oldBuild = true
}

// PromsInputs are the PROMs forms sent to Proms, in order (S57).
func (r *Recorder) PromsInputs() []PromsInput {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.promsIn)
}

// PromsResultFor makes Proms answer this result (packages/clinical's promsResult, as stored) for
// that form from now on. The recorder never scores, so a test that needs a real score — S59's
// change from baseline and its review task — hands one over.
func (r *Recorder) PromsResultFor(form uuid.UUID, result json.RawMessage) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.promsOut == nil {
		r.promsOut = map[uuid.UUID]json.RawMessage{}
	}
	r.promsOut[form] = result
}

// Proms records the form and answers the result PromsResultFor gave for it, else a stand-in naming
// the instrument and how many answers it had: the recorder never scores (packages/clinical does,
// tested on its own).
func (r *Recorder) Proms(_ context.Context, in PromsInput) (PromsResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.promsIn = append(r.promsIn, in)
	if r.err != nil {
		return PromsResult{}, r.err
	}
	answered := in.Logic
	if r.oldBuild {
		answered = 0 // OldBuild: a service from before S66 names no number
	}
	if out, ok := r.promsOut[in.FormID]; ok {
		return PromsResult{Evaluator: FakeVersion, Logic: answered, Result: out}, nil
	}
	raw, err := json.Marshal(map[string]any{"fake": in.Instrument, "answered": len(in.Answers)})
	return PromsResult{Evaluator: FakeVersion, Logic: answered, Result: raw}, err
}

// HideAnswers makes Evaluate leave these keys of a set out of what was sent (S44a), as if a
// condition hid their questions; no keys: the whole set, as if its condition hid it.
func (r *Recorder) HideAnswers(set uuid.UUID, keys ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.unshown == nil {
		r.unshown = map[uuid.UUID][]string{}
	}
	r.unshown[set] = keys
}

// ShowAnswers undoes every HideAnswers.
func (r *Recorder) ShowAnswers() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.unshown = nil
}

// sent is what the Recorder says was sent: each patient set's answers, less what HideAnswers hid.
func (r *Recorder) sent(in Input) (map[uuid.UUID]json.RawMessage, error) {
	out := map[uuid.UUID]json.RawMessage{}
	for _, s := range in.Sets {
		if s.Audience != "patient" {
			continue
		}
		keys, hide := r.unshown[s.ID]
		data := map[string]json.RawMessage{}
		if raw := in.Answers[s.ID]; len(raw) > 0 && !(hide && keys == nil) {
			if err := json.Unmarshal(raw, &data); err != nil {
				return nil, err
			}
			for _, k := range keys {
				delete(data, k)
			}
		}
		raw, err := json.Marshal(data)
		if err != nil {
			return nil, err
		}
		out[s.ID] = raw
	}
	return out, nil
}

// Hide makes Shown leave these sets out, as if their conditions hid them (none: show all again).
func (r *Recorder) Hide(sets ...uuid.UUID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.hidden = sets
}

// ShownInputs are the HQs sent to Shown, in order.
func (r *Recorder) ShownInputs() []ShownInput {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.reviewed)
}

func (r *Recorder) Shown(_ context.Context, in ShownInput) ([]uuid.UUID, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reviewed = append(r.reviewed, in)
	if r.err != nil {
		return nil, r.err
	}
	shown := []uuid.UUID{}
	for _, s := range in.Sets {
		if !slices.Contains(r.hidden, s.ID) {
			shown = append(shown, s.ID)
		}
	}
	return shown, nil
}

// Fail makes every call fail with err (nil: succeed again).
func (r *Recorder) Fail(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.err = err
}

// Reply makes Evaluate answer res (its Raw is filled in from the fields when empty).
func (r *Recorder) Reply(res Result) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.result = &res
}

// SetProblems makes PublishProblems find these.
func (r *Recorder) SetProblems(p ...Problem) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.problems = p
}

// Inputs are the HQs sent to Evaluate, in order.
func (r *Recorder) Inputs() []Input {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.inputs)
}

// Published are the versions sent to PublishProblems, in order.
func (r *Recorder) Published() []PublishInput {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.published)
}

func (r *Recorder) Evaluate(_ context.Context, in Input) (Result, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.inputs = append(r.inputs, in)
	if r.err != nil {
		return Result{}, r.err
	}
	var res Result
	if r.result != nil {
		res = *r.result
	} else {
		res = Result{Evaluator: FakeVersion, Shown: []uuid.UUID{}, Flags: []Flag{}, Rules: []FiredRule{}, PatientSets: []PatientSet{}}
		for _, s := range in.Sets {
			res.Shown = append(res.Shown, s.ID)
			if s.Audience == "patient" {
				res.PatientSets = append(res.PatientSets, PatientSet{ID: s.ID, Complete: true})
			}
		}
	}
	if res.Logic == 0 && !r.oldBuild {
		res.Logic = in.Logic // the service answers with the number it worked the answers out with (S66)
	}
	if res.Sent == nil {
		sent, err := r.sent(in)
		if err != nil {
			return Result{}, err
		}
		res.Sent = sent
	}
	if len(res.Raw) == 0 {
		raw, err := json.Marshal(res)
		if err != nil {
			return Result{}, err
		}
		res.Raw = raw
	}
	return res, nil
}

func (r *Recorder) PublishProblems(_ context.Context, in PublishInput) ([]Problem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.published = append(r.published, in)
	if r.err != nil {
		return nil, r.err
	}
	return slices.Clone(r.problems), nil
}
