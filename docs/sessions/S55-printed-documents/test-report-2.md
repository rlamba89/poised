# S55 test report 2 (retest): documents on paper (PDF), and the POA Summary's Print

**Summary: 16 passed, 0 failed, 1 blocked (T-03 step 2, the real print dialog: a hand check).** Both fixes from test report 1 work: X-1 (emoji) and C-1 (header labels). The Sign-off block is gone everywhere. **Exploring found 2 Minor problems in the PDF's page header,** both with very long names (X-1, X-2), and raised 1 question (X-3).

**Environment**
- Commit `883d7af` plus the uncommitted S55 working tree (68 changed or new files; `git status` not clean, as expected before verify). Migration 00044 applied (`goose_db_version` max = 44). `GET /api/config` gives `"paperSize":"A4"`.
- 27 Nov 2026, 10:57–11:15 IST. http://localhost:3000 (Rahul's `make dev`), Chrome via Claude in Chrome, desktop 1512 wide.
- **How the PDFs were checked:** as in report 1.
  - Each downloaded file was read from `~/Downloads`.
  - I extracted the text per page with `pypdf` (the e2e venv) and rendered every page to PNG with macOS PDFKit to look at it.
  - Claude in Chrome can't open the Print tab's `blob:` page.
- **Test data:**
  - **The test episode:** report 1's *Sam MT S55 1750*, Hospital A1, reused because it still holds all the setup data: 3 observations, STOP-Bang 4 confirmed, the task, the file, the smoking correction and 30 notes. Today I added an anaesthetist ASA III to it and marked it entered in error (R-04).
  - **New today:**
    - *Łukasz Żółć-O'Brien MT S55 1105* (T-06 and T-19);
    - *Maximiliana-Alexandrina Featherstonehaugh-Cholmondeley-Worthington MT S55 1107*, hospital number H55LONG1107 (T-07 and T-20);
    - an exploring patient, *Wolfeschlegelsteinhausenbergerdorff-Maximiliana-Alexandrina Ελένη Featherstonehaugh-Cholmondeley-Worthington-Montgomery Иванова 王小明 MT S55 1110* (X-1 to X-3).
  - **Template:** `MT letter 🩺` (every hospital), made for T-19 and R-01, then **retired**.
  - **Settings:** the default document is unset for the trust, A1 and A2, before and after (checked in the database). I didn't change it.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-19 A character the font can't draw | Pass | The note prints exactly as expected: `Patient happy with plan 😀 thumbs up � end, star � end, family � end`. 😀 prints, and each missing emoji (the family too) is one clean "�". Every word after one is readable, with nothing drawn over it. The screen still shows the emoji. With `MT letter 🩺`, the title reads `MT letter �` and the footer `MT letter � · Generated 27/11/2026, 11:03 by Cara Clinician`, with the " · " clear. |
| T-20 The header keeps each label with its value | Pass | With the T-07 patient (and a hospital number), the header wraps after a " · ": line 1 ends "… · Date of birth 3 March 1950 ·" and line 2 is "NHS number — · Hospital number H55LONG1107". No label is split from its value. (A much longer name breaks badly: see X-1 and X-2.) |
| T-21 No sign-off block any more | Pass | **Add a block** offers exactly 10 blocks (Header … Files list) and no Sign-off footer. Full POA, Anaesthetist summary and GP letter have no Sign-off heading or Name/Signature/Date lines, on screen or in the PDFs (Full POA and Anaesthetist summary downloaded). Preopsis's Full POA now lists 10 blocks. No saved template holds a `signOff` block (database check: 0 rows), so the old retired ones don't either. |
| T-01 Download PDF of Full POA | Pass | File `Full POA - Sam MT S55 1750 - 2026-11-27.pdf`. A4 (595×842 pt), 3 pages, real text, only DejaVu Sans and DejaVu Sans Bold, no links. The header and footer are on every page, with "Page 1 of 3" … "Page 3 of 3". The blocks run in order and end with Files list. The content matches the screen. The Corrections table has its header row and the smoking change. The file is listed by name, size and who added it. |
| T-02 No block cut badly | Pass | Page 1 ends inside General notes, which runs on to page 3, each note staying with its grey line. Page 3 then has Question Set summary, Corrections, Tasks and Files list whole. No heading is left alone and no line or row is cut. |
| T-03 Print opens a new tab | Pass (step 2 Blocked) | Print on GP letter opened a new tab titled "GP letter" (a `blob:` address), and the document's tab stayed as it was. It recorded one audit row. **Step 2 (the print dialog) is Blocked, a hand check:** my tools can't open the `blob:` tab. |
| T-04 Anaesthetist summary | Pass | **1 page now ("Page 1 of 1")**; in report 1 the sign-off pushed it to 2. Patient details has exactly the 8 expected fields. Then Status and ASA, Observations, Assessments and the Question Set summary. The footer reads "Anaesthetist summary · Generated 27/11/2026, 11:07 by Cara Clinician". |
| T-06 Letters and symbols | Pass | The header and Patient details show `Łukasz Żółć-O'Brien MT S55 1105` exactly. The comment `BMI ≥ 35 → refer; ✓ consent signed; 5–10 mg; “quoted”` prints exactly. |
| T-07 Long values wrap | Pass | The long name wraps in the header and in Patient details' value column, and the label column stays put. The ~500-character comment wraps within the margins. "Hospital BMI 28.7 (measured 27/11/2026, 11:04)" sits in the value column. Nothing runs off the page or onto the footer. |
| T-09 Audit log | Pass | Today's six presses (5 Download PDF, 1 Print) are 6 rows, "Printed or downloaded “Full POA”" (×3), "“MT letter 🩺”", "“Anaesthetist summary”" and "“GP letter”". Each is by Cara Clinician at Hospital A1 with the right patient, newest first. A double-click on Download PDF (exploring) sent one `…/printed` POST (204) and saved one file. |
| T-10 POA Summary Print (happy path) | Pass | On the T-07 episode's POA Summary, Print opened that episode's **Full POA** (`…/documents/f05c81eb-…`), and earlier Documents marked "Full POA (default)". |
| R-01 Template editor and preview | Pass | On `MT letter 🩺` I added Tasks, moved it above General notes and unticked Mobile; the preview followed each change. Saved, and the reload kept all three (blocks Header, Patient details, Tasks, General notes; Mobile unticked). |
| R-02 The screen document | Pass | The Full POA page shows Hospital A1, the title and every block, with the same values as the PDF. |
| R-03 POA Summary links and files | Pass | Clicking "Diabetic" opens Validate at `?q=q_diabetes` ("Do you have diabetes?"), and Back returns to the POA Summary. On the episode page, Files → Download saved `mt-s55-ecg-referral (1).pdf` (193 bytes). |
| R-04 Anaesthetist ASA grade | Pass | I added ASA III ("Counts"), then marked it Entered in error with a reason. It's struck through with the reason, "Anaesthetist ASA grade: No grade yet", and General notes has both lines. |
| R-05 Audit page | Pass | Other actions keep their labels: Downloaded a file, Opened an episode's Information / tasks / files, Added a note, Added the anaesthetist's ASA grade, Marked an anaesthetist's ASA grade entered in error, Viewed the audit log. |

(The 16 passes count the 15 rows above other than T-03, plus T-03 step 1. The 1 blocked is T-03 step 2.)

## Failures

None in the plan's cases.

## Hand checks for Rahul

1. **T-03 step 2:** in the Print tab, press the PDF viewer's printer button. Check the preview is A4 and shows only the PDF's own header and footer, with no browser address or date at the edges.
2. **Safari** (out of scope for me): Print and Download PDF.

## Found while exploring

**X-1 (Minor): a page header of three lines runs into the page's first lines.**
- **Steps** (as Cara, Hospital A1):
  1. Make a patient with a long name, within the form's limit of 100 per name, and a long hospital number. I used first name `Wolfeschlegelsteinhausenbergerdorff-Maximiliana-Alexandrina Ελένη`, surname `Featherstonehaugh-Cholmondeley-Worthington-Montgomery Иванова 王小明 MT S55 1110` and hospital number `H55-EXPLORE-1110-LONGHOSPNUMBER`.
  2. Open Documents → Full POA → Download PDF.
- **Expected:** however many lines the header takes, the page's content starts below its rule.
- **Actual:** the header wraps to 3 lines, but the content still starts where it would under 1 line.
  - **Page 1:** the third header line sits on top of "Hospital A1", and the header's rule is drawn through the bottom of "Hospital A1".
  - **Page 2:** the rule strikes through the **"Files list"** heading.
  - A 2-line header (T-20) fits, but only just: the gap above "Hospital A1" shrinks from about 20 pt to about 9 pt.
- **Why it matters:** the patient's identifying line collides with the clinical content on paper. Real names rarely get this long, but the form allows it.
- **Where:** episode `5ebd34c1-b184-47ff-84fd-98f9cb429ff1`, Full POA.
- **Renders:** `/Users/rahul/Downloads/S55-R2-X1-header-overlap-p1.png` and `…-p2.png`.

**X-2 (Minor): the header adds a hyphen inside a long hyphenated name.**
- **Steps:** the same PDF as X-1.
- **Actual:** the header breaks the surname as "…Cholmondeley-**Worthingt-**" / "**on**-Montgomery". A hyphen that isn't in the name is printed inside "Worthington".
  - Patient details' value column wraps the same name at its space instead, so it reads correctly there.
- **Why it matters:**
  - The name already has real hyphens, so a reader can't tell the added one from them. The printed patient identifier then reads wrong.
  - The same would happen to any long code or file name that wraps.
- **Likely cause** (read, not changed): `DocumentPdf.tsx`'s hyphenation callback cuts any word over 30 characters into 20-character pieces, and React-PDF draws a hyphen at each piece break. That goes against the comment "No hyphens added to words". `Featherstonehaugh-Cholmondeley-Worthington-Montgomery` is a single 53-character word.

**X-3 (Question): a name in a script the font lacks prints as one "�".**
- In the same PDF, `王小明` (three Chinese characters) prints as a single "�", in both the header and Patient details. Greek (Ελένη) and Cyrillic (Иванова) print correctly.
- This is how T-19's fix is built: each *run* of missing characters becomes one mark (`fitText`). For a name, though, the paper loses part of the patient's identity without any warning, and two different names could print the same.
- **Question for Rahul:** is that acceptable for go-live? The options:
  - embed a fallback font for CJK and other scripts;
  - warn on the document page when a mark will print;
  - accept it (NHS records usually hold names in Latin letters).

**Other observations (not S55 bugs):**
- **The template editor doesn't warn about unsaved changes.** My first R-01 Save click missed (the page had scrolled), and navigating to the same address dropped the edits with no warning. The second try saved fine. This is S54's behaviour.
- **The patient name limit counts bytes.** `patients.go` checks `len(name) > 100`, which counts bytes, while `accounts.go` counts characters (`utf8.RuneCountInString`). So a name in Greek, Cyrillic or Chinese hits "The patient's name is too long." at about 33 to 50 characters. This is S13's code.
- **A near-empty last page:** on the short Łukasz Full POA, Tasks ("No tasks.") and Files list ("No files.") moved together to page 2, which holds only those two lines. This is the same "move whole" effect as report 1's C-3.
- **The file name:** the download keeps the emoji and the non-Latin letters (`MT letter 🩺 - Łukasz … .pdf`, `… Иванова 王小明 MT S55 1110 - 2026-11-27.pdf`), and macOS saved them fine.

## Console and network errors

- No console errors or warnings on the document page, including during Download PDF and the double-click.
- Every `/api/` request on the document page was 200; `…/printed` was 204.
- No unexpected 4xx or 5xx anywhere else I looked (Templates, Settings, POA Summary, Audit).

## GIFs and files

- `/Users/rahul/Downloads/S55-R2-T01-download-pdf.gif`: the main happy path (the Full POA document → Download PDF).
- `/Users/rahul/Downloads/S55-R2-X1-header-overlap-p1.png` and `S55-R2-X1-header-overlap-p2.png`: X-1 and X-2. The PDF is beside them in Downloads: `Full POA - Wolfeschlegel… MT S55 1110 - 2026-11-27.pdf`.
- I didn't record a GIF for X-1 to X-3: they're only visible inside the PDF, which the PNGs show.
- The PDFs I checked, with their PNG renders, are in `/private/tmp/claude-501/-Users-rahul-poised/54d1f615-3028-4b0f-af65-48fee82df8ec/scratchpad/pdfs/`. That folder is temporary.
