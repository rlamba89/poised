# S52 verification

## Verification 2 (16 Nov 2026, automatic run)

**Verdict: Verified.** Verification 1's finding is fixed, and nothing new blocks. The minor notes below are in pending.md ("From S52's verification 2").

Verification 1's fixes, checked in the code and in the running app:
- **F1 (fixed):** `internal/prefill`'s `children` skips one-off types (`keys.OneOff`), as the top level does, and `listColumns` skips a repeating list's file and signature cells (`prefill.go:228`, `:421`). There are unit tests for both (`TestNeverFilled`) and the integration test `TestHQFilePrefill`. In the database, test report 3's second T-17 episode got the row's text and no file id at pre-fill.
- **N1, N2 (fixed):** `chapter.FileRefs` reads only a file question's answer (at the top level or in a repeating group's rows). `HeldFileRefs` reads saved answers leniently (`chapter/files.go:64-80`).
- **N4 (fixed):** the on-behalf upload routes refuse once the HQ is sent (`answer_files.go:211`). Checked by hand: 409 with the plain-words message.
- **N5:** the Download button is fixed (one shared `FileDownload`). `FILE_RULES_TEXT` stays, noted in pending.md. **N3** is noted in pending.md too.

### Findings, worst first (all minor; none blocking)

1. **"[object Object]" for a file inside a repeating group** when a clinician changes that group. Seen in Chrome on test report 3's T-17 episode (`203bf26d…`): Validate shows "Patient answered: GP letter [object Object]". The POA Summary shows "Changed by the clinician … Group Patient answered “GP letter [object Object]”, now “GP letter (checked) [object Object]”".
   - Cause: `packages/clinical/src/respondent.ts:385` `describeAnswer` names files only for a top-level file question.
   - This is older than S52 (the base64 answer read the same), so it isn't a regression. It's a clinical document, so worth a small fix: describe a row's `{fileId, name}` list with `fileAnswerText`.
   - The POA Summary's file captures (`poa.ts:116`) are top-level only too. A repeating group's file is still downloadable from the POA Summary's Files section.
2. **A dynamic matrix column with `cellType: "file"`** isn't treated as a file question by Go (`chapter/files.go:39` looks only for `type: "file"` elements). The editor never makes one; only an imported HQ could.
3. **The save check reads the file rows without locking them** (`AnswerFiles`, `answer_files.go:67`). A staff Remove landing between that read and the commit lets a patient's save name the file as new. It's narrow, and the file stays removed in the record.
4. **Already in pending.md, raised again by `/code-review high`:**
   - `keepSent` drops a hidden file answer without marking its file removed;
   - old base64 answers can't be saved again (made-up local data, answers 1);
   - an upload that finishes after its set closes stands in no answer;
   - `FILE_RULES_TEXT`.
5. **Quality:** `fileLink` isn't yet used by `FilesPanel.tsx` and `PatientFiles.tsx`. `PatientHQ.tsx` repeats `PatientFiles.tsx`'s three-step upload. `saveForm` (`patient.go:519`) has two save paths that build the same parameters.

### Checks

- **Scope:** as in verification 1. The fixes added nothing outside the brief.
- **Tests first:** the F1, N1, N2 and N4 fixes each have a test that failed before the fix (`prefill_test.go`, `chapter/files_test.go`, `TestHQFilePrefill`, `TestHQFileOnBehalf`'s sent case).
- **Tenant isolation, checked by hand** (API, signed in as each user):
  - Val (Hospital A2) and Bea (Trust B): 404 for patient F's HQ, its clinician save and its on-behalf upload.
  - No sign-in: 401 on the staff and patient routes.
  - Cara naming another episode's file in her copy: 400 "This file isn't one added…".
  - Cara's old base64 answer: 400.
  - None of the refused saves changed the copy (revision still 1).
- **A-20:** no new lines match the grep.
- **Security:** unchanged from verification 1. Validate and the POA Summary have no `img`, `object`, `embed`, visible `iframe` or file input; files appear by name with Download only.
- **Docs:** the plans README, c8-files.md, the sessions README, decisions.md (answers 2) and pending.md are current. `repocheck` passes in `make test`.

### Spot checks in Chrome (as Cara Clinician, Hospital A1)

1. **Validate on T-17's first episode** (a repeating group with a file): the row shows "The document" as `Letter.pdf` with Download. The page has no picture, object or file input. Pass.
2. **A clinician's change to that row:** saves. The "Patient answered" text shows finding 1 (minor).
3. **The POA Summary:**
   - it shows no file inline;
   - the Files section lists Letter.pdf, "Uploaded by the patient";
   - the change line shows finding 1.
4. **Hand-made requests** (above): every refusal was right.

### Test results

- `make lint`: clean.
- `make test`:
  - Go: all ok;
  - Vitest: 421 (web) + 25 (evaluate) + 661 (clinical) passed;
  - CDK: 132 passed.
- `make test-integration`: all ok (the Postgres clock was in step with the Mac's).
- `make e2e` (against the conductor's `make dev`, 14 min 35 s): **125 passed, 2 failed, 5 skipped** (the Cognito-only ones). J13 passed (3 of 3). Re-run alone:
  - **`test_j6_onboarding.py::test_a_trust_admin_gives_one_hospital_its_own_settings` passed.** It's a load flake.
  - **`test_trusts.py::test_trust_wide_staff_see_all_hospitals_and_others_only_their_own` failed again**, and S52 didn't cause it:
    - the local database now holds over 6,000 Trust A episodes from earlier runs, and the "All hospitals" list draws every row;
    - after the reload, the row's click took about 10 s and the episode's heading about 9 s more, past the journey's 5 s wait;
    - a script of the same steps with 60 s waits passed;
    - the episode page alone opens in under 3 s;
    - S52 changes neither the episodes list, its query nor the episode page's header.

    It's in pending.md: page the episodes list, or reset the local data between full runs.

### Hand checks for Rahul

None.

### Commits (made locally, not pushed)

1. `S52: Go checks the HQ's file answers; on-behalf uploads`
2. `S52: the file question uploads into the episode's files`
3. `S52: J13's file question`
4. `S52: docs`

## Verification 1 (15 Nov 2026, automatic run)

**Verdict: Needs fixes** (one Major finding, F1; the rest are minor notes for pending.md).

What was built matches the brief and Rahul's two answers: the file question uploads into the episode's files as the patient's own upload, the answer is `[{fileId, name}]`, every save of HQ answers checks the files it names, staff see a name with Download (never the picture) in Validate and the POA Summary, the Preview takes a name only, and Fill in for the patient uploads on the patient's behalf (`entered_by`). Answer 2 (the patient may take a file out until sending, with no General notes line) is built, tested (`answer_files_integration_test.go`, J13) and recorded in decisions.md (15 Nov, S52).

### Findings, worst first

**F1 (Major): pre-fill copies a file question's answer when the question is inside a repeating group, and the new check then refuses every save of that Question Set.**
- `apps/api/internal/prefill/prefill.go:224` `children()` (and `columnsOf`, `:406`) takes every answerable child of a repeating group without the `keys.OneOff` check that `keys.TakesPart` (`keys/keys.go:715`) applies at the top level. `fit()` then copies the child's answer as it is.
- Confirmed with a throwaway unit test: an earlier HQ answering `docs: [{docs_what: "GP letter", docs_file: [{fileId: "1111…", name: "a.pdf"}]}]` pre-fills the new form's `docs` with that same `fileId`. The editor allows a File upload inside a repeating group (`groupsToMoveInto` only keeps out summaries and videos), and Go's `FileRefs` deliberately handles one there.
- **Why it matters:** the copied id is a file on another episode (or another trust's, which S26 forbids copying ids from). On the patient's next save of that set, `AnswerFiles` can't find it on this episode, so `problem()` answers 400 "This file isn't one added to this questionnaire…", and every autosave of the set fails until the patient finds and removes that row's file. Before S52 the base64 copy was saved without complaint; S52's check turns it into a broken set. Staff's Validate would also show a Download that can't work.
- **Fix, test-first:** skip one-off types (`keys.OneOff`) among a repeating group's children and columns in pre-fill (`children`/`columnsOf`), with a `prefill_test.go` case beside `TestNeverFilled` for a file (and a signature pad) inside a repeating group: the other cells are filled, the file cell never.

**Minor (no fix needed for Verified; add to pending.md's S52 list):**
- **N1:** `apps/api/internal/chapter/files.go:88`: `FileRefs` walks every non-file answer, so a repeating group's row with children named `name` and `content`, or one named `fileId`, is taken for a file answer and the save is refused (400). Names are authored keys; nothing in the starter library uses `content` or `fileId` today (the Medication capture has `name` only). Better: check only values under a file question (top level, or a file child of a repeating group).
- **N2:** `apps/api/internal/httpapi/answer_files.go:135`: if the saved answers hold one item `FileRefs` rejects (an old base64 one), `c.was` is nil for the whole set, so files taken out in that save aren't marked removed. Old base64 answers are local made-up data only (answers 1).
- **N3:** a hand-made patient save could name one of the patient's own Files-section uploads (S51) in an HQ answer and then take it out, which marks it removed, although S51's answer 3 says the patient can't remove those. The same file named in two Question Sets is marked removed when one set drops it. Only a hand-made request does either; the form only ever names files it uploaded itself.
- **N4:** the on-behalf upload routes (`answer_files.go:203`) accept a file after the HQ has been sent (only the episode's status is checked); the file can then be in no answer. Same as the patient's own S51 Files uploads, so harmless, but `…/patient-form/files` could refuse once the HQ form is submitted.
- **N5 (quality):** `PoaSummary.tsx`'s `FileCapture` repeats `FileQuestion.tsx`'s Download (its own call, `startDownload`, refusal text) without the busy guard; `packages/clinical/src/files.ts:16` `FILE_RULES_TEXT` repeats Go's list and limit as a literal (the form already gets `files.types`/`maxSize` from Go).
- Already in pending.md (from the build): Files off with a required file question holds the set back; old base64 answers can't be saved again; an upload whose answer save fails stays standing; `keepSent` dropping a hidden file answer.

### Checks

- **Scope:** everything in the brief is built. Beyond it, needed and recorded: migration 00041 (`entered_by`, a removal with no user), the on-behalf upload routes, the form's `files` rules.
- **Tests first / five cases:** `TestHQFileAnswers` (happy, invalid input, another trust's patient, no sign-in and staff's session, plus removal, stale, sent), `TestHQFileOnBehalf` (happy + audit, no sign-in, another hospital's/trust's staff 404, invalid input, archived 409 / files off 403), `TestHQFileClinicianCopy` (happy, invalid, removed since, another trust 404). Clinician is the lowest role, so "wrong role" is staff outside the hospital (404). Unit tests: `chapter/files_test.go`, `packages/clinical/src/files.test.ts`, `poa`, `respondent`, `evaluate`, web `handlers.test.ts`, `episodes/files.test.ts`. J13 covers the patient's photo, the clinician's Download and the 390 px wrapping.
- **Tenant isolation:** `AnswerFiles` and `RemoveAnswerFile` are scoped by `episode_id` and `org_id` (and the patient); the on-behalf routes use `hosp(...)` and `loadStaffForm`.
- **A-20:** the grep finds only older comments (`format.ts`, `patient.go`); nothing new.
- **Security:** no secrets; the file never enters the answers or the page (name only; downloads are attachments); the patient router has no new staff route; `ForPatient` unchanged; the new audit actions are IDs only.
- **Docs:** decisions.md (S52, answer 2 included), pending.md, CLAUDE.md, plans README, c8-files.md, sessions README updated; `repocheck` passes (in `make test`). Added to pending.md: `test_audit.py::test_bad_filters…` as a known flake under the full run's load.

### Spot checks in Chrome (as Cara Clinician, Hospital A1; J13's episode)

1. **Validate** shows "A photo of your wound" as `IMG_2042.jpg` with Download; no `img`, `object`, `embed` or framed file in the page. Pass.
2. **Download** gives a link whose response is `Content-Disposition: attachment`. Pass.
3. **POA Summary** lists the file under "Your wound" with "Download IMG_2042.jpg". Pass.
4. **Hand-made clinician saves:** another episode's staff file → 400 "This file isn't one added…"; the patient's file under another name → 400; the old base64 answer → 400 "A file answer isn't one this form sends…"; the same episode through Trust B's path → 404. Pass.

### Test results

- `make lint`: clean.
- `make test`: Go all ok (63 packages ok); Vitest 421 (web) + 25 (evaluate) + 661 (clinical) passed; CDK 132 passed.
- `make test-integration`: all ok.
- `make e2e` (against the running `make dev`): **127 passed, 5 skipped** (the Cognito-only ones) in 13 min 25 s; `test_audit.py`'s flake didn't show this time.

### Hand checks for Rahul

None.

### For the builder

Verification found problems: read `docs/sessions/S52-hq-file-question/verify.md`, fix them test-first (F1; the minor notes go to pending.md), then ask for a retest.

### Suggested commits (once verified)

1. `S52: Go checks the HQ's file answers; on-behalf uploads`: migration 00041, `db/queries/files.sql`, `episodes.sql`, generated `internal/db`, `internal/chapter/files.go` (+ test), `httpapi/answer_files.go`, `patient.go`, `validation.go`, `files.go`, `router.go`, `audit.go`, `answer_files_integration_test.go`, `apitest/testdata/files.json` (and F1's `internal/prefill` fix with its test).
2. `S52: the file question uploads into the episode's files`: `packages/clinical` (`files.ts` + test, `doc.ts`, `respondent.ts`, `poa.ts`, `index.ts`, their tests, `evaluate.test.ts`), `apps/web` (`features/fileQuestion/*`, `PatientHQ.tsx`, `ValidateSet.tsx`, `PoaSummary.tsx`, `PreviewPage.tsx`, `HqTestPage.tsx`, `globals.css`, `episodes/files.ts` + test, editor `ElementCard.tsx`, `TypeSettings.tsx`, `AGENTS.md`).
3. `S52: J13's file question`: `e2e/journeys/test_j13_files.py`, `e2e/data/file-hq.json`, `e2e/README.md`.
4. `S52: docs`: CLAUDE.md, decisions.md, pending.md, plans, sessions README, this folder.
