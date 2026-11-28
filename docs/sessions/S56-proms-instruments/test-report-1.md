# S56 test report 1

**20 passed, 2 failed, 0 blocked** (16 cases + 6 regression checks).

- **Environment:** `7ddc513` with S56's work uncommitted (working tree not clean, as expected before verification). Tested 28 Nov 2026, 15:22–15:55 IST, at http://localhost:3000 (API :8080 up), in Chrome through Claude in Chrome at desktop size (no phone-size cases in S56).
- **Start state:** checked in the database before starting: Trust A, A1 and A2 had empty settings. **End state:** Trust A is back to every PROMs row Off, both hospitals on Follow trust, and no licence notes. The trust row now holds explicit `feature.proms: false` and `instrument.oxfordKnee: false`, which means the same as the defaults.
- **Test data left behind** (all made up):
  - `MT S56 1530 Recovery at 7 days`: a check-in, v1 published and v2 draft;
  - `MT S56 1535 Clinician test`: a check-in, v1 draft, with its set's audience set to Clinician;
  - `MT S56 1600 Regression HQ`: an HQ, v1 published;
  - the patient `Mt S56Smith1605`, with one episode at Hospital A1.

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 Licence notes in the console | Pass | Saved line, trust cell, "Follows the trust" in both hospitals; A2's own note, then Follow trust; it all survives a reload. |
| T-02 Opt A1 in; the PROMs page | Pass | PROMs link shown. EQ-5D-5L and Hip: A1 Yes, A2 No, with Preview. Knee shows "No hospital has opted in". The licence note shows at both hospitals. "No check-ins yet." |
| T-03 EQ-5D-5L against the published examples | Pass | 21111 → 0.968, 70/100; 32432 → 0.613; 55555 → −0.567; 11111 → 1.000; 21345 → 0.120. "Nothing is saved" badge; no Complete button. |
| T-04 Leave an answer out | **Fail** | Steps 1–2 pass. Step 3: typing 101 shows no SurveyJS error, and the result keeps the **previous** value ("Health today 50 out of 100") while the box says 101. See F-2. |
| T-05 Oxford Hip preview | Pass | Wording as in the plan; 48, 0, 27; without Q7: "Score: Incomplete", "Not answered: Question 7". |
| T-06 Knee refused until opted in; hospital override | Pass | Red refusal; then A1 No (its Off wins), A2 Yes; Q1 and Q3 wording right; 48. With A2 Off too, refused again. Put back afterwards. |
| T-07 Expired licence only warns | Pass | Console shows an orange "Until 1 January 2020" and Expired in all three cells. The PROMs page shows "…(expired)" and "Licence date passed: still in use", A1 still Yes. Preview works. |
| T-08 Build and publish a check-in | Pass | Drawer text as planned; "Check-in: for patients only" badge, no Rules button. Published with three questions and a Calculation. The list has the Check-in badge; the PROMs page lists it (Every hospital, 1, Published) and its link opens the editor. |
| T-09 A check-in refuses clinician-only content | **Fail** | Go refuses both cases (422, with the right messages), but the Publish window shows **no problem at all**. It stays open with Publish enabled. See F-1. |
| T-10 A check-in is never an HQ | Pass | Not offered in New episode, Procedures' Default HQ or Settings' Default health questionnaire. The Demo HQs are offered in all three. |
| T-11 Another trust can't see the check-in | Pass | Not in Bea's list. The editor URL shows "Questionnaire not found.". No PROMs link and no New check-in. Her `…/proms` shows "PROMs aren't switched on for this trust…". |
| T-12 Wrong roles | Pass | Cara and Sue: no PROMs link, no New check-in; `…/proms` shows "Only super clinicians and admins of the whole trust can see its PROMs." |
| T-13 Trust admin | Pass | Ada's PROMs page matches Alex's, licence notes included. Settings shows the opt-ins read-only ("Set by Preopsis's platform admin") and no licence fields. |
| T-14 PROMs off for the whole trust | Pass | PROMs link and New check-in gone. The URL shows "PROMs aren't switched on…". Check-ins still listed with their badge, and they open. |
| T-15 Reload, deep links, Back | Pass | Reload empties the preview. Back and ← PROMs both go to the PROMs page. Preview URLs open directly. |
| T-16 Licence note edge input | Pass | Holder only shows "No end date" (leading and trailing spaces trimmed; emoji kept). Date only shows "Holder not noted". Both empty → None. Clear → None. `maxlength=200`. |
| R-1 New Questionnaire | Pass | Rules button; 2 default rules stored; publishes (window shows the auto-triage line). |
| R-2 Feature opt-ins still work | Pass | Files Off at A2: an A2 episode has no Files card; an A1 episode does. The switches list no licence notes. |
| R-3 New episode at A1 | Pass | Created with Demo pre-op HQ v1; the episode page and POA Summary open, with no console errors. |
| R-4 Download PDF | Pass | `Full POA - Mt S56Smith1605 - 2026-11-28.pdf` downloaded: a valid PDF, 2 pages, DejaVu Sans fonts only. |
| R-5 Settings saves a normal setting | Pass | Phone saved ("Trust A's settings were saved."). The stored opt-ins and licence notes were untouched. Put back to the default. |
| R-6 New trust form | Pass | Shows the seven opt-in checkboxes and no licence notes. |

## Failures in detail

### F-1 (Minor, but the worst found): the Publish window never shows a check-in's refusal (T-09)

Go's guard works and nothing is published. But the author gets no message, and Publish stays enabled.

**Steps** (signed in as Alex Author, Hospital A1):
1. Questionnaires → **New check-in** → name `MT S56 1535 Clinician test`, any description, **Save**.
2. **Add Question Set** → **Add Page** → **Yes / No**. In Settings, switch on **Clinical**.
3. Press **Publish**, then **Publish** in the window.
4. Cancel. Switch Clinical off. Open Question Set 1 and set **Who is it for?** to **Clinician**. Publish again.

**Expected:**
- step 3: the window lists "“Staff only: wound checked?” is for clinicians only. A check-in is for patients…";
- step 4: it lists "This Question Set is for clinicians. A check-in is for patients only…".

**Actual:** both times the window just stays as "Publish version 1?" with Cancel and Publish, with no problem list and no error. Pressing Publish again does the same.

- **Network:** `POST …/questionnaires/6077a888-…/publish` returns **422** each time. Its body has the right `problems`, e.g. `{"set":"Question Set 1","message":"“Staff only: wound checked?” is for clinicians only. A check-in is for patients: make it a patient question or remove it."}`. I read the body by sending the same request with `fetch` from the page.
- **Console:** no errors.
- **URL:** `/o/…fa/h/…0a/questionnaires/6077a888-1f1d-4cdb-891b-b3bc9a54eeda`.
- **Likely cause** (from reading, not changing, `apps/web/src/features/editor/PublishModal.tsx`): on a 422 with problems, `publish()` calls `setRefused(body.problems)` and then `onOpen()`, which fetches the key problems again. When those arrive, the `useEffect` on `freshProblems` runs `setRefused([])`. So Go's check-in problems are wiped as soon as the (unchanged, empty) key problems come back. They aren't key problems, so the browser's own `publishProblems` doesn't list them either.
- **GIF:** `~/Downloads/S56-T09.gif`.

### F-2 (Minor): an out-of-range "Your health today" leaves the old value in the result, with no error (T-04 step 3)

**Steps** (Alex, `…/proms/eq5d5l`):
1. **Start again**. Answer ANXIETY / DEPRESSION (any).
2. Type **50** in Your health today and Tab away. The result shows "Health today 50 out of 100".
3. Select the box's text, type **101**, and Tab away.

**Expected:** SurveyJS says the value is too big, and the result never shows 101.

**Actual:**
- No error appears under the box. `aria-invalid` is false and there's no error box in the DOM.
- The result still says **"Health today 50 out of 100"** and no longer lists it under "Not answered", while the box shows 101.
- Changing another answer afterwards keeps the 50 (e.g. Profile 12312, Index 0.835, Health today 50).

The result is showing a number the box no longer holds. That is a wrong number on screen, which manual test focus 3 rules out. It never shows 101, so that half of the expectation holds.

Related:
- With no earlier value, 101 gives "Health today: Incomplete" and "Not answered: Your health today", with no hint that it's out of range.
- **72.5** does the same ("Not answered").
- **−5** can't be typed (the box drops the minus sign, giving 5).

Nothing is saved in S56, but S57 puts this form in front of patients.

- **GIF:** `~/Downloads/S56-T04.gif`.

## Found while exploring

1. **Create new version works on a check-in while PROMs are off for the whole trust.** It made v2, a draft that is still a check-in with no Rules button. This is consistent with "existing check-ins still open", but Rahul may want to decide whether a v2 can then be *published* with PROMs off. I didn't publish it. The API's New check-in is correctly refused then (403 "PROMs aren't switched on for this trust, so it can't have check-ins…").
2. **The check-in editor offers Clinical Summary, Ready-made score, Signature, Admissions and others on the Add bar.** Publish would refuse the clinician-only ones (once F-1 shows that). A new **Calculation** comes with **Clinical** on and a purple CLINICIAN badge, and is accepted, as planned. Each page header still says "Clinical Page". These are cosmetic, and could confuse someone building a patients-only form.
3. **The licence note form doesn't submit on Enter** in the holder or date box; you must press Save. (Cosmetic.)
4. **Column widths differ between the PROMs page's instrument cards**: "Opted in" sits at a different place in the EQ-5D-5L table than in the Oxford tables. The console's Licence notes columns also shift width as notes are added or cleared. (Cosmetic.)
5. **The success line after saving an empty note says "…licence for Trust A saved."**, where Clear says "…cleared." That's fine, just different wording for the same result.
6. **The Description in the New check-in drawer is a textarea**, so Enter adds a new line rather than saving. This is the same as New Questionnaire.
7. **Bea (Trust B):**
   - `GET /api/o/<Trust A>/proms` and `…/proms/eq5d5l` → 404 "Trust not found.";
   - her own `…/proms/eq5d5l` shows the same "PROMs aren't switched on" refusal as `…/proms`.
8. **Ada's Settings save** (R-5) left the opt-ins and licence notes alone, checked in the database.
9. **The health questionnaire dropdowns** (New episode, Procedures, Settings) hold about 6,000 options from earlier e2e runs. Opening one briefly made the Chrome extension lose its tab, so I had to reopen the tab. This is test-data clutter and doesn't affect S56.

## Console and network errors not tied to a case

None. The console showed no errors on the PROMs page, the previews, the editor, the episode page or the POA Summary. The only 4xx responses were the expected ones: T-09's 422s, my own replays and T-11's 404s.

## GIFs

All in `~/Downloads/`:
- `S56-T03.gif`: the happy path, the EQ-5D-5L preview against the published examples (with T-04's first steps);
- `S56-T04.gif`: F-2, the 50 → 101 stale result;
- `S56-T09.gif`: F-1, Publish refused with nothing shown.
