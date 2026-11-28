# S55 test report 5 (retest after test report 4): documents on paper (PDF), and the POA Summary's Print

**Summary: 11 passed, 1 failed, 0 blocked.** Both of report 4's table fixes work where the table itself breaks:
- **F-2 is fixed:** each page's part of the medicines table is now a closed box, with a top line above the repeated header row and side lines that stop at the last row.
- **F-1 is fixed for the table:** the question's heading, "Validated by…" and the header row now move to the next page together with Medicine 1.
- **X-1 is fixed:** Settings' help line no longer names "Full POA".

T-24 still fails on one point. The orphaned heading has moved up a level:
- **F-1 (Minor):** page 1 now ends with the block title "Question Set summary", the set's heading "Question Set 1" and "Validated answers", with nothing under them.
- The plan's T-24 expected result says this must not happen: "Nor is any block's title".

**Environment**
- Commit `883d7af` plus the uncommitted S55 working tree (79 changed or new files, so `git status` isn't clean, as expected before verify).
- 27 Nov 2026, 17:38–18:00 IST. http://localhost:3000 in Chrome through Claude in Chrome, desktop size (1512 wide).
- **Restart:** the running API had started at 12:41, before the 14:39 change to the Go help line (`settings.go`). I asked Rahul to restart `make dev`, and the API process started again at 17:39, before any case was run.
- **How the PDFs were checked:**
  - I read each downloaded file from `~/Downloads`.
  - I extracted its text page by page with `pypdf` (in the e2e venv).
  - I rendered every page to PNG at 1.5× with macOS PDFKit and looked at it.
- **The database was used only to read:**
  - ids: the trust, the hospitals and the episodes;
  - which Trust A templates were active;
  - that none was active after the clean-up.

  Nothing was changed there.
- **Test data:**
  - **Reused from earlier rounds:**
    - the test episode *Sam MT S55 1750*;
    - the medicines episode *Sam MT S55 Meds 1310* (40 medicines, validated). I didn't rebuild the medicines HQ for T-24, because only the PDF layout changed.
    - the long-name episode *Maximiliana-Alexandrina Featherstonehaugh-Cholmondeley-Worthington MT S55 1107* (T-07).
  - **New:** Ada's template `MT S55 R5 1745` (every hospital) for R-01, retired afterwards.
  - **Setup clean-up:** Trust A had one active template left by an e2e run, `Anaesthetist summary 2711 142222 c328` (made 14:22). The setup says to retire any, so Ada retired it. Trust A now has no active template of its own.
  - **On Sam MT S55 1750:** for R-04 I added ASA II, then marked it entered in error. The episode shows "No grade yet", as before.
  - **Settings:** not changed. The trust has "Use Preopsis's default" ticked.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-24 A long table runs on | **Fail (Minor)** | **What passes:**<br>• The 40 medicines run over pages 2–3, and the header row repeats on page 3.<br>• No row is cut and nothing is squeezed.<br>• Every page has the patient header and the footer "Full POA · Generated 27/11/2026, 17:41 by Cara Clinician", Page N of 3.<br>• There's no page with only the header and footer.<br>• The question's heading and the table's header row start page 2 together with Medicine 1 (report 4's F-1 case is fixed).<br>• Each page's part of the table is a closed box (F-2 is fixed).<br>**What fails:** page 1 ends with "Question Set summary", "Question Set 1" and "Validated answers", with nothing under them (F-1 below). |
| T-25 step 2 Help line | Pass | Settings → Documents → Default document reads: "What the POA Summary's Print opens. Until you choose one, or if the one chosen is retired, it's Preopsis's default document." It no longer names "Full POA". The field shows "None chosen: Preopsis's “Full POA”". |
| T-01 Download PDF of Full POA | Pass | **The file:** `Full POA - Sam MT S55 1750 - 2026-11-27 (2).pdf`. A4 (595×842 pt), 4 pages (the episode has more notes than in report 4), DejaVu Sans and Bold only, no links.<br>**Every page:** the header "Sam MT S55 1750 · Date of birth 17 May 1960 · NHS number 9434765919 · Hospital number H551750", and the footer "Full POA · Generated 27/11/2026, 17:43 by Cara Clinician" with Page 1–4 of 4.<br>**The content:**<br>• The blocks are in order, with no Sign-off.<br>• Corrections has the header row Question Set \| Question \| Patient answered \| Now and the smoking change.<br>• "Changed by the clinician on Smoking and alcohol" lists the change.<br>• The file is listed by name, "Hospital only · 193 bytes · Added by Cara Clinician".<br>• The values match the screen.<br>The page stayed as it was and no tab opened. |
| T-02 No block cut badly | Pass | **Blocks kept whole:** Patient details, Status and ASA, Observations and Assessments are whole on page 1. Files list (3 lines) moved whole to page 4, leaving space at the foot of page 3, which is expected.<br>**General notes:** runs from page 1 to page 3, and each note stays with its "who, when" line.<br>**Question Set summary:** starts on page 3 with its first set's content.<br>**Never alone or cut:** no heading is left alone at the foot of a page, and no line or table row is cut. |
| T-07 Long values wrap | Pass | **The long name** wraps in the header (line 1 ends "… · Date of birth 3 March 1950 ·") and in Patient details' value column ("…-Worthington" / "MT S55 1107"), with the label column in place.<br>**The 500-character note** wraps within the margins.<br>**Hospital BMI** reads "28.7 (measured 27/11/2026, 11:04)" in the value column.<br>Nothing runs off the page or onto the footer. See X-1 for the space left on page 1. |
| T-03 step 1 Print | Pass | Print opened a new tab, first titled "Preparing the PDF…", then "Full POA" (a `blob:` address). The document's tab was unchanged. As in report 4, my tools can't read inside a `blob:` tab (hand check 1). |
| T-10 POA Summary Print | Pass | Print on Sam MT S55 1750's POA Summary opened `…/documents/f05c81eb-…` (Full POA). |
| R-01 Template editor and preview | Pass | On `MT S55 R5 1745` I added Tasks, moved it above Patient details and unticked Mobile. The preview followed each change, and Save then a reload kept all three. |
| R-02 The screen document | Pass | The Full POA page shows "Hospital A1", the title and every block, with the same values as the PDF. |
| R-03 POA Summary links and files | Pass | **Link:** clicking "Diabetic" opens Validate at "Do you have diabetes?" (`?q=q_diabetes`), and Back returns to the POA Summary.<br>**Download:** the episode page's Files → Download saved `mt-s55-ecg-referral (1).pdf` (193 bytes). The POA Summary's Files list shows the name with no Download button, as in report 4. |
| R-04 Anaesthetist ASA grade | Pass | **Add:** ASA II with a reason; it's marked "Counts".<br>**Entered in error:** with a reason; it's struck through and the episode shows "No grade yet". |
| R-05 Audit page | Pass | **Other actions** keep their own labels: Viewed the audit log, Opened an episode / its files / tasks / observations / assessments / Information, Opened the answers, Listed episodes.<br>**T-09 spot check:** today's three Download PDFs are three "Printed or downloaded “Full POA”" rows: 17:41 Meds 1310, 17:43 Sam MT S55 1750 and 17:43 the T-07 patient. |

## Failures

### F-1 (Minor): a block's title and its first set's heading are left alone at the foot of a page
- **Where:** signed in as Cara Clinician, Hospital A1, episode *Sam MT S55 Meds 1310* (`0c3c8610-6caf-4f45-8604-9ed00f42c214`), document Full POA (`f05c81eb-…`).
- **Steps:**
  1. Open the episode → Documents → Full POA → Download PDF.
  2. Open the file.
- **Expected:**
  - T-24: "A page never ends with the question's heading or the table's header row and no medicine under it … Nor is any block's title".
  - T-02: "A heading is never alone at the bottom of a page".
  - "Question Set summary", "Question Set 1" and "Validated answers" should move to page 2 with the question and at least Medicine 1.
- **Actual:**
  - Page 1 ends, after General notes, with the block title **Question Set summary**, the set's heading **Question Set 1** and the grey line **Validated answers**. About 120 pt of empty space follows above the footer.
  - Page 2 starts with the question "Please add the prescribed medications you are taking", "Validated by…" and the table.
  - So report 4's fix keeps the question with its table, but the levels above it (the block title and the set's heading) are still left behind.
- **Not every case:** with the same episode, the Anaesthetist summary starts the block higher on page 1. The title, set heading, question and 12 medicines stay together there, and the table breaks cleanly onto page 2 (X-2).
- **Evidence** (in `~/Downloads/S55-R5/`):
  - `t24-p1.png` (the bottom of page 1);
  - `t24-p2.png` and `t24-p3.png`;
  - `t24-medicines-40.pdf`.
- **Console and network:** no errors. `…/printed` returned 204.

## Hand checks for Rahul

1. **T-03 step 1, by eye:** press Print and look at the new tab. My tools can see only its title ("Full POA"), not the PDF inside it.
2. **T-03 step 2:** the viewer's printer button. Check the preview is A4 with no browser header or footer added.
3. **Safari:** Print and Download PDF.

## Found while exploring

- **X-1 (Cosmetic, possibly by design): a block that fits on one page moves whole and can leave a large gap.**
  - In T-07's PDF, page 1 ends after Assessments and scores with about 40% of the page empty.
  - General notes (5 notes, one of them 5 lines long) starts page 2, even though the space left on page 1 looks about the same as the block's height.
  - This follows the rule that a block that fits on one page moves whole, and the plan expects some space to be left. I'm noting it only because the gap is large; the line-count estimate may be a little cautious.
  - Evidence: `~/Downloads/S55-R5/t07-long-name.pdf`.
- **X-2 (checked and fine): the same medicines table in the Anaesthetist summary.**
  - The block starts higher on page 1, so the title, set heading, question, header row and Medicines 1–12 are on page 1, and Medicines 13–40 with the repeated header are on page 2.
  - Both parts are closed boxes.
  - File: `~/Downloads/S55-R5/x1-anaesthetist-summary-meds.pdf`.
- **X-3 (Minor, S54, still there): Enter doesn't submit "New template"** (report 4's X-4). It's the same in the trust's Templates page: type a name, press Enter, and nothing happens until you click Create.
- **X-4 (note, not S55): General notes on the T-07 episode carry future dates.**
  - The notes read "Day 2 reminder sent by email. Automatic on 29/11/2026", "Day 5 reminder … 02/12/2026" and "Not responding … 04/12/2026". Today is 27/11/2026.
  - Most likely the e2e journeys ran the reminder jobs with a moved clock against the shared dev database. They print as stored.
- **The Documents list now offers Preopsis's three:** with no trust template active, Cara's list on an A1 episode reads Anaesthetist summary, Full POA (default), GP letter.

## Console and network errors

- There were no console errors or warnings on the document, POA Summary, Templates, Settings, Audit or Validate pages.
- Every `/api/` request I watched was 2xx: the GETs were 200 and `…/printed` was 204.

## GIFs and files

- **The GIF:** `~/Downloads/S55-R5-T01-download-pdf.gif`, the main happy path (episode → Documents → Full POA → Download PDF), 5 frames.
- **The PDFs and pages,** in `~/Downloads/S55-R5/`:
  - `t24-medicines-40.pdf` and its pages `t24-p1.png` to `t24-p3.png`;
  - `t01-full-poa.pdf`;
  - `t07-long-name.pdf`;
  - `x1-anaesthetist-summary-meds.pdf`.
- **Working copies** are in `/private/tmp/claude-501/-Users-rahul-poised/6d88f2fe-b80a-4115-9b26-916eba25778e/scratchpad/pdfs/`. That folder is temporary.
