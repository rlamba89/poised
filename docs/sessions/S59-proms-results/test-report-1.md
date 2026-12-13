# S59 test report 1 — PROMs results, the review task and the report

**Summary: 19 passed, 2 failed, 1 blocked**

- **Environment:** `8492228` with the S59 work uncommitted (62 changed/untracked files), local
  `make dev` restarted by the conductor, http://localhost:3000, 13 December 2026, 11:33–12:40 (IST).
  Chrome via Claude in Chrome. Automatic mode: Rahul wasn't watching.
- **Round:** first test round (no retest).
- **Test data:** patients `MTS59 A Alphapat` … `MTS59 N Xipat`, all made through the UI, made-up
  details only. 12 at Hospital A1 (Cara Clinician), 2 at Hospital A2 (Val Clinician), all on
  **Total hip replacement**. One new document template, `PROMs letter`.
- **Setup done as the plan says:** PROMs + EQ-5D-5L + Oxford Hip/Knee switched **on for Trust A** in
  the console (Sam Superadmin); Total hip replacement's two "180 days after discharge" lines changed
  to **7 days** before any episode was made (an episode's card then read "7 days after discharge
  (open for 28 days)", so the copy is right).
- **How the browser was driven:** the real UI in a real Chrome tab throughout — forms filled and
  buttons pressed in the page, as Playwright does. No API call, database query or terminal command
  was used to create or change data; the terminal was used only to read the two downloaded files
  (the CSV and the PDF) and the two GIFs.

### One deliberate change to the plan's data layout

The plan's T-10 expects the Hospital A1 group to hold exactly **5 patients** with the report's
default date range (the last year). The report groups **per hospital, questionnaire and time point**,
so every episode T-02 … T-08 needs (6 more at Hospital A1, all on Total hip replacement, all with a
7-day follow-up) falls in the **same group**. To get T-10's stated numbers I therefore discharged
T-10's five and T-11's two on **10 December 2026** and the earlier cases' episodes on **13 December
2026**, then ran T-10/T-11 with the dates set to **10 Dec → 10 Dec**. With that range the row is
exactly the plan's. I also checked the default range by hand (see T-10 below) and the arithmetic is
right there too. **This is a test-plan wrinkle, not a product fault** — worth a line in the plan so
the next tester doesn't chase it.

---

## Results

| Case | Result | Note |
|---|---|---|
| T-01 The results table: a baseline on its own | Pass | One row per instrument, "before the operation", **48 out of 48** / **Index 1.000**, Change **—**; the two "A fall of … asks the Nurse team to review it." lines; no badge, no task, no results note. |
| T-02 A follow-up better than baseline | Pass | 0 out of 48 → 48 out of 48, "**48 better than baseline**", no badge, no task, no General notes line about the results. |
| T-03 Much worse adds one task, with its note | Pass | 40 out of 48, "8 worse than baseline" + red **MUCH WORSE**; one open task "Review PROMs: Oxford Hip Score fell by 8 since baseline" / **NURSE** / "Added automatically from the PROMs results on 13/12/2026, 12:00"; the Automatic General notes line word for word; **no new message** (nothing in /qa/messages after the 11:57 follow-up messages) and **no flag**; on the **Open tasks** worklist. |
| T-04 A fall just inside the threshold | Pass | 44 out of 48, "4 worse than baseline", no badge, no task, no results note. |
| T-05 A follow-up with no baseline | Pass | One row, "7 days after discharge", 0 out of 48, Change "**No baseline**", no badge, no task. The Send dialog for the HQ without baselines correctly said nothing about PROMs. |
| T-06 An unanswered follow-up isn't in Results | Pass | On T-03's episode the EQ-5D-5L table holds only the baseline row; the EQ-5D-5L follow-up row still reads **DUE** with "Asked 20 Dec 2026, open until 16 Jan 2027". |
| T-07 The trust's own threshold | **Fail — see F-2 for the CSV only**; this case itself **Pass** | Boxes showed 0.07 / 8 / 7 with their explanatory lines; Hip set to 4 → "4 worse than baseline" + **MUCH WORSE**, task "…fell by 4 since baseline", line reads "A fall of **4** or more…"; 49, 0, 8.5 and "eight" each refused with the exact wording, nothing saved (still 4 after a reload); Cara has **no Settings link** and the page shows "Only the trust's admins can change its settings". |
| T-08 The hospital's review team | Pass | Task **ANAESTHETIST**, note "…for the Anaesthetist team…", the line under the table says "asks the Anaesthetist team to review it", and the episode is on the **Anaesthetic review needed** worklist. Put back afterwards. |
| T-09 Two admins with Settings open at once | **Fail (minor)** | The refusal wording is exactly right, but there is **no Reload button** — see F-1. The rest is right: Oxford Knee still reads 5 after reloading tab 2, so the stale copy did not put it back. |
| T-10 The report: the counts and the averages | Pass | With 10 Dec → 10 Dec: Hospital A1 · Oxford Hip Score · 7 days = **5, 5, 4, 0, 0, 0, 80.0%, 4, 48.0, 42.0, −6.0 (worse)** — the plan's row exactly; the EQ-5D-5L row is 5/5/0 … 0.0% with — — —. |
| T-11 Fewer than five patients | Pass | Both Hospital A2 rows show "**fewer than 5**" in all eleven number columns; only hospital, questionnaire and time point are named; Hospital A1's rows unchanged. |
| T-12 The CSV says the same as the page | **Fail (minor)** | Name, headers, suppression and "no patient anywhere" all right, but **Average change is written `'-6.0`** (a leading apostrophe) — see F-2. |
| T-13 Who may open the report | Pass | Val has no PROMs link and her hand-typed report URL answers "Only super clinicians and admins of the whole trust can see its PROMs." with no numbers; Alex sees T-10's numbers; Bea's Trust B report is empty ("No follow-up questionnaires for Total hip replacement with a discharge date from …") with nothing of Trust A's. *Step 4 needed PROMs switched on for Trust B first (see the note below); put back off afterwards.* |
| T-14 The report's dates | Pass | All four messages word for word; **Show the report** greyed out until a procedure is chosen and **Export CSV** until a report has been shown. |
| T-15 A document with the PROMs block | Pass | **PROMs** is the last block in the list with the right description; the live preview shows made-up rows; the document shows "EQ-5D-5L, before the operation — Index 1.000", "Oxford Hip Score, before the operation — Score 48 out of 48" and "Oxford Hip Score, 7 days after discharge — Score 40 out of 48 · 8 worse than baseline"; the downloaded PDF holds the same rows with the patient line at the top and "PROMs letter · Generated 13/12/2026, 12:20 by Cara Clinician  Page 1 of 1" at the bottom; Print opened the same PDF in a new tab; the Audit page has "Printed or downloaded “PROMs letter”". |
| T-16 A document where PROMs are off | Pass | "**PROMs aren't turned on at this hospital.**", the rest of the document unchanged, no PROMs card and no PROMs follow-up badge on the episode, no console errors. Put back on afterwards. |
| T-17 Reload, deep links and the back button | Pass | The report page comes back empty on a reload and on a fresh load, with the menu and dates ready; Back goes to the PROMs page; the episode's PROMs card and Results table survive a reload and Back leaves without an error. |
| R-01 The follow-ups still work (S58) | Pass | **DUE** / **COMPLETED** with their windows; one text + one email per time point in /qa/messages; staff **Stop these follow-up questionnaires** with a reason → **OPTED OUT** and "Follow-up questionnaires stopped by Cara Clinician on 13 Dec 2026: …". |
| R-02 The baseline with the HQ (S57) | Pass* | Baselines are the HQ's last optional sections under "A few more questions"; the Send dialog says "EQ-5D-5L and Oxford Hip Score are sent too."; *the pre-filled "Please check" card could not be produced — the Demo pre-op HQ has no questions matching the instruments, so nothing is ever pre-filled. Not re-tested; no sign of a fault.* |
| R-03 The PROMs page and a preview (S56) | Pass | Owner, licence and the per-hospital opt-in table for each instrument; **PROMs report** sits beside the heading; Preview fills the Oxford Hip Score in and shows **Score 48 out of 48** with its citation. |
| R-04 Tasks and the POA Summary | Pass | "Added by Cara Clinician on 13/12/2026, 12:28" for a hand-made task; a rule's task on an older episode still reads "Added by rule: High risk on 04/12/2026, 20:37"; the POA Summary's Print opens **Full POA**, which has **no** PROMs section. |
| R-05 The patient's home (phone size) | **Blocked** | Content is right — the home lists the episode, its questionnaires (including "1 week after your operation: 2 short questionnaires") and **Files**, and says **nothing** about scores, changes or tasks — but the window could not be resized to 390×844 (`resize_window` reports success, `window.innerWidth` stays 1512: the Chrome window is maximised). **Hand check for Rahul.** |

---

## Failures

### F-1 — Minor — The stale-save refusal on Settings has no **Reload** button (T-09)

**Steps**
1. As **Ada Admin**, open `…/h/<Hospital A1>/settings` in **two** tabs, both on the trust tab.
2. Tab 1: untick "Use Preopsis's default" under **Much worse than baseline**, set **Oxford Knee
   Score** to **5**, press **Save the trust's settings**.
3. Tab 2 (loaded before that save): set **Oxford Hip Score** to **6**, press **Save the trust's
   settings**.

**Expected** (test plan T-09): refused with "Someone else changed the PROMs thresholds. Reload to see
them, then make your change again." **and a Reload button**.

**Actual** The red alert carries exactly that sentence, but there is no button in or beside it; the
only buttons on the page are **Sign out** and **Save the trust's settings**. The user has to reload
by hand. (The rest of the case is right: after reloading, Oxford Knee still reads 5.)

The app already has the pattern elsewhere — `apps/web/src/features/episodes/StatusControl.tsx`'s
`SaveError` draws a **Reload** button on a stale 409 — but the Settings page doesn't use it. The
same will be true of S46's observation-ranges stale save, since the build notes say the two share
`settingsPatch.staleTable`.

**Evidence** `~/Downloads/S59-T09-no-reload-button.gif`.

### F-2 — Minor — The CSV writes **Average change** as text (`'-6.0`), not a number (T-12)

**Steps**
1. As **Ada Admin**, show the report for **Total hip replacement**, 10 Dec 2026 → 10 Dec 2026.
2. Press **Export CSV** and open the file.

**Expected** (test plan T-12): Hospital A1's Oxford Hip Score row holds exactly
`5, 5, 4, 0, 0, 0, 80.0, 4, 48.0, 42.0, -6.0`.

**Actual** every number matches except the last:

```
Total hip replacement,2026-12-10,2026-12-10,Hospital A1,Oxford Hip Score,7,5,5,4,0,0,0,80.0,4,48.0,42.0,'-6.0
```

The apostrophe comes from `csvSafe` (`apps/api/internal/httpapi/audit.go:680`), the CSV-injection
guard shared with the audit export: it defuses any cell starting with `-`. That is a sensible guard
for free text, but here it fires on the report's **one** number a reader will want to total or
average, and a spreadsheet then holds it as text, so the column can't be summed, charted or sorted
numerically. Every "worse" row in every PROMs report is affected (a "better" row, `+16.7`, is fine).
It may be deliberate; it is at least worth a decision, since the page itself prints `−6.0 (worse)`.

**Evidence** `~/Downloads/proms-report-2026-12-13-064405.csv`.

---

## Found while exploring

- **The report's default date range makes T-10's "Patients 5" unreachable** if the plan's earlier
  cases are done first, because they add six more Hospital A1 episodes on the same procedure and
  time point. With the default range (13 Dec 2025 → 13 Dec 2026) the row reads
  `11, 11, 10, 0, 0, 0, 90.9%, 9, 42.7, 42.7, 0.0 (no change)`. I checked that by hand and it is
  **right**: eleven episodes, ten answered (MTS59 L's follow-up was left alone), nine with both
  scores (MTS59 E has no baseline), baselines (0+48×8)/9 = 42.67 and follow-ups
  (48+40+44+44+40+48+44+40+36)/9 = 42.67. Only the plan needs the extra sentence.
- **A hospital-scoped clinician can open the report page and its procedure menu.** Val Clinician
  (Hospital A1-less, Hospital A2 only) loads `…/proms/report`, and the **Procedure** menu lists the
  whole trust's procedures; only pressing **Show the report** is refused. No patient data leaks and
  she can already see those procedure names when making an episode, so this looks harmless — but the
  page offering itself to someone who may never read it is a small polish item.
- **`1e1` is accepted as a threshold.** In the Oxford Hip Score box, `1e1` saves and comes back as
  **10**, although the refusal message promises "a number from 1 to 48, as a whole number". `  8  `
  (spaces) is also accepted, which seems right; `8️⃣`, `8.5`, `eight`, `-8`, `0` and `49` are all
  refused. Cosmetic.
- **The document preview's made-up PROMs row shows something a real document never shows.** The
  preview row is "EQ-5D-5L, before the operation — Index 0.512 · **Health today 55 out of 100**"
  (`packages/clinical/src/documents.ts:396`), but `promsDocRows`
  (`apps/web/src/features/episodes/promsResults.ts:66`) only ever writes the measure and the change,
  so the real document prints "Index 1.000". Cosmetic, but an author designing a template will
  expect the VAS to appear.
- Triple-clicking **Show the report** produced one correct table and no duplicate or error.
- Opening another hospital's episode id under Hospital A1's path answers "Episode not found."
- The downloaded CSV's filename time is the hospital's (`…-064405` = 06:44 London) rather than the
  tester's local 12:14 — consistent with A-20, just worth knowing.

## Hand checks for Rahul

1. **R-05 at phone width (390×844).** The browser window could not be resized from this session
   (`resize_window` succeeds but `window.innerWidth` stays 1512 — the window is maximised). Please
   open the patient's home at 390 px and confirm nothing is cut off and there is no sideways
   scrolling. The content itself was checked and is right: nothing about scores, changes or tasks.

Nothing else needed a hand check: the PDF download, the PDF's contents, the CSV download and the
Print-in-a-new-tab were all checked here. (Print only works from a real mouse click — a scripted
click is blocked as a pop-up, and the app says so clearly: "Your browser blocked the new tab. Allow
pop-ups for this site, or use Download PDF and print from there.")

## Console and network errors

None. On an episode page with the Results table the only console output is Vite's connect messages
and React's DevTools notice, and all fifteen `/api/…` requests answer **200**. (In dev the episode's
GET, `hq`, `tasks` and `information` are each fetched twice — React StrictMode, not a fault.)

## Where the GIFs were saved

- `~/Downloads/S59-happy-path-results-table.gif` — the main happy path: T-03's episode, the review
  task and the Results table with **MUCH WORSE**.
- `~/Downloads/S59-T09-no-reload-button.gif` — F-1.

Two other files are kept as evidence: `~/Downloads/proms-report-2026-12-13-064405.csv` (F-2) and
`~/Downloads/PROMs letter - MTS59 C Gammapat - 2026-12-13.pdf` (T-15).

## What was put back

- Oxford Hip Score / Oxford Knee Score thresholds → **Use Preopsis's default** (8 / 7 / 0.07).
- Hospital A1's **PROMs review team** → **Use the trust's setting** (Nurse).
- **PROMs at Hospital A1** → **Follow trust (On)**.
- **PROMs for Trust B** → **Off** (it was switched on only to run T-13 step 4).
- Trust A's PROMs opt-ins were switched **on** for the setup and **left on**, as the plan's setup
  asks. Total hip replacement's two follow-up lines are **left at 7 days**, also as the setup asks.
- `MTS59 D Deltapat`'s follow-ups are left **Opted out** (R-01's check) and a hand-made task
  "MTS59 R-04 check the notes" is left open on that episode.
