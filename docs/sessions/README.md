# Work sessions

Plans F1–F4 and C1–C2 split into **17 sessions** (plus S02a, a bug fix). Together they deliver the six platform features:
- superadmin;
- hospital onboarding;
- staff and patient invites;
- permissions;
- staff in several hospitals;
- patients in several hospitals.

Each session is small enough for one Claude session, and ends with something a tester can try in a browser.

Plan C3 is split into **S18–S22** (20 Oct), plan C4 into **S23–S26** (21 Oct), plan C5 into **S31–S36** (25 Oct), plan C6 into **S38–S45** (26 Oct), plan C7 into **S46–S49** (29 Oct), plan C8 into **S50–S53** (15 Nov), and plan C9 into **S54–S59** (19 Nov). Plan C10 gets split the same way when we reach it.

## How a session runs

There are three roles, each in its own Claude session:

| Role | Skill | Does |
| --- | --- | --- |
| **Builder** | `/build-session <id>` | Asks the brief's questions, builds test-first, writes `test-plan.md`, then fixes whatever the tester reports. |
| **Tester** | `/manual-test <id>` | A **new** session each time. It drives the real app in Chrome like a manual tester, never touches code, and writes `test-report-<n>.md`. |
| **Verifier** | `/verify-session <id>` | Reviews the diff, runs every test, spot-checks in the browser, writes `verify.md`, and offers the commits. |

```
you: /build-session S08 ─► builder: questions → build (TDD) → test-plan.md
                           "start make dev, then /manual-test S08 in a new session"
you: /manual-test S08 ───► tester: browser → test-report-1.md → "tell the builder"
you (in builder): "Test report 1 is ready." ─► builder: fixes test-first
                           "/manual-test S08 retest in a new session"
        … repeat until a report says everything passed …
you: /verify-session S08 ─► verifier: review + tests + spot-check → verify.md → "commit?"
```

## Automatic runs with no chat open: `make run-sessions` (recommended, 5 Dec)

**A script (`tools/conductor/conductor.py`) runs the same loop as `/run-sessions`, with every agent a fresh `claude -p` process.** No agent has seen any earlier one: a new builder for the build and for every fix round (it carries on from `build-notes.md`), a new tester every round, a new verifier every verification. It runs in a terminal, so no Claude chat has to stay open.
- **It reads where a session stands from its folder,** plus a small state file in `.conductor/` (gitignored, with a log and each agent's full output). If it stops, run the same command again and it carries on.
- **It restarts the app** (`make migrate seed`, `make dev`) before every test round and verification, and stops it at the end.
- **Crashes and stalls:** an agent that ends without a `STATUS:` line, or prints nothing for 45 minutes, is killed with anything it started and run again, up to 3 times. **A lost connection to Claude's API** (`API Error: … ENOTFOUND`, the Mac's network) doesn't use up a try: it waits until `api.anthropic.com` answers again (up to 3 hours, 10 times), then starts a new agent, which carries on from `build-notes.md` (5 Dec: S58's first run lost three tries to one outage).
- **It stops for you only** for questions (the brief's "Ask Rahul first" without an `answers.md`, or a builder's `questions.md`), a limit, or something blocked. A Mac notification says why. Answer in the session's `answers.md` (or ask Claude to ask you and write them), then run it again.
- **Limits (Rahul, 5 Dec):** **6 test reports** and **3 verifications** per session. Running it again after a limit means "one more round".

**Start it:**
1. Stop your own `make dev`. Docker running; Chrome open with Claude in Chrome connected (only the browser the testers should use, or name it with `BROWSER=`).
2. `caffeinate -dis make run-sessions FROM=S58` (or `FROM=S58 TO=S59`). `python3 tools/conductor/conductor.py S58 --dry-run` prints the next agent's prompt without running it.
3. Agents run in permission mode `auto`. The same rules hold: commit locally after Verified, **never push**, no AWS, no real messages.

## Automatic runs in a chat: `/run-sessions`

**One Claude session (the conductor) runs the whole loop for you.** It takes each session in the run order below through four stages:
1. a **builder** agent;
2. a **new tester agent for every test round**, with the report going back to the same builder until everything passes;
3. a **verifier** agent;
4. a local commit to `master`.

Then it moves on to the next session. It stops only for your questions or a limit, and sends a phone notification when it does.

**Start it:**
1. Stop your own `make dev`, because the conductor runs and restarts it itself.
2. Make sure Docker is running and Chrome is open, with Claude in Chrome connected.
3. Run `caffeinate -dis` in a terminal, so the Mac doesn't sleep.
4. Open a new Claude session in the repo, in a permission mode that lets it edit files and run `make`, `go`, `npm`, `docker` and `git`. Otherwise permission prompts stall the run.
5. Type `/run-sessions`. That runs from the first session that isn't Verified to the end of the local phase. Or give a range, e.g. `/run-sessions S08 S11`.
6. Answer the questions it asks at the start. Every brief's "Ask Rahul first" items are asked then, in one sitting.

**What it may and may not do** (agreed 12 Oct):
- It **commits locally to `master`** after each Verified verdict. **It never pushes.**
- **Limits:** at most **6 test rounds** and **3 verifications** per session (raised from 4 and 2 on 5 Dec, after S57 needed 6 and 3). Past either, it stops and asks you.
- It never touches AWS, and never sends real email or SMS.
- It never runs an AWS-phase session unless you name it.

**Resume:** if a run stops (a closed laptop, a crash, or after a question), type `/run-sessions` again in a new session. It reads `run-state.md` and each session's folder, and carries on from where it was.

**The manual way still works.** The table below is for running a session by hand.

## What you type (by hand)

| When | Where | Type |
| --- | --- | --- |
| Start a session | a new Claude session | `/build-session S01` |
| The builder says the test plan is ready | start `make dev` in **your own terminal**, then open a new Claude session | `/manual-test S01` |
| The tester has finished | the **builder** session | `Test report 1 is ready.` |
| The builder has fixed things | a new Claude session | `/manual-test S01 retest` |
| The builder says it's tested | the planning session, or a new one | `/verify-session S01` |
| The verifier asks to commit | the verifier session | yes or no |

## Rules

- **One session at a time, in order.** A session starts only when the one before it is **Verified and committed**, so unreviewed changes never pile up.
- **A fresh Claude session for every builder and every test round.** Testers must not carry the builder's assumptions.
- **During testing by hand, `make dev` runs in your own terminal.** Servers that Claude starts are stopped after a time limit. (An automatic run restarts it before each test round instead.)
- **Nothing is committed until it's verified.** By hand, only with your yes. In an automatic run, with your standing yes (local commits only, never a push).
- **A brief changes only with your yes.** Builders ask rather than widen the scope.
- **Each session's files live in its folder:**
  - `brief.md` (the scope);
  - `build-notes.md` (the builder's notes);
  - `test-plan.md`;
  - `test-report-<n>.md`;
  - `verify.md`.

## Before S01

1. **Commit the planning docs:** this folder, `.claude/skills/`, and the 8 Oct decisions. Then S01's diff holds only S01's work.
2. **Set up Chrome** with the Claude in Chrome extension connected. The tester and verifier use it.
3. **Start the paperwork early,** because it takes days:
   - your one-off AWS setup, before S06 (F4 Step 0, about 30 minutes);
   - SES production access and UK SMS sender registration, before S17. Both are in the AWS phase.

## Sessions

**Status values:** Not started → Building → Testing → Tested → **Verified**.

### Done

| ID | Plan | Builds | Needs from you first | Status |
| --- | --- | --- | --- | --- |
| [S01](S01-integration-harness/brief.md) | F1 | Integration test harness, plus tests for the authoring routes | Docker running | Verified |
| [S02](S02-workflow-route-tests/brief.md) | F1 | Integration tests for the episode, patient and clinician routes | — | Verified |
| [S02a](S02a-answer-revisions/brief.md) | F1 | Bug fix: a stale save of clinician or patient answers gets a 409, not a silent overwrite (S02 report 2, X-1); an episode PATCH can't put back a status that just changed | Answered 9 Oct | Verified (11 Oct) |
| [S03](S03-e2e-journeys/brief.md) | F1 | Playwright journeys J1–J5 and `make e2e` | Python 3.12+ | Verified (12 Oct) |

### Local phase: now, run in this order

Everything runs on your Mac. Email and SMS are captured, not sent; the dev login stands in for Cognito; a local store in Go stands in for S3 (C8, S50, answered 15 Nov: MinIO no longer ships images). No AWS (decided 12 Oct).

| ID | Plan | Builds | Needs from you first | Status |
| --- | --- | --- | --- | --- |
| [S04](S04-react-vite/brief.md) | F2 | Next.js → React + Vite + React Router | Answered 12 Oct: rename to Poised | Verified (12 Oct) |
| [S05](S05-lambda-entrypoints/brief.md) | F3 | `internal/config` (per-country values), the staff and patient routers split, `GET /api/config`; local only | — | Verified (12 Oct) |
| [S08](S08-trusts-permissions/brief.md) | C1 | Trusts, hospitals, memberships, role ladder, hospital picker | Answer the brief's questions (incl. the `dev` branch) | Verified (13 Oct) |
| [S09](S09-staff-invites/brief.md) | C1 | Staff list, invites, change role, remove access | — | Verified (13 Oct) |
| [S10](S10-superadmin-console/brief.md) | C1 | Superadmin console: trusts, hospitals, suspend, opt-ins, settings | Answer the brief's questions | Verified (13 Oct) |
| [S11](S11-audit-log/brief.md) | C1 | Audit log and CSV export | Answered 12 Oct | Verified (13 Oct) |
| [S13](S13-patient-records/brief.md) | C2 | Patient records, NHS number check, search, episodes per hospital | Answered 12 Oct | Verified (13 Oct) |
| [S14](S14-patient-invites/brief.md) | C2 | Invites by SMS and email, magic link + date of birth, submit | Answered 12 Oct | Verified (13 Oct, verification 3; X-1 skipped by Rahul, in pending.md) |
| [S15](S15-patient-home/brief.md) | C2 | Patient accounts across trusts, sign-in link, patient home | Answered 12 Oct (PAT-10 built now) | Verified (13 Oct, verification 2; the unjoined-twin sign-in is an accepted risk; R-6 a hand check) |
| [S16](S16-jobs-reminders/brief.md) | C2 | Jobs, reminders and "not responding", run by a local timer; messages captured | Answered 12 Oct (any time; starting stops reminders); 13 Oct answers 3–5 | Verified (13 Oct, verification 1; minor follow-ups in pending.md) |

### AWS phase: later, before the first demo or customer, with you there

These need your AWS setup, GitHub pushes and real messages, so they don't run unattended.

| ID | Plan | Builds | Needs from you first | Status |
| --- | --- | --- | --- | --- |
| [S06](S06-aws-qa-stack/brief.md) | F3 + F4 | The Lambda adapter, the CDK app, `infra/countries.py`, the QA environment on AWS | **AWS Step 0 done** | **Verified** (14 Oct, [verify.md](S06-aws-qa-stack/verify.md), verification 1; test report 1: 19 of 19 passed; QA: https://main.d33kh0gi8vk83v.amplifyapp.com) |
| [S07](S07-pipeline/brief.md) | F4 | CodePipeline with test gates, the "add a country" runbook | Push access for test pushes | **Verified** (14 Oct, [verify.md](S07-pipeline/verify.md), verification 1; test report 1: 17 of 17 passed; pipeline live, runs R1–R4 as planned, proof done) |
| [S12](S12-cognito-signin/brief.md) | C1 | Real staff sign-in with Cognito + MFA, on QA | Answered 14 Oct (Essentials: checked in the docs) | **Verified** (14 Oct, [verify.md](S12-cognito-signin/verify.md), verification 1; test report 2 all passed; hand checks T-08, T-09, R-05, H-1–H-3; deployed to QA by hand, the pipeline takes over at the next push) |
| [S17](S17-aws-messaging-jobs/brief.md) | C2 | Jobs Lambda + EventBridge schedule, SES and SMS on AWS, real sending switched on | **SES/SMS approvals** | **Verified** (15 Oct, [verify.md](S17-aws-messaging-jobs/verify.md), verification 1; test report 2 all passed, run locally as Rahul chose; report 1 on QA blocked at Cognito's sign-in, its AWS checks passed; a real email and a real text from POISED reached Rahul; hand checks in verify.md; deployed to QA by hand, the pipeline takes over at the next push) |

### Plan C3: episode lifecycle (local, run in this order)

Split on 20 Oct. These run locally like the local phase above, with messages captured. A push afterwards deploys them to QA through the pipeline.

| ID | Plan | Builds | Needs from you first | Status |
| --- | --- | --- | --- | --- |
| [S18](S18-episode-forms/brief.md) | C3 | `episode_forms`: answers move from the episode to its HQ form. No visible change; a full regression | Answered 20 Oct ([answers.md](S18-episode-forms/answers.md)) | **Verified** (20 Oct, [verify.md](S18-episode-forms/verify.md)) |
| [S19](S19-procedures/brief.md) | C3 | The trust's procedure list (PRC-01); procedure, planned date and POA date on the episode; the procedure picks the default HQ | Answered 20 Oct ([answers.md](S19-procedures/answers.md)) | **Verified** (21 Oct, [verify.md](S19-procedures/verify.md)) |
| [S20](S20-statuses/brief.md) | C3 | The transition table, every status (admitted, discharged, cancelled), status events, cancel, re-open, the episode revision; J9b | Answered 20 Oct ([answers.md](S20-statuses/answers.md)) | **Verified** (21 Oct, [verify.md](S20-statuses/verify.md)) |
| [S21](S21-tasks-worklists/brief.md) | C3 | Episode tasks (TSK-01), worklists on the clinician home (EPI-02), status messages to the patient (EPI-08) | Answered 20 Oct ([answers.md](S21-tasks-worklists/answers.md)) | **Verified** (21 Oct, [verify.md](S21-tasks-worklists/verify.md)) |
| [S22](S22-archive/brief.md) | C3 | Archive and un-archive, the daily auto-archive job (EPI-05), a patient closing their account (EPI-09); J9 | Answered 20 Oct ([answers.md](S22-archive/answers.md)) | **Verified** (21 Oct, [verify.md](S22-archive/verify.md)) |

### Plan C4: question keys and pre-fill (local, run in this order)

Split on 21 Oct. Local like C3, with messages captured.

| ID | Plan | Builds | Needs from you first | Status |
| --- | --- | --- | --- | --- |
| [S23](S23-question-keys/brief.md) | C4 | Question keys in the editor: unique across an HQ, option values locked at publish (Go), "Always ask fresh", the "Pre-fills from N other HQs" label (PRE-05) | Answered 22 Oct ([answers.md](S23-question-keys/answers.md)) | **Verified** (22 Oct, [verification 3](S23-question-keys/verify.md); test report 5 all passed) |
| [S24](S24-question-library/brief.md) | C4 | The question library (platform starter set + the trust's own), Insert from library keeping the key, "Same as…" with `keys.Compatible`; PNL-06 changed | Answered 22 Oct ([answers.md](S24-question-library/answers.md)) | **Verified** (23 Oct, [verification 3](S24-question-library/verify.md); test report 4 all passed) |
| [S25](S25-prefill/brief.md) | C4 | Pre-fill from the same trust's earlier HQs (PRE-01, PRE-06), the opening card with its two buttons (PRE-02), the markers (PRE-03); J16's patient half | Answered 22 Oct ([answers.md](S25-prefill/answers.md)) | **Verified** (23 Oct, [verification 1](S25-prefill/verify.md); test report 2 all passed) |
| [S26](S26-prefill-clinician-cross-trust/brief.md) | C4 | The clinician's pre-fill markers (PRE-04), pre-fill from another trust with both settings on and the patient's agreement; J16 completed, J16b | Answered 22 Oct ([answers.md](S26-prefill-clinician-cross-trust/answers.md)) | **Verified** (23 Oct, [verification 2](S26-prefill-clinician-cross-trust/verify.md); [test report 3](S26-prefill-clinician-cross-trust/test-report-3.md) all passed after verification 1's fixes and Rahul's library-key rule) |

### After plan C4 (local)

Rahul's 24 Oct decisions after plan C4, before plan C5 (S27; then S28 for S27's open items, S29 for S28's, S30 for S29's findings).

| ID | Plan | Builds | Needs from you first | Status |
| --- | --- | --- | --- | --- |
| [S27](S27-c4-followups/brief.md) | — | Pre-fill from other trusts without asking (no trust setting; the card names the hospital, with Start fresh), the archived read-only View and badge, neutral Cancelled wording, format names in the publish refusal, clickable answers on the POA Summary | Answered 24 Oct ([answers.md](S27-c4-followups/answers.md)) | **Verified** (24 Oct, [verification 3](S27-c4-followups/verify.md)) |
| [S28](S28-s27-followups/brief.md) | — | S27's open items as Rahul answered them (24 Oct): the four-field join on the patient's behalf, another trust's audit names only the trust, other trusts read on the first open only, Start fresh on the POA Summary, the archived View's wording, the cancelled-after-sent home card, NOT RESPONDING hidden once cancelled, the reported BMI before validation; plus S27's small fixes | Answered 25 Oct ([answers.md](S28-s27-followups/answers.md)) | **Verified** (25 Oct, [verification 1](S28-s27-followups/verify.md)) |
| [S29](S29-s28-followups/brief.md) | — | S28's open items as Rahul answered them (25 Oct): the reported BMI from shown answers only, an audit action for each opening-card button, plain network-error wording, no open-task count on archived episodes, the cancelled message on an archived-from-Cancelled link, a warning before "Same as…" replaces a link | Answered 25 Oct ([answers.md](S29-s28-followups/answers.md)) | **Verified** (25 Oct, [verification 1](S29-s28-followups/verify.md)) |
| [S30](S30-s29-followups/brief.md) | — | S29's findings Rahul asked to fix (25 Oct): the plain network message for any 5xx without an API error, the cleared card hides only network errors, J8 reads only its own texts | Nothing to ask | **Verified** (25 Oct, [verification 1](S30-s29-followups/verify.md)) |

### Plan C5: authoring additions (local, run in this order)

Split on 25 Oct. Local like C3 and C4, with messages captured. Journey J10 starts in S32 (S31 dropped, 25 Oct), is completed in S34 as the plan describes, and is extended in S35 and S36.

| ID | Plan | Builds | Needs from you first | Status |
| --- | --- | --- | --- | --- |
| [S31](S31-capture-blocks/brief.md) | C5 | Clinician capture blocks on Groups and Sections (CAP-01/02): hidden from patients, a tinted box for clinicians, their answers on the POA Summary; J10 starts | 1 question | **Dropped** (Rahul, 25 Oct: a Clinician Question Set already does this; [answers.md](S31-capture-blocks/answers.md)) |
| [S32](S32-summary-element/brief.md) | C5 | The Clinical Summary element (SUM-01), replacing the page switch: several per page, each with its own notes and comment, one block each on the POA Summary; old pages keep working; SGN-04 changed | Answered 25 Oct ([answers.md](S32-summary-element/answers.md)) | **Verified** (25 Oct, [verification 1](S32-summary-element/verify.md)) |
| [S33](S33-content-library/brief.md) | C5 | The content library (INF-05, PX-13): platform and trust videos and leaflets, the superadmin and trust admin screens, the starter questions' superadmin list (from S24) | Answered 25 Oct ([answers.md](S33-content-library/answers.md)) | **Verified** (25 Oct, [verification 2](S33-content-library/verify.md); [build notes](S33-content-library/build-notes.md)) |
| [S34](S34-video-element/brief.md) | C5 | The Video element (INF-01/02): YouTube or Vimeo only, privacy-friendly embeds, the library picker, the "I have watched this" tick; J10 completed | Answered 25 Oct ([answers.md](S34-video-element/answers.md)) | **Verified** (25 Oct, [verification 1](S34-video-element/verify.md); [build notes](S34-video-element/build-notes.md)) |
| [S35](S35-information-element/brief.md) | C5 | The Information element (INF-03): formatted text with links and pictures, cleaned before display (the plan's Tiptap-or-Markdown choice) | Answered 25 Oct ([answers.md](S35-information-element/answers.md)) | **Verified** (26 Oct, [verification 2](S35-information-element/verify.md); [build notes](S35-information-element/build-notes.md)) |
| [S36](S36-patient-information-time/brief.md) | C5 | The patient's Information per episode (INF-04: the procedure's videos and leaflets, a clinician's additions, the hospital's contacts) and each Question Set's estimated time (PX-10) | Answered 25 Oct ([answers.md](S36-patient-information-time/answers.md)) | **Verified** (26 Oct, [verification 1](S36-patient-information-time/verify.md); [build notes](S36-patient-information-time/build-notes.md)) |
| [S37](S37-summary-no-conditions/brief.md) | — | No conditions on summary boxes (Rahul, 26 Oct): the editor offers no Logic on a summary, and Publish refuses one with a condition | Nothing to ask | **Verified** (26 Oct, [verification 1](S37-summary-no-conditions/verify.md); [test report 1](S37-summary-no-conditions/test-report-1.md) all passed, 17 of 17; [build notes](S37-summary-no-conditions/build-notes.md)) |

### Plan C6: scores, ASA and auto-triage (local, run in this order)

Split on 26 Oct; S44a and S44b added on 27 Oct, from Rahul's answers to the open items S38–S44 left; S44c on 28 Oct, from his answers to what S44a–S44b left. S38–S44c run locally like C5, with messages captured; the `evaluate` service runs on the Mac (`npm run evaluate`, started by `make dev`) behind a Go interface, with a fake in the integration tests. **S45 is AWS phase** (the Lambda, with Rahul there): it never runs automatically unless named. Journey J11 starts in S40 (authoring), gets its patient half in S42, and J11b comes in S43. **Pushing:** S41's question 1.

| ID | Plan | Builds | Needs from you first | Status |
| --- | --- | --- | --- | --- |
| [S38](S38-scores-across-sets/brief.md) | C6 | Scores that use answers from earlier Question Sets, and points for age, sex and BMI (SCR-01/02) | Answered 26 Oct ([answers.md](S38-scores-across-sets/answers.md)) | **Verified** (26 Oct, [verification 3](S38-scores-across-sets/verify.md); after verifications 1–2's fixes, [test report 5](S38-scores-across-sets/test-report-5.md) all passed; [build notes](S38-scores-across-sets/build-notes.md)) |
| [S39](S39-suggested-asa/brief.md) | C6 | Each code's usual ASA grade filling in the disclosure; the suggested ASA for the whole HQ with its reasons, on the POA Summary and Validate (ASA-01) | Answered 26 Oct ([answers.md](S39-suggested-asa/answers.md)) | **Verified** (26 Oct, [verification 2](S39-suggested-asa/verify.md); after verification 1's F1–F2 fixes, [test report 3](S39-suggested-asa/test-report-3.md) all passed; [build notes](S39-suggested-asa/build-notes.md)) |
| [S40](S40-asa-rules/brief.md) | C6 | ASA rules on the HQ: the default rules, the Rules page, rules in the preview and test cases (ASA-02/03/04); J11 starts. Nothing acts on them yet | Answered 26 Oct ([answers.md](S40-asa-rules/answers.md)) | **Verified** (26 Oct, [verification 2](S40-asa-rules/verify.md); after verification 1's F1–F2 fixes and report 3's, [test report 4](S40-asa-rules/test-report-4.md) all passed; [build notes](S40-asa-rules/build-notes.md)) |
| [S41](S41-evaluate-service/brief.md) | C6 | The `evaluate` service, run locally: Go calls it on send and stores the result (`form_outputs`), fails safe, and re-checks publishing (D-1) | Answered 26 Oct ([answers.md](S41-evaluate-service/answers.md)) | **Verified** (27 Oct, [verification 1](S41-evaluate-service/verify.md); [test report 2](S41-evaluate-service/test-report-2.md) all passed, after report 1's F-1 fix; [build notes](S41-evaluate-service/build-notes.md)) |
| [S42](S42-auto-triage/brief.md) | C6 | Auto-triage on send, the Auto-triaged worklist, Checked, re-open; J11 | Answered 26 Oct ([answers.md](S42-auto-triage/answers.md)) | **Verified** (27 Oct, [verification 1](S42-auto-triage/verify.md); [test report 2](S42-auto-triage/test-report-2.md) all passed, after report 1's F-1/E-1/E-2 fixes; [build notes](S42-auto-triage/build-notes.md)) |
| [S43](S43-rule-actions/brief.md) | C6 | Rule-made tasks, flags, "anaesthetist's ASA required" before Ready for admission, suggested statuses; J11b | Answered 26 Oct ([answers.md](S43-rule-actions/answers.md)) | **Verified** (27 Oct, [verification 2](S43-rule-actions/verify.md), after verification 1's fixes; [test report 3](S43-rule-actions/test-report-3.md) all passed; [build notes](S43-rule-actions/build-notes.md)) |
| [S44](S44-server-checks/brief.md) | C6 | The server refuses an incomplete send and a Complete review with a set not validated (two pending.md gaps) | Nothing to ask | **Verified** (27 Oct, [verification 1](S44-server-checks/verify.md); [test report 1](S44-server-checks/test-report-1.md) all passed; [build notes](S44-server-checks/build-notes.md)) |
| [S44a](S44a-c6-followups/brief.md) | C6 | Follow-ups to S38–S44: hidden score inputs add 0, a send keeps only what the form showed, Publish refuses patient conditions on clinician-only content, the auto-triage warning for authors, authors' "also when" bands, the four verifier defects, small fixes; local database reset | Answered 27 Oct ([answers.md](S44a-c6-followups/answers.md)) | **Verified** (27 Oct, [verification 3](S44a-c6-followups/verify.md); [test report 4](S44a-c6-followups/test-report-4.md) all passed, after verification 2's fix; [test report 3](S44a-c6-followups/test-report-3.md) all passed, after verification 1's fixes; [test report 2](S44a-c6-followups/test-report-2.md) all passed; [test report 1](S44a-c6-followups/test-report-1.md): 26 of 27, F1 fixed; [build notes](S44a-c6-followups/build-notes.md)) |
| [S44b](S44b-asa-grade-history/brief.md) | C6 | The anaesthetist's ASA grade as a history: added, never changed or cleared; a reason for a re-grade; "entered in error" | Answered 27 Oct ([answers.md](S44b-asa-grade-history/answers.md)) | **Verified** (28 Oct, verification 2, after verification 1's fixes) |
| [S44c](S44c-c6-last-answers/brief.md) | C6 | C6's last open items: the patient's form clears a hidden question's answer, a held message stays held after Undo or un-archive, a High STOP-Bang holds back the default Low risk auto-triage, STOP-Bang Incomplete for sex "Other", no "patient answered" line on a question the patient never saw, four small fixes | Answered 28 Oct ([answers.md](S44c-c6-last-answers/answers.md)) | **Verified** (28 Oct, [verification 4](S44c-c6-last-answers/verify.md); [test report 5](S44c-c6-last-answers/test-report-5.md) all passed, after verification 3's fixes; [test report 4](S44c-c6-last-answers/test-report-4.md) all passed, after verification 2's fix; [test report 3](S44c-c6-last-answers/test-report-3.md) all passed, after verification 1's fixes; [test report 2](S44c-c6-last-answers/test-report-2.md) all passed; [test report 1](S44c-c6-last-answers/test-report-1.md): F1 fixed; [build notes](S44c-c6-last-answers/build-notes.md)) |
| [S45](S45-evaluate-lambda/brief.md) | C6 (AWS phase) | The `evaluate` Lambda, its permissions and its failure alarm on QA | Nothing to ask; Rahul there | **Verified** (29 Oct, [verification 1](S45-evaluate-lambda/verify.md); [test report 1](S45-evaluate-lambda/test-report-1.md) all passed, on QA; [build notes](S45-evaluate-lambda/build-notes.md)); H-2, the pipeline after the push, still to do |

### Plan C7: observations and assessments (local, run in this order)

Split on 29 Oct. S46–S49 run locally like C6, with messages captured. Journey J12 starts in S46 (observations) and gets STOP-Bang in S47; S48 and S49 extend it. The plan says to ship STOP-Bang alone first if time is short, so S47 makes a usable C7 by itself.

| ID | Plan | Builds | Needs from you first | Status |
| --- | --- | --- | --- | --- |
| [S46](S46-observations/brief.md) | C7 | Observations: the panel, readings with history (correct, entered in error), soft ranges and hard limits, the hospital BMI on the POA Summary (OBS-01–04); J12 starts | Answered 29 Oct ([answers.md](S46-observations/answers.md)) | **Verified** 2 Nov ([verification 3](S46-observations/verify.md); [build notes](S46-observations/build-notes.md); [test report 6](S46-observations/test-report-6.md) all passed) |
| [S47](S47-assessments-stopbang/brief.md) | C7 | Assessments on the episode, pre-filled from the HQ, observations and profile with each item's source, completed and confirmed by the clinician; STOP-Bang first; `obs_precedence`; J12 | Answered 5 Nov ([answers.md](S47-assessments-stopbang/answers.md)) | Tested 5 Nov: report 2 all passed. **Verification 1 (5 Nov): needs fixes** (the age used while re-confirming; confirming before the observations load); fixed 5 Nov; test report 3 all passed. **Verification 2 (5 Nov): needs one fix** (the POA Summary drops a confirmed assessment when its load fails); fixed 6 Nov. **Verification 3 (6 Nov): verified as built; Rahul's answers 5–7 (6 Nov) add three changes: built 6 Nov; test report 4: one fix (F-1, the age and sex after a change), fixed 6 Nov; test report 5 all passed (6 Nov). Verified 6 Nov (verification 4)** ([verify](S47-assessments-stopbang/verify.md), [build notes](S47-assessments-stopbang/build-notes.md)) |
| [S48](S48-dasi-prisma-apfel/brief.md) | C7 | DASI, PRISMA-7 and Apfel, as assessments and as ready-made scores for the HQ, checked against their published sources | Answered 6 Nov ([answers.md](S48-dasi-prisma-apfel/answers.md)) | **Verified** 6 Nov ([verify.md](S48-dasi-prisma-apfel/verify.md); [test report 1](S48-dasi-prisma-apfel/test-report-1.md): 17 of 17 passed; [build notes](S48-dasi-prisma-apfel/build-notes.md)) |
| [S49](S49-must-falls-vte-rockwood/brief.md) | C7 | MUST, falls risk, VTE and Rockwood (clinician-only, with DASI and PRISMA-7 as hints); C7 done | Answered 7 Nov ([answers.md](S49-must-falls-vte-rockwood/answers.md)) | Tested 8 Nov: report 1, 20 of 21 (F-1 cosmetic, fixed); [test report 2](S49-must-falls-vte-rockwood/test-report-2.md) all passed; verification 1 needed fixes, done; [test report 3](S49-must-falls-vte-rockwood/test-report-3.md) all passed, 13 Nov; verification 2 needed fixes, done; [test report 4](S49-must-falls-vte-rockwood/test-report-4.md) all passed; verification 3 needed fixes, done; [test report 5](S49-must-falls-vte-rockwood/test-report-5.md) all passed, 13 Nov ([build notes](S49-must-falls-vte-rockwood/build-notes.md)); **verification 1 (8 Nov): Needs fixes** ([verify.md](S49-must-falls-vte-rockwood/verify.md): MUST's BMI and weight paired; VTE's pregnancy, contraceptive and HRT questions hidden for male); **verification 2 (13 Nov): Needs fixes** (the VTE card offers Confirm with bleeding items unanswered; a question for Rahul on pre-filling the time-window questions), done; **verification 3 (13 Nov): Needs fixes** (a weight typed on the MUST card keeps the pre-filled BMI; Rahul: clear it), done; **verification 4 (13 Nov): Needs fixes** (on MUST, the hospital's own number typed back after the other can't be entered; a confirmed card's pair on the card), done; [test report 6](S49-must-falls-vte-rockwood/test-report-6.md) all passed, 13 Nov; **verification 5 (13 Nov): Needs fixes** (on MUST, a BMI typed and typed back, then a weight typed, keeps the old BMI; Rahul: a BMI typed where there's no height keeps the hospital's weight), done; [test report 7](S49-must-falls-vte-rockwood/test-report-7.md): 11 of 12 (F-1 minor: a MUST box marked Missing showed its old number), fixed; [test report 8](S49-must-falls-vte-rockwood/test-report-8.md) all passed, 14 Nov; **verification 6 (14 Nov): Needs fixes** (on MUST, a box typed into after the other was put back keeps its key, so BMI 20.8 stays the clinician's beside weight 50 and can be confirmed), done 14 Nov; [test report 9](S49-must-falls-vte-rockwood/test-report-9.md) all passed, 14 Nov; **Verified 14 Nov (verification 7)**; one minor finding in pending.md |
| [S49a](S49a-c7-followups/brief.md) | C7 | Follow-ups to S49: MUST keeps the hospital weight when a saved typed BMI changes; number boxes with no wheel or spinner; the audit CSV splits long id lists; the record's sex Other or Not known; J7's flaky mobile; the Gait menu's position | Answered 14 Nov (decisions.md) | **Tested 14 Nov:** [test report 1](S49a-c7-followups/test-report-1.md) all passed, 17 of 17 ([build notes](S49a-c7-followups/build-notes.md)); its notes in pending.md; **verification 1 (14 Nov): Needs fixes** ([verify.md](S49a-c7-followups/verify.md): the Audit journey's CSV row count; the Preview's earlier-answers number boxes; UTF-16 cell length), done 14 Nov; [test report 2](S49a-c7-followups/test-report-2.md) all passed, 13 of 13; **Verified 14 Nov (verification 2)**; four minor findings in pending.md |

### Plan C8: files (local, then one AWS session; run in this order)

Split on 15 Nov. S50–S52 run locally like C7, with messages captured and files in a local store (S50's question 1). Journey J13 starts in S50 (the clinician's files) and completes in S51 (the patient's); S52 adds the HQ's file question. S53 is the AWS phase, with Rahul there.

| ID | Plan | Builds | Needs from you first | Status |
| --- | --- | --- | --- | --- |
| [S50](S50-file-storage-staff-files/brief.md) | C8 | File storage (a local store; S3 behind the same interface), the `files` table, the clinician's Files panel (hospital only or shared, the type check, 25 MB, download as an attachment, share later, remove with a reason), the POA Summary's Files list; J13 starts | Answered 15 Nov (all as recommended; the local store is for local dev only, S3 when hosted) | **Tested 15 Nov:** [test report 1](S50-file-storage-staff-files/test-report-1.md) all passed, 21 of 21 ([build notes](S50-file-storage-staff-files/build-notes.md)); four minor notes in pending.md; **verification 1 (15 Nov): Needs fixes** ([verify.md](S50-file-storage-staff-files/verify.md): a re-posted form could replace a recorded file; a refused record left its upload), done 15 Nov; [test report 2](S50-file-storage-staff-files/test-report-2.md) all passed, 16 of 16; **verification 2 (15 Nov): Needs fixes** (a form posted during the save swapped unchecked bytes; S3's move), done 15 Nov; [test report 3](S50-file-storage-staff-files/test-report-3.md) all passed, 5 of 5; **Verified 15 Nov** (verification 3; S3 notes for S53 in pending.md) |
| [S51](S51-patient-files/brief.md) | C8 | The patient's Files under each episode on their home (phone size): shared files, their own uploads; the "file shared" message; "Uploaded by the patient" for staff; J13 complete | Answered 15 Nov (all as recommended) | **Tested 15 Nov:** [test report 1](S51-patient-files/test-report-1.md) all passed, 20 of 20 ([build notes](S51-patient-files/build-notes.md)); its cosmetic note fixed, the other in pending.md; **Verified 15 Nov** ([verify.md](S51-patient-files/verify.md)) |
| [S52](S52-hq-file-question/brief.md) | C8 | The HQ's "Upload a file" question saves into the episode's files instead of base64 in the answers (A-14) | Answered 15 Nov: (a), it goes ahead | **Built 15 Nov** ([build notes](S52-hq-file-question/build-notes.md), [test plan](S52-hq-file-question/test-plan.md)); [test report 1](S52-hq-file-question/test-report-1.md) 15 of 16 (F1: text cut off at phone width), fixed 15 Nov; **Tested 15 Nov:** [test report 2](S52-hq-file-question/test-report-2.md) all passed, 8 of 8; **verification 1 (15 Nov): Needs fixes** ([verify.md](S52-hq-file-question/verify.md): pre-fill copies a file answer inside a repeating group, and the save check then refuses that set), done 16 Nov; **Tested 16 Nov:** [test report 3](S52-hq-file-question/test-report-3.md) all passed, 13 of 13; **Verified 16 Nov** (verification 2, [verify.md](S52-hq-file-question/verify.md)) |
| [S53](S53-files-bucket-aws/brief.md) | C8 (AWS phase) | The files bucket on QA: CDK, CORS, permissions; J13 on QA | Answered 18 Nov ([answers.md](S53-files-bucket-aws/answers.md)) | **Built 18 Nov** and deployed to QA by hand ([build notes](S53-files-bucket-aws/build-notes.md), [test plan](S53-files-bucket-aws/test-plan.md)); J13 passed on QA; **Tested 19 Nov:** [test report 1](S53-files-bucket-aws/test-report-1.md) all passed, 14 of 14; **Verified 19 Nov** ([verify.md](S53-files-bucket-aws/verify.md)); hand checks H-1 (the pipeline after the push) and H-2 (a real iPhone; S3's error page in the download frame) are Rahul's |

### Plan C9: documents and PROMs (local, run in this order)

Split on 19 Nov. All six run locally, with messages captured. S54–S55 are documents (journey J14 starts in S54 and completes in S55). S56–S59 are PROMs (J15 is S57's); they don't use the documents' code until S59's last block, so PROMs can run first if you'd rather. There's no AWS session: the jobs Lambda, the messages and the pipeline's journeys already exist, so QA gets C9 at the next push.

| ID | Plan | Builds | Needs from you first | Status |
| --- | --- | --- | --- | --- |
| [S54](S54-document-templates/brief.md) | C9 | Document templates: the table, the fixed block list, the list editor with a preview, the platform's default, a document opened on an episode (DOC-01, DOC-03); J14 starts | Answered 19 Nov ([answers.md](S54-document-templates/answers.md)): hospital admins too; three platform templates; an answers option; Documents on both pages | **Tested 19 Nov:** [test report 1](S54-document-templates/test-report-1.md) all passed, 20 of 20 and 6 of 6 regression ([build notes](S54-document-templates/build-notes.md), [test plan](S54-document-templates/test-plan.md)); its eight minor notes in pending.md. **Verification 1 (19 Nov): Needs fixes** ([verify.md](S54-document-templates/verify.md): Corrections listed a clinician's unvalidated changes; a suggested ASA before the patient sent), done 19 Nov; [test report 2](S54-document-templates/test-report-2.md) all passed, 9 of 9; its finding 1 answered by Rahul (the POA Summary marks a set saved but not validated), built 19 Nov; **Tested again 19 Nov:** [test report 3](S54-document-templates/test-report-3.md) all passed, 5 of 5. **Verified 20 Nov** (verification 2; six minor notes in pending.md) |
| [S55](S55-printed-documents/brief.md) | C9 | The paper layout and Print / Download PDF with the template's name, the date and who (DOC-02, D-3); the POA Summary's Print opens the default document; J14 complete | Answered 20 Nov ([answers.md](S55-printed-documents/answers.md)): **a real PDF made in the browser with React-PDF** (not the brief's print CSS); Print opens the default document; an audit row per print; `PAPER_SIZE` | **Verified 28 Nov** ([verify](S55-printed-documents/verify.md), [build notes](S55-printed-documents/build-notes.md), [test plan](S55-printed-documents/test-plan.md); test reports 1–3 all passed; the sign-off block removed, Rahul 21 Nov; verification 1 needed fixes, retested: reports 4 and 5 found table faults, fixed; report 6 all passed; **verification 2 verified**) |
| [S56](S56-proms-instruments/brief.md) | C9 | The PROMs library: EQ-5D-5L and the Oxford Hip and Knee Scores, locked and scored against published examples; the opt-in check; the licence note; the trust's own check-ins (PRM-07, PRM-08) | Answered 28 Nov ([answers.md](S56-proms-instruments/answers.md)): PRM-01–08 agreed; the real wording; **the new UK EQ-5D-5L value set** (NICE, Aug 2026); a licence note that warns; **a check-in may have a score** | **Built 28 Nov** ([build notes](S56-proms-instruments/build-notes.md), [test plan](S56-proms-instruments/test-plan.md)); [test report 1](S56-proms-instruments/test-report-1.md) 20 of 22 (F-1 the Publish window didn't show a check-in's refusal; F-2 a stale health-today value), both fixed 28 Nov; [test report 2](S56-proms-instruments/test-report-2.md) all passed, 11 of 11. **Verified 28 Nov** ([verify](S56-proms-instruments/verify.md): verification 1; six minor notes and a question for Rahul in pending.md) |
| [S57](S57-proms-plans-baseline/brief.md) | C9 | A procedure's PROMs plan; baseline forms on the patient's home, pre-filled from the HQ; scores on the episode's PROMs panel; the refusal for a hospital not opted in (PRM-01, PRM-02); J15 | 6 questions: who sets a plan; an episode keeps its plan; a hospital not opted in; where the baseline sits; whether it holds up the episode; staff filling it in | **Verified 4 Dec** ([verification 3](S57-proms-plans-baseline/verify.md); [build notes](S57-proms-plans-baseline/build-notes.md), [test plan](S57-proms-plans-baseline/test-plan.md); answer 4 changed the brief: the baseline inside the HQ by default); [test report 1](S57-proms-plans-baseline/test-report-1.md) 21 of 23 (F1 out-of-range days and window clamped, not refused; F2 the PROMs card stale after a change of procedure), both fixed 28 Nov; [test report 2](S57-proms-plans-baseline/test-report-2.md) all passed, 11 of 11; [verification 1](S57-proms-plans-baseline/verify.md) **needs fixes** (28 Nov: the HQ's Send dialog names a pre-filled, untouched PROMs form as sent; an HQ send racing a PROMs send is a 500), both fixed 29 Nov; [test report 3](S57-proms-plans-baseline/test-report-3.md) 12 of 12, with one fault from exploring (a PROMs answer that failed to save was sent as the old one), fixed 30 Nov with Rahul's answer on the pre-fill, then [test report 4](S57-proms-plans-baseline/test-report-4.md) 8 of 8, with one fault from exploring (an out-of-date tab could accept a pre-fill card), fixed 30 Nov; **tested again 30 Nov**: [test report 5](S57-proms-plans-baseline/test-report-5.md) all passed, 7 of 7 (one older, minor fault from exploring, in pending.md); verification 2 **needs fixes** (1 Dec: a baseline confirmed with an answer already changed in the HQ; opposite plan orders deadlocking New episode; a transaction waiting for a second connection), all fixed 1 Dec; [test report 6](S57-proms-plans-baseline/test-report-6.md) all passed, 11 of 11 (**tested again 4 Dec**; three small things from exploring, in pending.md) |
| [S58](S58-proms-followups/brief.md) | C9 | Follow-ups after discharge: the schedule, the due message, one reminder after 7 days, Missed, the patient's opt-out; auto-archive waits (PRM-03, PRM-04) | 6 questions: a Recovery status or not; when a follow-up is made; the messages; opting out; a patient who can't be told; cancelled and archived episodes | Not started |
| [S59](S59-proms-results/brief.md) | C9 | Change from baseline, the review task for a large drop, the per-procedure report with CSV, a PROMs block for documents (PRM-05, PRM-06); C9 done | 5 questions: the thresholds; the task; a follow-up with no baseline; the report; PROMs in documents | Not started |

**Why this order:** nothing needs AWS until someone outside your laptop has to use the app. Building locally first lets the automatic run go without AWS stops. The cost is that the AWS hosting setup and its near-£0 idle cost are proven later (decided 12 Oct; [decisions.md](../decisions.md)).
