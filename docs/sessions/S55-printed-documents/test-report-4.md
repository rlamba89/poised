# S55 test report 4 (retest after verification 1): documents on paper (PDF), and the POA Summary's Print

**Summary: 12 passed, 1 failed, 0 blocked.** The fixes from verification 1 work:
- **T-25:** a renamed Preopsis default stays the default.
- **T-26:** the Documents list sorts "Éclair" with E.
- **T-03:** Print still shows the PDF, and its address is freed after 60 s.
- **T-24:** a long table now runs onto more pages instead of being squeezed. It has the footer on every page and no blank page.

T-24 still fails on **two smaller layout faults where the table breaks across a page**:
- **F-1 (Minor):** page 1 ends with the medicines question's heading and the table's header row, with no rows under them.
- **F-2 (Cosmetic):** the table's frame is broken at each page break.

**Environment**
- Commit `883d7af` plus the uncommitted S55 working tree (78 changed or new files; `git status` not clean, as expected before verify).
- 27 Nov 2026, 12:36–13:12 IST. http://localhost:3000, Chrome via Claude in Chrome, desktop (1512 wide).
- **Restart:** the API Rahul had running was started at 11:25, before the 12:08 Go fixes. Rahul restarted `make dev` at my request (API process started 12:41) before any case was run. Migration 00045 was already applied: Preopsis's "Full POA" has `platform_default = true`.
- **How the PDFs were checked:**
  - Each downloaded file was read from `~/Downloads`.
  - I extracted the text per page with `pypdf` (the e2e venv) and rendered every page to PNG at 1.5× with macOS PDFKit.
- **The database was used only to read:**
  - ids (trust, hospitals, the test episode, an A2 episode);
  - the Preopsis templates' `platform_default` and `retired` after T-25's clean-up;
  - that Trust A had no active template of its own.

  Nothing was changed there.
- **Test data:**
  - **Reused:** the test episode *Sam MT S55 1750* (A1; 30 notes, the task, the file, the smoking correction) and the A2 episode *Sam A2 2711 122854 ed1a* (T-11 step 5).
  - **New, as Alex Author:** questionnaire **MT S55 medicines 1305** (one Medication question, published v1).
  - **New, as Cara (A1):** episode **Sam MT S55 Meds 1310** (hospital number `H55MEDS1310`; 40 medicines, sent, re-opened by Sue Super, validated by Cara).
  - **Templates, all retired again at the end:**
    - Ada's `Zebra summary MT 1252` and `Éclair summary MT 1252` (A1 only);
    - Ada's `MT S55 letter 1300` (every hospital);
    - Sam's Preopsis `Full POA spare MT 1250`.

    Trust A again has no active template of its own.
  - **Preopsis's default:** renamed to `Full POA (MT 1250)` for T-25, then **renamed back to "Full POA"** and still marked default.
  - **Settings:** put back as found. Trust: "Use Preopsis's default" ticked. Hospital A1: "Use the trust's setting" ticked. A2 was not changed.
  - **On Sam MT S55 1750:** added ASA III and marked it entered in error (R-04). It shows "No grade yet", as before.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-24 A long table runs on | **Fail (Minor)** | **What the plan lists passes:**<br>• 40 medicines run over pages 1–3.<br>• The header row repeats on pages 2 and 3.<br>• No row is cut, and nothing is squeezed.<br>• Every page has the patient header and "Full POA · Generated 27/11/2026, 13:05 by Cara Clinician", Page N of 3.<br>• There's no page with only the header and footer.<br>**But:** page 1 ends with the question heading, "Validated by…" and the table's header row, with no rows under them (F-1). The table's frame is also broken at each page break (F-2). |
| T-25 Default survives a rename | Pass | **Rename:** Sam renamed it `Full POA (MT 1250)`. Settings, both the trust and A1 with its own setting, then showed "None chosen: Preopsis's “Full POA (MT 1250)”".<br>**Print:** Cara's POA Summary → Print opened `Full POA (MT 1250)`, marked "(default)".<br>**A new "Full POA":** after Sam made one, Print still opened `Full POA (MT 1250)`. Documents listed Anaesthetist summary, Full POA, **Full POA (MT 1250) (default)** and GP letter.<br>**Clean-up:** done, but not in the plan's order (see X-2). |
| T-26 Documents list order | Pass | Cara's Documents on an A1 episode: **Éclair summary MT 1252**, **Full POA (default)**, **Zebra summary MT 1252**. Both templates were then retired. |
| T-03 step 1 Print still shows the PDF | Pass | **The tab:** Print opened a new tab titled "Full POA" (the PDF's own title, at a `blob:` address), and the document's tab was unchanged.<br>**The 60 s clean-up:** on a second press I recorded the page's object-URL calls. The PDF's address (30,667 bytes) was revoked **60.0 s** later, after which fetching it fails. Both Print tabs were still titled "Full POA" after that.<br>**Not checked:** I could not look at the PDF inside the tab, because the extension can't read `blob:` tabs (see hand checks). |
| T-01 Download PDF of Full POA | Pass | `Full POA - Sam MT S55 1750 - 2026-11-27 (1).pdf`:<br>• A4 (595×842 pt), 3 pages, DejaVu Sans and Bold only, no links.<br>• The header and footer are on every page, Page 1–3 of 3.<br>• The blocks are in order with no Sign-off.<br>• The Corrections table has the smoking change.<br>• The file is listed by name, size and who added it.<br>• The content matches the screen. |
| T-10 POA Summary Print | Pass | Print opened `…/documents/f05c81eb-…` (Full POA). Back returned to the POA Summary, and Documents marks "Full POA (default)". |
| T-11 Change the default, and it follows | Pass | **Trust set to GP letter:** Cara's Print opened GP letter, and Documents marked "GP letter (default)".<br>**A1 set to Anaesthetist summary:** Cara's Print opened Anaesthetist summary.<br>**A2:** Val's Print on an A2 episode opened GP letter. |
| T-13 A retired default falls back | Pass | **A1 set to MT S55 letter 1300:** Print opened it.<br>**After Ada retired it:** Print opened Full POA. Documents listed Anaesthetist summary, Full POA (default) and GP letter, without the letter.<br>**A1's Settings:** showed "A retired template: Preopsis's “Full POA” is used". |
| R-01 Template editor and preview | Pass | On MT S55 letter 1300 (offered again for the test, then retired) I added Tasks, moved it above Patient details and unticked Mobile; the preview followed each change. The PATCH returned 200, and a reload kept all three. |
| R-02 The screen document | Pass | The Full POA page shows Hospital A1, the title and every block with the same values as the PDF. |
| R-03 POA Summary links and files | Pass | Clicking "Diabetic" opens Validate at "Do you have diabetes?", and Back returns. The episode's Files → Download saved `mt-s55-ecg-referral.pdf` (193 bytes). |
| R-04 Anaesthetist ASA grade | Pass | **Add:** ASA III with a reason; it counts.<br>**Entered in error:** with a reason; it's struck through, "No grade yet", and the audit rows were added. |
| R-05 Audit page | Pass | Other actions keep their own labels: Downloaded a file, Opened an episode / its files / tasks / observations / assessments / Information, Added and Marked an anaesthetist's ASA grade…, Re-opened the HQ review, Saved answers for the patient, Sent the HQ for the patient, Created an episode, Viewed the audit log.<br>**T-09 spot check:**<br>• T-01's Download and T-03's two Prints are three "Printed or downloaded “Full POA”" rows (12:42, 12:43, 12:44).<br>• T-24's Download is a fourth (13:05).<br>• The POA Summary's Print added no row. |

## Failures

### F-1 (Minor): a table that breaks across a page leaves its heading and header row alone at the bottom of the page
- **Where:** T-24's PDF, page 1, signed in as Cara Clinician. Hospital A1, episode *Sam MT S55 Meds 1310* (`0c3c8610-6caf-4f45-8604-9ed00f42c214`), document Full POA (`f05c81eb-…`).
- **Steps:**
  1. Use a published HQ with one Medication question.
  2. Make an A1 episode on it and Fill in for the patient with 40 medicines, each with a dosage and frequency.
  3. Send. (Re-open as Sue Super if it's auto-triaged.) Validate the set.
  4. Documents → Full POA → Download PDF.
- **Expected:** the general rule in T-02: "A heading is never alone at the bottom of a page". The question's heading and the table's header row should start the next page together with at least one medicine.
- **Actual:**
  - Page 1 ends with the Question Set summary's "Question Set 1 / Validated answers", the question "Please add the prescribed medications you are taking", "Validated by Cara Clinician on 27/11/2026, 13:05" and the table's header row "Name | Dosage | Frequency".
  - There is **no medicine under it**. The first row, Medicine 1, is on page 2 under a repeated header.
  - A reader sees an empty medication table at the foot of page 1.
- **Evidence:** `~/Downloads/S55-R4/t24-p1-bottom-empty-table.png` (the crop) and `t24-p1.png`; the PDF is `~/Downloads/S55-R4/t24-medicines-40.pdf`.
- **Console / network:** none. `…/printed` returned 204.

### F-2 (Cosmetic): the table's frame is broken where it continues on a new page
- **Same PDF as F-1.**
- **Expected:** each page's part of the table is a closed box, as in the one-page Corrections table in T-01's PDF.
- **Actual:**
  - **Pages 2 and 3:** the repeated header row has **no top border**, and the left and right side lines start above it.
  - **Page 2:** below the last row (Medicine 36), the **left border hangs down about one row's height** into the empty space above the footer.
  - **Page 1:** the left border also runs a few points below the header row.
- **Evidence:** `~/Downloads/S55-R4/t24-p2-top-header-no-top-border.png`, `t24-p2-bottom-stray-border.png`, `t24-p2.png` and `t24-p3.png`.

## Hand checks for Rahul

1. **T-03 step 1, by eye:** press Print, wait more than a minute, and look at the new tab. It should still show the PDF; I could only confirm its title and that the address was freed.
   - Reloading that tab after a minute will now fail, because the address is freed (X-5).
2. **T-03 step 2 (unchanged):** the viewer's printer button. Check the preview is A4 with no browser header or footer added.
3. **Safari (unchanged):** Print and Download PDF.

## Found while exploring

- **X-1 (Cosmetic): Settings' help line still names "Full POA" after a rename.**
  - Under Documents → Default document, the grey line reads "What the POA Summary's Print opens. Preopsis's “Full POA” until you choose one…".
  - It reads that even while the field itself correctly says "None chosen: Preopsis's “Full POA (MT 1250)”" (T-25 step 2, trust and A1).
- **X-2 (test plan): T-25's clean-up can't be done in the order written.**
  - The plan says: retire the new "Full POA", rename it, then rename the default back. But a retired Preopsis template offers only View / Copy / Offer again, so it can't be renamed.
  - Renaming the default back to "Full POA" while the retired one still has that name is refused with "A template called “Full POA” already exists. Choose another name." So retired templates still hold their names.
  - **What worked:** Offer again → rename to `Full POA spare MT 1250` → Retire, then rename the default back.
  - Suggest rewording step 5.
- **X-3 (suggestion): the platform admin's Document templates list doesn't show which template is Preopsis's default.**
  - A platform admin renaming or retiring "Full POA" can't see that it's the one every hospital falls back to.
- **X-4 (Minor, S54): Enter doesn't submit "New template".**
  - In the platform console's New template form (and likely the trust's), typing a name and pressing Enter does nothing; you must click Create.
- **X-5 (note): after 60 s, the Print tab can't be reloaded.**
  - This follows from V-3's fix (the PDF's address is freed after a minute). Pressing Print again makes a new one.
  - Nothing to fix unless Rahul wants a friendlier error.
- **Checked and fine:**
  - **Double-clicking Download PDF** saves one file and posts one `…/printed` (one audit row).
  - **The Medication question's keyboard flow is good:** after Tab to Add medication and Enter, the focus goes to the new row's name.
  - **An automation slip, not reported as a bug:** typing at full speed with no pause, some keystrokes landed before the new row appeared, and one Enter reached the top bar's "Questionnaires" link. A human types slowly enough for this not to happen.
  - **The answers survived:** the form saves as it goes, so the half-typed rows were there when I came back.

## Console and network errors

- No console errors or warnings on the document, POA Summary, Templates, Settings or Audit pages, or during Download PDF and Print.
- Every `/api/` request I watched was 2xx:
  - `…/printed` 204;
  - the template POSTs 201 and PATCHes 200;
  - the settings saves 200.
- The only 4xx-like response was the expected name-clash message in X-2.

## GIFs and files

- **The GIF:** `~/Downloads/S55-R4-T01-download-pdf.gif`, the main happy path (Full POA → Download PDF). It has only 2 frames, because the action is a single press.
- **T-24's evidence**, in `~/Downloads/S55-R4/`:
  - `t24-medicines-40.pdf`;
  - its pages `t24-p1.png` to `t24-p3.png`;
  - the crops `t24-p1-bottom-empty-table.png`, `t24-p2-top-header-no-top-border.png` and `t24-p2-bottom-stray-border.png`;
  - `t01-full-poa.pdf`.
- **Working copies** are in the scratchpad folder `/private/tmp/claude-501/-Users-rahul-poised/c359bc6e-6319-4de0-bfd4-19e921e6a51d/scratchpad/pdfs/`. That folder is temporary.
