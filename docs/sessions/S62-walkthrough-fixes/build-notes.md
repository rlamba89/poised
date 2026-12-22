# S62 build notes: the fixes from the hands-on walkthrough

**Brief:** [brief.md](brief.md). There are **no questions for Rahul**, so there is no `answers.md`.

## How this session was built

**S62 was built and committed in chat on 22 Dec, at Rahul's request,** before the conductor reached
it (the brief says so in its second paragraph). This builder is the conductor's, and it did **not**
build anything again. It:

1. read the brief and checked **each of the ten fixes against the committed code** (below);
2. re-ran `make lint`, `make test` and `make test-integration` on the committed tree;
3. wrote this file and [test-plan.md](test-plan.md) for the tester.

**The commits, in plan order** (all on `master`, already committed by Rahul):

| Commit | What |
| --- | --- |
| `233a652` | `clinical:` library answers count in auto-triage and the summaries (fixes 1, 2, 4, 9, and the pathway editor's `pastOperation` and empty message words for 7) |
| `925e2e3` | `api:` dates change until admission; the PROMs report counts after-operation questionnaires only (fixes 5, 6) |
| `227ecd5` | `web:` Validate needs every page opened, and the walkthrough's smaller fixes (fixes 3, 7, 8, 10) |
| `8416f74` | `e2e:` the walkthrough's safety journey, and J4, J15 and the procedures journey following the new behaviour |
| `290ef7d` | `docs:` the brief, the decisions (22 Dec) and what is still pending |
| `e118f76`, `b898483` | `docs:` the session tables and "no open questions" |

## Each fix, and where it lives

| # | Fix | Where | Automated proof |
| --- | --- | --- | --- |
| 1 | The starter library's questions carry disclosures (an ASA grade, an amber flag, or a deliberate No ASA grade); Publish and the Rules page warn about a patient's choice or list question that nothing weighs | `apps/api/cmd/seed/library.json` and the three demo HQs; `packages/clinical/src/warnings.ts` `unweighedWarnings`, in `publishWarnings`, so `PublishModal.tsx` and `RulesPage.tsx` both show it | `starterLibrary.test.ts` (a fit patient is still auto-triaged; five answers that stop it), `warnings.test.ts` |
| 2 | The same disclosures reach the POA Summary and the documents, in the patient's words; a repeating group lists its entries | `outputs.ts` `formatAnswer` (the `paneldynamic` branch), `poa.ts` | `outputs.test.ts`, `poa.test.ts`, `starterLibrary.test.ts` ("Allergies: Penicillin (Face swelled); Latex") |
| 3 | Validate asks for every page to be opened, and opens the next one; a set validated before isn't asked again | `apps/web/src/features/episodes/pagesSeen.ts`, used by `ValidateSet.tsx` `validate()` | `pagesSeen.test.ts`, `e2e/journeys/test_s62_safety.py` |
| 4 | The library's height (30–250 cm) and weight (1–400 kg) have hard limits, and no BMI is worked out from a number outside them | `library.json` validators; `observations.ts` `PLAUSIBLE` and `plausibleBody`, used by `bmiOf` itself (verification 1, finding 2), so `poa.ts`'s `reportedBody` and the HQ's own `bmi()` both refuse it | `poa.test.ts`, `observations.test.ts`, `questionTypes.test.ts`, `test_s62_safety.py` (the phone form refuses 17 cm) |
| 5 | The planned and POA dates change until **admission**; the procedure keeps its own rule (until the review is complete) | `httpapi/episodes.go` `updateEpisode`; `status.ts` `datesEditable`, `procedureEditable`, `editButton`; `EditProcedure.tsx` | two new sub-tests in `episodes_integration_test.go`, `status.test.ts` |
| 6 | The PROMs report counts only what is asked after discharge or after the operation, each named by its own date; the CSV column is **Time point** | `db/queries/proms.sql` `PromsReportForms`; `httpapi/proms_report.go` (`at` in the group key, `pathway.TimeWords` in the CSV); `features/proms/report.ts` `timePoint` | a new sub-test in `proms_results_integration_test.go`, `report.test.ts` |
| 7 | A questionnaire's window ends by the operation when the step is moved there, with a warning if it is made longer; a message's text and email start empty; cards keep their places while being edited | `packages/clinical/src/pathway.ts` (`pastOperation`, `withAnchor`, `newMessageStep`); `PathwaysPage.tsx` (`inOrder` only when the form opens, the orange warning, the placeholders) | `pathway.test.ts` |
| 8 | An auto-triaged set no longer claims the review is complete; the patient's home no longer says "One more short questionnaire" over finished ones | `status.ts` `lockedText`; `features/patient/followups.ts` `baselineTitle` | `status.test.ts`, `followups.test.ts`, `test_s62_safety.py` |
| 9 | STOP-Bang's Snoring item is filled from the library's `snoring` too | `packages/clinical/src/assessments.ts` (`fromHq` on the Snoring item) | `assessments.test.ts` |
| 10 | The console's success banner floats at the foot of the page | `features/admin/TrustPage.tsx` (`Affix`) | none (layout only; T-10 in the test plan) |

## Decided by the builder (automatic mode)

- **Nothing was rebuilt and nothing was changed.** All ten fixes are in the committed tree and all the
  automated tests pass, so this session goes straight to its tester.
- **The tester builds a new HQ from the question library** rather than using the seeded Demo pre-op HQ.
  A published version never changes, and the seed's `chapters` insert is `ON CONFLICT DO NOTHING`, so
  **this local database's demo HQ keeps its pre-S62 content** (checked: no `out_anaesthetic_problem`
  in any of its six chapters). The **library questions themselves are upserted** by the seed, so after
  `make migrate seed` they do carry the disclosures and the height and weight limits (checked). The
  test plan's Setup step 2 is therefore "build MT S62 HQ from the library".
- **`make e2e` was not run by this builder.** In automatic mode the conductor owns `make dev`, and it
  was not running while this builder worked. `e2e/journeys/test_s62_safety.py` is committed and the
  verifier runs `make e2e`.

## Test results on the committed tree (22 Dec)

```
make lint             exit 0
make test             exit 0   (Go ./... ok; clinical 37 files / 788 tests; web 54 files / 582 tests; evaluate 2 / 31; infra 148 passed; conductor 51 tests OK)
make test-integration exit 0   (every package ok; httpapi 49.7s, jobs 50.5s)
```

## Hand checks for Rahul

- **The printed Anaesthetist summary** (fix 2 on paper): the tester reads the PDF, but the real print
  dialog is yours.
- **A BMI from an impossible height that is already stored** (fix 4's second half): the validators now
  refuse 17 cm in the patient's form and in Fill in for the patient, so it can't be entered through the
  UI any more. It is covered by `poa.test.ts`; an episode seeded before S62 with such an answer would
  need the database to reproduce.

## Still for a clinician, before go-live

The library's disclosures are **made up for testing** (the brief's own section, and
[docs/pending.md](../../pending.md)): which answers hold auto-triage (a problem with an anaesthetic,
in the family too; any allergy; **any regular medicine**; possible pregnancy), and that smoking now is
ASA II.

## Test report 1 (22 Dec): all passed, nothing to fix

[test-report-1.md](test-report-1.md): **18 passed, 0 failed, 0 blocked** on commit `b898483` — T-01…T-12
and the regression set R-01…R-06. The tester built its own HQ from the library (Setup step 2, as this
file's "Decided by the builder" says), six episodes, a pathway and a procedure, and turned PROMs,
EQ-5D-5L and the Oxford Hip Score on for Trust A. Every console was clear and every `/api/*` request was
200 apart from the deliberate refusals in T-07, T-08 and T-12.

**No code changed because of it.** The two things the report asks for are in the test plan itself, and
both are corrected there (noted at its top):

- **T-03 step 4** named Preopsis's "Anaesthetist summary", which **isn't on Hospital A1's menu in this
  database**: Trust A has its own templates, so Preopsis's three aren't offered (S54's own rule). The step
  now says to open whichever document the hospital offers — *Full POA (default)* here — which shows the
  same lines. Not a product fault.
- **T-07 step 7** called the other hospital's refusal "not found". It is **"You don't have access to this
  hospital"** with a **Choose a hospital** link, which is the right behaviour (`requireHospital`'s 404 is
  what the API answers; the web app draws that page). The step now says so.

### The report's other notes from exploring (all minor, none this session's scope)

All four are in [docs/pending.md](../../pending.md) under "From S62's test report 1", for S67 (the brief's
own home for S62's cosmetic leftovers) or a session of their own:

1. **"No ASA grade" can't be chosen on a disclosure with no code.** Fix 1's new warning tells the author
   to "choose No ASA grade if the answer doesn't matter", but `OutputEditor` draws that radio inside the
   ASA-guide box, which is hidden while no SNOMED or ICD-10 code is on the disclosure. The warning is
   right and the escape hatch exists; it is just two steps away. Pre-S62 behaviour of the editor, not
   something this session changed — but S62's wording is what points at it, so it is worth a small fix.
2. **The plan's "Anaesthetist summary"** — see above, now corrected in the test plan.
3. **An out-of-range number is reported as a missing answer** (cosmetic). On Validate the question shows
   "Please enter a number at least 30 and at most 250." while the banner above says "Some required
   questions have no answer yet." SurveyJS reports both as `hasErrors`, so telling them apart means
   reading each question's error kind.
4. **The episode page fetches four things twice** on one load (`/episodes/{id}`, `…/hq`, `…/tasks`,
   `…/information`; all 200). React 18's StrictMode double-effect in dev, almost certainly; worth
   confirming against the production build before changing anything.

The report also **confirms two things beyond the plan**: the 30–250 and 1–400 limits hold on staff's side
of the form too (29 and 251 refused, 30 and 250 accepted), and an allergy typed with HTML, an emoji and
Polish letters comes back escaped, intact and trimmed in the disclosure line, with the repeating group's
brackets holding.

### Hand checks left for Rahul

- **Phone size in your own Chrome.** T-04 and T-11 were driven in the repo's own Playwright Chromium at
  390×844 against the same local app, because the tester's Chrome window would not narrow. Everything
  passed there, including the overflow check (`scrollWidth == clientWidth == 390`).
- **The real print dialog.** Print was pressed and it opened the hospital's default document; the PDF it
  makes was read from Download PDF. The operating system's print sheet itself wasn't opened.
- The two from the build (the printed document for fix 2, and a BMI from an impossible height already
  stored) are above, and the first of them is now covered by the report's T-03.

## Finish (22 Dec)

- **No plan row to update.** S62 has no plan letter: like S60 and S61 it sits under "After plan C9 (local)"
  in [docs/sessions/README.md](../README.md), and none of the three appears in
  [docs/plans/README.md](../../plans/README.md), whose table is F1–F4 and C1–C10. C9 is already **Done**
  (13 Dec). So the Finish step is the session row alone, now **Tested 22 Dec**.
- **The wiki is updated** ([docs/decisions.md](../../decisions.md) 22 Dec, under this session's own
  heading): what the test round settled (test a questionnaire change on a new HQ built from the library;
  Preopsis's templates are hidden once a trust has its own; another hospital's URL says "You don't have
  access to this hospital"), the test plan's two corrections and the four exploring notes, which are in
  [pending.md](../../pending.md) under "From S62's test report 1". `CLAUDE.md` already carries S62 (the
  "What library answers mean (S62)" paragraph, commit `290ef7d`), so nothing there changed.
- **Tests re-run on this tree, after the docs changes** (the docs are what `TestIncumbentNameAppearsNowhere`
  reads):

```
make lint             exit 0
make test             exit 0
make test-integration exit 0
```

- **Suggested commit** (docs only, nothing of the code changed in this round):
  `docs: S62 passed manual testing (report 1)` — `docs/sessions/S62-walkthrough-fixes/build-notes.md`,
  `test-plan.md`, `docs/sessions/README.md`, `docs/decisions.md`, `docs/pending.md`. The ten fixes
  themselves are already committed (the table at the top of this file).
- **Next:** `/verify-session S62`. The verifier runs `make e2e`, which this builder could not (the
  conductor owns `make dev`); `e2e/journeys/test_s62_safety.py` is committed with the rest.

## Verification 1 (22 Dec): two findings, both fixed test-first

[verify.md](verify.md) gave **Needs fixes**: everything in the brief is built and works (the verifier
re-checked five fixes in Chrome), but `make e2e` was red because of this session's own journey, and
fix 4's guard was in only one of the two places that work out a BMI.

**Finding 1 — `e2e/journeys/test_s62_safety.py` named one of Preopsis's templates.** The journey ended
by clicking **Documents → "Anaesthetist summary"**, which Hospital A1 isn't offered: Trust A has an
active template of its own (`PROMs letter`), and S54's rule hides Preopsis's three once a trust has any.
Confirmed in this database (the only active trust template is `PROMs letter`, so the menu is
`Full POA (default)` + `PROMs letter`). The same correction had already been made to T-03 in
[test-plan.md](test-plan.md); the journey was missed.

*Fix:* a new helper, `summary_document(api)`, reads `GET …/document-templates` and returns the name of
whichever document **this hospital really offers** that summarises every Question Set (a `questionSet`
block with no single set): the one marked `default`, else the first. So it holds on QA too, where
anyone may build a template. Red first: the old line timed out on the missing link (the verifier
reproduced it twice, and the template list above says why); green after — `pytest
journeys/test_s62_safety.py` passes.

**Finding 2 — the HQ's own `bmi()` still worked out a BMI from an impossible height.** Fix 4 put the
`PLAUSIBLE` check into `poa.ts`'s `reportedBody` only, so the SurveyJS function a Calculation uses
(`questionTypes.ts`, `bmi(h, w)` → `bmiOf`) still returned 2837.4 for 17 cm — and **Go never runs
SurveyJS's validators**, so the library's new 30–250 / 1–400 limits don't close a direct save of the
answers or a hand-made height question.

*Fix (TypeScript Rahul should know about):* the check moved into `bmiOf` itself.
`packages/clinical/src/observations.ts` now exports `plausibleBody(value, "height" | "weight")` — the
number given, if it is one someone could have — and `bmiOf` returns undefined unless **both** pass.
`poa.ts`'s local `plausible()` is gone and `reportedBody` uses the shared one (it still needs it for the
weight on its own, which never reaches `bmiOf`). Safe for the other caller, `hospitalBmi`: `PLAUSIBLE`'s
limits are the same numbers as `internal/observation`'s hard limits, which Go already enforces on every
reading.
Red first: `bmiOf(17, 82)` returned 2837.4, and a Calculation `bmi({height}, {weight})` with a 17 cm
height gave 2837.4 (`observations.test.ts`, `questionTypes.test.ts`); green after, with the edges
(30 cm, 1 kg, 250 cm, 400 kg) still counting.

**New tests:** `observations.test.ts` (two cases: nobody's height or weight, and the edges),
`questionTypes.test.ts` (the Calculation's `bmi()` gives no BMI from 17 cm, as from no height at all),
and the corrected journey.

### Test results after the fixes (22 Dec)

```
make lint             exit 0
make test             exit 0   (Go ./... ok; clinical 37 files / 791 tests; apps/web 54 / 582;
                                apps/evaluate 2 / 31; infra 148; conductor 51)
make test-integration exit 0   (every package ok; httpapi 35.1s, jobs 35.4s)
e2e journeys/test_s62_safety.py                       1 passed
e2e j12 observations, j4 validate, j14 documents       24 passed (the BMI and document journeys)
```

The earlier tally in this file called `apps/evaluate`'s 2 files / 31 tests the web app's; the line above
has both right (the verifier's smaller note).

### The verifier's other notes

- **`EditProcedure` greys the two date boxes with no reason beside them** (cosmetic): recorded in
  [pending.md](../../pending.md) under "From S62's verification", for S67.
- **The two e2e failures that aren't S62's** stay as they are: `test_j8_reminders.py` (the known local
  one — this database's e2e hospitals fill `jobs.maxPerRun`, recorded at S60's and S61's verifications)
  and `test_j6_onboarding.py` (a flake under a shared dev server; it passes on its own).
- **Hand checks for Rahul** are unchanged (phone width in your own Chrome, the operating system's print
  sheet), minus the BMI one: the part of it that could still be reached is finding 2, now fixed.

### Suggested commits for this round

1. `e2e: the walkthrough's journey opens the hospital's own document (S62)` —
   `e2e/journeys/test_s62_safety.py`.
2. `clinical: no BMI from a height or weight nobody could have (S62)` —
   `packages/clinical/src/observations.ts`, `poa.ts`, `observations.test.ts`, `questionTypes.test.ts`.
3. `docs: S62's verification (report 1, verification 1)` — this file, `verify.md`, `test-plan.md`,
   `test-report-1.md`, `docs/sessions/README.md`, `docs/decisions.md`, `docs/pending.md`.

## Test report 2 (22 Dec): all passed, nothing to fix

[test-report-2.md](test-report-2.md): **18 passed, 0 failed, 0 blocked**. The round re-checked
verification 1's two fixes and then re-ran every case in the plan (T-01…T-12, R-01…R-06), because the
`bmiOf` fix feeds the BMI that T-03 and T-04 read.

- **Finding 1's fix holds in the browser:** Hospital A1's **Documents** menu is exactly
  *Full POA (default)* + *PROMs letter*, the journey's `summary_document(api)` opens the one the hospital
  really offers, and `pytest journeys/test_s62_safety.py` passes on this database.
- **Finding 2's fix holds where it can be reached:** 17 cm and 500 kg are refused in the patient's form and
  in Fill in for the patient, and a real 178/82 still gives **Patient reported BMI 25.9**. The other half —
  a BMI from an impossible height **already stored** — stays out of the UI by design, so it rests on
  `observations.test.ts` and `questionTypes.test.ts` (and the tester found STOP-Bang's own BMI box refuses
  5–150, which guards the neighbour).

**No code changed because of this round.** The report asks for nothing, and its six exploring notes are
either already known or not this session's scope; the three new ones are now in
[pending.md](../../pending.md) under "From S62's test report 2":

1. the **Rules page can name a question by its title from a moment ago** after a rename (settles on its own);
2. the editor's **Add content** row greys the **BMI** block with no reason beside it (predates S62);
3. the patient's old **`/i/<token>` invite link is a dead end** once the HQ is sent (no way on to `/home`).

**Environment note, worth keeping:** the trust's **opt-ins were off again** when the round started (PROMs,
EQ-5D-5L, the Oxford Hip Score), so a test plan must turn them on as a setup step — the plan's Setup step 3
already does, and the tester followed it.

## Finish (22 Dec, after report 2)

- **No plan row to update**, for the reason given in the first Finish section: S62 has no plan letter, and
  C9 is already Done.
- The session's row in [docs/sessions/README.md](../README.md) now carries verification 1 and report 2.
- The wiki is updated: [decisions.md](../../decisions.md)'s 22 Dec S62 entry gains the report 2 paragraph
  (the opt-ins are not sticky across a reseed; STOP-Bang's own BMI limits), and the three new exploring
  notes are in [pending.md](../../pending.md).
- **Tests on this tree (22 Dec, after the verification fixes and these docs):**

```
make lint             exit 0
make test             exit 0
make test-integration exit 0
make e2e              exit 1   140 passed, 2 failed, 5 skipped (16m43s) — **neither failure is S62's**:
                               • test_j8_reminders.py: the known one (this local database's e2e hospitals
                                 fill jobs.maxPerRun, so the reminder email never goes). Recorded at S60's
                                 and S61's verifications too.
                               • test_audit.py::test_another_trusts_admin_sees_nothing_of_trust_a: the
                                 audit CSV stream timed out. Trust A's log on this machine is **296,651
                                 rows**, and `stream_find` allowed 120 s; the journey passed on its own
                                 (6 passed in 160 s) in the same tree. Fixed below.
test_s62_safety.py            1 passed on its own (verification 1's finding 1)
test_audit.py                 6 passed on its own, after the fix (131s)
```

- **Decided by the builder (automatic mode): `e2e/support.py`'s `stream_find` now allows 600 s, not 120.**
  Nothing S62 touched goes near the audit log, and the journey passes on its own; the timeout is simply
  too short for a trust's export on a database that is never cleaned (296,651 rows for Trust A, read twice
  in that one test). A fixed timeout on an export that grows for ever will bite every future verification
  on this machine, so the one-line change is worth it; it is test-only, and the stream check itself is
  unchanged. Re-run after it: `pytest journeys/test_audit.py` → **6 passed**.

- **Suggested commits** (the ten fixes are already committed; these are this round's):
  1. `clinical: no BMI from a height or weight nobody could have` — `packages/clinical/src/observations.ts`,
     `observations.test.ts`, `poa.ts`, `questionTypes.test.ts` (verification 1, finding 2).
  2. `e2e: the safety journey opens whichever summary document the hospital offers` —
     `e2e/journeys/test_s62_safety.py` (verification 1, finding 1).
  3. `e2e: a trust's audit CSV may take ten minutes on a long-lived database` — `e2e/support.py`.
  4. `docs: S62 passed manual testing (reports 1 and 2)` — this file, `test-plan.md`, the three reports,
     `verify.md`, `docs/sessions/README.md`, `docs/decisions.md`, `docs/pending.md`.
