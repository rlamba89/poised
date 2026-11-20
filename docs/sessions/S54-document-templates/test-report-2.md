# S54 test report 2: document templates (retest after verification 1)

**9 passed, 0 failed, 0 blocked**: the three new cases (T-21, T-22, T-23), the five retest cases (T-02, T-05, T-11, T-12, R-06), plus T-04 as an extra happy path. One finding from exploring needs a decision (see Found while exploring, 1).

- **Code:** `cdbcbaa` plus S54's uncommitted work (43 changed or new files in `git status`, as the builder left them).
- **Run:** 19 Nov 2026, 16:40–16:53 IST.
- **App:** http://localhost:3000. `make dev` was restarted at 16:40:35, after the last code change (16:37), so the Go fixes were running. `/api/health` was ok.
- **Browser:** Chrome (Claude in Chrome), 1512×805.
- **Concurrent activity:** e2e journeys had run at 16:37–16:40 (episodes "Sam J5e 1911 1640…" and retired "Anaesthetist summary 1911 1636…" templates). They didn't affect these cases.

## Setup notes

- **The test episode** is the one from report 1, "Sam MT S54 1546", Hospital A1 (`…/episodes/a98533af-d8a5-4edf-b5e5-264b36edec96`), Ready for review. At the start, About you was validated and Your health had a clinician row (left by verification 1) but wasn't validated.
- Trust A had no active template of its own (all retired), so Cara was offered Preopsis's three.
- **New episode (T-05, T-22):** "Pat MT S54 Unsent 1645", Hospital A1, Demo pre-op HQ, no procedure.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-21 | Pass | I changed Your health's snoring from Yes to No; it autosaved ("Saved", clinician row revision 3, `validated_at` empty in the DB), with no Validate. Full POA: Your health is headed "The patient's answers (not validated yet)", and Corrections lists **only** About you's smoking row. After Validate and a reload, Corrections also lists "Your health · Do you snore loudly? · Yes · No", and the set is headed "Validated answers" with "Validated by Cara Clinician on 19/11/2026, 16:42". Left validated. |
| T-22 | Pass | On Pat's new episode I used Fill in for the patient, finished About you, answered diabetes Yes in Your health, and didn't send. Full POA: Suggested ASA reads "Not yet: the patient hasn't sent their answers", Your health is headed "The patient's answers so far (not sent yet)" (by-line "Patient (entered by Cara Clinician), not sent yet"), and Corrections says "No answers were changed by a clinician.". After sending (the episode auto-triaged to Ready for admission) and a reload: Suggested ASA reads "None: no answer gives an ASA grade", and the set is headed "The patient's answers (not validated yet)" as in T-02. |
| T-23 | Pass | As Cara, I opened the test episode's address with retired "MT GP letter 1600" (`642e7ac3…`). It shows "This template isn't available here" and Back to the episode. The network panel shows only `/api/config`, `/api/me` and `…/document-templates`: no episode or `/hq` request. The DB has no audit row for the episode between 16:43:19 and 16:47:12. The open was about 16:46:50, and the 16:47:12 rows are from pressing Back to the episode afterwards. Ada's Audit page showed those 16:47 rows (see note 1). |
| T-02 | Pass | All ten blocks appear in order. Patient details, Status and ASA, Observations (170.0 cm, 82.0 kg, 128/82 mmHg, Hospital BMI 28.4), STOP-Bang 3 (Intermediate risk), General notes, Question Set summary (both sets validated, each with its orange box), Corrections (2 rows), Tasks, Files list and Sign-off all match the POA Summary. The only links on the page are the breadcrumb's (checked in the DOM). |
| T-05 | Pass | Pat's untouched episode: every block is there with its exact line ("No observations recorded.", "No assessments added.", "No answers produce anything for the summary yet.", "No answers were changed by a clinician.", "No tasks.", "No files."). General notes shows "Episode created" and "Invite sent by email.". The Suggested ASA now reads "Not yet: the patient hasn't sent their answers" here too. |
| T-11 | Pass | Ada's **Offer again** on MT GP letter 1600 moved it to the top as active (Edit, Copy, Retire), and Cara's Documents then listed only it. **Retire** shows it struck through with a Retired badge and View / Copy / Offer again. Cara's Documents then lists Preopsis's three again. (I ran Offer again first, because it was already retired from report 1. It's left retired.) |
| T-12 | Pass | Cara opened the MT GP letter 1600 document. In a second tab, Ada retired it, then I signed back in as Cara (the sign-in cookie is shared between tabs). Reloading Cara's tab shows "This template isn't available here…" with Back to the episode. No error page, and no audit row for the reload. |
| R-06 | Pass | Opening Full POA wrote episode, answers, observations, assessments, files and tasks rows (no Information row). Opening the GP letter-shaped template wrote only episode, answers and observations. There are no audit rows with "template" in the route or action for my Offer again or Retire. |
| T-04 (extra) | Pass | From the POA Summary, Documents → GP letter shows the header, Patient details (name, NHS number, date of birth, consultant, procedure, planned date), Question Set summary, Observations and Sign-off. Browser Back returns to the POA Summary. |

### Note 1 (T-23's Audit step)

On the Audit page, rows are shown to the minute only. Pressing Back to the episode straight after step 2 writes "Opened an episode…" rows in the same minute as step 2, so the page alone can't show the difference. I confirmed with the seconds in `audit_log`. Suggest the plan say "don't press Back to the episode before checking Audit", or wait a minute.

## Failures

None.

## Found while exploring

1. **Minor, needs a decision: for a set saved but not validated, the document and the POA Summary now disagree on clinical content.** Steps (Cara, test episode):
   1. Your health was validated. I changed diabetes from Yes to No and let it autosave. Saving removes the "Validated" badge (clinician row revision 5, `validated_at` empty).
   2. **Full POA document:** Your health shows "The patient's answers (not validated yet)", Health Summary "**Diabetic**", and Corrections has no Your health row. That is what T-21 asks for.
   3. **POA Summary, Validated summary tab:** Your health shows the orange "Changed by the clinician on Health" box ("Do you have diabetes? Patient answered “Yes”, now “No”"; "Do you snore loudly? … now “No”"), and **no** "Diabetic". Nothing marks it as unvalidated.
   - So one page says the patient is diabetic and the other says a clinician changed that to No.
   - Why, as far as I can see (I didn't change anything): `PoaSummary.tsx`'s `validated` is the **tab** ("Validated summary"), not the set's validation. The POA Summary shows any started clinician copy's changes. Verification 1's finding 1 assumed the POA Summary shows them only for validated sets.
   - The fix made the document stricter than the POA Summary. Either may be intended; it's the builder's or Rahul's call which one is right.
   - Screenshot: `~/Downloads/S54-retest-poa-summary-draft.jpg`.
   - I put the answer back to Yes and validated again, so the test episode is consistent again.
2. **Fine:** an unknown template id (`11111111-…`) and a malformed one (`not-a-uuid`) on the test episode both show "This template isn't available here". Neither sends an episode or HQ request.
3. Report 1's exploring items (Enter on New template, unsaved changes lost on leaving, the Documents list not closing on Escape, a double-click on Retire, the preview's sample styling) weren't in this round's changes, so I didn't retest them.

## Console and network errors

- No console errors or warnings on the document, POA Summary or episode pages.
- No unexpected 4xx or 5xx. As in report 1, every read is sent twice (React StrictMode in dev).

## Data left behind

- **Test episode:** Your health has been validated again (16:51) with snoring Yes → No as a correction. That adds a second row to Corrections, compared with report 1.
- **Pat MT S54 Unsent 1645:** a new A1 episode, HQ sent on the patient's behalf, auto-triaged to Ready for admission.
- **Templates:** MT GP letter 1600 was offered again and then retired, so Trust A has no active template of its own, as found.

## GIFs and screenshots

- `~/Downloads/S54-retest-T-21.gif`: T-21 (the unvalidated change, Full POA without it in Corrections, Validate, Corrections with it).
- `~/Downloads/S54-retest-poa-summary-draft.jpg`: the POA Summary showing the unvalidated draft (Found while exploring, 1).
