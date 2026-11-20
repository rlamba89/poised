# S54 verification

## Verification 2 (20 Nov 2026)

**Verdict: Verified.** Verification 1's four fixes are built test-first and hold. So does Rahul's answer to test report 2 (the POA Summary marks a set saved but not validated). The new notes below are minor, and none is blocking. They're recorded in pending.md.

### Verification 1's findings, checked
- **F1 (Corrections listed drafts): fixed.** `documents.ts` `corrections` keeps only `s.validated` sets. There's a unit case for a set that's started but not validated. Test reports 2 and 3 saw it in the browser (T-21, T-24).
- **F2 (suggested ASA before the patient sends): fixed.**
  - `input.ts` `statusRows` says "Not yet: the patient hasn't sent their answers".
  - `setSections` heads the patient's answers "so far (not sent yet)", whichever answers the block asks for.
  - Both are unit-tested, and test report 2 (T-22) confirmed them.
- **F3 (retire refused for stored blocks a later list rejects): fixed.** `changeTemplate` checks only the name and blocks it's sent. There's an integration case. **By hand:** I set a template's stored blocks to `[{"kind":"logo"}]` in the database. Ada's `PATCH {"retired":true}` then answered 200, revision 2. The same unknown block sent in a PATCH is still 400.
- **F4 (opening a template that isn't offered read the episode): fixed.** `DocumentPage` loads the list first, and only `EpisodeDocument` reads the episode and HQ. J14 records the requests on a retired template's address and passes. It failed with the old code.
- **F5–F7** are in pending.md. F5 (the seed matches Preopsis's templates by name) is still a question for Rahul. **Recommended: fixed ids.**
- **Test report 2's finding (Rahul's answer):** `poaDraft.ts` `poaSetMarks` has its unit test, J5's `test_a_set_saved_but_not_validated_is_marked_as_a_draft` passes, and test report 3 passed 5 of 5.

### New notes (minor, none blocking; added to pending.md)
1. **A document always reads the HQ,** even when no block shows it ([DocumentPage.tsx:60](../../../apps/web/src/features/documents/DocumentPage.tsx#L60)).
   - **Example:** a template of only Header, Tasks and Sign-off still writes an `answers.view` audit row.
   - **Effect:** if the HQ fails to load, that document shows an error.
   - **Why it's minor:** the HQ is needed by Question Set, Corrections, Status and ASA, and the patient's BMI, and all three of Preopsis's templates have at least one of those.
2. **The For box defaults to the first choice, not the hospital the page is open at** ([TemplatesPage.tsx:48](../../../apps/web/src/features/documents/TemplatesPage.tsx#L48)). This only matters for an admin of two or more hospitals who isn't a whole-trust admin: at A2, New preselects "Hospital A1 only".
3. **A suspended hospital is offered in the For box, and a template can be made for it** ([document_templates.go:117](../../../apps/api/internal/httpapi/document_templates.go#L117), `ListOrgHospitals` includes suspended ones). Harmless, since nobody works there.
4. **A clinician-only set with no clinician row yet is credited "Patient on …"** ([input.ts:95](../../../apps/web/src/features/documents/input.ts#L95), via `byLine`). The POA Summary's Validated tab does the same today, so the two agree. It needs a set that shows something before anyone saves it.
5. **The preview's made-up patient uses a UK-shaped mobile and identifier** ("07000 000000", "000 000 0000"; [documents.ts:344](../../../packages/clinical/src/documents.ts#L344)). It's sample text only, beside the config's label, but A-20 asks for nothing UK-shaped outside config.
6. **Quality:**
   - `SetSection` picks link styling by comparing functions (`answerLink === plainAnswer`, [PoaSummary.tsx:303](../../../apps/web/src/features/episodes/PoaSummary.tsx#L303)); a `plain` prop would be clearer.
   - `DocumentsButton` fetches the list again on every open.

### Checked by hand (API through the dev login, on `make dev`)
Chrome's extension wasn't connected, so the browser side rests on J14, J5 and test reports 1–3.
- **Tenancy and the hospital scope:** Ada made an A1-only template. Cara at A1 was offered it, and Val at A2 got Preopsis's three. Val got 404 at A1's list.
- **Roles:** Cara's POST got 403.
- **Another trust:** Max got 404 through Trust B, and 403 through Trust A, where he's a clinician. Trust B's list doesn't hold the template, and Trust B's POST naming A1 got 400.
- **Other checks:**
  - no sign-in got 401;
  - Ada on `/api/admin/document-templates` got 403;
  - a stale PATCH got 409 `stale`;
  - an unknown block got 400 in plain words;
  - F3 as above.
- **After retiring:** A1 was offered Preopsis's three again, and Sam's console lists all three as active.
- **Data left:** the retired Trust A template "V2 spot 115517" (A1 only; its stored blocks are the invalid `logo` from the F3 check).

### `/code-review high`
- It found 10 items:
  - 3 repeat F5, F6 and F7;
  - 5 are notes 1–5 above;
  - 2 are the quality points in note 6.
- None is a false positive, and none is blocking.

### Test results (20 Nov)
- `make lint`: clean.
- `make test`: Go all ok. Vitest: web 446, evaluate 25, clinical 684, all passed. CDK 144 passed. `repocheck` ok.
- `make test-integration`: all packages ok.
- `make e2e`: 128 passed, 1 failed, 5 skipped (13 min 53 s), J14 and J5 among the passes. The failure was `test_audit.py::test_bad_filters_say_so_and_never_leave_old_rows_on_screen`: an audit row wasn't found, while my API spot-checks ran alongside. Re-run alone, `test_audit.py` passed 6 of 6.
- **A-20 grep:** only comments (`lib/format.ts`, `patient.go`), as before.

### Hand checks for Rahul
- A clinician checks what "Anaesthetist summary" and "GP letter" hold before go-live (S54 answers 2; already in pending.md).
- Decide F5: fixed ids for Preopsis's three templates. **Recommended: yes,** before the first QA deploy that a platform admin renames one on.

### Suggested commits
The same as verification 1's below, with these additions:
- **commit 3:** `features/episodes/poaDraft.ts` and `poaDraft.test.ts`;
- **commit 4:** J5's new case (`e2e/journeys/test_j5_poa_summary.py`).

## Verification 1 (19 Nov 2026)

**Verdict: Needs fixes.** Two findings make a document disagree with the POA Summary and the episode page on clinical content. S55 will print these documents, so this matters. Both fixes are small. Everything else is sound:
- the routes, tenant isolation, roles and the stale-save check;
- the shape check shared between Go and `packages/clinical`;
- the tests.

### Findings (worst first)

**1. Must fix: Corrections lists a clinician's draft changes as if they were final.**
- **Where:** [packages/clinical/src/documents.ts:252-256](../../../packages/clinical/src/documents.ts#L252-L256).
- **What:** the `corrections` case takes `s.clinician.pages[].changes` for every set. `docSets` ([input.ts:84-91](../../../apps/web/src/features/documents/input.ts#L84-L91)) builds `s.clinician` from `allCurrentAnswers`, which is the clinician's copy as soon as it's *started*, not only once it's validated. The POA Summary shows "Changed by the clinician" only for a validated set ([PoaSummary.tsx:336](../../../apps/web/src/features/episodes/PoaSummary.tsx#L336): `validated && p.changes.length > 0`).
- **Seen in the browser** on the tester's episode "Sam MT S54 1546":
  - As Cara, I saved a change to "Your health" (snoring Yes → No) without validating it.
  - The Full POA document then showed that set as "The patient's answers (not validated yet)". Its Corrections table still listed "Your health · Do you snore loudly? · Yes · No".
  - The two blocks of one document contradict each other, and a draft reads as a correction.
  - (I put the answer back afterwards; that set now has a clinician row at revision 2 holding the patient's answers.)
- **Fix, test-first:** list only validated sets' changes (`s.validated`), as the POA Summary does. Add a `documents.test.ts` case with a started but unvalidated set; the current test only has `validated: true`.

**2. Must fix: the document shows a suggested ASA before the patient has sent the HQ, and doesn't say the HQ isn't sent.**
- **Where:** [DocumentPage.tsx:68](../../../apps/web/src/features/documents/DocumentPage.tsx#L68).
- **What:**
  - The Status and ASA block always works out `hqSuggestedAsa` from whatever is saved.
  - The episode page shows it only once the patient has sent ([EpisodePage.tsx:440-445](../../../apps/web/src/features/episodes/EpisodePage.tsx#L440-L445); decisions.md, S44a: "the suggested ASA … only after sending").
  - The POA Summary shows it, but under an orange "The patient hasn't sent their answers yet. This shows what they have saved so far." The document has neither the hold-back nor the alert.
- **Effect:** a half-filled HQ prints "Suggested ASA: ASA III: …" with nothing to say it's provisional, and the Question Set block presents draft answers as "The patient's answers".
- **Fix, test-first:**
  - Until `patientSubmittedAt`, the Suggested ASA row says the patient hasn't sent their answers yet, not a grade.
  - The Question Set block's heading for the patient's answers says they're not sent yet. For example: "The patient's answers so far (not sent yet)". The wording is up to the builder.
  - Unit-test `statusRows` and `documentBlocks` for both cases.

**3. Should fix (small): retiring or offering again fails if the stored blocks no longer pass today's check.**
- **Where:** [document_templates.go:276](../../../apps/api/internal/httpapi/document_templates.go#L276).
- **What:** `changeTemplate` re-checks `next.Blocks` even when only `retired` (or only the name) was sent. If a later session drops a block kind or a choice value, a stored template using it can't be retired: the PATCH gives 400 "Block 3: … isn't a block a document can hold". It then stays offered to clinicians.
- **Fix:** check the blocks only when they're sent, and the name only when it's sent. Add an integration case: a row stored with an unknown kind can still be retired.

**4. Should fix (small): opening a template that isn't offered here still reads the patient's episode and HQ.**
- **Where:** [DocumentPage.tsx:37-38](../../../apps/web/src/features/documents/DocumentPage.tsx#L37-L38).
- **What:** `useEpisode` and `useEpisodeHQ` run alongside the templates list. A bookmarked link to a retired template, or to another hospital's, writes two `audit_log` rows reading patient data. The page then only says "This template isn't available here".
- **Why it matters:** the page's own rule is to read only what its blocks show (build notes; every read is an audit row).
- **Fix:** start those two reads once the template is known to be offered. If the hooks can't be told to wait, gate the inner component.

**5. Note for pending.md: the seed matches Preopsis's templates by name only.** [cmd/seed/main.go:369-372](../../../apps/api/cmd/seed/main.go#L369-L372)
- **Example:** a platform admin renames "GP letter" to "GP referral letter". The next `make seed` (or a QA deploy) adds "GP letter" back, and every hospital without its own templates is offered both.
- `TestSeedTwice` covers a change to the blocks and a retirement, not a rename.
- **Options:** fixed ids for the three (as the seed does for demo data), or leave it and note it. **Recommended: fixed ids,** since it's a one-line `ON CONFLICT (id)`, but it's Rahul's call whether it matters before go-live.

**6. Note for pending.md: names are unique across the whole trust, but a hospital admin can't see other hospitals' templates.**
- **Where:** [document_templates.go:129-131](../../../apps/api/internal/httpapi/document_templates.go#L129-L131); `copyName` in TemplatesPage.
- **Example:** an A1 admin's Copy of "GP letter" suggests "Copy of GP letter". If A2 already has one, the save is a 409 naming a template the admin can't find.
- Minor. The message reveals only that a name exists in their own trust.

**7. Quality, optional (no fix needed for this session):**
- `DocumentView.tsx` and `DocumentPage.tsx` import `SetSection`, `Detail` and `byLine` from the page module `PoaSummary.tsx`. Moving them into a shared module, e.g. `features/episodes/poaParts.tsx`, would stop the console's editor loading the whole POA page.
- `TemplateEditor.tsx` fetches the whole Templates list (and the trust's hospitals) to show one template.

### Checked and fine
- **Scope:** everything in the brief, with Rahul's four answers, is built. Each difference from the brief is in the build notes and the plan's Status section. Nothing large was added.
- **Tests first:**
  - every new route has the five cases (`TestAdminDocumentTemplates`, `TestTrustDocumentTemplates`, `TestHospitalDocumentTemplates`), plus taken-name and stale-save cases;
  - `packages/clinical`, `internal/document` and the web helpers have unit tests;
  - the shared `testdata/cases.json` keeps Go's check and the browser's in step;
  - J14 is in `e2e/`.
- **Tenant isolation**, checked by hand through the API on `make dev`:
  - Ada made an A1-only template. Cara at A1 was offered it; Val at A2 was not. Val got 404 at A1's address and 403 on the trust's list and PATCH.
  - Max (Trust B admin) got 404 patching it through Trust B, and 403 through Trust A, where he's a clinician. His POST naming Hospital A1 was a 400, and Trust B's list doesn't hold it.
  - Ada's stale PATCH got 409 `stale`. An unknown block got 400 in plain words. A name differing only in case got 409.
  - Once the A1 template was retired, A1 was offered Preopsis's three again.
- **SQL:** every trust query is scoped by `org_id`. `GetDocumentTemplate` finds only Preopsis's or the caller's trust's row (`FOR UPDATE`), and Preopsis's give 403 to a trust. The composite foreign key `(org_id, hospital_id)` stops a template naming another trust's hospital.
- **No UK literals:** the A-20 grep finds only comments (`lib/format.ts`, `patient.go`) and tests.
- **Security:**
  - no secrets;
  - templates hold no patient data, so they aren't audited (as the brief says);
  - the document reads the episode through the existing audited routes;
  - nothing touches the patient router.
- **Docs:** CLAUDE.md, `apps/web/AGENTS.md`, decisions.md, pending.md, the C9 plan's Status section, `docs/plans/README.md` and `docs/sessions/README.md` are all updated. `repocheck` passes.
- **`/code-review high`:**
  - it found 8 items, all weighed above: items 1–6 are findings 2, 1, 5, 6, 3 and 4; items 7–8 are finding 7;
  - none is a false positive;
  - 1 and 2 were confirmed by reading the POA Summary, and the Corrections one in the browser.

### Test results
- `make lint`: clean.
- `make test`: Go all ok. Vitest: web 443, evaluate 25, clinical 682, all passed. CDK 144 passed.
- `make test-integration`: all 35 packages ok, `httpapi` and `cmd/seed` among them. The first run failed at `db-up` only because `docker` wasn't on this shell's PATH; the rerun with Docker's bin on the PATH passed.
- `make e2e`: E2E_RESULT

### Hand checks for Rahul
- A clinician checks what "Anaesthetist summary" and "GP letter" hold before go-live (S54 answers 2; already in pending.md).

### Suggested commits (after the fixes and a retest)
1. `S54: document templates' block list, shape check and what each block shows (packages/clinical)`:
   - `packages/clinical/src/documents.ts`, `documents.test.ts`;
   - `packages/clinical/scripts/documents.mjs`, `package.json`, `src/index.ts`;
   - `apps/api/internal/document/`.
2. `S54: document_templates, its routes and Preopsis's three templates`:
   - migration 00042, `db/queries/documents.sql`, `internal/db`;
   - `httpapi/document_templates.go` and its integration test, `router.go`, `middleware.go`;
   - `cmd/seed` and its test.
3. `S54: the Templates page, the editor with its preview, and documents on an episode`:
   - `apps/web/src/features/documents/`;
   - `pages/admin/DocumentTemplates.tsx`, `pages/hospital/Document*.tsx`;
   - `routes.tsx` and `routes.test.ts`, `lib/auth.tsx` and `auth.test.ts`;
   - `AdminLayout.tsx`, `HospitalLayout.tsx`, `PoaSummary.tsx`, `EpisodePage.tsx`.
4. `S54: J14 starts`: `e2e/journeys/test_j14_documents.py`, `e2e/README.md`.
5. `S54: docs`:
   - CLAUDE.md, `apps/web/AGENTS.md`;
   - decisions.md, pending.md;
   - the plan and session tables;
   - `docs/sessions/S54-document-templates/`.
