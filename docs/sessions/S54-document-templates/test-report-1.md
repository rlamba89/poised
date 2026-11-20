# S54 test report 1: document templates

**20 passed, 0 failed, 0 blocked** (20 test cases), plus **6 of 6 regression cases passed**.

- **Code:** `cdbcbaa` plus S54's uncommitted work (41 changed or new files in `git status`, as the builder left them).
- **Run:** 19 Nov 2026, 15:44–16:16 IST.
- **App:** http://localhost:3000 (`make dev`, already running; `/api/health` ok).
- **Browser:** Chrome (Claude in Chrome). The window couldn't be resized (it stayed 1456×717), so R-05's phone size was done in a 390×844 same-origin iframe.

## Setup notes

- Before starting, Trust A's own templates were all **Retired** (three left by earlier runs), so nothing had to be retired.
- **The test episode** is "Sam MT S54 1546", Hospital A1: `/o/…fa/h/…0a/episodes/a98533af-d8a5-4edf-b5e5-264b36edec96`.
- **Setup differed from the plan in one step.** Sending the HQ on the patient's behalf **auto-triaged** the episode straight to Ready for admission (the Demo HQ's "Low risk" rule), so the HQ review was complete and step 4 (Validate one set) wasn't possible.
  - I signed in as **Sue Super** and used **Re-open HQ review** (reason "MT S54 setup: validate one set"). Then, as Cara, I changed About you's smoking answer (Yes → never smoked) and validated it. Your health was left not validated.
  - So the test episode's status is **Ready for review**, and its General notes include the re-open line.
  - The setup should say this (or use an HQ answer that stops auto-triage).
- **Second episode (T-05):** "Pat MT S54 Empty 1600", Hospital A1.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 | Pass | Documents opens a list under the button: Anaesthetist summary, Full POA, GP letter. Pressing it again closes the list. |
| T-02 | Pass (note 1) | All 10 blocks appear in the right order, each matching the POA Summary. Observations show 170.0 cm, 82.0 kg and 128/82 mmHg, each "(measured …)", with Hospital BMI 28.4. STOP-Bang shows 3 (Intermediate risk). The Corrections row, task line, file line and sign-off lines are all correct. There are no links or buttons in the document body (checked in the DOM). |
| T-03 | Pass | Reload and a deep link in a new tab show the same document. Back returns to the episode page, or to the POA Summary when the document was opened from there. |
| T-04 | Pass | GP letter from the POA Summary shows exactly: header, Patient details (name, NHS number, date of birth, consultant, procedure, planned date), Question Set summary, Observations, Sign-off footer. |
| T-05 | Pass | Every empty block shows its exact "No … " line. General notes show "Episode created" (and "Invite sent by email."). |
| T-06 | Pass | Preopsis's three templates show View and Copy only. View is read-only: every input is disabled, there are no buttons, and the full Sam Sample preview shows. The "No templates of your own yet…" line wasn't shown, because Trust A still had earlier runs' retired templates (see Found while exploring, 7). |
| T-07 | Pass | The preview follows every change at once: add, move, untick, the orange "choose at least one" box with Save greyed, Both, a named Question Set and "Nothing to show for “Nothing”.". Saved, and still the same after a reload. |
| T-08 | Pass | The first block's up arrow and the last block's down arrow are greyed. An empty name (or spaces only) shows "Enter a name for the template." and greys Save. The renamed template is listed with "Every hospital", 4 blocks, "… by Ada Admin". |
| T-09 | Pass | Cara is offered only Ada's template, and it shows the episode's own data in the template's order. Val (A2) is offered it too. |
| T-10 | Pass | The "Copy “GP letter”" form opens with `Copy of GP letter`. The copy opens in the editor with 5 blocks, all editable. |
| T-11 | Pass | Retire shows it struck through with a Retired badge and View / Copy / Offer again. It disappears from Cara's list and comes back after Offer again. |
| T-12 | Pass | After the retire, Cara's reload shows "This template isn't available here…" with Back to the episode. |
| T-13 | Pass | `mt ANAESTHETIST 1600 V2` is refused with the red box. So is the same name with spaces around it, and a retired template's name. "Full POA" is created, then retired. |
| T-14 | Pass | Sue (admin of A1): Ada's every-hospital templates are View/Copy only, and **For** offers "Hospital A1 only". Her template is offered to Cara, not to Val. Ada can Edit and Retire it. Sue was put back to Super clinician. The API also refuses Sue an every-hospital or A2 template, and refuses her PATCH of Ada's template (403). |
| T-15 | Pass | Cara and Alex have no Templates link, and both the list and editor addresses say "Only admins can build document templates.". The API also refuses Cara (403). |
| T-16 | Pass | Max at Trust B sees no Trust A templates, the "No templates of your own yet…" line and Preopsis's three. Bea is offered Preopsis's three. Ada's template id under Trust B's address shows "Template not found" (the API gives 404). |
| T-17 | Pass | The second tab's save shows the red "changed somewhere else" box with Reload. After Reload it shows tab 1's order, and the next change saves. |
| T-18 | Pass | The console lists Edit, Copy and Retire, with no For column. Files list was added to GP letter, Bea's GP letter showed it at the end, and Anaesthetist summary was retired: Bea and Ada no longer see it. Both changes were put back afterwards. |
| T-19 | Pass | Ada at `/admin/document-templates` gets "Only Preopsis's platform admins can open this page", and the API returns 403. |
| T-20 | Pass | With Observations off at A1, the Observations block says "Observations aren't turned on at this hospital." and the rest is unchanged; no observations request was sent. Turned back to Follow trust afterwards. |
| R-01 | Pass | Both tabs work. The answers are links that open Validate at the question, and Back returns to the same place. The file answer still has Download (checked on J13's episode `eff377c2…`). Print sits beside Documents. |
| R-02 | Pass | The POA Summary button works. The page still works with the Documents list open, and pressing Documents again closes it. The status, Observations, Assessments and Files cards all worked during setup. |
| R-03 | Pass | Ada's whole top bar fits at 1456 px. Switching hospital on Templates stays on Templates. Cara sees only Questionnaires and Episodes. |
| R-04 | Pass | The Content library and Procedures pages (Ada) and `/admin/content` (Sam) all load as before. |
| R-05 | Pass | At 390×844 (iframe), the invite link and date of birth lead to the patient's home and HQ page. There's no Documents button and no sideways scroll. |
| R-06 | Pass | Opening documents added the usual "Opened an episode / the answers / … observations / assessments / files / tasks" rows. There are no rows for building, saving or retiring templates. |

### Note 1 (T-02)

The plan expects the validated set to show "Validated by Cara Clinician on …". It doesn't, because About you has no Clinical Summary block in the Demo HQ, so only the orange "Changed by the clinician" box shows. The POA Summary shows exactly the same, so the document matches it. The line does show for a set that has a summary (seen on J13's episode). This is a test-plan wording issue, not a bug.

## Failures

None.

## Found while exploring

None of these is a blocker. Most severe first:

1. **Minor: Enter doesn't submit the New template form.** On Templates → New template, I typed a name and pressed Enter, and nothing happened; only clicking Create works. The Copy form is probably the same.
2. **Minor: leaving the editor with unsaved changes discards them without a warning.** I added a block (Unsaved changes showing), pressed **← Document templates**, and the change was lost. There's no prompt or warning line.
3. **Cosmetic: the Documents list covers the episode details and closes only from its own button.** Open, the list sits over the Procedure and Anaesthetic values on the episode page. Escape or a click elsewhere doesn't close it; only pressing Documents again does, as the plan says. I'm noting it because it hides patient details while open.
4. **Cosmetic: a double-click on Retire shows a misleading error.** The template is retired once, then a red "This template was changed somewhere else since you opened it…" box appears. Nothing else changes, but the wording suggests someone else edited it.
5. **Cosmetic: the preview's sample text isn't styled like real documents.** The sample shows planned and POA dates as "1 March" / "1 February" with no year, while real documents show `15/01/2027`. Its task and file lines say "open · added by Nora Nurse"; real ones say "Open · Added by Cara Clinician on …".
6. **Observation: the editor allows the same block more than once,** for example a second **Header** (the preview showed the header twice). Repeating a Question Set summary for different named sets makes sense, but a second Header or Sign-off footer may not. Nothing in the brief says either way.
7. **Observation: when all of a trust's own templates are retired, the page doesn't say clinicians are back on Preopsis's.** The table shows only struck-through rows, with no "No templates of your own yet. Until there is one, clinicians are offered Preopsis's templates below." line. The line shows only when the trust has never had a template.
8. **Observation: names are cut at 100 characters without a message.** Leading and trailing spaces are trimmed. A long name with emoji wraps fine in the list and the editor.

## Checked and fine

- **Another hospital's or trust's ids in the address:**
  - Val with the A1-only template on an A2 episode gets "This template isn't available here".
  - Val with Cara's A1 episode under A2's address gets "Episode not found." (audit rows REFUSED 404).
  - Val with an A1 address gets "You don't have access to this hospital".
- **Keyboard:** Tab to Documents, Enter opens it, and the template links come next in the Tab order.

## Console and network errors

- No console errors or warnings on the document page, the editor or the Templates page.
- Each page load sends each read twice (episode, `/hq`, templates, `/api/me`). This is React StrictMode in dev (`main.tsx`), so it isn't an S54 problem, but locally every document open writes two audit rows per read.
- No unexpected 4xx or 5xx. The only ones were the refusals I set out to trigger (403s and 404s above).

## Data left behind

- Trust A's own templates are **all retired again**, as found.
- Sue is back to Super clinician at A1, and Observations at A1 is back to Follow trust.
- Preopsis's three templates are back to 7 / 11 / 5 blocks, all active.
- The test episode (Ready for review, re-opened once) and "Pat MT S54 Empty 1600" remain, as test data.

## GIFs

- `~/Downloads/S54-happy-path-documents.gif`: T-01 to T-05 (Documents → Full POA, reload, Back, GP letter from the POA Summary, the empty episode).
- No failures, so there are no failure GIFs.
