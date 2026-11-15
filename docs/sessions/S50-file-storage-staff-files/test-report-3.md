# S50 test report 3 (retest after verification 2)

**5 passed, 0 failed, 0 blocked** (the retest list at the top of the plan: T-17, T-04, and the regressions T-01, T-07 and T-08).

- Commit `29d30d2`. The working tree is not clean: it holds the uncommitted S50 build and its verification fixes (46 changed or new files).
- Tested 15 Nov 2026, 12:50–12:58 IST, at http://localhost:3000, against the conductor's `make dev`. The API process started at 12:50:19, after the last Go change (`httpapi/files.go`, 12:33), so it was running the latest code.
- Browser: Claude in Chrome, desktop window (about 1512×805).
- Test data: episode **Tess MT S50 R3 1252** (Hospital A1, `…/episodes/abc37cee-6afc-46e4-80fc-1db09d9e0e6b`), made through the UI as Cara. The test files are the plan's, kept in the scratchpad (`…/scratchpad/s50-files/`).
- T-17 step 1 is a console script, so it ran through the browser tool's JavaScript runner (as the plan says), not by hand in DevTools.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 PDF hospital only, JPG shared | Pass | The page started with "No files yet." and the hint. `ECG.pdf` was listed with a grey Hospital only badge and "77 bytes · Added by Cara Clinician on 15/11/2026, 12:52". `Wound photo.jpg` was listed first, with a teal Shared with the patient badge and "1.3 kB". The box emptied after each upload. Both General notes lines were right and named Cara. |
| T-04 Text renamed .pdf | Pass | The page showed the exact text "This file isn't really a PDF: what's inside doesn't match its name. Only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added." The requests were `upload-url` 200, then `dev/storage/upload` 204, then `POST files` 400. **The file box is now cleared** ("Choose a file"; the input holds 0 files), so pressing Upload again gives "Choose a file first." and doesn't re-send the file. Hospital only stays picked. Nothing was listed and no General notes line was added. `local-files/` held 84 files before and 84 after. |
| T-07 Download | Pass | The page and its address stayed the same, and no tab opened. `ECG (4).pdf`, `Wound photo (2).jpg` and `Chest X-ray, März (2).png` reached `~/Downloads`, with the accented name kept. The " (n)" suffixes are added by Chrome because earlier runs left copies there. `cmp` matched each one to its original. |
| T-08 Share, stop sharing, remove | Pass | Share and Stop sharing each flipped the badge and the button, and each wrote its note. The remove box showed "It stays in the list, struck through, and is kept for the record. The patient won't see it." Remove file with an empty box gave "Say why the file is removed.", and Back closed the box. With a reason, the file was struck through with a REMOVED badge and "Removed by Cara Clinician on 15/11/2026, 12:54: Made-up: the wrong patient's photo", and it had no buttons. The "File removed: Wound photo.jpg: Made-up: the wrong patient's photo" note was right. |
| T-17 The upload can't be swapped after the record | Pass | The script printed `upload 204 | record 201 | re-post 204`. After a reload, Download saved `Swap test (2).pdf`: 17 bytes starting `%PDF-1.4 made-up`, not "swapped plain text". In the store, the recorded copy in the episode's folder holds the original bytes, and the re-posted bytes sit only in `local-files/uploads/…`. The file was then removed with the reason "Made-up: retest", submitted with Enter. |

**Not retested** (passed in reports 1 and 2 and not in this round's list): T-02, T-03, T-05, T-06, T-09–T-16, T-18 and R-01–R-05.

## Failures

None.

## Found while exploring

1. **A second refused upload, then a valid one, works.** `Letter.pdf` was refused again in the same way, and the box cleared again. `Note.docx` then uploaded as Hospital only (3.5 kB).
2. **Double-clicking Upload makes one upload.** The double-click made one `upload-url` request and one `POST files` 201, and `Note.docx` was listed once.
3. **"Choose a file first." stays on screen (cosmetic).** I pressed Upload with no file, then did unrelated things: three Downloads, Share, Stop sharing and a Remove. The red line was still under the Upload button until I picked a new file. Not a failure, just a stale message.
4. **How the network log shows downloads (not a bug).** The browser tool's network log shows the hidden frame's `/api/dev/storage/download?…` request as 503, but every file arrived complete. I fetched the same signed link from the page, and storage answered 200 `image/jpeg`, 1349 bytes. The 503 is how the tool records a frame load that Chrome turns into a download.

## Console and network errors

- There were no console errors or warnings.
- The only 4xx responses were the expected `POST files` 400s for the refused `Letter.pdf` (T-04, and once more while exploring).

## Hand checks for Rahul

None.

## GIFs

- `~/Downloads/S50-retest3-happy-path.gif` covers T-01, T-04, T-07 and T-08 on the new episode (42 frames).
- There are no failure GIFs, because nothing failed.

STATUS: ALL_PASSED
