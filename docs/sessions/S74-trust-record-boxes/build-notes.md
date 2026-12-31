# S74 build notes — a trust's own clinical record boxes

**Builder:** automatic run (`make run-sessions`), 31 Dec 2026. Brief: [brief.md](brief.md); answers:
[answers.md](answers.md).

## Answers used

All three as recommended (Rahul, 30 Dec; [answers.md](answers.md)):

1. **A trust may add its own lines to Preopsis's two boxes.** Its lines come after ours; ours can't
   be renamed, changed or removed.
2. **A line's name, type and unit are fixed once a clinician has used it.** Retire it and add a new
   one to change them; its ranges, its order and new choices can still change.
3. **A choice, and Yes or No, can be marked "Abnormal".** Shown in words, holding nothing up.

## Decided by the builder (automatic mode)

Small choices with an obvious default, taken rather than asked:

- **A row that adds lines to one of Preopsis's boxes is the whole trust's** (`hospital_id` NULL,
  never retired, always on the POA Summary). Our boxes are the platform's and apply everywhere, so
  the lines added to them do too; it also keeps "the boxes at this hospital" one plain query and the
  uniqueness clean (one row per trust per box of ours). A box of the trust's **own** is still for
  every hospital or for one, as a document template is.
- **A box of the trust's own may not be called what one of Preopsis's is called** (case-insensitively;
  `observation.CheckBoxName`), so two boxes can never read alike. The trust's own names are unique in
  the trust in any case, retired ones included, as a care pathway's are.
- **A line is never taken away once used, only retired** (a 409 naming it). The brief says a line is
  retired, never deleted; an unused line may still be removed outright while the box is being built.
- **A line's id is `"x" + the uuid with no dashes`** (33 characters, letters and digits), so it fits
  `observations.kind` and can never collide with one of our kinds, none of which starts with "x".
- **A choice's option ids are `o1`, `o2`, … within the line.** A used line's existing choices keep
  their id and words; new ones get the next free number, which is unique for good because a used
  line's choices are never taken away.
- **A line's hard limits are required; its usual range is optional.** With no usual range, nothing on
  the line is ever marked High or Low, and nothing warns before a save: the line simply isn't in the
  `ranges` map. (A number line with a usual range gets an entry there, exactly as one of ours does.)
- **A number line's limits may be below 0** (base excess), which our own lines still refuse; the
  column's `value >= 0` check is gone and Go enforces each line's own limits.
- **A date value is refused in the future** (up to 14 hours ahead of the server's UTC clock, the most
  any time zone is ahead) **or before the patient's date of birth** — the same two rules an entry's
  time already had.
- **The seed's CRP line keeps a fixed id** (`x74b1`) and the seed only fills a box's lines in while it
  still has none, so running `make seed` again never redefines a line a clinician has used.

## What was built

### 1. The definition and the lookup, in Go (`internal/observation`)

New file **`boxes.go`** (with `boxes_test.go`, written first):

- `LineType` (`number`, `text`, `choice`, `yesno`, `date`), `Option` (id, label, **Abnormal**),
  `Band` (a usual range) and **`Line`**: a fixed id, a name, a type, and per type a unit, decimals,
  hard limits, a usual range (for everyone, or one for men and one for women), choices, and
  `Retired`.
- **`CheckLines(raw, current, used, newID) ([]Line, msg, locked)`** — the shape check. `current` is
  the box as stored, so an id the box already has keeps it and no other id is taken; `used` says
  which lines a clinician has used, whose name, type and unit are then fixed and whose choices keep
  their words. The third result says the refusal is a **locked change**, which the route answers
  **409** rather than 400 (the brief): the request is fine, the line has simply been used.
- **`CheckBoxName`**, `MaxLines` (40), `MaxOptions` (20), `MaxLineLabel` (100), `MaxBoxName` (200).
- **`Stored`** is one `record_boxes` row, and **`Set`** is *the boxes at this hospital*: Preopsis's
  two with the trust's added lines, then the trust's own by name. It builds `Boxes`, `Kinds`,
  `Measures` and `Ranges` from one place, so **the list, the entry, the correction, the documents and
  the summary all read the same thing** (the brief's "one lookup"). `Set.CheckEntry` and `Set.Check`
  replace the package-level `CheckEntry`: they refuse a retired box or line, a line of another box,
  a line twice, and a value its line doesn't take, and they put a choice's **own words** on the value
  (never the caller's), so an old result always says what it said.

`observation.go` and `records.go` changed with it:

- **`Kind` lost `Note bool` and gained `Type`, `Options`, `Trust` and `Retired`.** A kind with no
  type of its own is a number (a four-line `init`), so the table of our kinds stays short. Every
  `k.Note` became `k.Type == LineText`.
- **`Box` gained `Trust`, `OnSummary` and `Retired`.**
- **`Reading` gained `Choice` and `Date`**; the time checks moved into `checkTime`, shared by our
  lines and the trust's.

### 2. Migration 00057 and the queries

`00057_record_boxes.sql`:

- **`record_boxes`** (`org_id`, `hospital_id`, `platform_box`, `name`, `lines jsonb`, `on_summary`,
  `revision`, `retired`, who and when), with a unique name per trust in any case, at most one row per
  trust per box of ours, and a check that a row for one of ours is the whole trust's, never retired
  and always on the Summary.
- **`observations` gained `choice` and `value_date`**, and its checks were widened to
  **`observations_one_value`**: exactly one of `value`, `note`, `value_date`; a unit only with a
  value; a choice only with its words. The `value >= 0` and `value2 >= 0` checks are gone (a trust's
  line may go below 0) and so is "a number always has a unit" (a trust's number line may have none).
  **Every row saved before the migration is still valid** under the new check.
- The **no-edit trigger was rebuilt** knowing about both new columns, so neither can be changed.
- The **Down** turns the no-delete trigger off for the one delete it has to make (the values only the
  new columns could hold, a value below 0, and a number with no unit), then puts it back.

`db/queries/record_boxes.sql`: `ListRecordBoxes`, `RecordBoxesAt`, **`LockRecordBoxesAt`** (the same
rows `FOR SHARE`), `GetRecordBox` (`FOR UPDATE`), `CreateRecordBox`, `UpdateRecordBox`,
`UsedRecordLines`, `UsableRecordBoxes`. `observations.sql` now selects and inserts the two new
columns.

**The lock the brief asks for:** an entry save reads the boxes with `LockRecordBoxesAt` (`FOR SHARE`)
inside its own transaction, and a change reads the row with `GetRecordBox` (`FOR UPDATE`) before it
counts the used lines — so a first entry saved at the same moment as a locking change either comes
first (and the change is refused) or waits for the change (and is refused).

### 3. Routes

`internal/httpapi/record_boxes.go`: `GET`, `POST /api/o/{oid}/record-boxes` and
`PATCH …/record-boxes/{bid}`. Everyone in the trust reads them; **whole-trust admins** change them
(and never Preopsis support, which the router's `inPlace` already refuses every non-GET). Not
audited: no patient data. A stale save is a 409 `code: "stale"`, as a care pathway's is. The page
needs clinical records on for the trust or one of its hospitals (`trustPlaces.observationsAnywhere`).

`observations.go` now builds its view from the `Set` (`recordSet`), and `addParams` writes a number,
a text line's note, a choice (its option id **and** its words) or a date.

`document_templates.go`: the trust's Templates list carries **`recordBoxes`** (its own active boxes,
with the hospital each is for), and a save checks the Clinical records block's `boxes` against
`UsableRecordBoxes` through the new **`document.CheckWith`** — a template for every hospital may name
only the trust's trust-wide boxes, a template for one hospital those and its own, and a Preopsis
template ours only. A template already naming a box keeps it when the box is retired.

### 4. `packages/clinical` (TypeScript Rahul may want to read)

Small and contained:

- **`observations.ts`**: `Reading` gained `choice` and `valueDate`; `Level` gained `"abnormal"`.
- **`records.ts`**: `Box` gained `trust`, `onSummary` and `retired`; a new **`RecordLine`**
  (`{type, options}`) is passed to `recordTable` as one extra argument, and one small pure function
  `levelAt` decides a cell's level — a number by its usual range, a choice by whether the admin
  marked it Abnormal, anything else nothing at all. `records.ts` still knows nothing about which
  boxes exist.
- **`documents.ts`**: `checkTemplate(blocks, extraBoxes)` adds the trust's boxes to the Clinical
  records block's Boxes option, exactly as Go's `CheckWith` does. `RECORD_BOXES` stays Preopsis's two.

### 5. The web app

- **`features/episodes/observations.ts`**: `ObservationKind` now carries `type`, `options`, `trust`
  and `retired`; `EntryInputs` gained `choices` and `dates`; `valuesOf` is a switch on the type;
  `valueText` reads a date as a day (`formatDayOf`, the same day in every time zone) and a choice as
  its stored words; `cellText` reads **"Positive, Abnormal"**; `formLines` leaves a retired line out
  of the form; `tablesOf` leaves a retired **box** out unless the patient has entries in it.
- **`ClinicalRecords.tsx`**: `LineBoxes` draws a control per type (a menu, two buttons with neither
  picked and `role="group"`, a date box, a text box, number boxes); a retired line is marked
  "(retired)" and only shown where the patient has values; the POA Summary's `RecordsSummary` shows a
  trust's box only where "Show on the POA Summary" is on.
- **`features/recordBoxes/`** (new): `recordBoxes.ts` (the types and the pure rules, with
  `recordBoxes.test.ts`) and `RecordBoxesPage.tsx` — the list (Preopsis's first), **Add a box**,
  rename, retire and bring back, the lines editor (add, order, retire, choices, Abnormal), **Show on
  the POA Summary**, and a preview of the empty form. A used line says why it's locked. Inline forms,
  no modals; every control labelled; the move buttons say what they move.
- **`features/documents/boxes.ts`** (new, with its test): which of the trust's boxes a template for a
  given hospital may name. `TemplateEditor` adds them to the Clinical records block's tick list and
  to its own `checkTemplate`.
- Route **`/o/:orgId/h/:hospitalId/record-boxes`** (`routes.tsx`, `routes.test.ts`,
  `auth.tsx`'s `switchPath`), linked from **Settings** beside the clinical record ranges.

### 6. A long text on paper (the brief's documents bullet)

A table **row** was always drawn whole (`wrap={false}`), which was fine while every cell was a number
or a short High/Low. A trust's **text** line holds 2,000 characters, so a row can be taller than a
page, and React-PDF would move it to a page it doesn't fit and lose the rest. `paper.ts` now exports
**`tableRowLines`** and `DocumentPdf.tsx` keeps a row whole only while it fits (`wrap={tableRowLines(r)
> FITS_ON_A_PAGE}`), so a long text prints whole. The other half of pending.md's `Keep` note (a unit
between 45 and about 57 lines keeping only its `lead`, so the page before it can end on a heading) is
cosmetic and still open.

### 7. Seed

Trust A gets **"MRSA screening"** (Date taken, Site, Result with *Positive* marked Abnormal, plus
*Not done*) and **CRP** added to Blood results. Both made up. The seed is idempotent and only fills a
box's lines in while it still has none.

### 8. Smaller things

- **A retired box, or one whose every line is retired, no longer offers "Add an entry"** on the
  episode page, and a retired box carries a **Retired** badge. The server still refuses an entry, for
  a page open since before the change.
- **`TestATrustsLineIsNeverOneOfOurs`** keeps the brief's "scores, assessments and rules read our
  lines only" honest: a generated id can never be one of our kinds (none of ours begins with "x"),
  it fits `observations.kind`, and a trust's line called "Haemoglobin" doesn't replace ours.
- `apps/web/AGENTS.md` gained the feature's own paragraph.

## Differences from the plan

- The brief says "A locked change … is a 409 naming the line"; a **malformed** line is still a 400.
  `CheckLines` tells the two apart with its third result.
- The brief's "the boxes at this hospital … that the list, the entry, the correction, the documents
  and the summary all use" is `observation.Set`, built from one query. The wire shape of
  `GET …/observations` is **unchanged in shape** (`boxes`, `kinds`, `measures`, `ranges`): a trust's
  line simply joins `kinds` (and, for a number, `measures` and `ranges`), so the browser draws it
  without knowing whose it is, and no screen can read a line from two places.
- Lines added to one of Preopsis's boxes are the whole trust's, not per hospital (see "Decided by the
  builder").

## Test report 1 (31 Dec): 19 passed, 2 failed, 1 blocked

Both failures fixed test-first, with four of the eight "found while exploring" notes.

### F-2 (Major) — a stale save on the boxes page was refused in silence

`BoxForm.save` set **only** the stale mark and left the message empty, and `SaveError` draws nothing
without a message (`if (!error) return null`), so a 409 showed nothing at all and the admin went on
believing their change had saved. Every other page that uses it sets both (`SettingsPage`,
`TemplateEditor`). The page now sets both and draws the refusal in its own `role="alert"` Alert with
the **Reload** button inside it — `SaveError` itself is untouched, because it has no `role="alert"`
and adding one would change what `page.get_by_role("alert")` finds on the pages that already use it.

**Test:** `e2e/journeys/test_j18_record_boxes.py`, the second journey — the form is open, the box is
changed through the API, and the Save is expected to say so and offer Reload.

### F-1 (Minor) — a single value marked entered in error vanished with no way to see it

`recordTable`'s `inError` holds **whole entries** (every value of them marked), so a value marked
inside an entry whose other lines still count was in no part of the table at all: the cell was a
plain `—` and, where it was the line's only value, the row hid behind "Show all lines". It predates
S74 (the tester reproduced it on Preopsis's own lines, where S73 grouped readings into entries), and
it is fixed here because it is this session's tables and because "retired, never deleted" is no use
if a clinician can't see what they struck out.

- `packages/clinical/src/records.ts`: a column gains **`errors`** — the readings of its entries a
  clinician marked in error, by line, for the lines the column has no value left on, newest first
  (one pure function, `errorsOf`). A value that no longer counts only because it was **corrected** is
  not one of them (its history opens from the correction's cell), and a line another entry of a
  merged column has a value on isn't either. `lines` gains **`inError`**, so the screen can show the
  row while a **document** still prints only the lines with values (`filled`).
- `ClinicalRecords.tsx`: such a cell is a button named "Site entered in error on 1 Dec 2026: its
  history" and opens **`InErrorValues`**, a read-only panel with the value struck through, who
  entered it and who marked it, when and why. Nothing can be done from it: a value already marked
  takes no correction.

### Found while exploring: 1, 2, 3 and 4 fixed

1. **A server refusal stayed on the form after the name was changed** → the form clears it as soon as
   anything on it changes (`useEffect` on the name, hospital, Summary tick and lines). The stale mark
   stays, because only a reload can put that right.
2. **"Enter the box's name." before anything was typed** → shown only once the box has been typed in
   or left (`named`).
3. **The usual-range warning came before the whole-number refusal** → the browser now refuses too
   many decimals itself, in Go's own words (`decimalsOK`/`decimalsText` in
   `features/episodes/observations.ts`), exactly as it already refuses a diastolic above the systolic
   for the same reason (S46 test report 1, F-2). While fixing it: Go said "use at most **2 decimal
   place**", which only a trust's line can reach (ours take 0 or 1), so `decimalsText` now counts in
   words.
4. **A used number line re-opened with Decimals and Refuse below empty** → `observation.Line` had
   `omitempty` on `decimals`, `hardMin` and `hardMax`, so a 0 was left out of the JSON the page draws
   its boxes from. The three are now always sent.

**Not changed, and why:**

- **5, a long text leaving most of a printed page blank.** That is the S74 change itself: a row is
  kept whole only while it fits a page, so a tall one moves rather than being cut off. Squeezing it
  would mean splitting a row, which React-PDF can't do without losing its frame lines.
- **6, the POA Summary not marking a retired line.** The Summary and the documents share one set of
  rows (`recordDocTables`), and "(retired)" is about the trust's **form**, not about the result: on
  paper it would read as if the patient's result had been withdrawn. The episode page marks it
  because that is where entries are added.
- **The note on T-15** (the Settings link stays with clinical records off, and the page then says so)
  is the setting's own behaviour, as the clinical record ranges are.

## Hand checks for Rahul

- **B-1 (test report 1): 200% browser zoom and a 320 px window** on the Clinical record boxes page
  and an episode's Clinical records card. The tester's Chrome could not resize its own window or zoom
  the page; with CSS zoom at 2 it found nothing cut off on the page itself, but the app's shared top
  navigation did clip, which isn't this session's.
- The axe contrast finding on Mantine's default error colour is in [pending.md](../../pending.md): a
  one-line theme change would fix every form at once, and that is Rahul's call.

## Automated tests

Written test-first in each case.

- **Go unit** (`internal/observation/boxes_test.go`): every type's checks and edges, a duplicate
  name, a duplicate line, ranges out of order, a plain range and bands together, too many lines, a
  locked rename/retype/re-unit/removal (and that it is reported as *locked*), an unused line still
  free, a used choice line's words, the set's order and the trust's lines joining the kinds,
  measures and ranges, an entry of every type, every refusal, a value below 0 on a trust's line and
  on ours, and a retired box and line.
- **Go integration** (`httpapi/record_boxes_integration_test.go`): the five cases per route (happy
  path, no sign-in, wrong role — a clinician, a trust super clinician and one hospital's admin —,
  another trust's, invalid input), CRP on Blood results and the refusals around a platform row, a
  stale save, the locked line decided under the lock, an entry of every type with its correction,
  the stored words surviving a change to the choices, another trust's box and one hospital's box at
  the other hospital, and a retired box and line.
  `document_templates_integration_test.go`: the trust's boxes offered and taken, another trust's box,
  one hospital's box in a trust-wide template, a made-up key, a Preopsis template, and a retired box
  (no longer offered, kept by a template that already names it).
  `apitest/migrations_integration_test.go`: **migration 00057 run over rows saved before it** — both
  survive, the new values are allowed, the one-value check and the no-edit trigger hold, and Down
  takes the columns and the table away.
- **Vitest**: `packages/clinical/src/records.test.ts` (a trust's lines, Abnormal, a choice the line
  no longer offers, no lines given at all), `apps/web/.../observations.test.ts` (each type read and
  sent, a retired line and box, no change on anything but a number, corrections),
  `features/recordBoxes/recordBoxes.test.ts` and `features/documents/boxes.test.ts`.
- **e2e**: new journey **`e2e/journeys/test_j18_record_boxes.py`** (2 tests) — Ada makes a box with a
  line of each type and adds one to Blood results; Cara fills it in twice in the controls each type
  gets, reads the two entries side by side with "Positive, Abnormal" and the change on the number
  only, and corrects a choice; the box shows on the POA Summary and in a document's PDF; a used line
  can't be renamed and is retired instead, and the patient's old result is still there. The new page
  joined the axe journey (`test_accessibility.py`).

**Added for test report 1's failures** (each written first, and seen to fail):

- `packages/clinical/src/records.test.ts`: a column's `errors` for one value marked in error, the
  whole chain where the correction was the one marked, nothing at all for a value only corrected or
  for an entry all in error, and nothing where another entry of a merged column has the value (F-1).
- `apps/web/.../observations.test.ts`: too many decimals refused in Go's words, on an entry and on a
  correction, with the usual-range warning still only a warning (found while exploring 3).
- `internal/observation/boxes_test.go`: the plural in "use at most 2 decimal places", and a number
  line's limits of 0 being in the JSON the page draws its boxes from (exploring 3 and 4).
- `e2e/journeys/test_j18_record_boxes.py`: the empty cell that still opens what was marked (F-1), and
  a stale save refused in words with Reload (F-2).

### Results (31 Dec, after the build)

```
make lint                 clean (go vet with the integration tag, tsc on every workspace)
make test                 Go: every package ok · Vitest: web 62 files / 700 tests,
                          evaluate 2 / 31, clinical 40 / 826 · CDK and conductor tests ok
make test-integration     go test -tags integration ./...  — every package ok
make e2e (full)           161 passed, 5 skipped, 2 failed, then both re-run green:
                            · J18's second test and J9's lifecycle failed only because the
                              builder edited ClinicalRecords.tsx and J18 itself while the
                              20-minute run was going (Vite reloads every open page);
                            · re-run on their own: J18 2/2, J9 1/1.
                          One real fault the run found: the new page's form failed the axe
                          contrast check (see below). After the fix,
                          J18 + accessibility + J12 + J14 together: 32 passed.
```

### Results (31 Dec, after test report 1's fixes)

```
make lint                 clean
make test                 Go: every package ok · Vitest: web 62 files / 702 tests,
                          evaluate 2 / 31, clinical 40 / 829 · CDK and conductor tests ok
make test-integration     go test -tags integration ./...  — every package ok
make e2e (full)           163 passed, 5 skipped, 0 failed (22m40s), with nothing edited
                          while it ran. J18's two journeys, J12's 22, J14's and the axe
                          journey are all in it.
```

**The one real fault the suite found, and the fix:** Mantine's error colour (`red.6`, `#fa5252`) on
white at 12 px is **3.28:1**, under WCAG 2.2 AA's 4.5:1 — so "Enter the box's name." on the new form
failed axe. The form now draws that message in `red.8` (about 5.9:1). **This is Mantine's default
everywhere, not only here**: no other page happened to show a field error while the axe journey ran,
so S67 never hit it. A one-line theme change (`--mantine-color-error` → `red.8`) would fix every form
at once; that is a decision for Rahul, so it is in [pending.md](../../pending.md) rather than done
here.

## Test report 2 (31 Dec): 15 passed, 0 failed, 1 blocked — the session passed manual testing

Both of report 1's failures confirmed fixed (**F-1** the single value marked entered in error, **F-2**
the stale save), the four "found while exploring" fixes confirmed, every regression case R-01–R-06
passed, and the main happy paths re-run. **No code changed after this report.**

**Blocked (not a failure): B-1, 200% browser zoom and a 320 px window** (T-16 step 2). The tester's
Chrome still can't resize its own window or zoom the page, so it measured the same local app in
headless Chromium instead: at **200%** (756 CSS px) neither the Clinical record boxes page nor an
episode's Clinical records card scrolls sideways or cuts anything off; at **320 px** the boxes page
does scroll sideways (scrollWidth 541), and so do the trust's other admin pages at that width
(Procedures 888, Document templates 580, Care pathways 457, Settings 393). So the new page behaves
like its neighbours and this isn't an S74 fault — whether staff list pages should fit a 320 px window
at all is **a hand check and a decision for Rahul**, as is confirming 200% by eye in a real browser.

### Found while exploring — not changed, and why

Four cosmetic notes, none a failure of a test case, and all left alone because the report is clean and
a change now would go to Rahul unverified. They are small and self-contained if he wants them:

1. **A server refusal on the *entry* form doesn't clear when the value changes** (the box form's
   equivalent was fixed in round 1). The refused line stays until the next save; what was typed is
   kept and the next save is judged afresh, so nothing is lost or wrongly accepted.
2. **Opening the box form leaves focus on `<body>`** (the **Add a box** button it was on is gone). The
   next Tab lands just above the form, so nothing is unreachable.
3. **Moving a line keeps focus on the place, not the line** — pressing *Move Result up* twice moves
   two different lines. The same is true of the lines editors S54's templates and S60's pathways use.
4. **A correction's table redraw takes a moment** — reading the table in the same instant as **Save
   correction** can still show the old value; it refreshes itself.

Items 2 and 3 are one pattern (focus following a control that moves or disappears) and would be worth
one pass across the lines editors rather than a patch here.

### Results (31 Dec, after test report 2 — confirming the tree is green with nothing changed)

```
make lint                 clean
make test                 Go: every package ok · Vitest: web 62 files / 702 tests,
                          evaluate 2 / 31, clinical 40 / 829 · CDK and conductor tests ok
make test-integration     go test -tags integration ./...  — every package ok
make e2e                  not re-run: no code changed after report 1's fixes, whose full run
                          was 163 passed, 5 skipped, 0 failed (above).
go test ./internal/repocheck   ok, after the docs were written
```

## Suggested commits

One per step, each with its tests:

1. `api: a trust's clinical record boxes and lines, as values (S74)` — `internal/observation`
   (`boxes.go`, the `Kind`/`Box`/`Reading` changes) and its tests.
2. `db: record_boxes, and a value that is a choice or a date (S74)` — migration 00057, the queries,
   the generated `internal/db`, and the migration test.
3. `api: the record-boxes routes and the one lookup of a hospital's boxes (S74)` —
   `httpapi/record_boxes.go`, `observations.go`, `router.go`, `document_templates.go`,
   `internal/document`, and the integration tests.
4. `clinical: a trust's lines in the table and in a document template (S74)` — `packages/clinical`.
5. `web: the Clinical record boxes page, and the trust's lines on the episode (S74)` —
   `features/recordBoxes/`, `ClinicalRecords.tsx`, `observations.ts`, `features/documents/boxes.ts`,
   the route and the Settings link.
6. `seed: Trust A's example box and CRP (S74)` — `cmd/seed`.
7. `e2e: J18 for a trust's own boxes, and the new page in the axe journey (S74)`.
8. `docs: S74 built, tested and verified` — the session's notes, the plan and the sessions table.
