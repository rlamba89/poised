# S55 verification

## Verification 2 (28 Nov 2026)

**Verdict: Verified.** Verification 1's four findings are fixed test-first, and so are the table and heading faults from test reports 4 and 5. Test report 6 passed all 11 cases. Every automated test passes, and the e2e journeys pass apart from one flaky audit journey that S55 doesn't touch and that passes alone. My browser checks hold. Nothing blocks a commit. The minor findings below went to `pending.md`.

### Verification 1's findings, rechecked

- **V-1 (a long table squeezed onto one page): fixed.**
  - `paper.ts` now estimates each part's real height: a table row is about 1.5 lines.
  - `DocumentPdf.tsx`'s `Keep` marker keeps a heading with its first piece.
  - Each table row draws its own frame lines.
  - `DocumentPdf.test.tsx` reads the drawn PDF: every page has its footer, no header row or heading is left alone, and each page's part of a table is a closed box. This is swept over 0–44 rows on A4 and Letter.
  - **My download:** Full POA for *Sam MT S55 Meds 1310* (40 medicines) is A4 (595×842), 3 pages. Every page has the patient header and "Full POA · Generated 28/11/2026, 13:09 by Cara Clinician · Page N of 3". The table breaks after Medicine 32, and its header row repeats on page 3.
- **V-2 (the default found by name): fixed.**
  - Migration 00045 adds `platform_default`, with a check (Preopsis's only) and a one-row unique index.
  - The migration's `UPDATE` can mark only one row, because names are unique in any case, retired ones included (00042).
  - The seed marks "Full POA" only when nothing is marked, so a rename keeps the mark.
  - Tests: `TestPlatformDefaultMigration`, and `TestDefaultDocument`'s rename case.
- **V-3 (Print's blob never freed): fixed.** `deliver.ts` frees the PDF's address after 60 s; `deliver.test.ts` tests it. As a result, the Print tab can't be reloaded after a minute. That's in `pending.md` (X-5).
- **V-4 (cosmetic): fixed.** The comment is corrected, and the list comes in the database's order (`TestDefaultDocumentInTheListsOrder`).

### Findings (all minor, none blocking; added to `pending.md`)

1. **Retiring Preopsis's default document leaves nothing marked, and nothing in the app can move the mark.** Hospitals without a choice then print the first template offered ([document_templates.go:186](../../../apps/api/internal/httpapi/document_templates.go#L186), [seed main.go:374](../../../apps/api/cmd/seed/main.go#L374)). This is documented behaviour, and only a platform admin can cause it. The fix belongs with the console's X-3: let a platform admin choose Preopsis's default.
2. **A hospital's own default, once retired, falls back to Preopsis's, skipping the trust's choice** that the hospital overrode ([document_templates.go:197](../../../apps/api/internal/httpapi/document_templates.go#L197)). That matches the brief ("falls back to the platform's") and the Settings help. **Question for Rahul:** should the trust's choice come first?
3. **`documents.default` stores an id exactly as it was sent** ([settings.go:363](../../../apps/api/internal/settings/settings.go#L363)). Go handles an uppercase or braced id fine, but the Settings page compares strings and would say "a retired template". Only a hand-made request can send one. The fix is to store `uuid.String()`.
4. **`test_audit.py`'s CSV journey takes `shown = rows.count()` before the list settles.** In my full run it failed with 20 against 22; it passed when rerun alone (6 of 6). This test isn't changed by S55. It's the second audit-journey flake in a row on this dev database (see verification 1).

**Review findings I checked and rejected:**
- **"The file name's date uses the browser's time zone but the footer uses the deployment's":** false. `formatDateTime` uses the browser's zone too, so the two agree.
- **"A bad hospital gets the template error instead of `hospitalNotHere`":** only the wording differs. The template lookup is scoped by `org_id`, so it can't read another trust's data.
- **Print's earlier error isn't cleared on a retry:** a success navigates away, and a second failure replaces the message. Cosmetic.
- **Print and the printed route read the whole template list:** a few queries on a button press, as in verification 1. Acceptable.

### Checklist

- **Scope, tests first, A-20, security and docs:** as in verification 1, plus the new tests above.
  - The A-20 grep shows only older comments (`lib/format.ts`, `patient/patient.go`), none from S55.
  - `repocheck` passes.
  - CLAUDE.md, decisions.md (27 Nov entries for verification 1 and test reports 4 and 5), pending.md, the C9 plan and both READMEs are updated.
- **Tenant isolation:** `ListHospitalTemplates`'s `default_id` comes only from `defaultDocument`, which reads through queries scoped by `org_id` and hospital, so no other trust's template can enter the list.

### Test results (28 Nov, my runs)

- **`make lint`:** passed.
- **`make test`:** passed.
  - Go passed, including `repocheck`.
  - Vitest: web **486**, evaluate **25**, clinical **685** passed.
  - CDK: **146** passed.
- **`make test-integration`:** passed, no failures.
- **`make e2e`** (against Rahul's `make dev`): **129 passed, 1 failed, 5 skipped** (16 min).
  - The failure was `test_audit.py::test_an_admin_finds_a_clinicians_actions_filters_them_and_exports_the_csv` (finding 4).
  - Rerun alone, `test_audit.py` passed **6 of 6**.
  - J14 and J5 passed.

### Browser spot-checks (Chrome, Rahul's `make dev`, as Cara Clinician at Hospital A1)

1. **The hospital's list:** Anaesthetist summary, **Full POA (default)**, GP letter. The default comes from the mark.
2. **`POST …/documents/{tid}/printed`:**
   - Full POA gives **204**.
   - Each of these gives **404**:
     - a retired trust template;
     - Hospital A2's own template;
     - a bad id;
     - Hospital A2's path;
     - a Trust B episode through A1's path;
     - Trust B's path;
     - the same path under `/api/p/`.
3. **Settings:** Cara's `PATCH` of `documents.default` gives **403**.
4. **The audit log:** one `document.print` row for each call that reached the route. The 204 names "Full POA"; the 404s name no template. The A2 and Trust B paths are refused before the route, by `requireHospital`.
5. **Download PDF** on the 40-medicines episode, checked as under V-1 above.

### Hand checks for Rahul (unchanged)

- **H-1 Safari:** Download PDF saves the file, and Print opens it in a new tab and prints. Open the file in Preview and check it's A4, with the margins and "Page N of M".
- **H-2 Chrome:** in the real print dialog from Chrome's PDF viewer, the pages print as the PDF shows them, with no browser header or web address added.

### Suggested commits

1. `S55: PAPER_SIZE in the country config (Go, CDK)`:
   - `internal/config` and its test;
   - `infra/` (`countries.py`, `api_stack.py`, tests);
   - `routers_integration_test.go`.
2. `S55: remove the sign-off block (Rahul, test report 1)`:
   - `packages/clinical` (`documents.ts` and its test);
   - `internal/document` (`list.json`, `defaults.json`, `testdata/cases.json`, `document.go` and its test);
   - migration 00044;
   - `migrations_integration_test.go`.
3. `S55: the default document setting, Preopsis's marked default and the printed route with its audit row`:
   - migrations 00043 and 00045;
   - `db/queries` (audit, documents) and the sqlc output;
   - `internal/settings`;
   - `httpapi` (`document_templates.go`, `trust_settings.go`, `audit.go`, `router.go`) and its tests (`printed_documents_integration_test.go`, `document_templates_integration_test.go`);
   - the seed and its test.
4. `S55: documents as a real PDF (React-PDF), Print and Download PDF, the POA Summary's Print`:
   - `apps/web`: `package.json`, the `documents/` files and their tests, `settings/` (`documentChoices`, `SettingsPage`), `admin/types.ts`, `PoaSummary.tsx`, `AnaesthetistGrades.tsx`, `FileDownload.tsx`, `globals.css`, `lib/config.ts`;
   - `package-lock.json`.
5. `S55: J14 completes; J5's Print`: `e2e/journeys/test_j14_documents.py`, `test_j5_poa_summary.py`, `e2e/requirements.txt`.
6. `S55: docs`:
   - this folder;
   - CLAUDE.md, `apps/web/AGENTS.md`;
   - decisions.md, pending.md, saas-requirements.md;
   - the C9 plan, both READMEs.

## Verification 1 (27 Nov 2026)

**Verdict: Needs fixes.** One finding must be fixed (V-1): a long table is squeezed onto one page, so the PDF loses its footer and its text overlaps. Everything else is sound: the brief is done (with Rahul's React-PDF answer), the route has its five cases, tenancy holds, nothing is hardcoded for the UK, the docs are updated, and every automated test passes.

### Findings, worst first

**V-1 (must fix): a long table marked "keep on one page" is squeezed. The PDF then loses its footer, its text overlaps, and it can add a blank page.**
- **Where:** [paper.ts:56](../../../apps/web/src/features/documents/paper.ts#L56) (`height` for a table), used by `unit`/`block`'s `keepTogether`, which [DocumentPdf.tsx:351](../../../apps/web/src/features/documents/DocumentPdf.tsx#L351) and [:360](../../../apps/web/src/features/documents/DocumentPdf.tsx#L360) turn into `wrap={false}`.
- **Cause:** a table row is counted as one line of body text (12.8 pt). Drawn, it's about **19.3 pt**: 3 pt padding top and bottom, plus the border. Because of this, a table of about 36–44 one-line rows is estimated at 45 lines or fewer (`FITS_ON_A_PAGE`), but it's taller than the page. React-PDF can't move such a block to the next page, so it shrinks the page's contents to fit.
- **Reproduced** (React-PDF itself, the session's `PaperDocument`, A4):
  - **40 correction rows:** one page with **no footer at all** (no template name, generated when or by whom, or "Page N of M", so DOC-02 fails). The title "Full POA" is struck through by its rule, because the header block was squeezed. See `verify-1-table-40-rows.png`.
  - **44 rows:** each row is squeezed to about 13 pt, so the text sits on the row lines. A second page follows with nothing but the header and footer. See `verify-1-table-44-rows.png`.
  - **30 rows:** fine (the block moves to page 2 whole).
- **Why it matters:** it breaks the brief's manual test focus 1 ("every page has the patient's header and the footer; no block is cut badly"). This can happen with real patients:
  - a medication list of about 36 or more items (a capture table: an elderly patient on many medicines);
  - a long Corrections table.
- **Fix, test-first:**
  1. A failing `DocumentPdf.test.tsx` case: Corrections with 40 rows, and a medication capture with 40 rows. Each must have "Page N of M" on every page, and no row drawn below the content area.
  2. Then either count a table row as its real height (about 1.5 lines), or simpler, never keep a table whole: its rows are already kept whole and its header row repeats.
  3. Check the other parts' margin too. For example, a label-and-value row is about 14.3 pt against the 12.8 pt estimated. The slack of 45 against about 57 lines covers it, but a test near the limit would show it.

**V-2 (minor, not blocking; to `pending.md` or fix now):**
- **What:** the fallback default document is found by the name "Full POA": `GetPlatformTemplateByName` ([document_templates.go:222](../../../apps/api/internal/httpapi/document_templates.go#L222), `document.DefaultName`).
- **Two ways it goes wrong:**
  - A platform admin can rename Preopsis's templates (S54's own test renames it to "Full POA document"). Every hospital without a chosen default then gets the first template it is offered, while Settings still says "Preopsis's “Full POA”".
  - Two of Preopsis's active templates named "full poa" in any case: `:one` picks one of them, and which one is undefined.
- **Fix:** a stable marker would be safer, for example a `platform_default` flag, or the seeded id.

**V-3 (minor):** Print's blob link is never revoked ([PdfButtons.tsx:62](../../../apps/web/src/features/documents/PdfButtons.tsx#L62)). The comment says "freed when this page is left", but this is a single-page app, so each printed PDF stays in memory until a reload. It's small (about 30 KB a PDF), but the comment is wrong. Revoke the link after the tab has loaded it (for example after 60 s, as Download does), or fix the comment.

**V-4 (cosmetic):**
- [DocumentPdf.tsx:4-5](../../../apps/web/src/features/documents/DocumentPdf.tsx#L4) says "DocumentPage.tsx imports it then", but it's `PdfButtons.tsx`.
- When the default document is added to the hospital's list, Go re-sorts the list ([document_templates.go:194](../../../apps/api/internal/httpapi/document_templates.go#L194)) by lower-case bytes, not Postgres's collation. So the Documents menu's order can differ slightly for names with punctuation or accented letters.

**Checked and not a problem:**
- **The review's "retired template" label:** this can't happen, because a template's hospital never changes after it's made (the PATCH has no hospital).
- **`documentPrinted` rebuilds the whole offered list:** a few extra queries on a button press, which is acceptable.

### Checklist

- **Scope:** everything in the brief is done, in the form Rahul chose (answers 1: React-PDF, not print CSS):
  - the paper size from country config;
  - every page's header and footer;
  - Print and Download PDF;
  - the audit row;
  - `documents.default`;
  - the POA Summary's Print;
  - the old print CSS and `sj-no-print` removed;
  - J14 completes.

  Removing the sign-off block was Rahul's decision (21 Nov), with migration 00044 and its test.
- **Tests first:**
  - `TestDocumentPrinted` has the five cases, plus the row's contents, the Audit page and CSV labels, and a refusal being recorded.
  - `TestDefaultDocument` covers the setting's five cases, the fallbacks and the Settings choices.
  - `TestRemoveSignOffMigration`; config tests; `paper.test.ts`, `DocumentPdf.test.tsx` and `documentChoices.test.ts`; J14 and J5.
- **Tenant isolation:**
  - `GetUsableTemplate` and `ListDefaultDocumentChoices` are scoped by `org_id`, and by hospital where set.
  - The route is under `hosp(...)` and `loadEpisode`.
  - Another trust's template, another hospital's template and another trust's episode are each a 404 (tests, and my browser checks).
- **A-20:** `PAPER_SIZE` is in Go's config (strict) and `countries.py`, and is sent by `GET /api/config`. The grep shows only older comments (`lib/format.ts`, `patient/patient.go`), none from S55.
- **Security:**
  - no secrets;
  - the audit row holds IDs only;
  - no patient data in logs;
  - the route is staff-only (`staffRoutes`);
  - the PDF lists files by name only (A-14).

  The downloaded file's name holds the patient's name, as the brief's journey expects. Worth knowing, but not a finding.
- **Docs:**
  - CLAUDE.md, AGENTS.md, decisions.md, pending.md, saas-requirements (D-3 agreed, DOC-01), the C9 plan, and both READMEs are updated;
  - `repocheck` passes (in `make test`).

### Test results (27 Nov, my runs)

- `make lint`: passed.
- `make test`:
  - Go passed (including `repocheck`);
  - Vitest: web **475**, clinical **685**, evaluate **25** passed;
  - CDK **146** passed.
- `make test-integration`: **34 packages ok**, none failed. The first run stopped because `docker` wasn't on this shell's PATH; the rerun with Docker on PATH passed.
- `make e2e`: not rerun. Test report 3 and the build notes have J14 and J5 passing against `make dev` on 27 Nov.

**Browser spot-checks** (Chrome, Rahul's `make dev`, as Cara Clinician at Hospital A1):
1. **Printing and permissions:**
   - `POST …/printed` with the default (Full POA) gives 204.
   - An unknown template gives 404; the refusal is recorded as a 404 row with no template.
   - Hospital A2's path and Trust B's templates give 404.
   - Cara's `PATCH` of `documents.default` gives 403.
2. **The POA Summary's Print** opened `…/documents/<Full POA>`, the default.
3. **Download PDF** saved `Full POA - Sam MT S55 1750 - 2026-11-27.pdf`:
   - A4, 3 pages, author Cara Clinician;
   - every page has the header (name, date of birth, NHS number, hospital number) and the footer "Full POA · Generated 27/11/2026, 11:59 by Cara Clinician · Page N of 3".
4. **The audit log** has a `document.print` row by Cara Clinician naming "Full POA".

### Hand checks for Rahul (from the build notes)

- **H-1 Safari:** Download PDF saves the file; Print opens it in a new tab and prints. Open the file in Preview and check it's A4, with the margins and "Page N of M".
- **H-2 Chrome:** in the real print dialog from Chrome's PDF viewer, the pages print as the PDF shows them.

### Suggested commits (once V-1 is fixed and verified)

As in the build notes:
1. `S55: PAPER_SIZE in the country config (Go, CDK)`.
2. `S55: the default document setting and the printed route with its audit row`.
3. `S55: documents as a real PDF (React-PDF), Print and Download PDF, the POA Summary's Print`, with the V-1 fix and its test.
4. `S55: J14 completes`.
5. `S55: remove the sign-off block (Rahul, test report 1)`.
6. `S55: docs`.
