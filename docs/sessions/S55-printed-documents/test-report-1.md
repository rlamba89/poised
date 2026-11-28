# S55 test report 1: documents on paper (PDF), and the POA Summary's Print

**Summary: 23 passed, 0 failed, 1 blocked (one step of T-03: the real print dialog). 1 Minor and 3 Cosmetic findings from exploring.**

**Environment**
- Commit `883d7af` (S54 docs) plus the uncommitted S55 working tree (58 changed or new files; `git status` not clean, as expected before verify).
- Migration 00043 applied (`goose_db_version` max = 43). `GET /api/config` returns `"paperSize":"A4"`.
- 20 Nov 2026, 17:47–18:35 IST. http://localhost:3000 (Rahul's `make dev`), Chrome via Claude in Chrome, desktop 1512 wide; one check at 390×844.
- **How the PDFs were checked:** each downloaded file was read from `~/Downloads`. I extracted the text per page with `pypdf` (the e2e venv) and rendered every page to PNG with macOS PDFKit to look at it. Claude in Chrome can't open `file://` or `blob:` tabs, so I couldn't view the Print tab's PDF in the browser. Instead I captured the bytes Print makes with a test-only hook on `URL.createObjectURL` in the page, saved them to Downloads and compared them with the Download PDF file (no app code changed).
- **Test data:**
  - **The test episode:** *Sam MT S55 1750*, Hospital A1, hospital number H551750, NHS 943 476 5919. Fill in for the patient, then auto-triaged "Low risk", so Sue re-opened the HQ review. Then: observations 170 cm, 82 kg, 128/82; STOP-Bang confirmed (4, High risk); task "Book an ECG" (Nurse); file `mt-s55-ecg-referral.pdf` (hospital only); the note "Prefers a morning appointment."; About you validated with smoking changed from Yes to No.
  - **T-06 and T-07:** *Łukasz Żółć-O'Brien MT S55 1812* and *Maximiliana-Alexandrina Featherstonehaugh-Cholmondeley-Worthington MT S55 1814*.
  - **Templates:** MT S55 letter 1810, MT S55 A2 only 1820, MT S55 A1 only 1830, and an exploring one, `MT S55 a/b: “odd” <name>? 🩺`. All are retired at the end.
  - **Settings:** before I started, Trust A had two active leftover e2e templates (Anaesthetist summary 2011 140119 / 140202), which I retired as the setup asks. Its default-document settings (trust, A1, A2) are back to "none" at the end, checked in the database.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 Download PDF of Full POA | Pass | File `Full POA - Sam MT S55 1750 - 2026-11-20.pdf`. A4 (595×842 pt), 3 pages, real text (DejaVu Sans embedded, no links). The header and footer are on every page, with "Page 1 of 3" … "Page 3 of 3". The blocks are in order and the content matches the screen. The Corrections table has its header row and the smoking change. The file is listed by name, size and who added it. The sign-off has 3 lines to write on. (This HQ has no summary note for smoking, so there's no "(Changed by clinician)" note; "Changed by the clinician on Smoking and alcohol" lists the change.) |
| T-02 No block cut badly | Pass | Page 1 ends after Assessments, and General notes moves whole to page 2. Files list ends page 2, and Sign-off moves whole to page 3. No heading is left alone and no line or row is cut. |
| T-03 Print opens the same PDF in a new tab | Pass (step 2 Blocked) | A new tab opened (title "Full POA", a `blob:` URL) and the document tab stayed as it was. The captured Print PDF is the same as the download apart from the newer "Generated" time. **Step 2, the real print dialog: Blocked, a hand check** (my tools can't drive the print dialog or the PDF viewer). |
| T-04 Anaesthetist summary | Pass | **2 pages.** Everything up to the Question Set summary fits on page 1, and only the Sign-off footer moves (whole) to page 2. Nothing is split. Patient details has exactly the 8 expected fields. The footer reads "Anaesthetist summary · Generated … by Cara Clinician", "Page 1 of 2". |
| T-05 Only the template's blocks, in order | Pass | Header, Tasks, Patient details, General notes; nothing else. The footer names MT S55 letter 1810. |
| T-06 Letters and symbols | Pass | Ł, Ż, ó, ł, ć, the apostrophe and the hyphen are right in the header and in Patient details. ≥ → ✓ – and “ ” are right in the comment. |
| T-07 Long values wrap | Pass | The long name wraps in the header and in the value column. The ~500-character comment wraps within the margins. "Hospital BMI 28.7 (measured …)" sits in the value column. Nothing overflows. (Cosmetic: the header breaks "NHS / number —" across the two lines; see C-1.) |
| T-08 Long General notes run on | Pass | 30 separate notes. General notes starts on page 1 and runs to page 3. Each note stays together with its grey line, and every page has the header and "Page N of 3". The table-header repeat wasn't exercised: Corrections had only 1 row. |
| T-09 Audit log | Pass | 8 rows, one per real press (Download and Print), "Printed or downloaded “<template>”", Cara Clinician, Hospital A1, the right patient. The CSV export has the same rows with the template in Action. No General notes line about printing. |
| T-10 POA Summary Print opens the default | Pass | Opens `/episodes/<id>/documents/<Full POA id>`, with no automatic print. Back returns to the POA Summary. Documents marks "Full POA (default)". The rest of the page is unchanged. |
| T-11 Change the default, and it follows | Pass | Trust set to GP letter: Cara's Print opens GP letter, marked "(default)". A1 set to Anaesthetist summary: Cara's Print opens it, so the hospital wins. Val at A2: GP letter. |
| T-12 What the field offers | Pass | The trust and A1 lists offer "None chosen", Preopsis's three (each "(Preopsis's)") and MT S55 letter 1810, but not A2 only. A2's list also has MT S55 A2 only 1820. |
| T-13 A retired default falls back | Pass | A1 set to MT S55 letter: Print opens it. After retiring it: Print opens Full POA, Documents shows "Full POA (default)" and the letter isn't listed. Settings shows "A retired template: Preopsis's “Full POA” is used". |
| T-14 Full POA beside a hospital's own templates | Pass | Documents shows MT S55 A1 only 1830 and "Full POA (default)", without Anaesthetist summary or GP letter. Print opens Full POA. (There were no active every-hospital trust templates left at this point.) |
| T-15 Who may change the default | Pass | Cara, Sue and Alex have no Settings link, and the `/settings` address says "Only the trust's admins can change its settings". |
| T-16 Another hospital's or trust's document | Pass | Val with `/h/<A2>/`: "Episode not found." Max on Trust B with the original address: "You don't have access to this hospital". The same episode under Trust B's own hospital: "Episode not found." The `…/printed` POST is 404 in all of these (API check). |
| T-17 A retired template's document | Pass | "This template isn't available here …", with no Download PDF or Print. |
| T-18 Reload and Back | Pass | After a reload the document draws again and Download saves another file (`(2).pdf`). A double-click on Download PDF made one file and one audit row. Back from a document returns to the episode page. |
| R-01 Template editor and preview | Pass | Added Observations, moved it up, unticked Mobile; the preview followed. Saved, and a reload kept it. |
| R-02 The screen document | Pass | Full POA page: Hospital A1, the title and every block, the same values as the PDF. |
| R-03 POA Summary links and files | Pass | Clicking "Diabetic" opens Validate at `?q=q_diabetes`, and Back returns. The file-answer **Download** (`IMG_2042.jpg` on an e2e episode) and the episode-page Files Download both saved the file to Downloads. (The POA Summary's Files *list* has never had a Download button; `FilesList` is unchanged by S55.) |
| R-04 Anaesthetist ASA grade | Pass | Added ASA III ("Counts"), then Entered in error with a reason. Struck through, "No grade yet", and General notes lines for both. |
| R-05 Audit page | Pass | Other actions keep their labels: Opened an episode, Added a note, Downloaded a file, Recorded an observation, Added the anaesthetist's ASA grade, and so on. Refused print attempts show "Printed or downloaded a document · REFUSED (404)". |

(The 23 passes count T-01 to T-18 and R-01 to R-05, with T-03 counted as a pass for step 1. The 1 blocked is T-03 step 2.)

## Failures

None.

## Hand checks for Rahul

1. **T-03 step 2:** in the Print tab, press the PDF viewer's printer button. Check that the print preview is A4 and shows the PDF's own header and footer, with no browser address or date added at the edges.
2. **Safari** (out of scope for me): the Print tab and Download PDF.

## Found while exploring

**X-1 (Minor): an emoji outside DejaVu Sans prints as garbage over the next word.**
- **Steps** (as Ada; any clinician works the same):
  1. Open the Łukasz episode's POA Summary → General notes → Add comment: `Patient happy with plan 😀 thumbs up 👍 end`.
  2. Documents → Full POA → Download PDF.
- **Expected:** the comment prints as typed, or the emoji is left out or replaced cleanly.
- **Actual:**
  - 😀 prints, but 👍 prints as "=M" drawn on top of the next word, so the line reads "thumbs up =Md"; "end" is unreadable.
  - The same happens with a template name holding 🩺 (`MT S55 a/b: “odd” <name>? 🩺`): the title shows "? >z". In the footer the garbage also covers the " · " before "Generated" ("? >zGenerated …").
  - The screen shows both correctly.
- **Why it matters:**
  - A clinician's note, or a patient's free-text answer typed on a phone, can contain emoji.
  - The printed record then shows wrong characters and hides the words after them.
  - There's no error or warning.
- **Where:** http://localhost:3000/o/…fa/h/…0a/episodes/11c9fbd4-6605-44ee-8479-b7103301840e/documents/f05c81eb-… (Full POA). No console errors.

**C-1 (Cosmetic): the page header breaks inside a label.**
- With a long name, the header wraps as "… · Date of birth 3 March 1950 · NHS" / "number —".
- It would read better if each "label value" pair stayed together.

**C-2 (Cosmetic / question): the "Sign-off footer" heading.**
- The sign-off block prints with the heading "Sign-off footer" (the block type's name), on screen and in the PDF.
- On a printed letter a heading like "Sign-off", or none, may be meant.
- This came from S54's block list, so it's not S55's change.

**C-3 (Cosmetic): a short Full POA can leave a near-empty last page.**
- On the test episode the Sign-off footer (heading plus 3 lines) didn't fit under Files list, so page 3 holds only the sign-off.
- This is correct under the "move whole" rule; I'm noting it in case it's worth tightening the spacing.

**Other observations (not S55 bugs):**
- **Audit Export CSV is 1.8 GB.**
  - The whole-trust export (`audit-2026-11-20-181451.csv`, 194,481 rows) took about 20 seconds and came to 1,833,179,247 bytes.
  - Most of the size is the old "Listed episodes" rows, each naming ~5,930 patients in this dev database. That's S11's design, not S55, but it's worth knowing before a real trust's log grows.
  - The file is still in `~/Downloads`; delete it if you don't want it.
- **The 503 on file downloads is harmless.** Chrome's network log shows `503` on `/api/dev/storage/download` when the hidden frame turns into a download, but the files arrived (`mt-s55-ecg-referral.pdf`, `IMG_2042 (2).jpg`), and a direct fetch of the same link returns 200 with the bytes.
- **Settings at hospital level:** "None chosen: Preopsis's “Full POA”" is offered beside "Use the trust's setting". It's slightly unclear whether picking it means Full POA even when the trust chose GP letter; I didn't save it.
- **Phone width (390):** the document page and its buttons fit. The staff top bar runs off the right edge (it did before S55).
- **API refusals checked:**
  - The print record is 404 for a retired template, another hospital's template and a malformed id.
  - The trust's default can't be set to an A1-only template, A1's can't be set to A2's template, and Trust B's can't be set to a Trust A template. Each is a 400 with a clear message.
- **Files:** a file name with `/ : “ ” < > ?` is cleaned to `MT S55 a b “odd” name 🩺 - Sam MT S55 1750 - 2026-11-20.pdf`. Fine.
- **Seen once, not reproduced:** a document page opened already scrolled down to Observations.

## Console and network errors

- No console errors or warnings on the document, POA Summary, Settings, Templates or Audit pages.
- The only 4xx/5xx responses were ones I triggered on purpose (the T-16 and T-17 refusals, the API probes above, and the Settings 400s), plus the harmless frame-download 503 described above.

## GIFs

- `/Users/rahul/Downloads/S55-T01-download-pdf.gif`: the main happy path (Documents → Full POA → Download PDF).
- `/Users/rahul/Downloads/S55-T10-poa-print-default.gif`: the POA Summary's Print opens the default document, Back, and Documents "(default)".
- `/Users/rahul/Downloads/S55-X01-emoji-in-pdf.gif`: the X-1 screen and its Download.
- Rendered PDF pages (PNG) and the PDFs I checked are in `/private/tmp/claude-501/-Users-rahul-poised/d56a9dd8-377f-4835-b7a5-0aff5fe6c466/scratchpad/pdfs/`. That's a temporary folder, so copy anything you want to keep.
