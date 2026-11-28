# S55 test plan: documents on paper (PDF), and the POA Summary's Print

**Changed after test report 5 (27 Nov):** one fix to retest in **T-24**. A Question Set summary's title, the set's name and "Validated answers" no longer stay alone at the foot of a page: they move to the next page with the first question and at least Medicine 1. A block that fits on a page still moves whole, so some space is left at the foot of the page before it; that's expected (report 5's X-1). Only the web app changed, so `make dev` needn't be restarted. In a retest, run T-24, T-01, T-02, T-07 and the regression cases.

**Changed after test report 4 (27 Nov):** two table fixes to retest in **T-24** (its expected result now says both):
- a table's header row is never alone at the foot of a page: it starts the next page with at least one row (F-1). Nor is any block's title or a question's heading;
- each page's part of a table is a closed box: a top line above the header row, side lines that stop at the last row (F-2).

Also **T-25 step 5** is reworded (a retired template can't be renamed, X-2), and Settings' help line under Default document no longer names "Full POA" (X-1). Only the web app and one Go help line changed; **restart `make dev`** for the help line. In a retest, run T-24, T-25 step 2 (the help line), T-01, T-02, T-07 and the regression cases.

**Changed after verification 1 (27 Nov):** fixes to retest:
- **T-24:** a long table runs onto the next page instead of being squeezed.
- **T-25:** Preopsis's default document survives a rename.
- **T-26:** the Documents list order.
- **T-03 step 1 again:** Print now frees the PDF's address a minute after the tab loads it, so check that Print still shows the PDF.

**Restart `make dev` first:** the API has changed, and there's a new migration (00045, run by `make migrate`). In a retest, run T-24, T-25, T-26, T-03 step 1, T-01, T-10, T-11, T-13, and the regression cases.

**Changed after test report 2 (27 Nov):** two header fixes to retest, **T-22** (a header of three lines clears the page) and **T-23** (no hyphen added inside a long name). A name in a script the PDF's font lacks (e.g. Chinese) printing as one "�" is **accepted for now** (Rahul, 27 Nov): don't report it. In a retest, run T-22, T-23, then T-01, T-06, T-07, T-19, T-20 and the regression cases.

**Changed after test report 1 (21 Nov):** two fixes to retest, T-19 (an emoji or symbol the PDF's font lacks) and T-20 (the header keeps each label with its value). And **the Sign-off footer block is removed** (Rahul): T-21 checks it's gone. T-01, T-02, T-04 and T-05 no longer mention it. In a retest, run T-19, T-20, T-21, then T-01, T-02, T-04, T-06 and T-07 again, and the regression cases.

**What's new:**
1. **A document is now a real PDF.** On a document's page (Documents → a template), two new buttons: **Download PDF** saves a PDF file; **Print** opens the same PDF in a new browser tab, to print from there. The PDF is made in the browser; it is *not* a print of the web page, so it has no buttons, tabs, menus or links.
2. **Every page of the PDF** has, at the top, the patient: name · Date of birth … · NHS number … · Hospital number … (when there is one). At the bottom: the template's name · Generated <date, time> by <who> on the left, and **Page N of M** on the right.
3. **A block isn't cut in two when it fits on one page**: it moves to the next page whole. A long block (many notes) runs on, but no single note, row or table row is cut; a table's header row repeats on each page.
4. **The POA Summary's Print** now opens the hospital's **default document** (Preopsis's "Full POA" unless an admin chose another), instead of printing the web page.
5. **Settings → Documents → Default document** (whole-trust admins): which template the POA Summary's Print opens, for the trust and for each hospital.
6. **The audit log** records every Print and Download PDF: Action "Printed or downloaded “<template>”", who, the patient and the episode.
7. The paper size is the country's (A4 here).

## Setup

In Rahul's own terminal, from the repo root:

```sh
docker compose up -d db
make migrate seed
make dev
```

**Restart `make dev` if it's already running** (the Go API changed, and migration 00043 must run). Leave it running.

Open **http://localhost:3000**. The sign-in page lists the seeded users; click one to sign in (Sign out, top right, to switch).

| User | Who |
| --- | --- |
| **Ada Admin** | admin, the whole of Trust A (Settings, Audit, Templates) |
| **Alex Author** | super clinician, the whole of Trust A |
| **Cara Clinician** | clinician, Hospital A1 only |
| **Sue Super** | super clinician, Hospital A1 only |
| **Val Clinician** | clinician, Hospital A2 only |
| **Max Multi** | clinician at Hospital A2; admin of the whole of Trust B |

**How to look at a PDF:**
- **Download PDF** saves to the Downloads folder (Chrome shows it in its downloads bubble). Open it from there, or type `file:///Users/rahul/Downloads/` in the address bar and click the file. Chrome's PDF viewer shows the pages; zoom out to see whole pages.
- **Print** opens a new tab that shows "Preparing the PDF…", then the PDF in Chrome's viewer. Its printer button opens the print dialog. If your tools can't use the real print dialog, mark that step Blocked; the PDF in the tab is what would print.
- If the browser blocks the new tab, the page says so in red. Allow pop-ups for localhost and try again.

**Before you start, check Trust A has no template of its own and no default chosen:**
- As **Ada**, **Templates**: if the top table lists any template not struck through as Retired, press **Retire** on each.
- As **Ada**, **Settings**: under **Documents**, "Default document" should show "None chosen: Preopsis's “Full POA”" (or "Use Preopsis's default" ticked). For "Settings for" each of Hospital A1 and Hospital A2, "Use the trust's setting" should be ticked under Default document. Fix and **Save** if not.

**The test episode** (once, before T-01; about 5 minutes). As **Cara**, Hospital A1:
1. **Episodes → New episode** → a new patient: first name `Sam`, surname `MT S55 <time>`, date of birth `17/05/1960`, any sex, an NHS number if the form offers one (e.g. `943 476 5919`), email `mt-s55-<time>@example.org`, procedure **Total hip replacement**, the HQ **Demo pre-op HQ** → **Create**.
2. On the episode page press **Fill in for the patient**, answer **every** Question Set (say **Yes** to smoking and to any health condition offered, add a medicine if asked, so there's plenty to summarise), and send it. *If the episode isn't Ready for review afterwards (auto-triaged), sign in as Sue Super, **Re-open HQ review** with any reason, then carry on as Cara.*
3. Back on the episode page:
   - **Observations → Add a reading:** Height `170`, then Weight `82`, then Blood pressure `128` / `82`.
   - **Assessments → Add assessment → STOP-Bang**, answer what's missing, **Save**, **Confirm**.
   - **Tasks → Add task:** "Book an ECG", team Nurse.
   - **Files → Add a file:** any small PDF, **Hospital only**.
   - On the **POA Summary**, **General notes → Add comment:** "Prefers a morning appointment."
4. Open one Question Set from **Health questionnaire**, change one answer the patient gave (e.g. smoking Yes → No), and **Validate** it.

Call this **the test episode**.

## Test cases

### The PDF

**T-01: Download PDF of the "Full POA" (DOC-02)**
1. As **Cara**, open the test episode → **Documents** → **Full POA**.
- **Expected:** top right, **Download PDF** and **Print**, with a small grey line: "Download PDF saves this document as a PDF file. Print opens the same PDF in a new tab: print it from there."
2. Press **Download PDF**.
- **Expected:** a file is saved, named `Full POA - Sam MT S55 <time> - <today as YYYY-MM-DD>.pdf`. The page stays as it was; no new tab.
3. Open the file.
- **Expected:**
  - It's a PDF (Chrome's PDF viewer; you can select its text), about 2 to 4 pages.
  - **Every page**, at the top: `Sam MT S55 <time> · Date of birth 17 May 1960 · NHS number <number or —> · Hospital number <number>` (the hospital number part only if the episode has one), with a thin line under it.
  - **Every page**, at the bottom, above a thin line: `Full POA · Generated <today's date, time> by Cara Clinician` on the left and `Page 1 of N`, `Page 2 of N` … on the right, N being the number of pages.
  - Page 1 starts with "Hospital A1" and the large title **Full POA**, then the blocks in this order: Patient details, Status and ASA, Observations, Assessments and scores, General notes, Question Set summary, Corrections, Tasks, Files list (no Sign-off footer: it was removed on 21 Nov).
  - The content matches the screen's document (the same values), black on white: no buttons, tabs, chevrons, links (no underlined or blue text), badges or shadows.
  - Corrections is a table with the header row Question Set | Question | Patient answered | Now, and the answer you changed in setup step 4.
  - The validated Question Set's changed note ends "(Changed by clinician)", and below it "Changed by the clinician on <page>" lists the change.
  - Files list shows the file you added **by its name** only (with its size and who added it), never the file itself.

**T-02: no block is cut badly across pages**
1. In the same PDF, look at each page break.
- **Expected:** a short block (Patient details, Status and ASA, Observations, Assessments, a short Question Set summary, Files list) is never split: if it doesn't fit at the bottom of a page, it starts on the next page whole (leaving space at the bottom of the earlier page is expected). A heading is never alone at the bottom of a page. No single line, note, label-and-value row or table row is cut in half.

**T-03: Print opens the same PDF in a new tab**
1. On the Full POA document, press **Print**.
- **Expected:** a new tab opens; it may show "Preparing the PDF…" for a moment, then the PDF in Chrome's viewer, with the same pages as T-01 (a newer "Generated" time). The document's own tab is unchanged.
2. In the new tab, press the viewer's printer button.
- **Expected:** Chrome's print dialog; its preview shows the PDF's pages, A4, with no web address or date added by the browser at the page edges beyond the PDF's own header and footer. (Mark Blocked if your tools can't open the dialog.)
3. Close the tab.

**T-04: a short template fits on one page**
1. Back on the test episode, **Documents → Anaesthetist summary → Download PDF**, and open the file.
- **Expected:** one page if its content fits (if the Question Set summary is long, it may run on: then say how many pages and whether any block was split): header with the patient; Hospital A1 and the title **Anaesthetist summary**; Patient details (name, hospital number, NHS number, date of birth, age, procedure, planned date, anaesthetic, no mobile, consultant or POA date), Status and ASA, Observations, Assessments and scores, Question Set summary; footer "Anaesthetist summary · Generated … by Cara Clinician" and "Page 1 of 1".

**T-05: only the template's blocks, in its order**
1. As **Ada**, **Templates → New template**, name `MT S55 letter <time>`, for every hospital → **Create**. Add **General notes** and **Tasks**; move **Tasks** up above Patient details; **Save**.
2. As **Cara**, on the test episode: **Documents → MT S55 letter … → Download PDF**, open it.
- **Expected:** the blocks Header, Tasks, Patient details, General notes, in that order. No Status and ASA, Observations, Assessments, Question Set summary, Corrections or Files list, and no sign-off lines. The footer names `MT S55 letter <time>`.

**T-06: letters any name may have, and symbols**
1. As **Cara**, **New episode** → a new patient: first name `Łukasz`, surname `Żółć-O'Brien MT S55 <time>`, date of birth `01/02/1975`, an email, the **Demo pre-op HQ** → **Create**.
2. On its POA Summary, **General notes → Add comment:** `BMI ≥ 35 → refer; ✓ consent signed; 5–10 mg; “quoted”`.
3. **Documents → Full POA → Download PDF**, open it.
- **Expected:** the name prints exactly (Ł, Ż, ó, ł, ć, the apostrophe and hyphen) in the page header and Patient details; the comment prints exactly, with ≥, →, ✓, the en dash and the curly quotes; no empty boxes or wrong letters.

**T-07: long values wrap in their column**
1. As **Cara**, **New episode** → a new patient with a long name: first name `Maximiliana-Alexandrina`, surname `Featherstonehaugh-Cholmondeley-Worthington MT S55 <time>`, date of birth `03/03/1950`, email, the **Demo pre-op HQ** → **Create**.
2. On the POA Summary, **General notes → Add comment:** a long line, about 400 characters (e.g. paste "The patient reports intermittent chest discomfort on exertion over the past three months, relieved by rest, with no previous cardiology review; GP letter requested; plan to discuss with the anaesthetist before listing and repeat the ECG at the next appointment. " twice).
3. On the episode page, **Observations → Add a reading:** Height `165`, Weight `78`.
4. **Documents → Full POA → Download PDF**, open it.
- **Expected:**
  - the long name wraps within the page in the page header and in Patient details' value column (the label column stays put);
  - the long comment wraps within the page margins;
  - Observations' **Hospital BMI** row: the label on the left, the value (e.g. "28.7 (measured <date>, <time>)") in the value column, wrapping there if needed, not under the label;
  - nothing runs off the right edge or overlaps the footer.

**T-08: a long document runs onto more pages, and the table header repeats**
1. On the test episode's POA Summary, add 30 or more short comments to General notes (e.g. `Note 1`, `Note 2` …; quicker: one long comment with many lines is *not* the same, use separate comments). *If this is too slow, 20 is enough to pass a page.*
2. **Documents → Full POA → Download PDF**, open it.
- **Expected:** General notes runs from one page onto the next; each note (its text and the grey "who, when" line under it) stays together; every page still has the header and the footer with the right "Page N of M".

### Fixes from test report 1

**T-19: A character the PDF's font can't draw (X-1).**
1. As Cara, on any Hospital A1 episode's POA Summary, General notes → Add comment: `Patient happy with plan 😀 thumbs up 👍 end, star ⭐ end, family 👨‍👩‍👧 end`.
2. Documents → Full POA → Download PDF, and open the file.
3. **Expected:** the comment reads `Patient happy with plan 😀 thumbs up � end, star � end, family � end`. 😀 is in the font, so it prints. Each emoji the font lacks is **one** "�" mark (the family too). Every word after one is readable, and nothing is drawn over the next word. The screen still shows the emoji themselves.
4. As Ada, make a template named `MT letter 🩺` (any blocks), then open it on the same episode and Download PDF. **Expected:** the title and the footer read `MT letter �`, followed by ` · Generated …`, with nothing drawn over the " · ".

**T-20: The header keeps each label with its value (C-1).**
1. On an episode whose patient has a long name (e.g. T-07's), Download PDF of Full POA.
2. **Expected:** where the header wraps onto a second line, it wraps between the parts (after a " · "), never inside one. So "NHS number —" and "Date of birth 3 March 1950" each stay on one line. A very long name may still wrap between its own words.

**T-21: There's no sign-off block any more (Rahul, 21 Nov).**
1. As Ada, Templates → New template (any name): open **Add a block**.
2. **Expected:** it offers Header, Patient details, Status and ASA, Observations, Assessments and scores, Tasks, General notes, Question Set summary, Corrections and Files list, but no **Sign-off footer**.
3. Open Preopsis's "Full POA", "Anaesthetist summary" and "GP letter" on an episode (Documents), and Download PDF of one. **Expected:** no Sign-off footer heading and no Name, Signature or Date lines, on screen or in the PDF. Templates made before (e.g. test report 1's "MT S55 …" ones, retired) no longer list it either.

**T-22: A header of three lines clears the page (test report 2, X-1).**
1. As Cara at Hospital A1, make a patient (New episode) with first name `Wolfeschlegelsteinhausenbergerdorff-Maximiliana-Alexandrina-Konstantina-Bartholomea`, surname `Featherstonehaugh-Cholmondeley-Worthington-Montgomery MT <time>` and hospital number `H55-EXPLORE-<time>-LONGHOSPNUMBER`.
2. Documents → Full POA → Download PDF, and open it.
3. **Expected:** the page header wraps onto three lines on every page. On page 1, "Hospital A1" and the title start below the header's rule with a clear gap, as on a short name's PDF. On page 2 and later, the first block's heading or note does too. Nothing is drawn on or through the rule.

**T-23: No hyphen added inside a long name (test report 2, X-2).**
1. The same PDF as T-22.
2. **Expected:** the header and Patient details print the name exactly as typed. Where a line breaks inside the name, it breaks after one of the name's own hyphens (e.g. "…Worthington-" then "Montgomery"), never inside a word with an added hyphen (not "Worthingt-" / "on"). A long hospital number may break after its own hyphen too.

**T-24: A long table runs on; the page isn't squeezed (verification 1, V-1).**
1. No seeded HQ has a medication list, so first, as Alex Author: Questionnaires → New questionnaire `MT S55 medicines <time>`; in its Question Set, add content → **Medication**; publish.
2. As Cara, make a Hospital A1 episode on it, then **Fill in for the patient**: add **40 medicines** (any names, e.g. `Medicine 1` … `Medicine 40`, each with a dosage and frequency), then send. Validate that Question Set.
3. Documents → Full POA → Download PDF, and open it.
4. **Expected:** the medicines table runs over as many pages as it needs. Its header row repeats at the top of each page it continues on, and no row is cut. **Every page** has the patient header and the footer ("Full POA · Generated … by Cara Clinician", "Page N of M"). No text is squeezed onto the table's lines, and there's no page with only the header and footer. **A page never ends with the question's heading or the table's header row and no medicine under it**: they move to the next page together with at least Medicine 1. **Each page's part of the table is a closed box**: a line above the header row, the side lines stopping at that page's last row, nothing hanging below it.

**T-25: Preopsis's default document survives a rename (verification 1, V-2).**
1. As Sam Superadmin, open the console's document templates and rename Preopsis's **Full POA** to `Full POA (MT <time>)`. Save.
2. As Ada, Settings → Documents → Default document (trust, and Hospital A1 with "Use the trust's setting" unticked). **Expected:** "None chosen: Preopsis's “Full POA (MT <time>)”".
3. As Cara, on any A1 episode's POA Summary, press Print. **Expected:** it opens `Full POA (MT <time>)`, and Documents marks it "(default)".
4. As Sam, make a **new** Preopsis template named `Full POA`. **Expected:** Cara's Print still opens `Full POA (MT <time>)`, not the new one. (A2 may then be offered the new one in Documents, like any of Preopsis's templates.)
5. **Clean up:** a retired template can't be renamed, and still holds its name. So first rename the new `Full POA` to something else (e.g. `Full POA spare MT <time>`), then retire it, then rename `Full POA (MT <time>)` back to `Full POA`.

**T-26: The Documents list order (verification 1, V-4).**
1. As Ada, Templates → New template for **Hospital A1 only** named `Zebra summary MT <time>`, and another named `Éclair summary MT <time>`.
2. As Cara, on an A1 episode, open Documents. **Expected:** the list reads `Éclair summary …`, `Full POA (default)`, `Zebra summary …` (alphabetical, É with E), not with Éclair last.
3. **Clean up:** retire both.

### Recording each print

**T-09: the audit log shows who printed which document for which episode**
1. As **Ada**, top bar → **Audit**. Apply no filters (or filter by Who: Cara Clinician).
- **Expected:** one row for each Print and Download PDF pressed above, newest first, each with Action **Printed or downloaded “Full POA”** (or the template's name), Who **Cara Clinician**, Hospital A1, and the test episode's patient. Pressing Print with the tab then closed still counts (the row means "asked to print").
2. **Export CSV**, open it.
- **Expected:** the same rows, the Action column naming the template.
- **Expected (both):** no General notes line about printing on the episode.

### The POA Summary's Print and the default document

**T-10: Print opens the default document (Full POA until one is chosen)**
1. As **Cara**, open the test episode's **POA Summary**.
- **Expected:** top right, **Documents** and **Print**. Nothing else changed on the page (both tabs, the Accordion sections, Add comment, the ASA grades).
2. Press **Print**.
- **Expected:** the address changes to `/episodes/<id>/documents/<id>`, the **Full POA** document, with Download PDF and Print. (It doesn't print by itself.)
3. Press the browser's **Back**.
- **Expected:** back on the POA Summary.
4. Press **Documents**.
- **Expected:** "Full POA" is marked **(default)**.

**T-11: change the default in Settings, and it follows**
1. As **Ada**, **Settings**. Under **Documents**, "Default document": untick "Use Preopsis's default", choose **GP letter (Preopsis's)** → **Save the trust's settings**.
- **Expected:** saved; the field shows GP letter.
2. As **Cara**, the test episode's **POA Summary → Print**.
- **Expected:** opens **GP letter**. Documents marks "GP letter (default)".
3. As **Ada**, Settings for **Hospital A1**: untick "Use the trust's setting" under Default document, choose **Anaesthetist summary (Preopsis's)** → Save.
4. As **Cara**, POA Summary → **Print**.
- **Expected:** opens **Anaesthetist summary** (the hospital's own choice wins over the trust's).
5. As **Val** (Hospital A2), open any A2 episode's POA Summary → **Print** (create one with New episode if A2 has none).
- **Expected:** opens **GP letter** (A2 follows the trust).

**T-12: what the field offers**
1. As **Ada**, **Templates → New template** `MT S55 A2 only <time>`, **For: Hospital A2** → Create → Save.
2. **Settings**, the trust's Default document: open the list.
- **Expected:** "None chosen: Preopsis's “Full POA”", Preopsis's three (each marked "(Preopsis's)"), and the trust's every-hospital templates (e.g. MT S55 letter …). **Not** MT S55 A2 only.
3. Settings for **Hospital A1**: the list.
- **Expected:** as step 2; still not MT S55 A2 only.
4. Settings for **Hospital A2**: the list.
- **Expected:** also **MT S55 A2 only**.

**T-13: a retired default falls back to Full POA**
1. As **Ada**, Settings for **Hospital A1**: Default document **MT S55 letter …** → Save.
2. As **Cara**, POA Summary → **Print**: opens MT S55 letter.
3. As **Ada**, **Templates** → **Retire** MT S55 letter.
4. As **Cara**, POA Summary → **Print** again.
- **Expected:** opens **Full POA**. Documents marks Full POA "(default)"; MT S55 letter isn't listed.
5. As **Ada**, Settings for Hospital A1.
- **Expected:** Default document shows "A retired template: Preopsis's “Full POA” is used".

**T-14: Full POA stays available beside a hospital's own templates**
1. As **Ada**, Settings: put both Hospital A1 and the trust back to the default ("Use the trust's setting" for A1; "Use Preopsis's default" for the trust) → Save each.
2. As **Ada**, **Templates → New template** `MT S55 A1 only <time>`, For: Hospital A1 → Create → Save.
3. As **Cara**, test episode → **Documents**.
- **Expected:** MT S55 A1 only, the trust's active every-hospital templates, and **Full POA (default)**; not Anaesthetist summary or GP letter (a hospital with templates of its own is offered Preopsis's default only).
4. POA Summary → **Print**: opens Full POA.

### Refusals

**T-15: who may change the default**
1. As **Cara**, **Sue Super** and **Alex Author**: look for **Settings** in the top bar, and open `http://localhost:3000/o/<trust A id>/h/<A1 id>/settings` (copy the start of the address from any page).
- **Expected:** no Settings link; the address says only the trust's admins can change its settings.

**T-16: another hospital's or trust's document**
1. As **Cara**, open the test episode's Full POA document and copy its address.
2. Sign in as **Val** (Hospital A2), paste the address and change `/h/<A1 id>/` to `/h/<A2 id>/` (A2's id from Val's own Episodes address).
- **Expected:** "Episode not found" (or similar); no PDF buttons that work on the episode.
3. Sign in as **Max Multi**, pick **Trust B**, paste the original address.
- **Expected:** not found; nothing about the patient shows.

**T-17: a retired template's document**
1. As **Ada**, retire **MT S55 A1 only** (Templates).
2. As **Cara**, open its document's old address (from T-14, Documents → it, before retiring; or retire after copying the address).
- **Expected:** "This template isn't available here"; no Download PDF or Print.

### Reload, deep links and Back

**T-18: reload and back**
1. On a document page, press **Download PDF**; then reload the page.
- **Expected:** the document draws again with its buttons; pressing **Download PDF** again saves another file.
2. From the episode page: Documents → Full POA → browser **Back**.
- **Expected:** back on the episode page.

## Regression (earlier sessions)

**R-01 (S54): the template editor and preview** — as Ada, Templates → Edit any trust template: add a block, move it, change an option; the preview follows; Save; reload keeps it.
**R-02 (S54): the screen document** — the test episode's Full POA *page* (not the PDF) still shows every block as before, with the hospital name and title.
**R-03 (S27, S50): the POA Summary's links and files** — on the POA Summary, click an answer: Validate opens at that question, Back returns. In Files, **Download** still downloads the file (it has no "sj-no-print" any more, nothing else changed).
**R-04 (S44b): the anaesthetist's ASA grade** — POA Summary → Add grade works, and Entered in error with a reason.
**R-05 (S11): the audit page** — other actions (Opened an episode, Added a note) still show with their own labels.

## Out of scope (don't report)

- Saving, storing or sending a PDF anywhere (email, the patient's files, a GP system); a server-made PDF.
- The patient printing anything; print layouts for Validate or the editor.
- Printing the web page itself with the browser's own Print (Ctrl+P / ⌘P): it's no longer a supported way to print; use the document's Print.
- The made-up content of "Anaesthetist summary" and "GP letter" (a clinician checks it before go-live).
- Safari (Rahul checks it by hand), and the real print dialog if your tools can't open it.
- **Known and accepted, or already in `docs/pending.md`** (from earlier reports; note only if it gets worse):
  - space left at the foot of a page because the next block, which fits on one page, moved whole, even when the gap looks big enough (reports 3 and 5);
  - a page holding only a short block or two, such as Tasks and Files list, for the same reason (report 3);
  - a long word with no hyphen broken inside the word with nothing added (report 3);
  - a name in a script the PDF's font lacks (e.g. Chinese) printing as one "�" (Rahul, 27 Nov);
  - Enter not submitting "New template" (S54; reports 4 and 5);
  - the console's Document templates list not marking Preopsis's default (report 4);
  - Print's tab failing to reload after a minute (its PDF address is freed; press Print again) (report 4);
  - a long hospital number crowding the episode page's details card (not S55; report 3);
  - General notes with future dates from reminder jobs run by the journeys with a moved clock (not S55; report 5).
