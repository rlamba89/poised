# S67 test report 1: accessibility, phones and browsers

**Summary: 23 passed, 2 failed, 1 blocked**

| | |
| --- | --- |
| When | 29 December 2026, 18:41–19:40 |
| Commit | `3e0ff81` (working tree dirty: S67's own changes are uncommitted) |
| App | http://localhost:3000 (API `:8080` healthy), seeded local database |
| Browser | Chrome, through Claude in Chrome (desktop 1512×773) |
| Also used | Playwright + the repo's own `axe-core` for 320 px, 390×844 and 200 % zoom (see the note under T-05) |
| Tester | manual-test, automatic mode |

**Setup done:** as Sam Superadmin, **PROMs**, **EQ-5D-5L** and **Oxford Hip Score** switched **on for
Hospital A1** (Trust A). They are still on. Nothing else in the trust's settings was changed.

**Test data made for this round** (Trust A / Hospital A1): patients `Kay MT S67 1845 Board`,
`Len MT S67 1910 Case`, `Mia MT S67 1930 Hip`, `Nia MT S67 1945 Behalf`, and the questionnaire
`Six-week check-in MT S67`. Mia's episode was taken to Discharged and the jobs were run **as of
28 June 2027** to see a PROMs follow-up message (that run also archived 373 old e2e episodes and
tidied 761 old staff sessions — ordinary housekeeping on this database, not a fault).

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 the patient's whole questionnaire, keyboard only | **Pass** | Invite → date of birth → both Question Sets → Send → thank you, keyboard only. Focus ring visible everywhere. |
| T-02 an error is read out, and the focus goes to it | **Pass** | "Response required." on each unanswered question, each with `role="alert"`. Focus jumps straight to the first unanswered question. No page-level summary (see Found while exploring). |
| T-03 the clinician's work, keyboard only | **Fail** | **Step 1 fails: an episode cannot be opened from the Episodes list with the keyboard at all.** Everything after it (Validate, the POA tabs by arrow keys, the status change, Add comment) passes. |
| T-04 Escape closes a window, and the focus comes back | **Pass** | Documents menu and the Send window both close on Escape and give the focus back to the button that opened them; the close cross is named "Close"; the window traps Tab. |
| T-05 the patient's pages at 320 px | **Pass** | No sideways scrolling on any screen (invite, date of birth, sections, open set, Send, thank you, home, sign-in). Information and Files not cut off. |
| T-06 200 % zoom | **Pass** | Readable and usable. Two things to look at: the staff header clips at 200 % and the episodes table scrolls sideways (see Found while exploring). |
| T-07 the patient's pages on a phone (390×844) | **Pass** | Badges ("COMPLETE", "OPTIONAL") not cut short; the grey lines under each card are easy to read. |
| T-08 nothing lost its meaning | **Fail** | One real contrast failure: the orange **"Patient answered: …"** line on Validate is **3.96:1** where AA asks 4.5:1. Everything else (badges, help text, the audit table, "Changed by the clinician", the underlined links) is fine. |
| T-09 the Staff page's buttons still do what they say | **Pass** | All five buttons present; "Give Cara Clinician more access"; "Sign Cara Clinician out everywhere?"; every hidden label begins with the words printed on the button. |
| T-10 the patient never reads "EQ-5D-5L" | **Pass** | "Your health today" and "Your hip" on the sections list, the open section, the Send window and the home. "Oxford", "EQ-5D" and "Score" appear **nowhere** in the page's HTML. |
| T-11 staff still see the official names | **Pass** | Pathway card, POA Summary and the "PROMs letter" document all say EQ-5D-5L / Oxford Hip Score; no plain name anywhere on staff's pages. |
| T-12 filling a PROMs questionnaire in for the patient | **Pass** | Banner: "You're filling in Nia MT S67 1945 Behalf's **EQ-5D-5L** for them."; the form itself reads "Your health today". |
| T-13 a trust's own check-in keeps its own name | **Pass** | "Six-week check-in MT S67" in the editor, the list and the pathway step picker ("Check-in: Six-week check-in MT S67"). |
| T-14 the patient's follow-up message names no questionnaire | **Pass** | Text and email name no questionnaire at all and point at `/signin`. |
| T-15 the POA Summary's first tab | **Pass** | "Clinician's summary" before any validation, "Validated summary" after; right after a reload and after the browser's Back. |
| T-16 the auto-triage card says what the patient answered | **Pass** | Card reads "**No answer of the patient's gives an ASA grade.**", which matches "No suggested ASA: no answer gives an ASA grade" on the HQ card. (The bulleted branch is unreachable with the seeded rules — see Found while exploring.) |
| T-17 the pathway editor's "Counted from" box | **Pass** | "With the HQ" in full; the other four options in full; not offered on a Task step. |
| T-18 the gap under a PDF's title | **Pass** | Measured in the downloaded PDF: the lowest ink of the "y" in "Anaesthetist summary" and the rule are **23 px (≈8 pt) apart** — clear daylight. Print opens the same PDF in a new tab. |
| T-19 a warning when a patient is admitted long before the planned date | **Pass** | "That is 90 days before the planned procedure date. Check the admission date."; it goes when the date moves to a week before; the move still goes through; no such warning on Discharged. |
| T-20 VoiceOver on the patient's form | **Blocked** | Hand check for Rahul (no screen reader from here). |
| T-21 read the accessibility statement | **Pass** | It is marked a draft, says nothing in the app shows it and lists the four blanks. **Three of its promises are not kept by the app today** — see below. |
| T-22 the clinician's round still works | **Pass** | Episode → patient sends → three Question Sets validated → review complete → status changed → comment added. |
| T-23 files on an episode | **Pass** | Hospital only → shared → removed with a reason; struck-through "REMOVED" row keeps the reason. |
| T-24 the audit log and its export | **Pass** | Filter by person works; with a date range the CSV downloads (31,370 rows, correct header). Unfiltered by date it refuses with "This export is too large to make in one go" — S64's own cap, working. |
| T-25 due for deletion | **Pass** | Page opens, the note reads sensibly, the "Settings" link in it is underlined. |
| T-26 Preopsis support | **Pass** | Grape banner, "Back to the console", name/badge/Sign out at the top right; the episode page offers only Sign out and Documents. |

---

## Failures, worst first

### F1 — An episode cannot be opened from the Episodes list with the keyboard (T-03 step 1)

**Severity: Major** (for a keyboard-only clinician it is a blocker: the main clinical flow cannot be
started at all. With a mouse nothing is wrong.)

**Steps**
1. Sign in as **Cara Clinician**; the Episodes list opens
   (`/o/…fa/h/…00a/episodes`).
2. Put the focus in the page and press **Tab** repeatedly, without touching the mouse.

**Expected** (the test plan's own words): "From **Episodes**, reach the episode's link with Tab and
open it with Enter."

**Actual** The tab order is: hospital switcher → Questionnaires → Episodes → Sign out → New episode
→ the worklist tabs → the status dropdown → "Show archived" → one empty scroll box → **out of the
page**. The focus never enters the table. With 1,887 rows on screen there is **not one focusable
element inside it**:

```
document.querySelectorAll('table a, table button, table [tabindex]').length  →  0
```

Each row is a plain `<tr onClick=…>` with `style={{cursor:"pointer"}}` and no `tabindex`, no `role`
and no keyboard handler (`apps/web/src/features/episodes/EpisodeList.tsx:134`). The only way in is
to type the episode's URL by hand. The same list is used by every worklist tab.

**Why it matters here** This session's own answer (answers.md 1) is "the patient's and the
clinician's pages meet WCAG 2.2 AA **in full**", and the draft accessibility statement promises you
can "use it with a keyboard only, without a mouse". This breaks WCAG 2.1.1 Keyboard on the first
clinical screen. The axe check cannot see it: a click handler on a non-focusable row is invisible to
axe, which is why the automatic journeys passed.

**Where** Signed in as Cara Clinician, `/o/00000000-0000-4000-8000-0000000000fa/h/00000000-0000-4000-8000-00000000000a/episodes`.
No console or network errors.

**GIF** `~/Downloads/S67-F1-episodes-list-keyboard.gif`

---

### F2 — "Patient answered: …" on Validate fails AA contrast (T-08 step 2)

**Severity: Minor** (readable, but it is the one colour on a clinical page that misses the standard
this session set for itself).

**Steps**
1. As Cara Clinician, open a Question Set in **Validate**.
2. Change one answer. The orange line "Patient answered: No, I have never smoked" appears under it.

**Expected** Dark enough to read comfortably — WCAG 1.4.3 asks **4.5:1** for text this size.

**Actual** `.sj-patient-answer` is `rgb(217, 72, 15)` at **13 px, weight 400**:

| Against | Ratio | Needs |
| --- | --- | --- |
| its own pale band `rgb(255, 244, 230)` | **3.96:1** | 4.5:1 |
| plain white (the same class on the POA Summary) | **4.30:1** | 4.5:1 |

**Why axe missed it** axe reports this node as **incomplete**, not a violation — "Element's
background color could not be determined due to a pseudo element" (SurveyJS draws a pseudo-element
behind it). Eleven nodes on that page come back incomplete for the same reason, so the Validate
page's colours are less covered by the automatic check than the green run suggests. I re-computed
every text node on the patient's home, the episodes list, the episode page, Validate, the POA
Summary, Settings, Audit, Staff and Due for deletion against its real background: **this is the only
failure**. (Settings and the POA Summary also show grey-on-grey text, but every one of those is a
**disabled** control — exempt under 1.4.3 "inactive user interface components".)

**Where** `/o/…/episodes/9f40612b-…/sets/320e489e-…`, signed in as Cara Clinician.

---

## Found while exploring

- **At 200 % zoom the staff header clips.** On a 1512×717 window zoomed to 200 % (a 756 px CSS
  viewport) the top bar does not reflow: the "Episodes" nav pill is partly hidden behind the
  "CLINICIAN" badge and the user's name disappears. The page body itself is fine (no sideways
  scrolling). Screenshot: `zoom200_staff_validate.png` (path at the end). Cosmetic, but the
  accessibility statement promises 200 % zoom "without text running off the screen".
- **The Episodes list table scrolls sideways at 200 %** (`scrollWidth` 885 vs `clientWidth` 756).
  A data table is an explicit exception to WCAG 1.4.10 Reflow, so I have **not** counted it as a
  failure — recording it so nobody is surprised.
- **No error summary at the top of a Question Set.** T-02's expected result mentions "a summary at
  the top of the page"; there isn't one. What happens instead is arguably better and meets 3.3.1:
  each unanswered question gets "Response required." in a `role="alert"` `aria-live="polite"` box,
  and pressing Next moves the focus straight onto the first unanswered question's first radio. If
  the summary was meant to exist, it doesn't; if not, the test plan's wording is what is wrong.
- **T-16's bulleted branch could not be produced.** The seeded Demo pre-op HQ's "Low risk" rule only
  fires when there is **no** ASA grade, so an auto-triaged episode can never show
  "From the patient's own answers: Suggested ASA …" with a list. I tried diabetes = Yes and an
  anaesthetic problem = Yes; neither gives a grade in the seeded HQ, and both still auto-triaged.
  Only the "no grade" wording is reachable with the seeded data, and it is correct.
- **"Anaesthetist summary" is not offered in Trust A.** Hospital A1 and A2 offer only "Full POA" and
  the trust's own "PROMs letter", because Trust A has a template of its own. I did T-18 at
  **Hospital B1** (Trust B), which has no templates of its own and so gets Preopsis's three.
- **Opening an episode reads it twice.** The episode page fires `GET …/episodes/{eid}` and
  `GET …/episodes/{eid}/hq` **twice each** on one load (all 200). Every read is an audit row, so the
  Audit page shows each view doubled. Nothing to do with this session — noted because it is visible
  in T-24's rows.
- **Tab from the status dropdown reaches "Cancel episode" before the form it just opened.** Choosing
  a new status opens "Change the status to …" underneath, but the next Tab stop is the red
  **Cancel episode** button beside the dropdown (DOM order), and Enter there opens the cancel form.
  It asks for a reason, so nothing is lost, but with the keyboard it is easy to land on. Cosmetic.
- **Opening "Add comment" does not move the focus into the box** — the focus is dropped to the body
  and one more Tab reaches the textarea. Minor.
- **Cross-trust URL** `…/o/<Trust A>/h/<A1>/episodes/<a Trust B episode id>` → "Episode not found."
  Correct.
- **Dropdowns, modals, drawers and the document menu are all keyboard-workable**: the combobox opens
  with ↓, options are chosen with the arrow keys and Enter, Escape closes and gives the focus back.

## The accessibility statement (T-21), measured against what I saw

The draft is honest about the designer, the dropdown and the PDF font. Three of its promises are
**not kept today**, all because of F1 and F2:

1. "you should be able to **use it with a keyboard only, without a mouse**" — not true of the
   Episodes list (F1).
2. "The patient's pages and the clinical pages aim to meet … **level AA in full**" — not true of the
   Validate page's "Patient answered" line (F2).
3. "**zoom in to 200 % without text running off the screen**" — the staff header clips at 200 %.

## Console and network errors

None. No console errors or warnings on the patient's pages, the episode page, Validate, the POA
Summary, the Staff, Settings, Audit or Due for deletion pages; every `/api/` request on the pages I
watched returned 200 (the deliberate cross-trust URL returned the expected "Episode not found").

## Hand checks for Rahul

- **T-20 — VoiceOver on the patient's form.** No screen reader is drivable from here.
- **A real phone and real Safari printing** (both outside this session, per the brief).
- **The rule under a PDF title on paper.** I measured it in the rendered PDF (≈8 pt of white); nobody
  has looked at a printed sheet.
- **Chrome's own zoom control.** Chrome would not resize its window below ~600 px and the extension
  could not set the page zoom, so 320 px, 390×844 and 200 % were done in **Playwright** (the repo's
  own `e2e/.venv`), driving a real Chromium at those viewport sizes and injecting the repo's pinned
  `axe-core` on every screen. A 200 % zoom was done as a halved CSS viewport (756×358 of a 1512×717
  window), which is what browser zoom does to the layout. Worth one pass with Chrome's real zoom.

## Where the pictures are

- GIFs (in `~/Downloads`): `S67-T01-patient-keyboard.gif` (the main happy path, keyboard only),
  `S67-F1-episodes-list-keyboard.gif` (F1).
- Screenshots and the axe/contrast output:
  `/private/tmp/claude-501/-Users-rahul-poised/bbcb301a-e3cf-417d-8a89-547c8a249055/scratchpad/s67/`
  (`320px_*.png`, `390_sections_list_with_badges.png`, `zoom200_staff_*.png`, `report.json`).
  The scripts that produced them are beside them (`narrow.py`, `narrow2.py`, `contrast2.py`).
