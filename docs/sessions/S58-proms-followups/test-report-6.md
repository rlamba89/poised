# S58 test report 6 — PROMs follow-ups after discharge (re-test, round 8)

**Summary: 19 passed, 0 failed, 0 blocked**

- **Environment:** `2d61304` with the S58 work uncommitted (`git status` shows 74 changed files),
  local `make dev` (API :8080, web :3000), http://localhost:3000, 7 December 2026, 16:01–17:03.
  Automatic mode (conductor). The computer clock is **IST (+5:30)**, which matters for the
  09:00-at-the-hospital send time.
- **Browser:** **Claude in Chrome** for everything on the staff side and the testers' pages. The
  **phone-size (390×844)** checks were done in the repo's own Playwright Chromium at a real
  390×844 viewport, because `resize_window` is still a no-op in this Chrome window (same as
  report 5); the patient journeys were driven there too, through the ordinary UI (invite link →
  date of birth → home → Start → answer → Send). The database was read, never written, to
  corroborate follow-up statuses and the trust's settings.
- **Round:** eighth — verification 4's three cases (**VT-15, VT-16, VT-17**), the two cases whose
  wording they touch (**T-10, T-17**), the whole regression set (**R-1…R-6**) and the main happy
  paths (**T-01, T-05, T-19**). Report 5 had no failures and nothing blocked, so there was nothing
  to re-run from it.
- **All three verification-4 findings are fixed.** Nothing failed.
- **Setup needed doing again.** `make seed` had been re-run, so Trust A had **no settings at all**
  (`orgs.settings = {}`) and there was no PROMs card. As Sam Superadmin I switched **PROMs**,
  **EQ-5D-5L**, **Oxford Hip Score** and **Oxford Knee Score** on for the trust; neither hospital
  has an override. Left on, as the plan's Setup wants.
- **Test data (all made up):** patients `MTS58R8 A Vtfifteen` … `MTS58R8 H Noproc` (A1) and
  `MTS58R8 F A2pat` (A2), plus two new procedures made through **Procedures** as Alex Author:
  **`MTS58R8 Quick hip base`** (EQ-5D-5L baseline *with the HQ*, plus EQ-5D-5L and Oxford Hip Score
  7 days after discharge, window 3) and **`MTS58R8 Quick hip sep`** (the same with the baseline
  *Separately*). Round 4's `MTS58R4 Quick hip` already matched the plan's "Quick hip" exactly
  (EQ-5D-5L + Oxford Hip Score, 7 days, window 3, no baseline), so it was reused.

---

## Results

| Case | Result | Note |
|---|---|---|
| **VT-15** An instrument switched off for one day doesn't lose the whole window | **Pass** | `MTS58R8 A` on Quick hip, discharged 07/12 → both "Due 14 Dec 2026, open until 16 Dec 2026", NOT DUE. EQ-5D-5L and Oxford Hip Score opt-ins switched **off** for the whole of Trust A (no hospital override), then **Run as of 14/12/2026 16:28**: "Ran 457 jobs … 0 reminders sent, 0 marked "not responding", 0 episodes archived." — **no PROMs line**, `/qa/messages` for `r8a@example.test` held only the invite, and both rows were still **NOT DUE** (not Missed, not closed), with the Stop button and the PROMS FOLLOW-UP badge still there. Opt-ins switched **back on**, then **Run as of 15/12/2026 16:30** (two days of the window left): "… **6 PROMs follow-ups asked for**". Both rows **DUE**, "Asked 15 Dec 2026, open until 16 Dec 2026", neither says Not told; General notes "EQ-5D-5L (7 days after discharge) **opened**.", "Oxford Hip Score (7 days after discharge) **opened**." and one send line naming both; exactly **one** text and **one** email. The patient's home listed both with **Start** and "Please answer by 16 Dec 2026.", and the patient **answered the EQ-5D-5L** through their own home — it then read **SENT** while the Oxford Hip Score kept its Start. Opt-ins left **on**. |
| **VT-16** The patient's home never names a follow-up they were never asked for | **Pass** | *Step 1–2:* `MTS58R8 B`, discharged 07/12, follow-ups stopped by staff before any job ran → both **OPTED OUT**. The patient's home at **390×844** says **nothing** about them: no rows, no "The time for answering this has passed." The only line is the permitted "You've asked us to stop these follow-up questionnaires…" (see *Found while exploring* 1 for its wording). *Step 3:* `MTS58R8 E`, discharged 07/12 and created **after** the 14/15 Dec runs, then **Run as of 16/12/2026 16:37** (window closes at the start of 17 Dec, so under a day left): "…, **2 missed**", and the card reads "**Missed: the window closed before the patient could be asked**" on both, with the matching General notes. *Step 4:* the patient's home at 390×844 shows **nothing at all** about them — the card ends after the HQ row. *Step 5:* on `MTS58R8 D`, whose two **were** opened and then missed, the home still names them (see T-10). The database confirms E's two rows have `opened_at` NULL and `told_at` NULL. |
| **VT-17** The questionnaires answered before the operation aren't read as the ones still coming | **Pass** | *Step 1–2:* `MTS58R8 C` on `MTS58R8 Quick hip base`, HQ sent with the baseline answered, no job run. The home at 390×844 reads, in this order: "**Questions you answered before your operation**" → EQ-5D-5L **SENT**; "**After your operation**"; then "We'll ask you some short questions about how you are after your operation. We'll let you know when each one is ready." and **Stop these follow-up questionnaires**. The answered row no longer shares a heading with the coming line. *Step 3:* `MTS58R8 D` on `MTS58R8 Quick hip sep` (baseline **Separately**, so unanswered) reads "**One more short questionnaire**" with EQ-5D-5L / **Start**, then "After your operation" and the coming line — the old wording, as the plan says. *Step 4:* after the 15/12 run, C's home replaces the coming line and its heading with "**1 week after your operation: 2 short questionnaires**" and the two rows, and the baselines keep their own "Questions you answered before your operation" heading (now below the follow-ups — see *Found while exploring* 2). |
| **T-10** A Missed follow-up on the patient's home | **Pass** | `MTS58R8 D` after **Run as of 17/12/2026 16:38** ("…, **5 missed**"): the home at 390×844 lists each follow-up with a grey **NOT ANSWERED** badge, the line "**The time for answering this has passed.**" and **no button**. The unanswered *baseline* below still offers Start, correctly. |
| **T-17** A hospital that hasn't opted in asks for nothing | **Pass** | Oxford Hip Score switched **Off** for **Hospital A2** only (EQ-5D-5L left on, A1 untouched). As **Val Clinician**, `MTS58R8 F` on **Total hip replacement**, discharged 07/12. The patient's form offered **only** EQ-5D-5L under "A few more questions"; the PROMs card lists **only** "EQ-5D-5L · 180 days after discharge · Due 5 Jun 2027, open until 2 Jul 2027 · NOT DUE" under After discharge, the note is the singular "PROMs follow-up scheduled: 180 days after discharge", and the card's line reads "**Not used at Hospital A2, which hasn't opted in: Oxford Hip Score, before the operation; Oxford Hip Score, 180 days after discharge (open for 28 days).**" The A2 opt-in was **put back** to "Follow trust (On)" afterwards. |
| **T-01** Discharge schedules the follow-ups | **Pass** | `MTS58R8 G` on Total hip replacement, discharged 07/12: two **After discharge** rows "180 days after discharge" / "Due **5 Jun 2027**, open until **2 Jul 2027**", grey **NOT DUE**, a blue **PROMS FOLLOW-UP** badge beside DISCHARGED, and the note "**PROMs follow-ups scheduled: 180 and 180 days after discharge**" — all without a reload. |
| **T-05** The worklist and the mark | **Pass** | **PROMs follow-up** tab present, count **1**, with the explanation "A PROMs follow-up questionnaire the patient has been asked for and hasn't answered." It lists exactly `MTS58R5 G Filepat`. A database read confirms that is the only Hospital A1 episode with an opened, told, unanswered follow-up: A has one submitted and one missed, B's are opted out, C/D/E are missed, G's and F's are not due. Count and list still agree after a reload. |
| **T-19** Reload, deep links and the back button | **Pass** | (1) Reloading `MTS58R8 G` gives the same PROMs card (both baselines Completed with scores, both follow-ups Not due). (2) The same URL in a **second tab** opens the same episode with the same card. (4) **PROMs follow-up** worklist → episode → browser **back** returns the list **with the PROMs follow-up tab still chosen** and the URL still `?worklist=proms_followup`. |
| **R-1** The baseline, asked with the HQ (S57) | **Pass** | `MTS58R8 G` opened from the **patient's own invite link**: the HQ ends with "**A few more questions**" holding EQ-5D-5L and the Oxford Hip Score, both **OPTIONAL**; the Send dialog says "**EQ-5D-5L and Oxford Hip Score are sent too.**" and one Send sends everything. The card then shows both **COMPLETED 7 DEC 2026 BY THE PATIENT** — Profile 22222 / Index **0.784** (UK EQ-5D-5L value set (2026)) / Health today 70 out of 100, and Score **36 out of 48** — with a General notes line for each. |
| **R-2** The HQ's own reminders still work (S16) | **Pass** | `MTS58R8 G` (invite sent, HQ not answered). **Run as of 09/12/2026 16:45**: "**1 reminder sent**"; the email "Hospital A1: a reminder about your health questionnaire" arrived for `r8g@example.test`, and the General notes read "**Day 2 reminder sent by text message and email.**" |
| **R-3** Discharge, undo and the status history (S20) | **Pass** | On `MTS58R8 G`: Admit with a date, Discharge with a date and a reason, then Undo with a reason. The history lists "Ready for admission → Admitted", "Admitted → **Discharged (undone)** … MT R8 T-01 discharge", "**Undone: Discharged → Admitted** … MT R8 R-3: discharged in error". The **Discharge date** disappeared from the details with the undo and came back on the re-discharge. (T-02 in passing: the undo also wrote "**2 PROMs follow-ups removed with the discharge**" and the card went back to its plan line.) |
| **R-4** Auto-archive with no PROMs (S22) | **Pass** | `MTS58R8 H` created on **no procedure** (so no PROMs rows at all), HQ sent, Admitted, discharged 07/12 → the single **Run as of 07/01/2027 16:59** archived it ("…, **7 episodes archived**"), confirmed in the database as `status = archived`, `archived_from = discharged`. |
| **R-5** The file-shared message (S51) | **Pass** | A 69-byte PDF uploaded to `MTS58R8 G` as **Shared with the patient**: the row shows **SHARED WITH THE PATIENT** with Download / Stop sharing / Remove, the General notes say "File added (shared with the patient): MTS58R8-note.pdf", and `/qa/messages` has one "**Hospital A1: a document has been shared with you**" email at 16:52. |
| **R-6** Observations and assessments (S46, S47) | **Pass** | Heart rate **72 beats/min** saved on `MTS58R8 G` and shown with **Correct** / **Entered in error**; **PRISMA-7** added from the Add-assessment menu and pre-filled from the profile (age 65, Female) with "2 of 7 filled: answer the 5 items highlighted." Nothing about PROMs appears in either card — the PROMs card is separate. |
| **T-02** (in passing) Undoing the discharge removes them | **Pass** | See R-3: the two Not-due follow-ups went, the note said so, the badge went, and the card returned to the plan line — all without a reload. |
| **T-12** (in passing) Staff stop them and start them again | **Pass** | On `MTS58R8 G`: **Stop these follow-up questionnaires** with a reason → both **OPTED OUT**, "Opted out: the hospital stopped the follow-up questionnaires", the banner "Follow-up questionnaires stopped by Cara Clinician on 7 Dec 2026: …" and a matching General notes line. **Start the follow-up questionnaires again** with an **empty** reason is refused ("Say why the follow-up questionnaires are being started again."); with a reason both go back to **NOT DUE** keeping their 5 Jun 2027 dates. (Steps 1, 3 and 7 of the full case weren't re-run — they passed in an earlier round.) |
| **T-13** (in passing) Another trust's | **Pass** | **Bea Author** (Trust B) on the Trust A episode URL: "**You don't have access to this hospital**" — no patient name, nothing about PROMs. |
| **T-16** (in passing) Auto-archive waits for the last follow-up | **Pass** | In the same 07/01/2027 run that archived A–E and H, `MTS58R8 F` and `MTS58R8 G` — whose follow-ups are still open until Jul 2027 — were **not** archived. |
| **RT-5** (in passing) Stop offered only while something waits | **Pass** | Present on A, C, D and G while a row was Not due or Due; **gone** on `MTS58R8 E` and on `MTS58R8 D` once every row was Missed, and gone on the opted-out `MTS58R8 B`. |

**Not re-run this round** (all passed in an earlier round and none is touched by the round-8
changes): T-03, T-04, T-06, T-07, T-08, T-09, T-11, T-14, T-15, T-18, T-20, VT-1…VT-14, RT-1…RT-7.
Pieces of several were confirmed in passing, as the notes above say.

---

## Failures

**None.**

---

## Found while exploring

1. **A patient told "You've asked us to stop these follow-up questionnaires" when they never
   asked.** Staff can stop an episode's follow-ups for any reason. On `MTS58R8 G` I stopped them as
   Cara Clinician with the reason "clinical team decision, patient not asked". The **staff** card is
   accurate — "Opted out: the hospital stopped the follow-up questionnaires", "Follow-up
   questionnaires stopped by Cara Clinician on 7 Dec 2026: …" — but the **patient's home** says

   > You've asked us to stop these follow-up questionnaires. If you change your mind, please
   > contact the hospital.

   which tells the patient they made a request they never made. T-11 defines that wording for a
   **patient**-initiated stop and it is right there; T-12 defines only the staff-side wording for a
   **staff**-initiated stop, so no case fails. Something like "The hospital has stopped these
   follow-up questionnaires." would be truthful for the staff route. **Minor**, and visible to a
   patient. (Reproduce: discharge an episode with a PROMs plan → staff **Stop these follow-up
   questionnaires** with any reason → sign in as that patient → **/home**.)
2. **The answered baselines move from above the follow-ups to below them.** Before the hospital
   asks (VT-17 step 2) the patient's card reads "Questions you answered before your operation" →
   SENT rows → "After your operation" → the coming line. After the due-day run (step 4) the
   follow-up group heading and rows come **first** and the "Questions you answered before your
   operation" block drops underneath. Both states are clearly labelled, so nothing reads wrongly
   and no case fails, but the block jumping from top to bottom is a little unsettling.
   **Cosmetic.**
3. **`resize_window` is a no-op in this Chrome window** (it reports success but `window.innerWidth`
   stays 1512), so phone-size checks can't be driven through the extension here. Same as report 5.
   The repo's Playwright Chromium at a real 390×844 viewport gave `scrollWidth = clientWidth = 390`
   on every patient home I looked at: no sideways scrolling, nothing cut off.
4. **The `/qa/jobs` "Run as of" date field can't be typed into through the extension.** Synthetic
   keystrokes don't advance the segments of the `datetime-local` input, so typing "14122026" lands
   as the year `202603`. The **Now + N days** buttons fill it correctly, and **ArrowUp** on the day
   segment works, so every run in this report was set through the UI that way (Now + 7 days, then
   ArrowUp once for 15 Dec, twice for 16 Dec, three times for 17 Dec). Worth knowing for the next
   tester; the app itself is fine in a real browser.
5. **The "sent at" times on `/qa/messages` are real time, not the jobs clock** — the follow-up
   message sent by a run "as of 15/12/2026 16:30" is listed as 07/12/2026 16:29, while the matching
   General notes line is dated 15/12/2026, 16:30. Correct on both sides, confusing when reading
   test data. Same as reports 2–5.
6. **Bad ids leak nothing.** As the patient: a made-up follow-up id gives "Questionnaire not
   found."; another patient's episode id gives "Episode not found." Neither names anyone.
7. **A patient whose HQ was filled in by staff has no account until they open their invite link**
   (report 1's note 7 again, recorded for the plan, not a defect). It bit the VT-15 patient step:
   `MTS58R8 A`'s HQ was completed with **Fill in for the patient**, so their home was only
   reachable through the invite link, not `/signin`.

---

## Console and network errors

**None** beyond the expected ones. A sweep of an episode page (reloaded with the listeners
attached) and the **PROMs follow-up** worklist produced **no console errors or warnings** and
**no 4xx/5xx** — 22 `/api/…` requests, all 200.

---

## Hand checks for Rahul

- **Phone size (390×844)** could not be driven through Claude in Chrome (exploring note 3). I used
  the repo's Playwright Chromium at a real 390×844 viewport instead; the screenshots are listed
  below if you'd like to confirm by eye.
- **Nothing else was blocked.** VT-15's two moments were both reachable, because the jobs page's
  "Now + 7 days" button plus ArrowUp on the day segment gave exact dates.

---

## State left behind

- **Trust A:** PROMs, EQ-5D-5L, Oxford Hip Score and Oxford Knee Score **on** (I switched them on;
  the re-seed had left the trust with no settings). Hospitals A1 and A2 have **no** overrides —
  T-17's A2 Oxford Hip Score override was put back to "Follow trust".
- **New procedures:** `MTS58R8 Quick hip base` and `MTS58R8 Quick hip sep`, not retired. Earlier
  rounds' `MTS58R4 Quick hip`, `MTS58R4 Slow hip`, `MTS58R7 Knee 14d` are still there.
- **Episodes:** `MTS58R8 A`–`E` and `H` are **Archived** (the 07/01/2027 run); `MTS58R8 F` (A2) and
  `MTS58R8 G` (A1) are **Discharged** with two follow-ups each open until Jul 2027. `MTS58R8 G`
  also has a 69-byte test PDF shared with the patient, a heart-rate reading and an unfinished
  PRISMA-7.
- **The testers' clock** was never moved (`Move the clock` untouched, `Back to real time` left
  disabled); only **Run as of** was used, at 14/12/2026 16:28, 15/12/2026 16:30, 16/12/2026 16:37,
  17/12/2026 16:38, 09/12/2026 16:45 and 07/01/2027 16:59.
- **Nothing was written to the database outside the UI.** `psql` was used read-only, to confirm
  follow-up statuses, `opened_at`/`told_at`, archive state and the trust's settings.

## Screenshots

All at **390×844**, in `~/Downloads/`:

- `S58-R8-R8C-home.png` — **VT-17 step 2**: "Questions you answered before your operation" over the
  SENT baseline, then "After your operation" and the coming line.
- `S58-R8-R8C-home2.png` — **VT-17 step 4**: the follow-up group heading and rows, baselines keeping
  their own heading.
- `S58-R8-R8D-home.png` — **VT-17 step 3**: the unanswered baseline, "One more short questionnaire".
- `S58-R8-R8A-home.png` / `S58-R8-R8A-after.png` — **VT-15 step 5**: both follow-ups with Start and
  "Please answer by 16 Dec 2026.", then one SENT after the patient answered it.
- `S58-R8-R8B-home.png` — **VT-16 step 2**: nothing about the stopped, never-asked follow-ups.
- `S58-R8-R8E-home.png` — **VT-16 step 4**: nothing about the never-asked Missed follow-ups.
- `S58-R8-R8D-missed.png` — **T-10**: NOT ANSWERED, "The time for answering this has passed."
- `S58-R8-R8G-home.png` — exploring note 1: "You've asked us to stop these follow-up
  questionnaires" after a **staff** stop.

*(No GIFs: nothing failed, and the happy paths worth watching are the ones the screenshots show.)*
