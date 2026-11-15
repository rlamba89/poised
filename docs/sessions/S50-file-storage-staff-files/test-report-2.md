# S50 test report 2 (retest after verification 1)

**16 passed, 0 failed, 0 blocked** (the retest list in the plan's header, plus T-15 as an extra happy path).

- Commit `29d30d2`. The working tree is not clean: it holds the uncommitted S50 build and its verification fixes (45 changed or new files).
- Tested 15 Nov 2026, 12:11–12:23 IST, at http://localhost:3000, against the conductor's `make dev` (API :8080, evaluate :8090 `clinical@29d30d2bdd9a`).
- Browser: Claude in Chrome (desktop window, about 1512×805), plus headless Playwright Chromium (from `e2e/.venv`) for the print PDF.
- Test data: episode **Tess MT S50 R2 1213** (Hospital A1, `…/episodes/0776d968-bc29-49ae-9c53-77020d4ef7db`), made through the UI as Cara. The test files are the plan's, in the scratchpad (`…/scratchpad/s50-files/`), not in `~/s50-files`.
- Two things were done by hand, not through the UI:
  - **`Big.pdf` (T-03):** the browser tool can't attach files over 10 MB. The 27,262,976-byte file was put into the page's file box with a script (`DataTransfer` and a `change` event), which is what choosing it in the picker does.
  - **T-18:** the browser tool can't block a request URL in DevTools. Instead, the stored object behind `Swap test.pdf` was moved out of `apps/api/local-files/` for one Download, then moved back. Storage then answers the signed link with an error, which is the same thing a blocked or refused link gives the page.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 PDF hospital only, JPG shared | Pass | Started from "No files yet." with the hint. `ECG.pdf` got a grey Hospital only badge and "77 bytes · Added by Cara Clinician on 15/11/2026, 12:13". The JPG was listed first, with a teal Shared badge and "1.3 kB". The box emptied after each upload. Both General notes lines were right and named Cara. |
| T-03 Refused before sending | Pass | The page showed "setup.exe: Only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added.", "Big.pdf: The file is larger than 25 MB (this one is 27.3 MB). Make it smaller and try again." and "Empty.pdf: The file is empty." No `upload-url` request was made for any of them. |
| T-04 Text renamed .pdf | Pass | The page showed the exact "This file isn't really a PDF: what's inside doesn't match its name. Only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added." The calls were `upload-url` 200, then `dev/storage/upload` 204, then `POST files` 400. Nothing was listed and no note was added. The file count in `local-files/` was 62 before and 62 after. |
| T-07 Download (hidden frame) | Pass | The page and its URL stayed put, and no tab opened. `ECG (2).pdf`, `Wound photo (1).jpg` and `Chest X-ray, März (1).png` reached `~/Downloads`; the " (n)" suffixes are Chrome's, because earlier runs left copies there. The accented name was kept, and `cmp` matched each original. |
| T-08 Share, stop sharing, remove | Pass | Share and Stop sharing flipped the badge and the button, and wrote both notes. The remove box showed the "stays in the list… The patient won't see it." line. Remove file with an empty box gave "Say why the file is removed.", and Back closed the box. With a reason, the file was struck through with a REMOVED badge and "Removed by Cara Clinician on 15/11/2026, 12:15: Made-up: the wrong patient's photo", and it had no buttons. The "File removed: …" note was right. Enter in the reason box submits. |
| T-09 step 1: stale Share | Pass | Tab 2 showed "This file is already shared with the patient." and its list then showed the file shared. |
| T-09 step 2: stale Download of a removed file | Pass | Tab 2 showed "This file has been removed." under the file, and its list refreshed so the file was **struck through**, with the REMOVED badge and its reason. Nothing reached `~/Downloads`. |
| T-17 The upload can't be swapped after the record | Pass | The console snippet printed `upload 204 | record 201 | re-post 204`. After a reload, Download saved `Swap test.pdf`, which starts `%PDF-1.4 made-up` and is 17 bytes, not "swapped plain text". The re-posted bytes sit only in the staging copy under `local-files/uploads/…` (see exploring note 2). The file was then removed with "Made-up: retest". |
| T-18 Storage refuses a Download | Pass | This was the substitute check described above. With the object gone, Download left the app on the episode page, and "The file couldn't be downloaded. Try again." showed under `Swap test.pdf`. With the object back, Download worked again (`Swap test (1).pdf`) and the message went away. |
| T-10 POA Summary Files | Pass | The Files section is at the bottom, in the "name · who · size · Added by … on …" format. The three removed files are struck through, each with its "Removed by … : reason" line. The print PDF (Playwright `page.pdf` with print media, 2 pages) has the Files section with all four files and the removal lines. |
| T-13 Files switched off | Pass | Sam set Hospital A1's Files to Off ("Files at Hospital A1 is off."). Cara's episode then had no Files card and the POA Summary had no Files section; the other cards were unchanged, and the app made no `/files` request. Sam set it back to **Follow trust (On)**, as found ("Files at Hospital A1 follows the trust."), and the card came back with all files unchanged. |
| T-14 Cancelled episode | Pass | The episode was cancelled with the reason Procedure cancelled. The Files card still lists every file. Only `ECG.pdf` (Hospital only) has a button, Download, and it downloaded a byte-identical `ECG (3).pdf`. There is no Add a file box and no Share or Remove. |
| T-15 Reload, deep link, Back (extra) | Pass | The card was the same after a reload and after opening the address in a second tab. Going from the POA Summary and pressing browser Back returned to the episode with the Files card. |

**Not retested** (passed in report 1 and not in this round's retest list): T-02, T-05, T-06, T-11, T-12, T-16 and R-01–R-05.

## Failures

None.

## Found while exploring

1. **Files turned off while the page is open (verification finding 3): fixed.**
   - Cara had the episode open with Files on. Sam then turned Files off for Hospital A1, and Cara pressed Stop sharing on `ECG.pdf`.
   - The `PUT …/visibility` call returned 403, and the refetch of the list returned 403.
   - The Files card simply disappeared, like the other opt-in cards. There was no red "Files aren't turned on…" message, and no console error.
   - Files was set back to Follow trust (On) afterwards.
2. **A re-posted upload stays in the staging folder (not a bug; already planned).**
   - After T-17, `apps/api/local-files/uploads/<trust>/<episode>/<id>` still holds "swapped plain text", the second POST.
   - The recorded file in the episode's own folder holds the original bytes.
   - Verification 1 says S53's lifecycle rule on the staging prefix cleans these up. Noted here only so nobody is surprised to find it.
3. **After a refused upload, the file box keeps the file's name (cosmetic, for your judgement).**
   - After T-04's "isn't really a PDF" message, the box still shows `Letter.pdf` and Hospital only stays chosen.
   - So pressing Upload again re-sends the same refused file.
   - T-03's checks clear the box instead. The plan doesn't say which is wanted, so this isn't marked as a failure.

## Console and network errors

- No console errors or warnings in either test tab.
- These 4xx responses were all ones a case expected:
  - the 400 on recording `Letter.pdf` (T-04);
  - the 403s on `visibility` and on the list while Files was off (exploring note 1).

## Hand checks for Rahul

None. T-18 was done with the substitute described above. A real DevTools "Block request URL" was not tried, and J13 covers it.

## GIFs

- `~/Downloads/S50-retest-happy-path.gif`: T-01, T-07, T-08 and T-09 on the new episode (47 frames).
- No failure GIFs, because nothing failed.

STATUS: ALL_PASSED
