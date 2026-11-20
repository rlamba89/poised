# S54 test report 3: document templates (retest after test report 2's finding 1)

**5 passed, 0 failed, 0 blocked:** T-24 (the new case), T-21 and R-01 (the plan's retest list), plus R-02 and T-02 as extra happy paths. Nothing new found.

- **Code:** `cdbcbaa` plus S54's uncommitted work (49 entries in `git status --short`, as the builder left them). `poaDraft.ts` and `PoaSummary.tsx` were last changed at 17:06. That's a web-only change, so the running Vite server serves it without a restart.
- **Run:** 19 Nov 2026, 19:12–19:24 IST.
- **App:** http://localhost:3000. `/api/health` was ok.
- **Browser:** Chrome (Claude in Chrome), 1512×805. The print check used headless Chromium through Playwright (`e2e/.venv`).
- **Signed in as:** Cara Clinician throughout, apart from one Re-open by Sue Super (see Setup notes).

## Setup notes

- **The test episode** is the one from reports 1 and 2: "Sam MT S54 1546", Hospital A1 (`…/episodes/a98533af-d8a5-4edf-b5e5-264b36edec96`), Ready for review.
  - At the start, both About you and Your health were validated (checked in `episode_answers`).
- **A second episode for the badge (T-24 step 2):** "Kim MT S54 Badge 1916", Hospital A1 (`…/episodes/886ea4e3-6811-49e5-9289-b91008290499`).
  - **Why it was needed:** the Demo pre-op HQ has one Clinical Summary note ("Diabetic", from diabetes = Yes). The test episode's patient answered Yes. So no change on the test episode can make a note that a clinician *changed*: changing it to No removes the note, so no badge can show.
  - **What I did:** filled in Kim's HQ on the patient's behalf with diabetes **No** and sent it. It auto-triaged to Ready for admission. Sue Super used Re-open HQ review ("MT S54 retest: badge check"). Then, as Cara, I changed diabetes to **Yes**.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-24 | Pass | All five steps behave as the plan says. Details below. |
| T-21 | Pass | Both expected results match (step 2 before Validate, step 3 after). Details below. |
| R-01 | Pass | Both tabs work. Each change line is a link to Validate at its question (`?q=q_diabetes` opens Validate with that question highlighted), and browser Back returns to the POA Summary at the same scroll position (846 px before and after). "Diabetic" is a link too (on Kim's episode). **Print** sits beside **Documents**. No file answer was checked: the Demo pre-op HQ has no file question. |
| R-02 (extra) | Pass | On the episode page, **Documents** opens the list of three. With the list open, **Review** on About you still opens the set. Pressing Documents again closes the list. **POA Summary** opens the summary. |
| T-02 (extra) | Pass | Full POA on Kim's validated episode: Status and ASA, "No observations recorded.", "No assessments added.", General notes. Its Question Set summary shows Your health as "Validated answers", with "Validated by Cara Clinician on 19/11/2026, 19:20", **Diabetic** with the badge **CHANGED BY CLINICIAN**, and the orange box. Corrections lists "Your health · Do you have diabetes? · No · Yes". |

### T-24 in detail

**On the test episode:**
- **Step 1:** in the validated Your health set, I changed diabetes from Yes to No. It showed "Saved", and the green Validated badge went. On the episode page the set reads "In progress".
- **Step 2:** the POA Summary's Validated summary tab, under Your health:
  - the orange line "Not validated yet: these are the clinician's changes so far, not final.";
  - a box titled "Changed by the clinician, not validated yet, on Health", listing diabetes Yes → No and snoring Yes → No (the snoring change was left from report 2).
  - About you, which is validated, still has a box titled "Changed by the clinician on Smoking and alcohol", with no line.
  - No note badge shows here, because the note is gone (see Setup notes).
- **Step 3:** on the Patient answers tab, there's no line, no draft badge and no "not validated yet" box. Your health shows the patient's "Diabetic".
- **Step 4:** Documents → Full POA:
  - Your health is headed "The patient's answers (not validated yet)" and shows "Diabetic".
  - Corrections lists only About you's smoking row.
- **Step 5:** I pressed Validate and reloaded the POA Summary. The line is gone, and the box reads "Changed by the clinician on Health".

**The note badge, on Kim's episode:**
- **Saved, not validated:** under Your health, the line is there. The by-line reads "Saved by Cara Clinician on 19/11/2026, 19:19". **Diabetic** has the badge **CHANGED, NOT VALIDATED**. The box is titled "Changed by the clinician, not validated yet, on Health" and lists "Do you have diabetes? Patient answered “No”, now “Yes”".
- **Patient answers tab:** no marks.
- **After Validate and a reload:**
  - no line;
  - the by-line reads "Validated by Cara Clinician on 19/11/2026, 19:20";
  - the badge reads **CHANGED BY CLINICIAN**;
  - the box is titled "Changed by the clinician on Health".

### T-21 in detail

- **Step 2:** Your health is saved but not validated. Full POA heads that set "The patient's answers (not validated yet)", and Corrections lists only "About you · Do you smoke?".
- **Step 3:** after Validate and a reload, Your health is headed "Validated answers", and Corrections lists:
  - About you's smoking row;
  - Your health · Do you have diabetes? · Yes · No;
  - Your health · Do you snore loudly? · Yes · No.

## Failures

None.

## Found while exploring

1. **Fine: the line also shows for a draft set whose note didn't change.** On the test episode, I put diabetes back to Yes, while snoring stayed No against the patient's Yes, and didn't validate. The POA Summary shows:
   - the line;
   - "Saved by Cara Clinician on …";
   - **Diabetic** with no badge (correct: that answer is the patient's own);
   - the draft box listing only the snoring change.
2. **Fine: the POA Summary's own Print keeps the draft marks.** I rendered Kim's POA Summary in print layout to a PDF, with Your health saved but not validated (diabetes and snoring both changed). The PDF has:
   - the orange line;
   - "Saved by Cara Clinician on …";
   - **Diabetic CHANGED, NOT VALIDATED**;
   - the box "Changed by the clinician, not validated yet, on Health".

   A printed copy can't pass a draft off as final. PDF: `~/Downloads/S54-retest2-poa-draft-print.pdf`.
3. **Unchanged from before: a set with nothing to show is left out of the Validated summary.** Kim's About you had no notes and no clinician copy, and neither the POA Summary nor the Full POA document lists it. They agree, so this isn't new or a fault.

## Console and network errors

- No console errors or warnings on the POA Summary (both tabs), the document page, the episode page or the Validate page.
- Every `/api/` request returned 200. As before, each read is sent twice (React StrictMode in dev).

## Data left behind

- **Test episode (Sam MT S54 1546):** as report 2 left it. Your health is validated again (19:21) with diabetes **Yes** (the patient's answer) and snoring Yes → No. About you is validated with smoking changed. Both sets have later clinician revisions than before.
- **Kim MT S54 Badge 1916 (new, Hospital A1):** HQ sent on the patient's behalf, auto-triaged, then re-opened by Sue Super, so it is Ready for review. Your health was validated (19:22) with diabetes No → Yes and snoring No → Yes. About you hasn't been started by a clinician.
- **Templates:** none changed. Trust A still has no active template of its own.

## GIFs and files

- `~/Downloads/S54-retest2-T-24.gif`: T-24 on the test episode. Change the answer, POA Summary (line and draft box), Patient answers, Full POA, then Validate and the POA Summary again.
- `~/Downloads/S54-retest2-T-24-badge.gif`: Kim's episode. The diabetes change, the **Changed, not validated** badge, then Validate and **Changed by clinician**.
- `~/Downloads/S54-retest2-poa-draft-print.pdf`: the POA Summary's print layout with a draft set (Found while exploring, 2).
