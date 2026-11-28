# S55 build notes: documents on paper, and the POA Summary's PDF

Builder, 20 Nov 2026 (`/build-session S55`, with Rahul).

## Answers (Rahul, 20 Nov; [answers.md](answers.md))

1. **The PDF is a real PDF made in the browser with React-PDF** (`@react-pdf/renderer` 4.9.0, MIT), not the browser's print of a web page. *Not the brief's recommendation.* Rahul: "we don't want HTML in the PDF; it should be a proper PDF." D-3 is agreed in this form.
2. **The POA Summary's Print opens the hospital's default document** (`documents.default`, else Preopsis's "Full POA"). The old web-page print goes.
3. **One audit row per Print or Download PDF** (`document.print`), no General notes line.
4. **Paper size from country config** (`PAPER_SIZE`, A4 for the UK).

## What was built

| Step | Where | Tests |
| --- | --- | --- |
| `PAPER_SIZE` (A4 or LETTER) in Go's config, required in strict mode, sent as `paperSize` by `GET /api/config`; `paper_size` in `infra/countries.py` (uk-qa: A4), passed to the Lambdas | `internal/config`, `infra/countries.py`, `infra/api_stack.py` | `config_test.go` (defaults, a second country, strict, bad values), `TestConfig` (integration), `infra/tests` |
| The hospital setting `documents.default` (new kind `documentTemplate`, group "Documents"), checked on save: a template there may use (Preopsis's active ones, the trust's for every hospital, or, for one hospital, its own) | `internal/settings`, `httpapi/trust_settings.go` (`checkDocumentTemplates`, `settingsView.documentTemplates`) | `settings_test.go`, `TestDefaultDocument` |
| The default document: the hospital's list (`GET …/h/{hid}/document-templates`) always holds it, marked `default: true`; chosen → Preopsis's "Full POA" (`document.DefaultName`) → the first offered | `httpapi/document_templates.go` (`hospitalTemplates`, `defaultDocument`), `db/queries/documents.sql` | `TestDefaultDocument`, `TestHospitalDocumentTemplates` (updated), `TestTheDefaultDocumentIsFullPOA` |
| `POST …/episodes/{eid}/documents/{tid}/printed`, audited `document.print`; 404 for a template the hospital may not use; the row names the template (migration 00043: `audit_log.document_template_id`); the Audit page and CSV say "Printed or downloaded “Full POA”" | `httpapi/document_templates.go` (`documentPrinted`), `audit.go`, `router.go` | `TestDocumentPrinted` (the five cases, and the row) |
| The paper model: each block's parts, what stays on one page, the page header and footer lines, the file name | `apps/web/src/features/documents/paper.ts` | `paper.test.ts` (16, with test report 1's fixes) |
| The PDF itself (React-PDF, DejaVu Sans embedded): header and footer on every page, "Page N of M", tables whose header row repeats | `DocumentPdf.tsx` | `DocumentPdf.test.tsx` (a real PDF, A4 / Letter, a long one runs on) |
| Download PDF and Print on the document page | `PdfButtons.tsx`, `DocumentPage.tsx` | J14 |
| The POA Summary's Print opens the default document; Documents marks "(default)"; the old print CSS and every `sj-no-print` removed | `PrintButton.tsx`, `PoaSummary.tsx`, `DocumentsButton.tsx`, `globals.css` | J14, J5 |
| Settings: the "Default document" field | `features/settings/documentChoices.ts`, `SettingsPage.tsx` | `documentChoices.test.ts` (4) |
| J14 completes: Cara downloads the PDF; pypdf reads its text (template name, the chosen headings in order, the unchosen absent, today's date, "Cara Clinician", the patient and the footer drawn on every page); Print opens the same PDF; two audit rows naming the template; the POA Summary's Print opens the default | `e2e/journeys/test_j14_documents.py`, `e2e/requirements.txt` (pypdf 6.21.4) | |

## Differences from the brief and the plan

- **React-PDF instead of print CSS** (answers 1). So there are no "print rules" on the document page: the PDF is drawn from `paper.ts`'s parts by `DocumentPdf.tsx`. The screen keeps S54's view. "Page N of M" works in every browser, because the browser doesn't lay the pages out.
- **J14 downloads the real PDF and reads it with pypdf**, instead of Playwright's `page.pdf()` (which prints the web page, no longer what's printed). pypdf is pinned in `e2e/requirements.txt`; run `make e2e-setup` once to install it.
- **The default document is always in the hospital's list**, even beside the hospital's own templates (S54 offered Preopsis's only to a hospital with none). Otherwise Preopsis's "Full POA", the default until an admin chooses one, couldn't be opened at a hospital with its own templates. S54's `TestHospitalDocumentTemplates` now expects "Full POA" beside them.
- **The page header also names the hospital number** (beside the name, date of birth and identifier), when there is one.

## Decided by the builder

- **Font: DejaVu Sans, embedded** (`dejavu-fonts-ttf` 2.37.3, a free licence). PDF's built-in fonts have only Western European letters ("Łukasz" would print wrong), and Noto Sans (tried first) has no "≥", "≤", "→" or "✓", which clinical notes use ("BMI ≥ 35"). React-PDF embeds only the letters used, so a PDF is about 30 KB; the two font files (about 1.4 MB) load only when a PDF is made.
- **What stays on one page:** a block estimated at up to 45 lines (`FITS_ON_A_PAGE`) is never split; it moves to the next page whole. A longer one runs on, but each summary, note, label-and-value row and table row stays whole, a heading stays with what follows it, and a table's header row repeats on every page. The estimate counts lines and characters; it's a rule of thumb, not a measurement.
- **Print opens a new tab, opened on the click** (a tab opened after the PDF is made would be blocked as a pop-up), showing "Preparing the PDF…" until the PDF replaces it. The browser's PDF viewer prints it. If the browser blocks the tab anyway, the page says so and suggests Download PDF.
- **The POA Summary's Print goes to the default document's page**; Print or Download PDF there makes the PDF. It doesn't print at once: a new tab needs the click on that page.
- **Order of a press:** the audit row first, then the PDF. If the row can't be written, no PDF is made. If the PDF then fails, the row stays ("asked to print").
- **No PDF without the paper size** (the config not loaded): the page says to reload, rather than guess a country's paper.
- **The fallback** when the chosen default is retired or gone: Preopsis's "Full POA"; if that's retired too, the first template the hospital is offered, so Print still opens something.
- **The setting is on the trust's Settings page** (whole-trust admins), as every hospital setting is. A hospital admin builds templates (S54) but can't choose the default.
- **A refused print** (404) is recorded as every audited route's refusal is, without a template.
- **A React-PDF bug:** a footer laid out as a row holding the page number is drawn far below the page (found by rendering a real PDF). The page number now sits at the right on its own. J14 checks every page's header and footer are drawn on the page.
- **The local dev servers:** a `make dev` from 19 Nov 16:40 was still running old code on :3000. I left it alone and ran my own copy on :8081 / :3001 for the journeys; I stop it before handing over. **Restart `make dev`** before testing (migration 00043 and the new routes).

## For Rahul: the TypeScript to review

- `paper.ts` (pure, no React): `paperBlocks` turns each document block (S54's `documentBlocks`) into parts: lines, label/value rows, items, a table, or sign-off lines. It also works out which parts are short enough to keep on one page. `pageHeader`, `pageFooter` and `pdfFileName` make the header and footer lines and the file name.
- `DocumentPdf.tsx`: React-PDF's `<Page>`, `<View>` and `<Text>` are a page, a box and a line of text. `fixed` repeats an element on every page; `wrap={false}` keeps it on one page.
- `PdfButtons.tsx`: on a press it posts the audit row, loads `DocumentPdf.tsx`, makes the file, then saves it (Download PDF) or shows it in the tab it opened (Print).
- `PrintButton.tsx`: reads the hospital's list and opens the template marked default.
- `documentChoices.ts`: the Settings field's choices.

## Test results (20 Nov)

- `make lint`: passed.
- `make test`: Go passed; web 464, clinical 684, evaluate 25 Vitest tests passed; CDK 146 passed.
- `make test-integration`: all 34 packages passed.
- `make e2e` (against the new code on :3001): **129 passed, 5 skipped** (14 min). J14 passed headless and headed; in headed Chromium Print shows the PDF in the new tab (`blob:`), in headless Chromium (no PDF viewer) it saves the same file, which J14 accepts.

## Test report 1 (21 Nov): all 23 passed, 1 blocked (the real print dialog, a hand check)

No failures. Of the findings from exploring:
- **X-1 (Minor), fixed:** an emoji DejaVu Sans lacks (👍, 🩺; also a symbol such as ⭐) printed as garbage over the next word ("thumbs up =Md"). Cause: React-PDF draws a character its font lacks in its Helvetica fallback, which writes the character's low byte (👍's two halves came out as "=M"). Fix: before the PDF is drawn, `fitToFont` (`DocumentPdf.tsx`) asks the font which characters it has (fontkit, through React-PDF's `Font.getFont`). Then `paper.ts`'s `fitText` turns each run of missing characters into one "�": an emoji with a skin tone, or a family joined with zero-width joiners, is one mark. Invisible emoji selectors are dropped, and spaces and line breaks are kept. This covers the blocks, the header and the footer. Tests: `paper.test.ts` (4, with a made-up font), and `DocumentPdf.test.tsx`, which uses the real DejaVu Sans: it keeps "Łukasz Żółć-O'Brien", "≥ 35 → ✓" and "“a” – b", replaces 👍 ⭐ 🩺, and a PDF made with 👍 and 🩺 holds no Helvetica (it did before the fix). Checked by reading the PDF back with pypdf and looking at the page.
- **C-1 (Cosmetic), fixed:** the header broke inside "NHS number —". `pageHeader` now joins each label to its value with no-break spaces, so the header wraps only between the parts; the name keeps its spaces (a long name wraps between its words). Test: `paper.test.ts`.
- **C-2 (the "Sign-off footer" heading): the block is removed** (Rahul, 21 Nov, asked: "why do we need signoff?"; then chose "Remove the block"). The app records who did what, and every PDF page's footer says who made it and when. What changed:
  - `packages/clinical`'s `documents.ts`: the block list is ten, and Preopsis's three templates no longer hold it. Go's `list.json` and `defaults.json` were regenerated, `testdata/cases.json` refuses it, and Go's test counts ten.
  - **Migration 00044** takes it out of every saved template (Preopsis's included), keeping the other blocks in order with their options, and bumps each changed one's `revision`. A template left with no blocks is retired. Down does nothing. Tested by `TestRemoveSignOffMigration` (`internal/apitest`). Applied to the local database: 0 templates still hold it.
  - Web: the screen view (`DocumentView.tsx`), the paper model (`paper.ts`) and the PDF (`DocumentPdf.tsx`) no longer draw it.
  - J14 builds its template with Files list instead, and checks the editor doesn't offer the block.
  - DOC-01 in `saas-requirements.md` is updated, and so are CLAUDE.md and decisions.md.
  - Test plan: T-21 is new; T-01, T-02, T-04 and T-05 are updated.
- **C-3 (a near-empty last page): not changed.** It's the agreed rule: a block that fits on a page moves whole rather than splitting.
- **"None chosen" at a hospital (an observation):** working as intended. A hospital that picks "None chosen: Preopsis's “Full POA”" gets Full POA even when the trust chose another; "Use the trust's setting" follows the trust. The label says which.
- **Not S55's:** the 1.8 GB audit CSV (S11's "Listed episodes" rows naming every patient; worth a look before a real trust's log grows), the harmless 503 on the dev storage frame download, and the staff top bar at phone width.

The test plan adds T-19 (X-1), T-20 (C-1) and T-21 (no sign-off block) for the retest.

**After the fixes (21 Nov):**
- `make lint` passed.
- `make test` passed: web 471, clinical 685, evaluate 25, CDK 146, and Go.
- `make test-integration` passed, every package.
- J14 and J5 against `make dev`: 7 passed.
- **`make dev`'s Go API must be restarted:** the block list Go checks is built into it. Until then it still accepts a sign-off block on save. The database is already migrated.

## Test report 2 (27 Nov): all 16 passed, 1 blocked (the real print dialog, a hand check)

Report 1's fixes (emoji, header labels, no sign-off) all passed. From exploring:
- **X-1 (Minor), fixed: a header of three lines ran into the page** (its third line on "Hospital A1", its rule through "Files list" on page 2). Cause: the header was placed absolutely (`top: 24`) over a fixed top padding (58 pt) that fits one or two lines. Fix: the header is a `fixed` element in the page's flow (`paddingTop: 24`, the header's `marginBottom: 18`, so a one-line header looks as before), and each page's content starts below it, however many lines it takes. Test: J14's new **`test_a_long_name_prints_whole_in_a_header_that_clears_the_page`** makes a patient whose name wraps the header onto 3 lines, downloads Full POA (2 pages or more), and checks on every page that the header's last line is at least 18 pt above the content's first. It failed before the fix with the report's numbers (784.8 vs 775.5) and passes after.
- **X-2 (Minor), fixed: a hyphen was added inside a long hyphenated name** ("Worthingt-" / "on"). Cause: our hyphenation callback cut any word over 30 characters into 20-character pieces, and React-PDF draws a hyphen at every break between two pieces. Fix: `paper.ts`'s `wordPieces` breaks a word after its own hyphens. Only a run of over 30 characters with no hyphen (a reference in a narrow table cell) is cut, every 20 characters. It puts an empty piece between two pieces, which React-PDF treats as a break that adds nothing. A label joined to its value (the header's no-break spaces) is never cut. Tests: `paper.test.ts` (4), and the J14 test above, which checks the header holds the name exactly as typed. A rendered check shows "…Worthington-" / "Montgomery", and a 34-character reference that fits its line isn't cut.
- **X-3 (question): a name in a script the font lacks prints as one "�".** *Accepted for now* (Rahul, 27 Nov); fallback fonts or a warning are a go-live or new-country item in `pending.md`.
- **Not S55's**, added to `pending.md`: the template editor's unsaved-changes warning (S54), the patient name limit counting bytes (S13), and the audit CSV's size (S11). A near-empty last page is the agreed "move whole" rule (C-3).

The test plan adds T-22 and T-23.

**After the fixes (27 Nov):**
- `make lint` passed.
- `make test` passed: web 475, clinical 685, evaluate 25, CDK 146, and Go.
- J14 and J5 against `make dev`: 8 passed.
- No Go change, so `make test-integration` is unaffected (all passed on 21 Nov).

## Test report 3 (27 Nov): all 14 passed, none blocked

T-22 and T-23 (report 2's header fixes) passed, with the retest and regression cases. No new S55 findings from exploring:
- A 72-letter surname with no hyphen breaks inside the word in Patient details' narrow column, with nothing added. That's intended (`wordPieces`).
- A long hospital number crowds the episode page's details card. It's on screen and not S55's, so it went to `pending.md`.
- A near-empty last page is the agreed "move whole" rule.

No code change. **S55 is tested**; next is `/verify-session S55`.

## Verification 1 (27 Nov): needs fixes; all four fixed test-first

- **V-1 (must fix), fixed: a long table was kept on one page it didn't fit,** so React-PDF squeezed the page: no footer, overlapping rows, sometimes a blank extra page.
  - **Cause:** `paper.ts` counted a table row as one line of text (12.8 pt), but a drawn row is about 19.3 pt.
  - **Fix:** the estimate now counts what's drawn, from `DocumentPdf.tsx`'s styles:
    - a table row's padding and border (+0.55 of a line), including the header row;
    - a label-and-value row's gap (+0.15);
    - an item's gap (+0.25);
    - a dimmed line (0.85);
    - each group's gap (0.6) and heading (1.2);
    - a block's title and gap (2.7).

    `FITS_ON_A_PAGE` stays 45 lines. About 57 fit on A4 and 51 on Letter under a 3-line header, so there's slack for the estimate's error.
  - **Tests:** `DocumentPdf.test.tsx` gets a small reader for where React-PDF draws each piece of text on each page. It inflates each page's drawing with the standard `DecompressionStream` and follows `q`/`Q`/`cm`/`Tm` to each `TJ`. Every page must have its footer (2 pieces in the bottom margin) and some content. The cases:
    - 30, 40 and 44 corrections, where 40 now takes 2 pages;
    - 40 medicines;
    - each kind of part at the limit;
    - every corrections table from 25 to 44 rows, on A4 and Letter.

    They failed before the fix (no footer on page 1; a blank page 2). With the table-row allowance set to 0, they fail again.
- **V-2, fixed: Preopsis's default document was found by the name "Full POA"**, so a platform admin's rename broke the fallback.
  - **Fix:** migration 00045 adds `document_templates.platform_default`. Only Preopsis's own templates may carry it, and only one at a time (a check and a unique partial index). The migration marks Preopsis's "Full POA".
  - **The seed** marks "Full POA" (`document.DefaultName`) when nothing is marked, so the mark stays on a renamed template.
  - **The lookup:** `defaultDocument` reads `GetPlatformDefaultTemplate`, which replaces `GetPlatformTemplateByName`.
  - **Settings** gets `platformDefault` on each choice. The "None chosen" and "A retired template" labels name the marked template, or "the first template offered" when it's retired (`documentChoices.ts`).
  - Two active Preopsis templates both called "full poa" can't happen: the name index already refuses it.
  - **Tests:**
    - `TestPlatformDefaultMigration`: it marks the right one, refuses a second or a trust's, and Down removes the column;
    - `TestDefaultDocument`'s new subtest: a rename keeps the default, a new "Full POA" isn't it, and Settings marks it;
    - the seed test: one marked, "Full POA";
    - `documentChoices.test.ts`;
    - the existing tests mark their "Full POA" with `markPlatformDefault`, as the seed does.
- **V-3, fixed: Print's blob address was never freed.** The new `deliver.ts` (`deliverPdf`) shows the PDF in Print's tab or saves it, and frees the address 60 s later either way. Test: `deliver.test.ts`, with fake timers.
- **V-4, fixed:**
  - The comment now says `PdfButtons.tsx` loads `DocumentPdf.tsx`.
  - `ListHospitalTemplates` takes the default's id and includes it, so the list comes in the database's order. Go's byte-order re-sort, which put "Éclair" after "Zebra", is gone. Test: `TestDefaultDocumentInTheListsOrder`.

**For Rahul, the TypeScript:** `deliver.ts` is about 15 lines: make a `blob:` address, put it in the tab or a download link, and free it after a minute. The test helper `textHeights` reads the PDF itself; it isn't app code.

**After the fixes (27 Nov):**
- `make lint` passed.
- `make test` passed: web 481, clinical 685, evaluate 25, CDK 146, and Go.
- `make test-integration` passed, with no failures.
- Migration 00045 is applied locally, with "Full POA" marked.
- The journeys against the new code (my own copy on :8081 and :3001, now stopped): **129 passed, 1 failed, 5 skipped** (14 min). J14, J5 and the Settings journeys passed.
  - **The one failure:** `test_audit.py::test_bad_filters_say_so_and_never_leave_old_rows_on_screen`. The Audit page's first rows didn't appear within 15 s.
  - **Rerun alone, all 6 audit journeys passed** (78 s). The test just before it streams the whole trust's audit CSV, about 1.8 GB on this dev database (see `pending.md`), so the next page load was slow. It's flaky because of the database's size, not S55's code.
- **Restart `make dev`:** the Go API has new queries.

## Test report 4 (27 Nov): 12 passed, 1 failed (T-24's two table faults); both fixed test-first

T-25, T-26 and T-03 step 1 (verification 1's fixes) passed, with the retest and regression cases. T-24's long table now runs on, but where it breaks:
- **F-1 (Minor), fixed: a table's header row was left alone at the foot of a page,** with the question's heading and no row under it.
  - **Cause, from React-PDF 4.9's page splitting (`@react-pdf/layout`, `splitNodes`):**
    - a table's repeated header row (`fixed`) counts as something on the page, so React-PDF keeps the table started there even when its first row moves on;
    - `minPresenceAhead` never works on the first thing in a box: React-PDF won't break before it (`breakingImprovesPresence`). The old `minPresenceAhead` on each block's title and each part's heading did nothing, so **a block's title could also be left alone** (the new test showed it).
  - **Fix:** `paper.ts` gives each block and part a **`lead`**: about how many lines of it must start on one page, i.e. its heading with its first piece (a line, a row, an item, or a table's header row and first row; with a table, everything before it too). `DocumentPdf.tsx` puts an empty marker (`Keep`, a `<View minPresenceAhead>`) *before* each block and each later part, so React-PDF moves the lot to the next page unless that much fits. The dead `minPresenceAhead` props are gone.
- **F-2 (Cosmetic), fixed: the table's frame was broken at each page break** (no top line on a continued page; the left line running down to the bottom margin).
  - **Cause:** the frame's top and left lines belonged to the table's own box. A split box loses its top line, and its part on a page is as tall as the space left.
  - **Fix:** each row draws its own left and bottom lines, and the header row its top line too, so each page's part is a closed box.
- **Tests, `DocumentPdf.test.tsx`:** the PDF reader now also gives each piece of text's font (bold or not) and each line drawn (a border's path, `m`/`l`/`c` to `S`). Swept over 0–44 rows of observations before the table, so the table starts at every height:
  - a header row (≥ 3 bold pieces on one line) always has a row under it;
  - every side line starts and ends on a line across;
  - no page ends on a line that's all bold (a heading);
  - for 40 medicines, 50 corrections, and 30 notes (block titles);
  - a short table is a closed box.

  The sweep failed before the fix (F-1 at "header row at 80", F-2 at "side line ends at 54"). With `Keep` switched off, the header-row and title checks fail again. `paper.test.ts` checks `lead`. The sweeps render a few dozen PDFs each, so they have a 60 s limit (`SWEEP`): on a busy machine they ran past Vitest's 5 s default.
- **X-1, fixed: Settings' help line named "Full POA"** after a rename. Now: "Until you choose one, or if the one chosen is retired, it's Preopsis's default document." The box names the one in use. Test: `TestDefaultDocumentSetting`.
- **X-2:** T-25 step 5 reworded (rename the spare, then retire it).
- **X-3, X-4, X-5** went to `pending.md`:
  - the console's list doesn't mark Preopsis's default;
  - Enter doesn't submit New template (S54);
  - the Print tab can't be reloaded after a minute (V-3's fix; press Print again).

**For Rahul, the TypeScript:**
- `paper.ts`'s `lead`/`firstPiece` are small sums over the same per-part estimates as before.
- `Keep` in `DocumentPdf.tsx` is a 3-line component: an empty box with "keep N points of what follows on this page".

**After the fixes (27 Nov):**
- `make lint` passed.
- Web Vitest: **486 passed**.
- Go `internal/settings` passed.
- J14 and J5 against Rahul's `make dev`: J14 passed. J5's `test_the_suggested_asa_with_its_reasons_on_both_tabs` failed once (the episode page's suggested ASA line didn't appear in 15 s), then **passed alone** (19 s). It's not S55's code: the same slow dev database as the audit journey.

## Test report 5 (27 Nov): 11 passed, 1 failed (T-24: a heading one level up); fixed test-first

Report 4's fixes passed: the table breaks with its heading and first row (F-1), each page's part of it is a closed box (F-2), and the help line no longer names "Full POA" (X-1).
- **F-1 (Minor), fixed: page 1 ended with "Question Set summary", "Question Set 1" and "Validated answers"**, with the question and its table on page 2.
  - **Cause:** the block's lead was its title with its first part's first line, and that part (the set's name and whose answers) is only a heading. Its marker passed, then the next part's marker moved the question on, leaving the headings behind.
  - **Why the tests missed it:** "no page ends on a heading" looked only at the last line, and "Validated answers" is a small grey line, not bold.
  - **Fix:** a Question Set's name part is marked `intro` (`paper.ts`), and its lead is its whole height plus the next part's lead. So the block's title, the set's name, the question and the first row start a page together.
  - **Test:** the PDF reader also gives each piece's font size. A page's last bold line must have body text (9.5 pt, not bold) under it or beside it. Report 5's case failed with that ("the last bold line at 131.2"), and passes with the fix. `paper.test.ts` checks the intro's lead.
- **X-1 (a large gap before a block moved whole):** by design. A block estimated to fit on a page isn't split, and the estimate errs on the safe side (V-1 showed what an under-estimate does). No change.
- **X-3** (Enter in New template) is already in `pending.md`. **X-4** (future-dated reminder notes) comes from e2e runs moving the jobs' clock on the shared dev database; it's not S55's.

**After the fix:**
- Web Vitest: **486 passed**.
- `tsc` passed.
- J14 against Rahul's `make dev` passed (2 of 2).

## Test report 6 (27 Nov): all 11 passed, none blocked

Report 5's F-1 is fixed: in the 40-medicines Full POA, page 1 ends after General notes, and "Question Set summary", "Question Set 1" and "Validated answers" start page 2 with the question, "Validated by…", the header row and Medicines 1–32. No heading or header row is left alone at the foot of any page in the round's PDFs.
- **Found while exploring, all fine or known:**
  - the same table in the Anaesthetist summary starts mid-page when there's room, so the block moves only when it must (X-1);
  - a double-click on Download PDF saves one file and writes one audit row (X-2);
  - the future-dated reminder notes are already listed as known (X-3).
- No code changed after report 6. The last full run is report 5's (web Vitest 486 passed, `tsc`, J14 2 of 2); the verifier runs `make lint test test-integration` and `make e2e`.

## Hand checks for Rahul (a tester's tools can't do them)

- **H-1 Safari:** Download PDF saves the file; Print opens the PDF in a new tab, and printing from there works. Check the file in Preview: A4, the margins, "Page N of M".
- **H-2 The real print dialog** from Chrome's PDF viewer: the pages print as the PDF shows them (no browser header or web address added).

## Suggested commits (after verification)

1. `S55: PAPER_SIZE in the country config (Go, CDK)`: `internal/config`, `infra/`, `routers_integration_test.go`.
2. `S55: the default document setting and the printed route with its audit row`: migration 00043, queries, sqlc, `internal/settings`, `internal/document`, `httpapi` (templates, settings, audit, router) and their tests.
3. `S55: documents as a real PDF (React-PDF), Print and Download PDF, the POA Summary's Print`: `apps/web` (package.json, paper.ts, DocumentPdf.tsx, PdfButtons.tsx, PrintButton.tsx, settings, the print CSS removed) and its tests, `package-lock.json`.
4. `S55: J14 completes`: `e2e/`.
5. `S55: remove the sign-off block (Rahul, test report 1)`: `packages/clinical` (documents.ts and its test), `internal/document` (list.json, defaults.json, cases.json, its test), migration 00044 and `TestRemoveSignOffMigration`, `document_templates_integration_test.go`, the web's DocumentView/paper/DocumentPdf and tests, J14. (Or fold into commits 2–4.)
6. `S55: docs`: this folder, CLAUDE.md, AGENTS.md, decisions.md, pending.md, saas-requirements.md, plans, sessions README.
