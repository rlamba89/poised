# S73 manual test report 3 (retest)

**Summary: 20 passed, 0 failed, 1 blocked (a hand check for Rahul).**

| | |
|---|---|
| Session | S73 — clinical records, the boxes and the table |
| Round | Retest after verification 2's **F-2** fix (migration 00056's backfill, and `recordTable`'s two guards) |
| Tester | manual-test agent (automatic mode, run by the conductor) |
| When | 30 December 2026, 16:20–16:40 GMT |
| Commit | `b792021` (the S73 work is uncommitted: 62 changed/untracked paths) |
| App | `make dev` on http://localhost:3000, `/api/health` ok |
| Browser | Chrome, Claude in Chrome extension, 1512×861 CSS px |
| Users | Cara Clinician, Ada Admin |

**What this round covered.** Retest mode: report 2 had **no failures**, so the work was the plan's new
**T-08a** (verification 2's F-2, a value corrected *before* the migration ran), the one **Blocked**
case from reports 1 and 2 (T-14.4, still blocked), every **regression case R-01–R-06**, the main
happy paths, and the cases the fix's own code touches (T-02, T-03, T-08, T-09, T-10a, T-16, T-17,
T-21, T-25) — because F-2's fix changed `recordTable`, which draws **every** table, on the card, on
the POA Summary and on paper. Exploration went after pre-S73 data.

**Test data made for this run** (Trust A, Hospital A1, all made up):

- `Fiona MT S73 1630 Threeround` (Female, 18 Apr 1962) — episode `336b908a…`, the main episode
- Existing episodes used read-only or lightly: `e661cfdf…` ("Sam J12 MUST…", T-08a and R-02),
  `0141528a…` (an archived E2E episode with a three-link pre-S73 correction chain, exploration and
  T-21), `971c364b…` (an E2E episode, R-04's task and status move, T-03 and T-09)

Nothing was changed in Settings or the opt-ins this round, so there was nothing to put back.

## Results

| Case | Result | Note |
|---|---|---|
| **T-08a A value corrected before the migration** (new, verification 2 F-2) | **Pass** | Every expectation met — see below |
| T-01 The card, the two boxes and an empty table | **Pass** | "Hospital BMI: Not measured yet (needs a height and a weight)", Vital signs then Blood results, each with **Add an entry** and **No entries yet.** |
| T-02 One entry, several lines | **Pass** | Measured at pre-filled with now and "The time you save it, unless you change it."; 180.0 / 100.0 in one column; **Hospital BMI: 30.9**; "Show all lines (9 with no values)" expands to the 9 dashes and collapses again |
| T-03 Blank lines aren't saved; at least one is needed | **Pass** | "Fill in at least one line."; "Enter the diastolic." with only the systolic, nothing saved; the BP then joined the day's column; a **second** BP the same day split the day into two columns headed **30/12/2026, 16:22** and **30/12/2026, 16:38** (the other day stays a date), with Change **+4/+2** |
| T-05 High and Low, for a woman | **Pass** | "Haemoglobin 118 g/L is outside the usual range (120 to 150). Save it anyway?" naming nothing else; after Save anyway the cell reads **118 Low**; Change uses a real U+2212 minus (**−10.0**, checked by code point) |
| T-08 Correcting one value | **Pass** | "Say why the reading is corrected." with no reason; the new value **in the same column** with a `CORRECTED` badge; the history shows 100.0 struck through with the reason; the hospital BMI followed (30.9 → 27.8 → 21.6) |
| T-09 One value entered in error | **Pass** | "Say why the reading was entered in error."; the column went (it held nothing else) and **Show 1 entry entered in error** names Ada, the day and the reason |
| **T-10a A column that holds two entries** | **Pass** | All five expectations — see below |
| T-15 Phone size (390×844) | **Pass** | Rendered at 390 px (Chrome here still refuses a window under ~500 px, so the page was loaded in a 390 px iframe, as in report 1): the page has **no** sideways scroll (`scrollWidth` 386 = viewport) while the table's region scrolls inside its card (`scrollWidth` 423 > `clientWidth` 320, `overflow-x: auto`) and the **Line** column stays in view |
| T-16 The POA Summary | **Pass** | **Hospital BMI 27.8** beside **Patient reported BMI**; a **Clinical records** section with a table per box, "118 Low"; switching the tabs fired **no** fetch at all |
| T-17 Documents and the PDF (steps 3–8) | **Pass** | A trust template naming both boxes shows a table per box on the page **and** in the PDF (Vital signs 180.0 / 70.0 / BMI 21.6, then Blood results 118 Low), "Page 1 of 1"; **Full POA** (saved before this session) shows **Vital signs only** on the page and in its PDF although the episode has a haemoglobin |
| T-21 A cancelled or archived episode | **Pass** | On archived `0141528a…`: both tables still drawn with their `CORRECTED` badge and in-error list; **no** Add an entry, **no "…"**, and a cell's panel offers neither Correct nor Entered in error |
| T-24 The audit log | **Pass** | All five wordings present and naming the patient and hospital: "Opened an episode's clinical records" (30), "Recorded a clinical record entry" (5), "Corrected a clinical record value" (2), "Marked a clinical record value entered in error" (1), "Marked a clinical record entry entered in error" (2) |
| T-25 Reload, the back button and deep links | **Pass** | A reload keeps both columns, the badges and the in-error lists; Back out of an open cell panel lands on the previous episode with its table unchanged; no crash |
| R-01 (S46) The hospital BMI feeds the assessments | **Pass** | STOP-Bang's BMI pre-filled **27.8** with a **Hospital BMI** badge and age 64 with **Profile**; after Confirm and a weight correction the card reads "The hospital BMI is now 21.6 (27.8 when confirmed)." |
| R-02 (S49) MUST takes the hospital's numbers | **Pass** | On `e661cfdf…` MUST reads **BMI 19** ("Hospital BMI") and **Weight now 55** ("Hospital weight") — the **corrected** value from a pre-S73 correction, not the 60.0 it replaced |
| R-03 (S55) A document on paper is unchanged otherwise | **Pass** | **Full POA** PDF, 2 pages: the patient line "Fiona MT S73 1630 Threeround · Date of birth 18 April 1962 · NHS number —" at the top of **both** pages, "Full POA · Generated 30/12/2026, 16:28 by Cara Clinician · Page 1 of 2 / Page 2 of 2" at the foot, and the headings in the template's block order (Patient details → Status and ASA → Clinical records → Assessments and scores → General notes → Question Set summary → Corrections → Tasks → Files list) |
| R-04 (S21) Tasks and the status still work | **Pass** | Task added for the nurse team and completed (Tasks (0 open), DONE, Re-open); "Ready for POA → POA complete" in the status history; the records untouched |
| R-05 (S11) The episode page loads everything once | **Pass** | A controlled single page open as Ada gave **exactly one** `observation.list` row (task.list, information.list, episode.view and answers.view gave two each — React StrictMode's double effects in dev, pre-existing and not S73's) |
| R-06 (S67) The accessibility check | **Pass** | axe-core scoped to the Clinical records card with the **Add an entry** form open: **0 violations** (wcag2a/2aa/21a/21aa/22aa) |
| T-14.4 VoiceOver | **Blocked** | A real screen-reader read — hand check for Rahul, as in reports 1 and 2 |

## T-08a in detail (F-2 is fixed)

Signed in as **Cara Clinician**, episode `e661cfdf-5934-410b-ba35-8389fb582593` ("Sam J12 MUST 3012
103435 545b"), whose weight of 60.0 was corrected to 55.0 **before** S73's migration ran:

- the **Vital signs** table holds **one column** (30 Dec 2026) with **Height (cm) 170.0** and
  **Weight (kg) 55.0** carrying a small **CORRECTED** badge; ✔
- the card shows **no** "Show 1 entry entered in error" line anywhere; ✔
- opening the weight cell shows **Weight (kg): 60.0 kg struck through** (checked by computed
  `text-decoration-line`) under "Measured 30/12/2026, 10:34 · corrected by Cara Clinician: Made-up:
  weighed in outdoor clothes"; ✔
- **Hospital BMI 19**, from the corrected 55.0, and the POA Summary's Clinical records section says
  the same. ✔

Checked beyond the browser, on the database `make dev` is pointed at:

- `SELECT count(*) FROM observations o JOIN observations p ON p.id = o.corrects WHERE o.entry_id <> p.entry_id`
  → **0** (verification 2 counted 805), over **866** corrections in all;
- entries with no value that counts and nothing marked in error → **0**;
- migration `00056_observation_entries.sql` now backfills with the `WITH RECURSIVE` walk of the
  `corrects` chain, so the rule holds however long the chain.

**A three-link chain, from real pre-S73 data** (archived episode `0141528a…`, weight 100 → 90 → 381
→ 90, and a blood pressure that really was entered in error): the table shows **one** column, the
counting **90.0** with its `CORRECTED` badge, and its history lists **381.0, 90.0 and 100.0** struck
through, each with its own reason, oldest at the bottom. The in-error list holds **exactly one**
entry — the blood pressure, with who marked it and why. This is the shape F-2 got wrong and the
clearest proof the second guard (`inError` only when a reading really carries `errorAt`) is right.

## T-10a in detail (verification 1's F-1 still holds)

Fresh episode, **Blood results**: an entry at 08:00 (Haemoglobin 130, Sodium 140) and one at 14:00
(White cells 7.2, Platelets 260) shared **one** column headed `30 Dec 2026`. Its **…** reads
**"The 2 entries of 30 Dec 2026: what can be done with it"**; the panel is headed the same, says
*"This column holds 2 entries, measured at different times. Each is marked on its own."*, and lists
each entry with its time, its values and its own **Mark the entry entered in error**. An empty reason
was refused ("Say why the entry was entered in error."). Marking the **08:00** one took haemoglobin
and sodium away, left **White cells 7.2 and Platelets 260 in that column**, kept the panel open on
the remaining entry and re-headed it **"The entry of 30 Dec 2026"**. Marking that one too removed the
column, closed the panel, and **Show 2 entries entered in error** lists both under their own time
headings with their own reasons.

(As report 2 noted, the plan's parenthetical at step 4 — "sodium's row disappears, the haemoglobin
cell reads —" — is the thing that's slightly off: **both** rows leave the table, because neither line
has a value in any column any more, and both then read "—" under **Show all lines**. That is T-02's
own rule.)

## Failures

None.

## Hand checks for Rahul

1. **VoiceOver on the table** (T-14 step 4). The markup is right (`<th scope="col">` dates,
   `<th scope="row">` line names, a named focusable `role="region"` scroll box, one named button per
   entry), but no tester here can drive VoiceOver. Same hand check as reports 1 and 2, and as S67's
   T-20.
2. **A real phone.** T-15 passed by rendering the episode page at 390 px in an iframe; Chrome here
   still refuses to shrink a window below about 500 px, so touch on a real device is untested.
3. **Printing a Clinical records table on paper** (both PDFs were read, not printed).

## Found while exploring

1. **Two entries measured at the same minute are told apart only by their values** (cosmetic/minor).
   Where a column holds two entries whose `Measured at` is the same minute — which every pre-S73
   episode has, because readings used to be saved one at a time, and which staff can still make today
   — the panel's standing line says *"This column holds 2 entries, measured at **different times**.
   Each is marked on its own."*, which isn't true of them, and both buttons carry the **identical**
   accessible name `Mark the entry entered in error: measured 30/12/2026, 10:34`. Sighted users tell
   the two apart by the values listed above each button, so nothing is unreachable and nothing can be
   marked by mistake; a screen-reader user tabbing between the two buttons hears the same words twice.
   Seen on `e661cfdf…` (height and weight, both 10:34). Not a WCAG failure — names needn't be unique —
   and not in the plan.
2. **Odd input into the reason boxes is handled cleanly.** A whitespace-only reason is refused with
   "Say why the reading is corrected."; a 3,000-character reason is refused with **"The reason is too
   long (1,000 characters at most)."** and what was pasted stays in the box; emoji, an em dash and "≥"
   round-trip exactly, and leading and trailing spaces are trimmed.
3. **A correction of a correction keeps the column.** Correcting 100 → 90 → 70 on one weight left one
   column throughout, with the hospital BMI, the POA Summary, the document and the PDF all following
   the counting value.
4. **The three-link pre-S73 chain** described under T-08a above — worth keeping in mind as the case
   the old backfill broke worst.
5. **Still there, still not S73's:** report 1's item 4, the green "Confirmed by … on …" line in the
   **Assessments** card (S47/S48, in pending.md). This round's axe run was scoped to the Clinical
   records card, so it didn't re-measure it.

## Console and network errors

None. `read_console_messages` found no error or warning on any page visited, and of the **109**
`/api/` requests watched in the last window every one answered 2xx/204. The refusals exercised above
(empty reason, too-long reason, blank entry, missing diastolic) are all caught in the browser, so no
request is sent for them.

## Where the files are

- `~/Downloads/S73-happy-path-round3.gif` — the happy path: a new entry, a correction, then the
  two-entry column's **…** and both entries marked.
- `~/Downloads/Full POA - Fiona MT S73 1630 Threeround - 2026-12-30.pdf` — R-03 and T-17 step 8.
- `~/Downloads/MT S73 1350 Records - Fiona MT S73 1630 Threeround - 2026-12-30.pdf` — T-17 steps 5–6.

No failure GIFs: nothing failed.
