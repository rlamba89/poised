# S62 test report 1

**Summary: 18 passed, 0 failed, 0 blocked**

| | |
| --- | --- |
| Commit | `b898483` (`docs: S62's brief has no open questions`) |
| Working tree | clean apart from the session's own untracked `build-notes.md` and `test-plan.md` |
| When | 22 Dec 2026, 20:33 – 21:45 (Europe/London app, machine clock the same day) |
| URL | http://localhost:3000 (API :8080, evaluate :8090 `clinical@b898483d2956`) |
| Browser | Chrome, through Claude in Chrome, at 1512×805 desktop size |
| Phone size | Playwright Chromium at **390×844** against the same local app — see "Hand checks for Rahul" |

**Test data built for this round** (all through the UI, as the plan's Setup says):

- **MT S62 HQ 2035** — one Question Set *Your health*, three pages (Page 1, Anaesthetics, Allergies and
  medicines), the plan's eleven library questions plus the hand-made *Do you have asthma?*. Published as v1.
- Episodes at Hospital A1: **MT S62 Risky 2050**, **MT S62 Fit 2055**, **MT S62 Medicine 2057**,
  **MT S62 Phone 2110**, **MT S62 Path 2125**, **MT S62 Report 2135**.
- **MT S62 pathway** (EQ-5D-5L at the operation −21, open 21; Oxford Hip Score at discharge +30, open 28)
  and **MT S62 procedure** pointing at it, with *MT S62 HQ 2035* as its default HQ.
- Trust A console: **PROMs**, **EQ-5D-5L** and **Oxford Hip Score** turned **on** (Setup step 3). Observations
  was switched off and back on for T-10 and is **on** as it was found. Nothing else was changed.
- A throwaway draft HQ **MT S62 R01 2140** for R-01.

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 Publish and Rules warn about an unweighed question | **Pass** | Only *Do you have asthma?* is named; Publish still offered; warning goes once a disclosure weighs it |
| T-02 Risky → Ready for review, Fit auto-triaged | **Pass** | Risky and Medicine stay Ready for review; Fit auto-triaged by "Low risk"; Auto-triaged worklist holds Fit only |
| T-03 Allergy and intubation reach both summaries | **Pass** | Exact wording on the POA Summary, the document and the PDF |
| T-04 Impossible height refused in the patient's form (phone) | **Pass** | Both messages word for word; BMI 25.9 after 178/82; nothing cut off at 390 px |
| T-05 Validate asks for every page | **Pass** | Both "Not opened yet" messages, then validates; a validated set validates at once; the missing-answer refusal still comes first |
| T-06 An auto-triaged set doesn't claim a review | **Pass** | Both greys read exactly as the plan says |
| T-07 Dates until admission, procedure until review complete | **Pass** | "Edit dates" after Complete review, no button at all once Admitted, Val Clinician refused |
| T-08 Pathway editor: window, message, card places | **Pass** | Both orange lines; empty message boxes; Go's refusal; cards hold their places; date order on re-open |
| T-09 STOP-Bang Snoring filled from the library | **Pass** | Fit → No (HQ), Medicine → Yes (HQ), neither Missing |
| T-10 The console's banner floats | **Pass** | Notice bottom-left over the page; every switch stayed on the same pixel row |
| T-11 The patient's home says what is true (phone) | **Pass** | "One more short questionnaire" → after Stop, "Questionnaires before your operation" + STOPPED |
| T-12 PROMs report counts the right time points | **Pass** | One row, "30 days after discharge", suppressed; CSV heading "Time point"; all three refusals |
| R-01 A library question only once in an HQ | **Pass** | "This HQ already has a question with the ID snoring…" |
| R-02 Procedure's own rule | **Pass** | Greyed with "Can't change once the HQ review is complete"; free on the un-reviewed Fit episode |
| R-03 Auto-triage history and worklist | **Pass** | History names "Low risk"; episode sits on Auto-triaged with a **Checked** button |
| R-04 Assessments | **Pass** | STOP-Bang finished → **1 (Low risk)**, "Confirmed by Cara Clinician" |
| R-05 Documents on paper | **Pass** | POA Summary's Print opens **Full POA**, the hospital's default; the PDF carries the patient on both pages and "Page 1 of 2" / "Page 2 of 2" |
| R-06 The Pathway card | **Pass** | Both questionnaire steps with their dates on MT S62 Path |

### The detail worth keeping

**T-01.** The Rules page's yellow box read, word for word:

> Auto-triage ignores what patients answer to “Do you have asthma?”: it has no ASA grade, review flag or
> score, so every answer counts as low risk. Add one to a disclosure on it, or choose No ASA grade if the
> answer doesn't matter.

No library question was named. The same single line sat under **Before you publish (these don't stop it)**
in the Publish window, with **Publish** still offered. After a disclosure with *No ASA grade* was added the
box was gone from both places and v1 published.

**T-03.** The POA Summary, the **Full POA** document and the downloaded PDF all carry:

```
Previous problem with an anaesthetic
Anaesthetic problem: They struggled to get the tube in
Allergies: Penicillin (My face swelled up); Latex
Regular medicines: Ramipril (10 mg, Daily)
```

(The PDF was read out of `~/Downloads/Full POA - MT S62 Risky 2050 - 2026-12-22.pdf` by decoding its
ToUnicode maps; the header line and "Page 1 of 2" / "Page 2 of 2" are on both pages.)

**T-04.** Height **17** → *"Please enter a number at least 30 and at most 250."* and the form stayed on
page 1. Weight **400** was accepted (it is the limit), **500** → *"Please enter a number at least 1 and at
most 400."* `document.scrollWidth` equalled `clientWidth` (390) on every screen, so nothing overflowed.

**T-10.** Switch tops before and after turning Observations off, measured in the page:
`Assessments 267, PROMs 318, Files 369, Observations 420, Care pathways 471, …` — identical afterwards,
with the green notice floating at the foot.

**T-12.** The page and the CSV both held exactly one row:

```
MT S62 procedure,2026-12-22,2026-12-22,Hospital A1,Oxford Hip Score,30 days after discharge,fewer than 5,…
```

Column 6 is **Time point**. EQ-5D-5L (21 days before the operation) was not listed anywhere.
Cara Clinician got *"Only super clinicians and admins of the whole trust can see its PROMs."* with no
boxes and no menu; Bea Author got *"You don't have access to this hospital"*; a reversed date range gave
*"The “from” date must be on or before the “to” date."* and no rows.

---

## Failures

None.

---

## Found while exploring

1. **"No ASA grade" can't be chosen on a disclosure that has no code** (minor, fix 1's own advice).
   The Rules/Publish warning tells the author to "choose No ASA grade if the answer doesn't matter", but on
   a new disclosure the **ASA grade** dropdown offers only I–VI and there is no *No ASA grade* anywhere.
   The radio appears only once a SNOMED or ICD-10 code is on the disclosure (`OutputEditor` draws it inside
   the ASA-guide box, which is hidden while the guide is empty). To clear T-01's warning I had to add
   SNOMED 370218001 *Mild asthma* first. An author following the warning literally reaches a dead end.
2. **The plan's "Anaesthetist summary" isn't on Hospital A1's menu in this database** (not a product fault).
   Trust A already has its own document templates, so Preopsis's three aren't offered: **Documents** lists
   *Full POA (default)* and *PROMs letter* only. T-03 step 4 was done with **Full POA**, which shows the same
   lines. Worth a word in the plan so the next tester isn't puzzled.
3. **An out-of-range number is reported as a missing answer** (cosmetic). On the clinician's Validate, a
   height of 29 shows the per-question *"Please enter a number at least 30 and at most 250."* but the banner
   at the top reads *"Some required questions have no answer yet."* — the question does have an answer, it is
   just out of range.
4. **The episode page fetches some things twice** (minor). On one load of an episode, `/episodes/{id}`,
   `…/hq`, `…/tasks` and `…/information` each went twice (all 200). No errors, just extra round trips.
5. **Boundaries hold on staff's side too.** On the clinician's Validate: 29 and 251 refused, 30 and 250
   accepted; the weight's 1–400 behaves the same. Good: the fix isn't only in the patient's form.
6. **Odd input is handled.** An allergy of `  Shellfish 🦐 & nuts <b>bold</b> ĄĆŻ` comes back on the POA
   Summary with the HTML shown literally (escaped, not rendered), the emoji and the Polish letters intact and
   the leading spaces trimmed in the disclosure line; the "Changed by the clinician" line keeps them. The
   repeating-group brackets held with a second answer: `Allergies: Shellfish 🦐 & nuts <b>bold</b> ĄĆŻ
   (Swelling only)`.
7. **Another hospital's URL** gives *"You don't have access to this hospital"* with a **Choose a hospital**
   link, not a 404 page as T-07 step 7 words it. Nothing of Hospital A1's is shown, so the behaviour is right;
   only the plan's wording differs.

## Console and network errors

None. Console was clear of errors and warnings on the episode, POA Summary, document, editor, Rules,
pathway and report pages (only Vite's `[vite] connected.` and React's DevTools notice). Every `/api/*`
request seen returned 200; the only 4xx/5xx were the deliberate refusals in T-07, T-08 and T-12.

## Hand checks for Rahul

- **Phone size in your own Chrome.** The Claude-in-Chrome window would not shrink: `resize_window` reported
  success but `innerWidth` stayed 1512 for 390 and for 800, so **T-04 and T-11 were driven with the repo's
  Playwright Chromium at 390×844** (`e2e/.venv`) against the same local app, with real clicks and typing.
  Everything the plan asks for passed there, including the layout check. If you want them in Chrome itself,
  it is a five-minute repeat.
- **The real print dialog.** **Print** was pressed on the POA Summary and opened the hospital's default
  document (Full POA); the PDF it makes was inspected from **Download PDF**. The operating system's print
  sheet itself wasn't opened.

## GIF

`~/Downloads/S62-T03-poa-summary.gif` — the happy path through the Risky episode's POA Summary, showing the
anaesthetic problem, the two allergies and the regular medicine (T-03). No failure GIFs: nothing failed.
