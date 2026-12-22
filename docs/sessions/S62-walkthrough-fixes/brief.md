# S62: fixes from the hands-on walkthrough

**Asked by Rahul, 22 Dec 2026** ("start the fixes for all the raised issues"). After S61, Claude followed one made-up patient, Walter, by hand in Chrome from booking to six months after a hip replacement. The timing, scores and privacy were right; these weren't. Built in chat, not by the conductor.

**For an automatic run (22 Dec): this session is already built and committed** (`git log --grep S62`). It still needs a separate tester and verifier. The builder doesn't build it again: check each fix below against the code, write `build-notes.md` and `test-plan.md`, and finish as built. Use a **new** HQ with library questions for the tests: an HQ published before S62 keeps its old questions. There are no questions for Rahul.

## What was found, and the fix

| # | Found | Fix |
| --- | --- | --- |
| 1 | A diabetic patient with a past difficult intubation and a penicillin allergy was auto-triaged to Ready for admission as Low risk. No starter-library question said what its answers mean, and no ASA grade counts as ASA I (S40, kept). | The library's questions (and the seeded demo HQs') have disclosures: an ASA grade, an amber flag (which holds auto-triage), or a deliberate No ASA grade. Publish and the Rules page warn when auto-triage is on and a patient's choice or list question has none (`unweighedWarnings`). |
| 2 | The allergy and the intubation reached neither the POA Summary nor the Anaesthetist summary. | The same disclosures, with the patient's words. A disclosure on a repeating group lists its entries: "Allergies: Penicillin (My face swelled up); Latex". |
| 3 | A Question Set could be validated from page 1, its other pages unseen. | Validate asks for every page to be opened, and opens the next one. A set validated before isn't asked again. |
| 4 | A height of 17 cm was accepted; the POA Summary showed a BMI of 3598.6. | The library's height (30–250 cm) and weight (1–400 kg) have staff's own hard limits, and a BMI is never worked out from a number outside them. |
| 5 | The dates locked once the review was complete, though the pathway counts from them. | The planned and POA dates change until admission. The procedure keeps its own rule (S19, S58). |
| 6 | The PROMs report listed a pre-operation questionnaire as "-21 days after discharge". | Only what is asked after discharge or after the operation, each named by its own date; the CSV column is now "Time point". |
| 7 | Pathway editor: a pre-operation questionnaire open for 28 days ran past the operation; the default message said nothing; cards moved while their days were typed. | The window ends by the operation when a step is moved there, with a warning if it's made longer; a message's text and email start empty (Go refuses them empty); cards keep their places while editing. |
| 8 | An auto-triaged set said "The HQ review is complete"; the patient's home said "One more short questionnaire" over finished ones. | Both say what is true. |
| 9 | STOP-Bang asked about snoring though the patient had answered the library's question. | Its Snoring item is filled from the library's `snoring` too. |
| 10 | The console's success banner pushed the switches down. | It floats at the foot of the page. |

## For a clinician to confirm before go-live

The library's disclosures are made up for testing: which answers hold auto-triage (a problem with an anaesthetic, in the family too; any allergy; **any regular medicine**; possible pregnancy), and that smoking now is ASA II.

## Existing data

A published version never changes, so an HQ already holding library questions keeps them without disclosures, in local databases and on QA (the demo HQs too). A new version warns at Publish; insert the questions again to get them.
