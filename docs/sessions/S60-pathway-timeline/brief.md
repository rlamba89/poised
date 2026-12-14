# S60: the care-pathway timeline

**Plan:** none (after C9), like S27–S30. **Jira:** PB-741 "Configurable care pathways: personalised schedules, enrolment, non-completion flags" (High).
**Decision it follows:** Rahul, 5 Dec, "PROMs now, timeline-ready" ([decisions.md](../../decisions.md), 5 Dec; [S58 answers](../S58-proms-followups/answers.md) 7): S58 built the PROMs schedule over **anchor + offset + window** lines so that a later session can add anchors and kinds without rewriting it. This is that session.
*Local phase: runs on Rahul's Mac only. Email and SMS are captured, never sent.*

**Depends on:** S59 verified (C9 done).

**Why now:** a timed pathway is what "waiting well" needs (optimising long-term conditions before surgery, NHS Standard Contract SC3.18; decisions.md 19 Nov), and it's the gap against generic pathway engines (tender research §6d). Today a procedure can time only PROMs, and only from discharge.

**What exists today:**
- **The schedule** (S58, `internal/proms/schedule.go`): `Dates(anchor, days, window, zone)` gives a line's due moment (`proms.SendHour`, 09:00 at the hospital) and closing moment; `Decide` says what to open, remind and mark Missed; `NextSend` re-looks daily while a line is held. **Discharge is the only anchor** (`proms.Discharge`), and nothing in `Dates`/`Decide` knows it's PROMs.
- **The plan** (S57): `procedures.proms_plan`, lines `{instrument | checkIn, at: baseline | after_discharge, days, window}` (`proms.ReadPlan`), copied onto the episode at creation (`episodes.proms_plan`); the plan editor on the procedure. A change of procedure swaps the plan (`swapPromsPlan`, `remakeFollowups`, keeping a form already asked for).
- **Follow-up forms** (S58): `episode_forms` rows with `due_at`, `closes_at`, `opened_at`, `told_at`, `reminded_at`, statuses open/submitted/missed/opted_out/closed; made at discharge, re-dated with the discharge, removed by its undo; the job kind `proms_followup`; the due/reminder templates; the per-episode opt-out; "Not told"; the PROMs follow-up worklist.
- **The episode's dates:** `episodes.created_at` (listing), `poa_date`, `planned_date` (the operation; optional, editable), `admitted_at`, `discharged_at`.
- **Information** (S36): a procedure's content items are copied onto the episode at creation (`episode_info_items`) and shown on the patient's home at once.
- **Tasks** (S21, S43, S59): `tasks` for a team (Nurse, Anaesthetist, Admin), created by a person, a rule (`created_by_rule`) or a PROMs drop (`created_by_proms`).
- **The HQ invite** (C2): staff send it; `jobs.Due` sends its reminders from `invited_at`.

**Ask Rahul first:**
1. **How much in one session.**
   - (a) **Two sessions. S60: the timeline on procedures, with four anchors and three kinds (a form, information, a task), its editor and the re-dating. S61: patient messages as a kind, sending the HQ by the timeline (e.g. 6 weeks before the operation) and repeating steps.** S61's brief is written after S60 is verified.
   - (b) Everything in S60.

   **Recommended: (a).** S58 alone took 7 verifications; the messages and the HQ's own sending touch C2's invites and reminders, which deserve their own round.
2. **Where a pathway lives.**
   - (a) **On the procedure, replacing `proms_plan`:** a procedure has one pathway, a list of steps; S57's lines become steps (a migration moves them, nothing is lost); a new episode copies it, as today.
   - (b) A separate library of pathways that procedures point to (one pathway shared by many procedures).

   **Recommended: (b)** (changed 14 Dec, when Rahul asked why not a library). Episodes copy the steps when they're made either way, so S57's copy and S58's re-dating don't care where the pathway is kept; the cost is one table and one page. Information and staff tasks are usually common to many procedures ("the anaesthetic leaflet 14 days before", "a nurse call 2 days after discharge"), and a library changes them once, not once per procedure.
3. **The anchors** (the date a step counts from).
   - (a) **Listing (the episode's creation), the POA date, the planned operation date and discharge; the offset may be negative** ("14 days before the operation"). A step whose anchor date isn't known yet (no operation date) **waits**, and the panel says "Waits for the operation date". When an anchor date changes, steps not yet done move with it; done ones stay (S58's rule for the discharge date).
   - (b) Discharge and the planned operation only.

   **Recommended: (a).** Waiting well is before the operation, and the POA date is when the HQ matters most.
4. **What "information" does on its day.**
   - (a) **The content item appears on the patient's home on its day, quietly** (no text or email in S60; S61's messages can announce it). Until then the patient doesn't see it; staff see it as "Shown from 3 Mar".
   - (b) It appears with a text and an email.

   **Recommended: (a).** S60 sends no new kind of message; that keeps question 1's split clean.
5. **The patient's opt-out** (S58, PRM-04: "Stop these follow-up questionnaires").
   - (a) **It stops the questionnaires only.** Information steps still appear, and staff tasks still come; the opt-out's words stay as they are.
   - (b) It stops every step.

   **Recommended: (a).** A task is the hospital's own work, and information is something the patient opens themselves.

## Build

- **The timeline, a pure Go function, test-first** (`internal/proms` or a new `internal/pathway`, whichever keeps the import direction; the builder's choice, recorded in `build-notes.md`):
  - a **step**: `{anchor, days (may be negative), window (forms only), kind, …}` where kind is `form` (an instrument or a check-in, S56–S57), `information` (a content item, S33) or `task` (a team and a title, S21's rules);
  - the shape check, replacing `proms.ReadPlan` (400 naming the step), and reading the old lines;
  - `Dates` per anchor, with the anchor date missing ("waits"); `Decide` per kind (a form opens, reminds and is Missed as today; information shows; a task is made once). **Unit tests:** each anchor, a negative offset, a missing anchor date, a moved anchor date, an undo, each kind, the opt-out (question 5), the hospital not allowed to use an instrument (PRM-08, S58's daily re-look).
- **The library** (question 2): a `pathways` table (the trust's, `org_id`; a name, the steps as jsonb, `revision` for stale saves (409 `code: "stale"`, as document templates do), `retired`, never deleted) and `procedures.pathway_id` (optional; a retired pathway stays on its procedures but isn't offered, like a retired procedure). Managed by whoever manages procedures (whole-trust super clinicians and admins, S19). An episode copies the steps of its procedure's pathway when it's made (`episodes.pathway`), so a change to a pathway reaches new episodes only; a change of procedure swaps the copy as S57/S58 do now. `proms_with_hq` moves with the steps (onto the pathway) unless the builder finds a reason not to (record it).
- **Migration:** each procedure with a PROMs plan gets its own pathway, named after the procedure, and points to it; `episodes.proms_plan` becomes `episodes.pathway`, moving every existing line, including S58's after-discharge lines and S57's baselines; what an information step and a task step need on their rows (e.g. `episode_info_items.shown_from`, `tasks.created_by_step`, not again for the same step).
- **Where steps are made and re-dated** (question 3): at episode creation and on each anchor's change — the POA date and planned date on the episode PATCH, admission and discharge on their moves, and their undos — inside each change's own transaction, as S58's `makeFollowups`/`remakeFollowups` do now. The re-dating keeps S58's rules (a form already asked for stays; a done step stays).
- **The job:** S58's `proms_followup` job works every step of an episode (renamed if the builder thinks it clearer), with the QA clock.
- **The editor:** a **Pathways** page beside Procedures (the list; new, rename, retire), and S57's plan editor moves there as the pathway editor; the procedure form gets a pathway picker in its place. The editor: add a step, pick its anchor, days before/after, kind and its details; a list in date order, readable by a clinician ("14 days before the operation: Information — 'Getting fit for surgery' video").
- **Staff:** the episode's PROMs panel becomes **Pathway**: every step with its date (or "Waits for the operation date"), kind and state. The PROMs follow-up worklist is unchanged.
- **The patient:** information steps appear on their home on their day (question 4); forms as today.
- **Routes:** `/api/o/{oid}/pathways` (GET, POST, PATCH with `revision`, retire), and the procedures POST/PATCH take `pathwayId` (another trust's or a retired one → 400) in place of the plan; each with the five integration cases; the episode GET carries the steps.
- **Integration:** a step before the operation is made at listing and opens on its day; moving the planned date moves it; a step with no planned date waits, then is made when the date is set; an information step shows on its day and not before; a task step makes one task; another trust → 404; every S57/S58 PROMs test still passes unchanged in meaning.
- **E2E:** none for timing (the plan: end-to-end tests don't time-travel). J15 keeps passing.
- **Docs:** CLAUDE.md (the pathway in place of the PROMs plan), decisions.md, pending.md; mark PB-741 in Jira **after** S61 (its messages and HQ timing are part of the story).

## Not in this session

- **S61:** patient messages as a step kind, the HQ sent by the timeline, repeating steps, and a flag or task when a pre-operative form is Missed (PB-741's "non-completion flags").
- Pathways for one hospital only (a pathway is the whole trust's, like a questionnaire with no hospital), pathways for episodes without a procedure, and long-term condition programmes with no operation (PB-831, only with a named buyer).
- Branching (a step only if an answer says so).

## Manual test focus

1. As Alex, open the migrated "Total hip replacement" pathway on the Pathways page and add: a check-in 14 days before the operation, a video 7 days before, a task for the nurse team 2 days after discharge, and the existing EQ-5D-5L at 180 days after discharge. It reads correctly in date order.
2. A new episode with a planned date: the steps are listed with their dates; with the QA clock, the check-in opens and the video appears on the patient's home on their days, not before.
3. Move the planned date: the steps not yet done move; a done one stays. Clear the date: they wait.
4. Discharge: the task appears for the nurse team on its day, once; the PROMs follow-up behaves as in S58.
5. The patient's opt-out stops the questionnaires, not the video or the task (question 5).
6. An episode made before this session keeps its PROMs steps exactly as they were.
7. Point "Total knee replacement" at the same pathway (or share a step another way the library allows): change one step once, and a new episode on each procedure gets the change; an episode booked before the change keeps its own steps. A retired pathway isn't offered for a procedure but stays on the ones using it.
