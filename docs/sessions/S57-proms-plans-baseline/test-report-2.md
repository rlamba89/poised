# S57 test report 2 (retest)

**Summary: 11 passed, 0 failed, 0 blocked** (T-02, T-13 and T-15 re-run; a main happy path covering T-04 to T-06; R-1 to R-5).

- **Environment:** `15ac734` with S57's work uncommitted (`git status` not clean: 72 changed or new files, the session's build plus the fixes after report 1).
- **When:** Sat 28 Nov 2026, 22:13–22:32 IST.
- **URL:** http://localhost:3000 (Rahul's `make dev`), Chrome through Claude in Chrome.
- **Phone size:** Chrome wouldn't make the window narrower, so the patient pages ran at desktop width. The 390-wide layout was checked by loading the patient's home in a 390 × 844 iframe on the same origin: nothing scrolls sideways (`scrollWidth` 388 = `clientWidth`).
- **Test data:**
  - Episodes `MT S57 R13a`, `R13b`, `R15` and `RR2 Tester`, all made through New episode, with emails `s57.<case>@example.org`.
  - A second Knee arthroscopy episode for the `R15` patient.
  - The patients answered on the real screens. For long questionnaires I scrolled each option into view with a page script, then clicked it with the mouse.
- **Put back afterwards:**
  - Trust A's PROMs, EQ-5D-5L and Oxford Knee Score are off, and Hospital A1's Oxford Hip Score follows the trust again (all hospitals follow the trust).
  - Knee arthroscopy has no plan and no information, with "With the HQ".
  - Total hip and Total knee replacement weren't changed.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 steps 4–5 (setup for T-02) | Pass | Knee arthroscopy saved with EQ-5D-5L before the operation, Oxford Knee 42 days / 14 window, Separately. The stored plan matches. |
| **T-02 A plan Go refuses** (F1) | **Pass** | Line 3 gave "PROMs plan, line 3: the same as line 1.". After Tab, **800 stays 800**, and Save shows "PROMs plan, line 2: the days after discharge must be from 1 to 730.". **A window of 0 stays 0**, and Save shows "…line 2: the window must be from 1 to 90 days.". After each refusal the stored plan was still 42/14. Removing both lines saved "No PROMs yet.". |
| **T-13 Changing an episode's procedure** (F2) | **Pass** | **Step 1:** right after Save, without a reload, the card lists EQ-5D-5L and the Oxford Knee Score, and the after-discharge line names the knee lines. Its new Fill in for the patient opens the Oxford Knee Score. **Step 3:** at once, the card lists Oxford Hip Score (Started), EQ-5D-5L and Oxford Knee Score. **Step 4:** the patient's HQ lists all three, with Oxford Hip In progress and its answer kept. **Step 5:** with procedure none, the card at once keeps only the Oxford Hip Score (Started) and shows no plan lines. |
| **T-15 Fill in for the patient** | **Pass** | The banner says "You're filling in MT S57 R15 Tester's **EQ-5D-5L** for them." A Oxford Knee Score form says the same with its own name. The form shows "0 of 1 section complete", then "1 of 1 section complete". The card says "Completed 28 Nov 2026 on the patient's behalf by Cara Clinician", with Profile 32432, Index 0.613 and Health today 70. The General notes line is by Cara. The HQ's Fill in (its banner still says "health questionnaire", correctly) and the patient's HQ list only the Oxford Hip Score. The patient's HQ says "0 of 2 sections complete" (plural). |
| Happy path (T-04 to T-06) | Pass | The R15 patient completed the HQ's two sets; Send was enabled while the Oxford Hip Score was Optional. They finished it (first answer to all but the last). The dialog said "Oxford Hip Score is sent too.". The home showed EQ-5D-5L and Oxford Hip Score both Sent. Cara's card showed **Score 47 out of 48** "by the patient". General notes had the line, and the episode was auto-triaged to Ready for admission by "Low risk". GIF: `S57-happy-path-retest.gif`. |
| R-1 No PROMs (Knee arthroscopy) | Pass | No PROMs card. The patient's HQ has no "A few more questions" and sent as before. |
| R-2 Information with a PROMs plan | Pass | A leaflet and an EQ-5D-5L line saved together. The table showed "1 leaflet", "1 line". A new episode had both. Both were then removed again. |
| R-3 Pre-fill from an earlier HQ | Pass | The R15 patient's second HQ opened About you on "We've filled in 3 answers…" and Your health on "…5 answers…". |
| R-4 Files on the home | Pass | Information and Files show below "Questions about how you are" on the episode's card. |
| R-5 The PROMs page | Pass | The opt-ins table shows A1 Yes and A2 No for the Oxford Hip Score. The Oxford Hip Score Preview opens with "Score: Incomplete". No console errors. |
| T-13 setup check (stale card before the save) | Pass | Note only: a staff page loaded before the patient started still shows Not started until the next save or reload. This is expected; the card isn't live. |

## Failures in detail

None.

## Found while exploring

1. **A decimal in the plan's number boxes:** typing `1.5` in "Open for (days)" shows **15** in the box. The "." keystroke is ignored, and 15 is saved. The box shows exactly what is saved, so this isn't silent, but an author who meant 1 or 2 days could miss it. (Cosmetic; same for "Days after discharge".)
2. **Double-clicking Save on Edit procedure and dates** (RR2, Knee arthroscopy → Total hip replacement):
   - Only one change is made, with one General notes line "Procedure set to Total hip replacement".
   - The card shows EQ-5D-5L and Oxford Hip Score once each.
   - The procedure's copied leaflet is swapped out ("None.").
   - After a reload, it's all the same.
3. **Weight and the pregnancy question aren't pre-filled** on the returning patient's second HQ ("What do you weigh now?", "Is there any chance you could be pregnant?"). This looks deliberate (they ask about now) and matches report 1's "3 answers". Not S57's.

## Console and network errors not tied to a case

None. Neither tab logged a console error or warning after tracking started. No unexpected failed requests were seen.

## GIFs

In `~/Downloads`:
- `S57-T02-retest.gif`: 800 and 0 kept as typed, Go's messages on Save, both lines removed.
- `S57-T13-retest.gif`: step 1, the card follows the new procedure at once, and the Oxford Knee Fill in opens.
- `S57-T13b-retest.gif`: steps 3 and 5, the started Oxford Hip kept, then procedure none.
- `S57-T15-retest.gif`: the Fill in banner naming EQ-5D-5L, "0 of 1 section complete", the card and General notes.
- `S57-happy-path-retest.gif`: the patient finishes the Oxford Hip inside the HQ, then one Send and the home's Sent.
