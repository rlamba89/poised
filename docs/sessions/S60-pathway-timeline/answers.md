# S60 answers

Asked by Claude in chat on 14 Dec 2026, before the scripted run (`make run-sessions FROM=S60`).

1. **How much in one session:** (a) **two sessions.** S60: the timeline, with four anchors and three kinds of step (a form, information, a task), its editor and the re-dating. S61 (its brief written after S60 is verified): patient messages as a kind, the HQ sent by the timeline, repeating steps, and flags when a pre-operative form is Missed.
2. **Where a pathway lives:** (b) **a shared library.** Rahul asked why not a library. Claude's reason for (a), that it kept S57 and S58 as they are, didn't hold, because episodes copy the steps when they're made either way. So the recommendation changed, and Rahul chose the library. A trust builds pathways on their own page, and a procedure points to one (`procedures.pathway_id`). An episode still copies the steps when it's made, so a change reaches new episodes only. The migration gives each procedure with a PROMs plan its own pathway, named after it. The brief's Build section describes this.
3. **The anchors:** (a) **all four**: listing, the POA date, the planned operation date and discharge, with negative offsets ("14 days before the operation"). A step whose date isn't known yet waits ("Waits for the operation date"). When the date changes, steps not yet done move with it and done ones stay.
4. **Information on its day:** (a) **it appears quietly** on the patient's home, with no text or email. Staff see "Shown from 3 Mar".
5. **The patient's opt-out:** (a) **it stops the questionnaires only.** Information still appears and staff tasks still come. The button's words stay as they are.
