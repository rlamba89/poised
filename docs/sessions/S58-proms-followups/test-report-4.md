# S58 test report 4 — PROMs follow-ups after discharge (re-test, round 4)

**Summary: 27 passed, 0 failed, 0 blocked**

- **Environment:** `cf7e036` with the S58 work uncommitted (55 files in `git diff --stat`), local
  `make dev` (API :8080, web :3000, evaluate :8090 `clinical@cf7e03675985`),
  http://localhost:3000, 7 December 2026, 10:12–11:10. Automatic mode (conductor).
- **Browser:** **not** Claude in Chrome this round — the extension never answered
  (`tabs_context_mcp` and `navigate` timed out five times, while `list_connected_browsers`
  reported "Browser 2" connected and in use, and Chrome was running). I drove the real app in a
  real Chromium through the repo's own Playwright (`e2e/.venv`), the same fallback round 3 used for
  its phone-size checks. Every step below went through the ordinary UI (sign-in pages, forms,
  buttons); nothing used the API directly. **See "Hand checks for Rahul".**
- **Round:** fourth — verification 2's three findings (**VT-6, VT-7, VT-8**), the three cases whose
  wording they changed (**T-04, T-06, RT-6**), the whole regression set (**R-1…R-6**) and the main
  happy paths (T-01, T-02, T-03, T-05, T-07, T-08, T-19).
- **All three verification-2 findings are fixed.** Nothing failed. One **minor, patient-visible**
  wording problem turned up outside the plan: see **Found while exploring, note 1**.
- **Setup:** PROMs, EQ-5D-5L, Oxford Hip Score and Oxford Knee Score were already **on** for Trust
  A (left by round 3), and no hospital has an override, so the plan's Setup needed nothing. Left
  exactly as found.
- **Test data (all made up):** patients `MTS58R5 A Hippat` … `MTS58R5 G Filepat` at Hospital A1. I
  reused round 4's two existing procedures, whose plans I checked first in the database and then on
  each episode's card: **`MTS58R4 Quick hip`** (EQ-5D-5L + Oxford Hip Score, after discharge, 7
  days, 3-day window) and **`MTS58R4 Slow hip`** (both, 30 days, 28-day window) — exactly what VT-6
  asks for. Making a new one means scrolling a Default-HQ dropdown of ~7,400 options (report 3's
  exploring note 3, still true).

---

## Results

| Case | Result | Note |
|---|---|---|
| **VT-6** Two questionnaires due the same day send one text and one email | **Pass** | `MTS58R5 B` on Quick hip, discharged 07/12. The run as of 14/12 gave **exactly one new text and one new email** (not two of each): "Hospital A1 would like to know how you are getting on. Please answer a few short questions: …/signin To stop these questionnaires…". No instrument, no procedure, no questionnaire name. Both rows **DUE** ("Asked 14 Dec 2026, open until 16 Dec 2026"), **neither says Not told**. General notes: "EQ-5D-5L (7 days after discharge) opened.", "Oxford Hip Score (7 days after discharge) opened." and then **one** send line naming both. **No second send line.** |
| **VT-6 step 6** The reminder, same rule | **Pass** | `MTS58R5 C` on Slow hip (30 days, window 28). 06/01/2027: one new text + one new email, badges **DUE**. 12/01 (day 6): "0 reminders sent" and no PROMs work at all. 13/01 (day 7): **one** reminder text + **one** reminder email, badges **REMINDED**, and a single line "The follow-up reminder for EQ-5D-5L (30 days after discharge) and Oxford Hip Score (30 days after discharge) was sent by text message and email." |
| **VT-7** A follow-up can't be answered once its window has closed | **Pass** | `MTS58R5 D` on Quick hip. Steps 1–2: opened and answerable on the due day. Step 3: after the run as of 18/12 both rows read **NOT ANSWERED** / "The time for answering this has passed." with no button and no Stop button, and opening one is refused with "The time for answering this questionnaire has passed." |
| **VT-7 step 4** The gap case (window closed, job not yet run) | **Pass** (one SQL line, as the plan allows) | On my own episode `MTS58R5 E` I moved both forms' `due_at`/`closes_at` into the past with one `UPDATE`, leaving `status = 'open'` and `opened_at` set, i.e. exactly the gap the fix is for. **The patient's open of the form is refused 403** "The time for answering this questionnaire has passed.", **staff's Fill in for the patient likewise**, and the rows are still `status = open` with no `closed_reason`, so the job can still mark them Missed. Rahul wasn't available to ask, and the plan offered the SQL route, so I took it rather than marking it Blocked. |
| **VT-8** The home says follow-ups are coming before offering to stop them | **Pass** | `MTS58R5 E`, discharged 07/12, **no jobs run**, patient's home at **390×844**: the heading "Questions about how you are" and the line "We'll ask you some short questions about how you are after your operation. We'll let you know when each one is ready." sit **above** **Stop these follow-up questionnaires** — the button is never alone. After the run as of 14/12 the coming line is **gone**, replaced by "1 week after your operation: 2 short questionnaires" with the two rows ("Start", "Please answer by 16 Dec 2026."), and the Stop button is still there. 390 = `scrollWidth` = `clientWidth`: no sideways scrolling, nothing cut off. |
| **T-04** The due day: one text, one email, the patient is asked | **Pass** | `MTS58R5 A`, D = 30/11/2026, run as of **29/05/2027**: **one** new text and **one** new email, each linking to `/signin`, naming neither the procedure nor either instrument, each saying how to stop. Both rows **DUE** "Asked 29 May 2027, open until 25 Jun 2027", **no Not told**. Notes: two "… opened." lines then **one** "The follow-up message for EQ-5D-5L (180 days after discharge) and Oxford Hip Score (180 days after discharge) was sent by text message and email." |
| **T-06** One reminder after 7 days, never a second | **Pass** | D+186 (04/06/2027): no PROMs work. D+187 (05/06/2027): "2 PROMs follow-ups reminded", **one** reminder text + **one** reminder email, badges **REMINDED** ("Asked 29 May 2027, reminded 5 Jun 2027, open until 25 Jun 2027"). D+195 (13/06/2027): nothing at all. |
| **RT-6** One clear note per send | **Pass** | Both the 180-day and the 30-day episodes write one send line and one reminder line, each naming every questionnaire it covered, with no repeats. |
| **T-01** Discharge schedules the follow-ups | **Pass** | Two **After discharge** rows "180 days after discharge" / "Due 5 Jun 2027, open until 2 Jul 2027", grey **NOT DUE**, blue **PROMS FOLLOW-UP** badge beside the status, note "PROMs follow-ups scheduled: 180 and 180 days after discharge" — all without a reload (RT-3). |
| **T-02** Undoing the discharge removes them | **Pass** | Back to **Admitted** (reason recorded), the two rows gone (the card falls back to the plan summary line), note "2 PROMs follow-ups removed with the discharge", no reload needed. |
| **T-03** A changed discharge date moves them | **Pass** | Re-discharged 30/11 instead of 07/12: both rows "Due **29 May 2027**, open until **25 Jun 2027**" — exactly 7 days earlier. Confirmed in the database (`due_at` 28/05 23:00 UTC = 29 May 00:00 at the hospital). |
| **T-05** The worklist and the mark | **Pass** | With three episodes asked for: tab **PROMs follow-up** count **3**, listing exactly those three; count and list still agree after a reload. Later, with only `MTS58R5 A` asked for, count **1** listing A; after its follow-ups went Missed, **0** and A gone. A **Not due** follow-up is not on the list (`in_worklist` wants `opened_at`), which matches the code. |
| **T-07** Missed when the window closes | **Pass** | D+207 (25/06/2027): nothing changes, rows still REMINDED. D+208 (26/06/2027): both red **MISSED** / "Missed: the window closed without an answer", the same in the notes, the blue badge and the worklist entry gone, no Stop button. A run at D+300 sent nothing more (the patient's newest message is still the 5 Jun reminder) and archived the episode — "Episode archived (Auto-archive: 30 days after discharge)". |
| **T-08** The patient answers a follow-up (390×844) | **Pass** | `MTS58R5 G`: answered EQ-5D-5L and sent it. Its row becomes **SENT** with no button and no "Please answer by"; the Oxford Hip Score keeps **Start** and "Please answer by 2 Jul 2027". On the episode page: "COMPLETED 7 DEC 2026 BY THE PATIENT, Profile 11111, Index 1.000 (UK EQ-5D-5L value set (2026)), Health today 70 out of 100", and the note "EQ-5D-5L (180 days after discharge) completed by the patient | Patient". 390 px, no sideways scrolling. *(See exploring note 1 about the group heading's count.)* |
| **T-10** A Missed follow-up on the patient's home | **Pass** (in passing, VT-7) | Grey **NOT ANSWERED**, "The time for answering this has passed.", no button. |
| **T-16** Auto-archive waits for the last follow-up | **Pass** (in passing) | `MTS58R5 A`, discharged 30/11 (so 30 days up on 30/12), was **not** archived by any run between 06/01/2027 and 25/06/2027 while its follow-ups were open, and was archived by the first run after they went Missed. `MTS58R5 B/D/E` likewise: archived only once their windows had closed. |
| **RT-2** No "(open for 0 days)" | **Pass** | Every After-discharge row's first line is just "180 / 30 / 7 days after discharge"; the window is only on the second line. |
| **RT-3** Panels refresh without a reload | **Pass** | Discharge, Undo and the file changes all redraw the card and write their General notes lines with no reload. |
| **RT-5** Stop offered only while something waits | **Pass** | Present while a row is Not due, Due or Reminded; **gone** on the staff card and the patient's home once every row is Missed. |
| **RT-7** `/qa/jobs` shows the PROMs counts | **Pass** | "…, 6 PROMs follow-ups asked for.", "…, 6 missed.", "…, 2 PROMs follow-ups reminded.", "…, 2 PROMs follow-ups asked for, 2 missed." A run with no PROMs work reads exactly as before ("Ran 450 jobs …: 0 reminders sent, 0 marked "not responding", 0 episodes archived."). |
| **T-19** Reload, deep links and the back button | **Pass** (all four steps, including 3 and 4 that report 3 left out) | (1) Reloading the episode page gives a byte-identical PROMs card. (2) The same URL in a second tab: the same episode, the same card. (3) From the patient's home into a follow-up and **back**: the home returns with the questionnaire still listed under its heading. (4) Worklist tab → episode → **back**: the list returns **with the PROMs follow-up tab still selected** and the same row. |
| **R-1** The baseline, asked with the HQ (S57) | **Pass** | A fresh Total-hip episode opened from the patient's own link: the HQ ends with "A few more questions" holding EQ-5D-5L and the Oxford Hip Score; the Send dialog says "EQ-5D-5L and Oxford Hip Score are sent too."; the card then shows both **COMPLETED … BY THE PATIENT** (Profile 11111 / Index 1.000 / Health today 70; Score 48 out of 48). |
| **R-2** The HQ's own reminders still work (S16) | **Pass** | Jobs as of 09/12/2026: "2 reminders sent"; the day-2 text and email arrived for `r5a@example.test` / +447700900501 ("a reminder about your health questionnaire"). |
| **R-3** Discharge, undo and the status history (S20) | **Pass** | The history lists every move with who, when and why: "Ready for admission → Admitted", "Admitted → Discharged (undone)", "Undone: Discharged → Admitted … MT R4 T-02: discharged in error", "Admitted → Discharged"; the admission and discharge dates come and go with the moves (notes record "(admission date 2026-11-25)", "(discharge date 2026-11-30)"). |
| **R-4** Auto-archive with no PROMs (S22) | **Pass** | `MTS58R5 F` on **no procedure** (no PROMs rows at all), discharged 07/12, was **archived in the single run** at 06/01/2027 — the first run past the hospital's 30 days. |
| **R-5** The file-shared message (S51) | **Pass** | Sharing a 69-byte PDF on an open episode sent one "Hospital A1: a document has been shared with you" email and the matching text; the notes read "File added (shared with the patient): mt-test.pdf" and ""File shared" message sent by text message and email." |
| **R-6** Observations and assessments (S46, S47) | **Pass** | Heart rate **72 beats/min** saved and shown with Correct / Entered in error; **PRISMA-7** added from the Add-assessment menu and pre-filled from the profile (sex Female). Nothing about PROMs appears in either card — the PROMs card is separate. |

**Not re-run this round** (all passed in an earlier round and none is touched by the round-4
changes): T-09, T-11, T-12, T-13, T-14, T-15, T-17, T-18, T-20, VT-1…VT-5, RT-1, RT-4. Pieces of
several were confirmed in passing, as the notes above say.

---

## Failures

**None.**

---

## Found while exploring

1. **Minor, patient-visible: the follow-up group heading counts only what's waiting but lists
   everything.** On `MTS58R5 G` after the patient sent one of two follow-ups due the same day, the
   home reads

   > **6 months after your operation: 1 short questionnaire**
   > EQ-5D-5L — SENT
   > Oxford Hip Score — Start · Please answer by 2 Jul 2027.

   Two rows under a heading that says one. `PatientHome.tsx:164` passes `waiting` to
   `followupTitle` but renders all of `after` on line 166, so the count is of the unanswered ones
   while the list is of all of them. The baseline group just below reads correctly because its
   number carries the word "more" ("1 more short questionnaire"); the follow-up heading has no
   such word, so the number simply looks wrong. Nothing is broken, and the plan doesn't state what
   the heading should say once one of a pair is sent — so no case failed — but a patient sees a
   wrong number. Either count every row shown, or keep the heading's time point and drop the count
   ("6 months after your operation").
2. **The PROMs card prints "Before the operation, asked with the HQ as its last sections." even
   when the procedure has no baseline line.** On the Quick-hip and Slow-hip episodes that sentence
   is the whole of the before-the-operation part — a heading with nothing under it, directly above
   "After discharge". Cosmetic.
3. **A "Run as of" far in the future archives unrelated episodes.** Running the jobs as of
   2027-05-29 and later archived every other open test episode of mine (the 30-days-after-discharge
   rule, and the 6-months-no-activity rule for ones never discharged), so a tester who wants a live
   episode afterwards has to make a new one. That's the auto-archive working as designed; worth a
   line in the plan so the next tester sequences the short-window cases before the long ones, as I
   had to.
4. **The "sent at" times on `/qa/messages` are real time, not the jobs clock** — a message sent by
   a run "as of 29/05/2027" is listed as 07/12/2026 10:50, while the matching General notes line is
   dated 29/05/2027. Correct on both sides, confusing when reading test data. Same as report 2's
   note 3 and report 3's note 4.
5. **Filtering `/qa/messages` by a mobile number matches older patients who shared it.** The
   seeded test numbers (+447700900501…) have been reused by many runs, so the filter shows their
   history too. Local test-data build-up, not a defect; I read each message's own wording and
   timestamp rather than trusting counts.
6. **Permissions and bad ids leak nothing.** Bea Author (Trust B) on a Trust A episode URL: "You
   don't have access to this hospital", no patient name and nothing about PROMs. As the patient: a
   made-up follow-up id gives "Questionnaire not found." (404) and another patient's episode id
   "Episode not found." (404).
7. **Keyboard.** The Stop button takes focus and **Enter** opens the stop form; pressing **Stop
   them** with an empty reason is refused with "Say why the follow-up questionnaires are being
   stopped." (400). I did not go on to stop them.

---

## Console and network errors

**None** beyond the expected ones. A sweep of the episode list, the PROMs follow-up worklist, an
episode page, `/qa/jobs` and `/qa/messages` with an error/warning listener attached produced **no
console errors or warnings** and **no 4xx/5xx** other than:

- `401 /api/me` on the sign-in page before signing in (every page load there);
- the deliberate refusals above (403 on a closed window, 404 on bogus ids, 400 on the empty
  reason).

---

## Hand checks for Rahul

- **Claude in Chrome didn't respond at all this round.** `tabs_context_mcp` and `navigate` timed
  out on five attempts over several minutes, while the extension itself reported two connected
  local browsers with "Browser 2" in use, and Chrome was running (18 processes). The usual cause is
  a modal dialog or a wedged tab left open in that browser — possibly from the round-4 tester that
  was interrupted before me (its two procedures and one half-finished episode were in the
  database). **Worth a look at that Chrome window**; nothing in the app needs checking because of
  it. I tested everything through the repo's own Playwright-driven Chromium instead, which is a
  real browser driving the real UI, and said so per case.
- **Phone size** was a real 390×844 viewport; three screenshots are listed below if you'd like to
  confirm by eye.
- Nothing else was blocked.

---

## State left behind

- **Trust A:** PROMs, EQ-5D-5L, Oxford Hip Score and Oxford Knee Score **on**; hospitals A1 and A2
  have **no** overrides. Unchanged from how I found it.
- **The testers' clock** was never moved (`Move the clock` untouched, `Back to real time` left
  disabled); only **Run as of** was used, at 09/12/2026, 14/12/2026, 18/12/2026, 06/01/2027,
  12/01/2027, 13/01/2027, 29/05/2027, 04/06/2027, 05/06/2027, 13/06/2027, 25/06/2027, 26/06/2027
  and 25/09/2027.
- **Episodes left in place.** `MTS58R5 A`–`F` all ended **Archived**, as their cases intended;
  `MTS58R5 G Filepat` is **Discharged** with one follow-up **submitted** and one still **open**
  (due 5 Jun 2027, open until 2 Jul 2027), plus a 69-byte test PDF shared with the patient, a heart
  rate reading and a PRISMA-7 assessment.
- **One `UPDATE`** was run against the database, on `MTS58R5 E`'s two follow-up rows only, for
  VT-7's gap case (the plan's own suggestion). Nothing else was changed outside the UI.
- Round 4's procedures `MTS58R4 Quick hip` and `MTS58R4 Slow hip` are still there, unretired.

## Screenshots

Saved to `~/Downloads/` (no GIFs this round: `gif_creator` is a Claude in Chrome tool and the
extension was unreachable):

- `S58-R4-phone-coming.png` — VT-8 step 2: the patient's home at 390×844 before any job has run,
  with the "coming" line above the Stop button.
- `S58-R4-phone-due.png` — VT-8 step 3: the same card after the due day, with the group heading and
  the two rows.
- `S58-R4-phone-after-send.png` — T-08: one follow-up **SENT**, the other still to answer (and
  exploring note 1's heading).
- `S58-R4-staff-VT6-notes.png` — VT-6 steps 4–5: both rows **DUE**, and the General notes with one
  send line naming both questionnaires.
- `S58-R4-staff-VT6-reminder.png` — VT-6 step 6: both rows **REMINDED**, with the single reminder
  line.
