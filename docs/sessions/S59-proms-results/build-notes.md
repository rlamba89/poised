# S59 build notes: PROMs results and the report

**Brief:** [brief.md](brief.md). **Answers:** [answers.md](answers.md) (Rahul chose the recommended option for all five questions, 13 Dec 2026).
**Plan:** C9, part 6 of 6 ([c9-documents-proms.md](../../plans/c9-documents-proms.md)). **Requirements:** PRM-05, PRM-06.
**Test plan for the tester:** [test-plan.md](test-plan.md).

Built in automatic mode (`make run-sessions FROM=S59`). Rahul isn't watching; anything needing him
would go in `questions.md` — **nothing did**.

## What was built

### 1. The change from baseline (PRM-05)

**`packages/clinical/src/promsResults.ts`** (new) holds the whole rule in one place:

- **`PROMS_MEASURES`**: per instrument, the **one number worth comparing** (EQ-5D-5L's index to 3
  places, an Oxford score out of 48), the **direction that means worse** (both "down": a fall), the
  name the review task uses, and **PRM-05's threshold** with its limits and its source.
- `promsValue` reads that number out of a form's stored result; `promsThresholds` is Preopsis's
  figures with the trust's over them; `promsReview` is the task rule; **`promsResults`** turns an
  episode's completed forms into one series per instrument, baseline first, each point with its
  score, its change and `muchWorse` / `noBaseline`.
- A trust's own **recovery check-in has no measure**: it is only ever asked after discharge (S57),
  so there is never a baseline to compare it with.

**Go holds the same measures** (`apps/api/internal/proms/measures.json`, written by
`npm run proms -w packages/clinical`) and the same arithmetic
(**`apps/api/internal/proms/results.go`**: `Value`, `Thresholds`, `CheckThresholds`, `Change`,
`Review`, `ReviewNote`, `ReviewTeam`), because the review task has to be written in the send's
transaction. The two sides are kept in step by the **shared cases**
`apps/api/internal/proms/testdata/results.json`, read by Go's `results_test.go` and by
`promsResults.test.ts` — the same trick as `internal/document/testdata/cases.json` (S54) and
`internal/evaluate/testdata/*.json` (S44).

**A drop is rounded as it is written before it is compared.** 0.57 − 0.5 is 0.06999999999999995 in
binary, which would print "fell by 0.070" and then make no task. Both sides round the same way, so
the decision always matches the number staff read, and a shared case covers it.

### 2. The settings (answers 1 and 2)

- **`proms.thresholds`** (trust level, new kind `promsThresholds`): one figure per instrument,
  `{}` by default — an instrument it doesn't name keeps Preopsis's figure. Its **limits** are
  checked by `proms.CheckThresholds` through the new `httpapi.checkPromsThresholds`, not in
  `settings`, because `internal/proms` imports `internal/settings` (for `Allowed`) and the import
  can't go both ways. `settings.Validate` checks only that the value is an object, exactly as S55's
  default document is checked in the route.
- **`proms.reviewTeam`** (hospital level, new kind `team`, `nurse` by default): who the review task
  goes to. Its three choices come with the setting definition, so the page draws a menu without a
  list of its own.
- **A stale save is a 409, as S46's ranges are**, and that check is now general:
  `settings.Def.Table()` says a setting is a whole table in one value, `Def.Changed` gives each one
  its own words, and `settingsPatch.staleTable` (was `staleRanges`) covers both.

### 3. The review task (answers 2)

`sendProms` → **`promsReviewTask`** (`httpapi/proms_forms.go`), in the send's transaction, where
S43's rule actions are. For a **follow-up** with a usable score and a usable baseline score for the
same instrument, if the fall reaches the threshold in force: **one task** for
`proms.ReviewTeam(settings)`, titled "Review PROMs: Oxford Hip Score fell by 12 since baseline", with
an automatic General notes line "Task added from the PROMs results for the Nurse team: …". **No
flag, and no message to the patient.**

Nothing happens for a baseline, a check-in, a score the evaluate service couldn't work out, an
Incomplete score on either side, or a patient with **no baseline** (question 3).

**Migration 00049** gives `tasks` a `created_by_proms` column (a unique partial index, so the same
form can never make two tasks) and replaces 00022's "a person **or** a rule" check with "a person, a
rule **or** the PROMs results — exactly one". The Tasks panel then says "**Added automatically from
the PROMs results**" rather than naming a rule.

### 4. The PROMs panel

`GET …/episodes/{eid}/proms` now carries `thresholds` and `reviewTeam`, and the panel draws a
**Results** section under the forms: one small table per instrument (time point, the measure's own
label, the change), a red **Much worse** badge on a follow-up that asked for a review, and a line
saying what counts as much worse and which team was asked. **No chart** (see "Decided by the
builder").

### 5. The report (PRM-06, answers 4)

`GET /api/o/{oid}/proms/report` and `…/proms/report.csv`
(**`apps/api/internal/httpapi/proms_report.go`**), both audited `proms.report`, both for whole-trust
super clinicians and admins while PROMs are on (`promsAccess`, so a hospital-scoped user is 403).
One procedure (the trust's own, else 404) and a range of **discharge dates** (at most 5 years);
grouped **per hospital and time point**, with Patients, Sent, Completed, Missed, Opted out, Not
sent, the completion rate and the average baseline, follow-up and change.

**A group of fewer than `MinReportGroup` (5) patients sends nothing but `suppressed: true`** — no
counts, no averages — so neither the page nor the CSV can leak them.

The query `PromsReportForms` returns **one row per follow-up form** with the episode's baseline
result beside it, and Go groups them, which keeps "which number is compared, and how it's rounded"
in `internal/proms` instead of written again as `result->>'score'` / `result->>'index'` in SQL. The
reply is grouped rows only, so it stays far inside Lambda's 6 MB.

The page is `…/proms/report` (**`PromsReportPage.tsx`**), linked from the PROMs page's heading, and
fetches **only when "Show the report" is pressed** — every read is an audit row.

### 6. The PROMs document block (answers 5)

A **`proms`** block in `DOCUMENT_BLOCKS` ("Each PROMs questionnaire's score at every time point, and
the change from baseline"), **not** in Preopsis's three templates, which are pre-operative. The
document page reads the episode's PROMs only when a block shows them (`needs().proms`), and
`DocInput.proms` is `null` where PROMs are off at the hospital, so the block says so rather than
looking empty. It draws as a rows block on the page and on paper, so S55's PDF needed one line each.

## The TypeScript Rahul must review

Three new browser files, all pure functions with unit tests; no React logic to follow:

- **`packages/clinical/src/promsResults.ts`** — the rule itself (above). The one thing worth reading
  is `PROMS_MEASURES`: it is the data Go's `measures.json` is written from, including **the three
  threshold figures and their sources**.
- **`apps/web/src/features/episodes/promsResults.ts`** — words only: "38 out of 48", "18 better than
  baseline", "No baseline", "A fall of 8 or more since baseline asks the Nurse team to review it.",
  and the document block's rows.
- **`apps/web/src/features/proms/report.ts`** — words only: a report cell, "fewer than 5", "80.0%",
  "+16.7 (better)".
- **`apps/web/src/features/settings/promsThresholds.ts`** — the thresholds editor's value: show every
  instrument, send only what differs from Preopsis's, and say whether anything changed (the same
  shape as S46's `obsRanges.ts`).

## Decided by the builder (automatic mode)

- **No line chart: the table only.** The brief allows a chart "no new chart library unless Mantine's
  is already in use; else the table only". `@mantine/charts` (and its `recharts` dependency) is
  **not** a dependency of `apps/web`, so the panel shows the table. Noted in `pending.md`.
- **"Sent" in the report means "the patient was asked"** (`episode_forms.opened_at` is set: the job
  opened the follow-up and dealt with its message), so the completion rate is completed ÷ asked. One
  nobody was asked for — not due yet, or the episode ended first — is counted in **Not sent** and
  never against the rate. A follow-up can't be answered before it opens (`followupOpen`), so
  Completed is always within Sent.
- **The thresholds' limits are checked in the handler, not in `settings`** (the import direction;
  see "The settings" above).
- **A trust's recovery check-in has no threshold and no task**, and isn't in the results or the
  averages (it is still counted in the report). It has no baseline by construction.
- **The report's averages are over the patients with both scores**, and the average change is the two
  averages' difference, so the three numbers always agree. They're written to one place more than
  the measure itself (1 decimal for an Oxford score, 3 for the index), so an average of whole scores
  isn't rounded away.
- **The report is audited** (`proms.report`). It is counts only, but it reads over patient data, so
  the safer choice in healthcare; the audit log's own CSV export is audited the same way.
- **The report's range is at most 5 years**, so one request's work is bounded. The page opens on the
  last year.
- **`make e2e` wasn't run and `e2e/` wasn't changed.** The brief says "J15 grows its last step only
  if S58 added the clock step; otherwise the integration tests carry it" — S58 added no clock step
  (its own build notes say J15 is unchanged), so the integration tests carry it and the manual test
  plan covers the panel, the report and the document block in a real browser. `make dev` isn't
  running in automatic mode (the conductor starts it for each test round), so the builder couldn't
  have run `make e2e` anyway.

## The thresholds' defaults (question 1)

A drop of this much or more from baseline is "much worse than baseline". **Every figure is made up
for testing until a clinician confirms it** — a go-live item, like the ASA guide and the ASA rules'
defaults. The sources are in `promsResults.ts` beside each figure, and the item is in `pending.md`.

| Instrument | Default | Where the figure comes from |
| --- | --- | --- |
| EQ-5D-5L | a fall of **0.07** in the index | The EQ-5D's minimally important difference is usually quoted at about 0.03–0.08 of the index; 0.07 is the figure most often used for the UK (Walters SJ, Brazier JE, *Qual Life Res* 2005;14:1523–32, which reports about 0.074 for the EQ-5D). |
| Oxford Hip Score | a fall of **8** points out of 48 | The Oxford scores' published "minimal important change" is of this order (Beard DJ et al., *J Clin Epidemiol* 2015;68:73–9, on meaningful change in the Oxford hip and knee scores). |
| Oxford Knee Score | a fall of **7** points out of 48 | The same paper; the knee score's figure is usually quoted a little lower than the hip's. |

**For the clinician to confirm at go-live:** the exact published figures (those papers give several,
by method), and whether a trust should start from them at all.

## Differences from the brief

- **The report has two columns the brief didn't name:** **Patients** (the group's size, which is what
  suppression is decided on, so the reader can see why a row says "fewer than 5") and **Not sent**
  (Patients − Sent), so the columns add up and the completion rate's denominator is obvious.
- **Nothing in `e2e/` changed** (see above).

## Automated tests

All written test-first.

- **`packages/clinical/src/promsResults.test.ts`** (20 cases): the measures, the value read from a
  stored result, the thresholds' fallback, the task rule **at, just under and just over** each
  threshold, no baseline, an Incomplete score, and `promsResults`' ordering, change and marks. One
  case reads the **shared** cases file and compares with Go's.
- **`apps/api/internal/proms/results_test.go`**: the same shared cases, the measures, `Value` over
  11 stored shapes, `Thresholds`, `CheckThresholds`' refusals, `ReviewTeam`, `Change`, `ReviewNote`,
  and that the setting's label and this package's refusals say the same thing.
- **`apps/api/internal/settings/settings_test.go`**: the thresholds' shape check and the review
  team's choice, levels and defaults.
- **`apps/api/internal/document/document_test.go`**: eleven blocks now, the PROMs block passes the
  check, and **no platform template holds it**.
- **`apps/api/internal/httpapi/proms_results_integration_test.go`** (new): the review task (much
  worse → one task, note, worklist, no message, no flag; just inside the threshold → nothing; no
  baseline; an Incomplete score either side; a baseline never makes one; the evaluate service failing
  makes none and the send still goes through), the trust's own threshold and the hospital's team,
  the panel's thresholds, and the **report's five cases** (happy path with a hand calculation,
  fewer-than-5 suppression, no sign-in, wrong role — a hospital-scoped clinician and a whole-trust
  clinician, another trust's data, invalid input) plus an empty range, the audit row, and the CSV
  (headers, the numbers, "fewer than 5" in every column of a small group, and no patient anywhere).
- **`apps/api/internal/httpapi/settings_integration_test.go`**: the thresholds' five cases and the
  review team's.
- **Web (Vitest):** `features/episodes/promsResults.test.ts` (11), `features/proms/report.test.ts`
  (6), `features/settings/promsThresholds.test.ts` (5), the new `routes.test.ts` case, the task
  history's new line, and `documents/templates.test.ts`'s `needs().proms`.
- **`internal/evaluate`'s Recorder** gained `PromsResultFor(form, result)`, so an integration test
  can hand over a real score (the recorder never scores).

### Results

```
make lint              clean (go vet with the integration tag, tsc in all three workspaces)
make test              Go: 32 packages ok, 0 failures
                       Vitest: apps/web 553, packages/clinical 752, apps/evaluate 31 — all passed
                       CDK 148 passed, conductor 47 passed
make test-integration  35 packages ok, 0 failures
make e2e               not run (nothing in e2e/ changed; make dev isn't running in automatic mode)
```

`make migrate` → `make migrate-down` → `make migrate` runs clean, so 00049 rolls back and forward.

## Suggested commits

One per step, each with its tests:

1. **`clinical: the change from baseline and the review rule (S59, PRM-05)`** —
   `packages/clinical/src/promsResults.ts` + test, `index.ts`, `scripts/proms.mjs`,
   `apps/api/internal/proms/measures.json`, `apps/api/internal/proms/testdata/results.json`.
2. **`api: PROMs results, the thresholds and the review task (S59, PRM-05)`** —
   `internal/proms/results.go` + test, `internal/settings` (the two new kinds, `Def.Table`,
   `Def.Changed`) + test, migration 00049, `db/queries/{proms,tasks}.sql` + generated `internal/db`,
   `internal/httpapi/{proms_forms.go,trust_settings.go}`, `internal/evaluate`'s `PromsResultFor`,
   `internal/httpapi/proms_results_integration_test.go`,
   `internal/httpapi/settings_integration_test.go`.
3. **`api: the PROMs report and its CSV (S59, PRM-06)`** — `internal/httpapi/proms_report.go`,
   the two routes and the audit label, the report query, and the report's integration cases.
4. **`web: the results table, the thresholds, the report page and the PROMs document block (S59)`** —
   `features/episodes/promsResults.ts` + test, `PromsPanel.tsx`, `promsWords.ts`, `tasks.ts` + test,
   `features/settings/promsThresholds.ts` + test, `SettingsPage.tsx`, `features/admin/types.ts`,
   `features/proms/{report.ts,report.test.ts,PromsReportPage.tsx,PromsPage.tsx}`,
   `pages/hospital/Proms.tsx`, `routes.tsx` + test, `packages/clinical/src/documents.ts` + test,
   `apps/api/internal/document/{list.json,document_test.go}`, `features/documents/*`.
5. **`docs: S59`** — CLAUDE.md, decisions.md, pending.md, saas-requirements §11, the C9 plan, and
   both status tables, plus this session's folder.

## Hand checks for Rahul

None found so far. The tester can reach everything in a browser.

## Test report 1 (13 Dec 2026): 19 passed, 2 failed, 1 blocked

Both failures were real and are fixed test-first, with two of the tester's "found while exploring"
notes taken as well.

### F-1 — the stale-save refusal on Settings had no Reload button

The refusal's words were right, but the admin had to reload by hand. **The 409 now carries
`code: "stale"`** (`trust_settings.go`), as every other stale save in the API does, and the Settings
page uses the shared **`SaveError`** with a **Reload** button (`@/features/episodes/StatusControl`,
as `TemplateEditor` already does). Reload reads the settings again and starts the form from them, so
the admin sees the other person's change and makes theirs again. **This fixes S46's observation
ranges too** — the two share `settingsPatch.staleTable` and the one Settings page.

- Test first: both stale cases in `settings_integration_test.go` (the ranges' and the thresholds')
  now assert `"code":"stale"` in the body. Red, then green.
- The Reload button itself is a browser check (the web app has no component tests for this page, as
  with every other `SaveError`), so **T-09 now says to press Reload** and what to expect.

### F-2 — the CSV wrote Average change as text (`'-6.0`)

`csvSafe` (the CSV-injection guard shared with the audit export) prefixes any cell starting with
`= + - @` with an apostrophe, which a spreadsheet then holds as text. That is right for a name, but
the PROMs report's **average change is negative on every "worse" row** — the one column a reader
wants to total, sort or chart.

**`csvSafe` now leaves a plain number alone** (`^-?[0-9]+(\.[0-9]+)?$`): a spreadsheet reads `-6.0`
as the number it is and can never run it as a formula. Everything else is defused exactly as before,
including `-1+SUM(A1:A9)`, `-6.0 (worse)`, `+447700900123` and `=HYPERLINK(…)`.

- Test first: `TestCsvSafe` (`internal/httpapi/audit_test.go`) over 14 cells — red on the three
  plain negatives, green after.
- `TestPromsReportCSV` now uses **baseline 40** with follow-ups 38, 34, 42, 30, 36, so the group's
  average change is **−4.0** and the CSV has a negative number in it at all (the old fixture's
  change was +6.0, which is why the guard was never caught). Every number column of an unsuppressed
  row must now parse as a number. Checked red against the old `csvSafe`, then green.

### Two of the tester's exploration notes, taken as well

- **The report page offered itself to a hospital-scoped clinician** (the boxes and the whole trust's
  procedure menu loaded; only **Show the report** was refused). `PromsReportPage` now checks
  `canSeeProms` and shows the API's own words — "Only super clinicians and admins of the whole trust
  can see its PROMs." — with nothing else on the page, as the Settings page does for an admin-only
  page. No API change: Go refused it already.
- **The template editor's sample PROMs row promised something a real document never holds**
  ("EQ-5D-5L, before the operation — Index 0.512 · Health today 55 out of 100"), because
  `promsDocRows` writes only the measure and the change. The sample is now an EQ-5D-5L baseline and
  follow-up pair in the real wording, with a new `documents.test.ts` case (red, then green) holding
  every sample row to the shape a real one has.

### Reported but not changed

- **`1e1` is accepted in a threshold box and saves as 10.** The value saved *is* a whole number in
  range, so the setting is right and the refusals ("a number from 1 to 48, as a whole number") only
  ever fire on a value that really is refused. Tightening how the browser's number box parses
  exponent notation would be a change to every number field in the app, not to this session.
- **The CSV's filename time is the hospital's, not the tester's** (06:44 London, as the audit log's
  export is). That is A-20.
- **In dev some requests are made twice** (React StrictMode).

### The test plan after the report

- **T-09, T-12, T-13 and T-15** now say what the four fixes change.
- **T-10 and T-11** had a real wrinkle: the report groups per hospital, questionnaire and time
  point, so the episodes made in T-02…T-08 land in T-10's own group and its stated "Patients 5"
  can't be reached with the page's default range. The plan now says to discharge T-10's five and
  T-11's two on **yesterday** and to ask for **yesterday only**, with a note saying why, plus a
  by-hand check of the default range. **No product fault** — the tester reached the same numbers.

### Results after the fixes

```
make lint              clean
make test              Go: every package ok; Vitest: apps/web 553, packages/clinical 753, apps/evaluate 31;
                       CDK 148, conductor 47 — all passed
make test-integration  35 packages ok, 0 failures
make e2e               not run (nothing in e2e/ changed; make dev is the conductor's in automatic mode)
```

### Suggested commits (added to the five above)

6. **`api: the stale settings refusal carries code stale, and a plain number stays a number in a CSV (S59 report 1)`** —
   `internal/httpapi/{trust_settings.go,audit.go,audit_test.go}`,
   `internal/httpapi/{settings,proms_results}_integration_test.go`.
7. **`web: Reload on a stale settings save, the report's refusal up front, and an honest PROMs sample (S59 report 1)`** —
   `features/settings/SettingsPage.tsx`, `features/proms/PromsReportPage.tsx`,
   `packages/clinical/src/documents.ts` + test.

## Hand checks for Rahul

1. **The patient's home at phone width (390×844)** (test report 1, R-05, Blocked): the tester
   couldn't resize its Chrome window, and checked the content instead — the home says nothing about
   scores, changes or tasks, which is what this session asks of it. Please open the patient's home at
   390 px and confirm nothing is cut off and there's no sideways scrolling. Nothing in this session
   changed the patient's pages, so this is a look, not a fix.
2. **Printing a document from a real mouse click** (the tester's scripted click is blocked as a
   pop-up; the app says so clearly). The PDF itself, its contents and the download were all checked.

## Test report 2 (13 Dec 2026): 23 passed, 0 failed, 0 blocked

**All passed, and nothing needed changing.** Report 1's F-1 and F-2 are confirmed fixed (the stale
settings save shows the shared **Reload** button and keeps the other admin's change; the CSV's
average change is a plain `-6.0` that a spreadsheet reads as a number), both of its exploring fixes
are confirmed (a hospital-scoped clinician gets only the refusal on the report page, with no menu,
no date boxes and no button; the template editor's sample PROMs rows are the shape a real one has),
and its **blocked** case is cleared: the tester rendered the patient's home at a real **390×844** in
the repo's own Playwright — no sideways scrolling, nothing cut off, and nothing about scores,
changes or tasks.

Its "found while exploring" notes are all about driving the UI (the report's Procedure field is a
searchable combobox, not a `<select>`; the Add task form's Team menu is a plain `<select>`; Tab and
Enter reach **Show the report**), not faults. **No code changed because of report 2**, so the
suggested commits are unchanged.

**One thing for the environment, not the product:** the database had been re-seeded between the two
rounds, which puts PROMs **off** for Trust A, the thresholds back at Preopsis's and Total hip
replacement's PROMs plan back at **180 days** (`make seed` leaves every trust and hospital with no
settings of their own, by design). The tester redid Setup step 1 and left the plan at 180 days;
`test-plan.md` now says to check both before making episodes.

## Hand checks for Rahul

**None.** Both of report 1's hand checks were done in report 2:

1. **The patient's home at 390×844** — rendered in the repo's own Playwright, signing in as a patient
   through `/signin` and the captured link; `scrollWidth === clientWidth === 390`.
2. **Printing a document** — **Print** opens the PDF in a new browser tab, which Chrome puts outside
   the extension's tab group, so the tester confirmed it by its **`document.print`** audit row
   ("Printed or downloaded “PROMs letter”") and by the identical PDF from **Download PDF**, whose
   rendered page was checked. Worth one look with a real mouse if you want the opened tab itself
   seen, but nothing is unproven.

## Status

**Built and tested 13 Dec 2026. Test report 2: all passed (23 of 23, 0 blocked), nothing to fix.**
Ready for `/verify-session S59`. All automated tests pass:

```
make lint              clean
make test              Go: every package ok; Vitest: apps/web 553, packages/clinical 753, apps/evaluate 31;
                       CDK 148, conductor 47 — all passed
make test-integration  35 packages ok, 0 failures
make e2e               not run (nothing in e2e/ changed; make dev is the conductor's in automatic mode)
```
