# S57 test report 1

**Summary: 21 passed, 2 failed, 0 blocked** (18 cases + 5 regression).

- **Environment:** `15ac734` with S57's work uncommitted (`git status` not clean: about 70 changed or new files, the session's build). Migration 00047 applied (goose version 47). Evaluate service `clinical@15ac7343f5f0-dirty`.
- **When:** Sat 28 Nov 2026, 21:12–21:45 IST.
- **URL:** http://localhost:3000 (Rahul's `make dev`), Chrome through Claude in Chrome.
- **Phone size:** Chrome won't make the window narrower than 500 px, so the patient flows ran at 500 × 703. The 390-wide layout was checked by loading the same pages in a 390 × 844 iframe on the same origin: the home card with "2 more short questionnaires", a PROMs form on its own, the HQ's "A few more questions" and a PROMs section. None scroll sideways (`scrollWidth` 388 = `clientWidth`).
- **Test data:** episodes `MT S57 T04` to `MT S57 T17`, `R1`, `R2`, with emails `s57.<case>.*@example.org`; questionnaire **"S57 hip HQ 2112"**. T-04 was made through New episode. To save time, the later episodes were made by sending the request that New episode sends (`POST …/episodes`) from the browser, signed in as the case's user. The patient answered through the real screens; I sometimes clicked the SurveyJS options from the page's script instead of with the mouse.
- **Put back afterwards:** Trust A's PROMs, EQ-5D-5L and Oxford Knee Score are off, with every hospital following the trust. Total knee replacement is back to "With the HQ". Knee arthroscopy has no plan or information again. Total hip replacement has its four lines again, but the Oxford Hip Score's baseline line is now **last**, not second (T-14 re-added it).

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 The seeded plan, editing a plan | Pass | Shows 4 lines and "Not at Hospital A2…" on the hip lines; the Knee arthroscopy plan saved, reloaded and showed as saved. |
| T-02 A plan Go refuses | **Fail** | Line 3 "the same as line 1" worked. But **800 days was silently saved as 730, and window 0 as 1**; the plan's two messages never appear. See F1. |
| T-03 Who can set a plan | Pass | Cara and Sue have no Procedures link and get the plan's message by URL. Bea sees only Trust B's two procedures; Trust A's procedures API is 404 for her. |
| T-04 New hip episode at A1 | Pass | The card's words, both lines, Baseline and After discharge are as written; no "Not used". |
| T-05 Baseline inside the HQ (phone) | Pass | Optional badges; "2 of 2 sections complete" counts the HQ only; Send enabled; 150 shows the message, stays In progress and keeps 150; 70 completes; "EQ-5D-5L and Oxford Hip Score are sent too."; home shows both Sent. GIF: S57-T05.gif |
| T-06 Scores on the episode | Pass | Profile 32432, Index 0.613 (UK EQ-5D-5L value set (2026)), Health today 70 out of 100; Oxford Hip 47 out of 48; both General notes lines. Auto-triaged to Ready for admission by the HQ's "Low risk" rule. |
| T-07 Skipping the baseline | Pass | No "sent too"; "2 more short questionnaires", Start then Continue (kept after reload); answers kept; on its own the Send dialog says only "Once sent, you can't change your answers here."; the thank-you makes no promise; "One more short questionnaire"; Cara sees 11111 / 1.000 / 80. |
| T-08 Half-answered Oxford sent with the HQ | Pass | "Oxford Hip Score is sent too."; "Score: Incomplete", "Not answered: Question 6, … Question 12"; EQ-5D-5L Not started. |
| T-09 Pre-fill from the HQ | Pass | "Your earlier answers" ("We've filled in 1 answer…"); Moderate shown with "From your answers on 28 Nov 2026"; other questions empty; score 45 out of 48 (Moderate = 1). |
| T-10 Separately, once the HQ is sent | Pass | The card says "asked once the HQ is sent."; the HQ has no "A few more questions"; the home shows no PROMs before Send and "2 more short questionnaires" after it; Oxford Knee 48 out of 48 on its own; EQ-5D-5L Not started. |
| T-11 A2 not opted in to the Oxford Hip | Pass | Only EQ-5D-5L, plus "Not used at Hospital A2, which hasn't opted in: Oxford Hip Score, before the operation; Oxford Hip Score, 180 days after discharge (open for 28 days)."; the patient's HQ lists only EQ-5D-5L. |
| T-12 A hospital's choice wins | Pass | With A2's Oxford Hip On, a new A2 episode has both and no "Not used" line; the T-11 episode is unchanged; A2 set back to Follow trust. |
| T-13 Changing an episode's procedure | **Fail** | The data is right. But after **Save the PROMs card still shows the old procedure's questionnaires until the page is reloaded**, and its stale "Fill in for the patient" opens "Questionnaire not found." Steps 2–5 (a started Oxford Hip is kept, the patient sees all three with the answer, procedure none keeps only the started one) pass after a reload. See F2. GIF: S57-T13.gif |
| T-14 A later plan change leaves episodes alone | Pass | T-04 and T-07 still have the Oxford Hip Score; a new hip episode has only EQ-5D-5L; the line is back. |
| T-15 Fill in for the patient | Pass | Banner shows; "Completed 28 Nov 2026 on the patient's behalf by Cara Clinician" with the score; General notes line by Cara; the HQ's Fill in and the patient's HQ list only the Oxford Hip Score. |
| T-16 Other hospitals and trusts | Pass | Val, by A2's path: "Episode not found."; by A1's path: "You don't have access to this hospital". Bea: "Episode not found.". PROMs API 404 for both. Another patient: "Episode not found." with "Your questionnaires". |
| T-17 Switched off, or opted out since | Pass | "This questionnaire isn't used at this hospital any more." for the patient and for Cara's Fill in; the home no longer lists it; switched back on, it opens with its answer. A1's PROMs Off: no card (the route is 403); the episode made while Off keeps no forms after A1 follows the trust again. |
| T-18 Reload, deep links and Back | Pass | Answers kept after reload; Back goes to the home and Forward to the form; Cara's Fill in address opens after sign-out and sign-in. |
| R-1 No PROMs (Knee arthroscopy) | Pass | No card; the HQ has no "A few more questions"; it sends as before. |
| R-2 Information with a PROMs plan | Pass | Both saved; a new episode got the leaflet and EQ-5D-5L. |
| R-3 Pre-fill from an earlier HQ | Pass | The T-07 patient's second HQ opens About you on "Your earlier answers" ("We've filled in 3 answers…"). |
| R-4 Files on the home | Pass | Information and Files show below the PROMs on the episode's card. |
| R-5 The PROMs page | Pass | The page lists the three instruments with opt-ins; the EQ-5D-5L Preview works; no console errors. |

## Failures in detail

### F1 (Minor): out-of-range days and window are changed silently, not refused (T-02 steps 2–3)

- **User:** Alex Author. **URL:** `/o/…fa/h/…0a/procedures` → Edit **Knee arthroscopy**.
- **Steps:**
  1. Give line 2 "Oxford Knee Score, After discharge".
  2. Type **800** in "Days after discharge" and click Save changes, or Tab out first.
  3. Then type **0** in "Open for (days)" and save.
- **Expected:** "PROMs plan, line 2: the days after discharge must be from 1 to 730.", then "…the window must be from 1 to 90 days.", with nothing saved.
- **Actual:**
  - When the box loses focus, 800 turns into **730** (and 0 into **1**).
  - Then "Knee arthroscopy is saved." shows.
  - The stored plan is `{"days":730,"window":14}`, then `{"days":42,"window":1}` (read with `GET /api/o/{oid}/procedures`).
  - The author is never told their number was changed.
- **Go is right:** a PATCH sent by hand with 800 or 0 returns 400 with exactly the plan's messages. Only the form's number box (it clamps to its min and max) keeps those messages from appearing.
- An **empty** days box does show Go's message ("…must be from 1 to 730."), so only out-of-range numbers are affected.
- No console or network errors.
- **GIF:** `~/Downloads/S57-T02.gif`.

### F2 (Minor): after changing the episode's procedure, the PROMs card is stale until reload (T-13 step 1)

- **User:** Cara Clinician. **URL:** a new A1 hip episode's page, e.g. `/o/…fa/h/…0a/episodes/9ea430de-2b7e-4102-9613-d0794cd5aa74`.
- **Steps:**
  1. Open **Edit procedure and dates**.
  2. Choose **Total knee replacement** and **Save**.
- **Expected:** the PROMs card lists EQ-5D-5L and the Oxford Knee Score, and the after-discharge line names the knee lines.
- **Actual:**
  - The details panel says "Total knee replacement", but the PROMs card still lists **EQ-5D-5L and Oxford Hip Score**, with "After discharge: … Oxford Hip Score …".
  - Its **Fill in for the patient** on the Oxford Hip Score (a form Go has already deleted) opens a page that says only **"Questionnaire not found."**
  - After a reload the card is right.
- The PROMs request isn't made again after the save (the server's answer is correct).
- Seen twice (T13a and T13c). No console errors.
- **GIF:** `~/Downloads/S57-T13.gif`.

## Found while exploring

1. **Double-clicking Send on a PROMs form sent on its own** (T-07 patient, Oxford Hip Score):
   - I fired the dialog's "Send my answers" twice in quick succession. The thank-you then shows **"These answers have already been sent."** above "Thank you, MT S57 T07".
   - Nothing is duplicated: one General notes line, score 36.
   - The second request is refused, but the patient sees a confusing line. (Cosmetic; I didn't check whether the HQ's own Send behaves the same.)
2. **The Fill in for the patient banner says "health questionnaire"** on a PROMs form: "You're filling in MT S57 T15 Tester's health questionnaire for them." The page title is EQ-5D-5L. (Cosmetic.)
3. **"0 of 1 sections complete"** on a PROMs form opened on its own: "sections" should be singular. (Cosmetic; same wording as the HQ's list.)
4. **With an instrument switched off,** the staff card still offers **Fill in for the patient** on it (T-17). The button leads to the "isn't used … any more" message, so this works as the plan says, but the card could say so up front. (Observation.)
5. **The "Not used at Hospital A1, which hasn't opted in: …" line** also shows on an episode made while A1's **PROMs** feature was Off (T-17). There it lists all four lines, including EQ-5D-5L, which A1 *had* opted in to. "Hasn't opted in" reads slightly wrong when the cause was PROMs being off. (Observation.)
6. **Stale message (T-02):** "PROMs plan, line 3: the same as line 1." stays on the form after line 3 is removed, until the next Save. (Cosmetic.)
7. **These held up:**
   - A trust check-in in the plan editor offers only "After discharge".
   - A patient asking for another patient's PROMs form under their own episode gets 404 "Questionnaire not found.".
   - The patient's own sent PROMs form, opened by its URL, shows the thank-you card.

## Console and network errors not tied to a case

None. Neither tab logged a console error or warning. The only 4xx responses were the ones the cases expected (404s and 403s for other hospitals, trusts and patients, and with PROMs off), plus one 400 from a PATCH I wrote by hand with a malformed body while exploring. That 400 was my mistake, not the app's.

## GIFs

In `~/Downloads`:
- `S57-T02.gif`: F1, 800 → 730 and 0 saved.
- `S57-T05.gif`: the main happy path. Patient at phone width, 150 refused, both PROMs, one Send, home shows Sent.
- `S57-T13.gif`: F2, the stale PROMs card after a procedure change, then "Questionnaire not found."
