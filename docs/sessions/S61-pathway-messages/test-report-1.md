# S61 test report 1

**Summary: 13 passed, 4 failed, 2 blocked**

| | |
| --- | --- |
| Session | S61 — the pathway's messages, the HQ on the timeline, missed-questionnaire flags and `feature.pathways` |
| Tester | manual-test agent (automatic mode, `/run-sessions` conductor) |
| When | 21 December 2026, 12:13–13:20 (local) |
| Commit | `75ad2da` (`git status`: not clean — the S61 build is uncommitted, as expected) |
| URL | http://localhost:3000 (API `localhost:8080`, `/api/health` → `{"status":"ok"}`) |
| Browser | Chrome, Claude in Chrome, window 1512×861 |

**Test data made for this round:** care pathway **S61 test pathway**, procedure **S61 procedure** (Trust A);
pathway **S61 B pathway**, procedure **S61 B procedure** (Trust B); patients **Pat61 Tester1230**,
**Nopath61 Rtester1300**, **Info61 Stester1310** (Hospital A1) and **Bpat61 Btester1230** (Hospital B1).

**Environment put back as it was found:** Trust A's **PROMs** and **EQ-5D-5L** are **off** again and
**Care pathways** is **on** (the seed's state); Hospital A2's Care pathways is back to *Follow trust*;
**S61 test pathway** was retired and brought back during R-06 and is **active**.

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 The editor takes the two new kinds, and refuses them when they're wrong | **Pass** | Both kinds save and read back in date order; all three refusals word for word. |
| T-02 A new episode waits for its invite, and Send invite now sends it | **Fail** | Everything right except the Pathway card, which says the HQ step was **"sent 7 Feb 2027"** for an invite sent today. |
| T-03 The invite waits for a date that isn't known, then follows it | **Pass** | Waits, moves with the date, goes once on its day, never twice. |
| T-04 Moving the operation date moves a waiting invite; a sent one stays | **Fail** | The Pathway card keeps the **old** dates until the page is reloaded; and a sent HQ step shows the step's recomputed date after "sent". |
| T-05 A message step goes once, on its day, in the trust's own words | **Pass** | One text and one email, the pathway's words, no `{{…}}` left, not sent again. |
| T-06 A questionnaire before the operation that isn't answered raises one amber flag | **Fail** | The flag, its notes, Clear-with-a-reason and "never twice" are all right; but the **Flags card badge is red**, not amber, and its caption reads **`Added by the rule “”`**. |
| T-07 With PROMs off, the Pathway card still shows the pathway | **Pass** | Card kept; the questionnaire step reads "— not used at this hospital" with the explanatory line. |
| T-08 With Care pathways off, the invite goes at once and nothing else runs | **Pass** | Invite at once, questionnaire step only, questionnaires still run, no pathway message, no flag. (Step 4 needed an extra episode — see the note below.) |
| T-09 The switch is the platform admin's | **Pass** | Read-only for Ada; settable per hospital by Sam; Bea's page reads; Trust B's episode gets no pathway message. |
| T-10 The patient's opt-out stops the questionnaires only | **Fail** | The behaviour and both refusals are right, but the General notes still say **"PROMs follow-up still waiting / open again"** about a questionnaire asked **before** the operation. |
| T-11 Refused paths for Send invite now | **Pass** | No invite card and no pathway invite on a cancelled or archived episode; Val and Bea refused. |
| T-12 Reload, deep links and the back button | **Pass** | Reload, second tab, Back, and the deep-link refusal for a hospital clinician. |
| T-13 Phone size (390×844), the patient's side | **Blocked** | The window could not be resized (see "Hand checks"). The content checks were done at desktop width and passed. |
| R-01 (S14/S16) a procedure with no pathway invites at once | **Pass** | *Knee arthroscopy*: "Invite sent by text message and email.", no Pathway card. |
| R-02 (S16) reminders | **Pass** | "Day 2 reminder sent by text message and email." |
| R-03 (S43) the rules' flags are still red, cleared with a reason | **Blocked** | No episode carrying a **rule's** flag could be found in the seeded or left-over data. |
| R-04 (S58/S60) follow-ups after discharge | **Pass** | Checked on an existing discharged episode (see the note below). |
| R-05 (S60) information and tasks on their day | **Pass** | The task was made on its day; the information item is scheduled. One wrong label — see failure 3. |
| R-06 (S19/S60) procedures and pathways | **Pass** | A procedure points at a pathway; a retired pathway stays on the procedures using it ("S61 test pathway (retired)"). |

### Where a case was run differently from the plan

- **T-08 step 4.** With a planned date 20 days out the questionnaire step (20 days *before* the
  operation) falls **today**, so by "6 days from today" its 2-day window had already closed and the
  questionnaire was marked *"Missed: the window closed before the patient could be asked"* instead of
  being asked. I made a second episode with a planned date 32 days out so the step fell on 2 Jan
  2027, and then the questionnaire **was** opened and asked with care pathways off, and still **no
  pathway message** went. The arithmetic in the plan is what needs correcting, not the code.
- **T-11 steps 4–5.** Val Clinician and Bea Author get **"You don't have access to this hospital"**
  rather than "Episode not found" — the refusal happens one level up, at the hospital. Treated as a
  pass.
- **R-04.** Rather than drive a new episode all the way to Discharged, I used an existing discharged
  episode (*MTS58R5 G Filepat*, Total hip replacement) from the **PROMs follow-up** worklist: the
  Pathway card lists both 180-day questionnaires, the General notes say *"PROMs follow-ups scheduled:
  180 and 180 days after discharge"*, the Results table and the worklist all read correctly.
- **R-05.** The task step's task was made on its day and the information item is on the episode with
  *"Shown from 23 Dec 2026"*. That the item **appears on the patient's home** could not be proved,
  because `shown_from` is compared with the hospital's real clock and the jobs' "as of" date does not
  move it.

---

## Failures, worst first

### 1. The Pathway card says a step was "sent" on the step's own date, not the day it went — Minor (wrong data on the episode page)

**Where:** the **Pathway** card on the episode page, the HQ step and the message step.

**Steps:**
1. As **Cara Clinician**, new episode at Hospital A1 for a new patient, procedure **S61 procedure**,
   planned procedure date **21/03/2027** (90 days out).
2. Press **Send invite now** (today, 21 Dec 2026). The green line says *Invite sent by text message
   and email*, the General notes say *Invite sent by text message and email | Cara Clinician on
   21/12/2026, 12:22*.
3. Reload and read the Pathway card.

**Expected (test plan T-02 step 6):** the HQ step says **sent `<today>`**.
**Actual:** *"Send the HQ, 42 days before the operation — **sent 7 Feb 2027**"* — the step's own
scheduled day, with the word "sent" in front of it, i.e. a date seven weeks in the future.

It gets worse when the operation date then moves (T-04 step 5): after changing the planned date from
20/04/2027 to 31/03/2027 the same already-sent step re-reads **"sent 17 Feb 2027"**. The same applies
to a message step: in T-07 the card said *"sent 29 Dec 2026"* for a message the General notes record
as sent at *30/12/2026, 21:00*.

A clinician reading the episode is told the patient was written to on a day that may be in the future
and that changes when an unrelated date is edited. The card should show the day the step's message
actually went (as the invite card and the General notes do), or just say "sent".

**URL:** `/o/…fa/h/…0a/episodes/c0ad2c5d-eeca-4736-a1bd-bef8a9cc3df6` (and
`e97e986e-e524-49b2-94d6-81c54b751c92`), signed in as Cara Clinician.
**GIF:** `S61-T02-happy-path.gif`.

### 2. The Pathway card doesn't follow a date change until the page is reloaded — Minor

**Steps:**
1. Open an episode on **S61 procedure** with a waiting invite and planned date **20/04/2027**. The
   Pathway card reads *The HQ … — 7 Feb 2027* and *Message … — 7 Mar 2027* (from the earlier date).
2. **Edit procedure and dates** → planned date **20/04/2027** → **Save**.

**Expected (T-04 step 4):** the invite line **and** the Pathway card's steps show the new dates.
**Actual:** the blue invite line updates at once to *9 Mar 2027*, but the Pathway card still shows
**7 Feb 2027 / 7 Mar 2027**. Pressing F5 shows the right dates. The card is loaded from its own
request (`GET …/episodes/{eid}/proms`) and isn't re-fetched after the episode PATCH.

**URL:** `/o/…fa/h/…0a/episodes/e97e986e-e524-49b2-94d6-81c54b751c92`, as Cara Clinician.
**GIF:** `S61-T04-pathway-card-stale.gif`.

### 3. A pathway step's flag and task are labelled as a rule's, with an empty rule name — Minor

**Steps:** T-06 — a flagged questionnaire step whose window closes unanswered.

- The badge beside the patient's name **is** amber ✅, and the episode list row's badge is amber ✅.
- The **Flags** card's own badge is **red**, the same red the rules' flags use, so on the card the two
  kinds are indistinguishable (the brief: "the web shows them amber rather than red").
- Its caption reads **`Added by the rule “” on 21/12/2026, 12:36`** — a pathway step's flag has no
  rule, so the name comes out empty and the sentence is wrong.
- The same wording appears for a **task step** (R-05): the Tasks panel shows
  **`Added by rule: on 21/12/2026, 13:10`** for *MT S61 pathway task*, which was created by the
  pathway's task step. (S59 set the precedent of naming the source: "Added automatically from the
  PROMs results".)

**URL:** `/o/…fa/h/…0a/episodes/c68e7624-0a10-499a-8114-df5f179aba9a` (flag) and
`…/15639906-641a-44de-84e5-78f0c8f19a72` (task), as Cara Clinician.
**GIF:** `S61-T06-flag-card.gif`.

### 4. The General notes still say "PROMs follow-up" for questionnaires before the operation — Minor

S61's build notes list the four "follow-up questionnaires" strings that were put right; these
General notes lines were missed. On an episode whose only questionnaire is **20 days before the
operation**:

- stopping them writes **"Questionnaires stopped: patient asked us to stop. PROMs follow-up still
  waiting: now Opted out"**;
- starting them again writes **"Questionnaires started again: patient changed their mind. PROMs
  follow-up open again"**;
- cancelling the episode writes **"PROMs follow-up closed: the episode was cancelled"**, and
  archiving **"PROMs follow-up closed: the episode was archived"**.

The buttons, the panel and both refusals ("These questionnaires are already stopped." / "These
questionnaires aren't stopped.") are right — only these automatic notes still say "follow-up" about a
questionnaire asked a fortnight **before** the operation, which is exactly what S60's test report 1
asked to be removed from the patient-facing wording.

**URL:** `/o/…fa/h/…0a/episodes/d6925bfa-491c-41b6-bd6c-d48e4bf14e78`, as Cara Clinician.

---

## Found while exploring

1. **The Pathway card shows a message step's words with the placeholders unfilled** —
   *"{{hospital}}: getting ready, 14 days before the operation"* and *"Hello {{firstName}},
   {{hospital}} has a short video for you: {{link}}"*. The build notes say the words are on the card
   "so a clinician reading the episode can see what the patient has"; the editor's own preview fills
   them in ("Hello Pat, Hospital A1 …"), the card does not. **Cosmetic/Minor.**
2. **A patient whose record has many episodes could not sign in.** *Pat61 Tester1230* (10 episodes,
   one cancelled, one archived, several moved through time by the jobs page) gets **"This link
   doesn't work"** on the very first press of **Continue** on a freshly sent invite link, before the
   date-of-birth screen. Pressing **Reset sign-in limits** on `/qa/messages` made no difference.
   A brand-new patient's link works normally, a Trust B patient's works, and I checked that
   **cancelling one episode on its own does not do it** (made a patient with two episodes, cancelled
   one, resent on the other — the link still worked). So the trigger is something else about that
   record. Worth a look: it is patient-facing and would lock someone out. **Major if real** — may be
   pre-existing rather than S61's, and may be a per-account rate limit the QA reset doesn't clear.
   Repro URL: `http://localhost:3000/i/WF8ZpMdrWEPXw-5xf1VCDiOwZR55OHx9ldc0-FL9tLo`.
3. **Double-clicking "Send invite now" sends once.** One `POST …/send-invite` (200) for a
   double-click; the button is properly guarded. ✅
4. **The episode page fetches several endpoints twice** on one load (`…/episodes/{eid}`, `…/hq`,
   `…/tasks`, `…/information` each appear twice in the network log). All 200; probably a React
   double-effect, and probably pre-existing. **Cosmetic.**
5. **The pathway editor's leading spaces are trimmed** on the name ("   MT S61 odd 🚑 pathway" saved
   as typed minus the leading spaces), and emoji are kept. No problem found.
6. **The editor re-sorts the step cards live as you type a day**, so a refusal names the step by its
   *new* position. T-01 step 7 expects "Pathway, step 1"; with the HQ at +5 days the HQ card had
   moved to second place, and the message read **"Pathway, step 2: the HQ is sent before the
   operation, so choose the operation or earlier."** That is right (the plan's "step 1" assumed the
   old order), but it is worth knowing when reading the wording.

## Console and network errors

None. `read_console_messages` (pattern `error|Error|warn|Warn`) found nothing on the episode page,
the pathway editor or the patient's home, and every `/api/*` request observed returned **200**.

## Hand checks for Rahul

1. **Phone size (T-13 steps 1–3).** `resize_window` reports success but the Chrome window stays
   1512×861 (`window.innerWidth` confirms it), and toggling fullscreen didn't help, so the patient's
   home and the pathway emails could not be looked at at **390×844**. Please check by hand that
   nothing is cut off and that an email's words wrap with the link whole.
2. **R-03, the rules' flags.** No episode with a **rule's** flag exists in the current data, so
   "still red, still asks for a reason" couldn't be re-checked. (The Clear-with-a-reason flow itself
   was exercised in T-06 and works: badge goes, the Flags card shows it struck through with who, when
   and why.)

## Where the GIFs were saved

`~/Downloads/`:

- `S61-T02-happy-path.gif` — the main happy path: new episode → waiting invite → **Send invite now**
  → **Resend invite** (also shows failure 1).
- `S61-T04-pathway-card-stale.gif` — failure 2, the Pathway card keeping the old dates.
- `S61-T06-flag-card.gif` — failure 3, the amber badge beside the patient's name next to the red one
  on the Flags card with `Added by the rule “”`.
