package httpapi

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/proms"
)

// An episode's PROMs (plan C9, session S57; PRM-01, PRM-02): the plan copied from its procedure
// when it's made (S57 answers 2), each line marked where its hospital can't use it (answers 3),
// and one form per baseline line it can. A change of procedure swaps the forms nobody started.

// copyPromsPlan gives the episode its procedure's plan (none without a procedure) and the forms of
// its baselines, in the transaction q.
func copyPromsPlan(ctx context.Context, q *db.Queries, org, hospital, episode uuid.UUID, procedure uuid.NullUUID) error {
	var plan []proms.Line
	withHQ := true
	if procedure.Valid {
		row, err := q.ProcedurePromsPlan(ctx, db.ProcedurePromsPlanParams{ID: procedure.UUID, OrgID: org})
		if err != nil {
			return fmt.Errorf("procedure plan: %w", err)
		}
		if err := json.Unmarshal(row.PromsPlan, &plan); err != nil {
			return fmt.Errorf("procedure plan: %w", err)
		}
		withHQ = row.PromsWithHq
	}
	v, err := settingsIn(ctx, q, org, hospital)
	if err != nil {
		return err
	}
	lines := proms.ForEpisode(plan, v)
	raw, err := json.Marshal(lines)
	if err != nil {
		return err
	}
	if err := q.SetEpisodePromsPlan(ctx, db.SetEpisodePromsPlanParams{ID: episode, Plan: raw, WithHq: withHQ}); err != nil {
		return err
	}
	// Publishing an instrument locks it for every trust until this transaction ends, so the locks are
	// always taken in the same order, whatever the plan's (S57 verification 2, finding 2).
	baselines := proms.Baselines(lines)
	slices.SortFunc(baselines, func(a, b proms.Line) int { return cmp.Compare(a.Instrument, b.Instrument) })
	for _, l := range baselines {
		def, ok := proms.Lookup(l.Instrument)
		if !ok { // the shape check allows only known instruments at baseline; one gone since is skipped
			continue
		}
		version, err := publishedProms(ctx, q, def)
		if err != nil {
			return fmt.Errorf("publish %s: %w", def.ID, err)
		}
		if err := q.AddPromsForm(ctx, db.AddPromsFormParams{EpisodeID: episode, VersionID: version, Proms: &def.ID, At: ptrTo(proms.Baseline)}); err != nil {
			return err
		}
	}
	return nil
}

// swapPromsPlan is a change of procedure: the baseline PROMs forms nobody started go, and the new
// procedure's plan and baselines come (a started form stays, and its line isn't added again).
//
// The follow-ups after discharge are not touched here: they are a schedule, not a copy of the
// plan, so the caller remakes them with remakeFollowups once the new plan is stored (verification
// 3, finding 1).
func swapPromsPlan(ctx context.Context, q *db.Queries, org, hospital, episode uuid.UUID, procedure uuid.NullUUID) error {
	if err := q.DeleteUnstartedBaselineForms(ctx, episode); err != nil {
		return err
	}
	return copyPromsPlan(ctx, q, org, hospital, episode, procedure)
}

// publishedProms is the instrument's platform version with its content as Go holds it (as
// publishedAssessment): any version with that content, else a new one, the others retired. The
// version nearly always exists, so it's looked for first: the lock, shared by every trust, is taken
// only to publish one, and then it's looked for again, as another request may have published it
// meanwhile. A caller needing several takes them in order of instrument.
func publishedProms(ctx context.Context, q *db.Queries, def proms.Def) (uuid.UUID, error) {
	match := db.MatchingPromsVersionParams{Instrument: &def.ID, Content: def.Content}
	same, err := q.MatchingPromsVersion(ctx, match)
	if !errors.Is(err, pgx.ErrNoRows) {
		return same, err
	}
	if err := q.LockPromsDefinition(ctx, def.ID); err != nil {
		return uuid.Nil, err
	}
	same, err = q.MatchingPromsVersion(ctx, match)
	if !errors.Is(err, pgx.ErrNoRows) {
		return same, err
	}
	qid, err := q.PromsQuestionnaire(ctx, db.PromsQuestionnaireParams{Instrument: &def.ID, Name: def.Name})
	if err != nil {
		return uuid.Nil, err
	}
	if err := q.RetireAssessmentVersions(ctx, qid); err != nil {
		return uuid.Nil, err
	}
	return q.PublishPromsVersion(ctx, db.PublishPromsVersionParams{QuestionnaireID: qid, Name: def.Name, Content: def.Content})
}
