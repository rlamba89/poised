# S74 manual test report 2 — a trust's own clinical record boxes (retest)

**Summary: 15 passed, 0 failed, 1 blocked**

- **Tester:** automatic run (`/manual-test S74 retest auto`), Claude in Chrome.
- **When:** 31 December 2026, 13:08–13:35 GMT.
- **Build:** `ef899c1` plus S74's uncommitted working tree (`git status` not clean: the S74 changes,
  including test report 1's fixes). `make dev`, restarted by the conductor.
- **Where:** http://localhost:3000, Postgres in Docker. Chrome, desktop, CSS viewport 1512×861.
- **What this round covered:** both failures of report 1 (F-1, F-2), the blocked case (T-16), the four
  "found while exploring" items the builder fixed, the plan's corrected expectations (T-04, T-06,
  T-07.3), every regression case R-01–R-06, and the main happy paths (T-02, T-05, T-10, T-11).
- **Data made for this run:** the boxes **MT S74 1320 Echo retest** (5 lines, every hospital, on the
  POA Summary) and **MT S74 1330 keys** (made entirely by keyboard), and new entries, corrections and
  "entered in error" marks on *Mabel MT S74 1150 Oakes* (Hospital A1, episode `d1ff218c…`).
- **Database left as found** apart from that test data. For R-03 the trust's **clinical record
  ranges** were taken off Preopsis's default (heart rate usual-to 120 → 85) and **put back to
  Preopsis's default** afterwards. Nothing else was changed; the box renamed in T-14 keeps the name
  tab 2 saved (`MT S74 1145 refusals (tab 2) t2b`), which is the point of that case.
- **Note:** the leftover e2e data (`Echo J18 …`, `MRSA screen J18 …`, several CRP lines) is still
  there. Not a fault; it only makes the lists long.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 the page from Settings, Preopsis's boxes first | Pass | The link is under Clinical record ranges; Vital signs and Blood results first, marked PREOPSIS'S, no Retire. |
| T-02 a new box with a line of every type | Pass | Date, Text, Choice (Impaired = Abnormal), Yes/no (No = Abnormal), Number; the preview named each; saved as **5**, Every hospital, Yes. |
| T-04 (part) a used number line re-opened | Pass | Decimals **0** and Refuse below **0** are now filled on *Ejection fraction* (exploring 4 fixed). |
| T-05 a clinician fills in a trust's box | Pass | Own control per type, the range warning, two columns oldest-left, "Impaired, Abnormal", "No, Abnormal", **+20** on the number only, dates as days. |
| T-06 correct each type, mark one entered in error | **Pass** (was F-1) | A single value marked in error is now a button that opens its history — see below. |
| T-07 refused values | **Pass** (incl. the corrected .3) | `12.5` is refused **at once** ("Ejection fraction: enter a whole number."), with no "Save it anyway?" first. |
| T-10 the POA Summary and the tick | Pass | The new box with its entry is on the Summary; **MRSA screening** (tick off) is not; a box with no results isn't. |
| T-11 a document names the trust's box | Pass | **Echo letter** draws and its PDF (2 pages) shows Echo results only, the choices in words, "No, Abnormal", the 950-character text whole. |
| T-13 (part) who may see the page | Pass | **Cara**: "Only admins of the whole trust can see the trust's clinical record boxes."; **Sam** reads it under the support banner with no Add a box, Edit or Retire. |
| T-14 reload, deep links and the back button | **Pass** (was F-2) | The stale save now says so and offers **Reload** — see below. |
| T-16 by keyboard, and at 200% zoom | **Blocked** (part) | Keyboard: **Pass**, a whole box made, a line moved and saved with Tab/Enter/Space. Zoom and 320 px: this browser still can't resize itself (B-1). |
| R-01 (S73) Preopsis's boxes still work | Pass | New entry 170/82 → hospital BMI **28.4**, "No change" on height, +7.0 on weight; haemoglobin 105 **Low** with Change **−13**. |
| R-02 (S46/S73) correct and entered in error | Pass | Weight 82 → 78 with a reason: same column, CORRECTED, hospital BMI followed to **27**, Change recomputed. |
| R-03 (S46) the trust's ranges in Settings | Pass | Heart rate usual-to 85 saved; the stored 100 then read **100 High** and a new 100 warned "(50 to 85)". Put back to Preopsis's default. |
| R-04 (S54/S55) a template with no clinical records block | Pass | The seeded **Full POA** still shows Vital signs only, in the page and in its PDF. |
| R-05 (S47) assessments read Preopsis's lines | Pass | STOP-Bang's BMI pre-filled from the **Hospital BMI** (26, then 27 after the correction), age 68 from *Profile*. |
| R-06 (S65) Preopsis support | Pass | Records shown, no Add an entry, no column "…", no Correct and no Entered in error; the in-error history panel still opens, read-only. |

Not re-run (passed in report 1, untouched by the fixes): T-03, T-08, T-09, T-12, T-15 and T-13's
Alex / Sue / Bea rows.

## Test report 1's failures

### F-1 — a single value marked entered in error — **fixed**

On **MT S74 1320 Echo retest** I marked *Reported by* ("Dr Example") entered in error with the reason
"Wrong reporter typed in". The cell becomes **—** and is still a button named "Reported by entered in
error on 31 Dec 2026: its history"; pressing it opens a read-only panel:

> **Reported by: entered in error** — ~~Reported by: Dr Example~~ · Measured 31/12/2026, 13:15 ·
> entered by Cara Clinician · Entered in error: marked by Cara Clinician on 31/12/2026, 13:17:
> Wrong reporter typed in

with only **Close** — no Correct and no Entered in error, as it should be. The same now works on the
two values report 1 left behind: **Vital signs → Blood pressure** (one of Preopsis's own lines) and
**MRSA screening → Site**, whose row no longer hides behind "Show all lines". Marking a *whole* entry
still takes it out of the table and into "Show 1 entry entered in error", which lists every value
struck through with who, when and why.

### F-2 — the stale save on the boxes page — **fixed**

Two tabs on the boxes page, both editing *MT S74 1145 refusals*; tab 2 renamed it and saved; tab 1's
**Save** now draws a red `role="alert"`:

> This box was changed somewhere else since you opened it. Reload to see the latest version.
> **[Reload]**

**Reload** closes the form and shows the list with tab 2's name. The change really is refused and
tab 2's wins.

## The four "found while exploring" fixes

1. **A server refusal clears when the form changes.** Saving a new box named `MRSA screening` shows
   "The trust already has a clinical record box with this name (retired ones included)."; typing one
   more word in the name clears it at once. ✔
2. **No "Enter the box's name." before anything is typed.** **Add a box** opens clean. ✔
3. **Too many decimals are refused before the range warning.** ✔ (T-07.3)
4. **Decimals and Refuse below show on a used line.** ✔ (T-04 part)

## Hand checks for Rahul

### B-1 — 200% browser zoom and a 320 px window (T-16 step 2)

Still blocked in the tester's Chrome: `resize_window` to 390×844 answered "made the window 500×844"
but `window.innerWidth` stayed **1512**, and the page-zoom shortcuts are blocked for this tool.

**What I could measure instead.** I drove the same local app in a headless Chromium (the e2e
virtualenv's Playwright, read-only: sign in, open, measure, screenshot) at the two sizes:

| Page | 200% (756 CSS px) | 320 px |
| --- | --- | --- |
| Clinical record boxes | no sideways page scroll, nothing cut off | **page scrolls sideways** (scrollWidth 541 > 320): the "On the POA Summary" column and the Edit / Retire buttons sit off-screen |
| An episode's Clinical records | no sideways page scroll (the record table scrolls on its own) | no sideways page scroll (the record table scrolls on its own) |

The 320 px overflow is **not this session's**: at the same width the trust's other admin pages do the
same — **Procedures** scrollWidth 888, **Document templates** 580, **Care pathways** 457, **Settings**
393 — while Content library and Staff fit. So the new page behaves like its neighbours, and whether
staff list pages should fit a 320 px window at all is Rahul's call rather than an S74 fault. Please
still confirm by eye at a real 200% browser zoom.

## Found while exploring

1. **A server refusal on the *entry* form doesn't clear when the value changes.** On **Add an entry**,
   a save refused with "Date taken: the date can't be before the patient's date of birth." keeps that
   red line after the date is changed to a good one; it only goes on the next save. The same staleness
   the builder fixed on the **box** form (exploring 1) is still on the entry form. *Cosmetic/Minor.*
2. **Opening the box form drops focus.** Pressing **Add a box** with the keyboard opens the form but
   leaves focus on `<body>` (the button it was on is gone). The next **Tab** lands just above the form,
   so nothing is lost, but focus doesn't move into the form. *Cosmetic.*
3. **Moving a line keeps focus on the place, not the line.** Pressing **Move Note up** moves the line
   and leaves focus on the button at the same spot, which is now **Move Result up**. Pressing Enter
   twice therefore moves two different lines. *Cosmetic.*
4. **Not a fault:** before a line is named the move buttons read "Move the line up"; once it has a
   name they read **"Move Result up"** exactly as the plan expects.
5. **The entry form's warnings and refusals behaved.** Nothing filled in → "Fill in at least one
   line."; `150` → "Ejection fraction must be from 0 to 100 %."; a future date and a date before the
   date of birth each refused; a correction with no choice picked → "Left ventricle: choose one of its
   choices."; marking an entry in error with no reason → "Say why the entry was entered in error."
   What was typed stayed every time.
6. **A correction's table redraw takes a moment.** Reading the table immediately after **Save
   correction** can still show the old value; a second later (and on reload) it is right. Only a
   timing note — it refreshes itself, nothing is lost.

## Console and network

No console errors or warnings. Over 115 API calls the only non-2xx were the two `GET /api/me` **401**s
before signing in. (Every page still fetches each endpoint twice — the dev-mode double render.)

## GIFs

Saved in `~/Downloads`:
- `S74-T05-happy-path-retest.gif` — Cara fills in **MT S74 1320 Echo retest** twice and reads the
  table (T-05), through the refusals of T-07.

## PDFs read

- `~/Downloads/Echo letter - Mabel MT S74 1150 Oakes - 2026-12-31 (1).pdf` (T-11), 2 pages.
- `~/Downloads/Full POA - Mabel MT S74 1150 Oakes - 2026-12-31 (1).pdf` (R-04), 2 pages.
