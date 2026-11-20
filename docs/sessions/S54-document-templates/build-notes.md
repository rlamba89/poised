# S54 build notes: document templates

Builder, by hand with Rahul (`/build-session S54`), 19 Nov 2026.

## Rahul's answers ([answers.md](answers.md))

1. **(b) Hospital admins build templates too,** for their own hospital; whole-trust admins for every hospital or one. *Not the brief's recommendation.*
2. **(b) Three ready-made platform templates:** "Full POA", "Anaesthetist summary", "GP letter". *Not the brief's recommendation.*
3. **(a) A Question Set block has an answers option:** validated (the default), the patient's, or both; a set not validated yet shows the patient's, marked.
4. **(a) Documents on the episode page and the POA Summary;** a document opens at `…/episodes/{eid}/documents/{tid}`.

Before building, the C9 planning docs were committed on their own with Rahul's yes (`cdbcbaa`).

## What was built

**`packages/clinical`** (TypeScript, the rules)
- **`documents.ts`:**
  - `DOCUMENT_BLOCKS`: DOC-01's eleven blocks, each with its options. Only two have any: **Patient details** (`fields`: which of 12 fields, including Patient reported BMI) and **Question Set summary** (`answers`: validated / patient / both; `set`: empty for every set, or one set's name).
  - `checkTemplate(blocks)`: what's wrong, in plain words ("Block 2: “logo” isn't a block a document can hold."); at most 40 blocks; an option left out takes its default.
  - `documentBlocks(blocks, input)`: what each block shows, in the template's order. It takes plain lines the caller already built and formatted (`DocInput`), and the POA Summary's own `PoaSet`s for the Question Sets. A block with nothing says so (`empty`); one the hospital hasn't turned on says that instead.
  - `PLATFORM_TEMPLATES` (the three) and `SAMPLE_DOCUMENT` (the made-up patient "Sam Sample" for the preview).
- **`scripts/documents.mjs`** (`npm run documents -w packages/clinical`) writes Go's `internal/document/list.json` and `defaults.json`; the test fails if they differ, as for the assessments.

**Go**
- **Migration 00042** `document_templates`: as the brief, plus `created_by`/`created_at`; `(org_id, hospital_id)` must be a hospital of that trust; the name is unique per trust (and among Preopsis's), in any case, retired ones included.
- **`internal/document`:** `Check` (the shape, from `list.json`: known kinds, known options, allowed values), `CheckName` (1–100 characters), `Defaults`. `testdata/cases.json` (26 cases) is read by Go's test and by `documents.test.ts`, so the two checks can't drift.
- **`httpapi/document_templates.go`** and the routes:
  - `GET/POST /api/admin/document-templates`, `PATCH …/{tid}`: platform admins.
  - `GET/POST /api/o/{oid}/document-templates`, `PATCH …/{tid}`: a whole-trust admin for any; an admin of one hospital for that hospital's (`canBuildTemplatesFor`; `place.HospitalRoles` is new in `requireOrg`). The GET also says whom the caller may build for (`hospitals`, `everyHospital`) and marks each template `editable`; a hospital admin isn't shown other hospitals' own templates. Preopsis's active ones come with it, to copy.
  - `GET /api/o/{oid}/h/{hid}/document-templates`: the active ones the hospital may use, with their blocks.
  - PATCH takes any of `name`, `blocks`, `retired`, and always `revision`; it answers the new revision. A stale one is 409 `code: "stale"`. A name taken is 409. None is audited.
- **Seed:** Preopsis's three templates, added by name if missing; an existing one (changed or retired by a platform admin) is left alone.

**Web** (TypeScript Rahul should know about)
- **`features/documents/templates.ts`:** types and the editor's small rules (move a block, set an option, tick a field, name a copy, `needs`: what a document must load for its blocks).
- **`TemplatesPage.tsx`:** the list for a trust (`…/document-templates`, top bar **Templates**) and for the console (`/admin/document-templates`): New, Edit/View, Copy, Retire, Offer again. Inline forms.
- **`TemplateEditor.tsx`:** the list editor with the live preview. It keeps the whole template in the page and sends it on **Save** with the revision it loaded. No autosave, no drag.
- **`input.ts`:** turns what the episode page already loads (episode, HQ, observations, assessments, tasks, files) into `DocInput`, using the POA Summary's own helpers, so a block shows what the Summary shows.
- **`DocumentView.tsx`:** draws the blocks; used by the preview and the real document. The Question Set summaries are the POA Summary's `SetSection` (now exported, with the links and Download optional).
- **`DocumentPage.tsx`:** the document for an episode. It reads the observations, assessments, files and tasks only when the template has that block (each read is an audit row), and draws nothing until all of it has loaded.
- **`DocumentsButton.tsx`:** on the episode page and the POA Summary; an inline list, not a dropdown (testers' tabs hide Mantine's dropdowns).
- `lib/auth.tsx`: `canBuildTemplates(here)`; switching hospital stays on Templates. The top bar's links sit closer together so a whole-trust admin's nine still fit at 1400 px.

## Differences from the brief and the plan

- **Who builds (answer 1b):** hospital admins too. The trust's routes therefore check the hospital a template is for, not only the trust role.
- **Three platform templates (answer 2b),** added by the seed (like the codes and the starter questions), not by the migration.
- **"The platform's default when the trust has none" is decided per hospital:** a hospital is offered Preopsis's templates while *it* has none it may use (none for every hospital, none of its own). So when Trust A has only a Hospital A1 template, Hospital A2 still gets Preopsis's.
- **Patient reported BMI is a Patient details field,** not part of "Assessments and scores": on the POA Summary it sits with the patient's details, and it's there whether or not assessments are on.
- **The Templates page is a top-bar link ("Templates"), not inside Settings:** Settings is for whole-trust admins only, and a hospital admin must reach Templates too.
- **No drag to reorder** (the brief: "if it's cheap"): up and down arrows only.
- **A template's hospital is set when it's made and can't be changed** (copy it instead).
- **A named Question Set is typed, matched by name in any case:** a template belongs to a trust, not to one HQ, so there's no list of sets to pick from.
- **The Files list leaves out removed files,** and lists names without Download (a document is for reading and, from S55, paper).
- **General notes in a document are a plain list** with who and when (the POA Summary's component has the Add comment form built in).

## Decided by the builder

- **Go's check and the browser's are the same rules, kept in step by a shared cases file,** and Go refuses an empty `fields` list too (the brief: "the shape check only (the known block kinds and option names)"; values are checked as well, since a bad value would make a block show nothing).
- **Retiring needs the revision too,** so a Retire from a stale list is refused and the list reloads.
- **A hospital admin sees the trust's every-hospital templates read-only** (to copy), and not other hospitals' own.
- **A trust may reuse Preopsis's names** ("Full POA"): names are unique per owner.
- **The document page shows a loader until everything its blocks need has loaded,** so nobody reads or (S55) prints half a document; a part that fails to load says "couldn't be loaded" in its block.

## Tests

- Clinical unit (`documents.test.ts`, 21): the block list; `checkTemplate` (the shared cases and each message); `documentBlocks` (order, unknown kinds skipped, each block, the three answers modes, a named set, corrections, the empty and "not turned on" lines); the platform templates pass the check; the sample fills every block.
- Go unit (`internal/document`, 5): the shared cases, the messages, the list, the defaults, the name.
- Integration (`document_templates_integration_test.go`), each route with the five cases:
  - `TestAdminDocumentTemplates`: add, change, retire, offer again (row asserted); no sign-in 401; a trust admin 403; a trust's template 404 and not listed; invalid input 400 (name, blocks, a hospital, retired from the off, no revision); a taken name 409; a stale save 409 `stale`.
  - `TestTrustDocumentTemplates`: a whole-trust admin's every-hospital and one-hospital templates; **a hospital admin** builds and changes only their hospital's (403 for every-hospital, another hospital's, the trust's), sees the trust's read-only and not another hospital's; clinicians and super clinicians 403; another trust 404 both ways, another trust's hospital 400; Preopsis's can't be changed (403), retired ones not listed; invalid input; taken names; stale.
  - `TestHospitalDocumentTemplates`: Preopsis's while the hospital has none; a Hospital A1 template isn't offered at A2; an every-hospital one is; Trust B never sees Trust A's; retired ones aren't offered; 401; another hospital's clinician 404; another trust 404; no such hospital 404.
  - The seed test: the three templates are there, and a second seed keeps a platform admin's change and retirement.
- Web unit: `documents/templates.test.ts` (7), `documents/input.test.ts` (8), `lib/auth.test.ts` (+2), `routes.test.ts` (+5).
- E2E **J14** (`e2e/journeys/test_j14_documents.py`): as in `e2e/README.md`.

## Results (19 Nov)

- `make lint`: clean.
- `make test`: Go all ok; Vitest 443 (web) + 25 (evaluate) + 682 (clinical) passed; CDK 144 passed.
- `make test-integration`: all packages ok.
- `make e2e`: **128 passed, 5 skipped** (the Cognito-only ones) in 16 min 9 s, J14 among them, against `make dev` on this build.

**Migration 00042 is applied and the database seeded (`make migrate seed`); the Go API changed, so restart `make dev` before the test round.**

## Manual testing

- **[Test report 1](test-report-1.md) (19 Nov): all passed,** 20 of 20 cases and 6 of 6 regression. No code changed after it.
- Its eight exploring notes are minor and in pending.md ("From S54's build"); one is a question for Rahul (should a block other than the Question Set summary be allowed twice?).
- The test plan's setup and T-02 wording are corrected at its top (auto-triage on send; where "Validated by …" shows).

## Verification 1's fixes (19 Nov)

([verify.md](verify.md); each test written first and seen failing)
- **F1, Corrections lists only validated sets' changes,** as the POA Summary does: a set the clinician started but hasn't validated holds a draft, not a correction (`documents.ts`; `documents.test.ts` "corrections leave out a set the clinician started…").
- **F2, before the patient sends:**
  - the Suggested ASA row says "Not yet: the patient hasn't sent their answers", as the episode page holds it back (`input.ts` `statusRows`; `input.test.ts`);
  - a Question Set block heads the patient's answers "The patient's answers so far (not sent yet)", whichever answers it asks for (`DocInput.patientSent`; `documents.test.ts`).
- **F3, a PATCH checks only what it sends:** a name sent is checked, blocks sent are checked; a stored template whose blocks a later list no longer allows can still be renamed, retired or offered again (`document_templates.go`; integration case "a template whose stored blocks no longer pass the check…").
- **F4, a template not offered here reads no patient data:** the document page loads the template list first and reads the episode and its HQ only once the template is offered (`DocumentPage` → `EpisodeDocument`). J14 now records the API requests on a retired template's address and fails if any reads the episode; it did fail with the old code (two reads), and passes now.
- **F5–F7** are in pending.md ("From S54's build"); F5 is a question for Rahul (fixed ids for Preopsis's three templates, recommended).

## Test report 2 (19 Nov) and Rahul's answer

- **[Test report 2](test-report-2.md): all passed,** 9 of 9 (T-21–T-23 and the retest cases).
- **Its finding 1, answered by Rahul (19 Nov): fix the POA Summary too.** On the Validated summary tab, a set the clinician started but hasn't validated showed their draft change as final, while a document showed the patient's answer. Now the tab marks such a set: a line "Not validated yet: these are the clinician's changes so far, not final.", the badge "Changed, not validated", the box "Changed by the clinician, not validated yet, on …". A validated set is unchanged.
  - Test-first: `features/episodes/poaDraft.test.ts` (the rule, `poaSetMarks`) and J5's `test_a_set_saved_but_not_validated_is_marked_as_a_draft`, both seen failing first. J5, J3b and J14 pass.
  - Files: `poaDraft.ts` (new), `PoaSummary.tsx` (`SetSection` takes `marks`).
- **[Test report 3](test-report-3.md) (19 Nov): all passed,** 5 of 5 (T-24, T-21, R-01, plus R-02 and T-02). Nothing new found; the POA Summary's print keeps the draft marks. No code changed after it. **S54 is Tested**, for verification 2.

## Hand checks and go-live items

- **A clinician checks what "Anaesthetist summary" and "GP letter" hold** before go-live (answer 2: made up for now). In pending.md.

## Suggested commits

1. `S54: document templates' block list, shape check and what each block shows (packages/clinical)`: `packages/clinical/src/documents.ts`, `documents.test.ts`, `scripts/documents.mjs`, `package.json`, `src/index.ts`; `apps/api/internal/document/` (the generated `list.json`, `defaults.json`, `testdata/cases.json`, `document.go`, `document_test.go`).
2. `S54: document_templates, its routes and Preopsis's three templates`: migration 00042, `db/queries/documents.sql`, `internal/db` (generated), `httpapi/document_templates.go`, `router.go`, `middleware.go`, the integration test, `cmd/seed`.
3. `S54: the Templates page, the editor with its preview, and documents on an episode`: `apps/web/src/features/documents/`, the pages, `routes.tsx` and its test, `lib/auth.tsx` and its test, the two layouts, `PoaSummary.tsx`, `EpisodePage.tsx`.
4. `S54: J14 starts`: `e2e/journeys/test_j14_documents.py`, `e2e/README.md`.
5. `S54: docs`: CLAUDE.md, `apps/web/AGENTS.md`, decisions.md, pending.md, the plan and session tables, this folder.
