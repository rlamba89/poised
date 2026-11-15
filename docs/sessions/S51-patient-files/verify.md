# S51 verification

## Verification 1 (15 Nov 2026, automatic run)

**Verdict: Verified.**

Reviewed the whole working tree against the brief, Rahul's answers and plan C8, ran `/code-review high`, ran every automated suite, and spot-checked the riskiest parts myself against the conductor's `make dev`.

### Findings (worst first; none blocks)

1. **A rare overlap can lose the "file shared" message.** `apps/api/internal/httpapi/patient_files.go:156`. Two staff share files within the same second. The first claims the message and its sends then fail, so the claim is given back. The second was already turned away, and its note says a message went less than 15 minutes ago. The patient hears about neither file. The comment on `ReleaseFileMessage` (`apps/api/db/queries/files.sql:54`, "nothing is lost") is wrong in that case. It needs two shares inside one slow failing send, and the failure is noted on the episode, so this is for later: for example, have the turned-away share check the claim again after the first send ends.
2. **One hospital's unreadable settings stop the patient's whole home.** `apps/api/internal/httpapi/accounts.go:465`. `GET /api/p/home` now reads each hospital's settings to work out `filesOn`, and any error gives a 500 for every trust's episodes. Stored settings are validated, so this is unlikely. A sturdier way would be to log the error and treat that hospital as `filesOn: false`.
3. **There's no cap on how many files a patient can upload to an episode** (`patient_files.go:86`): up to 25 MB each, never deleted, only marked removed. The staff side has the same gap, and it's behind the patient's session. It belongs with the go-live rate limits and S3 lifecycle work (S53 or C10).
4. **The "file shared" text and email go out inside the staff request** (`files.go`, `recordFile` and `changeFileVisibility`). A slow provider delays the 201 or 204. This matches the status messages (S21), so it's consistent, and it's worth revisiting when S53 moves sending onto AWS.
5. Cleanups, none needed now:
   - `sendNotice` special-cases `n.kind == "file"` (`internal/invite/invite.go:306`); a notice field such as `anyContact` would read better.
   - `fileSharedMessage`'s `note` closure repeats the `s.event` helper.
   - `keepUpload` writes its notes line directly instead of through `fileNote`.

**Checked and fine:**
- **Scope:** everything in the brief is built; Rahul's answers 1–3 are followed.
- **Tests:** every patient route has the five cases (no session, staff 401, another patient or trust 404, invalid input 400).
- **Tenancy:** every query is scoped by `org_id` and episode. The patient routes go through `loadPatientForm` (the record must belong to the session's account). A staging key from another episode is refused (400).
- **Hidden files:** a hospital-only or removed file never reaches the patient, and its download is 404.
- **The message:** it never names the file, and a template can't (there's no placeholder for it).
- **Logs:** they hold no patient data (episode ids only).
- **A-20:** the grep finds only comments that were already there.
- **Repocheck:** passes.
- **Docs:** the plan's Status, `plans/README.md`, `sessions/README.md`, `decisions.md` (S51 entry), `pending.md`, CLAUDE.md and `e2e/README.md` are all updated.

### Spot checks (my own, 15 Nov)

The API checks used a throwaway pytest script with the e2e helpers; it isn't committed.

- **Hospital-only files and other patients:** Cara added "Secret letter.pdf" hospital only and "Leaflet.pdf" shared.
  - The patient's list holds only Leaflet.pdf, with no storage or staff fields.
  - The hospital-only file's download is 404; the shared one's is 200.
  - Patient B gets 404 for A's episode list, for A's file under either episode, and for an upload link on A's episode.
  - B recording A's staging key on B's episode is 400.
  - The patient's session gets 401/404 on the staff files route.
- **Other staff:** Val (Hospital A2) and Bea (Trust B) both get 404 for the episode's files, by their own path and by Trust A's path. Bea also gets 404 for the download.
- **The patient's own upload:** sent with visibility "hospital", it is stored shared and marked as the patient's. Staff unsharing it is 409.
- **The message:** one email was captured. The subject is "Hospital A1: a document has been shared with you", the body links to /signin, and the file isn't named. The notes say `"File shared" message sent by email.` (this patient had no mobile).
- **Phone size (Chrome, a 390 × 844 frame) after a real invite and date-of-birth sign-in:**
  - Files lists the shared leaflet and the patient's own upload, with no sideways scroll.
  - A `.exe` is refused in plain words before sending: "setup.exe can't be sent: only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added."
  - Take a photo has `accept="image/*"` and `capture="environment"`.
  - An `IMG_0042.HEIC` was sent through Take a photo, shown with "Send to the hospital" and the can't-remove warning. It was then confirmed sent and listed as "You added this".
- **Staff view (Cara):** both patient uploads show "Uploaded by the patient", with Download and Remove only (no Stop sharing). The notes show "File added by the patient: …".
- **The fix after test report 1:** a file-shared template without `{{link}}` is refused with "…so the patient can sign in to see the document." One with `{{fileName}}` is refused because it isn't a placeholder.

### Test results

- `make lint`: clean.
- `make test`:
  - Go: all ok, repocheck included.
  - Vitest: 418, 25 and 653 passed.
  - CDK: 132 passed.
- `make test-integration`: all packages ok.
- `make e2e`, the full suite against the conductor's `make dev`: 125 passed, 1 failed, 5 skipped (Cognito-only) in 15 min 14 s.
  - The failure was `test_audit.py::test_bad_filters_say_so_and_never_leave_old_rows_on_screen`. The last step's unfiltered audit table didn't appear within 15 s, and no error was shown.
  - It ran while my API spot checks and browser checks were writing to the same database and audit log.
  - Re-run alone, `test_audit.py` passed 6 of 6 (80 s).
  - S51 doesn't touch the audit page, only adds four action labels. I take it as a load flake: the audit log grows with every run.

### Hand checks for Rahul

- **On a real iPhone and Android phone:**
  - Take a photo opens the camera.
  - A HEIC from the iPhone's library is accepted.
  - Download saves the file.

  This is already in pending.md for S53.

### Commits

1. `S51: the file shared message and the patient's file routes`
   - migration 00040, `db/queries/files.sql` and the generated `internal/db`;
   - `internal/files`, `internal/settings` (with its test), `internal/invite`, `internal/delivery` (with its test);
   - `httpapi/files.go`, `patient_files.go`, `router.go`, `audit.go`, `accounts.go`;
   - `patient_files_integration_test.go`.
2. `S51: the patient's Files and "Uploaded by the patient"`
   - `features/patient/files.ts` (with its test), `PatientFiles.tsx`, `PatientHome.tsx`;
   - `features/episodes/files.ts` (with its test), `FilesPanel.tsx`, `undelivered.ts` (with its test);
   - `apps/web/AGENTS.md`.
3. `S51: J13 complete`: `e2e/journeys/test_j13_files.py`, `e2e/README.md`.
4. `S51: docs`: CLAUDE.md, decisions.md, pending.md, the plans and sessions READMEs, `c8-files.md`, and this folder.
