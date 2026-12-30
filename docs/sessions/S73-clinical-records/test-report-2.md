# S73 manual test report 2 (retest)

**Summary: 17 passed, 0 failed, 1 blocked (a hand check for Rahul).**

| | |
|---|---|
| Session | S73 — clinical records, the boxes and the table |
| Round | Retest after verification 1's F-1 fix ("a column's entry action covers every entry in it") |
| Tester | manual-test agent (automatic mode, run by the conductor) |
| When | 30 December 2026, 15:10–15:35 GMT |
| Commit | `b792021` (the S73 work is uncommitted: 59 changed/untracked paths) |
| App | `make dev` on http://localhost:3000, API `/api/health` ok |
| Browser | Chrome, Claude in Chrome extension, 1512×861 CSS px |
| Users | Cara Clinician, Ada Admin |

**What this round covered.** Retest mode: the previous report had **no failures**, so the work was
the plan's **new T-10a** (verification 1's F-1), the one **Blocked** case from report 1 (T-14.4,
still blocked), every **regression case R-01–R-06**, the main happy paths, and the three cases the
fix's own code touches (T-09, T-10, T-21, T-13). Exploration went after the new panel.

**Test data made for this run** (Trust A, Hospital A1, all made up):

- `Tara MT S73 1512 Twoent` (Female, 18 Apr 1962) — episode `952fa211…`, the main episode,
  **cancelled** at the end by T-21
- `Sam A11y C 3012 150649 a580` — episode `7e786fe6…` (an existing E2E episode) used for R-02, R-03,
  R-04; a task `MT S73 1520 check the bloods` was added and completed, a height/weight entry added,
  a MUST assessment added, and the status moved Ready for POA → POA complete

Nothing was changed in Settings or the opt-ins this round, so there was nothing to put back.

## Results

| Case | Result | Note |
|---|---|---|
| **T-10a A column that holds two entries** (new, verification 1 F-1) | **Pass** | See below — every one of the plan's five expectations met |
| T-10 A whole entry entered in error (single-entry column) | **Pass** | Headed "The entry of 30 Dec 2026" (singular), named all three values, "Say why the entry was entered in error." with no reason, the column left at once, and the value corrected inside that entry kept **both** its values in the history (80 and 92 struck through under one reason) |
| T-09 One value entered in error | **Pass** | "Say why the reading was entered in error."; the 24 Dec column went (it held nothing else), the region's name dropped 6 columns → 5, and "Show 1 entry entered in error" appeared |
| T-08 Correcting one value | **Pass** | "Say why the reading is corrected."; the new value in the **same** column with a `CORRECTED` badge; the out-of-range warning fires on a correction too, naming the **women's** creatinine range (45 to 84); the history shows the old value struck through with the reason |
| T-02 One entry, several lines | **Pass** | 180.0 / 100.0 in one column, **Hospital BMI: 30.9**, "Show all lines (9 with no values)" |
| T-05 High and Low, for a woman | **Pass** | Warning named only haemoglobin and the women's range (120 to 150); "118 Low", sodium plain; Change **−8** with a real U+2212 minus (checked by code point) |
| T-13 Many columns scroll sideways | **Pass** | 6 columns; the box opens at its newest (`scrollLeft` 181.5 = its maximum); the page has no sideways scroll (`scrollWidth == clientWidth` 1512); the **Line** header is `position: sticky` and stays at the same x at both ends of the scroll |
| T-14 Keyboard (the new panel) | **Pass** | Tab reaches each entry's own button, which is named **"Mark the entry entered in error: measured 28/12/2026, 09:00"** (so two of them are told apart), `:focus-visible` matches and the ring is a 2px solid teal outline |
| T-16 The POA Summary | **Pass** | **Hospital BMI 27.8** beside **Patient reported BMI**; a **Clinical records** section with a table per box, "118 Low"; switching the tabs fired **no** API request at all |
| T-17 step 8 (a template saved before this session) | **Pass** | Preopsis's **Full POA** (whose `observations` block names no `boxes`) shows **Vital signs only** on the page *and* in the PDF, although the episode has a Haemoglobin 130 |
| T-21 A cancelled episode | **Pass** | Both tables still shown; **no** Add an entry and **no "…"** anywhere in the card (only the cells' history buttons and the show/hide toggles); a cell's panel offers neither Correct nor Entered in error, but still shows the correction and its reason |
| T-24 The audit log | **Pass** | "Recorded a clinical record entry" (19), "Corrected a clinical record value" (4), "Marked a clinical record entry entered in error" (3) and "Marked a clinical record value entered in error" all present and naming the patient and hospital. **Report 1's exploration item 2 is fixed:** the read row now reads **"Opened an episode's clinical records"** |
| T-25 Reload and deep links | **Pass** | A reload keeps the five Vital-signs columns, the two Blood-results columns, the `CORRECTED` badge and both "entered in error" lists exactly |
| R-01 (S46) The hospital BMI feeds the assessments | **Pass** | STOP-Bang's BMI filled **30.9** with a **Hospital BMI** badge and age 64 with **Profile**; after Confirm and a weight correction the card reads "The hospital BMI is now 27.8 (30.9 when confirmed)." |
| R-02 (S49) MUST takes the hospital's numbers | **Pass** | MUST's **BMI 21.5** (badge "Hospital BMI") and **Weight now 62** (badge "Hospital weight"), both from the clinical record entered a minute earlier |
| R-03 (S55) A document on paper is unchanged | **Pass** | **Full POA** PDF (2 pages, DejaVuSans embedded): the patient line "Sam A11y C 3012 150649 a580 · Date of birth 17 May 1980 · NHS number — · Hospital number E2E" at the top of **both** pages, "Full POA · Generated 30/12/2026, 15:24 by Cara Clinician · **Page 1 of 2** / **Page 2 of 2**" at the foot, and the headings in the template's block order (Patient details → Status and ASA → Clinical records → Assessments and scores → General notes → Question Set summary → Corrections → Tasks → Files list) |
| R-04 (S21) Tasks and the status still work | **Pass** | Task added for the nurse team, completed (Tasks (0 open), DONE, Re-open), and "Ready for POA → POA complete" recorded in the status history, with the records untouched |
| R-05 (S11) The episode page loads everything once | **Pass** | A controlled single page open as Ada gave **exactly one** "Opened an episode's clinical records" row (Information and tasks each gave two — React StrictMode's double effects in dev, pre-existing and not S73's) |
| R-06 (S67) The accessibility check | **Pass** | axe-core 4.14.1 scoped to the Clinical records card: **0 violations** with the Add-an-entry form open (11 inputs), and **0 violations** with the new two-entry **…** panel open |
| T-14.4 VoiceOver | **Blocked** | A real screen-reader read — hand check for Rahul, as in report 1 |

## T-10a in detail (the fix works)

Fresh episode, **Blood results**:

1. Entry at **08:00** — Haemoglobin 130, Sodium 140.
2. Entry at **14:00** — White cells 7.2, Platelets 260. The table kept **one** heading, `30 Dec 2026`,
   with all four lines in it. ✔
3. That column's **…** is now labelled **"The 2 entries of 30 Dec 2026: what can be done with it"**,
   and the panel is headed **"The 2 entries of 30 Dec 2026"** with the line
   *"This column holds 2 entries, measured at different times. Each is marked on its own."* ✔
   Each entry is a card of its own: `Measured 30/12/2026, 08:00` with its two values, then
   `Measured 30/12/2026, 14:00` with its two, each with its own **Mark the entry entered in error**. ✔
4. Marked the **first** (08:00) with a reason (an empty reason was refused with "Say why the entry
   was entered in error."). Haemoglobin and Sodium left the table; **White cells 7.2 and Platelets
   260 stayed in that column**; the panel **stayed open** on the one entry that is left and
   re-headed itself **"The entry of 30 Dec 2026"**; "Show 1 entry entered in error" appeared. ✔
5. Marked the remaining entry too. The column went, the panel closed, and **"Show 2 entries entered
   in error"** lists both, each under its own time heading with its values struck through and its
   **own** reason. ✔

Also checked beyond the plan:

- **Three entries in one column** works the same: the button and panel read **"The 3 entries of
  28 Dec 2026"**, listing 09:00, 17:00 and 21:00 in time order, each with its own values and button;
  marking the 21:00 one left the other two and the panel re-headed itself "The 2 entries of…".
- The same panel appears in **Vital signs**, not just Blood results.

**One small difference from the plan's wording,** not a fault. The plan expects at step 4 that
"sodium's row disappears, the haemoglobin cell reads —". What actually happens is that **both** rows
leave the table, because neither line has a value in **any** column any more, so both move into
**Show all lines (8 with no values)** — where they do read "—". That is T-02's own rule for a line
with no values, so the plan's parenthetical is the thing that's slightly off, not the app.

## Failures

None.

## Hand checks for Rahul

1. **VoiceOver on the table** (T-14 step 4). The markup is right (`<th scope="col">` dates,
   `<th scope="row">` line names, a named focusable `role="region"` scroll box, and now one named
   button per entry), but no tester here can drive VoiceOver. Same hand check as report 1 and S67's
   T-20.
2. **A real phone.** T-15 wasn't re-run this round (it passed in report 1 and the fix touches no
   layout); Chrome here still refuses to shrink below 500 px, so touch on a real device is untested.
3. **Printing a Clinical records table on paper** (the PDF was read, not printed).

## Found while exploring

1. **The region's name now counts columns, and agrees in number** — report 1's exploration item 1 is
   fixed. Seen as "Vital signs, **1 column**", "Blood results, **2 columns**", "Vital signs,
   **6 columns**", and it follows along as entries are marked in error (6 → 5).
2. **A forced double POST of the same entry's "entered in error" is refused cleanly.** With every
   `fetch` delayed 2.5 s and the DOM button clicked twice synchronously (which bypasses React's own
   disabling, so it's harder than a real double-click), the first POST answered **204** and the
   second **409**. The database holds **one** row, marked once, with one `errorAt` and one reason —
   checked in the API's own reply. Nothing wrong is shown to the user; the 409 is swallowed and the
   panel simply re-renders without that entry. Worth knowing, not a bug: report 1's T-11 showed a
   real second click can't get through at all.
3. **The "entered in error" list reads in the box's line order** (report 1's exploration item 3):
   08:00 lists Haemoglobin then Sodium, 15:13 lists Haemoglobin, Urea, Creatinine — all the box's
   order. This run couldn't force an entry order that differs from the form's field order, so the
   fix is consistent with what's shown but wasn't exercised against a contrary case.
4. **Still there, still not S73's (report 1, item 4):** the green "Confirmed by … on …" line in the
   **Assessments** card (`data-testid="assessment-confirmed"`) is axe's one serious violation on the
   episode page — contrast 3.44:1 where WCAG 2.2 AA wants 4.5:1. It is S47/S48's.
5. **A small thing in the new panel's wording.** Its standing explanation says *"Mark a whole entry
   entered in error… Every value of it that still counts stops counting"* — written for one entry —
   and then the line below it says the column holds several. Both are true and the per-entry cards
   make it plain, but on a three-entry column the first paragraph reads as if one press would take
   the lot. Cosmetic.

## Console and network errors

None. `read_console_messages` found no error or warning on any page visited, and of the **127**
`/api/` requests watched across the run every one answered 2xx/204 except the single deliberate
**409** from the forced double POST described above.

## Where the files are

- `~/Downloads/S73-T10a-two-entries-in-one-column.gif` — T-10a, the new case, end to end (make the
  two entries, open the column's **…**, mark the first, mark the second).
- `~/Downloads/S73-happy-path-add-entry.gif` — report 1's happy path, still there.
- `~/Downloads/Full POA - Sam A11y C 3012 150649 a580 - 2026-12-30.pdf` — R-03's PDF.

No failure GIFs: nothing failed.
