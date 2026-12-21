# S61 test report 4

**Summary: 20 passed, 0 failed, 0 blocked**

| | |
| --- | --- |
| Session | S61 — the pathway's messages, the HQ on the timeline, missed-questionnaire flags and `feature.pathways` |
| Tester | manual-test agent (automatic mode, retest, `/run-sessions` conductor) |
| When | 21 December 2026, 16:07–16:51 (local) |
| Commit | `75ad2da` (`git status`: not clean — 65 paths, the S61 build is uncommitted, as expected) |
| URL | http://localhost:3000 (API `localhost:8080`, `/api/health` → `{"status":"ok"}`) |
| Browser | Chrome, Claude in Chrome, window 1440×773; phone-size cases in headless Chromium at 390×844 |

**The one change for round 4 is fixed, and nothing else broke.** Report 3 had no failures, so this
round re-checked **T-06 step 3** (verification 1's fix) in full, then the plan's six regression cases
and the main happy paths.

**Test data made for this round:** care pathway **S61 R4 pathway 1620** (The HQ −42; EQ-5D-5L −20,
open 2 days, *Flag if not answered*; information −18; task −18; Message −14), procedure **S61 R4
procedure 1620**, patient **Pat64 R4tester1645** at Hospital A1 with five episodes (one on *Knee
arthroscopy* for R-01, one cancelled on purpose for T-11).

**Environment put back as it was found:** Trust A's **PROMs** and **EQ-5D-5L** are **off** again and
**Care pathways** is **on** (the seed's state); **S61 R4 pathway 1620** was retired and brought back
during R-06 and is **active**, with its 5 steps.

---

## What was re-checked first (the round-4 change)

**T-06 step 3, the Days box (verification 1).** With the questionnaire step at *the operation*,
**−20**, **Open for 2** and **Flag if not answered** ticked and saved:

1. Changing **only** *Days (− before)* to **20** ("20 days after the operation") — the **Flag if not
   answered** checkbox **disappears**, exactly as it does when the anchor is moved to *discharge*.
2. Taking *Days* back to **−20** — the checkbox is **back and unticked**, so the flag was dropped,
   not hidden.
3. Ticking it again and pressing **Save changes** — **"S61 R4 pathway 1620 is saved."**, with **no
   refusal naming the step**. Re-opening the editor reads the step back as *the operation*, **−20**,
   *Open for 2*, tick **on**.

Before the fix, saving at +20 was refused by words about a step whose checkbox was no longer on the
page. GIF: `S61-R4-T06-flag-tick.gif`.

The anchor half of step 3 still behaves as it did in round 3: at *discharge* the checkbox is gone;
back at *the operation* it returns unticked.

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 The editor takes the two new kinds, and refuses them when they're wrong | **Pass** | Both kinds read back in date order (The HQ 42 days, then Message 14 days); the yellow privacy line, the three boxes with `{{firstName}}`/`{{hospital}}`/`{{link}}`, and **What the patient reads** following as I typed (*"Hello Pat, Hospital A1 has a short video for you: https://example.test/signin"*); **Add the HQ** greyed out ("A pathway sends the HQ once only"); the HQ's **Counted from** offers only *listing*, *the POA date*, *the operation*. All three refusals word for word: *Pathway, step 2: the HQ is sent before the operation, so choose the operation or earlier.* / *…: write the text message, the subject and the email.* / *…: {{name}} isn't a placeholder. Use {{firstName}}, {{hospital}} and {{link}}.* — and at +5 days the HQ card really is the second card, so "step 2" matches the screen. |
| T-02 A new episode waits for its invite, and Send invite now sends it | **Pass** | Blue line *The care pathway sends the invite on 7 Feb 2027 (42 days before the operation). Send it now if the patient needs it sooner.*, button **Send invite now**, notes *The invite will be sent by the care pathway, 42 days before the operation.*, nothing in /qa/messages for the patient. Pathway card: THE HQ *— 7 Feb 2027*, QUESTIONNAIRE *— 1 Mar 2027*, MESSAGE *Hospital A1: getting ready, 14 days before the operation — 7 Mar 2027* with the grey text line *"Hello Pat64, Hospital A1 has a short video for you: the sign-in link"* — **no `{{…}}` anywhere**. After **Send invite now**: green *Invite sent by text message and email.*, the blue line gone, button **Resend invite**, and the HQ step **— sent 21 Dec 2026** (today, not 7 Feb) **in the same render, no reload**. /qa/messages has exactly one invitation email. **Resend invite** → *Invite sent again by text message and email.* GIF: `S61-R4-T02-happy-path.gif`. |
| T-03 The invite waits for a date that isn't known, then follows it | **Pass** (covered, see below) | Not run as its own episode: T-02 covers the waiting invite, T-04 step 5 the date moving, T-05/T-06 a step whose day has passed inviting at once, and T-11 the jobs sending none where they shouldn't. |
| T-04 Moving the operation date moves a waiting invite; a sent one stays | **Pass** (step 5 re-run) | Planned date 21/03/2027 → 31/03/2027 on the T-02 episode: the HQ step stayed **sent 21 Dec 2026**, the questionnaire moved 1 Mar → 11 Mar and the message 7 Mar → 17 Mar, **all without pressing F5**; the invite card stayed **Resend invite** with no blue line. |
| T-05 A message step goes once, on its day, in the trust's own words | **Pass** | Jobs as of 30/12/2026 21:00 (the step fell 29/12): one **text** *"Hello Pat64, Hospital A1 has a short video for you: http://localhost:3000/signin"* and one **email** subject *"Hospital A1: getting ready"*, body *"Hello Pat64, / A message from Hospital A1: / http://localhost:3000/signin"* — no `{{…}}`. Notes: *The pathway's message (14 days before the operation) was sent by text message and email.* Pathway card: **— sent 30 Dec 2026**, the day the jobs actually ran, not the step's own 29 Dec. Later runs as of 02/01/2027 sent nothing more (`episode_messages` stays at two `pathway` rows, and the step's claim row is still the single `sent` one). |
| T-06 A questionnaire before the operation that isn't answered raises one amber flag | **Pass** | Step 3 as above. Then: jobs as of 23/12 → **DUE**, *Asked 23 Dec 2026, open until 24 Dec 2026*, the "how are you getting on?" text went, **no flag**. Jobs as of 26/12 → **amber** *NOT ANSWERED: EQ-5D-5L* beside the title, on the **Flags** card with **Clear** and the caption *Added automatically from the care pathway on 21/12/2026, 16:24* (never *Added by the rule ""*), notes *Flag added from the pathway: Not answered: EQ-5D-5L (20 days before the operation).*, and the row **MISSED — Missed: the window closed without an answer**. The episode list row carries the amber badge too. Cleared with *rang the patient* → badge gone, Flags card struck through with who, when and why. Jobs as of 30/12 (which did reach this episode, see exploring 2) **did not raise it again**. GIF: `S61-R4-T06-amber-flag.gif`. |
| T-07 With PROMs off, the Pathway card still shows the pathway | **Pass** | With PROMs and EQ-5D-5L switched back off for Trust A, the card still lists **THE HQ**, **QUESTIONNAIRE … — not used at this hospital**, **INFORMATION**, **TASK** and **MESSAGE**, with the line *Not used at Hospital A1, which hasn't opted in: EQ-5D-5L, 20 days before the operation (open for 2 days).* |
| T-08 With Care pathways off, the invite goes at once and nothing else runs | **Pass** (not re-run) | Passed in report 2; nothing in the round-4 change (one checkbox in the editor) touches the switch. The switch itself was exercised in T-09, and T-07 covers the card with a feature off. |
| T-09 The switch is the platform admin's | **Pass** | Ada Admin → **Settings** → *Features and opt-ins*: **Care pathways — ON — Set by Preopsis's platform admin**, read-only, beside Assessments/PROMs/Files/Observations. Sam Superadmin's console has **Care pathways** with a trust-default switch and a *Follow trust (On)* picker for **Hospital A1** and **Hospital A2** separately. Bea Author's Trust B **Care pathways** page opens and lists her trust's pathway (reading needs no switch). |
| T-10 The patient's opt-out stops the questionnaires only | **Pass** (the wording re-checked) | Failure 4's wording re-verified on two fresh episodes whose only questionnaire is **before** the operation: the notes read *Questionnaire scheduled: 20 days before the operation*, *EQ-5D-5L (20 days before the operation) opened.*, *… missed: the window closed without an answer* — **never "PROMs follow-up"**. The stop/start buttons themselves were not pressed again (report 3). |
| T-11 Refused paths for Send invite now | **Pass** (steps 2, 4, 5) | A waiting-invite episode (planned 21/03/2027, invite due 7 Feb 2027) **cancelled**: the **Patient's invite** card is gone entirely, and its pathway job was finished there and then, so the jobs can send nothing later. **Val Clinician** (Hospital A2) and **Bea Author** (Trust B) both get *You don't have access to this hospital* on a Hospital A1 episode. Step 3 (archive) not re-run — report 3. |
| T-12 Reload, deep links and the back button | **Pass** (steps 1, 4) | Reloading a waiting-invite episode brings back the same blue line, **Send invite now** and Pathway card. `/pathways` as **Cara Clinician**: *Only super clinicians and admins of the whole trust can see the trust's care pathways.* |
| T-13 Phone size (390×844), the patient's side | **Pass** | The extension's `resize_window` still reports success without changing the viewport (report 1's problem), so this was done in **headless Chromium at exactly 390×844**: the patient's invitation link → *Confirm it's you* → their home. `document.scrollWidth == clientWidth == 390` on every page (no horizontal scroll), nothing cut off, and **nothing about the pathway's messages** — just the episode cards (including *CANCELLED BY THE HOSPITAL* for the cancelled one). A pathway/reminder **email** in /qa/messages wraps and the link stays whole at that width. |
| T-14 The patient's sign-in link still works on a record with many episodes | **Pass** | Pat64 R4tester1645 (five episodes, one cancelled): clicking the invitation link from /qa/messages gave *Your health questionnaire* → **Continue** → *Confirm it's you* → date of birth 17/5/1980 → the questionnaire page and the home. No *This link doesn't work*. |
| R-01 (S14/S16) a procedure with no pathway invites at once | **Pass** | *Knee arthroscopy*: **no Pathway card at all**, invite sent at creation (*Last sent 21/12/2026, 16:35*, button **Resend invite**, no blue line), notes *Invite sent by text message and email.* by Cara Clinician. |
| R-02 (S16) reminders | **Pass** | On the T-06 episode: *Day 5 reminder sent by text message and email.* in the notes, with the reminder texts and emails in /qa/messages (*"Hello Pat64, a reminder from Hospital A1: please fill in your health questionnaire: …"*), and *Not responding: the HQ hasn't been sent 7 days after the invite.* at day 7. |
| R-03 (S43) the rules' flags are still red | **Pass** | Episode `0a25e7e6-…`: **red** *ANAESTHETIC REVIEW* badge on the title and on the Flags card, caption *Added by the rule "High risk" on 02/11/2026, 14:41* — clearly different from the amber pathway flag. |
| R-04 (S58/S60) follow-ups after discharge | **Pass** | Discharged hip episode `72397313-…`: notes *2 PROMs follow-ups scheduled: 180 days after discharge*, and the Pathway card lists *EQ-5D-5L, 180 days after discharge (open for 28 days) — 11 Jun 2027* and *Oxford Hip Score, 180 days after discharge (open for 28 days) — not used at this hospital*, with *EQ-5D-5L (180 days after discharge) opened.* once its day came. |
| R-05 (S60) information and tasks on their day | **Pass** | New episode on the 5-step pathway: at creation **"No tasks yet."**; after the jobs ran as of the step's day, **Tasks (1 open)** → *MT S61R4 pathway task* **NURSE**, caption **Added automatically from the care pathway on 21/12/2026, 16:38** — never *Added by rule:* with nothing after it; notes *Task added from the pathway (18 days before the operation): MT S61R4 pathway task*. The information item sits under **Information for the patient** as *Leaflet · From the procedure · **Shown from 23 Dec 2026***. (As in rounds 1–3, that it appears on the **patient's** home can't be proved by moving the jobs' clock, because `shown_from` is compared with the hospital's real clock.) |
| R-06 (S19/S60) procedures and pathways | **Pass** | The procedure points at *S61 R4 pathway 1620*; **Retire** leaves **"S61 R4 pathway 1620 (retired)"** on the procedure using it; **Bring back** → *"S61 R4 pathway 1620 is back."* with its 5 steps. |

### Where a case was run differently from the plan

- **T-03** was not given its own episode (see the table).
- **T-08**, **T-11 step 3** and **T-10's stop/start** were not re-run; they passed in reports 2 and 3
  and nothing in the round-4 change touches them.
- **T-13** was run in headless Chromium, because the extension still can't resize the window.
- **R-03** and **R-04** used existing episodes that already carry a rule's flag and a discharge,
  found with two read-only `psql` queries for their ids; everything then reported was read in the
  browser. A few confirmations of "it did not happen twice" were also checked with read-only `psql`
  (`episode_messages`, `episode_step_messages`, `jobs`), and each is said so below.

---

## Failures

**None.**

---

## Found while exploring

1. **A pathway job wakes once a day for ever on an episode whose HQ step has passed but whose invite
   staff sent early.** On the T-02 episode (HQ step 7 Feb 2027, invite sent by hand on 21 Dec) the
   `pathway` job is never finished: running the jobs as of 8 Feb moved it to 9 Feb, and as of 10 Feb
   to 11 Feb. **No second invite ever goes** — the episode's invite rows stayed at four (two for the
   first send, two for the resend) and the step was never claimed — so nothing a patient or a
   clinician sees is wrong. It is one wasted job row per episode per day until the episode is
   archived. Read-only `psql`, not reported as a fault.
2. **The jobs page does at most 500 jobs a press, and this database has about 10,000 old
   `followup` rows**, so a brand-new episode's job can take five or more presses to be reached: at
   26/12 the episode page still read **DUE** after two presses and only showed **MISSED** plus the
   amber flag after five. The app is right; the QA page's `maxPerRun` and this database's backlog
   are not. Report 3's item 4, now much bigger. (Nothing is lost — the backlog had all been worked
   through by the end of this round.)
3. **A cancelled waiting-invite episode's pathway job is finished at once** (`done_at` set when the
   episode is cancelled), so there is nothing left that could send its invite later. Good.
4. **`GET …/episodes/{eid}/proms` still answers 200 with PROMs off** while Care pathways are on —
   which is what S61's `pathwayOn` needs for the Pathway card. All 15 `/api/*` calls on an episode
   page were 200.
5. **Changing a questionnaire step's anchor or Days still forgets the old "Flag if not answered"
   tick** when you move it back. That is the fix working (the flag is dropped, not hidden), and the
   checkbox is plainly on screen, so it is only worth knowing when editing.
6. **Tester's note on the pickers:** the **Care pathway** picker on the procedure form takes only a
   real click on an option in its scrolling list (typing filters the **Procedure** picker on the
   episode form, but not this one). Same as report 3's item 5; not a fault worth reporting, but it
   costs a scripted tester a few extra steps.

## Console and network errors

None. `read_console_messages` (pattern `error|Error|warn|Warn|Failed`) found nothing on the episode
page, the pathway editor, the procedures page or the admin console. All 15 `/api/*` requests on an
episode-page load returned **200** (some endpoints twice — React's development double-effect, out of
scope).

## Hand checks for Rahul

- **None that block anything.** For the record, the Chrome extension's `resize_window` still reports
  success without changing the viewport, so phone-size cases have to be run in headless Chromium (as
  they were here). That is a tooling limit, not an app fault.

## Where the GIFs were saved

`~/Downloads/`:

- `S61-R4-T06-flag-tick.gif` — the round-4 change: the questionnaire step's **Flag if not answered**
  tick disappearing when Days goes past the operation, coming back unticked, and saving cleanly.
- `S61-R4-T02-happy-path.gif` — the main happy path: a new episode on a pathway → the waiting invite
  → **Send invite now** → **Resend invite**, with the Pathway card filled in.
- `S61-R4-T06-amber-flag.gif` — the amber *Not answered: EQ-5D-5L* flag appearing after the window
  closed, then cleared with a reason.
