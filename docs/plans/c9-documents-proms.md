# C9: Documents and PROMs

**Goal:** custom POA document layouts that can be downloaded as PDF, and PROMs (baseline and follow-ups) with licensed instruments as opt-ins.

**Requirements:** DOC-01…03, D-3, PRM-01…08, A-18, ORG-05. **Depends on:** C3 (episode_forms, procedures) and C2 (jobs, messaging).

## Documents

- `document_templates`: org_id NULL (platform), hospital_id NULL, name, `blocks jsonb`. Blocks come from a fixed list, each with its own options (§8).
- **Editor:** a simple list (add, remove, reorder, options per block), **not** a free-form designer.
- **Renderer:** reuses the POA Summary components.
- **PDF:** the browser prints to PDF (D-3), and the page shows the template name, the date and who generated it. A server-side PDF is later.
- **The POA Summary's own print-designed PDF** (Rahul, 24 Oct): a report laid out for paper, which an anaesthetist can print and carry. Today's Print prints the web page, with its tabs and web elements; that isn't good enough. Build it with the document renderer above.

## PROMs

- **Instruments:** platform library questionnaires of kind `proms`, with locked wording and scoring:
  - **EQ-5D-5L** (5 items + the visual analogue scale, scored with the **UK value set**);
  - **Oxford Hip Score** and **Oxford Knee Score** (12 items, scored 0–48);
  - **recovery check-ins**, which are free and authored by the trust.
- **Opt-ins (PRM-08):**
  - Each licensed instrument is opt-in **per trust, with a per-hospital override** (ORG-05), set when the trust or hospital is added, or later.
  - A hospital that hasn't opted in can't add or send it.
  - The licence holder and expiry can be noted. Licensors aren't contacted for now.
- **Plans:** on a procedure: a list of (instrument, **baseline** | discharge + N days, window).
  - **Baseline** forms join the patient's to-do list at invite, pre-filled by key where possible.
  - **Follow-ups** are jobs at discharge + N days: a message, one reminder after 7 days, and **Missed** when the window closes.
  - The patient can opt out.
- **Results:** a score per time point and the change from baseline. A drop beyond a threshold creates a task. There's also a per-procedure report with CSV export (Should).
- The episode stays in `recovery` while any form is open.

## Tests

- **Unit (written TDD):**
  - EQ-5D-5L scoring against the published UK value-set examples;
  - OHS and OKS scoring;
  - the schedule decision function (given a discharge date and a plan, which forms are due and when);
  - the change-from-baseline task rule;
  - the opt-in check.
- **Integration:**
  - a hospital that hasn't opted in can't add or send a licensed instrument (403);
  - a hospital override wins over the trust default;
  - discharge creates the scheduled `episode_forms`;
  - opt-out stops the sends;
  - document templates: platform default vs trust template; tenancy.
- **End-to-end:**
  - **J14:** an admin builds a template and downloads a POA document; it contains the chosen blocks.
  - **J15:** for an opted-in hospital, a hip-replacement episode shows the EQ-5D-5L and Oxford Hip baseline in the patient's to-do list; the patient completes them; the scores appear on the episode.
  - Follow-up timing is covered by the unit and integration tests, because end-to-end tests don't time-travel.

## Status

Not started. **Split 19 Nov 2026** into six sessions ([sessions](../sessions/README.md)):
- **S54** document templates (DOC-01, DOC-03); **S55** the paper layout, the PDF and the POA Summary's print (DOC-02, D-3). J14 starts in S54 and completes in S55.
- **S56** the instruments, the opt-in check and the trust's check-ins (PRM-07, PRM-08); **S57** plans and the baseline (PRM-01, PRM-02; J15); **S58** follow-ups, Missed and opt-out (PRM-03, PRM-04); **S59** results, the task and the report (PRM-05, PRM-06).

**S54 built and tested 19 Nov 2026** ([build notes](../sessions/S54-document-templates/build-notes.md)): test report 1 all passed; verification 1's fixes and Rahul's POA Summary answer retested (test reports 2 and 3 all passed); **verified 20 Nov** (verification 2). Differences from this plan:
- hospital admins build templates too, for their own hospital (Rahul, S54 answers 1);
- Preopsis ships three templates, "Full POA", "Anaesthetist summary" and "GP letter" (answers 2), added by the seed; a hospital is offered them while it has none it may use (per hospital, not per trust);
- a Question Set block chooses validated answers, the patient's, or both (answers 3);
- the renderer reuses the POA Summary's Question Set component and its data helpers; the other blocks are plain lists.

**S55 built 20 Nov 2026, tested 27 Nov** ([build notes](../sessions/S55-printed-documents/build-notes.md)): test reports 1 and 2 all passed, with fixes from exploring (an emoji the font lacks, the page header with long names); test report 3 all passed (14 of 14). Verification 1 needed fixes, done test-first; test reports 4 and 5 found two table faults in a long table that runs onto the next page (fixed); test report 6 all passed (11 of 11); **verified 28 Nov** (verification 2). Differences from this plan:
- **the PDF is a real PDF made in the browser with React-PDF**, not the browser's print of the page (Rahul, S55 answers 1; D-3 agreed in that form); the renderer reuses the document's blocks (`documentBlocks`), drawn again for paper (`paper.ts`, `DocumentPdf.tsx`), not the POA Summary's components;
- the POA Summary's Print opens the hospital's default document (`documents.default`, else Preopsis's "Full POA"), which is always offered at the hospital; each Print or Download PDF is an audit row naming the template; the paper size is country config (`PAPER_SIZE`);
- **the sign-off block is removed** (Rahul, 21 Nov, after test report 1): DOC-01's list is ten blocks; migration 00044 took it out of saved templates.

**S56 built 28 Nov 2026, tested 28 Nov** ([build notes](../sessions/S56-proms-instruments/build-notes.md)): test report 1 found two faults (the Publish window didn't show a check-in's refusal; a stale health-today value), fixed; test report 2 all passed (11 of 11); **verified 28 Nov** ([verification 1](../sessions/S56-proms-instruments/verify.md)). Differences from this plan:
- EQ-5D-5L's index uses **the new UK EQ-5D-5L value set** (Rowen et al. 2026; NICE's preferred approach since 27 Aug 2026), named by country config `EQ5D5L_VALUE_SET` (S56 answers 3);
- a trust's **recovery check-in may have a score** (an optional Calculation, as in an HQ; answers 5); it's a questionnaire marked `checkin`, built in the HQ editor, patients only, no ASA rules;
- an Oxford score with any item missing is Incomplete until the owner's manual is read (pending.md).

**S57 built 28 Nov 2026, tested 28 Nov** ([build notes](../sessions/S57-proms-plans-baseline/build-notes.md)): test report 1: 21 of 23 (out-of-range days or window clamped rather than refused; the PROMs card stale after a change of procedure), both fixed; test report 2 all passed (11 of 11); [verification 1](../sessions/S57-proms-plans-baseline/verify.md) needed two fixes, done 29 Nov; test report 3: 12 of 12, with one fault from exploring fixed 30 Nov; test report 4: 8 of 8, with one fault from exploring (an out-of-date tab could accept a pre-fill card) fixed 30 Nov; test report 5 all passed (7 of 7); verification 2 needed three fixes, done 1 Dec; **tested again 4 Dec** (test report 6 all passed, 11 of 11); **verified 4 Dec** (verification 3). Differences from this plan:
- **the baseline is asked inside the HQ by default** (S57 answers 4), as its last sections, optional, with one Send; per procedure, "Separately, once the HQ is sent" instead;
- **an untouched pre-filled baseline follows the HQ's answers** until the patient saves it or answers its card (Rahul, 30 Nov);
- a check-in is asked after discharge only, so every baseline is a licensed instrument;
- the seed adds a **Total knee replacement** to Trust A beside the hip replacement, both with §11's plans;
- the HQ's reminders don't mention a baseline not yet completed.

Each brief's questions may change this plan; the differences are recorded here as the sessions are built. The ones that would:
- **S56 answered 28 Nov:** the EQ-5D-5L index uses the new UK EQ-5D-5L value set (NICE, 27 Aug 2026), as country config; a trust's check-in may have an optional score, like an HQ; PRM-01–08 agreed;
- S58 recommends no new `recovery` status (the episode stays Discharged, marked, and auto-archive waits);
- S59 recommends the report per hospital only, because an episode's consultant is free text.
