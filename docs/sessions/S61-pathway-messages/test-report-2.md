# S61 test report 2

**Summary: 19 passed, 1 failed, 0 blocked**

| | |
| --- | --- |
| Session | S61 — the pathway's messages, the HQ on the timeline, missed-questionnaire flags and `feature.pathways` |
| Tester | manual-test agent (automatic mode, retest, `/run-sessions` conductor) |
| When | 21 December 2026, 13:41–14:55 (local) |
| Commit | `75ad2da` (`git status`: not clean — the S61 build is uncommitted, as expected) |
| URL | http://localhost:3000 (API `localhost:8080`, `/api/health` → `{"status":"ok"}`) |
| Browser | Chrome, Claude in Chrome, window 900×557; the phone-size case in headless Chromium at 390×844 |

**All four failures from report 1 are fixed.** One new (small) problem is left, and it is the other half of
report 1's "found while exploring" 1.

**Test data made for this round:** care pathway **S61 R2 pathway** (The HQ −42, EQ-5D-5L −20 with
*Flag if not answered*, Message −14), procedure **S61 R2 procedure**; patients **Pat62 R2tester1345**
(12 episodes) and **Nopath62 R2tester1435** at Hospital A1; one Trust B episode for the existing
**Bpat61 Btester1230**. Round 1's **S61 test pathway** / **S61 procedure** were reused for R-05.

**Environment put back as it was found:** Trust A's **PROMs** and **EQ-5D-5L** are **off** again and
**Care pathways** is **on** (the seed's state); Hospital A2's Care pathways is back to *Follow trust*;
**S61 R2 pathway** was retired and brought back during R-06 and is **active**, with its 3 steps.

---

## What was re-checked first (the round-2 changes)

| Report 1 failure | Now |
| --- | --- |
| **1.** The Pathway card said a step was "sent" on the step's own date | **Fixed.** T-02 step 6: the HQ step reads *sent 21 Dec 2026* (today) for an invite pressed today. T-04 step 5: after moving the planned date from 20/04/2027 to 31/03/2027 it still reads *sent 21 Dec 2026*. T-05 step 7: the message step reads *sent 27 Dec 2026* — the day the jobs ran as of, matching the General notes. |
| **2.** The Pathway card kept the old dates until F5 | **Fixed.** T-04 step 4: saving a new planned date moved the invite line **and** both Pathway steps at once (7 Feb → 9 Mar 2027, 7 Mar → 6 Apr 2027); F5 showed the same. |
| **3.** A pathway step's flag/task was labelled as a rule's with an empty name | **Fixed.** T-06 step 7: the Flags card badge is **amber**, caption *Added automatically from the care pathway on …*. R-05: the task's caption is *Added automatically from the care pathway on …*. R-03 confirms a **rule's** flag is still **red** with *Added by the rule "High risk"*. |
| **4.** The General notes said "PROMs follow-up" for a questionnaire before the operation | **Fixed.** T-10: *Questionnaire still waiting: now Opted out*, *Questionnaire open again*, *Questionnaire closed: the episode was cancelled*. Both refusals read *These questionnaires are already stopped.* / *These questionnaires aren't stopped.* |
| **T-14** (the sign-in that failed in report 1) | **Does not reproduce** — see T-14. |
| **T-13** (phone size, blocked in report 1) | **Done** at exactly 390×844 — see T-13. |

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 The editor takes the two new kinds, and refuses them when they're wrong | **Pass** | Both kinds save and read back in date order; all three refusals word for word (step **2** each time, matching the card order on screen). |
| T-02 A new episode waits for its invite, and Send invite now sends it | **Fail** | Everything right (blue line, button, notes, no message, *sent 21 Dec 2026*, Resend) **except** step 3: the message step's **title** on the Pathway card still reads `{{hospital}}: getting ready`. |
| T-03 The invite waits for a date that isn't known, then follows it | **Pass** | Waits, moves to 29 Dec 2026, goes once on its day by the care pathway, never twice. |
| T-04 Moving the operation date moves a waiting invite; a sent one stays | **Pass** | The card follows the date **without a reload**; a sent HQ step keeps its real send date. |
| T-05 A message step goes once, on its day, in the trust's own words | **Pass** | One text and one email, the pathway's words, no `{{…}}` in the message itself, not sent again. |
| T-06 A questionnaire before the operation that isn't answered raises one amber flag | **Pass** | Amber on the title, in the Flags card and on the list row; right caption and General notes; cleared with a reason; never raised twice. |
| T-07 With PROMs off, the Pathway card still shows the pathway | **Pass** | Card kept; the questionnaire step reads "— not used at this hospital" with the explanatory line. |
| T-08 With Care pathways off, the invite goes at once and nothing else runs | **Pass** | Invite at once, questionnaire step only on the card, questionnaire still asked for and then Missed, **no** pathway message, **no** flag. |
| T-09 The switch is the platform admin's | **Pass** | Read-only for Ada ("Set by Preopsis's platform admin"); settable per hospital by Sam; Bea's pathways page reads; Trust B's episode got only the invite and a reminder. |
| T-10 The patient's opt-out stops the questionnaires only | **Pass** | Opted out / open again, the pathway's message still went while stopped, both refusals right, no "follow-up" wording anywhere. |
| T-11 Refused paths for Send invite now | **Pass** | No invite card on a cancelled or archived episode and `invited_at` stayed empty after the jobs ran past the step's day; Val and Bea refused. |
| T-12 Reload, deep links and the back button | **Pass** | Reload, second tab, Back (no half-saved form), and the deep-link refusal for a hospital clinician. |
| T-13 Phone size (390×844), the patient's side | **Pass** | Done at exactly 390×844 (see the note below): nothing cut off, no horizontal scroll, nothing about the pathway's messages, emails wrap with the link whole. |
| T-14 The patient's sign-in link on a record with many episodes | **Pass** | 12 episodes (2 cancelled, 1 archived): clicking the link went straight to the date-of-birth screen and then the patient's home. |
| R-01 (S14/S16) a procedure with no pathway invites at once | **Pass** | *Knee arthroscopy*: "Invite sent by text message and email.", no Pathway card. |
| R-02 (S16) reminders | **Pass** | "Day 2 reminder sent by text message and email." |
| R-03 (S43) the rules' flags are still red | **Pass** | Found an episode carrying one: the badge is **red** on the title and the Flags card, caption *Added by the rule "High risk" on 15/12/2026, 20:08*. Clearly different from the amber pathway flag. |
| R-04 (S58/S60) follow-ups after discharge | **Pass** | Checked on a discharged *Total hip replacement* episode: the Pathway card lists the 180-day questionnaires (11 Jun 2027) and the General notes say *2 PROMs follow-ups scheduled: 180 days after discharge*. |
| R-05 (S60) information and tasks on their day | **Pass** | The task was made on its day with the right caption; the information item is on the episode "Shown from 23 Dec 2026". |
| R-06 (S19/S60) procedures and pathways | **Pass** | A procedure points at a pathway; retiring one leaves "S61 R2 pathway (retired)" on the procedure using it; brought back cleanly. |

### Where a case was run differently from the plan

- **T-13.** Claude in Chrome cannot make the window narrower than **500 px** (Chrome's own floor;
  `resize_window` succeeds but `window.innerWidth` stops at 500, and only the first resize of a new
  window takes effect at all). So the case was run in a **headless Chromium at exactly 390×844**
  (`e2e/.venv`, the repo's pinned Playwright) against the same local app: the patient's home, the
  invite screen and the captured-messages page. This is a browser-tool limit, not a hand check.
- **R-03.** Report 1 could not find an episode with a rule's flag; this round one was found in the
  existing data (`a7087d08-…`, *Sam J5e 1512 200847 041e*, flag *Anaesthetic review*), so the case
  was checked on it rather than by publishing a new rule.
- **R-04.** As in report 1, an already-discharged hip episode was used rather than driving a new one
  all the way to Discharged.
- **T-06 step 8.** Confirmed on the episode list both before clearing the flag (round-1 episodes) and
  on this round's *Nopath62 R2tester1435* row: the badge is amber there too.

---

## Failures

### 1. The Pathway card still shows `{{hospital}}` in a message step's title — Minor (wrong text on the episode page)

**Where:** the **Pathway** card on the episode page, a **Message** step's title line.

**Steps:**
1. As **Alex Author**, make a pathway with a message step whose **Email subject** is
   `{{hospital}}: getting ready`.
2. As **Cara Clinician**, make an episode on a procedure using that pathway.
3. Read the **Pathway** card.

**Expected (test plan T-02 step 3):** the step's words show "with its placeholders filled in — the
patient's own first name and *Hospital A1*, and the sign-in link in place of `{{link}}` (**no `{{…}}`
anywhere on the card**)".

**Actual:** the grey text-message line underneath **is** filled in correctly —
*"Hello Pat62, Hospital A1 has a short video for you: the sign-in link"* ✅ — but the step's own
title still reads:

> **MESSAGE**  `{{hospital}}`**: getting ready, 14 days before the operation** — sent 17 Jun 2027

So a raw `{{hospital}}` is on the card, beside a line where the same placeholder *is* filled. Report
1's "found while exploring" 1 covered both lines; the text message was fixed and the title was not.
The editor's own **What the patient reads** preview fills the subject (*"Hospital A1: getting
ready"*), so the two screens disagree.

Seen on every episode of this round that has a message step.

**URL:** `/o/…fa/h/…0a/episodes/17b570a3-86a6-45c1-88e5-276bdce649fb` (and
`66b4368a-c8eb-403a-b45d-5e3e40ae5491`, `604ce6fe-…`), signed in as Cara Clinician.
**GIF:** `S61-R2-F1-pathway-card-placeholder.gif`.

---

## Found while exploring

1. **The Pathway card's HQ step shows the server's real day for a pathway-sent invite, while the
   General notes show the job's day.** On `17b570a3-…` the General notes say *"Invite sent by the care
   pathway by text message and email | Automatic on 17/06/2027, 21:00"*, and the card says *"sent 21
   Dec 2026"*. The message step is right (*sent 17 Jun 2027*), because it reads its claim row
   (`episode_step_messages.tried_at`, written from the job's clock) while the HQ step reads
   `episodes.invited_at`, which `invite.First` stamps with the real `now()`. **Only visible with the
   /qa/jobs time machine** — on AWS the jobs run in real time and the two are the same moment — so
   this is not a failure, but the HQ step could read its own claim row for consistency.
   **Cosmetic / local only.**
2. **The Pathway card doesn't follow "Send invite now" until a reload.** Report 1's failure 2 was
   fixed for the episode PATCH (T-04 step 4 ✅), but pressing **Send invite now** leaves the card's HQ
   step showing its future date (*9 Mar 2027*) until F5, when it becomes *sent 21 Dec 2026*. The
   invite card itself updates at once. Same class as failure 2, one code path short. **Minor.**
3. **Out-of-range days are refused properly:** `-5000` → *"Pathway, step 1: the days must be from 730
   before to 730 after."* ✅
4. **A long text message with emoji is accepted:** 451 characters including 🚑 saved and read back
   unchanged (`pathway.MaxSMS` is 600), and the em dash and emoji survive. No problem found.
5. **Two message steps on the same day both go, separately, each in its own words** (brief, answers 2).
   Two steps at −14 produced two texts and two emails in one job run — *"Hello Nopath62, Hospital A1
   has a short video for you: …"* and *"SECOND message for Nopath62 from Hospital A1: …"* — and two
   General notes lines. ✅
6. **The /qa/jobs runner does about 500 jobs per press.** Jumping from 21 Dec 2026 to 17 Jun 2027 in
   one go reported *"Ran 500 jobs … 306 episodes archived"* and the pathway work for the newest
   episode did not happen; a second press of **Run jobs** at the same "as of" time did it all. Worth
   knowing when testing: after a big jump, press **Run jobs** twice. (Local QA page only; the real
   runner runs every minute.)
7. **That same jump auto-archived 306 old episodes** — mostly left-over e2e data, and the expected
   "six months without activity" rule. Flagging it only so nobody is surprised by the episode counts.
8. **The /qa/jobs "Run as of" control is awkward to type into:** typing a full date into the
   datetime-local field appends to the year segment (`202609`), and ⌘A + Delete doesn't clear it, so
   the field has to be set segment by segment. QA-only page; not reported as a product bug.
9. **A date typed wrongly into "Planned procedure date" is refused clearly:** *"Enter the planned
   procedure date as a date."* ✅

## Console and network errors

None. `read_console_messages` (pattern `error|Error|warn|Warn|Failed`) found nothing on the episode
page, the pathway editor, the admin console or the patient's home. Every `/api/*` request observed on
an episode-page load returned **200** (15 requests; some endpoints appear twice — React's development
double-effect, out of scope).

## Hand checks for Rahul

**None.** T-13 was completed with a headless Chromium at 390×844 rather than left for a hand check.

## Where the GIFs were saved

`~/Downloads/`:

- `S61-R2-T02-happy-path.gif` — the main happy path: new episode → waiting invite → **Send invite
  now** → **Resend invite**.
- `S61-R2-T06-amber-flag.gif` — the amber "Not answered: EQ-5D-5L" flag on the title and the Flags
  card with its new caption.
- `S61-R2-F1-pathway-card-placeholder.gif` — failure 1, the `{{hospital}}` left on the Pathway card.

Phone-size screenshots (T-13) are in the session scratchpad:
`/private/tmp/claude-501/-Users-rahul-poised/0f551cb9-9e83-4c91-8fdd-703c6eb9a349/scratchpad/`
(`t13-home-all.png`, `t13-dob.png`, `t13-msgs-filtered.png`).
