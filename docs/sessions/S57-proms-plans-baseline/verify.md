# S57 verification

## Verification 3 (4 Dec 2026)

**Verdict: Verified.** Verification 2's three faults are fixed, each with a test that failed first. Test report 6 passed 11 of 11. This is the first fully clean `make e2e` run on this code.

**Checked again:**
- **Scope:** the brief with answers 4 and 7. Nothing big was added.
- **Tests:** every new route has its five cases.
- **Tenancy:** a `{pfid}` must be a `proms` form of the same episode.
- **A-20:** no new UK literals.
- **Security:** no secrets, and `ForPatient` strips the PROMs chapters. Repocheck passes.
- **Docs:** CLAUDE.md, AGENTS.md, decisions.md, pending.md, the plan and both READMEs are updated.

### Verification 2's findings

1. **A baseline confirmed with an answer already changed in the HQ: fixed.**
   - `openNext` goes through `openSet` (`PatientHQ.tsx:392`).
   - The card's button also fills the untouched form again under the episode's lock before it compares `shown` (`prefill.go:256`).
   - Tests: `TestPromsCardFollowsTheHQItself` and J15's `test_everything_is_still_correct_leads_into_a_baseline_that_follows_the_hq`. The tester repeated it by mouse at phone size (T-24).
2. **Opposite plan orders deadlocking New episode: fixed.** `publishedProms` looks for the version first and locks only to publish one. `copyPromsPlan` sorts the instruments first (`proms_episode.go:50`). Test: `TestPromsVersionLocks`, which includes 25 pairs at once.
3. **A transaction waiting for a second connection: fixed.** `settingsIn` is used in all three callers. Test: `TestPromsTransactionsUseOneConnection`.

Note 5 (nothing else opens while a baseline loads) is done too.

### Findings (none block the verdict)

1. **gofmt:** `apps/api/internal/evaluate/evaluate_test.go:6` has `"fmt"` before `"errors"`. It's new in S57, and `gofmt -w` on the file fixes it, so run that before commit 1.
   - `lambda_test.go` and `accounts.go` were already unformatted at `15ac734`. That isn't S57's.
2. **Flaky, older than S57:** `TestStatusMessages/AWS_reports_a_status_message_undelivered…` failed once in the first `make test-integration` ("Ready for admission message sent by email." was the last note).
   - It then passed 5 times out of 5 alone, and the whole suite passed on its rerun.
   - S57 doesn't touch it. The likely cause is two General notes lines with the same time, read in either order. It goes in pending.md.
3. **Notes from `/code-review high`, for S58 or later.** None of these is reachable through the app's own pages today.
   - **A PROMs form sent on its own** (`proms_forms.go:221`): Go doesn't check it has any answers. This is verification 1's note 4. A form asked separately can also be sent by a direct POST before the HQ is.
   - **Each PROMs form's evaluate call runs inside the HQ's send transaction**, one after another. This is verification 2's note 4.
   - **The PROMs card shows "Fill in for the patient" on a form whose hospital has since opted out** (`PromsPanel.tsx:69`). It leads to a 403 page.
   - **The PROMs card's button keeps the HQ's audit actions** (`link.prefill_*`, `behalf.prefill_*`; `router.go:327,347`). The other PROMs routes have their own `*.proms_*` actions. The row's form ID still tells them apart.
   - **`withTypedNumbers` only rewrites number boxes directly on a page** (`proms.ts:316`), not inside a panel. None of the three instruments has a panel. A trust's check-in might in S58.
   - **The HQ's GET reads the HQ's chapters and answers once per PROMs form** (`hqProms`). This is verification 1's note 6.
4. **Dismissed:** "an HQ save never locks the episode, so it can slip between the refill and the button".
   - The answers' touch trigger (`00023_archive.sql:70`) updates the episode's row on every save, so a save waits for the button's lock, or the button waits for the save. A save goes unlocked only when the episode's `last_activity_at` is already later than the save's own start: a window of milliseconds while something else writes to the episode.

### Spot checks (Chrome, Rahul's `make dev`, API calls from the app's own page)

All against a Hospital A1 episode that J15 had just made, with its Oxford Hip Score form:

| Who | PROMs card, Fill in (GET), Send (POST) | Same episode under A2's or Trust B's address |
| --- | --- | --- |
| Cara (A1; PROMs off there after the e2e run) | 403 "PROMs aren't switched on…" / 403 / 403 | n/a |
| Val (A2) | 404 / 404 / 404 | 404 / 404 |
| Bea (Trust B) | 404 / 404 / 404 | 404 / 404 |
| Sam (platform admin, no trust) | 404 / 404 / 404 | 404 / 404 |
| A staff cookie on the patient's PROMs route | 401 | |

The patient's screens at 390×844 rest on J15 (iPhone 13), which passed in the run below. The tester's T-24 also did them by mouse in a 390-wide frame, since Chrome won't go narrower than 1512 here. I changed no data in the app, only signed in as each user.

### Test results (4 Dec)

- **`make lint`:** passed.
- **`make test`:** passed. Go, with repocheck. Vitest: web 507, evaluate 31, clinical 728. CDK 148.
- **`make test-integration`:** first run 1 failure (finding 2, older than S57). On the rerun, all 35 packages were `ok`.
- **`make e2e`** against Rahul's `make dev` (started 4 Dec 15:18, after the last source change on 1 Dec 14:25): **139 passed, 5 skipped, 0 failed** (19 min 31 s), J15 included.
  - This is the first clean run on S57's code. The audit and J8 failures of earlier runs didn't come back, on the same, unreset database.

### Suggested commits

As in verification 1 (below), with verification 2's fixes placed as the build notes say:
1. `S57: the PROMs plan's shape and the evaluate service's proms operation`. Run `gofmt -w` on `internal/evaluate/evaluate_test.go` first.
2. `S57: procedures take a PROMs plan; a new episode copies it with its baseline forms`. Includes `proms_concurrency_integration_test.go`.
3. `S57: the PROMs forms for the patient and on their behalf, sent with the HQ, scored; the PROMs card's route and the home's list`.
4. `S57: the plan editor, the patient's PROMs sections and home list, the episode's PROMs card` (`apps/web`).
5. `S57: seed the hip and knee plans; J15`. Includes `e2e/data/hip-hq.json`, `e2e/data/hip-health-hq.json` and J3b's lines.
6. `S57: docs`.

## Verification 2 (1 Dec 2026)

**Verdict: Needs fixes.** Two faults must be fixed test-first (findings 1 and 2), with finding 3 alongside as it's in the same code. Verification 1's two faults are both fixed, with tests that pin them.

Everything else checks out:
- **Scope:** the brief with answers 4 and 7, and nothing big besides.
- **Tests:** every new route has its five cases.
- **Tenancy:** a `{pfid}` must be a `proms` form of the same episode; the checks below agree.
- **Clean:** no UK literals in new code, no secrets, gofmt clean, repocheck passes, and clinician-only content is stripped from the PROMs chapters too.
- **Docs:** CLAUDE.md, AGENTS.md, decisions.md, pending.md and both READMEs are updated.

### Findings to fix, worst first

1. **A pre-filled Oxford score can be confirmed with an answer the patient has already changed in the HQ.** (`apps/web/src/features/patient/PatientHQ.tsx:384`, `openNext`). **Reproduced at phone size.**
   - **How:** `openSet` loads the HQ again before opening a PROMs section nobody started, so Go fills it again. `openNext` (**Everything is still correct** on the last HQ section) goes into the first PROMs section with `setOpenId` alone, so there is no reload.
   - **Seen:** the patient's earlier HQ pre-fills "Your hip" (Moderate), "Your health" and the Oxford Hip Score. They change the hip answer to **Severe**, then press **Everything is still correct** on "Your health". The Oxford card opens with **Moderate** and no GET was made. **Check each answer** sent `shown: {"ohs_1":"1"}` and got a 204, and Moderate was still there after a reload.
   - **Why Go's check doesn't catch it:** the stored row is also still Moderate, because no GET has filled it again. So `shown` matches.
   - **Why it matters:** the form is now started, so it's never filled again. A baseline that contradicts the HQ can be sent and scored, which is what Rahul's answer 7 (30 Nov) rules out. If the HQ's answer is given for the first time, the section opens with nothing pre-filled (PRM-02).
   - **Fix:** `openNext` goes through `openSet`. Consider also having Go fill an untouched form again inside the card's POST before it compares `shown`, so no page can confirm a stale row.
   - **Tests:** a J15 journey with a two-section HQ (the last section pre-filled from an earlier HQ) and a procedure whose only baseline is the Oxford Hip Score. If the POST changes, an API test as well.
2. **New episode fails with a 500 when two procedures list the same instruments in a different order.** (`apps/api/internal/httpapi/proms_episode.go:75`). **Reproduced:** 10 of 50 creates, two at a time, answered 500 (`deadlock detected`, SQLSTATE 40P01).
   - **How:** `publishedProms` takes a platform-wide lock per instrument, in the plan's line order, and holds it until the episode's transaction commits. One plan locks EQ-5D-5L then Oxford; the other locks Oxford then EQ-5D-5L.
   - **Why it matters:** the order is whatever an author typed, and the lock is shared by every trust, so two trusts can make each other's New episode or Edit procedure fail. It also makes every trust's episodes with the same instrument wait for each other, although the version nearly always exists.
   - **Fix:** look for the version first (`MatchingPromsVersion`) and lock only if there is none, then look again. Take those locks in a fixed order (sorted by instrument).
   - **Tests:** two procedures with opposite orders, created at once, repeatedly, and no 500; one version of each instrument.
3. **A transaction waits for a second database connection.** (`proms_episode.go:35`, `proms_forms.go:290`). **Reproduced with the test pool of 4:** New episode requests with no procedure, 8 at a time, stopped until the test's 90 s limit in one run of two (it's a matter of timing); the stack dump showed 4 requests, each inside `createEpisode`, waiting in `hospitalSettings` for a connection.
   - **How:** `hospitalSettings` reads through the pool (`s.q`) while the request already holds a transaction. When every connection is held that way, nobody can finish.
   - **How much it matters:** a Lambda serves one request at a time with 2 connections, so AWS isn't affected. `make dev` needs 11 at once on this Mac. It is new in S57, and the whole API stops when it happens.
   - **Fix:** read the settings before the transaction starts, or through `q`, in all three callers (create, change of procedure, HQ send).

### Notes (not required now)

4. **The HQ's Send scores its PROMs one after another inside the transaction** (`sendStartedProms`). With the evaluate service hanging, each adds up to 5 s after the HQ's own 5 s, with the episode's row locked. Consider skipping the rest after the first call that fails. For S58.
5. **`openSet` shows nothing while it loads** (`PatientHQ.tsx:355`). On a slow phone the patient can open another section meanwhile, and the load then resets it. From reading; not reproduced. A loading state on the button would do, and fits with finding 1's fix.
6. **"Not at Hospital A2" ignores the procedure's own "Offered at"** (`promsPlan.ts:39`): a procedure offered only at A1 still says it isn't used at A2. From reading. Cosmetic.
7. **For S58:** `TrustPublishedCheckIns` and `ForEpisode` ignore a check-in's `hospital_id`. Nothing creates a hospital's own check-in today.
8. Verification 1's notes 3, 4, 6 and 7 still stand, in pending.md.

**Checked and dismissed:** a change of procedure deleting a form the patient has just started. I ran both races (a first save, and the card's button, in flight): the answers' trigger locks the episode's row, so the change waits and keeps the form.

### Spot checks

| Check | Result |
| --- | --- |
| Finding 1, Playwright at phone size | Reproduced (above) |
| Val (A2): A1's PROMs card, Fill in, Send (Chrome, `make dev`) | 404 on each; the same episode under A2's address, 404 |
| Bea (Trust B): card, Fill in, Trust A's procedures | 404 on each |
| Cara, Sue and Alex at A1 with PROMs off: card and Fill in | 403 on each |
| Cara and Sue: a procedure with a plan | 403 (whole-trust super clinicians and admins only) |
| Alex: a plan naming an unknown instrument | 400, naming line 1 |
| A form id that isn't the episode's | 404 "Questionnaire not found." |
| A staff session on the patient's route | 401 |

In Chrome I called the API from the app's own page, signed in as each user; I didn't repeat the screens the testers clicked through. My test procedure ("Probe hip …") is retired, the opt-ins are off again, and the throwaway tests were outside the repo.

### Test results

- **`make lint` and `make test`:** passed. Go (with repocheck); Vitest: web 507, evaluate 31, clinical 728; CDK 148.
- **`make test-integration`:** passed (35 packages `ok`).
- **`make e2e`** against Rahul's `make dev` (started 30 Nov 18:09, after the last app source change): **135 passed, 2 failed, 5 skipped** (20 min 51 s). J15 passed 7 of 7.
  - **The failures:** `test_audit.py::test_bad_filters_say_so_and_never_leave_old_rows_on_screen` (the Audit log table not shown in 15 s) and `test_j8_reminders.py` ("Not responding" not shown in 15 s). Run alone straight afterwards, same code and same `make dev`, both files passed (7 of 7).
  - **Probably not S57's:** its only change near them is the audit action names, and both files also came and went in the builder's runs after report 4. A few of my Chrome calls ran during the audit file.
  - **Not proven:** the local database's size is the likely cause (254,638 audit rows, 1,008 MB; 8,993 episodes). There still hasn't been one fully clean e2e run on this code. Before the next verification, reset the local database (Rahul's call, as it deletes local data) and run `make e2e` once.

### Suggested commits (once fixed and retested)

As in verification 1 below and the build notes: finding 1's fix goes in commit 4 with its journey in 5; findings 2 and 3 in commit 2 (`sendStartedProms` in 3).

## Verification 1 (28 Nov 2026)

**Verdict: Needs fixes.** One patient-facing fault (finding 1) and one small robustness fault (finding 2). Fix both test-first. The rest are notes, for now or for S58.

Everything else checks out:
- **Scope:** the brief is built, with answer 4's change. The differences (the HQ's reminders don't mention the baseline; no `episode_hq` view; the seed adds a Total knee replacement) are recorded in the build notes and the plan.
- **Tests:** every new route has its five cases.
- **Tenancy:** queries are scoped through `loadEpisode`/`loadForm`, and a `{pfid}` must be a `proms` form of the same episode.
- **Clean:** A-20 is clean, repocheck passes, and `ForPatient` strips the PROMs chapters too.
- **Docs:** CLAUDE.md, decisions.md, pending.md and both READMEs are updated.

### Findings, worst first

1. **The HQ's Send dialog can tell the patient a PROMs questionnaire "is sent too" when Go won't send it.** (`apps/web/src/features/patient/PatientHQ.tsx:344`)
   - **The browser's rule:** `promsStarted` counts a PROMs section as started when its saved answers have any key.
   - **Go's rule:** `sendStartedProms` (`apps/api/internal/httpapi/proms_forms.go:281`) sends only forms whose `episode_answers.started` is true. That column (migration 00026) is false for a pre-filled set still at revision 1 whose card hasn't been answered.
   - **What happens:** this is exactly the PRM-02 path. The HQ asks a question keyed like an instrument's item (`ohs_1` in `apitest/testdata/hip_hq.json`), so `hqProms` pre-fills the Oxford Hip Score at revision 1. If the patient sends the HQ without opening that section, the dialog says "Oxford Hip Score is sent too." But the form stays open, and the home then lists it as To do.
   - **Why it matters:** the patient is told something that didn't happen. Not sending is right, since the patient never confirmed the pre-fill. Only the message is wrong.
   - **Fix:** make the browser's "started" match Go's. A pre-filled section counts only once it's saved past the pre-fill or its card is answered. For example, leave out sections still in `promsToCheck` with no draft.
   - **Tests:** a Vitest or J15 case where a pre-filled, untouched PROMs section isn't named in the dialog. Also extend `TestHQSendsItsProms` with a pre-filled, untouched form that stays open.
2. **A PROMs form sent separately at the same moment as the HQ makes the HQ's send fail with a 500.** (`apps/api/internal/httpapi/proms_forms.go:285`)
   - **How:** `sendStartedProms` returns `errAlreadySent` from `sendProms` as an error, so the whole HQ send rolls back. That covers the freeze, the status move, auto-triage and the rule actions.
   - **When:** for example, Cara uses the PROMs card's Fill in for the patient and sends the Oxford Hip Score while the patient sends the HQ. `ListEpisodePromsForms` read the form as open, then the `UPDATE` finds it submitted.
   - **Why it matters:** it's rare, and a retry works, but the patient sees an error on their main Send.
   - **Fix:** skip `errAlreadySent` there, with a test that sends the form first and then the HQ, using a stale read or a direct call.
3. *Note, for S58:* `proms.Allowed` is passed the stored key as it is.
   - **Where:** `promsAllowedHere` (`proms_forms.go:50`), `hqProms` (163, 176), `sendStartedProms` (281) and `homePromsOf` (379).
   - **The problem:** for a check-in, the stored key is `checkin:<id>`, which `Lookup` doesn't know, so a check-in form would always be refused or hidden. `ForEpisode` maps check-ins to `proms.CheckIn` first.
   - **In S57:** it can't happen, because a check-in can't be a baseline line. S58 should map the key in one helper before it makes check-in forms.
4. *Note:* `submitProms` (`proms_forms.go:201`) doesn't check on the server that anything was answered.
   - **How it shows:** a direct POST, or a stale tab, can freeze an empty form. It then shows Completed, with an Incomplete result.
   - **Compared with the HQ:** the HQ's send has S44's server check. The browser does stop this here, so it isn't required now. Consider it with S58's sends.
5. *Note:* opening a PROMs section that hasn't been started calls `load()` (`PatientHQ.tsx:347`). That resets the drafts and savers, so an HQ set whose save failed ("Not saved") loses its typed draft. It's an edge case. Flushing or keeping drafts first would avoid it.
6. *Note (efficiency):* the code repeats reads it could do once.
   - **The HQ's GET:** `hqProms` lists the PROMs forms twice. `prefillProms` reads the HQ's chapters and answers again for each form, and the hospital's settings are read 2–3 times per request.
   - **The patient's home:** `patientHome` runs `ListEpisodePromsForms` once per sent episode (`accounts.go:478`).
   - Fine at today's sizes. Worth one read each when this is next touched.
7. *Note (simplify):* `hqProms` builds `setPrefill` by hand (`proms_forms.go:188`) instead of using `prefillOf`, with a slightly different "empty" rule (`"{}"`, not "no entries").

### Spot checks (Chrome, Rahul's `make dev`)

| Check | Result |
| --- | --- |
| Val (Hospital A2) opens Hospital A1's PROMs card and its Fill in route | 404 "Hospital not found." on both |
| Bea (Trust B) opens the same two routes | 404 on both |
| Cara at A1, with PROMs off there (as test report 2 left it) | 403 on both: "PROMs aren't switched on at this hospital." and "This questionnaire isn't used at this hospital any more." |
| A patient route with a staff cookie | 403 |
| The patient at phone size | Covered by J15 (iPhone 13) in the `make e2e` run below |

### Test results

- **`make lint`:** passed.
- **`make test`:** passed. Go (with repocheck); Vitest: web 505, evaluate 31, clinical 728; CDK 148.
- **`make test-integration`:** passed (every package `ok`). The first run failed only because `docker` wasn't on the shell's PATH, then passed with Docker Desktop's bin added.
- **`make e2e`:** against Rahul's `make dev`, **133 passed, 5 skipped** (17 min 37 s), J15 included.

### Suggested commits (once the fixes are retested)

1. `S57: the PROMs plan's shape and the evaluate service's proms operation`: `internal/proms/plan.go` and its test; `packages/clinical`'s `promsPlan.ts`, `evaluate.ts` (`evaluateProms`) and `index.ts`, with their tests; `apps/evaluate`'s handler and tests; `internal/evaluate` (`Proms`, Recorder, Lambda) and its tests, `testdata/proms.json`.
2. `S57: procedures take a PROMs plan; a new episode copies it with its baseline forms`: migration 00047; `db/queries/procedures.sql` and `proms.sql`; the sqlc output; `procedures.go`, `proms_episode.go` and `episodes.go`; `proms_plan_integration_test.go`, `proms_baseline_integration_test.go`, `apitest/testdata/hip_hq.json` and the migration test.
3. `S57: the PROMs forms for the patient and on their behalf, sent with the HQ, scored; the PROMs card's route and the home's list`: `episodes.sql` (`GetEpisodeForm`); `patient.go`, `proms_forms.go`, `accounts.go`, `router.go`, `audit.go` and `validation.go`; `proms_forms_integration_test.go`.
4. `S57: the plan editor, the patient's PROMs sections and home list, the episode's PROMs card` (`apps/web`).
5. `S57: seed the hip and knee plans; J15`: `cmd/seed` and its tests, `e2e/journeys/test_j15_proms.py`, `e2e/README.md`, and J3b's lines.
6. `S57: docs`: CLAUDE.md, `apps/web/AGENTS.md`, `docs/`.
