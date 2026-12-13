# S58 test report 5 — PROMs follow-ups after discharge (re-test, round 7)

**Summary: 27 passed, 0 failed, 0 blocked**

- **Environment:** `2d61304` with the S58 work uncommitted (`git status` shows 55 modified and 12
  untracked files), local `make dev` (API :8080, web :3000, evaluate :8090
  `clinical@2d6130459903`), http://localhost:3000, 7 December 2026, 12:16–13:10. Automatic mode
  (conductor). Computer clock is **IST (+5:30)**, which matters for VT-12.
- **Browser:** **Claude in Chrome** this round — the extension answered normally and every step
  below went through the ordinary UI (sign-in pages, forms, buttons). Two exceptions, both noted
  under *Hand checks for Rahul*: `resize_window` is a no-op in this Chrome window, so the
  **390×844 phone check** was done by rendering the same patient home in the repo's own
  Playwright-driven Chromium; and the database was read (never written) to corroborate dates and
  statuses, as the notes say.
- **Round:** seventh — verification 3's four cases (**VT-11, VT-12, VT-13, VT-14**), the two cases
  from round 5 that had never been run (**VT-9, VT-10**), the whole regression set (**R-1…R-6**)
  and the main happy paths (**T-01, T-05, T-19**). Report 4 had no failures and nothing blocked,
  so there was nothing to re-run from it.
- **All four verification-3 findings are fixed, and VT-9 and VT-10 pass.** Nothing failed.
- **Setup needed doing again.** `make seed` had been re-run before this round, so Trust A had
  **no settings at all** (`orgs.settings = {}`) and there was no PROMs card or PROMs follow-up tab.
  As Sam Superadmin I switched **PROMs**, **EQ-5D-5L**, **Oxford Hip Score** and **Oxford Knee
  Score** on for the trust; neither hospital has an override. Left on, as the plan's Setup wants.
- **Test data (all made up):** patients `MTS58R7 A Hippat` … `MTS58R7 E Totalpat` at Hospital A1,
  and one new procedure **`MTS58R7 Knee 14d`** (Oxford Knee Score, after discharge, 14 days, 5-day
  window) made through **Procedures** for VT-11. Round 4's `MTS58R4 Quick hip` (EQ-5D-5L + Oxford
  Hip Score, 7 days, 3-day window, **no baseline**) was reused. Default HQ is optional on the
  procedure form, so the 7,400-option dropdown never had to be touched.

---

## Results

| Case | Result | Note |
|---|---|---|
| **VT-11 step 1–3** A change of procedure after discharge remakes the follow-ups | **Pass** | `MTS58R7 B` on Quick hip, discharged 07/12, run as of 14/12 15:00 → both follow-ups **DUE** ("Asked 14 Dec 2026, open until 16 Dec 2026"), one text + one email. **Edit procedure and dates** → `MTS58R7 Knee 14d`: the After-discharge group now holds **only** "Oxford Knee Score · 14 days after discharge · Due 21 Dec 2026, open until 25 Dec 2026 · NOT DUE"; the old two are gone, **without a reload**. General notes: "**2 PROMs follow-ups removed with the change of procedure. PROMs follow-up scheduled: 14 days after discharge**". The **PROMS FOLLOW-UP** badge is still beside DISCHARGED. `/qa/messages` for `r7b@example.test` holds only the invite and the one due email — **the change sent nothing**. |
| **VT-11 step 4** A started follow-up survives the change | **Pass** | On `MTS58R7 A` (EQ-5D-5L already **sent** by the patient, Oxford Hip Score **started** by them) I changed the procedure to `MTS58R7 Knee 14d`. Both old rows stay with their own state — "COMPLETED 7 DEC 2026 BY THE PATIENT" with its scores, and "**STARTED** · Asked 14 Dec 2026, open until 16 Dec 2026" — and the new "Oxford Knee Score · 14 days after discharge · NOT DUE" is added beside them. The note is just "PROMs follow-up scheduled: 14 days after discharge" (it counts only the rows it really wrote). On the patient's home the Oxford Hip Score still says **Continue** — **nothing they typed was lost**. |
| **VT-11 step 5** Changing to a procedure with no PROMs plan | **Pass** | On `MTS58R7 C` (discharged, one Not-due Oxford Knee follow-up) I cleared the procedure. The whole **PROMs card is gone** (the page goes Assessments → Files), the **PROMS FOLLOW-UP badge is gone**, and General notes say "PROMs follow-up removed with the change of procedure". |
| **VT-11 step 6** Changing the procedure before the discharge | **Pass** | `MTS58R7 C` on Quick hip, HQ sent, **not yet discharged** → procedure changed to `MTS58R7 Knee 14d`. The PROMs card shows only the plan line "After discharge: Oxford Knee Score, 14 days after discharge (open for 5 days)." and the **only** new note is "Procedure set to MTS58R7 Knee 14d" — nothing about follow-ups. Admit → Discharge: the **new** procedure's follow-up appears ("Due 21 Dec 2026, open until 25 Dec 2026", NOT DUE) with "PROMs follow-up scheduled: 14 days after discharge" and the badge back. |
| **VT-12** The follow-up message goes at 09:00 at the hospital | **Pass** | `MTS58R7 A` on Quick hip, discharged 07/12. Card: "Due **14 Dec 2026**, open until 16 Dec 2026" — the due date is unchanged by the fix. My machine is on IST, so 09:00 London = 14:30 IST. **Run as of 14/12 10:00 (IST)**: "Ran 450 jobs … 0 reminders sent, 0 marked "not responding", 0 episodes archived." — **no PROMs line, nothing sent** (the only message for `r7a@example.test` was still the 12:22 invite), the rows still **NOT DUE**, and the patient's home showed **no** follow-up rows. **Run as of 14/12 15:00 (IST)**: "…, **2 PROMs follow-ups asked for**", both rows **DUE**, neither says Not told, exactly **one** text and **one** email. In the database `due_at` is `2026-12-14 09:00:00+00` = 09:00 at the hospital. |
| **VT-13** A cancelled episode's follow-ups stay closed | **Pass** | `MTS58R7 B`: **Stop the follow-up questionnaires** with a reason → the row is **OPTED OUT** ("Follow-up questionnaires stopped by Cara Clinician on 7 Dec 2026: …"). **Undo** the discharge → back to Admitted, the opted-out row survives and **no** "removed with the discharge" note is written. **Cancel episode** (Patient withdrew + details) → **CANCELLED**; the PROMs card shows the Opted-out row and **no Start the follow-up questionnaires again button**, and no **PROMS FOLLOW-UP** badge. After a reload and after the browser **back** button, there is still no stop/start control anywhere on the page. |
| **VT-14** An answered follow-up doesn't say "open until" | **Pass** | On `MTS58R7 A` after the patient sent EQ-5D-5L: that row reads "**COMPLETED 7 DEC 2026 BY THE PATIENT**" with the dates line ending at "**Asked 14 Dec 2026**" — no "open until". The Oxford Hip Score still waiting keeps "Asked 14 Dec 2026, **open until 16 Dec 2026**". |
| **VT-9** The follow-up heading counts every questionnaire listed | **Pass** | `MTS58R7 A` (Quick hip: two instruments at one time point), both open, patient sent **one** of them. Their home then reads "**1 week after your operation: 2 short questionnaires**" over the two rows — EQ-5D-5L **SENT**, Oxford Hip Score **Start** / "Please answer by 16 Dec 2026." It never says "1 short questionnaire". Confirmed again at **390×844** (screenshot below). |
| **VT-10** The baseline sentence only when there is a baseline | **Pass** | On the Quick-hip episodes the PROMs card goes **straight from "PROMs" to the plan line / "After discharge"** — the "Before the operation, asked with the HQ as its last sections." heading is gone. On `MTS58R7 E` (Total hip replacement) the sentence is **back**, directly above the two baseline rows, exactly as before. |
| **T-01** Discharge schedules the follow-ups | **Pass** | `MTS58R7 E` on Total hip replacement, discharged 07/12: two **After discharge** rows "180 days after discharge" / "Due **5 Jun 2027**, open until **2 Jul 2027**", grey **NOT DUE**, a blue **PROMS FOLLOW-UP** badge beside the status, and the note "**PROMs follow-ups scheduled: 180 and 180 days after discharge**" — all without a reload. |
| **T-05** The worklist and the mark | **Pass** | **PROMs follow-up** tab present, count **2**, listing exactly the two episodes with an asked-for unanswered follow-up (`MTS58R7 A`, `MTS58R5 G`). Count and list still agree after a reload. Opening an episode and pressing **back** returns the list **with the PROMs follow-up tab still chosen** (T-19 step 4). |
| **T-19** Reload, deep links and the back button | **Pass** | (1) Reloading an episode page gives the same PROMs card. (2) The same URL in a second tab opens the same episode with the same card. (4) Worklist tab → episode → back keeps the tab. *(Step 3, the patient's back button, was not re-run this round; it passed in round 4 and nothing since touches it.)* |
| **R-1** The baseline, asked with the HQ (S57) | **Pass** | `MTS58R7 E` opened from the **patient's own invite link**: the HQ ends with "**A few more questions**" holding EQ-5D-5L and the Oxford Hip Score, both marked **OPTIONAL**; the Send dialog says "**EQ-5D-5L and Oxford Hip Score are sent too.**" and one Send sends everything. The card then shows both **COMPLETED 7 DEC 2026 BY THE PATIENT** (Profile 11111 / Index 1.000 (UK EQ-5D-5L value set (2026)) / Health today 60; Score 48 out of 48). |
| **R-2** The HQ's own reminders still work (S16) | **Pass** | `MTS58R7 D` (invite sent, HQ never answered). Jobs as of 09/12/2026: "1 reminder sent"; the day-2 text and email arrived for `r7d@example.test` / +447700900704 ("This is a reminder from Hospital A1: please fill in your health questionnaire"), and the episode's General notes read "**Day 2 reminder sent by text message and email.**" |
| **R-3** Discharge, undo and the status history (S20) | **Pass** | `MTS58R7 B`'s history lists every move with who, when and why: "Ready for admission → Admitted", "Admitted → Discharged **(undone)**", "**Undone: Discharged → Admitted** … MT R7 VT-13: discharged in error", then the cancel. The dates come and go with the moves ("admission date 2026-12-07", "discharge date 2026-12-07" in the notes). |
| **R-4** Auto-archive with no PROMs (S22) | **Pass** | `MTS58R7 C` ended on **no procedure** (so no PROMs rows at all), discharged 07/12 → the single run as of **07/01/2027** archived it ("…, **1 episode archived**, 2 missed."). |
| **R-5** The file-shared message (S51) | **Pass** | A 69-byte PDF shared with the patient on `MTS58R7 E` (open episode): one "**Hospital A1: a document has been shared with you**" email and the matching text at 12:58, and the file row shows **SHARED WITH THE PATIENT** with Download / Stop sharing / Remove. |
| **R-6** Observations and assessments (S46, S47) | **Pass** | Heart rate **68 beats/min** saved on `MTS58R7 E` and shown with **Correct** / **Entered in error**; **PRISMA-7** added from the Add-assessment menu and pre-filled from the profile (age 64, Male) with "2 of 7 filled: answer the 5 items highlighted." Nothing about PROMs appears in either card — the PROMs card is separate. |
| **VT-2** (in passing) Opted-out rows survive an undo | **Pass** | See VT-13: after the undo the row is still **OPTED OUT** and no "PROMs follow-ups removed with the discharge" note was written. |
| **VT-4** (in passing) A started follow-up says Continue / Started | **Pass** | The patient answered one item of the Oxford Hip Score and went back: the home button says **Continue**, and the staff card's badge says **STARTED**. |
| **VT-5** (in passing) The last day to answer | **Pass** | Quick hip, due 14 Dec, 3-day window: the staff card says "open until **16 Dec 2026**" and the patient's home "Please answer by **16 Dec 2026**." — the **same** date on both sides. |
| **VT-8** (in passing) The home says follow-ups are coming | **Pass** | On `MTS58R7 A` before any job ran, and on `MTS58R7 E` now, the line "We'll ask you some short questions about how you are after your operation. We'll let you know when each one is ready." sits **above** **Stop these follow-up questionnaires**; it is replaced by the group heading and rows once the hospital has asked. |
| **RT-1** (in passing) A follow-up never asked for is Missed, and nothing is sent | **Pass** | `MTS58R7 A`'s Oxford Knee follow-up (due 21 Dec, closes 26 Dec) was never opened because the job's first look came on 07/01/2027: it reads "**Missed: the window closed before the patient could be asked**", `told_at` is empty and no message was ever sent for it. The one that *was* asked for reads "Missed: the window closed without an answer". |
| **RT-2** (in passing) No "(open for 0 days)" | **Pass** | Every After-discharge row's first line is just "7 / 14 / 180 days after discharge"; the window is only on the second line. |
| **RT-3** (in passing) Panels refresh without a reload | **Pass** | Discharge, Undo, the change of procedure, Stop and Start all redraw the PROMs card and write their General notes lines with no reload. |
| **RT-5** (in passing) Stop offered only while something waits | **Pass** | Present while a row is Not due or Due; **gone** on `MTS58R7 A` once every row is Missed or sent (and the blue badge with it), and gone on the cancelled `MTS58R7 B`. |
| **RT-7** (in passing) `/qa/jobs` shows the PROMs counts | **Pass** | "…, 2 PROMs follow-ups asked for.", "…, 1 episode archived, **2 missed**." A run with no PROMs work reads exactly as before ("Ran 450 jobs as of 14/12/2026, 10:00: 0 reminders sent, 0 marked "not responding", 0 episodes archived."). |
| **T-13** (in passing) Another hospital's and another trust's | **Pass** | **Bea Author** (Trust B) on the Trust A episode URL: "You don't have access to this hospital" — no patient name, nothing about PROMs. **Val Clinician** (Hospital A2) on the same episode id with A2's hospital id: "**Episode not found.**" |
| **T-16** (in passing) Auto-archive waits for the last follow-up | **Pass** | At **today + 31 days** `MTS58R7 E` (follow-ups open until Jul 2027) was **not** archived, while `MTS58R7 C` (no PROMs at all) was archived in that one run. `MTS58R7 A` was still Discharged in the run that marked its last follow-up Missed, as the plan says it should be. |

**Not re-run this round** (all passed in an earlier round and none is touched by the round-6
changes): T-02, T-03, T-04, T-06, T-07, T-08, T-09, T-10, T-11, T-12, T-14, T-15, T-17, T-18,
T-20, VT-1, VT-3, VT-6, VT-7, RT-4, RT-6. Pieces of several were confirmed in passing, as the
notes above say.

---

## Failures

**None.**

---

## Found while exploring

1. **The patient's home lists the *baseline* PROMs under the follow-up heading, above the
   "coming" line.** On `MTS58R7 E` (Total hip replacement, baselines sent with the HQ, follow-ups
   not due yet) the card reads

   > **Questions about how you are**
   > EQ-5D-5L — SENT
   > Oxford Hip Score — SENT
   > We'll ask you some short questions about how you are after your operation. We'll let you know
   > when each one is ready.
   > *Stop these follow-up questionnaires*

   The two **SENT** rows are the questionnaires they answered **before** the operation, but they
   sit under a heading about how they are *now*, and the "we'll let you know when each one is
   ready" line comes **after** them, so it reads as if those two were still coming. Nothing is
   broken and the plan doesn't say what this case should look like — so no case failed — but a
   short sub-heading ("Before your operation") above the sent rows, or putting the coming line
   first, would read better. **Cosmetic.**
2. **A patient whose HQ was filled in by staff has no account, so `/signin` silently does
   nothing for them.** `MTS58R7 A`'s HQ was completed with **Fill in for the patient**; asking for
   a sign-in link with their email produced the reassuring "Check your email" page but **no
   message at all** on `/qa/messages`, because no account exists until they open their invite
   link. Opening the invite link works and creates the account. This is report 1's note 7 again
   (recorded for the plan, not a defect) — worth remembering when writing the test plan's patient
   steps, because T-08 step 4 tells the tester to use `/signin` first.
3. **`resize_window` is a no-op in this Chrome window** (it reports success but `window.innerWidth`
   stays 1512), so phone-size checks can't be done through the extension here. The repo's own
   Playwright Chromium at a real 390×844 viewport gave `scrollWidth = clientWidth = 390`: no
   sideways scrolling, nothing cut off.
4. **The "sent at" times on `/qa/messages` are real time, not the jobs clock** — the follow-up
   message sent by a run "as of 14/12/2026 15:00" is listed as 07/12/2026 12:28, while the matching
   General notes line is dated 14/12/2026, 15:00. Correct on both sides, confusing when reading
   test data. Same as reports 2, 3 and 4.
5. **Keyboard.** On the patient's home the **Stop these follow-up questionnaires** button takes
   focus and **Enter** opens the confirmation ("We'll stop sending you these questionnaires about
   how you are. Your care isn't affected. If you change your mind, please contact the hospital.",
   with **Stop them** / **Keep them**); **Keep them** cancels it cleanly.
6. **Bad ids leak nothing.** As the patient: a made-up follow-up id gives "Questionnaire not
   found."; another patient's episode id gives "Episode not found."

---

## Console and network errors

**None** beyond the expected ones. A sweep of an episode page, the PROMs follow-up worklist and
`/qa/jobs` with the console and network listeners attached produced **no console errors or
warnings** and **no 4xx/5xx** — 25 `/api/…` requests, all 200.

---

## Hand checks for Rahul

- **Phone size (390×844)** could not be driven through Claude in Chrome: `resize_window` reports
  success but the window never changes (the Chrome window appears to be in macOS full screen). I
  used the repo's Playwright Chromium at a real 390×844 viewport for the phone check instead, and
  the screenshot is listed below if you'd like to confirm by eye. Everything else was done in
  Claude in Chrome.
- **Nothing else was blocked.** VT-12's two moments were both reachable, because `/qa/jobs` takes a
  date *and* a time, so the case did not need the fallback the plan allows.

---

## State left behind

- **Trust A:** PROMs, EQ-5D-5L, Oxford Hip Score and Oxford Knee Score **on** (I switched them on;
  the re-seed had left the trust with no settings). Hospitals A1 and A2 have **no** overrides.
- **New procedure:** `MTS58R7 Knee 14d` (Oxford Knee Score, after discharge, 14 days, open for 5),
  not retired. Round 4's `MTS58R4 Quick hip` and `MTS58R4 Slow hip` are still there.
- **Episodes:** `MTS58R7 A Hippat` **Discharged** (one follow-up submitted, two Missed);
  `MTS58R7 B Swappat` **Cancelled** (one Opted-out follow-up); `MTS58R7 C Prepat` **Archived**;
  `MTS58R7 D Remindpat` **HQ not complete** (invite + day-2 reminder);
  `MTS58R7 E Totalpat` **Discharged** with both baselines completed and two follow-ups open
  (due 5 Jun 2027), plus a 69-byte test PDF shared with the patient, a heart-rate reading and an
  unfinished PRISMA-7.
- **The testers' clock** was never moved (`Move the clock` untouched, `Back to real time` left
  disabled); only **Run as of** was used, at 14/12/2026 10:00, 14/12/2026 15:00, 14/12/2026 15:30,
  09/12/2026 and 07/01/2027.
- **Nothing was written to the database outside the UI.** `psql` was used read-only, to confirm
  `due_at`/`closes_at`, follow-up statuses and the trust's settings.

## Screenshots

- `~/Downloads/S58-R7-phone-home.png` — VT-9 at **390×844**: "1 week after your operation: 2 short
  questionnaires" over EQ-5D-5L **SENT** and Oxford Hip Score **Continue**, with the Stop button
  below and no sideways scrolling.

*(No GIFs: nothing failed, and the one happy path worth watching is the same flow the screenshot
shows.)*
