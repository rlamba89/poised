# S50 test report 1

**21 passed, 0 failed, 0 blocked** (16 cases + 5 regression checks).

- Commit `29d30d2`. The working tree is not clean: it holds the uncommitted S50 build (43 changed or new files).
- Tested 15 Nov 2026, 11:21–11:40 IST, at http://localhost:3000, against the conductor's `make dev` (API :8080, evaluate :8090).
- Browser: Claude in Chrome (desktop window, 1512×805), plus headless Playwright Chromium (from `e2e/.venv`) for the print PDF and the phone-size check.
- Test files were made as the plan says, in the scratchpad (`…/scratchpad/s50-files/`), not in `~/s50-files`:
  - `Wound photo.jpg` and `Chest X-ray, März.png` are real 64×64 images made with `sips`.
  - `Photo.heic` is a real HEIF made with `sips`.
  - `Note.doc` and `Note.docx` are real Word files made with `textutil`.
  - `Fake.png` is a JPEG renamed `.png`.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 PDF hospital only, JPG shared | Pass | "No files yet." and the hint showed on a new episode. `ECG.pdf` had a grey Hospital only badge and "77 bytes · Added by Cara Clinician on 15/11/2026, 11:23". The JPG was listed first, with a teal Shared badge and "1.3 kB". The box emptied after each upload. Both General notes lines were right. GIF `S50-T01.gif`. |
| T-02 Who can see it must be chosen | Pass | Showed "Choose who can see the file." and "Choose a file first."; nothing was added. |
| T-03 Refused before sending | Pass | Showed "setup.exe: Only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added.", "Big.pdf: The file is larger than 25 MB (this one is 27.3 MB). Make it smaller and try again." and "Empty.pdf: The file is empty." The box cleared each time. The network log had no `upload-url` request. Pressing Upload afterwards said "Choose a file first." |
| T-04 Text renamed .pdf | Pass | Showed the exact "isn't really a PDF…" message. The calls were `upload-url` 200, then the storage POST 204, then `POST files` 400. Nothing was listed and no note was added. `apps/api/local-files/` kept nothing from it. |
| T-05 Exactly 25,000,000 bytes | Pass | There was no size message. It uploaded, then the server refused it as "isn't really a PDF". No 25 MB file was left in `local-files/`. |
| T-06 Other types and names | Pass | `Chest X-ray, März.png` kept its exact name. `.heic`, `.doc` and `.docx` were each listed. The JPG renamed `.png` was refused with "This file isn't really a PNG…". |
| T-07 Download | Pass | The page stayed put and no new tab opened. `ECG.pdf`, `Wound photo.jpg`, `Chest X-ray, März.png` and `Photo.heic` landed in `~/Downloads` under their own names, and `cmp` matched each original. Optional step: a link 5.3 minutes old gave 403 "The link has expired.", and a tampered `name` or `expires` gave "The link's signature doesn't match." |
| T-08 Share, stop sharing, remove | Pass | The badge and button flipped both ways, with both notes. The remove box said "It stays in the list, struck through, and is kept for the record. The patient won't see it." An empty reason and a spaces-only reason both gave "Say why the file is removed."; Back closed the box. With a reason, the file was struck through with a Removed badge and the "Removed by … : Made-up: the wrong patient's photo" line, and had no buttons. The note line was right. Enter in the reason box submits. |
| T-09 Two tabs | Pass | A stale Share showed "This file is already shared with the patient." and the list updated to shared. A stale Download of a removed file showed "This file has been removed." and nothing reached `~/Downloads` (see exploring note 2). |
| T-10 POA Summary Files | Pass | The Files section is at the bottom, with every file in the "name · who · size · Added by … on …" format. Removed files are struck through with their reason underneath. The print PDF (Playwright `page.pdf` with print media) has the Files section on page 2. |
| T-11 Another hospital | Pass | As Val, the A1 address showed "You don't have access to this hospital" and the A2 address showed "Episode not found.". The list, download, upload-url, visibility and remove calls under A2 all returned 404 "Episode not found." |
| T-12 Another trust | Pass | Bea and Max both got "You don't have access to this hospital". From Bea's console the list, download and upload-url calls returned 404, and Max's list call returned 404 under A1 and A2. |
| T-13 Files switched off | Pass | Sam set A1's Files to Off. The card and the POA Files section were gone, the other cards were unchanged, and the app made no `/files` call (calling it by hand gave 403). It was set back to "Follow trust (On)", as found, and the card returned with all files unchanged. |
| T-14 Cancelled episode | Pass | The card lists `ECG.pdf` with only Download. There is no Add box, Share or Remove. The download saved as `ECG (1).pdf`, identical to the original. Upload-url, visibility and remove sent by API all returned 409 "This episode is cancelled, so it can't be changed." |
| T-15 Reload, deep link, Back | Pass | Reload and a new tab both showed the card with both removed files struck through. POA Summary then Back returned to the episode with the card. |
| T-16 Audit | Pass | As Ada, Cara's rows include "Opened an episode's files", "Started uploading a file", "Added a file", "Downloaded a file", "Shared or stopped sharing a file" and "Removed a file", each naming the patient. Refused calls show as REFUSED (400/403/409). Val's and Max's tries show as REFUSED (404) with no patient. |
| R-01 Observations | Pass | Weight 80 and Height 180 gave Hospital BMI 24.7 on the episode, and "24.7 (measured 15/11/2026, 11:31)" on the POA Summary. |
| R-02 Assessments | Pass | Add assessment → STOP-Bang opens on the page as before. |
| R-03 Information for the patient | Pass | A leaflet was added and removed, each with its note line. |
| R-04 General notes | Pass | Add comment saved "MT S50 made-up comment". |
| R-05 Patient's form, phone size | Pass | Invite → Continue → date of birth opened the HQ, and an answer saved (PUT 200). There is nothing about files on the patient side, and the patient episode JSON holds no file names. At 390×844 (Playwright) there is no sideways scroll on the home or the set, and the layout is fine. |

## Failures

None.

## Found while exploring

None of these is a failure against the plan. They are listed for the builder to decide on.

1. **Cosmetic. A removed file still carries its "Shared with the patient" badge** next to Removed, on the episode page and in the POA Summary (e.g. `Wound photo.jpg`). The remove box says "The patient won't see it", so a reader may wonder whether the patient still can. Consider muting or dropping the visibility badge once a file is removed.
2. **Minor. A stale Download of a removed file doesn't refresh the list.** In tab 2, clicking Download on a file removed in tab 1 shows "This file has been removed." Nothing downloads, which is correct. But the row still shows Download, Share and Remove, not struck through. The stale Share case does refresh the list (T-09.1).
3. **Cosmetic. Row errors linger.** In tab 2, "This file is already shared with the patient." stayed under `ECG.pdf` after later actions on other rows, until reload.
4. **Cosmetic. A name over 200 characters is refused only on Upload,** with "The file's name is too long (200 characters at most). Rename it and try again.". It comes from the server's `upload-url`, so it is still before any bytes are sent. The type, empty and size checks refuse as soon as the file is chosen.
5. **Info.** A name with a `/` (set by script; a real file picker never gives one) is cut to the part after the last `/`: `<b>bold</b> "q" & co.pdf` became `b> "q" & co.pdf`. It shows as plain text everywhere, with no markup. Leading spaces are trimmed (`  leading spaces.pdf` became `leading spaces.pdf`). Upper-case `ECG UPPER.PDF` is accepted. A file with no extension is refused at once. A double-click on Upload adds one file.
6. **Info: server checks hold against a scripted client.**
   - Declaring 30,000,000 bytes gets 400 "larger than 25 MB".
   - A `.exe` name gets 400.
   - Sending 26 MB under a 77-byte signed form is refused by the storage stand-in ("larger than the 25000000 bytes its policy allows").
   - Sending 5,000 bytes after declaring 77 gets 400 "The file that arrived isn't the one chosen", and the second try gets "The file didn't arrive" (so it was deleted).
   - Recording the same key twice gets 409 "This file has already been added."
   - Another episode's file id gets 404 "File not found.", and so does a non-UUID id.
7. **Info. The progress bar was only ever seen at 0** (`role=progressbar`). Uploads to localhost finish too fast to watch it fill.

## Console and network errors

- No console errors or warnings on the episode page, before or after reload.
- Chrome's network log lists every `/api/dev/storage/download?...` request as **503**. That is an artefact of the extension catching the download. The same signed link fetched from the page returns 200 with `Content-Type: application/pdf`, `X-Content-Type-Options: nosniff` and `Cache-Control: private, no-store`, and every file arrived intact.
- All other 4xx responses were ones the cases expected.

## How some steps were driven

- **Big and exact-size files.** The Chrome upload tool takes at most 10 MB, so the 27,262,976-byte `Big.pdf` (T-03) and the 25,000,000-byte `Exact.pdf` (T-05) were put into the page's file input by script, with a `DataTransfer` and a `change` event. This is what choosing the file does, with the same name and size.
- **Phone size.** The Chrome window wouldn't resize below desktop (`innerWidth` stayed 1512). R-05 was done in Chrome at desktop size, then repeated at 390×844 in headless Playwright.

## Hand checks for Rahul

None.

## GIFs and files

- `~/Downloads/S50-T01.gif`: the T-01 and T-02 happy path.
- The print PDF of the POA Summary is in the scratchpad: `/private/tmp/claude-501/-Users-rahul-poised/53387e9f-048a-4660-ba32-22bee5d2fa5c/scratchpad/poa.pdf`.
- The phone screenshot is at `/private/tmp/claude-501/-Users-rahul-poised/53387e9f-048a-4660-ba32-22bee5d2fa5c/scratchpad/r05-home.png`.
- `~/Downloads` also gained `ECG.pdf`, `ECG (1).pdf`, `Wound photo.jpg`, `Chest X-ray, März.png` and `Photo.heic` from T-07 and T-14.

## Data left behind

- Episodes "Tina MT S50 1122" (c052be6c…, with 10 files incl. 2 removed, a weight and height, and a STOP-Bang form) and "Una MT S50 1133 Cancel" (6cd0550d…, cancelled), both at Hospital A1.
- Hospital A1's Files opt-in is back on "Follow trust (On)".
