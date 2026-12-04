# S57 test report 5 (retest after test report 4)

**Summary: 7 passed, 0 failed, 0 blocked** (T-23, T-09, T-15, T-19, T-22, R-3, and T-07 as a happy path). **F1 of report 4 (the pre-fill card accepted on an out-of-date page) is fixed.** **1 new failure found while exploring: F1 (Minor), in every HQ, not only in S57's screens.**

- **Environment:** `15ac734` with S57's work uncommitted (`git status` not clean: 83 changed or new files). `make dev` started 30 Nov 18:09, after the last source change (15:10). No Go or TypeScript file changed during the test.
- **When:** Mon 30 Nov 2026, 18:20–18:42 IST.
- **URL:** http://localhost:3000 (Rahul's `make dev`), Chrome through Claude in Chrome.
- **Phone size:** Chrome wouldn't make the window narrower (it stayed 1512 wide). Patient screens ran in 390 × 800 iframes on the same origin, A and B side by side (388 px inside the border). No sideways scrolling where I measured it: the HQ list and the Oxford form (`scrollWidth` 388).
- **Test data:**
  - a new HQ **"MT S57 hip HQ 1830"**, built and published as Alex (one question, the Oxford Hip Score's first);
  - new A1 hip episodes through the New episode form: `MT S57` + `T23a`–`T23d`, `T09`, `T19a`, `T19b`, `T22a`, `T22b`, `T15`, `R03` (two episodes), `X01`–`X03`, each with the surname ending `1830` (emails `s57.<case>.1830@example.org`).
- **Mouse or script:** T-23 steps 1, 2 and 4 used the mouse for the buttons that matter, step 1 from start to finish; in step 3 the patient's press was by mouse and Cara's by script. T-15's form used the mouse, except the five radio answers and the Send button that opens the dialog. A page script clicked the same buttons for the rest, and filled in the New episode form.
- **Used outside the UI:** nothing. I logged the frames' own requests by wrapping `fetch`, and made one send or one card request fail the same way for exploring. Invite links came from `/qa/messages`.
- **Put back afterwards (checked after a reload):** Trust A's PROMs and all three instruments are off, and both hospitals follow the trust. No procedure was changed.

## Results

| Case | Result | Note |
| --- | --- | --- |
| **T-23** A card left open while the HQ changes elsewhere | **Pass** | Step 1: "Your answers weren't saved" and "The answers in this section have changed since you opened it. Reload to see the latest." word for word (409); Reload, the card again, then **Severe**. Step 2: the same message; after Reload, Severe. Step 3 (Cara on the other page): the same message; after Reload, the card, then Severe. Step 4: no message on either page, Moderate on both (204, 204). GIF: `S57-T23.gif` |
| **T-09** Pre-fill from the HQ | **Pass** | "We've filled in 1 answer…"; Moderate with its marker, the other 11 empty; "Oxford Hip Score is sent too."; Cara: **45 out of 48** (1 + 11 × 4). |
| **T-15** Fill in for the patient | **Pass** | Blue banner; "Completed 30 Nov 2026 on the patient's behalf by Cara Clinician"; 32432, 0.613, 70; the General note is Cara's. Cara's form for the HQ and the patient's HQ both list only the Oxford Hip Score. GIF: `S57-T15-retest-5.gif` |
| **T-19** Untouched pre-filled baseline | **Pass** | Please check and Optional; no "sent too"; after Everything is still correct, only the Oxford Hip Score is named. Second patient sent: Start on both, both Not started for Cara. |
| **T-22** An untouched pre-fill follows the HQ | **Pass** | Steps 1 to 3: Please check; Severe without a reload; still Severe after Mild. Step 4: the card, then Severe. |
| R-3 Pre-fill from an earlier HQ | Pass | Both sets Please check ("Your health" 5 answers, "About you" 3). Both card buttons work (204) and send no `shown`, as for the HQ's cards. |
| T-07 Skipping the baseline (happy path) | Pass | No "sent too"; "2 more short questionnaires"; Continue kept after reopening the home; both answers kept; "Once sent, you can't change your answers here."; the thank-you promises nothing; "One more short questionnaire". Cara: 32432, 0.613, 70. |

The status after a send was **Ready for admission** (the HQs' Low risk rule auto-triaged them), as T-06 allows.

## Failures in detail

### F1 (Minor): when a send fails, its message is hidden behind the dialog

Found while exploring, not in a plan case. I rate it Minor because nothing is lost and the message can be read after **Not yet**. But at phone size **Send my answers** looks as if it does nothing. It isn't specific to S57: it happens in an HQ with PROMs off too, so it's probably older. Please decide whether it's fixed here or goes in pending.md.

- **User:** patients `MT S57 X02 1830`, `T22a` and `T19a` (PROMs off). Phone size. Not tried at desktop size or in Fill in for the patient.
- **Steps (T19a):**
  1. Complete the HQ. Make the send request fail (here: `POST …/submit` rejects, as with no connection).
  2. Press **Send my answers**, then **Send my answers** in the dialog.
- **Expected:** the patient sees "We couldn't reach the server. Check your connection and try again."
- **Actual:** the dialog stays open, unchanged. The message is on the page underneath, covered by the dialog. It shows only after **Not yet** (seen with X02).
- **The same with a real refusal (X02):** the HQ sent from page B, then sent again from page A: 409, with "These answers have already been sent." hidden behind the dialog. The refusal itself is right and is in the plan's out-of-scope list; not being able to see it isn't.
- **Console:** no errors.
- **GIF:** `S57-send-error-hidden.gif` (T19a, the plain HQ).

## Found while exploring

1. **The reverse of T-23 step 3** (X01): Cara's card is open in Fill in for the patient, and the patient changes the HQ and opens the Oxford Hip Score. Cara's button gives the same message, and Reload brings the card back. Right.
2. **The other page answers the card and changes an answer** (X01: Severe to None, saved), then Cara presses her old card: the same message; after Reload, None. Right.
3. **The second page presses its card after the first, with the same answers** (T23c's Cara): accepted, Severe shown. Right.
4. **A real double-click on Check each answer** (X02): one request. Right.
5. **The HQ sent from another page while a card is open** (X03): the old page's card, answers and Finish still work (the Oxford Hip Score stays open after the HQ is sent). Its Send is refused (F1 hides why), and the home shows **Continue** on the Oxford Hip Score. Nothing is lost.
6. **The card on a form opened on its own** (T19b's Oxford Hip Score): works. With its request made to fail, "We couldn't reach the server…" shows above the card, the card stays, and the next press works. The banner stays after that (known, in pending.md).

## Console and network errors not tied to a case

- None seen. A listener in the patient frames for errors and `console.error` recorded nothing (it wasn't attached during the first few moments of each page load). Chrome's own console log for both tabs was read near the end and was empty, but it only starts recording when first read, so it doesn't cover the whole test.
- The only refusals seen were the expected 409s of T-23, exploring 1 and 2, and F1. The frames' log covers writes and refusals from the patient frames; Cara's tab wasn't logged request by request.

## GIFs

In `~/Downloads`:
- `S57-T23.gif`: T-23 step 1 (page A on the left, B on the right).
- `S57-T15-retest-5.gif`: the main happy path.
- `S57-send-error-hidden.gif`: F1.
