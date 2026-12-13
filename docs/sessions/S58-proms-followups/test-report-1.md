# S58 test report 1 — PROMs follow-ups after discharge

**Summary: 24 passed, 2 failed, 0 blocked**

- **Environment:** `cf7e036` (54 uncommitted files: the S58 work), local `make dev`,
  http://localhost:3000, 6 December 2026, 15:00–17:20. Chrome via Claude in Chrome.
- **Round:** first test round (no retest).
- **Test data:** patients `MTS58 A…K` (`MTS58 A Alphapat` … `MTS58 K Lambdapat`), all made through the
  UI at Hospital A1 unless said otherwise; made-up details only.

---

## Results

| Case | Result | Note |
|---|---|---|
| T-01 Discharge schedules the follow-ups | **Fail (minor)** | Everything right except each row reads "180 days after discharge **(open for 0 days)**" — see F-2. The card also only shows the new rows after a page reload (F-3). |
| T-02 Undoing the discharge removes them | Pass | Admitted again, rows gone, badge gone, "2 PROMs follow-ups removed with the discharge". |
| T-03 A changed discharge date moves them | Pass | Due 28 May 2027 / open until 24 Jun 2027 — exactly 7 days earlier. (Setup note below.) |
| T-04 The due day: text, email, patient asked | Pass | 2 texts + 2 emails, `/signin` link, no procedure or instrument named, says how to stop; badges **Due**; both General notes lines exact. |
| T-05 The worklist and the mark | Pass | "PROMs follow-up" tab, count 2, list 2; same after a reload. |
| T-06 One reminder after 7 days, never a second | Pass | D+186 nothing; D+187 one reminder text + email each; D+195 nothing. Badges **Reminded**. |
| T-07 Missed when the window closes | Pass | D+207 nothing; D+208 both **Missed**, badge and worklist gone, nothing further at D+300. |
| T-08 The patient answers a follow-up | Pass* | Card heading "6 months after your operation: 2 short questionnaires", "Please answer by 1 Jul 2027", **Sent** after sending, staff see "Completed … by the patient" with the EQ-5D-5L result. *Phone width 390 px not checked — hand check. |
| T-09 A follow-up that isn't due can't be opened | Pass | Patient's home lists no follow-up questionnaires. |
| T-10 A Missed follow-up on the patient's home | Pass* | "Not answered" + "The time for answering this has passed." + no button. *Phone width — hand check. |
| T-11 The patient stops the follow-ups | Pass* | Confirmation wording as asked, **Keep them** cancels, **Opted out** on the staff card, "Follow-up questionnaires stopped by the patient on 6 Dec 2026", note by "Patient", no further messages. *Phone width — hand check. |
| T-12 Staff stop them, with a reason, and start them again | Pass | Both refusals exact; Opted out → open again keeping "Asked 4 Jun 2027"; no repeated due message, no early reminder. General notes only appear after a reload (F-3). |
| T-13 Another hospital's and another trust's | Pass | Val at A2: "Episode not found."; Val and Bea at A1: "You don't have access to this hospital". No name, no PROMs. |
| T-14 Archiving ends them; un-archiving doesn't bring them back | Pass | **Closed**/"the episode was archived", note "2 PROMs follow-ups closed…", still Closed after un-archive, no messages. |
| T-15 Closing the account ends them | Pass | **Closed**/"the patient closed their account" + the matching notes. |
| T-16 Auto-archive waits for the last follow-up | **Fail (major)** | Steps 1–2 right (still Discharged at +40). Step 3 is wrong: the run after the window closed **opened and reminded** the follow-ups and texted/emailed the patient instead of marking them Missed; step 4 therefore did not archive — see F-1. |
| T-17 A hospital that hasn't opted in asks for nothing | Pass | Only EQ-5D-5L scheduled; "Not used at Hospital A2, which hasn't opted in: Oxford Hip Score, …" names it; the patient's form offers EQ-5D-5L only. |
| T-18 "Not told": no mobile and no email | Pass | **Not told** badges, "… opened. The follow-up message wasn't sent. The patient has no mobile or email.", on the worklist, no message. |
| T-19 Reload, deep links and the back button | Pass | Reload, a new tab, patient back button, and the worklist tab is still chosen after back. |
| T-20 PROMs switched off | Pass | No PROMs card, no PROMs follow-up tab, no console errors. (The blue **PROMs follow-up** badge does stay — see "Found while exploring".) |
| R-1 The baseline, asked with the HQ (S57) | Pass | "A few more questions" holds EQ-5D-5L and the Oxford Hip Score; the dialog says "EQ-5D-5L and Oxford Hip Score are sent too."; one Send; the card shows both Completed with Profile 11111 / Index 1.000 / Health today 70 and Score 48 out of 48. |
| R-2 The HQ's own reminders (S16) | Pass | The day-2 reminder email arrived for `pat@example.test` on a jobs run. |
| R-3 Discharge, undo and the status history (S20) | Pass | Covered in T-01–T-03: dates come and go with the moves, every change listed with who/when/why. |
| R-4 Auto-archive with no PROMs (S22) | Pass | Episode on **no procedure**, discharged today, archived in the single run at +31 ("Auto-archive: 30 days after discharge"). |
| R-5 The file-shared message (S51) | Pass | Sharing a PDF sent one "Hospital A1 has shared a document…" text and email. |
| R-6 Observations and assessments (S46, S47) | Pass | Heart rate 72 saved; PRISMA-7 added and pre-filled from the profile; nothing about PROMs in either card. |

---

## Failures

### F-1 — Major — A follow-up first looked at after its window has closed is **opened and reminded**, and the patient is messaged (T-16)

**Steps**
1. As Cara, make an episode on Total hip replacement, fill the HQ in for the patient and send it,
   Admit today, Discharge today (episode "MTS58 G Etapat").
2. `/qa/jobs` → run the jobs as of **today + 40 days, 03:00** (before the due day). Still Discharged ✔
3. Run the jobs as of **today + 208 days, 03:00** (the window closes at local midnight on day 208).

**Expected** (test plan T-16 step 3): still Discharged, and both follow-ups now **Missed**.

**Actual**
- Both follow-ups are **Reminded**, reading
  "180 days after discharge … **Asked 2 Jul 2027, reminded 2 Jul 2027, open until 1 Jul 2027**" —
  asked a day *after* the window closed.
- Two texts and two emails went to the patient ("Hospital A1 would like to know how you are getting
  on. Please answer a few short questions…"), for questionnaires they can no longer answer.
- The episode stayed on the **PROMs follow-up** worklist, so T-16 step 4 (today + 208, 04:00) did
  **not** archive it. A later run (today + 211) marked both **Missed**, and the next 03:00 run
  archived the episode with "Auto-archive: 30 days after discharge".

**Where it looks wrong:** `internal/proms`'s `Decide` opens a follow-up that has never been opened
whenever `now >= due_at`, without first checking `now >= closes_at`. In real operation this happens
whenever the job doesn't run on the due day (a stopped runner, a long outage, an episode whose job
was re-made) — the patient is then messaged about a closed window, and the episode's archive waits.

**URL / user:** `/o/…/h/…/episodes/905d93ac-0cda-4431-9a7d-ae562ace43b6`, Cara Clinician.
No console or network errors.

### F-2 — Minor — Every After-discharge row says "(open for 0 days)" (T-01, and every later case)

**Steps:** discharge any episode with a PROMs plan and look at the PROMs card.

**Expected** (T-01): each row reads "180 days after discharge".
**Actual:** "180 days after discharge **(open for 0 days)**", directly above
"Due 4 Jun 2027, open until 1 Jul 2027" — which is a 28-day window. The two lines contradict each
other, and "0 days" is simply wrong.

`apps/web/src/features/episodes/PromsPanel.tsx:62` calls
`lineTimeWords({ at: f.at, days: f.days ?? undefined, window: undefined })`, and `lineTimeWords`
turns a missing window into `plural(0, "day")`.

GIF: `~/Downloads/S58-F2-open-for-0-days.gif`.

---

## Found while exploring

1. **Panels don't refresh after a change (minor).** After **Discharge** or **Undo**, the PROMs card
   still shows the old "After discharge: …" plan summary; the new rows only appear after a page
   reload. After **Stop these follow-up questionnaires** / **Start them again**, the PROMs card does
   update but the **General notes** don't — the two new automatic lines appear only after a reload.
   (The lines themselves are right: "Follow-up questionnaires stopped: the patient asked us to stop.
   2 PROMs follow-ups still waiting: now Opted out" and "Follow-up questionnaires started again: …".)
2. **The blue PROMs follow-up badge stays when PROMs are off.** With PROMs switched off for the whole
   of Trust A (T-20), the episode page has no PROMs card and the home has no PROMs follow-up tab, but
   the episode still shows the blue **PROMS FOLLOW-UP** badge beside its status.
3. **"Stop these follow-up questionnaires" is offered when there is nothing to stop** — on an episode
   whose follow-ups are all **Missed** or **Closed**, and on the patient's home before any follow-up
   has been asked for (T-09's episode).
4. **Two identical automatic notes.** The reminder and the close lines don't name the instrument, so
   the General notes show "The follow-up reminder was sent by text message and email." twice, and
   "PROMs follow-up closed: the patient closed their account" twice, while the *opened* lines do name
   it ("EQ-5D-5L (180 days after discharge) opened. …"). Hard to tell which is which.
5. **`/qa/jobs` doesn't show the PROMs counts.** `build-notes.md` says the run summary gained
   `promsDue`, `promsReminders`, `promsMissed` and `promsClosed` and that they "show on `/qa/jobs`".
   Go does return them (`internal/jobs/jobs.go`), but the page's summary line only ever says
   "N reminders sent, N marked 'not responding', N episodes archived" — a run that opened four
   follow-ups reported "0 reminders sent".
6. **Opening late sends one message, not two — correct.** A follow-up opened 7 days after its due day
   (episode "MTS58 C") got exactly one due text + email and no reminder, as answer 2 intends.
7. **A staff-filled HQ leaves the patient with no account.** When the HQ is filled in by staff, no
   patient account exists, so the follow-up message's "please sign in" route gives nothing —
   `/signin` says "If you use Preopsis with that mobile number, we've sent you a link" and no link is
   sent. The patient has to use their original invite link first. Not an S58 bug (and the neutral
   wording is right for privacy), but it's worth knowing for the plan.
8. **Permission wording differs.** T-13 expects "the episode wasn't found" for both; Val at Hospital
   A2 gets "Episode not found." but Val and Bea at Hospital A1 get "You don't have access to this
   hospital". Neither leaks anything.
9. No console errors anywhere (`error|Error|warn`), and no unexpected 4xx/5xx.

## Setup problems in the test plan (not product bugs)

- **The seed does not switch PROMs on.** The plan says "Hospital A1 has PROMs and all three
  instruments switched on", but after `make migrate seed` the trust's and hospitals' settings are
  empty and every PROMs plan line on a new episode is `notAllowed` — there is no PROMs card at all.
  I turned **PROMs, EQ-5D-5L, Oxford Hip Score and Oxford Knee Score** on for Trust A as Sam
  Superadmin before starting, and put the settings back as I found them at the end
  (PROMs on at the trust; Hospital A2's Oxford Hip Score back to "Follow trust").
  Either the seed should set them, or the plan's setup should say to turn them on first.
- **"Getting an episode to Discharged" skips the HQ.** The status dropdown isn't offered until the HQ
  review is complete ("The status can be changed by hand once the HQ review is complete"), so the
  plan's "Move its status forward with the Episode status dropdown" can't be done on a new episode.
  What works: **Fill in for the patient** → answer "About you" and "Your health" → **Send the
  answers**; the Low-risk rule then auto-triages straight to **Ready for admission**, and only
  **Admitted** and **Discharged** are left to pick.
- **T-03 needs an earlier admission date.** Discharging 7 days before T-01's date is refused with
  "The discharge date can't be before the admission date (2026-12-06)." The setup should admit with a
  date at least 7 days back (I used admission 20/11, discharge 29/11).

## Hand checks for Rahul

- **Phone size 390×844 (T-08 step 2, T-10, T-11).** Chrome won't make a window narrower than about
  500 px, so `resize_window` to 390 never took effect. I checked those cases' content at 800 px wide
  and at full width — everything fitted, nothing was cut off and there was no sideways scrolling —
  but the 390 px layout itself still needs a hand check.

## GIFs

Saved to `~/Downloads/`:

- `S58-T01.gif` — the main happy path: discharging an episode and the follow-ups being scheduled.
- `S58-T11-patient-stop.gif` — the patient stopping their follow-up questionnaires (Keep them, then
  Stop them, then the reload).
- `S58-F2-open-for-0-days.gif` — F-2, the "(open for 0 days)" rows.

F-1 has no GIF: it only shows after a long run of jobs-clock steps on a fresh episode, and by the
time it was found the episode had moved on. The steps above reproduce it in about five minutes.
