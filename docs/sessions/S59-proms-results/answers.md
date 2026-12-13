# S59 answers

Asked by Claude in chat on 13 Dec 2026, before the scripted run (`make run-sessions FROM=S59`). Rahul chose the recommended option for every question.

1. **"Much worse than baseline"** (PRM-05): (a) **one threshold per instrument, with a platform default the trust's admins can change** (a trust setting). Oxford scores: a drop of N points; EQ-5D-5L: a drop in the index. The builder brings the published "smallest change that matters" figures, with their sources, as the defaults, marked "made up for testing" until a clinician confirms them (a go-live item, like the ASA guide).
2. **The task:** (a) **one task**, e.g. "Review PROMs: Oxford Hip Score fell by 12 since baseline", for the hospital's chosen team (hospital setting `proms.reviewTeam`, nurse by default), with a General notes line. No flag, and no message to the patient.
3. **A follow-up with no baseline:** (a) the score is shown with **"No baseline"**; no change is worked out and no task is made.
4. **The report** (PRM-06): (a) **a PROMs report page** for the trust's admins and whole-trust super clinicians: pick a procedure and a discharge-date range; per hospital and time point: sent, completed, Missed, opted out, the completion rate, the average baseline, the average follow-up and the average change. **A group with fewer than 5 patients shows "fewer than 5"**, not numbers (suppressed in Go, so the CSV can't leak them). The CSV holds the same rows, never a patient. **Per hospital only, not per consultant** (the consultant is free text).
5. **PROMs in documents:** (a) **a "PROMs" block** for document templates (each time point's score and the change), **not** in the platform's "Full POA" by default. Nothing on the POA Summary, which is pre-op.
