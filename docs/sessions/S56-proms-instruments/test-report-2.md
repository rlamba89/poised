# S56 test report 2 (retest)

**11 passed, 0 failed, 0 blocked.** That's the 4 cases the plan named (T-04, T-09, T-16, T-17), regression R-1, and the happy paths T-03 and T-05. I also re-checked 4 cases from report 1 along the way: T-01 and T-02 setup, T-08's listing and T-15's direct preview URLs.

- **Environment:** `7ddc513` with S56's work uncommitted (the working tree isn't clean, as expected before verification). Tested on 28 Nov 2026, 17:48–18:00 IST, at http://localhost:3000 (API :8080 up), in Chrome through Claude in Chrome at desktop size.
- **Restart:** `make dev` was restarted at 17:48:02, after the fix files were changed at 17:18. I checked the process start time, so the Go API had the new EQ-5D-5L wording.
- **Start and end state:** Trust A's settings were checked in the database before and after. Both times the trust row was `{"feature.proms": false, "instrument.oxfordKnee": false}` and Hospital A2 was `{}`. Hospital A1 held only its contact phone and email. During testing I opted A1 in to PROMs, EQ-5D-5L and Oxford Hip, and added licence notes. Afterwards I put all of it back through the console.
- **Test data left behind** (all made up):
  - `MT S56 1810 Clinician retest`: a check-in, v1 published. It has one patient Yes/No question and one Calculation with no formula.
  - `MT S56 1820 Regression HQ retest`: an HQ, v1 published, with 2 default rules.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-04 Leave an answer out | Pass | **F-2 fixed.** Steps 1–2 as expected. 101: "The value should not be greater than 100" and "Health today: Incomplete". 72.5: "Please write a whole number from 0 to 100." and Incomplete. 60: no error, "Health today 60 out of 100". Report 1's exact repro (50, then 101) now shows the error and Incomplete, never the old 50. |
| T-09 A check-in refuses clinician-only content | Pass | **F-1 fixed.** Both times the window opened with "1 problem to fix first" and the exact planned message, with **Publish disabled** and no publish request sent. Set back to Patient and given a Calculation (marked Clinical), it showed no problem and published (204). |
| T-16 Licence note edge input | Pass | Holder only → "No end date". Spaces were trimmed and the emoji kept. Date only → "Holder not noted, Until 31 December 2027". **Enter saves** in both the holder and the date box. Both empty + Save → "EQ-5D-5L licence for Trust A cleared." On Hospital A2 → "EQ-5D-5L licence at Hospital A2 follows the trust." Clear on the trust cell → "…cleared." `maxlength=200`. |
| T-17 The PROMs page's tables line up | Pass | Hospital, Opted in and Licence note start at 33, 515 and 997 px in all three instrument tables. One table had a two-line licence note (a long A1 Oxford Hip holder) and the others had short ones or "No licence noted". |
| R-1 New Questionnaire | Pass | The editor has a Rules button and no check-in badge. It published with a **Clinical** question in it (so the check-in rule doesn't reach HQs); the window showed the auto-triage line. The database holds 2 default rules. The check-in's rules are NULL. |
| T-03 EQ-5D-5L examples (happy path) | Pass | 21111 → 0.968, 32432 → 0.613, 55555 → −0.567, 11111 → 1.000, 21345 → 0.120. |
| T-05 Oxford Hip (happy path) | Pass | 12 questions. First options → 48, last → 0, the 1,2,3,4,5,… pattern → 27. Without Q7 → "Score: Incomplete", "Not answered: Question 7". |
| T-01/T-02 setup (re-run) | Pass | Opt-ins at A1 saved with their green lines. The PROMs page showed A1 Yes and A2 No, and the licence notes as set. |
| T-08 listing (re-run) | Pass | The new check-in is listed under The trust's check-ins: Every hospital, 1, Published. |
| T-15 deep link (re-run) | Pass | Typing the `…/proms/eq5d5l` and `…/proms/oxfordhip` URLs opened them directly. |

## Failures in detail

None.

## Found while exploring

1. **Report 1's draft check-in now shows its problem.** In `MT S56 1535 Clinician test`, still a Clinician set from report 1, Publish now opens already listing "This Question Set is for clinicians…", with Publish disabled. Escape closes the window.
2. **60 → 101, then changing another heading** (Pain 1 → 2): the result recalculates (Profile 21121, Index 0.912) and Health today stays **Incomplete**. Report 1's stale-value path is gone.
3. **0 and 100** are accepted with no error ("0 out of 100", "100 out of 100").
4. **"1e2" in Your health today becomes 12.** The box drops the "e" as you type, just as it dropped the minus sign in report 1. The box and the result agree (12), so no wrong number appears. But a patient who types something odd gets a different number with no message. (Cosmetic or Minor; S57 is when patients see this box.)
5. **A check-in publishes with a Calculation that has no formula** ("No formula yet. Choose one in Settings."). That's allowed by the plan ("a Calculation alone is never refused"). Mentioned only in case an empty Calculation should be a publish problem; I didn't check whether an HQ allows the same.
6. **The console's Licence notes columns stayed put** as notes were added, made long and cleared. Report 1's exploring note 4 about shifting widths no longer shows.

## Console and network errors not tied to a case

None. The console had no errors or warnings. Every API response was 2xx: the T-09 refusals now come from the browser's own check, so no 422 was sent.

## GIFs

In `~/Downloads/`:
- `S56-T04-retest.gif`: the happy path through T-04, with 50, 101, Start again, 101, 72.5, 60, then 101 with another answer changed, then 0, 100 and 1e2.
- `S56-T09-retest.gif`: T-09: Clinical question refused, Clinician set refused, then a patient set with a Calculation published.
