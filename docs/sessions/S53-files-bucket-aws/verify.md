# S53 verification

## Verification 1 (19 Nov 2026)

**Verdict: Verified.** Everything in the brief is built and deployed to QA except the one item that can only follow a push: the pipeline's own run (hand check H-1). Nothing blocks the commit. The notes below are minor and are in pending.md ("From S53's verification").

### What I checked myself

- **The change:** 19 changed and 6 new files, read in full against the brief, [answers.md](answers.md) and the plan. Scope matches; the four differences from the brief (the stack's name, the `uploads/` rule, `s3:ListBucket`, the account in the bucket's name) are each explained and recorded in decisions.md and the plan.
- **QA's bucket, read with the AWS CLI (read-only), matches the code:**
  - public access: all four blocks on; encryption `AES256`; versioning off;
  - CORS: one rule, POST and GET, QA's web address only;
  - lifecycle: one rule, `unrecorded-uploads`, `uploads/`, 1 day;
  - bucket policy: only the Deny for plain http;
  - keys: 25 `<org>/<episode>/<uuid>` and 3 `uploads/<org>/<episode>/<uuid>` (the tester's, from 18 Nov 09:48–09:50 UTC, not yet due to expire); no file name in any key.
- **Who may use the bucket on QA** (each Lambda's role, read from IAM): staff-api and patient-api have exactly `s3:PutObject`, `s3:GetObject`, `s3:DeleteObject` on the objects and `s3:ListBucket` on the bucket. The jobs Lambda has the name (`STORAGE=s3`, `FILES_BUCKET`, `CONFIG_STRICT=true`) and no S3 right. The evaluate Lambda has neither.
- **Without credentials, with `curl`:**
  - an object, the bucket's listing, plain http: 403 each; an unsigned form POST is refused;
  - a CORS preflight from another site: 403; from QA's address: 200;
  - QA's API: staff's and the patient's files routes answer 401 without a session; the local store's dev routes (`/api/dev/storage/upload`, `…/download`) are 404 on QA.
- **QA runs this tree's Go code:** the three Go Lambdas were last deployed 18 Nov 06:35 UTC, after the last change to any Go file. The only later change is a comment in `infra/files_stack.py`.
- **Not repeated:** the browser cases on QA (they need Rahul to type each Cognito password and code). Test report 1 covers them (14 of 14), and the checks above cover the same risks from outside the browser.

### Findings, worst first (all minor; none blocking)

1. **pending.md overstated one check; corrected.** It said "J13's refused link is now S3's too, passed on QA in Chromium". J13 only *matches* S3's link now; the answer is still the test's own stubbed 403 (`e2e/journeys/test_j13_files.py:119-122`). The builder's and the tester's expired-link checks used `curl`. So **S3's real error page in the hidden download frame hasn't been seen in any browser.** I reworded the line and added Chrome to hand check H-2.
2. **A Lambda timeout can still leave a copy with no row** (`apps/api/internal/httpapi/files.go:264-268`). The fix cleans up in a deferred function, which doesn't run if Lambda stops the function at its 25 s limit between the copy and the commit. The object is then at its final key, where no lifecycle rule applies. It's narrow (the measured copy is about 1 s) and no one can see the object in the app. For C10: a retention job that compares objects with rows.
3. **The move has no time limit while it holds the episode's lock** (`files.go:266`). `context.WithoutCancel` drops the request's deadline too. On Lambda the 25 s limit bounds it; on a long-running server a stalled S3 call would hold the lock. A `context.WithTimeout` around it would fix that.
4. **A retried copy fails the record** (`apps/api/internal/storage/s3.go:118`). If S3 makes the copy and the reply is lost, the SDK sends it again, and `If-None-Match: *` answers 412. The record is then a 500 and both objects are deleted. Nothing is left inconsistent; the user uploads again.
5. **No versioning on the bucket** (`infra/files_stack.py:41`), while both APIs may delete any object. A wrong delete of a recorded file can't be undone. It isn't in the brief; decide it with retention and KMS in C10.
6. **A real stage's bucket is kept with a fixed name** (`files_stack.py:69`). If its first deploy fails after the bucket is made, or the stack is deleted and made again, the name is taken until someone imports or deletes the bucket by hand. Add that to C10's runbook.
7. **The APIs point at the bucket before FilesStack makes it** (`infra/stage.py:57`). On a stage's first deploy, files answer 500 until FilesStack finishes; if it fails, until someone fixes it. QA is past this. A first deploy has no users.
8. **`STAGING_PREFIX = "uploads/"` is a hand copy of Go's staging prefix** (`files_stack.py:23`), and no test ties them. If Go's changes, the lifecycle rule stops matching and says nothing.
9. **The comments on `moved` are out of date** (`files.go:196`, `:207`): it now means the move was tried, not that the object is at its final key.
10. **`test_only_staff_api_and_patient_api_may_use_the_bucket` reads only inline IAM policies with `s3:` actions** (`infra/tests/test_files.py:109`). A managed policy or a `*` action would pass it. Fine today; nothing grants that way.

### Checklist

- **Scope:** done, except the pipeline's run (H-1), which needs the push.
- **Tests first:** no new route. The Go change has its integration case (`TestRecordFile`, the lost reply) and a unit test (`TestNewS3ChecksumsOnlyWhenAsked`). The stack has 12 CDK tests. J13 is the journey.
- **Tenant isolation:** unchanged. Keys still start with the trust's id; the tester's Val (another hospital) and Bea (another trust) got 404.
- **Nothing hardcoded for the UK:** the grep finds only comments. The bucket's name comes from `countries.py`; the second-country test still passes.
- **Security:** no secret or connection string in the change. The account id in the docs and test plan is an identifier, not a secret, and is already in `countries.py`. No patient data in keys, logs or messages (R-05). The bucket is private.
- **Docs:** the plan, both tables, decisions.md (18 Nov), pending.md, infra/README.md, saas-requirements §13 and CLAUDE.md are updated. `repocheck` passes.

### Test results (19 Nov, this tree)

- `make lint`: clean.
- `make test`: Go ok; Vitest 421 + 25 + 661 passed; CDK 144 passed.
- `make test-integration`: all 33 packages ok.
- J13 locally (`make e2e ARGS=journeys/test_j13_files.py`, against a `make dev` I started and stopped): **3 passed**.
- **Not run by me:** the other journeys locally (the builder's run, 18 Nov: 127 passed, 5 skipped), and any journey on QA (the builder's: J13 3 passed, twice).

### Hand checks for Rahul

- **H-1** After the push: CodePipeline → `poised` is green, with `test_j13_files.py` passed in its E2E step. Push S50–S53 together.
- **H-2** A real iPhone on Safari: Take a photo (HEIC), Send to the hospital; Download a shared file. **And in Safari and Chrome on QA:** get a file's Download ready, wait out a link (or remove the file in another window), and check the card says "The file couldn't be downloaded. Try again." with the app still on the page (finding 1).

### Suggested commits

1. `S53: the files bucket (FilesStack), STORAGE=s3 on AWS`: `infra/files_stack.py`, `infra/countries.py`, `infra/api_stack.py`, `infra/stage.py`, `infra/tests/test_files.py`, `infra/tests/test_stacks.py`, `infra/tests/test_pipeline.py`.
2. `S53: S3: clean up a copy whose reply was lost; no checksum log lines`: `apps/api/internal/httpapi/files.go`, `files_integration_test.go`, `apps/api/internal/storage/recorder.go`, `s3.go`, `s3_test.go`.
3. `S53: J13's refused download matches S3's link too`: `e2e/journeys/test_j13_files.py`.
4. `S53: docs`: `infra/README.md`, `docs/saas-requirements.md`, `docs/decisions.md`, `docs/pending.md`, `docs/plans/README.md`, `docs/plans/c8-files.md`, `docs/sessions/README.md`, `CLAUDE.md`, and this folder.
