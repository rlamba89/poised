# S52 test report 2 (retest)

**8 passed, 0 failed, 0 blocked**: the five retest cases (T-04, T-05, T-06, T-11, R-02), plus three happy-path cases run again (T-07, T-09, T-12).

- Code: `5d1c106` plus the uncommitted S52 work, with the F1 fix. The working tree isn't clean: it holds the S52 changes.
- Date: 15 Nov 2026, 16:48 to 16:58 IST.
- App: http://localhost:3000. The API is on :8080 and evaluate on :8090 (`clinical@5d1c106a938a-dirty`). The conductor started it.
- **Staff:** Claude in Chrome at 1400×773, signed in as Cara Clinician.
- **Patient, at a true 390×844:** Chrome won't make its window that narrow, so I used headless Playwright (from `e2e/.venv`) at 390×844 in mobile mode, as earlier sessions did. I ran it in **Chromium and in WebKit** (Safari's engine). Each step was a person's action: tap the text, choose a file, press the button. I read every screenshot myself.
- Test data (all made up):
  - The HQ was `MT S52 1612` v2, from report 1. It has the same three questions, with "no ASA grade counts as ASA I" off, which is the plan's new setup step.
  - Patient `Sam MT S52 D 1650`: episode `01ee03a7-aef4-4796-bc64-162a27c7387c`, run in Chromium and sent.
  - Patient `Sam MT S52 E 1700`: episode `1cfe688b-27cf-4b9c-a919-6c0e28564947`, run in WebKit, then used for exploring. Not sent.
  - Both episodes were made through Cara's New episode page, and the invites were read from the captured messages.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-04 Refused before anything is sent | Pass | **F1 fixed.** At 390 px, each of the three messages wraps inside the red box, with nothing cut off: setup.exe and Big.pdf over 3 lines, Empty.pdf over 2. The wording matches the plan exactly. Big.pdf says "(this one is 27.3 MB)". No element in the alert is wider than its box, nothing was added, and the page doesn't scroll sideways (390 = 390). The hint line wraps onto 2 lines with nothing cut off. Same in WebKit. |
| T-05 A photo uploads at once, by name only | Pass | IMG_2041.jpg is shown by name with Remove. The page has no `<img>` and no background image. The buttons go and "Saved" shows. **The long name** ("A very long photo name … 2026.jpg") wraps over 4 lines in a column to the left of Remove. The name's right edge (259) is left of Remove (269), Remove sits inside the card, nothing is cut off, and the page doesn't scroll sideways. Same in WebKit. |
| T-06 Remove asks first | Pass | "Remove this file? The hospital won't keep it." **Keep it** leaves the file and closes the ask. **Yes, remove it** takes the file out and both buttons come back. IMG_2042.jpg is then shown. The ask on the long name wraps fine at 390 px. Same in WebKit. |
| T-07 Several files (happy path) | Pass | Letter.pdf and IMG_2041.jpg are both listed, each with Remove, and the buttons stay. |
| T-09 Send (happy path) | Pass | Finish this section → Send my answers → confirm → "Thank you, Sam". Episode D went to **Ready for review**, not auto-triaged, so the new setup step does what it should. |
| T-11 Validate: by name with Download | Pass | Each file question lists its files by name with Download (IMG_2042.jpg; Letter.pdf and IMG_2041.jpg). There's no `<img>`, background image, Remove, Take a photo or file input. Both downloads landed in `~/Downloads` under their own names, **byte-identical** to the originals (`cmp`), and the page stayed. **Validate** saved: "Validated by Cara Clinician on 15/11/2026, 16:55". |
| T-12 The POA Summary (happy path) | Pass | Under Question Set 1, each file question shows "Validated by Cara Clinician on …" and then each file with Download. The Files section lists the three standing files, then the three removed ones, each with "Removed by the patient on …: Taken out of the answer to “A photo of your wound”.". |
| R-02 (S51) The patient's Files | Pass | At 390 px, the home's Files lists IMG_2041.jpg, Letter.pdf and IMG_2042.jpg as "You added this". The three removed ones aren't listed. Add a file → Take a photo → t1.png → Send to the hospital gives "t1.png has been sent to Hospital A1.". Nothing scrolls sideways. |

I also checked T-10 again on episode D, as part of T-11. Cara's Files card lists the three standing files with "Uploaded by the patient" and the three removed ones struck through with "Removed by the patient on …: Taken out of the answer to “A photo of your wound”.". The General notes have "File added by the patient" lines and no "File removed" line.

## Failures

None.

## Found while exploring

- **A long name with no spaces wraps.** I added `IMG_20261115_164512_HDR_PORTRAIT_BOKEH_EDITED_FINAL_COPY_OF_COPY_0000000000000001.jpg` under "Any letters" at 390 px. It breaks mid-word over 4 lines and stays left of Remove, with nothing cut off.
- **Emoji names wrap.** "… 2026 😀.jpg" (report 1's case) also wraps beside Remove at 390 px.
- **Reload.** Reloading in the middle of the set returns the patient to the section list. Opening the set again shows all four letters and the photo, by name.
- **Staff's Fill in for the patient, desktop.** On episode E, the same two long names wrap beside Remove in a single column.
- **Report 1's notes stand:**
  - Choose a file takes one file at a time.
  - The POA Summary lists only the file questions under the set, not the Yes/No answer.
  - Staff see the patient's wording on the Remove ask.

## Console and network errors not tied to a case

None. The Playwright runs logged every 4xx/5xx response and every console error or warning, and none came up. Chrome's console showed nothing for the staff tab.

## GIFs and files

- T-11 Validate and download, then the POA Summary: `~/Downloads/S52-retest-T11-validate.gif`
- Patient screenshots at 390×844:
  - Chromium: `/private/tmp/claude-501/-Users-rahul-poised/53387e9f-048a-4660-ba32-22bee5d2fa5c/scratchpad/s52r/shots/chromium/`. These include `T04-setup.exe.png`, `T04-Big.pdf.png`, `T05-long.png`, `T05-long-ask.png`, `T07.png` and `R02-files.png`, plus `log.txt`, which holds the measurements.
  - WebKit: `/private/tmp/claude-501/-Users-rahul-poised/53387e9f-048a-4660-ba32-22bee5d2fa5c/scratchpad/s52r/shots/webkit/`
  - Exploring: `/private/tmp/claude-501/-Users-rahul-poised/53387e9f-048a-4660-ba32-22bee5d2fa5c/scratchpad/s52r/shots/explore/long-names.png`
- Scripts: `/private/tmp/claude-501/-Users-rahul-poised/53387e9f-048a-4660-ba32-22bee5d2fa5c/scratchpad/s52r/`

## Hand checks for Rahul

- None needed. Report 1 asked for a check at a real 390 px width, and this round covers it: headless Chromium and WebKit, both at 390×844 in mobile mode.
