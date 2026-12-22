# S62 test report 2 (retest, after verification 1)

**Summary: 18 passed, 0 failed, 0 blocked**

| | |
| --- | --- |
| Commit | `b898483` plus the two uncommitted fixes from [verify.md](verify.md): `packages/clinical/src/observations.ts` + `poa.ts` (`bmiOf`) and `e2e/journeys/test_s62_safety.py` |
| Working tree | the session's own fixes and docs, uncommitted; nothing else |
| When | 22 Dec 2026, 22:26 – 23:40 (Europe/London app, machine clock the same day) |
| URL | http://localhost:3000 (API :8080, evaluate :8090), restarted by the conductor on the latest code |
| Browser | Chrome, through Claude in Chrome, 1512×805 / 1512×861 desktop |
| Phone size | the repo's Playwright Chromium at **390×844** against the same local app — see "Hand checks for Rahul" |

**What this round was for.** Nothing failed in [test report 1](test-report-1.md), so there was nothing to re-run from it.
Verification 1 found two things, which the builder fixed, so this round checks **those two fixes** and then the plan's
**regression cases R-01 to R-06** and the **main happy paths** (T-02, T-03, T-04). In the end every case in the plan was
re-run, because the fixes touch the BMI that T-03/T-04 read.

**The two fixes from verification 1**

1. **The journey that named Preopsis's "Anaesthetist summary"** — `e2e/journeys/test_s62_safety.py` now opens whichever
   document the hospital really offers. Run on its own against this database (where Trust A has its own templates):
   `pytest journeys/test_s62_safety.py` → **1 passed in 8.61s**. In the browser, Hospital A1's **Documents** menu holds
   exactly **Full POA (default)** and **PROMs letter**, and the four S62 lines are on the Full POA and in its PDF (T-03).
2. **`bmiOf` refuses a height or weight nobody could have** — the reachable half is covered: the patient's own form and
   staff's Fill in for the patient both refuse 17 cm and 500 kg, and a real 178/82 still gives **Patient reported BMI
   25.9** on the POA Summary (T-04 step 7, and the Risky episode's summary). The other half — a BMI worked out from an
   impossible height that is already stored — **can't be reached through the UI by design** (the plan's "Out of scope"
   says so), so it rests on the new unit tests; the nearest UI check I could make is the assessments panel, where
   STOP-Bang's **BMI** box refuses `2837.4` with *"Between 5 and 150"* and stays **Missing**.

**Test data built for this round** (all through the UI, with new names):

- Episodes at Hospital A1: **MT S62R2 Risky 2235**, **MT S62R2 Fit 2240**, **MT S62R2 Medicine 2245**,
  **MT S62R2 Phone 2310**, **MT S62R2 Path 2320**.
- A throwaway questionnaire **MT S62R2 R01 2300** (R-01, T-01), published as v1, then a v2 draft left behind.
- Reused from round 1, because a **published version can never change**: **MT S62 HQ 2035 v1** (built from today's
  library, with the new disclosures), **MT S62 pathway** and **MT S62 procedure**. T-12's one report row comes from
  round 1's **MT S62 Report 2135**, discharged today.

**Environment note (not a fault).** The trust's opt-ins were **off** when this round started — PROMs, EQ-5D-5L and
Oxford Hip Score had been reset since round 1 (the episode card read *"Not used at Hospital A1, which hasn't opted
in"*). I turned them on again as **Setup step 3** says, and left them on. Observations was switched off and back on for
T-10 and is **on**, as it was found. Nothing else in the console was changed.

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 Publish and Rules warn about an unweighed question | **Pass** | Only the hand-made *Do you have asthma?* named; no library question; Publish still offered; warning goes once a disclosure weighs it; v1 published |
| T-02 Risky → Ready for review, Fit auto-triaged | **Pass** | Risky and Medicine stay Ready for review; Fit auto-triaged by "Low risk"; the Auto-triaged worklist holds Fit only |
| T-03 Allergy and intubation reach both summaries | **Pass** | The four lines word for word on the POA Summary, on **Full POA** and in the downloaded PDF |
| T-04 Impossible height refused in the patient's form (phone) | **Pass** | Both messages word for word at 390×844; weight 400 accepted, 500 refused; BMI **25.9** after 178/82; no sideways scrolling |
| T-05 Validate asks for every page | **Pass** | Both "Not opened yet" messages, then validates; a validated set validates at once; the missing-answer refusal still comes first |
| T-06 An auto-triaged set doesn't claim a review | **Pass** | Both greys read exactly as the plan says |
| T-07 Dates until admission, procedure until review complete | **Pass** | "Edit dates" after Complete review, procedure greyed, date saved and noted; no button at all once Admitted; Val Clinician refused |
| T-08 Pathway editor: window, message, card places | **Pass** | Both orange lines; a new step at the operation is −7/open 7; empty message boxes; Go's refusal; cards hold their places; date order on re-open |
| T-09 STOP-Bang's Snoring filled from the library | **Pass** | Fit → **No** (HQ), Medicine → **Yes** (HQ), neither Missing |
| T-10 The console's success banner floats | **Pass** | Notice bottom-left over the page; every switch row stayed on the same pixel |
| T-11 The patient's home says what is true (phone) | **Pass** | "One more short questionnaire" → after Stop, "Questionnaires before your operation" + STOPPED; the same after a reload |
| T-12 The PROMs report counts the right time points | **Pass** | One row, "30 days after discharge", suppressed; CSV heading "Time point"; all three refusals |
| R-01 A library question only once in an HQ | **Pass** | "This HQ already has a question with the ID snoring…" |
| R-02 The procedure's own rule | **Pass** | Greyed with "Can't change once the HQ review is complete"; the list opens on the un-reviewed Fit episode |
| R-03 Auto-triage history and worklist | **Pass** | History names "Low risk"; on the Auto-triaged list until **Checked**, then gone |
| R-04 Assessments | **Pass** | STOP-Bang finished → **0 (Low risk)**, "Confirmed by Cara Clinician on 22/12/2026, 22:37" |
| R-05 Documents on paper | **Pass** | The POA Summary's **Print** opens **Full POA**, the hospital's default; the PDF carries the patient on both pages and "Page 1 of 2" / "Page 2 of 2" |
| R-06 The Pathway card | **Pass** | Both questionnaire steps with their dates on MT S62R2 Path 2320 (and on round 1's episode) |

### The detail worth keeping

**T-02 / T-03.** *MT S62R2 Risky 2235* (a past difficult intubation, penicillin and latex allergies, Ramipril) went to
**Ready for review**, with the automatic note:

> Not auto-triaged by the rule “Low risk”: the answers have a red or amber flag. Review this HQ by hand.

The POA Summary, the **Full POA** document and `~/Downloads/Full POA - MT S62R2 Risky 2235 - 2026-12-22.pdf` all carry:

```
Previous problem with an anaesthetic
Anaesthetic problem: They struggled to get the tube in
Allergies: Penicillin (My face swelled up); Latex
Regular medicines: Ramipril (10 mg, Daily)
```

*MT S62R2 Fit 2240* (everything healthy) was **auto-triaged to Ready for admission** by "Low risk"; *MT S62R2 Medicine
2245* (snoring Yes, one Paracetamol) stayed **Ready for review**, so a regular medicine still holds auto-triage.

**T-04 (390×844).** Height **17** → *"Please enter a number at least 30 and at most 250."* and the form stayed on page 1.
Weight **400** was accepted (the limit), **500** → *"Please enter a number at least 1 and at most 400."*
`document.documentElement.scrollWidth` equalled `window.innerWidth` (390) on the home and on all three pages. After
178/82 the POA Summary reads **Patient reported BMI 25.9**. Staff's Fill in for the patient refuses the same 17 cm.

**T-05.** *"Look at every page before you validate. Not opened yet: Anaesthetics, Allergies and medicines."* → then
*"Not opened yet: Allergies and medicines."* → then it validated (22:42). Re-opening the validated set validated at once.
With the weight cleared, *"Some required questions have no answer yet."* came first.

**T-08.** EQ-5D-5L at −21/21 has no warning; at 28 → *"Stays open until 7 days after the operation, so an answer, or the
flag for no answer, may come too late."* A new questionnaire step switched to **the operation** became **−7, open for 7**
with no warning, and at 28 → *"Stays open until 21 days after the operation…"*. Changing the −21 step to −3 left its card
exactly where it was (measured: the EQ-5D-5L card's top stayed at 287 px). A message step opens with **empty** text and
email boxes (grey examples) and *"A message from {{hospital}}"* as the subject; saving it empty is refused with
*"Pathway, step 3: write the text message, the subject and the email."* On re-open the steps are back in date order
(EQ-5D-5L −21, the message −14, Oxford Hip +30). The pathway was left as Setup step 3 had it.

**T-10.** Switch rows before and after turning Observations off, measured in the page:
`Assessments 252, PROMs 303, Files 354, Observations 405, Care pathways 456` — identical afterwards, with the green
*"Observations is now off by default for Trust A"* floating at the bottom-left over the page.

**T-11 (390×844).** Before: heading **"One more short questionnaire"**, EQ-5D-5L, **Start**, *"Please answer by 11 Jan
2027."* After **Stop these questionnaires**: heading **"Questionnaires before your operation"**, the instrument marked
**STOPPED**, and *"These questionnaires have been stopped. If you change your mind, please contact the hospital."*
A reload shows the same and offers nothing to answer. (The form's row in the database is `opted_out`, reason "the
patient stopped these questionnaires".)

**T-12.** The page and the CSV both held exactly one row:

```
MT S62 procedure,2026-12-22,2026-12-22,Hospital A1,Oxford Hip Score,30 days after discharge,fewer than 5,…
```

Column 6 is **Time point**; EQ-5D-5L (21 days before the operation) is nowhere. Cara Clinician got *"Only super
clinicians and admins of the whole trust can see its PROMs."* with no boxes and no menu; Bea Author (Trust B) got
*"You don't have access to this hospital"*; a reversed range gave *"The “from” date must be on or before the “to” date."*
and no rows.

---

## Failures

None.

---

## Found while exploring

1. **STOP-Bang's BMI box has its own limits** (good). Typing `2837.4` — the BMI the old `bmiOf` would have made from
   17 cm and 82 kg — is refused with *"Between 5 and 150"* and the item stays **Missing**, so the fix's neighbour is
   guarded too.
2. **"No ASA grade" still needs a code first** (minor; round 1's exploring note 1, already in
   [pending.md](../../pending.md)). The warning tells the author to "choose No ASA grade if the answer doesn't matter",
   but on a new disclosure the **ASA grade** dropdown offers only I–VI; the *No ASA grade* radio appeared only after I
   added SNOMED 370218001 *Mild asthma*. Unchanged by this round's fixes.
3. **The Rules page can name a question by its old title for a moment** (cosmetic, new). Renaming the Yes/No question to
   *Do you have asthma?* and opening **Rules** straight away showed the warning naming *"Yes / No question"*; the
   Publish window and a later visit to Rules both named *"Do you have asthma?"*. It settles on its own.
4. **The BMI content type is disabled in the editor's Add content row** (not S62's). The **BMI** button is greyed with no
   tooltip saying why, on a page that has neither a height nor a weight question. Worth a word for whoever owns it; I
   couldn't use it to drive a Calculation's `bmi()` in the Preview.
5. **The episode page still fetches some things twice** (minor; round 1's note 4). On one load, `/episodes/{id}`,
   `…/hq`, `…/tasks` and `…/information` each went twice, all 200.
6. **The patient's invite link lands on the HQ, not their home.** After the HQ is sent, opening the old `/i/<token>`
   link shows *"Thank you … Your answers have been sent to the hospital"* with no way on to `/home` from that page.
   Not in the plan, and the PROMs message points at `/signin`, so it may be intended; noting it in case it isn't.

## Console and network errors

None. The console was clear of errors and warnings on every page visited (episode, POA Summary, document, editor, Rules,
pathway, console, PROMs report and the patient's pages). Of 65 `/api/*` requests watched, every one was 200/201/204; the
only 4xx/5xx anywhere were the deliberate refusals in T-07, T-08 and T-12.

## Hand checks for Rahul

- **Phone width in your own Chrome.** `resize_window` still reports success while `innerWidth` stays 1512, so **T-04 and
  T-11 were driven with the repo's Playwright Chromium at 390×844** (`e2e/.venv`) against the same local app, with real
  clicks and typing. Everything the plan asks for passed there, including the layout check.
- **The operating system's print sheet.** **Print** was pressed on the POA Summary and opened the hospital's default
  document (Full POA); the PDF itself was read from **Download PDF**. The OS print sheet wasn't opened.
- **A BMI from an impossible height that is already stored.** Still not reachable through the UI (the plan puts it out of
  scope); it rests on `observations.test.ts` and `questionTypes.test.ts`.

## GIF

`~/Downloads/S62R2-T03-poa-summary.gif` — the happy path from the Risky episode to its POA Summary and the Full POA
document (T-03). No failure GIFs: nothing failed.
