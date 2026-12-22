# S62 verification

## Verification 2 (23 Dec 2026)

**Verdict: Verified.** Verification 1's two findings are fixed, test-first and in the right place, and
nothing new came up. The whole suite is green apart from one failure that is this machine's, not this
session's, and which I proved so. Four of the riskiest paths were re-checked by hand in Chrome.

Reviewed: the five committed commits (`233a652`, `925e2e3`, `227ecd5`, `8416f74`, `290ef7d`) and the
whole working tree — `packages/clinical/src/{observations,poa}.ts` with their tests,
`e2e/journeys/test_s62_safety.py`, `e2e/support.py` and the docs — against
[brief.md](brief.md), [build-notes.md](build-notes.md), [test-plan.md](test-plan.md),
[test-report-1.md](test-report-1.md) and [test-report-2.md](test-report-2.md).

### Findings

**None.** Nothing needs fixing.

### Verification 1's findings, re-checked

1. **The journey no longer names one of Preopsis's templates.** `summary_document(api)` reads
   `GET …/document-templates` and picks a document the hospital really offers that summarises every
   Question Set (a `questionSet` block with no single `set`: `""` and a missing key both count), the
   one marked `default` first, and builds the link's name as the menu draws it
   (`DocumentsButton.tsx:39` appends " (default)"). It asserts rather than silently skipping when no
   such document exists, so it can't quietly stop testing anything. `test_s62_safety.py` passed in the
   full `make e2e` run below.
2. **The no-impossible-BMI guard is now in `bmiOf` itself** (`packages/clinical/src/observations.ts:38-52`),
   with `plausibleBody` shared with `poa.ts`'s `reportedBody`, and `poa.ts`'s own `plausible()` gone.
   That is the right place: Go never runs SurveyJS's validators, so this is the only guard a direct
   save of the answers passes through, and the HQ's own `bmi()` (`questionTypes.ts:173`) and
   `hospitalBmi` go through it too. Red-first is recorded for both new cases
   (`observations.test.ts`, `questionTypes.test.ts`), and the edges (30 cm, 250 cm, 1 kg, 400 kg) still
   count.

   **I checked the one caller nobody re-tested after the move,** `hospitalBmi`: an episode with a
   height of 175 cm and a latest weight of 81 kg still shows **Hospital BMI 26.4 (measured
   31/10/2026, 21:05)** on the POA Summary, beside Patient reported BMI 28.4. The guard's limits are
   the same numbers as `internal/observation`'s hard limits, which Go enforces on every reading, so
   an ordinary reading can't be lost. The one edge worth knowing: a trust may widen its own hard
   limits (`CheckRanges` doesn't cap height or weight), and a reading outside 30–250 cm or 1–400 kg
   would then give no hospital BMI rather than an implausible one. That is the safer answer and it is
   outside any human range; noted here, nothing to do.

### Checked and right

- **Scope.** All ten fixes are in the tree, each where the build notes say. Nothing beyond the brief
  except `e2e/support.py`'s read timeout (120 s → 600 s), which the builder decided in automatic
  mode: it is test-only, the journey it unblocks is nothing to do with S62, and the reason (Trust A's
  `audit_log` is ~296,000 rows on this machine) is recorded in both `decisions.md` and `pending.md`
  with the lasting fix. `test_audit.py`'s six journeys passed in the full run below, where they timed
  out before, so the change does what it says.
- **Tests first.** The changed route (`PATCH …/episodes/{eid}`) keeps its five cases, with two new
  sub-tests covering every status either side of admission; the PROMs report has a new sub-test for
  the four anchors it must now leave out and the one it keeps, and the CSV test asserts the new
  "Time point" header and its words. The browser logic all has unit tests (`starterLibrary.test.ts`,
  `warnings.test.ts`, `pagesSeen.test.ts`, `status.test.ts`, `followups.test.ts`, `report.test.ts`,
  `pathway.test.ts`, `poa.test.ts`, `outputs.test.ts`, `observations.test.ts`, `questionTypes.test.ts`,
  `assessments.test.ts`), and the journeys are in `e2e/` (the new `test_s62_safety.py`, with J4, J15
  and the procedures journey following the new behaviour rather than being weakened — each gained an
  assertion).
- **Tenancy.** `PromsReportForms` is still scoped by `e.org_id` and grouped per hospital; the new
  `proms_at` only narrows the join and widens the group key. `updateEpisode` still runs behind
  `requireHospital` and `readOnly`, and the new date rule is an extra refusal, never a new way in.
  Nothing new reads patient data, and no new route was added.
- **The patient never sees a disclosure.** The library's new `clinicalOutputs` sit on questions and on
  choices; `chapter.strip` (`internal/chapter/patient.go:33`) deletes the key on every object at every
  depth, including inside `choices`, and `patient_test.go` asserts the choice-level case by name.
- **Nothing hardcoded for the UK** (A-20). The grep prints only comments in `format.ts` and
  `patient.go`.
- **Security.** No secrets or connection strings; the new General notes lines and the report's CSV
  carry no patient data (the report suppresses groups under five patients, and `csvSafe` still
  defuses a formula while leaving a plain number totalable); the patient router gained no staff route.
- **Docs.** `docs/decisions.md` carries S62's rules, both test rounds and verification 1's two lessons
  (22 Dec); `docs/pending.md` carries the go-live item (a clinician must confirm the made-up
  disclosures) and the seven exploring notes; `docs/sessions/README.md`'s S62 row is current;
  `CLAUDE.md` and `apps/web/AGENTS.md` follow the new behaviour. S62 has no plan letter (like S60 and
  S61), so `docs/plans/README.md` needs nothing — C9 is already Done. `go test ./internal/repocheck`
  passes.

### Spot-checks in the browser (Chrome, local app)

1. **The hospital BMI survives the `bmiOf` move** — 175 cm and 81 kg still give **26.4**, with the
   patient's own 28.4 beside it (above).
2. **The dates still open after the review** — a `ready_for_admission` episode whose review is
   complete offers **Edit dates** (not "Edit procedure and dates"); in the form the **Procedure** box
   is disabled and both date boxes are not. Matches `editButton`'s unit test and Go's 409.
3. **The unweighed-question warning, both ways** — the seeded Demo pre-op HQ (a published version, so
   still the pre-S62 questions) shows *"Check auto-triage for this HQ (you can still publish) ·
   Auto-triage ignores what patients answer to “Do you smoke?”, … and 4 more"*; the HQ the tester
   built from today's library shows no warning at all.
4. **The console's banner floats** (fix 10, the one fix with no automated test) — switching PROMs on
   for Trust A put *"PROMs is now on by default for Trust A."* at the foot of the window with every
   switch row still in its place; switched back off, the trust is as it was. No console errors on any
   page visited.

### Test results

```
make lint              exit 0
make test              exit 0   (Go ./... ok; apps/web 54 files / 582 tests; apps/evaluate 2 / 31;
                                 clinical 37 / 791; infra 148; conductor 51)
make test-integration  exit 0   (every package ok)
make e2e               exit 1   141 passed, 1 failed, 5 skipped (15m49s)
```

**The one e2e failure is not S62's, and not a flake.** `test_j8_reminders.py` fails on day 2 because
the reminder email never goes. I proved the cause rather than taking the earlier note on trust: this
local database has **803 jobs due** and `jobs.maxPerRun` is **500** (`internal/jobs/jobs.go:71`), so
the new episode's reminder is beyond the cap of one run. It fails the same way on its own, in 3.2 s.
The same failure was recorded at S60's and S61's verifications; S62 touches nothing in the jobs or
the reminders. `test_audit.py`, which failed at verification 1, passed this time.

### Hand checks for Rahul

- **Phone width in your own Chrome.** T-04 and T-11 were driven in the repo's Playwright Chromium at
  390×844 against the same local app (the tester's Chrome window would not narrow); everything passed
  there, including `scrollWidth == clientWidth == 390`.
- **The operating system's print sheet.** Print was pressed and it opened the hospital's default
  document, and the PDF was read from Download PDF, but the print sheet itself wasn't opened.
- **A BMI from an impossible height already stored** can no longer be reached through the UI (the
  validators refuse it in the patient's form and in Fill in for the patient), so it rests on
  `observations.test.ts` and `questionTypes.test.ts`.

### Smaller notes (nothing to do in this session)

- `unweighedWarnings` doesn't look inside a `matrixdynamic`'s columns the way it looks inside a
  `paneldynamic`'s template, so one whose columns carry the disclosures would be named all the same.
  It is a warning that never blocks Publish, and no library question is a `matrixdynamic`.
- The library's "any regular medicine raises an amber flag" will hold auto-triage for most patients
  over 50. That is the brief's own decision and it is already on the list for a clinician to confirm
  before go-live; recording it here so the first clinical review doesn't miss it.
- A pathway step at `discharge` with a **negative** offset would still appear in the PROMs report
  (as "N days before discharge"). The shape check allows −730…730 on every anchor; nothing writes
  such a step today.

### Commits made (automatic mode, local only, never pushed)

1. `clinical: no BMI from a height or weight nobody could have (S62)` — `observations.ts`, `poa.ts`
   and their tests, `questionTypes.test.ts`.
2. `e2e: the safety journey opens whichever summary document the hospital offers (S62)` —
   `test_s62_safety.py`.
3. `e2e: a trust's audit CSV may take ten minutes on a long-lived database` — `support.py`.
4. `docs: S62 tested and verified` — the session folder, `docs/sessions/README.md`,
   `docs/decisions.md`, `docs/pending.md`.

**Next:** `/build-session S63`.

## Verification 1 (22 Dec 2026)

**Verdict: Needs fixes.** Two findings, both small and both test-first. Everything the brief asks for
is built and works — all ten fixes were checked against the code, and five of them were re-checked
live in Chrome — but **`make e2e` is red because of this session's own new journey**, and fix 4's
guard was put in only one of the two places that work out a BMI.

Reviewed: the four committed code commits (`233a652`, `925e2e3`, `227ecd5`, `8416f74`), the docs
commit (`290ef7d`) and the uncommitted docs in the working tree, against
[brief.md](brief.md), [build-notes.md](build-notes.md), [test-plan.md](test-plan.md) and
[test-report-1.md](test-report-1.md).

### Findings, worst first

**1. `e2e/journeys/test_s62_safety.py:75` — S62's own journey fails, and will keep failing for any
trust that has made a document template of its own.**

The journey ends by opening **Documents → "Anaesthetist summary"** on the risky episode. That is one
of **Preopsis's** three templates, and S54's rule is that a hospital is offered *the trust's* active
templates, **or** Preopsis's three only while the trust has none (plus the platform default). Trust A
has one active template of its own in this database (`PROMs letter`), so Hospital A1's menu is
`Full POA (default)` and `PROMs letter` — no "Anaesthetist summary" — and the click times out:

```
TimeoutError: Locator.click: Timeout 30000ms exceeded.
  - waiting for get_by_role("link", name="Anaesthetist summary")
```

Reproduced twice: once in the full `make e2e` run and once on its own. Checked against the API —
`GET /api/o/…/h/…/document-templates` returns exactly those two.

**This is the test, not the product.** The journey's earlier assertions all pass, and I confirmed in
Chrome that the same lines are on the hospital's own document as well as the POA Summary:

```
Previous problem with an anaesthetic
Anaesthetic problem: They struggled to get the tube in
Allergies: Penicillin (My face swelled up); Latex
Regular medicines: Ramipril (10 mg, Daily)
```

The test plan was already corrected for exactly this (its note at the top: T-03 step 4 now says to use
the hospital's own default document, because Preopsis's three are hidden once a trust has its own) —
the e2e journey was missed in the same correction.

**Fix:** have the journey open whichever document the hospital offers — the one marked `default: true`
in `GET …/document-templates`, or the first link in `documents-list` — rather than naming Preopsis's.
A test that passes only on a trust that has never made a template will also break on QA after anyone
builds one there, and `make deploy-pipeline` runs the journeys against QA.

**2. `packages/clinical/src/observations.ts:38` (`bmiOf`) and `questionTypes.ts:173` — the HQ's own
`bmi()` still works out a BMI from an impossible height or weight.**

Fix 4 put the new `PLAUSIBLE` check into `poa.ts`'s `reportedBody` only. The other place a BMI is
worked out from the patient's answers is the SurveyJS function `bmi()`, which a Calculation in an HQ
uses (and which S38's score lines band on). `bmiOf(17, 82)` still returns 2837.4 there.

The library's new 30–250 / 1–400 validators close the ordinary route, but **Go never runs SurveyJS
validators** (the key rule: Go stores and enforces, it doesn't evaluate), so a direct `PUT` of the
answers, or a hand-made height question with no validator, still reaches it — and a BMI of 2837 in a
banded score is exactly the kind of silent wrong answer the walkthrough found. The brief's own wording
is "a BMI is **never** worked out from a number outside them".

**Fix:** move the check into `bmiOf` itself and drop `poa.ts`'s now-redundant `plausible()`. It is
safe for the other caller: `PLAUSIBLE`'s limits (30–250 cm, 1–400 kg) are identical to
`internal/observation`'s hard limits, which Go already enforces on every reading, so `hospitalBmi`
can't be affected.

### Checked and right

- **Scope.** All ten fixes are in the tree, each where the build notes say, and nothing beyond the
  brief. The three commits that aren't S62's in the same range (`f689a17`, `ed13e9d`, `2d31e98`) are
  the C10 split and two unrelated test fixes.
- **Tests first.** The changed route (`PATCH …/episodes/{eid}`) keeps its five cases, and I re-ran
  them live: happy path 204; no sign-in 401; Val Clinician (Hospital A2) 404 "Hospital not found.";
  Bea Author (Trust B) 404; invalid input 400 "Enter the planned procedure date as a date.". New
  logic has unit tests (`starterLibrary.test.ts`, `warnings.test.ts` — including the five answers that
  must stop auto-triage —, `pagesSeen.test.ts`, `status.test.ts`, `followups.test.ts`, `report.test.ts`,
  `pathway.test.ts`, `poa.test.ts`, `outputs.test.ts`, `assessments.test.ts`), and the PROMs report
  and the dates have new integration sub-tests.
- **Tenancy.** The report query is still scoped by `e.org_id` and grouped by hospital; the new
  `proms_at` column changes only the filter and the group key. Nothing new reads patient data.
- **The patient never sees a disclosure.** `chapter.strip` deletes `clinicalOutputs` at every depth,
  including inside `choices`, so the library's new choice-level disclosures don't leave the server.
- **Nothing hardcoded for the UK.** The A-20 grep prints only comments in `format.ts`,
  `patient.go` and the infra tests.
- **Docs.** `docs/decisions.md` carries S62's rules (22 Dec) and the test round's lessons;
  `docs/pending.md` carries the go-live item (a clinician must confirm the made-up disclosures) and
  the four exploring notes; `docs/sessions/README.md`'s S62 row is up to date; `CLAUDE.md` and
  `apps/web/AGENTS.md` follow the new behaviour. S62 has no plan row (like S60 and S61), so
  `docs/plans/README.md` needs nothing. `go test ./internal/repocheck` passes.

### Spot-checks in the browser (Chrome, local app)

1. **The edit button follows the two rules** — `ready_for_admission`, not reviewed →
   "Edit procedure and dates"; `discharged`, not reviewed → "Edit procedure"; `admitted` + reviewed →
   no button at all. Matches `editButton`'s unit test.
2. **Go holds the line** — a date change on the admitted episode is 409 "The dates can't be changed
   once the patient is admitted."; the same change on a `ready_for_admission` one is 204.
3. **An auto-triaged set doesn't claim a review** — "This HQ was auto-triaged and no clinician has
   reviewed it. These answers can't be changed as it stands. A super clinician can re-open the review."
4. **The Rules page warns on a pre-S62 HQ** — the seeded Demo pre-op HQ (whose published version keeps
   its old questions) shows "Auto-triage ignores what patients answer to “Do you smoke?”, … and 4 more",
   and the new HQ built from the library shows nothing.
5. **Fix 2 on the POA Summary and on paper** — the four lines above, with the repeating group's
   brackets, on both. No console errors on any page visited.

### Test results

```
make lint              exit 0
make test              exit 0   (Go ./... ok; clinical 37 files / 788 tests; web 54 / 582;
                                 evaluate 2 / 31; infra 148; conductor 51)
make test-integration  exit 0   (every package ok; httpapi 33.7s, jobs 34.2s)
make e2e               exit 2   139 passed, 3 failed, 5 skipped (16m40s)
```

The three e2e failures:

| Journey | Why |
| --- | --- |
| `test_s62_safety.py` | **Finding 1 above. S62's own, and a real fault in the test.** |
| `test_j8_reminders.py` | The known one: the reminder email never went (1 message, not 2) because this local database's e2e hospitals fill `jobs.maxPerRun`. Recorded at S60's and S61's verifications; not S62's. |
| `test_j6_onboarding.py` | `net::ERR_ABORTED` navigating to the trust page — a flake while I was driving Chrome against the same dev server. **Re-run on its own: 6 passed.** |

### Smaller notes (nothing to do in this session)

- `build-notes.md`'s test tally calls `apps/evaluate`'s "2 files / 31 tests" the web app's; the web
  app is 54 files / 582 tests. Worth correcting when the notes are next touched.
- `EditProcedure` greys the two date boxes when only the procedure can change, but with no reason
  beside them (the procedure box has one). Cosmetic; S67's pile.

### Hand checks for Rahul

- **Phone width in your own Chrome.** T-04 and T-11 were driven in the repo's Playwright Chromium at
  390×844 (the tester's Chrome window would not narrow); everything passed there, including
  `scrollWidth == clientWidth == 390`.
- **The operating system's print sheet.** Print was pressed and it opened the hospital's default
  document; the PDF was read from Download PDF, but the print sheet itself wasn't opened.
- **A BMI from an impossible height already stored** (the build's own hand check) — finding 2 above is
  the part of this that can still be reached.

### Suggested commits (after the fixes)

1. `e2e: the walkthrough's journey opens the hospital's own document (S62)` —
   `e2e/journeys/test_s62_safety.py`.
2. `clinical: no BMI from a height or weight nobody could have (S62)` —
   `packages/clinical/src/observations.ts`, `poa.ts`, with their tests.
3. `docs: S62 passed manual testing (report 1)` — `docs/sessions/S62-walkthrough-fixes/build-notes.md`,
   `test-plan.md`, `test-report-1.md`, `verify.md`, `docs/sessions/README.md`, `docs/decisions.md`,
   `docs/pending.md`.

**For the builder session:** "Verification found problems: read
`docs/sessions/S62-walkthrough-fixes/verify.md`, fix them test-first, then ask me for a retest."
