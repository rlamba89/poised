# S55: Documents on paper, and the POA Summary's PDF

**Plan:** C9 ([c9-documents-proms.md](../../plans/c9-documents-proms.md)), part 2 of 6.
**Requirements:** DOC-02, D-3 ([saas-requirements.md](../../saas-requirements.md) §0, §8); the POA Summary's print-designed PDF (Rahul, 24 Oct; decisions.md).
*Local phase: runs on Rahul's Mac only. No AWS, and no real email or SMS.*

**Depends on:** S54 verified.

**What exists today:**
- **S54's document page:** a template's blocks for an episode, on screen.
- **The POA Summary's Print button** calls `window.print()` on the web page (`PoaSummary.tsx:90`). The print CSS hides only `.sj-no-print` and the header (`apps/web/src/globals.css`).
- **Known print faults** (pending.md): the printout includes screen-only controls (Add comment, the two tabs, the section chevrons), and the Hospital BMI value wraps and sits left of its column.
- **D-3 is still marked *Proposed*:** browser print first; a headless-Chromium Lambda later, when PDFs must be stored or sent.

**Ask Rahul first:**
1. **How the PDF is made** (D-3).
   - (a) **The browser's own print** ("Save as PDF"), from a page laid out for paper. No new service.
   - (b) A server-side renderer now (a headless-Chromium Lambda).

   **Recommended: (a).** Nothing stores or sends a PDF yet, which is the only thing (b) adds. Saying yes agrees D-3.
2. **The POA Summary's Print button.**
   - (a) **It opens the hospital's default document** (a hospital setting, `documents.default`; the platform's "Full POA" until one is chosen) in its paper layout. The old print of the web page goes.
   - (b) Both stay: Print (the web page) and Documents.

   **Recommended: (a).** The 24 Oct decision was that the web page's print isn't good enough.
3. **A record of each print.**
   - (a) **One audit row when a clinician presses Print or Download** (`document.print`: who, when, which episode and template). No General notes line.
   - (b) Nothing beyond the audited read of the episode.

   **Recommended: (a).** A printed document is patient data leaving the system, and the trust will ask who printed it. We can't know whether the browser's dialog was then cancelled, so the row means "asked to print".
4. **Paper size.**
   - (a) **From country config** (`PAPER_SIZE`, A4 for the UK), sent by `GET /api/config`.
   - (b) A4 always.

   **Recommended: (a).** A-20: a new country must be config, never a code change.

## Build

- **The paper layout** (web, print CSS on the document page; no new library):
  - question 4's page size, with margins;
  - **every page's header:** the patient's name, date of birth and identifier, so a loose page can be matched;
  - **every page's footer:** the template's name, the generated date and time, who generated it (DOC-02), and "Page N of M" if the browser's CSS supports it (check Chrome and Safari; else "Page N");
  - a block doesn't split across pages where it can fit on one; a table's header row repeats;
  - black on white, with no shadows, tabs, chevrons or buttons; a link prints as its text;
  - a file is listed by name only (A-14).
- **The document page** gets **Print / Download PDF**: it posts question 3's row, then calls `window.print()`. A short line says how to save as a PDF.
- **The POA Summary** (question 2): its Print button opens the default document. Remove the old print rules that nothing uses now, and close the two print faults in pending.md.
- **Route:** `POST …/episodes/{eid}/documents/{tid}/printed`, `audited`, with the five integration cases. A template the hospital may not use is a 404.
- **`documents.default`** (question 2): a hospital setting, changed in Settings by an admin; a retired or missing template falls back to the platform's.
- **E2E:** **J14 completes.** Ada builds the template (S54). Cara opens it and downloads the PDF (Playwright's `page.pdf()` in Chromium, with the print layout). The PDF's text holds the chosen blocks' headings in order, the template's name, today's date and "Cara Clinician", and none of the unchosen blocks. The POA Summary's Print opens the default document.
- **Docs:** saas-requirements §0 (D-3 agreed, if question 1 is (a)), CLAUDE.md, decisions.md, pending.md (the two print items closed).

## Not in this session

- A server-side PDF, and storing or sending one (email, the patient's Files, a GP system).
- The patient printing anything.
- A print layout for Validate or the editor.

## Manual test focus

1. Print a "Full POA" for an episode with many Question Sets: every page has the patient's header and the footer; no block is cut badly; nothing from the screen's controls shows.
2. Save it as a PDF from Chrome and from Safari, and open the file: the page size, margins and page numbers are right.
3. A short template ("Anaesthetist summary") fits on one page.
4. The audit log shows who printed which document for which episode.
5. The POA Summary's Print opens the hospital's default document; change the default in Settings and it follows.
6. Long values: a long name, a long General notes line and the Hospital BMI don't wrap badly or overflow.
