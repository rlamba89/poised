// Command qa-clean removes what the end-to-end journeys left in QA's database: every run adds
// about a hundred questionnaires, patients and episodes, and nothing ever took them away, so every
// list and check on QA read more each time (1 Jan 2027, Neon's transfer allowance). QA only: it
// refuses any other stage.
//
//	qa-clean          make qa-clean: says what would go, and changes nothing
//	qa-clean -apply   the pipeline, before each run of the journeys: removes it
//
// It removes only rows whose name carries the journeys' own stamp (e2e/support.py's unique(), for
// example "3112 153816 89a1"), so nothing a person made by hand is touched, and it leaves a stamped
// row that something else still uses. It never touches the audit log, and so leaves the trusts, the
// staff and the document templates the log names.
//
// The environment (infra/scripts/qa-clean.sh sets it): STAGE and DATABASE_URL.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// stamp is what e2e/support.py's unique() writes: day and month, time, four hex digits.
const stamp = `[0-9]{4} [0-9]{6} [0-9a-f]{4}`

// removal is how many of one kind of row went.
type removal struct {
	What  string
	Count int64
}

// steps run in this order, because a later one removes only what nothing uses any more. Everything
// an episode holds (answers, notes, tasks, observations, files' rows, links) goes with it; the
// stored files themselves go with the daily housekeeping job. Each $1 is the stamp.
var steps = []struct{ what, sql string }{
	{"episodes", `DELETE FROM episodes e USING patients p
		WHERE p.id = e.patient_id AND (p.last_name ~ $1 OR p.first_name ~ $1)`},
	{"", `CREATE TEMP TABLE clean_accounts ON COMMIT DROP AS
		SELECT DISTINCT account_id AS id FROM patients WHERE account_id IS NOT NULL AND (last_name ~ $1 OR first_name ~ $1)`},
	{"patients", `DELETE FROM patients WHERE last_name ~ $1 OR first_name ~ $1`},
	{"", `DELETE FROM clean_accounts c WHERE $1 <> '' AND EXISTS (SELECT 1 FROM patients p WHERE p.account_id = c.id)`},
	{"", `DELETE FROM patient_sessions s USING clean_accounts c WHERE $1 <> '' AND s.account_id = c.id`},
	{"", `DELETE FROM login_links l USING clean_accounts c WHERE $1 <> '' AND l.account_id = c.id`},
	{"patient accounts", `DELETE FROM patient_accounts a USING clean_accounts c WHERE $1 <> '' AND a.id = c.id`},
	{"procedures", `DELETE FROM procedures p WHERE p.name ~ $1
		AND NOT EXISTS (SELECT 1 FROM episodes e WHERE e.procedure_id = p.id)`},
	{"pathways", `DELETE FROM pathways w WHERE w.name ~ $1
		AND NOT EXISTS (SELECT 1 FROM procedures p WHERE p.pathway_id = w.id)`},
	// A questionnaire may also be named in JSON: a hospital's default HQ, a check-in in a pathway.
	{"questionnaires", `DELETE FROM questionnaires q WHERE q.org_id IS NOT NULL AND q.name ~ $1
		AND NOT EXISTS (SELECT 1 FROM questionnaire_versions v JOIN episode_forms f ON f.version_id = v.id WHERE v.questionnaire_id = q.id)
		AND NOT EXISTS (SELECT 1 FROM procedures p WHERE p.default_questionnaire_id = q.id)
		AND NOT EXISTS (SELECT 1 FROM hospitals h WHERE strpos(h.settings::text, q.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM orgs o WHERE strpos(o.settings::text, q.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM pathways w WHERE strpos(w.steps::text, q.id::text) > 0)`},
	{"content items", `DELETE FROM content_items c WHERE c.title ~ $1
		AND NOT EXISTS (SELECT 1 FROM episode_info_items i WHERE i.content_item_id = c.id)
		AND NOT EXISTS (SELECT 1 FROM procedures p WHERE strpos(p.info_content::text, c.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM pathways w WHERE strpos(w.steps::text, c.id::text) > 0)
		AND NOT EXISTS (SELECT 1 FROM chapters ch WHERE strpos(ch.content::text, c.id::text) > 0)`},
}

func main() {
	log.SetFlags(0)
	apply := flag.Bool("apply", false, "remove the rows (without it, only say what would go)")
	flag.Parse()
	if err := allowed(os.Getenv("STAGE")); err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("qa-clean: DATABASE_URL can't be read") // never the URL itself
	}
	defer pool.Close()
	removed, err := clean(ctx, pool, *apply)
	if err != nil {
		log.Fatalf("qa-clean: %v", err)
	}
	if *apply {
		fmt.Println("qa-clean: removed what earlier test runs left:")
	} else {
		fmt.Println("qa-clean: a preview, nothing was changed. This would go:")
	}
	for _, r := range removed {
		fmt.Printf("  %6d %s\n", r.Count, r.What)
	}
}

// allowed refuses every stage but QA: the rows are made up there, and nowhere else.
func allowed(stage string) error {
	if stage != "qa" {
		return fmt.Errorf("qa-clean: for QA only, and this is stage %q", stage)
	}
	return nil
}

// clean removes the journeys' rows in one transaction, all or nothing, and says how many of each
// went. Without apply it's undone at the end, so the preview's numbers are what apply would do.
func clean(ctx context.Context, pool *pgxpool.Pool, apply bool) ([]removal, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }() // after a commit this does nothing
	var out []removal
	for _, s := range steps {
		// Simple protocol: CREATE TABLE AS takes no bound parameter.
		tag, err := tx.Exec(ctx, s.sql, pgx.QueryExecModeSimpleProtocol, stamp)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.what, err)
		}
		if s.what != "" {
			out = append(out, removal{s.what, tag.RowsAffected()})
		}
	}
	if !apply {
		return out, nil
	}
	return out, tx.Commit(ctx)
}
