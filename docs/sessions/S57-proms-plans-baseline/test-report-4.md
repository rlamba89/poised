# S57 test report 4 (retest after test report 3)

**Summary: 8 passed, 0 failed, 0 blocked** of the cases this retest asked for (T-21, T-22, T-05, T-07, T-09, T-19, R-1, R-3). T-06, checked along with T-05, also passed. **F1 of report 3 is fixed.** **1 new failure found while exploring: F1 (Minor).**

- **Environment:** `15ac734` with S57's work uncommitted (`git status` not clean: 81 changed or new files). `make dev` started 30 Nov 14:39:27, after the last source change (13:29); no Go or TypeScript file changed during the test.
- **When:** Mon 30 Nov 2026, 14:39–15:04 IST.
- **URL:** http://localhost:3000 (Rahul's `make dev`), Chrome through Claude in Chrome.
- **Phone size:** Chrome wouldn't make the window narrower (it stayed 1512 wide), so every patient screen ran in a 390 × 800 iframe on the same origin. Measured with no sideways scrolling: the HQ list (with and without the red text) and the home (`scrollWidth` 390).
- **Failing saves:** the frame's `fetch` was replaced so that answer saves (`PUT …/answers/…`) reject with "Failed to fetch"; everything else, sends included, worked.
- **Test data:**
  - Reused the HQ **"MT S57 hip HQ 1115"** (from report 3; one question, the Oxford Hip Score's first, checked on screen). I didn't build a new one for T-09.
  - New episodes at A1, all through the New episode form: `MT S57` + `T05`, `T07`, `T09`, `T19a`, `T19b`, `T21`, `T22a`, `T22b`, `R01`, `X04 1445` (emails `s57.<case>.1445@example.org`), a second one for the T05 patient, `X05 1500` and `X06 1510`.
  - T21's form was filled in by hand; a page script filled in the same form for the others.
- **Mouse or script:** T-21 and the main steps of T-22 and T-05 were pressed with the mouse. A page script filled in long sections, and drove most of T-07, T-09, T-19's send, R-1, R-3 and the exploring (clicking the same buttons).
- **Used outside the UI:** read-only database queries of the stored answers, for F1 only. Invite links came from `/qa/messages`.
- **Put back afterwards:** Trust A's PROMs, EQ-5D-5L and Oxford Knee Score are off, and Hospital A1's Oxford Hip Score follows the trust. No procedure was changed.

## Results

| Case | Result | Note |
| --- | --- | --- |
| **T-21** A save that failed holds Send | **Pass** | Step 1: "Not saved"; In progress, the red text word for word, Send disabled. Step 2: the first answer still there; then Complete, no red text, Send enabled. Step 3: as step 1. Step 4: the changed answer kept and saved on All sections; sent. Cara: **Profile 52432** (the changed answer first), index 0.392, 70 out of 100. I didn't check 0.392 by hand. GIF: `S57-T21.gif` |
| **T-22** An untouched pre-fill follows the HQ | **Pass** | Step 1: Please check. Step 2, no reload: Severe. Step 3: still Severe (also In progress after a reload). Step 4 (second patient): the card, then Severe. GIF: `S57-T22.gif` |
| **T-05** Baseline inside the HQ | **Pass** | Optional badges, "2 of 2 sections complete", Send enabled. 150 shows the message, Finish does nothing, In progress, 150 kept; 70 completes it. "EQ-5D-5L and Oxford Hip Score are sent too."; a real double-click on Send made one request; the home shows both Sent. GIF: `S57-T05-retest-4.gif` |
| T-06 The scores | Pass | 32432, 0.613 (UK EQ-5D-5L value set (2026)), 70 out of 100; 47 out of 48; no "Baseline: not yet completed". The EQ-5D-5L note was read in full and the Oxford one's start. |
| **T-07** Skipping the baseline | **Pass** | No "sent too". "2 more short questionnaires"; Continue kept after a reload; both answers kept; "Once sent, you can't change your answers here."; the thank-you promises nothing; then "One more short questionnaire". Cara: 32432, 0.613, 70. |
| **T-09** Pre-fill from the HQ | **Pass** | "We've filled in 1 answer…"; Moderate with its marker, the rest empty; Cara: 45 out of 48 (1 + 11 × 4). |
| **T-19** Untouched pre-filled baseline | **Pass** | Please check and Optional; no "sent too"; after Everything is still correct, only the Oxford Hip Score is named. Second patient sent: Start on both, both Not started for Cara. |
| R-1 No PROMs | Pass | No card, no "A few more questions", sent as before, nothing about PROMs on the home. |
| R-3 Pre-fill from an earlier HQ | Pass | Both sets Please check ("Your health": "We've filled in 5 answers…"); About you shows the earlier answers with markers. The second episode's PROMs are Optional. |

The status after a send was **Ready for admission** (the HQs' Low risk rule auto-triaged them), as T-06 allows.

## Failures in detail

### F1 (Minor): the pre-fill card can be accepted on an out-of-date page

Found while exploring, not in a plan case. It comes from report 3's "untouched pre-fill follows the HQ" change. I rate it Minor because it needs the questionnaire open in two places (two tabs, a phone and a laptop, or possibly the patient and staff filling in for them, which I didn't try). It does mean the stored answer can differ from the one the patient saw.

- **User:** the `MT S57 X06 1510` patient (`/home/episodes/3c8ece06-b548-427f-97e4-cb78317e9b69`), in two pages. Reproduced twice (X05 and X06).
- **Steps:**
  1. Answer the HQ's hip question **Moderate** and reload. Open the HQ in two pages, A and B.
  2. A: open the Oxford Hip Score and stay on the "Your earlier answers" card.
  3. B: change the HQ's answer to **Severe** and finish. Then open the Oxford Hip Score (X06), or reload (X05). This fills the form again.
  4. A: press **Everything is still correct** (X06) or **Check each answer** (X05).
- **Expected:** A is told the answers have changed, as it is for a stale save (see exploring 4), or shows Severe.
- **Actual:**
  - A's press is accepted (`POST …/prefill/…` 204). A shows **Moderate**, "From your answers on 30 Nov 2026". The database holds **Severe** (`{"ohs_1": "0"}`, revision 1, `prefill_choice` `still_correct`), so what's stored isn't what that page showed. I didn't send X06 from here.
  - X05: the next answers typed in A saved with a 200, and **overwrote Severe with Moderate** (`"ohs_1": "1"`, revision 2). Nothing said the answers had changed.
- **Seen in the rows:** the second fill left the revision at 1, so A's page wasn't stale by its revision.
- **Console:** no errors read (see the last section but one).
- **GIF:** `~/Downloads/S57-stale-prefill-card.gif` (page A on the left, B on the right).

## Found while exploring

1. **Report 3's F1, its exact case, on a form opened on its own** (T07's Oxford Hip Score): Complete, then question 1 changed to Severe while saves fail. In progress, "0 of 1 section complete", Send disabled. After Continue and All sections it was sent and scored **44 out of 48**. Right. There's no red text on this page, as on the HQ's own sections; In progress and the banner say it.
2. **Staff's Fill in for the patient** (T22a): the same hold, red text and disabled **Send the answers**, and it's released once saved. Right.
3. **Leaving from the list drops an unsaved change without asking** (Minor, and the HQ's own sections do the same). With a failed save, **Your questionnaires** pressed *inside* a section retries and stays there. Pressed *on the list*, under the red text, it goes home: back on the HQ, the section is **Complete** with the old answer and Send is enabled. Please decide whether it's wanted.
4. **A stale save in two tabs** (Oxford): "Your answers weren't saved… Reload to see the latest", 409. Right.
5. **An unsaved HQ change isn't in the pre-fill.** With the HQ's change to Severe not saved yet, the Oxford Hip Score opened with the saved Moderate. The HQ's Severe was still there afterwards and saved. Accepting the card keeps Moderate, as after any answered card.

## Console and network errors not tied to a case

- None seen. Cara's and Sam's tab had no console errors or warnings when read. The patient tab's console was first read at the end, so errors before that would have been missed.
- I read the patients' requests through the replaced `fetch` (writes only), and didn't list all network requests. Apart from the saves made to fail, the only refusal was the expected 409 of exploring 4.
- **New episode** took about 2 seconds to open from the Episodes list on its first press; the list holds thousands of e2e episodes.

## GIFs

In `~/Downloads`:
- `S57-T21.gif`: all four steps and Cara's score.
- `S57-T22.gif`: steps 1 to 4. It holds 50 frames (the recorder's limit), so the last step may be cut short.
- `S57-T05-retest-4.gif`: the main happy path.
- `S57-stale-prefill-card.gif`: F1.
