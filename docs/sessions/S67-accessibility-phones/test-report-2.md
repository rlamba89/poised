# S67 test report 2: accessibility, phones and browsers (retest)

**Summary: 17 passed, 0 failed, 1 blocked**

| | |
| --- | --- |
| When | 30 December 2026, 09:19–09:49 |
| Commit | `3e0ff81` (working tree dirty: S67's own changes are still uncommitted) |
| App | http://localhost:3000 (API `:8080` healthy), seeded local database, restarted by the conductor |
| Browser | Chrome, through Claude in Chrome (desktop 1568×756) |
| Also used | Playwright (the repo's own `e2e/.venv`) for the 390 px and 320 px widths, as in round 1 |
| Tester | manual-test, automatic mode, round 2 |

**Both of round 1's failures are fixed.** F1 (an episode could not be opened from the Episodes list
with the keyboard) and F2 (the orange "Patient answered: …" line missed AA contrast) both pass, as do
the two new cases the builder wrote for them.

**What this round covered:** the two failures (T-03, T-08), the blocked case (T-20), the two new
cases (T-27, T-28), every regression case (T-22–T-26), and the main happy paths — the whole patient
questionnaire by keyboard (T-01), the clinician's round (T-22), the error handling (T-02), windows
and Escape (T-04), the POA Summary's first tab (T-15) and the auto-triage card (T-16).

**Not re-run** (they passed in round 1, round 2 did not touch them, and they are not regression
cases): T-06 (200 % zoom), T-10–T-14 (plain PROMs names), T-17 (the pathway editor's "Counted from"),
T-18 (the gap under a PDF title) and T-19 (the early-admission warning). **Note for whoever runs
T-10–T-14 next:** PROMs, EQ-5D-5L and the Oxford Hip Score are **off again** for Hospital A1 — the
builder's full `make e2e` cleared them, exactly as the build notes warned.

**Test data made this round** (Trust A / Hospital A1): patient **`Kit MT S67 0935 Keyboard`**
(5 June 1972), episode `784390e5-…`, taken from new → patient sent → re-opened by Alex Author →
three Question Sets validated → review complete → **POA complete**, with one uploaded-then-removed
PDF and several General notes. Nothing else in the trust was changed; the one trust setting I opened
(Staff → Sign out everywhere) was cancelled, not applied.

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 the patient's whole questionnaire, keyboard only | **Pass** | Invite → date of birth → both Question Sets (arrow keys) → Send window → thank-you page, no mouse. Focus ring visible throughout (2 px teal outline). |
| T-02 an error is read out, and the focus goes to it | **Pass** | Three "Response required." boxes, each `role="alert" aria-live="polite"`; the focus jumps to the first unanswered question's first radio (`q_diabetes_sq_0`). No summary at the top, as the corrected case says. The wrong date of birth is refused in a `role="alert"` box on the page. |
| T-03 the clinician's work, keyboard only | **Pass (was F1)** | **Step 1 now works:** nine Tabs from the Episodes list land on the first row's patient name and Enter opens the episode. Validate, the answer change by arrow keys, Next, Validate, the POA tabs by ← →, the status change and Add comment all keyboard-only. |
| T-04 Escape closes a window, and the focus comes back | **Pass** | The Documents menu and the patient's Send window both close on Escape and give the focus back to the button that opened them; the window's close cross is named **"Close"**. |
| T-05 / T-07 the patient's pages at 320 px and 390×844 | **Pass (spot check)** | Sign-in, the link page, the date of birth and the home: `scrollWidth == clientWidth` at both widths — no sideways scrolling. The home's card, badges and the **Information** and **Files** buttons are not cut off at 390×844. |
| T-08 nothing lost its meaning | **Pass (was F2)** | The "Patient answered: …" line is now `rgb(154, 52, 18)` on its pale band: **6.73:1** (4.30→**7.31:1** on white). It was 3.96:1. I re-computed **every** visible text node against its real background on the episode page, Validate, the POA Summary, Settings, the Audit log and Due for deletion: **no failures at all** (3,622 nodes checked on the Audit page alone). The only low-contrast text left is seven **disabled** switch labels in Settings, which WCAG 1.4.3 exempts. Links inside sentences are underlined; nav pills are not. |
| T-09 the Staff page's buttons still do what they say | **Pass** | All five buttons present; "Give Cara Clinician more access"; "Sign Cara Clinician out everywhere?"; each hidden label begins with the printed words ("Add access for Cara Clinician", "Sign out everywhere for Cara Clinician", …). |
| T-15 the POA Summary's first tab | **Pass** | "Clinician's summary" while nothing was validated, "Validated summary" after one Question Set was. Steady after a reload and after the browser's Back and Forward. |
| T-16 the auto-triage card says what the patient answered | **Pass** | Card reads *Auto-triaged by the rule "Low risk"* … **"No answer of the patient's gives an ASA grade."**, matching "No suggested ASA: no answer gives an ASA grade" on the HQ card. (The bulleted branch stays unreachable with the seeded HQ, as the plan now says.) |
| T-20 VoiceOver on the patient's form | **Blocked** | Hand check for Rahul: no screen reader is drivable from here. |
| T-21 read the accessibility statement | **Pass** | Still marked a draft, still says nothing in the app shows it, still lists the four blanks. **Its three promises that round 1 could not keep are now kept or owned:** keyboard-only use is true of the Episodes list (F1), AA "in full" is true of the Validate line (F2), and the 200 % promise now carves out the staff top bar with a new known gap that explains why. Firefox really is in the journeys (`e2e/conftest.py`, `journeys/test_j17_firefox.py`), so that claim is true too. |
| T-22 the clinician's round still works | **Pass** | Episode made → patient sent → re-opened → three Question Sets validated → **Complete HQ review** → status **POA complete** → comment added, the last three keyboard-only. |
| T-23 files on an episode | **Pass** | PDF uploaded **Hospital only** → **Shared with the patient** → **Removed** with a reason; the row stays, struck through, badged REMOVED, with "Removed by Cara Clinician on 30/12/2026, 09:37: MT S67 R2: uploaded by mistake." |
| T-24 the audit log and its export | **Pass** | Rows appear; the date filter works; **Export CSV** downloaded `audit-2026-12-30-093954.csv` — correct header (`Time,Who,Email,Action,Hospital,Patients,Patient record IDs,Episode IDs,Route,Result`), 3,765 rows, all of them 30/12/2026. |
| T-25 due for deletion | **Pass** | The page opens, the note reads sensibly, and the **Settings** link inside it is underlined (the nav pill of the same name is not, correctly). No contrast failures. |
| T-26 Preopsis support | **Pass** | Grape banner "Preopsis support: viewing Trust A. You can look but not change anything", **Back to the console**, name + PREOPSIS SUPPORT badge + Sign out at the top right. The episode page offers only Documents, POA Summary and View — no Add task, no Add comment, no status control, no Edit dates. |
| **T-27 a list row opens with the keyboard** (round 1, F1) | **Pass** | Tab reaches the first row's patient name with a visible ring, Enter opens the episode, **one** Back returns to the list. Clicking the name, and clicking anywhere else in the row, open the same episode. The date in a patient's own episode list and the name in the Questionnaires list both open with Enter. The **⋮** menu opens its menu and does **not** open the questionnaire — with the mouse *and* with the keyboard (see "Found while exploring"). |
| **T-28 a form that opens in the page takes the focus** | **Pass** | **Add task** → the cursor is in the **Task** box (typed with no mouse; Tab then goes Task → Team → Add task → Back, inside the form). **Add comment** → the cursor is in the comment box. **Episode status** → the form opens with the cursor in **Reason**, and Tab goes Reason → Change status → Back, **not** out to Cancel episode. **Templates → New template** → the cursor is in **Name**. Two more in-page forms behave the same way: **Re-open HQ review** and **Remove file**. |

---

## Failures

**None.**

---

## Found while exploring

- **Double-pressing a save button saves twice.** Double-clicking **Save comment** (or pressing Enter
  on it twice) writes the General note **twice** — confirmed deliberately: two identical
  "MT S67 R2 double-click test" lines. The button is not disabled while the request is in flight and
  the form stays open with the text still in it. A General note can't be deleted, so the duplicate
  is permanent. **Minor, and not caused by this session** — S67 only put the cursor in the box; the
  same double-click was possible before. Worth a line in pending.md rather than a fix here.
- **A very long unbroken word makes one card scroll sideways.** A General note containing a
  120-character run of letters gives that card `scrollWidth` 1000 against `clientWidth` 926. The
  **page** does not scroll (`scrollingElement` overflow 0), so this is not the Reflow failure
  WCAG 1.4.10 is about, and no realistic clinical note does it. **Cosmetic.**
- **The row ⋮ menu is properly keyboard-workable.** Tab goes from the questionnaire's name to a
  button named *"E2E J12 VTE male 3012 091649 3a3d options"*, and Enter opens the menu with the URL
  unchanged. The `rowOpens` fix holds for the keyboard as well as the mouse.
- **Pressing Back inside an in-page form drops the focus to the body** instead of returning it to
  the control that opened the form (the status dropdown, Add comment, Re-open HQ review). The mirror
  image of T-28, and the same one-Tab cost. **Cosmetic.**
- **Round 1's "one empty scroll box" in the tab order is not a page element.** The trailing
  `<div></div>` under `<body>` has `tabIndex -1` and cannot be focused; what looks like a stop at the
  end of a page is the focus leaving the document for the browser's own UI. Nothing in the page is
  skipped.
- **SurveyJS's empty-list text is mouse-only wording.** On the patient's "Your allergies" and
  "Medicines you take regularly", the empty state reads *"Click the button below to add a new
  entry."* A keyboard or screen-reader user is told to click. **Cosmetic**, and it is the library's
  own string.
- **The Episodes table still scrolls sideways at 320 px and 390 px** (`scrollWidth` 885 either way).
  Unchanged from round 1, and a data table is an explicit exception to WCAG 1.4.10. The **episode
  page** and the **POA Summary** reflow in full at both widths (overflow 0).
- **A cross-tenant episode id** (`…/episodes/00000000-…-9999`) answers "Episode not found." Correct.
- **Odd input is handled.** A comment of leading spaces + emoji + accented letters + curly quotes +
  "≥" saved, with the leading spaces trimmed and every character kept.
- **The episode page still reads itself twice** (two `GET …/episodes/{eid}` and two `…/hq` per load,
  all 200). Already noted in round 1 and bound for pending.md; nothing in S67 touches it.
- **PROMs are off again for Hospital A1.** The builder's full `make e2e` cleared the opt-ins, as the
  build notes predicted. Nothing to fix — a note for the next tester.

---

## Console and network errors

None. No console errors or warnings on the patient's pages, the Episodes list, the episode page,
Validate, the POA Summary, Staff, Settings, Audit, Due for deletion or the support view. Every
`/api/` request on the pages I watched returned **200** (the deliberate cross-tenant URL returned the
expected "Episode not found").

---

## Hand checks for Rahul

- **T-20 — VoiceOver on the patient's form.** No screen reader is drivable from here.
- **A real phone and real Safari printing** (both outside this session, per the brief).
- **Chrome's own zoom control.** Chrome will not resize its window below about 600 px, so 390 px and
  320 px were done in **Playwright** (the repo's `e2e/.venv`) driving a real Chromium at those
  viewport sizes, as in round 1. One pass with Chrome's real zoom at 200 % is still worth doing by
  hand (round 1's staff-top-bar finding is now owned by the accessibility statement).
- **The rule under a PDF title on paper** (measured in the rendered PDF in round 1; nobody has looked
  at a printed sheet).

---

## Where the pictures are

- GIFs (in `~/Downloads`): `S67-R2-T01-patient-keyboard.gif` (the whole patient journey, keyboard
  only) and `S67-R2-T27-list-row-keyboard.gif` (Tab to a list row, Enter, the episode opens — F1
  fixed).
- Narrow-width screenshots and the scripts that made them:
  `/private/tmp/claude-501/-Users-rahul-poised/6260d484-92fd-45de-827c-b1ae3dd03205/scratchpad/`
  (`r2_390_*.png`, `r2_320_*.png`, `narrow_r2.py`, `patient_home_r2.py`).
