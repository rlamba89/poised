# S58 test report 7 — PROMs follow-ups after discharge (re-test, round 11)

**Summary: 28 passed, 0 failed, 0 blocked**

- **Environment:** `2d61304` with the S58 work uncommitted (`git status` shows 75 changed files),
  local `make dev` (API :8080, web :3000, evaluate :8090 reporting `clinical@2d6130459903`),
  http://localhost:3000, 7 December 2026, 20:52–21:48. Automatic mode (conductor). The computer
  clock is **IST (+5:30)**.
- **Browser:** **Claude in Chrome** for everything on the staff side, the patient journeys and the
  testers' pages. The **phone-size (390×844)** checks were done in the repo's own Playwright
  Chromium at a real 390×844 viewport, because `resize_window` is still effectively a no-op in this
  Chrome window (it reports success and the window reverts; same as reports 5 and 6). The database
  was **read, never written**, to corroborate follow-up statuses, dates and archive outcomes.
- **Round:** eleventh — the one verification-5 case (**VT-18 a/b/c**), the five cases whose wording
  the round-9 change touches (**T-11, T-12, VT-3, VT-16, RT-5**), the whole regression set
  (**R-1…R-6**) and the main happy paths (**T-01, T-05, T-08**). Report 6 had no failures and
  nothing blocked, so there was nothing to re-run from it.
- **The verification-5 finding is fixed.** Nothing failed.
- **Setup needed doing again.** `make seed` had been re-run, so Trust A had **no settings at all**
  (`orgs.settings = {}`) and there was no PROMs card or worklist tab. As Sam Superadmin I switched
  **PROMs**, **EQ-5D-5L**, **Oxford Hip Score** and **Oxford Knee Score** on for the trust; neither
  hospital has an override. Left on, as the plan's Setup wants.
- **Test data (all made up):** patients `MTS58R9 A Stoppat`, `B Datepat`, `C Answpat`, `G Nevask`,
  `H Totalpat` and `I Noproc`, all at **Hospital A1**. Round 4's **`MTS58R4 Quick hip`** (EQ-5D-5L +
  Oxford Hip Score, 7 days after discharge, window 3, no baseline) matched the plan's "Quick hip"
  exactly and was reused; `Total hip replacement` was used for the 180-day cases. No procedures were
  added or changed this round.

---

## Results

| Case | Result | Note |
|---|---|---|
| **VT-18 (a)** An undo takes the stopped ones with it | **Pass** | `MTS58R9 A` on Quick hip, discharged 07/12 → two rows "Due 14 Dec 2026, open until 16 Dec 2026", NOT DUE. **Stop these follow-up questionnaires** ("the patient asked us") → both **OPTED OUT** with the banner "Follow-up questionnaires stopped by Cara Clinician on 7 Dec 2026: the patient asked us." **Undo** back to Admitted ("the discharge was recorded in error") → the **After discharge section is empty**: only the plan line "After discharge: EQ-5D-5L, 7 days after discharge (open for 3 days); Oxford Hip Score, …", no rows, no dates; General notes "**2 PROMs follow-ups removed with the discharge**". **Start the follow-up questionnaires again** ("the patient changed their mind") → **still nothing** under After discharge, badge ADMITTED, no discharge date. The database confirms the episode now has **no `episode_forms` rows of kind `proms` at all**. |
| **VT-18 (b)** Correcting the discharge date while they're stopped re-dates them | **Pass** | `MTS58R9 B`, Admitted 27/11, discharged with the **wrong date 04/12** → both "Due **11 Dec 2026**, open until 13 Dec 2026", NOT DUE. **Stopped** ("the patient asked us") → both Opted out. **Undo** ("the date was wrong") → notes "2 PROMs follow-ups removed with the discharge". **Discharged again with today's date (07/12)** → the two are back, still **OPTED OUT**, and the General notes read "**PROMs follow-ups made, but stopped, so nothing will be asked for: 7 and 7 days after discharge**". **Start them again** ("the patient changed their mind") → both **NOT DUE**, "Due **14 Dec 2026**, open until **16 Dec 2026**" — the corrected date's time point, not 11 Dec. Database: both rows `status=open`, `due_at=2026-12-14`, `closes_at=2026-12-17`. |
| **VT-18 (c)** Nothing the patient has answered is touched | **Pass** | `MTS58R9 C` discharged 07/12, jobs run as of 14/12 → both DUE; the patient answered **EQ-5D-5L** through their own home (Profile 11121, Index 0.944, Health today 85). **Undo** the discharge → the answered EQ-5D-5L **keeps its answer and its "Asked 14 Dec 2026"** and stays on the card; only the unanswered Oxford Hip Score goes, and the note is the singular "**PROMs follow-up removed with the discharge**". **Discharged again on 05/12** → EQ-5D-5L untouched; a new Oxford Hip Score "Due **12 Dec 2026**, open until 14 Dec 2026" and the singular note "**PROMs follow-up scheduled: 7 days after discharge**". See *Found while exploring* 1 for the one wording nuance. |
| **T-11** The patient stops the follow-ups | **Pass** | On `MTS58R9 C` (EQ-5D-5L sent, one still to do). The confirmation reads "**We'll stop sending you these questionnaires about how you are. Your care isn't affected. If you change your mind, please contact the hospital.**" with **Stop them** / **Keep them**; **Keep them** cancels it and the card goes back. After **Stop them** the line is exactly "**These follow-up questionnaires have been stopped. If you change your mind, please contact the hospital.**" and the Stop button is gone — it never says the patient asked. Staff side: the open follow-up is **OPTED OUT**, "Opted out: the patient stopped the follow-up questionnaires". |
| **T-12** Staff stop them, with a reason, and start them again | **Pass** | On `MTS58R9 B` (both DUE after the 14/12 run). **Stop them** with the Reason box **empty** → refused, "**Say why the follow-up questionnaires are being stopped.**" With "the patient asked us to stop" → both **OPTED OUT**, banner "Follow-up questionnaires stopped by Cara Clinician on 7 Dec 2026: the patient asked us to stop." **Start them again** with an empty reason → refused, "Say why the follow-up questionnaires are being started again."; with a reason → both **DUE** again, keeping "Asked 14 Dec 2026, open until 16 Dec 2026". **Run as of 15/12/2026 22:34**: "Ran 451 jobs … 0 reminders sent …" with **no PROMs line**, and `/qa/messages` for `r9b@example.test` still holds exactly **one** follow-up email — no repeated due message, no early reminder. The **patient's** home after a staff stop reads the neutral "These follow-up questionnaires have been stopped…" (checked on `MTS58R9 A`, stopped by Cara) — never that they asked, whatever reason staff gave. |
| **VT-3** The patient's home shows nothing about follow-ups when it shouldn't | **Pass** | *Step 1:* the patient of `MTS58R9 C` stopped them (T-11) → "These follow-up questionnaires have been stopped…". *Step 2:* **PROMs switched off for the whole of Trust A** → reloading their home shows **nothing at all** about PROMs or follow-ups, not even the stopped line. (Switched off and back on in the platform console as Sam Superadmin, which sets the same trust default; Ada Admin's own Settings page shows the features as read-only "Set by Preopsis's platform admin".) *Step 3:* PROMs back on, then **Alex Author archived** the episode → again **nothing** about follow-ups on that card (and Files is gone too, as a read-only episode should be). |
| **VT-16** The patient's home never names a follow-up they were never asked for | **Pass** | *Steps 1–2:* `MTS58R9 A`, discharged 07/12, follow-ups **stopped before any job ran** → the patient's home says **nothing** about them: no rows, no "The time for answering this has passed.", only the permitted stopped line. *Step 3:* `MTS58R9 G` discharged 07/12 and created **after** the 14/12 run, then **Run as of 16/12/2026 21:38**: "…, **2 missed**", and the card reads "**Missed: the window closed before the patient could be asked**" on both; the database confirms `opened_at` and `told_at` are both NULL. *Step 4:* their home at **390×844** shows **nothing at all** about those follow-ups — the card ends after the HQ row, with no horizontal overflow (`scrollWidth` 390 = `innerWidth` 390). *Step 5:* for comparison, `MTS58R9 B`, whose two **were** opened and then missed, still names them (see T-10). |
| **RT-5** Stop offered only while something waits | **Pass** (in passing) | Present on `MTS58R9 A`, `B`, `C` and `H` while a row was Not due or Due; **gone** on `MTS58R9 G` (never asked → Missed), on `B` once both were Missed, on the opted-out `C`, and on `A` after the undo left nothing under After discharge. |
| **T-01** Discharge schedules the follow-ups | **Pass** | `MTS58R9 H` on Total hip replacement, discharged 07/12: two **After discharge** rows "180 days after discharge" / "Due **5 Jun 2027**, open until **2 Jul 2027**", grey **NOT DUE**, a blue **PROMS FOLLOW-UP** badge beside DISCHARGED, and the note "**PROMs follow-ups scheduled: 180 and 180 days after discharge**" — all without a reload. |
| **T-05** The worklist and the mark | **Pass** | **PROMs follow-up** tab present with the explanation "A PROMs follow-up questionnaire the patient has been asked for and hasn't answered.", count **2**, listing `MTS58R9 B Datepat` and `MTS58R5 G Filepat` (left from round 5). `MTS58R9 C` correctly dropped off once opted out and archived. Count and list still agree after a reload. |
| **T-08** The patient answers a follow-up | **Pass** | `MTS58R9 C`: the follow-up text links to **`/signin`**, not to a questionnaire. Their home shows "**1 week after your operation: 2 short questionnaires**" with EQ-5D-5L and Oxford Hip Score, each **Start** and "**Please answer by 16 Dec 2026.**" The EQ-5D-5L opened **empty** (not pre-filled from the HQ). After sending, it reads **SENT** with no button while the Oxford Hip Score keeps its Start; the episode page shows **COMPLETED 7 DEC 2026 BY THE PATIENT** with Profile 11121 / Index 0.944 (UK EQ-5D-5L value set (2026)) / Health today 85. The 390×844 layout was checked in Playwright on `MTS58R9 B`'s equivalent card: no sideways scrolling, no cut-off text. The sign-in-link half of the steps took a different route — see *Found while exploring* 2. |
| **T-10** A Missed follow-up on the patient's home | **Pass** | `MTS58R9 B` after **Run as of 17/12/2026 21:40** ("…, **2 missed**"): the home at **390×844** lists each follow-up with a grey **NOT ANSWERED** badge, the line "**The time for answering this has passed.**" and **no button**; no Stop button either. `scrollWidth` 390 = `innerWidth` 390. |
| **R-1** The baseline, asked with the HQ (S57) | **Pass** | `MTS58R9 H` opened from the **patient's own invite link**: the HQ ends with "**A few more questions**" holding EQ-5D-5L and the Oxford Hip Score, both **OPTIONAL**; the Send dialog says "**EQ-5D-5L and Oxford Hip Score are sent too.**" and one Send sends everything. The card then shows both **COMPLETED 7 DEC 2026 BY THE PATIENT** — Profile 22232 / Index **0.774** (UK EQ-5D-5L value set (2026)) / Health today 70 out of 100, and Score **35 out of 48** — with a General notes line for each. |
| **R-2** The HQ's own reminders still work (S16) | **Pass** | `MTS58R9 H` (invite sent, HQ not answered). **Run as of 09/12/2026 20:58**: "**1 reminder sent**"; the email "Hospital A1: a reminder about your health questionnaire" and the matching text arrived for `r9h@example.test` / `+447700900901`, and the General notes read "**Day 2 reminder sent by text message and email.**" |
| **R-3** Discharge, undo and the status history (S20) | **Pass** | On `MTS58R9 H`: Admit with 27/11, Discharge 07/12 with a reason, then Undo with a reason. The history lists "Ready for admission → Admitted", "Admitted → **Discharged (undone)** … MT R9 T-01 discharge", "**Undone: Discharged → Admitted** … MT R9 R-3: discharged in error". The **Discharge date** disappeared from the details with the undo and came back on the re-discharge. (T-02 in passing: the undo also wrote "**2 PROMs follow-ups removed with the discharge**", the PROMS FOLLOW-UP badge went and the card went back to its plan line.) |
| **R-4** Auto-archive with no PROMs (S22) | **Pass** | `MTS58R9 I` created on **no procedure** (no PROMs card at all), HQ sent, Admitted 27/11, discharged 07/12 → the single **Run as of 07/01/2027 21:46** archived it ("…, **3 episodes archived**"), confirmed in the database as `status = archived`, `archived_from = discharged`. |
| **R-5** The file-shared message (S51) | **Pass** | A 125-byte PDF uploaded to `MTS58R9 G` as **Shared with the patient**: the row shows **SHARED WITH THE PATIENT** with Download / Stop sharing / Remove, and `/qa/messages` has one "**Hospital A1: a document has been shared with you**" email and one text at 21:40. |
| **R-6** Observations and assessments (S46, S47) | **Pass** | Heart rate **72 beats/min** saved on `MTS58R9 H` and shown with **Correct** / **Entered in error**; **PRISMA-7** added from the Add-assessment menu and pre-filled from the profile (age 65, Female) with "2 of 7 filled: answer the 5 items highlighted." Nothing about PROMs appears in either card — the PROMs card is separate. |
| **T-02** (in passing) Undoing the discharge removes them | **Pass** | See R-3 and VT-18(a). |
| **T-04 / VT-6** (in passing) One text, one email, and the patient is asked | **Pass** | **Run as of 14/12/2026 21:21**: "Ran 456 jobs … **4 PROMs follow-ups asked for**". On `MTS58R9 C` both follow-ups turned **DUE**, "Asked 14 Dec 2026, open until 16 Dec 2026", neither says Not told; the General notes have "EQ-5D-5L (7 days after discharge) **opened**.", "Oxford Hip Score (7 days after discharge) **opened**." and then **one** send line naming both. `/qa/messages` holds exactly **one text and one email** per patient; neither names the procedure nor the questionnaire, both link to `/signin`, and both say how to stop. |
| **T-07** (in passing) Missed when the window closes | **Pass** | **Run as of 16/12** left `MTS58R9 B`'s two open (window closes at the start of 17 Dec); **Run as of 17/12** marked them "…, **2 missed**", and the worklist entry and the PROMS FOLLOW-UP badge went. |
| **T-13** (in passing) Another trust's | **Pass** | **Bea Author** (Trust B) on the Trust A episode URL: "**You don't have access to this hospital**" — no patient name, nothing about PROMs. |
| **T-16** (in passing) Auto-archive waits for the last follow-up | **Pass** | In the same 07/01/2027 run that archived `B`, `G` and `I`, `MTS58R9 H` — whose follow-ups are open until 2 Jul 2027 — was **not** archived (database: `status = discharged`). |
| **T-19** (reload, deep links, back) | **Pass** | Reloading an episode gives the same PROMs card; the same URL in a **second tab** opens the same episode with the same card; **PROMs follow-up** worklist → episode → browser **back** returns the list **with the PROMs follow-up tab still chosen** and the URL still `?worklist=proms_followup`. |
| **VT-5** (in passing) The last day to answer | **Pass** | Quick hip discharged 07/12, jobs run 14/12: the card says "open until **16 Dec 2026**" and the patient's home says "Please answer by **16 Dec 2026**." — the same date in the deployment's style. |
| **VT-9** (in passing) The heading counts every questionnaire listed | **Pass** | After the patient sent one of the pair, the heading still read "**1 week after your operation: 2 short questionnaires**" over the two rows (one Sent, one Start). |
| **VT-10** (in passing) The card says how the baseline is asked only when there is one | **Pass** | `MTS58R9 H` (Total hip, has baselines) shows "Before the operation, asked with the HQ as its last sections."; the Quick hip episodes, which have no baseline, show no such line. |
| **VT-14** (in passing) An answered follow-up doesn't say "open until" | **Pass** | `MTS58R9 C`'s submitted EQ-5D-5L shows "Asked 14 Dec 2026" only; the still-open Oxford Hip Score shows "Asked 14 Dec 2026, open until 16 Dec 2026". |

**Not re-run this round** (all passed in an earlier round and none is touched by the round-9 or
round-10 changes): T-03, T-06, T-09, T-14, T-15, T-17, T-18, T-20, VT-1, VT-2, VT-4, VT-7, VT-8,
VT-11, VT-12, VT-13, VT-15, VT-17, RT-1…RT-4, RT-6, RT-7. Pieces of several were confirmed in
passing, as the notes above say.

---

## Failures

None.

---

## Found while exploring

1. **VT-18(c)'s expected wording doesn't quite match what a correct re-discharge must do.** The
   plan says the re-discharge's note "does **not** claim anything was scheduled". In practice the
   undo correctly removes the *unanswered* follow-up (that is VT-18(a)'s own expected behaviour), so
   the re-discharge has to make it again, and the note reads "PROMs follow-up scheduled: 7 days
   after discharge" — **singular**, counting only the one row actually written, with the answered
   one untouched. The substance the case is testing holds (nothing answered is touched, the counts
   are honest), so I marked it Pass; the plan sentence looks like it assumes both follow-ups were
   answered. **Cosmetic**, for the plan rather than the code.
2. **A corrected discharge date can leave the patient with no hint that another questionnaire is
   coming.** On `MTS58R9 C`, after the undo and re-discharge on 05/12, the home read "1 week after
   your operation: **1 short questionnaire**" listing only the already-**SENT** EQ-5D-5L, with
   **no** "We'll ask you some short questions about how you are after your operation…" line — even
   though a new Oxford Hip Score was scheduled for 12 Dec. The coming line is suppressed as soon as
   any follow-up row is listed. The patient is still texted when it opens, and this only arises
   after a corrected discharge date, so it is **minor**; worth a note rather than a fix.
3. **`/signin` sends nothing for a patient who has never opened their invite**, which is right (it
   must not say whether an account exists) but means T-08 steps 3–5 can't be followed literally for
   a patient whose HQ was filled in on their behalf: "Check your text messages" appears and
   `/qa/messages` holds no sign-in link. I signed those patients in through their invite link
   instead and checked the follow-up text's `/signin` link separately. **Not a fault** — a note for
   the plan.
4. **A whitespace-only reason is correctly refused** on Stop ("Say why the follow-up questionnaires
   are being stopped."), as is an empty one.
5. **`/qa/messages?to=…` in the URL doesn't filter**; only the To box plus **Show** does. Testers'
   page only, **cosmetic**.
6. `resize_window` in the Chrome window the extension drives still reports success and then reverts
   (the window keeps snapping back to its own size), so the 390×844 checks were run in the repo's
   Playwright Chromium. Same as reports 5 and 6; nothing to do with S58.

---

## Console and network errors

None. A full load of an episode page made 15 `/api/…` requests, **all 200**, and the console had no
errors or warnings. (The episode, HQ, tasks and information endpoints are each fetched twice on
load — pre-existing, not new this session.)

---

## Hand checks for Rahul

None. Nothing was blocked.

---

## Where the GIFs were saved

`~/Downloads/`:

- `S58-T01-happy-path.gif` — discharge schedules the follow-ups on `MTS58R9 H` (T-01).
- `S58-VT18a.gif` — VT-18(a): stop, undo, and start again leaving nothing behind.
