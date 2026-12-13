# S58 build notes: PROMs follow-ups after discharge

**Brief:** [brief.md](brief.md). **Answers:** [answers.md](answers.md) (every recommended option, plus
answer 7, PB-741: "PROMs now, timeline-ready").

## Step list

1. ✅ The schedule, a pure Go function (`internal/proms/schedule.go`), test-first.
2. ✅ Migration 00048: the form statuses and follow-up columns, the episode's opt-out, the job kind,
   the message kind, the worklist.
3. ✅ Queries (`db/queries/proms.sql`, `jobs.sql`, `episodes.sql`, `accounts.sql`) + `make sqlc`.
4. ✅ Settings: the four new templates (question 3).
5. ✅ `invite.SendPromsFollowUp`: the due and reminder messages.
6. ✅ Discharge and its undo make and move the follow-up forms and the job (question 2).
7. ✅ The jobs runner: the `proms_followup` job kind.
8. ✅ Auto-archive waits for the last follow-up (question 1).
9. ✅ The opt-out routes, patient and staff, with resume (question 4).
10. ✅ The patient's home and form access (a follow-up opens on its due day).
11. ✅ Staff: the PROMs panel's time points and states, the "PROMs follow-up" mark, the worklist.
12. ✅ The web app: the panel, the patient's home, the opt-out, the "Not told" line.
13. ✅ Docs: CLAUDE.md, decisions.md, saas-requirements §5.2; the test plan. The plan's Status, the
    C9 row, the session row and pending.md were set at Finish (6 Dec), after test report 2.

## What was built, in one pass

### The schedule (pure Go, `internal/proms/schedule.go`)

Written over **anchor + offset + window**, as answer 7 asks, and it knows nothing about PROMs:

- `Dates(anchor, days, window, zone)` → the local start of the due day at the place and the local
  start of the day the window closes. Working in **local days**, not hours, keeps a due day on its
  date across a clock change (A-20: the hospital's zone, else the deployment's).
- `Decide(followups, optedOut, now)` → the actions (`Open`, `Reminded`, `Send`, `Miss`) and when to
  look again (zero: nothing left). Opening late, past the reminder day too, counts the reminder as
  dealt with, so the patient gets **one** message, not two.
- `FollowupLines(lines)` → the plan's lines a discharge opens, earliest first.
- The form statuses (`FormOpen`…`FormClosed`) and the closed reasons in words (`ReasonMissed`…).

`Decide` is pure, so the job just carries it out. 21 unit cases, written before the code.

### Migration 00048

`episode_forms` grows `closed_reason`, `opened_at`, `reminded_at`, `told_at`; `status` grows
`missed`, `opted_out` and `closed`. CHECK constraints keep the rest honest: only a follow-up may
hold any of them; a follow-up always has `due_at` and `closes_at` with `closes_at > due_at`; a
`closed_reason` exists exactly when the status is one of the three; the reminder and the "told"
stamp need the form to have been opened. `episodes` grows the opt-out (`proms_opted_out_at`, `_by`,
`_reason`), `jobs` the kind `proms_followup` (one open row per episode), `episode_messages` the
kind `proms`, and `in_worklist` the `proms_followup` list.

### Discharge, undo, cancel, archive, account closed

All inside the move's own transaction (`httpapi/proms_followups.go`, called from
`statuses.go`'s `followupsOnStatusChange`):

- **Discharge** → `makeFollowups`: the episode's plan lines after discharge that `proms.Allowed`
  says the hospital may use **today**, each on its published questionnaire (an instrument's
  platform version, or the trust's check-in's newest published one), with `Dates`' due and closing
  moments; then the episode's follow-up job, due at the earliest one.
- **Undo from Discharged** → `dropFollowups`: the ones nobody has started go; the job ends if
  nothing is left open. Discharging again moves those that haven't opened (`AddFollowupForm`'s
  `ON CONFLICT … DO UPDATE … WHERE status = 'open' AND opened_at IS NULL`).
- **Cancel / Archive** → `closeFollowups` with "the episode was cancelled/archived"; the existing
  `FinishEpisodeJobs` stops the job. Un-archive does nothing, so they stay closed (question 6).
- **The account closing** → `CloseRecordsFollowupForms` (a new query in `accounts.sql`) plus the
  broadened `FinishRecordsFollowups`, with a General notes line per episode.

### The job (`internal/jobs/proms.go`)

Kind `proms_followup`, one per episode, in the same shape as the HQ's reminders: each step is taken
on the form's own row **before** its message is sent, so nothing goes twice if two runners decide
together; a message that fails is noted in the General notes and never retried. `told_at` records
that a message reached the patient — without it the panel says **Not told** (question 5).

The summary gained `promsDue`, `promsReminders`, `promsMissed` and `promsClosed`, which show on
`/qa/jobs`.

### The routes

- `POST /api/p/episodes/{eid}/proms/opt-out` (audited `link.proms_opt_out`), no reason.
- `POST …/episodes/{eid}/proms/opt-out` and `…/proms/resume` (audited `proms.opt_out`,
  `proms.resume`), a reason required on both.

### The web app (TypeScript Rahul may want to read)

Two **pure** modules with Vitest tests, both written test-first; the components only call them.

- `apps/web/src/features/patient/followups.ts` — the patient's wording:
  `afterOperationWords(180)` → "6 months after your operation" (whole years, else whole months of
  30 days as the plan counts them, else whole weeks, else days); `followupTitle` heads the group;
  `followupNote` gives "Please answer by <the day before the window closes>", or why it's over.
- `apps/web/src/features/episodes/promsWords.ts` — the panel's wording: `followupStateText`
  (Not due → Not told / Reminded / Started / Due → Completed / Missed / Opted out / Closed),
  `followupDatesText` ("Asked 9 July, reminded 16 July, open until 5 August") and `followupColor`.

The components changed: `PromsPanel.tsx` (an **After discharge** group, and the **Stop / Start
again** form with its reason), `PatientHome.tsx` (`HomeProms` lists the follow-ups above the
baselines, and `StopFollowUps` is the patient's confirmation), `EpisodePage.tsx` (the blue **PROMs
follow-up** badge).

## Decided by the builder (automatic mode)

1. **"Not told" is the badge, not an extra line.** For an open follow-up the panel's badge is, in
   order: **Not told** (no message reached the patient), **Reminded**, **Started**, **Due**. "Not
   told" comes first because it's the one that needs a phone call; the dates line still says when
   the patient was asked.
2. **A window that closes while the hospital may not ask for the instrument is Closed, not
   Missed** (PRM-08: the opt-in was turned off after discharge). It isn't the patient's miss.
   Until the window closes the form simply waits, in case the opt-in comes back — nothing is sent
   and nothing is opened.
3. **The PROMs follow-up worklist is shown only where PROMs are on** (`episode.Worklists(soonDays,
   promsOn)`), so a hospital that doesn't use PROMs has no empty tab. `IsWorklist` still accepts
   the key, so asking for the list elsewhere gives an empty list rather than a refusal.
4. **The opt-out routes don't take the episode's revision.** They're one switch each, guarded by a
   409 when the follow-ups are already stopped (or already running), so a stale page can't do
   anything surprising. Flags' Clear takes a revision because it changes a list the page shows;
   this doesn't.
5. **Closed reasons are stored as words a patient could read** (`internal/proms`'s `Reason…`
   constants), not as keys. Both sides show them, and the patient's home turns the three states
   into its own sentences anyway.
6. **A follow-up that hasn't opened, or has ended, is a 403 with `code: "promsClosed"`** on the
   patient's and staff's form routes, with a plain sentence ("This questionnaire isn't open yet.
   You'll be asked for it when it's due."). The patient's page already shows a 403's message with
   the way back to their home.
7. **The line shape is unchanged** (answer 7 asked for this to be recorded): a plan line is still
   S57's `proms.Line` — `instrument` or `checkIn`, `at`, `days`, `window`. S58 added no field. A
   later anchor becomes a new `at` value, and a later kind a new field beside `instrument`; neither
   `Dates` nor `Decide` would change, because both take the days, the window and the anchor date as
   arguments. The only PROMs-specific thing in the schedule file is the form-status constants.
8. **`proms.AllowedKey`** was added because a follow-up may be a check-in, whose stored key is
   `checkin:<id>`; `proms.Allowed` only knows instrument ids and the bare word `checkin`. Every
   place that checked a stored `episode_forms.proms` now uses `AllowedKey`.
9. **The HQ's PROMs paths now filter on `proms_at = 'baseline'`** (`askedWithHq`), so a follow-up
   can never be drawn inside an HQ or sent by the HQ's Send, whatever the episode's state.

## Differences from the plan and the brief

- **No end-to-end step for the timing.** The brief allows it ("only if it's stable"), and plan C9
  says journeys don't time-travel. `make e2e`'s J15 is unchanged. The timing is covered by the
  `Decide` unit cases and by API → database tests that move the clock through
  `POST /api/qa/jobs/run`.
- **Auto-archive needs the *next* run after the last follow-up ends.** In one run the hospitals'
  auto-archives are claimed first (S22 test report 1, F-2: they must decide before a reminder in
  the same run makes an idle episode look active), so the run that marks the last follow-up Missed
  looked at the episode while it was still open. In real operation the window closes at local
  midnight and the auto-archive runs at 02:00, the same night, so nothing is lost; the integration
  test and test-plan case T-16 both say two runs.
- **A failed message isn't sent again.** The brief says "A failed send is retried with the existing
  backoff and recorded". What's built: the *job* fails and retries with the existing backoff when
  something other than a message fails (the database, the settings), and every message is
  **recorded** in `episode_messages`, so a failed one appears in the episode's undelivered list
  (`undelivered.ts`, kind `proms`) and in the General notes. The **message itself** isn't re-sent,
  for the same reason the HQ's reminders aren't (S16): the step is taken on the form's row before
  the send, so nothing can go twice, and answer 5 gives the fallback — the form still opens, the
  episode says **Not told** and sits on the PROMs follow-up worklist so staff can ring. If Rahul
  wants a real resend, it should be a button for staff, as Resend invite is, not an automatic retry.
- **"Wrong role" doesn't apply to the opt-out routes.** Any clinician at the hospital may stop or
  start an episode's follow-ups, as with clearing a flag, so the five cases are: happy path, no
  sign-in (401), another trust (404), another hospital (404) and invalid input (400, the missing
  reason), plus PROMs switched off (403).

## Hand checks for Rahul

- **A real text and a real email.** Everything is captured locally; the wording of the four new
  templates (`templates.promsDueSms/Email`, `templates.promsReminderSms/Email`) should be read
  once as a patient would read it, on the Settings page.
- **The reminder's wording** says "a few short questions are still waiting for you" without naming
  the operation. Worth a clinician's eye before go-live.

## Automated tests

New, written test-first:

- `apps/api/internal/proms/schedule_test.go` — `Dates` (6 cases, including a clock change and the
  other side of the world), `Decide` (14 cases: each boundary day, the reminder once, nothing after
  Missed or an opt-out, two time points), a changed discharge date, `FollowupLines`.
- `apps/api/internal/proms/proms_test.go` — `AllowedKey`.
- `apps/api/internal/episode/archive_test.go` — auto-archive waits for an open follow-up.
- `apps/api/internal/episode/tasks_test.go` — the PROMs follow-up worklist, only with PROMs on.
- `apps/api/internal/settings/settings_test.go` — the four templates.
- `apps/api/internal/httpapi/proms_followups_integration_test.go` — 9 tests, 25 sub-cases:
  discharge schedules them; undo removes them; a later date moves them; only the lines the hospital
  may use that day; the job's due day, reminder and Missed; "Not told"; the hospital opting out;
  auto-archive waiting; the opt-out (patient and staff, resume, the five cases); the patient's home;
  the panel; the account closing.
- `apps/web/src/features/patient/followups.test.ts` and
  `apps/web/src/features/episodes/promsWords.test.ts` — the wording.
- `apps/web/src/features/episodes/undelivered.test.ts` — a failed follow-up message's line, shown
  with the status messages on the episode page.

### Results

```
make lint              go vet (integration tag) + tsc: clean
make test              Go: ok (every package); web 513 tests, clinical 728, CDK 148, conductor 40
make test-integration  ok (every package, including the 9 new tests)
```

`make e2e` wasn't run: nothing in `e2e/` changed, and J15 doesn't touch follow-ups.

## Suggested commits

1. `S58: the follow-up schedule and migration 00048` — `internal/proms/schedule.go` + its tests,
   `internal/proms/proms.go`'s `AllowedKey` + test, migration 00048, the queries and `make sqlc`.
2. `S58: the follow-up messages and the four templates` — `internal/invite`, `internal/settings` +
   its test.
3. `S58: discharge schedules the follow-ups; its undo removes them` —
   `httpapi/proms_followups.go`, `statuses.go`, `accounts.go`, and the discharge half of the
   integration test.
4. `S58: the follow-up job` — `internal/jobs/proms.go`, `jobs.go`, and the job half of the
   integration test.
5. `S58: auto-archive waits for the last follow-up` — `internal/episode/archive.go` + its test,
   `jobs.go`, `TestAutoArchiveWaitsForTheFollowups`.
6. `S58: the opt-out, the worklist and the panel` — the routes, `episode/tasks.go`,
   `httpapi/worklists.go`, `proms_forms.go`, `accounts.go`'s home, and the rest of the tests.
7. `S58: the web app's follow-ups` — `apps/web` (`followups.ts`, `promsWords.ts`, `PromsPanel.tsx`,
   `PatientHome.tsx`, `EpisodePage.tsx`, `types.ts`) + their tests.
8. `S58: docs` — CLAUDE.md, decisions.md, saas-requirements, the plan and session tables, this
   file and the test plan.

## Fixes after test report 1 (6 Dec)

[test-report-1.md](test-report-1.md): 24 passed, 2 failed. Both failures and five of the nine
"found while exploring" notes are fixed, each test-first.

### F-1 (major) — a follow-up asked for with its window almost over

**What the report says:** the run after the window closed "opened and reminded" the follow-ups.
**What the rows actually show** (the episode is still in the local database):

```
due_at 2027-06-03 23:00+00   closes_at 2027-07-01 23:00+00
opened_at 2027-07-01 21:30+00  reminded_at 2027-07-01 21:30+00
```

So the run was **90 minutes before** the window closed, not after it: `Decide` does check
`now >= closes_at` first, and the window had not quite closed. The defect is real all the same, and
worse than a wording slip: a job whose first look comes very late (a stopped runner, a long outage,
a QA clock jumped forward) **asks the patient for a questionnaire that shuts before they could
answer it**, and the episode then waits for the next run to be archived.

**The fix** (`internal/proms/schedule.go`, `tooLateToAsk`): a follow-up that has never been opened
is **Missed, not asked for, once less than a day of its window is left**. A window of a day or less
is never "too late" — it is meant to be answered on its one day — so a `window: 1` line still
opens. Such a form's reason is the new `proms.ReasonNotAsked`, "the window closed before the
patient could be asked", so staff can see nobody was ever asked (they may want to ring), rather
than the misleading "without an answer". The job picks the reason from the row (`doFollowup`):
opened → `ReasonMissed`, never opened → `ReasonNotAsked`.

Tests: three `Decide` cases (a day before it closes it still opens; less than a day left and never
asked → Missed; a one-day window still opens) and
`TestFollowupNotAskedWhenTheWindowIsAlmostOver` (the quick plan's day 9 of a day 7–10 window:
both Missed, never opened, nothing sent, the job finished, the General notes line).

### F-2 (minor) — "(open for 0 days)"

The panel's row called `lineTimeWords` with no window, and that prints "(open for 0 days)". A form
doesn't carry its plan line's window, and the row's second line already gives the exact days, so
the row now uses **`formTimeWords`** (`promsWords.ts`): "before the operation" /
"180 days after discharge", with no window. Tested.

### The five notes from "found while exploring"

1. **The panels didn't refresh.** The episode page now reads the PROMs card again after a status
   change (`StatusControl`'s `onChanged`, as a procedure change already did), and the opt-out
   reloads the episode as well as the card (`PromsPanel`'s new `onChanged`), so the General notes
   lines appear at once.
2. **The blue PROMs follow-up badge with PROMs off.** The mark is a PROMs thing, so the episode GET
   now sends `promsFollowUp` only while PROMs are on there (`episodes.go`, one line, beside
   `promsOn`), as the worklist and the panel already did.
   Test: `TestFollowupMarkGoesWithPromsOff`.
3. **"Stop these follow-up questionnaires" with nothing to stop.** The home's `has_follow_ups` now
   means **an open follow-up** (`accounts.sql`), and the panel asks `waitingFollowUps` (not due,
   asked for or started). A **not due** follow-up still offers it: stopping them before being asked
   is the patient's own choice, and the episode's opt-out closes those forms. Once they're all
   over, nothing is offered. The "You've asked us to stop…" line survives (the home shows the
   block on `promsFollowUps || promsStopped`). Tests: the home's integration case and
   `waitingFollowUps`.
4. **Two identical automatic notes.** The reminder's line now names the questionnaire
   ("EQ-5D-5L (180 days after discharge): the follow-up reminder was sent…"), and the account
   closing writes **one line per episode with the count**, not one per form
   (`accounts.go`, `followupNote`). Tests: the reminder test and the account-closing test (which
   now also counts the lines).
5. **`/qa/jobs` didn't show the PROMs counts.** The run's words are now the pure
   `runWords(summary, when)` (`qa/jobsTime.ts`), which adds "2 PROMs follow-ups asked for, 1
   missed" and so on when a run did that work. Tested.

Notes 6 and 9 confirm the intended behaviour. Note 7 (a staff-filled HQ leaves the patient with no
account, so the follow-up message's sign-in route has nothing to send) is a **gap for the plan**,
not an S58 bug: it belongs with C9's follow-up work or an invite for a staff-filled episode;
recorded here and in decisions.md. Note 8 (two different refusal wordings) leaks nothing either
way and is out of this session's scope.

### The test plan's own problems

The report's three setup problems were the plan's fault, and are corrected in
[test-plan.md](test-plan.md) (noted at the top): the Setup now says to switch PROMs and the three
instruments on first (the seed leaves every trust with no settings, by design), "Getting an episode
to Discharged" goes through **Fill in for the patient → Send**, and the admission date is at least
7 days back for T-03. The plan also gained a **What changed since report 1** section (RT-1…RT-7).

**Not changed: the seed.** It could switch PROMs on for Trust A, but PROMs instruments are opt-in
per trust and hospital because of their **licences** (EQ-5D-5L, the Oxford scores), and the seed
deliberately leaves settings empty. Turning licensed instruments on for everyone by default is
Rahul's call, not the builder's; the test plan says how to switch them on instead.

### Decided by the builder (automatic mode), round 2

10. **"Less than a day left" is the line for not asking at all.** It needs no zone (it's a
    duration, not a calendar day), keeps a one-day window working, and is the smallest rule that
    makes "the patient was asked for something they could answer" true. A different rule (say,
    never opening after the reminder day) would also stop the legitimate late opens that answer 2
    asks for ("opening late sends one message, not two").
11. **A follow-up not yet due still offers the patient "Stop these follow-up questionnaires".**
    They can decline before being pestered; the card lists nothing, but the button is the only way
    to say no in advance.

### Results after the fixes

```
make lint              go vet (integration tag) + tsc: clean
make test              Go: ok (every package); web 519 tests, clinical 728, CDK 148, conductor 40
make test-integration  ok (every package; 10 follow-up tests, including the two new ones)
```

`make e2e` wasn't run: nothing in `e2e/` changed.

### Suggested commits (round 2)

9. `S58: don't ask for a follow-up whose window is almost over` — `internal/proms/schedule.go` +
   its cases, `internal/jobs/proms.go`, `proms_followups_integration_test.go`.
10. `S58: name the follow-up in every automatic note` — `internal/jobs/proms.go`,
    `internal/httpapi/accounts.go` + its test.
11. `S58: the PROMs follow-up mark and the offer to stop follow PROMs` —
    `internal/httpapi/episodes.go`, `db/queries/accounts.sql` + `make sqlc`, the two tests.
12. `S58: the panel's words, its refresh and the jobs page's counts` — `apps/web`
    (`promsWords.ts`, `PromsPanel.tsx`, `EpisodePage.tsx`, `PatientHome.tsx`, `qa/jobsTime.ts`,
    `qa/ScheduledJobs.tsx`) + their tests.
13. `S58: docs` — the test plan's corrections and this file (fold into commit 8).

## Hand checks for Rahul (round 2)

- **Phone size 390×844** for T-08, T-10 and T-11: Chrome wouldn't go below about 500 px for the
  tester, so the patient's follow-up rows, the "Not answered" line and the Stop confirmation still
  want one look at phone width.

## Test report 2 (6 Dec): all passed

[test-report-2.md](test-report-2.md): **27 passed, 0 failed, 1 blocked**. Every RT case (the two
failures and the five notes from report 1) passed, and so did the regression cases R-1–R-6. Nothing
to fix, so no code changed after it.

- **Blocked, not a failure:** phone size 390×844 (T-08 step 2, T-10, T-11). The tester's Chrome
  reported a successful resize but kept a 1512×805 viewport, in both rounds. The rows, the
  "Not answered" line and the Stop confirmation were checked at full width and nothing overflowed;
  the 390 px layout is in the hand checks below. No automated test can cover a layout at a width
  the tester's browser won't take; the wording itself is covered by
  `followups.test.ts` and `promsWords.test.ts`.
- **From exploring, nothing to fix:** a patient's home can show two PROMs blocks for one episode
  (the follow-ups and the never-started baselines, S57's intended behaviour) — recorded in
  [pending.md](../../pending.md) for S59; the "Completed" badge uses the real date while the rows
  use the jobs clock (correct); the demo HQ's pregnancy question (its own content); no console
  errors and no unexpected 4xx or 5xx anywhere.

### Tests re-run at Finish (6 Dec)

```
make lint              clean (go vet with the integration tag + tsc --noEmit)
make test              Go: ok (every package); web 519, clinical 728, routes 31, CDK, conductor 40
make test-integration  ok (every package, including the 10 follow-up tests)
```

`make e2e` wasn't run: nothing in `e2e/` changed, and J15 doesn't touch follow-ups.

## Hand checks for Rahul (all rounds)

1. **Phone size 390×844** — ~~a hand check~~ **cleared by test report 3**: the round-3 tester
   rendered the patient's home, the Stop confirmation and the stopped state in a real 390×844
   Chrome viewport with the repo's own Playwright (`e2e/.venv`), `scrollWidth == clientWidth == 390`
   and no console errors. Screenshots are in `~/Downloads/` (`S58-R3-phone-*.png`). Look at them if
   you'd like to confirm by eye; nothing is outstanding.
2. **The four new templates read as a patient** (`templates.promsDueSms/Email`,
   `templates.promsReminderSms/Email`) on the Settings page, and the reminder's wording ("a few
   short questions are still waiting for you") before go-live.
3. **A real text and a real email** — everything is captured locally.

## Status

**Tested again 6 Dec 2026: [test report 3](test-report-3.md), all passed (30 of 30, 0 blocked).**
Verification 1's five findings were all fixed before it (see "Fixes after verification 1" below),
and report 3 ran **VT-1…VT-5**, the cases they point back to, the regression set and the main happy
paths. **No code changed after report 3** — the only change it asked for was the test plan's VT-2
wording (below). The plan's Status, the C9 row in [docs/plans/README.md](../../plans/README.md), the
session row in [docs/sessions/README.md](../README.md), [decisions.md](../../decisions.md) and
[pending.md](../../pending.md) are updated. Nothing is committed. **Next: verification 2.**

## Fixes after verification 1 (6 Dec)

[verify.md](verify.md): **Needs fixes**, five findings. All five are fixed, each test-first, and
every automated test passes. No scope changed.

### 1 (worst) — a follow-up was pre-filled from the pre-operative HQ

S57's PRM-02 pre-fill ("a baseline takes this episode's HQ's answers") was gated on the form's
**kind** alone, so S58's follow-ups went through it too. With a licensed instrument nothing showed,
because `eq5d_*` and the Oxford keys can't collide with an HQ's; but a trust's **recovery check-in**
is built in the HQ editor from the same starter library, so its questions carry the **same keys**,
and a check-in asked 90 days after discharge would have opened already filled in with the
pre-operative answers. Build note 9 said this was meant to be impossible; the pre-fill path was the
one place `askedWithHq` wasn't applied.

**The fix:** both call sites now test `proms_at = 'baseline'` — `writeForm` (`httpapi/patient.go`)
and the set's own card (`httpapi/prefill.go` `patientPrefillChoice`). A follow-up opens empty,
whatever it shares with the HQ, for the patient and for staff filling it in.

**Test:** `TestFollowupIsNotPrefilledFromTheHq` — a new fixture (`apitest/testdata/checkin2.json`,
two patient Question Sets) is published **both** as the episode's HQ and as the trust's check-in, so
every key collides; the HQ has the patient's answers; the follow-up opens with no answers, no
`prefill` and **no answer row at all**, on the patient's route and on staff's.

### 2 — a discharge while the follow-ups were stopped left forms nothing could finish

`makeFollowups` never read `episodes.proms_opted_out_at`, so a discharge on a stopped episode made
`open` forms and a job that finished at once, leaving rows that were invisible (the worklist needs
`opened_at`), un-resumable (`ReopenFollowups` matches `opted_out`) and **blocked the auto-archive
for ever** (`ArchiveDue` waits for open follow-ups).

**The fix:** the forms are made **`opted_out`** with the stored reason (the patient's or staff's,
from `proms_opted_out_by`) and **no job**, so a resume brings back the ones whose window hasn't
closed, exactly as for an opt-out after the discharge. `AddFollowupForm` is now `:execrows` and only
a row it really wrote counts, so the General notes line can't claim a follow-up was scheduled when
nothing was; while they're stopped the line says so ("PROMs follow-ups made, but stopped, so nothing
will be asked for: 7 and 7 days after discharge").

**Tests:** `TestDischargeWhileTheFollowupsAreStopped` (made Opted out, no job, nothing sent on the
due day, and a resume brings them back with the job) and `TestTheDischargeNoteCountsOnlyWhatItWrote`
(stop → undo the discharge → discharge again: the stopped rows survive, nothing is counted and no
line claims a schedule).

### 3 — the home's PROMs block ignored the episode's state and PROMs

`PromsStopped` had neither of the gates its siblings have. One `promsHere` (the episode isn't
read-only **and** `proms.Allowed` at its hospital) now covers the list, the offer to stop and the
"stopped" line, as `getEpisode` does for the staff mark.

**Test:** `TestTheHomesPromsBlockFollowsTheEpisodeAndProms`.

### 4 — a multi-set check-in read "not started"

`ListEpisodePromsForms` gives a row per Question Set, and the panel and the home read the first
row's `started`. A licensed instrument has one set, so this never showed; a trust's check-in has as
many as it was built with. `formsStarted` now ORs the rows of one form, and `promsState` takes the
form's own value.

`DeleteUnstartedFollowupForms` and `DeleteUnstartedPromsForms` were **already right** (their
`NOT EXISTS` covers every set of the form), and the test proves it: an undo keeps a form whose
second set has answers.

**Test:** `TestMultiSetFollowupIsStartedByAnyOfItsSets`.

### 5 — the "answer by" day could be a day out for a viewer away from the hospital

A window closes at the hospital's **local midnight**, and both web modules turned that moment into
a day with `setUTCDate(-1)` and then formatted it in the **browser's** zone, so a patient in a zone
behind the hospital's read a day too early.

**The fix:** Go works the day out where it knows the zone and sends it as a date —
**`lastDay`** (YYYY-MM-DD) on the panel's forms and the home's PROMs (`lastAnswerDay`, from
`closes_at` in the hospital's zone; both queries now select `h.timezone`). The web app formats a
date, not a moment: the new `formatDayOf` in `lib/format.ts` (medium style, no time zone), and
`followupNote`/`followupDatesText` take it instead of doing date arithmetic. `closesAt` still comes
with the data but nothing computes a day from it any more.

**Tests:** `TestFollowupLastDayIsTheHospitalsDay` (the hospital moved to `Pacific/Auckland`, so the
closing moment's UTC date and its local date differ: both the panel and the home say the hospital's
day), plus the three web unit files (`followups.test.ts`, `promsWords.test.ts`, `format.test.ts`).

### Decided by the builder (automatic mode), round 3

12. **A discharge while the follow-ups are stopped makes the forms, Opted out** — rather than
    skipping them. Skipping would mean a patient who changed their mind after the discharge could
    never be asked at all (nothing makes the forms later), while an Opted out form is exactly what
    a resume knows how to bring back. The dates of such a form aren't moved by a later discharge
    (the `ON CONFLICT … DO UPDATE` still only moves an `open`, never-opened row), so nothing is
    silently rescheduled behind the opt-out.
13. **`lastDay` is a date, not a formatted string.** The deployment's date style still belongs to
    the browser (A-20: the locale comes from `GET /api/config`), so Go sends YYYY-MM-DD and the web
    app formats it. `formatDayOf` formats it in no time zone, so every reader sees the same day.
14. **Finding 5 was fixed rather than left.** The verifier said it might be left, being the shape
    the rest of the app uses; but this is the one day the patient is asked to act on, the fix
    removes two hand-rolled date subtractions, and it took one field.

### Results after the verification fixes

```
make lint              clean (go vet with the integration tag + tsc --noEmit)
make test              Go: ok (every package); web 520, clinical 728, routes 31, CDK 148, conductor 40
make test-integration  ok (every package, including the 15 follow-up tests)
```

`make e2e` wasn't run: nothing in `e2e/` changed, and J15 doesn't touch follow-ups.

### The test plan

[test-plan.md](test-plan.md) gained **VT-1…VT-5** (and a note at the top): the check-in whose keys
are the HQ's, a discharge while they're stopped, the home's block with PROMs off and on an archived
episode, a check-in started from its second set, and the last day to answer. VT-1 is the longest
case in the plan — it needs a check-in built in the editor — but it's the only way to see finding 1
in a browser, so it's worth the steps.

### Suggested commits (round 3)

14. `S58: a follow-up after discharge isn't pre-filled from the HQ` — `httpapi/patient.go`,
    `httpapi/prefill.go`, `apitest/testdata/checkin2.json`, the two new integration tests.
15. `S58: a discharge doesn't schedule follow-ups the patient has stopped` —
    `db/queries/proms.sql` + `make sqlc`, `httpapi/proms_followups.go`, `httpapi/statuses.go`, the
    two tests.
16. `S58: the home's PROMs block follows the episode's state and PROMs` — `httpapi/accounts.go` +
    its test.
17. `S58: a form is started from any of its Question Sets` — `httpapi/proms_forms.go` (folds into
    14's test).
18. `S58: the last day to answer is the hospital's own day` — `db/queries/{proms,accounts}.sql` +
    `make sqlc`, `httpapi/proms_forms.go`, `httpapi/accounts.go`, `apps/web` (`lib/format.ts`,
    `features/patient/followups.ts`, `features/episodes/promsWords.ts`, `PatientHome.tsx`,
    `PromsPanel.tsx`) + their tests.
19. `S58: docs` — `CLAUDE.md`, `docs/decisions.md`, this file and the test plan (fold into 8).

**Not part of S58** (the verifier's note, still true): `tools/conductor/conductor.py` belongs in its
own `tools:` commit, and `docs/sessions/run-state.md` in none.

### Hand checks for Rahul (round 3)

- **Phone size 390×844** was the one blocked case for two rounds (both testers' Chrome wouldn't
  narrow below about 500 px). **Test report 3 cleared it** with Playwright at a real 390×844
  viewport, so it is no longer a hand check.
- **If you disagree with finding 1:** a trust's recovery check-in now opens **empty**, never
  pre-filled from the pre-operative HQ. The requirements say that's right (PRM-03 measures how the
  patient is now), and it's recorded in [decisions.md](../../decisions.md) §2, 5 Dec. If you'd
  rather a check-in *were* pre-filled, say so and it's one line back the other way.

## Test report 3 (6 Dec): all passed

[test-report-3.md](test-report-3.md): **30 passed, 0 failed, 0 blocked.** All five verification
findings (**VT-1…VT-5**) pass, with the cases they point back to (T-11, T-12, T-20), the main happy
paths (T-01–T-07, T-13, T-19), every RT case and the regression set R-1–R-6. **No code changed
after it.**

- **Phone width 390×844, blocked in rounds 1 and 2, is cleared.** Claude in Chrome's `resize_window`
  reports success while the viewport stays about 1512 px, so the tester rendered the same pages in a
  real 390×844 Chrome viewport with the repo's own Playwright (`e2e/.venv`), driving the live app
  through the ordinary patient sign-in: `document.scrollWidth == clientWidth == 390` on the home
  with a follow-up waiting, on the Stop confirmation and on the stopped state, with no console
  errors. Recorded as a gotcha in [decisions.md](../../decisions.md) §4 so the next tester doesn't
  hand the case back.
- **One change asked for, in the test plan, not the code: VT-2's first steps.** They said to press
  **Stop the follow-up questionnaires** on an episode at **Admitted**, but that button is offered
  only while a follow-up is waiting (RT-5, builder's decision 11), so it isn't on the card before
  the discharge — the intended rule, not a defect. VT-2 now takes the reachable route the tester
  used: **discharge → stop (with a reason) → undo the discharge → discharge again**, which proves
  the same finding (the row stays Opted out, no badge, not on the worklist, no second "scheduled"
  note), then the jobs run and **Start again**. A note at the top of the plan says so.
- **T-19 is a partial pass, not a failure:** its steps 3 and 4 (the back button from an open
  follow-up and from a worklist episode) weren't re-run, because by the end of the round every
  follow-up was Missed, Opted out or Archived. Both passed unchanged in round 2.
- **From exploring, nothing to fix:** a bogus follow-up id gives a clean 404 ("Questionnaire not
  found"); another hospital's id in the URL leaks nothing; the local Default HQ picker now holds
  about 7,400 options from accumulated `E2E …` questionnaires (already in
  [pending.md](../../pending.md), §3 and S19's items — local test-data build-up, not an S58 defect);
  `/qa/messages` timestamps are real time while the General notes use the jobs clock (both correct);
  the demo HQ's pregnancy question is its own content. No console errors, and every `/api/` request
  200/204 but the two deliberate 404s.

### Tests re-run after report 3 (6 Dec)

```
make lint              clean (go vet with the integration tag + tsc --noEmit)
make test              Go: ok (every package); web 520, clinical 728, routes 31, CDK 148, conductor 40
make test-integration  ok (every package, including the 15 follow-up tests)
```

`make e2e` wasn't run: nothing in `e2e/` changed since the last green run, and J15 doesn't touch
follow-ups.

### Suggested commits (round 3, final)

Commits 1–18 as listed above, then:

20. `S58: docs` — the test plan's VT-2 correction, this file, `docs/decisions.md`,
    `docs/plans/c9-documents-proms.md`, `docs/plans/README.md`, `docs/sessions/README.md`
    (folds into commit 8 / 19: one docs commit for the session).

**Still not part of S58:** `tools/conductor/conductor.py` belongs in its own `tools:` commit, and
`docs/sessions/run-state.md` in none.

### Hand checks for Rahul (final)

1. **None outstanding.** Phone width is covered by the round-3 screenshots (`~/Downloads/`,
   `S58-R3-phone-*.png`) — eyeball them if you like.
2. **Before go-live, not for this session:** the four new templates' wording as a patient
   (`templates.promsDueSms/Email`, `templates.promsReminderSms/Email`), and one real text and one
   real email (everything is captured locally).

## Fixes after verification 2 (6 Dec)

[verify.md](verify.md)'s three findings, each test-first. Verification 2 confirmed verification 1's
five fixes, so nothing there was touched.

### 1 (worst) — two follow-ups due the same day sent the same text and email twice

`promsFollowup` called `sendFollowup` **per form**, and the message takes only the episode and the
reminder flag, because answer 3 forbids the templates from naming the procedure or the instrument.
So two forms at one time point produced two messages that were identical byte for byte — the
seed's own Trust A hip and knee plan, so the default rather than an edge case. PRM-03 reads "the
patient gets **an** SMS and email", and the brief's own patient wording is one line for the group.

**Test first:** `TestFollowupMessagesAreOncePerRun` (a procedure with EQ-5D-5L **and** the Oxford
Hip Score at 30 days, window 28) asserts **one text and one email** on the due day and again on the
reminder day, both forms `told`, and one General notes send line naming both. `TestFollowupJob`'s
due-day case went from "want 4" to "want 2", with the new note lines. Red, then green.

**Fix** (`internal/jobs/proms.go`): `doFollowup` now returns the `step` it took (`stepOpened`,
`stepReminded`, `stepNone`) and writes only the form's own note ("EQ-5D-5L (30 days after
discharge) opened."). `promsFollowup` collects the forms per step and then calls `sendFollowup`
**once** for the due ones and **once** for the reminded ones. `sendFollowup` takes a slice: it
names every follow-up it covers in the General notes ("The follow-up message for EQ-5D-5L (30 days
after discharge) and Oxford Hip Score (30 days after discharge) was sent by text message and
email.", `namesOf`) and stamps `told_at` on **all** of them when the message went, so "Not told"
(answer 5) still means nobody was told. The per-form steps (`OpenFollowupForm`,
`RemindFollowupForm`) are untouched, so two runners still can't ask twice, and the summary counters
still count forms. Same shape as S51's "file shared" message, which is also once per episode.

A run that both opens one follow-up and reminds another sends two messages — but they are the two
different templates, not the same one twice.

### 2 — a follow-up could be answered after its window closed

`followupOpen` checked the status and `opened_at` but never `closes_at`, and `SubmitPromsForm`
matched `status = 'open'` alone. Between the hospital's local midnight and the job's next run (a
backoff of up to 6 hours, a stopped runner, an outage — locally, for ever until a tester presses
**Run as of**) a late answer was stored as a normal in-window one, and `MissFollowupForm` no longer
matched it. PRM-03's window is what makes a "6-month" score a 6-month score, and S59 will report on
these as if it held.

**Test first:** `TestFollowupCantBeAnsweredAfterItsWindowCloses` opens a follow-up, moves its
`due_at`/`closes_at` into the past (the form still `open`, as the job hasn't looked), then asserts
the patient's GET, the answers PUT and Send are all **403 "The time for answering this
questionnaire has passed."**, staff's Fill in for the patient likewise, no answer row written, and
the form still `open` for the job to mark Missed.

**Fix:** `GetEpisodeForm` now selects `f.closes_at AS form_closes_at`; `followupOpen` takes the
clock and refuses an open follow-up at or past `closes_at`, in a Missed one's words (nothing new
for the patient to learn); `SubmitPromsForm` adds `AND (closes_at IS NULL OR closes_at > now())`, a
baseline having no window. Nothing marks the form itself — the job still decides Missed, so the
reason and the notes are unchanged.

### 3 — the home offered "Stop these follow-up questionnaires" with nothing above it

`has_follow_ups` is true as soon as an `open` follow-up row exists, including one not yet due, while
the home lists only the ones the hospital has asked for. From the discharge until the first due day
(180 days on the seeded plan) the card drew the lone Stop button.

**Test first:** `comingNote` in `apps/web/src/features/patient/followups.test.ts` — the sentence
while a follow-up is waiting and none is listed (a baseline-only list counts as none), "" once one
is listed or nothing is waiting.

**Fix:** `followups.ts` gains the pure `comingNote(proms, followUps)`; `HomeProms` draws it (with
the "Questions about how you are" heading when the card has nothing else) just above
`StopFollowUps`. The button still shows that early, because it's the only way to say no in advance
(builder's decision 11).

### Decided by the builder (automatic mode), round 4

12. **One message per time point, not per questionnaire** (the verifier's hand check 2). The
    requirement (PRM-03: "**an** SMS and email"), the brief's patient wording and S51's precedent
    all read one message, and the templates cannot say which questionnaire they mean, so a second
    identical message is only noise and SMS cost. If Rahul wants one per instrument, the templates
    need a placeholder for it first, which answer 3 rules out.
13. **A late answer is refused, not accepted** (the verifier's hand check 3). PRM-03 says the form
    is Missed when the window closes; accepting an answer after it would make a "6-month" score
    something else, and S59 reports on these windows. It is one condition either way, so it's cheap
    to reverse if Rahul disagrees.

### Results after the verification-2 fixes

```
make lint              clean (go vet with the integration tag + tsc --noEmit)
make test              Go: ok (every package); web 521, clinical 728, routes 31, CDK 148, conductor 41
make test-integration  ok (every package; the follow-up tests now 17)
```

`make e2e` wasn't run: nothing in `e2e/` changed, and J15 doesn't touch follow-ups.

### The test plan

Three new cases for the retest, VT-6…VT-8 (one per finding), at the end of the plan.

### Suggested commits (round 4)

Commits 1–18 as before, then:

21. `S58: one follow-up message a day, however many questionnaires are due` —
    `internal/jobs/proms.go`, with `TestFollowupMessagesAreOncePerRun` and `TestFollowupJob`'s
    counts.
22. `S58: a follow-up can't be answered after its window closes` — `db/queries/episodes.sql`,
    `db/queries/proms.sql`, `internal/db` (generated), `internal/httpapi/patient.go` + its test.
23. `S58: the home says what the follow-ups are before offering to stop them` —
    `apps/web/src/features/patient/followups.ts`, `PatientHome.tsx` + its test.
24. `S58: docs` — this file, `test-plan.md`, `docs/decisions.md`, `CLAUDE.md`,
    `docs/saas-requirements.md` (folds into the session's one docs commit).

**Still not part of S58:** `tools/conductor/conductor.py` belongs in its own `tools:` commit, and
`docs/sessions/run-state.md` in none.

## Test report 4 (7 Dec): all passed

[test report 4](test-report-4.md): **27 of 27, 0 failures, 0 blocked.** All three of verification
2's findings (VT-6, VT-7, VT-8) are confirmed fixed, along with the three cases they reworded
(T-04, T-06, RT-6), the whole regression set (R-1…R-6) and the main happy paths. The tester drove
a real Chromium through the repo's own Playwright, because Claude in Chrome never answered this
round — a hand check for Rahul below, about that browser, not about the app.

### The two wording faults from "found while exploring" (fixed 7 Dec, test-first)

1. **The patient's follow-up heading counted only the ones still waiting while listing them all.**
   After the patient sent one of two follow-ups due the same day, the home read "6 months after
   your operation: **1** short questionnaire" over **two** rows. `followupTitle` now picks the
   follow-ups out of the episode's questionnaires itself (`isFollowUp`), so the heading always
   counts exactly the rows under it, and `PatientHome` passes it the whole list rather than
   choosing which ones to count. A baseline, which heads itself below, is never counted. The dead
   `|| "Questions about how you are"` fallback went with it (the heading only draws when there is a
   follow-up). Test: `followups.test.ts` "heads every follow-up listed, the sent ones too, and
   never a baseline" — it fails on the old code.
2. **The PROMs card said how the baseline is asked on an episode with no baseline.** "Before the
   operation, asked with the HQ as its last sections." stood as a heading with nothing under it,
   directly above "After discharge", on a procedure whose plan is follow-ups only. The sentence is
   now the pure `baselineText(forms, withHq)` (`promsWords.ts`), "" when no form is a baseline, and
   the panel draws it only when it says something. Test: `promsWords.test.ts` "says how the
   baseline is asked, and nothing when there's no baseline" — also red first.

**Both are TypeScript Rahul may want to read:** two pure string functions and their two callers,
no behaviour outside the wording. `followupTitle(proms, words)` now filters; `baselineText` is new
and replaces an inline ternary in the JSX.

### The other five notes from "found while exploring"

Notes 3–7 need no code. Note 3 (a "Run as of" far in the future archives unrelated test episodes)
is auto-archive working as designed, and is now a line at the top of [test-plan.md](test-plan.md)
so the next tester sequences the short windows first. Note 4 (`/qa/messages` timestamps are real
time, not the jobs clock) is the third report to mention it and is already in
[pending.md](../../pending.md). Note 5 (the message filter matches older patients sharing a seeded
mobile) is local test-data build-up. Notes 6 (permissions and bad ids leak nothing) and 7 (the Stop
button's keyboard route and its empty-reason refusal) confirm the intended behaviour.

### Decided by the builder (automatic mode), round 5

14. **The heading counts the rows it heads, rather than dropping the count.** The tester offered
    either. Counting them is the smaller change, keeps the time point (which is the useful part for
    a patient reading several groups), and needs no new wording; the baseline group below already
    reads this way. Cheap to reverse if Rahul prefers "6 months after your operation" bare.

### Results after the report-4 fixes

```
make lint              clean (go vet with the integration tag + tsc --noEmit)
make test              Go: ok (every package); web 523, clinical 728, evaluate 31, CDK 148, conductor 41
make test-integration  ok (every package)
```

`make e2e` wasn't run: nothing in `e2e/` changed, and J15 doesn't touch the follow-up wording.

### The test plan

Two new cases for the next round, **VT-9** (the heading counts both rows) and **VT-10** (no
baseline sentence without a baseline), plus the note about sequencing the jobs clock.

### Suggested commits (round 5)

Commits 1–24 as before, then:

25. `S58: the patient's follow-up heading counts every questionnaire listed` —
    `apps/web/src/features/patient/followups.ts`, `PatientHome.tsx`, `followups.test.ts`.
26. `S58: the PROMs card names the baseline only when there is one` —
    `apps/web/src/features/episodes/promsWords.ts`, `PromsPanel.tsx`, `promsWords.test.ts`.
27. `S58: docs` — this file, `test-plan.md`, the plan Status, the C9 row, the session row (folds
    into the session's one docs commit).

**Still not part of S58:** `tools/conductor/conductor.py` belongs in its own `tools:` commit, and
`docs/sessions/run-state.md` in none.

### Hand checks for Rahul (round 5)

- **Claude in Chrome didn't answer the tester at all** (five timeouts while the extension reported
  two connected browsers). Nothing in the app needs checking because of it, but that Chrome window
  may have a modal or a wedged tab left open from the interrupted round-4 tester. Report 4's cases
  all ran in a real Chromium through `e2e/.venv`'s Playwright, including a true 390×844 viewport,
  with five screenshots in `~/Downloads/` (named in the report).
- Everything else from the earlier rounds' hand-check lists still stands as recorded above.

## Status (7 Dec)

**Tested 7 Dec 2026: [test report 4](test-report-4.md), all passed (27 of 27, 0 blocked).**
Verification 2's three findings were all fixed before it, and the two wording faults report 4 found
while exploring are fixed test-first, with VT-9 and VT-10 added to the test plan. The plan's Status,
the C9 row in [docs/plans/README.md](../../plans/README.md) and the session row in
[docs/sessions/README.md](../README.md) are updated. Nothing is committed. **Next: verification 3.**

## Verification 3 (7 Dec): three findings, all fixed test-first — round 6

[verify.md](verify.md), verification 3: **Needs fixes.** Verification 2's three findings were all
confirmed properly fixed, and test report 4 passed every case; three new findings stopped a
Verified verdict. Rahul answered the two that needed his word the same day
([answers.md](answers.md) 9, 10 and 11), so nothing was left to ask.

### Finding 1: a change of procedure after discharge deleted the follow-ups (answer 9)

**The defect.** S57's `swapPromsPlan` deletes "the PROMs forms nobody started" and then copies the
new procedure's plan — but `DeleteUnstartedPromsForms` matched `kind = 'proms' AND status = 'open'`
with no `proms_at` filter, so from S58 it swept the **follow-ups** up too, while `copyPromsPlan`
adds only baselines and `makeFollowups` runs only on the **Discharge** move. A discharged episode
whose procedure was corrected ("it was a hip, not a knee") therefore lost every follow-up nobody
had started, including one the patient had already been texted about, with no General notes line,
and the new procedure's were never made. It is reachable through the ordinary UI on the default
configuration: the platform's **Low risk** rule auto-triages to Ready for admission without setting
`review_completed_at`, so **Edit procedure and dates** is still offered on the discharged episode.

**The fix** (answer 9: remake them):

- `DeleteUnstartedBaselineForms` (renamed, `db/queries/proms.sql`) adds `proms_at = 'baseline'`, so
  a change of procedure touches the baselines only. The follow-ups already had their own
  `DeleteUnstartedFollowupForms`, written for the undo.
- `remakeFollowups` (`httpapi/proms_followups.go`): delete the unstarted follow-ups, run
  `makeFollowups` on the episode's **stored** `discharged_at` at its hospital, then
  `finishIfNothingOpen`. It returns one General notes line covering both halves ("2 PROMs follow-ups
  removed with the change of procedure. PROMs follow-up scheduled: 14 days after discharge").
- `followupsOnProcedureChange` (`httpapi/episodes.go`) calls it from the episode PATCH's own
  transaction, and only while the episode is **Discharged** with a discharge date: before the
  discharge there is nothing to remake, because the forms are made then.
- A started or completed follow-up stays, with its answers (the `started` clause), and a new line
  at a time point an existing form already covers keeps that form (`AddFollowupForm`'s ON CONFLICT
  only moves one that hasn't opened).

**Tests, red first:** `TestProcedureChangeRemakesTheFollowups`, four cases — the old ones go and the
new ones are scheduled from the stored discharge date with the note and the job; a started one
stays; a procedure with no follow-up lines (or none at all) removes them, ends the job and says so;
and nothing is scheduled before the discharge. Three of the four fail without the new hook (checked
by taking it out), and the first failed with exactly the verifier's symptom: `follow-ups = []`.

### Finding 2: every follow-up message reached the patient just after local midnight (answer 10)

`proms.Dates` put the due moment at the **local start of the day** and the jobs Lambda runs every
15 minutes, so the "how are you getting on?" text and email went out within a quarter of an hour of
**00:00 at the hospital**. Nothing else in the codebase picks its own moment to message a patient:
the HQ's reminders keep the invite's hour (`jobs.Due` counts from `invited_at`, a working hour
because staff sent it), and the auto-archive runs at 02:00 *because it sends nothing*.

**The fix:** `proms.SendHour = 9` — 09:00 in the hospital's own zone (answer 10; not a setting).
`Dates` returns `due` at that hour on the same local date, so the due **day** is unchanged, and the
one reminder follows 7 days later at the same hour because it counts from the due moment. The window
still closes at the local start of the day after it, so `closes_at` and `lastDay` are untouched.
It is one line of behaviour plus the constant; nothing else in `Decide` or the job changed.

**Tests, red first:** `TestDates` (all six cases, in two zones and across both UK clock changes) and
a new `TestDecide` case, "earlier on the due day, nothing: the message waits for the hour", which
runs at local midnight and expects no action. Two `TestDecide` moments that were written as local
midnight now say `due` and `due + ReminderAfter` instead of a literal, so they follow the hour. The
integration tests got `dueMoment`/`closesMoment` helpers, which build the expected moments in the
hospital's zone rather than assuming midnight UTC — that also fixes a latent fragility: the old
`dischargeDay.AddDate(0, 0, 7)` expectation only held in GMT, so it would have failed in summer.

### Finding 3: a cancelled episode's follow-ups, and the auto-archive

Two small ones, both API-only (the web app already hides the control):

- `readPromsOptOut` refused an **Archived** episode but not a **Cancelled** one, so a resume after a
  cancellation flipped `opted_out` rows back to `open` for ever: `GetPromsFollowup` leaves cancelled
  episodes out, so the job ends on its first run, nothing is ever asked for, and the episode wore
  the "PROMs follow-up" mark. It now uses the same `readOnly(e.Status)` as every other write to an
  episode, so both staff routes answer 409 with the cancelled or archived message. The patient's own
  route was already refused earlier, by `loadForm`.
- `jobs.Runner.archive` did `FinishEpisodeJobs` but, unlike the staff Archive, no `closeFollowups`.
  `episode.ArchiveDue` waits for an open follow-up under the **discharge** rule, but the "months
  without activity" rule covers a cancelled episode and doesn't, so an episode could be archived
  with its follow-ups still `open` and no reason recorded. It now closes them with
  `proms.ReasonArchived` and writes the same General notes line a clinician's Archive writes.

So that the two can't drift apart, the wording moved into `internal/proms` (`FormsNote`,
`ClosedNote`), which both the handlers and the job use; `httpapi`'s `followupNote` is now a
one-line call to it.

**Tests, red first:** a new case in `TestFollowupOptOut`, "a cancelled episode's follow-ups can't be
stopped or started again", which walks the reachable route (discharge → stop → undo → cancel) and
expects 409 from both routes with the rows left Opted out and no job; and
`TestAutoArchiveClosesTheFollowups`, which auto-archives a cancelled episode with open follow-ups
and expects them Closed with the reason and the note. Both reproduced the verifier's symptoms before
the fix.

### Finding 4 and the browser note

Finding 4 is not a defect: **VT-9 and VT-10** were added after test report 4 was filed and have
never been run. The round-6 note at the top of [test-plan.md](test-plan.md) says so.

The verifier's one "minor, not a finding" is fixed too, because a tester would report it: a
**Completed** follow-up still carried "open until <date>" on its dates line, which reads as if the
hospital were still waiting. `followupDatesText` now drops the window once the row is answered (a
row that ended without an answer says its reason instead, above). One pure function, one test.

### Decided by the builder (automatic mode), round 6

15. **A change of procedure writes one General notes line, not two** (the removal and the new
    schedule joined with ". "), as the opt-out's line already does. Two lines would read as two
    unrelated events.
16. **`remakeFollowups` runs only while the episode is Discharged.** Cancelled and archived episodes
    can't reach the PATCH at all (`readOnly`), and before the discharge there is nothing to remake,
    so there is no other status to think about.
17. **The shared note wording went into `internal/proms`** rather than being copied into
    `internal/jobs`: the auto-archive and the clinician's Archive must say the same thing.

### TypeScript Rahul may want to read (round 6)

One line, in `apps/web/src/features/episodes/promsWords.ts`: `followupDatesText` now adds "open
until …" only while `f.state !== "completed"`. Everything else this round is Go.

### Results after the verification-3 fixes

```
make lint              clean (go vet with the integration tag + tsc --noEmit)
make test              Go: ok (every package); web 524, clinical 728, evaluate 31, CDK 148, conductor 41
make test-integration  ok (every package; 0 failures)
```

`make e2e` wasn't run: nothing in `e2e/` changed, and J15 doesn't touch follow-ups.

### The test plan

Four new cases, **VT-11** (a procedure change after discharge, six steps), **VT-12** (the 09:00
hour, through /qa/jobs' date-and-time field, with the zone conversion spelled out), **VT-13** (a
cancelled episode's follow-ups) and **VT-14** (no "open until" once answered), plus the note that
VT-9 and VT-10 have never been run.

### Suggested commits (round 6)

Commits 1–27 as before, then:

28. `S58: a change of procedure keeps a discharged episode's follow-ups in step` —
    `apps/api/db/queries/proms.sql`, `apps/api/internal/db` (generated),
    `internal/httpapi/proms_episode.go`, `internal/httpapi/proms_followups.go`,
    `internal/httpapi/episodes.go`, with `TestProcedureChangeRemakesTheFollowups`.
29. `S58: a follow-up message goes at 09:00 at the hospital` — `internal/proms/schedule.go` and its
    tests, with the integration tests' `dueMoment`/`closesMoment`.
30. `S58: a cancelled episode's follow-ups stay closed, and the auto-archive closes them` —
    `internal/httpapi/proms_followups.go`, `internal/jobs/jobs.go`, `internal/proms/schedule.go`
    + their tests.
31. `S58: an answered follow-up doesn't say "open until"` —
    `apps/web/src/features/episodes/promsWords.ts` + its test.
32. `S58: docs` — this file, `test-plan.md`, `docs/decisions.md`, `CLAUDE.md`, `docs/pending.md`
    (folds into the session's one docs commit).

**Still not part of S58:** `docs/sessions/run-state.md` belongs in no commit.

### Hand checks for Rahul (round 6)

- **Nothing new.** Verification 3's hand checks 1 and 2 were questions, and you answered both
  (answers 9 and 10), so they're built. Hand check 3 (the four templates read as a patient, and one
  real text and one real email) is a go-live item and is now in [pending.md](../../pending.md).

## Status (7 Dec, round 6)

Verification 3's three findings are fixed test-first, with its "minor, not a finding" wording note,
and `make lint test test-integration` are all green. Nothing is committed. **Next: a retest
(VT-9…VT-14 and the regression set), then verification 4.**

## Round 7: test report 5 all passed, and one flaky test fixed

[Test report 5](test-report-5.md) is **27 of 27, nothing failed, nothing blocked**: verification 3's
four cases (VT-11…VT-14), the two cases that had never been run (VT-9, VT-10), the whole regression
set (R-1…R-6) and the main happy paths (T-01, T-05, T-19), driven through Claude in Chrome. No code
changed because of it.

### The one thing that did change: a flaky integration test (not S58's)

`make test-integration` failed once on the finishing run, in a test S58 never touched:

```
--- FAIL: TestStatusMessages/AWS_reports_a_status_message_undelivered…
    status_messages_integration_test.go:226: note "Ready for admission message sent by email.",
      want "The Ready for admission email wasn't delivered: it bounced. …"
```

It passed on its own three times in a row, which is the shape of a race, and it is: the "sent by
email" note is stamped by **the database** (`AddEpisodeEvent` lets `created_at` default to `now()`),
while the test stamped the delivery failure with **Go's** `time.Now()`. Postgres runs in Docker
Desktop's VM, whose clock drifts a few milliseconds from the Mac's, so when the drift is bigger than
the gap between the two inserts the failure note sorts *first* and `lastNote` returns the other one.

**Reproduced first**, by simulating the drift — `time.Now().Add(-200*time.Millisecond)` in that one
call — which gave the conductor's failure message byte for byte. **The fix** is to take the moment
from the same clock that stamped the earlier note: a new helper `dbNow` (`SELECT now()`, beside
`lastNote` in `statuses_integration_test.go`), used by that case. The ordering is then guaranteed by
construction — the read happens after the insert, and `episode_events.seq` breaks a tie in insert
order — so no clock comparison is left. The three other `delivery.Record` tests
(`undelivered_integration_test.go`) count the matching rows instead of reading the last one, so they
were never exposed. Recorded in [decisions.md](../../decisions.md) §4.

### Results (round 7, after the fix)

```
make lint              clean (go vet with the integration tag + tsc --noEmit)
make test              Go: ok (every package); web 524, clinical 728, evaluate 31, CDK and conductor ok
make test-integration  ok, all 35 packages, 0 failures
```

`make e2e` wasn't run: nothing in `e2e/` changed this round, and J15 doesn't touch follow-ups.

### Suggested commits (round 7)

Commits 1–32 as before, then:

33. `S58: an integration test no longer compares the database's clock with Go's` —
    `apps/api/internal/httpapi/status_messages_integration_test.go`,
    `apps/api/internal/httpapi/statuses_integration_test.go` (the `dbNow` helper).
34. `S58: docs` (folds into the session's one docs commit) — this file, `docs/decisions.md`,
    `docs/plans/README.md`, `docs/plans/c9-documents-proms.md`, `docs/sessions/README.md`.

### Hand checks for Rahul (round 7)

- **Phone width 390×844** was rendered in the repo's Playwright Chromium, because `resize_window`
  is a no-op in the tester's full-screen Chrome window. The screenshot is named in the report
  (`~/Downloads/S58-R7-phone-home.png`) if you'd like to confirm by eye. Nothing else was blocked.
- **The four follow-up templates read as a patient, with one real text and one real email**, remains
  a go-live item in [pending.md](../../pending.md).

## Status (7 Dec, round 7)

**S58 has passed manual testing** (test report 5: 27 of 27, 0 blocked). `make lint test
test-integration` are all green, with one flaky test fixed test-first. The plan's status, the
sessions table and `decisions.md` are updated. Nothing is committed. **Next: verification 4.**

## Verification 4 (7 Dec): three findings, all fixed test-first — round 8

Verification 4 was **Needs fixes**. It confirmed all four of verification 3's fixes and test report
5's clean run, and raised two real faults plus one left over from report 5. All three are fixed,
each with a red-first test.

### Finding 1 (worst) — an instrument switched off for one day destroyed the whole window

`internal/jobs/proms.go` held a follow-up back whenever `proms.AllowedKey` said the hospital may
not ask for its instrument now (PRM-08), and then set the job's next wake to **`closes_at` only**.
Nothing else ever wakes that job (`AddPromsFollowupJob` is called only by a discharge, a change of
procedure and a resume), so the comment "it waits, in case the opt-in comes back" could never
happen: the opt-in came back, nobody looked, and the window closed with the form **Missed** — the
patient never asked, `told_at` never set, the time point lost, for every episode due that day.

**The fix** is the verifier's own recommendation: while any form is held, look again **the next
`proms.SendHour` at the hospital** as well as at the window's end.

- `internal/proms/schedule.go` gains **`NextSend(now, zone)`**: the next 09:00 at the place, always
  still to come (it never returns `now`, so the job can't spin). Pure, 5 unit cases
  (`TestNextSend`), including the local hour across a clock change and nil zone = UTC.
- the hold loop in `promsFollowup` now takes `zone` from the episode's hospital (`r.zone`, already
  used by the HQ's jobs; `GetPromsFollowup` was already selecting `h.timezone`) and wakes at
  `min(NextSend(now, zone), closes_at)` per held form. The window's end still **closes** the form
  with `ReasonNotUsedHere`, so a permanent "off" ends exactly as before.
- **Red first:** `TestFollowupAsksWhenTheOptInComesBack`
  (`httpapi/proms_followups_integration_test.go`) is the verifier's own trace: discharge, both
  instruments off, run on the due day (nothing asked for, the forms untouched), opt-ins back on,
  run the **next** day → both open, both `told_at`, **one** text and **one** email between them.
  Before the fix it failed with `Jobs:0` — the job wasn't even claimed, exactly as reported.

The alternative the verifier offered Rahul (close a held follow-up at once, instead of waiting) is
**not** what I built: see "Decided by the builder" below.

### Finding 2 — the home said "The time for answering this has passed." about a questionnaire the patient never saw

`homePromsOf` (`httpapi/proms_forms.go`) skipped a follow-up only while its state was `not_due`. A
follow-up that **ended before the job ever opened it** has `opened_at` NULL but a status of
`missed`, `opted_out` or `closed`, so it was listed — contradicting the contract at the top of
`features/patient/followups.ts` ("a follow-up only appears once the hospital has asked for it").

**The fix** is one condition: skip a follow-up with **no `opened_at`, whatever its status**. That is
the same "the patient hasn't been asked for it yet" rule the baseline's `!hqSent` states, so the
two now sit side by side in one `if`.

- **Red first:** `TestTheHomeNeverNamesAFollowupThePatientWasntAskedFor`, with a subtest per way it
  happens — Missed because the window was nearly over (`tooLateToAsk`), Opted out by a discharge
  while the follow-ups were stopped, Closed because the hospital stopped using the instrument. All
  three failed with the exact lines the verifier saw in the browser (`"EQ-5D-5L: missed"` …).

A follow-up that **was** opened and then missed still says so: that one the patient was asked for.

### Finding 3 — the baselines shared the follow-ups' heading (report 5, exploring 1)

Two questionnaires answered **before** the operation sat under "Questions about how you are" with
"We'll let you know when each one is ready." right below them, so they read as if still to come.

**The fix** gives each group its own heading, both pure and tested in
`features/patient/followups.ts`:

- **`baselineTitle(proms)`** — "One more short questionnaire" / "N more short questionnaires" while
  one is waiting, and **"Questions you answered before your operation"** once they are all sent.
- **`comingTitle`** — "After your operation", now always shown above `comingNote`, instead of only
  when there was no baseline.
- `PatientHome.tsx`'s `HomeProms` uses both; its inline heading and `openBefore` are gone.
- **Red first:** two new cases in `followups.test.ts` (7 in the file, all green).

### Decided by the builder (automatic mode), round 8

- **Finding 1: daily re-look, not an immediate close.** The verifier offered Rahul the alternative
  of closing a held follow-up as soon as the hospital may not ask for it. I took the verifier's own
  recommendation (re-look daily) because it is the default that keeps more PROMs, which is what
  PRM-03 is for; the opt-ins are meant to be switched (ORG-05), so a day's "off" is a state the
  design expects, and the window's end still closes the form, so nothing is lost silently either
  way. A one-line change (`soon(NextSend)`) would reverse it if Rahul prefers the other.
- **The heading's words.** "Questions you answered before your operation" and "After your
  operation" are mine; nothing in the brief fixes them. They say which side of the operation each
  group is about, which is the whole fault.
- **No new setting for the re-look.** It follows `proms.SendHour`, the hour already agreed
  (answer 10), rather than adding a knob.

### TypeScript Rahul may want to read (round 8)

`apps/web/src/features/patient/followups.ts`: two additions, both pure.

```ts
export function baselineTitle(proms: HomeProm[]): string {
  const before = proms.filter((p) => !isFollowUp(p));      // days == null: asked before the operation
  if (before.length === 0) return "";
  const waiting = before.filter((p) => p.state !== "sent").length;
  if (waiting === 0) return "Questions you answered before your operation";
  return waiting === 1 ? "One more short questionnaire" : `${waiting} more short questionnaires`;
}

export const comingTitle = "After your operation";
```

`PatientHome.tsx` now draws three groups, each with its own heading: the follow-ups asked for
(`followupTitle`), the ones before the operation (`baselineTitle`), and the "they're coming" line
(`comingTitle` + `comingNote`).

### Results after the verification-4 fixes

```
make lint              clean (go vet with the integration tag + tsc --noEmit on all three)
make test              exit 0; Go ok (every package); web 526, evaluate 31, clinical 728,
                       CDK 148, conductor 41
make test-integration  exit 0, every package, no failures
```

`make e2e` wasn't run: nothing in `e2e/` changed and no journey touches the follow-ups.

### The test plan

`test-plan.md` gains **VT-15…VT-17**, one per finding, with the two quick procedures they need
spelled out (the seed only has the 180-day plans). VT-16's steps take the route the UI actually
offers: the staff Stop button appears only once a follow-up exists, so the "never asked for" state
is reached by discharging and stopping **before** running the jobs, not before discharging.

### Suggested commits (round 8)

Added to the build notes' 1–34:

35. `jobs: look again each morning while a PROMs follow-up is held` — `internal/proms`
    (`NextSend` + `TestNextSend`), `internal/jobs/proms.go`,
    `TestFollowupAsksWhenTheOptInComesBack`.
36. `api: the patient's home never names a follow-up they weren't asked for` —
    `httpapi/proms_forms.go`, `TestTheHomeNeverNamesAFollowupThePatientWasntAskedFor`.
37. `web: head the questionnaires asked before the operation separately` — `followups.ts`,
    `followups.test.ts`, `PatientHome.tsx`.
38. the session's docs (this file, `test-plan.md`).

### Hand checks for Rahul (round 8)

1. **Finding 1's alternative is still open as a preference**, not as a bug: daily re-look (built)
   versus closing a held follow-up at once. Say the word and it's one line.
2. The three go-live items are unchanged (`pending.md`): the four follow-up templates read as a
   patient, and one real text and one real email.

## Status (7 Dec, round 8)

Verification 4's three findings are fixed test-first. `make lint test test-integration` are all
green. Nothing is committed. **Next: manual test round 6 (VT-15…VT-17), then verification 5.**

## Round 9: test report 6 all passed, and one wording fault fixed

[test report 6](test-report-6.md): **19 of 19, 0 failures, 0 blocked.** All three of verification
4's findings (VT-15, VT-16, VT-17) are confirmed fixed, along with the two cases they reworded
(T-10, T-17), the whole regression set (R-1…R-6) and the main happy paths; five more cases passed
in passing. The staff side ran through Claude in Chrome, phone width 390×844 in the repo's own
Playwright Chromium.

### The one thing that changed: the stopped line claimed the patient had asked (exploring 1)

Either side can stop an episode's follow-ups — the patient on their home, or staff on the episode
with a reason (PRM-04, answer 4) — but the patient's home said

> You've asked us to stop these follow-up questionnaires. If you change your mind, please contact
> the hospital.

whoever had done it. The tester's own case is the point: Cara Clinician stopped them with the
reason "clinical team decision, patient not asked", and the patient was then told they had asked
for it. The same untruth was in a stopped row's own line, "You asked us to stop these
questionnaires."

**The fix** keeps the home's payload as it is (`promsStopped` says only *that* they are stopped)
and makes both sentences true either way, in `features/patient/followups.ts`:

- the new pure `stoppedNote` — "These follow-up questionnaires have been stopped. If you change
  your mind, please contact the hospital." — replaces the inline sentence in `PatientHome.tsx`'s
  `StopFollowUps`;
- `followupNote`'s `opted_out` line is now "These questionnaires have been stopped."

**Red first:** `followups.test.ts` "never tells the patient they asked for the stop" asserts
neither sentence matches `/you(r|'ve| )? ?(asked|request)/i` and both say "stopped"; it failed on
the old code (and `stoppedNote` didn't exist). The existing `followupNote` case was updated to the
new words in the same red run.

### The other five notes from "found while exploring"

- **2 (the answered baselines move from above the follow-ups to below them): left as it is**, and
  recorded in `decisions.md`. The follow-up a patient must act on belongs at the top of the card;
  both groups carry their own heading since verification 4, so neither state reads wrongly.
  Reversing the order would bury a live questionnaire under questions already answered.
- **3 (`resize_window` is a no-op in that Chrome window)** and **4 (a `datetime-local` can't be
  typed into through the extension)**: the tester's browser, not the app. 4 is new, so it is now a
  note at the top of [test-plan.md](test-plan.md) (use "Now + N days", then ArrowUp on the day) and
  a line in `decisions.md`.
- **5 (`/qa/messages` shows real time, not the jobs clock)**: the fourth report to mention it,
  already in [pending.md](../../pending.md).
- **6 (bad ids leak nothing)** and **7 (a patient whose HQ was filled in by staff has no account
  until they open their invite link)** confirm intended behaviour; 7 is already a line in the test
  plan's setup.

### Decided by the builder (automatic mode), round 9

15. **One neutral sentence, not two sentences and a new API field.** The alternative was telling
    the home who stopped them (`promsStoppedByHospital` on `GET /p/home`) and showing "The hospital
    has stopped these follow-up questionnaires." for the staff route. Rejected: that sentence is as
    wrong the other way round when the patient *did* ask, the patient doesn't need to be told which
    side of the desk the decision came from (the hospital is who they'd contact either way), and
    the neutral wording needs no migration, no query change and no new field. Staff still see
    exactly who stopped them, when and why, on the PROMs card and in the General notes.

### TypeScript Rahul may want to read (round 9)

`apps/web/src/features/patient/followups.ts`, one new constant and one changed string:

```ts
export const stoppedNote =
  "These follow-up questionnaires have been stopped. If you change your mind, please contact the hospital.";
```

`PatientHome.tsx` now draws `{stoppedNote}` where the sentence used to be written out in the JSX.
No behaviour changed: the line still shows exactly when it did (`promsStopped`, PROMs on, the
episode not read-only).

### Results after the report-6 fix

```
make lint              clean (go vet with the integration tag + tsc --noEmit on all three)
make test              exit 0; Go ok (every package); web 527, evaluate 31, clinical 728,
                       CDK 148, conductor 41
make test-integration  exit 0, every package, no failures
```

`make e2e` wasn't run: nothing in `e2e/` changed, and no journey reads the stopped line.

### Suggested commits (round 9)

Added to the build notes' 1–38:

39. `web: the patient's home doesn't say they asked for a stop the hospital made` —
    `apps/web/src/features/patient/followups.ts`, `followups.test.ts`, `PatientHome.tsx`.
40. `S58: docs` — this file, `test-plan.md`, `docs/decisions.md`, the C9 plan Status, the C9 row in
    `docs/plans/README.md`, the session row in `docs/sessions/README.md` (folds into the session's
    one docs commit).

**Still not part of S58:** `tools/conductor/conductor.py` belongs in its own `tools:` commit, and
`docs/sessions/run-state.md` in none.

### Hand checks for Rahul (round 9)

1. **Nothing is left blocked.** Phone width was covered in a real 390×844 Chromium viewport by the
   tester (screenshots in `~/Downloads/`, named in report 6).
2. **Round 8's open preference still stands:** a held follow-up is looked at again each morning
   (built) versus closing it as soon as the hospital may not ask for it. One line either way.
3. The three go-live items are unchanged (`pending.md`): the four follow-up templates read as a
   patient, and one real text and one real email.

## Status (7 Dec, round 9) — ready for verification

Test report 6 passed every case. The one wording fault it found while exploring is fixed test-first,
and the plan's Status, the C9 row, the session row and `docs/decisions.md` are all up to date.
`make lint test test-integration` are green. **Nothing is committed.** Next: `/verify-session S58`.

## Verification 5 (7 Dec): one finding, fixed test-first — round 10

[verify.md](verify.md)'s verification 5 gave a **Needs fixes** verdict with one finding. It is
fixed, test-first, with four integration cases.

### Finding 1 — stopped follow-ups outlive the discharge they were counted from

**What was wrong.** Every path that removes or re-dates a follow-up looked only at
`status = 'open'`, so a form the patient had **never been asked for** but whose status was no
longer `open` — `opted_out` (a stop, or a discharge made while they're stopped), `missed` with
`ReasonNotAsked`, `closed` with `ReasonNotUsedHere` — could neither be removed by the undo of the
discharge that dated it nor moved by a corrected discharge date. Two ordinary staff actions then
went wrong: a resume after an undo scheduled a recovery questionnaire for an operation the record
says didn't finish, and correcting a wrong discharge date lost the time point for good
(`AddFollowupForm` conflicted for ever, so the General notes said nothing either).

**The fix** is one rule, in the two queries (`apps/api/db/queries/proms.sql`, then `make sqlc`):

- `DeleteUnstartedFollowupForms` (the undo, and the first half of a change of procedure): the
  `status = 'open'` test becomes `status <> 'submitted' AND (status = 'open' OR opened_at IS
  NULL)`, keeping the "no patient answers" check. A follow-up is "N days after **this**
  discharge", so one that ended before the patient could be asked goes with the discharge that
  dated it.
- `AddFollowupForm`'s `DO UPDATE` guard becomes `episode_forms.opened_at IS NULL AND
  episode_forms.status <> 'submitted'`, and the update now sets `status` and `closed_reason` from
  `EXCLUDED` as well as the dates, so a re-discharge gives a never-asked row the new discharge's
  own status (open, or Opted out while they're stopped).

**Why not the verifier's exact condition.** It suggested `opened_at IS NULL AND status <>
'submitted'` for the delete as well. That alone **broke answer 9**: a change of procedure must
remove the old plan's follow-ups "nobody has started" — started meaning the patient has answers —
and `TestProcedureChangeRemakesTheFollowups/a follow-up the patient has started stays` failed,
because an opened-but-unanswered form was suddenly kept. The rule above keeps answer 9 (an open
form goes, asked for or not) **and** fixes the finding (a never-asked form goes whatever its
status), while still keeping a `missed` or `closed` form the patient really was asked for, because
that row records that they were asked.

**Not done: refusing `resume` unless the episode is Discharged.** The verifier offered it as
belt-and-braces for half (a). It would break a legitimate flow the tests already cover
(`TestDischargeWhileTheFollowupsAreStopped`): staff stop the follow-ups **before** the operation
and start them again while the episode is still Admitted. With the delete fixed there is no ghost
row left for a resume to revive, so the guard would only forbid something correct.

### Tests (written first, all four red before the fix)

`TestFollowupsNobodyWasAskedForFollowTheirDischarge`
(`apps/api/internal/httpapi/proms_followups_integration_test.go`), the verifier's two traces plus
two more:

1. *undoing the discharge removes the stopped ones too, so a resume revives nothing* — discharge →
   stop → undo → resume leaves **no** follow-up row and **no** job on an Admitted episode.
2. *correcting the discharge date while they're stopped re-dates them, and a resume opens them* —
   discharge → stop → undo → discharge on another date: both forms carry the new date's due and
   closing moments, still Opted out with the staff reason, the note says they were made but
   stopped, and a resume opens them with the job back.
3. *a change of procedure while they're stopped swaps them* — the old plan's stopped rows go, so a
   resume can only bring back the new plan's time point.
4. *a follow-up the patient has started keeps its dates, and isn't counted* — this is the old
   `TestTheDischargeNoteCountsOnlyWhatItWrote`, rewritten. That test asserted "an undo keeps them
   (it removes only open ones)" as if it were intended, which is the defect itself; its real
   property — a note never says a follow-up was *scheduled* when no row was written — now lives in
   this subtest, where it holds for the right reason (the patient has answered them, so neither the
   delete nor the re-date may touch them).

A new helper `followupWorld.statusOf` reads the episode's status for case 1.

### Results after the verification-5 fix

```
make lint              clean (go vet with the integration tag + tsc --noEmit on all three)
make test              exit 0; Go ok (every package); web 527, evaluate 31, clinical 728,
                       CDK 148, conductor 41
make test-integration  exit 0, every package, no failures
```

`make e2e` wasn't run: nothing in `e2e/` changed, and no journey touches the follow-ups.

### Suggested commits (round 10)

Added to the build notes' 1–40:

41. `api: a follow-up nobody was asked for follows its discharge` —
    `apps/api/db/queries/proms.sql` (`AddFollowupForm`, `DeleteUnstartedFollowupForms`), the
    regenerated `apps/api/internal/db`, the comments in `internal/httpapi/proms_followups.go`, and
    `proms_followups_integration_test.go`'s new test (the old
    `TestTheDischargeNoteCountsOnlyWhatItWrote` folded into it).
42. `S58: docs` — this file and `test-plan.md`'s VT-18 (folds into the session's one docs commit).

**Still not part of S58:** `tools/conductor/conductor.py` belongs in its own `tools:` commit, and
`docs/sessions/run-state.md` in none.

### Hand checks for Rahul (round 10)

Unchanged from round 9: nothing is blocked, the three go-live items stand (`pending.md`), and
round 8's open preference (a held follow-up looked at again each morning, versus closing it at
once) is still a one-line choice either way.

## Status (7 Dec, round 10) — ready for testing

Verification 5's one finding is fixed test-first, `test-plan.md` has **VT-18** for it, and
`make lint test test-integration` are green. **Nothing is committed.**

## Test report 7 (7 Dec): all passed — round 11

[test-report-7.md](test-report-7.md): **28 of 28 passed, 0 failed, 0 blocked** — VT-18(a/b/c) for
verification 5's finding, the five cases the round-9 wording touched (T-11, T-12, VT-3, VT-16,
RT-5), the whole regression set R-1…R-6 and the main happy paths (T-01, T-05, T-08), with several
more confirmed in passing. Nothing is left blocked, so there are **no hand checks** beyond the
go-live items.

### The one wording fault from exploring, fixed test-first

**"Found while exploring" 2 — a corrected discharge date could leave the patient with no hint that
another questionnaire is coming.** `comingNote` fell silent as soon as **any** follow-up was
listed, but a listed one may be over: on the tester's episode the card held the already **sent**
EQ-5D-5L while the Oxford Hip Score, scheduled by the re-discharge but not yet due, was invisible
to the patient (nothing with no `opened_at` is listed, verification 4). So the home said nothing at
all about a questionnaire that was coming, while still offering to stop them.

- **The fix** (one line of TypeScript, `apps/web/src/features/patient/followups.ts`): the test is
  now "is a listed follow-up the patient's **to answer now**" (`to_do` or `in_progress`), not "is
  one listed". Verification 2's finding 3 — never offer Stop with nothing above it — still holds,
  and the line still disappears the moment there is something to answer. Nothing in Go changed: the
  home already sends `promsFollowUps` ("a follow-up is still waiting", `status = 'open'`).
- **The test** (written first, red): `followups.test.ts`, "still says one is coming when the ones
  listed are all over" — a sent one and a missed one each keep the line; a listed one to answer, or
  one in progress, silence it; and nothing waiting (`followUps` false) says nothing.

### The report's other notes: the test plan, not the code

- **"Found while exploring" 1** (VT-18(c)'s expected wording): the re-discharge *must* make the
  unanswered follow-up again, so its note correctly reads the singular "PROMs follow-up scheduled:
  7 days after discharge". The plan's sentence assumed both had been answered. **`test-plan.md`
  corrected**, with what each note must say and why.
- **"Found while exploring" 3** (`/signin` sends nothing to a patient who has never opened their
  invite): right as it is — it must not say whether an account exists. **T-08 steps 3–5** now say
  to sign in through the invite link in that case, and to check the follow-up text's `/signin` link
  on its own.
- 4 (a whitespace-only reason refused), 5 (`/qa/messages?to=` doesn't filter from the URL; testers'
  page only) and 6 (`resize_window` in the extension's Chrome window) need no change.

### Results after the round-11 fix

```
make lint              clean (go vet with the integration tag + tsc --noEmit on all three)
make test              exit 0; Go ok (every package); web 528, evaluate 31, clinical 728,
                       CDK 148, conductor 41
make test-integration  exit 0, every package, no failures
```

`make e2e` wasn't run: nothing in `e2e/` changed, and no journey touches the follow-ups.

### Suggested commits (round 11)

Added to 1–42:

43. `web: the home says follow-ups are coming until one is the patient's to answer` —
    `apps/web/src/features/patient/followups.ts` (`comingNote`), the comment in `PatientHome.tsx`,
    and `followups.test.ts`'s new case.
44. `S58: docs` — this file, `test-plan.md` (VT-19, VT-18(c) and T-08 corrected), `CLAUDE.md`,
    `docs/decisions.md`, `docs/plans/c9-documents-proms.md`, `docs/plans/README.md` and
    `docs/sessions/README.md` (folds into the session's one docs commit).

**Still not part of S58:** `tools/conductor/conductor.py` belongs in its own `tools:` commit, and
`docs/sessions/run-state.md` in none.

### Hand checks for Rahul (round 11)

1. **Nothing is blocked.** Report 7 had no blocked cases; phone width was covered in a real
   390×844 Chromium viewport.
2. **Round 8's open preference still stands:** a held follow-up is looked at again each morning
   (built) versus closing it as soon as the hospital may not ask for it. One line either way.
3. The three go-live items are unchanged (`pending.md`): the four follow-up templates read as a
   patient, and one real text and one real email.

## Status (7 Dec, round 11) — tested, ready for verification

Test report 7 passed every case. Its one wording fault is fixed test-first, `test-plan.md` has
**VT-19** for it, and the plan's Status, the C9 row, the session row, `CLAUDE.md` and
`docs/decisions.md` are up to date. `make lint test test-integration` are green. **Nothing is
committed.**

---

## Verification 6 (7 Dec): four findings, all fixed test-first — round 12

### Finding 1 — a change of procedure re-asked a follow-up the patient was already asked for

**The defect.** `remakeFollowups` deleted first and made second, and the delete took every open
follow-up with no patient answers — including one the job had already opened and texted the
patient about. `makeFollowups` then inserted a **new** row for the same line, so
`AddFollowupForm`'s `opened_at IS NULL` guard (which exists exactly to leave an asked-for row
alone) never saw it. The patient was texted and emailed a second time for the same questionnaire,
`opened_at`/`told_at`, the reminder clock and the window they had been given all restarted, and the
General notes read like housekeeping. The seed's own Total hip and Total knee plans both ask
EQ-5D-5L at 180 days, so correcting hip → knee inside a window did it.

**The fix** (the verifier's own suggestion, which is the smallest one):

- `DeleteUnstartedFollowupForms` takes **`keep`**, the lines the caller is about to write, as
  `'<proms>:<days>'` text (`db/queries/proms.sql`):
  `AND NOT (f.opened_at IS NOT NULL AND (f.proms || ':' || coalesce(f.proms_days, 0)) = ANY (coalesce($2::text[], '{}'::text[])))`.
  The `coalesce` on the argument matters: a NULL array would make the whole condition NULL and
  delete **nothing**, so the undo would silently stop working.
- `remakeFollowups` reads the lines first and passes them (`followupKeepKeys`); `dropFollowups`
  passes `[]string{}`, so **the undo is unchanged** (it says the discharge never happened, and an
  open form must stop asking).
- The read of the plan and the hospital's opt-ins moved into **`followupLines`**, shared by
  `makeFollowups` and `remakeFollowups`, so the keep list is exactly what `makeFollowups` will
  write. A remake reads the plan and the settings twice in its transaction; both are single
  indexed reads and this is not a hot path.
- A line the new plan does **not** ask for still goes, asked for or not (answer 9): that was never
  the bug.

**The test** (written first, red with the verifier's exact trace): `TestProcedureChangeRemakesThe
Followups` / "a follow-up the patient has been asked for stays when the new plan asks the same
line" — discharge, run the job on day 7, change to a procedure asking **eq5d5l @ 7 days** only;
the EQ-5D-5L row keeps its **id**, `opened_at`, `told_at`, `due_at` and `closes_at`, the Oxford
Hip Score row goes (singular note), nothing says anything was scheduled, and a second job run the
same day sends **no** further message. The existing subtest (the new plan asks `oxfordknee`, so
the asked-for rows go) still passes, so both halves of the rule are pinned.

### Finding 2 — "180 and 180 days after discharge"

`followupsScheduledNote` listed one day per form, so two instruments at the same time point read
"180 and 180". The days are a list of **time points**, so they are now said once each (sorted), and
how many forms were scheduled is said the way every other follow-up line says it
(`proms.FormsNote`): **"2 PROMs follow-ups scheduled: 180 days after discharge"**, and
**"2 PROMs follow-ups made, but stopped, so nothing will be asked for: 7 days after discharge"**.
One form is unchanged ("PROMs follow-up scheduled: 14 days after discharge").
New unit test `TestFollowupsScheduledNote` (`internal/httpapi/proms_followups_test.go`, six cases,
red first), and the integration assertion in `TestDischargeSchedulesFollowups` updated. `T-01` in
the test plan now expects the new line.

### Finding 3 — the PROMs follow-up list wasn't gated by the opt-in

The tab was hidden where PROMs are off, but `GET …/episodes?worklist=proms_followup` typed by hand
still listed the episodes, while the episode GET's `promsFollowUp` mark already followed the
opt-in. `writeEpisodes` now takes a `promsOn func(context.Context) (bool, error)` from its two
callers — the hospital's effective settings for `listEpisodes`, `promsOnInTrust` for
`listTrustEpisodes` — and answers an **empty list** for that one worklist when PROMs are off. It is
read only for `worklist=proms_followup`, so an ordinary episode list costs nothing extra. The key
is now `episode.PromsFollowupWorklist`, and `IsWorklist`'s comment says what is actually true (the
key is always a valid worklist; whether a place may ask for that list is the handler's check, not a
400). `TestFollowupMarkGoesWithPromsOff` now also walks the hospital list and the trust list, on
and off.

### Finding 4 — a dead "Fill in for the patient" between the window closing and the job

`fillable` in `PromsPanel.tsx` asked only for the state and `openedAt`, so from the window's local
midnight until the job marked the form Missed the panel offered a button the server refuses
(`followupOpen`) — for ever on a machine where nobody runs the jobs. It moved to `promsWords.ts` as
the exported **`canFillIn(f, now)`** (the testable module, like everything else the panel says) and
now also asks that `now` is before `closesAt`. Tested in `promsWords.test.ts` (nine assertions, red
first): inside the window yes, past `closesAt` no, no window yes, not yet asked for no, finished
no, and a baseline always yes.

### Decided by the builder (automatic mode), round 12

- **The verifier's one question — should an undo of the discharge also keep an open follow-up the
  patient has already been asked for? — is left as it is**, which is the verifier's own
  recommendation and what answer 2 says ("undoing the discharge removes the ones nobody has
  started"): the undo says the discharge never happened, so an open form must stop asking. Only the
  **change of procedure** now keeps an asked-for form, because there the discharge still stands and
  the new plan asks the same question at the same time. It is in the hand checks below, as one line
  either way would settle it.
- **The note's day list is sorted** ("7, 90 and 180"), not left in plan order: with the days now
  deduplicated, plan order could read "180 and 7".

### TypeScript Rahul may want to read (round 12)

`apps/web/src/features/episodes/promsWords.ts`, `canFillIn`: `f.state` must be `not_started` or
`started`; a baseline is always fillable; a follow-up needs `openedAt` (the patient has been asked)
and `now < new Date(f.closesAt)` when it has a window. `PromsPanel.tsx` calls
`canFillIn(f, new Date())` where it used to call `fillable(f)`.

### Results after the verification-6 fixes

```
make lint              clean (go vet with the integration tag + tsc --noEmit on all three)
make test              exit 0; Go ok (every package); web 529, evaluate 31, clinical 728,
                       CDK 148, conductor 41
make test-integration  exit 0, every package, no failures
```

`make e2e` wasn't run: nothing in `e2e/` changed, and no journey touches the follow-ups.

### Suggested commits (round 12)

Added to 1–44:

45. `api: a change of procedure keeps a follow-up the patient was already asked for` —
    `db/queries/proms.sql` (`DeleteUnstartedFollowupForms`'s `keep`), the regenerated
    `internal/db`, `httpapi/proms_followups.go` (`followupLines`, `followupKeepKeys`,
    `remakeFollowups`, `dropFollowups`) and the new integration case.
46. `api: the discharge note says each time point once, with how many forms` —
    `httpapi/proms_followups.go` (`followupsScheduledNote`), `proms_followups_test.go` (new) and
    the integration assertion.
47. `api: the PROMs follow-up list is empty where PROMs are off` — `httpapi/episodes.go`
    (`writeEpisodes`'s `promsOn`), `episode/tasks.go` (`PromsFollowupWorklist`, `IsWorklist`'s
    comment) and the integration cases.
48. `web: no Fill in for the patient once a follow-up's window has closed` —
    `features/episodes/promsWords.ts` (`canFillIn`), `PromsPanel.tsx` and `promsWords.test.ts`.
49. `S58: docs` — this file, `test-plan.md` (T-01's wording, VT-20, VT-21, VT-22), `CLAUDE.md` and
    `docs/decisions.md` (folds into the session's one docs commit).

**Still not part of S58:** `tools/conductor/conductor.py` belongs in its own `tools:` commit, and
`docs/sessions/run-state.md` in none.

### Hand checks for Rahul (round 12)

1. **Nothing is blocked.** Report 7 had no blocked cases.
2. **The verifier's question, for one line either way:** an **undo** of the discharge still removes
   an open follow-up even when the patient has already been asked for it (a `missed` or `closed`
   one they were asked for is kept). Left as it is on the verifier's recommendation.
3. **Round 8's open preference still stands:** a held follow-up is looked at again each morning
   (built) versus closing it as soon as the hospital may not ask for it.
4. The three go-live items are unchanged (`pending.md`): the four follow-up templates read as a
   patient, and one real text and one real email.

## Status (7 Dec, round 12) — fixed, ready for testing

All four of verification 6's findings are fixed test-first. `make lint test test-integration` are
green. `test-plan.md` has **VT-20** (the one that matters), **VT-21** and **VT-22**, and T-01's
expected note is corrected. **Nothing is committed.**

---

## Round 13 (8–12 Dec): test report 8 all passed — nothing to fix

[Test report 8](test-report-8.md), 8 Dec: **28 of 28 passed, 0 failed, 0 blocked** — VT-19…VT-22
(verification 6's four findings), the three cases the round-12 wording touched (T-01, T-08,
VT-18(c)), the whole regression set R-1…R-6 and the main happy paths. Staff side through Claude in
Chrome; phone width 390×844 in the repo's Playwright Chromium, because `resize_window` is still a
no-op in that Chrome window. **No hand checks were left and nothing was blocked.**

**No code changed.** All three of the report's notes from exploring are about the test harness, not
the product, so they were fixed in `test-plan.md` instead:

1. **`proms.SendHour` is 09:00 *at the hospital*,** so on this IST (+5:30) machine the plan's "Run
   as of D + N days at 10:00" is 04:30 in London and opens nothing. The plan's clock note now says
   to pick a time past 09:00 in the hospital's zone (report 8 used 21:00 local), and VT-22's step 2
   says the same.
2. **VT-22's setup races the local jobs timer** (60 seconds, as of real time), so a discharge
   backdated 11 days can be marked Missed before the tester can run the jobs as of 4 days ago.
   VT-22 now gives the order that wins: fill in both forms, then submit the discharge and press
   **Run jobs** straight after.
3. **The "Run as of" `datetime-local` field's value *can* be set directly** (the extension's
   `form_input`, or Playwright's `fill`); only *typing* into it fails. The plan's clock note now
   leads with that, keeping the **Now + N days** buttons as the alternative.

The report's other notes need nothing: the auto-archive's two-run behaviour (exploring 4 and 5) is
T-16's documented behaviour, a patient can't reach another patient's follow-up (7), and the cryptic
"Hospital not found." after signing in as a second staff user in the same browser (6) is one cookie
for the whole browser — cosmetic, not S58's, and now a line in `docs/pending.md`.

### Results (12 Dec, re-run on the finished work)

```
make lint              exit 0 (go vet with the integration tag + tsc --noEmit on all three)
make test              exit 0 (Go every package; web, evaluate, clinical, CDK and conductor suites)
make test-integration  exit 0, every package, no failures
```

`make e2e` wasn't run: nothing in `e2e/` changed this session, and no journey touches the
follow-ups.

### Suggested commits (round 13)

Nothing is added to 1–48. Commit **49** (`S58: docs`) now also carries `test-plan.md`'s three
corrected harness notes, this section, the **Tested 8 Dec** rows in `docs/sessions/README.md` and
`docs/plans/README.md`, C9's Status section, `docs/decisions.md` (the report-8 bullet, the two new
harness gotchas and the corrected `datetime-local` one) and the one new `docs/pending.md` line.

**Still not part of S58:** `tools/conductor/conductor.py` belongs in its own `tools:` commit, and
`docs/sessions/run-state.md` in none.

### Hand checks for Rahul (unchanged)

1. **Nothing is blocked.** Reports 7 and 8 had no blocked cases.
2. **The verifier's question, for one line either way:** an **undo** of the discharge still removes
   an open follow-up even when the patient has already been asked for it (a `missed` or `closed`
   one they were asked for is kept). Left as it is on the verifier's recommendation.
3. **Round 8's open preference still stands:** a held follow-up is looked at again each morning
   (built) versus closing it as soon as the hospital may not ask for it.
4. The three go-live items are unchanged (`pending.md`): the four follow-up templates read as a
   patient, and one real text and one real email.

## Status (12 Dec, round 13) — tested, ready for verification

Test report 8 passed every case and changed no code. The plan status rows, C9's Status section,
`decisions.md`, `pending.md` and `test-plan.md` are updated. `make lint test test-integration` are
green. **Nothing is committed.**
