# S73 verification

## Verification 3 — 30 December 2026 (automatic mode, run by the conductor)

**Verdict: Verified.** Verification 2's **F-2** is fixed at its root — the migration's own backfill
now follows the `corrects` chain — and the fix is proved three ways: a test of the **real** migration
statement, a unit case for the shape the old backfill left, and the live database (**0** split
corrections of **876**, **0** entries left without a value that counts). Verification 1's **F-1**
still holds. Nothing new is blocking; every automated test is green, including a **full** `make e2e`.

### The two earlier findings, re-proved here

- **F-2 (the backfill).** `00056_observation_entries.sql:17` is now a `WITH RECURSIVE` walk from
  every reading that corrects nothing, so a correction — however long the chain — takes the entry of
  the reading it corrects. `observations_corrects_idx` is unique, so a chain can never fan out or
  loop, and the FK guarantees every row reaches a root, which is what lets `SET NOT NULL` stand.
  - **The migration itself is now tested** (`apitest.TestObservationEntriesMigration`,
    `migrations_integration_test.go:1050`): a database migrated to 55, pre-S73 rows inserted (a
    height alone, a weight corrected **twice**, and a reading entered in error), then 56 run — each
    row's entry asserted, Down checked. The old test only copied the statement into itself, which is
    exactly why a wrong statement passed; this one runs the file.
  - **`recordTable` can no longer put those words to a clinician** (`records.ts:103`): an entry with
    no counting value goes to `inError` **only** when one of its readings carries `errorAt`, and a
    cell's `corrected` chain is looked for among all the box's readings (`records.ts:74`), so the
    history is whole wherever a correction sits. The new case (`records.test.ts:120`) walks the
    exact shape the old backfill left: one column, 140 in the history, **nothing** in `inError`.
  - **On this machine** (`make dev`'s database):
    `SELECT count(*) … WHERE o.entry_id <> p.entry_id` over `corrects` → **0** of **876**
    corrections; entries with no counting value and nothing marked → **0**. In the browser, Cara on
    `e661cfdf…` (the episode verification 2 failed on): one column, **Weight (kg) 55.0** with
    `CORRECTED`, **no** "entry entered in error" line anywhere, the history showing 60.0 struck
    through with its reason, **Hospital BMI 19** from the corrected value, and the POA Summary's
    Clinical records section saying the same. On archived `0141528a…` the three-link chain reads
    90.0 `CORRECTED` with 381.0, 90.0 and 100.0 under it, each with its own reason, and the one
    entry really marked in error is the only thing in the in-error list.
- **F-1 (a column's …).** `columnEntries` (`features/episodes/observations.ts:103`) turns a column
  back into its entries, each named, each marked on its own, and the panel re-finds its column by
  any of the ids it was opened on. Report 3's exploring item (two entries of one **minute**, which
  every pre-S73 episode has) is fixed by `entryCountNote` and `entryActionNames`, and I read them
  live on `e661cfdf…`: the note says "This column holds 2 entries. Each is marked on its own."
  (no false "measured at different times") and the two buttons carry
  `…: measured 30/12/2026, 10:34, Height (cm): 170.0` and `…, Weight (kg): 55.0`.

### Checked and sound

- **Scope.** Everything the brief asks for, and nothing big it didn't: the boxes and lines as a
  value (`internal/observation/records.go`), the ten blood lines with units, usual ranges and hard
  limits, `LevelOf`/`levelOf` kept in step by `testdata/levels.json` (16 cases, both kinds of range,
  every edge, every sex, no sex at all), `entry_id` (migration 00056) with the trigger rebuilt
  around it, the one-entry POST, the whole-entry error route, the table with Show all lines and a
  named focusable sticky scroll box, the POA Summary section, the document block's `boxes` option
  with `whenMissing: ["vitals"]`, the Settings bands per sex, and "Clinical records" everywhere the
  old word was. The builder's own decisions are in `build-notes.md` and `decisions.md`.
- **Tests first.** Both routes have the five cases (`observations_integration_test.go:142` and
  `:694`: happy path, 401, the trust's other hospital 404, another trust 404, invalid input), plus
  feature-off 403, cancelled/archived 409, the audit row, an entry id of another episode 404, the
  double-mark 409, a corrected value keeping its own history inside a marked entry, and the
  migration run again over corrected and in-error rows. Logic has unit tests on both sides; J12 is
  rewritten and widened (23 cases), and the accessibility journey opens the new form and a cell's
  history and runs axe on both.
- **Tenant isolation.** `EntryCounts` and `MarkEntryInError` are scoped by `episode_id` under
  `loadEpisode`, which is hospital-scoped; `observations.sql` adds no unscoped query. Proved live:
  Val Clinician (Hospital A2) gets **404** on the GET, the entry POST **and** the new entry-error
  route for a Hospital A1 episode.
- **Ranges.** `CheckRanges` refuses bands on a line that has none, a band missing on a line that has
  them, and a band outside the hard limits, so a `BySex` line always carries all four and `LevelOf`'s
  pointer dereference can't be reached; `rangeOf` takes exactly the six limits such a line needs and
  tolerates the plain pair, which `Normalise` sets again. `limitsOf` (the Settings table) and
  `limitsFor` (the draft and the save) agree because Preopsis's own defaults carry `maleMin` for
  exactly the `BySex` lines.
- **A-20.** Of the S73 files, only two pre-existing test lines match
  `eu-west-2|Europe/London|en-GB|\+44`, and the diff adds none. The blood units are the UK's *stored*
  ones, with the display-unit gap written up in `pending.md`.
- **Security.** No secrets; no patient data in logs or messages (clinical records send none); the
  routes are staff-only; `inPlace` refuses every non-GET for Preopsis support and
  `TestSupportIsRefusedEveryChange` walks `router.go`, so the new route is covered without being
  named.
- **Docs.** `docs/plans/README.md` (C11), `docs/plans/c11-patient-services.md`,
  `docs/sessions/README.md`, `decisions.md` (30 Dec, with the 31 Oct 409 wording corrected in place)
  and `pending.md` are all updated; `apps/web/AGENTS.md` and `CLAUDE.md` follow the rename.
  `go test ./internal/repocheck` passes.

### Smaller notes (not blocking, recorded rather than fixed)

1. `observationTables(view, error, sex)` returns the "Couldn't be loaded" row as a **vitals** table
   (`features/documents/input.ts:58`), so a template showing Blood results only would say "No
   clinical records entered." instead of saying the load failed. Cosmetic, on an error path; raised
   by verifications 1 and 2 as well.
2. **A column is grouped by the *browser's* day, not the hospital's.** `boxTables` passes
   `formatDay`, which uses the browser's time zone, while its own comment and `recordTable`'s say
   "at the hospital". For staff at the hospital they are the same; a clinician reading from another
   time zone could see one hospital day as two columns. Every value keeps its own time in its
   history, and the heading matches what that browser shows, so nothing is wrong on screen — but the
   two comments overstate it.
3. **The …'s accessible name reads "The 2 entries of 30 Dec 2026: what can be done with it"** —
   "with it" for several (`ClinicalRecords.tsx:148`). Screen-reader wording only.
4. **Two columns can share a heading** (two entries of the same minute that clash on a line), and
   `RecordsSummary`/`DocumentView` key their header cells by the heading text
   (`ClinicalRecords.tsx:575`, `DocumentView.tsx:51`), so React would warn about duplicate keys. The
   episode card itself keys by `entryIds`, and the text still draws; a dev-console warning at worst.
5. `internal/document/testdata/cases.json` gains no `boxes` case. The list-option machinery is
   covered by `fields` on both sides and `documents.test.ts` covers `boxes` and `whenMissing`, so
   nothing is unproved — it would just be the natural place for it.
6. `recordDocTables` puts the hospital BMI under the **newest** column even when the height and
   weight it comes from are older. Deliberate and recorded.
7. `observation.LevelOf` has no caller in Go outside its tests (the browser marks High and Low). It
   exists to hold the shared cases honest and for S74; worth knowing it isn't live.

### Test results

- `make lint` — clean (exit 0).
- `make test` — exit 0. Go: every package `ok`. Vitest: `apps/web` **681 passed** (60 files),
  `apps/evaluate` 31 passed, `packages/clinical` **823 passed** (40 files).
- `make test-integration` — exit 0, every package `ok` (`internal/apitest` and `internal/httpapi`
  included).
- `cd apps/api && go test ./internal/repocheck` — ok.
- `make e2e` — **161 passed, 5 skipped, 0 failed** (20 m 55 s), the full run verification 2 asked
  for, against the conductor's `make dev`. J10's publish-dialog flake didn't appear.
- Browser spot-checks (Claude in Chrome, read only; the three writes I tried were as Val and were all
  refused, so nothing was changed): F-2 on `e661cfdf…` and the three-link chain on archived
  `0141528a…`; the merged column's … panel and its two button names; the POA Summary's Clinical
  records section; Val's 404 on all three routes at another hospital. Plus the two database counts
  above.

### Hand checks for Rahul

1. **A real screen reader** (VoiceOver) on the table: the line names as row headings, the dates as
   column headings, and the per-entry button names. No tester here can drive VoiceOver (the same
   hand check as S67's T-20).
2. **A real phone.** Report 1's T-15 measured a 386 px viewport in an iframe because Chrome there
   won't shrink below 500 px; touch on a device wasn't tried.
3. **Printing** a document holding a Clinical records table. Both PDFs were read (T-17, R-03) and
   are covered by `DocumentPdf.test.tsx` and `paper.test.ts`; only the print dialog is untested.
4. **The blood ranges are made up** until a clinician confirms them — in `pending.md` for S68's
   clinician's checklist, beside S46's vital-sign ranges.

### Commits made (automatic mode, local only, never pushed)

1. `observation: the boxes, the blood lines, and High or Low by sex (S73)`
2. `api: one entry saved at once, and a whole entry entered in error (S73)`
3. `clinical: the clinical records table, and the document's boxes (S73)`
4. `web: the Clinical records card, the POA Summary section and the documents' tables (S73)`
5. `e2e: J12 widened for the boxes and the table (S73)`
6. `docs: S73 built, tested and verified`

The builder's eleven suggested commits fold into these by area, which is the repo's own style: F-2's
fix sits in commit 2 (the migration) and commit 3 (`records.ts`'s two guards), and the three rounds
of wording fixes sit with the files they changed.

---

## Verification 2 — 30 December 2026 (automatic mode, run by the conductor)

**Verdict: Needs fixes.** Verification 1's F-1 is properly fixed and re-proved here. One new
finding, in the only part of S73 that touches data that already exists: **migration 00056's
backfill splits a correction from the value it corrected**, so every reading corrected before S73
is now shown as "entered in error". On this machine that is **805 corrections across 500
episodes**, seen in the browser. Everything else in the brief is built, tested and reads well;
every automated test is green.

### Findings

#### F-2. A value corrected before S73 is shown as "entered in error", and its correction loses its history

`apps/api/db/migrations/00056_observation_entries.sql:13`
(`UPDATE observations SET entry_id = id WHERE entry_id IS NULL`), with
`packages/clinical/src/records.ts:93` (`recordTable`: an entry with no counting value is pushed
into `inError`) and `apps/web/src/features/episodes/ClinicalRecords.tsx:545`
("Show N entries entered in error").

**The rule S73 itself sets** is that *a correction keeps the entry it corrects*: the migration's
own comment says so, `correctObservation` sets `p.EntryID = old.EntryID`
(`httpapi/observations.go:312`), and `TestCorrectionKeepsItsEntry` proves it. **The backfill does
not apply that rule to the rows that already exist.** It gives every row its own entry, so a
pre-S73 correction (row B, `corrects` row A) lands in entry B while the value it replaced stays
alone in entry A.

**What the card then shows.** Entry A holds one row, which is superseded, so it has no counting
value; `recordTable` treats "no counting value" as "every value of it is entered in error" and
moves it into `inError`. Entry B's cell builds its `corrected` chain from **its own entry's
readings only**, so the chain is empty.

**Seen in the browser** (Cara Clinician, Trust A / Hospital A1, episode
`e661cfdf-5934-410b-ba35-8389fb582593`, a weight of 60.0 corrected to 55.0 before S73 with the
reason "Made-up: weighed in outdoor clothes"):

- the card reads **"Show 1 entry entered in error"**, and under it
  `30/12/2026, 10:34 — Weight (kg): 60.0 kg` struck through, **with no reason at all** (the row has
  no `error_at`, so `errorLine` is not drawn): a value that was corrected is presented to a
  clinician as one that was entered in error;
- the 55.0 cell carries **no "Corrected" badge**, and its panel does not show what it replaced —
  only `corrected by Cara Clinician: Made-up: weighed in outdoor clothes`, with the old 60.0
  nowhere in it.

**How much data.** On this database
(`SELECT count(*) FROM observations o JOIN observations p ON p.id = o.corrects WHERE o.entry_id <> p.entry_id`):
**805 corrections across 500 episodes**. QA's database has S46-era corrections too (the old J12
corrected a reading on every run).

**Why it matters.** "Entered in error" and "corrected" mean different things in a clinical record,
and S46 built them apart on purpose. After this migration the record says the wrong one of the two
about every value corrected before today, and drops the before-value from the history where S46 and
this brief both put it ("A corrected value is marked and its history opens from it"). It is the one
thing in S73 that changes what already-recorded clinical history looks like.

**Also not covered by a test.** `TestEntryIdOnOldRows`
(`apps/api/internal/httpapi/observations_integration_test.go:831`) runs the backfill over a
corrected row and an in-error row, but only asserts `entry_id = id` and that three readings come
back — which is exactly the behaviour at fault. Nothing on either side builds a table from rows
backfilled that way.

**What would fix it** (the builder's call, test-first). The backfill should follow the `corrects`
chain, so a correction is filled in with the entry of the reading it corrects — the same invariant
the live code keeps:

```sql
WITH RECURSIVE chain AS (
    SELECT id, id AS root FROM observations WHERE corrects IS NULL
    UNION ALL
    SELECT o.id, c.root FROM observations o JOIN chain c ON o.corrects = c.id
)
UPDATE observations o SET entry_id = c.root FROM chain c WHERE o.id = c.id AND o.entry_id IS NULL;
```

Then change `TestEntryIdOnOldRows` to assert that a correction's `entry_id` is the entry of the
value it corrects (and an untouched reading's is still its own), and add a `records.test.ts` case
for readings backfilled that way: one column, a `Corrected` badge, the old value in the chain, and
**nothing** in `inError`.

Worth deciding at the same time (a one-line guard either way): whether `recordTable` should put an
entry in `inError` only when its values really are marked (`errorAt !== null`), so that "no counting
value" can never again be read as "entered in error". With the backfill fixed nothing reaches it
today, but it is the assumption that failed here.

### Verification 1's F-1: fixed, and re-proved

- `columnEntries(table, column, view)` (`features/episodes/observations.ts:103`) turns a column
  back into its entries, oldest first, each with its own values in the box's line order and the
  value that counts, filtered by `cell.reading.entryId` — so a merged column can no longer hide an
  entry. `entryActionsTitle` names the `…` and heads the panel, `entryActionsNote` words it for one
  entry or several (test report 2's exploration item 5).
- The panel finds its column again by any of its ids, so it stays open on what is left after one
  entry goes, and each button carries the entry's time in its accessible name with the words first.
- **No API change** — still one entry, one reason, one transaction, which is the right call: a
  half-done multi-entry marking would have been the same class of bug.
- Tests: `observations.test.ts` (a merged column names both entries; an ordinary column one; a
  correction stays with the entry it corrects; the title and note wording — the first three were
  red before the fix), `records.test.ts` (each line of a merged column keeps its own entry id), and
  J12's whole-entry step rewritten on a merged column. Report 2's T-10a walked all five
  expectations in the browser, including a three-entry column.
- `packages/clinical/src/records.ts`'s `share()` → `clash()` (verification 1's smaller note 3) is
  a rename only.

### Checked and sound

- **Scope.** Everything the brief asks for: the two boxes and the lines as a value
  (`internal/observation/records.go`), the ten blood lines with units, usual ranges and hard limits,
  `LevelOf`/`levelOf` kept in step by the shared `testdata/levels.json`, the one-entry POST, the
  whole-entry error route, the table, Show all lines, the sticky line column in a named focusable
  scroll box, the POA Summary section, the document block's `boxes` option with
  `whenMissing: ["vitals"]`, the Settings bands per sex and the "Clinical records" wording. Nothing
  big that the brief didn't ask for; the builder's own decisions are recorded in `build-notes.md`
  and `decisions.md`.
- **Tests first.** The entry route and the entry-error route each have the five cases
  (`observations_integration_test.go:142, 694`), plus feature-off 403, cancelled/archived 409, the
  audit row, a corrected value keeping its own history inside a marked entry, and the double-mark
  409. Logic has unit tests on both sides; J12 and the accessibility journey are widened.
- **Tenant isolation.** `EntryCounts` and `MarkEntryInError` are scoped by `episode_id` under
  `loadEpisode`, which is hospital-scoped; the integration test refuses the trust's other hospital,
  another trust from either base, and an entry id belonging to another episode. `observations.sql`
  adds no unscoped query.
- **Ranges.** `CheckRanges` refuses bands on a line that has none, a band missing on a line that
  has them, and a band outside the hard limits; `parseRanges` normalises before the check, so the
  plain `softMin`/`softMax` a bands-only save leaves out can't fail it. `outsideUsual` now uses
  `levelOf`, so a line with bands says nothing at all for a patient whose sex is neither — the same
  rule the table uses.
- **A-20.** `grep -rnE "eu-west-2|Europe/London|en-GB|\+44"` over `apps packages infra` prints only
  pre-existing config defaults, comments and tests; S73 adds none. The blood units are the UK's
  *stored* ones, with the display-unit gap written up in `pending.md`.
- **Security.** No secrets; no patient data in logs or messages (clinical records send none); the
  routes are staff-only; `inPlace` refuses every non-GET for Preopsis support and
  `TestSupportIsRefusedEveryChange` walks `router.go`, so the new route is covered without being
  named.
- **Docs.** `docs/plans/README.md` (C11), `docs/plans/c11-patient-services.md`,
  `docs/sessions/README.md` (S73 → Tested), `decisions.md` (30 Dec) and `pending.md` (the made-up
  ranges for S68's checklist, the display units, the paper `Keep` band, the BMI column, the column
  headings, and the items that aren't S73's) are all updated. `go test ./internal/repocheck` passes.

### Smaller notes (not blocking)

- `observationTables(view, error, sex)` returns the "Couldn't be loaded" row as a **vitals** table
  (`features/documents/input.ts:58`), so a template showing Blood results only would say "No
  clinical records entered." instead of saying the load failed. Cosmetic, on an error path.
  (Verification 1's note, still true.)
- `recordDocTables` puts the hospital BMI under the **newest** column even when the height and
  weight it comes from are older. Deliberate and recorded.

### Test results

- `make lint` — clean (exit 0).
- `make test` — exit 0. Go: every package `ok`. Vitest: `apps/web` 679 passed (60 files),
  `apps/evaluate` 31 passed, `packages/clinical` 822 passed (40 files).
- `make test-integration` — exit 0, every package `ok` (`internal/httpapi` included).
- `cd apps/api && go test ./internal/repocheck` — ok.
- `make e2e` — **not completed by this verification.** A full run was started against the
  conductor's `make dev` and was going far slower than the builder's 20-minute run (27 of 166 in
  half an hour, all of `test_j10_authoring` still ahead), so it was stopped rather than hold the
  conductor up: **24 passed, 5 skipped, 0 failed** of the 27 that ran (the accessibility journey's
  5 included). The builder's last full run is 161 passed, 5 skipped, 0 failed, and after F-1's fix
  J12 (23), J14 and the accessibility journey were re-run green. The retest after F-2 should run
  `make e2e` in full.
- Browser spot-checks (Claude in Chrome, Cara Clinician, Trust A / Hospital A1, read only, nothing
  changed): F-2 above on episode `e661cfdf…`; the merged column's `…` reading "The 2 entries of
  30 Dec 2026"; the cell history panel's wording.

### Hand checks for Rahul

1. **A real screen reader** (VoiceOver) on the table: the line names as row headings, the dates as
   column headings. No tester here can drive VoiceOver (the same hand check as S67's T-20).
2. **A real phone.** Report 1's T-15 measured a 386 px viewport in an iframe because Chrome there
   won't shrink below 500 px; touch on a device wasn't tried.
3. **Printing** a document holding a Clinical records table. The PDF itself was read (T-17) and is
   covered by `DocumentPdf.test.tsx` and `paper.test.ts`; only the print dialog is untested.

### Suggested commits (once F-2 is fixed and retested)

The builder's ten in `build-notes.md` stand, with F-2's fix and its tests folded into commit 2
(`db: group a clinician's values into entries`), since it is that migration's own backfill. Docs
stay in their own commit, and `docs/sessions/run-state.md` is left out.

---

## Verification 1 — 30 December 2026 (automatic mode, run by the conductor)

**Verdict: Needs fixes.** One finding, in the one place S73 adds that can take a clinician's work
away: marking a whole entry entered in error. Everything else in the brief is built, tested and
reads well; every automated test is green.

### Findings

#### F-1. "Mark the entry entered in error" takes away only part of the column it is offered on

`apps/web/src/features/episodes/ClinicalRecords.tsx:144` (the column's **…** button passes
`c.entryIds[0]`) with `ClinicalRecords.tsx:430` (`EntryActions`, which posts that one entry id) and
`packages/clinical/src/records.ts:102` (a column may hold **several** entry ids).

**What happens.** S73's own rule puts two entries of one day in one column while no line repeats
(`recordTable`), and the brief asks for it. The column then has **one** `…`, headed with the day,
whose panel says: *"Mark the whole entry entered in error, for example when another patient's
results were typed in. Every value of it that still counts stops counting and stays in the
history."* It marks `entryIds[0]` only. The rest of the column stays, under the same heading, with
no warning that anything was left.

**Seen in the browser** (Trust A, Hospital A1, a throwaway episode, now cancelled):

- 08:00 — height 165.0, weight 70.0 (entry 74ad2e05…); 14:00 — blood pressure 128/82, heart rate 72
  (entry 79f6929e…). Both entries, as designed, drew **one** column, `30 Dec 2026`, with one `…`
  ("The entry of 30 Dec 2026: what can be done with it").
- Marked that entry in error with a reason. The table kept its `30 Dec 2026` column with **Blood
  pressure 128/82** and **Heart rate 72** still in it, and the card read "Show 1 entry entered in
  error".

**Why it matters.** This is the one route built for the wrong patient's results being typed in. A
clinician who presses it on a column, is told every value of it stops counting, and sees the column
still there with a blood pressure and a heart rate in it has no way to tell whether the readings
left behind are this patient's or the other one's. It is also the only way to reach a whole entry:
while the two entries share a column, the second entry's own action can't be reached at all (it only
appears once the first has gone).

**Also not covered by a test.** `records.test.ts:66` proves two entries share a column, and J12's
whole-entry case (`e2e/journeys/test_j12_observations.py:274`) runs on a Blood results column that
holds one entry, so nothing exercises the two together.

**What would fix it** (the builder's call, test-first):

- (a) the `…` marks **every** entry of the column, in one go (several POSTs, or an entry-error route
  that takes the ids) — simplest, and matches what the column looks like; or
- (b) the panel names the values it will mark and offers each entry of the column separately, so
  nothing is taken away unseen.

Either way, add a `records`/`observations` unit case for a column of two entries and widen J12's
whole-entry step to a merged column.

### Checked and sound

- **Scope.** Everything the brief asks for is there: the two boxes and the lines as a value
  (`internal/observation/records.go`), the ten blood lines with units, usual ranges and hard limits,
  `LevelOf`/`levelOf` kept in step by the shared `testdata/levels.json` (16 cases, both kinds of
  range, every edge, every sex), `entry_id` (migration 00056) with the backfill and the trigger
  rebuilt around it, the one-entry POST, the whole-entry error route, the table (`records.ts`),
  Show all lines, the sticky line column in a named focusable scroll box, the POA Summary section,
  the document block's `boxes` option with `whenMissing: ["vitals"]`, the Settings bands per sex and
  the "Clinical records" wording. Nothing big is there that the brief didn't ask for; the three
  builder decisions (one way in, three columns on screen as well as paper, the box name as its own
  paper unit) are recorded in `build-notes.md` and `decisions.md`.
- **Tests first.** The new entry route and the new entry-error route each have the five cases
  (`observations_integration_test.go:142, 694`: happy path, 401, wrong hospital, another trust, 400
  invalid), plus the feature-off 403, the cancelled/archived 409, the audit row, the correction
  keeping its entry and the migration's backfill re-run over corrected and in-error rows. Logic has
  unit tests on both sides. J12 is widened and the accessibility journey opens the new form and a
  cell's history.
- **Tenant isolation.** `EntryCounts` and `MarkEntryInError` are both scoped by `episode_id` under
  `loadEpisode`, which is hospital-scoped; `observations.sql` adds no unscoped query.
- **A-20.** `grep -rnE "eu-west-2|Europe/London|en-GB|\+44"` over `apps packages infra` prints only
  comments and the infra tests that assert those values; S73 adds none. The blood units are the
  UK's *stored* ones with the display-unit gap written up in `pending.md`.
- **Security.** No secrets; no patient data in logs or messages (clinical records send none); the
  entry routes are staff-only (`TestListObservations` has "the patient's API has no such route");
  `inPlace` refuses every non-GET for Preopsis support and `TestSupportIsRefusedEveryChange` walks
  `router.go`, so the new route is covered without being named.
- **Ranges.** `CheckRanges` refuses bands on a line that has none, a band missing on a line that has
  them, and a band outside the hard limits; `LevelOf`'s pointer dereference can only be reached
  after that check, and `parseRanges`' unknown-measure path still falls to `CheckRanges`.
- **Docs.** `docs/plans/README.md` (C11), `docs/sessions/README.md` (S73 → Tested), `decisions.md`
  (30 Dec, with the rename of the 31 Oct 409 wording noted in place) and `pending.md` (the made-up
  ranges for S68's clinician's checklist, the display units, the paper `Keep` band, the BMI column,
  the column headings, and the three items that aren't S73's) are all updated.
  `go test ./internal/repocheck` passes.

### Smaller notes (not blocking, no action needed now)

- `recordDocTables` puts the hospital BMI under the **newest** column even when the height and weight
  it comes from are in an older one. Deliberate (the BMI is worked out, not measured) and recorded.
- `observationTables(view, error, sex)` returns the "Couldn't be loaded" row as a **vitals** table
  (`features/documents/input.ts:61`), so a template that shows Blood results only would say "No
  clinical records entered." instead of saying the load failed. Cosmetic, on an error path.
- `share()` in `records.ts:80` returns true when two entries **cannot** share a column; the name
  reads the other way round.

### Test results

- `make lint` — clean (exit 0).
- `make test` — exit 0. Go: every package `ok`. Vitest: `apps/web` 674 passed (60 files),
  `apps/evaluate` 31 passed, `packages/clinical` 821 passed (40 files). CDK + conductor 36 passed,
  0 failed.
- `make test-integration` — exit 0, every package `ok` (`internal/httpapi` included).
- `cd apps/api && go test ./internal/repocheck` — ok.
- `make e2e` not re-run by this verification: the builder's last full run was 160 passed, 5 skipped,
  1 failed, the one failure being J10's publish-dialog flake that passes on its own and is in
  `pending.md`. J12 (23), J14 (2) and the accessibility journey (5) all passed there.
- Browser spot-checks (Claude in Chrome, Cara Clinician, Trust A / Hospital A1, a throwaway episode
  since cancelled): the two-entry merged column and its `…` (F-1 above); the entry POST of several
  lines in one box returning one `entryId` and its ids; the table's row and column headers and the
  `…` aria-label.

### Hand checks for Rahul

1. **A real screen reader** (VoiceOver) on the table: the line names as row headings, the dates as
   column headings. No tester here can drive VoiceOver (the same hand check as S67's T-20).
2. **A real phone.** Report 1's T-15 measured a 386 px viewport in an iframe because Chrome there
   won't shrink below 500 px; touch on a device wasn't tried.
3. **Printing** a document holding a Clinical records table. The PDF itself was read (T-17) and is
   covered by `DocumentPdf.test.tsx` and `paper.test.ts`; only the print dialog is untested.

### Suggested commits (once F-1 is fixed and retested)

The builder's eight in `build-notes.md` stand, with F-1's fix and its tests added to commit 5
(`web: the Clinical records card…`) or as a ninth, `records: a column's entry action covers every
entry in it`. Docs stay in their own commit, and `docs/sessions/run-state.md` is left out.
