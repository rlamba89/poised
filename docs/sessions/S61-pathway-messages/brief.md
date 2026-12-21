# S61: the care pathway's messages, the HQ on the timeline, missed forms and its own switch

**Plan:** none (after C9), like S60. **Jira:** PB-741 "Configurable care pathways: personalised schedules, enrolment, non-completion flags" (High). This session finishes it; mark PB-741 Done once S61 is verified.
**Decision it follows:** S60 answers 1 (Rahul, 14 Dec): two sessions. S60 built the timeline (four anchors, three kinds, the library, re-dating); S61 adds what touches the patient's messages and the HQ.
*Local phase: runs on Rahul's Mac only. Email and SMS are captured, never sent.*

**Depends on:** S60 verified (15 Dec).

**What exists today:**
- **The pathway** (S60, `internal/pathway`): a trust's library (`pathways`), a procedure points to one (`procedures.pathway_id`), an episode copies the steps when it's made (`episodes.pathway`, `EpisodeStep`). A step is `{id, kind, anchor, days, window, …}`; kinds `form`, `information`, `task`; anchors `baseline`, `listing`, `poa`, `operation`, `discharge`. A step whose anchor date isn't known waits; a moved date moves the steps not yet done (`scheduleSteps`, `rescheduleAfterChange`). The schedule itself is S58's `internal/proms` (`Dates`, `Decide`, `NextSend`, 09:00 at the hospital).
- **The pathway job** (`internal/jobs/pathway.go`, kind `proms_followup`, one per episode): opens forms on their day, one due message and one reminder per run (`invite.SendPromsFollowUp`, the hospital's `templates.proms*`, which name no procedure or instrument), Missed at the window's end, task steps on their day.
- **The patient's opt-out** (S58, widened in S60: decisions.md 15 Dec): "Stop these questionnaires" covers every scheduled questionnaire; information and tasks carry on.
- **The HQ invite** (C2, S14, S16): **sent at once when the episode is made** (`inviteAfterCreate`, `invite.Sender.Send` kind `First`); staff's **Resend invite** (`Again`); reminders on the hospital's `reminders.days` and "not responding" on `reminders.notRespondingDay`, both **counted from the first invite that reached the patient** (`jobs.Due`). The templates are `templates.invite*` / `templates.reminder*`.
- **Messages recorded** as `episode_messages` (kinds `invite`, `reminder`, `status`, `file`, `proms`…), with what didn't go in the General notes and on the undelivered list (S17).
- **Tasks** (S21) for a team, made by a person, a rule (`created_by_rule`), a PROMs drop (`created_by_proms`) or a step (`created_by_step`, S60). **Flags** (S43, `episode_flags`) are a rule's, cleared with a reason.
- **S60's leftovers** (verify.md findings 1–3; pending.md "From S60's build"): the General notes line "no longer in the pathway" when only a step's date went; four strings that still say "follow-up questionnaires" (`promsAlreadyStopped`, `promsNotStopped`, the two staff reason prompts); a step's instrument id (`eq5d5l`) in the editor where PROMs are off for the whole trust; **the episode's Pathway card is hidden where PROMs are off**, though its information and tasks run.

**Ask Rahul first:**
1. **The HQ on the timeline** (PB-741: "personalised schedules").
   - (a) **A pathway may have one "Send the HQ" step** (anchor + days, e.g. "6 weeks before the operation"). With one, the episode is made **without** sending the invite; the job sends it (kind `First`) on its day at 09:00 at the hospital, or at once if that day has already passed. While it waits, the episode says "Invite goes on 3 Mar" (or "Waits for the operation date") and staff have **Send invite now**. S16's reminders and "not responding" still count from the invite that went, unchanged. With no such step, the invite goes at once, as today.
   - (b) The HQ stays as today (sent when the episode is made); the pathway only times the rest.

   **Recommended: (a).** It's what "personalised schedules" means for pre-op: a patient listed 9 months out shouldn't fill in an HQ that will be stale by the operation. Keeping S16's counting from the invite means nothing about reminders changes.
2. **A message as a step** (PB-741; S60 answers 4 left announcements to S61).
   - (a) **The step holds its own words:** a text message and an email (subject and body), written in the pathway editor with the same placeholders as the templates (`{{firstName}}`, `{{hospital}}`, `{{link}}`, the sign-in page; `{{link}}` optional). It goes by whichever the patient's record has, at 09:00 at the hospital on its day, recorded as `episode_messages` kind `pathway`, with what didn't go in the General notes. The editor says, beside the boxes, that a text may be read by someone else, so not to name the operation. Messages on the same day go separately (each has its own words).
   - (b) The step picks one of a fixed set of hospital templates (e.g. "Information ready", "Get ready for your operation"); the trust can't write per-step words.

   **Recommended: (a).** A pathway is the trust's, so its words are the trust's; (b) needs a template per message anyone will ever want. The privacy line is a warning, not a check: Go can't tell an operation's name from a word.
3. **Repeating steps.**
   - (a) **A form, message or task step may repeat: every N days, up to M times** (e.g. "from listing, every 28 days, up to 6 times"). Each time is its own form, message or task with its own date. **A repeat that would fall on or after the operation date, or once the patient is admitted, isn't made** for a step anchored before the operation (waiting-list check-ins stop at the operation). A form's window must be shorter than its interval, so two never overlap. Information doesn't repeat (it stays once shown).
   - (b) No repeats in S61; a trust adds the step several times.

   **Recommended: (a).** Monthly waiting-list check-ins are the main "waiting well" use, and a waiting time isn't known, so "stop at the operation" matters more than a count.

   **Rahul chose (b), 21 Dec: no repeats.**
4. **When a questionnaire before the operation is Missed** (PB-741: "non-completion flags").
   - (a) **A form step anchored before the operation has "If missed: a task for <team>"** (none by default, chosen in the editor). When its window closes unanswered, one task is made for that team ("Not answered: Oxford Hip Score, 14 days before the operation"), `created_by_step` like S60's tasks, never twice; a General notes line. **After discharge, nothing new:** the PROMs follow-up worklist and Missed already cover it. **No flag.**
   - (b) An amber flag on the episode (S43's flags), cleared with a reason.
   - (c) Both.

   **Recommended: (a).** A task has a team and a Done; a flag needs a clinician's reason to clear and says "clinical risk", which a missed questionnaire isn't. S59 chose a task over a flag for PROMs for the same reason.

   **Rahul chose (b), 21 Dec: an amber flag.**
5. **The pathway without PROMs.** With messages and the HQ on it, a pathway is no longer only PROMs.
   - (a) **The episode's Pathway card shows whenever the episode has steps**, whatever `feature.proms` says; questionnaire steps still need PROMs (and the instrument) on, and say "Not used here" otherwise, as now. No new switch: a trust that doesn't want pathways doesn't give its procedures one.
   - (b) A new switch, `feature.pathways`, at the trust and the hospital.

   **Recommended: (a).** It fixes the pending "Pathway card hidden where PROMs are off" gap, and one more switch is one more thing to set at every trust.

   **Rahul chose (b), 21 Dec: a new on/off setting.**

## Build

- **Test-first, as always.** The pure parts first (`internal/pathway`: the new kinds, the shape check, the switch; `jobs.Due` unchanged), then API → database integration tests, then the web.
- **The step model** (`internal/pathway`): kinds `message` and `hq` (the names are the builder's; record them in `build-notes.md`), with their checks (**at most one HQ step** per pathway, never a baseline, never after the operation; a message's text and email within the template limits); a form step's `flagIfMissed` (question 4; only for anchors before the operation). **No repeats** (question 3). The shape check names the step (400), in the order the editor shows them (S60 test report 1, F10).
- **Unit tests:** each new kind; an HQ step whose day has passed (at once); an HQ step waiting for its date; a missed pre-operative form with and without `flagIfMissed`; what runs with `feature.pathways` off (question 5).
- **Migration:** whatever the new kinds need on their rows (e.g. `episode_messages.pathway_step`, so a message never goes twice; the step on `episode_flags`, so a missed form flags once), and `episodes.invite_due_at` or the like for a waiting HQ. Existing pathways and episodes keep working with no HQ step.
- **The HQ step** (question 1): the create handler sends no invite when the episode's pathway has an HQ step whose day hasn't come; the pathway job sends it, through `invite.Sender.Send` kind `First` (the General notes say "Invite sent by the care pathway"); **Send invite now** is the existing `First` send by staff, audited as now. Re-dating moves a waiting invite with its anchor; an invite that went stays. A change of procedure to one whose pathway has no HQ step sends a waiting invite at once. Cancel and archive stop a waiting invite.
- **Messages** (question 2): `invite.Sender` gains a send of a step's own words (the placeholders filled as the templates are; a text only to the country's mobiles, PAT-11); the job sends each on its day once (claimed on its row before it's sent, as S58's forms are); a failure is a General notes line, never retried. **The opt-out doesn't stop them** (S60 answers 5: it stops questionnaires only).
- **Missed before the operation** (question 4): when the job marks a pre-operative form Missed and its step has `flagIfMissed`, **one amber episode flag** (S43's `episode_flags`, shown amber; the name e.g. "Not answered: Oxford Hip Score", from the step, never twice) with a General notes line. Any clinician at the hospital clears it with a reason (S43's route, audited `flag.clear`). Check what a standing flag does elsewhere (the worklists, the auto-triage guards, Ready for admission) and record it: it must not hold anything up that S43's rule flags don't.
- **The switch** (question 5): a hospital opt-in **`feature.pathways`** (the console, like `feature.proms` and `feature.files`; off by default; the seed turns it on for Trust A). **Off:** nothing non-questionnaire runs at that hospital: no HQ step (the invite goes at once, as today), no messages, no information steps, no tasks, no missed-form flags, and the Pathway card shows only the questionnaire steps where PROMs are on (else it's hidden, as now). **PROMs keep working with it off**, because S60 moved every PROMs plan onto a pathway: questionnaire steps still follow `feature.proms` and the instrument's opt-in, exactly as today. **On:** the card shows whenever the episode has steps, even with PROMs off (questionnaire steps then say "Not used here"). What an episode already scheduled does when the switch changes is the builder's call (the simplest: read it when each step falls due, as `proms.Allowed` is); record it.
- **The editor** (S60's Care pathways page): the two new kinds, "Flag if not answered", a message's boxes with the privacy line and a preview with made-up names; the list in date order reads them ("42 days before the operation: Send the HQ").
- **Staff:** the Pathway card (question 5) lists messages (sent / not sent / waiting) and the HQ step ("Invite goes on 3 Mar", **Send invite now**); the missed-form flag shows with the episode's other flags. The General notes say what the job did.
- **S60's leftovers:** the "no longer in the pathway" note when only a date went; the four strings; the instrument names in the editor where PROMs are off (from the platform's list, not the PROMs route).
- **Routes:** no new route if the pathways routes carry the new fields; **Send invite now** reuses the invite route if there is one for a first send, else `POST …/episodes/{eid}/send-invite`, with the five integration cases.
- **Integration:** an episode whose pathway has an HQ step 42 days before the operation is made with no invite, gets it on its day, and its reminders count from then; the same with no operation date waits, then goes when the date is set; Send invite now sends it once; a message step goes once on its day with its own words, by text and email; a pre-operative form Missed with `flagIfMissed` makes one flag, cleared with a reason; with `feature.pathways` off the invite goes at once and no message, information, task or flag step runs, while PROMs still do; with it on and PROMs off the card shows a message and a task; the switch's routes and console are the platform admin's, as `feature.proms`'s; another trust → 404; every S16, S58 and S60 test still passes unchanged in meaning.
- **E2E:** none for timing (end-to-end tests don't time-travel). J15 (the pathway editor) gains a message step; J3 still sees an invite at once for a procedure with no HQ step.
- **Docs:** CLAUDE.md (the pathway paragraph), decisions.md, pending.md; **mark PB-741 Done in Jira** (Rahul or the conductor's notes say so; the builder can't reach Jira).

## Not in this session

- Repeating steps (question 3: Rahul, 21 Dec, no repeats; a trust adds a step more than once). Branching (a step only if an answer says so), pathways for one hospital, pathways for episodes without a procedure (pending.md, S60).
- Two-way messages (the patient replying), and messages to anyone but the patient.
- Long-term condition programmes with no operation (PB-831, only with a named buyer).

## Manual test focus

1. As Sam, switch **care pathways** on for Hospital A1 (and check it's off by default elsewhere). As Alex, add to the hip pathway: **Send the HQ** 42 days before the operation, a **message** 14 days before ("Hello {{firstName}}, {{hospital}} has a short video for you: {{link}}"), and **Flag if not answered** on a pre-operative questionnaire. It reads correctly in date order; the refusals name the step.
2. A new hip episode with an operation 90 days out: **no invite yet**, the card says when it goes; **Send invite now** sends it once, and the reminders follow it. Another with no operation date: the invite waits; set the date and it's scheduled.
3. With the QA clock: the message goes once on its day, captured by text and email with its own words; a missed pre-operative questionnaire raises one amber flag, which a clinician clears with a reason.
4. Move the operation date: a waiting invite and the unsent messages move; sent ones stay.
5. The patient's opt-out stops the questionnaires, not the messages, the tasks or the HQ.
6. **With care pathways off** at a hospital: a hip episode's invite goes at once, no message or task steps run, and its PROMs still work. **With care pathways on and PROMs off:** the Pathway card shows the message, the task and the HQ step.
7. A procedure with no HQ step still sends the invite at once (J3 unchanged).
