# S67: accessibility, phones and browsers

**Plan:** C10, part 5. **Requirements:** PX-01, PX-02 and NFR-11 (WCAG 2.2 AA), NFR-12.
*Local phase: runs on Rahul's Mac only. Email and SMS are captured, never sent.*

**Depends on:** S63 (its idle warning must be accessible too).

**What exists today:** SurveyJS and Mantine cover much of it, but **nobody has checked it** ([pending.md](../../pending.md) §4). The journeys run in Chromium and WebKit only, with patients at phone size. Number boxes ignore Up/Down but still announce themselves as spin buttons (S49a).

**Ask Rahul first:**
1. **How far do we go on the staff side?** Patients' pages must fully pass. For staff:
   - (a) **The clinician's pages fully, the authoring tool by keyboard only** (NFR-11's own words).
   - (b) Everything to the same level.

   **Recommended: (a).** The editor is used by a handful of trained authors.
2. **Patients see "EQ-5D-5L" as a questionnaire's name** (S62's leftover). Show patients a plain name instead?
   - (a) **Yes: "Your health today", "Your hip", "Your knee".** Staff still see the real name.
   - (b) Leave it.

   **Recommended: (a),** if the licence allows it; the builder checks its terms.

## Build

- **An automatic check** (axe-core, in the journeys) on every page a patient or clinician sees; it fails on a serious fault. It finds only some of the problems, so also, by hand: keyboard only, 200% zoom, 320 px wide, VoiceOver on the patient's form.
- Fix what's found, each with a test where one can hold it.
- **S62's cosmetic leftovers** ([pending.md](../../pending.md)): the "Validated summary" tab's name, the cut-off "With the HQ (before…", the PDF title rule, the auto-triage card listing what the patient answered, a warning when admitting months early.
- **Firefox** joins the journeys' browsers.
- **An accessibility statement** page's text, for Rahul to approve.

## Not in this session

- An outside accessibility audit (S72, with the pen test, if a trust asks). Real Safari printing and a real phone are Rahul's hand checks.

## Manual test focus

1. The whole patient journey with the keyboard only, then at 320 px, then at 200% zoom.
2. The clinician's Validate, POA Summary and status change with the keyboard only.
3. Errors are read out and focus goes to them.
