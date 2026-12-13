# S59 manual test plan: PROMs results and the report

**What was built:** [brief.md](brief.md), [answers.md](answers.md), [build-notes.md](build-notes.md).

**In one line:** when a patient answers a PROMs follow-up after their operation, the episode now
shows each questionnaire's score at every time point and the **change from baseline**; a follow-up
**much worse than baseline** adds a task for the hospital's review team; and a trust's admins get a
**PROMs report** per procedure, with a CSV, in which any hospital and time point with fewer than 5
patients shows "fewer than 5" instead of numbers. A "PROMs" block can also go in a document
template.

**Changed after test report 1 (13 Dec 2026):** **T-10** and **T-11** now say to discharge their
seven episodes on **yesterday** and to set the report's dates to **yesterday → yesterday**. The
report groups per hospital, questionnaire and time point, so every episode made in T-02…T-08 (same
hospital, same procedure, same 7-day time point) falls in **T-10's own group**; with the page's
default range T-10's "Patients 5" can't be reached. Nothing in the product changed for this.

**Changed after test report 2 (13 Dec 2026):** nothing in the product. Note that `make seed` leaves every trust and hospital with no settings of their own, so a re-seed between rounds puts **PROMs off for Trust A**, the thresholds back at Preopsis's and **Total hip replacement's PROMs plan back at 180 days**. Do **Setup steps 1 and 2** again before making episodes if `/api/me` says `promsOn: false` or the procedure's plan isn't at 7 days (report 2 left the plan at the seeded 180 days).

**What the patient sees: nothing new.** The patient is never shown their own scores in this session
(a score without a clinician's words can worry). So there is no new phone-size case; R-05 only
checks their home still looks right.

---

## Setup

In Rahul's own terminal, before you start:

```sh
docker compose up -d db && make migrate seed && make dev
```

Leave `make dev` running. Then open **http://localhost:3000**.

**Signing in as staff:** the stub login page lists the seeded users. You need:

- **Cara Clinician** — a clinician at **Hospital A1** only (most of the work);
- **Alex Author** — a super clinician for the whole of **Trust A** (procedures, and the PROMs page);
- **Ada Admin** — an admin of the whole of **Trust A** (Settings and the report);
- **Val Clinician** — a clinician at **Hospital A2** only (the refused cases, and A2's episodes);
- **Bea Author** — a super clinician of **Trust B** (the other trust);
- **Sam Superadmin** — a platform admin (the console, for the PROMs opt-ins).

**The testers' pages** (local only):

- **http://localhost:3000/qa/messages** — every text and email the app "sent".
- **http://localhost:3000/qa/jobs** — **Run the jobs as of** a date and time: this is how you move
  time, and it is what opens a follow-up on its due day.

### Step 1: switch PROMs on (do this first)

`make seed` leaves every trust and hospital with no settings of their own, and PROMs are opt-in, so
without this there is no PROMs card at all.

1. Sign in as **Sam Superadmin** → the trust **Trust A** in the console.
2. Turn **on**, for the **trust** (so both hospitals follow): **PROMs** (`feature.proms`), and the
   **EQ-5D-5L**, **Oxford Hip Score** and **Oxford Knee Score** opt-ins.
3. Leave everything else as it is.

### Step 2: make the follow-ups due in 7 days, not 180 (do this first too)

The seeded plan asks the follow-ups **180 days** after discharge. Running the jobs that far ahead
also auto-archives every other open test episode, which makes the rest of the plan confusing. So
shorten the plan before you make any episode:

1. Sign in as **Alex Author** → **Procedures** → **Total hip replacement** → **Edit**.
2. Under **PROMs plan**, the two lines that say **"180 days after discharge"**: change **Days after
   discharge** to **7** on each. Leave the window at **28**.
3. Save.

**An episode copies its procedure's plan when it is made**, so this must be done *before* you make
the episodes below. (If you make one first, its follow-ups stay at 180 days.)

### Step 3: how to get an episode with answered PROMs

Every case below needs an episode like this. As **Cara Clinician** at Hospital A1 unless a case says
otherwise:

1. **Episodes → New episode.** Add a patient with a **mobile** (`07700 900123`) and an **email**
   (`pat@example.test`), choose **Total hip replacement**, and create it.
2. Open the episode → **Fill in for the patient**. Answer the HQ's Question Sets ("About you",
   "Your health").
3. Below them, under **"A few more questions"**, are the two baselines: **EQ-5D-5L** and **Oxford
   Hip Score**. Answer both:
   - **EQ-5D-5L:** any answer to each of the five, and a number for "Your health today".
   - **Oxford Hip Score (the baseline, unless a case says otherwise):** the **first** option on
     **all twelve** questions. That is the best answer each time, and the score is **48 out of 48**.
4. **Send the answers.** The Low-risk rule auto-triages the episode to **Ready for admission**.
5. Set the status to **Admitted** (an admission date a few days ago), then **Discharged** with
   **today's** date. Note the discharge date.
6. On **http://localhost:3000/qa/jobs**, **Run the jobs as of** the **discharge date + 7 days**, at
   a time of day **past 09:00 at the hospital** (the follow-up messages go at 09:00 London time; if
   your machine is hours *ahead* of London, use a late evening local time, e.g. 21:00). Set the
   **Run as of** field's value directly rather than typing into it segment by segment.
7. Back on the episode, the **After discharge** rows now say **Due**. **Fill in for the patient** on
   the **Oxford Hip Score** row answers that follow-up.

**The Oxford Hip Score in one line:** each question's **first** option is worth **4** and its
**last** option **0**. So "the first option everywhere" is **48**, and every question you switch to
the **last** option costs **4**.

---

## Test cases

### T-01 The results table: a baseline on its own

1. Make an episode and answer its baselines (Setup step 3, steps 1–4 only — no discharge needed).
2. Look at the **PROMs** card on the episode page.

**Expect:** under the forms, a **Results** heading with a small table per questionnaire:

- **Oxford Hip Score** — one row, "before the operation", **Score 48 out of 48**, Change **—**.
- **EQ-5D-5L** — one row, "before the operation", its **Index** (a number with 3 decimal places),
  Change **—**.

Under each table, a line like "**A fall of 8 or more since baseline asks the Nurse team to review
it.**" (the Oxford Hip Score's figure is 8; EQ-5D-5L's is 0.07). No **Much worse** badge anywhere,
and no new task.

### T-02 A follow-up better than baseline: the change, the right way round

1. Make a **new** episode, but at Setup step 3.3 answer the Oxford Hip Score baseline with the
   **last** option on **all twelve** questions — that is **0 out of 48**.
2. Carry on to discharge and run the jobs (steps 5–6).
3. **Fill in for the patient** on the **Oxford Hip Score** follow-up, answering the **first** option
   on all twelve (**48**), and send it.
4. Look at the PROMs card.

**Expect:** the Oxford Hip Score table has two rows: "before the operation" **0 out of 48**, and "7
days after discharge" **48 out of 48** with Change "**48 better than baseline**". No **Much worse**
badge. The **Tasks** card has **no** new task, and the **General notes** have no line about the
PROMs results.

### T-03 A follow-up much worse than baseline adds one task, with its note

1. Make a new episode with the **48** baseline (Setup step 3), discharge it and run the jobs.
2. **Fill in for the patient** on the **Oxford Hip Score** follow-up. Answer the **first ten**
   questions with the **first** option and the **last two** with the **last** option. That is
   **40 out of 48**, a fall of **8** — exactly Preopsis's threshold.
3. Send it, then look at the episode page.

**Expect:**

- the Oxford Hip Score table's second row reads **40 out of 48**, Change "**8 worse than
  baseline**", with a red **Much worse** badge;
- the **Tasks** card has one new open task, "**Review PROMs: Oxford Hip Score fell by 8 since
  baseline**", for the **Nurse** team, whose history line reads "**Added automatically from the
  PROMs results on <date>**";
- the **General notes** have an **Automatic** line "**Task added from the PROMs results for the
  Nurse team: Oxford Hip Score fell by 8 since baseline.**";
- **no** message was sent to the patient (check **/qa/messages**: nothing new since the follow-up
  message), and the episode has **no** new flag;
- the episode is on the clinician home's **Open tasks** worklist.

### T-04 A fall just inside the threshold asks for nothing

1. Make a new episode with the **48** baseline, discharge it and run the jobs.
2. **Fill in for the patient** on the Oxford Hip Score follow-up: the **first eleven** questions
   with the **first** option, the **last** one with the **last** option. That is **44 out of 48**, a
   fall of **4**.
3. Send it.

**Expect:** Change "**4 worse than baseline**", **no** Much worse badge, **no** new task, and no new
General notes line about the results.

### T-05 A follow-up with no baseline (question 3)

1. Make a new episode, but at Setup step 3.3 **leave both baselines untouched** — answer only the
   HQ's own Question Sets, then Send. (The confirmation will not say the PROMs are sent too.)
2. Discharge it and run the jobs.
3. **Fill in for the patient** on the Oxford Hip Score follow-up with the **last** option everywhere
   (**0 out of 48** — as bad as it gets), and send it.

**Expect:** the Oxford Hip Score table has **one** row, "7 days after discharge", **0 out of 48**,
and Change "**No baseline**". **No** Much worse badge and **no** task, however bad the score is.

### T-06 A follow-up nobody has answered isn't in the Results table

1. Carry on from T-03's episode (or any with a completed follow-up).
2. Look at the **EQ-5D-5L** follow-up row, which nobody has answered.

**Expect:** it is **not** in the Results table at all (only completed questionnaires are), and its
own row still shows its state (**Due** or **Not told**).

### T-07 The trust's own threshold

1. Sign in as **Ada Admin** → **Settings** → the **PROMs results** group.
2. **Much worse than baseline** has a box per instrument, each showing Preopsis's figure
   (Oxford Hip Score **8**, Oxford Knee Score **7**, EQ-5D-5L **0.07**) and a line saying what it
   means and what Preopsis's figure is. Untick "**Use Preopsis's default**", change the **Oxford Hip
   Score** box to **4**, and save.
3. Make a new episode with the **48** baseline, discharge it, run the jobs, and answer its Oxford Hip
   Score follow-up with **44** (T-04's answers: a fall of **4**).
4. Look at the episode page.
5. Try some refused values back in Settings: **49**, **0**, **8.5** and **eight** in the Oxford Hip
   Score box, saving each time.
6. Sign in as **Cara Clinician** and look for Settings.

**Expect:**

- step 4: Change "**4 worse than baseline**" with a red **Much worse** badge, one task "**Review
  PROMs: Oxford Hip Score fell by 4 since baseline**", and the line under the table now reads "A
  fall of **4** or more since baseline asks the Nurse team to review it.";
- step 5: each is refused with a message naming the instrument, e.g. "**Oxford Hip Score: enter a
  number from 1 to 48.**" (and 8.5 and "eight": "…**, as a whole number.**"). Nothing is saved: the
  box still reads 4 after a reload;
- step 6: Cara has **no Settings** link. (Opening `/o/<trust>/h/<hospital>/settings` by hand shows
  "Only the trust's admins can change its settings.")

**Afterwards:** put the Oxford Hip Score threshold back to **8** (tick "Use Preopsis's default"), so
the later cases read as written.

### T-08 The hospital's review team

1. As **Ada Admin** → **Settings** → **Hospital A1** tab → the **PROMs results** group.
2. **PROMs review team** is a menu showing **Nurse**. Untick "Use the trust's setting", choose
   **Anaesthetist**, and save.
3. Make a new episode with the **48** baseline, discharge it, run the jobs, and answer its Oxford Hip
   Score follow-up with **40** (T-03's answers).

**Expect:** the new task is for the **Anaesthetist** team, the General notes line says "…for the
**Anaesthetist** team…", the line under the results table says "asks the **Anaesthetist** team to
review it", and the episode is on the **Anaesthetic review needed** worklist.

**Afterwards:** put it back to the trust's setting (tick "Use the trust's setting") and save.

### T-09 Two admins with Settings open at once (the thresholds are one table)

1. As **Ada Admin**, open **Settings** in **two** browser tabs, both showing the **PROMs results**
   group.
2. In tab 1, set the **Oxford Knee Score** threshold to **5** and save.
3. In tab 2 (which never saw that change), set the **Oxford Hip Score** threshold to **6** and save.

**Expect:** tab 2 is refused with "**Someone else changed the PROMs thresholds. Reload to see them,
then make your change again.**" and a **Reload** button beside that sentence (fixed after test
report 1, F-1). Press **Reload**: the page comes back with the Oxford Knee Score at **5** — tab 2's
stale copy did not put it back — and tab 2's own change is gone, so it has to be made again.

**Afterwards:** put the Oxford Knee Score back to Preopsis's default.

### T-10 The PROMs report: the counts and the averages

This one needs five patients at Hospital A1 on the same procedure. Make them as **Cara Clinician**,
all with the **Total hip replacement** procedure and the **48** baseline, all discharged on
**yesterday's date** (the same day for all five), then run the jobs once for all of them (Setup
step 3, steps 5–6 — one run opens every due follow-up).

**Why yesterday:** the report groups per hospital, questionnaire and time point, so the episodes
made in T-02…T-08 are in the same group as these five. Discharging these on **yesterday** and the
earlier ones on **today** keeps the two apart, and the report is then asked for **yesterday only**.

| Episode | Oxford Hip Score follow-up | Answers |
| --- | --- | --- |
| 1 | **48** | the first option on all twelve |
| 2 | **44** | the last option on **one** question |
| 3 | **40** | the last option on **two** questions |
| 4 | **36** | the last option on **three** questions |
| 5 | **not answered** | leave the follow-up alone |

Then: sign in as **Ada Admin** → **PROMs** → **PROMs report**. Choose the procedure **Total hip
replacement**, set **both** dates to **yesterday** (so only these five episodes are in the range),
and press **Show the report**.

**Expect** a row for **Hospital A1 · Oxford Hip Score · 7 days after discharge** reading:

| Column | Value | Why |
| --- | --- | --- |
| Patients | **5** | five episodes |
| Sent | **5** | all five were asked on the due day |
| Completed | **4** | four answered |
| Missed | **0** | the window hasn't closed yet |
| Opted out | **0** | |
| Not sent | **0** | |
| Completion rate | **80.0%** | 4 of 5 |
| Scores compared | **4** | the four with both a baseline and a follow-up score |
| Average baseline | **48.0** | all four baselines are 48 |
| Average follow-up | **42.0** | (48 + 44 + 40 + 36) ÷ 4 |
| Average change | **−6.0 (worse)** | 42.0 − 48.0 |

There is also a row for **EQ-5D-5L · 7 days after discharge** at the same hospital: nobody answered
it, so **Completed 0**, **Completion rate 0.0%**, and **Average baseline / follow-up / change** are
**—**.

The three new tasks from T-03, T-07 and T-08 don't change anything here: the report counts
questionnaires, not tasks.

**Also check the default range once:** press the dates back to the page's own range (the last year)
and show the report again. The Hospital A1 row now covers T-02…T-08's episodes as well, so the
numbers are larger; check by hand that Patients is the number of Hospital A1 episodes you have made
on this procedure, and that Completed is how many of their 7-day Oxford Hip Score follow-ups you
answered.

### T-11 Fewer than five patients: "fewer than 5"

1. Sign in as **Val Clinician** (Hospital A2) and make **two** episodes on **Total hip replacement**
   there, each with the **48** baseline, discharged on **yesterday** (as T-10's five were), with the
   jobs run so the follow-ups open. Answer **one** of the two Oxford Hip Score follow-ups with **36**.
2. As **Ada Admin**, show the report for **Total hip replacement** again, with both dates on
   **yesterday**.

**Expect:** the **Hospital A2** rows show "**fewer than 5**" in **every** number column — Patients,
Sent, Completed, Missed, Opted out, Not sent, Completion rate, Scores compared and all three
averages. Only the hospital, questionnaire and time point are named. **Hospital A1**'s rows are
unchanged (five patients, so its numbers still show).

### T-12 The CSV says the same as the page

1. On the report from T-11, press **Export CSV**.
2. Open the file in a spreadsheet (or a text editor).

**Expect:**

- the file is called `proms-report-<date>-<time>.csv` and downloads rather than opening in the app;
- its first row is the column names, starting **Procedure, Discharged from, Discharged to,
  Hospital, Questionnaire, Days after discharge, …** and ending **Average change**;
- Hospital A1's Oxford Hip Score row holds exactly T-10's numbers (`5, 5, 4, 0, 0, 0, 80.0, 4, 48.0,
  42.0, -6.0`);
- **Average change is written as a plain number, `-6.0`** — no apostrophe in front of it
  (`'-6.0`), and a spreadsheet holds the column as numbers you can total or sort, not as text
  (fixed after test report 1, F-2);
- Hospital A2's rows say **fewer than 5** in every number column;
- **no patient's name, date of birth, hospital number or NHS number appears anywhere in the file**,
  and neither does any episode id.

### T-13 Who may open the report

1. As **Val Clinician** (Hospital A2 only), look at the top bar.
2. Open `http://localhost:3000/o/<Trust A's id>/h/<Hospital A2's id>/proms/report` by hand. (Copy the
   trust and hospital ids out of the address bar of any of her pages.)
3. Sign in as **Alex Author** (a super clinician of the **whole** trust) and open **PROMs → PROMs
   report**.
4. Sign in as **Bea Author** (Trust B), open **PROMs → PROMs report**, choose Trust B's **Total hip
   replacement** and show it.

**Expect:**

- step 1: Val has **no PROMs** link at all (she isn't a whole-trust user);
- step 2: "**Only super clinicians and admins of the whole trust can see its PROMs.**" and no
  numbers — **and nothing else on the page**: no Procedure menu, no date boxes and no Show button
  (fixed after test report 1: the page used to offer the boxes and the whole trust's procedure menu
  to someone who can never read the report);
- step 3: Alex **can** open it and see T-10's numbers;
- step 4: Bea's report is **empty** — "No follow-up questionnaires for Total hip replacement with a
  discharge date from … to …" — and nothing of Trust A's appears. Trust A's procedures are not in
  her menu.

### T-14 The report's dates

1. As **Ada Admin**, on the report: set **Discharged to** to a date **before** **Discharged from**
   and press Show the report.
2. Clear the **Discharged from** box and press Show the report.
3. Set a range of **10 years** (e.g. from 2016 to today) and press Show the report.
4. Set both dates to a day **three years ago** and press Show the report.
5. Press **Show the report** before choosing a procedure.

**Expect:** step 1 "The “from” date must be on or before the “to” date."; step 2 "Give the discharge
dates as from and to, for example 2026-01-01."; step 3 "Choose a range of 5 years or less."; step 4
an empty report with the "No follow-up questionnaires…" message, not an error; step 5 the button is
greyed out until a procedure is chosen. **Export CSV** is greyed out until a report has been shown.

### T-15 A document with the PROMs block

1. Sign in as **Ada Admin** → **Templates** → **New**, for **Every hospital**, name it
   `PROMs letter`.
2. Add the blocks **Header**, **Patient details** and **PROMs**. The PROMs block is at the bottom of
   the "Add a block" list, described "Each PROMs questionnaire's score at every time point, and the
   change from baseline." Check the **live preview** shows a PROMs section with a few made-up rows.
   Each sample row holds a score and, for a follow-up, the change — and **nothing else** (no "Health
   today": fixed after test report 1, because the real block never writes it). Save.
3. As **Cara Clinician**, open **T-03's episode** → **Documents** → **PROMs letter**.
4. Press **Download PDF**, then **Print**.

**Expect:**

- the page's **PROMs** section lists one row per time point:
  "**Oxford Hip Score, before the operation** — Score 48 out of 48" and
  "**Oxford Hip Score, 7 days after discharge** — Score 40 out of 48 · 8 worse than baseline", with
  the EQ-5D-5L baseline row too;
- the PDF holds the same rows, laid out as S55's documents are (the patient's details at the top of
  every page, the template name and "Page 1 of N" at the bottom);
- the episode's **Audit** page (as Ada) has a row "**Printed or downloaded “PROMs letter”**" for each
  press.

### T-16 A document with the PROMs block where PROMs are off

1. Sign in as **Sam Superadmin** → the console → **Trust A** → turn **PROMs** (`feature.proms`)
   **off** for **Hospital A1** only (untick "Use the trust's setting" on the hospital, then off).
2. As **Cara Clinician**, open the same episode → **Documents** → **PROMs letter**.

**Expect:** the **PROMs** section says "**PROMs aren't turned on at this hospital.**" rather than
looking empty, and the rest of the document is unchanged. The episode page has **no PROMs card**.

**Afterwards:** turn PROMs back **on** for Hospital A1 (tick "Use the trust's setting").

### T-17 Reload, deep links and the back button

1. On the report page after T-10, **reload** the page.
2. Copy the report page's address, open a new tab and paste it.
3. From the report, press the browser's **Back** button.
4. Open an episode with results, reload it, and press Back.

**Expect:** the report page comes back **empty** after a reload or on a fresh tab (it never fetches
until you press Show the report — every read is an audit row), with the procedure menu and the dates
ready. Back goes to the PROMs page. The episode's PROMs card and its Results table come back after
a reload, and Back leaves the episode without an error.

---

## Regression (what earlier sessions built)

### R-01 The follow-ups still work (S58)

On any episode from above: the **After discharge** rows still show **Due**, **Not told**,
**Reminded**, **Completed** or **Missed** with their windows; **/qa/messages** holds one text and
one email per time point; and **Stop these follow-up questionnaires** still works, with a reason.

### R-02 The baseline with the HQ (S57)

A new episode's baselines are still the HQ's last optional sections, the Send confirmation still
says "EQ-5D-5L and Oxford Hip Score are sent too.", and a pre-filled baseline still shows its
"Please check" card.

### R-03 The PROMs page and a preview (S56)

As **Alex Author** → **PROMs**: each instrument still shows its owner, licence and which hospitals
may use it, and **Preview** still fills one in and shows its score. The **PROMs report** button is
beside the heading.

### R-04 Tasks and the POA Summary (S21, S43, S54)

On an episode: **Add task** still works and names you as its author ("Added by Cara Clinician on
…"), a task a rule made still reads "Added by rule: …", and the **POA Summary**'s **Print** still
opens the hospital's default document (**Full POA**), which has **no** PROMs section.

### R-05 The patient's home (S51, S58) — phone size 390×844

Sign in as the patient (use the invite link from **/qa/messages**, or **/signin**) on a 390×844
window. Their home still lists the episode, its questionnaires and **Files**, and says nothing at
all about scores, changes or tasks. Nothing is cut off and there is no sideways scrolling.

---

## Out of scope — please don't report these

- **The patient seeing their own scores.** Deliberately not built (S59 brief; it's in `pending.md`).
- **Charts.** The results are a table only: a line chart would need a new library, which the brief
  rules out.
- **Per consultant in the report.** Per hospital only, because an episode's consultant is free text.
- **A patient-level export.** That belongs with C10's compliance work.
- **The thresholds' exact figures.** Preopsis's defaults are made up for testing until a clinician
  confirms them (a go-live item, like the ASA guide).
- **A recovery check-in's score.** A trust's own check-in has no measure, so it is never compared
  with a baseline and never in the Results table. A check-in **follow-up** saying "The score
  couldn't be worked out" is an older gap, already in `pending.md`.
- Anything about AWS, real texts or real emails.
