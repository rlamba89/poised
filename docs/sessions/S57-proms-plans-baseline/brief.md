# S57: PROMs plans and the baseline

**Plan:** C9 ([c9-documents-proms.md](../../plans/c9-documents-proms.md)), part 4 of 6.
**Requirements:** PRM-01, PRM-02, PRM-08 (the refusal), PRC-01 ([saas-requirements.md](../../saas-requirements.md) §5, §11).
*Local phase: runs on Rahul's Mac only. No AWS, and no real email or SMS.*

**Depends on:** S56 verified.

**What exists today:**
- **S56:** the three instruments, the trust's check-ins, and `proms.Allowed`.
- **`procedures.proms_plan`** (S19): a JSON column, an empty list, returned by the API and not editable.
- **An episode's forms** (`episode_forms`, S18): the HQ, made in the same statement as the episode, and assessments (S47). Every HQ read joins on `kind = 'hq'`; pending.md suggests an `episode_hq` view now that more kinds arrive.
- **Information** (S36) is the pattern for "copied from the procedure when the episode is made": a booked patient keeps their list, and changing the procedure swaps it.
- **The patient's home** (`PatientHome.tsx`): one card per episode with its HQ, Information and Files. The HQ is filled in by `PatientHQ.tsx`.
- **Pre-fill by key** (`internal/prefill`, S25): once per form, stored as the patient's row at revision 1.
- **A sent HQ** is evaluated by the evaluate service and stored in `form_outputs` (S41).

**Ask Rahul first:**
1. **Who sets a procedure's PROMs plan.**
   - (a) **Whoever manages procedures today** (whole-trust super clinicians and admins), on the procedure's page.
   - (b) Admins only.

   **Recommended: (a).**
2. **An episode keeps the plan it was made with.**
   - (a) **The plan is copied onto the episode when it's made** (like Information). Changing the episode's procedure swaps the plan's forms that nobody has started. A later edit to the procedure's plan changes new episodes only.
   - (b) Episodes always follow the procedure's current plan.

   **Recommended: (a).** A patient who was sent a baseline shouldn't see it vanish.
3. **A plan that names an instrument the hospital hasn't opted in to** (the plan is the trust's; opt-ins are per hospital).
   - (a) **The plan may hold it, marked "not at Hospital A2". An episode at a hospital that isn't opted in skips that line**, and the episode page says which were skipped and why.
   - (b) The plan can't be saved while any of the trust's hospitals isn't opted in.

   **Recommended: (a).** ORG-05 says some hospitals in a trust can have a feature and others not.
4. **Where the baseline sits for the patient** (PRM-02: "one sitting, no extra invite").
   - (a) **On the episode's card, under the HQ, as its own short questionnaires**, offered once the HQ is sent ("Two more short questionnaires about your hip"). Each is sent on its own.
   - (b) Open from the start, beside the HQ, in any order.

   **Recommended: (a).** The HQ is what the POA needs; the baseline is pre-filled from it (PRM-02), which only works once it's sent.
5. **Does an unsent baseline hold up the episode?**
   - (a) **No.** The episode's status follows the HQ alone. The episode page shows "Baseline: not yet completed", and the HQ's reminders mention it.
   - (b) The episode isn't Ready for review until the baseline is sent.

   **Recommended: (a).** A missing PROM mustn't delay a pre-assessment.
6. **Who can fill in a baseline for the patient.**
   - (a) **Staff too, through Fill in for the patient** (S28), recorded as entered on the patient's behalf.
   - (b) The patient only.

   **Recommended: (a).** Baselines are often taken in clinic.

## Build

- **The plan** (`packages/clinical` and Go, test-first): a list of lines (instrument, **baseline** or **N days after discharge**, response window, default 28 days). Go checks the shape (`internal/proms`): a known instrument or one of the trust's published check-ins, N from 1 to 730, a window from 1 to 90 days, no line twice.
- **Routes:** the procedures PATCH takes `promsPlan` (question 1's roles; the five integration cases). A plan refused by the shape check is a 400 that names the line.
- **The procedure's page:** a PROMs plan editor: add a line, pick the instrument and time point, set the window, remove. Question 3's mark beside a line.
- **On a new episode** (and on a change of procedure, question 2), in the statement that makes the episode: one `episode_forms` row of kind `proms` per **baseline** line allowed at the hospital (`proms.Allowed`), on the instrument's current published version. The follow-up lines are stored with the episode for S58. Add what the table needs (the plan line and time point per form; the builder decides the columns). Consider the `episode_hq` view now.
- **The patient** (phone size):
  - question 4's list on the home card; each baseline opens in the same form screens as the HQ;
  - **pre-filled by key** from this episode's sent HQ (PRM-02), shown as pre-filled, as S25 does;
  - Send freezes the answers. The score is worked out by the evaluate service (as for the HQ) and stored.
- **The patient routes** (`/api/p/…`): a patient reaches only their own forms; another patient's is a 404. Each is `audited`.
- **The episode page (staff):** a **PROMs** panel: each baseline with its state (not started, started, completed and when) and its score (EQ-5D-5L: the profile, the index, the visual scale; Oxford: the score out of 48). `feature.proms` off: the panel is gone, and the routes are 403 (the episode GET's `promsOn`).
- **Integration:**
  - a hospital that hasn't opted in gets no form for that line, and can't add one (403);
  - a hospital override wins over the trust default;
  - a new episode on a hip procedure has its two baseline forms;
  - a change of procedure swaps unstarted forms and keeps started ones;
  - another trust → 404.
- **E2E:** **J15** (`e2e/journeys/test_j15_proms.py`, the patient at phone size): Hospital A1 is opted in; an episode for a hip replacement shows the EQ-5D-5L and Oxford Hip baseline on the patient's home once the HQ is sent; the patient completes both; the scores appear on the episode. Update `e2e/README.md`.
- **Seed:** a hip replacement and a knee replacement with §11's default plans, for Trust A.
- **Docs:** CLAUDE.md, decisions.md.

## Not in this session

- Follow-ups after discharge, messages, Missed, opt-out, the `recovery` status (S58).
- Change from baseline, the task and the report (S59).
- PROMs in a document template or on the POA Summary (decide in S59).

## Manual test focus

1. As Alex, give "Hip replacement" a plan: EQ-5D-5L and the Oxford Hip Score at baseline and at 180 days.
2. Create an episode for it at Hospital A1 (opted in). As the patient at 390×844: send the HQ, then complete both baselines; pre-filled answers are marked.
3. As Cara, the PROMs panel shows both scores, matching a hand calculation in the test plan.
4. The same procedure at Hospital A2 (not opted in): no licensed baseline, and the page says why.
5. Change an episode's procedure before and after the patient starts a baseline.
6. Fill in a baseline for the patient as Cara; it's recorded as on their behalf.
7. Val can't see Hospital A1's PROMs; Trust B can't reach them.
