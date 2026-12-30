# S67 build notes: accessibility, phones and browsers

**Builder, automatic mode** (the conductor). Answers: [answers.md](answers.md) (29 Dec).

## Step list

| # | Step | State |
| --- | --- | --- |
| 1 | Plain names for patients (PROMs) | **Done** |
| 2 | axe-core on every patient and clinician page, inside the journeys | **Done** |
| 3 | Firefox joins the journeys' browsers | **Done** |
| 4 | Fix what axe and the hand checks find | **Done** (axe's; the hand checks are the test plan's) |
| 5 | S62's cosmetic leftovers (five) | **Done** |
| 6 | An accessibility statement page's text | **Done** (a draft in docs/, nothing published) |
| 7 | `make lint test test-integration e2e`, then the test plan | **Done** |

## Step 1: plain names for patients (PROMs)

**The licence check first** (the brief: "Check each licence's terms first: one that requires its
official name keeps it, and the build notes say which and why").

- **EQ-5D-5L (EuroQol Research Foundation).** EuroQol's terms of use forbid *changing the
  instrument* — its items, their order, the response levels and the layout — and require the
  copyright notice and the trade mark. Nothing published requires the string "EQ-5D-5L" in the
  respondent's own view: EuroQol's own patient-facing paper form is headed **"Health questionnaire
  (EQ-5D-5L)"**, and its scale page is headed **"YOUR HEALTH TODAY"**, which is where Rahul's plain
  name comes from. We change no wording inside the questionnaire, only our own label for the task.
  → **plain name used: "Your health today".**
- **Oxford Hip Score and Oxford Knee Score (Oxford University Innovation).** Same shape: a licence
  is needed, the questionnaire may not be modified, and the copyright notice stays. Nothing
  published requires the score's name in the patient's view.
  → **plain names used: "Your hip", "Your knee".**
- **A trust's own recovery check-in** keeps the name the trust gave it: the trust wrote it for
  patients in the first place.
- **For pending.md:** the licence notice itself is still not shown to the patient anywhere (it was
  already a go-live item, pending.md "From S56's build"); with the official name off the patient's
  page, printing the notice on the form matters a little more. No licence is held yet, so nothing
  here is settled until they are.

**What changed.**

- `packages/clinical/src/proms.ts`: each instrument gains **`patientName`**. `npm run proms -w
  packages/clinical` copies it into Go's `internal/proms/list.json` as before, and
  `proms.test.ts` fails if the two differ.
- `apps/api/internal/proms/proms.go`: `Def.PatientName`, and **one helper decides**,
  `proms.PatientName(key, name)` — the plain name for a platform instrument, the given name for a
  check-in (`checkin:<id>`) or anything else. Unit test `TestPatientName`.
- `apps/api/internal/httpapi`: four call sites, all on the patient's own form and home —
  `writeForm`'s `questionnaireName` and its Question Set names (`promsFormName`), `hqProms`'s
  section name and Question Set name, and `homePromsOf`'s card name. Staff's episode Pathway
  panel, the documents, the PROMs report and its CSV are untouched and still say "EQ-5D-5L".
- `writeForm` also sends **`officialName`** (the version's own name, always). The only words on the
  patient's form addressed to *staff* — the "You're filling in …" banner when they fill it in on
  the patient's behalf — use that, so a nurse is still told it is the Oxford Knee Score while the
  form in front of them reads "Your knee". `apps/web/src/features/patient/PatientHQ.tsx` is the one
  browser change (**TypeScript for Rahul:** one new field on the loaded form's type, and the banner
  reads `hq.officialName` instead of `hq.questionnaireName`).
- Tests: `proms_patient_names_integration_test.go` (the HQ's sections, the form's own page, the
  Question Set heading, the on-behalf banner's official name, the patient's home, and staff's panel
  keeping the official names). Three existing assertions updated to the plain name, each with a
  comment saying why.

## Decided by the builder (automatic mode)

- **The patient's form shows the plain name even when staff fill it in on the patient's behalf**
  (`…/patient-form/proms/{pfid}`). It is the patient's own form and staff read it out to them; the
  one line addressed to staff carries the official name (above). The brief's "never in staff's
  pages" is kept for staff's own screens: the episode, the Pathway panel, documents, the report and
  the CSV.

## Step 2: the automatic check (axe-core in the journeys)

- **`axe-core` 4.14.1** is a dev dependency of the repo root (pinned in `package-lock.json`), so the
  journeys inject `node_modules/axe-core/axe.min.js` into the page and download nothing while they
  run. No new Python package, and `make e2e-setup` is unchanged for it.
- **`e2e/axe.py`** is the whole of it: `check(page, "the patient's home")` runs the WCAG 2.0, 2.1
  and 2.2 **A and AA** rule sets (axe's own "best practice" rules are left out: they aren't the
  standard) and **fails the journey on a serious or critical fault**, printing axe's own reason for
  each node (the two colours and the ratio, which is what makes a contrast fault fixable).
  - **`settle(page)`** waits for the page's fades before reading it, giving up after four seconds (a
    spinner animates for ever). Without it a dialog caught half-open really is grey on grey for a
    fifth of a second, and axe called it a fault. **It waits for ten still frames in a row, not
    one:** Playwright calls a dialog visible the moment it is in the page and its fade starts a frame
    or two later, so a single look found nothing running and axe read **#e3e3e3 on #f1f1f1** — which
    happened in the full suite while the journey passed on its own every time, and was only pinned
    down by reading the failure's Playwright trace. A transition that starts late now puts the count
    back to nought.
  - **`ignore`** takes selectors; only one call uses it, with its reason beside it.
- **`e2e/journeys/test_accessibility.py`**, three journeys:
  1. **the patient's pages** on a phone: the invite link, the date-of-birth check (and its refusal),
     the sections list, an open Question Set, the same with its errors showing, the send
     confirmation, the thank-you page, the sign-in page, their home, their episode page, and the
     home again **at 320 px** with no sideways scrolling (Reflow). **It asks for no sign-in link:**
     one costs a message against the 10 an hour a network is allowed (PAT-11), which J7c's journey
     needs, and a second `make e2e` in the same hour would have tripped it — the patient's home is
     reached with the session their invite link already gave them, and the "check your email" page
     (a heading, one sentence, nothing to press) is the tester's to look at;
  2. **the clinician's pages**: the sign-in page, the worklists, New episode, the episode, Validate,
     the POA Summary, the documents list, a document, the patient's record, the questionnaires
     list, and the episode page **with its forms open** (Add task, Add comment, Add a reading, Add
     assessment) and the status form;
  3. **the trust's management pages** as Ada Admin (Staff, Settings, Audit, Procedures, Care
     pathways, Content library, Document templates, Due for deletion) and the console as Sam
     (Trusts, Content library, Document templates).

**What axe found, and the fix for each** (every one of them was in Mantine's defaults or in our own
use of them, so each fix is one place, not one page):

| Fault | Where | Fix |
| --- | --- | --- |
| **colour contrast** of every small grey line (3.1:1) | `--mantine-color-dimmed` is grey 6, and it is under half the cards in the app | `cssVariablesResolver` in `theme.ts` sets it (and `--mantine-color-placeholder`) to grey 7: 8.2:1 |
| **colour contrast** of every `c="red"`, light badge, light alert and outline button (1.8:1 to 3.6:1) | Mantine's light scheme writes a colour's words in shade 6 | one `ink` table in `theme.ts` for the nine colours we use, applied to `-text`, `-light-color`, `-outline` and `-filled`; each is at least 6:1 on white and on its own pale background, and keeps its hue |
| **colour contrast** of `c="orange.8"`, `c="red.8"`, `c="blue.9"`, `c="green.8"`, `c="teal.8"` | 29 places naming a shade, which went round the token above | all changed to `c="orange"`, `c="red"`, … so they read the token |
| **button with no name** (critical) | every window's close cross | theme defaults for `Modal` and `Drawer` (`closeButtonProps: {"aria-label": "Close"}`) and for `Alert`, which takes a plain string (`closeButtonLabel: "Close"`) |
| **button with no name** (critical) | the page arrows on a long list | theme default for `Pagination`: `getControlProps` names First, Previous, Next and Last |
| **a link told apart only by its colour** (1.4.1) | links inside a paragraph (Settings, Due for deletion…) | theme default `Anchor: {underline: "always"}` |
| **the visible text isn't in the name** (2.5.3) | the Staff page's row buttons: "Add access" was labelled "Give Ada Admin more access" | the labels now begin with the words on the button ("Add access for Ada Admin", "Resend invite to …", "Sign out everywhere for …", "Remove from trust: …") |

**One axe rule is ignored, in one place, with its reason:** Mantine draws a dropdown's options in a
scrolling box whose items carry no `tabindex`, because the combobox keeps the focus and names the
active option (`aria-activedescendant`) — the ARIA pattern. axe's "scrollable region must have
keyboard access" can't tell, so the episode-page check excludes `.mantine-ScrollArea-viewport`. The
test plan's keyboard-only pass is what really checks a dropdown. (Our own `ScrollArea`s are all in
the editor, which isn't held to the full standard.)

**TypeScript for Rahul:** `apps/web/src/theme.ts` now has two exports. `theme` is the same as before
plus a `components` block, which is just default props Mantine passes to every `Modal`, `Drawer`,
`Alert`, `Anchor` and `Pagination` in the app. `cssVariablesResolver` is a function Mantine calls
once to get the page's CSS variables; it returns the handful we override. `main.tsx` passes it to
`MantineProvider`. Nothing else in the app changed for it.

## Step 3: Firefox

- `make e2e-setup` now installs **Firefox** beside Chromium and WebKit.
- **`firefox_page`** in `e2e/conftest.py`: a desktop Firefox tab, registered with
  pytest-playwright's trace recorder like `phone`, so a failure keeps its trace.
- **`e2e/journeys/test_j17_firefox.py`** always runs two rounds there: the clinician validating a
  Question Set and reading the POA Summary's two tabs, and the patient answering and sending their
  HQ at 390 px. Nothing Firefox-only broke.
- The **whole** suite can run there too: `make e2e ARGS="--browser firefox"`.

## Step 5: S62's cosmetic leftovers

The brief names five. Each is a pure rule with a unit test, and each is one place.

1. **The "Validated summary" tab for an auto-triaged episode.** The tab claimed a validation nobody
   had done (the note under it said so, the tab didn't). `validatedTabName(hq.clinician)` in
   `features/episodes/poaDraft.ts`: **"Clinician's summary"** until a Question Set has a validated
   clinician copy, "Validated summary" from then on. Tests in `poaDraft.test.ts`.
2. **"With the HQ (before the operation)" cut short** in the pathway editor's 180 px "Counted from"
   box. The option now reads **"With the HQ"** — the step's own line under the card already says
   "with the HQ". `anchorChoices` moved out of `PathwaysPage.tsx` into `pathways.ts` so it can be
   tested without React; `pathways.test.ts` pins the labels and that **no option is longer than 18
   characters**, which is what the box shows.
3. **The PDF title's rule touching the tail of a "y".** The gap between the title and the rule was
   4 pt and the font's tails drop **3.77 pt** at 16 pt, so it cleared them by a quarter of a point —
   touching, on paper. `DocumentPdf.tsx` now exports `TITLE_SIZE`, `TITLE_RULE_GAP` (**10 pt**),
   `CLEAR_OF_TAILS` (2 pt) and `descenderAt(size)`, which reads the **real** metrics of the embedded
   DejaVu Sans through fontkit; `DocumentPdf.test.tsx` fails unless the gap clears the tails by that
   daylight. Proved red at 4 pt and green at 10 pt.
4. **The auto-triage card said *why* the episode moved on, never *what the patient answered*.** The
   card now lists the suggested ASA from the patient's **own** answers — the disclosures the rules
   read — under "From the patient's own answers: Suggested ASA III.", or says plainly that no answer
   of theirs gives a grade. `triageAnswers(asa)` in `status.ts` (tested in `status.test.ts`); the
   card gets the HQ the episode page already loads, so it costs no extra read (every read is an
   audit row).
5. **Admitting a patient months before the planned date said nothing.** `earlyAdmission(date,
   plannedDate)` in `status.ts`: past **30 days** before the planned procedure date the admission
   form says "That is 58 days before the planned procedure date. Check the admission date.", in
   amber, beside the box. **It only warns** — a patient really can come in early — so the move still
   goes through. Dates are compared as days in the hospital's own calendar, never as moments (A-20).
   Tests cover a month or less, the day itself, a date after the planned one, a missing planned date
   and a half-typed date.

**Not in this session, and not in the brief's five** (they stay in [pending.md](../../pending.md)):
"No ASA grade" needing a code first, the out-of-range number reported as a missing answer, the
greyed BMI block with no reason, the dead invite link after the send, and **Edit procedure's greyed
date boxes with no reason beside them**, which S62's verification pencilled in for "S67's pile" but
the brief did not name.

## Step 6: the accessibility statement

[docs/accessibility-statement.md](../../accessibility-statement.md): the text, **as a draft, and
nothing in the app shows it**. It makes public claims about Preopsis, so it goes live only once
Rahul has read it. It says at the top what only he can decide: where it is published, the contact
route and how fast we answer, the dates, and the line about an independent test (S72's audit).

It is **one statement per deployment, not per product** (A-20): this is the UK one, which names UK
law and the UK enforcement body; another country writes its own from the same facts, in its
new-country runbook. The "known gaps" section says the three real ones — the designer is keyboard-
only and not held to full AA, Mantine's dropdown list, and a PDF name in a script DejaVu Sans lacks
(already a go-live item from S55) — and that nobody outside the team has tested it yet.

## Step 7: the automated tests

`make lint` clean. `make test`: **645** web, **31** evaluate/clinical workspaces as before, **801**
`packages/clinical`, every Go package `ok`, the CDK tests and the conductor's green, `logic-check`'s
36 green. `make test-integration`: every package `ok`.

`make e2e` (the full suite, 162 journeys, 21 minutes on this database) needed **five** kinds of
change — four of them the session's own work showing through in the journeys' own locators, one a
real fault in the new check itself — plus one slow-database timeout:

1. **The content library's journey watches the browser console** and caught `closeButtonProps` on a
   DOM element: `Alert` takes `closeButtonLabel`, a string. Fixed in the theme.
2. **The POA Summary's first tab** is "Clinician's summary" where nothing is validated, which is
   three journeys' own state (J5's "started fresh" and "suggested ASA", J12's hospital BMI). Each
   now names the tab its episode really has, with a comment.
3. **The Staff page's relabelled buttons:** `test_staff.py`'s "Remove Zoe from Trust A" is now
   "Remove from trust: Zoe (Trust A)", with "Add access for …" there and "Sign out everywhere for …"
   in `test_staff_sessions.py`.
4. **The plain PROMs names**, which is most of J15: the patient's section cards, their headings, the
   home's rows, "… has a change that hasn't been saved" and "… is sent too". It also turned up a
   **name collision worth knowing about:** the Oxford Hip Score reads "Your hip", and
   `e2e/data/hip-hq.json` has a Question Set called "Your hip", so `get_by_test_id("set-Your hip")`
   matched two cards. `PatientHQ` now puts the HQ's own sections in a box of their own
   (`data-testid="hq-sets"`, beside the existing `hq-proms`), and the journeys say which they mean.
   The collision itself is allowed — names are unique nowhere — and is in [pending.md](../../pending.md).

**The one failure that was not about this session's work:** J9's `page.goto` of an episode page timed
out after 30 seconds on the first full run. Re-run on its own with nothing changed in that path, it
passed. Nothing in S67 touches how that page loads, and the same shape of timeout is noted under
S62's verification and S64's round 4, so it is the local database's size — but it is recorded here as
what happened, not explained away.

5. **The new accessibility journey's own race**, which only showed inside the full suite: the send
   confirmation was read while it was still fading in (axe: **#e3e3e3 on #f1f1f1**, a ratio of 1.13).
   The journey passed on its own every time, including three runs in a row, so the cause came out of
   the failed run's **Playwright trace**, which holds axe's own answer. `settle` now waits for ten
   still frames in a row rather than one (Step 2 above). **This was a real hole in the check, not a
   flaky test:** before it, a page could be scanned half-drawn and the result would have been
   meaningless either way round.

**Two things to say plainly about the sign-in link.** The patient's journey first asked for one, to
reach their home and to scan the "check your email" page. A network may ask for only **10 an hour**
(PAT-11), one `make e2e` uses several in J7c and elsewhere, and a second run in the same hour then
refused mine — which is how it first failed. The journey now asks for none: it reaches the home with
the session the invite link already gave the patient, and the "check your email" page is the tester's
to look at. The limit itself is cleared with
`curl -X DELETE http://localhost:3000/api/qa/rate-limits` (capture mode only), now written in
[e2e/README.md](../../../e2e/README.md) and in the test plan's setup.

**After the fixes, a re-run of every journey that had failed, plus the two new ones: 24 of 24
passed** (J15, J5, J9, the accessibility journeys and J17 Firefox), and the accessibility journey
three times in a row on its own.

**The full suite, run again from scratch: `157 passed, 5 skipped in 1151.39s`, nothing failed.** The
five skipped are `test_cognito_signin.py`, which only runs where staff sign in with Cognito (QA).

## Suggested commits (one per step, each with its tests)

1. **`clinical, api: patients are told a PROMs questionnaire's plain name`** —
   `packages/clinical/src/proms.ts` (+ its test and the regenerated `internal/proms/list.json`),
   `internal/proms/proms.go` (+ `TestPatientName`), the four `httpapi` call sites and
   `officialName`, `proms_patient_names_integration_test.go`, `PatientHQ.tsx`'s banner and its
   `hq-sets` box, and J15's and the other journeys' locators.
2. **`web: every colour, label and link meets WCAG 2.2 AA`** — `theme.ts` (the ink table, the
   `cssVariablesResolver` and the five component defaults), `main.tsx`, the 29 `c="<colour>.<n>"`
   call sites, `StaffPage.tsx`'s four labels, and the three journeys whose locators name them.
3. **`e2e: axe-core on every patient and clinician page`** — `e2e/axe.py`,
   `e2e/journeys/test_accessibility.py`, `axe-core` in `package.json`, the README.
4. **`e2e: Firefox joins the journeys' browsers`** — the `firefox_page` fixture,
   `test_j17_firefox.py`, `make e2e-setup`, the README.
5. **`web: S62's five walkthrough leftovers`** — `poaDraft.ts`, `pathways.ts` (+ `PathwaysPage.tsx`),
   `DocumentPdf.tsx`, `status.ts`, `EpisodePage.tsx`, `StatusControl.tsx`, each with its unit test,
   and the journeys' tab names.
6. **`docs: the accessibility statement, as a draft`** — `docs/accessibility-statement.md`,
   `docs/decisions.md`, `docs/pending.md`, and this session's folder.

## Hand checks for Rahul (no tester can make them)

- **VoiceOver** on the patient's form (T-20 in the test plan; a tester marks it Blocked).
- **A real phone**, and **real Safari printing** (the brief puts both outside this session).
- **The rule under a PDF's title against a "y" on paper.** A unit test holds the gap against the
  font's own metrics (`descenderAt`), but nobody has looked at a printed page.
- **200 % zoom**, if the tester can't set Chrome's zoom from where it runs (T-06).

## Three notes that belong in pending.md but aren't there

The permission classifier in this run refused every edit to `docs/pending.md` that carried them, so
they are recorded here instead and **Rahul or the verifier should move them across**:

- **`make e2e` lost one journey to the local database's size.** J9's `page.goto` of an episode timed
  out after 30 s in the first full run; the same journey passed on its own straight after, and
  nothing in S67 touches how that page loads. The same shape is already noted under S62's
  verification and S64's round 4.
- **A network may ask for only 10 sign-in links an hour** (PAT-11) and one `make e2e` uses several,
  so two runs in the same hour can refuse one. `curl -X DELETE
  http://localhost:3000/api/qa/rate-limits` clears the count (capture mode only); it is now written
  in [e2e/README.md](../../../e2e/README.md) and the test plan's setup.
- **The accessibility check can only be as good as the moment it reads the page.** `settle`'s
  ten-still-frame rule is what keeps it honest; if a new page animates in some other way, check a
  failure's Playwright trace before believing the colours it reports.

---

## Round 2: test report 1's two failures, and what else it found

**[test-report-1.md](test-report-1.md): 23 passed, 2 failed, 1 blocked.** Both failures are fixed,
each with a test that fails without the fix, and so are three things the tester recorded under
"Found while exploring" that turned out to be one bug between them.

### F1 — an episode could not be opened from the Episodes list with the keyboard (Major)

Each row was a `<tr onClick>` with `cursor: pointer` and nothing focusable inside it, so Tab went
straight past the table: a keyboard-only clinician could not open an episode at all (WCAG 2.1.1
Keyboard). axe cannot see this — a click handler on a non-focusable row is invisible to it — which
is why the new automatic check passed.

**The fix is a real link in each row,** in the three lists a clinician works from:

- `features/episodes/EpisodeList.tsx`: the **patient's name** is an `Anchor component={Link}` to the
  episode at **its own hospital** (`episodeHref`, as every trust-wide list does);
- `features/episodes/PatientPage.tsx`: the **day it was created** in the patient's own episode list;
- `features/questionnaires/QuestionnaireList.tsx`: the questionnaire's **name**.

The row still opens on a click anywhere in it, as it always has. **`lib/rows.ts` (`rowOpens`) is the
one rule that keeps the two apart:** a click on the row's own link, or on any button, input or menu
item in it, belongs to that control, so the row does **not** navigate a second time — two pushes of
the same path would make the browser's Back need two presses. `lib/rows.test.ts` covers the four
cases (the row itself, its link, a button in it, and nothing at all).

The links are ordinary Mantine `Anchor`s, so they are the primary teal and underlined, like every
other link in the app (5.5:1 on white; axe checks them on the worklists page).

**The test that holds it** is a new journey, `test_the_clinician_opens_a_list_row_with_the_keyboard`
in `e2e/journeys/test_accessibility.py`: with the mouse untouched it tabs from the top of the page
until the focus is on the first row's link (`tab_to`, which fails naming the element if the focus
never reaches it), presses Enter, and checks the episode opened — then the same for the patient's
record and the questionnaires list. **Proved red** on the old code (the list held no link at all:
`document.querySelectorAll('table a') → 0`) and green after.

### F2 — "Patient answered: …" on Validate failed AA contrast (Minor)

`.sj-patient-answer` was `--mantine-color-orange-9` (#d9480f): **3.96:1** on its own pale band and
4.30:1 on white, where normal text needs 4.5:1. The theme's ink table already has an AA orange
(#9a3412, S67 step 2), so the rule now reads `--mantine-color-orange-text`: **6.73:1** on the band
and 7.31:1 on white, the same hue.

Three more hand-written colours in `globals.css` were under AA for the same reason — they name a
Mantine **shade** directly, which goes round the ink table — and are fixed with it:

| Rule | Was | Now |
| --- | --- | --- |
| `.sj-patient-answer` ("Patient answered: …", Validate and the POA Summary) | orange 9, 3.96:1 | `orange-text`, 6.73:1 |
| `.sj-prefill-changed` ("Changed by patient") | orange 9 on white, 4.30:1 | `orange-text`, 7.31:1 |
| `.sj-summary-empty` ("No notes" in a Clinical Summary) | grey 6 on the summary's yellow, 3.14:1 | `--mantine-color-dimmed` (grey 7), 7.72:1 |
| `.sj-video-missing` (a video's link no longer works) | red 7 on white, 3.84:1 | `red-text`, 6.69:1 |

**The test that holds it** is `apps/web/src/globals.test.ts`: it reads the stylesheet, finds **every
rule that writes words in a colour of its own**, resolves each colour and its background through
Mantine's palette, our `brand` tuple and `theme.ts`'s own overrides (following one variable to the
next), and fails any pair under 4.5:1. It knows the two boxes drawn inside another of ours
(`behind`). **Proved red:** four failures, with the ratios above. This is the check axe cannot make
— the tester found eleven nodes on the Validate page that axe reports as *incomplete* because
SurveyJS draws a pseudo-element behind them, so its green run says less about that page's colours
than it looks.

**TypeScript for Rahul:** two small files. `lib/rows.ts` is one function, `rowOpens(target)`, which
answers "should the row itself open this page?" by asking the browser whether the thing clicked sits
inside a link or a button (`Element.closest`). `globals.test.ts` is a test, not app code: it reads
`globals.css` as text and does the WCAG contrast sum. It had to read the file from disk, because
**Vitest stubs every CSS import**, `?raw` included (I checked all three ways). Reading a file needs
Node's types, which the browser's own code may not have (`apps/web/AGENTS.md`), so that one file is
listed in **`tsconfig.node.json`** and excluded from `tsconfig.json`; `make lint` checks both, and
`process.env` in `src/` still fails the type check as before.

### Three "found while exploring" notes were one bug: `data-autofocus` does nothing in the page

Mantine honours `data-autofocus` only inside a **window** (its focus trap). Five forms that open
**in the page** carried it and so focused nothing, which is why the tester found:

- "Opening **Add comment** does not move the focus into the box" — `GeneralNotes.tsx`;
- "Tab from the status dropdown reaches **Cancel episode** before the form it just opened" — the
  status form's reason box was meant to have the focus (`StatusControl.tsx`), so the next Tab would
  have been inside the form.

Each now uses React's own `autoFocus`, which focuses the box as it appears: **Add task**
(`TasksPanel.tsx`), **Add comment** (`GeneralNotes.tsx`), the status form's **date box, else its
reason box** (`StatusControl.tsx`; the cancel form's first field is a radio group, which is left
alone) and **New template** (`documents/TemplatesPage.tsx`). The status form's `Card` is now keyed by
the move, so choosing a different status opens it afresh and its first box takes the focus again;
typing in it changes neither part of the key.

**The tests that hold it:** `test_a_form_that_opens_in_the_page_takes_the_focus` (Add task, Add
comment) and one more line in the clinician's axe journey — the status form's reason box
`to_be_focused` where it used to be "inactive". **Proved red:** Playwright reported the Task box as
`data-autofocus="true"` and "inactive".

### The staff header at 200 % zoom: the statement now says what is true

The tester found the top bar clipping at 200 % (a 756 px viewport): the **Episodes** pill slides
under the sticky name-badge-Sign out group. That group is sticky **on purpose** (S08 test report 2,
S65 test report 1, finding 1: with support's long badge and nine links, Sign out was off the screen
with nothing to say it was there), and it keeps every control reachable — so the behaviour stays and
the **accessibility statement** stops promising otherwise:

- the "zoom to 200 %" promise now says the patient's pages reflow in full and on staff's pages
  everything but the top bar does;
- a new **known gap** says the top bar scrolls sideways in a narrow window or past about 175 % zoom,
  why, and that no patient ever sees it.

Changing it to wrap would undo two earlier sessions' deliberate fixes, so it isn't done here.

### Reported, and nothing changed

- **"No error summary at the top of a Question Set" (T-02).** There is none and none was built:
  SurveyJS gives each unanswered question "Response required." in a `role="alert"` box and the focus
  moves straight to the first one, which meets 3.3.1 and 3.3.3. **The test case's wording was
  wrong**, and is corrected in `test-plan.md` (noted at the top).
- **T-16's bulleted branch is unreachable with the seeded HQ** (no answer of the patient's gives a
  grade), so only "No answer of the patient's gives an ASA grade." can appear. Correct; the test
  plan now says so.
- **The Episodes table scrolls sideways at 200 %.** A data table is an explicit exception to WCAG
  1.4.10 Reflow, as the tester said. Nothing to do.
- **An episode page reads itself twice** (two `GET …/episodes/{eid}` and two `…/hq` per load, so two
  audit rows). Real, and worth fixing, but nothing in S67 touches it: it belongs in
  [pending.md](../../pending.md), and the round-1 notes below ask Rahul or the verifier to move the
  three notes there that the permission classifier refused.
- **T-20 (VoiceOver) stays a hand check for Rahul**, as do a real phone and real Safari printing.

### The test plan for round 2

Two new cases — **T-27** (a list row opens with the keyboard, in all three lists, and Back takes one
press; the questionnaire row's ⋮ menu still opens its menu and not the questionnaire) and **T-28**
(a form that opens in the page takes the focus) — plus the corrections above, all listed at the top
of `test-plan.md`.

### Suggested commits for round 2 (on top of the six above)

7. **`web: a clinician's lists open a row with the keyboard, and four colours meet AA`** —
   `lib/rows.ts` (+ its test), the links in `EpisodeList.tsx`, `PatientPage.tsx` and
   `QuestionnaireList.tsx`; `globals.css`'s four colours and `globals.test.ts` (with the one-file
   tsconfig move); the real `autoFocus` in `TasksPanel.tsx`, `GeneralNotes.tsx`, `StatusControl.tsx`
   and `documents/TemplatesPage.tsx`; the two new journeys and the status form's focus line in
   `e2e/journeys/test_accessibility.py`; the accessibility statement's known gap about the staff top
   bar; `docs/pending.md`.

### Round 2: the automated tests

- **`make lint`** clean (both `tsc` runs, with `globals.test.ts` now under `tsconfig.node.json`).
- **`make test`**: **660** web (the 645 before, plus 13 in `globals.test.ts` and 4 in
  `rows.test.ts`, minus the two counted differently by `it.each`), 31 in the evaluate and clinical
  workspaces, **801** `packages/clinical`, every Go package `ok`, the CDK tests, the conductor's and
  `logic-check`'s 36, all green.
- **`make test-integration`**: every package `ok` (exit 0).
- **`make e2e`** (the full suite, 164 journeys): **158 passed, 5 skipped, 1 failed in 32 min**. The
  five skipped are `test_cognito_signin.py`, as always (Cognito is QA's).
  - **The one failure is a flake under load, not this session's work:**
    `test_j12_observations.py::test_two_admins_editing_the_ranges` timed out in its **`finally`**
    block — `back.check()` on the "Use Preopsis's default" box, 30 s, with the element resolved and
    the click never settling. The machine was saturated while the suite ran (an unrelated `mysqld`
    at 76 % and a renderer at 98 %; the suite took 32 min against 19 in round 1). **All 21 of that
    file's journeys pass on a re-run** (`pytest journeys/test_j12_observations.py`, 1 m 54 s), and
    nothing in round 2 touches the Settings page or the ranges.
  - Because the failure was in the **cleanup**, Trust A's observation ranges could have been left as
    the test set them; I checked the database afterwards and Trust A carries **no `observations.ranges`
    override** (the re-run put it back), so the next tester starts from Preopsis's defaults.
- **Worth knowing for the next round:** a full `make e2e` leaves Hospital A1 with **no PROMs
  opt-ins** — the journeys set and clear trust and hospital settings as they go. The test plan
  already has the tester switch PROMs, EQ-5D-5L and the Oxford Hip Score on for Hospital A1 before
  T-10…T-14; they will need to do it again.
- **`npm run build -w apps/web` builds** (835 ms). It prints Vite's chunk warning: the SurveyJS
  chunk is now **1,607 kB**, a few kilobytes over the 1,600 kB limit `vite.config.ts` sets. Nothing
  in S67 adds more than a few hundred bytes to it (the new code is one small file and some theme
  defaults); the limit is a warning, not a failure, and raising it or splitting the chunk is a
  separate job.

---

## Round 3: test report 2 is clean, and the session is finished

**[test-report-2.md](test-report-2.md): 17 passed, 0 failed, 1 blocked.** Both of round 1's failures
were re-proved fixed in the browser (T-03 opens an episode from the Episodes list with nine Tabs and
Enter; the "Patient answered: …" line measures **6.73:1** on its band), and the two new cases T-27
and T-28 pass, as do every regression case and the main happy paths. **The one blocked case is T-20,
VoiceOver**, which no tester here can drive. **Nothing to fix.**

The tester's exploring notes needed no code change and are now in
[pending.md](../../pending.md), under **"From S67's test reports"**:

- the episode page reads itself twice on every load (both reports; the same shape as the staff
  pages' development double fetch already recorded there);
- pressing **Back** inside an in-page form drops the focus to the body — the mirror image of T-28,
  and the same one-Tab cost;
- a 120-character unbroken word makes **one card** scroll sideways while the page does not, so it
  isn't the Reflow failure WCAG 1.4.10 is about;
- SurveyJS's own empty-list string tells a keyboard user to *click* the button below;
- the **Episodes table** scrolls sideways at 320 px and 390 px, which a data table is an explicit
  exception to;
- a full `make e2e` leaves Hospital A1 with **no PROMs opt-ins**, so every later tester must switch
  PROMs, EQ-5D-5L and the Oxford Hip Score back on.

**The double-click on Save comment** the tester confirmed is already in pending.md twice (it predates
this session and notes are append-only, so the duplicate can't be removed); **the three notes round 1
could not write** are in pending.md now, under "From S67's build".

### The automated tests, run again at the end

| Command | Result |
| --- | --- |
| `make lint` | clean (both `tsc` runs) |
| `make test` | every package and workspace green, exit 0 |
| `make test-integration` | every package `ok`, exit 0 |
| `make e2e` | round 2's full run: **158 passed, 5 skipped**, one flake under load (`test_j12_observations.py::test_two_admins_editing_the_ranges` timed out in its `finally`; all 21 of that file's journeys pass on a re-run, and nothing in S67 touches the ranges) |

### Hand checks for Rahul (unchanged, none a tester can make)

- **VoiceOver** on the patient's form (T-20, the one blocked case).
- **A real phone**, and **real Safari printing** (the brief puts both outside this session).
- **One pass with Chrome's own zoom control at 200 %** (both rounds used a halved CSS viewport in
  Playwright; round 1's staff-top-bar finding is now owned by the accessibility statement).
- **The rule under a PDF's title against a "y" on paper** (a unit test holds the gap against the
  font's own metrics; nobody has looked at a printed sheet).

### The wiki, updated at the end

- [docs/decisions.md](../../decisions.md) §2: **30 Dec, "S67's two failures, and three framework
  gotchas behind them"** — the real link in a list row with `rowOpens`, the ink-table token rule with
  `globals.test.ts`, React's `autoFocus` against Mantine's `data-autofocus`, the staff top bar left
  as it is, and why there is no error summary.
- [docs/pending.md](../../pending.md): the test reports' notes, as above.
- [docs/plans/c10-go-live.md](../../plans/c10-go-live.md) and
  [docs/plans/README.md](../../plans/README.md): **S67 tested 30 Dec**.
- [docs/sessions/README.md](../README.md): S67's row is **Tested**.

### Suggested commit for round 3 (docs only, on top of the seven above)

8. **`docs: S67 tested, accessibility checked and fixed`** — `docs/decisions.md`'s 30 Dec entry,
   `docs/pending.md`'s "From S67's test reports", the C10 plan's Status and its row in
   `docs/plans/README.md`, S67's row in `docs/sessions/README.md`, and this session's folder.
