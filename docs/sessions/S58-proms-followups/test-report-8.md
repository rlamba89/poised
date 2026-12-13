# S58 test report 8 — PROMs follow-ups after discharge (re-test, round 12)

**Summary: 28 passed, 0 failed, 0 blocked**

- **Environment:** `2d61304` with the S58 work uncommitted (`git status` shows 77 changed files),
  local `make dev` (API :8080, web :3000), http://localhost:3000, 8 December 2026, 09:05–11:34.
  Automatic mode (conductor). The computer clock is **IST (+5:30)**, so every "run the jobs as of
  <day>" used **21:00 local** = 15:30 at the hospital, which is after `proms.SendHour` (09:00
  London). A run at the plan's "10:00" would be 04:30 in London and opens nothing — see *Found
  while exploring* 1.
- **Browser:** **Claude in Chrome** for everything on the staff side, the patient journeys and the
  testers' pages. The **phone-size (390×844)** checks were done in the repo's own Playwright
  Chromium at a real 390×844 viewport, because `resize_window` is still a no-op in this Chrome
  window (it reports success, `innerWidth` stays 1512; same as reports 5, 6 and 7). The database
  was **read, never written**, to corroborate follow-up statuses, dates and archive outcomes.
- **Round:** twelfth — the four verification-6 / report-7 cases (**VT-19, VT-20, VT-21, VT-22**),
  the three cases whose wording this round's changes touch (**T-01, T-08, VT-18(c)**), the whole
  regression set (**R-1…R-6**) and the main happy paths. Report 7 had no failures and nothing
  blocked, so there was nothing to re-run from it.
- **All four round-12 fixes are good.** Nothing failed.
- **Setup was already right.** Trust A had `feature.proms`, `instrument.eq5d5l`,
  `instrument.oxfordHip` and `instrument.oxfordKnee` on, and neither hospital has an override.
  T-20/VT-21 switch PROMs off on purpose; both were put back on, as the plan's Setup wants
  (checked in the console at the end: "PROMs is now on by default for Trust A").
- **Test data (all made up):** patients `MTS58R13 A Samept`, `B Comingpat`, `C Latepat`,
  `D Wlpat`, `E Totalpat` and `F Noproc`, all at **Hospital A1**. Procedures were **not** added or
  changed this round: `MTS58R4 Quick hip`, `MTS58R7 Knee 14d` and `MTS58R12 Same-point hip`
  (EQ-5D-5L only, 7 days, window 3) all already existed and match what **VT-20** asks for;
  `Total hip replacement` was used for the 180-day cases.

---

## Results

| Case | Result | Note |
|---|---|---|
| **VT-20** A change of procedure doesn't re-ask a follow-up already asked for | **Pass** | `MTS58R13 A` on Quick hip, discharged 08/12 → two rows "Due 15 Dec 2026, open until 17 Dec 2026". **Run as of 15/12/2026 21:00**: "…, **2 PROMs follow-ups asked for**", both **DUE** "Asked 15 Dec 2026", and `/qa/messages` holds exactly **one text and one email**. *Step 3*, procedure → **Same-point hip**: the **EQ-5D-5L row is untouched** — still DUE, still "Asked 15 Dec 2026, open until 17 Dec 2026" — the Oxford Hip Score row is gone, and the note is the singular "**PROMs follow-up removed with the change of procedure**" with **nothing about scheduling**. *Step 4*, run again as of 15/12 21:25: "Ran 450 jobs … 0 reminders sent …" with **no PROMs line**, and the patient still has exactly **4** messages in total (invite ×2, follow-up ×2) — **no second text, no second email**. *Step 5*, the patient's own home: EQ-5D-5L still listed with **Start** and the same "**Please answer by 17 Dec 2026.**" *Step 6*, procedure → **Knee 14d**: the asked-for EQ-5D-5L **goes**, Oxford Knee Score is scheduled "Due 22 Dec 2026, open until 26 Dec 2026", and the note reads exactly "**PROMs follow-up removed with the change of procedure. PROMs follow-up scheduled: 14 days after discharge**". |
| **VT-21** With PROMs off, the follow-up list is empty, not just hidden | **Pass** | `MTS58R13 D` discharged 08/12, jobs run as of 15/12 → on the **PROMs follow-up** tab (count **2**, with round 5's `MTS58R5 G Filepat`). As **Sam Superadmin**, PROMs **off** for Trust A ("PROMs is now off by default for Trust A"). As **Cara**: **no PROMs follow-up tab** on the clinician home; the copied URL `…/episodes?worklist=proms_followup` opens to "**No episodes in this worklist.**" — empty, no error, no episode names. PROMs back **on** → the tab (count 2) and both episodes are back. |
| **VT-22** No "Fill in for the patient" once the window has closed | **Pass** | `MTS58R13 C` admitted 20/11, discharged **27/11** → both follow-ups "Due 4 Dec 2026, open until 6 Dec 2026" (window shut at the start of 7 Dec, i.e. yesterday). **Run as of 04/12/2026 21:00**: both read **DUE**, "Asked 4 Dec 2026, open until 6 Dec 2026", and **"Fill in for the patient" is not offered on either** (it *is* offered on every other episode whose window is still open — `MTS58R13 A` and `B` both showed it). *Step 3*, the patient's own home: no **Start** and no **Continue**, each row reads **NOT ANSWERED** / "**The time for answering this has passed.**", and there is no Stop button. *Step 4*: both read **MISSED**, "Missed: the window closed without an answer", still no button. Getting to step 2 needs a trick — see *Found while exploring* 2. |
| **VT-19** The home goes on saying follow-ups are coming until one is the patient's to answer | **Pass** | On `MTS58R13 B` (EQ-5D-5L **sent** by the patient, Oxford Hip Score re-scheduled by a corrected discharge for 12 Dec, not yet due): the home reads "1 week after your operation: **1 short questionnaire**" with the **SENT** EQ-5D-5L, and **below it** the heading "**After your operation**" with "**We'll ask you some short questions about how you are after your operation. We'll let you know when each one is ready.**" *Step 3*, **Run as of 12/12/2026 21:00** ("…, **1 PROMs follow-up asked for**"): the Oxford Hip Score is now listed with **Start** and "Please answer by 14 Dec 2026.", and the "After your operation" line is **gone**. *Step 4*, Cara stops them: no coming line, only "These follow-up questionnaires have been stopped. If you change your mind, please contact the hospital." The same card was checked at **390×844** on `MTS58R13 E` (both baselines sent, follow-ups due 6 Jun 2027): the coming line sits under its own **After your operation** heading, below "**Questions you answered before your operation**", with no sideways scrolling (`scrollWidth` 390 = `innerWidth` 390) and nothing cut off. |
| **VT-18 (c)** Nothing the patient has answered is touched | **Pass** | `MTS58R13 B` discharged 08/12, jobs run as of 15/12, the patient answered **EQ-5D-5L** on their own home (Profile 21121, Index 0.912, Health today 78). **Undo** the discharge → the answered EQ-5D-5L **keeps its answer and its "Asked 15 Dec 2026"**, the unanswered Oxford Hip Score goes, and the note is the **singular** "**PROMs follow-up removed with the discharge**". **Discharged again on 05/12** → the answered one is still untouched, a new Oxford Hip Score is "Due 12 Dec 2026, open until 14 Dec 2026", and the note is the **singular** "**PROMs follow-up scheduled: 7 days after discharge**", never naming the answered one. Exactly the corrected wording. |
| **T-01** Discharge schedules the follow-ups (round-12 wording) | **Pass** | `MTS58R13 E` on Total hip replacement, discharged 08/12: two **After discharge** rows "180 days after discharge" / "Due **6 Jun 2027**, open until **3 Jul 2027**", grey **NOT DUE**, a blue **PROMS FOLLOW-UP** badge beside DISCHARGED, and the note "**2 PROMs follow-ups scheduled: 180 days after discharge**" — one time point, said once. All without a page reload (RT-3). |
| **T-08** The patient answers a follow-up (steps 3–5 as corrected) | **Pass** | `MTS58R13 B`. *Step 3*: the follow-up text links to **`http://localhost:3000/signin`**, not to a questionnaire, and names neither the procedure nor the instrument. *Step 4*: `/signin` with the mobile `07700 900932` → "Check your text messages", and a **sign-in link did arrive** this time (this patient had opened their invite, so they have an account — the report-7 caveat only bites when staff filled the HQ and the patient never opened a link). *Step 5*: that link + date of birth → their home. *Steps 6–8*: heading "**1 week after your operation: 2 short questionnaires**", both with **Start** and "Please answer by 17 Dec 2026."; EQ-5D-5L opened **empty**; after sending it reads **SENT** with no button while Oxford Hip Score keeps its Start; the episode page shows **COMPLETED 8 DEC 2026 BY THE PATIENT** with the index. |
| **R-1** The baseline, asked with the HQ (S57) | **Pass** | `MTS58R13 E` opened from the patient's own invite link: the HQ ends with "**A few more questions**" holding EQ-5D-5L and the Oxford Hip Score, both **OPTIONAL**; the Send dialog says "**EQ-5D-5L and Oxford Hip Score are sent too.**" and one Send sends everything. The card then shows both **COMPLETED 8 DEC 2026 BY THE PATIENT** — Profile 22222 / Index **0.784** (UK EQ-5D-5L value set (2026)) / Health today 62 out of 100, and Score **36 out of 48**. |
| **R-2** The HQ's own reminders still work (S16) | **Pass** | `MTS58R13 E` (invite sent, HQ not answered). **Run as of 10/12/2026 21:00**: "**1 reminder sent**"; the email "Hospital A1: a reminder about your health questionnaire" and the matching text arrived, and the General notes read "**Day 2 reminder sent by text message and email.**" |
| **R-3** Discharge, undo and the status history (S20) | **Pass** | On `MTS58R13 E`: Admit, Discharge, then Undo with a reason. The history lists "Ready for admission → Admitted", "Admitted → **Discharged (undone)**" and "**Undone: Discharged → Admitted** … MT R13 R-3: discharged in error", each with who and when. |
| **R-4** Auto-archive with no PROMs (S22) | **Pass** | `MTS58R13 F` created on **no procedure** (no PROMs card at all), HQ sent, Admitted and discharged 08/12 → the single **Run as of 08/01/2027 08:00** archived it ("…, **5 episodes archived**, 4 missed"), with "**Auto-archive: 30 days after discharge**" in the status history. |
| **R-5** The file-shared message (S51) | **Pass** | A 193-byte PDF uploaded to `MTS58R13 E` as **Shared with the patient**: the row shows **SHARED WITH THE PATIENT** with Download / Stop sharing / Remove, and `/qa/messages` has one "**Hospital A1: a document has been shared with you**" email and one matching text, both at 11:12. |
| **R-6** Observations and assessments (S46, S47) | **Pass** | Heart rate **74 beats/min** saved on `MTS58R13 E` and shown with **Correct** / **Entered in error**; **PRISMA-7** added from the Add-assessment menu and pre-filled from the profile ("2 of 7 filled: answer the 5 items highlighted."). Nothing about PROMs appears in either card. |
| **T-02** (in passing) Undoing the discharge removes them | **Pass** | On `MTS58R13 E` and `B`: the **After discharge** rows and the **PROMS FOLLOW-UP** badge go, and the note counts only what was really removed. |
| **T-04 / VT-6** (in passing) One text, one email, and the patient is asked | **Pass** | **Run as of 15/12/2026 21:00** on `MTS58R13 A`: "…, **2 PROMs follow-ups asked for**", both **DUE**, neither says Not told, and `/qa/messages` holds exactly **one** text and **one** email for the pair. Neither names the procedure or the questionnaire, both link to `/signin`, both say how to stop. |
| **T-05** The worklist and the mark | **Pass** | **PROMs follow-up** tab present with the explanation "A PROMs follow-up questionnaire the patient has been asked for and hasn't answered.", count **2**, listing `MTS58R13 D Wlpat` and `MTS58R5 G Filepat`. Count and list still agree after a reload. |
| **T-10** (in passing) A Missed follow-up on the patient's home | **Pass** | `MTS58R13 C`: each follow-up listed with **NOT ANSWERED**, "**The time for answering this has passed.**", and no button. |
| **T-12** (in passing) Staff stop them, with a reason | **Pass** | On `MTS58R13 B`: **Stop them** with the Reason box **empty** → refused, "**Say why the follow-up questionnaires are being stopped.**"; with "the patient asked us to stop" → the open follow-up becomes **OPTED OUT** with "Opted out: the hospital stopped the follow-up questionnaires" and the banner "Follow-up questionnaires stopped by Cara Clinician on 8 Dec 2026: the patient asked us to stop." The **patient's** home then reads the neutral "These follow-up questionnaires have been stopped…" — never that they asked. |
| **T-13** (in passing) Another trust's | **Pass** | **Bea Author** (Trust B) on the Trust A episode URL: "**You don't have access to this hospital**" — no patient name, nothing about PROMs. |
| **T-19** Reload, deep links and the back button | **Pass** | Reloading an episode gives the same PROMs card; the same URL in a **second tab** opens the same episode with the same card; **PROMs follow-up** worklist → episode → browser **back** returns the list with the **PROMs follow-up tab still chosen** (`aria-selected`) and the URL still `?worklist=proms_followup`. |
| **T-20 / RT-4** PROMs switched off | **Pass** | With PROMs off for Trust A, `MTS58R13 D`'s episode page has **no PROMs card and no blue PROMs follow-up badge**; the only mention of PROMs left is the historical General notes line, which is right. Nothing crashed and no red error. |
| **RT-5** Stop offered only while something waits | **Pass** (in passing) | Present on `A`, `B`, `D` and `E` while a row was Not due or Due; **gone** on `C` (both Missed), on `B` once stopped, and on the patients' homes in those states. |
| **RT-7** The jobs page says what it did | **Pass** (in passing) | "Ran 453 jobs as of 15/12/2026, 21:00: 0 reminders sent, 0 marked "not responding", 0 episodes archived, **2 PROMs follow-ups asked for**." A run with no PROMs work reads as before, with no PROMs clause. |
| **VT-9** (in passing) The heading counts every questionnaire listed | **Pass** | After the patient sent one of the pair, the heading still read "1 week after your operation: **2 short questionnaires**" over the two rows (one SENT, one Start). |
| **VT-10** (in passing) The card says how the baseline is asked only when there is one | **Pass** | `MTS58R13 E` (Total hip, has baselines) shows "Before the operation, asked with the HQ as its last sections."; the Quick hip episodes, which have no baseline, show no such line. |
| **VT-14** (in passing) An answered follow-up doesn't say "open until" | **Pass** | `MTS58R13 B`'s submitted EQ-5D-5L shows "Asked 15 Dec 2026" only; the still-open Oxford Hip Score shows "Asked 12 Dec 2026, open until 14 Dec 2026". |
| **VT-17** (in passing) The questionnaires answered before the operation read as answered | **Pass** | `MTS58R13 E` at 390×844: "**Questions you answered before your operation**" over the two **SENT** baselines, and the coming line under its own **After your operation** heading below them. |
| **VT-3** (in passing) The patient's home shows nothing about follow-ups when it shouldn't | **Pass** | After the auto-archive run, `MTS58R13 B`'s episode is **archived**: their home at 390×844 shows **nothing** about follow-ups — no rows, no stopped line, and Files is gone too. |

**Not re-run this round** (all passed in an earlier round and none is touched by the round-12
changes): T-03, T-06, T-07, T-09, T-11, T-14, T-15, T-16, T-17, T-18, VT-1, VT-2, VT-4, VT-5,
VT-7, VT-8, VT-11, VT-12, VT-13, VT-15, VT-16, RT-1, RT-2, RT-3, RT-6. Pieces of several were
confirmed in passing, as the notes above say.

---

## Failures

None.

---

## Found while exploring

1. **The plan's job times assume the machine is in London.** `proms.SendHour` is 09:00 **at the
   hospital**, so on this IST (+5:30) machine the plan's "Run as of D + N days at **12:00**" is
   06:30 in London and opens nothing; even "10:00" is 04:30. Every run here used **21:00 local**
   (15:30 London). Worth one line in the plan's jobs-clock note, beside the existing one about the
   `datetime-local` field. **Plan, not code.**
2. **VT-22's setup races the local jobs timer.** The timer runs every 60 seconds as of **real**
   time, so the moment you discharge an episode dated 11 days ago its two follow-ups are marked
   "Missed: the window closed before the patient could be asked" — before you can "Run as of 4 days
   ago". My first attempt lost the race by about a minute. What works: get the episode to
   **Admitted**, fill in the discharge form (date 11 days ago) **and** the jobs form (4 days ago,
   21:00) without submitting either, then submit the discharge and click **Run jobs** straight
   after. That won on the second try. A test-harness problem, not a product fault (real time never
   runs backwards), but VT-22 should say so.
3. **The "Run as of" field can be set directly after all.** The extension's `form_input` sets the
   `datetime-local` value and React picks it up (the run reports the exact moment back). That is
   much easier than the plan's "Now + N days" buttons plus ArrowUp/ArrowDown, which only exist
   because *typing* into the field fails. Worth replacing the note.
4. **R-4's run archives everything else, as the plan warns.** The one run as of 08/01/2027
   archived five episodes, including this round's `MTS58R13 B`, `C` and `D`. That is correct, and
   it gave a free check of VT-3 step 3 (an archived episode's patient home says nothing about
   follow-ups). Keep R-4 last, as the plan's sequencing note already says.
5. **The auto-archive's two-run behaviour showed itself again.** In that same run `MTS58R13 A` —
   discharged 08/12, so 30 days was up — was **not** archived, because the archive pass runs before
   the PROMs pass and its Oxford Knee follow-up was still open when the archive looked. The
   database confirms it is still `discharged`. This is exactly what T-16's note describes; nothing
   to fix, but it is why "5 episodes archived" and not 6.
6. **One staff session for the whole browser.** Signing in as Bea Author in one tab replaced
   Cara's session everywhere, and the next action in the older tab failed with a red "**Hospital
   not found.**" rather than something like "You're signed in as someone else". Correct behaviour
   (one cookie), slightly cryptic wording. **Cosmetic**, and not S58's.
7. **A patient can't reach another patient's follow-up.** Signed in as `MTS58R13 E`, opening
   `MTS58R13 B`'s follow-up URL (`/home/episodes/<B's episode>/proms/<B's form>`) gives
   "**Episode not found.**" — no name, no instrument, nothing.
8. **`resize_window` is still a no-op** in the Chrome window the extension drives (reports 5, 6 and
   7 say the same), so the 390×844 checks were run in the repo's Playwright Chromium. Nothing to do
   with S58.

---

## Console and network errors

None. A full load of an episode page made 15 `/api/…` requests, **all 200**, and the console had
no errors or warnings with the filter `error|Error|warn|Warn`. (The episode, HQ, tasks and
information endpoints are each fetched twice on load — pre-existing, not new this session.)

---

## Hand checks for Rahul

None. Nothing was blocked.

---

## Where the GIFs were saved

`~/Downloads/`:

- `S58-T08-patient-answers-followup.gif` — the main happy path: the patient signs in from their
  follow-up text's `/signin` link, sees "1 week after your operation: 2 short questionnaires",
  answers EQ-5D-5L and sends it, and the card shows **SENT** (T-08).

No failure GIFs: nothing failed.
