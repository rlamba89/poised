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

**Done (13 Dec 2026):** S54–S59 all verified (S58 verification 7 and **S59 verification 1**, both 13 Dec). **S59 was the last session.** **Split 19 Nov 2026** into six sessions ([sessions](../sessions/README.md)):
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

**S58 built 5 Dec 2026, tested 6 Dec** ([build notes](../sessions/S58-proms-followups/build-notes.md)): test report 1: 24 of 26 (a follow-up asked for with its window almost over; "(open for 0 days)" on the panel), both fixed with five things from exploring; **test report 2 all passed** (27 of 27, 1 blocked: phone width, a hand check); **verification 1 needed fixes** (five findings, all fixed 6 Dec test-first); **test report 3 all passed** (30 of 30, 0 blocked: VT-1…VT-5 and the regression set, with phone width 390×844 cleared by rendering the patient's home in Playwright's Chrome); **verification 2 needed fixes** (three findings, all fixed 6 Dec test-first); **test report 4 all passed 7 Dec** (27 of 27, 0 blocked: VT-6…VT-8, the regression set and the main happy paths, driven through the repo's own Playwright because Claude in Chrome never answered), with two small wording faults from exploring fixed 7 Dec (the patient's follow-up heading counted only the ones still waiting while listing them all; the PROMs card said how the baseline is asked on an episode with no baseline); **verification 3 needed fixes** (three findings: a change of procedure after discharge deleted the follow-ups; the messages went out just after local midnight; a cancelled episode's follow-ups could be started again and the auto-archive left them open — all fixed 7 Dec test-first, with Rahul's answers 9 and 10); **test report 5 all passed 7 Dec** (27 of 27, 0 blocked: VT-9…VT-14, the whole regression set and the main happy paths, driven through Claude in Chrome, with phone width 390×844 rendered in Playwright's Chromium); **verification 4 needed fixes** (two findings, plus report 5's leftover wording fault, all fixed 7 Dec test-first: a held follow-up is looked at again the next `proms.SendHour` at the hospital, so an instrument switched off on the due day no longer loses the window; the patient's home never names a follow-up with no `opened_at`; the questionnaires answered before the operation have their own heading); **test report 6 all passed 7 Dec** (19 of 19, 0 blocked: VT-15…VT-17, the two cases they reworded, the whole regression set and the main happy paths, through Claude in Chrome with phone width rendered in Playwright's Chromium), with one wording fault from exploring fixed 7 Dec test-first (the patient's home said "You've asked us to stop these follow-up questionnaires" when **staff** had stopped them, for their own reason); **verification 5 needed fixes** (one finding, fixed 7 Dec test-first: a follow-up nobody was asked for now follows the discharge that dated it, so an undo removes a stopped one and a corrected discharge date moves it); **test report 7 all passed 7 Dec** (28 of 28, 0 blocked: VT-18(a/b/c), the five cases the round-9 wording touched, the whole regression set and the main happy paths), with one wording fault from exploring fixed 7 Dec test-first (the patient's home stopped saying follow-ups are coming as soon as any was listed, so after a corrected discharge date a card holding an answered follow-up said nothing about the next one); **verification 6 needed fixes** (four findings, all fixed 7 Dec test-first: a change of procedure on a discharged episode re-asked a follow-up the patient had already been asked for, even when the new plan asked the same instrument at the same time point, losing `opened_at`, `told_at`, the reminder clock and the window they were given; the discharge note read "180 and 180 days after discharge"; the PROMs follow-up list wasn't gated by the opt-in though its tab was; "Fill in for the patient" was offered between a window closing and the job marking it Missed); **test report 8 all passed 8 Dec** (28 of 28, 0 blocked: VT-19…VT-22, the three cases the round-12 wording touched, the whole regression set and the main happy paths), with **nothing to fix** — its three notes from exploring are all about the test plan, not the product (the messages go at 09:00 **at the hospital**, so a jobs run timed in local hours on a machine ahead of London opens nothing; VT-22's setup races the local 60-second timer, because real time never runs backwards; the **Run as of** field's value can be set directly), corrected in `test-plan.md`. Differences from this plan:
- **there is no `recovery` status** (S58 answers 1): the episode stays **Discharged**, marked "PROMs follow-up", on its own worklist, and `episode.ArchiveDue` waits for the last follow-up;
- **the schedule is a pure Go function over "anchor + offset + window"** (`internal/proms/schedule.go`; PB-741, "PROMs now, timeline-ready"), knowing nothing about PROMs; the forms are made **when the episode is discharged** (answers 2), an undo removes the ones nobody started and a later discharge date moves those the patient hasn't been asked for — **whatever their status** (7 Dec, verification 5: an Opted-out or never-asked form could neither be removed by the undo of the discharge that dated it nor moved by a corrected date, so a resume months later revived it and a time point was lost for good); a **change of procedure** keeps a follow-up the patient has already been asked for that the new plan still asks for (verification 6: `DeleteUnstartedFollowupForms`'s `keep`), while the undo keeps none;
- **a follow-up is never asked for once less than a day of its window is left**, and is Missed with "the window closed before the patient could be asked" (6 Dec, test report 1); a window that closes while the hospital may not ask for the instrument is **Closed**, not Missed (PRM-08);
- the four messages are hospital templates with no switch (answers 3), **opting out is per episode** (answers 4, patient or staff with a reason, with a resume), and a patient who was never told is marked **Not told** so staff can ring (answers 5);
- a failed message isn't re-sent (as with the HQ's reminders): it's recorded in `episode_messages`, shown in the undelivered list and the General notes, and the episode waits on the worklist;
- **a follow-up is never pre-filled from the pre-operative HQ** (6 Dec, verification 1): PRM-02's pre-fill is for the baseline only, so a trust's check-in, whose keys are the HQ's, opens empty; and **a discharge while an episode's follow-ups are stopped makes them Opted out**, not open, so a resume can bring them back and the auto-archive isn't held up;
- **PRM-03's "an SMS and email" is per time point, not per form** (6 Dec, verification 2): the messages name no instrument, so however many follow-ups fall due in one run the patient gets one text and one email, with `told_at` on each form and one General notes line naming them; and **a follow-up can't be answered once its window has closed**, even before the job marks it Missed.
- **a follow-up's message goes at 09:00 at the hospital** (7 Dec, verification 3, answer 10; `proms.SendHour`), not at the local start of the due day: the due moment is when the patient is texted and emailed, and the jobs Lambda runs every 15 minutes, so the plan's "discharge + N days" woke them in the middle of the night. The due *day* and the window are unchanged, and the one reminder follows 7 days later at the same hour;
- **a change of procedure on a discharged episode remakes its follow-ups** (7 Dec, verification 3, answer 9): the old plan's unstarted ones go, the new plan's are scheduled from the stored discharge date, and one General notes line says both; a started or completed one stays. S57's "swap the forms nobody started" used to sweep the follow-ups away and make only baselines again;
- **a cancelled or archived episode's follow-ups can't be stopped or started again** (the staff routes use the same `readOnly` as every other write), and the **auto-archive** closes the open ones as a clinician's Archive does: `ArchiveDue` waits for them under the discharge rule, but the "months without activity" rule covers a cancelled episode and doesn't (7 Dec, verification 3).

**S59 built and tested 13 Dec 2026** ([build notes](../sessions/S59-proms-results/build-notes.md)): test report 1: 19 of 22, 1 blocked (the stale settings save had no Reload button; the CSV wrote a negative average change as text), **both fixed test-first**, with two of the tester's exploring notes (the report page refuses a hospital-scoped clinician up front; the template editor's sample PROMs rows are the shape a real one has); **test report 2 all passed** (23 of 23, 0 blocked, nothing to fix; phone width 390×844 cleared in the repo's own Playwright, so no hand checks are left). Differences from this plan:
- **each instrument has one comparable number and one "worse" direction** (`packages/clinical`'s `PROMS_MEASURES`: EQ-5D-5L's index, an Oxford score out of 48, both "a fall is worse"); a trust's own check-in has none, because it is only asked after discharge and so has no baseline;
- **the threshold is a trust setting** (`proms.thresholds`, S59 answers 1), Preopsis's figures **made up for testing until a clinician confirms them** (a go-live item, like the ASA guide); its limits are checked in the route, because `internal/proms` reads `internal/settings`;
- **a drop is rounded as it is written before it is compared**, so the decision always matches the number staff read, and the shared cases `internal/proms/testdata/results.json` keep Go and the browser in step;
- **the task names the form it came from** (`tasks.created_by_proms`, migration 00049), so the panel says "Added automatically from the PROMs results" rather than naming a rule, and it can never be made twice; **no flag and no message to the patient** (answers 2);
- **the report is per hospital only** (answers 4: an episode's consultant is free text), "sent" means the patient was asked (`opened_at`), and a group of fewer than **5** patients sends nothing but `suppressed`, so the CSV can't leak it;
- **no chart on the panel** (the brief's own condition: `@mantine/charts` isn't a dependency), and **nothing new for the patient** — they are not shown their own scores;
- **the PROMs document block is not in Preopsis's templates** (answers 5), which are pre-operative.

Each brief's questions may change this plan; the differences are recorded here as the sessions are built. The ones that would:
- **S56 answered 28 Nov:** the EQ-5D-5L index uses the new UK EQ-5D-5L value set (NICE, 27 Aug 2026), as country config; a trust's check-in may have an optional score, like an HQ; PRM-01–08 agreed;
- **S58 answered 5 Dec:** no new `recovery` status (the episode stays Discharged, marked, and auto-archive waits); the schedule is built as PB-741's "anchor + offset + window"; PRM-03 and PRM-04 agreed;
- **S59 answered 13 Dec:** one threshold per instrument as a trust setting (Preopsis's figures a go-live item); one review task for the hospital's team, no flag and no patient message; a follow-up with no baseline shows its score and asks for nothing; the report per hospital only (an episode's consultant is free text), with groups under 5 patients suppressed; a PROMs document block, not in the platform's "Full POA". PRM-05 and PRM-06 agreed.
