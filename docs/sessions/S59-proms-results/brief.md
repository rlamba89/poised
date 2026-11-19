# S59: PROMs results and the report

**Plan:** C9 ([c9-documents-proms.md](../../plans/c9-documents-proms.md)), part 6 of 6. C9 is done after this session.
**Requirements:** PRM-05, PRM-06 (both Should) ([saas-requirements.md](../../saas-requirements.md) §11).
*Local phase: runs on Rahul's Mac only. No AWS, and no real email or SMS.*

**Depends on:** S58 verified.

**What exists today:**
- **S57–S58:** each completed PROM has its stored score; the PROMs panel lists every time point and its state.
- **Tasks made by the system** (S43): `tasks.created_by_rule`, for a team, with an automatic General notes line, and not again while that task is open.
- **Document templates** (S54) and the POA Summary's blocks.
- **CSV export:** the audit log's (S11). On AWS a reply over 6 MB fails (pending.md, S11 verification 1, finding 5).
- **Consultant:** an episode's is free text (`episodes.consultant`, often empty), not a list of people.
- **Teams:** a task is for one of three fixed teams (nurse, anaesthetist, admin; S21).

**Ask Rahul first:**
1. **"Much worse than baseline"** (PRM-05: "a drop beyond a set threshold").
   - (a) **One threshold per instrument, with a platform default the trust's admins can change** (a trust setting): Oxford scores, a drop of N points; EQ-5D-5L, a drop in the index. The builder brings the published "smallest change that matters" figures for each as the suggested defaults, with their sources, for you to confirm.
   - (b) A fixed platform threshold.

   **Recommended: (a).** Trusts will have their own view, and the defaults need a clinician's eye. Until one confirms them, they're marked "made up for testing", as the ASA guide is.
2. **The task.**
   - (a) **One task, "Review PROMs: Oxford Hip Score fell by 12 since baseline", for one of the three teams** (a hospital setting, `proms.reviewTeam`, nurse by default), with a General notes line. No message to the patient.
   - (b) A flag on the episode too.

   **Recommended: (a).** Flags are the pre-op rules' language (they hold auto-triage); a discharged episode needs someone to look, which is a task.
3. **A follow-up with no baseline** (the patient never completed it).
   - (a) **The score is shown, with "No baseline"; there's no change and no task.**
   - (b) Compare with the earliest completed time point.

   **Recommended: (a).**
4. **The report** (PRM-06: completion rate and average change, per hospital and consultant, with CSV).
   - (a) **A PROMs report page for the trust's admins and whole-trust super clinicians:** pick a procedure and a date range (by discharge date); per hospital and time point: sent, completed, Missed, opted out, the completion rate, the average baseline, the average follow-up and the average change. **Any group with fewer than 5 patients shows "fewer than 5"**, not numbers. The CSV holds the same rows, never a patient. **Per hospital only, not per consultant:** the consultant is free text, so "Mr Shah" and "Shah" would be two people.
   - (b) (a), plus per consultant as typed.
   - (c) (a), plus a patient-level CSV (one row per episode, without names).

   **Recommended: (a).** Counts and averages aren't patient data; (c) is a data export, which belongs with C10's compliance work. (b) needs consultants to become a list first, which is its own piece of work.
5. **PROMs in documents.**
   - (a) **A "PROMs" block for document templates** (each time point's score and the change), off the platform's "Full POA" by default. Nothing on the POA Summary, which is pre-op.
   - (b) Not in documents.

   **Recommended: (a).** A GP letter after surgery is the natural place for it.

## Build

- **`packages/clinical`, test-first (Vitest):**
  - `promsResults`: per instrument, each time point's score and its **change from baseline**, with the direction that means "worse" for that instrument;
  - the task rule: given the results and question 1's thresholds, whether a follow-up needs review. Unit tests at, just under and just over each threshold; no baseline; an Incomplete score (no task).
- **The task** (question 2), written when a follow-up is sent, in the same place as S43's rule actions: not again for the same form; the routes' existing tests grow a case.
- **Settings:** the thresholds (trust level, within fixed limits, a stale save → 409 as S46's ranges) and `proms.reviewTeam`.
- **The PROMs panel:** per instrument, a small table of time points with score and change, and a plain line chart when there are three or more points (no new chart library unless Mantine's is already in use; else the table only).
- **The patient** sees their own scores? **No**, not in this session: a score without a clinician's words can worry. Note it in pending.md for Rahul.
- **The report** (question 4): `GET /api/o/{oid}/proms/report` and `…/report.csv`, scoped to the trust, a hospital-scoped user refused; the five integration cases; small groups suppressed in Go, so the CSV can't leak them. Keep the reply small (grouped rows only), so Lambda's 6 MB limit isn't a risk.
- **The document block** (question 5): `documents.ts`, Go's block list, the editor's menu.
- **Integration:** a follow-up worse than the threshold adds one task and a note; resending isn't possible, so no second; the report's numbers for a seeded set; Trust B's report holds nothing of Trust A's; fewer than 5 is suppressed.
- **E2E:** J15 grows its last step only if S58 added the clock step; otherwise the integration tests carry it.
- **Docs:** CLAUDE.md, decisions.md, pending.md (the thresholds' clinical check as a go-live item; the patient seeing scores). **Mark C9 done** in the plan and both tables.

## Not in this session

- Benchmarks against national PROMs figures, case-mix adjustment, and charts beyond one line.
- A patient-level export (C10).
- The patient seeing their own scores.

## Manual test focus

1. An episode with a baseline and two follow-ups (QA clock): the panel shows each score and the change, the right way round for each instrument.
2. A follow-up worse than the threshold adds one task for the review team, with its note. One just inside the threshold doesn't.
3. Change a threshold as Ada; the next follow-up uses it. Cara can't change it.
4. The report for "Hip replacement": the counts and averages match a hand calculation in the test plan; a hospital with 3 patients shows "fewer than 5"; the CSV matches the page.
5. Val (hospital-scoped) can't open the report. Bea's report has nothing of Trust A's.
6. A template with the PROMs block prints the results (S55's layout).
