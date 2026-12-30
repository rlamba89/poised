# S67 verification

## Verification 1 — 30 December 2026 (automatic mode, conductor)

**Verdict: Verified.**

The whole change was read line by line against [the brief](brief.md), [Rahul's answers](answers.md)
and plan C10 part 5, and the riskiest parts were exercised against the running app rather than taken
from the build notes or the test reports. Everything the brief asks for is built, nothing large is
there that it didn't ask for, and every automated suite is green.

**What was proved here, not read:**

- **The keyboard really opens a list row, and Back really takes one press** (test report 1's F1).
  In Chrome, with the mouse untouched, twelve Tabs from `document.body` landed on a patient's name
  in the Episodes table (`<a href=…/episodes/59d4b769-…>`, 2,036 row links on the page where there
  were none), Enter opened the episode, and `history.length` grew by **exactly 1** — so `rowOpens`
  is really keeping the row's own click out of the way. A mouse click on the same link pushed one
  entry too.
- **The "Patient answered: …" colour** is `rgb(154, 52, 18)` on `rgb(255, 244, 230)` in the live
  app: **6.73:1**. `.sj-prefill-changed`, `.sj-summary-empty` and `.sj-video-missing` resolve to the
  theme's tokens as claimed, and `--mantine-color-dimmed` is `#495057` (8.2:1), not grey 6.
- **The auto-triage card** on a real auto-triaged episode reads *Auto-triaged by the rule "Low
  risk" … **No answer of the patient's gives an ASA grade.*** — S62's leftover is closed, and the
  bulleted branch is held by the unit test because the seeded HQ can't reach it.
- **The POA Summary's first tab** on that same episode (nothing validated) reads **"Clinician's
  summary"**.
- **Label in Name (2.5.3)** on the Staff page: every `button[aria-label]` whose visible words are
  non-empty now starts its accessible name with those words — zero violations, checked
  programmatically over the whole page, not only the four the builder changed.
- **The patient never reads an official PROMs name:** `TestPatientsSeePlainPromsNames` goes through
  the HQ's PROMs sections, each form's own page, the Question Set heading, the on-behalf banner's
  `officialName`, the patient's home **and** staff's Pathway panel keeping "EQ-5D-5L" / "Oxford Hip
  Score". All four `proms.PatientName` call sites are patient-facing (`writeForm`, `promsFormName`,
  `hqProms`, `homePromsOf`); nothing on a staff page, a document, the report or the CSV touches it.

**Scope, tenancy, A-20, security.** No new route, so the five-case rule has nothing new to cover;
the new API behaviour rides on the existing authorised handlers and changes no query. The grep for
`eu-west-2|Europe/London|en-GB|\+44` finds nothing in any file this session changed.
`earlyAdmission` compares YYYY-MM-DD days, never moments. No secrets, no patient data in a log or a
message, no change to `chapter.ForPatient` or to which router serves what. `go test
./internal/repocheck` passes, so the incumbent is still named nowhere.

### Findings

**None that block.** Two, both recorded in [pending.md](../../pending.md) under "From S67's
verification" rather than fixed, because neither is a regression and neither is reachable from the
session's own tests.

1. **A filled button's *hover* colour still misses AA** — `apps/web/src/theme.ts:69`
   (`cssVariablesResolver`). The ink table overrides `-filled`, `-text`, `-light-color` and
   `-outline` but not **`-filled-hover`**, which Mantine still derives as the shade above the
   primary one. Read out of the running app: orange `#e8590c` **3.58:1** on white, yellow `#f08c00`
   **2.48:1**, green `#2f9e44` **3.45:1**, teal `#099268` **3.95:1** (red scrapes 4.51:1; blue,
   grape, grey and brand pass). Two filled buttons on pages the brief holds to AA use one of them:
   **"Create anyway"** (`features/episodes/NewEpisodePage.tsx:235`) and **"Save anyway"**
   (`features/episodes/ObservationsPanel.tsx:110`), so white-on-colour drops under 4.5:1 while the
   pointer is on them. *Why it matters:* WCAG 1.4.3 covers a control in every state, and the brief's
   words are "in full". *Why it doesn't block:* before S67 both buttons failed **at rest as well**
   (orange 7 was 3.04:1, yellow 7 about 2.1:1), so S67 strictly improved them; axe reads a page at
   rest and `globals.test.ts` reads `globals.css`, so this class of fault is invisible to both. The
   fix is one more entry per colour in the ink table plus a token test.
2. **The number box's `spinbutton` role wasn't looked at** — `apps/web/src/lib/numberBoxes.ts:21`.
   The brief names it under "What exists today", and pending.md carries Rahul's answer of 14 Nov:
   "keep it; check it in C10's accessibility review". S67 **is** that review, and neither the build
   notes nor either test report say what was concluded. It belongs with **T-20 (VoiceOver)**, the
   one blocked case, so it is written up there.

### Three things I checked and found right, against the reports

- **The accessibility statement is honest about the staff top bar.** Report 1 found the Episodes
  pill sliding under the sticky name-and-Sign-out group at 200 %; that group is S08's and S65's
  deliberate fix, so the statement now carries it as a known gap instead of promising reflow. That
  is the right call, not a dodge.
- **There is no error summary at the top of a Question Set, and none was needed.** SurveyJS gives
  each unanswered question a `role="alert"` box and moves the focus to the first one, which is what
  3.3.1 and 3.3.3 ask for. The test plan's wording was wrong and was corrected, which is the honest
  way round.
- **The one ignored axe rule** (`.mantine-ScrollArea-viewport`, "scrollable region must have
  keyboard access") is excluded in exactly one call with its reason beside it, and the ARIA
  combobox pattern it can't see is what the keyboard hand check covers.

### One thing fixed here

`e2e/README.md` had a blank line between the journeys table and S67's two new rows, which split the
table so **Accessibility** and **J17** rendered as a stray paragraph. The blank line is removed; no
words changed.

### Hand checks for Rahul (none stops the verdict)

- **VoiceOver on the patient's form** (T-20, the one blocked case) — and with it, finding 2 above:
  whether an `<input type="number">` announcing itself as a spin button misleads anyone when Up and
  Down do nothing.
- **A real phone**, and **real Safari printing** (the brief puts both outside this session).
- **One pass with Chrome's own zoom control at 200 %** (both test rounds used a halved CSS viewport
  in Playwright; Chrome won't go below about 600 px wide from where the tester runs).
- **The rule under a PDF title against a "y" on paper.** `DocumentPdf.test.tsx` holds the 10 pt gap
  against DejaVu Sans's own descender through fontkit, but nobody has looked at a printed sheet.

### Test results

| Command | Result |
| --- | --- |
| `make lint` | clean, exit 0 (both `tsc` runs, with `globals.test.ts` under `tsconfig.node.json`) |
| `make test` | exit 0 — **662** web, **31** evaluate/clinical, **801** `packages/clinical`, every Go package `ok`, the CDK tests, the conductor's and `logic-check`'s |
| `cd apps/api && go test -count=1 ./internal/repocheck` | `ok` (run on its own, uncached: the incumbent is named nowhere) |
| `make test-integration` | exit 0 — every package `ok` |
| `make e2e` (full suite, 164 journeys) | **159 passed, 5 skipped, 0 failed in 1188.79s (19:48)** — nothing flaked, including the five new accessibility journeys and both Firefox ones. The five skipped are `test_cognito_signin.py`, as always (QA's). |

The builder's round-2 run had one flake (`test_j12_observations.py::test_two_admins_editing_the_ranges`
timing out in its `finally` under load); it passed here, so the flake reading stands.

### Suggested commits (one per step, each with its tests; docs on their own)

1. **`clinical, api: patients are told a PROMs questionnaire's plain name`** — `packages/clinical/src/proms.ts` and its test, `internal/proms/{list.json,proms.go,proms_test.go}`, the four `httpapi` call sites and `officialName`, `proms_patient_names_integration_test.go`, `PatientHQ.tsx`'s banner and `hq-sets` box, and J15's locators.
2. **`web: every colour, label and link meets WCAG 2.2 AA`** — `theme.ts` (the ink table, the resolver, five component defaults), `main.tsx`, the 29 shade call sites, `StaffPage.tsx`'s four labels, and the journeys naming them.
3. **`e2e: axe-core on every patient and clinician page`** — `e2e/axe.py`, `journeys/test_accessibility.py`, `axe-core` in `package.json`/`package-lock.json`, the README.
4. **`e2e: Firefox joins the journeys' browsers`** — the `firefox_page` fixture, `test_j17_firefox.py`, `make e2e-setup`, the README.
5. **`web: S62's five walkthrough leftovers`** — `poaDraft.ts`, `pathways.ts` (+ `PathwaysPage.tsx`), `DocumentPdf.tsx`, `status.ts`, `EpisodePage.tsx`, `StatusControl.tsx`, each with its unit test, and the journeys' tab names.
6. **`web: a clinician's lists open a row with the keyboard, and four colours meet AA`** — `lib/rows.ts` and its test, the links in `EpisodeList.tsx`, `PatientPage.tsx` and `QuestionnaireList.tsx`; `globals.css`'s four colours and `globals.test.ts` with the one-file tsconfig move; the real `autoFocus` in `TasksPanel.tsx`, `GeneralNotes.tsx`, `StatusControl.tsx` and `documents/TemplatesPage.tsx`; the two new keyboard journeys.
7. **`docs: S67 built, tested and verified`** — `docs/accessibility-statement.md`, `docs/decisions.md`, `docs/pending.md`, the C10 plan and `docs/plans/README.md`, `docs/sessions/README.md`, and this session's folder.
