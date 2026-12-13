# S59 verification

## Verification 1 (13 Dec 2026): **Verified**

Reviewed the whole working tree against [brief.md](brief.md), [answers.md](answers.md), the C9 plan
and [build-notes.md](build-notes.md); ran every automated test; spot-checked the riskiest parts in a
real browser and against the database. **No findings.** Rahul wasn't watching (automatic mode), so
nothing was asked.

### Scope: everything the brief asked for is there, and nothing big that it didn't

| The brief | Where | Verified |
| --- | --- | --- |
| `promsResults`, the change from baseline, the review rule | `packages/clinical/src/promsResults.ts`, Go's `internal/proms/results.go`, shared cases `internal/proms/testdata/results.json` | Yes; both sides read the same cases, and `measures.json` is written by `npm run proms` with a test that fails if it drifts |
| The task when a follow-up is sent, in S43's place, not twice | `httpapi/proms_forms.go`'s `promsReviewTask`, inside `sendProms`'s transaction; `tasks.created_by_proms` unique (migration 00049) | Yes |
| The thresholds (trust, within limits, stale → 409) and `proms.reviewTeam` | `internal/settings` + `httpapi.checkPromsThresholds`; `settingsPatch.staleTable` | Yes; checked live (below) |
| The panel's per-instrument table, no chart | `PromsPanel.tsx`'s `Results`, `features/episodes/promsResults.ts` | Yes; `@mantine/charts` really isn't a dependency, so the brief's own condition rules the chart out |
| The report + CSV, trust-scoped, hospital-scoped user refused, five cases, suppression in Go | `httpapi/proms_report.go`, `PromsReportForms`, `PromsReportPage.tsx` | Yes |
| The PROMs document block | `documents.ts`, `internal/document/list.json`, `input.ts`, `paper.ts`, `DocumentView.tsx` | Yes; and it is **not** in Preopsis's three templates (a test asserts it) |
| Docs: CLAUDE.md, decisions.md, pending.md, §11, the plan and both tables | all updated | Yes (the two tables and the plan's status are this verification's own commit) |

The two extras the build notes declare (the report's **Patients** and **Not sent** columns) are
small and make the other columns readable; nothing else is beyond the brief. `e2e/` is unchanged,
which the brief allows because S58 added no clock step.

### Tests first, and the five cases

- Route tests: `proms_results_integration_test.go` carries the report's happy path with a hand
  calculation, no sign-in (401), wrong role (a hospital-scoped clinician **and** a whole-trust
  clinician, 403), another trust's data (404 both ways), and invalid input (six shapes), plus the
  empty range, the audit row and the CSV. `settings_integration_test.go` grows the thresholds' and
  the review team's five cases.
- Unit tests: `promsResults.test.ts` (20 cases, including at / just under / just over each
  threshold, no baseline and Incomplete) and `internal/proms/results_test.go` over the same shared
  cases.
- The two fixes from test report 1 were both written test-first: `TestCsvSafe` over 14 cells, and
  `"code":"stale"` asserted in both stale settings cases.

### Tenant isolation, A-20, security

- `PromsReportForms` is `e.org_id = $1`, and the procedure is read with `GetProcedure(id, org_id)`,
  so another trust's id is a 404 before any row is read. `promsAccess` refuses anyone below a
  whole-trust super clinician, so a hospital-scoped user can't reach it at all.
- `PromsBaselineResult` is scoped to the episode and its own instrument; the thresholds and the team
  are read from that episode's trust and hospital.
- The report's reply is grouped rows only — no episode, no patient, no name — and the CSV is built
  from the same suppressed rows, so a small group can't leak through it.
- The A-20 grep prints nothing outside comments, config, seed and tests;
  `go test ./internal/repocheck` passes.
- `csvSafe`'s change is narrow and checked: only a cell that is **wholly** a number
  (`^-?[0-9]+(\.[0-9]+)?$`) escapes the apostrophe, so `-1+SUM(A1:A9)`, `-6.0 (worse)`, `+44…`,
  `=HYPERLINK(…)`, a tab and a carriage return are all still defused.

### Test results

```
make lint              clean
make test              Go 32 packages ok; Vitest apps/web 553, packages/clinical 753, apps/evaluate 31;
                       CDK 148; conductor 47 — all passed
make test-integration  35 packages ok, 0 failures
make e2e               not run (nothing in e2e/ changed this session)
```

### Spot checks in the browser and against the database (Chrome, `make dev`)

1. **The Results table and the task.** Episode MTS59 K Lambdapat (Hospital A1): Oxford Hip Score
   48 → 36 at 7 days, "12 worse than baseline" with a red **Much worse**, EQ-5D-5L's baseline alone
   with "—", and the line "A fall of 8 or more since baseline asks the Nurse team to review it."
   The task reads "Review PROMs: Oxford Hip Score fell by 12 since baseline" with **"Added
   automatically from the PROMs results"**, and the General notes carry the automatic line. No flag,
   and nothing new on the patient's side.
2. **The report's numbers, against a hand calculation in SQL.** Total hip replacement, discharged
   1–13 Dec: every cell matched a query written independently — A1 / Oxford Hip / 7 days: 11
   patients, 11 sent, 10 completed, 0 missed, 0 opted out, 0 not sent, **90.9%**, 9 scores compared,
   42.7 → 42.7, **0.0 (no change)**; A1 / EQ-5D-5L / 180 days: 14, 9, 3, 4, 0, 5, **33.3%**. The
   two rows where my raw SQL and the page differ are the documented rule and are right: a form the
   patient was **never asked for** (`opened_at` NULL) is **Not sent**, never Missed and never
   against the rate. Both of Hospital A2's groups (2 patients) are **"fewer than 5"** in every
   column.
3. **The CSV.** `…/proms/report.csv` returned exactly the page's rows: a header line, no patient
   anywhere, `fewer than 5` in all eleven number columns of each small group, and the averages as
   plain numbers (`90.9`, `42.7`, `0.0`, `1.000`) that a spreadsheet can total — F-2's fix holding.
4. **Who may read it.** Live, on the same report: Alex Author (whole-trust super clinician) **200**,
   Cara Clinician and Val Clinician (hospital-scoped) **403** with "Only super clinicians and admins
   of the whole trust can see its PROMs.", Bea Author (Trust B) **404 "Trust not found."**, nobody
   signed in **401**. In the browser, Cara typing the report's URL gets that refusal **alone** — no
   procedure menu, no date boxes, no button.
5. **The settings.** The new **PROMs results** group draws the three threshold boxes (each with its
   units, its limits and Preopsis's figure) and the review team's menu, showing **Nurse** while it
   follows Preopsis. Live refusals: 60 → "Oxford Hip Score: enter a number from 1 to 48."; 8.5 →
   "…, as a whole number."; an unknown instrument → "“nope” isn't an instrument with a threshold.";
   a bad team → "PROMs review team: choose the team: Nurse, Anaesthetist, Admin."; a second save
   with the stale `loaded` → **409 `{"code":"stale", …}`**, which is what gives the page its Reload
   button (F-1's fix). The threshold I set while testing was put back to Preopsis's afterwards.
6. **The document block.** The "PROMs letter" template on the same episode draws a **PROMs** section
   with "EQ-5D-5L, before the operation — Index 1.000", "Oxford Hip Score, before the operation —
   Score 48 out of 48" and "Oxford Hip Score, 7 days after discharge — Score 36 out of 48 · 12 worse
   than baseline".

*(The database had been re-seeded since test report 2, which switches PROMs off for Trust A, so
Setup step 1 was done again as Sam Superadmin before these checks.)*

### Findings

**None.** Two things were written to [pending.md](../../pending.md) rather than held against this
session, because neither can be reached by anything built today:

- `tasks.created_by_proms`'s `ON DELETE SET NULL` (migration 00049) can never actually run: setting
  it to NULL leaves a task with no creator at all, which `tasks_creator_check` refuses, so the
  delete errors instead of keeping the task. Nothing deletes a submitted follow-up or an episode
  today — I confirmed the refusal in a rolled-back transaction — but **C10's retention deletion will
  meet it**.
- The report's "Patients" counts **episodes**, and suppression is decided on that count alone, so an
  unsuppressed group whose "Scores compared" is 1 shows one patient's two scores as the averages.
  Both follow the brief's own wording, and the report is only for the trust's own whole-trust super
  clinicians and admins, who can open any of those episodes anyway.

### Hand checks for Rahul

**None.** Test report 2 cleared both of report 1's (the patient's home at 390×844 in the repo's own
Playwright, and the printed document by its `document.print` audit row and the identical
**Download PDF**).

### Commits (made locally, never pushed)

The build notes' five steps, with report 1's two fix commits folded into the steps whose files they
change (`csvSafe` with the report, the stale 409 with the settings, the Reload button and the
report page's refusal with the web step), each named in its own message:

1. `clinical: the change from baseline and the review rule (S59, PRM-05)`
2. `api: PROMs results, the thresholds and the review task (S59, PRM-05)`
3. `api: the PROMs report and its CSV (S59, PRM-06)`
4. `web: the results table, the thresholds, the report page and the PROMs document block (S59)`
5. `docs: S59, and C9 done`

One file spans steps 2 and 3 — `proms_results_integration_test.go` holds both the review task's
cases and the report's — so it goes with step 3, and both messages say so.

**Next:** C9 is done, and S59 was the last session in
[docs/sessions/README.md](../README.md). The next plan is **C10 (Go-live)**, which hasn't been split
into sessions yet — that split is the next piece of work with Rahul, and the session prompt
`/build-session S60` follows it.
