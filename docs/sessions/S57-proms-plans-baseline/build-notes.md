# S57 build notes

**Started 28 Nov 2026.** Rahul's answers: [answers.md](answers.md) (answer 4 changed the brief: the baseline is asked inside the HQ by default).

## Design (the builder's, from the brief and the answers)

- **The plan** (`procedures.proms_plan`, a JSON array, and `procedures.proms_with_hq`):
  - each line is `{"instrument": "oxfordhip", "at": "baseline"}` or `{"instrument": "eq5d5l", "at": "after_discharge", "days": 180, "window": 28}`; a trust's check-in is `{"checkIn": "<questionnaire id>", "at": "after_discharge", …}`.
  - `proms_with_hq`: "Ask with the HQ" (true, the default) or "Ask separately after the HQ is sent".
  - The shape check is Go's alone (`internal/proms` `ReadPlan`, a 400 naming the line); `packages/clinical`'s `promsPlan.ts` holds the line's type and words.
- **An episode** copies the plan (`episodes.proms_plan`, `episodes.proms_with_hq`), each line marked `notAllowed` where the hospital may not use it then (answer 3). Each **baseline** line allowed there becomes an `episode_forms` row of kind `proms`, on the instrument's current published platform version (published from Go's locked JSON the first time, as assessments are).
- **A change of procedure** deletes the PROMs forms nobody has started and adds the new plan's (a started one stays, and isn't added twice).
- **The patient (answer 4):** "Ask with the HQ": the HQ's form lists the PROMs as its last sections, optional, and one Send sends the HQ with every PROMs form started. A PROMs form not started (or "Ask separately") is shown on the home card once the HQ is sent, and opens in the same form screens on its own. Pre-filled by key (then by exact wording) from this episode's HQ, with S25's card and markers.
- **The score** is worked out by the evaluate service (a new operation, `proms`) on send and stored in `form_outputs`.

## Steps

1. [x] The plan's shape: `internal/proms/plan.go` (and `promsPlan.ts`'s type and words); the evaluate service's `proms` operation and Go's client.
2. [x] Migration 00047; the procedures POST/PATCH take `promsPlan` and `promsWithHq` (five cases).
3. [x] New episode and change of procedure: the plan copy and the baseline forms (integration).
4. [x] The PROMs form routes, the patient's and Fill in for the patient's; the HQ's Send with its PROMs; the score on send (five cases each).
5. [x] The staff PROMs panel route and the episode GET's `promsOn`.
6. [x] Web: the procedure's plan editor; the patient's home and form; the episode's PROMs panel.
7. [x] Seed (hip and knee replacement plans); J15; docs.

## Decided by the builder

Recorded in decisions.md ("S57 built"):
- a check-in is asked after discharge only; a baseline has no days or window;
- the plan's shape is checked by Go alone (the editor builds lines from menus);
- the PROMs forms reuse the HQ's handlers and form screens, with `{pfid}` (the patient's file download already uses `{fid}`);
- inside the HQ, each PROMs form stays its own form, and the HQ's Send sends each one started;
- a baseline is pre-filled from the episode's HQ on each open while it has no answers (not once per form);
- the score is the evaluate service's new `proms` operation, stored in `form_outputs`.

## Differences from the brief

- **Answer 4 changed the brief:** the baseline is asked inside the HQ by default, chosen per procedure ("With the HQ" or "Separately, once the HQ is sent"); the brief's (a) is the second.
- **Not built:** the HQ's reminders don't mention a baseline not yet completed (question 5 (a)); no `episode_hq` view (the brief said "consider": nothing needed it).
- **The seed** adds a **Total knee replacement** to Trust A (the brief's "a hip replacement and a knee replacement"; Trust A had only Knee arthroscopy). No hospital is opted in by the seed; J15 opts A1 in and puts it back.
- **A check-in as a baseline line is refused** (after discharge only), so S57's forms are all licensed instruments; the form and panel queries give a check-in of several sets a row per set, ready for S58.

## TypeScript for Rahul to review

- `packages/clinical/src/promsPlan.ts`: the plan line's type and its words (`lineTimeWords`: "180 days after discharge (open for 28 days)"), and `withTime`, which moves a line between before the operation and after discharge (adding the defaults 180 and 28, or dropping them).
- `packages/clinical/src/evaluate.ts` `evaluateProms`: checks the input's shape and returns `promsResult` (S56's scoring) with the evaluator's version; `apps/evaluate/src/handler.ts` serves it as the `proms` operation.
- `apps/web/src/features/patient/PatientHQ.tsx`: the HQ's PROMs sections. They're extra sets kept apart from the HQ's own (`promsSets`, `hqOnly`), so the HQ's conditions, earlier-set scores, "x of y complete" and Send never see them; each saves on its form's own path (`formPath`). `openSet` loads the HQ again before opening one not started, so Go pre-fills it from the HQ's answers just saved.
- `apps/web/src/features/procedures/` (`ProceduresPage.tsx` `PromsPlan`, `promsPlan.ts`), `features/episodes/PromsPanel.tsx` with `promsWords.ts`, `features/patient/PatientHome.tsx` `HomeProms`: forms and lists over Go's data.

## Found by hand before testing (fixed test-first)

- **"150" in EQ-5D-5L's "Your health today" was stored as 15.** The patient's form saves the answers as they're typed, and SurveyJS refuses a number outside a box's limits and keeps the last one it took ("1", "15"). So the section showed Complete with 15. Fixed: a PROMs section's content goes through `withTypedNumbers` (`packages/clinical` `proms.ts`): the box's min and max become a check, so 150 is stored as typed, the box says "Please write a number from 0 to 100.", the section isn't complete, and the score doesn't count it. Tests: `proms.test.ts` ("withTypedNumbers"), J15 (150 refused at phone size).
- **A "Your questionnaires" button on the thank-you card** duplicated the link at the top (J9 found two); removed.

## Test report 1 (28 Nov): 21 passed, 2 failed (both fixed test-first)

- **F1: out-of-range days or window were clamped, not refused.** Mantine's NumberInput clamps to its min and max on blur, so 800 became 730 and Go's message never showed. Fixed: `clampBehavior="none"` on both boxes (`ProceduresPage.tsx`), so Go's check is the only one. Test: J15 `test_the_plan_editor_shows_gos_messages_for_numbers_out_of_range` (800 and 0 kept as typed, Go's two messages, nothing saved).
- **F2: the PROMs card was stale after a change of procedure.** The card is read once (each read is an audit row) and wasn't read again after Save. Fixed: `EpisodePage.tsx`'s Edit procedure `onSaved` reloads the card too (while PROMs are on). Test: J15 `test_the_proms_card_follows_a_change_of_procedure` (the knee forms at once, no Oxford Hip Score, then Fill in for the patient opens the Oxford Knee Score).
- **Exploring 2 and 3, fixed:** the Fill in for the patient banner on a PROMs form names the questionnaire, not "health questionnaire"; "0 of 1 section complete" is singular for one section, also in the HQ (J3b's three lines updated). Tests: the F2 journey above; J3b.
- **Not changed:**
  - Exploring 1 (a second Send fired from the page's script shows "already been sent"): the dialog's button is `loading` while sending, which disables it, so a mouse double-click sends once; Go refuses a second send and nothing is duplicated.
  - Exploring 4–6 are observations working as planned (listed under the test plan's Out of scope).

- **After the fixes:** `make lint test` passed (Vitest web 505, evaluate 31, clinical 728; CDK 148); `make test-integration` passed (every package `ok`); `make e2e` against Rahul's `make dev`: **133 passed, 5 skipped** (J15 now has 3 journeys).

## Verification 1 (28 Nov): needs fixes (both fixed test-first, 29 Nov)

- **Finding 1: the Send dialog said an untouched, pre-filled PROMs form "is sent too".** Fixed in the browser: `promsStarted` uses `setStarted` (Go's `started`, with the revision the server last confirmed). Go was right and isn't changed. Tests: `prefill.test.ts` "setStarted"; J15 `test_a_prefilled_baseline_nobody_touched_isnt_said_to_be_sent` (new `e2e/data/hip-hq.json`); `TestHQSendLeavesAnUntouchedPrefilledPromsFormOpen` (untouched stays open; its card answered, it's sent), which passed before the fix too: it pins Go's rule.
- **Finding 2: a PROMs form sent at the same moment made the HQ's Send a 500.** Fixed: `sendStartedProms` skips `errAlreadySent`. Test: `TestHQSendSkipsAPromsFormSentMeanwhile` (a real race in a fixed order, with `meanwhile`; it got the 500 before the fix).
- **`audit.go` run through gofmt** (S57's build had left it unformatted).
- **Notes 3 to 7:** not fixed; in pending.md ("From S57's verification 1"), 3 and 4 for S58.
- **TypeScript for Rahul to review:** `setStarted(revision, prefill)` is one line, migration 00026's formula: `revision > (pre-filled ? 1 : 0)`, or the card's button pressed.
- **After the fixes (29 Nov):** `make lint test` passed (Vitest web 507, evaluate 31, clinical 728; CDK 148); `make test-integration` passed (every package `ok`); `make e2e` against Rahul's `make dev`, restarted at 10:40 with the Go fix: **134 passed, 5 skipped** (J15 now has 4 journeys). `audit.go`'s gofmt (one comment's spacing) came after the integration run.
- **Commits:** `proms_forms.go`, `audit.go` and the two new Go tests go in commit 3; `prefill.ts`, its test and `PatientHQ.tsx` in 4; J15 and `e2e/data/hip-hq.json` in 5.

## Test report 3 (30 Nov): 12 of 12 passed; F1 from exploring and one answer from Rahul, both built test-first

- **F1: a changed PROMs answer whose save failed was sent as the old answer.** The HQ's own sets hold Send back while a change isn't saved; the PROMs sections, being optional, didn't. Fixed: Send is disabled and the list names the section (`hasUnsavedChange` in `packages/clinical`'s `respondent.ts`, also used by `isSetReadyToSend`; `promsUnsaved` in `PatientHQ.tsx`). Opening a PROMs section no longer reloads the HQ while anything is unsaved, which would have dropped a first answer that failed to save (X01; verification 1, note 5). Tests: J15 `test_a_proms_answer_that_failed_to_save_holds_send_back_and_is_kept`; `respondent.test.ts`.
- **Exploring 1 (Rahul, 30 Nov: yes): an untouched pre-filled baseline follows the HQ.** `prefillProms` fills again a set that's pre-filled and not started (`RefillPromsAnswers`, only if the answers differ; `ClearUntouchedPromsPrefill` when nothing fills it any more); `openSet` loads the HQ again before opening one. Tests: `TestUntouchedPrefilledPromsFormFollowsTheHQ` (changed, cleared, answered again; its own GET and staff's; nothing written when nothing changed; never once the card is answered or it's saved); J15 `test_an_untouched_prefilled_baseline_follows_the_hq`.
- **Exploring 2 and 5:** as planned, or the tester's tool. **3 and 4:** cosmetic, older than S57; in pending.md.
- **TypeScript for Rahul to review:** `hasUnsavedChange(saved, draft)`: there is something on screen, and it isn't what the server has.
- **After these fixes (30 Nov):** `make lint test` passed (Vitest web 507, evaluate 31, clinical 728; CDK 148); `make test-integration` passed (every package `ok`); the whole e2e suite, run against a second copy of the app with the new code (API 8082, web 3001, the same database, because Rahul's `make dev` still had the old Go): **135 passed, 1 failed, 5 skipped**. The failure was `test_audit.py::test_another_trusts_admin_sees_nothing_of_trust_a`: Trust A's audit CSV download passed its 120 s limit (the local audit log is 913 MB) while the Go suites ran at the same time. On its own it passed on the new code (96 s) and on the old (74 s); a third run timed out at 30 s publishing its HQ, with the machine's load average at 12.5; then the whole file passed on the new code (6 of 6). Not S57's code.
- **Commits:** the new queries, `sqlc` output, `proms_forms.go` and the Go test go in commit 3; `respondent.ts` and its test, and `PatientHQ.tsx`, in 4; J15 in 5.

## Test report 6 (4 Dec): all passed, 11 of 11 (retest after verification 2)

- T-24 (new) and T-04, T-09, T-13, T-15, T-19, T-22, T-23, R-1, R-3 all passed on `make dev` restarted 4 Dec 15:18. No app code changed.
- **A later whole e2e run** on the second copy (1 Dec code): 135 passed, **1 failed**, 5 skipped (20 min 47 s); the one failure is again the audit CSV past its 120 s limit (`test_another_trusts_admin_sees_nothing_of_trust_a`, reading Trust A's whole log), as in the run above. Still the local database's size most likely (1 GB audit log); not proven until a run on a fresh database.
- **From exploring** (none a failure; all in pending.md): 1, the card's spinner shows on Check each answer whichever button was pressed (older than S57, seen longer now that Everything is still correct waits for the reload); 2, **for Rahul**: All sections pressed while a baseline loads shows the list, then the baseline opens anyway; 3, EQ-5D-5L's Your health today shows two messages for -5 (S56's survey). 4 and 5: as expected.

## Verification 2 (1 Dec): three findings, fixed test-first (for retest)

- **1: a baseline opened by "Everything is still correct" could hold an answer already changed in the HQ.** `openNext` opened the next section without loading the HQ again; it now goes through `openSet`. And Go no longer relies on a page having loaded it: the card's button, on an open PROMs form, locks the episode, fills the untouched form again, then compares `shown`, in one transaction (`prefillChoice`; `prefillProms` takes its queries). An answer being saved holds the episode's row until it's saved, so a change still in flight is waited for. The refill is kept on a 409, so Reload shows it.
  - Tests: `TestPromsCardFollowsTheHQItself` (the patient and staff, the HQ's answer changed, taken away and still being saved; one connection), red with 204s first; J15 `test_everything_is_still_correct_leads_into_a_baseline_that_follows_the_hq`, red on Moderate first.
- **2: opposite orders deadlocked New episode.** `publishedProms` looks for the version first and takes the lock only to publish one, then looks again; `copyPromsPlan` takes the instruments in a fixed order. Tests: `TestPromsVersionLocks` (no wait once the versions exist; opposite orders with both still to be published, held until both wait; 25 pairs at once; one version each), red first with 500s and a wait.
- **3: a transaction waited for a second connection.** `settingsIn` reads the settings through the caller's queries, in all three callers (create, change of procedure, the HQ's send). Test: `TestPromsTransactionsUseOneConnection` holds every connection of the server's pool but one; red in all three first.
- **Note 5 done too** (in the same code): while a baseline loads, its button shows so and no other section can be opened (J15 `test_a_baseline_being_loaded_holds_back_the_other_sections`, red first). Notes 4, 6 and 7 are in pending.md.
- **Also:** `prefillProms` clears only sets it was asked to fill (it could have cleared another set's of a check-in, S58; not reachable now).
- **TypeScript for Rahul to review** (`PatientHQ.tsx`): `openSet` remembers which section is loading (`opening`); `openNext` waits for `openSet`; `SetForm`'s `choose` keeps the card's buttons held until the next section has opened.
- **Commits:** finding 1's Go in commit 3, `PatientHQ.tsx` in 4, J15 and `e2e/data/hip-health-hq.json` in 5; findings 2 and 3 in commit 2 (`sendStartedProms` in 3; `proms_concurrency_integration_test.go` in 2).

- **Results (1 Dec):** `make lint test` passed (Vitest web 507, evaluate 31, clinical 728; CDK 148); `make test-integration` passed (35 packages `ok`); J15 9 of 9. The whole e2e suite on a second copy with the new code (API 8082, web 3001, same database): **137 passed, 2 failed, 5 skipped** (19 min 54 s). Both failures are in `test_audit.py`: `test_another_trusts_admin_sees_nothing_of_trust_a` (the audit CSV passed its 120 s limit) and `test_a_list_row_names_ten_patients_and_counts_them_all` (a Who option not shown in 30 s).
  - The file again, new code: 1 of 6 failed, then 1 of 6, a different one each time (Start fresh's, then the Who option). On Rahul's `make dev` (Go of 30 Nov 18:09): 6 of 6. Then those two on the new code: passed four times out of four.
  - Timed on both APIs, alternating (this round changed no audit code): the audit list 11.5 s once, on the old Go's first (cold) request, else 0.1 to 0.2 s on both; the CSV 77 and 83 s on the old Go, 84 and 151 s on the new. The audit log is 258,564 rows, 1,041 MB. So the limits are near or past what this database takes, on either code; **likely its size, still not proven**, and there has been no fully clean e2e run on this code. Resetting the local database and running `make e2e` once on a restarted `make dev` would settle it.

## Test report 5 (30 Nov): all passed, 7 of 7; no app code changed (one wait added to J15)

- **F1 (Minor, from exploring): a failed send's message is hidden behind the Send dialog.** Not changed: it's older than S57 (`send` and the dialog's `onClose` are the same at `15ac734`) and in every HQ, and the tester asked for a decision. In pending.md, for Rahul, beside report 4's exploring 3.
- **Exploring 1 to 6:** right as they are (6's banner that stays is already in pending.md).
- **Full e2e on one copy of the app (Rahul's `make dev` of 18:09, the code test report 5 tested): 136 passed, 1 failed, 5 skipped** (18 min 15 s). Report 4's three failures (audit, J8, tasks) all passed. The one failure was J15 `test_an_untouched_prefilled_baseline_follows_the_hq`, **a race in the journey, not the app**: it reloaded straight after Finish this section, and the trace shows the reload cancelling the save (the known ~0.6 s reload item, S14). It now waits for "1 of 1 section complete", as its sibling does. With that save slowed by 1 s the old journey failed and the new one passed; then J15 7 of 7. The whole suite wasn't run again after this one-line wait (the verifier runs it).
- **Commit:** the J15 line goes in commit 5.

## Test report 4 (30 Nov): 8 of 8 passed; F1 from exploring, fixed test-first

- **F1: an out-of-date page's pre-fill card was accepted.** My refill (report 3) keeps revision 1, so neither the card's button nor the next save could tell the page was old; I had noted the two-tab case as harmless, and it wasn't (the next save overwrote Severe with Moderate). Fixed: on a PROMs form the button sends `shown`, the answers its card showed; `RecordPrefillChoice` records it only if they're the stored ones (one UPDATE, so a refill can't slip in between), and a button another page pressed first is accepted only on the same answers. Otherwise 409 and the Reload card (`prefillChoice` in `prefill.go`; `choose` in `PatientHQ.tsx`). No `shown` on a PROMs form: 400. The HQ's cards are unchanged.
- **The save itself isn't checked beyond its revision:** the form shows its questions only once the card is answered, and from then on it's never filled again, so a page can't save over a refill it hasn't seen. A direct API call with revision 1 and no card press still could.
- **Tests:** `TestPromsCardIsRefusedOnAnOutOfDatePage` (the patient and staff: both buttons, no `shown`, after another page's button, up to date), red with 204s first; J15 `test_a_prefill_card_left_open_while_the_hq_changes_elsewhere_asks_for_a_reload`, red first. The two older PROMs tests that press the card now send `shown`.
- **Exploring 1, 2, 4, 5:** right as they are. **3** (leaving from the list drops an unsaved change; the HQ's own sections too): in pending.md, for Rahul to decide.
- **TypeScript for Rahul to review:** `choose` in `PatientHQ.tsx`: on a PROMs form it adds `shown: saved[id]` to the button's request, and shows a 409 as the Reload card.
- **Commits:** `episodes.sql`, the sqlc output, `prefill.go` and the Go test go in commit 3; `PatientHQ.tsx` in 4; J15 in 5.

- **After this fix (30 Nov):** `make lint test` passed (Vitest web 507, evaluate 31, clinical 728; CDK 148); `make test-integration` passed (35 packages `ok`); J15 7 of 7. The whole e2e suite on a second copy of the app (API 8082, web 3001, same database; nothing else running but Rahul's `make dev`): **134 passed, 3 failed, 5 skipped**.
  - The failures: `test_audit.py::test_a_list_row_names_ten_patients_and_counts_them_all` (a Who option not shown in 30 s), `test_j8_reminders.py` ("Not responding" not shown in 15 s), `test_tasks_worklists.py` (the worklist still showing 7,483 rows after 15 s).
  - Those three files again, same code: 3 failed, 6 passed (two audit journeys that had passed, and tasks at another step); then on Rahul's `make dev` (old Go) 9 of 9; then on the copy again, unchanged, **9 of 9 twice**. So they fail and pass with no change of code. Likely the size of the local database (8,723 episodes, 246,976 audit rows, 1 GB) and two copies of the app on it; **the cause isn't proven**, and there has been no fully clean e2e run on this code. Resetting the local database and running `make e2e` on one restarted `make dev` would settle it.

## Test report 2 (28 Nov): all passed, 11 of 11

- Exploring 1 (typing "1.5" in a days box gives 15, since decimals are off): not changed; the box shows exactly what's saved, and Go refuses anything out of range.
- Exploring 2 (a double-clicked Save on Edit procedure makes one change) and 3 (weight and pregnancy not pre-filled, S25's rules): working as planned.

## Test results (28 Nov)

- `make lint`: passed. `make test`: passed (Go incl. repocheck; Vitest web 505, evaluate 31, clinical 728; CDK 148).
- `make test-integration`: passed (every package `ok`), with the new `TestProcedurePromsPlan`, `TestEpisodeBaselineForms`, `TestPatientPromsForm`, `TestStaffFillsInPromsForm`, `TestHQSendsItsProms`, `TestEpisodePromsPanel`, `TestHomeListsProms`; the seed's plans and `TestDemoPlans`.
- `make e2e` against Rahul's restarted `make dev`: **130 passed, 1 failed, 5 skipped**; the failure was J9 (the duplicate link above), fixed; J9, J15, J3 and J16 then passed.
- **By hand** (Chrome): the HQ's "A few more questions" with Optional badges; the out-of-range number (above). Chrome wouldn't shrink to 390 wide, so the phone size rests on J15 (iPhone 13: no sideways scrolling on the HQ, a PROMs section and the home).

## Suggested commits

1. `S57: the PROMs plan's shape and the evaluate service's proms operation`: `internal/proms/plan.go` + test; `packages/clinical` `promsPlan.ts`, `evaluate.ts` (`evaluateProms`) + tests, `index.ts`; `apps/evaluate` handler + tests; `internal/evaluate` (`Proms`, Recorder, Lambda) + tests, `testdata/proms.json`.
2. `S57: procedures take a PROMs plan; a new episode copies it with its baseline forms`: migration 00047, `db/queries/procedures.sql`, `proms.sql`, sqlc output, `procedures.go`, `proms_episode.go`, `episodes.go`, `proms_plan_integration_test.go`, `proms_baseline_integration_test.go`, `apitest/testdata/hip_hq.json`, the migration test.
3. `S57: the PROMs forms for the patient and on their behalf, sent with the HQ, scored; the PROMs card's route and the home's list`: `episodes.sql` (`GetEpisodeForm`), `patient.go`, `proms_forms.go`, `accounts.go`, `router.go`, `audit.go`, `validation.go`, `proms_forms_integration_test.go`.
4. `S57: the plan editor, the patient's PROMs sections and home list, the episode's PROMs card` (apps/web).
5. `S57: seed the hip and knee plans; J15`: `cmd/seed` + tests, `e2e/journeys/test_j15_proms.py`, `e2e/README.md`.
6. `S57: docs`: CLAUDE.md, `apps/web/AGENTS.md`, `docs/`.
