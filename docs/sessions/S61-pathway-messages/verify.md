# S61 verification: the pathway's messages, the HQ on the timeline, the missed-questionnaire flag and `feature.pathways`

## Verification 2 (21 Dec 2026, automatic mode)

**Verdict: Verified.** Verification 1's one finding is fixed, test-first, and I reproduced the fix
myself in Chrome. Everything else in the brief is built, tested and right. `make lint`, `make test`
and `make test-integration` are all green on a fresh run from this tree, and `make e2e` is
**1 failed, 140 passed, 5 skipped** — the one failure being the known local-database backlog,
proved again below (it is S22's, not S61's).

This is the second verification, so it builds on
[verification 1](#verification-1-21-dec-2026-automatic-mode) below rather than repeating it: I
re-read the whole diff, re-ran every suite, and re-checked the paths the round-4 change touched
plus the riskiest ones.

---

## Findings

**None.**

### Verification 1's finding, re-checked

`packages/clinical/src/pathway.ts` now has **`withDays`**, the twin of `withAnchor`: it writes the
new offset and deletes `flagIfMissed` when the new offset isn't before the operation.
`apps/web/src/features/pathways/PathwaysPage.tsx:361` calls it in place of the inline spread, and
two cases in `packages/clinical/src/pathway.test.ts` were written first ("drops a questionnaire's
flag when its offset moves past the operation" and "keeps every other step's own fields when its
offset moves").

**Reproduced live** on the tester's own pathway (*S61 R4 pathway 1620*, Alex Author, Trust A), from a
clean page load:

1. The EQ-5D-5L step at **the operation, −20** with **Flag if not answered** ticked. Changing only
   **Days (− before)** to **20** takes the checkbox away, and the card reads *20 days after the
   operation*.
2. **Save changes** → *"S61 R4 pathway 1620 is saved."* — **no refusal**, where verification 1 got
   *"Pathway, step 3: only a questionnaire before the operation can be flagged…"* with no control on
   screen to change. The editor can no longer build a step Go refuses.
3. Taking **Days** back to **−20** brings the checkbox back **unticked** (dropped, not hidden), and
   ticking it and saving is accepted. The pathway was left exactly as it was found (−20, ticked).

---

## What I checked myself

**Read:** [brief.md](brief.md), [answers.md](answers.md), [build-notes.md](build-notes.md),
[test-plan.md](test-plan.md) and all four test reports —
[1](test-report-1.md) (13/4/2), [2](test-report-2.md) (19/1/0), [3](test-report-3.md) (17/0/0) and
[4](test-report-4.md) (**20 passed, 0 failed, 0 blocked**, nothing to fix, no hand checks). Report 4
re-ran T-06 step 3 in full plus the six regression cases and the main happy paths.

**Scope.** Everything the brief's Build list asks for is there, and nothing big beyond it. The two
kinds (`message`, `hq`) and `flagIfMissed` with their shape checks; `settings.FillText` and
`settings.BadPlaceholder` (the same `\{\{([^{}]*)\}\}` regexp as `Fill`, so the editor's preview
and what is sent cannot disagree); migration 00051; `feature.pathways` (hospital opt-in, off by
default, on for Trust A in the seed); `invite.Sender.SendPathwayMessage`; `hqInviteWaits`,
`jobs.stepInvite`, `jobs.stepMessages`, `jobs.flagMissed`; `POST …/episodes/{eid}/send-invite`
(audited `invite.send`); the editor's two kinds, the privacy warning and the preview; the Pathway
card's new kinds; the invite card's blue line; amber flags; J15's two new journeys. **No repeats**
(answers 3). S60's four leftovers are all done.

**Tests first.** `pathway_messages_integration_test.go` is new with 18 tests covering the brief's
Integration list case by case, including the **five cases for `send-invite`** (happy path, then 409
on a second; 401 no sign-in; 404 for Hospital A2's Val; 404 for Trust B's Bea; 404 for an episode
that isn't there) and the **five for the switch's own route** (trust admin 403, platform admin 200,
401, 404, 400 for a non-boolean). `internal/pathway/pathway_test.go` gained 9 unit tests (both
kinds, fourteen refusals, a message too long, two messages on one day, `BeforeOperation`, the switch
holding back everything but the questionnaires, PROMs off holding back only the questionnaires).
`TestPathwayMessagesMigration` runs 00051 up and down. The web and `packages/clinical` tests cover
`inviteWhenText`, `isAmberFlag`, `flagAddedBy`, `pathwayCardOn`, `stepWhen`, `messageText`,
`panelStepWords`, `notUsedText`, `beforeOperation`, `withAnchor` and now `withDays`.

**Tenant isolation.** No new patient-data query is unscoped. `send-invite` is in `staffRoutes` only,
wrapped in `hosp(...)`, so `requireHospital` gives a non-member 404 — confirmed live: Bea Author
(Trust B) gets *"You don't have access to this hospital"* on the Trust A episode
`d1090480-…`. `episode_step_messages` and `episode_flags` are reached only through the episode,
which is already scoped. `GET …/episodes/{eid}/proms` stays hospital-scoped and now 403s only when
**both** switches are off. The patient API can't reach any of the new routes.

**The two new joins are safe.** `GetPathwayEpisode` and `EpisodePathway` now inner-join
`episode_forms … kind = 'hq'`. `episode_forms_hq_key` (migration 00019) is unique per episode for
that kind and the HQ form is written with the episode, so the join can neither drop an episode nor
double a row.

**Nothing hardcoded for the UK.** The A-20 grep prints only pre-existing comments and tests
(`apps/web/src/lib/format.*`, `internal/patient/patient.go`, `infra/tests/*`). The HQ step's send
hour is `proms.SendHour` at the hospital's own zone, and every date on the Pathway card is the
hospital's own day (`dayAt`).

**Security.** No secrets or connection strings. The new log lines carry IDs only. A message step's
words are the trust's own, with only `{{firstName}}`, `{{hospital}}` and `{{link}}` filled;
`settings.BadPlaceholder` refuses anything else and the editor warns (a warning, not a check) that a
text may be read by someone else. `episode_messages` records the kind, not the words. Clinician-only
content is untouched. `cd apps/api && go test ./internal/repocheck` passes.

**What a step's flag holds up: nothing**, checked again myself. `internal/triage.Decide` guards on
`evaluate.Result.Flags` (the HQ's own disclosures), not on `episode_flags`;
`anaesthetist_asa_required_by` alone holds Ready for admission; no worklist query reads flags.

**Docs.** CLAUDE.md's pathway paragraph, `docs/decisions.md` §2 (two new entries) and §5,
`docs/pending.md` (an S61 section, S60's "card hidden" note struck through) and
`docs/sessions/README.md`'s row are all current. `docs/plans/README.md` needs no change: PB-741 is
not one of F1–F4 or C1–C10, and C9 was Done on 13 Dec.

---

## Test results

| Command | Result |
| --- | --- |
| `make lint` | clean (exit 0) |
| `make test` | all green: every Go package ok; Vitest **577** (web), **31** (evaluate), **771** (clinical); CDK **148**; the conductor's |
| `make test-integration` | **36 packages, no FAIL** (exit 0) |
| `cd apps/api && go test ./internal/repocheck` | ok |
| `make e2e` | **1 failed, 140 passed, 5 skipped** (15m08s); J15's eleven pass, including both new journeys, and J3's invite-at-once passes |

**The one e2e failure is this local database, not S61** — the same failure, at the same line, that
[verification 1](#verification-1-21-dec-2026-automatic-mode) and
[S60's verification](../S60-pathway-timeline/verify.md) both proved.
`test_j8_reminders.py::test_j8_reminders_then_not_responding` (S16's HQ reminders, which S61 doesn't
touch) gets the invite but not the day-2 reminder: `assert 1 == 2` at `test_j8_reminders.py:54`.
This database now holds **497 hospitals** and **567 jobs still to do**; `RunAllAsOf` makes every
hospital's auto-archive due on every QA run, `ClaimDueJob` orders the auto-archives first (S22 test
report 1, F-2) and `jobs.maxPerRun` is **500**, so the reminder doesn't get a slot. It is already in
[pending.md](../../pending.md) and needs a fresh database or a per-run share for the auto-archives —
**S22's, and still the thing to do before the next `make e2e`.**

## Spot-checks in Chrome (against the conductor's `make dev`)

1. **The Days box** — verification 1's fix, reproduced and then put back (above).
2. **The pathway editor with PROMs off for the whole trust:** the EQ-5D-5L step reads **"EQ-5D-5L"**,
   not `eq5d5l` (S60's leftover), with *"PROMs aren't switched on for this trust. Ask Preopsis's
   platform admin."* underneath; a message step shows the yellow privacy line, its three boxes and
   **What the patient reads** filled with made-up names ("Hello Pat, Hospital A1 has a short video
   for you: https://example.test/signin"); **Add the HQ** is greyed out once there is one.
3. **An episode with the lot** (`d1090480-…`, Trust A / Hospital A1, PROMs off and care pathways on):
   the Pathway card shows *THE HQ — sent 21 Dec 2026*, *QUESTIONNAIRE … — not used at this hospital*
   and **two** MESSAGE steps, each with its own filled words ("Hello Nopath62, Hospital A1 has a
   short video for you: the sign-in link" and "SECOND message for Nopath62 …"), each *— sent 17 Jun
   2027*: two messages on one day really did go separately, with **no raw `{{…}}` anywhere**.
4. **The General notes read as they should:** "The invite will be sent by the care pathway, 42 days
   before the operation.", then "EQ-5D-5L (20 days before the operation) missed: …", "Flag added
   from the pathway: Not answered: EQ-5D-5L (20 days before the operation).", two separate "The
   pathway's message (14 days before the operation) was sent by text message and email." lines,
   "Invite sent by the care pathway by text message and email.", and then **S16's own** "Day 5
   reminder sent…" and "Not responding: the HQ hasn't been sent 7 days after the invite." — so the
   reminders really do count from the invite the pathway sent (answers 1).
5. **The amber flag:** on the Flags card as *NOT ANSWERED: EQ-5D-5L* with **Clear** and the caption
   *"Added automatically from the care pathway on 21/12/2026, 14:46"* — never *Added by the rule ""*
   — and amber (not red) beside the patient's name and on the episode-list rows.
6. **Permissions:** Bea Author (Trust B) is refused the Trust A episode in words.

## Worth recording, not findings

- **Care pathways switched off on the day a step falls due lose that step for good.** The switch is
  read when each step falls due (the builder's decision 6, which the brief explicitly left to them),
  and `stepsDue`/`pathwayJob` leave a step the hospital may not use out of "when to look again" — so
  with nothing else outstanding the job is **finished**, and switching care pathways back on never
  revives it. An episode made while pathways were on, whose invite card promises *"The care pathway
  sends the invite on 7 Feb 2027"*, is then never invited. The questionnaires have the opposite rule
  (S58 verification 4: `proms.NextSend` looks again at the next send hour), so the fix is the same
  shape. Not a finding: the brief delegated this, staff still have **Send invite now**, and the
  switch is off by default and rarely toggled — but it is now in
  [pending.md](../../pending.md) beside the builder's own "un-archived episode's waiting invite"
  note, which is the same family.
- **Switching care pathways off and then editing the episode takes its pathway information items off
  the patient's home**, with the line "… no longer **dated** in the pathway…". The behaviour is right
  (answers 5: no information comes from the pathway there), but the reason the note gives isn't.
- `pathway.AfterDischarge` still returns `true` for an empty slice; every caller guards on a
  non-empty list, so it can never show.

## Hand checks for Rahul

- **Mark PB-741 Done in Jira.** S61 finishes it, and neither the builder nor the verifier can reach
  Jira.
- **`make e2e` wants a fresh local database** (or S22's per-run share for the auto-archives) before
  the next run: 497 hospitals now fill one run on their own.

---

## Commits made (automatic mode, local only, never pushed)

Files are kept whole, so the fourteen in the [build notes](build-notes.md) are grouped into seven —
`internal/httpapi/pathway_episode.go`, `internal/jobs/pathway.go` and the web files each carry
several of the build's steps and its test rounds' fixes, and splitting them by hunk would make a
commit that doesn't build.

1. `api: the pathway's message and HQ steps, and its own switch (S61)`
2. `db: the step messages, the pathway message kind and the step's flag (S61)`
3. `api: the HQ on the timeline, the pathway's messages and the missed-questionnaire flag (S61)`
4. `web: the pathway's messages, the HQ step and the amber flag (S61)`
5. `seed: care pathways on for Trust A (S61)`
6. `e2e: J15's message and HQ steps (S61)`
7. `docs: S61 built, tested and verified (PB-741)`

---


## Verification 1 (21 Dec 2026, automatic mode)

**Verdict: Needs fixes.** One finding, in the pathway editor. Everything else in the brief is built,
tested and right: the two new kinds, the switch, the HQ invite on its day, **Send invite now**, the
amber flag, S60's four leftovers, the docs. `make lint`, `make test` and `make test-integration` are
all green on a fresh run from this tree, and I re-checked the riskiest paths live in Chrome.

The finding is small and the fix is one line, but it is in S61's own new feature and it breaks an
invariant the [build notes](build-notes.md) state as a design decision ("`withAnchor` now **drops**
`flagIfMissed` … so the editor can't build a step Go would refuse"). On one path it can.

---

## Findings

### 1. The editor can still build a step Go refuses, and then hides the control that would fix it

`apps/web/src/features/pathways/PathwaysPage.tsx:359` (the **Days (− before)** box) and
`packages/clinical/src/pathway.ts:120-126` (`withAnchor`, which gets this right for the anchor box).

`withAnchor` drops `flagIfMissed` when a questionnaire moves past the operation, and
`packages/clinical/src/pathway.test.ts` covers it ("drops a questionnaire's flag when it moves past
the operation"). The **Days** box does not: its handler is
`onChange={(n) => onChange({ ...step, days: n })}`, which keeps `flagIfMissed` whatever the new
offset is. The **Flag if not answered** checkbox is drawn only while
`beforeOperation(step.anchor, step.days)` (`PathwaysPage.tsx:373-374`), so it disappears while the flag
is still set on the step.

**Reproduced live** (Alex Author, Trust A, "S61 R3 pathway 1500"): the EQ-5D-5L step has
*Flag if not answered* ticked at **the operation, −20**. Changing only **Days** to **20** removes the
checkbox from the card, and **Save changes** is refused with

> Pathway, step 3: only a questionnaire before the operation can be flagged when it isn't answered.

The refusal is correct and names the step, but there is no longer any control on screen that it
refers to. A trust has to work out for itself that it must take the days back below zero, untick the
box, and set them again (or move the anchor away and back, which `withAnchor` clears for them).
Nothing is saved and no data is wrong — this is an editor dead-end, not a data fault.

**Suggested fix (one line), with a test first** in `packages/clinical/src/pathway.test.ts` beside the
existing `withAnchor` case: put the same rule on the days handler, e.g. a small
`withDays(step, n)` in `packages/clinical/src/pathway.ts` that drops `flagIfMissed` when
`!beforeOperation(step.anchor, n)`, and call it from `PathwaysPage.tsx:359`. (Keeping the checkbox on
screen, greyed, with the reason would also work; dropping it matches `withAnchor` and S61 answers 4.)

---

## What I checked myself

**Read:** [brief.md](brief.md), [answers.md](answers.md), [build-notes.md](build-notes.md),
[test-plan.md](test-plan.md), [report 1](test-report-1.md) (13 passed, 4 failed, 2 blocked),
[report 2](test-report-2.md) (19/1/0) and [report 3](test-report-3.md) (**17 passed, 0 failed, 0
blocked**). There is no plan row to change: S61's plan column is "—" (PB-741), and C9 was Done on
13 Dec.

**Scope.** Everything the brief's Build list asks for is present and nothing big beyond it:
`internal/pathway`'s kinds `message` and `hq`, `flagIfMissed`, `On`/`UsableAt`/`Remark`/`HQStep`/
`BeforeOperation`/`FlagName`/`KindWords` and the shape checks; `settings.FillText` and
`settings.BadPlaceholder`; migration 00051 (`episode_step_messages`, the `pathway` message kind,
`episode_flags.pathway_step` with its unique index, `rule` nullable with
`num_nonnulls(rule, pathway_step) = 1`); `feature.pathways` (hospital opt-in, off by default, on for
Trust A in the seed); `invite.Sender.SendPathwayMessage`; `hqInviteWaits`, `jobs.stepInvite`,
`jobs.stepMessages`, `jobs.flagMissed`; `POST …/episodes/{eid}/send-invite` (audited `invite.send`);
the editor's two kinds, the privacy warning and the preview; the Pathway card's new kinds; the
invite card's blue line; amber flag badges; J15's two new journeys. **No repeats** (answers 3), as
asked. S60's four leftovers are all done (the "no longer **dated** in the pathway" note, the four
"follow-up questionnaires" strings, and the editor's instrument names now from `@poised/clinical`'s
`PROMS`).

**Tests first.** `pathway_messages_integration_test.go` is new with 18 tests and covers the brief's
Integration list case by case, including **the five cases for `send-invite`** (happy path + a second
one refused 409, no sign-in 401, another hospital's clinician 404, another trust 404, an episode that
isn't there 404) and **the five for the switch's own route** (a trust admin 403, the platform admin
200, no sign-in 401, a trust that isn't there 404, a non-boolean value 400).
`internal/pathway/pathway_test.go` gained 9 unit tests (both new kinds, nine refusals, a message too
long, two messages on one day, `BeforeOperation`, the switch holding back everything but the
questionnaires, PROMs off holding back only the questionnaires, the HQ step's day and its wait).
`TestPathwayMessagesMigration` runs 00051 up and down. The web and `packages/clinical` tests cover
`inviteWhenText`, `isAmberFlag`, `flagAddedBy`, `pathwayCardOn`, `stepWhen`, `messageText`,
`panelStepWords`, `notUsedText`, `beforeOperation` and `withAnchor` — the one gap being finding 1's
path.

**Tenant isolation.** No new patient-data query is unscoped. `send-invite` is `hosp(...)` in
`staffRoutes`, so `requireHospital` gives a non-member 404 — I confirmed live that Bea Author
(Trust B) gets "You don't have access to this hospital" on a Trust A episode, and the integration
tests assert 404 for Val (Hospital A2) and for Bea. `episode_step_messages` and `episode_flags` are
reached only through the episode, which is already scoped. The new route is in `staffRoutes` only, so
the patient API can't reach it. `GET …/episodes/{eid}/proms` is still hospital-scoped and now 403s
only when **both** switches are off.

**Nothing hardcoded for the UK.** The A-20 grep prints only pre-existing comments in
`apps/web/src/lib/format.ts` and `apps/api/internal/patient/patient.go`. `feature.pathways` is an
ordinary opt-in; the HQ step's send hour is `proms.SendHour` at the hospital's own time zone, and
every date on the Pathway card is sent as the hospital's day (`dayAt`).

**Security.** No secrets or connection strings. The new log lines are IDs only
(`jobs: pathway message for episode %s`, `jobs: pathway invite for episode %s`,
`httpapi: invite note for episode %s`). A message step's words are the trust's own, with only
`{{firstName}}`, `{{hospital}}` and `{{link}}` filled; `settings.BadPlaceholder` refuses anything
else, and the editor warns (a warning, not a check) that a text may be read by someone else.
Clinician-only content is untouched. `cd apps/api && go test ./internal/repocheck` passes.

**What a step's flag holds up: nothing.** I checked this myself, as the brief asked the builder to.
`internal/triage.Decide` guards on `evaluate.Result.Flags` (the HQ's own disclosures), not on
`episode_flags`; `anaesthetist_asa_required_by` alone holds Ready for admission; no worklist query
reads flags. The episode list sends them apart as `amber_flags` and the web draws them amber.

---

## Test results

| Command | Result |
| --- | --- |
| `make lint` | clean (exit 0) |
| `make test` | all green: every Go package ok; Vitest **577** (web), **31** (evaluate), **769** (clinical); CDK **148**; the conductor's |
| `make test-integration` | **36 packages, no FAIL** (exit 0) |
| `cd apps/api && go test ./internal/repocheck` | ok |
| `make e2e` | **1 failed, 140 passed, 5 skipped** (15m50s) — J15's two new journeys pass, J3's invite-at-once passes, and the one failure is the known local-database one, below |

**The one e2e failure is this database, not S61, and it is the same one S60's verification proved.**
`test_j8_reminders.py::test_j8_reminders_then_not_responding` (S16's HQ reminders — nothing S61
touches is in its path) gets the invite but not the reminder: `assert 1 == 2` at
`test_j8_reminders.py:54`. This local database now has **492 hospitals**, left by months of e2e runs;
`RunAllAsOf` makes every hospital's auto-archive due on every QA run, `ClaimDueJob` puts the
auto-archives first (S22 test report 1, F-2) and `jobs.maxPerRun` is 500, so almost nothing else in
that run gets a slot. It is already in [pending.md](../../pending.md) ("A backlog of auto-archives
fills one job run", from S60's test report 1), and [S60's verify.md](../S60-pathway-timeline/verify.md)
reached the same conclusion with 487 hospitals. It is **S22's, and it needs a fresh database or a
per-run share for the auto-archives** — still the thing to look at before the next `make e2e`.

## Spot-checks in Chrome (against the conductor's `make dev`)

1. **The pathway editor's refusal** — finding 1 above, reproduced from a clean page load.
2. **A new episode with an HQ step** (Pat63 R3tester1505, S61 R3 procedure 1500, operation
   01/09/2027): no invite, and the invite card reads *"The care pathway sends the invite on 21 Jul
   2027 (42 days before the operation). Send it now if the patient needs it sooner."* with
   **Send invite now**.
3. **Send invite now** sent the invite by text and email once; the blue line vanished, the button
   became **Resend invite** and the Pathway card's HQ step changed to **"— sent 21 Dec 2026"** in the
   same render, with no reload (report 1 F1 and report 2's exploring 2, both confirmed fixed).
4. **The Pathway card with care pathways on and PROMs off** (Trust A's seeded state) shows
   *THE HQ*, *QUESTIONNAIRE … — not used at this hospital* and *MESSAGE — Hospital A1: getting ready,
   14 days before the operation* with the text message filled in
   ("Hello Pat63, Hospital A1 has a short video for you: the sign-in link") — no raw `{{…}}`
   anywhere (report 2 F1 confirmed fixed).
5. **Permissions:** Cara Clinician (hospital-scoped) is refused the Care pathways page in words; Bea
   Author (Trust B) gets "You don't have access to this hospital" on a Trust A episode.
6. **Amber flags on the episode list:** the earlier rounds' episodes show
   **NOT ANSWERED: EQ-5D-5L** beside the patient's name, amber, not red.

## Worth recording, not a finding

- **"Before the operation" counts `poa + N` and `listing + N` for any N**
  (`internal/pathway/pathway.go` `BeforeOperation`, asserted in `TestBeforeTheOperation` with
  `{Listing, 30, true}`). So "the HQ, 365 days after the POA date" is accepted even though it would
  fall after the operation. This is the builder's own decision 2, recorded in
  [decisions.md](../../decisions.md) and already half-covered by
  [pending.md](../../pending.md)'s "Nothing stops a pathway asking for the HQ later than it could
  ever be answered". Fine as agreed; worth a line in pending.md about the POA and listing anchors
  too.
- `pathway.AfterDischarge` returns `true` for an empty slice. Every caller guards on a non-empty
  list, so it never shows; it reads oddly all the same.

## Hand checks for Rahul

- **Mark PB-741 Done in Jira** once S61 is verified (the builder and the verifier can't reach Jira).

---

## Suggested commits (once finding 1 is fixed and retested)

The [build notes](build-notes.md)' own list of thirteen stands, with a fourteenth for the fix:

1. `api: the pathway's message and HQ steps, and its own switch (S61)`
2. `db: the step messages, the pathway message kind and the step's flag (S61)`
3. `api: the HQ sent by the care pathway, and Send invite now (S61)`
4. `api: the pathway's own messages to the patient (S61)`
5. `api: an amber flag when a questionnaire before the operation isn't answered (S61)`
6. `web: the pathway's messages, the HQ step and the amber flag (S61)`
7. `seed: care pathways on for Trust A (S61)`
8. `e2e: J15's message and HQ steps (S61)`
9. `api: the day a pathway step's message really went, and the notes' wording (S61 test report 1)`
10. `web: the Pathway card's sent day, its reload, and the pathway's flags and tasks (S61 test report 1)`
11. `web: the pathway card's message title, filled in like its words (S61 test report 2)`
12. `web: a questionnaire moved past the operation drops its flag tick (S61 verification 1)`
13. `docs: S61 (CLAUDE.md, decisions, pending, the test plan)`
14. `docs: S61 tested and verified`
