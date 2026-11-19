# S53 build notes: the files bucket on AWS

Builder, with Rahul there (`/build-session S53`), 18 Nov 2026.

## Rahul's answers ([answers.md](answers.md))

1. A lifecycle rule on `uploads/` only (1 day); recorded files are never expired (retention stays C10's).
2. S3's move gap (S50 verification 3): fixed here.
3. Deploy QA by hand with `PROFILE=AdministratorAccess-026090536258` (brings S50–S52 too). No push without asking.

## What was built

**CDK (`infra/`)**
- **`files_stack.py`, `FilesStack`** (`poised-<env>-files`), after WebStack (its CORS names the web address) and ApiStack (it grants the two roles), like AuthStack:
  - the bucket **`poised-<env>-files-<account>`**: `countries.py`'s new `Environment.files_bucket` (bucket names are global, so the account is in it; A-20);
  - all public access blocked, S3-managed encryption (`AES256`), TLS only (`enforce_ssl`: the bucket policy only denies plain http), `BucketOwnerEnforced` (no ACLs);
  - CORS: POST and GET from the web address only (Amplify's `https://main.<default domain>` until there's a domain), no headers, max age 3000 s;
  - one lifecycle rule, `unrecorded-uploads`: `uploads/` expires after 1 day (answers 1);
  - an IAM policy on **staff-api's and patient-api's roles only**: `s3:PutObject`, `s3:GetObject`, `s3:DeleteObject` on the objects; `s3:ListBucket` on the bucket, **only so a missing object is a 404**: without it S3 answers HeadObject on a missing key with 403, and Go's `checkUploaded` would answer 500 instead of "The file didn't arrive" (400);
  - QA: deleted with the stack (`DeletionPolicy: Delete`), once emptied by hand; no `autoDeleteObjects` (it adds a Lambda allowed to delete every file). A real stage: `Retain`.
- **`api_stack.py`:** `STORAGE=s3` and `FILES_BUCKET` for all three Go functions (the jobs Lambda only to start: Go's strict config needs it; no right to the bucket).
- **`stage.py`:** `FilesStack` after WebStack.

**Go**
- **`httpapi/files.go` `keepUpload`:** `moved` is set before `Storage.Move`, and the move runs with `context.WithoutCancel` (S50 verification 3, answers 2): a copy made on S3 whose reply is lost is now deleted with the staging object.
- **`storage.Recorder.FailAfterMove`:** the fake's way to play that (the move happens, then an error).

- **`storage.NewS3`:** the S3 client checks a response's checksum only when asked (`ResponseChecksumValidation: WhenRequired`). Found on QA: `Head` reads only a file's first 16 bytes, which S3 can't checksum, and the SDK logged `DEBUG Response has no supported checksum…` for every read (two to four lines per upload) into the APIs' logs. Test: `TestNewS3ChecksumsOnlyWhenAsked`.

**E2E**
- **J13:** the "storage refuses the link" step now intercepts S3's presigned GET too (any URL with `X-Amz-Signature=`), not only the local store's route, so it means the same on QA.

**Docs:** `infra/README.md` (FilesStack; empty the bucket before `destroy-stacks`), saas-requirements §13 (the Files stack; A-22's MinIO line).

## Differences from the plan and brief

- The plan's stack name `DataStack` is **`FilesStack`**: it holds only the bucket (the SSM parameters are made by `make aws-setup` and the other stacks).
- The brief's "no lifecycle rule yet" now has one exception: `uploads/` (answers 1).
- `s3:ListBucket` beside put, get and delete (above).
- The bucket's name has the account in it (`poised-uk-qa-files-026090536258`): bucket names are global across AWS.

## Tests

- **CDK** `infra/tests/test_files.py` (written first, 12 failing): the name from `countries.py`; private, encrypted, no ACLs; TLS-only policy that grants nothing; CORS POST and GET from the web address only (and a fixed one); the `uploads/` rule only; QA deletes, a real stage retains; the three Go functions get `STORAGE`/`FILES_BUCKET`; only staff-api and patient-api have any `s3:` grant, in the files stack only, with exactly those four actions on the bucket and its objects; nothing else names the bucket, no auto-delete function; the stack's order. `test_stacks.py` and `test_pipeline.py` include the new stack (a second country still has nothing of the UK; every resource tagged; 4 deploy actions per stage).
- **Integration** `TestRecordFile/the_move's_reply_lost_after_the_copy…` (written first, failed with "final true"): 500, no row, nothing left at either key.

## Results (18 Nov, local)

- `make lint`: clean.
- `make test`: Go all ok; Vitest 421 + 25 + 661 passed; CDK 144 passed.
- `make test-integration`: all 33 packages ok.
- `make e2e` (against `make dev`): **127 passed, 5 skipped** (13 min 20 s).

## On QA (18 Nov, deployed by hand)

1. **`make deploy-qa PROFILE=AdministratorAccess-026090536258`** passed: the five stacks (`poised-uk-qa-files` new, 42 s; the API's new variables), Neon migrated 00038 → **00041** (S50–S52's) and seeded, test users, the web app (job 21). Both APIs' start-up lines end `files bucket poised-uk-qa-files-026090536258`.
2. **S3 itself, with a form signed by `storage.S3` (a throwaway Go program, not committed; Rahul's SSO role, not the Lambdas')**:
   | Check | S3's answer |
   | --- | --- |
   | 26 MB through a form signed for a PDF | **400 EntityTooLarge** |
   | the form's Content-Type changed to text/html | **403** "Policy Condition failed: eq $Content-Type application/pdf" |
   | the form's key changed to the final key | **403** "Policy Condition failed: eq $key uploads/…" |
   | the form as signed | 204 |
   | `Head`: size, type, first bytes; a missing key | 35, `application/pdf`, `%PDF-1.4…`; `ErrNotFound` |
   | `Move` to the final key; then again over it | done, staging gone; **412 PreconditionFailed** (`If-None-Match: *` works on CopyObject) |
   | the signed download | **from S3's own address**, 200, `Content-Disposition: attachment; filename*=utf-8''ECG%20r%C3%A9sum%C3%A9.pdf`, `Content-Type: application/pdf` |
   | the object without a signature | **403 AccessDenied** |
   | the signed link over plain http | **403**, "explicit deny in a resource-based policy" (TLS only) |
   | a link 2 s past its expiry | **403 "Request has expired"** |
   | CORS preflight POST from QA's address / another site | 200 with `Access-Control-Allow-Origin` QA's / **403** |
3. **J13 on QA** (`make e2e-users`, then `make e2e E2E_BASE_URL=https://main.d33kh0gi8vk83v.amplifyapp.com ARGS=journeys/test_j13_files.py`): **3 passed** (81 s), through the Lambdas' own roles: the clinician's two files, the download (and the refused link, now S3's), the patient at phone size (WebKit) seeing only the shared one and uploading a photo, the clinician downloading it, the POA Summary; and the HQ's file question. The bucket then held 7 recorded files and no staging copies; the APIs' logs had no error, denial or 500.
4. **The SDK's checksum line** (above) found in those logs; fixed, `make deploy-stacks`, J13 on QA again **3 passed**, and the two APIs' logs since: **0** DEBUG, error or denied lines.
5. **Every journey on QA, from the Mac** (`make e2e E2E_BASE_URL=…`): **111 passed, 8 failed, 13 skipped** (26 min). **None of the failures is S53's or touches files:**
   - `test_audit::test_another_trusts_admin_sees_nothing_of_trust_a`: the audit CSV export is over Lambda's 6 MB reply limit (staff-api's log: `…response: got unexpected status code: 413`). Known (pending.md, S11 verification 1, finding 5); it also failed in the pipeline's last three runs (14–15 Nov, the only failure there).
   - **J12, 6 tests** (observations and assessments): they fail every time from the Mac (re-run: the same 6) and passed in all three of the pipeline's runs. J12's `add` helper clicks **Save reading** and goes on without waiting for the save; from the Mac each call to eu-west-2 is slow enough that the next reading's clicks land while the form is still saving and are lost (the trace: height, weight and the first blood pressure POSTed 201, the second never sent). A test-only weakness (pending.md, "From S53's build"), not a regression.
   - `test_tasks_worklists::test_a_task_puts_the_episode_in_open_tasks_until_it_is_done`: passed on the re-run (a flake).
   - J13 (all three) passed in this run too.

## Suggested commits

1. `S53: the files bucket (FilesStack), STORAGE=s3 on AWS` — `infra/files_stack.py`, `countries.py`, `api_stack.py`, `stage.py`, `infra/tests/test_files.py`, `test_stacks.py`, `test_pipeline.py`.
2. `S53: S3: clean up a copy whose reply was lost; no checksum log lines` — `httpapi/files.go`, `storage/recorder.go`, `storage/s3.go`, `storage/s3_test.go`, `files_integration_test.go`.
3. `S53: J13's refused download on S3 too` — `e2e/journeys/test_j13_files.py`.
4. `S53: docs` — `infra/README.md`, `saas-requirements.md`, this folder, decisions.md, pending.md, the plan and session tables.

## Test report 1 (19 Nov): all passed, 14 of 14

[test-report-1.md](test-report-1.md). No code changes. What the tester found, and what I did:
1. **CORS doesn't stop another site's upload being stored** (T-07 passed as written, but S3 kept the post): a form POST has no preflight, so CORS only hides S3's answer from the other site. Expected: the signed form (key, type, size, 15 minutes) and `POST …/files` are the controls, and the `uploads/` rule deletes it after a day. Reworded T-07, the comment in `files_stack.py`, `infra/README.md`, saas-requirements §13 and decisions.md (18 Nov) so none of them says CORS keeps files safe.
2. **Val's email in setup 3 was wrong:** fixed to `val.clinician@trust-a.example` (noted at the top of the test plan).
3. A signed form can be posted again until it expires: fine as built (`POST …/files` checks what's there, then moves it). Recorded with 1 in decisions.md.
4. S3's 403 over http names the role, the account and the key: AWS's standard wording, shown only to someone holding a signed link. No action.
5. Phone size ran at 500 px (Chrome's narrowest); J13's patient test runs at 390×844 in WebKit, and H-2 is a real iPhone.

Hand checks for Rahul: **H-1** the pipeline after the push (J13 in its E2E step), **H-2** a real iPhone on Safari.
