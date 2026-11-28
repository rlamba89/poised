# S56 manual test plan: the PROMs library

> **Changed after test report 1 (28 Nov):** T-04 step 3 and T-09 now say exactly what's expected (F-2 and F-1 were fixed). For a retest, run **T-04, T-09 and T-16** and **R-1**, plus **T-17** (new). `make dev` must be restarted: the Go API holds the EQ-5D-5L wording, which gained a whole-number rule.

**What S56 adds:**
- **The PROMs library:** three licensed questionnaires (EQ-5D-5L, the Oxford Hip Score, the Oxford Knee Score) with locked wording and scoring.
- **The platform admin:**
  - opts a trust or hospital in to each instrument (that already existed);
  - can now note **who holds each licence and until when**.
- **The trust's PROMs page:** whole-trust super clinicians and admins see each instrument there, with who's opted in, and **Preview** it (fill it in, see the score).
- **Check-ins:** a trust can also build its own recovery **check-ins**, like an HQ but for patients only.
- **Nothing reaches a patient yet** (that's S57).

## Setup

In your own terminal:

```sh
docker compose up -d db && make migrate seed && make dev
```

Leave `make dev` running. If it was already running, **stop it and start it again**: the Go API must be rebuilt for S56. `make migrate` adds migration 00046.

Open **http://localhost:3000** and sign in from the development sign-in list (no password).

**Who to use:**

| User | Is | Use for |
| --- | --- | --- |
| Sam Superadmin | Platform admin (no trust) | Opt-ins and licence notes: **Platform admin → Trusts → Trust A** |
| Alex Author | Super clinician, whole of Trust A | The PROMs page, Preview, check-ins |
| Ada Admin | Admin, whole of Trust A | The PROMs page as an admin; Settings |
| Sue Super | Super clinician, Hospital A1 only | Wrong role |
| Cara Clinician | Clinician, Hospital A1 only | Wrong role |
| Bea Author | Super clinician, whole of Trust B | Another trust |

**Where things are:**
- **Opt-ins and licence notes:** Sam, Trust A's page. The **Features and opt-ins** table has a trust default and one column per hospital ("Follow trust", On, Off). Below it is the new **Licence notes** table.
- **The PROMs page:** the **PROMs** link in the top bar, beside Content library. It shows only to whole-trust super clinicians and admins, and only while PROMs are on for the trust or one of its hospitals. Its URL is `…/proms`.
- **Check-ins:** **Questionnaires → New check-in** (beside New Questionnaire), shown under the same conditions.

**Start state:** in the seed, Trust A has PROMs and every instrument **off**. If an earlier run left Trust A opted in, set every PROMs row in the opt-in table back to the trust default **Off** with every hospital on **Follow trust**, and clear the licence notes.

## Published examples to score against

**EQ-5D-5L.** The five digits are the answer chosen under each heading, in order:
1. MOBILITY
2. SELF-CARE
3. USUAL ACTIVITIES
4. PAIN / DISCOMFORT
5. ANXIETY / DEPRESSION

The first statement under a heading is 1 and the last is 5. The index uses the UK EQ-5D-5L value set (Rowen et al. 2026; the first three rows are the paper's own worked examples).

| Answers (profile) | Index |
| --- | --- |
| 21111 | 0.968 |
| 32432 | 0.613 |
| 55555 | −0.567 |
| 11111 | 1.000 |
| 21345 | 0.120 |

**Oxford Hip and Knee Scores.** Each question's first option is worth 4 points, then 3, 2, 1, and the last is 0. The score is out of 48.
- The first option everywhere gives 48.
- The last option everywhere gives 0.
- Options by position 1,2,3,4,5,1,2,3,4,5,1,2 for questions 1–12 give **27**.

## Test cases

### T-01: Licence notes in the console (Sam)
1. As Sam, open Platform admin → Trusts → Trust A. Scroll to **Licence notes**.
2. In the **EQ-5D-5L licence** row, **Trust default**, press **Edit**. Holder `Trust A NHS`, Until a date about a year ahead. **Save**.
3. In the same row, **Hospital A2**, press **Edit**. Holder `Hospital A2 itself`, Until any future date. **Save**.
4. In Hospital A2's cell, press **Follow trust**.

**Expected:**
- After step 2:
  - a green "EQ-5D-5L licence for Trust A saved." line;
  - the trust cell shows `Trust A NHS` and "Until <date>";
  - both hospital cells show the same, with "Follows the trust".
- After step 3, A2 shows its own holder and A1 still follows the trust.
- After step 4, A2 shows the trust's note again, with "Follows the trust".
- Reload the page: everything is as left.

### T-02: Opt Hospital A1 in; the PROMs page (manual test focus 1)
1. As Sam, in **Features and opt-ins**, set Hospital A1's **PROMs** to **On**, then its **EQ-5D-5L (licensed)** to **On**, then its **Oxford Hip Score (licensed)** to **On**. Leave Hospital A2 on Follow trust; the trust default stays Off.
2. Sign in as Alex.
3. Open **PROMs** from the top bar.

**Expected:**
- A **PROMs** link is in the top bar.
- The page lists **EQ-5D-5L**, **Oxford Hip Score** and **Oxford Knee Score**, each with its owner (EuroQol Research Foundation; Oxford University Innovation), its licence text and its source.
- EQ-5D-5L and Oxford Hip: **Hospital A1 "Yes"**, **Hospital A2 "No"**, with a **Preview** button.
- Oxford Knee: "No" at both, and "No hospital has opted in" instead of Preview.
- EQ-5D-5L's licence note shows `Trust A NHS, until <date>` at both hospitals (from T-01).
- The section **The trust's check-ins** says "No check-ins yet."

### T-03: EQ-5D-5L preview against the published examples (manual test focus 2)
1. As Alex, on the PROMs page, press **Preview** on EQ-5D-5L.
2. Check the wording: "Under each heading, please choose the ONE answer that best describes your health TODAY."; headings MOBILITY, SELF-CARE, USUAL ACTIVITIES (e.g. work, study, housework, family or leisure activities), PAIN / DISCOMFORT, ANXIETY / DEPRESSION, each with five statements; then **Your health today** (a number box, 0–100).
3. Answer **2,1,1,1,1** and type **70** for health today.
4. **Start again**, then answer **3,2,4,3,2** with any health today.
5. Repeat for **5,5,5,5,5**, **1,1,1,1,1** and **2,1,3,4,5**.

**Expected:**
- The **Result** box updates as you answer: "Profile 21111", "Index 0.968 (UK EQ-5D-5L value set (2026))", "Health today 70 out of 100".
- Then 32432 → **0.613**, 55555 → **−0.567**, 11111 → **1.000**, 21345 → **0.120**.
- A "Nothing is saved" badge; there's no Complete button.

### T-04: Leave an answer out: never a wrong number (manual test focus 3)
1. In the EQ-5D-5L preview, **Start again**, answer four headings (leave PAIN / DISCOMFORT out) and give health today 50.
2. **Start again**, answer all five headings, and leave health today empty.
3. Type **101** in health today and Tab away; then **72.5**; then **60**.

**Expected:**
1. "Profile: Incomplete", "Index: Incomplete", "Health today 50 out of 100", "Not answered: PAIN / DISCOMFORT".
2. The profile and index show; "Health today: Incomplete", "Not answered: Your health today".
3. Under the box, "The value should not be greater than 100", and the result says "Health today: Incomplete" (never 101, and never the 50 typed before). 72.5: "Please write a whole number from 0 to 100." and Incomplete. 60: no error, "Health today 60 out of 100".

### T-05: Oxford Hip Score preview (manual test focus 2 and 3)
1. As Alex, preview **Oxford Hip Score**. Check the questions read as the NHS form, for example:
   - Q1 "How would you describe the pain you usually had from your hip?";
   - Q3 ends "(whichever you tend to use)";
   - Q6's last option is "Not at all - pain severe on walking".
2. Choose the first option in all 12.
3. **Start again**, and choose the last option in all 12.
4. **Start again**, and choose by position 1,2,3,4,5,1,2,3,4,5,1,2.
5. Change question 7 back to unanswered: **Start again** and answer all but question 7.

**Expected:**
- "Score 48 out of 48", then "Score 0 out of 48", then "Score 27 out of 48".
- Step 5: "Score: Incomplete", "Not answered: Question 7".

### T-06: Oxford Knee Score: refused until a hospital opts in; the hospital override wins
1. As Alex, open `…/proms/oxfordknee` directly (replace the end of the preview URL).
2. As Sam, set the **trust default** for **PROMs** and **Oxford Knee Score (licensed)** to **On**, then Hospital A1's **Oxford Knee Score** to **Off**.
3. As Alex, reload the PROMs page, then preview Oxford Knee. Check Q1 reads "…you usually have from your knee?" and Q3 ends "(whichever you would tend to use)".
4. As Sam, set Hospital A2's Oxford Knee to **Off** as well.
5. As Alex, reload `…/proms/oxfordknee`.

**Expected:**
1. A red message: "No hospital of this trust has opted in to Oxford Knee Score. Ask Preopsis's platform admin."
2. –
3. Oxford Knee: **A1 "No"** (its own Off wins over the trust's On), **A2 "Yes"**. Preview works, and all first options give 48.
4. –
5. The red refusal again.
- Afterwards, as Sam, put the trust default for PROMs and Oxford Knee back to **Off** and both hospitals to **Follow trust**. Keep A1's PROMs, EQ-5D-5L and Oxford Hip On.

### T-07: An expired licence only warns (manual test focus 6)
1. As Sam, edit the trust's **EQ-5D-5L licence** and set Until to a date in the past, e.g. 1 Jan 2020. Save.
2. As Alex, open the PROMs page, then preview EQ-5D-5L.

**Expected:**
- In the console, an orange "Until 1 January 2020" and an **Expired** badge, in every cell that shows that note.
- On the PROMs page, an orange line "Trust A NHS, until 1 January 2020 (expired)" with a badge "Licence date passed: still in use". A1 is still "Yes".
- The preview still works.

### T-08: Build and publish a check-in (manual test focus 4)
1. As Alex, open **Questionnaires**. Press **New check-in**.
2. Name `Recovery at 7 days`, a description, **Save**.
3. In the editor, add a Question Set, and in it three questions, e.g.:
   - a single choice "How is your wound?" (Healing well / Red or sore / Leaking);
   - a Yes/No "Is your pain under control?";
   - a long text "Anything else?".
4. Optionally add a **Calculation** (a score over the wound question).
5. **Publish**.

**Expected:**
- The drawer is titled "New check-in", with a line saying it's for patients only, with no ASA rules, and that a score is optional.
- The editor's header shows a **"Check-in: for patients only"** badge and **no Rules button**.
- Publish succeeds; the version shows "published".
- On the Questionnaires list the row has a **Check-in** badge.
- On the PROMs page, it's listed under **The trust's check-ins** (For: Every hospital, version 1, published), and its name opens the editor.

### T-09: A check-in refuses clinician-only content
1. Make another check-in (New check-in). Add a Question Set with one question, and switch on **Clinical** in its settings. Press **Publish**.
2. Cancel. Switch Clinical off. In the Question Set's settings, set **Who is it for?** to **Clinician**, and press **Publish** again.

**Expected:**
- Each time, the Publish window opens **already listing the problem** ("1 problem to fix first"), with its **Publish button disabled**, so nothing can be published:
  - step 1: "“<question>” is for clinicians only. A check-in is for patients: make it a patient question or remove it.";
  - step 2: "This Question Set is for clinicians. A check-in is for patients only…".
- A Calculation alone (T-08) is never refused.

### T-10: A check-in is never an HQ
1. As Alex, **Episodes → New episode**: open the questionnaire choice.
2. As Alex, **Procedures**: add or edit a procedure and open its default HQ choice.
3. As Ada, **Settings**: open **Default health questionnaire**.

**Expected:** "Recovery at 7 days" isn't offered in any of them. The published HQs still are.

### T-11: Another trust can't see trust A's check-in (manual test focus 4)
1. As Bea, open her Questionnaires.
2. Paste the address of Alex's check-in editor, `…/questionnaires/<id>`, swapping in Bea's own trust and hospital ids from her URL.

**Expected:**
- The check-in isn't in her list.
- The editor shows "Questionnaire not found." (or similar).
- Bea has **no PROMs link** and **no New check-in** (Trust B has PROMs off).
- Typing her own `…/proms` URL shows "PROMs aren't switched on for this trust…".

### T-12: Wrong roles
1. Sign in as Cara (a clinician at A1), then as Sue (a super clinician of A1 only).
2. Each time, look at the top bar and the Questionnaires page, then type `…/proms` for Hospital A1.

**Expected:** no PROMs link and no New check-in. The `…/proms` URL shows "Only super clinicians and admins of the whole trust can see its PROMs."

### T-13: A trust admin sees the PROMs page but can't change opt-ins or licence notes
1. As Ada, open **PROMs**.
2. Open **Settings**.

**Expected:**
- The PROMs page shows as for Alex, licence notes included.
- In Settings, the "Features and opt-ins" switches are read-only ("Set by Preopsis's platform admin") and there are **no licence note fields**.

### T-14: PROMs off for the whole trust: the page and New check-in go (manual test focus 5)
1. As Sam, set Hospital A1's **PROMs** back to **Follow trust (Off)**. Now no hospital of Trust A has PROMs.
2. As Alex, reload any page.
3. Type the `…/proms` URL.
4. Open Questionnaires.

**Expected:**
- The PROMs link is gone.
- The URL shows "PROMs aren't switched on for this trust. Ask Preopsis's platform admin."
- **New check-in** is gone, but the existing check-ins are still listed, with their badge, and still open.

### T-15: Reload, deep links and Back
1. With A1's PROMs and EQ-5D-5L back **On**, open an EQ-5D-5L preview and answer a few headings.
2. Reload.
3. Use the browser's Back, and the **← PROMs** link.

**Expected:**
- Step 2: the preview reloads empty, which is expected because nothing is saved.
- Step 3: both go back to the PROMs page, which loads fine.
- A preview URL opened in a new tab loads directly.

### T-16: Licence note: invalid and edge input (also: Enter saves)
1. As Sam, edit a licence note: give only a holder and no date, then Save. Next, give only a date and no holder, then Save.
2. Clear both fields and **Save**.
3. Press **Clear** on the trust cell.

**Expected:**
- Step 1: holder only shows "No end date"; date only shows "Holder not noted" and the date.
- Step 2: the note is removed ("None").
- Step 3: the note is removed.
- The holder box takes at most 200 characters.
- Pressing **Enter** in the holder or date box saves, like Save.
- Saving with both boxes empty says "…cleared." for the trust, and "…follows the trust." for a hospital.

### T-17: The PROMs page's tables line up (from test report 1)
1. As Alex, with A1 opted in to EQ-5D-5L and the Oxford Hip Score, open PROMs.

**Expected:** the Hospital, Opted in and Licence note columns sit at the same places in every instrument's table.

## Regression
- **R-1:** **New Questionnaire** still makes an HQ with a **Rules** button and the default ASA rules. Publishing a normal HQ still works.
- **R-2:** The console's opt-in switches still work for features, e.g. Files Off at A2 hides the Files card on an A2 episode. They no longer list licence notes among the switches.
- **R-3:** New episode at A1 with a published HQ still works. The episode page and POA Summary open.
- **R-4:** A document's **Download PDF** (S55) still works.
- **R-5:** **Settings** as Ada loads and saves a normal setting, e.g. the phone number.
- **R-6:** The **New trust** form, as Sam, still shows the opt-in checkboxes, and not the licence notes.

## Out of scope (don't report)
- Plans on procedures, baseline forms on an episode, anything a patient sees (S57); follow-ups and messages (S58); results and reports (S59).
- Other instruments (HOOS-PS, KOOS-PS, MMSE-2).
- The licences themselves.
- Publish problems showing only after pressing Publish (not while editing).
- There's nothing at phone size in S56: no patient sees PROMs yet.
