# S59 test report 2 — PROMs results, the review task and the report (re-test)

**Summary: 23 passed, 0 failed, 0 blocked**

- **Environment:** `8492228` with the S59 work uncommitted (64 changed/untracked files), local
  `make dev` restarted by the conductor, http://localhost:3000, 13 December 2026, 12:48–13:26 (IST).
  Chrome via Claude in Chrome. Automatic mode: Rahul wasn't watching.
- **Round:** second round, a **re-test** after the builder fixed test report 1's F-1 and F-2 and took
  two of its exploration notes.
- **Test data:** test report 1's fourteen `MTS59 …` patients were still in the database and were
  reused, plus one new patient made through the UI this round, **`MTS59R2 A Retestpat`** (Hospital
  A1, Total hip replacement, made-up details only).
- **How the browser was driven:** the real UI in a real Chrome tab throughout. Where a form has many
  SurveyJS radio groups (the HQ's "Your health", the Oxford Hip Score's twelve questions, the
  EQ-5D-5L) I clicked the page's own radio inputs from a short script in the page, the way Playwright
  clicks them, rather than one screenshot-guided click at a time; every assertion is read back from
  the rendered page. The terminal was used to read the two downloaded files (the CSV and the PDF),
  to render the PDF to an image, and three times to look up an episode id or a patient name in the
  database so I could open the right episode (never to create or change data).

### The environment had been reset before this round

When I started, **PROMs were off for Trust A** (`/api/me` answered `promsOn: false`, and the console
showed PROMs, EQ-5D-5L, Oxford Hip and Oxford Knee all **Off**), the trust's PROMs thresholds were
back at Preopsis's defaults, and **Total hip replacement's PROMs plan was back at 180 days** — all
of which test report 1 left switched on / at 7 days. The fourteen `MTS59 …` patients and their
episodes were untouched. This is consistent with `make seed` having run again between the rounds
(the plan's own setup says "`make seed` leaves every trust and hospital with no settings of their
own"), **not** with anything in the product. I redid **Setup step 1** (PROMs + the three instruments
on for Trust A) and left Setup step 2 alone, because every case below either reuses report 1's
7-day episodes or doesn't need a follow-up. **Total hip replacement's plan is therefore left at the
seeded 180 days**, so the next tester must do Setup step 2 again before making episodes.

---

## Results

| Case | Result | Note |
|---|---|---|
| T-01 The results table: a baseline on its own | Pass | Checked twice: report 1's `MTS59 A Alphapat`, and a **new episode made this round** (`MTS59R2 A Retestpat`) — one row per instrument, "before the operation", **48 out of 48** / **Index 1.000**, Change **—**, both "A fall of … asks the Nurse team to review it." lines, no badge, no task. |
| T-02 A follow-up better than baseline | Pass | `MTS59 B Betapat`: 0 out of 48 → 48 out of 48, "**48 better than baseline**", no badge, no task. |
| T-03 Much worse adds one task, with its note | Pass | `MTS59 C Gammapat`: 40 out of 48, "8 worse than baseline" + red **MUCH WORSE**; one open task "Review PROMs: Oxford Hip Score fell by 8 since baseline" / **NURSE** / "Added automatically from the PROMs results on 13/12/2026, 12:00"; the General notes line word for word; **/qa/messages holds nothing after the 11:57 follow-up messages**, so no message went for the results; no flag. |
| T-04 A fall just inside the threshold | Pass | `MTS59 D Deltapat` with the threshold back at Preopsis's 8: 44 out of 48, "4 worse than baseline", **no** badge, no task. |
| T-05 A follow-up with no baseline | Pass | `MTS59 E Epsilonpat`: one row, "7 days after discharge", 0 out of 48, Change "**No baseline**", no badge, no task, and no EQ-5D-5L table at all. |
| T-06 An unanswered follow-up isn't in Results | Pass | On Gammapat the EQ-5D-5L table holds only the baseline row, while its own row reads **DUE**, "Asked 20 Dec 2026, open until 16 Jan 2027". |
| T-07 The trust's own threshold | Pass | Boxes show 0.07 / 8 / 7 with their explanatory lines; with the Oxford Hip Score set to **4**, Deltapat's 4-point fall became "4 worse than baseline" + **MUCH WORSE** and the line read "A fall of **4** or more…"; **49**, **0**, **8.5** and **eight** each refused with the exact wording ("Oxford Hip Score: enter a number from 1 to 48." / "…, as a whole number.") and **nothing saved** (8 / 7 / 0.07 after a reload); Cara has **no Settings link** and the page answers "Only the trust's admins can change its settings". Put back to Preopsis's default afterwards. |
| T-08 The hospital's review team | Pass | `MTS59 G Etapat`'s task is still **ANAESTHETIST** — the team is taken at send time and kept, while the line under the table now follows the restored trust setting (Nurse). |
| **T-09 Two admins with Settings open at once** | **Pass — F-1 fixed** | Tab 2's stale save is refused with "Someone else changed the PROMs thresholds. Reload to see them, then make your change again." **and a Reload button beside that sentence**. Pressing Reload brings the page back with the Oxford Knee Score at **5** (tab 1's change kept) and the Oxford Hip Score back at **8** (tab 2's own change gone), with the alert cleared. GIF: `~/Downloads/S59-T09-reload-button.gif`. |
| T-10 The report: the counts and the averages | Pass | With 10 Dec → 10 Dec (report 1's five episodes): Hospital A1 · Oxford Hip Score · 7 days = **5, 5, 4, 0, 0, 0, 80.0%, 4, 48.0, 42.0, −6.0 (worse)**, and the EQ-5D-5L row 5/5/0 … 0.0% with — — —. **Default range checked too**: the Hospital A1 7-day Oxford row reads `11, 11, 10, 0, 0, 0, 90.9%, 9, 42.7, 42.7, 0.0 (no change)`, which matches report 1's by-hand arithmetic exactly (its EQ-5D-5L row now shows Opted out 1, which is Deltapat, left opted out by report 1's R-01). |
| T-11 Fewer than five patients | Pass | Both Hospital A2 rows show "**fewer than 5**" in all eleven number columns; only hospital, questionnaire and time point are named; Hospital A1's rows unchanged. |
| **T-12 The CSV says the same as the page** | **Pass — F-2 fixed** | `proms-report-2026-12-13-072547.csv`: headers start **Procedure, Discharged from, Discharged to, Hospital, Questionnaire, Days after discharge** and end **Average change**; Hospital A1's Oxford Hip row is `5,5,4,0,0,0,80.0,4,48.0,42.0,**-6.0**` — **a plain number, no leading apostrophe**, and every number column of both unsuppressed rows parses as a number; Hospital A2's rows say "fewer than 5" throughout; no patient name, date of birth, hospital number, NHS number or episode id anywhere in the file. |
| **T-13 Who may open the report** | **Pass — the up-front refusal is fixed** | Val has **no PROMs link**; her hand-typed `…/h/<A2>/proms/report` shows only "**Only super clinicians and admins of the whole trust can see its PROMs.**" with **no procedure menu, no date boxes and no Show button** (0 inputs, 0 buttons in `main`). Alex sees T-10's numbers. Bea's Trust B report is empty ("No follow-up questionnaires for Total hip replacement with a discharge date from 10 December 2026 to 10 December 2026.") and her procedure menu holds only Trust B's two procedures. *Step 4 again needed PROMs switched on for Trust B; put back **off** afterwards.* |
| T-14 The report's dates | Pass | "The “from” date must be on or before the “to” date." / "Give the discharge dates as from and to, for example 2026-01-01." / "Choose a range of 5 years or less." / a day three years ago gives the empty-report message, not an error; **Show the report** is greyed out until a procedure is chosen and **Export CSV** until a report has been shown. |
| **T-15 A document with the PROMs block** | **Pass — the sample rows are fixed** | The template editor's **live preview** now shows "Oxford Hip Score, before the operation — Score 20 out of 48", "Oxford Hip Score, 180 days after discharge — Score 38 out of 48 · 18 better than baseline", "EQ-5D-5L, before the operation — **Index 0.512**" and "EQ-5D-5L, 180 days after discharge — Index 0.692 · 0.180 better than baseline" — **no "Health today"**, which is the shape a real row has. PROMs is still the last entry in "Add a block" with the right description. The real document on T-03's episode holds the three expected rows; **Download PDF** gives a PDF whose rendered page carries the patient line at the top, the three PROMs rows and "PROMs letter · Generated 13/12/2026, 13:01 by Cara Clinician  Page 1 of 1" at the bottom; **Print** and **Download PDF** each wrote an Audit row "**Printed or downloaded “PROMs letter”**". |
| T-16 A document where PROMs are off | Pass | With PROMs **Off** for Hospital A1: the document's PROMs section says "**PROMs aren't turned on at this hospital.**", the rest is unchanged, and the episode page has **no PROMs card and no Results table**. Put back to **Follow trust (On)** afterwards. |
| T-17 Reload, deep links and the back button | Pass | A fresh load of the report page has no table and no fetch of the report (only `/api/config`, `/api/me` and the procedure list); after showing a report a reload comes back empty with the menu and dates ready; **Back** from the report goes to the **PROMs** page; the episode's PROMs card and Results table survive a reload and Back leaves without an error. |
| R-01 The follow-ups still work (S58) | Pass | **DUE** / **COMPLETED** with their windows and "Asked 20 Dec 2026, open until 16 Jan 2027"; /qa/messages holds one text **and** one email per episode per time point; **Stop these follow-up questionnaires** with a reason → **OPTED OUT**, "Follow-up questionnaires stopped by Cara Clinician on 13 Dec 2026: …", and **Start the follow-up questionnaires again** (also with a reason) puts it back to **DUE**. |
| R-02 The baseline with the HQ (S57) | Pass* | On the new episode the baselines are still the HQ's last optional sections under "A few more questions" ("Optional: the HQ can be sent without them. Each one started is sent with it."), each marked **OPTIONAL**, and the Send dialog says "**EQ-5D-5L and Oxford Hip Score are sent too.**" *The pre-filled "Please check" card still can't be produced: the seeded Demo pre-op HQ asks nothing that matches the instruments, so nothing is ever pre-filled. Same as report 1; no sign of a fault.* |
| R-03 The PROMs page and a preview (S56) | Pass | Each instrument still shows its owner, its licence and the per-hospital opt-in table; **PROMs report** sits beside the heading; **Preview** fills the Oxford Hip Score in and shows **Score 48 out of 48** with its citation, and an untouched one reads "Score: Incomplete" listing the unanswered questions. |
| R-04 Tasks and the POA Summary | Pass | A hand-made task reads "Added by Cara Clinician on 13/12/2026, 13:13"; a rule's task on an older episode still reads "**Added by rule: High risk on 04/12/2026, 20:42**"; the POA Summary's **Print** opens **Full POA**, which has **no PROMs section** (the only "PROMs" words in it come from the General notes and the Tasks block, which is right). |
| **R-05 The patient's home (phone size)** | **Pass — no longer blocked** | Claude in Chrome still can't resize its window (`resize_window` reports success; `window.innerWidth` stays 1512 for 390×844 **and** for 1000×800, so the window is maximised), so I opened the patient's home in the repo's own Playwright (`e2e/.venv`) at a real **390×844** viewport, signing in through `/signin` → the captured link → date of birth, exactly as a patient would. The home lists the episode, "1 week after your operation: 2 short questionnaires" (EQ-5D-5L with **Start** and "Please answer by 16 Jan 2027", Oxford Hip Score **SENT**), "Questions you answered before your operation", **Information** and **Files**, and says **nothing** about scores, changes or tasks. `scrollWidth === clientWidth === 390`, so there is **no sideways scrolling**, and nothing is cut off (full-page screenshot: `scratchpad/patient-home-390.png`). |

---

## Failures

**None.** Test report 1's two failures are fixed and its blocked case now passes.

## Found while exploring

- **Keyboard:** on the report page, Tab reaches **Show the report** (the two date boxes take several
  Tabs because each has day/month/year segments, which is the browser's own behaviour) and **Enter**
  shows the report.
- **The Add task form's Team menu is a plain `<select>`**, so it needs a real selection before
  **Add task** will go through; pressing Add task without one answers "Choose the team." That is
  right, just worth knowing when driving it.
- **A `<select>` is also what the report page's Procedure field is not** — it is a searchable
  combobox, and typing "Total hip" narrows a list of ~100 procedures to one. Useful, no fault.
- **The audit trail of this round itself** reads cleanly: "Opened an episode", "Opened an episode's
  PROMs", "Printed or downloaded “PROMs letter”", "Viewed the audit log", each with the patient and
  the hospital.
- Nothing new was found that looks like a fault.

## Hand checks for Rahul

**None.** The phone-size check that was blocked in report 1 was done here with the repo's Playwright
at 390×844; the PDF download, the PDF's contents, the CSV download and the audit rows for Print were
all checked here. (**Print** opens the PDF in a new browser tab, which Chrome places outside the
extension's tab group, so I confirmed it by its audit row and by the identical PDF from Download
PDF rather than by looking at the opened tab.)

## Console and network errors

None. On an episode page with the Results table there are no console errors or warnings (only
Vite's connect messages and React's DevTools notice), and all twenty `/api/…` requests answer
**200**. In dev the episode's GET, `hq`, `tasks` and `information` are each fetched twice — React
StrictMode, not a fault.

## Where the evidence was saved

- `~/Downloads/S59-r2-happy-path-results-table.gif` — the main happy path: T-03's episode with the
  review task and the Results table showing **MUCH WORSE**, then T-01's baseline-only table.
- `~/Downloads/S59-T09-reload-button.gif` — T-09's stale save, the refusal and the new **Reload**
  button.
- `~/Downloads/proms-report-2026-12-13-072547.csv` — T-12's export (the fixed `-6.0`).
- `~/Downloads/PROMs letter - MTS59 C Gammapat - 2026-12-13.pdf` — T-15's PDF.
- `<scratchpad>/patient-home-390.png` — R-05's patient home at 390×844.
- `~/Downloads/S59-r1-PROMs-letter.pdf` is report 1's PDF, renamed so this round's download kept its
  own name.

## What was put back

- **PROMs, EQ-5D-5L, Oxford Hip Score and Oxford Knee Score switched on for Trust A** (Setup step 1,
  redone because the environment had been reset) and **left on**.
- Oxford Hip Score / Oxford Knee Score thresholds → **Use Preopsis's default** (8 / 7 / 0.07).
- **PROMs at Hospital A1** → **Follow trust (On)** after T-16.
- **PROMs for Trust B** → **Off** (switched on only for T-13 step 4).
- `MTS59 C Gammapat`'s EQ-5D-5L follow-up was stopped and started again for R-01 and is back at
  **Due**; `MTS59 D Deltapat`'s follow-ups stay **Opted out**, as report 1 left them.
- **Not put back:** Total hip replacement's PROMs plan is at the seeded **180 days** (see the note
  above), and the new episode `MTS59R2 A Retestpat` is left at **Ready for admission** with one open
  hand-made task, "MT S59 r2 hand-made task".
