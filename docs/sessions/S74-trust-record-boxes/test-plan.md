# S74 manual test plan: a trust's own clinical record boxes

**What's new.** A trust's **whole-trust admins** now make their own **clinical record boxes** and
lines, and add lines of their own to Preopsis's two boxes (**Vital signs** and **Blood results**).
The new page is **Clinical record boxes**, linked from **Settings** beside the clinical record
ranges.

- A **line** has a name and a type: a **number** (a unit, decimals, hard limits and, if the trust
  wants one, a usual range — for everyone, or one for men and one for women), a **choice** (2 to 20
  choices, any of which may be marked **Abnormal**), **Yes or no** (either may be marked Abnormal),
  **Text**, or a **Date**.
- On the episode page, a trust's boxes come after Preopsis's, with nothing new to learn: the same
  **Add an entry** form, table, **Correct** and **Entered in error**. Each type gets its own control:
  a menu for a choice, two buttons with neither picked for Yes/no, a date box for a date.
- **A value marked Abnormal reads "Positive, Abnormal"**, as a number says High. It holds nothing up.
- **Change is for numbers only.**
- Once a clinician has used a line, its **name, type and unit are fixed** and it can't be taken away
  — only **retired**. A retired box or line is still shown where the patient has results on it, but
  takes no new entry.
- A trust's box goes on the **POA Summary** if "Show on the POA Summary" is ticked, and a trust's
  **document template** may name it in its Clinical records block.

**Everything in the seed is made up**, including the example box "MRSA screening" and the CRP line
added to Blood results. Don't report a range or a clinical choice as wrong.

**Changed after test report 1** (31 Dec): T-04's and T-06's expected results were wrong and have been
corrected (the wording of Preopsis's lines in the form; what a *single* value marked entered in error
does); T-07.3 now refuses a fraction before it warns about the usual range. T-16's zoom step is a hand
check for Rahul: the tester's browser can't change its own window.

## Setup

In your own terminal, from the repo:

```sh
docker compose up -d db && make migrate seed && make dev
```

Leave `make dev` running. Open **http://localhost:3000** and sign in with the stub login page.

Who you'll need:
- **Ada Admin** — admin of the whole of Trust A (makes the boxes).
- **Cara Clinician** — clinician, Hospital A1 only (fills them in).
- **Val Clinician** — clinician, Hospital A2 only (another hospital of the same trust).
- **Alex Author** — super clinician of the whole of Trust A (should *not* be able to change boxes).
- **Sue Super** — super clinician, Hospital A1 only.
- **Bea Author** — super clinician of Trust B (another trust).
- **Sam Superadmin** — platform admin (the console; Preopsis support).

Useful addresses:
- the boxes page: `/o/<trust>/h/<hospital>/record-boxes` (reach it from **Settings** → **Clinical
  record boxes**);
- the Settings page: `… /settings`;
- an episode: **Episodes** → a patient → the **Clinical records** card.

Make an episode to work on: as **Cara**, **Episodes → New episode**, a new made-up patient (any
name), procedure **Knee arthroscopy**. You'll come back to its page throughout.

## Test cases

### T-01 — The page is reached from Settings, and lists Preopsis's boxes first

1. Sign in as **Ada Admin**, go to **Settings**.
2. Find the **Clinical record ranges** setting and the link **Clinical record boxes** beside it. Click it.

**Expected:** the **Clinical record boxes** page opens. **Vital signs** and **Blood results** are the
first two rows, each marked **Preopsis's**, with no Retire button. Blood results already shows a line
of the trust's own (the seed's **CRP**). Below them is the seed's own box **MRSA screening**, for
**Every hospital**, **Yes** on the POA Summary.

### T-02 — A new box with a line of every type

1. As Ada, press **Add a box**.
2. Name it **Echo results**, leave **For** as *Every hospital of the trust*, leave **Show on the POA
   Summary** ticked.
3. Add five lines, each time choosing the type in **Add a line** and pressing **Add**:
   - **Date** named `Date taken`;
   - **Text** named `Reported by`;
   - **Choice** named `Left ventricle`, choices `Normal` and `Impaired`; tick **Abnormal** beside
     *Impaired*;
   - **Yes or no** named `Follow-up needed`; tick **Abnormal** beside *No*;
   - **Number** named `Ejection fraction`, unit `%`, decimals `0`, **Refuse below** `0`, **Refuse
     above** `100`, **Usual from** `55` **to** `75`.
4. Read the preview at the bottom of the form.
5. Press **Save**.

**Expected:** the preview names each line, shows the choices and shows Yes and No as two buttons.
After Save, a green note says it's saved and the list shows **Echo results**, *Every hospital*,
**5** lines, **Yes** on the POA Summary.

### T-03 — Refused: a box with nothing, a bad name, a bad line

1. As Ada, press **Add a box** and try each of these, reading what the page says:
   a. leave the name empty → Save;
   b. name it `vital signs` → Save;
   c. name it `MRSA screening` (the seed's) → Save;
   d. add a **Choice** line with only one choice filled in → Save;
   e. add a **Number** line with **Refuse below** `10` and **Refuse above** `1` → Save;
   f. add a **Number** line with a **Usual range** of `1` to `900` inside limits `0` to `10` → Save;
   g. add two lines both called `Site` → Save.

**Expected:** each is refused in plain words naming the line (for example "Site: give 2 to 20
choices.", "the hard limits, lowest first", "the usual range must be inside its hard limits"), and
nothing is saved. (b) says Preopsis already has a box with that name; (c) says the trust already has
one. Nothing you typed is lost.

### T-04 — A line of the trust's own on Blood results

1. As Ada, on the row **Blood results**, press **Add lines**.
2. The form lists Preopsis's own lines (Haemoglobin, White cells, …) as *Preopsis's* and shows the
   seed's **CRP** as a line of yours.
3. Add a **Number** line named `Albumin`, unit `g/L`, decimals `0`, limits `0` to `100`, usual `35`
   to `50`. Save.
4. Try to retire Blood results, or rename it: there should be no way to.

**Expected:** Preopsis's lines can't be renamed, changed or removed: the form lists them as one
read-only sentence ("Preopsis's: Haemoglobin, White cells, …") above your own, saying that scores and
assessments read them, and the link to their usual ranges in Settings is at the top of the page.
Albumin saves and the row says "… of yours". There is no Retire button on Preopsis's boxes, and no
**For** choice when adding to them.

### T-05 — A clinician fills in a trust's box

1. Sign in as **Cara Clinician** and open your episode.
2. In **Clinical records**, scroll past Vital signs and Blood results to **Echo results** and
   **MRSA screening**. Press **Add an entry** on **Echo results**.
3. Fill in: **Date taken** 1 December 2026, **Reported by** `Dr Example`, **Left ventricle**
   *Impaired*, **Follow-up needed** *Yes*, **Ejection fraction** `40`.
4. Save the entry.
5. Add a second entry a few weeks later: *Normal*, *No*, `60`.

**Expected:**
- each line has its own control: a date box, a text box, a menu, two buttons (neither picked at
  first), and a number box;
- the first entry warns "Ejection fraction 40 % is outside the usual range (55 to 75)" with **Save
  anyway** (that's the warning, not a refusal);
- the table reads the two entries **side by side**, oldest on the left;
- the Impaired cell says **"Impaired, Abnormal"**; *Normal* says just "Normal";
- *No* on **Follow-up needed** says **"No, Abnormal"**;
- the **Change** column shows **+20** on Ejection fraction, and **nothing** on the date, text, choice
  or yes/no lines;
- the date reads as a day ("1 Dec 2026"), never with a time.

### T-06 — Correct a value of each type, and mark one entered in error

1. As Cara, click the **Impaired** cell → **Correct**, choose *Normal*, give a reason, save.
2. Click the **Date taken** cell → **Correct**, choose another date, give a reason, save.
3. Click the **Reported by** cell → **Entered in error**, give a reason. Then click that cell again
   (it is now an empty **—**, but still a button).
4. Open the column's **…** and mark a whole entry entered in error, with a reason.

**Expected:** every correction keeps the value in the **same column**, with **Corrected** beside it
and the old value struck through in the cell's history, with who, when and why. A **single** value
marked entered in error leaves the table, and its cell stays a button: pressing it shows the value
struck through with who marked it, when and why (the box's "Show … entered in error" below the table
counts whole **entries**, so a whole entry marked in step 4 goes there instead). A reason is required
each time. Nothing can be edited or deleted.

### T-07 — Refused values

As Cara, on **Echo results**, try each and read the message:
1. Save an entry with nothing filled in.
2. **Ejection fraction** `150`.
3. **Ejection fraction** `12.5` (the line takes whole numbers).
4. **Date taken** a date next year.
5. **Date taken** a date before the patient's date of birth.

**Expected:** 1 says "Fill in at least one line."; 2 says it must be from 0 to 100 %; 3 says
"Ejection fraction: enter a whole number." **at once**, with no "outside the usual range … Save it
anyway?" first; 4 says the date can't be in the future; 5 says it can't be before the patient's date
of birth. Nothing is saved in any of them, and what you typed stays.

### T-08 — A used line is locked, then retired

1. As **Ada**, open **Clinical record boxes** → **Echo results** → **Edit**.
2. Look at **Left ventricle** (Cara has used it).
3. Try to rename it, change its type or its unit, and to remove it.
4. Change its **usual range** instead (on **Ejection fraction**), and move a line up or down. Save.
5. Tick **Retired** on **Left ventricle** and Save.
6. Sign in as **Cara** and open the episode.

**Expected:** a used line's **Name** and **Type** boxes are disabled, it has no **Remove** button,
and a line under it says a clinician has used it, so its name, type, unit and decimals are fixed — retire it
and add a new one to change them. Its range, its place in the order and **Retired** can still change.
After retiring, the list says "(1 retired)". On the episode, **Left ventricle** is still there with
its old results and **(retired)** beside its name, and **Add an entry** no longer offers it (and the
button goes altogether if every line of the box is retired).

### T-09 — Retire a whole box, and bring it back

1. As Ada, **Retire** the box **Echo results**.
2. As Cara, open your episode, and open a **different** episode with no Echo results entries.
3. As Ada, **Bring back** the box.

**Expected:** on the episode that has entries, the retired box is still shown with its results, marked
**Retired**, with **no Add an entry button**. On an episode with no entries in it, the retired box
isn't shown at all. After Bring back, it's offered again everywhere.

### T-10 — The POA Summary and "Show on the POA Summary"

1. As Cara, open the episode's **POA Summary** → **Clinical records**.
2. As Ada, **Edit** the box **MRSA screening** and untick **Show on the POA Summary**. Save.
3. As Cara, reload the POA Summary.

**Expected:** at step 1 every box with results for this patient is there (Vital signs, Blood results,
Echo results, MRSA screening if it has any). After step 2, **MRSA screening** is gone from the POA
Summary but still on the episode page's card. A box with no results for this patient is never on the
Summary.

### T-11 — A document names the trust's box

1. As **Ada**, go to **Document templates** → **New template**, call it `Echo letter`, for **Every
   hospital**.
2. Add a **Header** block and a **Clinical records** block.
3. In the Clinical records block's **Boxes**, tick **Echo results** (and untick Vital signs).
4. Save.
5. As **Cara**, open the episode → **Documents** → **Echo letter**.
6. Press **Download PDF**, open the file.

**Expected:** the trust's own boxes are offered in the block's tick list beside Vital signs and Blood
results. The document and the PDF show the **Echo results** table with its last three entries, the
words of each choice and **Abnormal** where it applies, and no Vital signs. A long text value prints
whole, not cut off.

### T-12 — A box for one hospital only

1. As Ada, **Add a box** called `A1 swabs`, **For: Hospital A1 only**, one **Text** line `Finding`. Save.
2. As **Cara** (Hospital A1), open your episode's Clinical records.
3. As **Val Clinician** (Hospital A2), make an episode at Hospital A2 and open its Clinical records.
4. As Ada, go to **Document templates**, open a template **for every hospital**, and look at the
   Clinical records block's **Boxes**.

**Expected:** `A1 swabs` is offered at Hospital A1 and **not** at Hospital A2. A template for every
hospital does **not** offer `A1 swabs`; a template for Hospital A1 does.

### T-13 — Who may see and change the boxes

1. Sign in as each of **Alex Author** (trust super clinician), **Sue Super** (one hospital),
   **Cara Clinician**, and open `/o/<trust>/h/<hospital>/record-boxes` by typing the address.
2. As **Bea Author** (Trust B), type Trust A's boxes address.
3. As **Sam Superadmin**, open the console → Trust A → **Open** a hospital, then Settings → Clinical
   record boxes.

**Expected:** Alex, Sue and Cara are told only admins of the whole trust can see the page (no boxes,
no forms). Bea gets "not found" — nothing of Trust A. Sam, as **Preopsis support**, reads the page
(the banner is shown) with **no** Add a box, Edit or Retire buttons.

### T-14 — Reload, deep links and the back button

1. As Ada, open **Clinical record boxes**, start **Add a box**, type a name, then press the browser's
   **Back** button, then **Forward**.
2. Reload the page with F5 while a box's form is open.
3. Open the page's address in a second tab, change a box's name there, then save a change in the
   first tab.

**Expected:** Back leaves the page without saving anything; Forward comes back to a clean page.
Reload shows the saved boxes with no form open. The second save is refused with "This box was changed
somewhere else since you opened it. Reload to see the latest version." and a **Reload** button.

### T-15 — Clinical records off

1. As **Sam Superadmin**, in the console, turn **Clinical records** off for **both** hospitals of
   Trust A and for the trust.
2. As Ada, open **Settings** → look for the Clinical record boxes link; open the address directly.
3. As Cara, open an episode.
4. Turn it back on.

**Expected:** with clinical records off everywhere in the trust, the boxes page says they aren't
turned on at any of this trust's hospitals. The episode's Clinical records card isn't shown at all.
Turning it back on restores both.

### T-16 — By keyboard, and at 200% zoom

1. As Ada, on **Clinical record boxes**, use **Tab**, **Shift+Tab**, **Enter** and **Space** only:
   add a box, add a line of each type, tick **Abnormal**, move a line up and down, and save.
2. Zoom the browser to **200%** and read the page; then narrow the window to **320 px**.

**Expected:** every control is reachable and usable by keyboard, with a visible focus ring; every box
has a label you can read; the move buttons say what they move ("Move Result up"). At 200% and at
320 px nothing is cut off or overlapping, and there's no sideways scrolling of the whole page (the
record **table** on the episode page may scroll sideways on its own).

*Step 2 only:* if your browser can't change its own window size or page zoom, mark it **Blocked** and
say what you could check instead; it is on Rahul's hand-check list (report 1, B-1).

## Regression (earlier sessions)

### R-01 (S73) — Preopsis's own boxes still work
As Cara, add a Vital signs entry (height 170, weight 82) and a Blood results entry (haemoglobin 110
for a female patient). **Expected:** the hospital BMI shows, haemoglobin says **Low**, and a second
haemoglobin shows the **Change**.

### R-02 (S46/S73) — Correct and entered in error on Preopsis's lines
Correct the weight with a reason, and mark a blood pressure entered in error. **Expected:** as before
— the old value stays in the history, the hospital BMI follows the correction.

### R-03 (S46) — The trust's ranges in Settings
As Ada, change the **heart rate** usual range in Settings and save. **Expected:** it saves, and a
value outside the new range warns on the episode page. The new **Clinical record boxes** link sits
beside it and doesn't break the setting.

### R-04 (S54/S55) — A document template with no clinical records block
As Ada, open the seeded **Full POA** template, change nothing and save; as Cara, open a document from
it and download the PDF. **Expected:** it still shows Vital signs only in Clinical records (templates
saved before this session don't change), and the PDF is fine.

### R-05 (S47) — Assessments still read Preopsis's lines
As Cara, add **STOP-Bang** on an episode with a height and weight. **Expected:** the BMI item is
pre-filled from the **hospital BMI**, not from any line of the trust's own — even if the trust has a
line called "Haemoglobin" or "BMI".

### R-06 (S65) — Preopsis support
As Sam, open Trust A as support and look at an episode's Clinical records. **Expected:** the records
are shown, with no Add an entry, no Correct and no Entered in error.

## Out of scope — don't report

- Charts, a file on an entry, a task or flag from a result, a trust's line in a score, a rule or
  auto-triage, copying boxes between trusts, a platform library of boxes, the patient seeing their
  results, or importing results: none of that is in this session.
- The ranges, limits and clinical choices in the seed and the defaults are **made up** until a
  clinician confirms them.
- The "Confirmed by …" green text on the Assessments card failing a contrast check (a known item from
  S73).
- Boxes and lines left behind by the browser tests (`Echo J18 …`, `MRSA screen J18 …`, several `CRP`
  lines on Blood results). They make the lists long; they aren't a fault. The same goes for anything
  an earlier round of this test plan left in Trust A.
- The error message on a form being Mantine's default red: the one on this page is darkened, and the
  theme-wide change is Rahul's to make ([pending.md](../../pending.md)).
