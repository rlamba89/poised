# S57 test report 6 (retest after verification 2)

**Summary: 11 passed, 0 failed, 0 blocked** (T-24, T-04, T-09, T-13, T-15, T-19, T-22, T-23, R-1, R-3, plus T-24 step 6 counted within T-24). **No failures.** Found while exploring: 3 small things (2 cosmetic, 1 a question), none in a plan case.

- **Environment:** `15ac734` with S57's work uncommitted (`git status` not clean: 86 changed or new files).
  - `make dev` was restarted at **Fri 4 Dec 15:18**. On 1 Dec it was still the 30 Nov build, so I stopped and asked for the restart.
  - The last Go or TypeScript change was 1 Dec 14:25, so the build includes verification 2's fixes. No source file changed during the test.
- **When:** Fri 4 Dec 2026, 15:18–16:30 IST.
- **URL:** http://localhost:3000 (Rahul's `make dev`), Chrome through Claude in Chrome.
- **Phone size:**
  - Chrome wouldn't make the window narrower than 1512, as in report 5.
  - Patient screens ran in 390-wide frames on the same origin (790, then 705 high), A and B side by side.
- **Test data:**
  - a new HQ **"MT S57 hip HQ 0412"**, built and published as Alex. Its "Your hip" set asks the Oxford Hip Score's first question with its exact wording and options. Its "Your health" set has one required Yes/No, "Do you smoke?".
  - a new procedure **"MT S57 Oxford hip only 0412"**: plan = Oxford Hip Score before the operation, with the HQ; default HQ = the one above.
  - new A1 episodes for `MT S57 T04`, `T13a`, `T13b`, `T24a` (three episodes), `T24b` (two), `T24c`, `T09`, `T15`, `T19a`, `T19b`, `T22a`, `T22b`, `T23a`–`T23d` and `R01` (two). Surnames are `Smith 0412` or `Jones 0412`; emails are `s57.<case>.0412@example.org`.
- **Differences from the plan's setup:**
  - **One HQ for every HQ-based case.** I used T-24's two-set HQ for T-09, T-19, T-22 and T-23 too, instead of building T-09's one-set "S57 hip HQ".
  - **The hip question is optional.** An Undo click in the editor left it optional, so "Your hip" shows Complete before anything is answered. T-24 asks only that "Your health" be required. No result depended on this.
- **Mouse or script:**
  - **By mouse:**
    - T-04's New episode form;
    - T-13's procedure changes;
    - T-24 steps 1–4 (patient), 5 (Cara's form: card buttons, answer, Finish) and 6;
    - T-09's Start and Check each answer;
    - T-15's Fill in for the patient, the box typed in, and Back to the episode;
    - T-19's two Send dialogs and the card button;
    - T-23's presses on the page that should get the message (and step 4's both pages).
  - **By page script:** the other New episode forms, invite sign-in, and the other answers and buttons. These are the same buttons, clicked from the page.
- **Used outside the UI:**
  - Invite links came from `GET /api/qa/messages?to=`, which is what `/qa/messages` itself calls.
  - For T-24 step 6 and exploring 1, I made the frame's own GET of the HQ wait 4–5 s, as a slow connection.
  - I read `PatientHQ.tsx` to find which request step 6's button waits on.
- **Put back afterwards (checked after a reload):**
  - the T-24 procedure is retired;
  - Trust A's PROMs and all three instruments are off, and both hospitals follow the trust.

## Results

| Case | Result | Note |
| --- | --- | --- |
| **T-24** Straight from the HQ's last section into a baseline | **Pass** | 1: sent. 2: both sections and the Oxford Hip Score **Please check**. 3: after "Your hip" changed to Severe, "Everything is still correct" on "Your health" opened the Oxford Hip Score on its card; Check each answer: **Severe**, no message. Its card's request was sent with `shown`, 204. 4: "**Oxford Hip Score is sent too.**"; the card says Completed by the patient (Score Incomplete: Q2–12 not answered), one General notes line. 5 (Cara, Fill in for the patient): the same, Severe with the marker, no message; Cara's Send also named it. 6: with the HQ's reload held 5 s, the Oxford button showed a spinner and **Review / Start on the other sections were greyed and ignored my clicks**; it opened once the load finished. GIFs: `S57-T24.gif`, `S57-T24-step6-loading.gif` |
| T-04 New hip episode at A1 | Pass | "Before the operation, asked with the HQ as its last sections."; EQ-5D-5L and Oxford Hip Score, Not started, each with Fill in for the patient; "Baseline: not yet completed (EQ-5D-5L, Oxford Hip Score)."; both 180-day lines, word for word; no "Not used at …" line. |
| T-09 Pre-fill from the HQ | Pass | Start on the Oxford Hip Score opened "Your earlier answers" ("We've filled in 1 answer…"); Check each answer: Moderate with "From your answers on 4 Dec 2026", the other 11 empty; "Oxford Hip Score is sent too."; Cara: **Score 45 out of 48** (1 + 11 × 4). |
| T-13 Changing the procedure | Pass | 1: hip → knee: EQ-5D-5L and Oxford Knee Score, after-discharge line names the knee lines. 3: Oxford Hip Score **Started** kept, with EQ-5D-5L and Oxford Knee Score. 4: the patient's HQ lists all three, Oxford Hip In progress, Mild still there. 5: no procedure: only Oxford Hip Score (Started), no plan lines. (The card lists the started form first, then the plan's; the plan text lists EQ-5D-5L first. Not a problem.) |
| T-15 Fill in for the patient | Pass | Blue banner ("You're filling in … EQ-5D-5L for them"); "Completed 4 Dec 2026 on the patient's behalf by Cara Clinician"; Profile 32432, Index 0.613 (UK EQ-5D-5L value set (2026)), Health today 70 out of 100; General note by Cara. Cara's HQ form and the patient's HQ both list only the Oxford Hip Score. |
| T-19 An untouched pre-fill isn't said to be sent | Pass | 1: Please check / Optional after a reload. 2: no "sent too". 3: after Everything is still correct, "Oxford Hip Score is sent too." only. 4 (second patient, sent): home "2 more short questionnaires", EQ-5D-5L **Start**, Oxford Hip Score **Start**; Cara's card: both Not started. |
| T-22 An untouched pre-fill follows the HQ | Pass | 1: Please check. 2: Severe without a reload. 3: still Severe after Mild, card not shown again. 4: card, then Severe. |
| T-23 A card left open while the HQ changes elsewhere | Pass | 1: "Your answers weren't saved" / "The answers in this section have changed since you opened it. Reload to see the latest."; Reload → card → Severe. 2: same message; after Reload, Severe (the card is already answered by B, so it opens on the questions). 3 (B = Cara's Fill in for the patient): same message. 4: no message on either page, Moderate on both. |
| R-1 No PROMs (Knee arthroscopy) | Pass | No PROMs card; the HQ has no "A few more questions"; sent; home shows only Information and Files. |
| R-3 Pre-fill from an earlier HQ | Pass | R01's second Demo pre-op HQ: both sets **Please check**; "About you" opens on "We've filled in 3 answers…". Also seen in T-24 steps 2 and 5. |

No failures, so no "Failures in detail" section.

## Found while exploring

1. **The card's spinner shows on the wrong button (Cosmetic).**
   - **What happens:** on a "Your earlier answers" card, pressing **Everything is still correct** puts the spinner on **Check each answer**, not on the button pressed (the pressed one greys out). The card's code gives `loading` to Check each answer for either choice.
   - **Why it shows more now:** it was there before S57. But since verification 2, "Everything is still correct" on the HQ's last section waits for the HQ to reload before moving into an untouched baseline. On a slow connection the wrong button spins for as long as that takes.
   - **Seen with:** patient `MT S57 T24a`, third episode, phone size, the HQ's GET held 5 s.
   - **Pressed twice:** one POST, and nothing else happened.
2. **All sections works during that wait, then the baseline opens anyway (a question rather than a bug).**
   - **Steps:** in the same set-up as 1, press **All sections** while the reload is held. The list shows, with the Oxford Hip Score's button spinning and the other sections greyed. When the load finishes, the Oxford Hip Score opens on its card.
   - **Why it matters:** the patient went back to the list, then is taken into the baseline anyway. Nothing is lost, and its card still asks them to choose.
   - **Question:** is this wanted, or should All sections cancel the move (or be disabled while it loads)?
3. **Two messages for one negative number (Cosmetic, probably S56's survey).**
   - **What happens:** in EQ-5D-5L's **Your health today**, typing **-5** and leaving the box shows two messages at once: "Please write a whole number from 0 to 100." and "Please write a number from 0 to 100." 150 (T-05) and 55.5 each show only one.
   - **Seen with:** patient `MT S57 T19b`, EQ-5D-5L on its own form, phone size.
4. **Another patient's PROMs address** (T19b's, opened as T24a): "Episode not found." with Your questionnaires. Right.
5. **Back from an open section** goes to the page before the HQ, not to the sections list. This is how the HQ's own sections already behave (opening one doesn't add a history entry). Not new; noted only.

## Console and network errors not tied to a case

- **Console:** none in either tab while they were watched (both from late in the test; Chrome's log starts when first read).
- **Network (staff tab):** one 400, `POST …/episodes`. It was my script pressing Create on New episode with no procedure and no HQ chosen. The page said "Choose a published HQ." Expected.
- **Network (patient frames):** only the expected 409s of T-23 (from the frames' own request log). No 5xx anywhere.

## GIFs

In `~/Downloads`:
- `S57-T24.gif`: T-24 steps 2–4 (the main happy path), patient at phone size.
- `S57-T24-step6-loading.gif`: T-24 step 6 (spinner; the other sections greyed during the load).
