# S51 test report 1

**Summary: 20 passed, 0 failed, 0 blocked** (15 plan cases + 5 regression). One cosmetic wording issue found while exploring (not counted as a failure).

- Commit `0a8483b` (S51 work uncommitted on top: the working tree is not clean, as expected for a build under test)
- 15 Nov 2026, 13:45–14:20 IST
- http://localhost:3000 (conductor's `make dev`; migration 00040 applied, the new `/api/p/episodes/{id}/files` route answers 401 without a session)
- Automatic mode. Claude in Chrome.

**Notes on method**
- The Chrome window is full-screen and `resize_window` had no effect, so the patient cases were driven at desktop width, and the phone layout was checked by loading `/home` in a same-origin 390 × 844 iframe (Files open, a file chosen, a long file name): no sideways scroll (`scrollWidth` 390), rows wrap cleanly, buttons stay on screen.
- Files were chosen with the extension's file upload. `Big.pdf` (26 MB) is over the tool's 10 MB limit, so it was put on the same file input with a `DataTransfer` of 27,262,976 bytes named `Big.pdf` (the browser's own size check is what's under test).
- `IMG_0042.HEIC` was made with `sips` from a made-up PNG (a real HEIC, `ftypheic`).
- Captured messages were read from `/qa/messages` (UI once, then its `GET /api/qa/messages?to=` for speed).
- Twice I asked for a patient sign-in link with `POST /api/p/signin` from the page instead of typing it into `/signin` (the `/signin` page itself was used and passed in T-09).

Test data: episodes `Sam MT S51 A 1346` (6a84e8f2), `B 1352` (5d088386), `E 1353` (email only, dd23c70c), `N 1354` (no contact, 9cfe5777), `C 1357` (1aec4d58), `D 1407` (cancelled, ab8a4403), all Hospital A1.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 One message, file not named | Pass | Hospital-only upload sent nothing; shared upload sent 1 SMS + 1 email, exact wording and subject as planned, no "Fasting"/".pdf"; note `"File shared" message sent by text message and email.` by Cara |
| T-02 Several within 15 min send one | Pass | My GP letter (shared) and Share on Referral letter sent nothing; two `No new "file shared" message: one was sent less than 15 minutes ago.` notes |
| T-03 Shared later sends it | Pass | Hospital only: nothing; Share: 1 SMS + 1 email, noted; Stop sharing: nothing. Optional step done too: Share again at 14:12 (22 min later) sent another SMS + email |
| T-04 Email only / no contact | Pass | Email only: one email, no SMS, note `"File shared" message sent by email.`; no contact: nothing sent, note `"File shared" message not sent. The patient has no mobile or email.`; file added in both |
| T-05 Settings | Pass | Group right after "Messages when the status changes"; both switches on by default with the 15-minute / never-names-the-file help; Save without `{{link}}` and with `{{fileName}}` each refused in plain words; with Hospital A1's text switch off, patient C got the email only (note "sent by email."); switched back to the trust's setting afterwards |
| T-06 Patient sees shared only, downloads | Pass | Three shared files, "From Hospital A1 · 77 bytes · 15/11/2026", newest shared first (Referral letter, shared latest, on top); no hospital-only; Download saved `Fasting leaflet.pdf` to ~/Downloads, byte-identical; page stayed; Files toggles closed; 390 px layout fine |
| T-07 Refused before sending | Pass | The three red messages exactly as planned; no `/api/p/` request made; nothing listed |
| T-08 Patient sends photo, PDF, HEIC, fake PDF | Pass | Chosen-file text and Send / Cancel as planned; Cancel cleared it; JPG, PDF and HEIC each "… has been sent to Hospital A1." and listed on top as "You added this · …"; Fake.pdf refused "This file isn't really a PDF: what's inside doesn't match its name…" and not listed; no message to the patient |
| T-09 Reload and fresh sign-in | Pass | Same list after reload, and after Sign out → `/signin` → new link → date of birth |
| T-10 "Uploaded by the patient" for staff | Pass | Blue badge, "… · Uploaded by the patient on 15/11/2026, 13:59", Download + Remove, no Stop sharing; notes "File added by the patient: …" by **Patient** (×3); IMG_2041.jpg downloaded, byte-identical; POA Summary lists each as "IMG_2041.jpg · 803 bytes · Uploaded by the patient on …" |
| T-11 Stop sharing / remove | Pass | After reload the patient sees neither Fasting leaflet nor the removed Medication list; stale page's Download on Fasting leaflet shows "This file isn't available any more. Please reload the page." and nothing downloads; removed file struck through for Cara with the reason |
| T-12 Another patient's files | Pass | `{"error":"Episode not found."}` 404 for patient C's episode; own episode returns JSON list (4 files); C's file id under A's episode 404 "File not found."; upload-url on C's episode 404 |
| T-13 Signed out / staff | Pass | Staff window (Cara) with no patient cookie: 401 "For your security, you've been signed out…" |
| T-14 Cancelled episode | Pass | Files present before; after Cancel the card says "Cancelled by the hospital" with no Information or Files; `GET …/files` 403 with the cancelled message |
| T-15 Files off at the hospital | Pass | Sam set Hospital A1 Files to Off: no Files button; `GET …/files` 403 "Files aren't turned on at this hospital."; set back to Follow trust (On): button back |
| R-01 (S50) staff add/download/remove/POA | Pass | PDF hospital-only and PNG shared added with size, who, when; Download of each saved correctly; Remove needs a reason and strikes through; POA lists the files |
| R-02 (S50) staff refusals | Pass | `setup.exe: Only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added.` and `Big.pdf: The file is larger than 25 MB (this one is 27.3 MB)…` before anything is sent |
| R-03 (S36) Information above Files | Pass | Added a leaflet to patient A's episode as Cara; the patient's Information lists it, above Files |
| R-04 (S21) Ready for admission text | Pass | Switched on for Hospital A1 (Ada), Cara moved an earlier made-up episode (Ray MT S47R3 2240 One) to Ready for admission: SMS captured. Switch put back to the trust's setting |
| R-05 (S15) Patient home | Pass | Questionnaire with state and Start, contact details with Change, Close my account all present |

## Failures

None.

## Found while exploring

1. **Cosmetic: the `{{link}}` error for the file-shared template mentions the questionnaire.** Ada Admin, Settings (whole trust) → "File shared text message", remove `{{link}}`, Save. The message reads "File shared text message: the message must include {{link}}, so the patient can open their questionnaire." For this template the link opens the sign-in page to see a document, not a questionnaire (the help line above the box says "It opens the patient's sign-in page"). The wording comes from the shared rule in `apps/api/internal/settings/settings.go:361`. Expected something like "…so the patient can sign in to see it."
2. Double-clicking **Send to the hospital** uploads once (one `upload-url` + one `POST …/files`).
3. A file name with leading spaces and an emoji (`  📄 weird name.docx`, 5 zero bytes) is shown trimmed and refused by the server: "This file isn't really a DOCX…". Good.
4. Staff `PUT …/files/{patient upload}/visibility` returns 409 "This is the patient's own file, so it stays shared with them. Remove it if it shouldn't be kept." as designed.
5. When the episode is cancelled while the patient's page is open (signed in by that episode's invite link), the next Files action says "For your security, you've been signed out…" (401), and a reload shows the signed-out page; signing in again by a sign-in link shows the cancelled card without Files. This is the existing link-session behaviour on cancel, not new in S51; noted only because the plan's T-14 step 3 ("reload the home") lands on the signed-out page first for an invite-link session.
6. Audit: `link.files`, `link.file_download`, `link.file_upload_url` and `link.file_upload` rows are written with the right statuses (200/201/400/403/404). Requests for an episode that isn't the patient's (404 "Episode not found.") and the 401s write no row, which looks consistent with the other patient routes (no trust to file them under).

## Console and network errors

No console errors or warnings on the patient or staff pages. The only 4xx/5xx responses were the ones the cases expected (400 fake PDF/DOCX, 401 signed out, 403 cancelled / files off, 404 other patient's episode or removed file, 409 staff unsharing a patient upload).

## GIFs

- `~/Downloads/S51-happy-path.gif`: T-01 to T-11 happy path (episode, shared file, the patient's Files, upload, staff view).
