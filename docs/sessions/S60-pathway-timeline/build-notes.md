# S60 build notes: the care-pathway timeline

**Brief:** [brief.md](brief.md). **Answers:** [answers.md](answers.md) (asked 14 Dec; two sessions, a shared library, all four anchors, information quietly, the opt-out stops questionnaires only).

## Decided by the builder (automatic mode)

1. **Where the code lives.** A new package **`internal/pathway`** holds the steps, the anchors, the kinds, the shape check (`Read`, replacing `proms.ReadPlan`) and the words. **The schedule stays in `internal/proms`** (`Dates`, `Decide`, `NextSend`, S58): it was already written over anchor + offset + window and knows nothing about PROMs, and `pathway` imports `proms` (for the instruments and `Allowed`), so moving it would churn `jobs` and `httpapi` without changing behaviour. That keeps the import direction the brief asks for: `pathway → proms → settings`.
2. **The baseline is a fifth anchor, `baseline`.** S57's baseline is asked *with the HQ* (or once it's sent), not on a date, so it isn't anchor + offset. Keeping it as an anchor value means S57's and S58's behaviour is unchanged and the migration is a straight move. The four dated anchors are `listing`, `poa`, `operation`, `discharge`.
3. **`episode_forms.proms_at` is the step's anchor.** `after_discharge` becomes `discharge`, and `proms_days` now takes −730…730 (negative is before the anchor). Every query that said `proms_at = 'after_discharge'` now says `proms_at <> 'baseline'` — "a questionnaire with dates" — **except** the "PROMs follow-up" mark and worklist, which stay `= 'discharge'` (the brief: the worklist is unchanged).
4. **Steps carry an id** (`steps[].id`, a uuid filled in by `pathway.Read` when the editor doesn't send one). An information step's episode row (`episode_info_items.pathway_step`) and a task step's task (`tasks.created_by_step`) name it, so a step shows its item once, makes its task once, and a change of the dates finds the same row again. Form rows keep S58's key — the questionnaire, the anchor and the days — because a change of procedure must keep a form the patient was already asked for when the **new** pathway asks the same questionnaire at the same time point (S58 verification 6), and that is true across different step ids.
5. **The job kind is renamed `proms_followup` → `pathway`** (`jobs.AddPathwayJob`, `FinishPathwayJob`, `Runner.pathwayJob`): it now opens questionnaires at any anchor and makes the task steps' tasks, so the old name would be wrong.
6. **The opt-out covers every scheduled questionnaire**, before the operation as well as after discharge, not only the after-discharge ones. Answer 5 distinguishes *kinds* (questionnaires vs information vs tasks), not time points, and one switch per episode is what the patient's button says. Information and tasks are untouched, as answer 5 says. The **"coming after your operation" line stays about recovery only** (`has_follow_ups` is still `proms_at = 'discharge'`). **The button is "Stop these questionnaires"** and is offered for any of them (fix round 1, F3): keeping it to recovery left a patient asked a questionnaire a fortnight before their operation with no way to stop it, while the hospital's own message told them to choose it by name.
7. **`proms_with_hq` moved onto the pathway** (the brief's default), because it is a property of how that pathway asks its baseline, not of the procedure.
8. **The episode's Pathway panel keeps the route `GET …/episodes/{eid}/proms`** (audited `proms.list`), widened to carry `steps`. A new path would have cost an audit action and a round of churn for no behaviour.
9. **Admission is not an anchor** (answer 3 names listing, the POA date, the operation and discharge), so the Admit move and its undo schedule nothing.
10. **A step whose anchor date isn't known writes nothing at all** — no form row, no information row. "Waits for the operation date" is read from the episode's own steps, so there is never a row the patient could see early.
11. **Removing an information item takes its step off that episode** (`DropPathwayInfoSteps`). Without it, a clinician's Remove (S36) was undone by the next re-scheduling — a corrected operation date put the video back. The trust's pathway is untouched, so new episodes still get the step.
12. **A re-scheduling touches only the questionnaires whose dates really move:** `AddFollowupForm`'s `DO UPDATE` fires only when the version or the dates differ, so correcting the POA date on a discharged episode doesn't write "2 PROMs follow-ups scheduled" into the General notes, and a discharge doesn't restart a questionnaire before the operation that is already over (fix round 1, F4 and F5).

## Steps

- [x] `internal/pathway`: steps, anchors, kinds, `Read`, `Anchors.Dates`/`Day`, the words. Unit tests.
- [x] Migration `00050_pathways.sql`: the `pathways` table, `procedures.pathway_id`, each procedure's plan moved to its own pathway, `episodes.pathway`, the anchors on `episode_forms`, `episode_info_items.shown_from`/`pathway_step`, `tasks.created_by_step`, the job kind. Up and down both run.
- [x] Queries: `db/queries/pathways.sql`; `procedures.sql`, `proms.sql`, `jobs.sql`, `information.sql`, `accounts.sql`, `episodes.sql` updated.
- [x] `httpapi/pathway_episode.go`: `copyPathway`, `swapPathway`, `scheduleSteps` (forms, information, the job), the Pathway panel's step views, the General notes.
- [x] `httpapi/pathways.go` + the router: `/api/o/{oid}/pathways` GET, POST, PATCH.
- [x] `procedures.go`: `pathwayId` in place of the plan.
- [x] `episodes.go`, `statuses.go`: scheduling at creation, on a change of procedure or dates, and on the discharge and its undo.
- [x] `jobs/pathway.go`: the task steps, the renamed job.
- [x] `information.go`: `shownFrom` for staff, and the patient sees an item only from its day.
- [x] The seed: Trust A's two pathways.
- [x] Integration tests: `pathways_integration_test.go` (the five cases for the routes, the stale save, the procedure's picker and a retired pathway) and `pathway_steps_integration_test.go` (a step before the operation made at listing and opened on its day; a moved and a cleared operation date; a step that waits; information on its day and not before; one task per task step; the opt-out stopping the questionnaires only). S57's and S58's tests were rewritten to build a pathway and point a procedure at it — unchanged in meaning. `internal/apitest`'s `TestPathwaysMigration` checks migration 00050 both ways.
- [x] `packages/clinical`'s `pathway.ts` (the step type, the anchors, the kinds and the words, replacing `promsPlan.ts`) and the web app: the **Care pathways** page, the procedure's pathway picker, the episode's **Pathway** panel, "Shown from" on the staff Information list and the patient's home telling a pre-operative questionnaire from a recovery one.
- [x] `make lint`, `make test` and `make test-integration` pass.
- [x] Docs: CLAUDE.md, decisions.md, pending.md, the sessions README row.
- [x] `test-plan.md`.

## What changed, file by file

**Go**

| File | What |
| --- | --- |
| `internal/pathway/pathway.go` (+ test) | The steps, the five anchors, the three kinds, `Read` (the shape check, replacing `proms.ReadPlan`), `ForEpisode`, `Allowed`/`Baselines`/`FormSteps`, `Anchors.Dates`/`Day`, and the words. |
| `internal/proms/plan.go`, `schedule.go` | `plan.go` is gone (its limits moved to `pathway`), and so are `FollowupLines` and the dead `proms.Discharge` (both deleted in fix round 2, where they were found still in the tree). `Dates`, `Decide`, `NextSend`, the statuses and the reasons stay. |
| `db/migrations/00050_pathways.sql` | The `pathways` table, `procedures.pathway_id`, the plans moved, `episodes.pathway`, the anchors and negative days on `episode_forms`, `episode_info_items.shown_from`/`pathway_step`, `tasks.created_by_step`, the job kind. Down puts it all back. |
| `db/queries/pathways.sql` | The library's CRUD, the episode's copy, and the information and task step writes. |
| `httpapi/pathways.go` | `/api/o/{oid}/pathways` GET, POST, PATCH. |
| `httpapi/pathway_episode.go` | `copyPathway`, `swapPathway`, `scheduleSteps` (forms, information, the job), `pointPathwayJob`, the Pathway panel's step views, the General notes. (It replaces `proms_episode.go`.) |
| `httpapi/proms_followups.go` | Only the opt-out, the resume and closing the questionnaires now; the scheduling moved out. |
| `httpapi/procedures.go` | `pathwayId` in place of the plan; `checkProcedurePathway`. |
| `httpapi/episodes.go`, `statuses.go` | `scheduleSteps` at creation, on the PATCH and on the discharge and its undo. |
| `httpapi/information.go` | `shownFrom` for staff; the patient sees an item only from its day. |
| `jobs/pathway.go`, `jobs.go` | The renamed job, with `stepTasks`. |
| `cmd/seed/main.go` | Trust A's two pathways (matched by name, so the migration's own are the ones updated). |

**TypeScript** (Rahul reads Go, not TypeScript, so here is what to look at)

- `packages/clinical/src/pathway.ts` — the step type and **all the words a clinician reads** ("14 days before the operation", "Waits for the operation date", "Nurse team: Ring the patient"). It mirrors `internal/pathway`'s own words, and `pathway.test.ts` pins every one of them. Nothing here talks to the server.
- `apps/web/src/features/pathways/pathways.ts` — the API types and the editor's menus (which questionnaire, which video, which hospitals won't use a step). Pure functions, unit-tested.
- `apps/web/src/features/pathways/PathwaysPage.tsx` — the page: the list (new, rename, retire) and the step editor. Each step is a card of menus and number boxes; nothing is worked out here that Go doesn't check.
- `apps/web/src/features/episodes/PromsPanel.tsx` — the card is now headed **Pathway** and lists the steps above the questionnaires.
- `apps/web/src/features/procedures/ProceduresPage.tsx` — the PROMs plan editor is gone; a **Care pathway** menu is in its place.

## Not S60's, found and fixed while running `make e2e`

`make e2e` was **not run in S58 or S59** (both sessions' build notes say so, because nothing in
`e2e/` changed). Running it here found **`test_j6_onboarding.py::test_a_trust_admin_gives_one_hospital_its_own_settings`**
failing since **S58**: it asserts on `get_by_label("PROMs")`, which Playwright matches as a
substring, and S58 added "PROMs follow-up text message" and five more settings to the same page, so
the locator resolved to 14 elements. Fixed with `exact=True`; no product code changed.
`test_audit.py::test_another_trusts_admin_sees_nothing_of_trust_a` failed once in the same run and
passed on its own and in every run since — it reads the whole trust's audit CSV, so it is sensitive
to what other journeys left behind.

## Checked in a real browser

The brief rules out new e2e journeys for the timing ("end-to-end tests don't time-travel"), so the
new pages were checked with a **throwaway** Playwright test, run against `make dev` and then deleted:

- the Care pathways editor adds an **information** step (7 days before the operation) and a **task**
  step, moves the task to "1 day before the POA date", saves, and the list says "2 steps";
- an episode on a pathway with all three kinds draws the **Pathway** card with "14 days before the
  operation", "7 days before the operation", "Ring the patient, 2 days after discharge" and "Waits
  for discharge".

J15's own pathway-editor case (the numbers out of range) is committed, as it replaces S57's.

## Hand checks for Rahul

None so far. The timing is all behind the QA clock (`/qa/jobs`), so a tester can reach every case.

## Test results (14 Dec 2026)

```
make lint              clean (go vet with the integration tag, tsc in every workspace)
make test              Go: every package ok; Vitest: 53 files / 559 tests (web), 2 / 31 (evaluate), 36 / 762 (clinical)
make test-integration  every package ok (a fresh database per test)
make e2e               137 passed, 5 skipped, with one test of S58's fixed (see above)
```

**Re-checked by a fresh builder (14 Dec, resumed):** the previous builder had finished every step and the test plan but
left no status line. `make lint`, `make test` (Go all ok; Vitest 559 + 31 + 762; CDK 148; conductor 48) and
`make test-integration` (every package ok, no FAIL) were run again from the same tree, all green. Nothing changed.

## Suggested commits

One per step, each with its tests:

1. `api: the care-pathway timeline's steps, anchors and kinds (S60)` — `internal/pathway` with its unit tests, and the schedule left in `internal/proms`.
2. `db: pathways, and every PROMs plan moved onto one (S60)` — migration 00050, `db/queries/pathways.sql`, the query changes, the generated `internal/db`, and `TestPathwaysMigration`.
3. `api: the pathway library's routes (S60)` — `httpapi/pathways.go`, the router, the procedures' `pathwayId`, and `pathways_integration_test.go`.
4. `api: an episode's steps, scheduled from its own dates (S60)` — `httpapi/pathway_episode.go`, the episode creation, PATCH and status hooks, the information day, `jobs/pathway.go`, and `pathway_steps_integration_test.go` + `pathway_notes_test.go`.
5. `web: the Care pathways page and the episode's Pathway panel (S60)` — `packages/clinical/src/pathway.ts`, `apps/web/src/features/pathways/`, the procedure's picker, the panel, the route and the nav.
6. `seed: a care pathway per joint replacement (S60)` — `cmd/seed`, with its tests.
7. `docs: S60, the care-pathway timeline` — CLAUDE.md, decisions.md, pending.md, the sessions README, the build notes and the test plan.
8. `e2e: J15's pathway editor, and S58's PROMs settings locator` — `e2e/journeys/test_j15_proms.py` and `test_j6_onboarding.py`.

Fix round 1 (test report 1) folds into the commits above where it touches the same files. If Rahul
would rather keep it apart, it is:

9. `api: a re-scheduling leaves the questionnaires it doesn't move alone (S60 report 1)` — `db/queries/proms.sql`, the generated `internal/db`, `httpapi/pathway_episode.go`'s `formsNote`/`askedDays`, `pathways.go`'s own stale message, `pathway_notes_test.go`, `pathway_steps_integration_test.go` and `at24`.
10. `api: what a questionnaire before the operation tells the patient (S60 report 1)` — `internal/settings`'s four PROMs templates, `db/queries/accounts.sql`'s `has_open_proms`, `httpapi/accounts.go`.
11. `web: the step's Days box, the Pathway card's words and the patient's stop button (S60 report 1)` — `features/pathways/`, `features/episodes/promsWords.ts`, `PromsPanel.tsx`, `EpisodePage.tsx`, `features/patient/`, `features/qa/jobsTime.ts` and their tests.
12. `api: the words for a questionnaire that isn't a follow-up, and plan.go deleted (S60 report 2)` — `internal/proms/schedule.go` (the reasons, the header), `internal/proms/plan.go` and `plan_test.go` deleted, `internal/jobs/pathway.go`'s send lines, `httpapi/pathway_episode.go`'s `timePoints`, and their tests.
13. `web: what a stopped questionnaire says to the patient and to staff (S60 report 2)` — `features/patient/followups.ts`, `features/episodes/promsWords.ts`'s `stoppedBanner`, `PromsPanel.tsx` and their tests.

## Fix round 1 (test report 1, 15 Dec 2026)

Report 1: 13 passed, 2 failed (T-06, T-09), 2 blocked (T-11, R-06), with 12 findings F1–F12.
Every Fail is fixed test-first below. The two Blocked cases and three findings are **not code
changes**, with the reason under "Reported, but not changed".

| Finding | What was wrong | The fix | Test |
| --- | --- | --- | --- |
| **F1** (Major) | Typing `-14` over the selected `-7` in a step's **Days** box left `014` and saved **0**. Mantine's `NumberInput` reports the **string** `"-"` while a number is still being typed, and `typeof v === "number" ? v : 0` turned that into 0, which then replaced what the box showed. | `pathways.ts`'s `typedNumber`/`numberShown` keep the half-typed text and leave the step alone until a real number arrives; `PathwaysPage.tsx`'s new `StepNumber` holds that text, and leaving the box half-typed puts the fallback in, so what is saved is always what is shown. Both number boxes use it. | `pathways.test.ts` (3 cases, including typing `-14` over `-7` keystroke by keystroke) |
| **F2, F3** (Major) | The message for a questionnaire asked **before** the operation said "how you are getting on **since your operation**" and told the patient to choose "Stop these follow-up questionnaires", a button their home didn't have (it was shown only for a recovery follow-up), so there was **no way at all** for them to stop it. | The four `templates.proms*` defaults name no point in the care any more and point at the button by the name it really has; the patient's home offers the stop whenever **anything the opt-out would reach** is waiting (Go's new `promsStoppable`, the home query's `has_open_proms`: any open scheduled questionnaire, one before the operation counting once the patient has really been asked for it), and the button is **"Stop these questionnaires"** on both the home and the staff panel. | `TestStepBeforeTheOperation` (the home offers it, the patient stops them) |
| **F4, F5** (Minor) | Discharging said "PROMs follow-up removed with the discharge. **3** questionnaires scheduled…" when it had scheduled 2 and removed none, and it put a questionnaire before the operation that was already **Missed** back to **Not due**, so the job wrote the missed note a second time. `DeleteUnstartedFollowupForms`'s `keep` spared only the rows the patient had already been asked for, so a never-asked one at a time point the schedule still wants was deleted and written again. | `keep` now spares **every** row at a time point still wanted, and `AddFollowupForm`'s `DO UPDATE` fires only when the version or the **dates** really move — so a re-scheduling that doesn't touch a questionnaire leaves its status and its General notes alone. The undo still passes no keys, so every unstarted form goes with the discharge that dated it. | `TestADischargeLeavesTheEarlierQuestionnairesAlone` |
| **F6** (Minor) | A stale save on the Care pathways page answered "This **episode** changed since you opened it." | `pathways.go` has its own `pathwayStale`, as the document templates do. | `TestPathways/a stale save is refused` |
| **F7** (Minor) | General notes and `/qa/jobs` called a questionnaire before the operation a "PROMs follow-up". | The delete returns what it removed (anchor and days), so `formsNote` words the removed ones as it words the made ones (`allAfterDischarge`); `/qa/jobs` says "questionnaires asked for / reminded". | `TestFormsNote` (2 new cases), `TestClearingTheOperationDateSaysQuestionnaire`, `jobsTime.test.ts` |
| **F8** (Cosmetic) | The Pathway line for a questionnaire the patient had already been asked for moved with a corrected operation date while the form card below kept its real date. | The panel reads the step days with `askedDays`: a form with an `opened_at` gives its step its own day, which is the scheduling rule itself. | `TestMovingTheOperationDateMovesTheSteps` (the panel's day) |
| **F9** (Cosmetic) | A step asked with the HQ read "— Waits". | `stepWhen` moved to `promsWords.ts` and says nothing for a baseline: it waits for nothing, and the step's own words already read "with the HQ". | `promsWords.test.ts` (every kind and state) |
| **F10** (Cosmetic) | "Pathway, step 2" counted the array, not the cards on the screen. | The editor sends the steps in the order it draws them (`inOrder`), and a card's test id is its position. | the order is `inOrder`'s, pinned by `pathway.test.ts` |
| **F11** (Cosmetic) | Removing an information item left its step on the Pathway card until a reload. | The episode page reads the Pathway card again after any Information change, as it does after a status change. | `TestRemovedInformationStaysRemoved` already covers the server's side |

**Also fixed, found while fixing (the same family as F7, which the tester didn't reach):** the
General notes line for a questionnaire the patient **completes** said "(180 days after discharge)"
whatever its anchor, so one asked 14 days before the operation was written up as one asked 14 days
after discharge. `promsTimeWords` now uses the step's own words (`pathway.TimeWords`), keeping S57's
"before the operation" for a baseline; `TestPromsTimeWords` covers every anchor.

**Also fixed, found while fixing:** `at24` in the integration tests (S58's helper) was noon UTC, but a
step whose due moment has already passed is pointed at **now**, so on a machine whose UTC time is
past noon a run "on that day" was before the job's own `run_at` and did nothing.
`TestTaskStepMakesOneTask` and `TestOptOutStopsTheQuestionnairesOnly` failed from 12:00 UTC onwards
— which is why report 1 (written on a machine 5½ hours ahead) and the first run of this fix round
disagreed. `at24` is never earlier than the real clock now.

### Reported, but not changed

1. **F12 — "the Team menu is empty" in the Tasks panel (blocked R-06).** Not a fault: that menu is a
   Mantine `NativeSelect`, a real `<select>`, whose list is drawn by the operating system and so
   can't be screenshotted or opened with ArrowDown by the tester's tools. Its three options are in
   the page, and the committed journey
   `e2e/journeys/test_tasks_worklists.py::test_a_task_puts_the_episode_in_open_tasks_until_it_is_done`
   adds a task by hand with `select_option("Anaesthetist")` and passes. The test plan now says to
   choose it as a native dropdown.
2. **F7's ISO dates in the General notes** ("Planned procedure date set to 2027-02-13"). Not S60's:
   `episodes.go`'s `changes` has written dates that way since **S19** (21 Oct), on every episode in
   the app. Writing them as the app writes them elsewhere means a locale, which lives only in config
   (A-20), so it is a change of its own; it is now in [pending.md](../../pending.md).
3. **"One more short questionnaire" over two rows** ("found while exploring" 4). Expected: the
   heading counts the ones still to answer, which S58 verification 4 asked for ("once they are all
   sent it says plainly that they were asked before the operation"), and `followups.test.ts` pins
   both. One row under it is marked **Sent**, so "one more" is true.

### The two e2e failures, and why neither was the code

`make e2e` after the fixes was **1 failed, 138 passed, 5 skipped**:
`test_j15_proms.py::test_the_proms_card_follows_a_change_of_procedure`, which moves an episode from
*Total hip replacement* to *Total knee replacement* and expects the Oxford **Knee** Score. It failed
because **T-08 of the manual round left the seeded procedure *Total knee replacement* pointing at the
*Total hip replacement* pathway** (the tester says so in report 1's test data), and that same database
is what `make dev` and the journeys use. `make seed` puts it back (it resets `pathway_id` and the
demo pathways' steps), and the journey passes. The test plan's setup already says to run
`make migrate seed`; **T-08 now ends by pointing the knee procedure back at its own pathway**, so a
later e2e run isn't left broken.

A full run after that re-seed was **1 failed, 138 passed, 5 skipped** again, this time
`test_j8_reminders.py::test_j8_reminders_then_not_responding` (S16's, nothing to do with pathways).
Also the database, not the code: one QA run as of 7 days ahead makes every idle episode archive-due,
and `ClaimDueJob` runs the **auto-archives first** (S22 test report 1, F-2) while `maxPerRun` is 500 —
`POST /api/qa/jobs/run` answered `jobs: 499, autoArchives: 477`, so the journey's own "not responding"
job never got a turn. Running the jobs once more drains the backlog and the journey passes. Noted in
[pending.md](../../pending.md).

**So the full suite is green apart from two local-environment artefacts, each shown to pass once the
artefact is cleared**; `make e2e` is worth one more run on a freshly seeded database before the
verification.

### Hand checks for Rahul (from report 1)

1. **T-11, phone size (390×844).** The tester's window would not resize. The patient's home,
   Information and an open questionnaire at phone width are a hand check (or Playwright at 390×844;
   J3b already runs the patient's HQ at that size).

### Test results (fix round 1)

```
make lint              clean
make test              Go: every package ok; Vitest 564 (web), 31 (evaluate), 762 (clinical); CDK 148; conductor 48
make test-integration  every package ok, no FAIL (run again after every Go change)
make e2e               see below
```

**What `make e2e` covers here.** `make dev` starts the API with `go run`, so the server the journeys
talk to is the binary the conductor started **before** these fixes: the web changes are live (Vite
reloads them) but the Go ones are not. The Go side is covered by `make test-integration`, which
builds and runs a fresh binary per test, and the conductor restarts the app before the next test
round, so the tester sees the new code.

## Fix round 2 (test report 2, 15 Dec 2026)

Report 2: **17 passed, 0 failed, 0 blocked.** Every one of report 1's findings F1–F12 was re-checked
and is fixed or confirmed not-a-fault, and nothing regressed. **No test case failed, so nothing had
to be fixed** — what follows is the three wording faults the tester found while exploring (its items
1, 2 and 3), each the same family as F2, F7 and F9, which Rahul had already agreed to fix, plus one
piece of dead code this session's own refactor left behind.

| Found | What was wrong | The fix | Test |
| --- | --- | --- | --- |
| Exploring 1 (cosmetic) | A step 1 day after discharge wrote "PROMs follow-up scheduled: **1 days** after discharge", beside a Pathway card that read "1 day". The compact after-discharge wording puts one unit after the whole list of days, and that unit was always the plural. | `timePoints` takes the singular for the one list that needs it: a lone 1. | `TestFormsNote` ("one day after discharge", "one day and more") |
| Exploring 2 (cosmetic) | The questionnaire panel read "Opted out: the patient stopped the **follow-up** questionnaires" and the General notes "The **follow-up message** for EQ-5D-5L (14 days before the operation) was sent…" on an episode whose only dated questionnaire was **before** the operation. | `proms.ReasonPatientOptOut`/`ReasonStaffOptOut` say "these questionnaires"; the job's lines are "The message for …" and "The reminder for …" (each one's own time point is already in `namesOf`). | `TestReasonsNameNoPointInTheCare` (no reason names a point in the care, as the four templates' test does), and the three integration assertions on the send lines |
| Exploring 2, the panel's banner (cosmetic) | The staff panel's banner read "**Follow-up questionnaires** stopped by the patient on 15 Dec 2026." directly above a button saying "Stop these questionnaires". | The words moved into `promsWords.ts` as `stoppedBanner`, so they can be tested: "Questionnaires stopped by <who> on <day>: <reason>", and a reason that ends in a full stop no longer gains a second one. | `promsWords.test.ts` ("says who stopped an episode's questionnaires, without calling them follow-ups") |
| Exploring 3 (cosmetic) | The patient's home said "These questionnaires have been stopped." as the row's own line and again, in full, as the card's line under it. | `followupNote` says nothing for a stopped row: its badge already reads **Stopped**, and `stoppedNote` explains it once. It would also be wrong on a row left over after the hospital has started them again. | `followups.test.ts` (the row's note, and "never tells the patient they asked for the stop", now pinned on `stoppedNote`) |
| Dead code (builder) | `internal/proms/plan.go` (`ReadPlan`, `Line`, `EpisodeLine`, `ForEpisode`, `Baselines` and the plan's limits) and `schedule.go`'s `FollowupLines` were left behind when `internal/pathway` replaced them: nothing but their own tests used them, and these build notes already said plan.go was gone. | Deleted, with their tests. `schedule.go`'s header no longer says discharge is the only anchor built, and its dead `proms.Discharge` went with them (`pathway.Discharge` is the one in use). | `go build ./... && go vet ./...`, and every package's tests |

### Reported, but not changed

1. **"Follow-up questionnaires stopped / started again" in the General notes** (part of exploring 2).
   The test plan's out-of-scope list names these two lines, so they keep S58's wording; the panel's
   own words and the send line, which it doesn't excuse, are fixed above.
2. **The Care pathway and Questionnaire menus can't be filtered by typing** (exploring 4). Not in
   the brief: both are Mantine `Select`s with `searchable` off, as the trust's other pickers are.
   Worth a line in `pending.md` rather than a change here; the list is sorted and short in a real
   trust (this database has ~35, nearly all e2e leftovers).
3. **Check-ins left over from earlier rounds are offered** (exploring 5). Expected: `make seed` adds
   data, it never removes a trust's own questionnaires. The test plan's wording is corrected.
4. **Nothing else.** Exploring 6 and 7 are confirmations, not faults.

### Test results (fix round 2)

```
make lint              clean
make test              Go: every package ok; Vitest 564 (web), 31 (evaluate), 762 (clinical); CDK 148; conductor 51
make test-integration  every package ok, no FAIL
make e2e               1 failed, 138 passed, 5 skipped (17m16s) — see below
```

**The one e2e failure is the local database, not the code** (the same one round 1 saw, now with a
cause): `test_audit.py::test_another_trusts_admin_sees_nothing_of_trust_a` reads Trust A's **whole
audit CSV** through `support.py`'s `stream_find`, whose socket timeout is 120 seconds. This database
holds every row every journey has ever written, so at the end of a full run the read times out
(`TimeoutError: timed out` inside `socket.recv_into`). **Re-running `journeys/test_audit.py` on its
own: 6 passed in 83 s.** Nothing in the audit export has changed since S11; it is in
[pending.md](../../pending.md) in case a real trust's log ever grows that way. The run was made
against the conductor's `make dev`, so the web changes were live in it and the Go ones were not (the
Go side is `make test-integration`, a fresh binary per test).

### Hand checks for Rahul

1. **T-11, phone size (390×844) in Chrome.** Still the one thing neither round could do: the
   tester's `resize_window` reports success while Chrome stays at 1512×805. All three phone-size
   cases passed in the repo's own Playwright at 390×844 (report 2's hand checks), and J3b runs the
   patient's HQ at that size, so this is a look, not a gap in cover.

## Finish (15 Dec 2026)

- **No plan row to update:** S60's plan column is "—" (PB-741, not one of C1–C10), so
  [docs/plans/README.md](../../plans/README.md) has nothing for it; C9 was already marked Done by S59.
  PB-741's own paragraph in [the sessions README](../README.md) is where S60 and S61 are tracked, and
  the brief says to mark PB-741 in Jira only **after** S61.
- **The session's row is now Tested** in [docs/sessions/README.md](../README.md), naming both reports
  and fix round 2.
- **The wiki is updated** (the `/update-wiki` work, done directly): a new §2 entry in
  [decisions.md](../../decisions.md) ("nothing an episode's questionnaires say names a point in the
  care"), three cosmetic items plus the audit-CSV timeout in [pending.md](../../pending.md), and
  [CLAUDE.md](../../../CLAUDE.md) corrected where it still named `FollowupLines`,
  `internal/jobs/proms.go` and the job kind `proms_followup`, and widened to say the closed reasons
  keep the templates' rule.
- **Next:** `/verify-session S60`.
