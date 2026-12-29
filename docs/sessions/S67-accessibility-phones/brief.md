# S67: accessibility, phones and browsers

**Plan:** C10, part 5. **Requirements:** PX-01, PX-02 and NFR-11 (WCAG 2.2 AA), NFR-12.
*Local phase: runs on Rahul's Mac only. Email and SMS are captured, never sent.*

**Depends on:** S63 (its idle warning must be accessible too).

**What exists today:** SurveyJS and Mantine cover much of it, but **nobody has checked it** ([pending.md](../../pending.md) §4). The journeys run in Chromium and WebKit only, with patients at phone size. Number boxes ignore Up/Down but still announce themselves as spin buttons (S49a).

**Answered 29 Dec ([answers.md](answers.md)):**
1. **The patient's and the clinician's pages meet WCAG 2.2 AA in full**; the authoring tool works by keyboard only (NFR-11's own words).
2. **Patients see plain names** ("Your health today", "Your hip", "Your knee"); staff still see the official ones. Check each licence's terms first: one that requires its official name keeps it, and the build notes say which and why.

## Build

- **An automatic check** (axe-core, in the journeys) on every page a patient or clinician sees; it fails on a serious fault. It finds only some of the problems, so also, by hand: keyboard only, 200% zoom, 320 px wide, VoiceOver on the patient's form.
- Fix what's found, each with a test where one can hold it.
- **S62's cosmetic leftovers** ([pending.md](../../pending.md)): the "Validated summary" tab's name, the cut-off "With the HQ (before…", the PDF title rule, the auto-triage card listing what the patient answered, a warning when admitting months early.
- **Firefox** joins the journeys' browsers.
- **Plain names for patients:** everywhere a patient reads a PROMs questionnaire's name (their home, the form, the thank-you page). Never in staff's pages, documents, the report or the CSV. The instrument's own wording is not touched.
- **An accessibility statement** page's text, for Rahul to approve.

## Not in this session

- An outside accessibility audit (S72, with the pen test, if a trust asks). Real Safari printing and a real phone are Rahul's hand checks.

## Manual test focus

1. The whole patient journey with the keyboard only, then at 320 px, then at 200% zoom.
2. The clinician's Validate, POA Summary and status change with the keyboard only.
3. Errors are read out and focus goes to them.
