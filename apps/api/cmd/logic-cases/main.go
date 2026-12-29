// Command logic-cases prints every published and draft questionnaire version, with its Question
// Sets and its ASA rules, as JSON on stdout (plan C10, session S66; OPS-04, NFR-14).
//
// It is the database half of the release check: `make logic-check` (tools/logic-check) runs each
// version's saved test cases, and the shared fixtures, on the last release's build of
// packages/clinical and on this one, and lists every HQ whose result differs. Go can't run them
// itself — a test case is SurveyJS, and Go never evaluates it (CLAUDE.md's key rule) — so this
// command only reads the rows and hands them over.
//
// It changes nothing, and it is read-only in every environment:
//
//	DATABASE_URL=… go run ./cmd/logic-cases > cases.json
package main

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/logic"
)

// set is one Question Set of a version, as stored (clinician-only parts too: a clinician score can
// use the patient's answers, so the check must see the whole thing, as the evaluate service does).
type set struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Audience string          `json:"audience"`
	Content  json.RawMessage `json:"content"`
}

// version is one published or draft version: enough to name it in the report, and to run its cases.
type version struct {
	Trust         string          `json:"trust"`
	Questionnaire string          `json:"questionnaire"`
	Version       int32           `json:"version"`
	Status        string          `json:"status"`
	Logic         int             `json:"logic"`
	Rules         json.RawMessage `json:"rules"`
	Sets          []set           `json:"sets"`
}

type out struct {
	About string `json:"about"`
	Logic int    `json:"logic"` // the clinical logic number this build works results out with
	// Versions are the published and draft versions that hold at least one test case; WithoutCases
	// counts the ones that hold none, which nothing checks.
	Versions     []version `json:"versions"`
	WithoutCases int64     `json:"versionsWithoutCases"`
}

const about = "Every published and draft questionnaire version with its Question Sets and ASA rules, " +
	"for the release check (S66). Written by apps/api/cmd/logic-cases; read by tools/logic-check."

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL is not set (copy .env.example to .env)")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer pool.Close()
	q := db.New(pool)
	cases, err := collect(ctx, q)
	if err != nil {
		log.Fatal(err)
	}
	all, err := q.CountLogicVersions(ctx)
	if err != nil {
		log.Fatal(err)
	}
	raw, err := json.Marshal(out{About: about, Logic: logic.Current(), Versions: cases, WithoutCases: all - int64(len(cases))})
	if err != nil {
		log.Fatal(err)
	}
	if _, err := os.Stdout.Write(append(raw, '\n')); err != nil {
		log.Fatal(err)
	}
}

// collect reads every published and draft version with its Question Sets, in the order the report
// lists them (trust, then questionnaire, then version).
func collect(ctx context.Context, q db.Querier) ([]version, error) {
	rows, err := q.ListLogicVersions(ctx)
	if err != nil {
		return nil, err
	}
	versions := make([]version, 0, len(rows))
	for _, r := range rows {
		chapters, err := q.ListVersionChapters(ctx, r.ID)
		if err != nil {
			return nil, err
		}
		v := version{Trust: r.Trust, Questionnaire: r.QuestionnaireName, Version: r.VersionNo,
			Status: r.Status, Logic: logic.Of(int(r.Logic)), Rules: r.Rules, Sets: make([]set, 0, len(chapters))}
		for _, c := range chapters {
			v.Sets = append(v.Sets, set{ID: c.ID.String(), Name: c.Name, Audience: c.Audience, Content: c.Content})
		}
		versions = append(versions, v)
	}
	return versions, nil
}
