# S58: PROMs follow-ups after discharge

**Plan:** C9 ([c9-documents-proms.md](../../plans/c9-documents-proms.md)), part 5 of 6.
**Requirements:** PRM-03, PRM-04; §5.2's `recovery` status ([saas-requirements.md](../../saas-requirements.md) §5, §11).
*Local phase: runs on Rahul's Mac only. Email and SMS are captured, never sent.*

**Depends on:** S57 verified.

**What exists today:**
- **S57:** each episode holds its plan's follow-up lines; baselines are forms the patient completes.
- **Discharge** (S20): the move Admitted → Discharged takes the discharge date, and can be undone. There's **no `recovery` status** (`internal/episode/episode.go:14`).
- **Jobs** (`internal/jobs`, S16–S17): a `jobs` table worked by `RunDue`; `Due` is the pure function that decides an HQ's reminders; the QA clock (`RunAllAsOf`) lets a tester move time; on AWS the jobs Lambda runs it on a schedule.
- **Auto-archive** (S22): 30 days after discharge, or 6 months without activity (hospital settings).
- **Messages:** SMS and email through recording fakes locally, shown on `/qa/messages`; templates are hospital settings that must hold `{{link}}`; each send is an `episode_messages` row. `invite.SendFileShared` (S51) is the newest example.
- **The patient signs in** by a magic link and date of birth; a sign-in link lands on their home.

**Ask Rahul first:**
1. **The `recovery` status.** The plan says "the episode stays in recovery while any form is open".
   - (a) **No new status. The episode stays Discharged, with a "PROMs follow-up" mark and a worklist**, and auto-archive waits until the last follow-up is completed, Missed or opted out.
   - (b) A new status, Recovery, between Discharged and Archived, entered at discharge when the episode has follow-ups.

   **Recommended: (a).** A status is something a clinician moves; this is the system waiting. It leaves S20's moves, undo and the status messages alone. Saying (b) follows the plan's wording.
2. **When a follow-up is made.**
   - (a) **At discharge: one form per follow-up line, with its due date (discharge + N days, at the hospital's local date) and its closing date.** Undoing the discharge removes the ones nobody has started. A changed discharge date moves them.
   - (b) A job makes each form on its due day.

   **Recommended: (a).** The episode page can then show what's coming and when.
3. **The messages.** PRM-03: a text and an email when it's due, one reminder after 7 days.
   - (a) **Two new templates each for text and email** ("follow-up due", "follow-up reminder"), editable per hospital, each holding `{{link}}` (the sign-in page). They never name the procedure or the instrument. Sent when the job runs on the due day, as the HQ's reminders are.
   - (b) Reuse the HQ's reminder templates.

   **Recommended: (a).** "Your questionnaire is waiting" months after surgery needs its own words.
4. **Opting out** (PRM-04).
   - (a) **Per episode: "Stop these follow-up questionnaires" on the patient's home, with a confirm, and the same for staff on the episode page (with a reason).** Open follow-ups close as "Opted out"; no more are sent. Staff can turn it back on at the patient's request. Every message says how to stop.
   - (b) Per patient, across every episode and trust.

   **Recommended: (a).** A patient may want out of one operation's follow-up and not another's.
5. **A patient with no mobile and no email**, or whose message fails.
   - (a) **The form still opens on their home, the episode shows "Not told", and it's on the worklist** so staff can ring.
   - (b) Nothing special.

   **Recommended: (a).**
6. **An episode cancelled, archived by hand, or the patient's account closed** while follow-ups are waiting.
   - (a) **Open follow-ups close ("Closed: episode cancelled"), and nothing more is sent.** Un-archive doesn't reopen them.
   - (b) They carry on.

   **Recommended: (a).**

## Build

- **The schedule, a pure Go function, test-first** (`internal/proms`): given the discharge date, the plan's lines, what's been sent, the opt-out and now, it says which forms to open, which messages to send, and which forms are **Missed**. Unit tests: each boundary day, the hospital's time zone (from config, A-20), a changed discharge date, an undo, the reminder only once, nothing after Missed or opt-out.
- **Migration:** what the forms need (statuses `missed`, `opted_out` and `closed` beside `open` and `submitted`, keeping the CHECK in step; the episode's opt-out with who, when and why).
- **Discharge and its undo** (question 2), inside the move's own transaction. Only lines `proms.Allowed` at the hospital **on the day of discharge**.
- **Jobs:** a follow-up job per episode, worked by `RunDue` like the HQ's reminders: open the form on its due day and send question 3's messages; the reminder 7 days later if it isn't sent; Missed when the window closes. A failed send is retried with the existing backoff and recorded. The QA clock moves it.
- **Auto-archive** waits for the last follow-up (question 1); a test in `tick_integration_test.go`.
- **The patient** (phone size): a due follow-up sits at the top of their home ("6 months after your hip replacement: 2 short questionnaires"), with its closing date. A Missed one says so plainly and can't be opened. Question 4's opt-out.
- **Staff:** the PROMs panel lists every time point: due date, state (Not due, Due, Reminded, Completed, Missed, Opted out, Closed, Not told) and when. Question 4's opt-out with a reason. A **PROMs follow-up** worklist (question 1). Each automatic change writes a General notes line.
- **Routes:** opt-out for the patient and for staff, each `audited`, each with the five integration cases.
- **Integration:**
  - discharge creates the scheduled forms; undo removes them;
  - the job sends on the due day, reminds once after 7 days, marks Missed at the close;
  - opt-out stops the sends;
  - a hospital opted out since the episode was made gets none;
  - another trust → 404.
- **E2E:** none for timing (the plan: end-to-end tests don't time-travel). Add one step to J15 with the QA clock **only if** it's stable: discharge, move the clock, the patient sees the follow-up.
- **Docs:** CLAUDE.md (follow-ups, the schedule), decisions.md, saas-requirements §5.2 if question 1 is (a).

## Not in this session

- Change from baseline, the task and the report (S59).
- A patient-chosen contact time, postal PROMs, and follow-ups for an episode that was never discharged.
- Really sending on AWS: QA's captured messages are checked at the next push.

## Manual test focus

1. Discharge an episode with a 180-day plan: the panel lists the follow-up with its due date. Undo the discharge: it's gone.
2. With the QA clock, move to the due day: the text and email are on `/qa/messages`, with the link and no procedure or instrument name. The patient's home shows the follow-up.
3. Seven days on: one reminder, and no second. At the window's end: Missed, for patient and staff.
4. The patient completes a follow-up at 390×844 from the message's link (sign-in, date of birth, home).
5. Opt out as the patient, then as staff with a reason; nothing more is sent; turn it back on.
6. Cancel or archive an episode with a waiting follow-up.
7. Auto-archive waits for the last follow-up, then archives.
