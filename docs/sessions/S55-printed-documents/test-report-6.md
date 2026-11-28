# S55 test report 6 (retest after test report 5): documents on paper (PDF), and the POA Summary's Print

**Summary: 11 passed, 0 failed, 0 blocked.** Report 5's F-1 is fixed:
- In the 40-medicines Full POA, page 1 now ends after General notes.
- "Question Set summary", "Question Set 1" and "Validated answers" start page 2, together with the question, "Validated by…", the header row and Medicines 1–32.
- No block title, set heading, question heading or table header row is left alone at the foot of any page in this round's PDFs.

**Environment**
- Commit `883d7af` plus the uncommitted S55 working tree (80 changed or new files, so `git status` isn't clean, as expected before verify).
- 27 Nov 2026, 18:04–18:14 IST. http://localhost:3000 in Chrome through Claude in Chrome, desktop size (1512 wide).
- **No restart needed:** only the web app changed (`paper.ts` at 18:01), and Vite serves it live. The API had been running since 17:39 (restarted for report 5).
- **How the PDFs were checked:**
  - I read each downloaded file from `~/Downloads`.
  - I extracted its text page by page with `pypdf` (in the e2e venv).
  - I rendered every page to PNG at 1.5× with macOS PDFKit and looked at it.
- **The database was used only to read:**
  - the ids of the episodes and templates;
  - that Trust A had no active template before and after;
  - the column list of `audit_log`, and its `document.print` rows (for the double-click check).

  Nothing was changed there.
- **Test data:**
  - **Reused from earlier rounds:**
    - the test episode *Sam MT S55 1750*;
    - the medicines episode *Sam MT S55 Meds 1310* (40 medicines, validated);
    - the long-name episode *Maximiliana-Alexandrina Featherstonehaugh-Cholmondeley-Worthington MT S55 1107* (T-07).
  - **New:** Ada's template `MT S55 R6 1811` (every hospital) for R-01. I retired it afterwards, so Trust A again has no active template of its own.
  - **On Sam MT S55 1750:** for R-04 I added ASA II, then marked it entered in error. The episode shows "No grade yet", as before.
  - **Settings:** not changed. The trust has "Use Preopsis's default" ticked.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-24 A long table runs on | Pass | **The breaks:**<br>• Page 1 ends after General notes (the last note, "HQ review re-opened…").<br>• Page 2 starts with "Question Set summary", "Question Set 1", "Validated answers", the question, "Validated by Cara Clinician…", the header row and Medicines 1–32.<br>• Page 3 starts with the repeated header row and Medicines 33–40, then Corrections, Tasks and Files list.<br>**Never cut or squeezed:** no row is cut, nothing is squeezed onto the lines, and there's no page with only the header and footer.<br>**Each page's part of the table is a closed box:** a top line above the header row, and side lines that stop at the last row.<br>**Every page** has the patient header and "Full POA · Generated 27/11/2026, 18:06 by Cara Clinician", Page N of 3.<br>The space left at the foot of page 1 (about a fifth of the page) is the expected "block moves whole" gap. |
| T-01 Download PDF of Full POA | Pass | **The file:** `Full POA - Sam MT S55 1750 - 2026-11-27 (3).pdf`. A4 (595×842 pt), 4 pages, DejaVu Sans and Bold only, no links or annotations. The page stayed as it was and no tab opened.<br>**Every page:** the header "Sam MT S55 1750 · Date of birth 17 May 1960 · NHS number 9434765919 · Hospital number H551750", and the footer "Full POA · Generated 27/11/2026, 18:07 by Cara Clinician" with Page 1–4 of 4.<br>**The content:**<br>• The blocks are in order, with no Sign-off.<br>• Corrections has the header row Question Set \| Question \| Patient answered \| Now and the smoking change.<br>• "Changed by the clinician on Smoking and alcohol" lists the change.<br>• The file is listed by name, "Hospital only · 193 bytes · Added by Cara Clinician".<br>• The values match the screen. |
| T-02 No block cut badly | Pass | **Blocks kept whole:** Patient details, Status and ASA, Observations and Assessments are whole on page 1. Tasks and Files list moved whole to page 4 (accepted in the plan's out of scope).<br>**General notes:** runs from page 1 to page 3, and each note stays with its "who, when" line.<br>**Question Set summary:** starts mid-page 3 with "About you", "Validated answers" and its change, then Your health. Corrections' table follows whole on page 3.<br>**Never alone or cut:** no heading is left alone at the foot of a page, and no line or table row is cut. |
| T-07 Long values wrap | Pass | **The long name** wraps in the header (line 1 ends "… · Date of birth 3 March 1950 ·") and in Patient details' value column ("…-Worthington" / "MT S55 1107"), with the label column in place.<br>**The 500-character note** wraps within the margins.<br>**Hospital BMI** reads "28.7 (measured 27/11/2026, 11:04)" in the value column.<br>Nothing runs off the page or onto the footer.<br>General notes starts page 2 whole, leaving page 1's lower part empty: the same accepted gap as report 5's X-1. |
| T-03 step 1 Print | Pass | Print opened a new tab titled "Preparing the PDF…", then "Full POA" (a `blob:` address). The document's tab was unchanged. As before, my tools can't look inside a `blob:` tab (hand check 1). |
| T-10 POA Summary Print | Pass | Print on Sam MT S55 1750's POA Summary opened `…/documents/f05c81eb-…` (Full POA), and Back returned to the POA Summary. On the episode page, Documents lists Anaesthetist summary, **Full POA (default)** and GP letter. |
| R-01 Template editor and preview | Pass | On `MT S55 R6 1811` I added Tasks, moved it above Patient details and unticked Mobile. The preview followed each change, and Save then a reload kept all three. |
| R-02 The screen document | Pass | The Full POA page shows "Hospital A1", the title and every block, with the same values as the PDF (checked on Sam MT S55 1750 and Meds 1310). |
| R-03 POA Summary links and files | Pass | **Link:** clicking "Diabetic" opens Validate at "Do you have diabetes?" (`?q=q_diabetes`), and Back returns to the POA Summary.<br>**Download:** the episode page's Files → Download saved `mt-s55-ecg-referral (2).pdf` (193 bytes), audited "Downloaded a file". |
| R-04 Anaesthetist ASA grade | Pass | **Add:** ASA II with the reason "MT S55 R6 regression grade"; it's marked "Counts".<br>**Entered in error:** with a reason; it's struck through and the episode shows "No grade yet". Both are audited. |
| R-05 Audit page | Pass | **Other actions** keep their own labels: Viewed the audit log, Opened an episode / its files / tasks / observations / assessments / Information, Opened the answers, Downloaded a file, Added the anaesthetist's ASA grade, Marked … entered in error, Listed episodes.<br>**T-09 spot check:** this round's five presses are five rows, each naming its template:<br>• 18:06 "Full POA", Meds 1310;<br>• 18:06 "Anaesthetist summary", Meds 1310;<br>• 18:07 "Full POA", Sam MT S55 1750;<br>• 18:07 "Full POA", the T-07 patient;<br>• 18:08 "Full POA", Sam MT S55 1750 (the Print). |

## Failures

None.

## Hand checks for Rahul

1. **T-03 step 1, by eye:** press Print and look at the new tab. My tools can see only its title ("Full POA"), not the PDF inside it.
2. **T-03 step 2:** the viewer's printer button. Check the preview is A4 with no browser header or footer added.
3. **Safari:** Print and Download PDF.

## Found while exploring

- **X-1 (checked and fine): the medicines table when its block starts mid-page.** In the Anaesthetist summary for Meds 1310:
  - The Question Set summary starts mid-page 1 with its title, set heading, question, header row and Medicines 1–12.
  - Medicines 13–40 follow with the repeated header on page 2.
  - Both parts are closed boxes.
  - So the fix keeps the block's start on the page when there's room, and moves it only when there isn't.
  - File: `~/Downloads/S55-R6/x-anaesthetist-meds.pdf`.
- **X-2 (checked and fine): a double-click on Download PDF** saved one file and wrote one `document.print` audit row (18:12), so the second click is ignored.
  - The PDF made by Ada (a whole-trust admin) reads "Generated 27/11/2026, 18:12 by Ada Admin", with the same page breaks as Cara's.
  - File: `~/Downloads/S55-R6/x-ada-meds.pdf`.
- **X-3 (note, not S55): General notes on the T-07 episode still carry future dates** ("Automatic on 29/11/2026", "02/12/2026", "04/12/2026"), as in report 5's X-4. They're already listed as known.
- **Not tried: phone size.** `resize_window` to 390×844 had no effect on the window this round (screenshots stayed 1512 wide). No case in this retest is a phone-size case: the document pages are staff pages.

## Console and network errors

- There were no console errors or warnings on the document page.
- Every `/api/` request I watched was 2xx: the GETs were 200 and `…/printed` was 204.
- The document page loads each episode GET twice (`/api/me`, the episode, `/hq`, `/tasks`). That's most likely React's development StrictMode, and all of them were 200. I'm not reporting it.

## GIFs and files

- **The GIF:** `~/Downloads/S55-R6-T01-download-pdf.gif`, the main happy path (episode → Documents → Full POA → Download PDF), 5 frames.
- **The PDFs and pages,** in `~/Downloads/S55-R6/`:
  - `t24-medicines-40.pdf` and its pages `t24-p1.png` to `t24-p3.png`;
  - `t01-full-poa.pdf` and `t01-p1.png` to `t01-p4.png`;
  - `t07-long-name.pdf` and `t07-p1.png`, `t07-p2.png`;
  - `x-anaesthetist-meds.pdf` and `xa-p1.png`, `xa-p2.png`;
  - `x-ada-meds.pdf`.
