# S60 test report 1: the care-pathway timeline

**Summary: 13 passed, 2 failed, 2 blocked**

| | |
| --- | --- |
| Tester | manual-test (automatic mode) |
| When | 15 December 2026, 14:20–17:30 (machine time; India, London is 5½ h behind) |
| Commit | `b011401` (`git status`: not clean — the S60 working tree the conductor is testing) |
| App | http://localhost:3000 (web) + :8080 (API), `make dev`, Chrome |
| Setup | PROMs, EQ-5D-5L, Oxford Hip Score and Oxford Knee Score switched **on for Trust A** in the console as Sam Superadmin (setup step 1). |

**Test data made for this round** (all at Trust A / Hospital A1):

- patients `MTS60 Alpha Hipson1430`, `MTS60 Bravo Hipson1510`, `MTS60 Charlie Hipson1520`,
  `MTS60 Delta Kneeson1710`, `MTS60 Echo Nopath1745`;
- pathways `MT S60 1730 Checks`, `MT S60 1800 Minus`; procedure `MT S60 1745 No pathway`.
- As the plan directs, the seeded pathway **Total hip replacement** now has 7 steps and its task
  reads **Ring the patient twice**, and the procedure **Total knee replacement** points at the
  **Total hip replacement** pathway (T-08 left it that way).

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 Pathway reads back, a step of each kind added | **Pass** | Every step saved and read back in date order. Found **F1** while doing step 4. |
| T-02 A new episode lists the steps with their dates | **Pass** | 21 Dec 2026 / shown from 28 Dec 2026 / Waits for discharge, exactly as the plan predicts. |
| T-03 A questionnaire before the operation opens on its day | **Pass** | Not due → Due on the day; a text and an email went. Their **wording** is wrong: **F2**, **F3**. |
| T-04 Information appears on its day, quietly | **Pass** | Not listed before its day; listed after the date moved; no new message. |
| T-05 Moving / clearing the operation date | **Pass** | Steps move, clearing makes them wait, the asked-for form keeps its own date. Wording: **F7**, **F8**. |
| T-06 Discharge: the task appears once | **Fail** | Steps 1,2,4–8 pass. **Step 3 fails**: the General note is **F4**. Also **F5**. |
| T-07 The patient's opt-out stops the questionnaires only | **Pass** | Questionnaires Opted out; the task and the video stayed; resume brought them back. |
| T-08 A pathway is the trust's library | **Pass** | Shared, change reaches new episodes only, retire/bring back behave. |
| T-09 Refused paths | **Fail** | 1, 2, 3 and 4 all pass. **5 fails on wording**: **F6**. Also **F10**. |
| T-10 An older episode keeps its PROMs steps | **Pass** | `MTS59 G Etapat` (13 Dec) still lists its two baselines and its two 7-days-after-discharge forms. |
| T-11 Phone size (390×844) | **Blocked** | The browser window will not resize in this environment — hand check for Rahul. |
| R-01 A procedure with no pathway | **Pass** | Saves; its episode has no Pathway card at all. |
| R-02 Information added and removed by hand | **Pass** | Hand-added item has no "Shown from"; the step's item stays removed after a date change. **F11** on refresh. |
| R-03 The baseline with the HQ | **Pass** | "EQ-5D-5L is sent too." on Send; the result was stored (index 0.604). |
| R-04 The follow-ups after discharge | **Pass** | See the note under the table. |
| R-05 The Results table | **Pass** | `MTS59 G`: Oxford Hip 48 → 40, "8 worse than baseline", red **Much worse**. |
| R-06 A task by hand | **Blocked** | The Tasks panel's **Team** menu is empty at Hospital A1, so no task can be added by hand — **F12**. |

**About R-04.** `MTS60 Charlie`'s follow-ups are due 11 Jun 2027, and running the jobs that far ahead
would auto-archive a large part of this test database, so I did not time-travel 180 days. Instead I
checked the same machinery two other ways: T-03 (the job opened a dated questionnaire on its day and
sent **one** text and **one** email), and `MTS59 G Etapat`, whose General notes read
"EQ-5D-5L (7 days after discharge) opened.", "Oxford Hip Score (7 days after discharge) opened." and
"The follow-up message for EQ-5D-5L (7 days after discharge) and Oxford Hip Score (7 days after
discharge) **was sent by text message and email**" — one message covering both forms, as S58 intends.

---

## Failures, worst first

### F1 — Major — Typing a negative "Days" over the existing value silently saves **0**

**Where:** Care pathways → Add a pathway / Edit, any step's **Days (− before)** box.
**Signed in as:** Alex Author. **URL:** `/o/…/h/…/pathways`.

**Steps**

1. Add or edit a pathway; add a questionnaire step and set **Counted from** = *the operation*
   (the box then holds `-7`).
2. Select the contents of **Days (− before)** (triple-click, or ⌘A) and type `-14`.

**Expected:** the box reads `-14` and the grey line reads "14 days before the operation".
**Actual:** the box reads **`014`** and the line reads **"on the day of the operation"**. Pressing
**Add pathway / Save changes** saves the step with **days = 0**. Re-opening the pathway confirms it:
`MT S60 1800 Minus` holds *EQ-5D-5L, the operation, 0, "on the day of the operation"* although `-14`
was typed. The same happens with `-20` → `020`, and with `-10` → `010`.

A clinician changing "7 days before the operation" to "14 days before the operation" therefore
schedules the questionnaire **on the day of the operation** with no message of any kind. Nothing in
the form or in the saved pathway shows what they meant.

**Workaround that does work:** clear the box first (select, Backspace) and then type `-14`; the minus
is kept. So the bug is only in replacing a selection.

**GIF:** `~/Downloads/S60-F1-minus-days.gif` (also visible in `~/Downloads/S60-T01.gif`).

---

### F2 — Major — A questionnaire asked **before** the operation tells the patient it is about life **after** their operation

**Where:** the text and the email the job sends when a `the operation`-anchored questionnaire opens.
**Steps:** T-03 — a step "EQ-5D-5L, 14 days before the operation" on `MTS60 Alpha Hipson1430`
(operation 4 Jan 2027); run the jobs as of 21 Dec 2026 21:00; open **/qa/messages**.

**Actual (email, word for word):**

> Subject: **Hospital A1: how are you getting on?**
> Hello MTS60 Alpha,
> Hospital A1 would like to know how you are getting on **since your operation**. Please sign in and
> answer a few short questions: …

**Expected:** something that makes sense two weeks *before* the operation. The patient has not had
their operation. The text message is less wrong ("how you are getting on") but still reads as recovery.

S58's `templates.promsDue*` are being used for every anchor. The out-of-scope list rules out
*messages for a step* (a video, or the HQ sent by the timeline) as S61, but this message is sent by
this session's own pre-operative questionnaire step, and T-03 step 5 asks for it, so I am reporting it.

---

### F3 — Major — That same message points the patient at a button they do not have

**Same message as F2.** It ends:

> If you would rather not answer any more of these, sign in and choose **Stop these follow-up
> questionnaires**.

I signed in as that patient (`/home`, date of birth 17/5/1980) and scrolled the whole page: there is
**no** "Stop these follow-up questionnaires" anywhere, because the episode has no open
after-discharge follow-up yet (build note 6 keeps the patient's button to recovery only). So the
patient is told to do something the app does not let them do, and there is no other way for them to
opt out.

---

### F4 — Minor — The discharge's General note miscounts, and says something was removed

**Where:** T-06 step 3, `MTS60 Charlie Hipson1520` (procedure *Total hip replacement*, pathway with a
14-days-before-the-operation questionnaire, two 180-day follow-ups and one task).
**Steps:** create the episode with the planned date 2 days ago → Send the HQ → Admitted → Discharged
(discharge date 13/12/2026).

**Expected (the plan):** `2 PROMs follow-ups scheduled: 180 days after discharge`.
**Actual:**

> **PROMs follow-up removed with the discharge. 3 questionnaires scheduled: 14 days before the
> operation and 180 days after discharge** | Automatic on 15/12/2026, 16:54

Three things are wrong: nothing was removed; the 14-days-before-the-operation questionnaire was
scheduled when the episode was made (there is already a note saying so) and the discharge did not
schedule it; and so the count of 3 is wrong — the discharge made 2 forms.

On a pathway with only after-discharge steps the note is right (`MTS59 G Etapat` reads
"2 PROMs follow-ups scheduled: 7 days after discharge"), so it is the pre-operative step that breaks it.

---

### F5 — Minor — A discharge revives a questionnaire that was already **Missed**, and the "missed" note is written twice

**Same episode as F4.** Its 14-days-before-the-operation questionnaire fell on 29 Nov 2026, so the
job marked it Missed almost at once:

> EQ-5D-5L (14 days before the operation) missed: the window closed before the patient could be asked
> | Automatic on 15/12/2026, **16:50**

Discharging the episode at 16:54 put that same form back to **Not due** (the card read "Due 29 Nov
2026, open until 12 Dec 2026 — NOT DUE"), and the next job run marked it Missed again and wrote the
identical note a second time:

> …missed: the window closed before the patient could be asked | Automatic on 15/12/2026, **16:54**

Nothing about that step changed — its anchor is the operation, and the operation date did not move.
A status change should not reset a questionnaire that is already finished with.

---

### F6 — Minor — The stale-save message on a care pathway talks about an **episode**

**Steps:** T-09 case 5. Open the same pathway's **Edit** in two tabs, save in the first, then save in
the second.

**Expected:** words that say someone else saved first.
**Actual:** the save is correctly refused, but the message reads:

> **This episode changed since you opened it.** Reload to see the latest; your change was not saved.

There is no episode on this page. (Everything else in T-09 is right: the four step messages are
"Pathway, step 1: the days must be from 730 before to 730 after.", "…the window must be from 1 to 90
days.", "Pathway, step 2: enter what the task says.", "Pathway, step 3: the same as step 1.", nothing
is saved while a message shows, and the duplicate name is refused with "The trust already has a
pathway with this name (retired ones included).")

---

### F7 — Minor — General notes call a pre-operative questionnaire a "PROMs follow-up"

**Steps:** T-05, `MTS60 Bravo Hipson1510`. Change or clear the planned procedure date.

> **PROMs follow-up removed with the change of dates.** Questionnaire scheduled: 14 days before the operation
> **PROMs follow-up removed with the change of dates.** 1 video or leaflet no longer in the pathway, so it was taken out of the patient's Information

Nothing in that episode is a PROMs follow-up at that point — these are steps before the operation and
an information item. The dates in the same notes are written ISO-style ("Planned procedure date set
to 2027-02-13") while the rest of the app writes 13/02/2027.

The tester page **/qa/jobs** has the same slip: after opening the pre-operative questionnaire it
reported "…, **1 PROMs follow-up asked for**".

---

### F8 — Cosmetic — The Pathway card's date for a questionnaire already asked for moves, while the form keeps its real date

`MTS60 Alpha`: the questionnaire was asked for on 21 Dec 2026. Bringing the operation forward to
18 Dec 2026 left the form card correctly reading "**Asked 21 Dec 2026**, open until 3 Jan 2027", but
the Pathway line above it then read "EQ-5D-5L, 14 days before the operation — **4 Dec 2026**". Two
different dates for the same thing on one screen; the line reads as if the patient was asked in the past.

---

### F9 — Cosmetic — A with-the-HQ step reads "— Waits"

On every episode's Pathway card the two baseline steps read:

> QUESTIONNAIRE EQ-5D-5L, with the HQ **— Waits**

They are not waiting for anything: they are in the patient's HQ now, and the cards just below say
"before the operation / Not started / Fill in for the patient". The pathway editor's own grey line
says "with the HQ". The other steps say what they wait for ("Waits for discharge", "Waits for the
operation date"), so a bare "Waits" reads as a fourth, unexplained state.

---

### F10 — Cosmetic — The validation message's step number is not the order the steps are shown in

In T-09 case 3, with a task card drawn **first** (2 days after discharge) and a questionnaire card
**second** (180 days after discharge), the empty task gave "Pathway, **step 2**: enter what the task
says." A clinician counting the cards looks at the questionnaire.

---

### F11 — Cosmetic — Removing an information item leaves its step on the Pathway card until a reload

R-02. After **Remove** on "Example: Your anaesthetic explained", *Information for the patient* went to
"None." at once, but the **Pathway** card above still listed
"INFORMATION Example: Your anaesthetic explained, 7 days before the operation — shown from 11 Dec 2026".
Reloading the page cleared it, and the step stays gone after a date change, so only the live view is stale.

---

### F12 — Minor (blocks R-06) — A task cannot be added by hand at Hospital A1: the Team menu is empty

**Steps:** any episode at Hospital A1 → **Tasks** → **Add task** → type a title → open **Team**.
The menu opens nothing (clicks, and ArrowDown on the focused field, show no options), so **Add task**
can only answer "Choose the team." and no task can ever be saved by hand.

The same episode's pathway task step happily created a task for the **Nurse** team minutes earlier,
and the pathway editor's own Team menu offers "Nurse team". So the pathway can give a hospital a team
that the hospital's own Tasks panel does not know about. This may well pre-date S60 (`make seed`
leaves hospitals with no settings), but it is what stops R-06 from running.

---

## Found while exploring

- **Cross-trust URL is refused.** As Alex (Trust A), `/o/<Trust B>/h/<Hospital B1>/pathways` →
  "You don't have access to this hospital". Good.
- **A whitespace-only pathway name** is refused with "Enter the pathway's name." Good.
- **Check-ins are offered in a questionnaire step's menu** (two left over from an earlier MT run:
  "Check-in: MT S56 1530 Recovery at 7 days", "Check-in: MT S56 1810 Clinician retest"). The plan
  expected none to exist; the menu itself behaves as the brief describes.
- **The patient's home heading "One more short questionnaire"** is shown above *two* rows (EQ-5D-5L
  SENT and Oxford Hip Score with a Start button). It is arguably counting only the one left to do,
  but it reads oddly next to two items.
- **`MTS59 G Etapat`** still carries its S59 PROMs task ("Task added from the PROMs results for the
  Anaesthetist team: Oxford Hip Score fell by 8 since baseline.") and shows the **PROMS FOLLOW-UP**
  badge — S58/S59 are undisturbed by the migration.
- **Auto-triage still works end to end**: sending `MTS60 Charlie`'s HQ moved it straight to Ready for
  admission by the rule "Low risk", which is how the discharge in T-06 was reached.

## Hand checks for Rahul

1. **T-11, phone size (390×844).** `resize_window` reports success but the window and the page
   viewport stay at 1512×805, so I could not look at the patient's home, Information or an open
   questionnaire at phone width. Please check it by hand (or with Playwright at 390×844).
2. **R-06, a task added by hand**, once a hospital with teams exists — see **F12**.

## Console and network

No console errors or warnings at any point. Every `/api/…` request on the episode page and the
pathways page came back **200**; no 4xx or 5xx that a case did not ask for. (The episode page fetches
`/episodes/{id}`, `/hq`, `/tasks` and `/information` twice each on load — React's development
double-render, not a fault.)

## GIFs

- `~/Downloads/S60-T01.gif` — T-01, the main happy path: reading the migrated pathway and adding a
  questionnaire, an information item and a task. (It also shows **F1** happening.)
- `~/Downloads/S60-F1-minus-days.gif` — **F1** on its own: typing `-14` over the selection gives
  `014`, "on the day of the operation", and saves as 0.
