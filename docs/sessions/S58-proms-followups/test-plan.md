# S58 manual test plan: PROMs follow-ups after discharge

**What was built:** [brief.md](brief.md), [answers.md](answers.md), [build-notes.md](build-notes.md).

> **Changed after test report 8 (8 Dec, round 13).** Report 8 passed every case — 28 of 28, 0
> blocked — and nothing in the code changed because of it. Only this plan's own notes were
> corrected, from the report's "found while exploring" 1, 2 and 3: how to set the jobs clock and
> what time of day to run it (the box below), and **VT-22**'s setup, which races the local jobs
> timer. No test case's expected result changed.
>
> **Setting the jobs clock (corrected after test report 8):** set the **Run as of**
> `datetime-local` field's **value directly** (the extension's `form_input`, or Playwright's
> `fill`); React picks it up and the run reports the exact moment back. *Typing* into it
> character by character does fail (the segments don't advance, so "14122026" becomes the year
> 202603), which is why earlier rounds used the **Now + N days** buttons and **ArrowUp** /
> **ArrowDown** on the day segment; those still work if you prefer them.
>
> **Pick a time of day that is past 09:00 *at the hospital*.** The follow-up messages go at
> `proms.SendHour` = **09:00 in the hospital's own time zone** (London for Trust A), not at local
> midnight, so a run "as of D + N days at 10:00" on a machine several hours **ahead** of the
> hospital opens nothing. On an IST (+5:30) machine, report 8 used **21:00 local** (= 15:30 in
> London) for every run. Check your machine's offset and choose accordingly — the dates below are
> the hospital's.
>
> **Changed after test report 7 (7 Dec, round 11).** Report 7 passed every case. One small wording
> fault it found while exploring is fixed: the patient's home stopped saying follow-ups are coming
> as soon as **any** was listed, so after a corrected discharge date a card holding an already
> answered follow-up said nothing about the next one, which nobody had told the patient about. The
> line now stands until a listed follow-up is theirs to answer now. The case for it is **VT-19** at
> the end of the test cases. **VT-18(c)**'s expected wording and **T-08**'s steps 3–5 are corrected
> too, from the same report's "found while exploring" 1 and 3; nothing else changed.
>
> **Changed after test report 6 (7 Dec, round 9).** One wording fault from the report's "found
> while exploring" 1 is fixed: staff can stop an episode's follow-ups too, so the patient's home no
> longer says they asked for it. The line now reads "**These follow-up questionnaires have been
> stopped. If you change your mind, please contact the hospital.**" wherever the old "You've asked
> us to stop…" stood, and a stopped row's own line is "**These questionnaires have been stopped.**"
> The cases that quote it are **T-11, T-12, VT-3, VT-16 and RT-5**, all updated below. Nothing else
> changed.
>
> **Changed after verification 4 (7 Dec, round 8).** Three findings are fixed: an instrument
> switched **off** on a follow-up's due day used to lose the whole window (the job slept until the
> window closed, so the opt-in coming back changed nothing and the patient was never asked); the
> patient's home said "The time for answering this has passed." about follow-ups they were **never
> shown**; and the questionnaires answered **before** the operation shared a heading with the line
> saying more are still coming. They're **VT-15…VT-17** at the end of the test cases. Please run
> those, and **T-10** and **T-17**, whose wording they touch.
>
> **Changed after verification 3 (7 Dec, round 6).** Three findings are fixed: a change of
> procedure on a **discharged** episode used to delete its PROMs follow-ups and never make the new
> procedure's; the due text and email went out just after **local midnight**, and now go at
> **09:00 at the hospital**; and a cancelled episode's follow-ups could be started again through
> the API, while the auto-archive left them open. They're **VT-11…VT-13** at the end of the test
> cases, with **VT-14** for one wording change. **VT-9 and VT-10 have never been run** (they were
> added after report 4 was filed), so please run those too.
>
> **Changed after test report 4 (7 Dec, round 5).** Report 4 passed every case. Two small wording
> faults it found while exploring are fixed: the patient's follow-up heading counted only the
> questionnaires still waiting while listing them all ("1 short questionnaire" over two rows once
> one of a pair was sent), and the PROMs card said how the baseline is asked even on an episode
> with no baseline. They're **VT-9** and **VT-10** at the end of the test cases.
>
> **Sequence the jobs clock's short windows first.** "Run as of" a date far in the future archives
> every other open test episode (auto-archive's 30 days after discharge, and 6 months with no
> activity), so run the 7-day and 30-day cases before the 180-day ones, or make a fresh episode
> afterwards (report 4, exploring note 3).
>
> **Changed after verification 2 (6 Dec, round 4).** Three findings are fixed: two questionnaires
> due the same day now share one text and one email, a follow-up can't be answered once its window
> has closed, and the patient's home says follow-ups are coming before it offers to stop them.
> They're **VT-6…VT-8** at the end of the test cases — please run those, and **T-04**, **T-06** and
> **RT-6**, whose expected messages and General notes lines they change.
>
> **Corrected after test report 3 (6 Dec).** **VT-2**'s first steps asked for a button the UI
> doesn't offer before a discharge (Stop is shown only while a follow-up is waiting). Its steps now
> take the reachable route: discharge, stop, undo, discharge again.
>
> **Changed after verification 1 (6 Dec, round 3).** Five findings are fixed: a follow-up is no
> longer pre-filled from the pre-operative HQ, a discharge while the follow-ups are stopped makes
> them Opted out, the patient's home shows nothing about follow-ups on a read-only episode or with
> PROMs off, a check-in with more than one Question Set counts as started from any of them, and the
> last day to answer is now the hospital's own date. They're **VT-1…VT-5** at the end of the test
> cases — please run those, and the cases they point back to.
>
> **Changed after test report 1 (6 Dec).** Three setup problems the tester found are corrected
> here: the **Setup** now says to switch PROMs on first (the seed doesn't), **Getting an episode to
> Discharged** goes through the HQ (the status dropdown isn't offered before the review is
> complete), and **T-03** needs an earlier admission date. Two fixes to re-check, plus five
> smaller ones, are listed under **What changed since report 1** at the end of the test cases.

You're testing, in a real browser:

1. discharging an episode schedules its PROMs follow-ups, and undoing the discharge removes them;
2. the scheduled job opens each one on its due day with a text and an email, reminds once after
   7 days, and marks the window's end **Missed**;
3. the patient sees a follow-up on their home only once it's been asked for, and can answer it;
4. the patient and staff can **stop** the follow-ups, and staff can start them again;
5. cancelling, archiving or closing the account ends them;
6. auto-archive waits for the last follow-up.

Time is moved with the testers' **jobs clock**, not by waiting.

---

## Setup

In Rahul's own terminal, before you start:

```sh
docker compose up -d db && make migrate seed && make dev
```

Leave `make dev` running. Then open **http://localhost:3000**.

**Signing in as staff:** the stub login page lists the seeded users. You need:

- **Cara Clinician** — a clinician at **Hospital A1** only (does most of this);
- **Alex Author** — a super clinician for the whole of **Trust A** (archives and un-archives, and
  manages procedures);
- **Val Clinician** — a clinician at **Hospital A2** only (the refused cases);
- **Bea Author** — a super clinician of **Trust B** (the other trust);
- **Sam Superadmin** — a platform admin (the console, for the PROMs opt-ins).

**The testers' pages** (local only, no sign-in needed for the first; the second may ask you to sign
in as a platform admin):

- **http://localhost:3000/qa/messages** — every text and email the app "sent".
- **http://localhost:3000/qa/jobs** — **Run the jobs as of** a date and time (this is how you move
  time), and the local timer's clock.

**The seeded data you need:** Trust A's **Total hip replacement** and **Total knee replacement**
procedures each have a PROMs plan: EQ-5D-5L and the Oxford score **before the operation** and
again **180 days after discharge, open for 28 days**.

**Switch PROMs on first.** `make seed` leaves every trust and hospital with no settings of their
own, and PROMs are opt-in, so without this there is no PROMs card at all and every plan line is
"not used here":

1. Sign in as **Sam Superadmin** → the trust **Trust A** in the console.
2. Turn **on**: **PROMs** (`feature.proms`) for the trust, and the **EQ-5D-5L**, **Oxford Hip
   Score** and **Oxford Knee Score** opt-ins.
3. Leave everything else as it is. (T-17 and T-20 change some of these on purpose; put them back
   afterwards if you have cases left to run.)

### Getting an episode to Discharged

A follow-up is only scheduled when an episode is **discharged**, and Discharge is only offered from
**Admitted**. For each test case that needs one, do this first (as **Cara Clinician**, at Hospital
A1, unless a case says otherwise):

1. **Episodes → New episode**, pick or add a patient (give them a **mobile** `07700 900123`
   **and an email** `pat@example.test` so messages have somewhere to go), choose the procedure
   **Total hip replacement**, and create it.
2. Open the episode and press **Fill in for the patient**. Answer the HQ's Question Sets ("About
   you", "Your health"), then **Send the answers**. The **Episode status** dropdown isn't offered
   until the HQ review is complete, so this step can't be skipped; the Low-risk rule auto-triages
   the episode straight to **Ready for admission**.
3. Set the status to **Admitted**. Use an admission date **at least 7 days ago** (T-03 discharges
   7 days earlier than T-01, and a discharge date can't be before the admission date).
4. You're now ready to discharge.

Note the **discharge date** you enter: every due date in these cases is counted from it. With the
seeded plan, the follow-ups are due **discharge + 180 days** and close **discharge + 208 days**.

---

## Test cases

### T-01 Discharge schedules the follow-ups

1. Get an episode to **Admitted** (above), then set its status to **Discharged** with **today's**
   date.
2. Look at the **PROMs** card on the episode page.

**Expect:** under **After discharge**, two rows — **EQ-5D-5L** and **Oxford Hip Score** — each
reading "180 days after discharge", with a grey **Not due** badge and a line saying
"Due <the date 180 days from the discharge date>, open until <27 days later>".
The episode also has a blue **PROMs follow-up** badge beside its status, and the **General notes**
have an **Automatic** line "2 PROMs follow-ups scheduled: 180 days after discharge" (two
instruments at the same time point are one time point, said once: corrected in round 12).

### T-02 Undoing the discharge removes them

1. On the episode from T-01, press **Undo** on the status control, give a reason, and save.
2. Look at the PROMs card again.

**Expect:** the episode is **Admitted**, the **After discharge** rows are gone, the **PROMs
follow-up** badge is gone, and the General notes have an **Automatic** line "2 PROMs follow-ups
removed with the discharge".

### T-03 A changed discharge date moves them

1. Carry on from T-02. Set the status to **Discharged** again, this time with a date **7 days
   earlier** than the one you used in T-01. (This needs the admission date to be at least 7 days
   back: a discharge date before the admission date is refused.)
2. Look at the PROMs card.

**Expect:** the two follow-ups are back, and both due dates are **7 days earlier** than in T-01.

### T-04 The due day: one text, one email, and the patient is asked

1. Use the episode from T-03 (note its discharge date, call it **D**).
2. Open **/qa/jobs** and **Run the jobs as of** **D + 180 days** at 12:00.
3. Open **/qa/messages**.

**Expect:**

- **Two** new messages to the patient: **one text and one email** between the two follow-ups due
  that day (changed by verification 2 — the message can't name a questionnaire, so a second one
  would be the same message again).
- Each one asks them to answer a few short questions and has a **link to the sign-in page**
  (`/signin`).
- **Neither message names the procedure ("Total hip replacement") nor the questionnaire
  ("EQ-5D-5L", "Oxford Hip Score").**
- Each says how to stop the questionnaires.
- On the episode page's PROMs card, both follow-ups now show a blue **Due** badge and
  "Asked <that date>, open until …", and **neither says Not told**.
- The General notes have **Automatic** lines "EQ-5D-5L (180 days after discharge) opened." and
  "Oxford Hip Score (180 days after discharge) opened.", then **one** send line: "The follow-up
  message for EQ-5D-5L (180 days after discharge) and Oxford Hip Score (180 days after discharge)
  was sent by text message and email."

### T-05 The worklist and the mark

1. Go to the clinician home (**Episodes**) at Hospital A1.
2. Find the **PROMs follow-up** tab.

**Expect:** the tab exists, its count includes the T-04 episode, and opening it lists that episode.
Reload the page: the count and the list still agree.

### T-06 One reminder after 7 days, and never a second

1. **Run the jobs as of** **D + 186 days** at 12:00. Check **/qa/messages**.
2. **Run the jobs as of** **D + 187 days** at 12:00. Check **/qa/messages**.
3. **Run the jobs as of** **D + 195 days** at 12:00. Check **/qa/messages**.

**Expect:**

- Step 1: **no new messages** (6 days after the due day is too early).
- Step 2: **one** reminder text and **one** reminder email for both follow-ups together (changed by
  verification 2), worded as a reminder, again with the sign-in link and no procedure or
  questionnaire name. The PROMs card's badges change to **Reminded**, and the General notes have one
  line: "The follow-up reminder for EQ-5D-5L (180 days after discharge) and Oxford Hip Score (180
  days after discharge) was sent by text message and email.".
- Step 3: **no new messages at all** — the reminder goes once only.

### T-07 Missed when the window closes

1. **Run the jobs as of** **D + 207 days** at 12:00: check **/qa/messages** and the PROMs card.
2. **Run the jobs as of** **D + 208 days** at 12:00.

**Expect:** nothing changes at step 1. At step 2 both follow-ups show a red **Missed** badge and
"Missed: the window closed without an answer"; the General notes say the same; the **PROMs
follow-up** badge and the worklist entry are gone; no further messages are ever sent (run the jobs
again as of D + 300 days to check).

### T-08 The patient answers a follow-up (phone size, 390×844)

Use a **new** episode for this one, so the window is still open.

1. Make a second episode and discharge it today (setup above), then **run the jobs as of today +
   180 days** at 12:00.
2. Resize the browser to **390×844**.
3. Open **/qa/messages** and check the follow-up text: its link is the **sign-in page**, not a
   questionnaire link. Open it.
4. On the sign-in page, enter the patient's **mobile number** and ask for a link.
5. Go back to **/qa/messages**, open the **new sign-in link**, and enter the patient's **date of
   birth**. You land on their home.
   **If no sign-in link arrives**, this patient has never opened their invite, so they have no
   account yet and `/signin` rightly sends nothing (it must not say whether an account exists;
   test report 7, "found while exploring" 3). Sign in through the **invite link** instead, from
   the episode page's invite, and check the follow-up text's `/signin` link on its own.
6. Look at the episode's card.
7. Press **Start** on **EQ-5D-5L**, answer every question, and send it.
8. Go back to **/home**.

**Expect:**

- The card has a heading **"6 months after your operation: 2 short questionnaires"**, with
  **EQ-5D-5L** and **Oxford Hip Score** under it, each with **Start** and a line
  "Please answer by <the day before the window closes>".
- Everything fits the 390px width: no sideways scrolling, no cut-off text.
- After sending, EQ-5D-5L shows a green **Sent** badge and has no button; the Oxford Hip Score
  still has **Start**.
- On the episode page (as Cara), EQ-5D-5L shows **Completed … by the patient** with its score.

### T-09 A follow-up that isn't due yet can't be opened

1. Make a third episode and discharge it today. **Don't** run the jobs.
2. As the patient (sign in from any of their links, or **/signin** with their mobile), open
   **/home**.
**Expect:** the card shows **no** follow-up questionnaires (only Information and Files, and any
baseline), because the hospital hasn't asked for them yet. There is no link to follow, so there's
nothing to open.

*(Reaching such a questionnaire's address directly is refused by the server — "This questionnaire
isn't open yet" — but you'd need an id nothing on the page gives you, so that half is covered by an
automated test. Nothing to do here.)*

### T-10 A Missed follow-up on the patient's home

1. Use the T-07 episode (its follow-ups are Missed).
2. Sign in as that patient and open **/home** at **390×844**.

**Expect:** each follow-up is listed with a grey **Not answered** badge, the line "The time for
answering this has passed.", and **no button**.

### T-11 The patient stops the follow-ups

1. Use the episode from T-08 (one follow-up sent, one still to do).
2. As the patient at **390×844**, on the episode's card press **Stop these follow-up
   questionnaires**.
3. Read the confirmation, then press **Stop them**.
4. Reload **/home**.
5. As **Cara**, open the episode page and look at the PROMs card and General notes.
6. **Run the jobs as of** the day after and check **/qa/messages**.

**Expect:**

- The confirmation says the questionnaires will stop, that their care isn't affected, and that they
  should contact the hospital if they change their mind. **Keep them** cancels it.
- After stopping: the line "These follow-up questionnaires have been stopped. If you change your
  mind, please contact the hospital." and no Stop button. It never says the patient asked, because
  staff stop them too (test report 6).
- Staff side: the open follow-up shows a grey **Opted out** badge; the card has
  "Follow-up questionnaires stopped by the patient on <today>"; the General notes have the same.
- No new messages, ever.

### T-12 Staff stop them, with a reason, and start them again

1. Make a fourth episode, discharge it today, and **run the jobs as of today + 180 days** so both
   follow-ups are open and asked for.
2. As **Cara**, on the PROMs card press **Stop these follow-up questionnaires**.
3. Press **Stop them** with the Reason box **empty**.
4. Type a reason ("the patient asked us to stop") and press **Stop them**.
5. Press **Stop these follow-up questionnaires** again (if it's still offered).
6. Press **Start the follow-up questionnaires again**, with an empty reason, then with a reason.
7. **Run the jobs as of today + 181 days** and check **/qa/messages**.

**Expect:**

- Step 3: refused, "Say why the follow-up questionnaires are being stopped."
- Step 4: both follow-ups become **Opted out**; the card says "Follow-up questionnaires stopped by
  Cara Clinician on <today>: the patient asked us to stop"; the General notes say the same. The
  **patient's** home for that episode says "These follow-up questionnaires have been stopped…" —
  never that they asked (test report 6, round 9), whatever reason staff gave.
- Step 6: an empty reason is refused; with a reason the two follow-ups are **open again**, keeping
  their "Asked …" dates, and the General notes say "Follow-up questionnaires started again: …".
- Step 7: **no repeated** due message (they were already told), and no reminder before its day.

### T-13 Another hospital's and another trust's

1. Note the T-12 episode's URL (it's Hospital A1's).
2. Sign in as **Val Clinician** (Hospital A2 only) and paste the URL, changing the hospital id in
   it to A2's (take A2's id from Val's own Episodes page URL).
3. Sign in as **Bea Author** (Trust B) and paste the original URL.

**Expect:** both say the episode wasn't found. Neither shows the patient's name or any PROMs.

### T-14 Archiving ends the follow-ups; un-archiving doesn't bring them back

1. Make a fifth episode, discharge it today, and run the jobs as of today + 180 days.
2. Sign in as **Alex Author** and **Archive** the episode with a reason.
3. Look at the PROMs card and the General notes.
4. **Un-archive** it with a reason, and look again.
5. **Run the jobs as of today + 181 days** and check **/qa/messages**.

**Expect:**

- After archiving: both follow-ups show grey **Closed** with "Closed: the episode was archived";
  the General notes have an **Automatic** line saying so; the **PROMs follow-up** badge is gone.
- After un-archiving: they are **still Closed** — un-archiving does not reopen them.
- No new messages.

### T-15 Closing the account ends the follow-ups

1. Make a sixth episode **for a new patient** (their own mobile and email), discharge it today, and
   run the jobs as of today + 180 days.
2. Sign in as that patient, scroll to **Close your account**, and close it.
3. As **Cara**, open the episode's PROMs card and General notes.

**Expect:** both follow-ups show **Closed** with "Closed: the patient closed their account", and
the General notes say so.

### T-16 Auto-archive waits for the last follow-up

1. Make a seventh episode and discharge it today. (The hospital's auto-archive is **30 days after
   discharge** by default.)
2. **Run the jobs as of today + 40 days** at 03:00. Check the episode's status.
3. **Run the jobs as of today + 208 days** at 03:00. Check the status.
4. **Run the jobs as of today + 208 days** at 04:00. Check the status.

**Expect:**

- Step 2: still **Discharged** — 40 days is past the 30, but a follow-up is still open.
- Step 3: still **Discharged**; both follow-ups are now **Missed**, reading
  "Missed: the window closed before the patient could be asked" (nobody ran the jobs on the due
  day, so they were never asked), and **no text or email went** to the patient. Check
  **/qa/messages**.
- Step 4: **Archived**, with "Auto-archive: 30 days after discharge" in the status history.

*(Steps 3 and 4 are two runs on purpose: in one run the hospitals' auto-archives go first, so the
run that marks the last follow-up Missed looked at the episode while it was still open. In real
operation the window closes at local midnight and the auto-archive runs at 02:00, the same night.)*

### T-17 A hospital that hasn't opted in asks for nothing

1. Sign in as **Sam Superadmin** → the trust → its hospitals → **Hospital A2** and turn **off**
   the **Oxford Hip Score** opt-in for A2 (leave EQ-5D-5L on).
2. Sign in as **Val Clinician** at **Hospital A2**, make an episode there on **Total hip
   replacement**, take it to **Admitted** and **Discharge** it today.
3. Look at its PROMs card.

**Expect:** only **EQ-5D-5L** is listed under After discharge; the Oxford Hip Score isn't
scheduled at all, and the card's "Not used at Hospital A2…" line names it.

### T-18 "Not told": a patient with no mobile and no email

1. As **Cara**, make an episode for a **new patient with no mobile and no email**, take it to
   **Admitted** and **Discharge** it today.
2. **Run the jobs as of today + 180 days**.
3. Look at the PROMs card, the General notes and the **PROMs follow-up** worklist.
4. Check **/qa/messages**.

**Expect:** each follow-up shows a **Not told** badge; the General notes say
"… opened. The follow-up message wasn't sent. The patient has no mobile or email."; the episode is
**on the PROMs follow-up worklist**; and **no** message was sent.

### T-19 Reload, deep links and the back button

1. On an episode with follow-ups, reload the episode page: the PROMs card comes back the same.
2. Copy the episode page's URL into a new tab: it opens the same episode with the same card.
3. From the patient's home, open a follow-up, then press the browser's **back** button: you're back
   on the home, with the questionnaire still listed.
4. On the clinician home, pick the **PROMs follow-up** tab, open an episode, then press **back**:
   the list comes back **with that tab still chosen**.

### T-20 PROMs switched off

1. As **Sam Superadmin**, turn **PROMs off** for the whole of **Trust A** (and make sure Hospital
   A1 has no override).
2. As **Cara**, open an episode that has follow-ups.
3. Go to the clinician home.
4. Turn PROMs back on afterwards.

**Expect:** no **PROMs** card on the episode page, and **no PROMs follow-up tab** on the home.
Nothing crashes, and no red error.

---

## Regression (earlier sessions)

### R-1 The baseline, asked with the HQ (S57)

Make a fresh episode on **Total hip replacement** and open the patient's link: the HQ ends with
"A few more questions" holding EQ-5D-5L and the Oxford Hip Score, and one **Send** sends them with
the HQ. The episode's PROMs card shows both as **Completed** with their scores.

### R-2 The HQ's own reminders still work (S16)

On an episode whose invite has gone but whose HQ isn't sent, **run the jobs as of 2 days later**:
the day-2 reminder appears in **/qa/messages**, and the episode page's General notes say so.

### R-3 Discharge, undo and the status history (S20)

On any episode: Admit with a date, Discharge with a date, then Undo. The dates come and go with the
moves, and the **status history** lists each change with who, when and why.

### R-4 Auto-archive with no PROMs (S22)

Make an episode on **no procedure** (so it has no PROMs plan), discharge it today, and run the jobs
as of today + 31 days: it is **Archived** in that one run.

### R-5 The file-shared message (S51)

Share a file with a patient on an open episode: **/qa/messages** gets one "a document has been
shared with you" text and email. (This checks the shared message code the follow-ups now use.)

### R-6 Observations and assessments (S46, S47)

Open any episode's **Observations** and **Assessments** cards, add a reading and an assessment:
both still work and nothing about PROMs appears in them.

---

## What changed since report 1 (re-check these)

Round 2. The two failures and five of the "found while exploring" notes are fixed. Please re-run
**T-01, T-02, T-03, T-16, T-20** in full, plus these:

- **RT-1 (was F-1).** As T-16 step 3: discharge an episode today, run the jobs **as of today + 40
  days**, then **as of today + 208 days**. The follow-ups are now **Missed** —
  "Missed: the window closed before the patient could be asked" — and **nothing is sent** to the
  patient. (A follow-up is no longer opened when less than a day of its window is left, so the
  patient is never asked for something that shuts before they can answer. A run on the **due day**
  still opens it as before: T-04.)
- **RT-2 (was F-2).** Each **After discharge** row's first line reads "180 days after discharge"
  with **no "(open for 0 days)"**; the window is only on the second line ("open until …").
- **RT-3 (was note 1).** After **Discharge** and after **Undo**, the PROMs card shows the new rows
  **without a page reload**. After **Stop these follow-up questionnaires** / **Start them again**
  on the episode page, the two new **General notes** lines appear without a reload too.
- **RT-4 (was note 2).** With PROMs switched off for the whole of Trust A (T-20), the episode has
  **no blue PROMs follow-up badge** either.
- **RT-5 (was note 3).** **Stop these follow-up questionnaires** is offered only while something is
  still waiting: it is **gone** on an episode whose follow-ups are all Missed, Opted out or Closed
  (staff card **and** the patient's home). Once stopped, the patient's home still says "These
  follow-up questionnaires have been stopped…", and staff still see **Start the follow-up
  questionnaires again**.
- **RT-6 (was note 4).** The reminder's General notes line names every questionnaire it covers
  ("The follow-up reminder for EQ-5D-5L (180 days after discharge) and Oxford Hip Score (180 days
  after discharge) was sent by text message and email."; reworded by verification 2, which made the
  reminder one message for them all), and the patient closing their account writes **one** line per
  episode
  ("2 PROMs follow-ups closed: the patient closed their account"), not the same line twice.
- **RT-7 (was note 5).** After a run that opens, reminds, misses or closes follow-ups,
  **/qa/jobs** says so: "…, 2 PROMs follow-ups asked for, 1 missed." A run with no PROMs work
  reads as before.

Notes 6–9 of report 1 needed no change (note 7, a staff-filled HQ leaving the patient with no
account, is recorded for the plan; note 8's two refusal wordings both leak nothing).

---

## What changed since verification 1 (round 3: please run these)

Five findings from the verification. Re-run **T-11, T-12, T-20** in full, plus these.

### VT-1 A follow-up asks its questions again, empty (finding 1)

A trust's **recovery check-in** is built in the HQ editor from the same starter library as an HQ,
so its questions can carry the same keys. It must still open **empty**: it measures how the patient
is **now**, not what they said before the operation.

1. Sign in as **Alex Author**. **Questionnaires → New questionnaire**, name it "Key test HQ". Add a
   Question Set, and in it add a question **from the starter library** (any of them — note which).
   Publish it.
2. **Questionnaires → New check-in**, name it "Key test check-in". Give it **two** Question Sets:
   in the first, add **the same starter-library question** as step 1; in the second, add one more
   question of your own (a Yes/No will do). Publish it.
   *(If the starter library isn't offered for a check-in, type a question with exactly the same
   wording and type as step 1's instead — pre-fill matches by key first and then by exact
   wording.)*
3. **Procedures** → add a procedure "Key test knee" with a **PROMs plan** of one line: the
   questionnaire **Key test check-in**, **After discharge**, **7** days, window **3** days.
4. As **Cara Clinician**, make a new episode at Hospital A1 on **Key test HQ** with the procedure
   **Key test knee**. Use **Fill in for the patient** to answer the library question, then **Send**.
   Complete the review and move the episode to **Admitted**, then **Discharged** with today's date
   (see **Getting an episode to Discharged**).
5. On **/qa/jobs**, run the jobs **as of today + 7 days**.
6. Open the episode's PROMs card and press **Fill in for the patient** on the follow-up.
   **Expected:** the check-in opens with **nothing filled in** — no answer carried over from the
   HQ, and **no "Please check these answers" card**. The question you answered in the HQ is empty.
7. Sign in as the patient (their link on /qa/messages) and open the same follow-up from their home.
   **Expected:** the same — it opens empty.

### VT-2 Discharging an episode whose follow-ups are stopped (finding 2)

> **Corrected after test report 3.** **Stop the follow-up questionnaires** is offered only while a
> follow-up is waiting (RT-5), so it isn't on the card before the discharge. Reach the same state
> through a discharge, a stop and an undo, as steps 1–4 now say.

1. As **Cara**, take an episode on the quick procedure to **Discharged** with today's date, so its
   follow-ups are made (**Not due**).
2. On the PROMs card press **Stop the follow-up questionnaires**, with a reason.
   **Expected:** the rows become **Opted out**.
3. **Undo** the discharge (the status history's Undo), so the episode is back to **Admitted**.
   **Expected:** the opted-out rows survive (nothing open was removed), and **no** "PROMs follow-ups
   removed" note is written.
4. Move the episode to **Discharged** again, with today's date.
   **Expected:** the PROMs card still lists the follow-ups as **Opted out**, not Not due; the
   episode has **no blue PROMs follow-up badge**; it is **not** on the PROMs follow-up worklist; and
   **no** second "PROMs follow-ups scheduled" note is written (the note counts only the rows it
   really wrote).
5. On **/qa/jobs** run the jobs **as of today + 7 days**.
   **Expected:** nothing is sent to the patient (check /qa/messages), and the follow-ups stay
   **Opted out**.
6. Press **Start the follow-up questionnaires again**, with a reason.
   **Expected:** they are **Not due** again, the badge and the worklist are back, and a run as of
   today + 7 days then asks the patient as usual (a text and an email).

### VT-3 The patient's home shows nothing about follow-ups when it shouldn't (finding 3)

1. Take an episode to **Discharged**, then let the **patient** press **Stop these follow-up
   questionnaires** on their home (as T-11).
   **Expected:** their card says "These follow-up questionnaires have been stopped…".
2. As **Ada Admin**, switch **PROMs** off for the whole of Trust A (Settings, as T-20). Reload the
   patient's home.
   **Expected:** the card shows **nothing at all** about PROMs or follow-ups — not even the
   "These follow-up questionnaires have been stopped…" line.
3. Switch PROMs back on. As **Alex Author**, **archive** the episode. Reload the patient's home.
   **Expected:** again nothing about follow-ups on that card (the episode is read-only).

### VT-4 A check-in started from its second Question Set (finding 4)

Uses VT-1's two-part check-in.

1. With VT-1's follow-up open and due, as the patient **skip the first Question Set** and answer a
   question in the **second** one. Save or move on so the answer is stored, then go back to the
   home.
   **Expected:** the follow-up's button says **Continue**, not Start.
2. As **Cara**, open the episode's PROMs card.
   **Expected:** the follow-up's badge says **Started**, not Due.

### VT-5 The last day to answer (finding 5)

1. Discharge an episode on the quick procedure today (7 days, a 3-day window) and run the jobs as
   of today + 7 days.
   **Expected:** the PROMs card's second line ends "open until **today + 9 days**" (the day before
   the window closes), and the patient's home says "Please answer by **today + 9 days**." Both say
   the **same** date, in the deployment's date style.

---

## What changed since verification 2 (round 4: please run these)

Three findings are fixed. **VT-6…VT-8** cover them.

### VT-6 Two questionnaires due the same day send one text and one email (finding 1)

Before, the patient got two identical texts and two identical emails when two instruments shared a
time point — which the seeded hip and knee plan always does.

1. Sign in as **Cara Clinician** at Hospital A1 and get an episode on **Quick hip** (two
   instruments, 7 days, a 3-day window) to **Discharged** today — see *Getting an episode to
   Discharged* in the Setup.
2. Note how many messages are on **http://localhost:3000/qa/messages** for this patient.
3. Open **/qa/jobs** and **Run as of** today + 7 days.
   **Expected:** exactly **one new text and one new email** (not two of each). The text asks the
   patient to answer "a few short questions" and names no instrument and no procedure.
4. Open the episode's **PROMs** card.
   **Expected:** **both** follow-ups are open and neither says **Not told** — the one message counts
   for both.
5. Read the **General notes**.
   **Expected:** one line per questionnaire ("EQ-5D-5L (7 days after discharge) opened.", "Oxford
   Hip Score (7 days after discharge) opened.") and then **one** send line naming both ("The
   follow-up message for EQ-5D-5L (7 days after discharge) and Oxford Hip Score (7 days after
   discharge) was sent by text message and email."). There must be no second send line.
6. For the reminder: use a procedure whose window is longer than 7 days (add one on **Procedures**
   with both instruments at 30 days, window 28), discharge an episode on it, run the jobs as of
   today + 30 days, then as of today + 37 days.
   **Expected:** one new text and one new email on each of those two days, and a single "The
   follow-up reminder for … and … was sent…" line.

### VT-7 A follow-up can't be answered once its window has closed (finding 2)

1. Discharge an episode on **Quick hip** today and run the jobs as of today + 7 days, so the
   follow-ups open.
2. Sign in as the patient (the invite or sign-in link) and open one follow-up from their home, to
   see it works. Go back to the home.
3. In **/qa/jobs**, move the clock on: **Run as of** today + 11 days (past the 3-day window).
   **Expected:** the follow-ups are now **Not answered** on the patient's home, and opening one is
   refused with "The time for answering this questionnaire has passed."
4. **The gap case** (this is the fix): repeat steps 1–2, then, **without running the jobs**, wait
   for the window to pass in the hospital's own time. Locally that needs the clock, so instead ask
   Rahul to run one SQL line, or skip this step and mark it **Blocked** — an automated test covers
   it (`TestFollowupCantBeAnsweredAfterItsWindowCloses`): the point is that a follow-up whose window
   has closed is refused **even before** the job marks it Not answered.

### VT-8 The patient's home says follow-ups are coming before offering to stop them (finding 3)

1. Discharge an episode on **Quick hip** today. Do **not** run the jobs.
2. Sign in as the patient and look at that episode's card on their home, at phone size
   (390×844).
   **Expected:** a short line such as "We'll ask you some short questions about how you are after
   your operation. We'll let you know when each one is ready." **above** the **Stop these follow-up
   questionnaires** button — the button is never on its own with no heading and no rows.
3. Run the jobs as of today + 7 days and reload the home.
   **Expected:** the "coming" line is gone, replaced by the group heading ("1 week after your
   operation: 2 short questionnaires") and the two rows. The Stop button is still there.

### VT-9 The patient's follow-up heading counts every questionnaire listed (report 4, exploring 1)

1. Get an episode on a procedure whose plan has **two** instruments at the same time point (the
   seed's **Total hip replacement**, or round 4's **MTS58R4 Quick hip**) to **Discharged**, and run
   the jobs as of the due day so both follow-ups open.
2. Sign in as the patient, at phone size (390×844), and answer **one** of the two, sending it.
3. Back on the home, read the heading above the two rows.
   **Expected:** it counts **both** rows — "1 week after your operation: **2** short
   questionnaires" (or "6 months…" for the seed's plan) — with the answered one showing **Sent**
   and the other still offering **Start**. It must never say "1 short questionnaire" over two rows.

### VT-10 The PROMs card says how the baseline is asked only when there is one (report 4, exploring 2)

1. As Cara Clinician, open an episode on a procedure whose plan has **follow-ups but no baseline**
   (round 4's **MTS58R4 Quick hip** and **MTS58R4 Slow hip** are both like this; otherwise make a
   procedure with one after-discharge line only).
   **Expected:** the **PROMs** card goes straight from its title to **After discharge** (or to the
   "After discharge: …" plan line) — **no** "Before the operation, asked with the HQ as its last
   sections." heading with nothing under it.
2. Open an episode on **Total hip replacement** (a plan with baselines).
   **Expected:** the sentence is back, above the baseline rows, exactly as before.

### VT-11 A change of procedure after discharge remakes the follow-ups (verification 3, finding 1)

1. As Cara Clinician, get an episode to **Discharged** on **Quick hip** (a plan with follow-ups),
   discharge date **today**. Check the **PROMs** card: an **After discharge** group with its
   follow-ups, and a **PROMs follow-up** badge beside DISCHARGED.
2. Run the jobs as of **today + 7 days** so the follow-ups open and the patient is asked (check
   `/qa/messages` for the one text and one email).
3. Still on the episode page, press **Edit procedure and dates** and change the procedure to
   another one with a **different** PROMs plan (make one in **Procedures** if you need to: one
   after-discharge line, a different instrument, say 14 days open for 5). Save.
   **Expected:** the PROMs card's **After discharge** group now shows the **new** procedure's
   follow-up (Not due, with its own date), and the old procedure's are gone. **General notes** has
   a line saying both — something like "2 PROMs follow-ups removed with the change of procedure.
   PROMs follow-up scheduled: 14 days after discharge". The **PROMs follow-up** badge is still
   there. Nothing is texted or emailed by the change (check `/qa/messages`).
4. Repeat steps 1–2, then, before changing the procedure, sign in as the patient and **start**
   answering one follow-up (type an answer and let it save), then change the procedure as in step 3.
   **Expected:** the started follow-up is **still listed** with its state (Started), beside the new
   procedure's. Nothing the patient typed is lost.
5. Repeat step 1, then change the procedure to one with **no** PROMs plan (or clear the procedure).
   **Expected:** the follow-ups are gone, the **PROMs follow-up** badge has gone with them, and
   General notes says they were removed with the change of procedure.
6. Make an episode on **Quick hip** and change its procedure **before** discharging it.
   **Expected:** no follow-ups and no General notes line about them — they're made at discharge.
   Discharge it: the **new** procedure's follow-ups appear.

### VT-12 The follow-up message goes at 09:00 at the hospital (verification 3, finding 2)

1. Get an episode to **Discharged** on **Quick hip**, discharge date **today**.
2. On the episode's **PROMs** card, read the follow-up's dates line.
   **Expected:** "Due <date>, open until <date>" — the due **date** is the discharge date + 7 days,
   unchanged by this fix.
3. In **/qa/jobs**, **Run as of** takes a date **and a time, in your own time zone**. The hospital
   is in **Europe/London** (the deployment's zone), so work out two moments on the due day: one
   **before** 09:00 London and one **after** it. If your computer is on London time, use **02:00**
   and **10:00**; if it's on IST (+5:30), 09:00 London is 14:30, so use **10:00** and **15:00**.
   Run as of the **earlier** one first.
   **Expected:** **nothing is sent** (no new rows on `/qa/messages` for that patient) and the
   follow-up still says **Not due** on the episode and nothing on the patient's home. This is the
   fix: the overnight run no longer texts a patient in the middle of their night.
4. **Run as of** the **later** moment on the same day.
   **Expected:** now both follow-ups open, one text and one email go, and the panel says **Due**
   (or Not told if the patient has no contacts).
5. If you can't set a time, mark this **Blocked**: automated unit cases cover it (`TestDates` and
   `TestDecide`'s "earlier on the due day, nothing: the message waits for the hour").

### VT-13 A cancelled episode's follow-ups stay closed (verification 3, finding 3)

1. Get an episode to **Discharged** on **Quick hip**, then on the **PROMs** card press **Stop the
   follow-up questionnaires** with a reason.
2. **Undo** the discharge (the episode goes back to Admitted), then **Cancel** the episode with a
   reason.
   **Expected:** the episode is **Cancelled**; its PROMs card shows no **Start the follow-up
   questionnaires** button (a cancelled episode is read-only), and no **PROMs follow-up** badge.
3. Reload the page and try the back button to reach the stopped/started control.
   **Expected:** there is no way to stop or start the follow-ups on a cancelled episode. If you
   can reach a button, pressing it must be refused with "This episode is cancelled, so it can't be
   changed."

### VT-14 An answered follow-up doesn't say "open until" (verification 3, browser check)

1. Get an episode to **Discharged** on **Quick hip** and run the jobs as of the due day.
2. Sign in as the patient and **send** one follow-up. Go back to the episode page as Cara.
   **Expected:** the answered row says **Completed <date> by the patient** with its dates line
   ending at "Asked <date>" (and "reminded <date>" if one went) — **no** "open until <date>", which
   read as if the hospital were still waiting. The row still waiting keeps its "open until <date>".

## What changed since verification 4 (round 8: please run these)

Three findings are fixed. **VT-15…VT-17** cover them.

**The quick procedures these cases use.** `make seed` only gives Trust A the 180-day hip and knee
plans, so as **Alex Author** on **Procedures** add two of your own (a 7-day plan runs through in one
sitting, and avoids the "run as of a far date archives everything" trap):

- **Quick hip** — PROMs plan: **EQ-5D-5L** and **Oxford Hip Score**, both *After discharge*,
  **7** days, window **3**. No baseline.
- **Quick hip baseline** — the same two after-discharge lines, **plus EQ-5D-5L** *Before the
  operation*, left as **With the HQ**.

### VT-15 An instrument switched off for one day doesn't lose the whole window (finding 1)

This is the worst of the three. A follow-up the hospital may not ask for **right now** waits
instead of being Missed, so it must be looked at again **the next morning**, not only when its
window ends.

1. As **Cara Clinician**, make an episode at **Hospital A1** on **Quick hip**, take it to
   **Admitted** and **Discharge** it **today**.
2. As **Sam Superadmin** → the trust → turn the **EQ-5D-5L** and **Oxford Hip Score** opt-ins
   **off** for the whole of Trust A (make sure Hospital A1 has no override of its own).
3. In **/qa/jobs**, **Run as of** today + 7 days (the due day).
   **Expected:** nothing is sent (**/qa/messages** has no new follow-up text or email), and on the
   episode's PROMs card both follow-ups are still waiting — **not** Missed, **not** closed.
4. As **Sam Superadmin**, turn both opt-ins **back on**.
5. In **/qa/jobs**, **Run as of** today + 8 days (one day later, with two days of the window left).
   **Expected:** both follow-ups now **open**: one new text and one new email on
   **/qa/messages**, the General notes say each one "opened" and that the message was sent, and the
   patient's home lists them with **Start** and "Please answer by …". The patient can answer them.
   They must **not** sit untouched until the window closes and then read "Not answered".
6. Leave the opt-ins **on** when you've finished.

### VT-16 The patient's home never names a follow-up they were never asked for (finding 2)

1. Make a second episode at **Hospital A1** on **Quick hip**, take it to **Admitted** and
   **Discharge** it **today**. Do **not** run the jobs — so the follow-ups exist but nobody has
   been asked for them yet. On the PROMs card press **Stop these follow-up questionnaires**, give a
   reason ("the patient asked us"), and confirm with **Stop them**.
2. Sign in as that patient and open their home at phone size (**390×844**).
   **Expected:** that episode's card says **nothing at all** about the follow-ups — no rows, no
   "The time for answering this has passed.", no "These questionnaires have been stopped." about
   a questionnaire nobody ever showed them. (The card may still say the follow-ups are stopped, and
   offer nothing to stop.)
3. Make a third episode on **Quick hip**, discharge it **today**, and in **/qa/jobs** **Run as of**
   today + **9** days — that is, inside the window but with **less than a day** left, so the job
   never asks for them. On the PROMs card the two follow-ups read **Not answered** with "the window
   closed before the patient could be asked".
4. Reload the patient's home at 390×844.
   **Expected:** again **nothing** about those follow-ups on that episode's card: a questionnaire
   they were never shown is never named, in any state. Only the baselines, and only once their HQ
   is sent.
5. For comparison, on an episode whose follow-ups **were** opened and then missed (T-10), the home
   still says "Not answered — The time for answering this has passed." That is correct: they were
   asked for it.

### VT-17 The questionnaires answered before the operation aren't read as the ones still coming (finding 3)

1. Get an episode to **Discharged** on **Quick hip baseline**, with the patient's **HQ sent** so
   the baseline is answered too (the baseline is asked as the HQ's last section, so sending the HQ
   sends it). Do **not** run the jobs.
2. Sign in as the patient and read that episode's card at phone size (**390×844**).
   **Expected:** three separate things, in this order:
   - the heading **"Questions you answered before your operation"** with the answered baseline rows
     (**Sent**) under it;
   - the heading **"After your operation"**;
   - under it, "We'll ask you some short questions about how you are after your operation. We'll
     let you know when each one is ready.", then **Stop these follow-up questionnaires**.
   The answered rows must **not** share a heading with the coming line.
3. For the other half: make a procedure like **Quick hip baseline** but with the baseline set to
   **Separately**, discharge an episode on it, and look at the home. The baseline is then still
   **unanswered**, and the first heading reads "One more short questionnaire" (or "2 more short
   questionnaires"), as before — the new wording is only for baselines already sent.
4. Run the jobs as of the due day and reload.
   **Expected:** the coming line and its "After your operation" heading are gone, replaced by the
   follow-up group heading and rows; the baselines keep their own heading above them.

---

## What changed since verification 5 (round 10: please run these)

One finding is fixed: **a follow-up form nobody was ever asked for now belongs to the discharge
that dated it, not to its status.** Stopping the follow-ups leaves them *Opted out*, and until now
an undo of the discharge couldn't remove them and a corrected discharge date couldn't move them.
**VT-18** covers both halves. It uses **Quick hip** from the VT-15 note above.

### VT-18 Stopped follow-ups don't outlive the discharge they were counted from (finding 1)

**(a) An undo takes the stopped ones with it.**

1. As **Cara Clinician**, make an episode at **Hospital A1** on **Quick hip**, take it to
   **Admitted** and **Discharge** it **today**. Do **not** run the jobs.
2. On the PROMs card press **Stop these follow-up questionnaires**, reason "the patient asked us",
   and confirm. The two follow-ups now read **Opted out**.
3. Press **Undo** on the status and go back to **Admitted** ("the discharge was recorded in
   error").
   **Expected:** the PROMs card's **After discharge** section is **empty** — no rows at all, and
   no due dates. The General notes say "2 PROMs follow-ups removed with the discharge".
4. Press **Start the follow-up questionnaires again** ("the patient changed their mind").
   **Expected:** still **nothing** under After discharge. The badge says **ADMITTED** and there is
   no discharge date, so there is nothing to count 7 days from. Before this fix two rows came back,
   dated from a discharge the record no longer has.

**(b) Correcting the discharge date while they're stopped re-dates them.**

1. Make another episode at **Hospital A1** on **Quick hip**, **Admitted**, and **Discharge** it
   with a date **three days ago** (the wrong date). Do **not** run the jobs.
2. **Stop these follow-up questionnaires**, reason "the patient asked us". Both read **Opted out**,
   due 7 days after that wrong date.
3. **Undo** back to Admitted ("the date was wrong"), then **Discharge** again with **today's**
   date.
   **Expected:** the two follow-ups are back, still **Opted out** (nothing may be asked for while
   they're stopped), but now due **today + 7 days**, open until today + 10 — the corrected date's
   time point. The General notes line for the discharge says the follow-ups were **made but
   stopped**, naming 7 days.
4. Press **Start the follow-up questionnaires again** ("the patient changed their mind").
   **Expected:** both are **open** and still dated from **today**, and the card says Not due.
   Before this fix they stayed dated from three days ago and a resume brought back nothing at all,
   so the episode would never have been asked anything.

**(c) Nothing the patient has answered is touched.** Re-run **T-01** and **T-08** (discharge, run
the jobs, the patient answers one follow-up), then **Undo** the discharge and **Discharge** again
on another date.
**Expected:** the answered follow-up keeps its own due and closing dates, its answer and its
"Asked …" line, through both the undo and the re-discharge. The **unanswered** one goes with the
undo, so each note counts only what it really wrote: the undo's is singular ("PROMs follow-up
removed with the discharge"), and the re-discharge makes that one again from the new date
("PROMs follow-up scheduled: 7 days after discharge" — singular, never naming the answered one).
No note may claim more rows than were written (corrected after test report 7, which read this as
"nothing was scheduled": the re-discharge does have one row to make).

### VT-19 The home goes on saying follow-ups are coming until one is the patient's to answer

From test report 7's "found while exploring" 2. A follow-up is listed only once the hospital has
asked for it, so a card can hold an answered follow-up while the next one, scheduled but not due,
is invisible to the patient.

1. Re-use **VT-18(c)**'s episode: one follow-up **sent** by the patient, and a second scheduled by
   the re-discharge but **not yet due** (don't run the jobs past its due day).
2. Sign in as that patient and open **/home**, at **390×844**.
   **Expected:** the card lists the sent one under its own heading, and **below it** the heading
   **"After your operation"** with "We'll ask you some short questions about how you are after your
   operation. We'll let you know when each one is ready." Before this fix the card said nothing
   about the one still coming.
3. **Run the jobs** as of its due day, then reload **/home**.
   **Expected:** the new follow-up is now listed with **Start** and "Please answer by …", and the
   "After your operation" line is **gone** — there's something to answer, so nothing to promise.
4. As **Cara**, stop the follow-ups; reload the patient's home.
   **Expected:** no coming line (nothing is waiting), only the stopped line.

---

## What changed since verification 6 (round 12: please run these)

Four fixes. **VT-20** is the one that matters: a change of procedure used to throw away a follow-up
the patient had already been asked for and ask them again. The other three are a wording
correction (**T-01** above, already updated), an empty list where PROMs are off (**VT-21**) and a
button that is no longer offered once a window has closed (**VT-22**).

### VT-20 A change of procedure doesn't re-ask a follow-up the patient was already asked for (finding 1)

You need a second procedure whose plan asks **the same instrument at the same time point**. As
**Alex Author** on **Procedures**, add **Same-point hip**: PROMs plan with one line, **EQ-5D-5L**,
**After discharge**, **7** days, window **3** (and nothing else).

1. As **Cara Clinician**, make an episode at **Hospital A1** on **Quick hip** (the VT-15 note has
   it: EQ-5D-5L and the Oxford Hip Score, both 7 days after discharge, window 3), take it to
   **Admitted** and **Discharge** it **today**.
2. On **/qa/jobs**, run the jobs **as of today + 7 days, 10:00**. On the episode's PROMs card both
   follow-ups now read **Due**, "Asked <today + 7 days>, open until <today + 10 days>". On
   **/qa/messages** note how many messages the patient has (one text and one email for the
   follow-ups).
3. Press **Edit procedure and dates** and change the procedure to **Same-point hip**. Save.
   **Expected:** the **EQ-5D-5L** row is **unchanged** — still **Due**, still "Asked <today + 7
   days>, open until <today + 10 days>" — and the **Oxford Hip Score** row is gone (the new plan
   doesn't ask for it). The General notes say "**PROMs follow-up removed with the change of
   procedure**" (singular) and **nothing about scheduling anything**. Before this fix the EQ-5D-5L
   row was replaced by a brand-new **Not due** one and everything the patient had been told was
   forgotten.
4. Run the jobs again **as of the same moment** (today + 7 days, 11:00) and open **/qa/messages**.
   **Expected:** **no new text and no new email**. The patient must not be asked a second time for
   the same questionnaire.
5. Sign in as the patient and open **/home**.
   **Expected:** the EQ-5D-5L follow-up is still there with **Start** (or **Continue**) and the
   same "Please answer by …" day it had before the change.
6. Now change the procedure again, to **Knee 14d** (the VT-11 note's, Oxford Knee Score at 14
   days), and look at the card.
   **Expected:** the asked-for EQ-5D-5L row **goes** this time (the new plan doesn't ask for it)
   and the Oxford Knee Score is scheduled: "PROMs follow-up removed with the change of procedure.
   PROMs follow-up scheduled: 14 days after discharge". A line the new plan doesn't ask for still
   goes, asked for or not.

### VT-21 With PROMs off, the PROMs follow-up list is empty, not just hidden (finding 3)

1. Put an episode on the **PROMs follow-up** worklist: as **Cara**, make one at **Hospital A1** on
   **Quick hip**, Admitted, **Discharge** it **today**, then on **/qa/jobs** run the jobs **as of
   today + 7 days** so the patient has been asked. On the clinician home, open the **PROMs
   follow-up** tab (the episode is on it) and copy the full URL from the address bar (it ends
   `?worklist=proms_followup`).
2. As **Sam Superadmin** in the console, switch **PROMs** (`feature.proms`) **off** for Trust A.
3. Back as **Cara**, open the clinician home.
   **Expected:** no **PROMs follow-up** tab.
4. Paste the URL you copied and open it.
   **Expected:** the list is **empty** ("No episodes", not an error). Before this fix the episodes
   were still listed to anyone who typed the URL, while the episode page's badge was already gone.
5. Switch PROMs **back on** for Trust A and reload.
   **Expected:** the tab and its episodes are back.

### VT-22 No "Fill in for the patient" once the window has closed (finding 4)

The window's end is read against **your browser's own clock**, not /qa/jobs' timer, so this case
uses a **past discharge date** rather than moving the clock.

> **This setup races the local jobs timer (test report 8).** The timer runs every 60 seconds as of
> **real** time, so the moment you discharge an episode dated 11 days ago, its two follow-ups can
> be marked "Missed: the window closed before the patient could be asked" before you get to step 2.
> What works: get the episode to **Admitted**, fill in the discharge form (date 11 days ago) **and**
> the /qa/jobs form (4 days ago, past 09:00 at the hospital) **without submitting either**, then
> submit the discharge and press **Run jobs** straight after. Real time never runs backwards, so
> this is a harness problem, not a product fault.

1. As **Cara Clinician**, make an episode at **Hospital A1** on **Quick hip** (7 days, window 3).
   Take it to **Admitted**, then **Discharge** it with a date **11 days ago**.
   The two follow-ups are due 4 days ago and their windows closed yesterday.
2. On **/qa/jobs**, set **Run as of** to a moment **4 days ago, past 09:00 at the hospital** (on an
   IST machine, 21:00 local) and run the jobs (a past moment is allowed). Reload the episode page.
   **Expected:** both follow-ups read **Due** or **Reminded** ("Asked …"), because that is when
   the patient was asked — and **"Fill in for the patient" is not offered** on either, because
   their windows have since closed and the server refuses a late answer. Before this fix the
   button was there and pressing it ended in an error. (The rows aren't Missed yet: nothing has
   run since the window closed.)
3. On the patient's own **/home**, check the same follow-up.
   **Expected:** no **Start** or **Continue** for it either — "The time for answering this has
   passed." or nothing about it at all.
4. Now run the jobs **as of now** and reload the episode page.
   **Expected:** both read **Missed**, and still no button.

---

## Out of scope — please don't report these

- **Change from baseline, the review task for a large drop, and the per-procedure report** — that's
  S59.
- **A PROMs block in a document** — S59.
- **Follow-ups for an episode that was never discharged**, a patient-chosen contact time, and
  postal PROMs — not in this session.
- **Real texts and emails.** Everything is captured on `/qa/messages`; nothing is sent.
- The wording of the questionnaires themselves (EQ-5D-5L, the Oxford scores): it's locked and
  checked word for word by a test.
- The exact minutes shown in "About N minutes" estimates.
- Anything about AWS or QA: this session is local only.
