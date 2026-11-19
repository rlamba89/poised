# S53 test plan: the files bucket, on QA

> **Changed after test report 1 (19 Nov):** T-07 is now "Another site can't read the bucket's answer": CORS doesn't stop another site's post from being stored (a form post has no preflight), only from reading S3's reply; the signed form and the recording step are what protect the files. Setup 3: Val's email is `val.clinician@trust-a.example`.

**Everything is on QA:** https://main.d33kh0gi8vk83v.amplifyapp.com (no `make dev` needed). S53's working tree was deployed there by hand on 18 Nov (`make deploy-qa`), with S50–S52, so QA runs this tree, not `master`. What changed: files (the clinician's Files panel, the patient's Files on their home, the HQ's "Upload a file" question) now live in an AWS S3 bucket instead of a folder on the Mac. **To the user nothing should look different** from the local app; what's new is that uploads and downloads go straight between the browser and S3's own address.

## Setup

1. **Nothing to start.** Check QA answers: `curl -s https://main.d33kh0gi8vk83v.amplifyapp.com/api/health` → `{"status":"ok"}`.
2. **Signing in** is Cognito's, as in S12 ([S12's test plan](../S12-cognito-signin/test-plan.md), setup steps 2–5): open `/login`, **Sign in**, type the email, paste the password, then the authenticator code. From the repo root:
   - the password: `make qa-password PROFILE=AdministratorAccess-026090536258 WHO='Cara Clinician'` (copied to the clipboard, never printed; paste with **Cmd+V**, then `pbcopy < /dev/null`);
   - the code: `make qa-code PROFILE=AdministratorAccess-026090536258 WHO='Cara Clinician'`. Each code works once; if it's refused, wait for the next one.
   - If a `make` or `aws` command can't use the AWS profile, stop and report **BLOCKED: AWS sign-in expired**.
   - **Never write a password, secret, code or signed link's signature into the report.**
3. **Who:**
   - **Cara Clinician** (`cara.clinician@hospital-a.example`, Hospital A1);
   - **Val Clinician** (`val.clinician@trust-a.example`, Hospital A2 only) and **Bea Author** (`bea.author@hospital-b.example`, Trust B), for the refusals;
   - **Sam Superadmin** (`sam.superadmin@poised.example`): the captured-messages page `/qa/messages`, where the patient's invite link is. Open it in a second browser profile or window so Cara stays signed in.
4. **The HQ:** any published HQ in Trust A works for the Files panel. For T-05 use the newest **`E2E J13 file question <code>`** (it has "A photo of your wound", an Upload a file question); the journeys publish one each run.
5. **Test data:** made-up patients only, named `MT S53 <time> <surname>`, email `mt-s53-<time>@example.com`, mobile `07700 900` + 3 digits. Date of birth: any adult's. Files: make small ones (a PDF, a PNG, a JPG); **no real patient documents or photos**.
6. **Patient steps at phone size (390×844).**
7. **The bucket's name** is `poised-uk-qa-files-026090536258` (region `eu-west-2`). S3's address for it is `https://poised-uk-qa-files-026090536258.s3.eu-west-2.amazonaws.com`.

**To create an episode** (used below): as Cara, Hospital A1 → Episodes → **New episode**: First name, Surname, Date of birth, Sex, Mobile, Email; **Health questionnaire**: any; **Create**. Then as Sam, `/qa/messages`: open the newest invite to that email and copy its link into the phone-size window; type the date of birth to get in.

**Calling the API from the page** (T-06, T-07): signed in as Cara, open the browser's console on a QA page and use `fetch` with the app's own paths (same origin, so the session cookie goes with it). The episode's address in the app is `/h/<hid>/episodes/<eid>`; the trust's id (`oid`) is in `fetch('/api/me').then(r => r.json())` (Cara's membership for Hospital A1).

## Test cases

### T-01 The clinician adds two files, both stored in S3 (brief 1)
1. Create an episode, `MT S53 <time> Files`. Open it as Cara; find the **Files** card.
2. **Add a file**: a small PDF `ECG.pdf`, **Hospital only**, **Upload**. Then a small PNG `Wound photo.png`, **Shared with the patient**, **Upload**.
3. **Expected:** both listed, newest first, with size, "Added by Cara Clinician on …", the badges "Hospital only" and "Shared with the patient"; General notes "File added (hospital only): ECG.pdf" and "File added (shared with the patient): Wound photo.png". No error.
4. Watch the network while uploading (the browser's network panel, or the tool's network log). **Expected:** the file itself is POSTed to **S3's address** (setup 7), answered **204**; the app's own calls (`…/files/upload-url`, `…/files`) carry no file bytes.
5. Reload. **Expected:** both files still there.

### T-02 Download comes from S3, as an attachment (brief 1, 3)
1. On T-01's episode, **Download ECG.pdf**. **Expected:** the browser saves `ECG.pdf` with the bytes you uploaded; the app stays on the page and shows no error; nothing opens inside the app.
2. Get the link itself: in the console, `fetch('/api/o/<oid>/h/<hid>/episodes/<eid>/files/<fid>/download').then(r => r.json())` (the file's id `fid` is in `fetch('/api/o/<oid>/h/<hid>/episodes/<eid>/files').then(r => r.json())`). **Expected:** `{url: "https://poised-uk-qa-files-026090536258.s3.eu-west-2.amazonaws.com/…?X-Amz-…"}`: S3's address, not QA's.
3. In a terminal: `curl -s -D - -o /dev/null '<that url>'`. **Expected:** `HTTP/1.1 200`, `Content-Disposition: attachment; filename="ECG.pdf"` (or `filename*=` for a non-ASCII name), `Content-Type: application/pdf`.

### T-03 The bucket can't be read without a signed link, and a link expires (brief 3)
1. Take T-02's link and drop everything from `?` on: `curl -s '<the link without its query>'`. **Expected:** **403** with `<Code>AccessDenied</Code>`.
2. The same link with `http://` instead of `https://`: **Expected:** **403** `AccessDenied` (the bucket refuses plain http).
3. Wait **6 minutes** after T-02 step 2, then `curl -s -D - -o /dev/null '<the old link>'`. **Expected:** **403**; the body (`curl -s '<link>'`) says `Request has expired`.
4. In the app, **Download ECG.pdf** again. **Expected:** it works (each click gets a new link).

### T-04 The patient's files at phone size (brief 1)
1. Open T-01's patient link at 390×844; type the date of birth.
2. **Expected:** under the episode's card, **Files** lists **Wound photo.png only** (never ECG.pdf), with **Download**. Download it: the PNG is saved, the page stays.
3. **Add a file** → **Choose a file**: a small JPG `Leg photo.jpg` → **Send to the hospital** (confirm). **Expected:** it's listed as theirs; no error.
4. As Cara, reload the episode. **Expected:** `Leg photo.jpg` with "Uploaded by the patient", a General notes line "File added by the patient: Leg photo.jpg". **Download** it: the JPG's bytes.
5. **POA Summary** (the episode's link). **Expected:** its Files list has all three, with who added each.

### T-05 The HQ's file question on QA (S52)
1. Create an episode with the newest **`E2E J13 file question …`** HQ, `MT S53 <time> Wound`. At phone size, open the patient's link, start the questionnaire.
2. Answer the wound question so the upload shows; **Choose a file**: a small JPG. **Expected:** it uploads and shows **by name only** (no picture); no error.
3. Finish and send. As Cara: the episode's Files has it "Uploaded by the patient"; Validate shows it by name with **Download**, which saves the JPG.

### T-06 A tampered upload is refused by S3 itself (brief 2)
Signed in as Cara, on T-01's episode page, in the console (fill in `oid`, `hid`, `eid`):
```js
const base = '/api/o/<oid>/h/<hid>/episodes/<eid>/files';
const sign = () => fetch(base + '/upload-url', {method: 'POST', headers: {'Content-Type': 'application/json'},
  body: JSON.stringify({name: 'Tamper.pdf', contentType: 'application/pdf', size: 40})}).then(r => r.json());
const post = (f, blob, change = {}) => { const b = new FormData();
  for (const [k, v] of Object.entries({...f.fields, ...change})) b.append(k, v); b.append('file', blob);
  return fetch(f.url, {method: 'POST', body: b}).then(async r => [r.status, (await r.text()).match(/<Code>(.*)<\/Code>/)?.[1]]); };
const pdf = new Blob(['%PDF-1.4\n' + 'x'.repeat(31)]);
```
1. `const f = await sign(); await post(f, new Blob([new Uint8Array(26_000_000)]))` **Expected:** `[400, "EntityTooLarge"]`.
2. `await post(f, pdf, {'Content-Type': 'text/html'})` **Expected:** `[403, "AccessDenied"]` (the signed policy pins the type).
3. `await post(f, pdf, {key: f.key.replace('uploads/', '')})` (aiming at the final key, which no form may write) **Expected:** `[403, "AccessDenied"]`.
4. `await post(f, pdf)` **Expected:** `[204, undefined]`: the untampered form still works. (Leave it unrecorded: the bucket deletes it after a day, T-09.)
5. Reload the episode. **Expected:** the Files list is unchanged (nothing called Tamper.pdf).

### T-07 Another site can't read the bucket's answer (brief: CORS)
1. In a new tab, open `https://example.com`, then in its console paste the setup lines from T-06 with a **form signed on QA** (copy `f`'s `url` and `fields` from the QA tab as JSON: `copy(JSON.stringify(f))` there, then `const f = JSON.parse('<paste>')` here, and the `post` and `pdf` lines).
2. `await post(f, pdf)` **Expected:** the console shows a **CORS error** ("blocked by CORS policy") and the promise rejects (`TypeError: Failed to fetch`). S3 may still **store** the post at its `uploads/…` key (a form post is a "simple" request, with no preflight): that's expected. It's never recorded, so no one sees it in the app, and the `uploads/` rule deletes it after a day.

### T-08 The refusals still hold on QA (wrong hospital, another trust, invalid input)
1. As **Val Clinician** (Hospital A2 only), open T-01's episode address. **Expected:** not found; no files. In the console, `fetch('/api/o/<oid>/h/<hid A1>/episodes/<eid>/files').then(r => r.status)` **Expected:** 404.
2. As **Bea Author** (Trust B): the same call with Trust A's ids. **Expected:** 404.
3. As Cara, **Add a file** with a `.exe` (rename any small file). **Expected:** "Only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added."; nothing uploaded.
4. As Cara, a 26 MB PDF (`mkfile -n 26m big.pdf` in a terminal). **Expected:** refused before upload: "The file is larger than 25 MB …".
5. As Cara, a `.png` that is really text (`echo hello > fake.png`). **Expected:** refused after upload (the first bytes don't match): "… what's inside doesn't match its name …"; not listed.
6. **Remove** `Wound photo.png` with a reason. **Expected:** struck through, no Download; the patient (reload their home) no longer sees it.

### T-09 The bucket's settings (brief: CDK)
In a terminal (each with `--profile AdministratorAccess-026090536258 --region eu-west-2`):
1. `aws s3api get-public-access-block --bucket poised-uk-qa-files-026090536258` **Expected:** all four `true`.
2. `aws s3api get-bucket-encryption --bucket …` **Expected:** `AES256`.
3. `aws s3api get-bucket-cors --bucket …` **Expected:** one rule: methods `POST`, `GET`; origin `https://main.d33kh0gi8vk83v.amplifyapp.com` only.
4. `aws s3api get-bucket-lifecycle-configuration --bucket …` **Expected:** one rule, prefix `uploads/`, expire after 1 day.
5. `aws s3api get-bucket-policy --bucket … --query Policy --output text` **Expected:** only a `Deny` when `aws:SecureTransport` is `false`.
6. `aws s3 ls s3://poised-uk-qa-files-026090536258/ --recursive | head` **Expected:** keys `uploads/<org>/<episode>/<uuid>` (T-06's untampered upload) and `<org>/<episode>/<uuid>` (recorded files); **no file names** in any key.

## Regression (on QA)

- **R-01 Signing in and the worklists (S12, S21):** Cara signs in through Cognito; her home shows the worklists.
- **R-02 A sent HQ still runs the checks (S45):** T-04's or T-05's sent HQ: its General notes don't say "The automatic checks didn't run."
- **R-03 Observations (S46):** on T-01's episode add a weight; it's listed.
- **R-04 The patient's Information (S36):** the patient's home shows Information under the episode, if its procedure has any; at least, the home loads at 390×844 with no error.
- **R-05 Captured messages (S17):** sharing a file (T-01's PNG) put a "file shared" text and email on `/qa/messages` for the patient.

## Hand checks for Rahul

- **H-1 The pipeline after the push (brief 4):** after Rahul commits and pushes, CodePipeline → `poised` runs green, J13 included (its E2E step's log lists `test_j13_files.py` passed).
- **H-2 A real iPhone (pending.md, S51/S53):** as the patient on Safari: **Take a photo** (a HEIC), **Send to the hospital**; Download a shared file; and an expired link's error in the hidden frame ("The file couldn't be downloaded. Try again.") on Safari: the tester's Chrome can't show Safari's behaviour.

## Out of scope

- Training and Production, KMS keys, retention of recorded files, the hazard log (C10).
- What a file looks like inside (no virus scan, A-14): a DOCX is only checked to be a zip.
- Local `make dev` behaviour (unchanged; the journeys check it).
- The `uploads/` rule actually deleting T-06's file (it runs once a day; T-09 step 4 checks it's set).
