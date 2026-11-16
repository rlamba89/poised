# S52 test report 3 (retest after verification 1)

**13 passed, 0 failed, 0 blocked.** That's the nine retest cases (T-06, T-10, T-11, T-12, T-13, T-14, T-17, R-02, R-06), plus the main patient path run again (T-05, T-07, T-08, T-09) and the late-upload refusal from verification note N4.

- Code: `5d1c106` plus the uncommitted S52 work, with verification 1's fixes. The working tree isn't clean, because it holds the S52 changes.
- Date: 16 Nov 2026, 10:09 to 10:24 IST.
- App: http://localhost:3000, API on :8080, evaluate on :8090 (`clinical@5d1c106a938a-dirty`). The conductor started it.
- **Staff (Chrome):** Claude in Chrome at 1456×829. I built the HQ as Alex Author and did T-10 to T-13 and T-17's checks as Cara Clinician.
- **Patient, at a true 390×844:** headless Playwright Chromium in mobile mode, as in report 2. Each step was a person's action: tap the text, choose a file, press the button.
- **Fill in for the patient (T-14)** and **making the episodes**: headless Playwright at desktop size, signed in as Cara, through the New episode page and the on-behalf form. Chrome's extension can't put a local file into a file input.
- I used the database (read only) twice: to confirm what T-17's second episode saved, and while exploring.
- Test data (all made up):
  - The HQ `MT S52 1612` v2 (from report 1).
  - A new HQ, `MT S52 PF 1010` v1, built in Chrome as Alex. It has a repeatable **Group** holding a Text question "What is it?" and a File upload "The document". "No ASA grade counts as ASA I" is unticked, and it's published.
  - Patient `Sam MT S52 F 1015`: episode `bbab85a9-…` (T-05 to T-13 and R-02), and a second episode `a8a50917-…` (R-06).
  - Patient `Sam MT S52 G 1017`: episode `ddedeb29-…` (T-14).
  - Patient `Sam MT S52 H 1019`: episodes `203bf26d-…` and `f6a1d6c3-…` (T-17).

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-05 A photo uploads at once (rerun) | Pass | IMG_2041.jpg is shown by name with Remove. No `<img>` on the page, both buttons go, and the page shows "Saved". |
| T-06 Remove asks first | Pass | The ask reads "Remove this file? The hospital won't keep it.". **Keep it** keeps the file and closes the ask. **Yes, remove it** takes the file out and both buttons come back. IMG_2042.jpg is then shown. |
| T-07 Several files (rerun) | Pass | Letter.pdf and IMG_2041.jpg are both listed under "Any letters", and the buttons stay. |
| T-08 Reload keeps it; a condition clears it (rerun) | Pass | After a reload, the photo (IMG_2042.jpg) and both letters are still there by name. Changing the answer to **No** hides the question. Back to **Yes**, it's empty. |
| T-09 Send (rerun) | Pass | The patient sees "Thank you, Sam", and the episode is in **Ready for review**. |
| T-10 The episode's files | Pass | **Standing:** t1.png, IMG_2042.jpg, IMG_2041.jpg and Letter.pdf, each "Uploaded by the patient" with Download and Remove, and no Stop sharing. **Struck through:** the two taken out (T-06's IMG_2041.jpg and T-08's IMG_2042.jpg), each "Removed by the patient on 16/11/2026, 10:12: Taken out of the answer to “A photo of your wound”.". **General notes:** "File added by the patient: …" for each, and no "File removed" line. **Messages:** /qa/messages for the patient holds only the invite, with no "file shared" message. |
| T-11 Validate: by name with Download | Pass | Each file question lists its files by name with Download. There's no img, object, embed, iframe, background image, file input, Remove or Take a photo. **Downloads:** IMG_2042.jpg and Letter.pdf landed in `~/Downloads` under their own names, byte-identical to the originals (`cmp`), and the page stayed. **Validate:** saved, "Validated by Cara Clinician on 16/11/2026, 10:13". |
| T-12 The POA Summary | Pass | **Both tabs:** each file question shows as a title link, then the files with Download. Validated summary shows "Validated by Cara Clinician on …"; Patient answers shows "Patient on 16/11/2026, 10:12". **Download:** IMG_2041.jpg was saved, byte-identical. **Title link:** opens Validate at the question (`?q=…`, highlighted), and Back returns to the Patient answers tab at the same place. **Files section:** the four standing files, then the two removed ones with their reasons. |
| T-13 A file staff remove stays in the answer's history | Pass | Cara removed Letter.pdf with the reason "Made-up: duplicate". It shows struck through, "Removed by Cara Clinician on 16/11/2026, 10:14: Made-up: duplicate". **In Validate:** still listed by name. Download shows "This file has been removed from the episode's files." and nothing reaches `~/Downloads`. **In the POA Summary:** the same message. |
| T-14 Staff upload on the patient's behalf | Pass | **The upload:** works as it does for the patient, with the same Remove ask. **Files card:** IMG_2042.jpg is "Uploaded by the patient (entered by Cara Clinician) on 16/11/2026, 10:16". IMG_2041.jpg is struck through, "Removed by Cara Clinician on 16/11/2026, 10:16: Taken out of the answer to “A photo of your wound”.". **General notes, all by Cara Clinician:** "File added on the patient's behalf: IMG_2041.jpg", "File removed: IMG_2041.jpg: Taken out of the answer to “A photo of your wound”." and "File added on the patient's behalf: IMG_2042.jpg". |
| N4 Fill in for the patient after the HQ is sent | Pass (extra) | I had the on-behalf form open in two tabs and sent the answers from tab 2 ("Sent for Sam MT S52 G 1017"). Tab 1 then chose Letter.pdf. The upload-url request got a **409**, and the question showed "These answers have already been sent, so no file can be added to them. Use the episode's Files card instead.". No file was added to the episode. The form didn't switch to the thank-you page, but the plain-words refusal is clear. |
| T-17 A file in a repeating group isn't pre-filled; the set still saves | Pass | **First episode:** the patient added the row "GP letter" + Letter.pdf and sent it. **Second episode** (same patient, picked by search on New episode): the set's card says "Please check", and opens on "Your earlier answers: We've filled in 1 answer…". After **Check each answer**, the row shows "GP letter" and "The document" has **no file**, only Take a photo and Choose a file. Changing it to "GP letter 2" saves, with no error and no 4xx. **Database:** the row is `{"q_nwdckr": "GP letter 2"}` with no file id, at revision 2. **Files:** the first episode still lists Letter.pdf; the second had none. |
| R-02 (S51) The patient's Files | Pass | At 390 px, the home's Files lists IMG_2042.jpg, IMG_2041.jpg and Letter.pdf as "You added this". The two removed ones aren't listed. **Add a file** → Take a photo → t1.png → Send to the hospital gives "t1.png has been sent to Hospital A1.". Nothing scrolls sideways (390). |
| R-06 (S25) Ordinary pre-fill | Pass | I made a second episode on `MT S52 1612` v2 for patient F. It opens on "Your earlier answers: We've filled in 1 answer…". After Check each answer, **Yes** is chosen and marked "From your answers on 16 Nov 2026". Neither file question is pre-filled. |

## Failures

None.

## Found while exploring

- **Cosmetic: in the POA Summary, the refused Download button jumps right.** On Letter.pdf after T-13, Download stops sitting just after the name. It moves right, to line up with the end of the red line "This file has been removed from the episode's files." below it. The other rows' Download stays next to the name. Validate has the button right-aligned, so nothing moves there. This is probably from N5's shared button. It's harmless.
- **Removing a whole row that holds a file** (second T-17 episode, rows "GP letter 2" + t2.png and "Photo of the rash" + IMG_2042.jpg):
  - The row's **Remove** takes the row out straight away. It doesn't ask "Remove this file?" first, unlike the file's own Remove.
  - The save went through (200), and IMG_2042.jpg is marked removed with "Taken out of the answer to “The document”.". The other row's file stays standing.
  - This seems right. Rahul may want the row's Remove to ask when the row holds a file.
- **A file can stand outside every answer.** In a first exploring run, the script closed the browser about a second after two uploads. The two files (t2.png, IMG_2041.jpg) were added to the episode's files, but the answers' save hadn't gone out yet. They now stand on the episode with no answer naming them. This is the known pending.md gap "an upload whose answer save fails stays standing". A person who closes the tab straight after an upload could cause the same.
- **The busy guard on Download (N5):** a double-click on Download in the POA Summary sent **one** download request, and one file arrived.
- **Other people's IDs:**
  - Val Clinician (Hospital A2) and Bea Author (Trust B) get **404** for patient F's episode and its files (an API check with their sessions).
  - Patient F's session gets 404 for patient H's episode files, and 200 for their own.

## Console and network errors not tied to a case

- **The headless runs** logged every 4xx/5xx and every console error or warning. The only ones were the expected 409 in the N4 check, and the console line it causes.
- **Chrome's network log** shows each `/api/dev/storage/download?…` request as 503, although every file arrived complete. S50's reports already explain this: it's how the extension records a frame load that Chrome turns into a download.
- **Chrome's console** showed no errors for the staff tab.

## GIFs and files

- **GIF** of T-10 to T-13 (the Files card, Validate and its downloads, the POA Summary, the title link and Back, Remove with a reason, the refused Download): `~/Downloads/S52-retest3-T10-T13.gif`
- **Screenshots** in `/private/tmp/claude-501/-Users-rahul-poised/53387e9f-048a-4660-ba32-22bee5d2fa5c/scratchpad/s52v/shots/`:
  - `T06-ask.png`, `T09.png`, `R02.png`, `R02-list.png`
  - `T14-form.png`, `T14-episode.png`, `N4-late.png`
  - `T17-row.png`, `T17-card.png`, `T17-check.png`, `T17-saved.png`
  - `R06.png`, `X-tworows.png`, `X-rowremoved.png`
- **Scripts:** `/private/tmp/claude-501/-Users-rahul-poised/53387e9f-048a-4660-ba32-22bee5d2fa5c/scratchpad/s52v/`

## Hand checks for Rahul

None.
