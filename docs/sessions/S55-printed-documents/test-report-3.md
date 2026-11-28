# S55 test report 3 (retest): documents on paper (PDF), and the POA Summary's Print

**Summary: 14 passed, 0 failed, 0 blocked.** Both fixes from test report 2 work:
- **T-22:** a page header of three lines now clears the page.
- **T-23:** no hyphen is added inside a long name.

The retest cases and the regression cases pass. Exploring found no new S55 problems.

**Environment**
- Commit `883d7af` plus the uncommitted S55 working tree (69 changed or new files; `git status` not clean, as expected before verify).
- 27 Nov 2026, 11:26–11:40 IST. http://localhost:3000 (Rahul's `make dev`, already running), Chrome via Claude in Chrome, desktop 1512 wide.
- **How the PDFs were checked:**
  - Each downloaded file was read from `~/Downloads`.
  - I extracted the text per page with `pypdf` (the e2e venv) and rendered every page to PNG at 2× with macOS PDFKit to look at it.
- **The database was used only to look up** the ids of report 2's three test episodes, so I could open them directly. Nothing was changed there.
- **Test data:**
  - **Reused from report 2** (their data is unchanged):
    - the test episode *Sam MT S55 1750*, with 30 notes, the task, the file and the smoking correction;
    - *Łukasz Żółć-O'Brien MT S55 1105* (T-06, T-19);
    - *Maximiliana-Alexandrina Featherstonehaugh-Cholmondeley-Worthington MT S55 1107* (T-07, T-20).
  - **New today, as Cara at Hospital A1:**
    - *Wolfeschlegelsteinhausenbergerdorff-Maximiliana-Alexandrina-Konstantina-Bartholomea Featherstonehaugh-Cholmondeley-Worthington-Montgomery MT 1130*, hospital number `H55-EXPLORE-1130-LONGHOSPNUMBER` (T-22, T-23; episode `6757484e-55dd-4fa9-bde8-b491ec534629`);
    - *Sam Pneumonoultramicroscopicsilicovolcanoconiosisandmoreletterstoreachninety MT 1141*, hospital number `H55NOHYPHENLONGHOSPITALNUMBER1141ABCDEFGHIJ` (exploring).
  - **Template:** `MT letter 🩺 R3 1136` (every hospital), made by Ada for T-19 step 4 and R-01, then **retired**. Trust A again has no active template of its own.
  - **On Sam MT S55 1750:** I added an anaesthetist ASA II and marked it entered in error (R-04). It shows "No grade yet", as before.
  - **Settings:** not changed. The default document is still Preopsis's "Full POA" (Documents marks it "(default)").

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-22 A header of three lines clears the page | Pass | The header wraps onto 3 lines on both pages. **Page 1:** "Hospital A1" starts about 20 pt below the header's rule, the same gap as a 1-line header (Sam's PDF) and a 2-line one (T-07's). **Page 2:** the "Tasks" heading also starts with a clear gap. Nothing is drawn on or through the rule. (Report 2's X-1, where the rule struck through "Hospital A1" and "Files list", is gone.) |
| T-23 No hyphen added inside a long name | Pass | **The header** breaks after the name's own hyphen ("…Cholmondeley-" / "Worthington-Montgomery MT 1130 · …") and after the hospital number's own hyphen ("H55-EXPLORE-1130-" / "LONGHOSPNUMBER"). **Patient details** breaks "…Alexandrina-" / "Konstantina-…Worthington-" / "Montgomery MT 1130", each time after a real hyphen. No "Worthingt-" / "on" anywhere. |
| T-01 Download PDF of Full POA | Pass | `Full POA - Sam MT S55 1750 - 2026-11-27 (1).pdf`: A4 (595×842 pt), 3 pages, DejaVu Sans and Bold only, no links. The header and footer are on every page, "Page 1 of 3" … "Page 3 of 3". The blocks run in order (no Sign-off), and the content matches the screen: the Corrections table with the smoking change, the file by name, size and who added it. |
| T-06 Letters and symbols | Pass | The header and Patient details read `Łukasz Żółć-O'Brien MT S55 1105` exactly. The note `BMI ≥ 35 → refer; ✓ consent signed; 5–10 mg; “quoted”` prints exactly. |
| T-07 Long values wrap | Pass | The long name wraps in the value column, with the label column in place. The ~500-character note wraps within the margins. "Hospital BMI 28.7 (measured 27/11/2026, 11:04)" sits in the value column. Nothing runs off the page or onto the footer. |
| T-19 A character the font can't draw | Pass | The note prints `Patient happy with plan 😀 thumbs up � end, star � end, family � end`: 😀 is drawn, each missing emoji is one clean "�", and every word is readable. **Step 4**, with the new template `MT letter 🩺 R3 1136`: the title reads `MT letter � R3 1136` and the footer `MT letter � R3 1136 · Generated 27/11/2026, 11:33 by Cara Clinician`, with the " · " clear. |
| T-20 The header keeps each label with its value | Pass | T-07's header: line 1 ends "… · Date of birth 3 March 1950 ·" and line 2 is "NHS number — · Hospital number H55LONG1107". |
| T-10 POA Summary Print (happy path) | Pass | On Sam's POA Summary, **Print** opened `…/documents/f05c81eb-…` (Full POA). Back returned to the POA Summary. Documents marks "Full POA (default)". |
| T-09 Audit log | Pass | Today's 5 Download PDF presses are 5 rows: "Printed or downloaded “Full POA”" ×4 (T-22, Sam, Łukasz, Maximiliana) and "“MT letter 🩺 R3 1136”". Each is by Cara Clinician at Hospital A1 with the right patient, newest first. The POA Summary's Print (which only opens the document) added no row. |
| R-01 Template editor and preview | Pass | On `MT letter 🩺 R3 1136` I added Tasks, moved it above Patient details and unticked Mobile; the preview followed each change. Saved (PATCH 200), and the reload kept all three. **Add a block** still offers exactly 10 blocks and no Sign-off footer (T-21). |
| R-02 The screen document | Pass | The Full POA page shows Hospital A1, the title and every block, with the same values as the PDF. |
| R-03 POA Summary links and files | Pass | Clicking "Diabetic" opens Validate at "Do you have diabetes?" (highlighted); Back returns to the POA Summary. The episode page's Files → **Download** saved `mt-s55-ecg-referral (2).pdf` (193 bytes). |
| R-04 Anaesthetist ASA grade | Pass | I added ASA II with a reason ("Counts"), then marked it Entered in error with a reason. It's struck through with the reason, "Anaesthetist ASA grade: No grade yet", and General notes has the lines. |
| R-05 Audit page | Pass | Other actions keep their own labels: Downloaded a file, Opened an episode / its files / tasks / observations / Information, Added the anaesthetist's ASA grade, Marked an anaesthetist's ASA grade entered in error, Created an episode, Viewed the audit log. |

## Failures

None.

## Hand checks for Rahul

(Unchanged from report 2. Neither was in this retest's list.)
1. **T-03 step 2:** in the Print tab, press the PDF viewer's printer button. Check the preview is A4 and shows only the PDF's own header and footer.
2. **Safari:** Print and Download PDF.

## Found while exploring

- **A long name with no hyphens breaks inside a word, with nothing added.** This is the intended behaviour, and nothing is wrong.
  - The patient was *Sam Pneumonoultramicroscopicsilicovolcanoconiosisandmoreletterstoreachninety MT 1141* (a 72-letter surname).
  - In Patient details' value column, the PDF breaks it as "…andmoreletterst" / "oreachninety MT 1141", with no hyphen added. Nothing runs off the page.
  - The page header fits it on one line and wraps after a " · ".
  - The 43-character hospital number without hyphens fits whole in both places.
  - Rahul may want to know that such a break gives no visual sign that the word continues. Real names this long without a hyphen are very unlikely.
- **On screen (not S55): a long hospital number crowds the next column.** On the episode page (S13/S19's details card), the hospital number `H55NOHYPHENLONGHOSPITALNUMBER1141ABCDEFGHIJ` runs right up to the "Procedure" label beside it, with only a few pixels between. Cosmetic.
- **A near-empty last page (seen in report 2, not a new bug):** short Full POAs still move Tasks ("No tasks.") and Files list ("No files.") together to a page 2 that holds only those two lines (T-22's patient, Łukasz). This is the "move whole" rule.

## Console and network errors

- No console errors or warnings on the document pages, during Download PDF, or on the POA Summary, Templates or Audit pages.
- Every `/api/` request I watched was 2xx. `…/printed` was 204, the template POST 201 and the PATCH 200.

## GIFs and files

- `/Users/rahul/Downloads/S55-R3-T22-download-pdf.gif`: the main happy path (the T-22 patient's episode → Documents → Full POA → Download PDF).
- The PDFs and their PNG renders are in the scratchpad folder `/private/tmp/claude-501/-Users-rahul-poised/4dd31a39-e52a-4a47-b8df-54c72b6150b1/scratchpad/pdfs/`. That folder is temporary.
  - The PDFs: `t22.pdf` (T-22/T-23), `t01.pdf`, `t06.pdf`, `t07.pdf`, `t19.pdf` and `x1.pdf` (exploring).
  - The crops of the page tops: `t22-p1-top.png`, `t22-p2-top.png`, `t01-p1-top.png`, `t07-p1-top.png` and `x1-top.png`.
- The downloaded PDFs are also in `~/Downloads`.
