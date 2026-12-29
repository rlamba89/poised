# S68: the clinical safety file and the clinician's checklist

**Plan:** C10, part 6. **Requirements:** NFR-01, OPS-03, OPS-04.
*Documents, not code: done in a chat with Rahul, not by the conductor. No manual test; Rahul and the clinical safety officer read it.*

**Depends on:** S64–S66 (their rules are mitigations it names).

**What exists today:** the hazards are scattered through [pending.md](../../pending.md) and the build notes ("The hazard log must cover…"). About ten things in the product are **made up until a clinician confirms them**.

**Ask Rahul first:**
1. **Who is the clinical safety officer?** DCB0129 needs a named, registered clinician with safety training.
   - (a) **Pay one by the day** (some firms do this for small suppliers).
   - (b) A clinician you know, who takes the training.

   **Recommended: start with (a).** We can draft everything, but only they can sign it.

## Write

- **The hazard log** (`docs/safety/hazard-log.md`): one row per hazard: what could go wrong, the cause, the harm, what the product does about it (with the test that proves it), what the hospital must do, what's left. It covers auto-triage with no clinician, a wrong grade or score, pre-fill, one patient mistaken for another, a message that doesn't arrive, the evaluate service failing, files with no virus scan, a change to our logic, a wrong translation, deleted records.
- **The clinician's checklist** (`docs/safety/clinician-checklist.md`): everything made up, on one list to tick, in plain words: the library's answers (S62: "any regular medicine holds auto-triage"), the ASA guide, the default rules, the PROMs "much worse" figures, the document templates, the assessments' wording and bands, the observation ranges, the seed's example videos.
- **Drafts for a specialist to check, each marked DRAFT:** the clinical safety case report's outline, the DPIA template, the data processing agreement's list of what we hold and who else touches it (**it and the DPIA must say that Preopsis staff can view any trust's patient data without asking first**, view only and audited: S65, Rahul, 29 Dec), and the procedures for a patient asking to see or delete their data and for a trust leaving.
- **Check the current official versions first** (DCB0129, DSPT, Cyber Essentials Plus); don't write them from memory.

## Not in this session

- Signing anything, or legal advice: a clinician, a safety officer and a lawyer do that.
