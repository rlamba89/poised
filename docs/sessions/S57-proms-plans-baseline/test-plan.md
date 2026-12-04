# S57 manual test plan: PROMs plans and the baseline

> **Retest after verification 2 (1 Dec).** **`make dev` must be restarted first** (a Go change; no migration). Run the new **T-24**, re-run **T-04**, **T-09**, **T-13**, **T-15**, **T-19**, **T-22** and **T-23**, then R-1 and R-3. The other cases passed in reports 1 to 5. T-04 and T-13 are re-run because New episode and a change of procedure were changed inside (verification 2, findings 2 and 3); nothing about them should look different.

**What S57 adds:**
- **A procedure's PROMs plan:** on the trust's **Procedures** page, a procedure lists which PROMs questionnaires its patients are asked, and when: **before the operation** (the "baseline") or **N days after discharge**. It also says how the baseline is asked: **with the HQ**, as its last sections (the default), or **separately**, once the HQ is sent.
- **A new episode copies its procedure's plan.** Each baseline the hospital may use becomes a questionnaire for the patient. A line the hospital hasn't opted in to is skipped, and the episode page says so.
- **The patient** answers the baseline inside their HQ ("A few more questions", optional, one Send), or on its own from their home. Answers they already gave in the HQ are filled in for them.
- **The episode page's new PROMs card** shows each baseline's state and, once sent, its score. Staff can **Fill in for the patient**.
- **Not in S57:** nothing is sent after discharge yet (S58), and there's no change from baseline (S59).

## Setup

In your own terminal:

```sh
docker compose up -d db && make migrate seed && make dev
```

Leave `make dev` running. If it was already running, **stop it and start it again**: `make migrate` adds migration 00047, and the Go API and the evaluate service must be rebuilt.

Open **http://localhost:3000** and sign in from the development sign-in list (no password).

**Who to use:**

| User | Is | Use for |
| --- | --- | --- |
| Sam Superadmin | Platform admin (no trust) | Opt-ins: **Platform admin → Trusts → Trust A** |
| Alex Author | Super clinician, whole of Trust A | The Procedures page, Questionnaires |
| Cara Clinician | Clinician, Hospital A1 only | Episodes at A1, Fill in for the patient |
| Val Clinician | Clinician, Hospital A2 only | Episodes at A2; another hospital |
| Sue Super | Super clinician, Hospital A1 only | Wrong role on Procedures |
| Bea Author | Super clinician, whole of Trust B | Another trust |

**The patient:** each new episode sends an invite to the patient's mobile and email. These are captured, not sent: open **http://localhost:3000/qa/messages** to see them, and open the invite's link **in a phone-sized window (390 × 844)**. The patient's date of birth is the one you typed on New episode. Use a new email address for each patient (e.g. `s57.1@example.org`), so you know which invite is whose.

**Where things are:**
- **The plan:** **Procedures** (top bar) → **Edit** on a procedure → the **PROMs plan** section at the bottom of the form.
- **Opt-ins:** Sam, Trust A's page, **Features and opt-ins**: a trust default column and one column per hospital ("Follow trust", On, Off).
- **The PROMs card:** on an episode's page, below Assessments.

### Before you start: opt Trust A in (as Sam)

1. Sign in as **Sam Superadmin** → **Trust A**.
2. In **Features and opt-ins**, trust default: switch **PROMs**, **EQ-5D-5L** and **Oxford Knee Score** on. Leave **Oxford Hip Score** off.
3. In Hospital A1's column, set **Oxford Hip Score** to **On**. Leave Hospital A2 following the trust.

So **A1** may use all three instruments, and **A2** only EQ-5D-5L and the Oxford Knee Score. At the end, put these back as they were (all off, hospitals following the trust).

**The seeded plans:** **Total hip replacement** and **Total knee replacement** (Trust A) already have the national plan: EQ-5D-5L and the Oxford score before the operation and at 180 days after discharge, asked with the HQ.

**A worked example to check scores against:**
- **EQ-5D-5L** answered (in order) 3rd, 2nd, 4th, 3rd and 2nd statements, and "Your health today" 70: **Profile 32432**, **Index 0.613**, **Health today 70 out of 100**. 0.613 is the published value set paper's own worked example.
- **An Oxford score** is out of 48: each question's first (best) answer is 4 points, down to 0 for the last. All first answers is 48; all first but the last question's second answer is **47**.

## Test cases

### The plan (Alex)

**T-01 · The seeded plan, and editing a plan**
1. As **Alex**, open **Procedures**. The table has a **PROMs** column: Total hip replacement and Total knee replacement say **4 lines**; the others **—**.
2. **Edit** Total hip replacement. The **PROMs plan** section shows "Before the operation, ask them" set to **With the HQ, as its last sections (one Send)**, and four lines: EQ-5D-5L and Oxford Hip Score, **Before the operation**, then both **After discharge**, 180 days, open for 28 days.
3. The Oxford Hip Score lines say **"Not at Hospital A2: it hasn't opted in, so their patients aren't asked."** The EQ-5D-5L lines say nothing.
4. Cancel. **Edit Knee arthroscopy** (no plan: "No PROMs yet."). **Add a line**: EQ-5D-5L, Before the operation. Add another, change its questionnaire to **Oxford Knee Score** and **When** to **After discharge**: the days (180) and "Open for (days)" (28) appear. Change the days to **42** and the window to **14**.
5. Choose **Separately, once the HQ is sent**. **Save changes**: "Knee arthroscopy is saved."; the table says **2 lines**.
6. **Edit** it again: everything is as you saved it. Reload the page and look again: still so.

Expected: the plan is saved and shown as saved; "Not at …" names the hospitals that won't use a line.

**T-02 · A plan Go refuses (with the line named)**
1. As Alex, edit Knee arthroscopy. **Add a line**, and make it the same as line 1 (EQ-5D-5L, Before the operation). Save: the form shows **"PROMs plan, line 3: the same as line 1."** and nothing is saved.
2. Remove line 3. Set line 2's days to **800**. Save: **"PROMs plan, line 2: the days after discharge must be from 1 to 730."**
3. Set the days back to 42 and the window to **0**. Save: **"PROMs plan, line 2: the window must be from 1 to 90 days."**
4. Put the window back to 14, then remove both lines and save: "No PROMs yet." when you edit it again.

Expected: each refusal names its line in plain words; nothing is saved until it's right.

**T-03 · Who can set a plan**
1. As **Cara** (clinician) and **Sue** (super clinician of A1 only), the **Procedures** link isn't in the top bar, and opening `…/procedures` directly says only super clinicians and admins of the whole trust can manage them.
2. As **Bea** (Trust B), Trust B's Procedures page lists only Trust B's procedures; none of Trust A's plans show.

### The baseline with the HQ (Hospital A1)

**T-04 · A new hip episode at A1 has its two baselines**
1. As **Cara**, **New episode**: a new patient (any made-up name, a new email, date of birth e.g. 17/05/1980), procedure **Total hip replacement**, the Demo pre-op HQ. Create.
2. On the episode page, the **PROMs** card says "Before the operation, asked with the HQ as its last sections." and lists **EQ-5D-5L** and **Oxford Hip Score**, each "before the operation", each **Not started**, each with **Fill in for the patient**.
3. Under them: **"Baseline: not yet completed (EQ-5D-5L, Oxford Hip Score)."**, and **"After discharge: EQ-5D-5L, 180 days after discharge (open for 28 days); Oxford Hip Score, 180 days after discharge (open for 28 days)."**
4. No "Not used at …" line.

**T-05 · The patient answers the baseline inside the HQ (phone, 390 × 844)**
1. Open the T-04 patient's invite link in a 390 × 844 window. Continue, type the date of birth, Continue.
2. The HQ lists its own sections, then **"A few more questions"**, saying they're optional, with **EQ-5D-5L** and **Oxford Hip Score**, each badged **Optional**. Nothing is wider than the screen (no sideways scrolling).
3. Complete the HQ's own sections. "x of x sections complete" counts only the HQ's own; **Send my answers** is enabled while the two PROMs are still Optional.
4. **Start EQ-5D-5L.** Answer the 3rd, 2nd, 4th, 3rd and 2nd statements. In **Your health today** type **150** and leave the box: **"Please write a number from 0 to 100."** shows. **Finish this section** does nothing. Go **All sections**: EQ-5D-5L says **In progress** (not Complete). Open it again: the box still says 150. Change it to **70**. **Finish this section**: back on the list, EQ-5D-5L says **Complete**.
5. **Start the Oxford Hip Score.** Answer the first option of every question except the last; give the last its second option. Finish: **Complete**.
6. **Send my answers.** The confirmation says **"EQ-5D-5L and Oxford Hip Score are sent too."** Send.
7. "Thank you" shows. Tap **Your questionnaires** at the top: the episode's card lists **EQ-5D-5L** and **Oxford Hip Score**, each **Sent**.

Expected: one sitting, one Send; the PROMs never block sending the HQ.

**T-06 · The scores on the episode (Cara)**
1. As Cara, reload the T-04 episode. The PROMs card shows both **Completed <today> by the patient**.
2. EQ-5D-5L shows **Profile 32432**, **Index 0.613 (UK EQ-5D-5L value set (2026))**, **Health today 70 out of 100**.
3. Oxford Hip Score shows **Score 47 out of 48**.
4. The "Baseline: not yet completed" line has gone. **General notes** has "EQ-5D-5L (before the operation) completed by the patient" and the same for the Oxford Hip Score.
5. The episode's status is **Ready for review** (or wherever the HQ's rules put it), as for any sent HQ.

**T-07 · Skipping the baseline (it never holds the episode up)**
1. Make another A1 hip episode (new patient). As the patient (phone), complete only the HQ's own sections and **Send** without starting either PROMs questionnaire. The confirmation doesn't say anything is "sent too".
2. The episode moves on as usual (Ready for review). Cara's PROMs card shows both **Not started** and "Baseline: not yet completed (…)".
3. The patient's home now shows, on that episode's card, **"2 more short questionnaires"**: EQ-5D-5L and Oxford Hip Score, each with **Start**.
4. Tap **Start** on EQ-5D-5L: it opens on its own, titled EQ-5D-5L. Answer two questions, then go back to **Your questionnaires**: it now says **Continue**. Reload the home: still Continue.
5. Open it again: your two answers are kept. Finish it and **Send my answers** ("Once sent, you can't change your answers here."). "Thank you": it doesn't promise the hospital will contact you.
6. Home: EQ-5D-5L **Sent**, Oxford Hip Score **Start**; the heading says **"One more short questionnaire"**. Cara's card: EQ-5D-5L Completed with its score (profile with an Incomplete index if you didn't answer every question: then Index says Incomplete).

**T-08 · A half-answered Oxford score sent with the HQ**
1. Another A1 hip episode. As the patient, complete the HQ's sections, **Start** the Oxford Hip Score, answer only the first 5 questions, then go **All sections** (it says **In progress**).
2. Send the HQ: the confirmation says **"Oxford Hip Score is sent too."**
3. Cara's card: Oxford Hip Score **Completed**, **"Score: Incomplete"** and **"Not answered: Question 6, … Question 12"**. EQ-5D-5L stays **Not started**.

**T-09 · Answers from the HQ are filled in (pre-fill)**
1. As **Alex**, make a new questionnaire **"S57 hip HQ"**: one patient Question Set with one **Single choice** question titled exactly **How would you describe the pain you usually had from your hip?** with the options exactly **None**, **Very mild**, **Mild**, **Moderate**, **Severe**. Publish it.
2. As Cara, a new A1 hip episode on **S57 hip HQ**.
3. As the patient (phone): answer the HQ's question **Moderate**. Go back to the list and **Start the Oxford Hip Score**.
4. It opens on the card **"Your earlier answers"** ("We've filled in 1 answer…"). **Check each answer**: the first question shows **Moderate**, with the pre-filled marker under it. The other questions are empty.
5. Change nothing else; finish the rest and send the HQ. Cara's card: the Oxford Hip score counts Moderate as 1 point.

### Asked separately, and other hospitals

**T-10 · "Separately, once the HQ is sent" (Total knee replacement)**
1. As Alex, edit **Total knee replacement**: choose **Separately, once the HQ is sent**, Save.
2. As Cara, an A1 knee episode (new patient). The PROMs card says "Before the operation, asked once the HQ is sent." and lists EQ-5D-5L and Oxford Knee Score, Not started.
3. As the patient (phone): the HQ has **no** "A few more questions". The home card shows no PROMs before the HQ is sent.
4. Send the HQ. Home: "2 more short questionnaires" with **Start** on each. Complete the Oxford Knee Score on its own and send it.
5. Cara's card: Oxford Knee Score Completed with its score; EQ-5D-5L Not started.
6. Put Total knee replacement back to **With the HQ**.

**T-11 · Hospital A2 isn't opted in to the Oxford Hip Score**
1. As **Val**, a new A2 hip episode (new patient).
2. The PROMs card lists **only EQ-5D-5L**, and says **"Not used at Hospital A2, which hasn't opted in: Oxford Hip Score, before the operation; Oxford Hip Score, 180 days after discharge (open for 28 days)."**
3. As that patient, the HQ's "A few more questions" lists only EQ-5D-5L.

**T-12 · A hospital's own choice wins over the trust's**
1. As Sam, set Hospital A2's **Oxford Hip Score** to **On** (the trust's default stays off).
2. As Val, a new A2 hip episode: now the card lists EQ-5D-5L and the Oxford Hip Score, and no "Not used" line.
3. The T-11 episode is unchanged (still EQ-5D-5L only): an episode keeps what it was made with.
4. Set A2 back to **Follow trust**.

### Changes

**T-13 · Changing an episode's procedure**
1. As Cara, a new A1 hip episode (new patient). **Edit procedure and dates** → **Total knee replacement**, Save. The PROMs card now lists **EQ-5D-5L** and **Oxford Knee Score**; the after-discharge line names the knee lines.
2. Another A1 hip episode. As the patient (phone), **Start** the Oxford Hip Score inside the HQ, answer one question, go back to the list (In progress). Don't send.
3. As Cara, change that episode's procedure to **Total knee replacement**. The card lists **EQ-5D-5L**, **Oxford Hip Score** (**Started**) and **Oxford Knee Score**: the one the patient started is kept.
4. As the patient, reload the HQ: "A few more questions" lists all three, the Oxford Hip Score still In progress with its answer.
5. Change the procedure to none: the card keeps only the Oxford Hip Score (Started), with no plan lines.

**T-14 · A later change to the procedure's plan leaves existing episodes alone**
1. As Alex, remove the Oxford Hip Score's baseline line from Total hip replacement and save.
2. The T-04 and T-07 episodes still show the Oxford Hip Score. A **new** A1 hip episode shows only EQ-5D-5L.
3. Put the line back (Oxford Hip Score, Before the operation) and save.

### Staff, and refusals

**T-15 · Fill in for the patient**
1. A new A1 hip episode. As Cara, on the PROMs card, **Fill in for the patient** on **EQ-5D-5L**.
2. The form shows the blue banner ("You're filling in …'s … for them"). Answer it all and **Send the answers**; **Back to the episode**.
3. The card: EQ-5D-5L **"Completed <today> on the patient's behalf by Cara Clinician"**, with its score. General notes: "EQ-5D-5L (before the operation) completed on the patient's behalf", by Cara.
4. Cara's own **Fill in for the patient** of the HQ (the episode's usual button) also lists "A few more questions" with the Oxford Hip Score (EQ-5D-5L is sent, so not listed).
5. As the patient, the HQ's "A few more questions" lists only the Oxford Hip Score.

**T-16 · Other hospitals and trusts can't see it**
1. As **Val** (A2), open the T-04 episode's address (change `/h/<A1's id>/` to A2's, or use A1's): "not found"; the PROMs card isn't reachable.
2. As **Bea** (Trust B), open the T-04 episode's address: not found.
3. As **another patient** (any other invite you opened), paste the T-07 patient's PROMs address (`/home/episodes/<id>/proms/<id>`): not found, with the way back to their own questionnaires.

**T-17 · Switched off, or opted out since**
1. Open a patient's EQ-5D-5L on its own (T-07 style, not sent) and keep its address.
2. As Sam, switch Trust A's **EQ-5D-5L** off. The patient reloads that address: **"This questionnaire isn't used at this hospital any more."** Their home no longer lists it. Cara's **Fill in for the patient** on it shows the same message.
3. Switch it back on: it opens again with its answers.
4. As Sam, switch Hospital A1's **PROMs** to **Off**. Cara's episode pages have **no PROMs card**. A new hip episode at A1 gets no PROMs (switch A1 back to Follow trust and look: still none on that episode).
5. Put A1 back to **Follow trust**.

**T-18 · Reload, deep links and Back**
1. On a PROMs form on its own (patient), answer a question, reload: kept. Use the browser's **Back**: the home. **Forward**: the form.
2. Copy Cara's Fill in for the patient address for a PROMs form, sign out, sign in as Cara again and paste it: it opens.

**T-19 · A pre-filled baseline nobody touched isn't said to be sent**

As T-09: an HQ asking the Oxford Hip Score's first question, a new hip episode at A1 with PROMs, EQ-5D-5L and the Oxford Hip Score on, and the patient's link. Phone size.

1. Complete every section of the HQ itself, answering the Oxford question. Don't open any PROMs section. Reload. **Expected:** the Oxford Hip Score says **Please check**; EQ-5D-5L says **Optional**.
2. Press **Send my answers**. **Expected:** the dialog has **no "sent too" line**.
3. Press **Not yet**. Open the Oxford Hip Score, press a button on its "Your earlier answers" card, and go back to the list. Press **Send my answers**. **Expected:** "Oxford Hip Score is sent too." (EQ-5D-5L isn't named). Press **Not yet**.
4. With a **second** new patient, do steps 1 and 2, then send. **Expected:** the home lists the Oxford Hip Score and EQ-5D-5L still to do (Start or Continue), neither Sent. Cara's card doesn't show the Oxford Hip Score as Completed.

**T-20 · A PROMs form sent by staff while the patient sends the HQ**

1. A new hip episode. The patient completes the HQ's own sections and answers one Oxford Hip question, then stops on the list **without reloading**.
2. In Cara's tab, use **Fill in for the patient** on the Oxford Hip Score, answer the rest and send it.
3. In the patient's tab (still the old page), press **Send my answers** and send. **Expected:** the HQ is sent with the thank-you and no error; the Oxford Hip Score is Completed once (by Cara on the patient's behalf), with one General notes line. The dialog may still name it: that page was loaded before Cara sent it. (The exact same-instant race can't be done by hand; an integration test covers it.)

**T-21 · A PROMs answer that didn't save holds Send back, and is kept**

Phone size. A new hip episode at A1 (PROMs, EQ-5D-5L and Oxford Hip on) with the HQ's own sections complete. Make saves of answers fail in the page (as in test report 3: answer saves reject, everything else works).

1. **Start** EQ-5D-5L and answer its first question. **Expected:** "Not saved". Press **All sections**. **Expected:** EQ-5D-5L **In progress**; red text "EQ-5D-5L has a change that hasn't been saved. Open it to try again before you send."; **Send my answers** disabled.
2. Let saves work again. Press **Continue** on EQ-5D-5L. **Expected:** the first answer is still there. Finish the section. **Expected:** Complete, no red text, Send enabled.
3. Make saves fail again. **Review** EQ-5D-5L, change its first answer, press **All sections**. **Expected:** as in step 1.
4. Let saves work. **Continue**, then **All sections**. **Expected:** Send enabled. Send. **Expected:** Cara's EQ-5D-5L profile starts with the **changed** answer.

**T-22 · An untouched pre-filled baseline follows the HQ**

As T-09: an HQ asking the Oxford Hip Score's first question, and a new hip episode at A1. Phone size.

1. Answer the HQ's hip question **Moderate** and reload. **Expected:** the Oxford Hip Score says **Please check**.
2. **Review** the HQ's section, change the answer to **Severe**, finish it. Without reloading, open the Oxford Hip Score and press **Check each answer**. **Expected:** **Severe**.
3. Go back, change the HQ's answer to **Mild**, and open the Oxford Hip Score again. **Expected:** still **Severe** (its card was answered).
4. With a **second** new patient, do step 1, then change the HQ's answer to **Severe** and reload. Open the Oxford Hip Score. **Expected:** its card, then **Severe**.

**T-23 · A pre-fill card left open while the HQ changes elsewhere**

As T-22's step 1 (a new patient; the HQ's hip question **Moderate**). Open the HQ in two pages, A and B.

1. A: open the Oxford Hip Score and stay on its "Your earlier answers" card. B: change the HQ's hip answer to **Severe**, finish, and open the Oxford Hip Score (don't press its card). A: press **Everything is still correct**. **Expected:** "Your answers weren't saved", "The answers in this section have changed since you opened it. Reload to see the latest." Press **Reload**. **Expected:** the card again; **Check each answer** shows **Severe**.
2. A second new patient, the same, but A presses **Check each answer** after B has **pressed its own card's button**. **Expected:** the same message; after Reload, **Severe**.
3. A third new patient: A is the patient, B is Cara in **Fill in for the patient** (she changes the HQ's answer and opens the Oxford Hip Score there). **Expected:** A's button gives the same message.
4. Nothing changed elsewhere: two pages on the card, A presses **Check each answer**, then B presses **Everything is still correct**. **Expected:** no message on either.

**T-24 · Going straight from the HQ's last section into a baseline**

Needs an HQ with **two** sections, the first asking the Oxford Hip Score's first question ("Your hip") and the second with one required question ("Your health"). Also a new procedure at Trust A whose plan is **only** the Oxford Hip Score, before the operation, with the HQ (retire it afterwards). PROMs and the Oxford Hip Score on at A1. Phone size.

1. A new patient's **first** episode on that HQ, with no procedure: answer the hip question **Moderate** and "Your health", and send.
2. A **second** episode for the same patient (the same name, date of birth and email), same HQ, with the new procedure. Open it. **Expected:** both sections and the Oxford Hip Score say **Please check**.
3. Open "Your hip", **Check each answer**, change the hip answer to **Severe**, finish the section. Open "Your health" and press **Everything is still correct**. **Expected:** the Oxford Hip Score opens on its card. **Check each answer.** **Expected:** **Severe**, and no message.
4. Send. **Expected:** "Oxford Hip Score is sent too."
5. With another patient, repeat steps 1 to 3 as Cara in **Fill in for the patient** on the second episode. **Expected:** the same.
6. On the sections list with an untouched Oxford Hip Score, press its button on a slowed connection if you can. **Expected:** its button shows it's loading, and the other sections can't be opened until it has opened.

## Regression

- **R-1 · An episode with no PROMs (S14, S19):** a Knee arthroscopy episode at A1: no PROMs card (no plan); the patient's HQ has no "A few more questions", and sends as before.
- **R-2 · Information for patients (S36):** edit a procedure's Information list together with its PROMs plan and save: both are kept; a new episode gets both.
- **R-3 · Pre-fill from an earlier HQ (S25):** a returning patient's second HQ still opens its sets on "Your earlier answers" as before.
- **R-4 · Files on the home (S51):** the patient's home card still shows Information and Files below the PROMs.
- **R-5 · The PROMs page (S56):** Alex's PROMs page and Preview still work.

## Out of scope (don't report)

- **From report 4, in pending.md:** leaving from the sections list with an unsaved change (Rahul to decide; the HQ's own sections do the same).
- **From report 3, in pending.md:** the red "We couldn't reach the server" banner staying after the next save works; the pre-fill marker touching the card's bottom edge at phone width.
- **"These answers have already been sent."** after firing Send twice from the page's script in one tick (report 1, exploring 1). The button is disabled while sending, so a real double-click sends once and shows nothing odd; Go refuses the second send and nothing is duplicated.
- **Fill in for the patient on an instrument switched off since** (exploring 4) leads to "isn't used … any more", as planned.
- **"Not used at …, which hasn't opted in"** on an episode made while the hospital's PROMs were off (exploring 5): the line is right that it isn't used; the wording covers both causes for now.
- **Line 3's "the same as line 1" message staying after the line is removed, until the next Save** (exploring 6): every form on the Procedures page clears its message on Save.

- Nothing is sent after discharge yet: the 180-day lines are only listed (S58).
- No change from baseline, task for a large drop or report (S59).
- PROMs aren't on the POA Summary or in documents (S59 decides).
- The HQ's reminders don't mention a baseline not yet completed.
- The wording of EQ-5D-5L and the Oxford scores is S56's (locked).
