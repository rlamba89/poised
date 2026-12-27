# S64 build notes

**Brief:** [brief.md](brief.md). **Answers:** [answers.md](answers.md) (24 Dec 2026). Nothing is committed: Rahul commits after verification.

## What was built

### 1. The rule (`internal/episode/retention.go`)

A pure function first, as the brief asks:

- `episode.DeleteDue(facts, years, zone, now)` → the reason the tombstone records
  ("Retention: 8 years after it was archived") and whether it is due. Nothing is due unless the
  episode is **archived now**, so un-archiving stops the clock; a **hold** stops it too.
- `episode.DeleteDay(archivedAt, years, zone)` → the date it falls due, worked out **at the
  hospital** (A-20: the zone is passed in, never a literal), as a date at midnight UTC, the form the
  discharge and planned dates are kept in.
- `episode.DueWithin(due, days, now)` and `episode.DueSoonDays` (90) → what the screen lists.

Unit tests: `retention_test.go` (due, not due, held, un-archived, no years, the hospital's own day
either side of midnight, 29 February, the 90-day window).

### 2. Migration 00053

- **`episodes.archived_at`**, set exactly while the episode is archived
  (`episodes_archived_at_check`), so un-archiving clears it; backfilled from each episode's newest
  `archive` status event. It is a column, not a read of the history, because a deletion can't be
  undone and one value the database checks is worth more than a derived one. Both archive paths set
  it: `SetEpisodeStatus` (a clinician's Archive, `now()`) and `AutoArchiveEpisode` (the run's own
  time, so a run "as of" a later date starts the clock then).
- **The hold:** `retention_hold_at`, `retention_hold_by`, `retention_hold_reason`, all three set or
  all three NULL.
- **`episode_tombstones`:** ids, the trust, the hospital, the dates, when and why, and how many
  stored files went. **No name, no answers.** `patient_id` has no foreign key, because the record
  goes with the patient's last episode at the trust and the tombstone must outlive it. A trigger
  refuses any update or delete.
- **The foreign keys an episode's delete used to run into** (each proved by a test):
  - `login_links.episode_id` had no action, so the delete was **refused**; now CASCADE, and with it
    `patient_sessions.link_id` (a session whose link is gone is already dead: `TouchPatientSession`
    checks the link);
  - `login_links.patient_id` likewise, for the patient's record;
  - **`tasks.created_by_proms`** was `ON DELETE SET NULL`, which would break `tasks_creator_check`;
    now CASCADE. See "What the brief asked to prove" below.
- The job kinds `retention` (per hospital) and `housekeeping` (one per deployment), with their
  unique indexes.
- **`audit_log_org_page_idx (org_id, at DESC, id DESC)`**, replacing `(org_id, at DESC)`: the
  export's paging needs the order it reads in to be an index (see below).

### 3. The job (`internal/jobs/retention.go`)

- **`retention`**, one per hospital, daily at **03:00 there** (an hour after the auto-archive, so
  the run that archives an episode is never the run that could delete it). For each archived
  episode `DeleteDue` says is due:
  1. **the stored files first** (a missing object is no error), then
  2. in one transaction: the episode row (which takes its answers, notes, status history, tasks,
     grades, observations, messages, forms, flags, information, jobs, invite links and file rows
     with it), the patient's record if it was **their last episode at the trust**, their Preopsis
     account if **no trust has a record left**, and the tombstone.
  Files first on purpose: a run that dies half-way is safe to run again, while a row deleted before
  its files would leave files nothing names. **A limit of 50 per run**, and while a backlog is left
  the job comes back in 5 minutes instead of waiting for tomorrow.
  **Nothing is deleted while the trust or the hospital is suspended** (ORG-03), as nothing is
  archived — *builder's decision, automatic mode*: a suspended trust may be mid-dispute, and the
  auto-archive already works this way.
- **`housekeeping`**, one per deployment, daily at 04:00 in the deployment's zone:
  - **objects in storage over a day old with no `files` row** (S53's gap): an upload never
    recorded, a staging copy a move couldn't delete, or a file whose row has gone. One rule covers
    all of them, including the audit log's exports, which never have a row and so go after their
    day. Nothing younger than a day is touched, because an upload being recorded right now has no
    row yet. It pages storage (`List`) up to 5,000 objects a run.
  - **the `staff_sessions` rows nothing would accept any more** (S63 left them for ever). They are
    swept **by the real clock, not the run's**: `requireUser` judges a session by the real clock
    too, and a tester's "run the jobs as of 2035" would otherwise delete the session they are signed
    in with (there is a test for it).
- `Summary` gained `retentions`, `housekeepings`, `deleted`, `filesDeleted`, `patientsDeleted`,
  `accountsDeleted`, `orphanFiles`, `staleSessions`; the testers' page says them in words.

### 4. The screen

- `GET /api/o/{oid}/retention` (audited `retention.list`), `POST …/retention/{eid}/hold` and
  `DELETE …/retention/{eid}/hold` (audited `retention.hold` / `retention.release`): **whole-trust
  admins only**, as for the audit log and Settings. They name patients, so all three are audited;
  **the deletion itself writes no audit row** — no request makes it, and the tombstone is its
  record.
- **Due for deletion** (`/o/{trust}/h/{hospital}/retention`,
  `apps/web/src/features/retention/`): what is due in the next 90 days, plus every record being
  kept whatever its date, with **Keep this record** (a reason is required) and **Stop keeping**.
  A **Patient** box (name, identifier or hospital number) and **Show every archived episode** find a
  record long before its years are up — a complaint or a court case rarely waits for the last 90
  days, and a trust can have thousands of archived episodes. "Show every archived episode" gives the
  200 most recently archived (*builder's decision, automatic mode*: the e2e found that without a
  search a freshly archived record was past the cap on the local database, whose newest archives are
  dated by earlier "run as of" runs).
  Linked from the **Settings** page under "Keep episode data for (years)" rather than a twelfth
  top-bar link — *builder's decision, automatic mode*: the bar already carries eleven, and the
  setting is where an admin reads about the rule.
- An episode's page, once its record has been deleted, says so instead of "Episode not found":
  `loadEpisode` looks for a tombstone and answers the 404 with "This record was deleted on
  3 March 2035 under the trust's retention rule (Retention: 8 years after it was archived)."

### 5. The audit log's export (NFR-07)

Until now the whole file was built in memory and returned, so a Lambda's 6 MB answer limit made a
real trust's export a 500 on QA (22 Dec; the log said `unexpected status code: 413`). Now:

- `GET …/audit?format=csv` answers `{url, name, rows, bytes, expiresInSeconds}`. Go writes the CSV
  to the private file storage and signs a **five-minute** link that downloads it as an attachment,
  exactly as a file's Download does (S50). The Audit page's **Export CSV** is a button: it says
  "Preparing the export…", then follows the link **in a hidden frame**, so storage's error page
  never replaces the app, and shows any error on the page.
- The rows are read **a page at a time** (2,000; `ListAudit`'s `after_at`/`after_id`) and written as
  they come, into a temporary file, so neither the API nor the Lambda holds the whole log.
- **The export's own key prefix**, `exports/{org_id}/{uuid}` (`storage.ExportPrefix`), so it never
  mixes with an episode's files. It holds patients' names, so it goes after a day: a lifecycle rule
  on `exports/` in `infra/files_stack.py` (with its CDK test) and, for a local store, the
  housekeeping job.
- `Storage` gained **`Put`** (key, type, size, body) and **`List`** (prefix, after, max), with
  `Entry`; all three stores implement them (the Recorder's old test helper `Put` is now `Store`,
  and it has `Object`, `FailPut` and a settable `Now`). `storage.Local`'s key check now allows an
  export's key as well as a file's.
- Everything else is unchanged: whole-trust admins only, the trust's own rows, the filters, the
  "part 1 of N" rows (S49a), `csvSafe`, and the `audit.export` row written whether it works or is
  refused.

## Measured: how long an export takes (the brief asks)

On the local database (24 Dec), against API Gateway's 30 seconds and the Lambda's 25:

| Export | Rows | Bytes | Time |
| --- | --- | --- | --- |
| Trust A, the patient's rows only | 57,841 | 12.6 MB | **0.7 s** |
| Trust B, its whole log | 12,877 | 28.4 MB | **0.3 s** |
| Trust A, its whole log | 311,179 | **3.25 GB** | **52.7 s** |
| The integration test's made rows | 60,000 | 13.5 MB | **1.3 s** |

So **ordinary rows go at about 80,000 a second**: a real trust's whole log — even a million rows at
~220 bytes each, about 200 MB — is seconds, well inside 30. **The one that doesn't fit is this
local database's own shape:** 12,686 "Listed episodes" rows each naming ~2,493 episodes (S49a keeps
every id a list showed, Rahul 14 Nov), which is 3.25 GB of ids from thousands of automated runs
against a hospital with 3,600 episodes. No design we could build would answer that inside 30
seconds, and 3.25 GB does not fit a Lambda's 512 MB `/tmp` either, so making the file in the jobs
Lambda would not fix it.

**What was done about it** (builder's decision, automatic mode; please check it, Rahul):

- the export is **capped at 400 MB**, under a Lambda's `/tmp` and far above any real trust's whole
  log. Past it the caller gets a plain 422, "This export is too large to make in one go. Narrow the
  dates, the person or the patient and try again.", and **nothing is written to storage** — rather
  than the request timing out at API Gateway or the disk filling up (`exportTooLarge`, unit-tested
  with the figures above);
- **the index matters more than the paging.** The first paged version was quadratic: a page 150,000
  rows in removed 150,000 rows by filter (87 ms a page, 156 pages). Migration 00053 adds
  `(org_id, at DESC, id DESC)` and the query compares the whole row
  (`(a.at, a.id) < (after_at, after_id)`, against the largest values when there is no cursor), so
  each page is an index seek: 23 ms at the same depth, and the figures above.
- **`test_audit.py` now exports Trust A's log filtered by the run's own patient** where it used to
  export all of it, which proves the same thing ("Trust A's own log does name the episode") without
  asking for a 3.25 GB file. Trust B's whole log — 28 MB, over the 6 MB limit this session is about
  — is still exported in full, so the journey still covers a big one.

If Rahul wants a trust's **whole** log exportable whatever its size, that needs the jobs Lambda to
make it and the page to wait (the brief's fallback) **and** a streaming multipart upload to S3;
it is in [pending.md](../../pending.md) rather than built here.

## What the brief asked to prove: `tasks.created_by_proms`

Tried on Postgres 17 with the old `ON DELETE SET NULL` put back: **an episode's delete does not hit
it.** Postgres queues a statement's cascades first in, first out, so deleting the episode queues the
`episode_forms` delete (migration 00019) before the `tasks` delete (00022); the forms delete then
queues the SET NULL at the **end** of the queue, by which time the task row has already gone, and
the update finds nothing. That order holds only while the forms foreign key is older than the tasks
one, which nothing promises, so 00053 makes the key **ON DELETE CASCADE**: a PROMs review task
belongs to its form. `TestRetentionDeletesAnEpisodeWithEveryKindOfTask` deletes an episode carrying
one task of each kind (a person's, a rule's, the PROMs results', a pathway step's).

## Decided by the builder (automatic mode)

1. **Nothing is deleted while the trust or the hospital is suspended** (ORG-03), as nothing is archived.
2. **The screen is linked from Settings**, not the top bar (eleven links already).
3. **The retention job runs at 03:00 at each hospital**, the housekeeping at 04:00 in the
   deployment's zone; neither is a setting (as the auto-archive's 02:00 isn't).
4. **50 deletions per run**, and 5 minutes until the next run while a backlog is left.
5. **The deletion writes no audit row** (no request makes it); the tombstone is the record.
6. **The staff-session sweep uses the real clock**, not a run's "as of" time.
7. **The export is capped at 400 MB** (above).
8. **The export is answered as a link, not a 202 and polling**: see the measurements.
9. **The screen has a Patient search and a "show every archived episode" tick box**, and the latter
   is capped at 200 (above).
10. **The testers' "run the jobs as of" runs up to 20,000 jobs**, not `maxPerRun`'s 500
    (`maxPerTestRun`, capture mode only): every hospital now has **two** daily jobs, and the local
    database's 537 hospitals filled 500 with those alone, so a tester's run never reached the
    episode's own job. This also fixes the **known local `test_j8_reminders.py` failure** that S60,
    S62 and S63 each recorded as "the local database's job backlog filling `jobs.maxPerRun`".
    **The cost:** every `/qa/jobs/run` now works through all ~1,670 open jobs on this database
    instead of 500, so each one takes a few seconds longer and `make e2e` is slower. Production is
    untouched (`RunDue` still stops at 500 and comes back on its schedule).

## The NHS Records Management Code (the brief asks what it says)

See the note at the end of this file.

## Tests

- `make lint` — clean.
- `make test` — all green: Go unit, Vitest (610 web, 31 evaluate, 791 clinical), the CDK tests (149)
  and the conductor's (51).
- `make test-integration` — all green.
- **`make e2e` — 147 passed, 5 skipped, 0 failed** (16:04, against `make dev`). Including
  `test_j8_reminders.py`, which S60, S62 and S63 each recorded as a known local failure: raising the
  testers'-run limit (`maxPerTestRun`, decision 10 below) fixed it, because the local database's
  537 hospitals were filling `jobs.maxPerRun` before the episode's own follow-up was reached.

New or changed tests:

| Where | What |
| --- | --- |
| `internal/episode/retention_test.go` | the rule: due, not due, held, un-archived, no years, the hospital's own day, 29 February, the 90-day window |
| `internal/storage/put_list_test.go` | `Put` and `List` on all three stores: the local store's round trip through its own download route, a body that doesn't match its size leaving nothing, key order and paging, the prefix, `FailPut` |
| `internal/httpapi/audit_test.go` | `exportTooLarge`, with the measured figures |
| `internal/httpapi/retention_integration_test.go` | due / not due / held / un-archived / another trust's years; the rows and the stored file gone and the tombstone there; the audit log untouched; the tombstone frozen; a run that failed after the files runs again cleanly; a suspended trust; the patient's record and account; housekeeping (orphans, staging, exports, dead sessions, and nothing under a day old); a live staff session is not swept by an "as of" run; every kind of task; the screen's five cases |
| `internal/httpapi/audit_integration_test.go` | the export as a link (the trust's own key prefix, the name, the five-minute life, the byte count), storage failing is an error not an empty file, **an export over 6 MB** (60,000 rows, 13.5 MB) with its timing, the local store end to end, each trust's own prefix |
| `internal/httpapi/retention_integration_test.go` | a deleted episode pre-fills nothing |
| `infra/tests/test_files.py` | the `exports/` lifecycle rule |
| `apps/web/src/features/qa/jobsTime.test.ts` | the run's words for what was deleted and tidied |
| `e2e/journeys/test_audit.py` | Export CSV is a button that follows the link; the stream reads what the link gives |
| `e2e/journeys/test_retention.py` | the Due for deletion screen, a kept record's reason, Stop keeping, and a clinician refused |

**No e2e journey runs the jobs eight years ahead**: on a long-lived local database that would
delete every archived episode whose years are up, including the other journeys'. The deletion is
covered by the API-to-database tests and by the manual test plan.

## TypeScript Rahul must review

- `apps/web/src/features/retention/retention.ts` — the row's shape and the badge's word ("Kept",
  "Due now", "Due"). No dates are worked out here: Go sends `dueOn` and `overdue`.
- `apps/web/src/features/retention/RetentionPage.tsx` — the table, Keep this record (a reason box)
  and Stop keeping.
- `apps/web/src/features/audit/AuditPage.tsx` — Export CSV is now a button: it asks Go for the
  file, then opens the link in a hidden frame (`startDownload`, S50's own helper) and shows an
  error on the page.
- `apps/web/src/features/qa/jobsTime.ts` — the extra counts in the run's summary line.

## Suggested commits

1. `db: migration 00053, the retention clock, the hold and the tombstones (S64)` — the migration,
   the queries, `archived_at` on both archive paths.
2. `api: episode.DeleteDue, the retention and housekeeping jobs (S64)` — the rule and its unit
   tests, `internal/jobs/retention.go`, `Storage.Put`/`List` on all three stores, the storage tests.
3. `api: Due for deletion, and an episode's page after its record went (S64)` — the three routes,
   the audit actions, `deletedMessage`, the integration tests.
4. `api: the audit log's export is written to storage and downloaded by link (S64, NFR-07)` — the
   paged read, the cap, the audit tests, the `exports/` lifecycle rule and its CDK test.
5. `web: Due for deletion, and the Audit page's two-step export (S64)` — the page, the route, the
   Settings link, the Audit page, the jobs page's words.
6. `e2e: the export follows its link, and the Due for deletion screen (S64)`.
7. `docs: S64` — decisions, the plan and session tables, CLAUDE.md, pending.md.

## Hand checks for Rahul

- The real download of a big export in his own browser (the tester drives Playwright's Chromium).
- **An export's link opened again after five minutes** is refused: the tester can't wait five
  minutes inside a case. `internal/storage`'s `TestLocalDownload` covers the expiry, and the link's
  life is asserted in the integration test, but nobody has watched it expire in a browser.

---

## The NHS Records Management Code of Practice (checked 24 Dec 2026)

The brief says to check it and record what it says. **The pages themselves could not be read from
here:** `digital.nhs.uk` answers 403 to this machine's fetcher, `england.nhs.uk` answers 202 with an
empty body, and the old `transform.england.nhs.uk` host no longer resolves. What follows is **from
search results' own summaries of those pages**, not read off the page, so **Rahul and the clinical
safety officer should confirm it against the page before go-live** (a go-live item, with the
licences).

- The current Code is the **Records Management Code of Practice** published by **NHS England**
  (NHS England Digital's site holds it; the 2021 edition was NHSX's, and a 2023 edition is cited).
  Its retention schedule is Appendix II:
  <https://digital.nhs.uk/data-and-information/information-governance/guidance/records-management-code-of-practice/appendix-ii/retention-schedule-care-records>
- **Adult health records not covered by any other part of the schedule: 8 years**, counted from when
  the record stops being in use (the conclusion of treatment), then review and consider transfer to
  a Place of Deposit. **Our default `retentionYears` of 8 matches it, and the clock starts at the
  archive, which is never earlier than the discharge.**
- **Records involving an implant or a medical device: 10 years.**
- **Children's and young people's records: until the 25th birthday, or the 26th if the patient was
  17 when treatment ended.** Screening records: 10 years or the 25th birthday, whichever is longer.
- **The periods are minimums**, and the organisation holding the record is the one that decides: the
  trust is the controller, which is why `retentionYears` is the trust's setting and the Settings
  page says so.

**What this means for us, and what it doesn't:**

- A trust whose patients include children would have to set a longer `retentionYears` for the whole
  trust, because **the setting is one number and our clock doesn't know the patient's age**. That is
  a real gap against the Code, not a bug in this session: a per-patient rule ("until their 25th
  birthday") is not in the brief. It is now in [pending.md](../../pending.md) for Rahul and the
  clinical safety officer.
- The **hold** ("Keep this record", with a reason) is what covers a complaint, a claim or an inquiry,
  which the Code expects to stop a disposal.

---

## Fix round 1 (test report 1: 20 passed, 1 failed, 0 blocked)

### F1 — the Settings help text still described the pre-S64 rule (fixed)

`internal/settings`'s `retentionYears` help read "After this many years from the end of an episode,
its data is deleted (EPI-06). The trust, as controller, confirms it." Both halves were wrong after
this session: the clock starts the day the episode was **archived**, and **no one approves each
deletion** (Rahul, 24 Dec). It sits directly above the new "See what's due for deletion" link, so it
was the only place an admin read the rule before following it.

Now: "An episode's data is deleted automatically once this many years have passed since the day it
was archived (EPI-06). The trust, as controller, chooses the number; to stop one record going, keep
it on the Due for deletion screen." — which matches the screen's own sentence one click away.

Test first: `TestRetentionYearsHelpSaysTheS64Rule` (`internal/settings/settings_test.go`) — it
failed on all four points (no "archived", no "automatically", and the two old phrases still there),
then passed. It will fail again if the wording drifts back.

### C1 and C2 (cosmetic, "found while exploring") — both fixed

Both are in this session's own screen, and both are layout only, so there is no test for them
(nothing a unit test can see; the server-side limits they sit beside are already tested):

- **C1:** a long keep reason stretched the Keep column until **Archived** and **Due** collapsed to
  "D…"/"K…". The Keep column now has its own width (`w={260}`), the reason wraps and breaks long
  words instead of pushing the row wide, and the Due cell is `nowrap` like Archived.
- **C2:** the "Why is this record being kept?" box grew without limit, so the red refusal over 1,000
  characters landed thousands of pixels below the fold and the press looked as if it had done
  nothing. The box now stops growing at six rows (`maxRows={6}`), so the refusal stays in view. The
  1,000-character limit itself is unchanged (422, audited as REFUSED).

### Not changed

- **The page's two `GET …/retention` calls per load** (and so two "Opened what's due for deletion"
  audit rows) are React's dev-mode double render, as the tester says: `/api/me` doubles the same way
  on every page, and a production build renders once. Not a defect, and not S64's to fix.
- **The local database's state** after the tester's deletion runs (91 episodes deleted, ~1,712
  auto-archived as of 25 Dec 2034) is expected: the plan warned the deletion cases really delete.
  Nothing was re-seeded, because the next round's cases don't depend on the old data.

### Tests after the fixes

- `make lint` — clean.
- `make test` — all green (Go unit; Vitest 610 web, 31 evaluate, 791 clinical; CDK 149; conductor 51).
- `make test-integration` — all green.
- `make e2e` — **147 passed, 5 skipped, 0 failed** (14:3x, against `make dev`).
  The first run of the suite after the fixes had **one failure**,
  `test_staff_sessions.py::test_a_copied_cookie_stops_working_once_that_session_is_signed_out`:
  `Page.goto` timed out after 30 s on the episodes list, "waiting until commit" — the dev server
  never answered, so nothing about the page itself. Run on its own it passes in 11 s, and the whole
  suite then passed clean. Recorded here rather than hidden: it is a slow-machine hiccup on a local
  database carrying the tester's 318 k audit rows and ~1,700 open jobs, not a defect, but if it comes
  back on a clean database it is worth a look.

## Hand checks for Rahul (added by round 1)

- **T-15 at exactly 390 × 844.** Chrome would not make the tester's window narrower than 500 px, so
  the patient's pages were read at desktop width. The substance — that nothing about retention,
  deletion or exports appears on the patient's home or episode pages — was checked and is fine
  (S64 adds nothing to the patient's side at all); only the phone-width layout pass is outstanding.

### The test plan for round 2

- **T-01** gained two steps: read the Settings help text and check it says the S64 rule (F1).
- **T-16** is new: a long keep reason doesn't squash the table, the why box stops at six lines, and
  the over-1,000-character refusal is visible without scrolling (C1 and C2).
- A note at the top says what changed, so the tester doesn't re-walk the whole plan blind.

### Where round 1's fixes go in the suggested commits

- The Settings help text and its test → commit **5** (`web: Due for deletion, and the Audit page's
  two-step export (S64)`), with the Due for deletion page's two layout fixes: all three are what an
  admin reads and sees on that screen. (The help text lives in Go, in `internal/settings`, because
  that is where every setting's words live.)

---

## Fix round 2 (test report 2: 17 passed, 1 failed, 0 blocked)

### F1 (cosmetic) — the refusal from Keep this record was off-screen for any row below the fold (fixed)

Round 1 stopped the "why" box growing without limit, which the tester confirms is fixed, but the
refusal itself was still a **page-level** Mantine Alert at the top of the page. With 199 rows
showing, an admin who scrolled (or searched) to a row and then pasted an over-long reason saw
nothing at all: the alert was ~250 px above the top of the window and the row didn't change.

The refusal now belongs to the row that caused it. `RetentionPage.tsx` keeps two separate errors:

- `error` — loading the list failed (still the page-level alert above the table, where it belongs,
  because there is no table to put it in);
- `changeError` — `{episodeId, message}` from **Keep this record** or **Stop keeping**, drawn as
  red text (`role="alert"`) inside that row's Keep cell, under the buttons. It is cleared when the
  box is opened or cancelled, when the search or the checkbox changes, and whenever the list
  reloads, and it is rendered only for `changeError.episodeId === row.episodeId`, so a refusal can
  never appear against a different record.

**Test first:** `e2e/journeys/test_retention.py::test_a_refused_keep_says_so_beside_the_row` —
keeps a record with a 1,001-character reason and asserts the refusal is **inside the row**
(`row.get_by_text(...)`) and `to_be_in_viewport()`, that nothing was kept, and that Cancel puts the
row back. It failed on the first assertion before the change (the text existed only at the top of
the page) and passes after it. The 1,000-character limit itself is unchanged (422, audited as
REFUSED, already covered by the integration tests).

### Found while fixing: the list could be left showing the answer to an older request (fixed)

Writing the e2e case made the **existing** journey flaky: ticking "Show every archived episode" and
pressing **Show** while the first `GET …/retention` was still in flight left the page showing
whichever answer came back **last**, which was the 90-day list, and nothing asked again — so the
episode the admin had just searched for was simply absent until they pressed Show a second time.
The page now keeps a request counter (`asked`, a `useRef`) and ignores any answer that isn't the
newest. Both journeys then passed five runs in a row.

Rahul reads Go, not TypeScript: the whole of it is `const mine = ++asked.current;` when a request
starts and `if (mine !== asked.current) return;` before it writes anything into the page's state —
the Go equivalent of dropping a reply whose sequence number is stale.

### Not changed

- **The Files column counts a removed file** ("found while exploring"). That is right and
  deliberate: a removed file is struck through for staff but the **stored object still exists** and
  the retention job still has to delete it, so the count is what the job will clear. S50's wording
  is not S64's to change.
- **The double-click on Keep this record** (second POST 409, swallowed) is the intended outcome:
  one hold is made and the row renders correctly. With this round's change the 409 is no longer
  invisible in principle — but it still isn't shown, because `load()` clears `changeError` and the
  reload from the first POST wins. Nothing to fix: the record is kept, which is what was asked.
- **The page's two `GET …/retention` calls per load** — React's dev-mode double render, as in
  round 1.

### Tests after the fixes

- `make lint` — clean.
- `make test` — all green (Go unit; Vitest 610 web, 31 evaluate, 791 clinical; CDK 149; conductor 51).
- `make test-integration` — all green.
- `make e2e` — **147 passed, 5 skipped, 1 failed** in 16 min, and the failure is **round 1's same
  hiccup, in the same test**: `test_staff_sessions.py::test_a_copied_cookie_stops_working_once_that_session_is_signed_out`
  failed on `Page.goto` after 30 s "waiting until commit" on the episodes list — the Vite dev server
  never answered, nothing about the page. `test_staff_sessions.py` and `test_retention.py` run
  together straight afterwards: **6 passed in 25 s**. Recorded rather than hidden: twice now, on the
  same local database carrying the tester's ~320 k audit rows and the jobs behind them. It is worth
  a look if it ever appears on a fresh database, but it isn't S64's and it isn't a defect.
- The three retention journeys (including the new one) passed five consecutive runs.

### Cases report 2 didn't re-run

T-04, T-06 and T-07 (a kept record surviving a run eight years ahead, the patient's record going
with their last episode, and the patient's files going with it) and T-12 (the export when the file
store is away) were not re-run: the first three really delete, and all four passed in round 1 on
code this round didn't touch (`internal/jobs/retention.go`, `internal/episode`, `internal/storage`
are all unchanged). Each is covered by an API-to-database test, so nothing rests on the tester's
word alone. Not hand checks for Rahul.

### Where round 2's fixes go in the suggested commits

- The row-level refusal and the stale-answer guard are both in `RetentionPage.tsx` → commit **5**
  (`web: Due for deletion, and the Audit page's two-step export (S64)`).
- The new journey `test_a_refused_keep_says_so_beside_the_row` → commit **6**
  (`e2e: the export follows its link, and the Due for deletion screen (S64)`).

---

## Fix round 3 (test report 3: 17 passed, 0 failed, 0 blocked — nothing to fix)

Report 2's F1 (the refusal off-screen for a row below the fold) and the loading race found while
fixing it are both confirmed fixed in the browser: the refusal sits inside the row at viewport
y 735 of an 829-high window, the page has exactly one `role="alert"` and no page-top alert is left,
and three reload-and-search-at-once attempts all listed the searched patient at the first press of
**Show**. **No case failed, and the tester left no hand checks.**

### One change made anyway: the refusal's wording (from "Found while exploring")

The tester noticed the limit is really "1000 or fewer" while the words said "under 1000
characters.", because a reason of exactly 1,000 characters is accepted. They did not call it a
failure (the test plan asked for the old wording), but the words were simply wrong about the rule,
so they are now

> Keep the reason to 1000 characters or fewer.

**Test first:** `retention_integration_test.go`'s "a reason of 1000 characters is kept and 1001 is
refused, in those words" now asserts the exact message as well as the two statuses, so the words
and the limit can never drift apart again; it failed on the message before the change. The e2e case
`test_a_refused_keep_says_so_beside_the_row` and **T-16 step 7** of the test plan were updated to
the new wording. Nothing else changed: the limit itself, the route, the status (422) and the audit
row are as they were, and the web app shows whatever the API says (it holds no copy of the words).

### Not changed, from "Found while exploring"

- **Opening the "why" box doesn't move focus into it** — `document.activeElement` is `BODY` after
  pressing **Keep this record**, and one Tab reaches the textarea. Left as it is: autofocusing a
  box that appears inside a long table moves the page under the admin's eyes, and every other
  reason box in the app (un-archive, remove a file, clear a flag, correct an observation) behaves
  the same way. Changing it here alone would make this one screen the odd one out; it is worth
  doing for all of them together, which is not S64's scope.
- **Running the jobs "as of" a later date sweeps that day's audit exports early.** This is
  deliberate and correct. `housekeeping` reads the **real** clock only for `staff_sessions` (so a
  tester's "run as of 2035" can't sign everyone out); the orphan-object sweep reads the as-of clock
  like every other job, because on a real deployment the jobs only ever run on the real clock, and
  an export object over a day old is exactly what that sweep is for. The tester's three exports had
  already been downloaded. Noted in the test plan's "Out of scope" for any later round.
- **The sign-out oddity the tester could not reproduce** (`/api/me` still 200 in a second tab after
  one sign-out, on an attempt where their own tooling resized the window between calls, then twice
  correct on careful repeats). Nothing to reproduce here: S63's `staff_sessions` row is deleted
  inside `POST /api/logout`'s own transaction, so a 200 afterwards cannot come from a live row, and
  S63's own e2e case (`test_a_copied_cookie_stops_working_once_that_session_is_signed_out`) proves
  it on every run. Recorded in case it ever appears again.
- **The page's two `GET …/retention` calls per load** — React's dev-mode double render, as in
  rounds 1 and 2.
- **Exactly 1,000 characters being accepted** is the rule, not a defect; only the words were wrong.

### Where round 3's fix goes in the suggested commits

- The message, its integration assertion and the e2e wording → commit **4**
  (`api: Due for deletion, keeping a record, and the audit export's link (S64)`) for the Go side and
  commit **6** (`e2e: the export follows its link, and the Due for deletion screen (S64)`) for the
  journey, matching where each file already sits.

### Tests after fix round 3

Re-run on 26 Dec on the whole tree:

- `make lint` — clean (`go vet -tags integration ./...`, then `tsc --noEmit` in all three workspaces).
- `make test` — all green: Go unit (every package `ok`), Vitest **610** web, **31** evaluate,
  **791** clinical, CDK **149**, conductor **51**.
- `make test-integration` — all green, every package `ok` (`httpapi` 37.8 s, `jobs` 37.6 s),
  including `retention_integration_test.go`'s new word-for-word assertion of the refusal.
- `make e2e` — **not re-run this round.** `make dev` was not running when the fixes were checked
  (in automatic mode the conductor starts and stops it), and round 3's only change is one string.
  Both sides of it were compared directly instead: `retention.go:207` and
  `e2e/journeys/test_retention.py:107` hold the identical message
  "Keep the reason to 1000 characters or fewer.", and the Go integration test asserts it, so the
  journey cannot disagree with the API. The last full run (after round 2) was 147 passed, 5 skipped,
  1 failed, that failure being `test_staff_sessions.py`'s unrelated Vite `goto` timeout on this
  local database, which passed immediately on a re-run.

## Fix round 4 (verification 1: Needs fixes — F-1 and F-2, both on the Due for deletion screen)

Both findings were reproduced first, fixed test-first, and nothing else was touched: no route's
rules, no query, no migration, no deletion, no export.

### F-1 (must fix) — a row linked to the hospital in the address bar, not the row's own

**Reproduced** with a new e2e case before any fix: an episode archived at **Hospital A2**, listed on
**Hospital A1**'s Due for deletion page as Ada Admin, whose link landed on "Episode not found."
(`e2e/journeys/test_retention.py::test_a_row_opens_the_episode_at_its_own_hospital`, red with the
page's own alert in the failure output).

**Fix:** `RetentionPage.tsx` builds each row's link with `hospitalBase(trust.id, row.hospitalId)`
instead of the page's `base`. The row already carried `hospitalId` (`httpapi/retention.go`), and
`hospitalBase` is the same helper the episode **list** uses for its trust-wide All hospitals rows
(`EpisodeList.tsx:132`) — so this screen was the only trust-wide list not using it. One line, plus
a comment saying why.

**The test now passes** and asserts all three things: the row says Hospital A2, the episode opens
with the patient's name as its heading, and the address ends in **A2's** `/h/<id>/episodes/<eid>`.

### F-2 (minor) — the cut-off note described the other list

**What was wrong:** `more` was set whenever more than 200 rows matched, `all` or not, and the note
was written for the `all` list only ("Untick the box…" to an admin whose box wasn't ticked), with no
count of how many more there were.

**Decided by the builder (automatic mode).** The verifier offered two fixes: cap only with `all`, or
keep the cap on both lists and give the note a second wording. **Taken: keep the cap on both.** A
real trust can easily have more than 200 episodes due inside 90 days (eight years of archives at a
busy trust is tens of thousands of episodes), so the 90-day list is not in fact bounded by its 90
days; uncapping it would send every one of them in one response and name every patient in one audit
row. What was really missing was the count and the right way out.

**Fix, three small pieces:**
- `httpapi/retention.go`: the trimming moved into **`capRetention`**, which caps either list, keeps
  each one's own order (closest to deletion first by default, newest archive first with `all`) and
  returns **`matched`** — how many matched in all — now sent with the page.
- `retention.ts`: **`moreWords(page)`** gives the note. With the box ticked: "Showing the 200 most
  recently archived of 1204. Untick the box for the ones closest to deletion." Without it: "Showing
  the 200 closest to deletion of 231. Use the Patient box to find a particular record." Nothing is
  shown when the page holds everything that matched.
- `RetentionPage.tsx` prints `moreWords(page)` instead of the one hard-coded sentence.

**Tests first:**
- `apps/api/internal/httpapi/retention_test.go` (new, pure, no database): the default list at
  exactly `retentionShowAll + 1` rows is cut to 200 with `matched` 201 and `more` true, **keeping
  the query's order**; `all` is cut too but **reversed**; a short list is whole with `more` false;
  an empty list answers 0. It failed to compile before `capRetention` existed.
- `apps/web/src/features/retention/retention.test.ts` (new): `moreWords` for both lists word for
  word — the 90-day one asserted **not** to mention the box — and `dueWords`. Three of its four
  tests failed before the fix.
- `retention_integration_test.go` now decodes `matched` and asserts it with `more` on both the
  90-day list and the `all` list, so the API can't stop sending it.

**Why no 201-episode integration test** (the verifier suggested one): the boundary itself is pure
and is now tested at exactly 201 rows in microseconds, while 201 archived episodes through the
fixtures cost a lot of seconds per run and would prove the same `if`. The integration test covers
the wiring — that `matched` and `more` really reach the browser — which is the part a unit test
can't see.

### TypeScript Rahul has to review (two files, both small)

- `retention.ts`: `moreWords(page)` is a pure function returning the sentence (or `""`), and the
  `RetentionPage` type gained `matched: number`. No React, no fetching.
- `RetentionPage.tsx`: two edits — `to={hospitalBase(trust.id, row.hospitalId)}/episodes/…` on the
  patient's link, and `{moreWords(page)}` in place of the hard-coded sentence.

### The test plan

Round 4 added **T-17** (a record at **Hospital A2** opens from Hospital A1's list, and the other way
round, with Back) and **T-18** (the note's words and its count on both lists), and corrected T-02's
aside, which told the tester the 200 cap applied only to the ticked list.

### Notes the verifier raised that are not changed

They were listed as notes, not findings, and each is deliberate or out of S64's scope; they are
recorded here so a later session can pick them up:

- **The jobs Lambda's rights to the files bucket** stay for S70, as the brief says; worth a line in
  S70's brief that the **housekeeping** job will fail on every QA run until then.
- **`deletedMessage`'s spelled-out month** and its use of the deployment's zone: it is one error
  body, so it has to be one string; the month is spelled out so no country reads it the wrong way.
- **`episode.DueWithin` taking "today" in UTC** while its comment says "at the hospital": inside a
  90-day window it can never move a row by more than a day. Left alone rather than changing the
  rule's inputs after verification; the comment is the part that is wrong.
- **`storage.Local.Put` leaving a `.type` file behind after a failed rename:** the local store only,
  which `CONFIG_STRICT` refuses on a deployment.

### Where round 4's fixes go in the suggested commits

- F-1's one-line link and F-2's `moreWords`, with the new web unit test → commit **5**
  (`web: Due for deletion, and the Audit page's two-step export (S64)`).
- F-2's `capRetention`, its new Go unit test and the integration assertions → commit **3**
  (`api: Due for deletion, and an episode's page after its record went (S64)`).
- The new journey → commit **6** (`e2e: the export follows its link, and the Due for deletion
  screen (S64)`).
- The test plan's T-17 and T-18, and decisions.md's two new bullets → commit **7** (`docs: S64`).

### Tests after fix round 4

- `make lint` — clean (`go vet -tags integration ./...`, then `tsc --noEmit` in all three
  workspaces).
- `make test` — all green: Go unit (every package `ok`), Vitest **614** web (610 + the four new
  retention ones), **31** evaluate, **791** clinical, CDK **149**, conductor **51**.
- `make test-integration` — all green, every package `ok` (`httpapi` 36.6 s, `jobs` 37.0 s).
- `make e2e` — **149 journeys: 148 passed, 5 skipped, 1 failed** in 15 m 05 s, the new retention
  case among the passes. The failure is **`test_staff_sessions.py::test_a_copied_cookie_stops_
  working_once_that_session_is_signed_out`** (S63's), `Page.goto` timing out after 30 s "waiting
  until commit" on `/episodes` — the same Vite hiccup as the builder's rounds 2 and 3 (the
  verifier's own run didn't hit it). **Not S64:** it touches no retention, deletion or export code,
  and `curl` serves that very URL in 2 ms. Characterised afterwards by running it four times on its
  own: **fail, pass, pass, pass** — the first navigation after the dev server has been idle blocks
  past 30 s and every warm one is 3 s, so it is the dev server warming up, not the app. The three
  S64 journeys and `test_audit.py` were then re-run together: **10 passed**.

## Finished

Test report 3 passed every case it ran, with no hand checks. The plan status
([docs/plans/README.md](../../plans/README.md), [c10-go-live.md](../../plans/c10-go-live.md)), the
session's row in [docs/sessions/README.md](../README.md) (**Tested 24 Dec**) and
[docs/decisions.md](../../decisions.md) are all up to date. **S64 is ready for
`/verify-session S64`.**

## Finished again, after verification 1 (27 Dec)

[Verification 1](verify.md) gave **Needs fixes** for F-1 and F-2 (above); both were fixed test-first
on 26 Dec, and **[test report 4](test-report-4.md) passed every case it ran**: **19 of 19 run, 0
failed, 0 blocked, nothing to fix and no hand checks**. Five cases were not re-run and the report
says why for each — T-04, T-06 and T-07 really delete (they need a run eight years ahead), T-12
means breaking the file store under the conductor's live `make dev`, and T-13 watches a signed link
expire; nothing under any of them changed in round 4, whose whole diff is two lines of browser code,
one pure Go function and one new response field.

The tester re-proved both findings in the browser, in both directions and on both lists (T-17), and
read the new note's words and its per-trust count on Trust A (10206) and Trust B (998) (T-18). The
three things it found while exploring are **not** defects and are now recorded in
[docs/pending.md §3](../../pending.md) under S64's own heading: the count has no thousands separator
(cosmetic, and locale-bound if it is ever grouped, A-20); the **default** list's cut-off sentence
still can't be reached on this database, because round 1's run as of 2034 left nothing falling due
inside 90 days (it is unit-tested, and shares its code with the ticked list's, which was seen); and
the "run as of" orphan sweep clearing that day's exports, which is deliberate and already explained
above.

**Re-run on 27 Dec with no code change since round 4's fixes:** `make lint` clean; `make test` all
green (every Go package `ok`, Vitest **614** web, **31** evaluate, **791** clinical, CDK **149**,
conductor **51**); `make test-integration` all green. `make e2e` was last run in full after round 4's
fixes (148 passed, 5 skipped, and the one known dev-server warm-up failure in S63's
`test_staff_sessions.py`, characterised there).

The plan status, the session's row (**Tested 27 Dec**), [docs/decisions.md](../../decisions.md) and
[docs/pending.md](../../pending.md) are up to date. The suggested commits are unchanged from
"Where round 4's fixes go in the suggested commits" above. **S64 is ready for verification 2.**
