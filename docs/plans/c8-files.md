# C8: Files

**Goal:** clinicians and patients share files on an episode.

**Requirements:** FIL-01…05 (FIL-06 is a Could), A-14 (no virus scan), A-15 (25 MB). **Depends on:** C2.

## Data and storage

- One S3 bucket **per country deployment** (CDK `DataStack`; the bucket name comes from config, A-20), with keys `{org_id}/{episode_id}/{uuid}`.
- Locally, MinIO in docker-compose. *(15 Nov: MinIO no longer ships images or binaries (October 2025) and is unmaintained; S50's question 1 proposes a local store in Go instead.)*
- `files`: id, org_id, episode_id, name, content_type, size, visibility hospital|shared, uploaded_by_user, uploaded_by_patient, created_at.

## Design

- **Upload:**
  - `POST …/files/upload-url` returns a **presigned POST**, with conditions enforcing the type list (pdf, jpg, png, heic, doc, docx) and `content-length-range` ≤ 25 MB;
  - the client uploads straight to S3, then calls `POST …/files` to record it;
  - Go checks that the object exists and its size.
- **Download:** a short-lived **presigned GET** with `Content-Disposition: attachment`, so files are never shown inside our site (the A-14 mitigation).
- **Patients:**
  - patients upload with `visibility=shared` (it's always visible to the hospital);
  - patients see only `shared` files;
  - sharing a file with the patient sends a notification through the C2 messaging.
- `Deps.Storage` hides S3, with a fake in tests.

## Tests

- **Integration:**
  - a wrong type → 400;
  - more than 25 MB is refused by the presign conditions;
  - a patient never sees hospital-only files;
  - another trust → 404;
  - recording a file whose object is missing → 400;
  - a notification is sent when a file is shared.
- **Unit:** key building, and the presign conditions.
- **End-to-end:** **J13**. A clinician uploads one hospital-only file and one shared file. The patient (at phone size) sees only the shared one, and uploads a photo. The clinician sees it on the episode and in the POA Summary's files list.

## Status

**Split 15 Nov 2026** into four sessions ([sessions](../sessions/README.md)):
- **S50:** storage, the `files` table, the clinician's Files panel and the POA Summary's list; J13 starts.
- **S51:** the patient's files and the "file shared" message; J13 complete.
- **S52** (added at the split): the HQ's "Upload a file" question saves into the episode's files, not base64 in the answers (dropped if Rahul keeps it).
- **S53** (AWS phase): the bucket on QA.

**S50 verified 15 Nov** (verification 3). It was tested 15 Nov (test report 1 all passed, 21 of 21; verification 1 needed fixes (uploads go to a staging key and are moved once checked; a refused record deletes its upload), done 15 Nov; test report 2 all passed, 16 of 16; verification 2 needed fixes (the file checked again at its final key; S3's move), done 15 Nov; test report 3 all passed, 5 of 5; [build notes](../sessions/S50-file-storage-staff-files/build-notes.md)). Differences from this plan: locally a store in Go (`STORAGE=local`, S50 answers 1), not MinIO; the 25 MB limit is 25,000,000 bytes; a file is removed with a reason, never deleted (answers 2); its first bytes are checked against its type when it's recorded (answers 3), at a staging key (`uploads/…`) it's then moved from (verification 1; S53's lifecycle rule expires what's never recorded); staff can share or unshare it later (answers 4); `files` also has the storage key, the latest visibility change and the removal.

**S51 tested 15 Nov** and **verified 15 Nov** ([verify.md](../sessions/S51-patient-files/verify.md); test report 1 all passed, 20 of 20; [build notes](../sessions/S51-patient-files/build-notes.md)). Differences from this plan: the "file shared" message goes once per 15 minutes per episode (several files shared at once send one; S51 answers 1); a patient's own upload can't be unshared by staff, only removed.

**S52 tested 15 Nov** (test report 1: 15 of 16, F1 (text cut off at phone width) fixed; test report 2 all passed, 8 of 8; verification 1 needed fixes (pre-fill copied a file inside a repeating group; N1, N2, N4, N5), done 16 Nov; test report 3 all passed, 13 of 13, 16 Nov; **verified 16 Nov**, verification 2) ([build notes](../sessions/S52-hq-file-question/build-notes.md)). Differences: the HQ's file question is drawn by our own renderer (answer `[{fileId, name}]`), not SurveyJS's box with `onUploadFiles`; Go marks a file taken out of the patient's answer removed when the save no longer names it (no separate call); Fill in for the patient's upload is the patient's, entered by staff (`files.entered_by`, migration 00041).

**C8 is done: S53 verified 19 Nov** ([verify.md](../sessions/S53-files-bucket-aws/verify.md); the pipeline's run after the push is Rahul's hand check H-1). **S53 tested 19 Nov** (test report 1 all passed, 14 of 14). It was built 18 Nov and deployed to QA by hand ([build notes](../sessions/S53-files-bucket-aws/build-notes.md)): J13 passed on QA, and S3 itself refuses a 26 MB upload, a changed type and a changed key. Differences from this plan: the stack is `FilesStack` (`poised-<env>-files`; the plan's `DataStack`), after WebStack because its CORS names the web address; the bucket's name has the account in it (`poised-<env>-files-<account>`, global names); one lifecycle rule, `uploads/` after 1 day (S53 answers 1); the two APIs may also list the bucket, so a missing object is a 404.
