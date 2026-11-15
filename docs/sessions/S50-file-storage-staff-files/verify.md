# S50 verification

## Verification 3 (15 Nov 2026, automatic run; the extra round Rahul approved)

**Verdict: Verified.**

Verification 2's fixes are in and hold. The record now moves the upload to its final key under the episode's lock and checks it again there, where no form can write. I re-ran verification 2's race script against the running API (restarted on the fixed code at 12:50). In 25 attempts, 4 were recorded, each holding the original PDF bytes, and 21 were refused with the plain "isn't really a PDF" message. The race episode has 8 objects at its final keys and 8 rows, so nothing was orphaned. Test report 3 passed, 5 of 5. Nothing needs Rahul's decision.

### Findings, worst first (none blocking; all recorded in pending.md)

1. **S53. If an S3 copy succeeds but its reply is lost, the final object has no row** (`apps/api/internal/httpapi/files.go:218`; `moved` is set only after `Move` returns). This happens when the request's context is cancelled mid-`CopyObject`. The cleanup then deletes only the staging key. It's S3-only, and S3 isn't used until S53. Fix there: set `moved` before calling `Move`, and use `context.WithoutCancel` for the move and the cleanup.
2. **S53. The S3 copy and the reads run while the episode's row lock is held** (`files.go:203–229`). This was verification 2's own suggestion, and it's safe. Measure a 25 MB record on QA.
3. **Small. A `Move` that finds the staging object gone is a 500, not a 400** (`files.go:219`). This needs two tabs recording one upload, and the panel stops double clicks (test report 3). Map `storage.ErrNotFound` to "The file didn't arrive."
4. **Small, older than S50. `optionalReason` counts its 1,000 limit in bytes** (`statuses.go:195`), while the UI and the database count characters. `Local.Head` answers a data file with no `.type` with a 500 (dev store only).
5. **Already recorded:** `startDownload` needs checking on Safari and S3 (S53). `CONFIG_STRICT` needs `STORAGE=s3` and `FILES_BUCKET`, so **don't push before S53** (pending.md). The commits below are local only.
6. **Considered, not a finding:** the local store's dev download route isn't `audited`. Signing the link is (`file.download`), and on AWS the bytes come from S3 directly, as they will there.

### Checked and fine

- **Verification 2's fixes:**
  - the re-check at the final key, with `Recorder.OnMove`'s integration case;
  - `S3.Move`: the copy is the move, a failed staging delete is only logged, and the copy is conditional with `IfNoneMatch: "*"` (the field exists on `CopyObjectInput` in the pinned SDK v1.114.10);
  - `Local.Move` moves the data first;
  - `FileKeyTaken` names the trust.
- **Spot checks in Chrome against `make dev`:**
  - Cara: a text file named `.pdf` was refused with the plain message, and the box cleared;
  - a PNG uploaded as Shared was listed (name, size, who, when, badge), downloaded to `~/Downloads/Verify3 photo.png` with its bytes intact, and the page stayed;
  - it was still listed after a reload of the deep link, and on the POA Summary;
  - Remove: 422 without a reason, 204 with one, then a Download of the removed file was a 409.
- **Tenancy:** Val (Hospital A2) and Bea (Trust B) got 404 on all six routes on Hospital A1's episode, and the file was unchanged.
- **Files turned off:** with `feature.files` off for Hospital A1 (set by Sam), the episode's `filesOn` was false, `GET …/files` was 403, and the Files card and the POA Summary's Files list were gone. The setting was then restored to the default.
- **A-20:** the grep finds nothing new. **repocheck:** passes.

### Test results (15 Nov, this verification)

- `make lint`: clean.
- `make test`:
  - Go: all ok, `repocheck` included;
  - Vitest: 412, 25 and 653 passed;
  - CDK: 132 passed.
- `make test-integration`: all 33 packages ok.
- `make e2e`, against the conductor's `make dev` on the latest code: **125 passed, 5 skipped** (the Cognito-only ones) in 14 min 2 s, J13 included.
- Test report 3: 5 of 5 passed.

### Commits (made locally, not pushed)

1. `S50: files rules and storage (local, S3, recorder)`
2. `S50: STORAGE config`
3. `S50: the files table and routes`
4. `S50: the Files card and the POA Summary's list`
5. `S50: J13 starts`
6. `S50: docs` (including the conductor's S50–S52 answers: decisions.md, the sessions README rows, and the answers.md files for S50, S51 and S52)

### Hand checks for Rahul

None.

### Next

`/build-session S51`

## Verification 2 (15 Nov 2026, automatic run)

**Verdict: Needs fixes.**

Verification 1's fixes are in, and test report 2 passed, 16 of 16. The staging key stops a form posted *after* the record from changing the file. But the record still checks one object and then moves whatever is at the staging key by the time of the move, so the second type check can still be bypassed. I reproduced it on the running app. Two smaller storage gaps come from the same code. Nothing needs Rahul's decision.

### Findings, worst first

1. **Must fix. A form posted *during* the record still swaps in bytes that were never checked** (`apps/api/internal/httpapi/files.go:197` `checkUploaded` reads the staging object; `:217` `s.storage.Move` moves whatever is there by then; `storage/local.go:142`; `storage/s3.go:111`).
   - Between the `Head` and the `Move` there is the episode lock, `AddFile` and the General notes insert: several database round trips. The upload form stays valid for 15 minutes, so it can be posted again inside that window.
   - **Reproduced** as Cara against `make dev`: a script (`race.py` in the verifier's scratchpad) uploaded a real PDF, then called `POST …/files` while four threads re-posted the same form with 17-byte "PDF" and plain-text bodies in turn. **The second attempt recorded a file whose stored bytes are `not a pdf, swap!!`, typed `application/pdf`.** It is on episode 32c6e9a7… (Hospital A1), file 5e341897…, now marked Removed with the reason "Made-up: S50 verification 2 race check".
   - Why it matters: it's the same bypass verification 1 found, with a smaller window. A script hits it in a couple of tries, and S51 gives patients this upload path.
   - **Suggested fix (no question for Rahul):** check the object at its **final** key, which no form can write. Keep the `Move` inside the locked transaction, then `Head` the final key and re-run the size, type and signature checks before the commit. A refusal is a 400, and the deferred cleanup deletes the final object (`moved` is already true).
     - This works for every store.
     - Don't move outside the lock: on S3 a second concurrent record could copy over a final key that the first is about to record.
     - An extra option for S3 only: pass the `Head`'s ETag to `CopyObject` as `CopySourceIfMatch`.
   - **Test:** a store wrapper (or a `Recorder` hook) that replaces the staging object between `Head` and `Move`, as a re-post would. The record must then be refused and leave nothing at either key. Add an integration case for it.
2. **Should fix. `S3.Move` can leave an orphan at the final key** (`storage/s3.go:120`). If `CopyObject` succeeds and the `DeleteObject` of the staging key fails, `Move` returns an error, `moved` stays false, and the deferred cleanup deletes only the staging key. The final object then has no row.
   - Option 1: once the copy has succeeded, report the move as done and only log a failed staging delete (S53's lifecycle rule on `uploads/` catches it).
   - Option 2: have `recordFile` always delete the final key on a refusal after the move was attempted.
   - Test it with the fake S3 client in `s3_test.go`.
3. **Should fix (small). `S3.Move` overwrites, though `Storage.Move` says it never replaces** (`storage/s3.go:112` against `storage.go:30`; `Local.Move` refuses). It's safe today, because the episode lock and the unique key keep two records of one key apart. Either make the S3 copy conditional (`IfNoneMatch: "*"`, if `CopyObject` supports it; check the SDK and the docs) or correct the interface comment, so S51 doesn't rely on a guarantee AWS doesn't give.
4. **May fix. `Local.Move` renames the `.type` file before the data** (`storage/local.go:160`). If the second rename fails, a stray `.type` is left at the final key. Rename the data first, or put the `.type` back on failure. This is the dev store only.
5. **May fix. `FileKeyTaken` names no trust** (`db/queries/files.sql:46`, against the file's own header "every query names the trust too"). The key starts with the trust's id, which `FinalKeyOf` checked, so nothing leaks. Adding `org_id` keeps to the rule, and so does relying on `AddFile`'s ON CONFLICT alone.
6. **Note, no fix now. `startDownload` reads any frame `load` as a failure** (`apps/web/src/features/episodes/files.ts:114`). Chromium fires no `load` for an attachment, and test report 2 and J13 checked that. Safari and S3's cross-origin answers (S53) aren't checked. Add a line to pending.md for S53: check Download in Safari and against the real bucket.
7. **Cleanups (optional):**
   - `removeFile` repeats `requiredReason` (`statuses.go`) as `optionalReason` plus an empty check (`files.go:358`);
   - the visibility check and its message are written twice (`files.go:186`, `:314`).
8. **Already recorded, not a fix:** `CONFIG_STRICT` needs `STORAGE=s3` and `FILES_BUCKET`, and infra sets neither. So QA won't start on this code until S53 (pending.md). The commits stay local.

### Checked and fine

- **Verification 1's fixes, each:**
  - the staging key (a form posted after the record no longer changes the file, as T-17 showed);
  - a refused record deletes its upload;
  - `useFiles` on a 403;
  - Download through a hidden frame;
  - a wrong-size record deletes only the staging object;
  - dev routes only for `*storage.Local`.
- **Tenancy, against the running API:**
  - Val (Hospital A2) and Bea (Trust B) got 404 on all five of list, download, upload-url, share and remove on Hospital A1's episode;
  - every list and get query names `org_id`.
- **The triggers:** no edit but sharing and one removal, and no delete but the episode's own.
- **A-20:** the change adds no UK value.
- **Docs and repocheck:** as in verification 1; `repocheck` passes.

### Test results (15 Nov, this verification)

- `make lint`: clean.
- `make test`:
  - Go: all ok, `repocheck` included;
  - Vitest: 412, 25 and 653 passed;
  - CDK: 132 passed.
- `make test-integration`: all packages ok (exit 0).
- `make e2e`: not re-run here. The builder ran 125 passed and 5 skipped after the conductor's restart; re-run it after the fixes.
- Test report 2: 16 of 16 passed.
- Spot checks: the race above, against the running API (the browser can't time it), and the tenancy checks. No browser spot checks this round, since the verdict is already Needs fixes; do them in verification 3.

### Suggested commits (once verified)

The same as verification 1's: the five step commits, then `S50: docs`. The docs commit includes the conductor's S50–S52 answers in decisions.md, the sessions README rows, and the answers.md files for S50, S51 and S52.

### Hand checks for Rahul

None.

### For the builder

"Verification found problems: read `docs/sessions/S50-file-storage-staff-files/verify.md`, fix them test-first, then ask me for a retest."

## Verification 1 (15 Nov 2026, automatic run)

**Verdict: Needs fixes.**

Everything in the brief is built. The tests pass, tenancy holds, and the five route cases are there for all six routes. One problem blocks: the second type check (S50 answers 3) can be bypassed after a file has been recorded. I reproduced it in the browser. There is also one gap in cleaning up storage. Nothing needs Rahul's decision.

### Findings, worst first

1. **Must fix. A recorded file's bytes can be swapped after the first-bytes check** (`apps/api/internal/httpapi/files.go:174` `recordFile` / `checkUploaded`; `apps/api/internal/storage/local.go:290` `keep` renames over an existing file; the same applies to S3, since a presigned POST overwrites the key until it expires).
   - The signed upload form keeps working for its whole 15 minutes, and its key is the recorded file's key.
   - So someone holding the form can post a real PDF, record it (the check passes), then post the same form again with any bytes, still declared as `application/pdf`. A second record is a 409 (`FileKeyTaken`), so the new bytes are never checked.
   - **Reproduced** as Cara on the running app (episode c052be6c…, file "Verify overwrite.pdf"): upload 204, record 201, re-post with plain text 204. The download then returned the plain text. The file is now marked Removed, with a made-up reason.
   - Why it matters: with no virus scan (A-14), this check is the main guard Rahul agreed to. S51 lets patients upload through the same mechanism.
   - **Suggested fix (builder's choice, no question for Rahul):** the form uploads to a staging key, for example `uploads/{org}/{episode}/{uuid}`. `POST …/files` checks the staging object, then moves it to the final `{org}/{episode}/{uuid}`: S3 `CopyObject` + `DeleteObject`, or a rename in `Local`. The row records only the final key, which no form can ever write to.
   - Add an integration test: re-posting the form after the record leaves the recorded file's bytes unchanged. Add a `Local` unit test too.
   - A staging prefix also lets S53 add a lifecycle rule that expires abandoned uploads (finding 2). Note that for S53 in `docs/pending.md`.
2. **Must fix (small). A checked upload that is then refused stays in storage with no row** (`files.go:179–196`).
   - When `lockedEpisode` refuses after `checkUploaded` has passed, nothing deletes the object. This happens when the episode was cancelled or archived meanwhile (409), or when `AddFile`'s ON CONFLICT hits.
   - A patient document then sits in storage outside the retention job. pending.md's C10 note assumes every object has a row.
   - Delete the object on those refusals, with a test (archive between the upload and the record → 409, and the object is gone).
   - Uploads that are posted but never recorded (the tab is closed) are the same kind of orphan. With finding 1's staging prefix, S53's lifecycle rule handles those; record that in pending.md.
3. **Should fix. `useFiles` doesn't treat a 403 as "off"** (`apps/web/src/features/episodes/FilesPanel.tsx:30–40`). `useObservations` and `useAssessments` do (`ObservationsPanel.tsx:35`). If files are turned off while the page is open, the next reload of the list shows a red "Files aren't turned on at this hospital.", or "Couldn't be loaded: …" on the POA Summary, where the other cards would just disappear. Copy the same `ApiError` 403 handling, and add a unit test if the hook is testable.
4. **Should fix. `startDownload` navigates the whole page when storage answers with an error** (`apps/web/src/features/episodes/files.ts:104`).
   - This happens when the link has expired or the object is missing (finding 2, or later the retention job). Storage then sends an error body (JSON locally, XML on S3) with no attachment header, and the app tab is replaced by it.
   - One option: download through a hidden `iframe`, so an error lands there and not in the app.
   - Another: leave the code as it is and record the gap in pending.md for S53, where S3's own errors can be checked.
5. **May fix. A record call with a wrong size deletes the upload behind its key** (`files.go:228`). Any clinician at the hospital, or a stale retry, can send another upload's key on the same episode with the wrong size. That deletes the object, and if it races a correct record, it leaves a row with no object. This is low risk, since it needs staff at the same hospital acting on the same episode. With finding 1's staging key, deleting only the *staging* object makes the race harmless: the move fails and the record is refused.
6. **May fix. The local store's dev routes are mounted by type assertion** (`apps/api/internal/httpapi/router.go:121`): any `Storage` with a `Routes` method gets sign-in-free routes on every router. It's safe today (`CONFIG_STRICT` refuses `STORAGE=local`), but it would be clearer to mount them explicitly where `serve.Storage` picks the local store, as `DEV_LOGIN` gates the dev login.
7. **Cleanups (optional, no behaviour change):**
   - `filesOn` and `filesFeature` are a third copy of the observations and assessments opt-in helpers (`files.go:59`).
   - The read-only status check is copied into a fifth panel (`FilesPanel.tsx:48`).
   - `S3.Head` makes two calls where one ranged `GetObject` would do (`s3.go:70`).
8. **Already recorded, not a fix:** pushing S50 before S53 stops QA starting, because `CONFIG_STRICT` needs `STORAGE=s3` and `FILES_BUCKET` and infra doesn't set them yet. It's in pending.md. These commits stay local: never push before S53.

### Checked and fine

- **Scope:** everything in the brief is built. The only extras are the ones the build notes list: `apitest.Options.LocalFiles` and `Client.DoRaw`.
- **Tests first:**
  - every one of the six routes has the five cases;
  - plus read-only episodes, files off, the renamed-file refusals, the triggers, the audit rows and the real local store end to end;
  - unit tests for `internal/files`, `internal/storage` (Local, S3 with the real presigner) and config;
  - Vitest `files.test.ts`; J13.
- **Tenant isolation:**
  - every query names `org_id`, and `KeyOf` ties the key to the trust and the episode;
  - spot-checked as Val (Hospital A2) and Bea (Trust B): list, download, upload-url and remove on Hospital A1's episode were all 404;
  - a tampered dev-storage upload was 403.
- **A-20:** the grep finds nothing new (only older comments in `format.ts` and tests). The bucket name comes from config only.
- **Security:**
  - no secrets in the diff;
  - the local store's signing key is derived from `TOKEN_SECRET`;
  - downloads are always `attachment` + `nosniff` + `no-store`;
  - the patient's JSON carries no files (tester's R-05);
  - the patient router gets only the signed dev-storage routes.
- **Docs:** CLAUDE.md, decisions.md (the builder's entry and the conductor's "15 Nov 2026: S50–S52 answered"), pending.md, the C8 plan, the plans README, the sessions README rows and e2e/README are updated. The repocheck passes in `make test`.
- **The UI:** the episode page lists the files, with the removed ones struck through and their reasons, and the General notes lines are right.

### Test results (15 Nov, this verification)

- `make lint`: clean.
- `make test`:
  - Go: all ok, `repocheck` included;
  - Vitest: 412, 25 and 653 tests passed;
  - CDK: 132 passed.
- `make test-integration`: all packages ok (exit 0).
- `make e2e`: not re-run. The builder ran 125 passed and 5 skipped (Cognito-only), J13 included. It should be re-run after the fixes.
- Test report 1: 21 of 21 passed.

### Suggested commits (once verified)

As the build notes list them, one per step with its tests:

1. `S50: files rules and storage (local, S3, recorder)`
2. `S50: STORAGE config`
3. `S50: the files table and routes`
4. `S50: the Files card and the POA Summary's list`
5. `S50: J13 starts`
6. `S50: docs` (including the conductor's S50–S52 answers in decisions.md, the sessions README rows, and the answers.md files for S50, S51 and S52)

### Hand checks for Rahul

None.

### For the builder

"Verification found problems: read `docs/sessions/S50-file-storage-staff-files/verify.md`, fix them test-first, then ask me for a retest."
