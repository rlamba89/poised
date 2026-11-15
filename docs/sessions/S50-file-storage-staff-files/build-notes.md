# S50 build notes: file storage and the clinician's files

Builder, automatic run (`/run-sessions S50 S52`), 15 Nov 2026.

## Rahul's answers ([answers.md](answers.md); all as recommended)

1. **Local storage:** Go's own local store (`STORAGE=local`), **for local build and test only**; hosted environments use S3 (S53).
2. **Removing a file:** staff mark it Removed with a reason; it stays in storage and in the staff list, struck through; the patient no longer sees it (S51).
3. **The type check:** two checks (the list before signing; the first bytes when recording; a mismatch is deleted and refused, 400).
4. **Visibility:** staff can share a hospital-only file later, or stop sharing one; each change has a General notes line (the "file shared" message is S51's).

The conductor recorded them in decisions.md; this build's own decisions are the entry above them.

## What was built

**Go**
- **Migration 00039 `files`:** the plan's columns plus `storage_key` (unique, the key's shape checked), the latest visibility change (`visibility_changed_at/_by`), the removal (`removed_at/_by/_reason`), and `uploaded_by_patient` (a patient record, for S51; exactly one uploader). Triggers refuse any edit but a visibility change (until removed) and the removal (once), and any delete but the episode's own (as observations).
- **`internal/files`** (new): the type list (PDF, JPG/JPEG, PNG, HEIC, DOC, DOCX), `MaxSize` = 25,000,000 bytes, `CheckName` (last path part, trimmed, no control characters, at most 200 characters), `CheckUpload` (name, extension and declared type agree, size 1 to 25 MB), `Matches` (the signatures: `%PDF-`, JPEG `FF D8 FF`, PNG, HEIF's `ftyp` brands, OLE2 for DOC, zip for DOCX), `Key`/`KeyOf` (`{org}/{episode}/{uuid}`, exact).
- **`internal/storage`** (new): the `Storage` interface (`SignUpload`, `Head` (size, stored type, first n bytes), `SignDownload`, `Delete`), `Attachment` (the Content-Disposition, RFC 2231 for non-ASCII names);
  - `S3`: presigned POST with the conditions `Content-Type` and `content-length-range 1..MaxSize` (the SDK adds bucket and key), presigned GET with `response-content-disposition`; `Head` is HeadObject then a ranged GetObject. Unit-tested with the real SDK presigner and made-up credentials (the policy's conditions, the expiry, the download link), and a fake client for `Head`/`Delete`. Used on AWS from S53;
  - `Local`: files in `FILES_DIR/{key}` with `{key}.type`; the dev routes `POST /api/dev/storage/upload` (a multipart form, fields then file, as S3's; checks the HMAC-signed policy: key, Content-Type, expiry, 1..MaxSize bytes; writes to a temp file first, so a refusal leaves nothing) and `GET /api/dev/storage/download` (signed key, name and expiry; sends `Content-Disposition: attachment`, `nosniff`, `no-store`);
  - `Recorder`: the integration tests' fake (objects in memory; `Put` plays the browser's upload; what was signed and deleted).
- **Config:** `STORAGE` (`local` default; `s3`), `FILES_BUCKET` (required with s3; a bucket name), `FILES_DIR` (default `local-files`). `CONFIG_STRICT` requires `STORAGE` and refuses `local`. `.env.example` lists them.
- **`serve.Storage`** builds the store from config (the local key is SHA-256 of a label and `TOKEN_SECRET`); the start-up log says where files go. **`Deps.Storage`** is required (panics if unset, like the others); a store with `Routes` (the local one) gets its dev routes on every router.
- **Routes** (`httpapi/files.go`, each `audited`): `GET …/files` (`file.list`; the files newest first, removed too, with the types and the limit), `POST …/files/upload-url` (`file.upload_url`), `POST …/files` (`file.upload`), `GET …/files/{fid}/download` (`file.download`), `PUT …/files/{fid}/visibility` (`file.visibility`), `POST …/files/{fid}/remove` (`file.remove`). The episode GET has `filesOn`.

**Web** (TypeScript Rahul should know about, all in `apps/web/src/features/episodes/`)
- `files.ts`: the types Go sends; `checkFile(name, size, view)` (the extension on Go's list gives the type to declare; empty; over the limit), with Go's words; `sizeText` (decimal units, in the locale); `addedLine`, `removedLine`, `visibilityLabel`; `uploadBody` (the signed fields first, the file last, as S3 requires); `postUpload` (an `XMLHttpRequest`, because `fetch` can't report upload progress; any non-2xx answer becomes "The file couldn't be uploaded. Try again."); `startDownload` (clicks a link to the signed URL: storage answers with an attachment, so the page stays).
- `FilesPanel.tsx`: `useFiles(path, filesOn)` (doesn't call the route when files are off), the **Files** card (Add a file: Mantine `FileInput`, a "Who can see it?" radio with no default, Upload with a progress bar; the list with Download, Share with the patient / Stop sharing, Remove with a reason form) and `FilesList` for the POA Summary.
- `EpisodePage.tsx`: the card, under Assessments; `PoaSummary.tsx`: a **Files** section (open by default, printed) after the ASA grades.

**Tests**
- Go unit: `internal/files` (types, names, the checks, signatures, keys), `internal/storage` (Local's form and download, every refusal, nothing left behind, expiry; S3's policy and link; `Attachment`), `internal/config` (`TestLoadStorage`).
- Integration (`files_integration_test.go`): each of the six routes with the five cases (happy path; no sign-in 401; the role: a clinician at the trust's other hospital, 404; another trust's, 404 at A's address and at its own; invalid input 400/404/422), plus: a cancelled or archived episode 409; files off 403; recording twice 409; a text file renamed `.pdf`, a PNG holding a PDF, and a stored type that isn't the declared one are each refused and deleted from storage; another trust can't record trust A's upload on its own episode (400, the object kept); a removed file can't be downloaded or shared (409) and stays in storage; the General notes lines with who; the triggers; `filesOn`; one audit row per route; and **`TestFilesWithTheLocalStore`** (the real router with `apitest.Options.LocalFiles`: the browser's multipart upload to the signed form, the record, the download as an attachment, a renamed text file deleted, an oversized upload refused by the store's policy).
- Web unit: `files.test.ts`.
- E2E: **J13** `e2e/journeys/test_j13_files.py` (README updated), run against the conductor's `make dev`.

## Results (15 Nov)

- `make lint`: clean.
- `make test`: Go all ok; Vitest 412 + 25 + 653 passed; CDK 132 passed.
- `make test-integration`: all 33 packages ok.
- J13 alone: 1 passed (6 s). `make e2e`: **125 passed, 5 skipped** (the Cognito-only ones) in 14 min 51 s, J13 included.

## Decided by the builder (automatic mode)

- **25 MB = 25,000,000 bytes** (a Mac's count), and sizes shown the same way. Either reading of "26 MB" is then refused.
- **Upload forms last 15 minutes, download links 5 minutes.**
- **The type declared comes from the file's extension** (the web app picks it from Go's list), not the browser's `File.type`, which is empty for HEIC in some browsers. Go checks the two agree.
- **A removed file can't be downloaded, shared or removed again (409).** Staff still see it, struck through. Reason: a file removed as the wrong patient's shouldn't be handed out again.
- **"Who can see it?" has no default**, so a file is never shared by accident.
- **Adding a file writes a General notes line too** (the brief asked for the visibility changes and the removal), so the notes tell the whole story; all lines are the staff member's, and none bumps the episode's revision (as observations).
- **A cancelled or archived episode's files are listed and downloaded**, never added, shared or removed (409), as observations.
- **`CONFIG_STRICT` refuses `STORAGE=local`.** So QA won't start on this code until S53 sets `STORAGE=s3` and `FILES_BUCKET`: don't push S50 before S53 (pending.md).
- **The local store's dev routes are on every router** (staff and patient), since S51's patient uploads use them too.

## Differences from the plan

- MinIO replaced by Go's local store (answers 1).
- `files` has more columns than the plan listed: the storage key, the latest visibility change, the removal (answers 2 and 4).
- Not in the brief but needed: `apitest.Options.LocalFiles` and `Client.DoRaw` (a raw request, for the multipart upload).

## Hand checks for Rahul

- None needed beyond the tester's: downloads land in `~/Downloads`, which testers check themselves (decisions.md).

## Suggested commits

1. `S50: files rules and storage (local, S3, recorder)`: `internal/files`, `internal/storage` with their tests, the s3 module in `go.mod`/`go.sum`.
2. `S50: STORAGE config`: `internal/config` (+ tests, resolve test), `.env.example`, `serve.Storage`, `.gitignore`.
3. `S50: the files table and routes`: migration 00039, `db/queries/files.sql`, generated `internal/db`, `httpapi/files.go`, router, audit actions, `filesOn`, `Deps.Storage` and the call sites (apitest, cmd/jobs test, serve's lambda test, routers test), `files_integration_test.go`.
4. `S50: the Files card and the POA Summary's list`: `files.ts` (+ test), `FilesPanel.tsx`, `EpisodePage.tsx`, `PoaSummary.tsx`, `apps/web/AGENTS.md`.
5. `S50: J13 starts`: `e2e/journeys/test_j13_files.py`, `e2e/README.md`.
6. `S50: docs`: CLAUDE.md, decisions.md, pending.md, plans, sessions README, this folder.

## Test report 1 (15 Nov): all passed, 21 of 21

No fixes needed. The four minor things the tester noticed while exploring (a removed file's visibility badge; a stale Download not reloading the list; row errors lingering; the name length checked only at Upload) aren't failures against the plan; they're in pending.md, "From S50's test report 1".

## Verification 1 (15 Nov): Needs fixes, done

[verify.md](verify.md). Each fixed test-first (the test failed first):
1. **A re-posted form replaced a recorded file's bytes (must fix).** The form now writes only to a staging key (`files.StagingKey`, `uploads/{org}/{episode}/{uuid}`); `POST …/files` checks it there, writes the row and its General notes line, then moves it to its final key (`Storage.Move`: `Local` renames with its type file and never replaces; `S3` is CopyObject then DeleteObject; `Recorder` too). No form can write a final key. Tests: `TestStagingKey`, `TestLocalMove` (the same form posted again after the move leaves the final file unchanged), `TestRecorderMove`, `TestS3Move`; integration "recorded twice … the form posted again can't change the recorded file" and `TestFilesWithTheLocalStore` (re-post 204, the download still the original bytes, recording again 409).
2. **A refused record left its upload (must fix).** `recordFile` deletes the staging upload on every refusal after the key is known to be this episode's (a bad field, cancelled or archived meanwhile, already recorded, the checks), and the moved object when the record fails after the move. Test: cancelled/archived between upload and record → 409 and the upload gone. Uploads never recorded: S53's lifecycle rule on `uploads/` (pending.md).
3. **`useFiles` on a 403 (should fix):** hides the card, as observations'. No unit test: the hook needs a DOM (Vitest here runs in Node, as for `useObservations`).
4. **Download replaced the app on a storage error (should fix):** `startDownload` now loads the link in a hidden frame and shows "The file couldn't be downloaded. Try again." when a page loads there. J13 routes the download to a 403 and checks the message and that the page stays (it failed before the fix), and that a good download shows no error. A 409 on Download (removed in another tab) also reloads the list (test report 1's note 2).
5. **A wrong-size record deleted another upload (may fix):** now it deletes only the staging object, which nothing recorded uses.
6. **The dev routes by type assertion (may fix):** only a `*storage.Local` gets them.
7. **Cleanups:** in pending.md ("From S50's verification 1").

**Go changed:** restart `make dev` before the retest.

Results (15 Nov): `make lint` clean; `make test` all ok (Vitest 412 + 25 + 653, CDK 132); `make test-integration` all ok; J13 passed (web changes, against the conductor's running API, before its restart).

After the conductor restarted `make dev` on the fixed code (15 Nov): J13 passed (8 s); `make e2e` **125 passed, 5 skipped** (Cognito-only) in 14 min 53 s. No code changed in this step.

## Test report 2 (15 Nov): all passed, 16 of 16

One cosmetic note, fixed test-first (web only, no Go): after Go refuses a file (T-04), the box kept it, so Upload sent it again. Now a 400 clears the file from the box, as the checks before sending do; a network failure keeps it. J13 checks that Upload then says "Choose a file first." (it failed first). J13 passed; Vitest passed.

## Verification 2 (15 Nov): Needs fixes, done

[verify.md](verify.md) (Verification 2). Each test-first:
1. **A form posted during the record swapped in unchecked bytes (must fix).** `recordFile` now, inside the episode's lock, moves the upload to its final key and then reads it **there** (which no form can write) and re-runs the size, type and signature checks (`uploadProblem`, shared with the first check); a mismatch is a 400, the transaction rolls back, and the deferred cleanup deletes the moved object. Test: `Recorder.OnMove` puts other bytes at the staging key just before the move (as a re-post would); the record is refused with "what's inside doesn't match its name", no row, no notes line, nothing at either key (it failed first: 201).
2. **`S3.Move` could orphan the final object (should fix).** Once the copy is made the move counts as done; a failed delete of the staging copy is only logged (S53's lifecycle rule on `uploads/` expires it). Test: `TestS3Move` with a failing delete.
3. **`S3.Move` overwrote (should fix).** The copy is now conditional, `IfNoneMatch: "*"` (the SDK's `CopyObjectInput` has it; S3 answers 412 for an existing key), so `Storage.Move`'s "never replaced" holds on S3 too. Test: `TestS3Move` checks the condition is sent.
4. **`Local.Move`'s order (may fix):** the data first, then its `.type`; if the type can't follow, the data goes back.
5. **`FileKeyTaken` names the trust (may fix):** `storage_key` and `org_id`.
6. **Download in Safari and against S3:** already in pending.md for S53.
7. **Cleanups:** pending.md ("From S50's verification 1", the verification 2 line).

**Go changed:** restart `make dev` before the retest.

Results (15 Nov): `make lint` clean; `make test` all ok (Vitest 412 + 25 + 653, CDK 132); `make test-integration` all ok.

`make e2e` (against the conductor's running API, still on the code before these Go fixes; the web side is current): see the line below.
- 125 passed, 5 skipped (Cognito-only), J13 included, in 14 min 36 s. J13 needs no new Go code to pass (the new check only refuses a swapped upload), but the tester needs the restart.

## Test report 3 (15 Nov): all passed, 5 of 5

No code changed. Its one cosmetic note ("Choose a file first." stays through unrelated actions until a new file is picked) is in pending.md.
