# S61 build notes: the care pathway's messages, the HQ on the timeline, missed forms and its own switch

**Builder session, automatic mode (`make run-sessions FROM=S61`).** Rahul's answers are in
[answers.md](answers.md); nothing here changed the brief. PB-741 is finished by this session —
**marking it Done in Jira is Rahul's** (the builder can't reach Jira).

## The names the brief left to the builder

| Thing | Name chosen | Why |
| --- | --- | --- |
| The message step's kind | `message` | It is a message to the patient, in the pathway's own words. |
| The "Send the HQ" step's kind | `hq` | The HQ is what the rest of the code calls it (`episode_forms.kind = 'hq'`). |
| A form step's "flag if not answered" | `flagIfMissed` | Reads as the editor's label. |
| The switch | `feature.pathways` | The brief names it. |
| The claim table | `episode_step_messages` | One row per step that has sent the patient something (a message's own words, or the HQ's invite). |

## Decided by the builder (automatic mode)

1. **A message step holds all three words — the text message, the email subject and the email body —
   and all three are required.** One channel only would need a rule for what happens when the patient
   has just the other; the editor fills all three in from a sample when the step is added, so it is
   no extra work for a trust. The subject takes the same placeholders.
2. **"Before the operation"** (`pathway.BeforeOperation`, and `beforeOperation` in the browser) is
   `listing`, `poa`, or the **operation** anchor with a **negative** offset: the day of the operation
   is not before it. It is what a flagged questionnaire may use, and how late the HQ step may go (the
   HQ step may also sit **on** the operation day, which is the last moment it could mean anything).
3. **No new column for a waiting invite.** Whether an episode's invite is waiting is worked out from
   its own steps and `episodes.invited_at`, so nothing has to be kept in step when a date moves. The
   episode GET sends it as `inviteStep`.
4. **A step's message is claimed on its own row before it is sent** (`episode_step_messages`,
   migration 00051), as S58's forms are, so it can never go twice if two runners decide together; a
   failure is a General notes line and is **never retried**, like every other message to a patient.
   The HQ step uses the same table, so a failed pathway invite isn't retried either (staff have
   **Resend invite**).
5. **Send invite now sits on the episode's "Patient's invite" card**, where every other invite action
   is; the **Pathway** card shows the HQ step and the day it goes. The brief put the button on the
   Pathway card; two send buttons on one page invite a double send, and the invite card is already
   shown exactly while the HQ isn't complete.
6. **The switch is read when each step falls due** (`pathway.On` through `pathway.Remark`), as
   `proms.Allowed` is — the brief left this to the builder. So switching care pathways off stops
   everything from the next run, and switching them on starts the steps that haven't happened yet; no
   episode is re-written.
7. **With care pathways off, the Pathway card leaves the non-questionnaire steps out altogether**
   rather than marking them "not used here": nothing will ever happen for them at that hospital, and
   the card is then exactly what S57–S59 showed.
8. **A message step's words are shown on the Pathway card** (the text message, in small grey type),
   so a clinician reading the episode can see what the patient has.

## What a pathway step's flag holds up (the brief asked for this to be recorded)

**Nothing.** It is one of S43's `episode_flags`, so it is cleared the same way, but:

- **Auto-triage** (`internal/triage.Decide`) guards on `evaluate.Result.Flags` — the **HQ's own red
  and amber disclosures** from the send — not on the `episode_flags` rows. A standing flag of any
  kind, a rule's included, never blocks a send's auto-triage.
- **Ready for admission** is held back only by `episodes.anaesthetist_asa_required_by` (S43).
- **No worklist** reads flags (`in_worklist` covers statuses, tasks, dates and the PROMs follow-ups).
- The flags are shown on the episode page (the badges and the Flags card) and on each list row.

So an amber "Not answered: …" flag is a note for a clinician and nothing more — which is what the
brief asked for ("it must not hold anything up that S43's rule flags don't").

## Steps, and what was built

1. **`internal/pathway`** — the kinds `message` and `hq` (`Kinds`), a form step's `flagIfMissed`, a
   message's `sms`/`subject`/`email` with the templates' own limits, the shape checks (at most one HQ
   step, never at `baseline`, never after the operation; a message's three words and their
   placeholders; a flag only on a questionnaire before the operation), `On`, `UsableAt`, `Remark`,
   `HQStep`, `BeforeOperation`, `FlagName` and `KindWords`. `settings.FillText` and
   `settings.BadPlaceholder` are new, so a message's own words are filled and checked exactly as a
   template setting is.
2. **Migration 00051** — `episode_step_messages` (the claim), `episode_messages` kind `pathway`, and
   `episode_flags.pathway_step` with a unique index per episode and step (so a step's flag is raised
   **once, even once it has been cleared**); `rule` is now nullable, with a check that a flag is a
   rule's or a step's, never both and never neither.
3. **`feature.pathways`** — a hospital opt-in, off by default, with its help line; the seed turns it
   **on for Trust A** (`demoTrusts` now carries each trust's own settings, which the seed puts back
   on every run).
4. **`invite.Sender.SendPathwayMessage`** — a step's own words through the existing `sendNotice` (its
   `notice` gained `words`, and the subject is filled from the same placeholders).
5. **The HQ step** — `hqInviteWaits` in the episode's own transaction decides whether the invite
   waits (and claims the step when its day has already passed, so the job never sends a second one);
   the create handler writes "The invite will be sent by the care pathway, …" instead of inviting;
   `jobs.stepInvite` sends it on its day through `invite.First`; `POST …/episodes/{eid}/send-invite`
   (audited **`invite.send`**, "Sent the patient's invite early" in the Audit page) is staff's; a change of procedure to a pathway with no HQ step sends a
   waiting invite at once — **only where the old pathway had one** (`hasHQStep`, read before the
   swap), so an invite that merely failed is still Resend invite's business.
6. **Message steps** — `jobs.stepMessages`, one claim and one send each, separately when two fall on
   the same day.
7. **The missed-questionnaire flag** — `jobs.flagMissed`, from `flagSteps` (which follows the pathway
   switch, not PROMs: the questionnaire is PROMs', the flag is the pathway's).
8. **The switch and the card** — `GET …/episodes/{eid}/proms` is refused only when **both** switches
   are off, and carries `pathwayOn` and `promsOn` (and, after test report 1, each sent step's own
   `sentOn` in place of the episode's `invitedAt`); the episode GET carries `pathwayOn`
   and `inviteStep`; the episode list sends the pathway's flags as `amber_flags`.
9. **The web** — `packages/clinical`'s `pathway.ts` (the kinds, the limits, `newMessageStep`,
   `newHqStep`, `beforeOperation`, `hqAnchors`, `fillMessage`, the words); the editor's **Add a
   message** and **Add the HQ**, the message's three boxes with the privacy warning and a preview
   with made-up names, **Flag if not answered** on a questionnaire before the operation, and the HQ
   step's own anchors; the Pathway card's new kinds with sent / not sent / waiting; the invite card's
   blue line and **Send invite now**; amber flag badges.
10. **S60's leftovers** — the "no longer **dated** in the pathway" note; the four strings that still
    said "follow-up questionnaires" (`promsAlreadyStopped`, `promsNotStopped` and both staff reason
    prompts, plus the two General notes stems they go with); and the editor's instrument names, which
    now come from the platform's own list (`@poised/clinical`'s `PROMS`) rather than from
    `GET /o/{oid}/proms`, which is a 403 while PROMs are off for the whole trust.

## TypeScript Rahul may want explained

- **`packages/clinical/src/pathway.ts`** gained the two kinds and a message's three fields on the
  same `Step` type Go stores, plus `beforeOperation` (the same rule as Go's `BeforeOperation`) and
  `fillMessage` (a one-pass `{{placeholder}}` replace, the same as `settings.FillText`), used only
  for the editor's preview. `withAnchor` now **drops `flagIfMissed`** when a questionnaire moves past
  the operation, so the editor can't build a step Go would refuse.
- **`apps/web/src/features/pathways/pathways.ts`** now takes its instrument names from
  `@poised/clinical`'s `PROMS` (the platform's list) instead of the trust's PROMs page, so the editor
  reads "EQ-5D-5L" even where PROMs are off and that page is a 403.
- **`apps/web/src/features/episodes/status.ts`** gained `inviteWhenText` (the blue line's words) and
  `isAmberFlag` (a flag with a `pathwayStep` is the pathway's, shown amber). Both are pure and tested.

## Differences from the plan

- **The brief put "Send invite now" on the Pathway card**; it is on the Patient's invite card instead
  (decision 5 above). The Pathway card shows the HQ step and its day.
- **The brief suggested `episodes.invite_due_at` "or the like"**; nothing was added (decision 3).
- Everything else in the Build list is as written.

## Tests

| Command | Result |
| --- | --- |
| `make lint` | clean |
| `make test` | Go: every package ok; Vitest 571 (web), 31 (evaluate), 769 (clinical); CDK 148; the conductor's |
| `make test-integration` | 36 packages, no FAIL |
| `make e2e` | **not run by the builder**: `make dev` isn't running in a build round (the conductor starts the app for the test rounds and the verification). J15 gained two journeys — a message step written in the editor, and the HQ step being offered once — and `test_j15_proms.py` compiles. |

**New or changed automated tests**

- `internal/pathway/pathway_test.go`: the two new kinds read; nine refusals (an unknown kind, two HQ
  steps, the HQ with the HQ, the HQ after the operation and after discharge, the HQ with words, a
  message at baseline, a message with no words or no subject, an unknown placeholder, a message with
  a team, a flag on information, a flag after discharge, a flag on the operation day); a message too
  long; two different messages on one day allowed and two identical ones refused; `BeforeOperation`;
  the switch holding back everything but the questionnaires; PROMs off holding back only the
  questionnaires; the HQ step's day and its wait. Two S60 tests were changed in wording only (the
  "unknown kind" case moved, and the opt-in test now says care pathways are on).
- `internal/httpapi/pathway_messages_integration_test.go` (new, 13 tests): the HQ step's invite on its
  day with the reminders following it; waiting for the operation date; a day already past inviting at
  once; a moved date moving a waiting invite; a change of procedure sending it; cancelling stopping
  it; **the five cases for `send-invite`**; a message step once on its day in its own words; two
  messages on one day; the opt-out not stopping them; the flag raised, cleared and never raised
  again; no flag without the tick; care pathways off; PROMs off; **the five cases for the switch's
  own route**.
- `internal/apitest/migrations_integration_test.go`: `TestPathwayMessagesMigration` (the claim once,
  the `pathway` message kind, the step's flag once even once cleared, a flag that is a rule's or a
  step's, and the down migration keeping the rules' flags).
- `packages/clinical/src/pathway.test.ts` and `apps/web/src/features/{episodes,pathways}`: the kinds'
  words, a new message step's placeholders, the preview, `beforeOperation` and the flag dropped on a
  move, the panel's "sent / not sent", `notUsedText` naming questionnaires only, `inviteWhenText` and
  `isAmberFlag`, and the editor's instrument names with no PROMs page.

## Test report 1's failures, and what was done (round 1 → 2)

Report 1: **13 passed, 4 failed, 2 blocked**. All four failures were real, all four are fixed
test-first; nothing in the brief changed.

1. **The Pathway card said a step was "sent" on the step's own day** (F1), so an invite sent today by
   **Send invite now** read "sent 7 Feb 2027", and the date moved again when the operation date was
   edited. The step view now carries **`sentOn`**, the day the message really went **at the
   hospital** (`episode_step_messages.tried_at` for a message, `episodes.invited_at` for the HQ
   step), and the card says that; with nothing to go on it says only "— sent", never the due day.
   `GET …/episodes/{eid}/proms`'s `invitedAt` is gone with it: each step now answers for itself.
   - Found while rewriting it: **the HQ step's "not sent" never showed.** The step view read its
     claim rows into a map of step → *sent*, then tested `tried[step.ID]`, which is the `sent` flag,
     not "there is a row": an invite the pathway tried and failed to send read as though its day had
     not come. It now asks whether the row exists, which is what "tried and nothing went" means,
     with `TestAnInviteThePathwayCouldNotSendSaysSo` (a record with no mobile and no email).
   - Tests: `TestThePanelSaysTheDayTheStepsMessageWent` (the invite sent weeks early, then a job that
     runs two days late), and `stepWhen`'s cases in `promsWords.test.ts`.
2. **The Pathway card didn't follow a change of dates until the page was reloaded** (F2): the episode
   page re-fetched it only `if (data.promsOn)`, while the card itself is drawn whenever **either**
   switch is on — so with care pathways on and PROMs off (the tester's own setup, and Trust A's seed)
   it kept the old dates. All four places now use one pure helper, **`pathwayCardOn`**.
   - Tests: `pathwayCardOn` in `status.test.ts`.
3. **A pathway step's flag and task were labelled as a rule's, with an empty rule name** (F3): the
   Flags card's badge was the rules' red (the badges beside the patient's name and on the list rows
   were already amber) and its caption read `Added by the rule “”`; a task step's task read
   `Added by rule:` with nothing after it. The card's badge is amber for a step's flag, the caption
   is **`flagAddedBy`** ("Added automatically from the care pathway", following S59's "Added
   automatically from the PROMs results"), and `ListTasks` now sends **`fromStep`** so `taskHistory`
   says the same for a task step's task.
   - Tests: `flagAddedBy` in `status.test.ts`, the pathway case in `tasks.test.ts`, and the task API's
     `fromStep` in `TestTaskStepMakesOneTask`.
4. **The General notes still said "PROMs follow-up" for a questionnaire before the operation** (F4):
   S60's rule reached the words the patient and the panel read, but not the four automatic lines for
   stopping, starting again, cancelling and archiving. `CloseOpenFollowups`, `ReopenFollowups` and
   `CloseRecordsFollowupForms` now **return each form's time point**, and the lines go through
   S60's own `pathway.FormsNote` (and a new `pathway.ClosedNote`, which replaces `proms.ClosedNote`);
   `httpapi`'s own `allAfterDischarge` moved to **`pathway.AfterDischarge`** so there is one rule.
   - Tests: `TestEndedFormsNote` and `TestClosedNote` (unit), and
     `TestTheNotesDoNotCallAQuestionnaireBeforeTheOperationAFollowUp` (integration: stop, start
     again and cancel, each line checked and "PROMs follow-up" checked absent).

**"Found while exploring" 1 (the card showed the placeholders unfilled)** is fixed too:
`messageText` fills `{{firstName}}` and `{{hospital}}` from the episode and the hospital, and names
the link ("the sign-in link") rather than printing a URL on the episode page.

**"Found while exploring" 2 (a patient with many episodes couldn't sign in)** could not be
reproduced, and looks like a mis-copied token rather than a fault:

- The reported link's token is well formed (43 characters), but **there is no `login_links` row with
  its hash** in the development database — so the API's 404 was correct for that token.
- The same patient (*Pat61 Tester1230*) has 22 invite links, and the **newest link of each episode is
  not revoked**, so a freshly sent link of theirs works.
- Nothing in the code ever **deletes** an invite link: cancelling revokes (`RevokeEpisodeInvites`),
  a send that reached nobody revokes (`RevokeLink`), closing an account revokes the records' invites
  and deletes only the **account's own** links (an invite link has no `account_id`). A revoked row
  still exists, and this one does not.
- A single wrong character in a 43-character base64url token (`l`/`I`/`1`, `O`/`0`) gives a different
  hash and exactly this refusal.

**T-14 in the test plan asks the tester to settle it** by clicking the link in the captured message
rather than copying it. Nothing was changed in the sign-in code on a guess.

**Items 3, 4, 5 and 6** of "found while exploring" need nothing: the double send is already guarded,
the double fetch is React's development double-effect (every request a 200), the trimmed leading
spaces are the editor doing the right thing, and the re-sorted step cards are why a refusal names the
card's place on screen (the test plan now says so).

**Tests after the fixes:** `make lint` clean; `make test` all green (web 576, evaluate 31, clinical
769, CDK 148, the conductor's 51, every Go package ok); `make test-integration` 36 packages, no FAIL.

## Test report 2's failure, and what was done (round 2 → 3)

Report 2: **19 passed, 1 failed, 0 blocked**. The one failure was real and is fixed test-first;
nothing in the brief changed.

1. **The Pathway card still showed `{{hospital}}` in a message step's title** (F1). Report 1's
   "found while exploring" 1 was fixed for the **text message** underneath (`messageText`) but not
   for the step's **own title**, which is the email's **subject** and takes the same placeholders —
   so the card read `{{hospital}}: getting ready` with the filled line directly below it, and the
   editor's own preview disagreed with the episode page.
   - **`panelStepWords` now takes the episode's `who`** and fills a message step's subject with the
     same `fillMessage` and the same `linkWords` ("the sign-in link") as the text message. A message
     with no subject keeps its "A message" fallback, and every other kind is untouched.
   - The two places that list **questionnaire steps only** (`notUsedText`, `laterText`) pass no
     `who`, and the **pathway editor** deliberately passes none either: a trust writing the words
     must see its own placeholders as they are (it has its own filled preview beside the boxes).
   - Test: `fills the placeholders in a message step's title too` in `promsWords.test.ts` (the
     subject with `{{hospital}}`, with `{{firstName}}` and `{{link}}`, the no-subject fallback, and
     the HQ step unchanged).

**"Found while exploring" 2 (the card didn't follow Send invite now until F5)** is fixed too, and it
was the last path of report 1's F2: the episode page had four places that refetched the episode
**and** the pathway card, and `onSent` (the invite card) was the fifth, refetching only the episode.
All five now go through one callback, **`reloadAll`**, so another path can't be missed. There is no
automated test for it: the web tests are pure helpers (`pathwayCardOn` covers the rule itself), and
the project has no component-render harness; the tester re-checks it, as they did for F2.

**"Found while exploring" 1 (the HQ step's day vs the General notes' day under the time machine)**
was **left alone on purpose**, which the tester themself called "not a failure, cosmetic / local
only":

- The HQ step reads `episodes.invited_at`, which `invite.First` stamps with the **real** clock, while
  a message step and the General notes read the **job's** clock. The two differ only with the
  `/qa/jobs` time machine; on AWS, and in any real run, they are the same moment.
- Reading the claim row's `tried_at` for the HQ step instead would be **wrong** in a case that really
  happens: the pathway tries and fails (a row with `sent = false`, a General notes line, no retry),
  then staff press **Resend invite** weeks later — the card would then say "sent" on the day of the
  **failed** attempt. `invited_at` is the day an invite really reached the patient, whichever send it
  was, which is what the card is saying.
- Making them agree properly means `invite.First` stamping `invited_at` from the injected clock
  rather than `now()`, which is S14's invite path and outside this brief. Noted in
  [docs/pending.md](../../pending.md) instead.

**Items 3–9** of "found while exploring" need nothing: the out-of-range refusal, the long message
with an emoji, two messages on one day, and the two refused date entries are all the agreed
behaviour, confirmed; items 6, 7 and 8 are the local `/qa/jobs` page (500 jobs a press, the old e2e
episodes auto-archiving, the `datetime-local` field), which is a testing aid, not the product.

**Tests after the fixes:** `make lint` clean; `make test` all green (web **577**, evaluate 31,
clinical 769, CDK 148, the conductor's 51, every Go package ok); `make test-integration` 36 packages,
no FAIL.

## Hand checks for Rahul

- **`make e2e`** (the verifier runs it): J15's two new journeys, and J3's invite-at-once, which the
  seed's own procedures still exercise.
- **Mark PB-741 Done in Jira** once S61 is verified.

## Suggested commits

One per step, each with its tests.

1. `api: the pathway's message and HQ steps, and its own switch (S61)`
   — `internal/pathway`, `internal/settings` (`feature.pathways`, `FillText`, `BadPlaceholder`),
   their unit tests.
2. `db: the step messages, the pathway message kind and the step's flag (S61)`
   — migration 00051, the queries, the regenerated `internal/db`, `TestPathwayMessagesMigration`.
3. `api: the HQ sent by the care pathway, and Send invite now (S61)`
   — `invites.go`, `episodes.go`, `pathway_episode.go`, `jobs/pathway.go`'s `stepInvite`, the router,
   the integration tests for the HQ step.
4. `api: the pathway's own messages to the patient (S61)`
   — `internal/invite`'s `SendPathwayMessage`, `jobs.stepMessages`, their integration tests.
5. `api: an amber flag when a questionnaire before the operation isn't answered (S61)`
   — `jobs.flagMissed`, the flag queries and views, the integration tests.
6. `web: the pathway's messages, the HQ step and the amber flag (S61)`
   — `packages/clinical`'s `pathway.ts`, the editor, the Pathway card, the invite card, the flag
   badges and their tests.
7. `seed: care pathways on for Trust A (S61)`
8. `e2e: J15's message and HQ steps (S61)`
9. `docs: S61 (CLAUDE.md, decisions, pending, the test plan)`
10. `api: the day a pathway step's message really went, and the notes' wording (S61 test report 1)`
    — `sentOn` on the step view, `pathway.ClosedNote`/`AfterDischarge`, the three queries' time
    points, `ListTasks`'s `fromStep`, and their tests.
11. `web: the Pathway card's sent day, its reload, and the pathway's flags and tasks (S61 test report 1)`
    — `promsWords.ts`, `status.ts`, `tasks.ts`, `EpisodePage.tsx`, `PromsPanel.tsx` and their tests.
12. `web: the pathway card's message title, filled in like its words (S61 test report 2)`
    — `promsWords.ts` (`panelStepWords` takes the episode's names), `PromsPanel.tsx`,
    `EpisodePage.tsx`'s one `reloadAll`, and `promsWords.test.ts`.
13. `docs: S61 tested (the three rounds, and what they settled)`
    — `docs/sessions/README.md`'s row, `docs/decisions.md` §2 and §5, these build notes.

## Test report 3: all passed (round 3, 21 Dec)

Report 3: **17 passed, 0 failed, 0 blocked. Nothing to fix, and no hand checks for Rahul** beyond
`make e2e` (the verifier runs it) and marking PB-741 Done in Jira.

- Report 2's one failure (the `{{hospital}}` in a message step's **title**) was re-checked on this
  round's episodes **and** on report 2's own episode, and reads "Hospital A1: getting ready, 14 days
  before the operation".
- Report 2's "found while exploring" 2 (the card not following **Send invite now** until F5) is
  confirmed fixed: the card changes in the same render, with no reload.
- Its five notes from exploring need nothing. Four confirm the agreed behaviour (an anchor moved past
  the operation drops the flag tick, as `withAnchor` is meant to; a stale second **Stop these
  questionnaires** is refused in words; a cancelled episode keeps its Pathway card but loses the
  invite card and the Stop button; the local `/qa/jobs` page still does about 500 jobs a press, which
  is `pending.md`'s S60 note). The fifth is the tester's own tooling (Mantine's `Select` needs a real
  click), not the app's.

**Final test run (21 Dec, after the docs were updated):** `make lint` clean; `make test` green — every
Go package ok, Vitest **577** (web), **31** (evaluate), **769** (clinical), CDK **148**, the
conductor's **51**; `make test-integration` **36 packages, no FAIL**; `internal/repocheck` ok. `make
e2e` is still the verifier's (it needs `make dev`).

## Finish

- `docs/sessions/README.md`: S61's row is **Tested 21 Dec**, with what was built and the three rounds.
- `docs/plans/README.md`: **no row to change.** PB-741 is not one of the plans F1–F4 or C1–C10 (S60's
  row doesn't exist either); it sits under "After plan C9 (local)" in the sessions README, which is
  where its status lives. C9 is already Done (13 Dec).
- `docs/decisions.md` §2: a new entry, "S61 passed manual testing (reports 1–3), and what the three
  rounds settled" — the four rules the fixes settled (placeholders filled wherever the episode page
  shows a trust's own words, the day a step's message really went, a pathway step's flag and task
  being the pathway's and not a rule's, and one `reloadAll` on the episode page), and the round-1 fix
  that finished S60's "nothing names a point in the care" rule. §5's first open item now says S61
  finishes PB-741 and that the Jira story is Rahul's to close.
- `CLAUDE.md` and `docs/pending.md` were updated during the build and need nothing more.

## Verification 1's finding, and what was done (round 3 → 4)

[verify.md](verify.md): **Needs fixes**, one finding. Everything else in the brief was found built,
tested and right, with `make lint`, `make test`, `make test-integration` green on the verifier's own
run and the one `make e2e` failure the known auto-archive backlog (`pending.md`, S22's, not S61's).

**Finding 1 — the editor could still build a step Go refuses, and then hid the control that would fix
it.** `withAnchor` drops a questionnaire's `flagIfMissed` when it moves past the operation, but the
**Days (− before)** box's handler was `onChange={(n) => onChange({ ...step, days: n })}`, which kept
the flag at any new offset. The **Flag if not answered** checkbox is drawn only while
`beforeOperation(step.anchor, step.days)`, so at *the operation, +20* the flag was still set and the
checkbox was gone: **Save changes** was refused ("only a questionnaire before the operation can be
flagged when it isn't answered") with nothing on screen for the trust to change. Nothing was saved
and no stored data was wrong — an editor dead-end.

**Fixed test-first:**

1. **Red:** two cases in `packages/clinical/src/pathway.test.ts`, beside the existing `withAnchor`
   one — "drops a questionnaire's flag when its offset moves past the operation" (`-20 → -5` keeps
   it, `→ 20` and `→ 0` drop it, and the new offset is kept) and "keeps every other step's own fields
   when its offset moves" (information and task steps are untouched). Both failed:
   `TypeError: withDays is not a function`.
2. **Green:** a new `withDays(step, days)` in `packages/clinical/src/pathway.ts`, three lines, the
   twin of `withAnchor`'s own rule: it sets the offset and deletes `flagIfMissed` when
   `!beforeOperation(step.anchor, days)`. `apps/web/src/features/pathways/PathwaysPage.tsx:361` now
   calls it in place of the inline spread.

Dropping the tick (rather than greying the checkbox with a reason) matches `withAnchor` and S61
answers 4, which the verifier named as the preferred fix. Taking **Days** back below zero brings the
checkbox back **unticked**, which is the honest reading: the flag was dropped, not hidden.

**Also recorded, from the verifier's "worth recording, not a finding":**
`docs/pending.md`'s "Nothing stops a pathway asking for the HQ later than it could ever be answered"
now also says that "before the operation" counts `poa + N` and `listing + N` for **any** N, so a
questionnaire counted forwards from either anchor may be flagged though its window could fall after
the operation. No code change: that is the builder's own decision 2, already in `decisions.md`.
`pathway.AfterDischarge` returning `true` for an empty slice is left alone — every caller guards on a
non-empty list, so it can never show, and changing it would be scope the brief doesn't ask for.

**TypeScript Rahul may want explained:** `withDays` is the same shape as `withAnchor` already in that
file — it copies the step, writes the new day count, and removes the flag when the new day is not
before the operation, so the editor can never hand Go a step Go refuses.

**Test run after the fix (21 Dec):** `make lint` clean; `make test` green — every Go package ok,
Vitest **577** (web), **31** (evaluate), **771** (clinical, +2), CDK **148**, the conductor's **51**;
`make test-integration` **36 packages, no FAIL**; `e2e/journeys/test_j15_proms.py` **11 passed**
against the conductor's `make dev` (the pathway editor's own journeys; the rest of `make e2e` is
unchanged by a one-line editor fix and still carries the known auto-archive failure).

**Test plan:** a round-4 note at the top, and **T-06 step 3** now walks the Days box as well as the
Counted-from box.

### Suggested commit 14 (after the thirteen in the list above)

14. `web: a questionnaire moved past the operation drops its flag tick (S61 verification 1)`
    — `packages/clinical/src/pathway.ts` (`withDays`), `pathway.test.ts` (two cases),
    `apps/web/src/features/pathways/PathwaysPage.tsx`, `docs/pending.md`, the test plan and these
    build notes.

## Test report 4: all passed (round 4, 21 Dec)

[Report 4](test-report-4.md): **20 passed, 0 failed, 0 blocked. Nothing to fix, and no hand checks
for Rahul** beyond `make e2e` (the verifier runs it) and marking PB-741 Done in Jira.

- **Verification 1's fix was re-checked in full** (T-06 step 3): with the questionnaire step at *the
  operation*, **−20**, *Open for 2* and *Flag if not answered* ticked, moving **only** *Days* to
  **20** takes the checkbox away, taking it back to **−20** brings it back **unticked** (dropped, not
  hidden, which `withDays` is meant to do), and ticking it again and saving is accepted with no
  refusal naming the step. The anchor half behaves as in round 3.
- The plan's six regression cases and the main happy paths were re-run and pass; nothing else broke.

**Its "found while exploring" items need no code change:**

1. **A pathway job waking once a day on the T-02 episode** is **S58's own PRM-08 rule**, not an S61
   fault. The episode's questionnaire step is EQ-5D-5L, which Trust A had switched **off** again by
   that point, so the form is held and `proms.NextSend` points the job at the next
   `proms.SendHour` — exactly what S58 verification 4 asked for, because an opt-in switched off for a
   day must not lose the whole window. The HQ step itself is already left out of `stepsDue` once
   `episodes.invited_at` is set, which is why **no second invite ever goes**; the tester confirmed the
   invite rows and the unclaimed step. One job row a day until the episode is archived is the price
   of looking again, and it was agreed in S58.
2. **The `/qa/jobs` page doing about 500 jobs a press**, with ~10,000 old `followup` rows in this
   development database, is the local testing aid and already in [pending.md](../../pending.md)
   (S60's note); the app itself is right.
3–6. The cancelled episode finishing its job at once, `…/proms` answering 200 with PROMs off while
   care pathways are on, the flag tick being dropped rather than hidden, and Mantine's `Select`
   needing a real click are all the agreed behaviour (3 and 4 are what S61 built, 5 is
   verification 1's fix working, 6 is the tester's tooling).

**Tests after round 4 (no code changed in this round; docs only):** `make lint` clean; `make test`
green — every Go package ok, Vitest **577** (web), **31** (evaluate), **771** (clinical), CDK **148**,
the conductor's; `make test-integration` **36 packages, no FAIL**.

### Finish, after report 4

- `docs/sessions/README.md`: S61's row now carries verification 1's finding and its fix, and report 4.
- `docs/decisions.md` §2: the entry is now "S61 passed manual testing (reports 1–4), and what the
  four rounds settled", with report 4's re-check of the Days box recorded under the fifth rule.
- `docs/plans/README.md`: still **no row to change** (PB-741 isn't one of F1–F4 or C1–C10).
- Commit 13 (`docs: S61 tested`) now also carries these round-4 docs; commit 14 is verification 1's
  fix. Nothing else was added.
