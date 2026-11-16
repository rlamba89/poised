# S52 test report 1

**15 passed, 1 failed, 0 blocked** (16 cases), plus 5 regression cases passed.

- Code: `5d1c106` plus the uncommitted S52 work (working tree not clean: the S52 changes)
- Date: 15 Nov 2026, 16:11–16:50 IST
- App: http://localhost:3000 (API :8080, evaluate :8090, `clinical@5d1c106a938a-dirty`), started by the conductor
- Browser: Claude in Chrome. Staff in one tab at 1400×900. Patient in a second tab of the same window (the patient cookie is separate, `/api/p`).
- **Phone size:** Chrome wouldn't make the window narrower than **606 px** of viewport (asked for 390×844). The patient cases ran at 606×757. For a 390 px view I set the app root to 390 px wide in the page (`#root { width: 390px }`) and took screenshots. I say below wherever that matters.
- Test data (all made up): HQ `MT S52 1612` (v1 published, v2 = v1 with "no ASA grade counts as ASA I" off, so Validate could be reached); patients `Sam MT S52 A 1620` (episode `af051b70…`), `Sam MT S52 B 1635` (`b3460ddf…`), `Sam MT S52 C 1640` (`f2fb6e3a…`), `Sam MT S52 R04 1645` (`b04b537f…`).

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 Adding a File upload question | Pass | The card says "Drag a file here or choose one" and "PDF, JPG, PNG, HEIC, DOC or DOCX, up to 25 MB" (", several files" on Any letters). Settings show the new sentence and Allow several files, with no Allowed files or Largest file. |
| T-02 The Preview takes a name only | Pass | File name box + Add (Enter works too), "In the preview nothing is uploaded: type a file's name to answer." One name on the photo question (the box goes), several on Any letters, Remove asks nothing. No `/files` requests. Same in the Clinician view. |
| T-03 Test the whole HQ | Pass | Same File name box; no API requests while answering. |
| T-04 Refused before anything is sent | **Fail** | All three messages have the right wording and nothing uploads, but at phone width the red box cuts the message off ("…files can be add") and the hint line under the buttons is cut off too. See F1. |
| T-05 A photo uploads at once, by name only | Pass | IMG_2041.jpg shows by name with Remove. The page has no `<img>` and no background image. The buttons go, it says "Saved", and nothing scrolls sideways. The progress bar was too quick to see with an 803-byte file. |
| T-06 Remove asks first | Pass | "Remove this file? The hospital won't keep it." Keep it leaves the file; Yes, remove it takes it out and the buttons come back. IMG_2042.jpg is then added. The ask wraps fine at 390 px. |
| T-07 Several files | Pass | Letter.pdf and IMG_2041.jpg are both listed, each with Remove; the buttons stay. |
| T-08 Reload keeps it; a condition clears it | Pass | After a reload, everything is still there by name. No → Saved → Yes leaves "A photo of your wound" empty. |
| T-09 Send | Pass | "Thank you, Sam". |
| T-10 The episode's files | Pass | Three files stand with a blue Uploaded by the patient badge, Download and Remove (no Stop sharing). The two taken out are struck through with "Removed by the patient on …: Taken out of the answer to “A photo of your wound”.". General notes have five "File added by the patient" lines and no "File removed" line. /qa/messages has only the invite for this patient. |
| T-11 Validate: by name with Download | Pass | Run on episode B (see the note below the table). Each file is listed by name with Download; there's no picture, Remove or Take a photo. Both downloads land in ~/Downloads under their own names, byte-identical to the originals. Validate saved ("Validated by Cara Clinician"). |
| T-12 The POA Summary | Pass | Both tabs show the title link, then "Validated by Cara Clinician on …" (B) or "Auto-triaged … · Patient on …" (A), then each file with Download, which saves the file. The title link opens the set at that question, highlighted, and Back returns to the same place. The Files section lists the same files, with the removed ones struck through. |
| T-13 A file staff remove stays in the answer's history | Pass | Letter.pdf was removed with "Made-up: duplicate". The set view still lists it, and Download shows "This file has been removed from the episode's files." with nothing downloaded. Run on episode A's read-only set view, which uses the same file list as Validate. |
| T-14 Staff upload on the patient's behalf | Pass | The Files card shows "Uploaded by the patient (entered by Cara Clinician)", and IMG_2041.jpg is struck through with "Removed by Cara Clinician on …: Taken out of the answer…". The General notes have "File added on the patient's behalf: …" and "File removed: IMG_2041.jpg: Taken out of the answer to “A photo of your wound”." by Cara Clinician. |
| T-15 Another hospital's or trust's staff | Pass | Val and Bea both get "You don't have access to this hospital". Through the API, the episode, `/files` and `patient-form/files/upload-url` all return 404 for both. |
| T-16 Files turned off at the hospital | Pass | Each file question says "Hospital A1 isn't taking files here at the moment." with no buttons. A direct `upload-url` call gets 403 "Files aren't turned on at this hospital.". Files was put back to **Follow trust (On)** afterwards. |
| R-01 (S50) Files card | Pass | Hospital-only PDF and shared PNG uploaded; Download (file checked) and Remove with a reason work; the POA Summary lists both. |
| R-02 (S51) The patient's Files | Pass | Patient A's home Files lists IMG_2042.jpg and IMG_2041.jpg as "You added this". The removed ones and the staff-removed Letter.pdf aren't listed. Add a file → Take a photo → Send to the hospital sends t1.png. |
| R-03 (S44c) A follow-up clears | Pass | Shown in T-08: the conditional question clears when the answer changes back. |
| R-04 (S34/S35) Video and Information | Pass | An E2E Video episode's Validate shows the video, and an E2E Information episode's Validate shows the Information block. Fill in for the patient on a new E2E Information episode shows it in the patient form. I didn't recheck the Video in the patient form. |
| R-05 (S27) POA answer link → Validate → Back | Pass | Shown in T-12. |

**About T-11.** The test HQ got the platform's default rules. "Low risk" auto-triaged patient A to Ready for admission as soon as they sent, so the set was read-only and there was no Validate button. I published v2 with "Patients whose answers give no ASA grade count as ASA I" off. Then I made patient B, filled in for them, and sent, which put them in Ready for review. T-11 was run there. The test plan might say to untick that option before publishing.

## Failures

### F1 (Major, patient-facing): the file question's red message and hint line are cut off at phone width (T-04)

**Steps:** sign in as the patient (invite link, date of birth) at phone width → open the set → Yes → under "A photo of your wound", Choose a file → `setup.exe` (or `Big.pdf`, `Empty.pdf`).

**Expected:** the whole message, wrapped inside the red box: "setup.exe can't be sent: only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added."

**Actual:**
- The message stays on one line and is cut off at the box's edge. At 606 px it reads "…DOC or DOCX files can be add"; at 390 px only "setup.exe can't be sent: only PDF, JPG, PNG, H" shows.
- The hint line under the buttons ("The file goes to Hospital A1 as soon as it's added (PDF, JPG, PNG, HEIC, DOC, DOCX; up to 25 MB).") is cut off too: at 390 px it ends at "(PDF, JPG, P".
- The patient can't read why the file was refused, or which file types are allowed.

**Same cause, found while exploring:**
- A long file name doesn't wrap. "A very long photo name from my phone camera roll taken last tuesday evening 2026 😀.jpg" runs over the **Remove** button and out of the card, at 606 px and at 390 px.
- Staff's Files card wraps the same name fine.

**Cause (as observed, not fixed):**
- `getComputedStyle` gives `white-space: nowrap` on the Alert message and on the hint.
- It's inherited from SurveyJS's `.sd-question__header-and-content-container` / `.sd-question__container` / `.sd-element`.
- The Mantine Alert message also has `overflow: hidden; text-overflow: ellipsis`.
- On the Alert, the message's scrollWidth (522) is wider than its wrapper (486).
- On the hint, scrollWidth 521 is wider than clientWidth 508 at 606 px.

- **URL:** http://localhost:3000/home/episodes/af051b70-8435-4ecf-b774-63004e259514 (patient Sam MT S52 A 1620); the long-name case is on `f2fb6e3a-11f8-4ac3-badc-3371eea1f3a9` (patient C).
- **Console / network:** no errors; nothing was sent for the refused files.
- **Screenshots:**
  - `/private/tmp/claude-501/-Users-rahul-poised/53387e9f-048a-4660-ba32-22bee5d2fa5c/scratchpad/s52-shots/T04-clipped-390.jpg`
  - `/private/tmp/claude-501/-Users-rahul-poised/53387e9f-048a-4660-ba32-22bee5d2fa5c/scratchpad/s52-shots/explore-long-name-390.jpg`
  - For comparison, the Remove ask, which wraps fine: `/private/tmp/claude-501/-Users-rahul-poised/53387e9f-048a-4660-ba32-22bee5d2fa5c/scratchpad/s52-shots/T06-confirm-390.jpg`

## Found while exploring

- **Long file name overlaps Remove** in the patient's form: see F1. Same cause.
- **Another episode's file can't be put in an answer.** Patient C's session sent an answer PUT naming one of patient A's file ids. Go refused it: 400 "This file isn't one added to this questionnaire. Remove it and add it again.". Good.
- **An old-style answer is refused.** A base64 file answer (`content: data:…`) got 400 "A file answer isn't one this form sends. Reload the page and add the file again.". Good.
- **Another patient's files can't be read.** Patient C asking for patient A's `/api/p/episodes/…/files` gets 404. Good.
- **Emoji and upper-case names work.** An emoji file name and an upper-case extension (`Letter UPPER.PDF`) upload and show fine.
- **Choose a file takes one file at a time**, even on "Allow several files" (`multiple` is off). The patient adds them one by one. That matches the plan; I'm only noting it.
- **The POA Summary doesn't list the Yes/No answer.** It doesn't show "Do you have a wound that hasn't healed?" (only the file questions are listed under the set). I think the summary only lists some kinds of answer, so I'm not reporting it as a bug. Please confirm.
- **Wording, minor:** the Remove ask says "The hospital won't keep it." When staff fill in for the patient, the staff member sees the same text. A staff removal is logged with a "File removed" note, so the wording is a little off for staff. Cosmetic, if anything.

## Console and network errors not tied to a case

- None in the console on either tab.
- The only 4xx responses were the ones I caused on purpose: the 404/403/400 probes above, and a 405 from a wrong GET I tried.

## GIFs and files

- Patient happy path (T-05 to T-09): `~/Downloads/S52-T05-T09-patient-happy-path.gif`
- Screenshots: `/private/tmp/claude-501/-Users-rahul-poised/53387e9f-048a-4660-ba32-22bee5d2fa5c/scratchpad/s52-shots/`
- Test files: `/private/tmp/claude-501/-Users-rahul-poised/53387e9f-048a-4660-ba32-22bee5d2fa5c/scratchpad/s52-files/`
  - `Big.pdf` (26 MB) is over the browser tool's 10 MB upload limit. I attached it in the page through `DataTransfer`, as a 27,262,976-byte File typed `application/pdf`, and the app refused it with the expected message.

## Hand checks for Rahul

- At a real 390 px phone width (e.g. the device toolbar), confirm F1 once it's fixed. The narrowest window Chrome gave me was 606 px.
