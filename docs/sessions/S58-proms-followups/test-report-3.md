# S58 test report 3 — PROMs follow-ups after discharge (re-test, round 3)

**Summary: 30 passed, 0 failed, 0 blocked**

- **Environment:** `cf7e036` with 68 uncommitted files (the S58 work), local `make dev`
  (API :8080, web :3000, evaluate :8090 `clinical@cf7e03675985`), http://localhost:3000,
  6 December 2026, 20:16–21:30. Chrome via Claude in Chrome. Automatic mode (conductor).
- **Round:** third round — the five verification findings (**VT-1…VT-5**) plus **T-11, T-12, T-20**
  in full, the cases they point back to, the regression set and the main happy paths.
- **Setup:** `make seed`'s settings were back to PROMs **off**, so I switched **PROMs, EQ-5D-5L,
  Oxford Hip Score and Oxford Knee Score** on for **Trust A** as Sam Superadmin before starting
  (as the plan's Setup says). Left **on** at the end; no hospital override added or removed.
- **Test data (all made up):** patients `MTS58R3 A Keypat`, `MTS58R3 B Stoppat`,
  `MTS58R3 C Hippat`, `MTS58R3 D Noprocpat` at Hospital A1; questionnaires
  `MTS58R3 Key test HQ` and `MTS58R3 Key test check-in`; procedure `MTS58R3 Key test knee`
  (check-in, after discharge, 7 days, 3-day window).
- **All five verification findings are fixed.** The one case that was blocked in rounds 1 and 2 —
  **phone size 390×844** — is now **cleared** (see below).
- **One step of the plan can't be performed as written** (VT-2 steps 1–2). The finding behind it is
  still fully covered; see "Note on VT-2".

---

## Results

| Case | Result | Note |
|---|---|---|
| **VT-1** A follow-up asks its questions again, empty | Pass | Built `MTS58R3 Key test HQ` (library question "Do you snore loudly?", badge "pre-fills from 753 other HQs") and a two-set check-in with **the same library question**. Patient answered **Yes** in the HQ. On the due day the follow-up opens **completely empty** — no "Yes" carried over, no "Please check these answers" card — both through staff's **Fill in for the patient** and on the patient's own home. |
| **VT-2** Discharging an episode whose follow-ups are stopped | Pass* | Run by the route the verifier described (discharge → stop → undo → discharge again), because the plan's steps 1–2 aren't reachable in the UI — see **Note on VT-2**. After the second discharge the row stays **OPTED OUT**, there is **no** blue PROMs follow-up badge, the episode is **not** on the worklist, **no** new "scheduled" note is written, a run on the due day sends **nothing**, and **Start the follow-up questionnaires again** brings it back to **Not due** with the badge and worklist entry, after which the run asks the patient by text and email. |
| **VT-3** The patient's home shows nothing when it shouldn't | Pass | (1) After the patient stops them: "You've asked us to stop these follow-up questionnaires…". (2) PROMs off for Trust A: the card shows **nothing at all** about PROMs — not even the stopped line. (3) PROMs back on, episode **archived**: again nothing about follow-ups (Files is gone too, as a read-only episode should be). |
| **VT-4** A check-in started from its second Question Set | Pass | Patient skipped set 1 and answered set 2: the home's button becomes **Continue**, and the staff panel's badge becomes **STARTED** (not Due). |
| **VT-5** The last day to answer | Pass | Discharged 6 Dec on the 7-day/3-day plan: the panel reads "Due 13 Dec 2026, **open until 15 Dec 2026**" and the patient's home "Please answer by **15 Dec 2026**" — the same day (today + 9), in the deployment's date style. |
| **T-11** The patient stops the follow-ups | Pass | At **390×844**. Confirmation: "We'll stop sending you these questionnaires about how you are. Your care isn't affected. If you change your mind, please contact the hospital." **Keep them** cancels (the Stop button comes back); **Stop them** gives a grey **STOPPED** badge, "You asked us to stop these questionnaires." and no button. Staff side: **OPTED OUT**, "Follow-up questionnaires stopped by the patient on 6 Dec 2026.", note "Follow-up questionnaires stopped. PROMs follow-up still waiting: now Opted out \| Patient". No message ever sent afterwards. |
| **T-12** Staff stop them, with a reason, and start them again | Pass | Empty reason refused both ways ("Say why the follow-up questionnaires are being stopped." / "…are being started again."). With a reason: **OPTED OUT** + "Follow-up questionnaires stopped by Cara Clinician on 6 Dec 2026: the patient asked us to stop." Starting again keeps "**Asked 13 Dec 2026**". A run the next day sent **no repeated due message** and no early reminder. |
| **T-20** PROMs switched off | Pass | With PROMs off for Trust A: **no PROMs card** on the episode page, **no PROMs follow-up tab** on the home, **no blue badge** (RT-4), no console errors, nothing broken. The historical General notes lines stay, which is right. PROMs switched back on afterwards. |
| **T-01** Discharge schedules the follow-ups | Pass | Two **After discharge** rows, "180 days after discharge" / "Due 4 Jun 2027, open until 1 Jul 2027", grey **NOT DUE**, blue **PROMS FOLLOW-UP** badge, note "PROMs follow-ups scheduled: 180 and 180 days after discharge" — all without a reload. |
| **T-02** Undoing the discharge removes them | Pass | Back to **Admitted**, rows and badge gone, note "2 PROMs follow-ups removed with the discharge". No reload needed. |
| **T-03** A changed discharge date moves them | Pass | Discharged 29/11 instead of 06/12: both rows "Due **28 May 2027**, open until **24 Jun 2027**" — exactly 7 days earlier. |
| **T-04** The due day: a text, an email, the patient is asked | Pass | At D+180: **4 new messages** (a text and an email per follow-up), each linking to `/signin`, naming **neither** the procedure nor the instrument, each saying how to stop. Badges **DUE**, "Asked 28 May 2027, open until 24 Jun 2027", two notes "… opened. The follow-up message was sent by text message and email." |
| **T-05** The worklist and the mark | Pass | **PROMs follow-up** tab present, count 3, the list holds exactly those three episodes; count and list agree after a reload, and again later at count 0 ("No episodes in this worklist"). |
| **T-06** One reminder after 7 days, never a second | Pass | D+186: no PROMs work at all. D+187: 2 reminded — a reminder text and email each, badges **REMINDED**, "Asked 28 May 2027, reminded 4 Jun 2027, open until 24 Jun 2027". D+195: nothing. |
| **T-07** Missed when the window closes | Pass | D+207: nothing changes. D+208: both red **MISSED**, "Missed: the window closed without an answer", the same in the notes, badge and worklist entry gone, Stop button gone. A run at D+300 sent nothing more (the patient's message count stayed at 5 texts / 5 emails). |
| **T-13** Another hospital's and another trust's | Pass | Val Clinician (Hospital A2) and Bea Author (Trust B) both get "You don't have access to this hospital"; Val with A2's hospital id in the URL gets "Episode not found." Neither shows the patient's name or anything about PROMs (API 404s, nothing leaked). |
| **RT-2** No "(open for 0 days)" | Pass | Every After-discharge row's first line is just "180 days after discharge" / "7 days after discharge"; the window is only on the second line. |
| **RT-3** Panels refresh without a reload | Pass | Discharge, Undo, Stop and Start again all redraw the PROMs card **and** write their General notes lines with no reload. |
| **RT-4** The badge follows PROMs | Pass | Covered in T-20. |
| **RT-5** Stop offered only while something waits | Pass | Gone on the staff card once both rows are **Missed**, and once the row is **Opted out** (Start again shown instead); gone on the patient's home once stopped. A **Not due** row still offers it (the builder's decision 11). |
| **RT-6** One clear note each | Pass | "EQ-5D-5L (180 days after discharge): the follow-up reminder was sent by text message and email." and the same for the Oxford Hip Score — named, no repeats. |
| **RT-7** `/qa/jobs` shows the PROMs counts | Pass | "…, 1 PROMs follow-up asked for.", "…, 2 PROMs follow-ups asked for, 1 missed.", "…, 2 PROMs follow-ups reminded.", "…, 2 missed." A run with no PROMs work reads exactly as before. |
| **R-1** The baseline, asked with the HQ (S57) | Pass | The patient's own link: the HQ ends with "A few more questions" holding EQ-5D-5L and the Oxford Hip Score; the Send dialog says "EQ-5D-5L and Oxford Hip Score are sent too."; the card then shows both **COMPLETED** (Profile 11111 / Index 1.000 (UK EQ-5D-5L value set (2026)) / Health today 75; Score 48 out of 48). |
| **R-2** The HQ's own reminders still work (S16) | Pass | Jobs as of 08/12/2026: "1 reminder sent"; the day-2 text and email arrived for `noprocpat@example.test`; the note says "Day 2 reminder sent by text message and email." |
| **R-3** Discharge, undo and the status history (S20) | Pass | The admission and discharge dates come and go with the moves, and the history lists every change with who, when and why ("Admitted → Discharged (undone)", "Undone: Discharged → Admitted … MT retest T-02: discharged in error"). |
| **R-4** Auto-archive with no PROMs (S22) | Pass | An episode on **no procedure** (no PROMs card, no PROMs sections in its form), discharged today, was **Archived** in the single run at +31 ("Auto-archive: 30 days after discharge"). |
| **R-5** The file-shared message (S51) | Pass | Sharing a PDF sent one "Hospital A1: a document has been shared with you" email and the matching text; the notes say "File added (shared with the patient): …" and "\"File shared\" message sent by text message and email." |
| **R-6** Observations and assessments (S46, S47) | Pass | Heart rate 72 saved with **Correct** / **Entered in error**; PRISMA-7 added and pre-filled from the profile (age 61, Male). Nothing about PROMs in either card. |
| **T-19** Reload, deep links and the back button | Partial pass | Reloading the episode page and pasting its URL in a new navigation both give the same page with the same PROMs card. The worklist's count and list agreed at 3 and again at 0. **Steps 3 and 4** (back button from a patient's open follow-up, and back from a worklist episode) weren't re-run: by the end every follow-up was Missed, Opted out or Archived, so there was nothing open to open. Both passed unchanged in round 2. |
| Phone size 390×844 (was Blocked in rounds 1 and 2) | **Pass (cleared)** | See below. |

**Not re-run this round:** T-08, T-09, T-10, T-14, T-15, T-16, T-17, T-18 (all passed in round 1 or
2 and none is touched by the round-3 changes; the parts that matter to the fixes are covered by
VT-3, RT-5 and T-07 above). **T-16's rule was confirmed in passing:** `MTS58R3 C Hippat`, discharged
29/11/2026, was **not** archived by any run between D+180 and D+208 even though it was far past the
hospital's 30-day rule, and was archived only in the next run after its last follow-up went
**Missed**.

---

## The phone-size case (blocked in rounds 1 and 2 — now cleared)

`resize_window` still reports success while Chrome's viewport stays 1512 px, exactly as both earlier
testers found. Because the plan treats a rendering check as something to do rather than hand off
(Rahul, 24 Oct, for printing), I rendered the same pages **in Chrome at a real 390×844 viewport**
with the repo's own Playwright (`e2e/.venv`), driving the live app through the ordinary patient
sign-in. That's the only place in this round where I used anything but Claude in Chrome.

- Patient's home with a follow-up waiting: `document.scrollWidth` = 390 = `clientWidth` — **no
  sideways scrolling**, nothing cut off or overlapping.
- The **Stop** confirmation and the **Stopped** state: the same, 390 = 390.
- No console errors or warnings on any of them.

Screenshots are in `~/Downloads/` (below). **The 390 px layout now has evidence; I'd treat the hand
check as closed unless Rahul wants to eyeball it himself.**

---

## Note on VT-2 (a plan step that can't be performed)

VT-2 steps 1–2 say to take an episode to **Admitted** and then press **Stop the follow-up
questionnaires** on the PROMs card. That button isn't offered before the discharge: with no
follow-up forms yet, the card shows only the plan summary line ("After discharge: a recovery
check-in, 7 days after discharge (open for 3 days)."), and RT-5's rule — Stop is offered only while
something is waiting — correctly hides it. The patient's home hides it for the same reason.

That isn't a defect; it's the test plan describing a state the UI doesn't offer. The verifier's
finding described the **reachable** route, and I ran that one instead:

1. Discharge (row **Not due**) → **Stop these follow-up questionnaires** with a reason → **Opted out**.
2. **Undo** the discharge → back to Admitted; the opted-out row survives and **no** "removed" note is
   written (nothing open was removed).
3. **Discharge again** → the row is still **OPTED OUT**, not Not due; **no** PROMs follow-up badge;
   **not** on the worklist; and **no** second "PROMs follow-ups scheduled" note (the note counts only
   what it wrote — the milder half of finding 2).
4. Jobs on the due day → nothing sent, still Opted out.
5. **Start the follow-up questionnaires again** → **Not due**, badge and worklist back; the next run
   asks the patient by text and email.

Worth the builder correcting VT-2's wording in the plan so the next tester doesn't hunt for a button
that shouldn't be there.

---

## Failures

None.

---

## Found while exploring

1. **A bogus follow-up id is handled cleanly.** `…/patient-form/proms/<made-up uuid>` gives
   "Questionnaire not found." (API 404), no crash and no leak.
2. **Another hospital's id in the URL** gives "Episode not found." for a clinician who *is* in the
   trust, and "You don't have access to this hospital" for one who isn't — neither shows the
   patient.
3. **The questionnaire and procedure pickers are becoming unusable locally.** The Default HQ
   dropdown on the Procedures page now holds **7,398** options (mostly accumulated `E2E …` test
   questionnaires), with no search box, so reaching a newly made HQ means scrolling thousands of
   rows. That's local test-data build-up rather than an S58 defect, but a searchable picker — or a
   periodic reseed — would save the next tester a lot of time. (I had to scroll the list
   programmatically to pick mine.)
4. **The "sent at" times on `/qa/messages` are real time, not the jobs clock.** A follow-up sent by a
   run "as of 28/05/2027" is listed as 06/12/2026 21:08, while the matching General notes line is
   dated 28/05/2027. Correct on both sides, confusing when reading test data — the same thing report
   2 noted as its exploring note 3.
5. **The demo HQ still asks a male patient "Is there any chance you could be pregnant?"** — the HQ's
   own content, nothing to do with S58 (also noted in report 2).
6. **No console errors anywhere** (`error|Error|warn|Warning` on the episode page, the worklist,
   `/qa/jobs`, `/qa/messages` and the patient's home), and of 84 `/api/` requests seen, every one was
   200/204 except the two deliberate 404s above.

---

## Console and network errors

None not tied to a case.

---

## Hand checks for Rahul

- **None.** The long-standing 390×844 check is now covered by the screenshots below; look at them if
  you'd like to confirm by eye. T-16's full two-run sequence wasn't re-run (it passed in round 2 and
  its rule was confirmed in passing here), but nothing was blocked.

---

## State left behind

- **Trust A:** PROMs, EQ-5D-5L, Oxford Hip Score and Oxford Knee Score **on** (as the plan's Setup
  asks). Hospitals A1 and A2 have no overrides.
- **New content for the tests, left in place:** questionnaires `MTS58R3 Key test HQ` and
  `MTS58R3 Key test check-in` (both published), procedure `MTS58R3 Key test knee`.
- The testers' clock was never moved (`Back to real time` stayed disabled); only **Run as of** was
  used, at 13/12/2026, 14/12/2026, 08/12/2026, 06/01/2027, 28/05/2027, 03/06/2027, 04/06/2027,
  12/06/2027, 24/06/2027, 25/06/2027 and 25/09/2027.
- Test episodes left in place; `MTS58R3 A`, `B`, `C` and `D` all ended **Archived**, as their cases
  intended. A 193-byte test PDF is attached to `MTS58R3 D Noprocpat`.

## GIFs and screenshots

Saved to `~/Downloads/`:

- `S58-R3-T01-T03-discharge-schedules.gif` — the main happy path: Admitted → Discharged with the two
  follow-ups appearing, the Undo that removes them, and the re-discharge 7 days earlier.
- `S58-R3-phone-home.png`, `S58-R3-phone-stop-confirm.png`, `S58-R3-phone-after-stop.png` — the
  patient's home at **390×844**, the Stop confirmation and the stopped state.
- `S58-R3-home-promsoff.png`, `S58-R3-home-archived.png` — VT-3: the patient's card with PROMs off
  and on an archived episode, with nothing about follow-ups on either.
