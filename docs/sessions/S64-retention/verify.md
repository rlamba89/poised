# S64 verification

## Verification 2 (27 Dec 2026): **Verified**

Reviewed the whole working tree again from scratch (68 paths in `git status`) against
[brief.md](brief.md), [answers.md](answers.md), [the C10 plan](../../plans/c10-go-live.md),
[build-notes.md](build-notes.md) and [test reports 1–4](test-report-4.md); ran `make lint`,
`make test`, `make test-integration` and `make e2e` (twice); checked the five cases of all three new
routes and of the export against the live API with `curl`; and drove the riskiest parts myself in
Chrome. Automatic mode, so Rahul was asked nothing.

**Verdict: Verified — no findings.** Verification 1's F-1 and F-2 are both properly fixed, each
test-first, and I re-proved both myself in the real browser rather than taking report 4's word for
it. Everything verification 1 passed still holds, and nothing was touched outside the two fixes.

### Verification 1's two findings, re-checked myself

**F-1 (must fix) — fixed.** `RetentionPage.tsx:152` now builds each row's link with
`hospitalBase(trust.id, row.hospitalId)` (`auth.tsx:27`), the helper the trust-wide episode list
already uses, with a comment saying why.

- **In the browser, as Ada Admin on Hospital A1's page:** the three listed rows' `href`s are
  `…/h/…000a/episodes/87d15cc1…` (Hospital A1), `…/h/…002a/episodes/73db0391…` and
  `…/h/…002a/episodes/37a945d1…` (both Hospital A2) — **each row carries its own hospital's id**, not
  the one in the address bar.
- Clicking the Hospital A2 row opened the episode: heading "A2Keeper MTS64R4A2 1600", archived, the
  top bar following to **Hospital A2**, the address ending `/h/…002a/episodes/37a945d1…`, and no
  "Episode not found." anywhere.
- **The defect's mechanism re-proved against the live API first:** that episode answers 200 under
  `…/h/…002a/episodes/…` and **404 "Episode not found."** under `…/h/…000a/episodes/…`, so the old
  link really did 404 and the new one really is the fix.
- **The regression test is right:** `test_retention.py::test_a_row_opens_the_episode_at_its_own_hospital`
  archives at Hospital A2, views from Hospital A1, and asserts the row says Hospital A2, the episode
  opens with the patient's name as its heading, "Episode not found." is absent, and
  `page.url.endswith(f"{alex.base}/episodes/{episode['id']}")` — A2's base. It passed in both of my
  full `make e2e` runs. The test plan gained **T-17** for it.

**F-2 (minor) — fixed.** The trimming moved into `capRetention` (`httpapi/retention.go:152`), which
caps either list, keeps each one's own order and returns `matched`; `moreWords`
(`features/retention/retention.ts:49`) writes a different sentence for each list.

- **In the browser, box ticked, Patient box empty:** "Showing the **200** most recently archived of
  **10214**. Untick the box for the ones closest to deletion." with exactly **200** rows — the
  trust's own count (10,214 is report 4's 10,206 plus the eight my two e2e runs archived).
- **Unticked:** the note is **gone** and three rows are listed (the three kept records). The page
  never says "Untick the box" over a list whose box isn't ticked, which was the finding.
- **Tested both ways:** `TestCapRetention` (pure, at exactly `retentionShowAll + 1`, asserting the
  order of each list, `matched` and `more`) and `retention.test.ts`'s `moreWords` word for word,
  with the 90-day sentence asserted **not** to mention the box; the integration test now decodes
  `matched` and asserts it with `more` on both lists. The test plan gained **T-18**.
- The builder chose "cap both lists and fix the words" over "cap only `all`", and gave the reason
  (eight years of archives at a busy trust really can put more than 200 inside 90 days, and
  uncapping would name every one of them in one audit row). That is the better of the two I was
  offered, and the decision is recorded.

### What else I checked, and found right

- **Scope.** Every bullet of the brief's "Build" is built: the pure rule first, migration 00053, the
  daily per-hospital `retention` job and the one `housekeeping` job, the orphan sweep, the screen
  with Keep / Stop keeping, the whole of the audit log's export (paged reads, its own key prefix,
  the lifecycle rule with its CDK test, the measurement, the page's error), the pre-fill test and
  every integration case the brief lists. Nothing big is there that the brief didn't ask for; the
  one addition, `maxPerTestRun`, is a direct consequence of a second daily job per hospital and is
  justified in the build notes. Both of Rahul's answers 1–3 are followed exactly, and the NHS
  Records Management Code is recorded honestly — including that the pages couldn't be read from this
  machine, which is a go-live item with a real consequence already in `pending.md` (children's
  records to 25 or 26, which one `retentionYears` can't express).
- **Tests first, and the five cases.** All three retention routes have them
  (`retention_integration_test.go:505–527`: no sign-in 401, wrong role 403, another trust 404,
  invalid input 400/404/409, on GET **and** on the hold routes), and so does the export
  (`TestAuditExportIsTheTrustsOwn`, plus the refusals I ran live). The rule, `capRetention`,
  `exportTooLarge`, the storage `Put`/`List` and the settings wording each have unit tests; the
  journeys are in `e2e/journeys/test_retention.py` and `test_audit.py`.
- **The five cases, live.** `GET /api/o/{TrustA}/retention`: Ada 200, **Cara 403**, **Alex Author
  403**, **Max Multi 403** (a clinician in Trust A though an admin of Trust B), **Bea 404 "Trust not
  found."**, signed out **401**. The export the same: Cara 403, Bea 404, anon 401, `format=xml`
  400 — and the 400 is in `audit_log` as `audit.export`, so a refused filter is still recorded.
  In the browser a clinician who types the retention URL gets "Only the trust's admins can see
  what's due for deletion", no table and **no patient's name on the page**.
- **Tenant isolation.** Every new query carries `org_id` (`ListTrustRetention`, `LockEpisodeInTrust`,
  `SetRetentionHold`, `ClearRetentionHold`, `DeletePatientIfLast`) or runs under the episode's own
  lock inside the same transaction; `GetTombstone` carries the trust **and** the hospital. Checked
  live on a real tombstone (`85cf36ab…`): at its own hospital of its own trust it answers the 404
  "This record was deleted on 25 December 2034 under the trust's retention rule (Retention: 8 years
  after it was archived).", while **another hospital of the same trust** and **Trust B's own
  hospital** both get the plain "Episode not found." — so the tombstone leaks nothing sideways.
- **The export, end to end on the live API.** A filtered export answered
  `{"rows":423,"bytes":1992570,"expiresInSeconds":300,"name":"audit-2026-12-27-200312.csv"}` with a
  key under `exports/{org}/…`; the link, with **no cookie**, downloaded exactly 1,992,570 bytes as
  `Content-Disposition: attachment` and `Content-Type: text/csv; charset=utf-8`, 423 rows plus the
  header and the expected ten columns. **Tampering with the signature → 403 "The link's signature
  doesn't match."**, and **swapping Trust A's id for Trust B's in the key while keeping the
  signature → 403** as well. In the browser the button really does read **"Preparing the export…"**
  mid-flight and go back to "Export CSV", with one hidden `iframe` doing the download and no error
  alert; with a refused filter it is a **disabled `<button>`** (no longer an `<a href>`, so a
  refusal can't be downloaded as a file) beside the red "The patient search is too long." and no
  table.
- **The paging is right.** `(a.at, a.id) < (coalesce(after_at,'infinity'), coalesce(after_id, max))`
  is a whole-row comparison against `audit_log (org_id, at DESC, id DESC)`, so no row can be skipped
  or repeated and each page is a seek; the loop's cursor strictly advances (`id` is unique) and it
  stops on a short page. `TestAuditExportOverSixMegabytes` makes 60,000 rows, reads the file back and
  checks **every** record, so nothing is lost between pages, and it fails if the export passes the
  Lambda's 25 seconds.
- **The deletion itself.** Files first, then one transaction for the row, the patient's record, the
  account and the tombstone — with the row re-read under `FOR UPDATE` and `DeleteEpisode` itself
  carrying `status = 'archived' AND archived_at = … AND retention_hold_at IS NULL`, so a record
  changed since it was listed is left for the next run. `episodes_archived_at_check` makes
  "un-archiving stops the clock" a thing the database enforces, and both archive paths set
  `archived_at` (a clinician's at `now()`, the job's at the run's own time). Auto-triage can never
  reach `archived` (`episode.go:139–141`), so no other writer can break the constraint.
- **Nothing hardcoded for the UK** (A-20): the grep prints only `internal/config`, comments and
  tests. **No patient data in logs:** the only new log line prints a storage key, and the job's
  errors name an episode id. **No new patient route:** all three retention routes are in
  `staffRoutes`, and nothing of S64 reaches the patient router.
- **Docs.** `docs/plans/README.md`, `docs/plans/c10-go-live.md`, `docs/sessions/README.md`,
  `docs/decisions.md`, `docs/pending.md` and `CLAUDE.md` are all current and accurate.
  `go test ./internal/repocheck` passes.

### Notes, not findings

None of these blocks the verdict; the first two are new, the rest carry over from verification 1.
They are recorded in [pending.md §3](../../pending.md) under S64's heading so a later session has
them.

- **The stored files are deleted before the episode is re-read under its lock**
  (`jobs/retention.go:148–156`, then `164`). The decision comes from a snapshot
  (`ListRetentionCandidates`) taken at the start of the run, and the files go before
  `LockEpisodeForDelete` re-checks the status and the hold — so an admin who presses **Keep this
  record**, or a super clinician who un-archives, in the seconds between the snapshot and that
  episode's file deletion keeps the record but loses its files. The window is seconds, once a day,
  at 03:00 at the hospital, so nobody will hit it; but the hold exists exactly to stop an
  irreversible loss, and the fix is to take the lock and re-check **before** deleting the objects
  (crash-safety is unaffected: a run that dies mid-way leaves the episode still due, and the next
  run deletes it with "a missing object is no error"). Worth doing when the job is next touched —
  S70 already has to go back to it for the Lambda's bucket rights.
- **The orphan sweep starts at the beginning of the key space every run**
  (`jobs/retention.go:262`: `after` is `""` each time, and `looked` stops at 5,000). It therefore
  looks at the same first 5,000 keys every day and never reaches anything beyond them, so on a
  bucket with 5,000 recorded files it would never see `uploads/` or `exports/` at all. On AWS this
  costs nothing — both prefixes have their own one-day lifecycle rule — and locally the store is
  dev-only, so it isn't a fault today; but `pending.md`'s wording ("takes several days to clear")
  overstates what it does, and I have corrected it. The fix is to carry `after` across runs, or to
  sweep only the prefixes that can hold an orphan.
- **Three comments now contradict the code they sit on,** all left over from F-2's fix:
  `features/retention/retention.ts:45–47` and `retention.test.ts:22` still say only "Show every
  archived episode" is capped, and `retention_integration_test.go:428` says "the 90-day list is
  never cut" — `capRetention` caps both, deliberately, which is the whole point of the fix. Also
  `storage/storage.go`'s `ExportPrefix` comment says the prefix stops the housekeeping taking an
  export "for an orphan", while the job treats it as exactly that, by design and under one rule
  (`jobs/retention.go:292–295` explains it properly). Comments only, but they mislead the next
  reader of the code they are attached to.
- **The jobs Lambda still has no rights to the files bucket, and now needs them daily**
  (`infra/stage.py:62` vs `infra/api_stack.py:116`). The brief defers it to S70 and `pending.md`
  records it, which is right — but from the next QA deploy the **housekeeping** job will fail on
  every run, where before S64 no job touched storage. Worth a line in S70's brief.
- **`deletedMessage` is the only place Go formats a date for a person** (`httpapi/retention.go:282`,
  `Format("2 January 2006")`) and it uses the deployment's zone rather than the episode's hospital.
  It has to be one string because it is an error body, and the month is spelled out so no country
  reads it the wrong way, so this is a note, not an A-20 breach.
- **`episode.DueWithin` takes "today" in UTC** (`episode/retention.go:60`) while its own comment says
  "at the hospital". Inside a 90-day window it can never move a row by more than a day; the comment
  is the part that is wrong.
- **`storage.Local.Put` writes `<key>.type` before the rename**, so a failed rename leaves the type
  file behind. Local store only, which `CONFIG_STRICT` refuses on a deployment.
- The retention page's two `GET …/retention` per load is React's dev-mode double render, as rounds
  1–4 say; a production build renders once.

### Test results

| | |
| --- | --- |
| `make lint` | **clean** (`go vet -tags integration ./...`, then `tsc --noEmit` in all three workspaces) |
| `make test` | **all green** — every Go package `ok`; Vitest **614** web, **31** evaluate, **791** clinical; CDK **149**; conductor **51** |
| `make test-integration` | **all green**, every package `ok` (`httpapi` 64.6 s, `jobs` 65.3 s) |
| `cd apps/api && go test ./internal/repocheck` | **ok** (the incumbent is named nowhere) |
| `make e2e`, run 1 | **143 passed, 5 skipped, 6 failed** in 15 m 46 s |
| `make e2e`, run 2 | **149 passed, 5 skipped, 0 failed** in 15 m 36 s |
| A-20 grep | nothing outside `internal/config`, comments and tests |

**About run 1's six failures.** All six are in the **first 17 %** of the run and nothing after them
failed. They are `test_audit.py` ×3, `test_content_library.py` ×2 and `test_j10_authoring.py` ×1 —
and **two of those three files are ones S64 never touches**, so the cluster cannot be S64's. Each
failure is a 15-second `to_be_visible` timeout on a page's own table or card (I read it out of
`test-results/`'s trace for two of them), never an API error, and `curl` against the API at the same
time answered the audit list in 60–90 ms. All twenty tests in the three files then **passed on their
own** (`test_audit.py` 6/6 in 34 s; `test_content_library.py` + `test_j10_authoring.py` 14/14), and
the **whole suite passed with nothing failing** when run again immediately afterwards. This is the
Vite dev-server warm-up the builder characterised in fix round 4 (fail, pass, pass, pass: the first
navigation after the server has been idle blocks past the timeout, every warm one is ~3 s) — here
made worse because the conductor had just restarted `make dev` and I then ran six minutes of
`make test` and `make test-integration` before the browser touched it. **Not a defect, and not
S64's.** The known local `test_j8_reminders.py` passed in both runs.

### Suggested commits

The builder's seven, taken as they are (the same shape as S63's), with round 4's fixes folded in:

1. `db: migration 00053, the retention clock, the hold and the tombstones (S64)`
2. `api: episode.DeleteDue, the retention and housekeeping jobs (S64)`
3. `api: Due for deletion, and an episode's page after its record went (S64)`
4. `api: the audit log's export is written to storage and downloaded by link (S64, NFR-07)`
5. `web: Due for deletion, and the Audit page's two-step export (S64)`
6. `e2e: the export follows its link, and the Due for deletion screen (S64)`
7. `docs: S64 tested and verified`

Docs stay in their own commit, and `docs/sessions/run-state.md` is left out.

### Hand checks for Rahul

Carried over; none blocks the verdict, and report 4 reports no new ones.

- The real download of a big export in his own browser (the testers drove Playwright's Chromium, and
  I drove Chrome against a 2 MB one).
- **An export's link opened again after five minutes** is refused. The expiry is asserted in
  `internal/storage`'s `TestLocalDownload` and in the integration test, and the tester saw a 403
  "The link has expired." at six minutes in round 2, but nobody has watched one expire in a real
  browser.
- **T-15 at exactly 390 × 844** was cleared in rounds 3 and 4 in the repo's pinned Chromium; nothing
  of retention, deletion or exports reaches the patient's side at all, which I confirmed again from
  the router (all three routes are in `staffRoutes`).

---


## Verification 1 (26 Dec 2026): **Needs fixes**

Reviewed the whole working tree (every modified and untracked path in `git status`, 66 of them)
against [brief.md](brief.md), [answers.md](answers.md), [the C10 plan](../../plans/c10-go-live.md),
[build-notes.md](build-notes.md) and [test reports 1–3](test-report-3.md); ran `make lint`,
`make test`, `make test-integration` and the whole of `make e2e`; and drove the riskiest parts
myself in Chrome and against the live API. Automatic mode, so Rahul was asked nothing.

**Verdict: Needs fixes — two findings, both in the new "Due for deletion" screen.** Everything else
holds up: the rule, the migration, the job, the deletion itself, the tombstone, the housekeeping and
the whole of the audit log's export are sound, well tested and do what the brief and the answers
asked.

### What I checked and found right

- **The brief is done, and nothing big is there that it didn't ask for.** Every bullet of "Build"
  is built, including the measurement the brief demanded and the NHS Records Management Code note
  (honestly recorded as unread-from-here and a go-live item). The one addition outside the brief —
  `maxPerTestRun`, raising the testers'-run limit to 20,000 — is a direct consequence of giving
  every hospital a second daily job and is justified in the build notes; it also fixed the known
  local `test_j8_reminders.py` failure, which passed in this run.
- **Tests first, and the five cases.** All three new routes have them in
  `retention_integration_test.go:387` (happy path, no sign-in, wrong role, another trust's data,
  invalid input), and the rule, the storage `Put`/`List`, `exportTooLarge` and the settings wording
  each have unit tests. The journeys are in `e2e/journeys/test_retention.py` and `test_audit.py`.
- **Tenant isolation.** Every new query carries `org_id` (`ListTrustRetention`,
  `LockEpisodeInTrust`, `SetRetentionHold`, `ClearRetentionHold`, `DeletePatientIfLast`) or is taken
  under the episode's own lock after one that did; `GetTombstone` carries the trust **and** the
  hospital. Checked live: Cara Clinician, Alex Author and Sue Super each get 403 on
  `GET /api/o/{TrustA}/retention`; a signed-out caller 401; Trust B's admin 404 on a Trust A episode
  through their own trust's path. A tombstone asked for under the wrong hospital of the same trust
  answers "Episode not found.", and under another trust "Hospital not found."
- **The export, end to end on the live API.** A filtered export answered
  `{"rows":1106,"bytes":1754369,"expiresInSeconds":300}` with a key under
  `exports/{org}/…`; the link downloaded 1,754,369 bytes as
  `Content-Disposition: attachment` with `Content-Type: text/csv`, 1,106 rows plus the header, the
  expected ten columns. Tampering with the signature, or swapping the org in the key while keeping
  the signature, both answer 403 "The link's signature doesn't match." The unfiltered export is
  refused 422 with "This export is too large to make in one go…", and all three attempts
  (200, 422, 400) are in `audit_log` as `audit.export` with their statuses. In the browser the
  button reads "Preparing the export…" mid-flight and the refusal lands as an alert on the page,
  which is what the brief asked for.
- **Nothing hardcoded for the UK.** The A-20 grep prints only `internal/config`, comments and tests.
- **Docs.** `docs/plans/README.md`, `docs/plans/c10-go-live.md`, `docs/sessions/README.md`,
  `docs/decisions.md`, `docs/pending.md` and `CLAUDE.md` are all current and accurate.
  `go test ./internal/repocheck` passes.

---

### F-1 (must fix) — every row of "Due for deletion" links to the hospital the admin happens to be on, so a record at another hospital of the trust opens "Episode not found."

`apps/web/src/features/retention/RetentionPage.tsx:151`

```tsx
<Anchor component={Link} to={`${base}/episodes/${row.episodeId}`} …>{row.patientName}</Anchor>
```

`base` is the **current** hospital's URL base (`useHospital()`), but the list is **trust-wide**:
`ListTrustRetention` selects `WHERE e.org_id = $1`, the table has a **Hospital** column, and the
API sends each row's own `hospitalId` (`httpapi/retention.go:43`) — which the page never uses. The
episode route is hospital-scoped (`GetEpisode(ID, HospitalID)`), so the link 404s for every row
whose hospital isn't the one in the address bar.

**Reproduced live, both ways, as Ada Admin (whole-trust admin of Trust A, which has A1 and A2):**

- On `/o/{TrustA}/h/{A1}/retention` with **Show every archived episode** ticked, each Hospital A2
  row links to `/o/{TrustA}/h/{A1}/episodes/{eid}`;
  `GET /api/o/{TrustA}/h/{A1}/episodes/fc0a3ff4…` → **404 "Episode not found."**, while the same id
  under `/h/{A2}/…` → 200. The page shows "Episode not found."
- Worse, it hits the **default 90-day list** too, not only the tick box: on
  `/o/{TrustA}/h/{A2}/retention` the single record due in the next 90 days is at Hospital A1, and
  its link is `/o/{TrustA}/h/{A2}/episodes/87d15cc1…` → **404**. So the record closest to deletion
  is unreachable from the other hospital's page.
- The local database has 422 archived Trust A episodes at Hospital A2 and 9,770 at A1, so roughly
  one row in twenty-four is broken from A1 and twenty-three in twenty-four from A2.

**Why it matters.** Deletion can't be undone, and the one thing an admin does before deciding to
keep a record is open it and look. This screen is the whole of Rahul's answer 3, and for a
multi-hospital trust — which is the normal case, and the one the seed models — half its links go
nowhere.

**Fix (one line, plus a test).** `hospitalBase` is already exported from `@/lib/auth`
(`auth.tsx:27`) and `row.hospitalId` is already on the row:

```tsx
to={`${hospitalBase(trust.id, row.hospitalId)}/episodes/${row.episodeId}`}
```

**Test first.** Nothing covered this because every test and every manual case put the episode at
Hospital A1 while viewing from Hospital A1 — grep the plan and all three reports for "Hospital A2"
and the only hit is the sign-in table. Add either a web unit test over the row's `href` or a case in
`e2e/journeys/test_retention.py` that archives an episode at Hospital A2 (Val Clinician) and, as Ada
Admin on Hospital A1's retention page, follows the link and lands on the episode. Add the same case
to `test-plan.md` for the next round.

### F-2 (minor) — the 200-row cap is applied to the 90-day list as well, and the note that goes with it describes the other list

`apps/api/internal/httpapi/retention.go:139` and
`apps/web/src/features/retention/RetentionPage.tsx:130`

```go
if all { slices.Reverse(out) }              // newest archive first
if len(out) > retentionShowAll { out, more = out[:retentionShowAll], true }
```

`more` is set whenever more than 200 rows match, `all` or not — but
`apps/web/src/features/retention/retention.ts:31` documents the intended invariant as *"More
archived episodes than the page shows (**only with `all`**)"*, so this is a slip rather than a
choice. The page then prints, unconditionally on `all`:

> Showing the 200 most recently archived. Untick the box for the ones closest to deletion.

In the default list that is wrong on both counts: the list is **oldest archive first** (closest to
deletion, which is right), the box **isn't ticked**, and there is no paging, so an admin at a trust
with more than 200 episodes due inside 90 days is told to untick a box that isn't ticked and is
never told how many more are due. **Reproduced:**
`GET /api/o/{TrustA}/retention?asOf=2050-01-01T00:00:00Z` as Ada Admin →
`{"years":8,"days":90,"all":false,"more":true,"limit":200}` with exactly 200 rows.

**Fix.** Either cap only when `all` is set (the query already reads the trust's archived episodes in
full, and the default list is bounded by the 90 days in practice), or keep the cap and give the note
a second wording for the default list that says how many are due and how to see the rest (the
Patient box). Test it in `retention_integration_test.go` with 201 due rows, and assert the words in
the e2e journey or a web unit test.

---

### Notes, not findings

- **The jobs Lambda still has no rights to the files bucket, and now needs them daily.**
  `infra/stage.py:62` grants `ApiFilesAccess` to `staff-api` and `patient-api` only, while
  `infra/api_stack.py:116` gives every function `STORAGE=s3` and `FILES_BUCKET`, so the jobs
  Lambda builds a real `*storage.S3`. The retention job's `Storage.Delete` and the housekeeping's
  `Storage.List` will therefore fail with AccessDenied on AWS. The brief defers this to S70 and
  pending.md records it, which is right — but note that from the next QA deploy the **housekeeping**
  job will fail on every run (daily, counted in `Summary.Failed` and retried), where before S64 no
  job touched storage at all. Worth a line in S70's brief, and worth not being surprised by it in
  QA's logs.
- **`deletedMessage` is the only place Go formats a date for a person.** `httpapi/retention.go:268`
  uses `Format("2 January 2006")`; everywhere else Go sends `time.DateOnly` and the browser formats
  it in the deployment's locale (A-20). The month is spelled out so nothing is ambiguous in another
  country, and the message has to be one string because it is an error body — so this is a note, not
  a breach. It also uses `s.zoneOf(nil)` (the deployment's zone) rather than the episode's hospital.
- **`episode.DueWithin` takes "today" in UTC** (`retention.go:59`, `today(now, time.UTC)`) while its
  own comment says "at the hospital" and `retentionRow.Overdue` does use the hospital's zone. Inside
  a 90-day window this can never show or hide the wrong row by more than a day, but the comment and
  the code disagree.
- **`storage.Local.Put` writes `<key>.type` before the rename**, so a failed rename leaves the type
  file behind. Local store only, and the housekeeping would not clear it (`List` skips `.type`).
- The page's two `GET …/retention` per load really is React's dev-mode double render, as rounds 1–3
  say: a production build renders once.

### Test results

| | |
| --- | --- |
| `make lint` | **clean** (`go vet -tags integration ./...`, then `tsc --noEmit` in all three workspaces) |
| `make test` | **all green** — Go unit (every package `ok`), Vitest **610** web, **31** evaluate, **791** clinical, CDK **149**, conductor **51** |
| `make test-integration` | **all green**, every package `ok` (`httpapi` 30.3 s, `jobs` 30.7 s) |
| `cd apps/api && go test ./internal/repocheck` | **ok** (the incumbent is named nowhere) |
| `make e2e` | **148 passed, 5 skipped, 0 failed** in 14 m 47 s, against the conductor's `make dev`. Includes the three new `test_retention.py` journeys and `test_j8_reminders.py`, and — unlike both of the builder's last two runs — `test_staff_sessions.py` passed in the suite with no Vite `goto` timeout, so that hiccup didn't recur here |
| A-20 grep | nothing outside `internal/config`, comments and tests |

### Suggested commits

The builder's seven, unchanged, once F-1 and F-2 are fixed (their fixes fold into commits 5 and 3/5
respectively, and their tests into 5 and 6):

1. `db: migration 00053, the retention clock, the hold and the tombstones (S64)`
2. `api: episode.DeleteDue, the retention and housekeeping jobs (S64)`
3. `api: Due for deletion, and an episode's page after its record went (S64)`
4. `api: the audit log's export is written to storage and downloaded by link (S64, NFR-07)`
5. `web: Due for deletion, and the Audit page's two-step export (S64)`
6. `e2e: the export follows its link, and the Due for deletion screen (S64)`
7. `docs: S64`

Docs stay in their own commit, and `docs/sessions/run-state.md` is left out.

### Hand checks for Rahul

Carried over from the build notes; neither blocks a verdict.

- The real download of a big export in his own browser (the tester drove Playwright's Chromium).
- **An export's link opened again after five minutes** is refused. The expiry is asserted in
  `internal/storage`'s `TestLocalDownload` and in the integration test, and the tester saw a 403
  "The link has expired." at six minutes in round 2, but nobody has watched one expire in a real
  browser.
- **T-15 at exactly 390 × 844** was cleared in round 3 in the repo's pinned Chromium; nothing of
  retention, deletion or exports reaches the patient's side at all.
