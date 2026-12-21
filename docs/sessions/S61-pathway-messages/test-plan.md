# S61 manual test plan: the pathway's messages, the HQ on the timeline, missed-questionnaire flags and `feature.pathways`

**What was built:** [brief.md](brief.md), [answers.md](answers.md), [build-notes.md](build-notes.md).

**Changed after verification 1 (round 4 — one case only):**

- **T-06 step 3:** a questionnaire whose **Days** box is moved past the operation now drops its
  **Flag if not answered** tick too, as moving its **Counted from** box always did. Before the fix
  the tick stayed set while the checkbox disappeared, and only **Save changes** said so, with no
  control on screen to put it right (verification 1). Everything else in this plan passed round 3.

**Changed after test report 1 (round 2 — please re-check these first):**

- **T-02 step 6, T-04 step 5, T-05 step 7:** the Pathway card now says the day the step's message
  **really went** (failure 1), not the step's own day.
- **T-04 step 4:** the Pathway card follows a change of dates **without a reload** (failure 2).
- **T-06 step 7 and R-05:** a pathway step's flag is **amber on the Flags card** too, and its caption
  reads *Added automatically from the care pathway*; so does a task step's task (failure 3).
- **T-10:** the General notes no longer call a questionnaire asked **before the operation** a "PROMs
  follow-up" (failure 4).
- **T-01 step 7, T-08 step 4, T-11 steps 4–5** are corrected where the plan itself was wrong.
- **New T-14:** re-check the patient sign-in that failed in report 1 ("found while exploring" 2).

**In one line:** a care pathway can now **send the HQ's invite on its own day** ("42 days before the
operation") instead of at once, **send the patient a message in the trust's own words**, and **raise
an amber flag when a questionnaire before the operation isn't answered** — and the whole of that is
behind a new hospital switch, **Care pathways** (`feature.pathways`), which is **on for Trust A** in
the seed and off everywhere else.

**What the patient sees:** the invite may arrive later than today (on the step's day), and they may
get a text and an email in the trust's own words. Nothing on their own pages changes. Their **Stop
these questionnaires** still stops only the questionnaires: the pathway's messages, information and
tasks carry on.

---

## Setup

In Rahul's own terminal, before you start:

```sh
docker compose up -d db && make migrate seed && make dev
```

Leave `make dev` running. Then open **http://localhost:3000**.

**Signing in as staff:** the stub login page lists the seeded users. You need:

- **Alex Author** — a super clinician for the whole of **Trust A** (Care pathways, Procedures);
- **Cara Clinician** — a clinician at **Hospital A1** only (episodes, and the refused cases);
- **Val Clinician** — a clinician at **Hospital A2** only (a refused case);
- **Bea Author** — a super clinician of **Trust B** (the other trust);
- **Ada Admin** — an admin of the whole of **Trust A** (a refused case on the switch);
- **Sam Superadmin** — a platform admin (the console: the switches).

**The testers' pages** (local only):

- **http://localhost:3000/qa/messages** — every text and email the app "sent".
- **http://localhost:3000/qa/jobs** — **Run the jobs as of** a date and time: this is how you move
  time. It is what sends the pathway's invite and its messages, and marks a questionnaire Missed.

**Important about the clock:** a step's day is **09:00 at the hospital** (London). On a machine ahead
of London, "Run the jobs as of `<date>` 10:00" can still be *before* 09:00 London. Always run the
jobs as of **`<date>` at 21:00**.

### Step 1: what the seed gives you

- **Care pathways are ON for Trust A** (the seed sets the trust's `feature.pathways`), and **off**
  for Trust B and for any new trust. You do not have to switch it on to start.
- **PROMs are off** everywhere until a platform admin opts in — T-07 is the only case that needs
  them, and it says what to turn on.
- **Care pathways** (Alex → **Care pathways**): **Total hip replacement** and **Total knee
  replacement**, each with 4 questionnaire steps.
- **Procedures** (Alex → **Procedures**): *Total hip replacement* and *Total knee replacement* follow
  the pathways of those names; the rest follow none.

### Step 2: make a pathway of your own (used by most cases)

1. As **Alex Author** → **Care pathways** → **Add a pathway**. Name it **S61 test pathway**.
2. Press **Add the HQ**. The step reads **Send the HQ** and **42 days before the operation**, counted
   from *the operation*.
3. Press **Add a message**. Set **Days (− before)** to **-14**.
4. Press **Add a questionnaire** — *(skip this step unless you are doing T-07; without PROMs a
   questionnaire step is inert. T-06 tells you when to add it.)*
5. **Save changes**.
6. **Procedures** → **Add a procedure** named **S61 procedure**, **Care pathway** = *S61 test
   pathway*, **Default health questionnaire** = the demo HQ. Save.

---

## Test cases

### T-01 — The editor takes the two new kinds, and refuses them when they're wrong

1. As **Alex Author** → **Care pathways** → **Edit** *S61 test pathway*.
2. The steps read **in date order**, each with its kind badge: **The HQ** (42 days before the
   operation) then **Message** (14 days before the operation).
3. On the **Message** step:
   - there is a yellow line warning that someone else may read the patient's text messages and not to
     name the operation or anything about their health;
   - **Text message**, **Email subject** and **Email** are filled in with `{{firstName}}`,
     `{{hospital}}` and `{{link}}`;
   - under them, **What the patient reads** shows the same words with the placeholders filled in —
     *Hello Pat, a message from Hospital A1: https://example.test/signin*.
4. Change the **Text message** to `Hello {{firstName}}, {{hospital}} has a short video for you: {{link}}`
   and the **Email subject** to `{{hospital}}: getting ready`. The preview follows as you type.
5. Press **Add the HQ** again — the button is **greyed out** ("A pathway sends the HQ once only").
6. On **The HQ** step, open **Counted from**: only **listing**, **the POA date** and **the
   operation** are offered — never *discharge* and never *With the HQ*.
7. Set the HQ step's **Days (− before)** to **5** (so, after the operation) and **Save changes**: the
   form says **Pathway, step `<n>`: the HQ is sent before the operation, so choose the operation or
   earlier.** Put it back to **-42**. (The cards **re-sort as you type**, so at +5 days the HQ card
   moves below the message and `<n>` is **2**, not 1 — report 1 noted this; the number always matches
   the card's place on screen.)
8. Empty the Message step's **Email subject** and **Save changes**: **Pathway, step 2: write the text
   message, the subject and the email.** Put it back.
9. Type `{{name}}` into the **Text message** and **Save changes**: **Pathway, step 2: {{name}} isn't
   a placeholder. Use {{firstName}}, {{hospital}} and {{link}}.** Put it back and save.

**Expected:** both kinds save and read back in date order; every refusal names the step by the number
of the card on screen.

### T-02 — A new episode waits for its invite, and Send invite now sends it

1. As **Cara Clinician** → **New episode** at Hospital A1 for a **new patient** (any name, date of
   birth **17/5/1980**, **a mobile and an email** — use `07700900123` and anything@example.test),
   procedure **S61 procedure**, **planned procedure date** = **90 days from today**.
2. Open the episode.
   - **Patient's invite** shows a blue line: **The care pathway sends the invite on `<date 48 days
     from today>` (42 days before the operation). Send it now if the patient needs it sooner.**
   - The button reads **Send invite now**, not *Send invite*.
   - **General notes** has **The invite will be sent by the care pathway, 42 days before the
     operation.**
   - **http://localhost:3000/qa/messages** has **no** message for that mobile.
3. The **Pathway** card lists **The HQ — Send the HQ, 42 days before the operation — `<that date>`**
   and **Message — `<the subject>`, 14 days before the operation — `<date 76 days from today>`**,
   with the text message under it in small grey type, **with its placeholders filled in** — the
   patient's own first name and *Hospital A1*, and **the sign-in link** in place of `{{link}}` (no
   `{{…}}` anywhere on the card).
4. Press **Send invite now**. A green line says the invite was sent by text message and email.
5. **/qa/messages** now has the hospital's **invitation** text and email for that patient.
6. Reload the episode: the blue line and **Send invite now** are **gone**; the button is **Resend
   invite**; the Pathway card's HQ step says **sent `<today>`** — **today's date, not the step's own
   day 48 days out** (failure 1). **General notes** say *Invite sent by text message and email.*
7. Press **Resend invite**: it sends again (that is S14's own behaviour, unchanged).

**Expected:** no invite until the pathway's day or a staff press; one invite when pressed; the page
stops offering the pathway's own send once it has gone.

### T-03 — The invite waits for a date that isn't known, then follows it

1. As **Cara**, **New episode** at Hospital A1 for the same patient (search the record), procedure
   **S61 procedure**, and **leave the planned procedure date empty**.
2. The episode's **Patient's invite** says **The care pathway sends the invite (42 days before the
   operation). Waits for the operation date.** The Pathway card's HQ step says **Waits for the
   operation date**. No message in /qa/messages.
3. **Edit procedure and dates** → set the **planned procedure date** to **50 days from today**. Save.
4. The invite line now says it goes on **`<date 8 days from today>`**.
5. Go to **/qa/jobs** and **Run the jobs as of `<date 8 days from today>` at 21:00**.
6. **/qa/messages** has the hospital's invitation text and email for that patient. The episode's
   **General notes** say **Invite sent by the care pathway … by text message and email.**
7. Run the jobs as of **`<date 9 days from today>` at 21:00**: **no second invite** is sent (the
   count in /qa/messages for that patient doesn't go up except for the reminder, which S16 sends on
   the hospital's reminder days — a *Reminder* message is fine; a second *invitation* is not).

**Expected:** the invite waits while the date is unknown, moves with the date, goes once on its day,
and never twice.

### T-04 — Moving the operation date moves a waiting invite; a sent one stays

1. As **Cara**, **New episode** at Hospital A1 for the same patient, procedure **S61 procedure**,
   planned date **90 days from today**.
2. The invite line says it goes **48 days from today**.
3. **Edit procedure and dates** → planned date **120 days from today**. Save.
4. The invite line now says **78 days from today**, and the Pathway card's HQ step and Message step
   show the new dates **at once, without pressing F5** (failure 2). Reload anyway and check they are
   the same.
5. Press **Send invite now**, then change the planned date again (to **100 days from today**): the
   invite stays sent (**Resend invite**, no blue line) and the Pathway card's HQ step says **sent
   `<today>`** — the same day before and after the date change (failure 1).

**Expected:** a waiting invite follows the date; one that has gone never goes again by itself.

### T-05 — A message step goes once, on its day, in the trust's own words

1. As **Cara**, **New episode** at Hospital A1 for the same patient, procedure **S61 procedure**,
   planned date **20 days from today** (so the message falls **6 days from today** and the HQ step is
   already past, so the invite goes at once).
2. The episode's General notes say the invite was sent at once (the HQ step's day has passed).
3. **/qa/jobs** → **Run the jobs as of `<today>` at 21:00**: no pathway message yet.
4. **Run the jobs as of `<date 6 days from today>` at 21:00**.
5. **/qa/messages** has, for that patient, a **text** reading *Hello `<first name>`, Hospital A1 has
   a short video for you: http://localhost:3000/signin* and an **email** with the subject *Hospital
   A1: getting ready*. No `{{…}}` is left anywhere.
6. The episode's **General notes** say **The pathway's message (14 days before the operation) was
   sent by text message and email.**
7. The **Pathway** card's Message step says **sent `<the day the jobs actually ran>`** — so if you
   ran them as of 7 days from today rather than 6, that is the day shown, not the step's own day
   (failure 1).
8. **Run the jobs again as of `<date 7 days from today>` at 21:00**: the message does **not** go a
   second time.

**Expected:** one text and one email, on the step's day, in the pathway's words, once only.

### T-06 — A questionnaire before the operation that isn't answered raises one amber flag

This case needs PROMs, so switch them on first.

1. As **Sam Superadmin** → the trust **Trust A** → turn **on** for the **trust**: **PROMs**
   (`feature.proms`) and the **EQ-5D-5L** opt-in.
2. As **Alex Author** → **Care pathways** → **Edit** *S61 test pathway* → **Add a questionnaire**:
   **EQ-5D-5L**, **Counted from** = *the operation*, **Days (− before)** = **-20**, **Open for
   (days)** = **2**, and tick **Flag if not answered**. Save.
3. Move the questionnaire step to **discharge**: the **Flag if not answered** tick **disappears**
   (only a questionnaire before the operation can be flagged). Put it back to the operation at **-20**
   with the tick on, and save.
   - **Then the same through the Days box (verification 1):** with the step at *the operation*, **-20**
     and the tick **on**, change only **Days (− before)** to **20**. The checkbox disappears here too.
     Take **Days** back to **-20**: the checkbox is back and **unticked** (the flag was dropped, not
     hidden). Tick it again and press **Save changes** — it **saves**, with no refusal naming the
     step. Before the fix, saving at +20 was refused by words about a step whose checkbox was no
     longer on the page.
4. As **Cara**, **New episode** at Hospital A1 for the same patient, procedure **S61 procedure**,
   planned date **22 days from today**.
5. **/qa/jobs** → **Run the jobs as of `<date 2 days from today>` at 21:00**. The Pathway card shows
   the questionnaire as **Due** and the patient gets the "how are you getting on?" text. **No flag.**
6. **Run the jobs as of `<date 5 days from today>` at 21:00** (past the 2-day window).
7. On the episode:
   - an **amber** badge at the top reads **Not answered: EQ-5D-5L** (the rules' flags are red; this
     one is orange/amber);
   - the **Flags** card lists it with **Clear**, and **its badge there is amber too** (the rules'
     are red), with the caption **Added automatically from the care pathway on `<when>`** — never
     *Added by the rule “”* (failure 3);
   - **General notes** say **Flag added from the pathway: Not answered: EQ-5D-5L (20 days before the
     operation).**
   - the questionnaire's own row says **Missed**.
8. The episode's row in the episode list also shows the amber badge.
9. Press **Clear**, give a reason ("rang the patient"), and send. The badge goes; the Flags card shows
   it struck through with who, when and why.
10. **Run the jobs as of `<date 9 days from today>` at 21:00**: the flag does **not** come back.

**Expected:** one amber flag, with its General notes line, cleared with a reason, never raised twice.

### T-07 — With PROMs off, the Pathway card still shows the pathway

1. As **Sam** → **Trust A** → turn **PROMs off** again for the trust (leave **Care pathways** on).
2. Open the episode from T-06 (or make a new one on **S61 procedure**).
3. The **Pathway** card is **still there**. It lists **The HQ**, **Message** and (if the episode has
   one) the questionnaire step marked **— not used at this hospital**, with the line *Not used at
   Hospital A1, which hasn't opted in: EQ-5D-5L …*.
4. The messages and the invite still work (run the jobs as in T-05 if you want to see it).

**Expected:** the card is the episode's pathway, not only its PROMs.

### T-08 — With Care pathways off, the invite goes at once and nothing else runs

1. As **Sam Superadmin** → **Trust A** → turn **Care pathways OFF** (for the trust), and turn
   **PROMs on** with **EQ-5D-5L** (so the questionnaire step still works).
2. As **Cara**, **New episode** at Hospital A1 for the same patient, procedure **S61 procedure**,
   planned date **20 days from today**.
3. On the episode:
   - the invite **went at once** (/qa/messages has the invitation; the button is **Resend invite**,
     with no blue line);
   - the **Pathway** card shows the **questionnaire step only** — no The HQ, no Message.
4. **/qa/jobs** → **Run the jobs as of `<date 6 days from today>` at 21:00**: the questionnaire is
   asked for (its own text goes), and **no pathway message** goes.
   **Careful with the dates** (report 1): with the planned date 20 days out, a questionnaire step at
   *20 days before the operation* falls **today**, so by day 6 its 2-day window has already shut and
   the questionnaire reads *Missed: the window closed before the patient could be asked*. Use a
   **planned date 32 days from today** for this case, so the step falls 12 days out, and run the jobs
   as of **12 days from today** for step 4.
5. **Run the jobs as of `<date 20 days from today>` at 21:00** (past the 2-day window): the
   questionnaire is **Missed** and there is **no flag**.
6. Turn **Care pathways back ON** for Trust A before the next case.

**Expected:** off, only the questionnaires run; the invite is as it always was.

### T-09 — The switch is the platform admin's

1. As **Ada Admin** (a whole-trust admin) → **Settings**: **Care pathways** is listed under the
   features but can't be changed (it's an opt-in, like PROMs and Files).
2. As **Sam Superadmin** → **Trust A** → a hospital: **Care pathways** can be set for **Hospital A2**
   on its own, and the trust's value is the default for both.
3. As **Bea Author** (Trust B) → her trust's **Care pathways** page works (reading pathways needs no
   switch), but a **new episode of hers never sends a pathway message** — Trust B has the switch off.

**Expected:** only the platform admin changes it.

### T-10 — The patient's opt-out stops the questionnaires only

1. Use the episode from T-06 (with PROMs on and a questionnaire step), or make one.
2. On the **Pathway** card press **Stop these questionnaires**, give a reason, and stop them.
3. The card shows **Questionnaires stopped by `<you>` …** and the questionnaire row is **Opted out**.
4. **Run the jobs as of the message step's day at 21:00** (`<planned date − 14 days>`): the
   **pathway's message still goes** (/qa/messages), and the General notes say so.
5. Press **Start these questionnaires again** with a reason: the refusals read **These questionnaires
   are already stopped** / **aren't stopped** if you press twice — they never say "follow-up".
6. Read the **General notes** for all of it (failure 4). Where the episode's only questionnaire is
   asked **before the operation**, they read **Questionnaire still waiting: now Opted out** and
   **Questionnaire open again** — never "PROMs follow-up". Then **Cancel** the episode: the line is
   **Questionnaire closed: the episode was cancelled**. (A questionnaire after **discharge** still
   reads *PROMs follow-up …*: that wording is right there, and R-04 covers it.)

**Expected:** the opt-out is about questionnaires; messages, tasks and the HQ carry on.

### T-11 — Refused paths for Send invite now

1. As **Cara**, make an episode on **S61 procedure** with a planned date **90 days from today** (the
   invite waits).
2. **Cancel** the episode (any reason). Open it again: there is no **Patient's invite** card at all
   (the episode is cancelled), and running the jobs as of the step's day sends **no invite**.
3. Make another waiting episode and **Archive** it (as **Alex Author**, who may): no invite card, and
   the jobs send nothing.
4. Make another waiting episode, then open it as **Val Clinician** (Hospital A2 only): she is
   refused. The refusal comes one level up, at the hospital, so the words are **You don't have
   access to this hospital** rather than "Episode not found" (report 1: that is a pass).
5. Open the same episode's URL as **Bea Author** (Trust B): she is refused in the same way.

**Expected:** a cancelled or archived episode never gets a pathway invite; another hospital's and
another trust's staff can't reach it.

### T-12 — Reload, deep links and the back button

1. Open an episode with a waiting invite, **reload** (F5): the blue invite line and the Pathway card
   come back the same.
2. Copy the episode's URL, open it in a new tab: the same.
3. From the episode, open **Care pathways**, press **Edit**, then the browser's **Back**: the page
   returns without a half-saved form.
4. Open `/o/<trust>/h/<hospital>/pathways` directly as **Cara Clinician** (a hospital clinician): the
   page says only super clinicians and admins of the whole trust can see it.

### T-13 — Phone size (390×844), the patient's side

Report 1 could not resize the window at all. If `resize_window` still does nothing, do the content
checks at whatever width you have, mark the case **Blocked** and say so — it is on Rahul's hand-check
list, not a failure.

1. Narrow the window to **390×844**.
2. Open the patient's link from /qa/messages (the invitation for one of the test patients), confirm
   the date of birth, and look at their home: nothing is cut off, and there is nothing about the
   pathway's messages (they are just texts and emails).
3. Read one of the pathway's **emails** in /qa/messages at that width: the words wrap and the link is
   whole.

### T-14 — The patient's sign-in link still works on a record with many episodes

Report 1 found one patient (*Pat61 Tester1230*, ten episodes) whose freshly sent invite link gave
**This link doesn't work** on the very first **Continue**. The builder looked the reported link up in
the database and **there is no such link row at all**, and nothing in the code ever deletes one — so
the most likely explanation is that the token was copied inaccurately (43 characters of
`A–Z a–z 0–9 - _`, where `l`/`I`/`1` and `O`/`0` look alike). Please settle it:

1. As **Cara**, make an episode for a patient who already has **several** episodes on **S61
   procedure** with a planned date **20 days from today** (so the invite goes at once).
2. Open **/qa/messages**, find that patient's **invitation**, and **click the link in the message**
   (don't retype it).
3. Press **Continue**, then enter the date of birth.

**Expected:** the date-of-birth screen, then the patient's home. If it still says *This link doesn't
work*, copy the **whole** message body into the report and say how many episodes the record has, and
whether any was cancelled or archived.

---

## Regression (earlier sessions, in the brief's order)

- **R-01 (S14/S16, the invite):** a procedure with **no** pathway (for example *Knee arthroscopy*) —
  a new episode's invite goes **at once**, as it always has, and the General notes say so.
- **R-02 (S16, reminders):** with the invite sent (R-01), **Run the jobs as of two days from today at
  21:00** — the patient gets a **reminder**, and the General notes list it.
- **R-03 (S43, the rules' flags):** a **rule's** flag must still be **red**, and its caption must
  still read *Added by the rule “…”*. Report 1 couldn't find an episode with one. To make one: as
  **Alex Author** open an HQ's **Rules**, give a rule an action that **adds a flag**, publish, then
  make an episode on that HQ, fill the HQ in as the patient and send it. If that is too long, say so
  and leave it Blocked — the amber side is covered by T-06.
- **R-04 (S58/S60, follow-ups after discharge):** with PROMs on, make an episode on **Total hip
  replacement**, admit and discharge it, and check the Pathway card schedules the 180-day
  questionnaires with a General notes line.
- **R-05 (S60, information and tasks on their day):** add an information step and a task step to
  *S61 test pathway*, make an episode with a planned date 20 days out, and run the jobs as of the
  information step's day: the video appears under **Information** on the patient's home, and the
  task appears in **Tasks**, where its caption reads **Added automatically from the care pathway**
  — never *Added by rule:* with nothing after it (failure 3). (Report 1: that the item shows on the
  patient's home can't be proved by moving the jobs' clock, because `shown_from` is compared with
  the hospital's real clock. Say so and move on.)
- **R-06 (S19/S60, procedures and pathways):** the **Procedures** page still lets Alex point a
  procedure at a pathway and retire one; a retired pathway stays on the procedures using it.

---

## Out of scope — don't report these

- **No repeating steps.** Rahul chose none (answers 3): a trust adds the step more than once.
- **No branching:** a step happens for everyone on the pathway, whatever the answers.
- **A pathway is the whole trust's**, never one hospital's, and an episode with **no procedure** has
  no pathway at all.
- **The privacy line on a message is a warning, not a check:** nothing refuses a message that names
  the operation.
- **A message is never retried.** If both the text and the email fail, the General notes say so and
  nothing tries again.
- **An un-archived episode's waiting invite isn't sent by the pathway** — staff press **Send invite
  now**. That is S22's own rule for invites.
- **"Send invite now" is on the Patient's invite card**, not on the Pathway card: the Pathway card
  shows the HQ step and the day it goes.
- **The settings group is still called "Messages for PROMs follow-ups"** though those messages now
  cover questionnaires before the operation too (its help text says so).
- **The episode page fetching a few endpoints twice on one load** (report 1, "found while exploring"
  4): React's development double-effect, pre-existing, every request a 200.
- **The pathway editor trimming leading spaces from a name** and keeping emoji (report 1): no problem.
- Anything about **AWS**, real texts or real emails: everything is captured locally.
