# S62 manual test plan: the fixes from the hands-on walkthrough

**What was built:** [brief.md](brief.md), [build-notes.md](build-notes.md). There are no questions for
Rahul in this session.

**Corrected after [test report 1](test-report-1.md)** (wording only, no case changed): **T-03 step 4**
now says to use the hospital's own default document, because Trust A has its own templates and
Preopsis's "Anaesthetist summary" isn't on Hospital A1's menu; **T-07 step 7** now says the refusal is
"You don't have access to this hospital", not a not-found page.

**In one line:** after S61, one made-up patient was followed by hand from booking to six months after a
hip replacement. Ten things were wrong; this plan checks all ten are right. The big one: **a patient
with a past difficult intubation and a penicillin allergy was auto-triaged to Ready for admission as
Low risk**, and neither answer reached the POA Summary.

**What the patient sees:** their form now refuses an impossible height or weight, and the heading over
the questionnaires they answered before the operation says what is true.

---

## Setup

In Rahul's own terminal, before you start:

```sh
docker compose up -d db && make migrate seed && make dev
```

Leave `make dev` running. Then open **http://localhost:3000**.

**Signing in as staff** (the stub login page lists them):

- **Alex Author** — super clinician for the whole of **Trust A** (the editor, Care pathways, Procedures, the PROMs report);
- **Cara Clinician** — clinician at **Hospital A1** only (episodes);
- **Val Clinician** — clinician at **Hospital A2** only (one refused case);
- **Bea Author** — super clinician of **Trust B** (one refused case);
- **Sam Superadmin** — a platform admin (the console: the switches, T-10 and the PROMs opt-ins).

**The testers' pages** (local only):

- **http://localhost:3000/qa/messages** — every text and email the app "sent" (the patient's invite link is here).
- **http://localhost:3000/qa/jobs** — **Run the jobs as of** a date and time: this is how you move time.
  A step's day is **09:00 at the hospital**, so always run the jobs as of **`<date>` at 21:00**.

### Step 1 — why you must build your own HQ (read this first)

**A published questionnaire version never changes.** The seed only *adds* a demo HQ that isn't there
yet, so **the seeded "Demo pre-op HQ" in this database still holds its pre-S62 questions, with no
disclosures**. The **question library itself is brought up to date by every `make seed`**, so a
question *inserted from the library today* carries the new disclosures and the new height and weight
limits.

So: **T-01 to T-07 and T-09 use an HQ you build yourself, from the library.** If you test on the
seeded demo HQ instead, a risky patient really will be auto-triaged and you will report a failure that
isn't one.

### Step 2 — build **MT S62 HQ** (used by T-01 to T-07 and T-09)

As **Alex Author**, at Hospital A1:

1. **Questionnaires → New Questionnaire.** Name it **MT S62 HQ `<your initials/time>`**, any description. Save.
2. The editor opens on version 1 (draft). Press **Add Question Set** and name it **Your health**
   (leave its audience as the patient's).
3. On the set's **first page**, add the library's questions. For each one: **Add content → From
   library → Search → Insert.** The window closes after each insert, so open it again for the next.
   Insert, on **page 1**:
   - *Do you smoke?*
   - *About how many units of alcohol do you drink in a week?*
   - *How tall are you?*
   - *What do you weigh now?*
   - *Do you snore loudly?*
   - *Is there any chance you could be pregnant?*
4. Press **Add Page** (in the structure panel on the left) and select the new page. Rename it
   **Anaesthetics** (click its title). Insert into it, from the library:
   - *Have you ever been sick, or felt very sick, after an anaesthetic?*
   - *Problems with anaesthetics*
   - *Anaesthetics in your family*
5. **Add Page** again, name it **Allergies and medicines**, and insert into it:
   - *Your allergies*
   - *Medicines you take regularly*
6. Still on page 1, press **Add content → Yes / No** and give the new question the title
   **Do you have asthma?**. Leave it with **no disclosure** for now — T-01 needs it that way.
7. **Don't publish yet.** T-01 publishes it.

You should now have one Question Set, **three pages**, and twelve items (two of them — *Problems with
anaesthetics* and *Anaesthetics in your family* — are groups of a Yes/No and a "what happened?" box).

### Step 3 — only for T-08, T-11 and T-12 (PROMs and the care pathway)

1. As **Sam Superadmin** → the trust **Trust A** in the console, turn **on**: **PROMs**
   (`feature.proms`), **EQ-5D-5L** and **Oxford Hip Score**. Leave everything else alone.
   (**Care pathways** is already on for Trust A from the seed.)
2. As **Alex Author** → **Care pathways → Add a pathway**, named **MT S62 pathway**:
   - **Add a questionnaire** → *EQ-5D-5L*. It starts at **With the HQ**; set **Counted from** = *the
     operation* (it becomes 7 days before, open for 7), then **Days (− before)** = **-21** and
     **Open for (days)** = **21**.
   - **Add a questionnaire** → *Oxford Hip Score*, **Counted from** = *discharge* (it becomes 180 days
     after, open for 28), then **Days** = **30** and **Open for (days)** = **28**.
   - **Save changes.**
3. **Procedures → Add a procedure** named **MT S62 procedure**, **Care pathway** = *MT S62 pathway*,
   **Default health questionnaire** = *MT S62 HQ*. Save.

---

## Test cases

### T-01 — Publish and the Rules page warn about a question nothing weighs (fix 1)

1. As **Alex Author**, open **MT S62 HQ** and go to **Rules** (the HQ's rules page).
2. A yellow box, **"Check auto-triage for this HQ (you can still publish)"**, names **only** *"Do you
   have asthma?"*: *"Auto-triage ignores what patients answer to “Do you have asthma?”: it has no ASA
   grade, review flag or score, so every answer counts as low risk. Add one to a disclosure on it, or
   choose No ASA grade if the answer doesn't matter."*
   - **None of the library's questions is named** — not the allergies, the medicines, the anaesthetic
     problems, smoking, snoring, sickness or pregnancy.
3. Back in the editor, press **Publish**. The same line is under the yellow **"Before you publish
   (these don't stop it)"** heading, and **Publish is still offered** (a warning, never a block).
4. Close the window. Select **Do you have asthma?** → the **Disclosures** tab in the settings panel →
   add a disclosure on the question and choose **No ASA grade**. Save.
5. Open **Rules** again: the yellow box is **gone**. The same on **Publish**.
6. **Publish** the version. Expected: version 1 is **published**.

### T-02 — A risky patient goes to Ready for review; a fit one is still auto-triaged (fix 1)

1. As **Cara Clinician** → **Episodes → New episode**. Add a patient **MT S62 Risky `<time>`**, with a
   mobile `07700 900123` and an email `risky@example.test`. **Health questionnaire** = *MT S62 HQ*.
   Leave the procedure empty. Create it.
2. Open the episode → **Fill in for the patient**. Answer **Your health**:
   - page 1: *never smoked*, **4** units, height **178**, weight **82**, snoring **No**, pregnancy **No**, asthma **No**;
   - page 2 (**Anaesthetics**): the sickness question **No**; *Have you ever had a problem with an
     anaesthetic?* **Yes**, and *What happened with your anaesthetic?* = **They struggled to get the
     tube in**; the family question **No**;
   - page 3 (**Allergies and medicines**): add **two allergies** — the first *What are you allergic
     to?* **Penicillin**, *What happens when you have it?* **My face swelled up**; the second
     *What are you allergic to?* **Latex**, with its reaction **left empty**. Add **one medicine** —
     *Name of the medicine* **Ramipril**, *Dose* **10 mg**, *How often you take it* **Daily**.
3. **Send the answers.**
4. Expected: the episode status is **Ready for review** — *not* Ready for admission. The **Auto-triaged**
   worklist does **not** hold it, and the episode page shows **amber disclosures** — for example for
   the anaesthetic problem, the allergies and the medicine.
5. Make a second episode the same way, **MT S62 Fit `<time>`**, and answer everything the healthy way
   (all **No**, no allergy, no medicine, height 178, weight 82, never smoked, 4 units).
6. Expected: that one **is** auto-triaged to **Ready for admission** by the Low-risk rule, and the
   episode's history names the rule.
7. Make a third episode, **MT S62 Medicine `<time>`**, and answer everything the healthy way **except**:
   *Do you snore loudly?* **Yes**, and **one regular medicine** (*Paracetamol*, *500 mg*, *As needed*).
   Send it. Expected: **Ready for review** as well — **any** regular medicine holds auto-triage.
   (Snoring on its own would not: it is a deliberate *No ASA grade*.) Keep this episode for T-09.

### T-03 — The allergy and the intubation reach both summaries, in the patient's words (fix 2)

1. Carry on with the **Risky** episode from T-02 (do T-05 first if you like; the order doesn't matter).
2. Open the episode → **POA Summary**.
3. Expected, under the disclosures:
   - **Previous problem with an anaesthetic**
   - **Anaesthetic problem: They struggled to get the tube in**
   - **Allergies: Penicillin (My face swelled up); Latex** — one entry per allergy, separated by
     `; `, with each entry's other answers in brackets, and nothing in brackets for Latex.
   - **Regular medicines: Ramipril (10 mg, Daily)**
4. On the episode page press **Documents** and open whichever document the hospital offers that shows
   the patient's answers — on this database that is **Full POA (default)**, because Trust A has its own
   templates, so Preopsis's "Anaesthetist summary" isn't on Hospital A1's menu. Expected: the same
   lines appear there. Press **Download PDF** and open the file from `~/Downloads`: the same words are
   in the PDF.

### T-04 — An impossible height is refused in the patient's own form (fix 4) — **phone size, 390×844**

1. Make a fourth episode as **Cara**, **MT S62 Phone `<time>`**, on *MT S62 HQ*, with an email
   `phone@example.test`.
2. Open **http://localhost:3000/qa/messages**, find that patient's invite and open its **link** in a
   window resized to **390×844**. Sign in with their **date of birth**.
3. Open **Your health**. On page 1, type **17** in *How tall are you?* and **82** in *What do you weigh
   now?*, answer the rest, and press **Next**.
4. Expected: the form refuses it — **"Please enter a number at least 30 and at most 250."** — and does
   not move on. Nothing is cut off at 390 px.
5. Type **400** in *What do you weigh now?*… then **500**: expected **"Please enter a number at least 1
   and at most 400."**
6. Put **178** and **82** in, finish the questionnaire (all the healthy answers) and **send**.
7. As **Cara**, open that episode's **POA Summary**. Expected: **Patient reported BMI 25.9** — a
   sensible number, worked out from 178 cm and 82 kg.

### T-05 — Validate asks for every page to be opened (fix 3)

1. Open the **Risky** episode (T-02, status **Ready for review**) → **Your health** → **Validate**
   (the Question Set's page).
2. Without touching the page tabs, press **Validate**.
3. Expected: it does **not** validate. The message reads **"Look at every page before you validate. Not
   opened yet: Anaesthetics, Allergies and medicines."** and the form **moves to Anaesthetics**.
4. Press **Validate** again. Expected: **"Not opened yet: Allergies and medicines."** and the form moves
   to that page.
5. Press **Validate** a third time. Expected: it validates, and the Question Set now shows **Validated
   by Cara Clinician on …**.
6. Open the same Question Set again and press **Validate** once more. Expected: it validates **at once**
   — a set validated before isn't asked to walk the pages again.
7. The older refusal still comes first: on the clinician's copy, clear the **weight** answer and press
   **Validate**. Expected: **"Some required questions have no answer yet."** Put the weight back.

### T-06 — An auto-triaged Question Set doesn't claim anyone reviewed it (fix 8)

1. Open the **Fit** episode from T-02 (auto-triaged to **Ready for admission**) → its **Your health**
   Question Set.
2. Expected: a grey box reads **"This HQ was auto-triaged and no clinician has reviewed it. These
   answers can't be changed as it stands. A super clinician can re-open the review."** — it must **not**
   say "The HQ review is complete".
3. On the **Risky** episode, once you have validated every set in T-05 and pressed **Complete review**,
   open a Question Set again. Expected: **"The HQ review is complete, so these answers can't be
   changed. A super clinician can re-open the review."**

### T-07 — The dates change until admission; the procedure until the review is complete (fix 5)

1. Open the **Risky** episode. Complete its review (T-05, then **Complete review**).
2. Expected: the button on the procedure card now reads **Edit dates** (not "Edit procedure and
   dates"). Press it: **Planned procedure date** and **POA appointment date** can be typed, and
   **Procedure** is greyed out.
3. Change the **Planned procedure date** to a date **three weeks later** and save. Expected: it saves,
   the card shows the new date, and the **General notes** record the change.
4. On the **Fit** episode (auto-triaged, review *not* complete) the button reads **Edit procedure and
   dates**, and the procedure can be changed too.
5. Move the **Risky** episode to **Admitted** (any date today or earlier).
6. Expected: **no edit button at all** on the procedure card — neither the procedure nor the dates can
   be changed once the patient is admitted.
7. **Refused path:** as **Val Clinician** (Hospital A2), open the Risky episode's URL. Expected:
   **"You don't have access to this hospital"**, with a **Choose a hospital** link — nothing of
   Hospital A1's shows.

### T-08 — The pathway editor: the window ends by the operation, and a message starts empty (fix 7)

*(needs Setup step 3)*

1. As **Alex Author → Care pathways → Edit** *MT S62 pathway*.
2. On the **EQ-5D-5L** step (21 days before the operation, open for 21 days) there is **no** orange
   warning. Change **Open for (days)** to **28**.
3. Expected: an orange line appears under the step — **"Stays open until 7 days after the operation, so
   an answer, or the flag for no answer, may come too late."** Put it back to **21**: the line goes.
4. Press **Add a questionnaire** and pick any instrument that isn't already a step (for example the
   *Oxford Knee Score*). It starts at **With the HQ**, with no window. Change its **Counted from** to
   **the operation**.
5. Expected: the step becomes **7 days before the operation** with **Open for (days) = 7** — the
   window ends on the day of the operation, not 28 days later — and there is **no** orange warning.
   Now change its **Open for (days)** to **28**: the orange line appears, reading **"Stays open until
   21 days after the operation…"**. Put the window back to **7**.
6. **Cards keep their places while you edit:** the pathway now has a step at the operation **-21** and
   one at the operation **-7**, in that order. Change the **-21** step's **Days (− before)** to **-3**
   — in date order it would now come *after* the other one. Expected: the card **stays where it is**
   while you type; nothing jumps under the pointer, and you can carry on typing in the same box. Put
   it back to **-21**, then **Remove** the step you added in step 4.
7. Press **Add a message**. Expected: **Text message** and **Email** are **empty**, each with grey
   example text (a placeholder, not a value); **Email subject** is filled with
   *A message from {{hospital}}*.
8. Press **Save changes** without typing anything. Expected: it is **refused** — *"Pathway, step 3:
   write the text message, the subject and the email."*
9. Type a text message and an email (any words, with `{{firstName}}`), save, then **Remove** the
   message step and save again, so the pathway is as Setup step 3 left it.
10. Re-open the pathway. Expected: its steps are drawn **in date order** again (EQ-5D-5L before the
    operation, then the Oxford Hip Score after discharge) — the order is settled when the form opens.

### T-09 — STOP-Bang's Snoring item is filled from the library's answer (fix 9)

1. Open the **Fit** episode (its HQ is sent, and *Do you snore loudly?* was answered **No**).
2. **Add assessment → STOP-Bang.**
3. Expected: the **S — Snoring** item is already answered **No**, with the source badge **HQ** — it is
   not highlighted as **Missing**, and you are not asked it again.
4. Open the **MT S62 Medicine** episode from T-02 step 7, where *Do you snore loudly?* was answered
   **Yes**, and add STOP-Bang there. Expected: **S — Snoring** is **Yes**, with the source badge **HQ**.

### T-10 — The console's success banner floats and doesn't push the switches down (fix 10)

1. As **Sam Superadmin**, open the trust **Trust A** in the console and scroll to the opt-in switches.
2. Note where **Files** sits on the screen. Turn **Observations** off.
3. Expected: the green "saved" notice appears **at the bottom-left of the window, over the page**, and
   **the switches do not move** — the one you just used is still under the pointer, so a second click
   can't land on the wrong switch.
4. Turn **Observations** back on. Close the notice.

### T-11 — The patient's home says what is true about the questionnaires before the operation (fix 8) — **phone size**

*(needs Setup step 3)*

1. As **Cara**, make an episode **MT S62 Path `<time>`** on the **MT S62 procedure**, with a mobile and
   an email, and a **planned procedure date 21 days from today**. Create it, and send the HQ
   (**Fill in for the patient** → the healthy answers → **Send the answers**).
2. Go to **/qa/jobs** and **run the jobs as of today at 21:00**, so EQ-5D-5L (21 days before the
   operation) is opened and the patient is asked for it.
3. Open the patient's link from **/qa/messages** at **390×844** and sign in.
4. Expected on their episode card: the heading **"One more short questionnaire"** over EQ-5D-5L, with
   the last day it can be answered.
5. Press **Stop these questionnaires** and confirm.
6. Expected: the heading becomes **"Questionnaires before your operation"** — not "One more short
   questionnaire", and not "Questions you answered before your operation", because that one was never
   answered. Under the card: *"These questionnaires have been stopped…"*.
7. Reload. Expected: the same, and nothing is offered to answer.

### T-12 — The PROMs report counts only what is asked after discharge or the operation (fix 6)

*(needs Setup step 3)*

1. As **Cara**, make a fresh episode on the **MT S62 procedure** (a new patient, a planned date 21 days
   from today), send the HQ as in T-11, then take it to **Admitted** (today) and **Discharged** with
   **today's** date.
2. As **Alex Author** → **PROMs → the report** (the link on the PROMs page), or
   `/o/<trust>/h/<hospital>/proms/report`.
3. Choose **Procedure** = *MT S62 procedure*, **Discharged from** and **to** = **today**, and press
   **Show the report**.
4. Expected: **one row only** — *Oxford Hip Score*, **Time point** = **30 days after discharge**.
   - The **EQ-5D-5L** step asked **21 days before the operation** is **not listed at all**. (Before this
     fix it appeared as *“-21 days after discharge”*.)
   - The column heading on the page is **Time point**, and with one patient the figures read **fewer
     than 5** (the group is suppressed).
5. Press **Export CSV**, find the file in `~/Downloads` and read it. Expected: the sixth column heading
   is **"Time point"** (not "Days after discharge"), its value is **"30 days after discharge"**, and
   there is **no** EQ-5D-5L row.
6. **Refused paths:**
   - as **Cara Clinician** (a hospital-only clinician), open the same report URL. Expected: the page
     shows the API's own refusal and **no boxes and no menu**;
   - as **Bea Author** (Trust B), open Trust A's report URL. Expected: refused, with nothing of Trust
     A's shown;
   - back as **Alex**, press **Show the report** with **Discharged to** **before** **Discharged from**.
     Expected: refused with a clear message, and no rows.

---

## Regression (earlier sessions)

- **R-01 (S23/S24, the library):** in a **draft** HQ (make a new version of *MT S62 HQ*, or a new
  questionnaire), insert *Do you snore loudly?* **twice**. Expected: the second is refused — "A question
  can be in an HQ only once".
- **R-02 (S19/S58, the procedure's own rule):** on an episode whose review is **complete**, the
  **Procedure** box is greyed out but the dates are not; on one that is **not** reviewed, both can change.
- **R-03 (S42, auto-triage):** the **Fit** episode's history names the rule that moved it, and it sits on
  the **Auto-triaged** worklist until a clinician presses **Triage checked**.
- **R-04 (S47/S48, assessments):** on the Fit episode's STOP-Bang, answer the items still **Missing**;
  the score and band are worked out, and **Confirm** records the clinician's copy.
- **R-05 (S55, documents):** the POA Summary's **Print** opens the hospital's default document, and the
  PDF has the patient at the top of every page and "Page N of M" at the foot.
- **R-06 (S61, the pathway's own switch):** with **Care pathways** on for Trust A, the **MT S62 Path**
  episode has a **Pathway** card listing both questionnaire steps with their dates.

---

## Out of scope — please don't report these

- **The seeded "Demo pre-op HQ" has no disclosures.** A published version never changes, so a patient on
  *that* HQ really is auto-triaged as Low risk. That is the agreed behaviour (the brief's "Existing data").
- **The library's disclosures are made up** until a clinician confirms them: which answers hold
  auto-triage (any allergy, any regular medicine, a problem with an anaesthetic in the patient or the
  family, a possible pregnancy) and that smoking now is ASA II. Don't report them as clinically wrong.
- **The cosmetic leftovers already listed in [docs/pending.md](../../pending.md)** under "From S62": the
  auto-triage card not saying what the patient answered, the POA Summary's first tab reading "Validated
  summary" for an auto-triaged episode, patients seeing "EQ-5D-5L", the pathway editor's "With the HQ
  (before the operation)" being cut short, no warning when admitting months before the planned date, and
  the PDF title's rule touching a "y". They are **S67's** work.
- **An impossible height that is already stored** (a database seeded before S62): the form now refuses it,
  so it can't be entered through the UI. Covered by an automated test.
- Anything needing AWS, a real text message or a real email.
