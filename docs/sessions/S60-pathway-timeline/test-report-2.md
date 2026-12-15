# S60 test report 2 (re-test): the care-pathway timeline

**Summary: 17 passed, 0 failed, 0 blocked**

| | |
| --- | --- |
| Tester | manual-test (automatic mode, re-test of report 1) |
| When | 15 December 2026, 18:25–19:30 (machine time; India, London is 5½ h behind) |
| Commit | `b011401` (`git status`: not clean — the S60 working tree the conductor is testing) |
| App | http://localhost:3000 (web) + :8080 (API), `make dev`, Chrome. T-11 at phone size with the repo's own Playwright (`e2e/.venv`) — see **Hand checks**. |
| Setup | The database had been freshly seeded (hip pathway back to 4 steps, the knee procedure back on its own pathway, no trust settings), so setup step 1 was done again: PROMs, EQ-5D-5L, Oxford Hip Score and Oxford Knee Score switched **on for Trust A** as Sam Superadmin. |

**All twelve findings of report 1 (F1–F12) were re-checked. Every one is fixed or confirmed
not-a-fault; nothing regressed.**

**Test data made for this round** (Trust A / Hospital A1):

- patients `MTS60R2 Alpha Hipson1835`, `MTS60R2 Bravo Hipson1845`, `MTS60R2 Charlie Hipson1850`,
  `MTS60R2 Delta Kneeson1905`, `MTS60R2 Echo Nopath1930`, `MTS60R2 Foxtrot Quickpat1935`;
- pathways `MT S60R2 1915 Checks` (left pointing at the procedure below), `MT S60R2 1945 Double`,
  `MT S60R2 1940 Emoji 🚑 …` (retired); procedure `MT S60R2 1925 No pathway`.
- As the plan directs, the seeded pathway **Total hip replacement** now has **7 steps** and its task
  reads **Ring the patient twice** (T-01 and T-08 asked for both). **T-08 step 7 was done**: the
  procedure *Total knee replacement* points at the *Total knee replacement* pathway again, so the
  e2e journeys are not left broken.

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 Pathway reads back, a step of each kind added | **Pass** | 7 steps, saved and re-read in date order. **F1 fixed**: typing `-14` over the selected `-7` gives `-14` / "14 days before the operation", and `days: -14` is what is saved. |
| T-02 A new episode lists the steps with their dates | **Pass** | 21 Dec 2026 / shown from 28 Dec 2026 / Waits for discharge, exactly as predicted. **F9 fixed**: a with-the-HQ step no longer reads "— Waits". |
| T-03 A questionnaire before the operation opens on its day | **Pass** | Not due → Due on 21 Dec; one text, one email. **F2 fixed** (no "since your operation"), **F3 fixed** ("Stop these questionnaires" is on the patient's home and stops it). |
| T-04 Information appears on its day, quietly | **Pass** | Not listed before its day; listed once the date moved; message count unchanged (6 before and after). |
| T-05 Moving / clearing the operation date | **Pass** | Steps move, clearing makes them wait and takes the video away, and **F8 is fixed**: the already-asked questionnaire keeps 21 Dec 2026 on the Pathway line as well as on its card. |
| T-06 Discharge: the task appears once | **Pass** | **F4 fixed**: the note is exactly "2 PROMs follow-ups scheduled: 180 days after discharge". **F5 fixed**: the Missed pre-operative questionnaire stayed Missed and its note appears once. One task, on its day; a second run made none. The episode is not in the PROMs follow-up worklist. |
| T-07 The patient's opt-out stops the questionnaires only | **Pass** | Questionnaires Opted out; the task and the video stayed; resume with a reason brought the open ones back. |
| T-08 A pathway is the trust's library | **Pass** | Shared; a change reaches new episodes only; retire keeps it on both procedures but out of the menu; Bring back restores it. |
| T-09 Refused paths | **Pass** | 1–6 all pass. **F6 fixed** (the stale message now says "This care pathway was changed somewhere else since you opened it."); **F10 fixed** (step numbers follow the cards on the screen). |
| T-10 An older episode keeps its PROMs steps | **Pass** | `MTS59R2 A Retestpat` (13 Dec, before the build) still lists its two baselines and its two 180-day steps. |
| T-11 Phone size (390×844) | **Pass** | Home, Information and an open questionnaire all read at 390×844 with `scrollWidth == clientWidth == 390`; the questionnaire was started and sent. Done with Playwright, not Chrome — see **Hand checks**. |
| R-01 A procedure with no pathway | **Pass** | Saves; its episode has no Pathway card at all. |
| R-02 Information added and removed by hand | **Pass** | The hand-added item has no "Shown from" and the patient sees it at once; the step's item stays removed after a date change. **F11 fixed**: the Pathway card drops the step without a reload. |
| R-03 The baseline with the HQ | **Pass** | "EQ-5D-5L and Oxford Hip Score are sent too." on Send; both baselines submitted. |
| R-04 The follow-ups after discharge | **Pass** | A 1-day-after-discharge step: the job opened it on its day and sent **one** text and **one** email; `told_at` set, so the panel does not say "Not told". |
| R-05 The Results table | **Pass** | `MTS59 G Etapat`: Oxford Hip 48 → 40, "8 worse than baseline", red **Much worse**. |
| R-06 A task by hand | **Pass** | **F12 is not a fault**: the Team menu is a real `<select>` with Nurse / Anaesthetist / Admin. A task was added for the Anaesthetist team, the **Open tasks** worklist counted the episode, and Complete cleared it. |

---

## Failures

None.

## The twelve findings of report 1, re-checked

| Finding | Verdict |
| --- | --- |
| **F1** Days box saved 0 when a negative was typed over a selection | **Fixed.** `-14`, `-20` and `-7` typed over the selection all read back correctly and `-14` is what the database holds. |
| **F2** "since your operation" in a pre-operative questionnaire's message | **Fixed.** Email: *"Hospital A1 would like to know how you are getting on. Please sign in and answer a few short questions"*; the text says the same. Neither names a point in the care. |
| **F3** The message pointed at a button the patient did not have | **Fixed.** Both messages say to choose **Stop these questionnaires**, and that button is on the patient's home for a pre-operative questionnaire they have been asked for. Pressing it (in-page confirm, no browser dialog) set the card to **Stopped**. |
| **F4** The discharge's General note miscounted and said something was removed | **Fixed.** "2 PROMs follow-ups scheduled: 180 days after discharge" — nothing else about questionnaires. |
| **F5** A discharge revived an already-Missed questionnaire; the note was written twice | **Fixed.** After the discharge the 14-days-before questionnaire is still **Missed**, and `episode_events` holds exactly one missed line. |
| **F6** The stale-save message talked about an episode | **Fixed.** "This care pathway was changed somewhere else since you opened it. Reload to see the latest version." |
| **F7** General notes / `/qa/jobs` called a pre-operative questionnaire a "PROMs follow-up" | **Fixed for the lines it named.** "Questionnaire scheduled: 14 days before the operation", "Questionnaire removed with the change of dates.", and `/qa/jobs` reports "1 questionnaire asked for". Two other lines still say "follow-up" — see **Found while exploring** 2. |
| **F8** Two different dates for the same questionnaire on one screen | **Fixed.** With the operation date moved, both the Pathway line and the form card read "21 Dec 2026". |
| **F9** A with-the-HQ step read "— Waits" | **Fixed.** The two baseline steps now carry no trailing state. |
| **F10** The validation message's step number did not match the cards | **Fixed.** With a task card first and a questionnaire second: "Pathway, step 1: enter what the task says.", "Pathway, step 2: the days must be from 730 before to 730 after.", "Pathway, step 2: the window must be from 1 to 90 days.", "Pathway, step 3: the same as step 2." Nothing was saved while a message showed. |
| **F11** A removed information item stayed on the Pathway card until a reload | **Fixed.** The card drops the step at once. |
| **F12** "The Team menu is empty" (blocked R-06) | **Not a fault, confirmed.** The menu is a native `<select>`; `read_page` lists its three options and `form_input` chose Anaesthetist. R-06 ran and passed. |

---

## Found while exploring

1. **Cosmetic — "1 days after discharge" in the General notes.** A step at 1 day after discharge
   writes *"PROMs follow-up scheduled: **1 days** after discharge"*, while the Pathway card and the
   form card next to it both say *"1 day after discharge"*. (`MTS60R2 Foxtrot`, 15/12/2026 19:23.)
   Only the plural is wrong; every other count reads correctly.
2. **Cosmetic — the questionnaire panel still calls a pre-operative questionnaire a "follow-up"**
   (the same family as F7, which was fixed for the scheduling notes). On `MTS60R2 Alpha`, whose only
   dated questionnaire is **14 days before the operation**, the card read *"Opted out: the patient
   stopped the **follow-up** questionnaires"* with *"**Follow-up questionnaires** stopped by the
   patient on 15 Dec 2026."* beneath it, and the General notes say *"The **follow-up message** for
   EQ-5D-5L (14 days before the operation) was sent by text message and email."* The out-of-scope
   list excuses the General notes' "Follow-up questionnaires stopped / started again" wording only,
   so the panel's own words and the "follow-up message" line are reported here.
3. **Cosmetic — the patient's home repeats itself after stopping.** The card shows **STOPPED** with
   *"These questionnaires have been stopped."* as the status line and then *"These questionnaires
   have been stopped. If you change your mind, please contact the hospital."* immediately below.
4. **The procedure form's Care pathway menu can't be searched by typing** (nor can a step's
   Questionnaire menu), while the step's **Video or leaflet** menu and the episode form's
   **Procedure** menu both filter as you type. With ~35 pathways in this database (mostly e2e
   leftovers) the list has to be scrolled. Not in the plan; a usability note only.
5. **Check-ins left over from earlier manual rounds are offered** in a questionnaire step's menu
   (`make seed` doesn't remove them), so T-01's "there are none published yet" no longer holds. The
   menu itself behaves as the brief describes.
6. **Odd inputs behave.** A pathway name of leading spaces + emoji + 128 characters saved with the
   spaces trimmed and the emoji kept; a whitespace-only name is refused; **double-clicking "Add
   pathway" made one pathway, not two**; the browser Back button returns to the worklist unharmed;
   two tabs are handled by the stale check (T-09 case 5).
7. **Cross-checks that still hold.** `MTS60R2 Foxtrot` appears in the **PROMs follow-up** worklist
   once its follow-up has been asked for, and `MTS60R2 Charlie` (follow-ups 180 days away, nobody
   asked) does not. Auto-triage by the rule "Low risk" worked on three episodes.

## Console and network

No console errors or warnings at any point. Every `/api/…` request on the pathways page and the
episode page came back **200**; no 4xx or 5xx that a case did not ask for. (The episode page fetches
`/episodes/{id}`, `/hq`, `/tasks` and `/information` twice each on load — React's development
double-render, not a fault.)

## Hand checks for Rahul

1. **T-11 in Chrome.** `resize_window` still reports success while the Chrome window and its viewport
   stay at 1512×805, so the phone-size cases were run with the repo's own Playwright
   (`e2e/.venv`, Chromium, 390×844, mobile context) instead. All three cases passed there — the home
   card, Information with the video, and starting and sending an open questionnaire, each with
   `document.documentElement.scrollWidth == clientWidth == 390`. If Rahul wants it seen in Chrome
   itself, that is the one thing this round could not do.

## GIFs and screenshots

- `~/Downloads/S60-R2-happy-path-pathway.gif` — the Pathway card on a discharged episode
  (`MTS60R2 Foxtrot`), with the questionnaire and task steps on their dates.
  (A longer T-01 recording was exported but Chrome did not write the 7 MB file to `~/Downloads`;
  the short one above was re-recorded in its place.)
- Phone-size screenshots (390×844) from the Playwright run, for T-11 and R-02:
  `/private/tmp/claude-501/-Users-rahul-poised/536d4119-16b9-4fd8-b2b8-a4d0f089f078/scratchpad/`
  — `alpha-home.png`, `alpha-q1.png`, `charlie-info.png`, `bravo-home.png`.
