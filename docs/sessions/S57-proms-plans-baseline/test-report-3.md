# S57 test report 3 (retest after verification 1)

**Summary: 12 passed, 0 failed, 0 blocked** of the plan's cases (T-19, T-20; T-05 with T-06, T-08, T-09, T-15; R-1 to R-5). **1 failure found while exploring: F1 (Major).**

- **Environment:** `15ac734` with S57's work uncommitted (`git status` not clean: 78 changed or new files). `make dev` started 29 Nov 10:45, after the Go fix; no source file changed since.
- **When:** Sun 29 Nov 2026, 11:05–11:28 IST, then Mon 30 Nov, 13:00–13:25 IST (Chrome's extension had disconnected in between). R-1's patient side, R-2, R-3, R-5 and the failed-save exploring were done on 30 Nov; the rest on 29 Nov.
- **URL:** http://localhost:3000 (Rahul's `make dev`), Chrome through Claude in Chrome.
- **Phone size:** Chrome wouldn't make the window narrower, so every patient screen ran in a 390 × 800 iframe on the same origin, with real clicks and typing. Nothing scrolled sideways on the HQ list, the Send dialog or the home (`scrollWidth` 390 = `clientWidth` 390).
- **Test data:**
  - HQ **"MT S57 hip HQ 1115"** (one question, the Oxford Hip Score's first), built in the editor.
  - Episodes `MT S57` + `T05`, `T08`, `T09`, `T15`, `T19a`, `T19b`, `T20`, `R01`, `X01`, `R02 Retest`, and a second one for the T05 patient. All were made through New episode (emails `s57.<case>.1120@example.org`; R02's is `s57.r02.1330@example.org`).
  - In long questionnaires I clicked the options from a page script; the buttons and answers the cases are about were mostly pressed with the mouse. In T-08 and T-09 (and R-1's HQ) the script also pressed some of the buttons.
- **Used outside the UI:** the invites' links from the captured messages (API or database), and reads of the database to confirm stored rows and settings.
- **Put back afterwards:** Trust A's PROMs, EQ-5D-5L and Oxford Knee Score are off, and Hospital A1's Oxford Hip Score follows the trust. Knee arthroscopy has no plan and no information. Total hip and Total knee replacement weren't changed.

## Results

| Case | Result | Note |
| --- | --- | --- |
| **T-19** Untouched pre-filled baseline | **Pass** | Step 1: Oxford Hip **Please check**, EQ-5D-5L **Optional**. Step 2: no "sent too". Also none after opening the card and going back without pressing a button. Step 3: after **Everything is still correct**, "Oxford Hip Score is sent too."; EQ-5D-5L not named. Step 4 (second patient): sent; the home says "2 more short questionnaires" with Start on both; Cara's card shows both Not started. GIF: `S57-T19.gif` |
| **T-20** Both sends | **Pass** | The patient's old page still named the Oxford Hip Score (allowed) and sent with the thank-you, 204, no error. Oxford Hip "Completed 29 Nov 2026 on the patient's behalf by Cara Clinician", 46 out of 48, one General notes line. The home shows it Sent. GIF: `S57-T20.gif` |
| **T-05** Baseline inside the HQ | **Pass** | Optional badges; "2 of 2 sections complete"; Send enabled. 150 shows the message, Finish does nothing, In progress, and 150 is kept; 70 completes it. "EQ-5D-5L and Oxford Hip Score are sent too."; the home shows both Sent. A real double-click on Send made one request. GIF: `S57-T05-retest.gif` |
| T-06 Scores on the episode | Pass | 32432, 0.613 (UK EQ-5D-5L value set (2026)), 70 out of 100; 47 out of 48; General notes lines; no "Baseline: not yet completed". |
| **T-08** Half-answered Oxford | **Pass** | In progress, "Oxford Hip Score is sent too." (also when Send is pressed at once after the last answer), "Score: Incomplete", Questions 6 to 12 named; EQ-5D-5L Not started. |
| **T-09** Pre-fill from the HQ | **Pass** | The card "We've filled in 1 answer…", Moderate with "From your answers on 29 Nov 2026"; 45 out of 48. |
| **T-15** Fill in for the patient | **Pass** | The banner names EQ-5D-5L; the card, the score and the General notes line are by Cara; the HQ's Fill in and the patient's HQ list only the Oxford Hip Score. GIF: `S57-T15-retest-2.gif` |
| R-1 No PROMs | Pass | No card for Cara; no "A few more questions"; sent as before; nothing about PROMs on the home. |
| R-2 Information with a PROMs plan | Pass | Saved together ("1 leaflet", "1 line"); a new episode got both. |
| R-3 Pre-fill from an earlier HQ | Pass | T05's second HQ: both sets Please check; About you "We've filled in 3 answers…". |
| R-4 Files on the home | Pass | Information and Files below the PROMs. |
| R-5 The PROMs page | Pass | Three instruments with opt-ins; the Oxford Hip Score Preview opens ("Score: Incomplete"). |

## Failures in detail

### F1 (Major): a PROMs answer that failed to save is sent as the old answer

Found while exploring, not in a plan case. A patient's changed answer is silently replaced by their earlier one in a frozen PROMs form, so the score is wrong.

- **User:** the `MT S57 T15 Retest` patient, inside their HQ (`/home/episodes/588f6ab5-59ee-4011-8b63-0b0a3eab6cee`).
- **How saves were made to fail:** the page's `fetch` was replaced so that answer saves reject with "Failed to fetch", as on a dropped connection. The send itself was allowed (the connection is back).
- **Steps:**
  1. Complete the HQ's own sections and the whole Oxford Hip Score (first option throughout): Complete, saved.
  2. Saves now fail. **Review** the Oxford Hip Score and change question 1 from **None** to **Severe**. The page says **Not saved** and "We couldn't reach the server. Check your connection and try again."
  3. **All sections.** The Oxford Hip Score says **In progress**, and **Send my answers is still enabled**.
  4. Send. The dialog says **"Oxford Hip Score is sent too."** Confirm.
- **Expected:** either the change is saved before the send, or the send is stopped until it is. The HQ's own sections already stop it: with the same failure on "About you" in the same session, Send was **disabled** ("a section with a change that hasn't saved isn't complete", decisions.md, 11 Oct).
- **Actual:**
  - The HQ and the Oxford Hip Score are sent. Requests: save failed (twice), then `POST …/submit` 204, with no retry of the save.
  - Stored: `ohs_1` = "4" (None), revision 2. Cara's card: **Score 48 out of 48** (it should be 44).
  - The patient sees **"Thank you"** with the red "We couldn't reach the server" banner still above it. They can't change it any more.
- **A milder form (X01):** the *first* answer to EQ-5D-5L fails to save. The list says In progress, the dialog doesn't name it, and Send goes ahead without retrying. The answer is lost, but the form stays open (Start on the home), so nothing wrong is recorded.
- **Console:** nothing logged.
- **GIF:** `~/Downloads/S57-unsaved-proms-change-sent.gif`.

## Found while exploring

1. **The pre-fill doesn't follow a later change to the HQ's answer** (T09 and X01; please decide whether it's wanted).
   - Steps: answer the HQ's hip question **Moderate**, reload (the Oxford Hip Score is pre-filled, Please check), then change the HQ's answer to **Severe** and reload. The HQ says Severe, but the untouched Oxford form still opens with **Moderate**, "From your answers on 30 Nov 2026".
   - The plan says it's filled in "while no answers are saved", and the pre-filled row counts as saved. So the patient is shown an answer as theirs that they have since changed, and **Everything is still correct** accepts it.
2. **Saves can't be overtaken by Send when they're only slow.** With a save delayed by 4 seconds, "All sections" waits for it.
3. **The red "We couldn't reach the server" banner stays after the next save works** ("Saved" shows under it), until it's closed. (Cosmetic; seen on an HQ section.)
4. **The pre-fill marker under a question touches the card's bottom edge at phone width** ("From your answers on…", no space below it). (Cosmetic.)
5. **One Create episode click did nothing** (the first T19a). No request was sent, and the same steps worked on every other episode, so I think it was my tool's click, not the app.

## Console and network errors not tied to a case

None. No console errors or warnings in either tab. In the requests I read (the patients' sends and Cara's episode pages) there were no unexpected failures.

## GIFs

In `~/Downloads`:
- `S57-T19.gif`: no "sent too" until the card is answered, then the second patient's send and home. It holds 50 frames (the recorder's limit), so the last steps may be missing.
- `S57-T20.gif`: the patient stops on the list, Cara sends, the patient's old page sends.
- `S57-T05-retest.gif`: the main happy path at phone width.
- `S57-T15-retest-2.gif`: Fill in for the patient, the card and General notes.
- `S57-unsaved-proms-change-sent.gif`: F1.
