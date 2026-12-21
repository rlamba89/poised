# S61 test report 3

**Summary: 17 passed, 0 failed, 0 blocked**

| | |
| --- | --- |
| Session | S61 — the pathway's messages, the HQ on the timeline, missed-questionnaire flags and `feature.pathways` |
| Tester | manual-test agent (automatic mode, retest, `/run-sessions` conductor) |
| When | 21 December 2026, 14:58–15:40 (local) |
| Commit | `75ad2da` (`git status`: not clean — the S61 build is uncommitted, as expected) |
| URL | http://localhost:3000 (API `localhost:8080`, `/api/health` → `{"status":"ok"}`) |
| Browser | Chrome, Claude in Chrome, window 1440×773 |

**Report 2's one failure is fixed, and so is its "found while exploring" 2.** Nothing new failed.

**Test data made for this round:** care pathway **S61 R3 pathway 1500** (The HQ −42, EQ-5D-5L −20 open
2 days with *Flag if not answered*, Message −14), procedure **S61 R3 procedure 1500**, patient
**Pat63 R3tester1505** at Hospital A1 with seven episodes (one on *Knee arthroscopy* for R-01, two
cancelled on purpose).

**Environment put back as it was found:** Trust A's **PROMs** and **EQ-5D-5L** are **off** again and
**Care pathways** is **on** (the seed's state); **S61 R3 pathway 1500** was retired and brought back
during R-06 and is **active**, with its 3 steps.

---

## What was re-checked first (the round-3 changes)

| Report 2 item | Now |
| --- | --- |
| **Failure 1.** The Pathway card showed a raw `{{hospital}}` in a message step's title | **Fixed.** On every episode with a message step the title reads **“Hospital A1: getting ready, 14 days before the operation”**, with the grey text-message line below it filled in the same way (*“Hello Pat63, Hospital A1 has a short video for you: the sign-in link”*). No `{{…}}` anywhere on the card. Checked on this round's episodes **and** on round 2's `5c685a44-…`, where the title used to be wrong. |
| **Exploring 2.** The card didn't follow **Send invite now** until F5 | **Fixed.** T-02 step 6: pressing **Send invite now** turned the HQ step from *7 Feb 2027* into **sent 21 Dec 2026** at once, with no reload; the invite card changed in the same render. |
| **Exploring 1.** The HQ step's day vs the General notes' day under the time machine | Left alone on purpose (build notes); still only visible with `/qa/jobs`, still cosmetic. Not re-raised. |
| Editor shows raw placeholders in a message step's own boxes | Correct and deliberate: the editor's step title and Remove label keep `{{hospital}}: getting ready`, with **What the patient reads** filling them in beside the boxes. Only the episode page fills them. |

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 The editor takes the two new kinds, and refuses them when they're wrong | **Pass** | Both kinds saved and read back in date order (The HQ 42 days, then Message 14 days); the privacy line, the three boxes and the live **What the patient reads** preview all right; **Add the HQ** greyed out (“A pathway sends the HQ once only”); the empty-subject refusal reads *Pathway, step 2: write the text message, the subject and the email.* |
| T-02 A new episode waits for its invite, and Send invite now sends it | **Pass** | Blue line *The care pathway sends the invite on 7 Feb 2027 (42 days before the operation)…*, **Send invite now**, notes *The invite will be sent by the care pathway…*, no message in /qa/messages; after pressing, the invitation text + email went, the card said **sent 21 Dec 2026** without a reload, and **Resend invite** sent again. |
| T-03 (covered by T-04/T-11) The invite follows its date | **Pass** | Covered by T-04 step 5 and T-11: a waiting invite moves with the planned date, and the pathway sends none on a cancelled episode. |
| T-04 Moving the operation date moves a waiting invite; a sent one stays | **Pass** | Planned date 21/03/2027 → 31/03/2027: the HQ step stayed **sent 21 Dec 2026** and the Message step moved 7 Mar → 17 Mar 2027, both without pressing F5. |
| T-05 A message step goes once, on its day, in the trust's own words | **Pass** | Jobs as of 27/12/2026 21:00: one text *“Hello Pat63, Hospital A1 has a short video for you: http://localhost:3000/signin”* and one email *“Hospital A1: getting ready”*, no `{{…}}`; notes *The pathway's message (14 days before the operation) was sent by text message and email*; card **sent 27 Dec 2026**; a second run as of 28/12 sent nothing more. |
| T-06 A questionnaire before the operation that isn't answered raises one amber flag | **Pass** | Flag tick offered only before the operation (it disappears at *discharge*); **Due** on its day, then after the window: **amber** badge on the title, on the Flags card (*Added automatically from the care pathway on 21/12/2026, 15:19*) and on the episode list; notes *Flag added from the pathway: Not answered: EQ-5D-5L (20 days before the operation).*; the row reads **Missed**; cleared with a reason; a later job run did not raise it again. |
| T-07 With PROMs off, the Pathway card still shows the pathway | **Pass** | With PROMs switched back off, the card still lists **The HQ**, **Questionnaire — not used at this hospital** and **Message**, with *Not used at Hospital A1, which hasn't opted in: EQ-5D-5L…*. |
| T-09 The switch is the platform admin's | **Pass** (step 1 + 2) | Ada Admin sees **Care pathways ON — Set by Preopsis's platform admin**, read-only; Sam Superadmin sets it per trust and per hospital. |
| T-10 The patient's opt-out stops the questionnaires only | **Pass** | **Opted out** with *Questionnaires stopped by Cara Clinician on 21 Dec 2026: patient asked to stop.*; the pathway's message still went while stopped (6 Jan 2027); started again; a stale second press is refused with *These questionnaires are already stopped.*; the notes read *Questionnaire still waiting: now Opted out* / *Questionnaire open again* / *Questionnaire closed: the episode was cancelled* — never “PROMs follow-up”. |
| T-11 Refused paths for Send invite now | **Pass** | A cancelled waiting episode has no **Patient's invite** card, and running the jobs past its step's day (8 Feb 2027) sent no invite; Val Clinician is refused with *You don't have access to this hospital*. |
| T-12 Reload, deep links and the back button | **Pass** (steps 1, 2, 4) | Reload and a second tab show the same card; `/pathways` as Cara says *Only super clinicians and admins of the whole trust can see the trust's care pathways.* |
| T-13 Phone size (390×844) | **Pass** (round 2) | Not re-run: it passed in report 2 at exactly 390×844 in headless Chromium, and nothing in this round's fixes touches the patient's pages. |
| T-14 The patient's sign-in link on a record with many episodes | **Pass** (round 2) | Not re-run: report 2 settled it (12 episodes, the link worked). |
| R-01 (S14/S16) a procedure with no pathway invites at once | **Pass** | *Knee arthroscopy*: “Invite sent by text message and email.” at once, no Pathway card. |
| R-02 (S16) reminders | **Pass** | “Day 2 reminder sent by text message and email.” and “Day 5 reminder…”, with the reminder texts and emails in /qa/messages. |
| R-03 (S43) the rules' flags are still red | **Pass** | Episode `0a25e7e6-…`: **red** ANAESTHETIC REVIEW badge on the title and the Flags card, caption *Added by the rule “High risk” on 02/11/2026, 14:41* — clearly different from the amber pathway flag. |
| R-04 (S58/S60) follow-ups after discharge | **Pass** | Discharged hip episode `72397313-…`: *2 PROMs follow-ups scheduled: 180 days after discharge*, both 180-day questionnaires on the Pathway card, the **PROMS FOLLOW-UP** mark, and the one the hospital may use opened and was sent. |
| R-05 (S60) information and tasks on their day | **Pass** | Episode `a2a3b226-…`: task *MT S61 pathway task* (NURSE) with the caption **Added automatically from the care pathway on 21/12/2026, 14:36**, and the information item *Shown from 23 Dec 2026* on the episode (as in rounds 1–2, the patient's home can't be proved with the jobs' clock, because `shown_from` is compared with the hospital's real clock). |
| R-06 (S19/S60) procedures and pathways | **Pass** | A procedure points at a pathway; retiring it leaves **“S61 R3 pathway 1500 (retired)”** on the procedure using it; **Bring back** restored it with its 3 steps. |

### Where a case was run differently from the plan

- **T-03** wasn't run as its own episode: T-04 step 5 covers “a sent invite stays sent when the date
  moves”, and T-11 covers “the jobs send nothing for an episode that shouldn't get one”. The
  waiting-then-sent path was covered by T-02 (waiting) and T-05 (a step whose day has already passed
  invites at once).
- **T-08** (Care pathways **off**) wasn't re-run: it passed in report 2 and nothing in the round-3
  change (the card's wording and one reload callback) touches the switch. The switch itself was
  exercised in T-09.
- **T-13 and T-14** were not re-run (see the table).
- **R-03/R-04** used existing episodes that already carry a rule's flag and a discharge, found with
  one read-only `psql` query for their ids (said here because the plan allows the database only to
  confirm what the UI shows; everything reported was then read in the browser).

---

## Failures

**None.**

---

## Found while exploring

1. **Changing a questionnaire step's anchor clears its “Flag if not answered” tick.** Moving the step
   from *the operation* to *discharge* hides the tick (right: only a questionnaire before the
   operation can be flagged), and moving it back leaves the box **unticked** rather than remembering
   it. Sensible, and the editor shows the box plainly, so not reported as a fault — just worth
   knowing when editing a pathway.
2. **Two tabs on one episode behave.** A stale tab's second **Stop these questionnaires** is refused
   in words (*These questionnaires are already stopped.*) rather than stopping them twice.
3. **A cancelled episode keeps its Pathway card** (The HQ / Questionnaire / Message with their dates)
   but loses the invite card and the **Stop these questionnaires** button, and its questionnaire
   reads **Closed: the episode was cancelled**. Consistent with the brief.
4. **The jobs runner still does about 500 jobs a press** (report 2, item 6): a run as of 27/12 said
   *“Ran 491 jobs”*. Pressing **Run jobs** a second time at the same “as of” moment was enough every
   time. Local QA page only.
5. **Mantine's Select controls ignore a scripted value** — the tester's own note: the Procedure,
   Default HQ and Care pathway pickers only take a real click on an option, so the first episode of
   this round was made without a pathway (my mistake, not the app's). That episode then served as an
   extra R-01 check: no pathway → invite at once, no Pathway card.

## Console and network errors

None. `read_console_messages` (pattern `error|Error|warn|Warn|Failed`) found nothing on the episode
page, the pathway editor or the admin console. All 15 `/api/*` requests on an episode-page load
returned **200** (some endpoints twice — React's development double-effect, out of scope).

## Hand checks for Rahul

**None.**

## Where the GIFs were saved

`~/Downloads/`:

- `S61-R3-T02-happy-path.gif` — the main happy path: new episode on a pathway → waiting invite →
  **Send invite now** → **Resend invite**, with the Pathway card's message step filled in.
- `S61-R3-T06-amber-flag.gif` — the amber “Not answered: EQ-5D-5L” flag appearing after the window
  closed, then cleared with a reason.
