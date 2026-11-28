# S55: answers (Rahul, 20 Nov 2026, asked at the start of `/build-session S55`)

1. **How the PDF is made: a real PDF built in the browser with React-PDF (`@react-pdf/renderer`, MIT).** *Not the brief's recommendation* (the browser's own print of a page laid out for paper). Rahul's words: "we don't want HTML in the PDF and it should be a proper PDF, without any HTML thing in it." Asked again with the options laid out, he chose React-PDF:
   - the browser builds the PDF file itself (no HTML is printed), the same file in Chrome and Safari;
   - every page has the patient's header and the footer, with "Page N of M" in every browser;
   - **Download PDF** saves the file; **Print** opens the same PDF for the browser to print;
   - no server and no new service; the library loads only on the document page;
   - each block is drawn a second time for the PDF (the screen keeps S54's view).
   This agrees D-3 in this form: the PDF is made in the browser (not by the browser's print of a web page); a server-side PDF stays for later, when PDFs must be stored or sent.
2. **The POA Summary's Print button: (a), it opens the hospital's default document** (the hospital setting `documents.default`; Preopsis's "Full POA" until an admin chooses one). The old print of the web page goes.
3. **A record of each print: (a), one audit row** (`document.print`: who, when, which episode and template) when a clinician presses Print or Download PDF. No General notes line. The row means "asked to print".
4. **Paper size: (a), from country config** (`PAPER_SIZE`, A4 for the UK), sent by `GET /api/config`.
