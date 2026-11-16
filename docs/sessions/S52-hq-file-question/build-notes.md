# S52 build notes: the HQ's file question uses the file store

Builder, automatic run (`/run-sessions S50 S52`), 15 Nov 2026.

## Rahul's answer ([answers.md](answers.md))

1. **(a) The HQ's file question uploads into the episode's files.** The file becomes the patient's upload (shared, `uploaded_by_patient`), the answer holds the file's id; S50's types and 25 MB apply; staff download it as an attachment from the set and the POA Summary; in the Preview and test cases nothing is uploaded (a name only); no existing answers are moved.

## What was built

**Go**
- **Migration 00041** (`files`): `entered_by` (staff adding the patient's upload on their behalf; only with `uploaded_by_patient`), and a removal may have no user when the patient's own upload is taken out of their answer (`files_removal` changed; `files_no_edit` also guards `entered_by`). Backward-compatible with S51's code.
- **`internal/chapter/files.go`:** `FileQuestions` (every `file` question, at any depth, with its title) and `FileRefs` (the files the answers name: a file question's answer must be null or `[{fileId, name}]` exactly; an object with a `fileId` anywhere else, e.g. a repeating group's row, must be one too; the old base64 `{name, type, content}`, a bad id, a name over 200 characters, or the same file twice is `ErrBadFileAnswer`). It walks the JSON only.
- **`httpapi/answer_files.go`:**
  - **The patient's save** (and staff's Fill in for the patient), `saveForm`: for a set with file questions (or answers naming files), one transaction reads the saved answers (`PatientSetAnswers`, `FOR UPDATE`), checks every file named is on this episode, the patient's own upload (`uploaded_by_patient` = the episode's patient), under its own name, and not removed unless the saved answers already held it (400 otherwise: "This file isn't one added to this questionnaire…", "This file has been removed…", "A file answer isn't one this form sends…"); saves; then **marks removed every patient's file the saved answers held and these don't** (`RemoveAnswerFile`; by the staff member on their behalf, else no user), reason `Taken out of the answer to “<question>”.`; staff's take-out on the patient's behalf adds a General notes line `File removed: <name>: <reason>`, the patient's own adds none (answers 2). A stale or sent save (409) removes nothing. A set without file questions saves as before (one statement).
  - **The clinician's save** (`saveClinicianAnswers`): every file named must be the patient's own on this episode, under its name (400); one removed since is allowed (it's the patient's answer).
  - **On behalf:** `POST …/episodes/{eid}/patient-form/files/upload-url` and `…/patient-form/files` (audited `behalf.file_upload_url`, `behalf.file_upload`): as the patient's S51 routes, but staff's session at the hospital; recorded as the patient's upload with `entered_by`, and the notes line "File added on the patient's behalf: <name>" by the staff member (`keepUpload`).
  - The patient's form GET sends `files: {on, types, maxSize}` (Go's list and limit, and the hospital's `feature.files`).
- `ListFiles` adds `enteredByName` and `removedByPatient`.

**`packages/clinical`** (TypeScript)
- `files.ts`: `FileItem` (`{fileId?, name}`), `fileItems` (reads an answer; never keeps a file's content), `withFile`, `withoutFile`, `fileAnswerText`, `FILE_RULES_TEXT`.
- `doc.ts`: a new File upload question is `{type: "file", storeDataAsText: false, showPreview: false, waitForUpload: true}`: no types or size of its own.
- `respondent.ts` `describeAnswer`: a file answer is its files' names. `poa.ts`: a file question is a capture (`kind: "file"`, rows `{fileId, name}`), like Medication and BMI.

**Web** (TypeScript Rahul should know about)
- **`features/fileQuestion/FileQuestion.tsx`** replaces SurveyJS's own file box in every survey (imported by `PatientHQ`, `ValidateSet`, `PreviewPage`, `HqTestPage`), like the Video and Information renderers. It never draws the file: only its name. What it offers comes from the survey's handler (`handlers.ts`, a `WeakMap` from the survey model):
  - **upload** (`PatientHQ`, for the patient and Fill in for the patient): **Take a photo** (`capture="environment"`) / **Choose a file**, checked with S51's `checkChosen`, uploaded at once through `${path}/files/upload-url` and `${path}/files` (the S51 routes, or the new on-behalf ones), then the answer gets `{fileId, name}`; **Remove** asks first ("The hospital won't keep it."). While uploading, `isUploading` holds Next/Finish (SurveyJS's `waitForUpload`). A file answer saves at once (not after 0.6 s), so the answer naming the file is stored before it can be taken out again.
  - **download** (`ValidateSet`): the name with **Download** (`fileLink`, S50's route, then `startDownload`'s hidden frame); a 409 says it was removed. No Remove, no Add.
  - **none** (Preview, Test the whole HQ): a **File name** box and **Add**: `{name}`, nothing uploaded.
- **POA Summary** (`PoaSummary.tsx`): the file capture shows each name with **Download** (`poa-file-answer`).
- `episodes/files.ts`: `addedLine` "Uploaded by the patient (entered by Cara Clinician) on …"; `removedLine` "Removed by the patient on …: Taken out of the answer to “…”."; `fileLink`.
- Editor: the File upload settings lose **Allowed files** and **Largest file** (Go's rules apply); the card and settings say "PDF, JPG, PNG, HEIC, DOC or DOCX, up to 25 MB" (`FILE_RULES_TEXT`; display only).

## Tests

- Go unit: `chapter` `TestFileQuestions`, `TestFileRefs` (every refused shape), `TestFilterAnswersKeepsFileAnswers`.
- Integration (`answer_files_integration_test.go`, fixture `apitest/testdata/files.json`):
  - `TestHQFileAnswers`: the form's `files`; happy path (stored as id and name, the file the patient's); 400 for staff's file, another person's, an unknown id, another name, base64, a bad id, a file id in a non-file answer, nothing saved; another trust's patient naming this trust's file 400; no session / staff 401; taken out → removed by the patient with the reason and **no notes line** (answers 2; a condition clearing it the same), gone from the patient's Files, can't be named again (400); a condition clearing the answer removes the file; staff removing a file the answer holds doesn't block the patient's saves; a stale save removes nothing; once sent, a save is 409 and the file isn't taken out.
  - `TestHQFileOnBehalf`: happy path (the patient's upload, `entered_by`, listed with `enteredByName`, the notes line by Cara, audited), taken out on their behalf → removed by Cara, with her notes line; no session and a patient session 401; another hospital's or trust's staff 404, nothing signed; another type, too large, not what's inside 400; archived 409; files off 403.
  - `TestHQFileClinicianCopy`: the clinician's copy keeps the patient's file; staff's, unknown, base64 400; removed since still fine; another trust 404.
- Clinical unit: `files.test.ts` (the element, `fileItems`, `withFile`, `withoutFile`, `fileAnswerText`), `respondent.test.ts` (`describeAnswer`), `poa.test.ts` (the file capture), `evaluate.test.ts` (a file answer passes through `sent`, complete, no score).
- Web unit: `fileQuestion/handlers.test.ts`; `episodes/files.test.ts` (the entered-by and removed-by-the-patient lines).
- E2E **J13** `test_the_patient_answers_a_file_question_and_the_clinician_downloads_it` (data `e2e/data/file-hq.json`): the patient (iPhone 13, WebKit) is refused a `.exe` and a 26 MB file in plain words; a camera photo shows by name, no picture; removed after asking; another sent; Cara sees it "Uploaded by the patient" and the first "Removed by the patient" with the reason; Validate shows it by name with Download (the patient's bytes), no picture, no Remove; the POA Summary has it with Download.

## Results (15 Nov)

- `make lint`: clean.
- `make test`: Go all ok; Vitest 421 + 25 + 661 passed; CDK 132 passed.
- `make test-integration`: all packages ok.
- J13: 3 passed. The full suite: **127 passed, 5 skipped** (the Cognito-only ones) in 14 min 18 s. Both against a **private copy of the app on :3100/:8180** (this build's Go code, `JOBS_TIMER=false`, the same database), stopped afterwards. **Migration 00041 is applied (I ran `make migrate`); the Go API changed: restart `make dev` before the test round.**

## Decided by the builder (automatic mode)

- **The answer's shape is the brief's `[{fileId, name}]`, so the question is drawn by our own renderer** (like Video and Information), not SurveyJS's file box with `onUploadFiles`/`onClearFiles`: SurveyJS's box stores `{name, type, content}` and previews pictures from `content` inside the page. The renderer uploads through the S51 routes as the brief says.
- **"Cleared → marked removed" is done by Go on save**, not by a separate call: a patient's (or on-behalf) save that no longer names a file the saved answers held marks it removed. So it holds whether the patient pressed Remove or a condition hid the question (S44c), and a refused save removes nothing. The reason names the question.
- **A file Go marks removed this way has no user** ("Removed by the patient"); on behalf, the staff member. Migration 00041 allows it.
- **A save may keep a file staff removed since** (it's already the answer), but can't add a removed one.
- **Fill in for the patient's upload is the patient's own upload, entered by staff** (`files.entered_by`), like their answers: shared, no "file shared" message, "Uploaded by the patient (entered by …)".
- **Validate shows the file read-only** (name, Download): the clinician's copy keeps the patient's files. A file question in a clinician set therefore takes no file (pending.md).
- **The patient's form sends `files.on`**: with Files off at the hospital the question says "<hospital> isn't taking files here at the moment." (a required one then can't be answered: pending.md).
- **A file answer saves at once**, so a quick Remove after an upload still marks the file removed (found by J13).
- **The editor's per-question types and size go**; Go's list and 25 MB apply to every trust.
- **The patient's form shows a file by name with Remove only** (no Download there; their home's Files has it).

## Rahul's answer 2 (15 Nov, after the build; [answers.md](answers.md))

The builder had let the patient press Remove in the HQ's file question, against S51's answer 3 (that's for the Files section on their home). Rahul: **the patient may change or remove the file until the HQ is sent**; when they take a file out of the answer, **no General notes line** (they're still deciding). The file is still marked Removed in the record, never deleted (S50 answer 2).

Built test-first (15 Nov): the integration tests first asserted no notes line for the patient's take-out (and for a condition clearing it), staff's take-out on their behalf keeping its line, and a sent form refusing a save (409) with the file left standing; the first two failed, then `savePatientFileAnswers` writes the line only when staff entered the save. The sent-form case already held (the answers are frozen at send). Results after the change: see "Results (after answers 2)" below.

## Results (after answers 2, 15 Nov)

- `make lint`: clean. `make test`: Go all ok; Vitest 421 + 25 + 661; CDK 132. `make test-integration`: all ok.
- J13: 3 passed (it now also checks the patient's take-out leaves no "File removed" line), on a private copy on :3100/:8180 with this Go code, stopped afterwards. **Go changed again: restart `make dev` before the test round.**

## Differences from the plan

- S52 wasn't in plan C8 (added at the split). Not in the brief but needed: migration 00041 (`entered_by`, a removal with no user), the on-behalf upload routes, the form's `files` rules.

## Suggested commits

1. `S52: Go checks the HQ's file answers; on-behalf uploads`: migration 00041, `db/queries/files.sql`, `episodes.sql`, generated `internal/db`, `internal/chapter/files.go` (+ test), `httpapi/answer_files.go`, `patient.go`, `validation.go`, `files.go`, `router.go`, `audit.go`, `answer_files_integration_test.go`, `apitest/testdata/files.json`.
2. `S52: the file question uploads into the episode's files`: `packages/clinical` (`files.ts` + test, `doc.ts`, `respondent.ts`, `poa.ts`, `index.ts`, their tests, `evaluate.test.ts`), `apps/web` (`features/fileQuestion/*`, `PatientHQ.tsx`, `ValidateSet.tsx`, `PoaSummary.tsx`, `PreviewPage.tsx`, `HqTestPage.tsx`, `episodes/files.ts` + test, editor `ElementCard.tsx`, `TypeSettings.tsx`, `AGENTS.md`).
3. `S52: J13's file question`: `e2e/journeys/test_j13_files.py`, `e2e/data/file-hq.json`, `e2e/README.md`.
4. `S52: docs`: CLAUDE.md, decisions.md, pending.md, plans, sessions README, this folder.

## Test report 1 (15 Nov): 15 of 16; T-04 failed (Major)

- **F1, fixed test-first (web only; Go unchanged):** at phone width the file question's refusal, the hint line and a long file name were cut off, and a long name ran over Remove. SurveyJS's question container is `white-space: nowrap`, inherited by our renderer. J13 now checks at 390 px (iPhone 13) that the hint, the refusal and a long name's line fit their boxes (nothing wider than its box), and that a long name ends before Remove; it failed first ("the hint line is cut off"). Fix: the renderer's root has `sj-file-question` (`globals.css`: `white-space: normal; min-width: 0`). J13 3 passed and J3 passed, on a private copy on :3100/:8180 (stopped); `make lint` clean, web Vitest 421 passed.
- **The tester's T-11 note:** the test plan now says to untick "Patients whose answers give no ASA grade count as ASA I" in Rules before publishing, so the default rules don't auto-triage past Validate.
- **Notes, no change:**
  - The POA Summary lists a set's disclosures, clinical comments and captures (Medication, Admissions, BMI, and now files), not every answer, so the Yes/No question isn't listed: as designed (S04/S32).
  - The Remove ask says "The hospital won't keep it." to staff filling in for the patient too: cosmetic; in pending.md.
  - Choose a file takes one file at a time, even with several allowed: as built.
- ~~Hand check for Rahul: F1's wrapping at a real 390 px width.~~ Covered by test report 2 (a true 390 × 844 in Chromium and WebKit).

## Test report 2 (15 Nov): all passed, 8 of 8

The retest (T-04, T-05, T-06, T-11, R-02) and three happy paths again (T-07, T-09, T-12), with the patient at a true 390 × 844 in Chromium and WebKit (headless Playwright), so the 390 px hand check is covered. Long names with no spaces and emoji names wrap beside Remove. No changes needed.

Final full e2e (after answers 2 and the F1 fix): see "Final results" below.

## Final results (15 Nov, after answers 2 and the F1 fix)

- Full `make e2e` on a private copy on :3100/:8180 (this build's code, `JOBS_TIMER=false`, the same database; stopped afterwards): **126 passed, 1 failed, 5 skipped** (the Cognito-only ones) in 13 min 8 s. The failure was `test_audit.py::test_bad_filters_say_so_and_never_leave_old_rows_on_screen`: the unfiltered audit table didn't show within 15 s. It's the same load flake S51's verifier saw (the audit log grows with every run), on a page S52 doesn't change (it only adds two action labels). **Re-run alone: `test_audit.py` 6 of 6 passed (58 s).**
- `make lint`, `make test`, `make test-integration`: as above (after answers 2), all passing; the F1 fix changed only CSS and a class name (web Vitest 421 passed, lint clean).
- **Restart `make dev` before verification** if it hasn't been since answers 2 (Go changed then); migration 00041 is applied.

## Verification 1's fixes (15–16 Nov; [verify.md](verify.md)): Go changed

- **F1 (Major), fixed test-first:** pre-fill copied a file answer (and a signature) inside a repeating group's rows, so another episode's file id landed in the new form and S52's check refused every save of that set. `internal/prefill`'s `children` now skips one-off types (`keys.OneOff`), as the top level does, and `listColumns` skips a repeating list's one-off cells (`cellType` file or signature pad). Tests, each failing first: `TestNeverFilled` "a one-off answer inside a repeating group" (the text cell copied, the file and signature cells never) and "a one-off cell in a repeating list"; integration `TestHQFilePrefill` (a sent HQ with a file in a repeating group's row: the next HQ's form has the row's text but no file id, and saves; it got 400 before). `apitest/testdata/files.json` gains a repeating group with a file child.
- **N1, fixed test-first:** `chapter.FileRefs` reads only a file question's answer (top level, or a file child in a repeating group's rows); a `fileId` in any other answer, or a row's own columns named `name`/`content`, are just data. A nested file's `FileRef.Question` is now its question, so its removal reason names it.
- **N2, fixed test-first:** `chapter.HeldFileRefs` reads the saved answers leniently (skips an old base64 item, junk or a repeat), so one bad item no longer hides the files taken out in that save.
- **N4, fixed test-first:** the on-behalf upload routes refuse once the HQ is sent (409 "These answers have already been sent, so no file can be added to them. Use the episode's Files card instead.").
- **N5, part fixed:** one Download button (`features/fileQuestion/FileDownload.tsx`, one request at a time) for Validate and the POA Summary; `fileLink(episodePath, fileId)`. `FILE_RULES_TEXT` stays (pending.md).
- **N3:** in pending.md (needs the HQ's uploads recorded as such; only a hand-made request reaches it).
- **Environment, not code:** during this round the Postgres container's clock ran up to an hour behind the Mac's (Docker's VM after sleep), which failed `TestArchiveMigration` (it compares the database's `now()` with Go's); once in sync, `make test-integration` was all ok. The machine was also heavily loaded at times (load average up to 100, other apps), which timed out journeys; re-run when quieter, they passed.

### Results (16 Nov)

- `make lint`: clean. `make test`: Go all ok; Vitest 421 + 25 + 661; CDK 132. `make test-integration`: all ok (33 packages).
- J13 + J16: 5 passed, on a private copy on :3100/:8180 (this code; stopped afterwards).
- Full `make e2e`: **127 passed, 5 skipped** (the Cognito-only ones) in 13 min 38 s on the private copy, and again **127 passed, 5 skipped** in 13 min 32 s against the conductor's restarted `make dev` (this code, migrate + seed done).
- `make dev` already runs this code (the conductor restarted it after Docker and the dev server died); no further restart needed for the retest.

## Test report 3 (16 Nov): all passed, 13 of 13

The retest of verification 1's fixes (T-06, T-10, T-11, T-12, T-13, T-14, T-17, R-02, R-06), the main patient path again, and N4's late upload (409 with the plain-words refusal). No code changes. Its three notes are in pending.md ("From S52's test report 3"): the POA Summary's refused Download moving right (cosmetic), a repeating group's row Remove not asking first when the row holds a file, and the repro for an upload no answer names. The plan's N4 line now says the form stays on the refusal (it doesn't switch to the thank-you page).

