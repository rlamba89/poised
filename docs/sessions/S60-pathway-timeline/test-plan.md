# S60 manual test plan: the care-pathway timeline

**Changed after test report 2 (15 Dec):** T-01's check-in note (`make seed` leaves earlier rounds'
check-ins in place, so "there are none published yet" only holds on a freshly seeded database).

**Changed after test report 1 (15 Dec):** T-03 now checks the message's wording and the patient's own
way of stopping it (F2, F3); T-06 checks the discharge's General notes line and that it leaves an
earlier questionnaire alone (F4, F5); T-09's stale case expects the pathway's own words (F6); R-06
says how to work the **Team** menu, which is a native dropdown (F12); and the **Out of scope** list
says which of report 1's findings are expected behaviour. The patient's button is now **"Stop these
questionnaires"** everywhere, and so is staff's on the Pathway card.

**What was built:** [brief.md](brief.md), [answers.md](answers.md), [build-notes.md](build-notes.md).

**In one line:** a trust now builds **care pathways** — a library of timed steps — on their own page,
and each procedure points at one in place of S57's PROMs plan. A step counts from **listing, the POA
date, the operation or discharge**, before or after (“14 days before the operation”), and is one of
three kinds: a **questionnaire**, **information** (a video or leaflet that appears on the patient's
home on its day, quietly) or a **task** for one of the hospital's teams. A new episode copies the
steps; a step whose date isn't known yet **waits**, and when a date moves the steps that aren't done
move with it.

**What the patient sees:** nothing new except that a video or leaflet from an information step
appears on their home **on its day and not before**, with no text and no email (answers 4). Their
**Stop these questionnaires** stops the questionnaires only — before the operation as well as after
discharge — while information still appears and the hospital's tasks still come (answers 5).

---

## Setup

In Rahul's own terminal, before you start:

```sh
docker compose up -d db && make migrate seed && make dev
```

Leave `make dev` running. Then open **http://localhost:3000**.

**Signing in as staff:** the stub login page lists the seeded users. You need:

- **Alex Author** — a super clinician for the whole of **Trust A** (the Care pathways page, procedures);
- **Ada Admin** — an admin of the whole of **Trust A** (she may change pathways too);
- **Cara Clinician** — a clinician at **Hospital A1** only (episodes, and the refused cases);
- **Sue Super** — a super clinician at **Hospital A1 only** (a refused case);
- **Val Clinician** — a clinician at **Hospital A2** only;
- **Bea Author** — a super clinician of **Trust B** (the other trust);
- **Sam Superadmin** — a platform admin (the console, for the PROMs opt-ins).

**The testers' pages** (local only):

- **http://localhost:3000/qa/messages** — every text and email the app "sent".
- **http://localhost:3000/qa/jobs** — **Run the jobs as of** a date and time: this is how you move
  time. It is what opens a questionnaire on its due day and makes a task step's task.

### Step 1: switch PROMs on (do this first)

`make seed` leaves every trust and hospital with no settings of their own, and PROMs are opt-in, so
without this a questionnaire step makes no form at all.

1. Sign in as **Sam Superadmin** → the trust **Trust A** in the console.
2. Turn **on**, for the **trust** (so both hospitals follow): **PROMs** (`feature.proms`), and the
   **EQ-5D-5L**, **Oxford Hip Score** and **Oxford Knee Score** opt-ins.
3. Leave everything else as it is.

### Step 2: what the seed gives you

- **Care pathways** (Alex → **Care pathways** in the top bar): **Total hip replacement** and **Total
  knee replacement**, each with 4 questionnaire steps (EQ-5D-5L and the Oxford score **with the HQ**,
  and both **180 days after discharge**).
- **Procedures** (Alex → **Procedures**): *Total hip replacement* follows the pathway of the same
  name, *Total knee replacement* the other; the rest have none.
- The content library has three videos, for the information steps.

**Important about the clock:** a step's day is **09:00 at the hospital** (London). On a machine ahead
of London, "Run the jobs as of <date> 10:00" can still be *before* 09:00 London. Always run the jobs
as of **<date> at 21:00** to be safe.

---

## Test cases

### T-01 — The migrated pathway reads correctly, and a step of each kind can be added

1. Sign in as **Alex Author** → **Care pathways**.
2. The list shows **Total hip replacement** and **Total knee replacement**, each **4 steps**, and
   **Used by** naming the procedure that follows it.
3. Press **Edit** on *Total hip replacement*. The form shows the name, **Before the operation, ask
   the questionnaires** (With the HQ chosen) and 4 questionnaire steps, each with its questionnaire,
   **Counted from** = *With the HQ (before the operation)* or *discharge*, the days and the window.
4. Press **Add a questionnaire**. A new step appears with the first instrument, **With the HQ**.
   - Change **Questionnaire** to a **Check-in**: on a freshly seeded database there are none, so
     only the three instruments are offered. (On a database earlier rounds have used, check-ins
     they published are offered too — `make seed` never removes a trust's own questionnaires. Either
     way the menu behaves; T-09 covers a check-in.)
   - Change **Counted from** to **the operation** and set **Days (− before)** to **-14**, **Open for
     (days)** to **14**. The grey line under the step reads **14 days before the operation**.
5. Press **Add information**, pick a video, set **Counted from** = *the operation*, **Days** = **-7**.
   The line reads **7 days before the operation**.
6. Press **Add a task**, leave the team as **Nurse team**, type **Ring the patient**, set **Counted
   from** = *discharge*, **Days** = **2**. The line reads **2 days after discharge**.
7. **Save changes**. The page says it's saved and the list says **7 steps**.
8. **Edit** it again: the steps are listed **in date order** — with the HQ, 14 days before the
   operation, 7 days before the operation, 2 days after discharge, then the 180-day ones.

**Expected:** every step saves and reads back in date order, with words a clinician can read.

### T-02 — A new episode lists the steps with their dates

1. As **Cara Clinician**, **New episode** at Hospital A1 for a new patient (any name, date of birth
   **17/5/1980**, a mobile and an email), procedure **Total hip replacement**, and set the
   **planned procedure date** to **20 days from today**. Leave the POA date empty.
2. Open the episode. The **Pathway** card lists every step, each with a date:
   - the two "with the HQ" questionnaires;
   - **14 days before the operation** — the date 6 days from today;
   - **7 days before the operation** — the date 13 days from today, as **shown from <date>**;
   - **2 days after discharge** — **Waits for discharge**;
   - the two **180 days after discharge** — **Waits for discharge**.
3. **Information for the patient** on the episode page lists the video with **· Shown from <date>**.

**Expected:** the dates are worked out from the planned date; anything counted from discharge waits.

### T-03 — A questionnaire before the operation opens on its day, not before

1. Keep T-02's episode. Note the date for **14 days before the operation**.
2. Go to **/qa/jobs** → **Run the jobs as of** **today at 21:00**. Nothing happens for this episode.
3. Open the episode: the 14-days-before questionnaire still says **Not due**.
4. Run the jobs as of **that date at 21:00** (6 days from today).
5. The episode's Pathway card now says **Due** (or **Not told** if no message reached the patient),
   and **/qa/messages** has a text and an email to that patient.
6. **Read both messages word for word.** Nothing in them may say the patient has had their operation
   ("since your operation"), because this questionnaire is asked a fortnight **before** it, and what
   they are told to choose must exist: they say to sign in and choose **Stop these questionnaires**.
7. Open the patient's link from **/qa/messages** (date of birth 17/5/1980). The questionnaire is on
   their home, under its own heading, with **Please answer by <date>**, and **Stop these
   questionnaires** is on the card. Press it and confirm: the questionnaire becomes **Stopped**.
   (Then, as Cara, **Start these questionnaires again** so the rest of the plan still works.)

**Expected:** nothing is shown or sent before its day; on its day it opens, the patient is asked in
words that fit the time before their operation, and they can stop them from their own home.

### T-04 — The information step appears on its day and not before, quietly

1. Keep T-02's episode, and the patient's link.
2. Before the video's day, on the patient's home press **Information**: the video is **not** listed.
3. Count the texts and emails at **/qa/messages** for this patient.
4. As Cara, **Edit procedure and dates** on the episode and bring the **planned date** forward to
   **3 days from today**, so the video's day (7 days before) is in the past. Save.
5. Reload the patient's home → **Information**: the video **is** listed now.
6. **/qa/messages**: no new message went for it.

**Expected:** the video appears on its own day, with no text and no email (answers 4).

### T-05 — Moving the operation date moves the steps; clearing it makes them wait

1. On T-02's episode (planned date now 3 days from today), note the date beside **14 days before the
   operation** (it will be in the past, so the step may already be Due).
2. Make a **second** episode for a new patient, procedure **Total hip replacement**, planned date
   **30 days from today**, and note its 14-days-before date (16 days from today).
3. **Edit procedure and dates** → change the planned date to **60 days from today**. Save.
4. The Pathway card's 14-days-before date is now **46 days from today**, and the information step's
   **shown from** has moved with it.
5. **Edit procedure and dates** → **clear** the planned date. Save. Both steps now say **Waits for
   the operation date**, and the video is gone from **Information for the patient**.
6. Set the planned date to **20 days from today** again. The steps are back with their new dates.
7. On the **first** episode (where the questionnaire has already been asked for), change the planned
   date again: the questionnaire that was already asked for **keeps its own date** (the card still
   says Due/Asked with the original date), and the General notes say what moved.

**Expected:** steps not yet done move with the date; one already asked for stays; clearing the date
takes the steps away until it comes back.

### T-06 — Discharge: the task appears for the nurse team on its day, once

1. Make a **third** episode (procedure **Total hip replacement**, planned date **2 days ago**).
2. Move it to **Ready for admission**, then **Admitted** (admission date **2 days ago**), then
   **Discharged** with the discharge date **2 days ago**.
3. The General notes say **2 PROMs follow-ups scheduled: 180 days after discharge** — that line and
   nothing else about questionnaires. It must **not** say anything was *removed*, must **not** count
   3, and must **not** name the questionnaire before the operation: the discharge scheduled the two
   180-day follow-ups, and nothing else.
4. The questionnaire **14 days before the operation** is on a date two weeks before an operation that
   was 2 days ago, so its window has already closed: run the jobs once (step 5 or earlier) and it is
   **Missed**. **Discharging must not bring it back to Not due**, and the "missed" note must appear
   **once**, not twice. (If you discharge before running the jobs, check this the other way round:
   run them after the discharge and read the notes.)
5. The Pathway card shows **2 days after discharge** with **today's date**, and the **Tasks** card
   has no task yet.
6. **/qa/jobs** → run the jobs as of **today at 21:00**.
7. The **Tasks** card now has **Ring the patient** for the **Nurse team**, and the General notes say
   **Task added from the pathway (2 days after discharge): Ring the patient**.
8. Run the jobs as of **today at 22:00** again: there is still **one** task.
9. The **PROMs follow-up** worklist on the clinician home does **not** list this episode (its
   follow-ups are 180 days away and nobody has been asked yet).

**Expected:** a task step makes exactly one task, on its day, for its team.

### T-07 — The patient's opt-out stops the questionnaires only

1. Keep T-06's episode. Open its patient's home from **/qa/messages** (their invite).
2. Press **Stop these questionnaires** and confirm.
3. As Cara, open the episode: the Pathway card's questionnaires with a date say **Opted out**, and
   the card says who stopped them.
4. The **Tasks** card still holds **Ring the patient**.
5. On the patient's home → **Information**: any video whose day has come is still listed.
6. As Cara, press **Start these questionnaires again**, give a reason, and save. The
   questionnaires whose window is still open are back.

**Expected:** the opt-out touches the questionnaires only (answers 5).

### T-08 — A pathway is the trust's library: one change, every new episode

1. As **Alex**, open **Procedures** and **Edit** *Total knee replacement*. Change its **Care
   pathway** to **Total hip replacement**. Save.
2. **Care pathways**: *Total hip replacement* now says **Used by: Total hip replacement, Total knee
   replacement**.
3. **Edit** that pathway, change the nurse task's title to **Ring the patient twice**, and save.
4. Make a **new** episode on **Total knee replacement** (planned date 20 days from today): its
   Pathway card has the new wording.
5. Open T-02's episode (made before the change): it still says **Ring the patient**.
6. **Retire** *Total hip replacement* on the Care pathways page.
   - It stays on both procedures (the Procedures list says "Total hip replacement (retired)").
   - **Edit** any other procedure: the retired pathway is **not** in the Care pathway menu.
   - **Bring back** puts it back in the menu.
7. **Put it back:** edit *Total knee replacement* again and set its **Care pathway** to *Total knee
   replacement*. The seeded procedures are shared with the automated browser journeys, and leaving
   the knee procedure on the hip pathway makes one of them fail until somebody runs `make seed`.

**Expected:** a pathway is shared; a change reaches new episodes only; a retired one stays where it
is used but isn't offered.

### T-09 — Refused paths

1. **Cara Clinician** (a clinician) and **Sue Super** (a super clinician at **one hospital**): the
   **Care pathways** link isn't in the top bar. Go to
   **/o/\<trust\>/h/\<hospital\>/pathways** by typing the URL: the page says only super clinicians
   and admins of the whole trust can see them.
2. **Bea Author** (Trust B): her **Care pathways** page is empty (she has none of her own). Her
   procedure form's Care pathway menu offers only **None**.
3. As **Alex**, edit a pathway and:
   - set a questionnaire step's **Days** to **800** → Save shows **Pathway, step N: the days must be
     from 730 before to 730 after.**, where **N is the step's place in the list on the screen**
     (count the cards from the top);
   - set **Open for (days)** to **0** → **the window must be from 1 to 90 days.**;
   - add a **task** with an empty title → **enter what the task says.**;
   - add the **same** questionnaire twice at the same time point → **the same as step N.**
   Nothing is saved while a message is showing.
4. Try to **Add a pathway** with the name **Total hip replacement** (one the trust has): it says the
   trust already has one with that name.
5. **Two tabs:** open the same pathway's Edit in two tabs, save in the first, then save in the
   second. The second is refused with words about **this care pathway** being changed somewhere else
   — nothing about an episode, because there is no episode on this page.
6. **A step's Days box:** on a questionnaire step counted from **the operation**, select everything in
   **Days (− before)** (⌘A or triple-click) and type **-14**. The box must read **-14** and the grey
   line **14 days before the operation** — not **014** or **on the day of the operation** — and Save
   then re-opening the pathway must show **-14**. Try **-20** and **-7** the same way.

**Expected:** every refusal is in plain words and nothing is saved.

### T-10 — An episode made before this session keeps its PROMs steps

1. Find an episode made **before** today's build (if there is none, skip and say so). Its Pathway
   card lists the same questionnaires it had, with the same dates.

*If no such episode exists in your database, this case is **Not applicable** — say so in the report;
the migration itself is covered by an automated test.*

### T-11 — Phone size (390×844)

Set the browser to **390×844** and, as the patient of T-02:

1. The home card reads without sideways scrolling.
2. **Information** lists the video (once its day has come) with nothing cut off.
3. A questionnaire that is open can be started and sent.

---

## Regression

- **R-01 (S19, procedures):** add a procedure with a name, code and specialty and no pathway; it
  saves, and its episodes have an empty Pathway card (no card at all).
- **R-02 (S36, Information):** on an episode, **Information for the patient** → add a video from the
  library and remove it. The patient sees an item added by hand **at once** (no "Shown from").
  Then **Remove** the video that came from an information step: it goes from the list, it goes from
  the **Pathway** card, and changing the planned date afterwards does **not** bring it back (the
  trust's pathway itself is untouched — a new episode still gets the step).
- **R-03 (S57, the baseline):** a new episode on **Total hip replacement** has both baselines; the
  patient's HQ asks them as its last sections and one Send sends them.
- **R-04 (S58, the follow-ups):** discharge an episode, run the jobs on the follow-up's due day, and
  check the patient is texted once and emailed once, with **Not told** if nothing reached them.
- **R-05 (S59, the results):** on an episode with a baseline and a completed follow-up, the
  **Results** table shows the change from baseline.
- **R-06 (S21, tasks):** add a task by hand on an episode and complete it; the **Open tasks**
  worklist counts it. The **Team** menu is a plain `<select>`, so the browser draws its list itself
  and a screenshot won't show it: choose a team the way you would choose from any native dropdown
  (`select_option("Anaesthetist")`, or click the field and press the option's first letter). There
  are three teams: Nurse, Anaesthetist and Admin.

---

## Out of scope — don't report these

- **Patient messages for a step** (a text or email announcing a video, or the HQ sent by the
  timeline): that's **S61**.
- **Repeating steps** ("every 3 months"): S61.
- **A flag or task when a pre-operative questionnaire is Missed:** S61.
- **A pathway for one hospital only**, or for an episode with no procedure: not in this session.
- **With PROMs switched off at a hospital, the episode's Pathway card doesn't appear at all** (its
  information and task steps still work: the video appears on its day, the task is made). That's the
  old PROMs card's own rule and is a known gap, not a fault of this session — Setup step 1 turns
  PROMs on, so you shouldn't meet it.
- **Branching** (a step only if an answer says so): not in this session.
- The patient is never shown their own PROMs scores (that was settled in S59).
- **Dates in the General notes written as 2027-02-13** ("Planned procedure date set to …"): that
  wording has been there since S19 and is on every episode in the app; it's in
  [pending.md](../../pending.md), not this session's.
- **"One more short questionnaire" over a pair with one already Sent:** the heading counts the ones
  still to answer, which is what S58 asked for. Not a fault.
- **The General notes' own words "Follow-up questionnaires stopped / started again"** keep S58's
  wording, although the buttons now read "Stop these questionnaires": the notes are a record written
  in S58 and nothing about them is wrong.
