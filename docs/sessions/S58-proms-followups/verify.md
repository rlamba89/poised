# S58 verification

## Verification 7 — 13 Dec 2026 (automatic, the conductor)

**Verdict: Verified.**

All four of verification 6's findings are fixed, test-first, and
[test report 8](test-report-8.md) passed every case it ran (28 of 28, 0 blocked), including
VT-19…VT-22 — one per finding — the three cases the round-12 wording touched, the whole
regression set R-1…R-6 and the main happy paths. No code changed because of report 8: its three
notes are about the test harness, and `test-plan.md` now says so.

`make lint`, `make test` and `make test-integration` are all green on this tree, and I checked the
riskiest parts myself in the browser and in the database. Under Rahul's answer 15 (from
verification 7 on, a minor finding goes to `docs/pending.md` and doesn't block), the one small
thing I found is recorded there and doesn't stop the verdict.

---

## Verification 6's findings: all fixed, and each checked

### 1. A change of procedure no longer re-asks a follow-up already asked for

`DeleteUnstartedFollowupForms` now takes **`keep`** (`apps/api/db/queries/proms.sql:144`):
`AND NOT (f.opened_at IS NOT NULL AND (f.proms || ':' || coalesce(f.proms_days, 0)) = ANY (coalesce($2::text[], '{}'::text[])))`.
`remakeFollowups` reads the lines the new plan is about to write **before** it deletes
(`followupLines`, shared with `makeFollowups`, so the keep list is exactly what will be written)
and passes them as `'<proms>:<days>'`; `dropFollowups` passes `[]string{}`, so the undo is
unchanged (`proms_followups.go:184`, `:222`). `AddFollowupForm`'s `DO UPDATE … WHERE
episode_forms.opened_at IS NULL AND status <> 'submitted'` then leaves the surviving row exactly
as it is and counts nothing, so the note stays honest.

I traced every branch of that condition by hand:

- asked-for + the new plan asks the same line → spared, `n = 0` on the upsert, so `opened_at`,
  `told_at`, `due_at` and `closes_at` all survive and nothing is counted as scheduled;
- asked-for + the new plan drops the line → deleted (answer 9, which was never the bug);
- never asked for, any status → deleted, so verification 5's rule still holds;
- `missed` / `closed` + asked for → not deleted at all (the `status = 'open' OR opened_at IS NULL`
  half), so the record that they were asked stays;
- the undo passes an **empty, non-NULL** array, and the `coalesce` on the argument is what keeps a
  NULL array from making the whole condition NULL and deleting nothing. That is the subtle part,
  and the build notes call it out.

`TestProcedureChangeRemakesTheFollowups` / "a follow-up the patient has been asked for stays when
the new plan asks the same line" (`proms_followups_integration_test.go:1812`) pins the trace I
reported, including "a second job run the same day sends no further message"; the older subtest
(the new plan asks `oxfordknee`, so the asked-for rows go) pins the other half. Report 8's **VT-20**
walked all six steps in the browser and saw the EQ-5D-5L row untouched, the singular note with
nothing about scheduling, and **no second text and no second email**.

### 2. "180 and 180 days after discharge" is gone

`followupsScheduledNote` (`proms_followups.go:251`) sorts the days, says each time point once, and
counts the forms with `proms.FormsNote`, the same wording every other follow-up line uses: "2 PROMs
follow-ups scheduled: 180 days after discharge". `TestFollowupsScheduledNote`
(`httpapi/proms_followups_test.go`, six cases, written red) and the integration assertion cover it;
report 8's **T-01** saw the new line live. The old wording still stands in the General notes of
episodes discharged before the fix, which is right — notes are history.

### 3. The PROMs follow-up list follows the opt-in

`writeEpisodes` takes a `promsOn func(context.Context) (bool, error)` from its two callers and
answers an empty list for `worklist=proms_followup` where PROMs are off (`episodes.go:83`); the key
is `episode.PromsFollowupWorklist` and `IsWorklist`'s comment now says what is true.
`TestFollowupMarkGoesWithPromsOff` walks the hospital list and the trust list, on and off.

**I reproduced the old fault's absence myself.** The seed had reset Trust A's settings (see "Note
on the dev database" below), so PROMs were off when I started: as Cara at Hospital A1 the tab was
absent **and** the hand-typed URL `…/episodes?worklist=proms_followup` answered "No episodes in
this worklist." — with `MTS58R5 G Filepat` sitting in the database with an open, asked-for
follow-up. With the opt-ins back on, the same URL gave the tab (count **1**) and that one episode,
count and list agreeing.

### 4. No dead "Fill in for the patient"

`fillable` became the exported, tested `canFillIn(f, now)` in `promsWords.ts:167`: a baseline is
always fillable; a follow-up needs `openedAt` **and** `now < closesAt`. Nine assertions in
`promsWords.test.ts`, red first. Report 8's **VT-22** saw the button gone on a closed window and
still offered on two open ones. I checked the positive side live on `MTS58R5 G Filepat`: window
open until 2 Jul 2027, "Fill in for the patient" offered.

---

## What I checked myself

**In the browser** (Claude in Chrome, local `make dev`, 13 Dec):

1. **The worklist gate, both ways** (finding 3 above): empty with PROMs off, the tab and the one
   episode with them on.
2. **The PROMs panel** on `MTS58R5 G Filepat`: the **PROMS FOLLOW-UP** badge beside DISCHARGED,
   "After discharge" with EQ-5D-5L "Asked 5 Jun 2027" **COMPLETED** (no "open until" on an answered
   row) and Oxford Hip Score "Asked 5 Jun 2027, open until 2 Jul 2027" **DUE**, with Fill in for
   the patient and one Stop button.
3. **Another trust** (tenant isolation): as **Bea Author** (Trust B), the Trust A episode, its
   `…/proms`, the worklist **and the new `…/proms/opt-out`** all answer **404 "Hospital not
   found."** — no patient name, nothing about PROMs.
4. **The patient's own home**, signed in as `MTS58R5 G Filepat` by their link and date of birth:
   "6 months after your operation: 2 short questionnaires" with the sent EQ-5D-5L and Oxford Hip
   Score's **Start** under "Please answer by **2 Jul 2027**.", the baselines under their own
   heading, and the Stop button. `GET /api/p/home` carries `lastDay: "2027-07-02"` and no staff
   name, no clinicians' time-point wording. Their own follow-up, baseline and sent forms open
   (200); another patient's episode is **404 "Questionnaire not found."**.
5. **The captured message** for that patient: "Hospital A1: how are you getting on?", linking to
   `/signin`, naming neither the procedure nor the instrument, and saying how to stop.

**In the database:** the last day really is the hospital's day — `closes_at` is `2027-07-03
00:00` at Europe/London, so "answer by 2 Jul 2027" is right in a browser running at +05:30, which
is exactly what verification 1's finding 5 was about. Forms made since round 6 are due at
**09:00 London** (`2026-12-15 09:00`, `2027-06-06 09:00`), `proms.SendHour` as answer 10 asks;
forms made before it still sit at local midnight, which is history, not a fault.

**Reading the change** (the whole diff, 78 entries):

- **Scope and PB-741:** `internal/proms/schedule.go` is anchor + offset + window, names no
  instrument and takes the anchor date, days and window as arguments; `Dates`, `Decide`,
  `NextSend` and `FollowupLines` are pure. The tree is S58 and its docs only —
  `docs/sessions/run-state.md` and `tools/conductor/` are **not** in it.
- **Tests first:** 24 integration tests in `proms_followups_integration_test.go` (now 26 subtests
  under `TestProcedureChangeRemakesTheFollowups` and friends), 26 unit cases on
  `Dates`/`Decide`/`NextSend`, the new `proms_followups_test.go`, 8 in `followups.test.ts` and the
  nine `canFillIn` assertions. Both staff opt-out routes keep the five cases — not signed in 401,
  another trust 404, another hospital 404, PROMs off 403, a blank reason 400 — plus the read-only
  409s; the patient's route is covered too.
- **Tenant isolation:** no new query reaches patient data without `episode_id` behind
  `loadEpisode` / `loadPatientForm` / `loadPatientEpisodeForProms`; `PublishedCheckInVersion` is
  keyed by `org_id` and `hospital_id`. Checked in the browser (3 above).
- **A-20:** the grep over `apps packages infra` finds only comments, `internal/config`,
  `infra/countries.py` and test files. `SendHour`, `NextSend` and `lastAnswerDay` all work in the
  hospital's own zone (`s.location`, which now also treats an empty string as "not set").
- **Security:** no secrets; the four templates have no placeholder for the procedure or the
  instrument and are checked for `{{link}}`; the jobs log ids only
  (`log.Printf("jobs: PROMs follow-up for episode %s")`); both staff routes are `audited`
  (`proms.opt_out`, `proms.resume`) and the patient's is (`link.proms_opt_out`); the patient
  router gets only `/api/p/…`; `chapter.ForPatient` is still what builds a follow-up's content.
- **Migration 00048:** the `status` CHECK, the follow-up-only constraints (`closed_reason`,
  `due_at`/`closes_at`, `reminded_at` only with `opened_at`, `told_at` only with `opened_at`), the
  partial unique job index and `in_worklist`'s new branch all hold the invariants the Go code
  relies on, and the Down undoes each one.
- **Docs:** `CLAUDE.md`, `docs/decisions.md`, `docs/pending.md`, `docs/plans/README.md`,
  `docs/plans/c9-documents-proms.md`, `docs/saas-requirements.md` §5.2 and
  `docs/sessions/README.md` are current through round 13. `go test ./internal/repocheck` passes.

## Minor, recorded in `docs/pending.md` (answer 15: doesn't block)

- **A staff opt-out on a read-only episode with a blank reason answers 400, not 409.**
  `readPromsOptOut` (`apps/api/internal/httpapi/proms_followups.go:503`) checks the reason before
  `readOnly(e.Status)`, so `POST …/proms/opt-out` on a cancelled or archived episode with no
  reason says "Say why the follow-up questionnaires are being stopped." rather than the read-only
  409. Both refuse the write, and the panel isn't drawn on a read-only episode, so it is reachable
  only through the API.

## Looked at and found right, not findings

- **A held follow-up on a suspended trust or hospital wakes the job every 24 hours** while its
  window is open (`promsFollowup`'s `!e.Open` branch). That is the same shape as S22's
  auto-archive job, which returns its next run for a closed hospital, and the job is one row.
- **A change of procedure that keeps an asked-for line keeps its old window** as well as its
  dates, because the upsert's guard blocks the whole `DO UPDATE`. That is the right answer: the
  patient has already been told the day to answer by.
- **The seed's own hip and knee plans both ask EQ-5D-5L at 180 days**, which is what made
  verification 6's finding an everyday action; with `keep` in place, correcting hip → knee now
  leaves that row alone and removes only the Oxford Hip Score, which report 8's VT-20 saw.

## Note on the dev database (not a code fault)

`make migrate seed` resets the seeded trusts' and hospitals' settings to `{}`
(`apps/api/cmd/seed/main.go:411`), and `feature.proms` defaults to **false**, so the conductor's
restart left Trust A with PROMs off, despite report 8 putting them back on. I switched
`feature.proms`, `instrument.eq5d5l`, `instrument.oxfordHip` and `instrument.oxfordKnee` back on
for Trust A through the platform console and **left them on**, which is what the test plan's Setup
wants. Worth knowing before the next session's tester wonders where the PROMs card went.

## Test results

```
make lint              exit 0 (go vet with the integration tag + tsc --noEmit on all three)
make test              exit 0; Go ok (every package, repocheck included); web 529,
                       evaluate 31, clinical 728, CDK 148, conductor 47
make test-integration  exit 0, every package, 0 failures
```

`make e2e` wasn't run: nothing in `e2e/` changed this session and no journey touches the
follow-ups.

## Suggested commits

The build notes' 1–48, then the docs:

1–44. S58 as built and fixed through round 11 (the schedule, migration 00048, the discharge and
its undo, the job and its messages, the opt-out, the panel, the patient's home, the worklist and
the auto-archive).
45. `api: a change of procedure keeps a follow-up the patient was already asked for`
46. `api: the discharge note says each time point once, with how many forms`
47. `api: the PROMs follow-up list is empty where PROMs are off`
48. `web: no Fill in for the patient once a follow-up's window has closed`
49. `S58: docs`

Because everything through round 13 is one uncommitted tree, I'm committing it as the three
commits the work really divides into — the API and the migration, the web, and the docs — rather
than reconstructing 49 commits from a tree that no longer holds their intermediate states.

**Not part of S58:** `tools/conductor/` and `docs/sessions/run-state.md` (neither is in this tree).

---

## Verification 6 — 7 Dec 2026 (automatic, the conductor)

**Verdict: Needs fixes.**

**Verification 5's finding is properly fixed**, test-first, and [test report 7](test-report-7.md)
passed every case it ran (28 of 28, 0 blocked), including VT-18(a/b/c) — the two traces I reported
— the five cases the round-9 wording touched, the whole regression set and the main happy paths.
Round 11's own fix (`comingNote` asks whether a listed follow-up is the patient's *to answer*, not
whether one is listed) is right and tested. `make lint test test-integration` are all green on this
tree.

What stops a Verified verdict is one defect the tests and the test plan don't reach: **a change of
procedure on a discharged episode destroys a follow-up the patient has already been asked for and
asks them again**, even when the new plan asks the very same instrument at the very same time
point. I reproduced it on this machine through the real routes: the patient's second text and
email went out, and the record that they had been asked was lost.

---

## Findings, worst first

### 1. A change of procedure re-asks a follow-up the patient has already been asked for

`apps/api/db/queries/proms.sql:164` (`DeleteUnstartedFollowupForms`) with
`apps/api/internal/httpapi/proms_followups.go:193` (`remakeFollowups`).

`remakeFollowups` deletes first and makes second. The delete takes every follow-up that is
`status = 'open'` with no patient answers — **including one the job has already opened and texted
the patient about** — so `makeFollowups` then inserts a brand-new row for the same line. The
`AddFollowupForm` guard that exists precisely to leave an asked-for row alone
(`episode_forms.opened_at IS NULL`) never sees it, because the row has already gone. The
function's own comment says the opposite: "a line the new plan asks at the same time point keeps
the form it already has" (`proms_followups.go:188`).

**Reproduced on this machine** (a scratch integration test in `internal/httpapi`, since removed),
on the test world's quick plan, changing to a procedure whose plan is `eq5d5l @ 7 days, window 3`
— the same instrument at the same time point:

```
discharge, then run the job on day 7
  before: 0bdcb814… eq5d5l  open  opened=12 Dec 17:30  told=12 Dec 17:30
          d299c745… oxfordhip open opened=12 Dec 17:30 told=12 Dec 17:30
change of procedure
  after:  be6f0966… eq5d5l  open  opened=<nil>  told=<nil>      ← a different row
  notes:  "2 PROMs follow-ups removed with the change of procedure.
           PROMs follow-up scheduled: 7 days after discharge"
run the job again, the same day
  messages 4 → 6      ← a second text and a second email for the same questionnaire
  rerun:  be6f0966… eq5d5l open opened=12 Dec 18:30 told=12 Dec 18:30
```

**Why it matters.**

- **The patient is asked twice for the same questionnaire.** Rahul's answer 8 was that two
  follow-ups due the same day must not send the same text and the same email twice; this sends
  them twice for the same follow-up, days or weeks apart, because staff corrected the recorded
  procedure.
- **The record that they were asked is lost.** `opened_at` and `told_at` go with the row, so "Not
  told" (answer 5), "Asked 14 Dec 2026", the reminder clock and the window the patient was given
  all restart. If the patient had the old form open, its id no longer exists.
- **The General notes don't say so.** "2 PROMs follow-ups removed with the change of procedure.
  PROMs follow-up scheduled: 7 days after discharge" reads as housekeeping, not as "we have just
  asked this patient again for something they were asked for last week".
- It is an ordinary action on an ordinary pair of procedures: the seed's own Total hip and Total
  knee replacement plans both ask **EQ-5D-5L at 180 days**, so correcting hip → knee inside the
  window does exactly this.

Nothing tests it. `TestProcedureChangeRemakesTheFollowups/a follow-up the patient has started
stays` (`proms_followups_integration_test.go:1771`) opens both follow-ups with the job and then
changes to a procedure asking **oxfordknee**, so the asked-but-unanswered rows that the new plan
drops are removed — which is the policy, not the bug — and the same-line case is never built.

**Suggested fix,** test-first. One rule: **a change of procedure never destroys a form the patient
has been asked for that the new plan still asks for.** The smallest version keeps the single
delete query and its two callers:

- give `DeleteUnstartedFollowupForms` an argument naming the lines to keep — the new plan's
  allowed lines, as `proms || ':' || proms_days` text, empty for the undo — and add
  `AND NOT ((f.proms || ':' || f.proms_days) = ANY (sqlc.arg(keep)::text[]) AND f.opened_at IS NOT NULL)`;
- `remakeFollowups` passes the lines `makeFollowups` is about to write (it already works them out:
  `allowed` after `proms.AllowedKey`), `dropFollowups` passes none, so the undo is unchanged.
  `AddFollowupForm`'s existing guard then leaves the surviving asked-for row exactly as it is, and
  counts nothing, so the note stays honest.
- Tests: the trace above — a change of procedure whose new plan asks the same instrument at the
  same time point keeps the same form id, its `opened_at` and `told_at`, and the next job run
  sends **no** further message; and the existing subtest, that a line the new plan does *not* ask
  for still goes.

**One question for Rahul, which doesn't block the fix above.** Today an asked-but-unanswered
follow-up is removed by an **undo of the discharge** too (it is `open`), while a `missed` or
`closed` one the patient was asked for is kept "because it records that they were asked"
(verification 5). Should the undo also keep an open one the patient has already been asked for, so
that "the patient was asked" is never silently unwritten? I'd leave it as it is — the undo says the
discharge never happened, and an open form must stop asking — but the two halves read
inconsistently, and one line either way settles it.

### 2. "PROMs follow-ups scheduled: 180 and 180 days after discharge" (minor, wording)

`apps/api/internal/httpapi/proms_followups.go:244` (`followupsScheduledNote`).

The note lists one day per form, so two instruments at the same time point — the seed's own Total
hip plan, EQ-5D-5L and the Oxford Hip Score both at 180 days — write "180 and 180 days after
discharge". Seen live on `MTS58R9 H Totalpat` this evening, and in report 7's own T-01 quote. It
reads as a mistake to anyone looking at the episode. "2 PROMs follow-ups scheduled: 180 days after
discharge", or the same list with the days deduplicated, says what happened.

### 3. The PROMs follow-up worklist isn't gated by the opt-in (minor)

`apps/api/internal/episode/tasks.go:87` (`IsWorklist`'s comment) with the `in_worklist` branch in
migration 00048.

`listWorklists` correctly drops the tab where PROMs are off, but `GET …/episodes?worklist=
proms_followup` has no such check, so the list still comes back. Seen in the browser just now with
PROMs switched **off** for Trust A: no tab, and the URL typed by hand still listed
`MTS58R5 G Filepat`; confirmed in an integration probe (1 episode with PROMs on, 1 with it off).
Nothing leaks — they are the caller's own hospital's episodes — but `IsWorklist`'s new comment,
"it's simply empty there", isn't true, and the episode GET's `promsFollowUp` mark *does* follow the
opt-in (`TestFollowupMarkGoesWithPromsOff`). Make the comment true, or make the list empty.

### 4. A dead "Fill in for the patient" button between the window closing and the job (minor)

`apps/web/src/features/episodes/PromsPanel.tsx:113` (`fillable`).

`fillable` asks only for `state` and `openedAt`, not for `closesAt`, so from local midnight at the
window's end until the job marks the form Missed the panel offers "Fill in for the patient" beside
"open until \<yesterday\>", and the server refuses it (`followupOpen`, verification 2's finding 2).
Short-lived where the jobs run often, permanent on a machine where nobody runs them. One `&&
(!f.closesAt || now < closesAt)`, and the same test as the patient's side.

---

## Verification 5's finding: fixed, and checked

**A follow-up nobody was asked for now follows its discharge.** `DeleteUnstartedFollowupForms`
takes `status <> 'submitted' AND (status = 'open' OR opened_at IS NULL)`
(`db/queries/proms.sql:164`) and `AddFollowupForm`'s `DO UPDATE` guard is `opened_at IS NULL AND
status <> 'submitted'`, setting `status` and `closed_reason` from `EXCLUDED` as well as the dates
(`:146`). Both of my traces are now integration tests
(`TestFollowupsNobodyWasAskedForFollowTheirDischarge`,
`proms_followups_integration_test.go:1407`), with two more: a change of procedure while they're
stopped, and a started follow-up keeping its dates and not being counted (the old
`TestTheDischargeNoteCountsOnlyWhatItWrote`, rewritten so that it no longer writes the defect down
as intended). Report 7's VT-18(a/b/c) walked all of it in the browser.

The builder's reason for not taking my exact condition is right: `opened_at IS NULL` alone would
have kept an opened-but-unanswered form through a change of procedure, which answer 9 says must
go. Finding 1 above is the other half of that same seam — the rule it chose is right for a line
the new plan drops and wrong for a line the new plan keeps.

The belt-and-braces guard I offered (refuse `resume` unless the episode is Discharged) was
correctly declined: `TestDischargeWhileTheFollowupsAreStopped` covers staff stopping them before
the operation and starting them again while the episode is still Admitted, which that guard would
forbid.

## What was checked and found right (this round)

- **Scope and PB-741:** `internal/proms/schedule.go` is still anchor + offset + window, names no
  instrument and takes the anchor date, days and window as arguments. The tree is S58 and its docs
  only — 76 entries, with `docs/sessions/run-state.md` and `tools/conductor/` not among them.
- **Tests first:** the two staff opt-out routes keep their five cases plus the 409s and the 400;
  24 integration tests in `proms_followups_integration_test.go`, 26 unit cases on
  `Dates`/`Decide`/`NextSend`, 8 in `followups.test.ts` (round 11 added "still says one is coming
  when the ones listed are all over", written red first).
- **Tenant isolation:** no new query this round; every follow-up query is keyed by `episode_id`
  behind `loadEpisode`/`loadPatientForm`. Checked in the browser: **Bea Author** (Trust B) on the
  Trust A episode URL gets "You don't have access to this hospital", with no patient name.
- **A-20:** the grep over `apps packages infra` finds only comments, `internal/config`,
  `infra/countries.py`, the seed and test files. `proms.SendHour` is applied in the hospital's own
  zone and `lastDay` is sent as the hospital's own day.
- **Security:** no secrets; the four follow-up templates hold no placeholder for the procedure or
  the instrument; the jobs log ids only; both staff opt-out routes are `audited` and the patient's
  is too; the patient router gets only `/api/p/…`.
- **Docs:** `CLAUDE.md`, `docs/decisions.md`, `docs/pending.md`, `docs/plans/README.md`,
  `docs/plans/c9-documents-proms.md`, `docs/saas-requirements.md` §5.2 and
  `docs/sessions/README.md` are current through round 11. `go test ./internal/repocheck` passes.
- **The PROMs panel in the browser** (`MTS58R9 H Totalpat`): the baselines Completed with their
  results, "After discharge" with both instruments Not due, "Due 5 Jun 2027, open until 2 Jul
  2027", and Stop offered once.
- **`/code-review high`** raised findings 1, 2, 3 and 4 and nothing else. I confirmed 1 and 3
  myself with scratch integration tests and in the browser, and 2 in the browser, before reporting
  them; 4 I confirmed by reading `fillable` against `followupOpen`.

## Test results

```
make lint              clean (go vet with the integration tag + tsc --noEmit)
make test              exit 0; Go ok (every package); web 528, evaluate 31, clinical 728,
                       CDK 148, conductor 41
make test-integration  exit 0, every package, 0 failures
```

`make e2e` wasn't run: nothing in `e2e/` changed and no journey touches the follow-ups.

## Suggested commits (once finding 1 is fixed and retested)

The build notes' 1–44, plus one more with its tests:

45. `api: a change of procedure keeps a follow-up the patient was already asked for` —
    `db/queries/proms.sql` (`DeleteUnstartedFollowupForms`), the regenerated `internal/db`,
    `httpapi/proms_followups.go` (`remakeFollowups`, `dropFollowups`) and the new integration
    cases; with findings 2–4 and their tests if they're taken, and the docs folded into the
    session's one docs commit.

**Still not part of S58:** `tools/conductor/conductor.py` belongs in its own `tools:` commit, and
`docs/sessions/run-state.md` in none.

## Hand checks for Rahul

1. **Nothing is blocked.** Report 7 had no blocked cases; phone width was covered at a real
   390×844 in the repo's Playwright Chromium, because `resize_window` is still a no-op in the
   extension's Chrome window.
2. **Before go-live** (already in `pending.md`): the four follow-up templates read as a patient,
   and one real text and one real email.
3. **Round 8's open preference still stands:** a held follow-up is looked at again each morning
   (built) versus closing it as soon as the hospital may not ask for it. One line either way.
4. **Finding 1's question above:** should an undo of the discharge keep an open follow-up the
   patient has already been asked for? My recommendation is no change.

## State I left behind

- **Trust A's PROMs opt-ins are back on** (`feature.proms`, `instrument.eq5d5l`,
  `instrument.oxfordHip`, `instrument.oxfordKnee`), switched on through the platform console as Sam
  Superadmin: the conductor's restart had re-seeded and left the trust with no settings, so there
  was no PROMs card or worklist tab at all. Neither hospital has an override.
- Everything else was read-only: the browser pass above, and two scratch integration tests in
  `internal/httpapi`, both deleted.

## For the builder

Fix finding 1 test-first, and findings 2–4 while you're there (each is a line or two with a test).
The trace in finding 1 is the test. Then ask for a retest.


## Verification 5 — 7 Dec 2026 (automatic, the conductor)

**Verdict: Needs fixes.**

**All three of verification 4's findings are properly fixed**, each test-first, and
[test report 6](test-report-6.md) passed every case it ran (19 of 19, 0 blocked), including
VT-15's "the opt-in comes back the next day", VT-16's never-asked follow-ups and VT-17's two
headings. The one wording fault it found while exploring (the home told a patient they had asked
for a stop that **staff** made) was fixed test-first in round 9 and reads correctly now.
`make lint test test-integration` are all green on this tree.

What stops a Verified verdict is one defect neither the tests nor the test plan reach: **a
follow-up form that was never asked for survives an undo of the discharge and a change of the
discharge date, because every path that removes or re-dates one looks only at `status = 'open'`.**
Two ordinary staff actions then go wrong — I reproduced both, in the real app and in integration
tests on this machine.

---

## Findings, worst first

### 1. Stopped follow-ups outlive the discharge they were counted from

`apps/api/db/queries/proms.sql:158` (`AddFollowupForm`'s `DO UPDATE … WHERE
episode_forms.status = 'open' AND episode_forms.opened_at IS NULL`) and
`apps/api/db/queries/proms.sql:164` (`DeleteUnstartedFollowupForms … AND f.status = 'open'`),
with `httpapi/proms_followups.go:164` (`dropFollowups`) and `:186` (`remakeFollowups`).

A follow-up's whole meaning is "N days after **this** discharge". An opt-out turns the open forms
into `opted_out` rows (correctly: a resume brings them back), and a discharge made while the
follow-ups are stopped writes them as `opted_out` from the start (verification 1's own fix). But
from that moment nothing can touch them again:

- `DeleteUnstartedFollowupForms` (the undo, and `remakeFollowups`'s first half) deletes only
  `status = 'open'` rows, so they survive the undo of the very discharge that dated them;
- `AddFollowupForm`'s `DO UPDATE` guard requires `status = 'open'`, so a new discharge date — or a
  new procedure's plan — can't move them either, and `n = 0` means the General notes say nothing.

**(a) A resume after an undo asks a patient about an operation the hospital has un-discharged.**
Seen in the browser (`make dev`, Cara Clinician, episode `c794744b…` *MTS58R8 G Regpat*): Stop
these follow-up questionnaires → **Undo: back to Admitted** → Start the follow-up questionnaires
again. The PROMs card then reads, on an episode whose badge says **ADMITTED** and whose discharge
date is gone:

> **After discharge**
> EQ-5D-5L — 180 days after discharge — Due 5 Jun 2027, open until 2 Jul 2027 — NOT DUE
> Oxford Hip Score — 180 days after discharge — Due 5 Jun 2027, open until 2 Jul 2027 — NOT DUE

and the database agrees: `status = admitted`, `discharged_at` NULL, **1 open `proms_followup`
job**, two forms `open` due `2027-06-05`. `GetPromsFollowup` only leaves out cancelled and
archived episodes, so the job will duly open them and text the patient "how are you getting on?"
in June 2027 for a discharge that was withdrawn. (Verification 3's finding 3 closed exactly this
hole for a *cancelled* episode; an undone discharge is the same hole, still open.)

**(b) Correcting a wrong discharge date while they're stopped loses the time point for good.**
Integration probe on this machine (scratch test, since removed), with the quick plan (7 days,
window 3):

```
discharge 2026-10-08  → 2 forms open, due 2026-10-15
staff stop them       → both opted_out
undo the discharge    → both still there, still dated from 8 Oct
re-discharge 2026-12-05 (the right date)
  notes: "Status changed to Discharged (discharge date 2026-12-05)"   ← and nothing about PROMs
  forms: opted_out, due 2026-10-15, closes 2026-10-18                 ← October's dates
resume                → 0 reopened (ReopenFollowups needs closes_at > now), 0 jobs
```

The episode is Discharged with a PROMs plan and will never be asked anything; the card shows two
Opted-out rows dated two months before the operation. Nothing can recover it, because
`AddFollowupForm` will conflict for ever.

The same holds for `remakeFollowups` on a change of procedure (answer 9): the old procedure's
`opted_out` rows stay behind and a later resume brings back the **old** plan's time points. And
the narrower case of a follow-up that ended `missed` with `opened_at` NULL (`ReasonNotAsked`) or
`closed` (`ReasonNotUsedHere`) is the same: the patient was never asked, yet a corrected discharge
can't re-schedule it.

**Why it matters.** Both halves are reachable with ordinary clicks — stop the questionnaires, then
correct a discharge recorded in error, then start them again at the patient's request — and
neither says anything is wrong. (a) sends a recovery questionnaire about an operation the record
says didn't finish; (b) silently drops a PROMs time point on a live episode, which is what PRM-03
exists to collect. Nothing tests either: `TestTheDischargeNoteCountsOnlyWhatItWrote`
(`proms_followups_integration_test.go:1395`) asserts the *note* is right in this state and even
writes down "an undo keeps them (it removes only open ones)" as if it were intended, and
`TestFollowupOptOut`'s cancelled-episode subtest stops one step short of the undone one.

**Suggested fix,** test-first. One rule covers all of it: **a follow-up the patient was never
asked for (`opened_at IS NULL`) and nobody has started belongs to the discharge that made it, not
to its status.**

- `DeleteUnstartedFollowupForms`: replace `f.status = 'open'` with `f.opened_at IS NULL AND
  f.status <> 'submitted'` (keep the "no patient answers" check). The undo and `remakeFollowups`
  then leave no row a resume can revive.
- `AddFollowupForm`: make the `DO UPDATE` guard `episode_forms.opened_at IS NULL AND
  episode_forms.status <> 'submitted'`, and set `status` and `closed_reason` from `EXCLUDED` as
  well as the dates, so a re-discharge re-dates a never-asked row and gives it the right status
  (open, or opted_out while they're stopped).
- Tests: the two traces above — (a) discharge → stop → undo → resume leaves **no** follow-up and
  **no** job on an Admitted episode; (b) discharge → stop → undo → re-discharge on another date →
  the forms carry the new dates and the note says they were scheduled, and a resume opens them.

A belt-and-braces alternative for (a) alone is to refuse `resume` unless the episode is Discharged,
as `readOnly` refuses a cancelled one. It is worth having as well, but it doesn't fix (b), and on
its own it would leave the ghost rows behind.

---

## Verification 4's findings: all three fixed, and checked

1. **An instrument switched off for a day no longer costs the whole window.**
   `proms.NextSend(now, zone)` (`internal/proms/schedule.go:98`) is the next 09:00 at the place
   and never returns `now`, so the job can't spin; `promsFollowup`'s hold loop
   (`internal/jobs/proms.go:93`–`114`) now wakes at `min(NextSend, closes_at)` per held form and
   still closes it with `ReasonNotUsedHere` at the window's end.
   `TestFollowupAsksWhenTheOptInComesBack` is my own reported trace, and report 6's VT-15 walked
   it in the browser: off on the due day → nothing asked, rows still Not due; on the next day →
   both opened, one text and one email, the patient answered one.
2. **The patient's home never names a follow-up they weren't asked for.** `homePromsOf`
   (`httpapi/proms_forms.go:498`) now skips any `after_discharge` form with no `opened_at`,
   whatever its status, beside the baseline's `!hqSent`;
   `TestTheHomeNeverNamesAFollowupThePatientWasntAskedFor` has a subtest per route in (Missed by
   `tooLateToAsk`, Opted out at discharge, Closed by PRM-08). Report 6's VT-16 saw all three at
   390×844.
3. **The baselines have their own heading.** `baselineTitle` and `comingTitle`
   (`features/patient/followups.ts:91`, `:109`) are pure and tested, and `PatientHome.tsx` draws
   three headed groups. Report 6's VT-17 read them in order at 390×844.

Round 9's own fix is right too: `stoppedNote` and `followupNote`'s `opted_out` line say only that
the questionnaires **have been stopped**, with a test asserting neither sentence matches
`/you(r|'ve| )? ?(asked|request)/i`. The home's payload is unchanged, so no new field had to carry
who stopped them.

## What was checked and found right (this round)

- **Scope and PB-741:** `internal/proms/schedule.go` is still anchor + offset + window, names no
  instrument and takes the anchor date, days and window as arguments; nothing outside it knows
  discharge is the anchor. Nothing in the tree is outside S58 and its docs.
- **Tests first:** the two staff routes keep their five cases plus the 409s and the 400
  (`proms_followups_integration_test.go:748`–`888`); 26 unit cases on `Dates`/`Decide`/`NextSend`,
  30 integration tests on the follow-ups, 7 unit cases in `followups.test.ts`.
- **Tenant isolation:** no new query this round; every follow-up query is keyed by `episode_id`
  behind `loadEpisode`/`loadPatientForm`. Report 6's T-13 saw Bea (Trust B) refused, and the
  integration cases cover Trust B, Hospital A2 and anonymous.
- **A-20:** the grep over `apps packages infra` finds only comments, `internal/config`,
  `infra/countries.py`, the seed and test files. `proms.SendHour` is applied in the hospital's own
  zone, and `lastAnswerDay` + `formatDayOf` keep the hospital's day.
- **Security:** no secrets; the four follow-up templates still hold no placeholder for the
  procedure or the instrument; `jobs: PROMs follow-up for episode <id>` logs ids only; both staff
  routes are `audited` (`proms.opt_out`, `proms.resume`) and the patient's is
  `link.proms_opt_out`; the patient router gets only `/api/p/…`.
- **Docs:** `CLAUDE.md`, `docs/decisions.md`, `docs/pending.md`, `docs/plans/README.md`,
  `docs/plans/c9-documents-proms.md`, `docs/sessions/README.md` and `docs/saas-requirements.md`
  §5.2 are current through round 9. `go test ./internal/repocheck` passes.
- **The working tree is S58 and its docs only** (57 modified, 9 new code files, 8 new session
  docs); `docs/sessions/run-state.md` and `tools/conductor/` aren't in it.
- **`/code-review high`** raised finding 1 and nothing else; I confirmed it myself, in the browser
  and with two scratch integration tests, before reporting it.

## Test results

```
make lint              clean (go vet with the integration tag + tsc --noEmit)
make test              exit 0; Go ok (every package); web 527, evaluate 31, clinical 728,
                       CDK 148, conductor 41
make test-integration  exit 0, 35 packages, 0 failures
```

`make e2e` wasn't run: nothing in `e2e/` changed and no journey touches the follow-ups.

## Suggested commits (once finding 1 is fixed and retested)

The build notes' 1–40, plus one more with its tests:

41. `api: a follow-up nobody was asked for follows its discharge` — `db/queries/proms.sql`
    (`AddFollowupForm`, `DeleteUnstartedFollowupForms`), the regenerated `internal/db`, and the two
    integration cases above; folds its docs into the session's one docs commit.

## Hand checks for Rahul

1. **Claude in Chrome worked this round** (one browser was already chosen for the session), so the
   staff screens above were driven in your own Chrome. Phone width is still the tester's hand
   check: `resize_window` is a no-op in that window, so report 6 used the repo's Playwright
   Chromium at a real 390×844 (screenshots in `~/Downloads/`).
2. **Before go-live** (already in `pending.md`): the four follow-up templates read as a patient,
   and one real text and one real email.
3. **Round 8's open preference still stands:** a held follow-up is looked at again each morning
   (built) versus closing it as soon as the hospital may not ask for it. One line either way.

## State I left behind

- **Trust A's PROMs opt-ins are back on** (`feature.proms`, `instrument.eq5d5l`,
  `instrument.oxfordHip`, `instrument.oxfordKnee`), switched on through the platform console as
  Sam Superadmin: the conductor's restart had re-seeded and left the trust with no settings, so
  there was no PROMs card at all. Neither hospital has an override.
- **Episode `c794744b…` (*MTS58R8 G Regpat*)** carries finding 1's reproduction in its General
  notes (stopped, undone, started again, re-discharged, each line marked "V5 check"). It is back
  at **Discharged** on 07/12/2026 with both follow-ups **Not due**, due 5 Jun 2027 — the state
  report 6 left it in.
- Everything else was read-only: `psql` for the rows above, and two scratch integration tests in
  `internal/httpapi`, both deleted.

## For the builder

Fix finding 1 test-first, then ask for a retest. The two traces in the finding are the tests.


## Verification 4 — 7 Dec 2026 (automatic, the conductor)

**Verdict: Needs fixes.**

**All four of verification 3's findings are properly fixed**, each test-first, and test report 5
passed every case (27 of 27, 0 blocked), including VT-11's six steps on a change of procedure after
discharge, VT-12's 09:00 hour and VT-9 and VT-10, which had never been run. `make lint test
test-integration` are all green, and the round-7 flaky-test fix (`dbNow`) is right: it takes both
moments from the database's clock, so no clock comparison is left.

What stops a Verified verdict is **PRM-08's hold**: a follow-up held back because the hospital may
not ask for the instrument **right now** is never asked for again, even when the opt-in comes back
with the whole window still open — and the patient is then told on their home that the time for
answering it has passed, about a questionnaire they were never shown. I reproduced the first half
with an integration test on this machine and the second half in a real browser at 390×844.

---

## Findings, worst first

### 1. An instrument switched off for one day destroys the whole follow-up window

`apps/api/internal/jobs/proms.go:88`–`99` (`promsFollowup`'s `hold` loop), with
`internal/proms/schedule.go:141` (`Decide`) and `AddPromsFollowupJob` (`db/queries/jobs.sql:128`)

A form the hospital may not ask for now is held back (`splitAllowed`), and the loop sets the job's
next wake to **`closes_at` only**. `ClaimDueJob` honours `run_at`, so the job is then asleep for the
whole window. Nothing else ever re-wakes it: `AddPromsFollowupJob` is called only by `makeFollowups`
(a discharge or a change of procedure) and `scheduleFollowupJob` (a resume), and no settings write
touches it. So the comment two lines above — "it waits, in case the opt-in comes back" — cannot
happen: the opt-in may come back, but nobody looks until the window has already closed, and the form
is then **Missed**, not asked.

**Reproduced on this machine** (a scratch integration test in `internal/httpapi`, since removed),
on the test world's own quick plan (due day 7, window 3 days):

```
day 7  opt-in off → eq5d5l, oxfordhip: status=open opened=<nil>, job run_at = day 10 00:00
       (the window's close), i.e. the job sleeps past the whole window
day 8  opt-in back on, 2 of 3 days of the window left
       → summary due=0 reminders=0 missed=0 closed=0; both forms still opened=<nil>, told=<nil>
day 10 → missed=2, reason "the window closed before the patient could be asked"
```

**Why it matters.** The opt-ins are meant to be switched (ORG-05), and PRM-08 deliberately asks
permission *at the moment of asking* rather than at discharge — so a transient "off" is a state the
design expects. Today a trust or hospital that has `feature.proms`, or one instrument, off for a
single day that happens to be a due day loses that time point for every episode due that day, for
the whole 28-day window, with no way to recover it: the patient is never asked, `told_at` is never
set, and the episode's PROMs record for that time point is gone. (It is also exactly the state
Rahul's own machine keeps entering: every `make seed` leaves Trust A with no settings, so PROMs are
off until someone switches them back on.) The only trace is a General notes line.

Nothing tests the opt-in coming back: `TestFollowupStopsWhenTheHospitalOptsOut` only covers the
permanent "off" case, where Closed is correct.

**Suggested fix,** test-first: while any form is held, look again **the next day at
`proms.SendHour`** rather than only at `closes_at` — `Decide`'s `soon()` already has the shape, so
the `hold` loop becomes `soon(next SendHour after now)` beside the existing
`soon(f.ClosesAt.Time)`, and the window's end still closes the form (`ReasonNotUsedHere`). The test
is the trace above: off on the due day, on the next day, the patient is asked and the form opens.

**A decision for Rahul, if he'd rather:** the alternative is to say that a hold is final — the form
is Closed as soon as the hospital may not ask for it, rather than waiting — which also removes the
silent loss, because the episode then says plainly that the questionnaire was dropped. Either is
defensible; daily re-looking keeps more PROMs, which is what PRM-03 is for, so that's my
recommendation.

### 2. The patient's home says "The time for answering this has passed." about a questionnaire they were never shown

`apps/api/internal/httpapi/proms_forms.go:481` (`homePromsOf`), with
`apps/web/src/features/patient/followups.ts` (`followupNote`, `followupTitle`)

`homePromsOf` skips a follow-up only while its state is `not_due`. A follow-up that **ended before
the job ever opened it** has `opened_at` NULL but a status of `missed`, `opted_out` or `closed`, so
it is listed — with a line about something the patient was never asked for. That contradicts the
contract written at the top of `followups.ts`: "A follow-up only appears once the hospital has asked
for it … so these words are about something waiting now, not a plan."

Three states reach it:

- `missed` / `ReasonNotAsked` — finding 1's outcome, and a long outage of the runner;
- `opted_out` — a discharge while the follow-ups are stopped (verification 1's own fix makes the
  forms Opted out with `opened_at` NULL);
- `closed` / `ReasonNotUsedHere` — the window closed while the hospital may not ask.

**Seen in the real app** (local `make dev`, the repo's Playwright Chromium at **390×844**, because
Claude in Chrome could not be used this round — see below), on the testers' own leftover episode
`beeed2e8…` (`MTS58R7 A Hippat`, Discharged; its Oxford Knee follow-up has `opened_at` NULL and
`closed_reason` "the window closed before the patient could be asked"):

> **3 short questionnaires about how you are**
> EQ-5D-5L — SENT
> Oxford Hip Score — NOT ANSWERED — The time for answering this has passed.
> **Oxford Knee Score — NOT ANSWERED — The time for answering this has passed.**

The heading counts it too, and `GET /api/p/home` returns it as `state: "missed"`. No sideways
scrolling at 390 (`scrollWidth == clientWidth == 390`).

**Suggested fix,** test-first: skip a follow-up with no `opened_at` whatever its status — it is the
same "the patient hasn't been asked for it yet" condition the `not_due` line already states — or
give the never-asked states their own words. `homePromsOf` has the row's `opened_at` through
`ListEpisodePromsForms`; `promsState` would need to say which it is.

### 3. Still open from test report 5, and worth fixing with finding 2

Report 5's "found while exploring" 1: the **baseline** PROMs sit under the follow-up heading
("Questions about how you are") above the "we'll let you know when each one is ready" line, so two
questionnaires answered **before** the operation read as if they were still coming. The builder
judged it cosmetic and left it. It is the same block as finding 2 and the same kind of fault, so
both are worth one pass: a short sub-heading over the baselines, or the coming line first.

---

## Verification 3's findings: all four fixed, and checked

1. **A change of procedure keeps a discharged episode's follow-ups in step.**
   `DeleteUnstartedBaselineForms` now has `AND f.proms_at = 'baseline'`
   (`db/queries/proms.sql:65`), so `swapPromsPlan` touches the baselines only;
   `remakeFollowups` (`httpapi/proms_followups.go:186`) deletes the unstarted follow-ups, re-runs
   `makeFollowups` on the episode's **stored** `discharged_at` at its hospital, then
   `finishIfNothingOpen`, and returns one General notes line covering both halves;
   `followupsOnProcedureChange` (`httpapi/episodes.go:431`) calls it from the PATCH's own
   transaction, only while the episode is Discharged with a discharge date. `AddPromsFollowupJob`'s
   `least(jobs.run_at, EXCLUDED.run_at)` keeps a started form's earlier wake.
   `TestProcedureChangeRemakesTheFollowups` covers all four cases, including a started one staying
   with its answers and a procedure with no plan ending the job.
2. **09:00 at the hospital.** `proms.SendHour = 9` and `Dates` puts `due` at that hour on the same
   local date, so the due day and `closes_at` are unchanged and the reminder follows 7 days later at
   the same hour. The integration tests' new `dueMoment`/`closesMoment` build the expected moments
   in the hospital's zone, which also removes the old GMT-only assumption. `window >= 1`
   (`proms.ReadPlan`) keeps `closes_at` after `due_at`, and `tooLateToAsk`'s "a window of a day or
   less is never too late" still holds for the 15 hours a 1-day window now gives.
3. **A cancelled episode's follow-ups.** `readPromsOptOut` ends with `readOnly(e.Status)`, so both
   staff routes answer 409 on a cancelled or archived episode (checked by hand: `resume` on
   `beeed2e8…` as Cara → 409, and the new integration case walks discharge → stop → undo → cancel).
   `jobs.Runner.archive` now closes the open follow-ups with `proms.ReasonArchived` and writes the
   same line a clinician's Archive writes, with the wording shared in `internal/proms`
   (`FormsNote`, `ClosedNote`). `TestAutoArchiveClosesTheFollowups` covers it.
4. **The wording.** `followupDatesText` drops "open until …" once a row is completed, and
   `followupTitle` counts every row it lists. Both pure and tested; report 5's VT-14 and VT-9 saw
   them in the browser.

## What was checked and found right (this round)

- **Scope and PB-741:** unchanged. `internal/proms/schedule.go` is anchor + offset + window, names
  no instrument, and takes the anchor date, days and window as arguments.
- **Tests first:** the two opt-out routes keep their five cases plus the 409s and the 400
  (`proms_followups_integration_test.go:716`–`850`), and every round-6 fix came with a red-first
  test; 21 unit cases on `Dates`/`Decide`, 26 integration tests on the follow-ups.
- **Tenant isolation:** no new query this round. Checked by hand on `beeed2e8…`: Bea (Trust B) 404,
  Val (Hospital A2, with A2's hospital id) 404, anonymous 401, a blank reason 400.
- **A-20:** the grep over `apps packages infra` finds only comments, `internal/config`,
  `infra/countries.py`, the seed and test files. `lastAnswerDay` + `formatDayOf` keep the hospital's
  day, and `dueMoment` proves 09:00 is the hospital's hour (`due_at` stored `09:00+00` for London).
- **Security:** no secrets; the four follow-up templates still have no placeholder for the procedure
  or the instrument; `jobs: PROMs follow-up for episode <id>` logs ids only; both staff routes are
  `audited` and the patient's is `link.proms_opt_out`.
- **Docs:** `CLAUDE.md`, `docs/decisions.md`, `docs/pending.md`, `docs/plans/README.md`,
  `docs/plans/c9-documents-proms.md`, `docs/sessions/README.md` and `docs/saas-requirements.md` §5.2
  are current through round 7. `go test ./internal/repocheck` passes.
- **The working tree is S58 and its docs only** (57 modified, 9 new code files, 7 new session docs);
  `docs/sessions/run-state.md` isn't in it.
- **`/code-review high`** raised findings 1 and 2 and nothing else; I confirmed both myself before
  reporting them.

## Test results

```
make lint              clean (go vet with the integration tag + tsc --noEmit)
make test              exit 0; Go ok (every package); web 524, evaluate 31, clinical 728,
                       CDK ok, conductor 41
make test-integration  exit 0, every package, 0 failures
```

`make e2e` wasn't run: nothing in `e2e/` changed and J15 doesn't touch follow-ups.

## Suggested commits

Unchanged from the build notes' 1–34, once findings 1 and 2 are fixed (which adds one commit each,
with their tests, and folds into the session's one docs commit).

## Hand checks for Rahul

1. **Claude in Chrome could not be used this round:** two Chrome browsers are connected to the
   account and the extension requires one to be chosen interactively, which automatic mode can't do.
   The browser work here was done in the repo's own Playwright Chromium at a real 390×844 viewport,
   plus `curl` against the running API. Report 5 drove the whole test plan through Claude in Chrome,
   so nothing is unseen because of this.
2. **Decision, finding 1:** re-look daily while a follow-up is held (my recommendation), or close it
   as soon as the hospital may not ask.
3. **Before go-live:** the four follow-up templates read as a patient
   (`templates.promsDueSms/Email`, `templates.promsReminderSms/Email`), and one real text and one
   real email — everything is captured locally. Already in `pending.md`.

## State I left behind

- **Trust A's PROMs opt-ins are back on** (`feature.proms`, `instrument.eq5d5l`,
  `instrument.oxfordHip`, `instrument.oxfordKnee`), set through `PATCH /api/admin/orgs/{oid}` as Sam
  Superadmin: the conductor's restart had re-seeded and left the trust with no settings, so there
  was no PROMs card at all. Neither hospital has an override. This is the state report 5 expected.
- I signed in as `r7a@example.test` twice (two sign-in links are on `/qa/messages`) and read
  `/api/p/home`. **Nothing was written to the database outside the app's own routes;** `psql` was
  read-only. The scratch integration test was deleted.


## Verification 3 — 7 Dec 2026 (automatic, the conductor)

**Verdict: Needs fixes.**

**All three of verification 2's findings are properly fixed**, each test-first, and test report 4
passed every case (27 of 27, 0 blocked), including VT-6's "one text and one email however many
questionnaires are due". The two wording faults report 4 found while exploring were fixed
afterwards. Everything earlier verifications found right is still right.

What stops a Verified verdict is a path nobody has looked at in three rounds: **changing an
episode's procedure after it is discharged silently deletes its PROMs follow-ups**, including ones
the patient has already been texted about, and never schedules the new procedure's. It is reachable
through the ordinary UI on the platform's **default** configuration, and I confirmed each step of it
against this local database and in the browser.

---

## Findings, worst first

### 1. A change of procedure after discharge deletes the follow-ups and never makes the new ones

`apps/api/internal/httpapi/proms_episode.go:71` (`swapPromsPlan`), with
`db/queries/proms.sql:58` (`DeleteUnstartedPromsForms`) and `httpapi/episodes.go:404`

`swapPromsPlan` is S57's: delete the PROMs forms nobody started, then `copyPromsPlan` makes the new
plan's. `DeleteUnstartedPromsForms` matches **`kind = 'proms' AND status = 'open'`** with no
`proms_at` filter, so since S58 it sweeps up **follow-up forms too** — but `copyPromsPlan` adds only
`proms.Baselines(lines)` (`internal/proms/plan.go:131`), and `makeFollowups` runs only on the
**Discharge** move (`statuses.go:384`). So the old procedure's follow-ups go and the new one's are
never made.

**Confirmed, step by step, on this machine:**

- The PATCH's guard is `next != was && e.ReviewCompletedAt.Valid` (`episodes.go:374`), and
  `review_completed_at` is set **only** by `CompleteReview` (`db/queries/episodes.sql:474`).
  `AutoTriageEpisode` (`:171`) does not set it, and the platform's default rule **Low risk**
  auto-triages straight to Ready for admission (`internal/asarules/defaults.json`). So the ordinary
  low-risk episode reaches Admitted and then Discharged with `review_completed_at` still NULL.
- `apps/web/src/features/episodes/EpisodePage.tsx:169` shows **Edit procedure and dates** whenever
  `!reviewCompletedAt && !cancelled && !archived`. I signed in as Cara and opened the testers'
  episode `a3611331…` (`MTS58R5 G Filepat`, **Discharged**, auto-triaged, `review_completed_at`
  NULL): the button is there, next to a PROMs card showing one follow-up **COMPLETED** and one
  **DUE**.
- Run against that episode, `DeleteUnstartedPromsForms`' own predicate matches **3 rows**, one of
  them follow-up `35a5a9f2…` (Oxford Hip Score, `status = 'open'`, `opened_at` set, the patient
  already texted, no answers yet).

**Why it matters, and why it isn't exotic.** Correcting the procedure *after* the operation — "it
was a hip, not a knee" — is exactly when someone changes it, and exactly when the PROMs matter,
because the plan's instruments depend on it. The result today is: the opened follow-up disappears
with **no General notes line**, the episode's `proms_plan` is swapped to the new procedure's lines
so the panel shows "After discharge: …" with no forms under it, the follow-up job finds nothing and
ends, `CountOpenFollowups` drops to 0 and the episode auto-archives on schedule. The patient is
never asked, and nothing anywhere says a follow-up was dropped.

A started or submitted follow-up survives (the `started` clause), so no answers are lost — but a
form the patient has been *asked for* is exactly the one that shouldn't vanish without a word.

No test covers a procedure change on an episode with follow-ups: the string `procedure` does not
appear in `proms_followups_integration_test.go`.

**Suggested fix,** test-first: in `swapPromsPlan`, delete only the **baselines** (a follow-up
already has `DeleteUnstartedFollowupForms`, which S58 wrote for the undo), and then, for a
discharged episode, re-run `makeFollowups` with the new plan on the stored discharge date, with its
General notes line — or, if Rahul would rather follow-ups were simply dropped on a procedure change,
say so in a note on the episode and in `decisions.md`. Either way the test is: discharge, let the
job open a follow-up, change the procedure, and assert what is left.

### 2. Every follow-up text and email reaches the patient just after local midnight

`apps/api/internal/proms/schedule.go:60` (`Dates`) and `httpapi/proms_followups.go:122`

`Dates` returns `due` at the **local start of the day**, `makeFollowups` sets the job's `run_at` to
the earliest `due`, and `Decide` acts as soon as `now >= DueAt`. The jobs Lambda runs on
`rate(15 minutes)` for the UK (`infra/countries.py:159`), so the "how are you getting on?" text and
email go out within a quarter of an hour of **00:00 at the hospital** — six months after a hip
replacement, in the middle of the night.

Nothing in the session carries a time of day, and the rest of the codebase deliberately does:
`jobs.Due` (`internal/jobs/due.go:60`) builds the HQ's reminder days from `InvitedAt.In(zone)`, so
they keep the invite's hour, which is a working hour because staff sent it; the auto-archive runs at
02:00 **because it sends nothing**. S58 is the first thing that both picks its own moment and texts
a patient at it.

This is a one-line change to `Dates` (or an hour-of-day beside the days in the schedule), but the
hour is Rahul's to choose. **Recommended: send at 09:00 at the hospital**, which is a working hour
in every zone, keeps the due *day* the plan's day, and changes none of the day arithmetic. The
reminder follows it seven days later automatically. The unit cases in `schedule_test.go` would move
from midnight to that hour.

### 3. A resume on a cancelled episode reopens its follow-ups for ever, and an auto-archive leaves them open

`apps/api/internal/httpapi/proms_followups.go:440` (`readPromsOptOut`) and
`apps/api/internal/jobs/jobs.go:313` (`Runner.archive`)

`readPromsOptOut` refuses an **Archived** episode but not a **Cancelled** one. So: stop the
follow-ups, cancel the episode (`closeFollowups` touches `status = 'open'` only, so the
`opted_out` rows survive), then POST `…/proms/resume` — `ReopenFollowups` flips them back to
`open`. `scheduleFollowupJob` then makes a job that finishes on its first run, because
`GetPromsFollowup` excludes cancelled episodes. The rows stay `open` for ever, and
`GET …/episodes/{eid}`'s `proms_follow_up` badges a **cancelled** episode "PROMs follow-up".

`Runner.archive` (the auto-archive) does `FinishEpisodeJobs` but, unlike the staff Archive in
`statuses.go`, no `closeFollowups`. The discharge rule is guarded by `ArchiveFacts.PromsOpen`, but
the "6 months without activity" rule is not and covers `Cancelled`, so the episode above is later
archived with its follow-ups still `open` and `closed_reason` NULL.

Only reachable through the API — the web app hides the Stop/Start control on a cancelled episode
(`PromsPanel.tsx`'s `canFill`) — and nothing is sent or shown to the patient, so this is tidiness
rather than harm. Worth two conditions: refuse the opt-out routes on a cancelled episode as they do
on an archived one, and give `Runner.archive` the same `closeFollowups` the staff Archive has.

### 4. Not yet seen in a browser: the two wording fixes made after test report 4

`apps/web/src/features/patient/followups.ts` (`followupTitle`) and
`apps/web/src/features/episodes/promsWords.ts` (`baselineText`)

Both were written test-first after report 4 was filed, so **VT-9 and VT-10 are in the test plan but
have never been run**. The unit tests are right and `make test` is green; the next round must
actually look at them. Not a defect — a note so the retest covers them.

---

## Verification 2's findings: all three fixed, and checked

1. **One message a day.** `promsFollowup` (`jobs/proms.go:66`) now collects the forms per step and
   calls `sendFollowup` once for the due ones and once for the reminded ones; `doFollowup` returns
   the step it took, the per-form `OpenFollowupForm` / `RemindFollowupForm` are untouched, and
   `told_at` is stamped on every form the one message covered, so "Not told" still means what it
   says. `TestFollowupMessagesAreOncePerRun` asserts one text and one email on both days, and
   `TestFollowupJob`'s due-day count is now 2. Seen in the browser on `a3611331…`: two "… opened."
   lines and **one** send line naming both instruments. Rahul's answer 8 (7 Dec) confirms the
   choice.
2. **A closed window refuses a late answer.** `GetEpisodeForm` now selects `f.closes_at`;
   `followupOpen` (`patient.go:378`) refuses at or past it in a Missed one's words; `SubmitPromsForm`
   adds `closes_at IS NULL OR closes_at > now()`. The form is left `open` for the job to mark Missed.
   `TestFollowupCantBeAnsweredAfterItsWindowCloses` covers the gap case, and test report 4's VT-7
   reproduced it by hand.
3. **The home says what's coming.** `comingNote` (`followups.ts`) is pure and tested, and
   `HomeProms` draws it with its heading above `StopFollowUps`. Report 4's VT-8 saw it at 390×844.

## What was checked and found right (this round)

- **Scope and answer 7 (PB-741):** unchanged. `internal/proms/schedule.go` is anchor + offset +
  window, takes the anchor date, days and window as arguments and names no instrument; the line
  shape is still S57's.
- **Tests first:** the two opt-out routes keep their five cases
  (`proms_followups_integration_test.go:753` for 401 / another trust 404 / another hospital 404 /
  PROMs off 403, `:688` and `:713` for the 409s, `:690` for the 400 on a blank reason), and both
  round-4 and round-5 fixes came with red-first tests. 21 unit cases on `Decide`/`Dates`, 24
  integration tests on the follow-ups.
- **Tenant isolation:** no new query this round; `PublishedCheckInVersion` stays scoped by `org_id`
  and `hospital_id`, and every other follow-up query is keyed by an episode id the handler has
  already placed.
- **A-20:** the grep finds only `internal/config`'s defaults, `infra/countries.py`, the seed, test
  files and comments. `lastAnswerDay` + `formatDayOf` keep the hospital's day for every reader.
- **Security:** no secrets; the four templates still have no placeholder for the procedure or the
  instrument; `jobs: PROMs follow-up for episode <id>` logs ids only; the patient router gains one
  route; both staff routes are `audited` (`proms.opt_out`, `proms.resume`) and the patient's is
  `link.proms_opt_out`.
- **Docs:** `CLAUDE.md`, `docs/decisions.md`, `docs/pending.md`, `docs/plans/README.md`,
  `docs/plans/c9-documents-proms.md`, `docs/sessions/README.md` and `docs/saas-requirements.md` §5.2
  are all current, including round 5. `go test ./internal/repocheck` passes.
- **`tools/conductor/conductor.py` is no longer in the diff** (committed as `2d61304`), so the
  working tree is S58 and its docs only.

## Test results

```
make lint              clean (go vet with the integration tag + tsc --noEmit)
make test              Go: ok (every package); web 523, routes 31, clinical 728, CDK 148, conductor 41
make test-integration  ok (every package; 0 failures)
```

`make e2e` wasn't run: nothing in `e2e/` changed and J15 doesn't touch follow-ups.

**Browser spot-checks** (local `make dev`, Claude in Chrome — it answered this round — as Cara at
Hospital A1, episode `a3611331…`):

- With PROMs **off** (how the conductor's reseed left Trust A): no PROMs card, no follow-up badge,
  and the historical General notes lines stay.
- With PROMs **on**: the **PROMS FOLLOW-UP** badge beside DISCHARGED; an **After discharge** group
  with "180 days after discharge / Asked 5 Jun 2027, open until 2 Jul 2027", one **COMPLETED** with
  the EQ-5D-5L result and one **DUE** with "Fill in for the patient"; **Stop these follow-up
  questionnaires** below; and in the notes, two "… opened." lines and **one** send line naming both.
- **Edit procedure and dates is offered on this discharged episode** — finding 1's entry point.
- Minor, not a finding: a **completed** follow-up still carries "open until 2 Jul 2027" on its dates
  line (`followupDatesText` adds `lastDay` whatever the state). Worth dropping once it's answered.

## Hand checks for Rahul

1. **Decision, finding 2:** what time of day should a follow-up message go? My recommendation is
   09:00 at the hospital. The code sends at local midnight today.
2. **Decision, finding 1:** if you would rather a change of procedure simply drop the old
   follow-ups rather than re-schedule the new plan's, say so — it still needs a General notes line.
3. **Before go-live:** the four templates read as a patient
   (`templates.promsDueSms/Email`, `templates.promsReminderSms/Email`), and one real text and one
   real email — everything is captured locally.

## State left behind

Trust A's settings were `{}` when I started (the conductor had reseeded). I switched PROMs and the
three instruments on in the database for the spot-checks and **set them back to `{}`** afterwards.
Nothing else was changed: no episode, form, answer or message was written, and the procedure change
of finding 1 was **not** carried out — it was confirmed by running the delete's own predicate as a
read-only `SELECT`.

## Suggested commits (once the fixes are in and retested)

The build notes' commits 1–27 are sound. Add:

28. `S58: a change of procedure keeps the episode's follow-ups in step` —
    `httpapi/proms_episode.go`, `db/queries/proms.sql`, `httpapi/statuses.go` if `makeFollowups`
    moves, with an integration test for a procedure change after discharge.
29. `S58: a follow-up message goes at a decent hour` — `internal/proms/schedule.go` (+ its callers
    and `schedule_test.go`).
30. (if taken) `S58: a cancelled episode's follow-ups can't be started again` —
    `httpapi/proms_followups.go`, `internal/jobs/jobs.go` + their tests.
31. `S58: docs` — folds into the session's one docs commit.

**Leave `docs/sessions/run-state.md` out of every commit.**

## For the builder

Verification found problems: read `docs/sessions/S58-proms-followups/verify.md`, fix them
test-first, then ask for a retest. Make sure the retest covers **VT-9 and VT-10**, which were added
after test report 4 and have never been run.

---

# S58 verification

## Verification 2 — 6 Dec 2026 (automatic, the conductor)

**Verdict: Needs fixes.**

**Verification 1's five findings are all properly fixed**, each test-first, and test report 3 passed
every case including the long-blocked 390×844 one. Everything the first verification found right is
still right. One new defect stops a Verified verdict: on a due day with **two instruments at the
same time point** — which is the seed's own Trust A hip and knee plan — the patient gets **two
byte-identical texts and two byte-identical emails**, and two more on the reminder day.

---

## Findings, worst first

### 1. Two follow-ups due the same day send the patient the same text twice and the same email twice

`apps/api/internal/jobs/proms.go:122` (`doFollowup` → `sendFollowup`, and again at `:129`)

`promsFollowup` loops over `Decide`'s actions and calls `sendFollowup` **per form**. The message is
`invite.SendPromsFollowUp(ctx, episodeID, reminder)`, which takes only the episode and the reminder
flag, and by answer 3 the templates **may not name the procedure or the instrument**. So two forms
sharing a time point produce two messages that are identical byte for byte.

**It is the default configuration, not an edge case.** The seed's Trust A plan
(`cmd/seed/main.go:206`) is `eq5d5l` **and** the Oxford score, both `after_discharge`, 180 days,
window 28. Confirmed in this local database on the testers' own episodes: `episode_messages` holds
two `sms` and two `email` rows 5 ms apart for episodes `5461d7b0…`, `59c803fa…` and `405a13d1…`,
and the General notes on `5461d7b0…` read

```
EQ-5D-5L (180 days after discharge) opened. The follow-up message was sent by text message and email.   04/06/2027 12:00
Oxford Hip Score (180 days after discharge) opened. The follow-up message was sent by text message and email.   04/06/2027 12:00
```

then the same pair again on the reminder day. The behaviour is **asserted by a test**
(`proms_followups_integration_test.go:353`, "two follow-ups, a text and an email each", want 4), and
test report 3's T-04 recorded "4 new messages" as a pass, so nobody weighed it as a defect — but
nothing in the brief, the answers or the requirements asks for a message per form:

- **PRM-03** reads "at discharge date + N days, the patient gets **an** SMS and email" — one per
  time point.
- **The brief's own patient wording** is one line for the group: *"6 months after your hip
  replacement: 2 short questionnaires"*.
- **S51 set the precedent** for exactly this: the "file shared" message is claimed once per 15
  minutes per episode (`files.MessageWindow`, `episodes.file_message_at`). S58 has no equivalent.

It costs real SMS money on AWS and reads as a broken system to the patient, who cannot tell the two
messages apart because they are the same message.

**Suggested fix,** test-first: send **one** due message and **one** reminder per episode per run (or
per due day), after the forms have been opened — a `sendFollowup` outside the per-form loop, with
`told_at` stamped on every form the message covered so "Not told" (answer 5) still means what it
says, and one General notes line naming the follow-ups it covered. Keep the per-form `opened`/
`reminded` steps exactly as they are; only the send is batched. The existing test's `want 4` becomes
`want 2`.
If Rahul would rather one message per questionnaire, that needs his word and a line in
`decisions.md`, because the templates cannot say which one each is about.

### 2. The window is enforced only by the job having run, so a late answer is accepted as an in-window one

`apps/api/internal/httpapi/patient.go:378` (`followupOpen`) and `db/queries/proms.sql:105`
(`SubmitPromsForm`)

`followupOpen` checks `status` and `opened_at` but never `closes_at`, and `SubmitPromsForm` matches
`status = 'open'` alone. Between the hospital's local midnight and the next run of the follow-up job
(a failed job's backoff of up to 6 h, a stopped runner, an outage — and, locally, for ever, because
nothing runs until a tester presses **Run as of**), the patient can still open, save and send a
follow-up whose window has closed. It is then stored as a normal in-window answer, and
`MissFollowupForm` no longer matches it.

Minor, and arguably a kindness rather than a bug — but PRM-03's window is what makes a "6-month"
score a 6-month score, and S59 will report on these as if the window held. Either refuse past
`closes_at` in `followupOpen` and `SubmitPromsForm`, or record the decision that a late answer is
accepted and say so in the plan.

### 3. The patient's home can offer "Stop these follow-up questionnaires" with nothing above it

`apps/web/src/features/patient/PatientHome.tsx:182`, with `has_follow_ups`
(`db/queries/accounts.sql:108`)

`has_follow_ups` is true as soon as an `open` follow-up row exists, including one not yet due, while
`homePromsOf` filters `not_due` rows out. From the discharge until the first due day — up to 180
days on the seeded plan — the card draws a lone **Stop these follow-up questionnaires** button with
no heading and no rows: the patient is offered a way to stop something they have never been told
about.

This is **builder's decision 11**, recorded deliberately ("the card lists nothing, but the button is
the only way to say no in advance"), so it is a judgement call rather than a slip. It would read
better with one line of context above it ("We'll ask you some short questions after your operation")
or by waiting until the first one opens, as the worklist and the staff badge do. Not a blocker on
its own; worth a line either way.

---

## Verification 1's findings: all five fixed, and checked

1. **Pre-fill.** `writeForm` (`httpapi/patient.go:434`) and `patientPrefillChoice`
   (`httpapi/prefill.go:258`) both now test `deref(…PromsAt) == proms.Baseline`.
   `TestFollowupIsNotPrefilledFromTheHq` publishes the same two-set content
   (`apitest/testdata/checkin2.json`) as both the HQ and the trust's check-in, so **every key
   collides**, and asserts the follow-up opens with no answers, no `prefill` and no answer row, on
   the patient's route and on staff's. Test report 3's VT-1 saw the same in a browser.
2. **A discharge while the follow-ups are stopped.** `makeFollowups`
   (`httpapi/proms_followups.go:67`) reads `proms_opted_out_at` and makes the forms **`opted_out`**
   with the stored reason and **no job**, so a resume brings back the ones whose window is still
   open. `AddFollowupForm` is `:execrows` and only a row really written counts, so the General notes
   line can no longer claim a schedule that didn't happen. Two tests.
3. **The home's PROMs block.** One `promsHere` (`accounts.go:485`: not read-only **and**
   `proms.Allowed`) now gates the list, the offer and the "stopped" line.
4. **A multi-set check-in.** `formsStarted` (`proms_forms.go:405`) ORs the rows of one form and
   `promsState` takes the form's value. The undo queries were already right, and the test proves it.
5. **The "answer by" day.** Go sends `lastDay` as a date worked out in the hospital's zone
   (`lastAnswerDay`, `proms_forms.go:70`), and the web app formats it with `formatDayOf`
   (`lib/format.ts:24`, `timeZone: "UTC"` on an explicit UTC midnight), so every reader sees the
   hospital's day. `TestFollowupLastDayIsTheHospitalsDay` moves the hospital to `Pacific/Auckland`.

## What was checked and found right (this round)

- **Scope and answer 7 (PB-741):** unchanged from verification 1 — `internal/proms/schedule.go` is
  anchor + offset + window and names no instrument.
- **Tests:** `make lint`, `make test` and `make test-integration` are all green (below). The two
  opt-out routes keep their five cases; the new fixes each brought their own test.
- **Tenant isolation:** no new query; the fixes add `proms_at` and `h.timezone` to existing scoped
  reads. Checked in the browser that an archived Trust A episode still refuses nothing it shouldn't.
- **A-20:** the grep finds only comments and test files; `formatDayOf` keeps the locale in the
  browser (`GET /api/config`) and the zone out of it.
- **Security:** no secrets; the follow-up templates still carry no instrument or procedure
  placeholder; `jobs: PROMs follow-up for episode <id>` logs ids only.
- **`go test ./internal/repocheck`** passes.
- **An archived episode and its follow-ups:** I checked `episode_events.seq` on `5461d7b0…`, where
  the General notes *read* as though the auto-archive ran while follow-ups were open. In real order
  the archive is **last**, after the Oxford went Missed — the `ArchiveDue` / `PromsOpen` guard held.
  The notes only look out of order because a QA "run as of" dates its lines in the future (the same
  thing test report 2 and 3 noted).

## Test results

```
make lint              clean (go vet with the integration tag + tsc --noEmit)
make test              Go: ok (every package); web 520, clinical 728, routes 31, CDK, conductor 40
make test-integration  ok (every package; 0 failures)
```

`make e2e` wasn't run: nothing in `e2e/` changed and J15 doesn't touch follow-ups.

**Browser spot-checks** (local `make dev`, Chrome, episode `5461d7b0…` at Hospital A1, Cara):

- **PROMs off for Trust A** (the state the conductor's reseed left): the episode page has **no PROMs
  card at all** and no follow-up badge, while the historical General notes lines stay — finding 3 of
  verification 1, fixed.
- **PROMs on:** the **After discharge** group reads "180 days after discharge / Asked 4 Jun 2027,
  reminded 11 Jun 2027, **open until 1 Jul 2027**" (the window closes at the hospital's midnight on
  2 Jul, so 1 Jul is the last day: finding 5, fixed), **COMPLETED** with the EQ-5D-5L result, and
  the Oxford row **MISSED** with "Missed: the window closed without an answer". No Stop offered once
  they are all over (RT-5).
- The duplicate-message defect is visible here too: the notes carry one "opened. The follow-up
  message was sent by text message and email." line per instrument, both at 04/06/2027 12:00.

## Hand checks for Rahul

1. **Before go-live, not for this session:** the four new templates read as a patient
   (`templates.promsDueSms/Email`, `templates.promsReminderSms/Email`), and one real text and one
   real email — everything is captured locally.
2. **Decision, if you disagree with finding 1:** should each follow-up questionnaire get its own
   message, even though the message cannot name it? The requirement and the brief read as one
   message per time point.
3. **Decision, for finding 2:** should an answer sent after the window closes be accepted (what the
   code does today) or refused?

## State left behind

Trust A's settings were `{}` when I started (the conductor had reseeded). I switched PROMs and the
three instruments on in the database for the spot-checks and **set them back to `{}`** afterwards.
Nothing else was changed; no episode, form or message was written.

## Suggested commits (once the fixes are in and retested)

The build notes' commits 1–20 are sound. Add:

21. `S58: one follow-up message a day, however many questionnaires are due` —
    `internal/jobs/proms.go` (+ `invite`/queries if `told_at` moves), with the integration test's
    counts.
22. (if taken) `S58: a follow-up can't be answered after its window closes` —
    `httpapi/patient.go`, `db/queries/proms.sql` + its test.
23. (if taken) `S58: the home says what the follow-ups are before offering to stop them` —
    `PatientHome.tsx` + its test.

**Not part of S58:** `tools/conductor/conductor.py` is an unrelated conductor fix and belongs in its
own `tools:` commit. Leave `docs/sessions/run-state.md` out of every commit.

## For the builder

Verification found problems: read `docs/sessions/S58-proms-followups/verify.md`, fix them
test-first, then ask for a retest.

---


## Verification 1 — 6 Dec 2026 (automatic, the conductor)

**Verdict: Needs fixes.**

Two defects in what S58 built, both in paths the session added and neither covered by a test. The
rest of the session is sound: the schedule, the migration's constraints, the job, the opt-out
routes, the worklist and the panel all match the brief and `answers.md`, the docs are thorough, and
every automated test passes.

---

## Findings, worst first

### 1. A follow-up after discharge is pre-filled from the pre-operative HQ

`apps/api/internal/httpapi/patient.go:430` (and `prefill.go:256`)

`writeForm` gates S57's PROMs pre-fill on `f.Kind == "proms"` alone, and `patientPrefillChoice` on
`f.Proms != nil`. Neither looks at `proms_at`, so **S58's follow-up forms go through S57's
"pre-fill the baseline from this episode's HQ" path** (`prefillProms`, `proms_forms.go:70`) on every
open while nothing is saved.

Build note 9 says the opposite is intended — "The HQ's PROMs paths now filter on
`proms_at = 'baseline'` … so a follow-up can never be drawn inside an HQ or sent by the HQ's Send"
— and `askedWithHq` was added for exactly this distinction. The pre-fill path was missed.

**How it fails.** A trust's **recovery check-in** (S56) is built in the HQ editor from the same
starter library, so its questions carry the **same keys** as the HQ's. A check-in asked 90 days
after discharge therefore opens with the patient's **pre-operative answers already filled in**;
the patient can send them unchanged, and S59 will then score a "recovery" result that is really the
pre-op one. `prefill.Fill` matches by key within one trust (`prefill.go:97`, `library` nil), so the
match is by construction, not by chance. Carrying answers forward is right for an HQ's history
(S25) and wrong for a measure of how the patient is now, which is the whole point of PRM-03.

The licensed instruments escape today only by luck: `eq5d_*` and the Oxford keys don't collide with
library keys, and the wording doesn't match either. Check-in follow-ups are built (`followupVersion`,
`PublishedCheckInVersion`) but were never tested, in either round.

**Suggested fix,** test-first: gate both call sites on `deref(f.PromsAt) == proms.Baseline`, and add
a case where an episode's HQ and its after-discharge form share a key and the form opens empty. If
Rahul would rather a check-in *were* pre-filled, that needs his word and a note in `decisions.md`;
the requirements as written say it shouldn't be.

### 2. Discharging an episode whose follow-ups are stopped leaves forms nothing can ever finish

`apps/api/internal/httpapi/proms_followups.go:48` (`makeFollowups`)

`makeFollowups` never reads `episodes.proms_opted_out_at`. A discharge on an opted-out episode
creates `status = 'open'` follow-up forms and a job; the job's first run calls
`proms.Decide(…, optedOut = true, …)`, which returns no actions and a zero `next`
(`schedule.go:120`), so it finishes at once. The forms then sit `open` with `opened_at IS NULL` for
ever:

- `CountOpenFollowups` > 0, so **`ArchiveDue` blocks the auto-archive permanently** (`archive.go:53`);
- `in_worklist` needs `opened_at IS NOT NULL`, so they are **invisible** on the PROMs follow-up list;
- **Resume can't recover them**: `ReopenFollowups` matches `status = 'opted_out'` only, so `back == 0`
  and `scheduleFollowupJob` is never called (`proms_followups.go:263`).

**Reachable from the UI:** the patient stops the follow-ups from their home (allowed before they're
due — builder decision 11), staff undo the discharge (`dropFollowups` deletes `status = 'open'` only,
so the opted-out rows survive), staff change the procedure (`DeleteUnstartedPromsForms`, also
`status = 'open'` only), then staff discharge again — the new plan's lines are new keys, so fresh
`open` rows are made on a still-opted-out episode.

A milder version of the same gap is reachable with no procedure change: after an opt-out, undo and
re-discharge write the General notes line "PROMs follow-ups scheduled: 180 days after discharge"
when nothing was in fact scheduled, because `makeFollowups` appends to `made` whether or not
`AddFollowupForm`'s `ON CONFLICT … WHERE status = 'open' AND opened_at IS NULL` changed a row.

**Suggested fix,** test-first: in `makeFollowups`, either skip scheduling while the episode is
opted out (and say so in the note), or create the forms already `opted_out` with
`proms.ReasonPatientOptOut`/`ReasonStaffOptOut` so Resume can bring them back. Also count only the
rows actually written into `made`.

### 3. "You've asked us to stop these follow-up questionnaires" shows on a cancelled episode, and with PROMs off

`apps/api/internal/httpapi/accounts.go:494`

`PromsStopped: e.PromsOptedOutAt.Valid` has neither of the gates every sibling flag on the card has:
`PromsFollowUps` next to it carries `&& readOnly(e.Status) == ""`, and `getEpisode` applies
`e.PromsFollowUp = e.PromsFollowUp && promsOn` for the staff mark (the fix for test report 1's
exploring note 2). So a cancelled or archived episode, or one at a hospital with `feature.proms`
switched off, still draws the PROMs block on the patient's home with the "stopped" sentence and
nothing else. Cosmetic, but it's the same slip that note 2 was raised for.

### 4. A multi-set check-in reports "not started" when the patient started a later set

`apps/api/internal/httpapi/proms_forms.go:376`

`ListEpisodePromsForms` gives one row per Question Set; `homePromsOf` and `getEpisodeProms` keep the
first row per form, and `promsState` reads that row's `started`. A licensed instrument has one set,
so this never showed before — but S58's follow-ups can be a **trust's check-in**, which the plan
check explicitly allows a row per set for (`proms.sql:85`). A check-in part-filled from set 2 onwards
reads `not_started`: "Start" instead of "Continue" on the patient's home, and "Due" instead of
"Started" on the panel. No answers are lost. The same `started` also drives
`DeleteUnstartedFollowupForms`, so an undo would delete such a form with its answers — worth
checking in the same fix.

### 5. The "answer by" day can be a day out for a viewer away from the hospital

`apps/web/src/features/patient/followups.ts:69` and `promsWords.ts`'s `dayBefore`

Both subtract a day with `setUTCDate` and then format with `formatDay`, which uses the browser's
time zone. For a viewer in a zone behind the hospital's, "Please answer by …" and "open until …"
read one day early. Minor, and it's the shape the rest of the app already uses, so it may be left —
but it is the one place where the day is load-bearing for the patient.

---

## What was checked and found right

- **Scope:** every item in the brief is built, and nothing beyond it. The six answers are followed as
  written, including answer 7 (PB-741): `internal/proms/schedule.go` is anchor + offset + window and
  names no instrument; `Dates` and `Decide` take the anchor date, the days and the window as
  arguments, so a later anchor is a new `at` value and nothing in the schedule changes. The line
  shape is unchanged from S57, as answer 7 asked, and that is recorded in `build-notes.md`.
- **Tests first:** every new route has its five cases —
  `proms_followups_integration_test.go:686` (401, another trust 404, another hospital 404, PROMs off
  403), `:622`/`:646` (409 already stopped / not stopped), `:624` (400 on a blank reason) — plus the
  happy paths. "Wrong role" rightly doesn't apply: any clinician at the hospital may stop or start
  them, as with clearing a flag. 21 unit cases on `Decide`/`Dates`, unit tests on the archive rule,
  the worklists, the templates, `AllowedKey` and the three web modules.
- **Tenant isolation:** `PublishedCheckInVersion` is scoped by `org_id` and `hospital_id`; every
  other new query is keyed by an episode id the handler has already placed with `loadEpisode` or
  `loadPatientForm`. `staffOptOutProms` goes through `hosp(…)`, and `patientOptOutProms` through
  `loadPatientForm`'s `ownedBy`. Checked in the browser: Val (Hospital A2) opening the A1 episode gets
  "You don't have access to this hospital", with no patient name and nothing about PROMs.
- **Nothing hardcoded for the UK:** the A-20 grep finds nothing new; `Dates` takes the hospital's
  zone, and `s.location` now falls back to the deployment's zone for an empty name as well as a
  missing one.
- **Security:** no secrets in the diff; the four new templates have no placeholder for the procedure
  or the instrument, so a message cannot name either; `{{link}}` is the sign-in page; no answers or
  identifiers are logged (`jobs: PROMs follow-up for episode <id>: …` is ids only); the patient
  router gains one route under `/api/p`; both new staff routes are `audited`
  (`proms.opt_out`, `proms.resume`), and the patient's is `link.proms_opt_out`.
- **Migration 00048** is careful: the CHECKs keep a non-follow-up form to `open`/`submitted` with no
  dates, make `closed_reason` exist exactly with the three end statuses, and refuse a reminder or a
  "told" stamp before an open. `ON CONFLICT` matches 00047's partial unique index, and the Down
  restores the old `in_worklist`. No other code writes `episode_forms.due_at`, so the new constraint
  can't bite an HQ or an assessment.
- **Docs:** `docs/plans/README.md`, `docs/plans/c9-documents-proms.md` (Status and the differences),
  `docs/sessions/README.md`, `docs/decisions.md`, `docs/pending.md`, `docs/saas-requirements.md` §5.2
  and `CLAUDE.md` are all updated. `go test ./internal/repocheck` passes.

## Test results

```
make lint              clean (go vet with the integration tag + tsc --noEmit)
make test              Go: ok (every package); web 519, clinical 728, routes 31, CDK, conductor 40
make test-integration  ok (every package, including the 10 follow-up tests)
```

`make e2e` wasn't run: nothing in `e2e/` changed and J15 doesn't touch follow-ups, as the build
notes say.

**Browser spot-checks** (local `make dev`, Chrome, episode `5461d7b0` at Hospital A1):

- the PROMs card shows the baselines, then an **After discharge** group with
  "180 days after discharge", "Asked 4 Jun 2027, reminded 11 Jun 2027, open until 1 Jul 2027",
  **COMPLETED** with the EQ-5D-5L result and **REMINDED** with "Fill in for the patient";
- the blue **PROMs follow-up** badge is on the episode, and the **PROMs follow-up** worklist tab
  shows **2** with exactly those two episodes — count and list agree;
- Val Clinician (Hospital A2) is refused at Hospital A1, leaking nothing;
- the panel and the patient sign-in page read cleanly at 500 px wide.

A General notes list can show the job's lines **above** a later real-time line, because the notes are
ordered by their dated time and a QA "run as of" dates them in the future. Checked against
`episode_events.seq`: the real order is right and nothing was sent after the account closed. This is
the tester's exploring note 3, and it's inherent to the QA clock — no defect.

## Hand checks for Rahul

1. **Phone size 390×844** for the patient's follow-up rows, the "Not answered" line and the Stop
   confirmation (T-08 step 2, T-10, T-11). Neither the tester's Chrome nor mine would take a resize —
   the viewport ignored every `resize_window`. Checked at 500 px with nothing cut off or overflowing;
   the 390 px layout wants one look by hand.
2. **The four new templates read as a patient** (`templates.promsDueSms/Email`,
   `templates.promsReminderSms/Email`) on the Settings page, and the reminder's "a few short
   questions are still waiting for you" before go-live.
3. **A real text and a real email** — everything is captured locally.
4. **Decision, if you disagree with finding 1:** should a trust's recovery check-in be pre-filled
   from the pre-operative HQ? The requirements say no; if you want it, it needs recording.

## State left behind

Trust A's settings were empty when I started (the run had reseeded), so I switched PROMs and the
three instruments on in the database for the spot-checks and **set them back to `{}`** afterwards.
The test plan's Setup tells the next tester to switch them on. Nothing else was changed; no episode,
form or message was written.

## Suggested commits (once the fixes are in and retested)

The build notes' thirteen suggested commits are sound; fold 9–13 into 1–8 as they say, and add:

14. `S58: a follow-up after discharge isn't pre-filled from the HQ` — `httpapi/patient.go`,
    `httpapi/prefill.go`, with a key-collision case.
15. `S58: a discharge doesn't schedule follow-ups the patient has stopped` —
    `httpapi/proms_followups.go` + its test.
16. `S58: the home's PROMs block follows the episode's state and PROMs` — `httpapi/accounts.go`
    + its test.
17. `S58: a multi-set check-in's started state` — `httpapi/proms_forms.go` + its test.

**Not part of S58:** `tools/conductor/conductor.py` (the monotonic clock, so a sleeping Mac isn't a
stall) is an unrelated conductor fix and belongs in its own `tools:` commit. Leave
`docs/sessions/run-state.md` out of every commit.

## For the builder

Verification found problems: read `docs/sessions/S58-proms-followups/verify.md`, fix them
test-first, then ask for a retest.
