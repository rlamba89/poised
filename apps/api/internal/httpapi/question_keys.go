package httpapi

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"sync"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/keys"
	"github.com/rlamba89/poised/apps/api/internal/role"
)

// Question keys (plan C4, session S23). Go finds where the trust uses a key by walking the JSON of
// its published and retired Question Sets, with no table of keys (S23 answers, 1). A published
// version's JSON is read and walked once, then remembered (publishedCache).
//   - GET …/questionnaires/{qid}/question-keys: the editor's "Pre-fills from N other HQs" label
//     (PRE-05), and the key problems its Publish window shows before the author clicks.
//   - publishQuestionnaire refuses a key used twice in the HQ, or a keyed question whose answer
//     (kind, unit, options, rows, scale, columns) differs from how it was published anywhere in the
//     trust (keyProblems).

// trustVersion is one published or retired version of one of the trust's questionnaires.
type trustVersion struct {
	keys.Version
	VersionID uuid.UUID
	VersionNo int
}

// publishedCache keeps the questions of published versions already read, by version id. A published
// version never changes (the routes save and delete only a draft's Question Sets), so an entry is
// never out of date, and each is read from the database once per running copy of the API instead of
// on every save and publish: on QA that was most of what the database sent (1 Jan 2027).
type publishedCache struct {
	mu       sync.Mutex
	versions map[uuid.UUID][]keys.Placed
}

// maxCachedVersions bounds the memory: past it the cache starts again, and is filled as it's asked.
const maxCachedVersions = 20_000

// get is the cached questions of those of these versions it holds.
func (c *publishedCache) get(ids []uuid.UUID) map[uuid.UUID][]keys.Placed {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[uuid.UUID][]keys.Placed, len(ids))
	for _, id := range ids {
		if qs, ok := c.versions[id]; ok {
			out[id] = qs
		}
	}
	return out
}

func (c *publishedCache) add(read map[uuid.UUID][]keys.Placed) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.versions == nil || len(c.versions)+len(read) > maxCachedVersions {
		c.versions = map[uuid.UUID][]keys.Placed{}
	}
	maps.Copy(c.versions, read)
}

// trustVersions is every published and retired version of the trust's questionnaires with its
// questions, newest version first within each questionnaire. Another trust's are never read: the
// list is the trust's, read every time, and the cache is only asked for the versions on it. The
// questions are shared with the cache, so callers only read them.
func (s *server) trustVersions(ctx context.Context, q db.Querier, org uuid.UUID) ([]trustVersion, error) {
	rows, err := q.ListTrustPublishedVersions(ctx, org)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.VersionID
	}
	known := s.published.get(ids)
	missing := slices.DeleteFunc(ids, func(id uuid.UUID) bool { _, ok := known[id]; return ok })
	if len(missing) > 0 {
		sets, err := q.ListContentsOfVersions(ctx, missing)
		if err != nil {
			return nil, err
		}
		read := make(map[uuid.UUID][]keys.Placed, len(missing))
		for _, c := range sets {
			qs, err := keys.WalkSets([]keys.Set{{Name: c.Name, Audience: c.Audience, Content: c.Content}})
			if err != nil {
				return nil, err
			}
			read[c.VersionID] = append(read[c.VersionID], qs...)
		}
		s.published.add(read)
		maps.Copy(known, read)
	}
	out := make([]trustVersion, 0, len(rows))
	for _, r := range rows {
		out = append(out, trustVersion{
			Version:   keys.Version{QuestionnaireID: r.QuestionnaireID.String(), Questionnaire: r.QuestionnaireName, Questions: known[r.VersionID]},
			VersionID: r.VersionID, VersionNo: int(r.VersionNo),
		})
	}
	return out, nil
}

// versionQuestions walks one version's Question Sets in order, read with ListVersionContents.
func versionQuestions(rows []db.ListVersionContentsRow) ([]keys.Placed, error) {
	sets := make([]keys.Set, len(rows))
	for i, r := range rows {
		sets[i] = keys.Set{Name: r.Name, Audience: r.Audience, Content: r.Content}
	}
	return keys.WalkSets(sets)
}

// publishedQuestions is, for each of these keys, its question in the newest version of each of
// the trust's questionnaires that holds it (the questionnaire being edited included).
func publishedQuestions(versions []trustVersion, names map[string]bool) map[string][]keys.Published {
	out := map[string][]keys.Published{}
	taken := map[[2]string]bool{} // (questionnaire, key) already found in a newer version
	for _, v := range versions {
		for _, q := range v.Questions {
			k := [2]string{v.QuestionnaireID, q.Name}
			if !names[q.Name] || taken[k] {
				continue
			}
			taken[k] = true
			out[q.Name] = append(out[q.Name], keys.Published{Questionnaire: v.Questionnaire, VersionNo: v.VersionNo, Question: q.Question})
		}
	}
	return out
}

func namesOf(qs []keys.Placed) map[string]bool {
	out := map[string]bool{}
	for _, q := range qs {
		out[q.Name] = true
	}
	return out
}

// keyProblems are the key checks that block publishing a version (S23 answers, 2 and 3, and
// "after verification 1"): a key used twice in it, or a keyed question whose answer differs from
// how it was published anywhere in the trust.
func keyProblems(draft []keys.Placed, versions []trustVersion) []keys.Problem {
	problems := keys.Duplicates(draft)
	if problems == nil {
		problems = []keys.Problem{}
	}
	return append(problems, keys.LockProblems(draft, publishedQuestions(versions, namesOf(draft)))...)
}

// questionKeys is GET …/questionnaires/{qid}/question-keys, for the editor (super clinicians and
// above; no patient data, so not audited). For the questionnaire's latest version, as saved:
//   - questions: each patient question's matches among the trust's other questionnaires (by key,
//     else by the same wording; PRE-05), an empty list for a new question;
//   - problems: the key problems Publish would refuse (keyProblems), for a draft, so the Publish
//     window shows them before the author clicks. The editor fetches this again after every save.
func (s *server) questionKeys(w http.ResponseWriter, r *http.Request) {
	row, ok := s.loadQuestionnaire(w, r)
	if !ok {
		return
	}
	if !can(r, role.SuperClinician) {
		writeError(w, http.StatusForbidden, "Only super clinicians and admins can see where questions are used.")
		return
	}
	ctx := r.Context()
	rows, err := s.q.ListVersionContents(ctx, row.VersionID)
	if err != nil {
		serverError(w, "list contents", err)
		return
	}
	mine, err := versionQuestions(rows)
	if err != nil {
		serverError(w, "walk questionnaire", err)
		return
	}
	versions, err := s.trustVersions(ctx, s.q, row.OrgID)
	if err != nil {
		serverError(w, "walk trust questionnaires", err)
		return
	}
	var others []keys.Version
	for _, v := range versions {
		if v.QuestionnaireID != row.ID.String() {
			others = append(others, v.Version)
		}
	}
	problems := []keys.Problem{}
	if row.Status == "draft" {
		problems = keyProblems(mine, versions)
	}
	writeJSON(w, http.StatusOK, map[string]any{"questions": keys.Matches(mine, others), "problems": problems})
}

// searchQuestionKeys is POST …/questionnaires/{qid}/question-keys/search, the editor's "Same as…"
// (S24): the keys the question in the body could take, from the trust's published and retired
// questionnaires (each key as its newest version holding it asks it; this questionnaire's too) and
// the library (the platform's and the trust's), matching `q` by text or key. Each comes with
// whether it may be adopted (keys.Compatible, and not already in this HQ) and why not; and linkedTo,
// the text of the question the question's own key already links to ("" for none). Only those
// who may change the questionnaire ask: adopting changes it.
func (s *server) searchQuestionKeys(w http.ResponseWriter, r *http.Request) {
	row, ok := s.loadQuestionnaire(w, r)
	if !ok {
		return
	}
	if !canChange(r, row.HospitalID, role.SuperClinician) {
		writeError(w, http.StatusForbidden, "Only super clinicians and admins who can change this questionnaire can link its questions.")
		return
	}
	var in struct {
		Question json.RawMessage `json:"question"`
		Q        string          `json:"q"`
	}
	if !readJSON(w, r, 256<<10, &in) {
		return
	}
	var top struct {
		Type string `json:"type"`
	}
	mine, err := keys.Element(in.Question)
	if err != nil || json.Unmarshal(in.Question, &top) != nil || top.Type == "panel" || len(mine) == 0 || mine[0].Name == "" || !mine[0].Answerable {
		writeError(w, http.StatusBadRequest, "Choose a question to link.")
		return
	}
	ctx := r.Context()
	rows, err := s.q.ListVersionContents(ctx, row.VersionID)
	if err != nil {
		serverError(w, "list contents", err)
		return
	}
	here, err := versionQuestions(rows)
	if err != nil {
		serverError(w, "walk questionnaire", err)
		return
	}
	versions, err := s.trustVersions(ctx, s.q, row.OrgID)
	if err != nil {
		serverError(w, "walk trust questionnaires", err)
		return
	}
	library, err := s.q.ListLibraryQuestions(ctx, db.ListLibraryQuestionsParams{OrgID: uuid.NullUUID{UUID: row.OrgID, Valid: true}, WithRetired: true})
	if err != nil {
		serverError(w, "list library", err)
		return
	}
	// A retired starter question (S33) isn't offered, but a question already linked to it still is.
	offered := slices.DeleteFunc(slices.Clone(library), func(l db.ListLibraryQuestionsRow) bool { return l.Retired })
	sources, err := keySources(versions, offered)
	if err != nil {
		serverError(w, "walk library", err)
		return
	}
	linked, err := keySources(versions, library)
	if err != nil {
		serverError(w, "walk library", err)
		return
	}
	// linkedTo: the question this one's key already links to, if any, so the window can warn that
	// Use this replaces that link (S29; Rahul, 25 Oct).
	writeJSON(w, http.StatusOK, map[string]any{"candidates": keys.Candidates(mine[0], here, sources, in.Q), "linkedTo": keys.LinkedTo(mine[0].Name, linked)})
}

// keySources are the trust's questionnaires, each with every key's question from its newest
// published or retired version holding it (as the lock compares them), then the library's
// questions, under the name "Library".
func keySources(versions []trustVersion, library []db.ListLibraryQuestionsRow) ([]keys.Source, error) {
	var out []keys.Source
	index := map[string]int{}     // questionnaire → its source
	taken := map[[2]string]bool{} // (questionnaire, key) found in a newer version
	for _, v := range versions {
		i, ok := index[v.QuestionnaireID]
		if !ok {
			i = len(out)
			index[v.QuestionnaireID] = i
			out = append(out, keys.Source{Name: v.Questionnaire})
		}
		for _, q := range v.Questions {
			k := [2]string{v.QuestionnaireID, q.Name}
			if taken[k] {
				continue
			}
			taken[k] = true
			out[i].Questions = append(out[i].Questions, q)
		}
	}
	lib := keys.Source{Name: "Library", Library: true}
	for _, l := range library {
		qs, err := keys.Element(l.Element)
		if err != nil {
			return nil, err
		}
		for _, q := range qs {
			lib.Questions = append(lib.Questions, keys.Placed{Question: q, Set: "Library"})
		}
	}
	return append(out, lib), nil
}
