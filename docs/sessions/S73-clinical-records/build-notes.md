# S73 build notes: clinical records, the boxes and the table

**Status:** **tested, ready to verify.** Manual test report 1: **25 passed, 0 failed**; verification 1
found one problem (F-1), fixed test-first; manual test report 2 (the retest): **17 passed, 0 failed**;
verification 2 found one problem (F-2), fixed test-first; manual test report 3 (the retest after it):
**20 passed, 0 failed**, one case blocked all three rounds (a real screen-reader read, a hand check for
Rahul). Every automated test is green.

Answers: [answers.md](answers.md) — the ten blood tests (option a) and a usual range per sex (option a).

## What was built

### 1. Go: the boxes, the blood lines, High and Low (`internal/observation`)

- **`records.go`** is new and holds everything S73 adds to the package:
  - **`Box`** (key, label, its lines in the table's order) and **`Boxes`**: `vitals` (**Vital signs**,
    S46's eleven kinds) and `bloods` (**Blood results**). `BoxOf`, `BoxOfKind`. A box is a *value*,
    not a switch, so S74 can read a trust's own from a table instead.
  - **`Level`** (`usual`, `high`, `low`, `noRange`) and **`LevelOf(range, value, sex)`**: the one pure
    helper for High and Low. `noRange` is answers 2's case — the line's usual range is one per sex
    and the patient's recorded sex is neither male nor female.
  - **`Limits(measure)`**: which limits a line's range holds, so the Settings table and the setting's
    own check agree (four for one range, six for a range per sex).
  - **`Normalise(ranges)`**: a line with bands keeps its plain `softMin`/`softMax` as the two bands
    together, so anything reading only those (S46's warning, a trust's older stored value) still sees
    a sensible range. Called by `Defaults`, `Effective` and the setting's `Validate`.
  - **`CheckEntry`**: an entry of a box, all or nothing — an unknown box, no line filled in, a line
    that isn't the box's or is given twice, or a value outside its hard limits. It returns the values
    as stored (the entry's time on each, a note trimmed).
- **`observation.go`**: `Measure` gains `BySex`; `Range` gains `MaleMin/MaleMax/FemaleMin/FemaleMax`
  (`*float64`, all four together or none); the ten blood measures and kinds; their default ranges;
  `CheckRanges` now also refuses bands on a line that has none, a band missing on a line that has
  them, and a band outside the hard limits.
- **The cases are shared with the browser**: `internal/observation/testdata/levels.json` (16 cases,
  both kinds of range, every edge, every sex) is read by Go's `TestLevelOfSharedCases` and by
  `packages/clinical/src/records.test.ts`, as `internal/proms/testdata/results.json` is.

### 2. The data: migration 00056

`observations` keeps one row per value (migration 00037), so today's rows, triggers, corrections and
the assessments' pre-fill are untouched. The only change is **`entry_id`**, which groups the values
saved together:

- every existing row is filled in as an entry of its own (`entry_id = id`), **except a correction
  already saved, which takes the entry of the reading it corrects** (a recursive walk of the
  `corrects` chain), so the rule the live code keeps holds for the rows that were already there
  (verification 2, F-2);
- the `observations_no_edit` trigger comes off while that happens (it refuses any change to a row
  already superseded or entered in error) and goes back on knowing about `entry_id`, which it also
  refuses to change;
- an index on `(episode_id, entry_id)`;
- **a correction keeps the entry it corrects**, so the corrected value stays in the same column.

### 3. The API

- `POST …/episodes/{eid}/observations` now takes **one entry**: `{box, takenAt, values: [{kind,
  value, value2, note}]}`, saved in one transaction under the episode's lock, and answers
  `{entryId, ids}`. The single-reading body is gone: a reading on its own is simply an entry of one
  value, so there is one way in.
- `POST …/episodes/{eid}/observations/entries/{entryid}/entered-in-error` `{reason}` is **new**
  (audited `observation.entryError`): every value of the entry that still counts, with one reason, in
  one transaction. A value already corrected keeps its own history. 404 for an entry that doesn't
  exist, 409 once nothing of it counts.
- `GET …/observations` also sends **`boxes`**, and each reading's **`entryId`**.
- `correct` and the single `entered-in-error` are unchanged, except that a correction now names its
  entry.
- The audit actions read "Recorded a clinical record entry", "Corrected a clinical record value",
  "Marked a clinical record value entered in error", "Marked a clinical record entry entered in
  error". Both new and changed routes are audited, refuse a cancelled or archived episode (409) and
  answer 403 with clinical records off; Preopsis support's changes are refused by `inPlace` as every
  non-GET is (S65), which `TestSupportIsRefusedEveryChange` proves from `router.go`'s own list.

### 4. `packages/clinical` (TypeScript Rahul may want explained)

Three files, all pure (no React, no SurveyJS):

- **`observations.ts`** gains `levelOf` (the mirror of Go's `LevelOf`; the shared cases keep them in
  step), the four optional sex fields on `ObservationRange`, `entryId` on `Reading`, and `sex` on
  `outsideUsual` so the "Save anyway?" warning uses the range that applies to *this* patient.
- **`records.ts`** is new: `recordTable(box, readings, ranges, sex, dayOf)` turns the episode's
  readings into the table — a column per entry oldest to newest, the value that counts on each line
  with what it corrected and its level, the lines never filled in, the change between the last two
  values that count, and the entries whose every value is in error (out of the table, kept in the
  history). Two rules worth knowing:
  - **entries of one day share a column while no line repeats** (the brief's rule for old readings
    taken one by one), and a column's time is the earliest in it;
  - **two entries measured in the same minute** (the form keeps minutes) are ordered by *when they
    were entered*, which is to the second. Without that the order was the entries' random ids, which
    the e2e found at once.
- **`documents.ts`**: the `observations` block is now **Clinical records** and gains a **`boxes`**
  list option. `DocInput.observations` is a list of **`DocTable`** (key, name, columns, rows) instead
  of label-and-value rows, and `DocBlock`'s observations variant carries `tables`. A list option may
  now say what it means when it isn't set (`whenMissing`), which `listValues`/`listOption` read: the
  boxes option means **Vital signs only**, so a template saved before S73 keeps showing what it did,
  while a block added now names both boxes. `DOC_COLUMNS` (3) is how many entries a document shows.

### 5. The web app

- **`features/episodes/ClinicalRecords.tsx`** replaces `ObservationsPanel.tsx` (same
  `data-testid="observations"`, same `useObservations`): one card, **Clinical records**, with the
  hospital BMI and then a section per box. Each box has **Add an entry** (one form: the date and time
  and every line, with the ECG and urinalysis notes as text boxes) and the table. The table is a real
  `<table>` with `<th scope="col">` dates and `<th scope="row">` line names, inside a focusable
  scroll box (`role="region"` with a name) whose line column is sticky and which opens scrolled to
  its newest columns. A cell is a button that opens that value's history under the table, with
  **Correct** and **Entered in error**; a column's **…** opens what can be done with the entries it
  holds, each with **Mark the entry entered in error** (see "After verification 1" below). **Show all lines** reveals the lines with no values. High and Low are
  words; a line with a range per sex that doesn't apply is said once under the table, not in every
  cell. A panel that opens **takes the focus** (`useOpened`), so a keyboard or screen-reader user
  lands on it instead of carrying on through the table (S67's rule for a form that opens in the page).
- **`features/episodes/observations.ts`** keeps the small rules and gains `entryRequest`,
  `entryWarnings`, `lineLabel`, `cellText`, `changeText`, `columnHeading`, `unmarkedLines`,
  `tablesOf`, `tableName` and `recordDocTables` (the tables a document and the POA Summary show).
  `readingRequest` is gone with the single-reading POST.
- **The POA Summary** gains a **Clinical records** section (`RecordsSummary`) beside the existing
  Hospital BMI line: the same tables a document shows, read only.
- **Documents**: `DocumentView` draws a table per box, `paper.ts` puts each box's name and table in
  its own units, and `DocumentPdf` needed no change (it already draws tables, with the header row
  repeated and each row whole). `input.ts`'s `observationRows` became `observationTables`.
- **Settings**: the ranges table takes its limits per line (`limitsOf`), so haemoglobin, ferritin and
  creatinine show **Men: usual from/to** and **Women: usual from/to** in place of **Usual from/to**.
  The stale-save 409 and "only the measures that differ are sent" are unchanged.
- **Words**: the card, the setting group, `feature.observations`, the ranges setting and the document
  block all read **Clinical records**; `observations.precedence` reads "Clinical records take
  precedence in scores".

### 6. Tests

- **Go unit** (`internal/observation/records_test.go`): the boxes hold every kind once; the ten blood
  lines with their units and ranges; which lines are by sex; `LevelOf` against the shared cases;
  `CheckRanges`'s new rules; `Normalise`; `Limits`; `CheckEntry`.
- **Go integration** (`observations_integration_test.go`): an entry of several lines makes its rows
  with one entry id and one time; one bad line saves nothing; the five cases for the new entry route;
  a correction keeps its entry; the migration's backfill run again over rows already corrected or
  entered in error, with the readings still reading; the new audit action.
- **Vitest**: `records.test.ts` (the shared level cases, the columns, same-day grouping, corrections,
  an entry all in error, a part-corrected entry, the same-minute order, `latestCells`);
  `observations.test.ts` (the entry request and warnings, the table's words, `recordDocTables`);
  `documents.test.ts` (the boxes option, and a template with none showing Vital signs only);
  `input.test.ts`, `paper.test.ts` and `DocumentPdf.test.tsx` for the document's tables.
- **e2e**: J12 is rewritten for the new card and widened — a Blood results entry of several lines, a
  Low haemoglobin by the women's range, a later entry read beside it with the change, a value
  corrected in place, a whole entry marked entered in error, the POA Summary, a document and its PDF;
  plus the Settings table's bands per sex. The accessibility journey opens the new form and a cell's
  history and runs axe on both.

## After test report 1 (30 Dec)

No case failed, so nothing in the fix loop. Three small things the tester found **while exploring**
were in S73's own work and are fixed, each test-first:

1. **The table's scroll box was named "Vital signs, 7 entries"** when the box held 10 entries in 7
   columns, and read "1 entries" with one. It is the columns a screen-reader user is about to move
   through, so the name is now **`tableName`** in `features/episodes/observations.ts` — "Vital signs,
   7 columns", "Vital signs, 1 column" — tested in `observations.test.ts` (including two entries of
   one day counting as one column).
2. **The audit log's read still said "Opened an episode's observations"**, the last place in the
   trust-facing UI with the old word. It now reads **"Opened an episode's clinical records"**, and
   `TestObservationActionsSayClinicalRecords` (`httpapi/audit_test.go`) walks `auditActions` so no
   `observation.*` label can say the old word again.
3. **"Show 1 entry entered in error" listed the values in the order they were entered**, not the
   box's line order, while the table itself reads down the lines. `recordTable` now sorts an in-error
   entry's readings by the box's lines (`records.ts`), keeping the order they were measured and
   entered within a line, so a correction still sits under what it corrected
   (`records.test.ts`).

**One stale test of S73's own was found by that run:** `TestObservationRangesLeftOpen`
(`settings_integration_test.go`) still asserted the 409 said "Someone else changed the observation
ranges", while the setting was renamed with the rest of S73, so the message now says "the clinical
record ranges" — which is what the tester saw in T-19. The assertion was corrected to the new
wording; the code is right. (It means the `make test-integration` line in the first build was run
before the rename was finished.)

**Not changed, recorded in [pending.md](../../pending.md) instead** (none of them this card's, and
none S73's):

- the Assessments card's green "Confirmed by …" line fails the contrast check (3.44:1), the episode
  page's only axe violation (S47/S48);
- with Clinical records off, a confirmed assessment still shows its "Hospital BMI" source badge
  beside an empty box (S47/S49);
- **J10's publish check times out about once in a full `make e2e` run** (test-only; found by the
  re-run below, not by the tester): the dialog still says "Checking the Question Sets…" when the
  assertion reads its problems. It passes on its own every time.

The tester's other exploration notes were either deliberate (the "Measured at" hint disappearing
once the time is changed is the hint doing its job) or confirmations that the form behaves.

## After verification 1 (30 Dec): F-1

**The finding.** A column's **…** marked only `entryIds[0]`. Entries of one day share one column
while no line repeats (the brief's own rule for old readings taken one by one), so that column's one
**…** stood for two entries: it said "every value of it that still counts stops counting", then left
the other entry's values under the same heading with nothing said, and the second entry's own action
couldn't be reached at all while they shared a column. This is the route built for the wrong
patient's results being typed in, so leaving readings behind with no way to tell whose they are is
the worst place for it.

**The fix: the verifier's option (a), the column's … covers every entry in it, each named and each
marked on its own.** Not several POSTs behind one button: a half-done marking is the same bug again,
so the clinician presses once per entry, having been shown what each one holds.

- **`features/episodes/observations.ts`** gains the one pure helper that turns a column back into its
  entries, **`columnEntries(table, column, view)`** → `{entryId, at, values}` per entry, oldest
  first, each entry's values in the box's line order and with the value that counts (a correction
  stays with the entry it corrected). `entryActionsTitle(n, when)` heads the panel and names the
  **…**: "The entry of 30 Dec 2026", "The 2 entries of 30 Dec 2026".
- **`ClinicalRecords.tsx`**: the **…** now opens the whole column (`{entryIds}`, and the panel finds
  its column again by any of them, so it stays open on what is left after one entry goes). The panel
  lists each entry in its own small card — when it was measured, the values it holds, and its own
  **Mark the entry entered in error** — with "This column holds 2 entries, measured at different
  times. Each is marked on its own." above them. **A column of one entry is unchanged:** its reason
  box is open from the start, exactly as before. Each button carries the entry's time in its
  accessible name (`Mark the entry entered in error: measured …`), so several buttons of the same
  words are still told apart; the words stay at the start of the name, so the name still reads as it
  did. **No API change:** the route is still one entry, one reason, one transaction.
- **`packages/clinical/src/records.ts`**: `share()` is renamed `clash()`, which is what it returns
  (verification 1's smaller note 3). No behaviour change.

**Tests, written first:**

- `features/episodes/observations.test.ts` — a merged column names both entries, oldest first, each
  with its own values in the box's line order; an ordinary column names just its one entry, High and
  Low included; a corrected value stays with the entry it corrects; `entryActionsTitle`'s wording.
  (The first three were red before the fix: `columnEntries is not a function`.)
- `packages/clinical/src/records.test.ts` — a merged column keeps **each line's own entry id** on its
  cell, which is what makes marking one entry without the other possible. (Green from the start: it
  guards the data the fix stands on, as the verifier asked.)
- `e2e/journeys/test_j12_observations.py` — the whole-entry step now runs on a **merged** column: a
  second entry the same day (White cells, Platelets) joins the column, the **…** names both entries,
  the first is marked and the other's values stay in that column with the panel still open on it,
  then the entry that is left is marked and the column goes. J12: **23 passed**.

**Not changed** (verification 1's other two smaller notes, both marked "no action needed now"):
`observationTables`' "Couldn't be loaded" row is returned as a vitals table, so a Blood-results-only
template would say "No clinical records entered." on a failed load; and `recordDocTables` puts the
hospital BMI under the newest column even when its height and weight are older (deliberate). Neither
is worth widening the session for; both stay recorded in the verification.

## After test report 2 (30 Dec)

**No case failed** (17 passed, including the new T-10a for verification 1's F-1, every regression case
and the axe check on the new panel), so nothing in the fix loop. The retest confirmed each of report
1's three exploration fixes in the browser, and that a forced double POST of an entry's
entered-in-error is refused cleanly (204 then 409, one row marked once).

**One thing the tester found while exploring was fixed**, in S73's own new panel (its item 5):

- The panel's standing explanation was written for one entry — "Mark a **whole entry** entered in
  error… Every value of **it** that still counts stops counting" — and over a column holding several
  entries it read as if one press would take the lot, though the line below it and the per-entry
  cards say otherwise. The words are now a pure helper, **`entryActionsNote(entries)`**
  (`features/episodes/observations.ts`): one entry keeps the old sentence, several read "Mark **one
  of these entries** entered in error… Every value of **that entry** that still counts stops
  counting and stays in the history." Tested in `observations.test.ts` (red first:
  `entryActionsNote is not a function`). No behaviour and no API change.

**Not changed:** the tester's other notes are the three hand checks for Rahul (below), the
pre-existing Assessments contrast violation (S47/S48, in [pending.md](../../pending.md)), and the
confirmations that the earlier fixes work.

## After verification 2 (30 Dec): F-2

**F-2. A value corrected before S73 was shown as "entered in error", and its correction lost its
history.** Migration 00056's backfill gave *every* row its own entry (`entry_id = id`), including a
correction, so a correction saved before S73 landed in an entry of its own while the value it
replaced sat alone in another. That lone entry has no value that counts, and `recordTable` read
"no counting value" as "every value of it is entered in error": on this machine 805 corrections
across 500 episodes, and the one part of S73 that changes how already-recorded clinical history
reads.

Fixed test-first, in three parts:

1. **A real test of the real migration.** `TestObservationEntriesMigration`
   (`internal/apitest/migrations_integration_test.go`, the harness built for exactly this: a
   database migrated only as far as 55) inserts pre-S73 rows — a height on its own, a weight
   corrected and the correction corrected again, and a reading entered in error — then runs
   migration 00056 itself and asserts each row's entry: its own id, except the two corrections,
   which take the weight's. It was **red** on the old backfill (every row its own entry) and is
   green now. It also checks Down takes the column away. Nothing else in the repo ran the
   migration's own SQL; the old test copied the statement into itself, which is why a wrong
   statement passed.
2. **The backfill follows the `corrects` chain** (`00056_observation_entries.sql`): a
   `WITH RECURSIVE` walk from every reading that corrects nothing, so a correction — however long
   the chain — is filled in with the entry of the reading it corrects. `TestEntryIdOnOldRows` keeps
   its own copy of the statement (it proves the API still reads such rows, and still feeds the BMI
   and the assessments) and now asserts the chain rule too.
3. **`recordTable` can never again put those words to a clinician** (`packages/clinical/records.ts`,
   two one-line changes, each red first in `records.test.ts`): an entry with no value that counts
   goes into `inError` **only when one of its readings really is marked** (`errorAt`), and a cell's
   `corrected` chain is looked for among all the box's readings, not the entry's own, so the history
   is whole wherever a correction sits. The new case walks the exact shape the old backfill left:
   one column, the corrected value in it with 140 in its history, and **nothing** in `inError`.

**Rahul's local database was repaired** with `make migrate-down && make migrate` (00056's Down drops
the column, Up fills it in again with the fixed statement; `entry_id` is derived, so nothing else is
touched). The two checks that found the problem now count 0 split corrections and 0 entries without
a value that counts. QA and any fresh database only ever see the fixed migration — 00056 is not
committed yet, so no deployed database has run the old one.

## After test report 3 (30 Dec)

**No case failed** (20 passed, including the new T-08a for verification 2's F-2, a three-link
correction chain from real pre-S73 data, every regression case and the axe check), so nothing in the
fix loop. The retest proved the fixed backfill in the browser *and* on the database: 0 corrections in
an entry other than the one they correct (verification 2 counted 805, over 866 corrections in all),
and 0 entries left without a value that counts.

**One thing the tester found while exploring was fixed** (its item 1), again in S73's own new panel,
and again as pure helpers:

- Where a column holds **two entries measured in the same minute** — which every pre-S73 episode has,
  because readings used to be saved one at a time, and which staff can still make today — the panel's
  standing line claimed they were "measured at **different times**", and both buttons carried one and
  the same accessible name (`Mark the entry entered in error: measured 30/12/2026, 10:34`). Sighted
  users tell them apart by the values listed above each button; a screen-reader user tabbing between
  them heard the same words twice.
- **`entryCountNote(whens)`** (`features/episodes/observations.ts`) takes the times as the clinician
  reads them and adds ", measured at different times" only where they really differ.
- **`entryActionNames(entries, when)`** gives one name per entry, in their own order: the time alone
  where it tells them apart, and the time **with that entry's values** where another entry shares the
  minute. One entry still gets no name at all — the button's own words are enough.
- The names are worked out once, by the panel, and passed down (`EntryAction` took `several` and
  built its own name; it now takes `name`). The words still *start* with "Mark the entry entered in
  error", so J12's Playwright lookups by that name are unaffected.
- Both helpers were red first in `observations.test.ts` (`entryActionNames is not a function`). No
  behaviour, no API and no Go change.

**Not changed:** the tester's other notes are the three hand checks for Rahul (below), the pre-existing
Assessments contrast line (S47/S48, in [pending.md](../../pending.md)), and the confirmations that the
earlier fixes work. The plan's parenthetical at T-10a step 4 was already corrected after report 2.

## Decided by the builder (automatic mode)

- **The single-reading POST became the entry POST** rather than keeping both. A reading on its own is
  an entry of one value, so two ways in would be dead weight; the route, its audit action and its
  tests stay where they were.
- **A document (and the POA Summary) shows the last three columns**, on screen as well as on paper,
  so the page and the paper say the same thing. The brief asks only for paper; the episode page's
  card is where every column is read.
- **The box's name on paper is its own small heading in its own unit**, like a Question Set's name,
  not a unit heading above the table: React-PDF cannot break inside a table that sits under a unit
  heading, so the whole box was pushed to the next page and the page before it ended on a heading.
- **The default document templates now name both boxes** (`defaults.json`, regenerated). The seed
  leaves existing templates alone, so a database that already has Preopsis's three keeps Vital signs
  only, which is the brief's rule for saved templates.
- **The "Clinical records" wording** was applied to the setting group, the feature switch, the ranges
  setting and the document block, not only the card, so one name is used everywhere.

## Differences from the plan

None in scope. The brief's "a `Box` with its kinds" is exactly what was built; `entry_id` is the
grouping it asked for.

## Automated test results

- `make lint` — clean.
- `make test` — Go all packages ok; Vitest `apps/web` 673 passed, `apps/evaluate` 31 passed,
  `packages/clinical` 820 passed; the CDK tests and the conductor's 36 passed, 0 failed.
- `make test-integration` — all packages ok (`internal/httpapi` included).
- `make e2e` — **161 passed, 5 skipped, 0 failed** (20 minutes), against `make dev` on a freshly
  migrated and seeded local database. J12 alone is 23 of them.

**Re-run after verification 1's F-1 fix (30 Dec):**

- `make lint` — clean.
- `make test` — Go all packages ok; Vitest `apps/web` **678 passed** (60 files), `apps/evaluate` 31
  passed, `packages/clinical` **822 passed** (40 files); the CDK and conductor tests 36 passed, 0
  failed.
- `make test-integration` — all packages ok (`internal/httpapi` included). No Go changed.
- `make e2e` — the journeys the fix touches, against `make dev`: J12 **23 passed**, the accessibility
  journey and J14 **7 passed**. The rest were unchanged by it (no Go, no shared component).

**Re-run after test report 1's three fixes (30 Dec):**

- `make lint` — clean.
- `make test` — Go all packages ok; Vitest `apps/web` 674 passed, `apps/evaluate` 31 passed,
  `packages/clinical` 821 passed; the CDK and conductor tests 36 passed, 0 failed.
- `make test-integration` — all packages ok. It caught the stale `TestObservationRangesLeftOpen`
  assertion described above, which is now corrected and green.
- `make e2e` — **160 passed, 5 skipped, 1 failed** (20m 43s). The one failure is J10's
  `test_two_clinical_summaries_from_the_editor_to_the_poa_summary`, whose Publish dialog still said
  "Checking the Question Sets…" when the assertion ran; it **passes on its own** (re-run
  immediately: 1 passed in 17.8 s). Nothing of S73's: J12 (23), J14 (2) and the accessibility
  journey (5) all passed. It is in [pending.md](../../pending.md) as a test-only flake.

**Re-run after test report 2's wording fix (30 Dec):**

- `make lint` — clean.
- `make test` — Go all packages ok; Vitest `apps/web` **679 passed** (60 files), `apps/evaluate` 31
  passed, `packages/clinical` 822 passed; the CDK and conductor tests 150 passed, 0 failed.
- `make test-integration` — all packages ok. No Go changed.
- `make e2e` — the journeys the panel's words touch, against `make dev`: J12 and the accessibility
  journey, **28 passed**.

**Re-run after verification 2's F-2 fix (30 Dec):**

- `make lint` — clean (exit 0).
- `make test` — Go all packages ok; Vitest `apps/web` 679 passed (60 files), `apps/evaluate` 31
  passed, `packages/clinical` **823 passed** (40 files); the CDK and conductor tests 36 passed, 0
  failed.
- `make test-integration` — exit 0, every package ok, `internal/apitest` (the new migration test)
  and `internal/httpapi` included.
- `cd apps/api && go test ./internal/repocheck` — ok.
- `make e2e` — **161 passed, 5 skipped, 0 failed** (20m 22s), the full run the verifier asked for,
  against `make dev` on the repaired local database. J10's publish-dialog flake didn't appear this
  time.

**Re-run after test report 3's wording fix (30 Dec):**

- `make lint` — clean (exit 0).
- `make test` — Go all packages ok; Vitest `apps/web` **681 passed** (60 files), `apps/evaluate` 31
  passed, `packages/clinical` 823 passed; the CDK and conductor tests 36 passed, 0 failed.
- `make test-integration` — exit 0, every package ok. No Go changed.
- `make e2e` — the journeys the panel's words touch, against `make dev`: J12 and the accessibility
  journey, **28 passed, 0 failed** (3m 14s).

## Hand checks for Rahul

- **A real screen reader** on the table (VoiceOver): the line names should be read as row headings
  and the dates as column headings. No tester here can drive VoiceOver (S67's T-20 is the same hand
  check).
- **A real phone.** Report 1's T-15 was done by rendering the episode page in a 390 px-wide iframe,
  because Chrome in the tester's environment refuses to shrink below 500 px. The measurements are
  real (a 386 px viewport, no sideways page scroll, both tables scrolling inside their cards, the
  Line column fixed), but touch on a real device wasn't tested. The automated cover is J12's and the
  accessibility journey's phone-size runs.
- **Printing a document that holds a Clinical records table** on paper. The PDF itself was read in
  T-17 and is covered by `DocumentPdf.test.tsx` and `paper.test.ts`; the print dialog is the only
  part no tester can drive.

These are the three cases report 1 lists as hand checks, including its one Blocked case (T-14.4,
the VoiceOver read).

## Suggested commits

1. `observation: boxes, the blood lines, and High or Low by sex` — `internal/observation`
   (`records.go`, `observation.go`, `testdata/levels.json`) with its tests, and the settings
   definition and `parseRanges`.
2. `db: group a clinician's values into entries` — migration 00056, the queries and the generated
   `internal/db`.
3. `api: one entry saved at once, and a whole entry entered in error` — `httpapi/observations.go`,
   `router.go`, `audit.go` with the integration tests.
4. `clinical: the clinical records table, and the document's boxes` — `packages/clinical`
   (`observations.ts`, `records.ts`, `documents.ts`, `index.ts`) with its tests, and the regenerated
   `internal/document/{list,defaults}.json`.
5. `web: the Clinical records card, the POA Summary section and the documents' tables` —
   `features/episodes/ClinicalRecords.tsx` (replacing `ObservationsPanel.tsx`), `observations.ts`,
   `PoaSummary.tsx`, `EpisodePage.tsx`, `features/documents/*`, `features/settings/*`, with their
   tests and `apps/web/AGENTS.md`.
6. `e2e: J12 widened for the boxes and the table` — `e2e/journeys/test_j12_observations.py`,
   `test_accessibility.py`, `test_j14_documents.py`.
7. `records: the table's name, the audit's wording and the in-error order` — test report 1's three
   exploration items: `features/episodes/observations.ts` (`tableName`) and `ClinicalRecords.tsx`,
   `httpapi/audit.go` with `audit_test.go`, `packages/clinical/src/records.ts`, and the stale
   assertion in `settings_integration_test.go`, each with its test.
8. `docs: S73's build notes, test plan and pending items`.
9. `records: a column's entry action covers every entry in it` — verification 1's F-1:
   `features/episodes/observations.ts` (`columnEntries`, `entryActionsTitle`) and
   `ClinicalRecords.tsx`, the `clash` rename in `packages/clinical/src/records.ts`, with
   `observations.test.ts`, `records.test.ts` and the widened J12 step.
10. `records: the … panel's words where a column holds several entries` — test report 2's
    exploration item 5: `entryActionsNote` in `features/episodes/observations.ts` and
    `ClinicalRecords.tsx`, with its test.


11. `records: two entries of one minute are told apart` — test report 3's exploration item 1:
    `entryCountNote` and `entryActionNames` in `features/episodes/observations.ts` and
    `ClinicalRecords.tsx`, with their tests.


**Verification 2's F-2** folds into the commits it belongs to, as the verifier suggests: the fixed
backfill in migration 00056, `TestObservationEntriesMigration`
(`internal/apitest/migrations_integration_test.go`) and the chain assertion in `TestEntryIdOnOldRows`
into **commit 2** (`db: group a clinician's values into entries`), since it is that migration's own
backfill; `records.ts`'s two guards and their case in `records.test.ts` into **commit 4**
(`clinical: the clinical records table…`).
