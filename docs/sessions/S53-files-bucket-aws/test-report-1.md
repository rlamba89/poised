# S53 test report 1: the files bucket, on QA

**14 passed, 0 failed, 0 blocked** (T-01–T-09, R-01–R-05). The hand checks H-1 (the pipeline after the push) and H-2 (a real iPhone) are Rahul's and weren't run here.

- **Where:** QA, https://main.d33kh0gi8vk83v.amplifyapp.com (S53's working tree, deployed by hand on 18 Nov); bucket `poised-uk-qa-files-026090536258`, eu-west-2.
- **Repo:** `8ca34ea` plus S53's uncommitted changes (24 changed or new files; tree not clean, as expected).
- **When:** 18 Nov 2026 15:08–15:24 IST (Cara's part), then 19 Nov 2026 12:38–12:50 IST (patient, Cara, Val, Bea). Files added on the 19th show that date.
- **Browser:** Chrome through Claude in Chrome. Rahul typed every Cognito password and authenticator code; the tester never handled one.
- **Phone size:** Chrome won't make a window narrower than 500 px, so the patient steps ran at a **500×701** viewport, not 390×844.
- **Test data:** `MT S53 1512 Files` (episode `9a5f5c4e-3338-47eb-ad42-706d393ad25a`, Demo pre-op HQ v1) and `MT S53 1523 Wound` (episode `8862e00b-4d58-4257-ba87-e53acdf33c06`, `E2E J13 file question 1811 122013 5de2 v1`), both at Hospital A1. Files were small made-up ones.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 Clinician adds two files, stored in S3 | Pass | Both listed newest first with size, "Added by Cara Clinician on …" and the right badges; both General notes lines. The PNG's bytes were POSTed to `https://poised-uk-qa-files-026090536258.s3.eu-west-2.amazonaws.com/` (204). The app's own `upload-url` and `files` calls carried JSON only (name, type, size, key), no bytes. Still there after a reload. |
| T-02 Download from S3 as an attachment | Pass | `ECG.pdf` saved to ~/Downloads with the same SHA-1 as the upload, and the page stayed put. The link is S3's address with `X-Amz-*`, `X-Amz-Expires=300`. `curl`: `HTTP/1.1 200`, `Content-Type: application/pdf`, `Content-Disposition: attachment; filename=ECG.pdf`. |
| T-03 No read without a signature; links expire | Pass | Without the query: 403 `AccessDenied`. Over http: 403 `AccessDenied` (explicit deny). At 300 s: 403 "Request has expired". Download in the app afterwards worked (a new link, same bytes). |
| T-04 Patient's files at phone size | Pass | Files listed **Wound photo.png only** (never ECG.pdf); Download saved the right bytes. **Choose a file** → `Leg photo.jpg` → **Send to the hospital**: "Leg photo.jpg has been sent to Hospital A1.", listed as "You added this". Cara saw "Uploaded by the patient" and "File added by the patient: Leg photo.jpg", and its Download saved the right bytes. The POA Summary's Files listed all three with who added each. |
| T-05 HQ file question | Pass | After Yes, the upload appeared; the JPG uploaded and showed **by name only** with Remove. Finish, then Send (in-page confirm): "Thank you". Cara's Files: "Uploaded by the patient". Validate showed it by name with **Download**, which saved the same bytes. |
| T-06 Tampered upload refused by S3 | Pass | `[400,"EntityTooLarge"]`, `[403,"AccessDenied"]` (type), `[403,"AccessDenied"]` (final key), `[204, undefined]`. After a reload, no Tamper.pdf. |
| T-07 Another site can't post to the bucket | Pass (as written) | From https://example.com the promise rejected with `TypeError: Failed to fetch`. A preflight from example.com gets 403 and QA's gets 200. **But the object was stored anyway**: see "Found while exploring" 1. The tool can't read Chrome's own CORS console line, so I saw the rejection, not the console text. |
| T-08 Refusals | Pass | **Val** (A2): "You don't have access to this hospital". Files list, download, upload-url and remove all 404, through A1's path ("Hospital not found") and through her own A2 path ("Episode not found"). **Bea** (Trust B): the same, 404 both ways. **.exe**: "virus.exe: Only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added." on choosing it. **26 MiB PDF**: "big.pdf: The file is larger than 25 MB (this one is 27.3 MB). Make it smaller and try again.", no request sent. **Text as .png**: "This file isn't really a PNG: what's inside doesn't match its name. …", not listed, and its staging object was deleted. **Remove** with an empty reason: "Say why the file is removed."; with a reason: struck through, "Removed by Cara Clinician on … : MT S53: uploaded to the wrong patient", no Download, and the API's download is 409 "This file has been removed.". The patient's home then showed Leg photo.jpg only. |
| T-09 Bucket settings | Pass | Public access block: all four true. Encryption AES256 (and SSE-C blocked). CORS: one rule, POST and GET, origin QA only, max age 3000. Lifecycle: one rule `unrecorded-uploads`, prefix `uploads/`, 1 day. Policy: only a Deny on `aws:SecureTransport=false`. Keys: `uploads/<org>/<episode>/<uuid>` and `<org>/<episode>/<uuid>` only; every key in the bucket is ids, no file names. |
| R-01 Sign in and worklists | Pass | Cara lands on Hospital A1's Episodes with the worklist tabs. |
| R-02 A sent HQ runs the checks | Pass | T-05's episode: Ready for review; the General notes have no "The automatic checks didn't run." |
| R-03 Observations | Pass | Weight 72.5 kg saved with Enter and listed. |
| R-04 Patient's Information | Pass | At 500 px the home loads with Information ("There are no videos or leaflets for this yet.", Hospital A1's phone and email) and Files; no console errors. |
| R-05 Captured messages | Pass | `/qa/messages`: "a document has been shared with you" text and email to the 1512 patient at 15:16, with the sign-in link and no file name. |

## Failures

None.

## Found while exploring

1. **Minor (the plan's claim, not the app): CORS doesn't stop another site's upload being stored.** T-07's post from https://example.com rejected in the browser, but S3 **did store the object**. `uploads/…/9a5f5c4e…/0d076d3d-…` (15:20:18) and `…/817f4c9b-…` (15:20:49), 40 bytes each, appeared at the moment of each post. A multipart form POST is a "simple" CORS request: there's no preflight, so the browser sends it and only hides S3's reply. The real control is the signed form (key, type, size, 15 minutes), and the object is never recorded without `POST …/files` and the user's session; the `uploads/` rule deletes it after a day. Nothing to fix in the app. But T-07's title ("Another site can't post to the bucket") and the brief's reading of CORS overstate it: CORS only stops another site *reading* the answer. Worth rewording in the docs.
2. **Cosmetic (test plan):** setup 3 gives Val's email as `val.clinician@hospital-a.example`. The seed (`apps/api/cmd/seed/main.go:63`) and S12's table say `val.clinician@trust-a.example`, so Cognito refused the first.
3. **Info:** a signed upload form can be used **again and again** until it expires (15 minutes): a second post and a 4-byte post both answered 204, overwriting the staging object. Its size range is 1–25,000,000, not the declared size. That's fine as built, because `POST …/files` checks the size, type and first bytes, then moves the object, and a different `uploads/…` key is refused (403).
4. **Info:** S3's 403 for a signed link fetched over **http** names the API's role (`poised-uk-qa-api-staffapiServiceRole…`), the account id and the object key. That's AWS's standard wording for an explicit deny, shown only to someone who already holds a signed link. No action suggested.
5. **Tester's slip, no app effect:** one click landed on the clinician's "Choose a file" box after the page scrolled, which may have opened Chrome's file picker. The page kept working.

## Console and network errors

None outside the cases: no console errors or warnings on the clinician or patient pages, and no unexpected 4xx or 5xx. The expected ones were T-06's 400 and 403s, T-08's 400, 404s and 409, and the 403s and preflight in T-03 and T-07.

## Hand checks for Rahul (from the plan)

- **H-1** The pipeline after the push: CodePipeline → `poised` green, with J13 passing in the E2E step.
- **H-2** A real iPhone on Safari: Take a photo (HEIC), Send; Download a shared file; an expired link's "The file couldn't be downloaded. Try again." in the hidden frame.

## GIFs

In `~/Downloads`:
- `S53-T01-clinician-files.gif`: T-01's happy path, creating the episode and adding both files.
- `S53-T04-T05-patient-files.gif`: the patient's Files and the HQ's file question at 500 px.
- `S53-T08-remove-and-patient.gif`: Remove with the reason check, then the patient's view.
