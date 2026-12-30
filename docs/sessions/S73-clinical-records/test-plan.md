# S73 manual test plan: clinical records, the boxes and the table

**Changed after test report 3 (30 Dec):** the new **T-10b** covers two entries measured in the same
minute — the panel used to claim they were "measured at different times" and both buttons carried one
and the same name for a screen reader.

**Changed after verification 2 (30 Dec):** the new **T-08a** looks at a value corrected *before* the
migration ran — the migration used to give the correction an entry of its own, so the value it
replaced was shown as "entered in error".

**Changed after verification 1 (30 Dec):** T-10 now also covers a column that holds **two** entries
(the new T-10a), because entries of one day share a column while no line repeats and the column's
**…** used to mark only the first of them.

**What's new.** The episode page's **Observations** card is now **Clinical records**, holding two
boxes: **Vital signs** (what Observations held) and **Blood results** (ten blood tests). A clinician
adds an **entry** to a box — a date and time and any of its lines, saved all at once — and each box
is read as a **table**: a row per line, a column per entry oldest to newest, with **High** or **Low**
in words and a **Change** column. Nothing is ever edited: a value is **corrected** (the old one stays
in the cell's history) or marked **entered in error**, and a **whole entry** can be marked in error.
Haemoglobin, ferritin and creatinine have a usual range for men and one for women.

**The ranges are made up for testing** until a clinician confirms them. Don't report a range as
clinically wrong.

## Setup

In your own terminal, from the repo:

```sh
docker compose up -d db && make migrate seed && make dev
```

Leave `make dev` running. Open **http://localhost:3000** and sign in with the stub login page.

Who you'll need:
- **Cara Clinician** — clinician, Hospital A1 only (records and corrects).
- **Ada Admin** — admin of the whole of Trust A (Settings, Templates).
- **Val Clinician** — clinician, Hospital A2 only (another hospital of the same trust).
- **Bea Author** — super clinician of Trust B (another trust).
- **Sam Superadmin** — a platform admin in no trust (Preopsis support).

Useful pages: **Episodes** → an episode → the **Clinical records** card; **Settings** (Ada);
**Templates** (Ada); the episode's **POA Summary** and **Documents**.

Make yourself an episode to work on: Episodes → **New episode**, a new patient with **Sex: Female**
(T-05 needs a female patient, T-06 a male one and T-07 one recorded as Not known), then save. The
HQ doesn't need to be answered for any of these cases.

## Test cases

### T-01 The card, the two boxes and an empty table

1. Open an episode and find the **Clinical records** card.
2. Check it says **Hospital BMI: Not measured yet (needs a height and a weight)**.

**Expected:** two boxes under it, **Vital signs** then **Blood results**, each with **Add an entry**
and **No entries yet.**

### T-02 One entry, several lines (Vital signs)

1. In **Vital signs**, press **Add an entry**.
2. Check **Measured at** is filled in with now and says "The time you save it, unless you change it."
3. Fill in **Height (cm)** 180 and **Weight (kg)** 100, leaving everything else empty.
4. Press **Save entry**.

**Expected:** one column, headed with today's date, holding both values (180.0 and 100.0) and a dash
for every other line. **Hospital BMI: 30.9**. The lines never filled in aren't shown; a button says
**Show all lines (9 with no values)** — press it, check the rest appear with dashes, press **Hide
the lines with no values**.

### T-03 Blank lines aren't saved; at least one is needed

1. Press **Add an entry** in **Vital signs** and press **Save entry** with nothing filled in.
2. **Expected:** "Fill in at least one line." and nothing saved.
3. Fill in only **Systolic (mmHg)** 128 and press **Save entry**.
4. **Expected:** "Enter the diastolic." — nothing saved.
5. Fill in **Diastolic (mmHg)** 82 and save.
6. **Expected:** it saves. Because no line repeats on the same day, the blood pressure joins the
   height-and-weight column rather than making a new one.
7. Add a second blood pressure, 132/84.
8. **Expected:** now there are two columns, both headed with a **time** (they share a day), and the
   second holds only the blood pressure.

### T-04 One bad value saves nothing (Blood results)

1. In **Blood results**, press **Add an entry**.
2. Fill in **Sodium (mmol/L)** 140 and **Potassium (mmol/L)** 99.
3. Press **Save entry**.

**Expected:** "Potassium must be from 1 to 10 mmol/L." in red, nothing saved (still **No entries
yet.**), and everything you typed is still in the boxes.

### T-05 High and Low, for a woman

On the **female** patient's episode:

1. In **Blood results**, add an entry with **Haemoglobin (g/L)** 118 and **Sodium (mmol/L)** 140.
2. **Expected:** a yellow box says "Haemoglobin 118 g/L is outside the usual range (120 to 150). Save
   it anyway?" and names nothing else. Press **Save anyway**.
3. **Expected:** the haemoglobin cell reads **118 Low** and the sodium cell **140** with nothing
   beside it.
4. Add a second entry with **Haemoglobin (g/L)** 126, changing **Measured at** to yesterday.
5. **Expected:** two columns, yesterday's first; the newer cell says **118 Low** and the **Change**
   column reads **−8** (a real minus sign).

### T-06 The same values for a man

On the **male** patient's episode, add **Haemoglobin (g/L)** 126.

**Expected:** the warning names the men's range (130 to 170), and after Save anyway the cell reads
**126 Low** — the same number that was usual for the woman.

### T-07 A sex that is neither

On the patient recorded as **Not known** (or **Other**), add **Haemoglobin (g/L)** 118.

**Expected:** no "outside the usual range" warning at all; the cell reads **118** with no High or
Low; and a line under the table says haemoglobin (and ferritin and creatinine, once they have
values) has a different usual range for men and women, so nothing on it is marked for this patient.

### T-08 Correcting one value

1. Click the **90.0** or **118** cell (any value): a panel opens under the table with who entered it
   and when it was measured.
2. Press **Correct**, change the value, and press **Save correction** with no reason.
3. **Expected:** "Say why the reading is corrected."
4. Fill the reason in and save.

**Expected:** the cell shows the new value **in the same column**, with a small **Corrected** badge.
Open it again: the panel shows the old value struck through, with the reason. The hospital BMI
follows a corrected weight.

### T-08a A value corrected before the clinical records migration (verification 2, F-2)

This one looks at readings that were already in the database before S73's migration ran, which no
tester can create in the browser. It needs Rahul's own database (the one `make dev` is pointed at).

1. Signed in as **Cara Clinician**, open
   `http://localhost:3000/o/00000000-0000-4000-8000-0000000000fa/h/00000000-0000-4000-8000-00000000000a/episodes/e661cfdf-5934-410b-ba35-8389fb582593`
   (patient "Sam J12 MUST…"), and look at the **Clinical records** card's **Vital signs** table.
2. If that episode isn't there (a database rebuilt from scratch), say so and mark this **Blocked**:
   it is covered by the automated tests.

**Expected:** one column, with **Weight (kg) 55.0** carrying a small **Corrected** badge and
**Height (cm) 170.0** beside it. Open the weight cell: its history shows **60.0 struck through**
with "Made-up: weighed in outdoor clothes". The card shows **no** "Show 1 entry entered in error"
line — a corrected value is never presented as one that was entered in error.

### T-09 One value entered in error

1. Open a blood pressure cell and press **Entered in error**.
2. Press **Mark entered in error** with no reason → "Say why the reading was entered in error."
3. Fill the reason in and mark it.

**Expected:** that value leaves the table (the cell shows a dash, or the whole column goes if it held
nothing else), and **Show 1 entry entered in error** appears under the box — press it and check it
names Cara, the day and the reason.

### T-10 A whole entry entered in error

1. In **Blood results**, add an entry with three lines.
2. Press the **…** button in that column's heading.
3. Check the panel is headed **The entry of <the day>** and names the values it would mark
   ("Haemoglobin (g/L): 130", and so on).
4. Press **Mark the entry entered in error** with no reason → "Say why the entry was entered in error."
5. Fill in "Made-up: another patient's results" and mark it.

**Expected:** the whole column leaves the table at once, and the entry is listed under **Show 1 entry
entered in error** with every value struck through and the one reason. A value you had already
corrected in that entry keeps its own history instead.

### T-10a A column that holds two entries (verification 1, F-1)

1. In **Blood results** on a fresh episode, add an entry of **Haemoglobin** and **Sodium**.
2. Add a second entry, the same day, of **White cells** and **Platelets** (no line repeats, so the
   two share **one** column — check the table still has one date heading).
3. Press that column's **…**.
4. Mark the **first** entry listed entered in error, with a reason.
5. Mark the entry that is left entered in error too, with a reason.

**Expected:**
- the panel is headed **The 2 entries of <the day>** and says "This column holds 2 entries, measured
  at different times. Each is marked on its own.";
- each entry is listed on its own, with the time it was measured and the values it holds, and its own
  **Mark the entry entered in error** button;
- after step 4 the haemoglobin and sodium are gone (sodium's row disappears, the haemoglobin cell
  reads "—") while **White cells** and **Platelets** are still in that column, and the panel stays
  open on the entry that is left, now headed **The entry of <the day>**;
- after step 5 the column is gone, the panel closes, and **Show 2 entries entered in error** lists
  both with their own reasons.

### T-10b Two entries measured in the same minute (test report 3, found while exploring)

1. On a fresh episode, in **Vital signs**, add an entry of **Height** only.
2. Add a second entry of **Weight** only, with the **same** Measured at date *and time* (to the
   minute) as the first — the two share one column.
3. Press that column's **…**.

**Expected:** the panel is headed **The 2 entries of <the day>** and says "This column holds 2
entries. Each is marked on its own." — with **no** claim that they were measured at different times.
Each entry's **Mark the entry entered in error** button is named for a screen reader with its own
values ("…: measured <the time>, Height (cm): 170.0" and "…: measured <the time>, Weight (kg):
55.0"), so no two buttons read the same. Check the names with the accessibility tree or the
inspector, not by eye.

### T-11 A second press while it saves

With a slow connection (Chrome DevTools → Network → Slow 3G), fill in an entry and press **Save
entry** twice quickly.

**Expected:** one entry is saved, not two. The same for **Save correction**.

### T-12 Notes stay text

Add an entry with an **ECG note** and a **Urinalysis note**.

**Expected:** both appear in the table as text, with no High or Low and nothing in Change. A note
over 2,000 characters is refused with "The note is too long (2000 characters at most)." and what you
pasted stays in the box.

### T-13 Many columns scroll sideways

Add six or more entries to **Vital signs** on different days (change **Measured at**).

**Expected:** the newest columns are the ones in view; the table scrolls sideways **inside its card**
(the page itself doesn't grow a sideways scrollbar), and the **Line** column stays in view while you
scroll.

### T-14 Keyboard and screen reader (WCAG 2.2 AA)

1. With the mouse untouched, Tab to **Add an entry**, press Enter, Tab through every box, and save.
2. Tab to the table's scroll box and use the arrow keys to scroll it.
3. Tab to a value and press Enter: its history opens.
4. If you can, read the table with VoiceOver: the line names should be read as row headings and the
   dates as column headings.

**Expected:** everything is reachable and usable by keyboard, each box has a visible label, and the
focus ring is always visible.

### T-15 Phone size (390×844)

Set the window to 390×844 and open the episode page.

**Expected:** the card and both tables fit, with the table scrolling sideways inside the card and no
sideways scroll on the page itself. (This is a clinician's page, not a patient's, but it must still
work.)

### T-16 The POA Summary

Open the episode's **POA Summary**.

**Expected:** **Hospital BMI** beside **Patient reported BMI** at the top, and a **Clinical records**
section with a table per box showing the last three entries, with High and Low. Switching the tabs
doesn't reload it.

### T-17 Documents and the PDF

1. As **Ada Admin**, open **Templates** → **New template**, name it, press **Create**.
2. Add a block: **Clinical records**. Check both **Vital signs** and **Blood results** are ticked,
   and that the preview shows a table for each. Save.
3. As **Cara**, open the episode → **Documents** → that template.
4. **Expected:** a table per box, a row per line and a column per entry (at most the last three).
5. Press **Download PDF** and open it.
6. **Expected:** the same tables on paper, each with its box's name, every row whole, and the header
   row repeated if a table runs onto the next page.
7. Open **Full POA** (one of Preopsis's, saved before this session) on the same episode.
8. **Expected:** it shows **Vital signs only** — a template saved before clinical records keeps
   showing what it did. Opening it in the editor shows only **Vital signs** ticked.

### T-18 Settings: the ranges, by sex

As **Ada Admin**, open **Settings** → **Clinical records**.

**Expected:** **Clinical record ranges** lists every line, the blood tests included. Haemoglobin,
ferritin and creatinine have **Men: usual from/to** and **Women: usual from/to** in place of **Usual
from/to**; everything else has one usual range. Untick "Use Preopsis's default", change haemoglobin's
**Men: usual from** to 135, save, and check a reload keeps it and the warning on a new haemoglobin
follows it. Then tick the default back and save.

### T-19 Settings: what's refused

1. Set haemoglobin's **Men: usual to** to 9999 and save → refused, naming haemoglobin.
2. Empty one of haemoglobin's six boxes and save → refused, naming haemoglobin.
3. Type **-1** in any **Refused below** → it stays as typed and Go refuses it.
4. With the Settings page open in two tabs, save a change in one and then a different change in the
   other → the second says "Someone else changed the clinical record ranges." with **Reload**.

### T-20 Another hospital and another trust

1. As **Val Clinician** (Hospital A2), open the Hospital A1 episode's address by hand.
2. **Expected:** not found.
3. As **Bea Author** (Trust B), the same.
4. **Expected:** not found.

### T-21 A cancelled or archived episode

Cancel an episode that has records (or archive one).

**Expected:** the tables are still shown, **Add an entry** and the **…** button are gone, and a cell's
panel offers no Correct or Entered in error.

### T-22 Preopsis support reads but can't change

Sign in as **Sam Superadmin**, open the console, **Open** Hospital A1, and go to the episode.

**Expected:** the Clinical records card and both tables are shown with no Add an entry, no **…** and
no Correct; the grape **Preopsis support** banner is at the top. Trust A's **Audit** page shows the
read as "Preopsis support: Sam Superadmin".

### T-23 Clinical records turned off

Ask a platform admin (Sam) to turn **Clinical records** off for Hospital A1 (the console → the trust
→ Hospital A1 → the opt-ins), then open the episode as Cara.

**Expected:** no Clinical records card at all, no Hospital BMI on the POA Summary, and a document's
Clinical records block says "Clinical records aren't turned on at this hospital." Turn it back on
afterwards.

### T-24 The audit log

As **Ada Admin**, open **Audit** and look at today.

**Expected:** a row per read and per change: "Recorded a clinical record entry", "Corrected a
clinical record value", "Marked a clinical record value entered in error", "Marked a clinical record
entry entered in error", each naming the patient and the episode.

### T-25 Reload, the back button and deep links

1. With records on an episode, reload the page: everything is as it was.
2. Open a cell's history, then press Back.
3. Paste the episode's address into a new tab.

**Expected:** no crash, nothing lost, and the table is the same each time.

## Regression

### R-01 (S46) The hospital BMI feeds the assessments

Record a height and a weight, add **STOP-Bang** on the episode, and check its BMI item is filled from
the hospital BMI with the source badge. Correct the weight: the card says the BMI has changed since.

### R-02 (S49) MUST takes the hospital's numbers

On an episode with a sent HQ asking MUST's questions, add MUST and check its BMI and weight come from
the clinical records.

### R-03 (S55) A document on paper is unchanged otherwise

Open **Anaesthetist summary** on an episode and download its PDF: the patient on every page, "Page 1
of N" at the foot, and the headings in the template's order.

### R-04 (S21) Tasks and the status still work

Add a task on an episode with clinical records, complete it, and move the episode's status once.

### R-05 (S11) The episode page still loads everything once

Open an episode, and check the Audit page shows **one** read of the clinical records for that page
open, not one per box.

### R-06 (S67) The accessibility check

On the episode page with the Add an entry form open, run axe (or just Tab through): no serious
fault, and every control has a name.

## Out of scope — don't report these

- **The ranges themselves**: every figure is made up until a clinician confirms them (a go-live item).
- **A trust making its own boxes or lines** — that's S74.
- **Charts, a file on an entry, a task or flag from an abnormal result, blood results in the HQ or
  the rules, P-POSSUM, the patient seeing results** — none of these is in this session.
- Anything about PROMs, pathways, files, retention or support beyond T-22.
- The wording of Preopsis's own document templates.
