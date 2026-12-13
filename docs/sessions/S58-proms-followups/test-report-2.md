# S58 test report 2 — PROMs follow-ups after discharge (re-test)

**Summary: 27 passed, 0 failed, 1 blocked**

- **Environment:** `cf7e036` with 59 uncommitted files (the S58 work), local `make dev`
  (API :8080, web :3000, evaluate :8090 `clinical@cf7e03675985`), http://localhost:3000,
  6 December 2026, 17:38–19:30. Chrome via Claude in Chrome. Automatic mode (conductor).
- **Round:** second round (retest of test report 1).
- **Setup:** `make seed` leaves the trust with no settings, so I switched **PROMs, EQ-5D-5L,
  Oxford Hip Score and Oxford Knee Score** on for **Trust A** as Sam Superadmin before starting,
  as the corrected plan says. Left on at the end (Hospital A1 and A2 follow the trust; no hospital
  override was added or removed).
- **Test data:** patients `MTS58R2 A Alphapat`, `MTS58R2 B Betapat`, `MTS58R2 C Charliepat`
  (two episodes), `MTS58R2 R2 Reminderpat`, `MTS58R2 R4 Archivepat`, all at Hospital A1, all
  made up.
- **Both failures and all five "found while exploring" notes from report 1 are fixed.**

---

## Results

| Case | Result | Note |
|---|---|---|
| **T-01** Discharge schedules the follow-ups | Pass | Two **After discharge** rows, "180 days after discharge" / "Due 4 Jun 2027, open until 1 Jul 2027", grey **Not due**, blue **PROMs follow-up** badge, note "PROMs follow-ups scheduled: 180 and 180 days after discharge" — all without a reload. |
| **T-02** Undoing the discharge removes them | Pass | Back to **Admitted**, rows and badge gone, discharge date gone, "2 PROMs follow-ups removed with the discharge". No reload needed. |
| **T-03** A changed discharge date moves them | Pass | Discharged 29/11 instead of 06/12: both rows "Due 28 May 2027, open until 24 Jun 2027" — exactly 7 days earlier. |
| **T-16** Auto-archive waits for the last follow-up | Pass | +40 (15 Jan 2027 03:00): still **Discharged**, 0 archived. +208 (2 Jul 2027 03:00): still Discharged, both **Missed**. +208 04:00: **Archived**, "Auto-archive: 30 days after discharge". |
| **T-20** PROMs switched off | Pass | No PROMs card, **no PROMs follow-up tab**, no blue badge (RT-4), no console errors, nothing broken. PROMs switched back on afterwards. |
| **RT-1** (was F-1) A window that has closed is never asked for | Pass | At 2 Jul 2027 03:00 both rows are **Missed: the window closed before the patient could be asked**; the notes name each instrument; **no text or email** went to the patient (`/qa/messages` filtered to `betapat@example.test` holds only the original invite). |
| **RT-2** (was F-2) No "(open for 0 days)" | Pass | Every After-discharge row's first line reads "180 days after discharge"; the window is only on the second line. |
| **RT-3** (was note 1) Panels refresh | Pass | Discharge and Undo redraw the PROMs card at once; Stop / Start again write their **General notes** lines without a reload. |
| **RT-4** (was note 2) The badge follows PROMs | Pass | With PROMs off for Trust A the episode has no **PROMs follow-up** badge; it comes back when PROMs are on. |
| **RT-5** (was note 3) Stop offered only while something waits | Pass | Gone on the staff card when both are **Missed** (and when both are **Closed**); gone on the patient's home once stopped, with "You've asked us to stop these follow-up questionnaires…" kept; staff still see **Start the follow-up questionnaires again**. A **Not due** follow-up still offers it (the builder's decision 11). |
| **RT-6** (was note 4) One clear note each | Pass | "EQ-5D-5L (180 days after discharge): the follow-up reminder was sent by text message and email." and the same for the Oxford Hip Score — no repeats. Closing the account wrote **one** line per episode: "2 PROMs follow-ups closed: the patient closed their account". |
| **RT-7** (was note 5) `/qa/jobs` shows the PROMs counts | Pass | "…, 4 PROMs follow-ups asked for.", "…, 4 PROMs follow-ups reminded.", "…, 1 episode archived, 3 PROMs follow-ups reminded, 4 missed." A run with no PROMs work reads exactly as before. |
| T-04 The due day: a text, an email, and the patient is asked | Pass | 4 emails + 4 texts (one pair per follow-up, two episodes), each linking to `/signin`, naming **neither** the procedure nor the instrument, each saying how to stop. Badges **Due**, notes "… opened. The follow-up message was sent by text message and email." |
| T-05 The worklist and the mark | Pass | **PROMs follow-up** tab present, count 1, the list holds exactly that episode; count and list agree after a reload. Its hint reads "A PROMs follow-up questionnaire the patient has been asked for and hasn't answered." |
| T-06 One reminder after 7 days, never a second | Pass | Day 6 (10 Jun 2027): no PROMs work at all. Day 7 (11 Jun 2027): 4 reminded, badges **Reminded**, "Asked 4 Jun 2027, reminded 11 Jun 2027, open until 1 Jul 2027". |
| T-08 The patient answers a follow-up | Pass* | Card heading "6 months after your operation: 2 short questionnaires", each with **Start** and "Please answer by 1 Jul 2027"; after sending, EQ-5D-5L is **SENT** with no button and the heading becomes "1 short questionnaire"; staff see **Completed 6 Dec 2026 by the patient** with Index 1.000 / Health today 90. *Phone width not checked — see Hand checks. |
| T-11 The patient stops the follow-ups | Pass* | Confirmation reads "We'll stop sending you these questionnaires about how you are. Your care isn't affected. If you change your mind, please contact the hospital."; **Keep them** cancels; after **Stop them** the row is **STOPPED** and the Stop button is gone; staff see **Opted out** + "Follow-up questionnaires stopped by the patient on 6 Dec 2026." and the note "Follow-up questionnaires stopped. PROMs follow-up still waiting: now Opted out". *Phone width not checked. |
| T-12 Staff stop them, with a reason, and start them again | Pass | Empty reason refused both ways ("Say why the follow-up questionnaires are being stopped." / "…are being started again."); with a reason both become **Opted out** ("Follow-up questionnaires stopped by Cara Clinician on 6 Dec 2026: the patient asked us to stop."); starting again reopens them keeping "Asked 4 Jun 2027, reminded 11 Jun 2027". |
| T-13 Another hospital's URL (partial) | Pass | Cara at Hospital A2's id: "You don't have access to this hospital"; a platform admin gets the same. No patient name, no PROMs. (Val/Bea not re-run — unchanged since round 1.) |
| T-15 Closing the account ends the follow-ups | Pass | Both rows **Closed: the patient closed their account**, with the single matching note. |
| T-19 Reload, deep links and the back button | Pass | Reload and a pasted URL give the same page; back from an episode returns to the worklist **with the PROMs follow-up tab still chosen**. |
| R-1 The baseline, asked with the HQ (S57) | Pass | The patient's own link: the HQ ends with "A few more questions" holding EQ-5D-5L and the Oxford Hip Score; the Send dialog says "EQ-5D-5L and Oxford Hip Score are sent too."; the card shows both **Completed** (Profile 11111 / Index 1.000 / Health today 80; Score 48 out of 48). |
| R-2 The HQ's own reminders (S16) | Pass | Jobs as of 08/12/2026 19:00: "1 reminder sent"; the text and email arrived for `r2pat@example.test`; the note says "Day 2 reminder sent by text message and email." |
| R-3 Discharge, undo and the status history (S20) | Pass | Covered by T-01–T-03: the admission and discharge dates come and go with the moves, and every change is listed with who, when and why ("Admitted → Discharged (undone)", "Undone: Discharged → Admitted … MT retest: discharged in error"). |
| R-4 Auto-archive with no PROMs (S22) | Pass | An episode on **no procedure** (no PROMs sections in its HQ at all), discharged today, was **Archived** in the single run at +31 ("Auto-archive: 30 days after discharge"). |
| R-5 The file-shared message (S51) | Pass | Sharing a PDF sent one "Hospital A1: a document has been shared with you" email and the matching text to the patient. |
| R-6 Observations and assessments (S46, S47) | Pass | Heart rate 72 saved with **Correct** / **Entered in error**; PRISMA-7 added and pre-filled from the profile (age 66, Female). Nothing about PROMs in either card. |
| Phone size 390×844 (T-08 step 2, T-10, T-11) | **Blocked** | `resize_window` reports success but the viewport stays 1512×805 — see Hand checks. |

**Not re-run this round:** T-07, T-09, T-10, T-14, T-17, T-18. They passed in round 1 and nothing
in the round-2 changes touches them, except the parts re-checked through RT-1 and RT-5. (T-10
needs a patient account on an episode whose follow-ups are Missed; both my Missed episodes had
staff-filled HQs, so the patient has no account — note 7 of report 1.)

---

## Failures

None.

---

## Found while exploring

1. **Odd input in a reason is handled.** Starting the follow-ups again with a reason of leading
   spaces + an emoji + ~160 characters ("   the patient rang back and would like them again 🙂 — …")
   was accepted, trimmed and shown correctly on the card and in the General notes.
2. **A patient's home can show two PROMs blocks for one episode.** On an episode whose **baseline**
   PROMs were never started, the home shows "6 months after your operation: 2 short questionnaires"
   *and* a second block "2 more short questionnaires" with the same two instruments (the baselines,
   still open). That is S57's intended behaviour ("one not started stays open"), but the two blocks
   look alike at a glance; worth a thought when PRM work continues in S59. Not an S58 defect.
3. **The "Completed" badge uses the real date, the rows use the jobs clock.** A follow-up answered
   through the testers' clock shows "Asked 4 Jun 2027, reminded 11 Jun 2027" beside
   "COMPLETED 6 DEC 2026 BY THE PATIENT". Correct (the answer really happened today), but confusing
   when reading test data.
4. **The demo HQ asks a male patient "Is there any chance you could be pregnant?"** — the HQ's own
   content, nothing to do with S58.
5. **No console errors anywhere** (`error|Error|warn` on the episode page, the home, the worklist
   and `/qa/jobs`), and every `/api/` request seen was 200/204 — no unexpected 4xx or 5xx.

---

## Console and network errors

None not tied to a case.

---

## Hand checks for Rahul

- **Phone size 390×844 (T-08 step 2, T-10, T-11).** `resize_window` to 390×844 (and to 500×900)
  returns success, but the page's viewport stays 1512×805 — Chrome never narrows, exactly as in
  round 1. The patient's follow-up rows, the "Not answered" line and the Stop confirmation were
  checked at full width only and nothing was cut off or overflowed; the 390 px layout itself still
  wants one look by hand.

---

## State left behind

- **Trust A:** PROMs, EQ-5D-5L, Oxford Hip Score and Oxford Knee Score **on** (as the plan's setup
  asks). Hospitals A1 and A2 have no overrides.
- The testers' clock was never moved (`Back to real time` stayed disabled); only **Run as of** was
  used, at 08/12/2026, 06/01/2027, 15/01/2027, 02/07/2027 (03:00 and 04:00), 04/06/2027,
  10/06/2027 and 11/06/2027.
- Test episodes left in place; `MTS58R2 A`, `MTS58R2 B` and `MTS58R2 R4` ended **Archived** by the
  auto-archive, as their cases intended.

## GIFs

Saved to `~/Downloads/`:

- `S58-T01-discharge-schedules.gif` — the main happy path: Admitted → Discharged, the two
  follow-ups appearing with their dates, then the Undo.
- `S58-R2-patient-stop.gif` — the patient's **Keep them** / **Stop them**, and the home afterwards.
