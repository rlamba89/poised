# S74 manual test report 1 — a trust's own clinical record boxes

**Summary: 19 passed, 2 failed, 1 blocked**

- **Tester:** automatic run (`/manual-test S74 auto`), Claude in Chrome.
- **When:** 31 December 2026, 11:40–12:27 GMT.
- **Build:** `ef899c1` plus S74's uncommitted working tree (`git status` not clean: the S74 changes).
- **Where:** http://localhost:3000 (`make dev`, restarted by the conductor), Postgres in Docker.
- **Browser:** Chrome, desktop. The window's CSS viewport was **2560×1296** throughout; `resize_window`
  had no effect on it (see the blocked case).
- **Data made for this run:** patient *Mabel MT S74 1150 Oakes* (Hospital A1, Knee arthroscopy,
  episode `d1ff218c…`), patient *Vera MT S74 1225 Avon* (Hospital A2), boxes **Echo results**,
  **A1 swabs**, **MT S74 1145 refusals (tab 2)**, **MT S74 keyboard box**, the line **Albumin** on
  Blood results, and the templates **Echo letter** and **MT S74 A1 only**.
- **Database left as found** apart from that test data. The trust's **clinical record ranges** were
  changed for R-03 and **put back to Preopsis's default**; **Clinical records** was turned off and
  **back on** for T-15.
- **Note on the environment:** the database still holds a lot of leftover e2e data (boxes named
  `Echo J18 …` / `MRSA screen J18 …`, four extra CRP lines on Blood results). None of it is a fault;
  it only makes the lists long.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 the page from Settings, Preopsis's boxes first | Pass | Link sits under Clinical record ranges; Vital signs and Blood results first, marked PREOPSIS'S, no Retire; MRSA screening below. |
| T-02 a new box with a line of every type | Pass | Preview names each line, shows the choices and YES/NO; saved as 5 lines, Every hospital, Yes. |
| T-03 refused: nothing, bad name, bad line | Pass | All seven refusals in plain words; nothing saved, nothing typed lost. |
| T-04 a line of the trust's own on Blood results | Pass | Albumin saved, row reads "10 of Preopsis's, 6 of yours"; no Retire and no **For** on a Preopsis box. See note 1. |
| T-05 a clinician fills in a trust's box | Pass | Every control, the range warning, two columns oldest-left, "Impaired, Abnormal", "No, Abnormal", Change +20 on the number only, dates as days. |
| T-06 correct each type, mark one entered in error | **Fail** | Corrections all good. A **single value** marked entered in error vanishes with no way to see it (F-1). |
| T-07 refused values | Pass | All five messages; nothing saved, what was typed stayed. See note 2. |
| T-08 a used line is locked, then retired | Pass | Name/Type/Unit disabled, no Remove, the reason given; range, order and Retired still change; "(1 retired)"; the episode keeps the old result with **(retired)** and the form drops the line. |
| T-09 retire a whole box and bring it back | Pass | RETIRED badge and results kept where there are entries, gone where there are none; "Echo results is back." |
| T-10 the POA Summary and the tick | Pass | Only boxes with results; after unticking, MRSA screening left the Summary and stayed on the episode card. |
| T-11 a document names the trust's box | Pass | The trust's boxes are in the block's tick list; the document and the PDF show Echo results only, with the choices in words and a long text printed whole. |
| T-12 a box for one hospital only | Pass | A1 swabs at Hospital A1 and not at A2; not offered to a trust-wide template, offered to a Hospital A1 one. |
| T-13 who may see and change the boxes | Pass | Alex, Sue and Cara: "Only admins of the whole trust…"; Bea: no access to the hospital; Sam reads it under the support banner with no buttons. |
| T-14 reload, deep links and the back button | **Fail** | Back/Forward and reload are right. The **stale save is refused silently** (F-2). |
| T-15 clinical records off | Pass | "Clinical records aren't turned on at any of this trust's hospitals."; the episode card goes; both come back. See note 3. |
| T-16 by keyboard, and at 200% zoom | **Blocked** (part) | Keyboard: pass. 200% zoom and 320 px: this browser's viewport could not be changed (B-1). |
| R-01 (S73) Preopsis's boxes still work | Pass | Hospital BMI 28.4, haemoglobin 110 **Low**, second 118 **Low** with Change **+8**. |
| R-02 (S46/S73) correct and entered in error | Pass | Weight corrected 82 → 75 with the old value struck through, hospital BMI followed to 26; blood pressure left the table. Same gap as F-1 for the single value. |
| R-03 (S46) the trust's ranges in Settings | Pass | Heart rate usual-to 120 → 85 saved; 100 then warned "(50 to 85)". The new link doesn't break the setting. |
| R-04 (S54/S55) a template with no clinical records block | Pass | The seeded **Full POA** still shows Vital signs only, and its PDF is fine. See note 4. |
| R-05 (S47) assessments read Preopsis's lines | Pass | STOP-Bang's BMI pre-filled **26** tagged *Hospital BMI*; age and sex from *Profile*. |
| R-06 (S65) Preopsis support | Pass | Records shown; no Add an entry, and the cell panel has no Correct and no Entered in error. |

## Failures

### F-1 — A value marked entered in error disappears with no way to see it (T-06 step 3) — **Minor**

**Steps.** As **Cara**, on the episode `d1ff218c…` → Clinical records → **Echo results**, click the
**Reported by** cell of the 1 Dec 2026 entry → **Entered in error** → reason "Wrong reporter typed
in" → **Mark entered in error**.

**Expected** (test plan): "The value marked entered in error leaves the table and stays under
*Show … entered in error*."

**Actual.** The cell becomes a plain `—` that is **not clickable** — no history button, no panel. The
box's only disclosure is **"Show N entry entered in error"**, which counts whole **entries**, so a
single value inside an entry that still counts has no home. Nothing in the UI says what the value
was, who marked it or why. (The reason *is* stored: it appeared later, once the whole 1 Dec entry
was marked entered in error.)

Reproduced twice more, so it isn't specific to one line or one type:
- **MRSA screening** → **Site** ("Nose and throat") marked entered in error: the row then hides
  behind *Show all lines (1 with no values)* and, revealed, shows `—` with no history.
- **R-02**, on one of **Preopsis's own** lines: Vital signs → **Blood pressure** marked entered in
  error behaves exactly the same.

Because it happens on Preopsis's lines too, this probably predates S74 (S73 grouped readings into
entries); it is reported here because the plan states the expectation for S74's own boxes.

**Severity: Minor** — nothing is lost from the database, but a clinician who marks the wrong value
can no longer see it or the reason, which is the point of "retired, never deleted".

### F-2 — A stale save on the boxes page is refused silently (T-14 step 3) — **Major**

**Steps.** As **Ada Admin**, two tabs on
`/o/{trust}/h/{hospital}/record-boxes`.
1. Tab 1: **Edit** on *MT S74 1145 refusals*, change the Name to "… (tab 1)" (don't save).
2. Tab 2: **Edit** the same box, change the Name to "… (tab 2)", **Save** → "… saved.", list updated.
3. Tab 1: press **Save**.

**Expected** (test plan): "The second save is refused with *This box was changed somewhere else since
you opened it. Reload to see the latest version.* and a **Reload** button."

**Actual.** Nothing at all happens on screen: no message, no Reload button, no change to the form,
nothing in the console. The form sits there looking exactly as it did, so the admin believes the
change saved.

The change really is refused: `PATCH /api/o/{oid}/record-boxes/{bid}` returns **409** (seen in the
network panel, three times), and `record_boxes` still holds the tab-2 name at revision 2 (checked in
the database to confirm what I saw).

The error path is only broken for the stale 409: on the same **Edit** form a **400** *is* shown — I
renamed a box to "MRSA screening" on a fresh page load and got the red banner "The trust already has
a clinical record box with this name (retired ones included)."

**Severity: Major** — a whole-trust admin's change to a clinical record box is thrown away with no
sign, and the page keeps showing the lost edit.

GIF: `~/Downloads/S74-T14-stale-save-silent.gif`.

## Hand checks for Rahul

### B-1 — 200% zoom and a 320 px window (T-16 step 2)

The Chrome window in this session reported a CSS viewport of **2560×1296** and did not change it:
`resize_window` to 1440×900, 775×500 and 390×844 all left `window.innerWidth` at 2560 (Chrome
answered "made the window 500×844" for the last one), and the page-zoom shortcuts are blocked for
this tool. So the page could not be seen at a real 200% zoom or at 320 px.

What I could check:
- At the viewport as it stood there is **no sideways scrolling of the page**
  (`scrollWidth === clientWidth === 2560`) on the boxes page and on the episode page, including with
  the 950-character text value in **Echo results**; only the record **table** scrolls sideways, which
  the plan allows.
- Emulating 200% with `document.documentElement.style.zoom = 2` (≈1280 px of layout), the boxes page
  and its table stayed readable with nothing overlapping or cut off. The one thing clipped was the
  **app's top navigation** ("Templates", "Staff", "Settings", "Audit" sliding under "Ada Admin /
  ADMIN / Sign out") — that is the shared header, not this session's page, and CSS zoom isn't the
  same as browser zoom, so please confirm by hand.

Please check the boxes page and an episode's Clinical records card at **200% browser zoom** and at a
**320 px** window.

## Found while exploring

1. **A stale server error stays on the "Add a box" form after the name is changed.** Save with the
   name `MRSA screening` → the red banner "The trust already has a clinical record box with this
   name…". Change the name to something free and the banner **stays**, so the page still accuses a
   name that is now fine. It only clears on the next successful save. *Cosmetic/Minor.*
2. **"Enter the box's name." is shown before anything is typed.** Pressing **Add a box** opens the
   form with the red message already under the empty Name box. *Cosmetic.*
3. **The out-of-range warning comes before the whole-number refusal.** On **Ejection fraction**
   (decimals 0) typing `12.5` and pressing **Save entry** asks "…12.5 % is outside the usual range
   (55 to 75). **Save it anyway?**"; only after pressing **Save anyway** does the server say
   "Ejection fraction: enter a whole number." The clinician is asked to confirm a value that is then
   refused. *Minor.*
4. **Re-opening a used number line shows Decimals and Refuse below empty.** *Ejection fraction* was
   saved with decimals `0` and refuse-below `0`; **Edit** shows both boxes blank (only *Refuse above*
   `100` is filled). Saving keeps the limits working (150 and 12.5 are still refused), so it is only
   the display, but it reads as "no lower limit". *Cosmetic.*
5. **A long text value makes the printed table leave most of a page blank.** In the **Echo letter**
   PDF the tall *Reported by* row moves whole to page 2 (correct — nothing is cut off), leaving about
   two-thirds of page 1 empty. *Cosmetic.*
6. **The POA Summary doesn't mark a retired line.** On the episode card **Left ventricle** reads
   "(retired)"; in the POA Summary's Clinical records table it doesn't. *Cosmetic.*
7. **Odd input behaved.** A `Finding` of `"  Leading spaces 🙂 and emoji  "` was trimmed and the emoji
   kept. **Double-clicking Save entry** made exactly one entry (one `POST …/observations` → 201).
   Back, Forward, F5 mid-form and two tabs all behaved (apart from F-2).
8. **Not a fault, worth knowing:** the trust's lines appear in Preopsis's boxes' entry form after
   Preopsis's own, and the e2e leftovers mean the Blood results form now has five CRP boxes.

## Notes on the plan's wording

1. **T-04.** The plan expects Preopsis's lines to appear "as disabled boxes, with a line saying their
   usual range is in Settings". The form instead lists them as one read-only sentence —
   "Preopsis's: Haemoglobin, White cells, Platelets, HbA1c, Ferritin, Sodium, Potassium, Urea,
   Creatinine, eGFR" — above the trust's own, with "Preopsis's own lines can't be renamed, changed or
   removed, because scores and assessments read them. Your lines come after them." The *rule* holds
   and reads well, so I passed it; the "usual ranges are in Settings" link is at the top of the page.
2. **T-07.3.** Passed, but only after the extra **Save anyway** step (see "Found while exploring" 3).
3. **T-15.** With Clinical records off everywhere, the **Clinical record boxes** link is still on the
   Settings page (as is the Clinical record ranges setting). Following it gives the right message.
   The plan only says "look for the link", so I did not treat this as a failure.
4. **R-04.** The seeded **Full POA** is Preopsis's own template, so Ada can only View or Copy it, not
   save it. I saved a *trust* template made before this session instead — **MT S73 1350 Records** —
   which still has only Preopsis's two boxes ticked, and then opened a document from the seeded
   **Full POA** as Cara and downloaded its PDF: Clinical records shows **Vital signs** only.

## Console and network

No console errors or warnings on any page. No unexpected 4xx/5xx: over 91 API calls the only
non-2xx were the three **409**s of F-2, which were expected. (Every page fetches each endpoint twice —
the dev-mode double render; nothing new here.)

## GIFs

Saved in `~/Downloads`:
- `S74-T05-happy-path.gif` — Cara fills in **Echo results** twice and reads the table (T-05).
- `S74-T14-stale-save-silent.gif` — the stale **Save** that does nothing (F-2).

## PDFs read

- `~/Downloads/Echo letter - Mabel MT S74 1150 Oakes - 2026-12-31.pdf` (T-11), 2 pages.
- `~/Downloads/Full POA - Mabel MT S74 1150 Oakes - 2026-12-31.pdf` (R-04), 2 pages.
