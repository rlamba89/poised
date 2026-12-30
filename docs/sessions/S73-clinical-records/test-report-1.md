# S73 manual test report 1

**Summary: 25 passed, 0 failed, 1 blocked (a hand check for Rahul).**

| | |
|---|---|
| Session | S73 — clinical records, the boxes and the table |
| Tester | manual-test agent (automatic mode, run by the conductor) |
| When | 30 December 2026, 13:28–14:15 GMT |
| Commit | `b792021` (the S73 work is uncommitted: 54 changed/untracked paths) |
| App | `make dev` on http://localhost:3000, API `/api/health` ok |
| Browser | Chrome, Claude in Chrome extension, 1512×799 CSS px (2560 device px) |
| Users | Cara Clinician, Ada Admin, Val Clinician, Bea Author, Sam Superadmin |

**Test data made for this run** (Trust A, Hospital A1):

- `Fiona MT S73 1330 Fem` (Female, 12 May 1960) — episode `f66ee8f2…`, the main episode
- `Mark MT S73 1330 Male` (Male, 15 Mar 1955) — episode `24efcfe8…`
- `Nic MT S73 1330 NotKnown` (Not known, 20 Jul 1970) — episode `bcc3b44a…`, **cancelled** in T-21
- Document template `MT S73 1350 Records` (Trust A, every hospital)

Settings and opt-ins were put back as they were found (the clinical-record ranges are back on
"Use Preopsis's default"; Clinical records at Hospital A1 is back on "Follow trust (On)").

## Results

| Case | Result | Note |
|---|---|---|
| T-01 The card, the two boxes, an empty table | **Pass** | "Hospital BMI: Not measured yet (needs a height and a weight)"; Vital signs then Blood results, each with Add an entry and "No entries yet." |
| T-02 One entry, several lines | **Pass** | Measured at pre-filled with now and the right hint; 180.0 / 100.0 in one column; BMI 30.9; "Show all lines (9 with no values)" reveals the rest with dashes |
| T-03 Blank lines; at least one needed | **Pass** | "Fill in at least one line."; "Enter the diastolic."; the BP joined the height/weight column; the second BP made a second column, both headed with a time; Change "+4/+2" |
| T-04 One bad value saves nothing | **Pass** | "Potassium must be from 1 to 10 mmol/L.", still "No entries yet.", 140 and 99 still in the boxes |
| T-05 High and Low, for a woman | **Pass** | Warning named only haemoglobin and the women's range (120 to 150); cell "118 Low", sodium plain; Change "−8" with a real U+2212 minus |
| T-06 The same values for a man | **Pass** | Warning named the men's range (130 to 170); the cell reads "126 Low" |
| T-07 A sex that is neither | **Pass** | No warning at all, the cell reads "118" with no High/Low, and one line under the table explains it |
| T-08 Correcting one value | **Pass** | "Say why the reading is corrected."; new value in the same column with a Corrected badge; the panel shows the old value struck through with the reason; Hospital BMI followed (30.9 → 27.8) |
| T-09 One value entered in error | **Pass** | "Say why the reading was entered in error."; the whole column went (it held nothing else); "Show 1 entry entered in error" names Cara, the day and the reason |
| T-10 A whole entry entered in error | **Pass** | "Say why the entry was entered in error."; the column left at once; every value struck through under one reason; the value corrected inside that entry kept both its values in the history |
| T-11 A second press while it saves | **Pass** | With every `fetch` delayed 2.5 s, a double press of Save entry made exactly one row, and a double press of Save correction exactly one correction (checked in the API's own reply) |
| T-12 Notes stay text | **Pass** | Both notes read as text with no High/Low and nothing in Change; a 2,550-character note is refused with "The note is too long (2000 characters at most)." and what was pasted stays |
| T-13 Many columns scroll sideways | **Pass** | 6 columns; the box opens scrolled to the newest (`scrollLeft` at its maximum); the page itself has no sideways scroll (`scrollWidth == clientWidth`); the Line column stays |
| T-14 Keyboard and screen reader | **Pass** | Tab reaches Add an entry, Enter opens the form, Tab runs through every box (all labelled, all `tabindex 0`), Enter on Save entry saves; the scroll box takes focus with a visible ring and the arrow keys scroll it; Enter on a value opens its history and moves focus into the panel; `<th scope="col">` dates and `<th scope="row">` line names. A real VoiceOver read is a hand check. |
| T-15 Phone size (390×844) | **Pass** (see the method) | Chrome would not resize below 500 px here, so the episode page was rendered in a 390 px-wide iframe of the same app: viewport 386 px, `scrollWidth == clientWidth` (no page sideways scroll), both tables scroll inside their cards, the Line column stays. |
| T-16 The POA Summary | **Pass** | Hospital BMI beside Patient reported BMI; a Clinical records section with a table per box, the last three entries, "118 Low"; switching the tabs fires no request at all |
| T-17 Documents and the PDF | **Pass** | New template → block **Clinical records** with both boxes ticked and a table each in the preview; the document shows a table per box with at most 3 columns; the PDF has both tables with their box names, every row whole, the patient at the top and "Page 1 of 1" at the foot; **Full POA** on the same episode shows **Vital signs only**, and in the platform editor only Vital signs is ticked |
| T-18 Settings: the ranges, by sex | **Pass** | Every line listed, blood tests included; haemoglobin, ferritin and creatinine have Men/Women boxes, the rest one range; Men: usual from 135 saved, survived a reload, and a new haemoglobin warned against the trust's own range |
| T-19 Settings: what's refused | **Pass** | 9999 → "Haemoglobin: the usual range must be inside its hard limits, lowest first."; an empty box → "Haemoglobin: give its six limits as numbers."; −1 stays as typed and Go answers "Haemoglobin: a limit can't be below 0."; two tabs → "Someone else changed the clinical record ranges. Reload to see them, then make your change again." with a Reload button |
| T-20 Another hospital and another trust | **Pass** | Val (Hospital A2) and Bea (Trust B) both get "You don't have access to this hospital" and the API answers 404 "Hospital not found." |
| T-21 A cancelled or archived episode | **Pass** | Cancelled: both tables still shown; no Add an entry, no "…", and a cell's panel offers neither Correct nor Entered in error |
| T-22 Preopsis support reads but can't change | **Pass** | Grape banner "Preopsis support: viewing Trust A. You can look but not change anything"; both tables, no Add an entry, no "…", no Correct; Trust A's Audit page lists the reads as "Preopsis support: Sam Superadmin" |
| T-23 Clinical records turned off | **Pass** | No card on the episode, no Hospital BMI on the POA Summary, and the document block reads "Clinical records aren't turned on at this hospital." Turned back on afterwards. |
| T-24 The audit log | **Pass** | All four rows present and naming the patient and hospital: Recorded a clinical record entry (16), Corrected a clinical record value (5), Marked a clinical record value entered in error (1), Marked a clinical record entry entered in error (1) |
| T-25 Reload, Back and deep links | **Pass** | Reload keeps the table exactly; Back from an open cell panel and Forward again is clean; the address pasted into a second tab renders the same two tables and BMI |
| R-01 (S46) Hospital BMI feeds the assessments | **Pass** | STOP-Bang's BMI item filled 27.8 with a "Hospital BMI" badge; after confirming and then correcting the weight the card says "The hospital BMI is now 29.3 (24.7 when confirmed)." |
| R-02 (S49) MUST takes the hospital's numbers | **Pass** | On an episode with a sent HQ: BMI (Hospital BMI badge), Weight now (Hospital weight badge), Unplanned weight loss (HQ badge) |
| R-03 (S55) A document on paper is unchanged | **Pass** (substitute template) | Preopsis's "Anaesthetist summary" isn't offered to Trust A, which has its own templates, so **Full POA** was used: the patient line on both pages, "Page 1 of 2" at the foot, headings in the template's order |
| R-04 (S21) Tasks and the status still work | **Pass** | Task added for the nurse team, completed, and Ready for POA → POA complete recorded in the status history, with the records untouched |
| R-05 (S11) The episode page loads everything once | **Pass** | One `observation.list` audit row per page open (while `episode.view`, `answers.view`, `task.list` and `information.list` each appear twice — React StrictMode's double effects in dev, pre-existing) |
| R-06 (S67) The accessibility check | **Pass** | axe-core 4.x (served from the repo's own `node_modules`, removed afterwards) on the Clinical records card with the Add-an-entry form open: **0 violations**; the same with a cell's history panel open: **0 violations** |
| T-14.4 VoiceOver | **Blocked** | A real screen-reader read — hand check for Rahul |

## Failures

None.

## Hand checks for Rahul

1. **VoiceOver on the table** (T-14 step 4). The markup is right (`<th scope="col">` dates,
   `<th scope="row">` line names, a named focusable `role="region"` scroll box), but no tester here
   can drive VoiceOver. Same hand check as S67's T-20.
2. **A real phone.** T-15 was done by rendering the page in a 390 px-wide iframe because Chrome in
   this environment refuses to shrink its window below 500 px (`resize_window` reports success and
   the viewport does not change, so the window is probably full-screen). The measurements are real —
   the app ran at a 386 px viewport — but touch and a real device were not tested.
3. **Printing a Clinical records table on paper** (the PDF was read, not printed).

## Found while exploring

Nothing here failed a case in the plan. All of these are small.

1. **Cosmetic — the scroll box's name counts columns, not entries, and says "1 entries".**
   The table's `role="region"` is named "Vital signs, 7 entries" on an episode that really holds
   **10** entries in 7 columns (entries of one day share a column while no line repeats, which is the
   session's own rule). With one entry it reads "Vital signs, **1 entries**". A screen-reader user is
   told a number that is neither the entries nor, in words, grammatical. "7 columns" or
   "7 dates" would say what it means.
2. **Minor — the audit's read row still says "observations".** S73 renamed the feature to
   **Clinical records** on the card, the setting group, the feature switch, the ranges setting and the
   document block, and renamed the four change actions in the audit ("Recorded a clinical record
   entry", …). The read is still **"Opened an episode's observations"**, which is now the only place
   in the trust-facing UI that says the old word. (Seen on Trust A's Audit page as Ada and as support.)
3. **Cosmetic — "Show 1 entry entered in error" lists the values in the order they were entered,
   not the box's line order.** The entry of 28/12/2026 lists White cells, then Urea, then Platelets;
   the box's order is Haemoglobin, White cells, Platelets, … Urea. The table itself is in the right
   order, so only the history list reads oddly.
4. **Pre-existing, outside this card — one serious axe violation on the episode page.** The green
   "Confirmed by Cara Clinician on 30/12/2026, 13:58" line in the **Assessments** card
   (`data-testid="assessment-confirmed"`) has a contrast of 3.44:1 (#2f9e44 on #fff at 14 px) where
   WCAG 2.2 AA wants 4.5:1. It is S47/S48's, not S73's, and is the page's only violation.
5. **Pre-existing, outside this card — with Clinical records off, a confirmed assessment still shows
   its "Hospital BMI" source badge** beside an empty BMI box (seen on STOP-Bang during T-23). Nothing
   of the patient's is shown; it just looks odd.
6. **Good, worth knowing:** the form is forgiving and precise where it matters.
   - `  72 ` (leading and trailing spaces) is accepted as 72; `🙂abc` in Height is refused with
     "Height: enter a number." and nothing is saved.
   - `36,8` (a comma decimal) is accepted as 36.8.
   - A time before the patient's date of birth: "The time it was measured can't be before the
     patient's date of birth."
   - A time in the future: "The time it was measured can't be in the future."
   - Diastolic above systolic: "The diastolic must be lower than the systolic."
   - A made-up or malformed episode id under Trust A's own path: 404 "Episode not found."
   - The "Measured at" hint ("The time you save it, unless you change it.") disappears once you
     change the time, which is right but shifts the fields up by a line — easy to click the wrong box
     if you are aiming by eye. Worth a thought, not a bug.

## Console and network errors

None. `read_console_messages` found no error or warning on the episode page, and of the 126 `/api/`
requests watched across the run every one answered 2xx except the deliberate refusals in T-19, T-20
and the exploration (409 / 404 / 400 as expected).

## Where the files are

- `~/Downloads/S73-happy-path-add-entry.gif` — the happy path (open the form, fill it, save, open a
  cell's history) on the male episode. No failure GIFs: nothing failed.
- `~/Downloads/MT S73 1350 Records - Fiona MT S73 1330 Fem - 2026-12-30.pdf` — T-17's PDF.
- `~/Downloads/Full POA - Sam J17 3012 132609 0cac - 2026-12-30.pdf` — R-03's PDF.
