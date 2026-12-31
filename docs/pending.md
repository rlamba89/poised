# Pending items

State on 1 Oct 2026. Plans: [plan-redesign.md](plan-redesign.md), [plan-features.md](plan-features.md) and, next, [plan-workflow.md](plan-workflow.md) (the episode workflow, which comes before the items below). Requirement IDs refer to [requirements.md](requirements.md).

## 1. Blocking now

Nothing. The episode workflow ([plan-workflow.md](plan-workflow.md)) is built and committed.

**After a full disk:** if Postgres won't start and logs `bogus data in lock file`, remove the stale lock and recreate the container. The data is safe in its volume:

```sh
docker run --rm -v sj-demo_dbdata:/data alpine rm /data/postmaster.pid
docker compose up -d --force-recreate db
```

## 1a. Episode workflow: next items

- **POA Summary sections not built yet:**
  - Audit log and Work plan
  - comments per section
  - Observations, Investigation results, Assessments
  - Files, and Send to EPR
  - hospital-reported BMI
  - ~~a suggested ASA from disclosures~~ *Built in S39 (with its reasons, both tabs).*
- **Statuses:** recovery (C9) is not built yet. *Admitted, discharged and cancelled: S20. Archived: S22.*
- **Patients:**
  - accounts, and invitations by email or SMS
  - patient search
  - Short HQ
- ~~**Re-opening:** a review can't be re-opened after it is complete.~~ *Built in S20 (super clinicians, with a reason).*
- ~~**Two simultaneous episode PATCHes can overwrite each other's ASA grade**~~ *Fixed in S20 by the episode revision, with the related wrong-status 409 below.* (found by S02a's verification, 9 Oct; older than S02a).
  - S02a's guard covers only the status. The handler still fills the fields a PATCH didn't send from the row it loaded, so of two PATCHes in the same milliseconds (Nurse ASA and Anaesthetist ASA), the last empties the other's grade.
  - **Fix:** an UPDATE that sets only the fields sent (`sqlc.narg` with `coalesce`), or a revision on the episode row. Details in [S02a verify.md](sessions/S02a-answer-revisions/verify.md) item 2.
  - **Related (S02a verification 2, finding 5):** the PATCH 409 says "This episode changed since you opened it", but it compares with the status the request loaded a moment earlier, not the one the user's page loaded. A stale POA Summary page isn't detected. A revision on the episode row would fix both, and make the message true.
- **A save whose response is lost can make the tab conflict with itself** (found by S02a's verification, 9 Oct).
  - **How it happens:** the server commits an answers save, but the browser gets a network error. The saver keeps the old revision, so the tab's next save gets a 409, and the user sees "changed somewhere else" though no other tab exists.
  - **Not silent:** the message and Reload show, and Reload shows what was saved.
  - **Fix when it matters:** after a failed save, read the set's current revision and data, and carry on if the server already has this tab's answers. Details in [S02a verify.md](sessions/S02a-answer-revisions/verify.md) item 3.
- **An answers save's 409 can give the wrong reason** (found by S02a's verification, 9 Oct; low).
  - **How it happens:** if the patient submits on another device, or another clinician completes the review, while a save is in flight, that save says "changed somewhere else" instead of "already sent" or "review complete".
  - **Why it's low:** it's still a 409, and Reload shows the truth.
  - **Where:** `patient.go` and `validation.go` pick the message from the episode as loaded at the start of the request.
- **Before C1: after a panic, the recover middleware sends headers the handler had already set** (found by S02's verification, 8 Oct).
  - `recoverPanics` writes the 500 without clearing `w.Header()`, so a cookie set before a panic would go out with the error.
  - No handler can do that today: both cookie handlers write straight after `SetCookie`. Fix it test-first before the Cognito session code (C1). Details in [verify.md](sessions/S02-workflow-route-tests/verify.md) item 3.
- ~~**Complete review isn't checked on the server** (found by S02, 8 Oct). `POST …/complete-review` succeeds while the episode is Ready for review, even if no Question Set is validated. Only the browser disables the button until every visible set is validated. Enforce it on the server in C6, where the `evaluate` Lambda can work out which sets are visible.~~ *Done in [S44](sessions/S44-server-checks/build-notes.md): Go asks the evaluate service which sets are shown for the answers that count now, and refuses (409) while one has no validated copy; if the service can't be reached it's allowed as before, with an `EVALUATE_FAILED` line.*

## 2. Waiting on input

| Item | Detail |
| --- | --- |
| Real HJE Full HQ export | Today's copy has only Question Sets 1–4, transcribed from screenshots, with no disclosures. Run `tools/export-hq.js` in the incumbent's authoring tool and import the file with `go run ./cmd/import-hq` to get all 11 sets and their disclosure codes (EXP-04). |
| When should "The HQ's rules suggest: …" show? (S43, verification 1, finding 5) | Built to show always, as a record of what the rules suggested; an admitted, cancelled or archived episode still says e.g. "The HQ's rules suggest: Ready for POA". Options: (a) **recommended:** only before admission, and not once cancelled or archived; (b) only until the episode reaches or passes the suggested status; (c) always, as now. A one-line change in `StatusControl.tsx` either way. *Answered 27 Oct (Rahul): Until the episode reaches or passes it → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).* |
| ~~The anaesthetist's ASA grade cleared after Ready for admission (S43, verification 2, finding 1)~~ | The requirement is checked only on a move *into* Ready for admission. Once there, the grade can still be cleared on the POA Summary (the episode PATCH accepts it), and **Admit** is then still offered and accepted; the red requirement line shows, but nothing stops it. Archive then un-archive also restores Ready for admission unchecked (builder's decision 3). And if such an episode is then cancelled, the Undo back to Ready for admission is greyed out while a cancelled episode's grade can't be added, so the cancel can't be undone. Seen in the browser on 27 Oct (episode `48304c87…`, the grade put back after). Options: (a) **recommended:** refuse clearing the anaesthetist's grade while a rule requires it and the episode is at Ready for admission or later (one check in `updateEpisode`); (b) also refuse **Admit** while the requirement is unmet; (c) leave it: clearing the grade is a deliberate act and the red line says why. *Answered 27 Oct (Rahul): Never changed or cleared; a history of grades → S44b.* **Done in S44b (27 Oct):** the grade is a history; nothing changes or clears it, and the only counting grade can't be marked entered in error at Ready for admission or later while a rule requires it, so Admit can't be reached without one ([build notes](sessions/S44b-asa-grade-history/build-notes.md)). |
| ~~Re-adding the anaesthetist's grade that already counts (S44b, test report 1, exploring note 1)~~ | Built to accept it (with a reason, as any re-grade), e.g. a second anaesthetist agreeing; the note reads "Anaesthetist ASA grade confirmed as 3: <reason>". Options: (a) **recommended:** keep it (a confirmation is worth recording); (b) refuse a grade equal to the one that counts (422). *Settled 28 Oct (Rahul): allow it, as built.* |
| Saved option lists: copied or linked? | Built as copies: a question keeps its options when the list changes, which protects stable IDs (OPT-02). Confirm that's what's wanted. *Answered 27 Oct (Rahul): Keep copies.* |

## 3. Small gaps in what's built

### From S73's build (30 Dec; [build notes](sessions/S73-clinical-records/build-notes.md); none blocking)

- **The blood tests' ranges and hard limits are made up for testing** (`internal/observation`'s
  `defaults`, S73 answers 1 and 2): haemoglobin, white cells, platelets, HbA1c, ferritin, sodium,
  potassium, urea, creatinine and eGFR, with a usual range for men and one for women on haemoglobin,
  ferritin and creatinine. **A clinician must confirm every figure before go-live** — one more item
  for S68's clinician's checklist, beside S46's vital-sign ranges and the library's disclosures.
- **The display units are the UK's stored ones.** Only glucose and temperature are country config
  (`GLUCOSE_UNIT`, `TEMPERATURE_UNIT`; A-20); a country that reports haemoglobin in g/dL or
  creatinine in mg/dL needs its own config value and a conversion, as S46 left for glucose.
- **A document's table that fits a page but not the space left on it is moved whole by React-PDF**
  (`paper.ts`): a unit between `FITS_ON_A_PAGE` (45 lines) and a page's real capacity (about 57 on
  A4) asks its `Keep` for its `lead` only, so the page before it can end on a heading. No real
  clinical record reaches it (a box has at most twelve rows), and the Corrections table is either
  short enough or far longer, so nothing today is affected; S74's trust-made boxes could be, and the
  fix is for the `Keep` to reserve the whole unit in that band.
- **The POA Summary's Clinical records section shows the last three columns**, the same as a
  document's, rather than the whole table. The episode page's card is where every column is read.
- **A column's heading is the earliest time in it.** Entries of one day that share a column (old
  readings taken one by one) are headed with the first of them; each value's own time is in its
  history. Deliberate entries of one day join a column the same way while no line repeats.

### From S74's build (31 Dec; [build notes](sessions/S74-trust-record-boxes/build-notes.md); none blocking)

- **Mantine's error colour fails the contrast check everywhere, not only on one page.** A field's
  error text is `red.6` (`#fa5252`) on white at 12 px — **3.28:1**, under WCAG 2.2 AA's 4.5:1 (axe,
  on S74's Clinical record boxes form; no other page happened to show a field error while the axe
  journey ran, so S67 never hit it). S74's form draws its own message in `red.8` (about 5.9:1).
  **Recommended:** set `--mantine-color-error` to `red.8` in `apps/web/src/theme.ts`, which fixes
  every form at once; it changes nothing but the shade. *For Rahul.*
- **A document's table row taller than a page now wraps** (`paper.ts`'s `tableRowLines`,
  `DocumentPdf.tsx`): a trust's text line holds 2,000 characters, and a row drawn whole would have
  been moved to a page it didn't fit and the rest lost. **The other half of S73's `Keep` note is
  still open:** a unit between `FITS_ON_A_PAGE` (45 lines) and a page's real capacity (about 57 on
  A4) asks its `Keep` for its `lead` only, so the page before it can end on a heading. Cosmetic.
- **A trust's own default ranges, limits and choices are made up for testing**, as Preopsis's are:
  the seed's "MRSA screening" box and its CRP line on Blood results. Nothing for a clinician to
  confirm (they are a trust's own), but nothing in them is clinical advice either.
- **Lines a trust adds to one of Preopsis's boxes are the whole trust's**, never one hospital's
  (the builder's decision, S74). If a trust ever needs one hospital's own extra blood result, it
  makes a box of its own for that hospital. Say if that isn't enough.
- **A trust's line is never read by a score, an assessment or a rule** (the brief), kept honest by
  `TestATrustsLineIsNeverOneOfOurs`: a line's id is always `x` + a uuid, and no kind of ours begins
  with "x". A trust that wants its own line to feed a score needs a later session.

### From S74's test reports (31 Dec; report 2 passed 15 of 15, none blocking)

- **A server refusal on the *entry* form doesn't clear when the value changes** (report 2, exploring
  1). "Date taken: the date can't be before the patient's date of birth." stays until the next save,
  even once a good date is typed; what was typed is kept and the next save is judged afresh. The
  **box** form was fixed this way in round 1 (it clears on any change); the entry form wasn't, to keep
  a clean report clean. Cosmetic.
- **Focus doesn't follow a control that moves or disappears** (report 2, exploring 2 and 3): **Add a
  box** opens the form but leaves focus on `<body>` (the next Tab lands just above the form), and
  **Move Result up** leaves focus on the button at that spot, which is now another line's — pressing
  Enter twice moves two different lines. The lines editors of S54's document templates and S60's care
  pathways do the same, so it is worth **one pass over all three** rather than a patch on one.
- **A correction's table redraw takes a moment** (report 2, exploring 6): reading the table in the
  same instant as **Save correction** can still show the old value; it refreshes itself. Timing only.
- **Hand check for Rahul: 200% browser zoom, and whether staff pages should fit 320 px.** The tester's
  Chrome can't resize its own window or zoom the page, so both rounds marked T-16 step 2 **Blocked**;
  headless Chromium measured the same app instead — at **200%** (756 CSS px) nothing is cut off on
  the Clinical record boxes page or an episode's Clinical records card, and at **320 px** the boxes
  page scrolls sideways (scrollWidth 541), as Procedures (888), Document templates (580), Care
  pathways (457) and Settings (393) already do. **Whether a trust's admin pages should fit a 320 px
  window at all is Rahul's call**, and not an S74 fault either way.

### Found around S73 but not S73's (30 Dec; test report 1's exploration, and its last `make e2e`)

- **J10's publish check times out about once in a full `make e2e` run** (test-only):
  `test_two_clinical_summaries_from_the_editor_to_the_poa_summary` asserts the Publish dialog's
  problems while it still says "Checking the Question Sets…", which is the evaluate service
  answering more slowly than the 15-second expect timeout near the end of a 20-minute run. It passes
  on its own every time (checked twice on 30 Dec). Fix: wait for the dialog to stop checking before
  reading its problems, as the other publish assertions do.
- **The Assessments card's "Confirmed by …" line fails the contrast check** (S47/S48;
  `data-testid="assessment-confirmed"`): green #2f9e44 on white at 14 px is 3.44:1 where WCAG 2.2 AA
  wants 4.5:1. It is the episode page's **only** axe violation (S73 test report 1, finding 4), so
  S67's accessibility work is one colour away from a clean page. Mantine's `green.8` or darker would
  do it.
- **With Clinical records off, a confirmed assessment still shows its "Hospital BMI" source badge**
  beside an empty BMI box (S47/S49; seen on STOP-Bang). Nothing of the patient's is shown; the badge
  should go with the value.

### From S67's build (29 Dec; [build notes](sessions/S67-accessibility-phones/build-notes.md); none blocking)

- **An HQ's own Question Set and a PROMs section can carry the same name.** The Oxford Hip Score
  reads "Your hip" to the patient, and `e2e/data/hip-hq.json` has a Question Set called "Your hip",
  so the patient would see two cards with one name. Names are unique nowhere in the product, so this
  is allowed; the journeys tell the two apart with the `hq-sets` and `hq-proms` boxes.
- **The authoring tool isn't covered by the accessibility check.** Rahul's answer (29 Dec) holds it
  to "works by keyboard" only, so `features/editor`, the Rules page and the Preview are left out of
  the axe journey. If the editor ever reaches more than a few trained authors, add them.
- **The accessibility statement has four blanks only Rahul can fill in** (where it is published, the
  contact route and how fast we answer, the dates, and the line about an independent test), and
  nothing in the app shows it yet ([accessibility-statement.md](accessibility-statement.md)).
- **One axe rule is excluded, in one place, and the statement says so:** Mantine draws a dropdown's
  options in a scrolling box whose items carry no `tabindex`, because the combobox keeps the focus
  and names the active option (`aria-activedescendant`). The exclusion is written in `e2e/axe.py`'s
  one call with its reason, and the keyboard-only hand check is what really checks a dropdown.
- **The copyright line of a PROMs instrument is still not printed on the patient's form** (already a
  go-live item below, "From S56's build"). With the official name no longer on the patient's pages
  (S67), it is worth doing with the licences.
- **Checks S67 asks Rahul to make by hand:** VoiceOver on the patient's form, a real phone, real
  Safari printing, the rule under a PDF title against a "y" on paper (a unit test holds the gap
  against the font's own metrics, but nobody has looked at a printed page), and one pass with
  **Chrome's own zoom control** at 200 % (test report 1 did it as a halved CSS viewport in
  Playwright, because the extension could not set the browser's zoom).
- **The staff top bar scrolls sideways in a narrow window, or past about 175 % zoom, instead of
  reflowing** (test report 1, exploring): the name, role badge and Sign out are sticky at the right
  edge and the section links slide under them, so a link can be partly hidden. It is deliberate (S08
  test report 2; S65 test report 1, finding 1: Sign out was off the screen), it keeps every control
  reachable, and no patient sees it - the **accessibility statement** now names it as a known gap
  rather than promising otherwise. Making it wrap is a later choice, not a fault to fix quietly.
- **`make e2e` can lose one journey to the local database's size.** J9's `page.goto` of an episode
  page timed out after 30 s in S67's first full run and passed on its own straight after; nothing in
  S67 touches how that page loads, and the same shape is noted under S62's verification and S64's
  round 4.
- **A network may ask for only 10 sign-in links an hour** (PAT-11) and one `make e2e` uses several,
  so two runs in the same hour can refuse one. `curl -X DELETE
  http://localhost:3000/api/qa/rate-limits` clears the count (capture mode only); it is written in
  [e2e/README.md](../e2e/README.md) and in S67's test plan.
- **The accessibility check is only as good as the moment it reads the page.** `e2e/axe.py`'s
  `settle` waits for ten still frames in a row, which is what keeps a half-drawn dialog from being
  read as grey on grey; if a new page animates some other way, read a failure's Playwright trace
  before believing the colours it reports.
- **axe cannot see a colour SurveyJS draws a pseudo-element behind** (test report 1, F2: eleven nodes
  on Validate come back *incomplete*, not failed). `apps/web/src/globals.test.ts` holds the colours
  we write by hand; anything SurveyJS itself colours is still only covered by eye.

### From the fixes after S67 (30 Dec; not blocking)

- **A journey's made-up NHS number can already be in the database** (`nhs_number()` in `e2e/support.py`: six random digits, with no look-up). J3 failed once in a full run with "The details don't match", because its number was a journey's patient from 27 October; the local database holds 512 such patients. Rare, and a re-run passes. The fix is to draw again when the trust already has the number.

### From S67's test reports (30 Dec; [report 1](sessions/S67-accessibility-phones/test-report-1.md), [report 2](sessions/S67-accessibility-phones/test-report-2.md); none blocking, none new in S67)

- **An episode page reads itself twice on every load** (both reports): two `GET …/episodes/{eid}` and
  two `…/hq`, all 200, so two audit rows per view. The same shape as the staff pages' double fetch
  below (React's development double effect); check it in a production build before chasing it.
- **Pressing Back inside a form that opens in the page drops the focus to the body** instead of
  giving it back to the control that opened the form (the status dropdown, Add comment, Re-open HQ
  review). The mirror image of S67's `autoFocus` fix, and the same one-Tab cost. Cosmetic.
- **A very long unbroken word makes one card scroll sideways:** a General note with a 120-character
  run of letters gives that card `scrollWidth` 1000 against `clientWidth` 926. The **page** doesn't
  scroll, so it isn't the Reflow failure WCAG 1.4.10 is about, and no real clinical note does it.
  Cosmetic; an `overflow-wrap` on the note would end it.
- **SurveyJS's empty-list text tells a keyboard user to click.** The patient's "Your allergies" and
  "Medicines you take regularly" read *"Click the button below to add a new entry."* when empty. It
  is the library's own string; overriding it is a translation entry, not a code change.
- **The Episodes table scrolls sideways at 320 px and 390 px** (`scrollWidth` 885 either way), as it
  does at 200 % zoom. A data table is an explicit exception to WCAG 1.4.10 Reflow, and the episode
  page and the POA Summary reflow in full at both widths. Nothing to fix; paging or a card layout for
  the list is a later choice.
- **A full `make e2e` leaves Hospital A1 with no PROMs opt-ins.** The journeys set and clear trust and
  hospital settings as they go, so PROMs, EQ-5D-5L and the Oxford Hip Score must be switched on again
  before testing anything PROMs. Worth knowing for every tester, not only S67's.

### From S67's verification (30 Dec; [verify.md](sessions/S67-accessibility-phones/verify.md); none blocking)

- **A filled button's *hover* colour still misses AA.** S67's ink table in
  `apps/web/src/theme.ts` overrides `--mantine-color-<c>-filled`, `-text`, `-light-color` and
  `-outline`, but **not `--mantine-color-<c>-filled-hover`**, which Mantine still derives as the
  shade above the primary one. Read from the running app: orange hover `#e8590c` is **3.58:1** on
  white, yellow `#f08c00` **2.48:1**, green `#2f9e44` **3.45:1**, teal `#099268` **3.95:1** (red
  `#e03131` scrapes 4.51:1; blue, grape, grey and brand pass comfortably). Two filled buttons on
  pages held to AA use one of them — **"Create anyway"** (orange,
  `apps/web/src/features/episodes/NewEpisodePage.tsx:235`) and **"Save anyway"** (yellow,
  `apps/web/src/features/episodes/ObservationsPanel.tsx:110`) — so white-on-colour drops below
  4.5:1 while the pointer is on them. **Nothing regressed:** before S67 both failed at rest *and*
  on hover; S67 fixed the rest state only. axe reads a page at rest and `globals.test.ts` reads
  `globals.css`, so neither can see it. *Fix:* add `-filled-hover` to the ink table (a shade or two
  darker than the ink, so the button still lifts on hover) and extend `globals.test.ts` or a small
  theme test to the hover token.
- **The number box's `spinbutton` role was not looked at in C10's accessibility review.** S67's
  brief names it under "What exists today" and the answer of 14 Nov (below, "For Rahul / C10
  accessibility") was "keep it; check it in C10's accessibility review" — S67 *is* that review, and
  neither the build notes nor the test reports say what was concluded. `lib/numberBoxes.ts` still
  leaves every number answer an `<input type="number">` (so a screen reader announces a spin button)
  while suppressing Up/Down. It belongs with **T-20, the VoiceOver hand check**: whoever runs that
  should say whether the announcement misleads, and the answer go here.

### From S64's build (24–27 Dec; [build notes](sessions/S64-retention/build-notes.md); none blocking)

- **The retention period is one number for the whole trust, and the clock doesn't know the
  patient's age.** The NHS Records Management Code keeps **children's and young people's records
  until their 25th birthday (26th if they were 17 when treatment ended)**, and records involving an
  implant or a medical device for 10 years — neither of which `retentionYears` can express. A trust
  that treats children would have to set the longer number for everyone. **Rahul and the clinical
  safety officer to decide** before a trust with children's records goes live (S68).
- ~~**The jobs Lambda can't yet delete from the files bucket**~~ **Done 29 Dec** (after S64): FilesStack
  grants it list and delete, nothing else.
- **A whole trust's audit export is capped at 400 MB** (§4, the audit log's item): the local
  database's Trust A log is 3.25 GB, almost all of it "Listed episodes" rows naming every episode.
  Narrower filters work; a whole-log export of that size needs the jobs Lambda to make the file.
- **The deletion writes no audit row:** no request makes it, so the `episode_tombstones` row is its
  only record. If the DPO wants deletions in the audit log too, that is a small addition.
- **Nothing is deleted while the trust or the hospital is suspended** (as nothing is archived,
  ORG-03). A trust suspended for years keeps its records past its own retention period; the "Due for
  deletion" screen would show them overdue.
- **The housekeeping job looks at up to 5,000 objects a run, and starts at the beginning of the key
  space every time** (S64 verification 2): `sweepStorage` resets its cursor to `""` on each run, so a
  bucket holding 5,000 recorded files would have the same first 5,000 keys examined daily and
  `uploads/` and `exports/` never reached at all. It costs nothing today — on AWS both prefixes have
  their own one-day S3 lifecycle rule, and a local store is dev-only — but the sweep's unique job
  (an object whose `files` row has gone) would not get done on a big bucket. The fix is to carry
  `after` across runs, or to list only the prefixes that can hold an orphan.
- ~~**The stored files are deleted before the episode is re-read under its lock**~~ **Done 29 Dec**: the
  lock and the check come first, so a record kept, or archived again, while the job runs keeps its files.
- ~~**Three comments in the retention code say the opposite of what it does**~~ **Done 29 Dec.**
- **The cut-off note's count has no thousands separator** (S64 test report 4, exploring): "Showing
  the 200 most recently archived of 10206." A trust with tens of thousands of archived episodes
  reads a long run of digits. Cosmetic. If it is ever grouped, it must use the locale from
  `GET /api/config` (A-20), never a literal, and the words are asserted word for word by
  `apps/web/src/features/retention/retention.test.ts`.
- **The default (90-day) list's own cut-off wording has never been seen on screen** (S64 test
  report 4, T-18 step 5): the local database's round-1 run as of 2034 archived everything with
  `archived_at` in 2034, so with 8 years nothing at all falls due inside the next 90 days and no
  setting can change that. The sentence is unit-tested (`moreWords`) and shares its code with the
  ticked list's, which was checked in the browser.
- **Running the jobs "as of" a later date sweeps that day's audit exports early** (S64 test reports
  3 and 4). Deliberate: `housekeeping` reads the **real** clock only for `staff_sessions`, so a
  tester's "run as of 2035" can't sign everyone out, while the orphan-object sweep reads the as-of
  clock like every other job — on a real deployment the jobs only ever run on the real clock.

### From S61's build (21 Dec; [build notes](sessions/S61-pathway-messages/build-notes.md); none blocking)

- **An un-archived episode's waiting invite isn't sent by the pathway.** Cancelling or archiving ends every one of the episode's jobs (S22), and un-archive doesn't start them again — which is S22's own rule for the invite and its reminders. So an episode un-archived before its HQ step's day needs staff to press **Send invite now**; the card still offers it. Starting the pathway job again on un-archive is a small change if it ever matters.
- **Care pathways switched off on the day a step falls due lose that step for good** (S61 verification 2). The switch is read when each step falls due (the builder's decision 6, which the brief left to them), and `nextPathwayWork` leaves a step the hospital may not use out of "when to look again": with nothing else outstanding the pathway job is finished, and switching care pathways back on never revives it. So an episode made while pathways were on — its invite waiting, its card promising "The care pathway sends the invite on 7 Feb 2027" — is never invited if the switch happens to be off when the job wakes on that day; the same holds for its messages, tasks and information. The questionnaires have the opposite rule (S58 verification 4: `proms.NextSend` looks again at the next send hour), so the fix is the same shape — keep the step in `stepsDue` while only the switch holds it back. Staff can still press **Send invite now**, and the switch is off by default and rarely toggled, which is why it is recorded rather than fixed.
- **A waiting invite can't be cancelled by hand.** There is no "don't send it after all": staff can only send it early. Removing the step from the trust's pathway doesn't reach episodes already made (they keep their copy); changing the episode's procedure does.
- **A message step's words can't be previewed with the real patient's name**, only the editor's made-up one ("Pat", "Hospital A1"). It is the pathway's words, not one patient's, so this is probably right, but a "send me a test message" button has been asked for in products like this.
- **A message step is never retried and the patient is never told twice.** If the text and the email both fail (an outage), the General notes say so and nothing tries again. A failed *invite* has Resend; a failed message has nothing but a clinician reading the notes. A "send it again" button on the Pathway card would be the obvious answer.
- **The "Messages for PROMs follow-ups" settings group still says "PROMs follow-up"** in its labels (`templates.promsDue*`, `templates.promsReminder*`), though S60 widened those messages to every scheduled questionnaire, before the operation as well as after discharge (the help text says so). The S60 verification called the labels "the same family" as the four strings fixed here; renaming them is a settings-screen change for a later tidy.
- **A questionnaire's "flag if not answered" is only ever amber.** There is no choice of colour or severity, and no task alongside (answers 4 chose the flag over S59's task). A trust that wants both would need the step to carry an action list.
- **Nothing stops a pathway asking for the HQ later than it could ever be answered** — "on the day of the operation" is allowed, and a patient invited then will not finish before they are admitted. The editor refuses only a day *after* the operation. A warning in the editor would be kinder than a rule. The same holds for the POA and listing anchors: "before the operation" counts `poa + N` and `listing + N` for **any** N (`pathway.BeforeOperation`), so "the HQ, 365 days after the POA date" is accepted, and a questionnaire counted forwards from either anchor may be flagged when it isn't answered even though its window could fall after the operation (S61 verification 1).

### From S60's build (14 Dec; [build notes](sessions/S60-pathway-timeline/build-notes.md); none blocking)

- **A pathway is the whole trust's, never one hospital's** (S60 brief, "Not in this session"). A questionnaire or a document template may be one hospital's; a pathway may not. When a trust wants "the A2 version of the hip pathway" it needs `pathways.hospital_id`, as the procedures have.
- **An episode with no procedure has no pathway**, so nothing is timed for it (S60 brief). A trust that books patients before the procedure is known would want a default pathway per hospital.
- **No branching:** a step happens for everyone on the pathway, whatever the answers (S60 brief). "Only if they said they smoke" is the obvious next ask.
- **A task step's task is made once and never re-dated.** The job makes it on the step's day; moving the date afterwards leaves the task where it is, which is right (it is the hospital's own work, perhaps already done), but a **corrected** operation date that moves a step by weeks leaves a task that looks early. A clinician can complete it.
- **An information step and the procedure's own Information list can name the same item.** The step's row then keeps whichever came first: the procedure's list shows it at once, so the step's day is ignored. The shape check refuses the same item twice **within** a pathway, but can't see the procedure's list. It is only ever "shown earlier than planned", never hidden.
- ~~**With PROMs off at the hospital the episode's Pathway card is hidden altogether**~~ **Fixed in S61** (answers 5: `feature.pathways`; the card is drawn while either switch is on). The original note follows. **With PROMs off at the hospital the episode's Pathway card is hidden altogether**, though its information and task steps still work (the videos appear on the patient's home on their day, the tasks appear in Tasks). The card's route is S57's `GET …/episodes/{eid}/proms`, gated on `feature.proms` (403), and the episode GET's `promsOn` keeps the web app from calling it. Widening the gate to "PROMs are on **or** the episode has steps" is a small change, but it rewrites a contract S57–S59 assert, so it was left out of S60: the brief asks for the timeline where PROMs are on. Worth doing in S61, which touches the panel anyway.
- **The job wakes for a task step on its day even where PROMs are off.** `proms.Allowed` holds back questionnaires only (answers 5), which is what the answers say, but it means a hospital with PROMs off still runs a pathway job for its information and tasks. That is the point of the split; worth remembering when reading `feature.proms`.
- **S61 is written against this:** patient messages as a kind, the HQ sent by the timeline, repeating steps, and a flag or task when a pre-operative questionnaire is Missed (PB-741's "non-completion flags"). Its brief is written after S60 is verified.

### From S59's build (13 Dec; [build notes](sessions/S59-proms-results/build-notes.md); none blocking)

- **The "much worse than baseline" thresholds need a clinician's eye** (S59 answers 1), a **go-live item** like the ASA guide and the ASA rules' defaults. Preopsis's figures (`packages/clinical/src/promsResults.ts`, `PROMS_MEASURES`; written to Go's `internal/proms/measures.json`) are **a fall of 8 in the Oxford Hip Score, 7 in the Oxford Knee Score and 0.07 in the EQ-5D-5L index**, each with its source in the file and marked "made up for testing until a clinician confirms it". The published "smallest change that matters" figures are quoted in several forms by method, and a trust may take its own view (its admins can change them in Settings). **To confirm at go-live:** the exact figures from the papers, and whether a trust should start from Preopsis's at all.
- **The patient never sees their own PROMs scores** (S59 brief, deliberately out of scope: a score without a clinician's words can worry). Decide later whether, and how, to show them — perhaps only once a clinician has looked, with the hospital's own wording.
- **A trust's own recovery check-in has no score in the results.** It is only ever asked after discharge (S57), so there is never a baseline to compare it with, and S59's results and report leave it out of the averages (it is still counted: sent, completed, Missed, opted out). A check-in **may** carry a Calculation score (S56 answers 5), which nothing reads yet.
- **Sending a check-in follow-up always stores "the score couldn't be worked out"** (noticed while building S59; **S58's, not S59's**): `sendProms` asks the evaluate service for every PROMs send, and `evaluateProms` throws "there's no such instrument" for a `checkin:<id>` key, so an `EVALUATE_FAILED` line is logged and the panel's row says "The score couldn't be worked out. The answers are kept." The answers are safe and nothing else is affected, but either the send should skip the call for a check-in or the service should score its Calculation.
- **No chart on the PROMs panel** (S59 brief: "no new chart library unless Mantine's is already in use"). `@mantine/charts` and its `recharts` dependency aren't in `apps/web`, so the results are a table only. A plain line chart over three or more time points is worth revisiting when a trust asks.
- **The report is per hospital, not per consultant** (PRM-06, S59 answers 4): an episode's consultant is free text (`episodes.consultant`), so "Mr Shah" and "Shah" would be two people. Per consultant needs consultants to become a list first, which is its own piece of work.
- **A patient-level PROMs export** (one row per episode, without names) was asked about and left for C10's compliance work (S59 question 4 (c)).

### From S59's verification (13 Dec, verification 1; neither blocking, neither a fault today)

- ~~**`tasks.created_by_proms`'s `ON DELETE SET NULL` can never run** (migration 00049).~~ **Done in S64** (migration 00053): the key is now `ON DELETE CASCADE`, so a PROMs review task goes with the form it came from and with its episode. Tried with the old key put back: an episode's delete does **not** hit it on Postgres 17, because a statement's cascades are queued first in, first out and the task row has already gone when the SET NULL fires — but that order holds only while the `episode_forms` foreign key is older than the `tasks` one, which nothing promises ([S64 build notes](sessions/S64-retention/build-notes.md)).
- **The report's "Patients" counts episodes, not people**, so a patient with two episodes for the same procedure at the same hospital counts twice, and that is what the fewer-than-5 suppression is decided on. Suppression also looks only at the group's size, so an unsuppressed group whose "Scores compared" is 1 shows that one patient's baseline and follow-up as the averages. Neither leaks anything the reader can't already open (the report is only for the trust's own whole-trust super clinicians and admins), and both follow the brief's own wording, but a tighter rule — distinct patients, and suppress the averages under the same minimum — is worth a thought if the report is ever shared more widely.
- **The report reads one row per follow-up form and groups them in Go.** Fine for a trust's procedure over a date range (hundreds to low thousands of rows), and it keeps the measure — which number is compared, and how it is rounded — in `internal/proms` instead of in SQL. If a very large trust ever makes this slow, move the counts into the query and keep only the averages in Go.

### From S58's test reports (6–8 Dec; [build notes](sessions/S58-proms-followups/build-notes.md); none blocking)

- **A patient's home can show two PROMs blocks for one episode** ([test report 2](sessions/S58-proms-followups/test-report-2.md), exploring 2): where the **baseline** was never started, the home shows "6 months after your operation: 2 short questionnaires" (the follow-ups) *and* "2 more short questionnaires" (the same instruments as baselines, still open, S57's intended behaviour). Correct, but the two blocks look alike at a glance. **Still open after S59** (13 Dec), which changed nothing on the patient's pages: for the next session that touches the patient's home.
- **A staff-filled HQ leaves the patient with no account**, so a follow-up's "please sign in" message has nothing to send them ([test report 1](sessions/S58-proms-followups/test-report-1.md), note 7; also in [decisions.md](decisions.md) §2). The patient must use their original invite link first. It wants an invite, or a staff-sent link, when C9's follow-up work is finished.
- **Phone width 390×844 is no longer a hand check** (test reports 3 and 4): report 2's tester couldn't narrow Chrome below about 500 px, so rounds 3 and 4 rendered the patient's home, the follow-up rows, the "Not answered" line and the Stop confirmation in a real 390×844 viewport with the repo's own Playwright (`e2e/.venv`), with `scrollWidth == clientWidth == 390`. **Claude in Chrome itself was unreachable for the whole of round 4** (five timeouts), and `resize_window` was a no-op in its window for rounds 5, 6, 8 and 9 (reports 5 and 6), which is the fallback to use again: see [decisions.md](decisions.md) §2. The same window can't *type* into a `datetime-local` field either, so rounds 6 to 12 set `/qa/jobs`'s **Run as of** with "Now + N days" and ArrowUp; report 8 found that setting the field's **value** directly does work (`form_input`), which is the easier route.
- **`withTypedNumbers` still only rewrites number boxes directly on a page** (the S57 item below, marked "For S58"): S58 didn't change it, because a follow-up uses the same `promsSurvey` as a baseline. It matters only for a trust's check-in with a number box inside a panel.
- **The four follow-up templates haven't been read as a patient, and no real text or email has gone** ([verification 3](sessions/S58-proms-followups/verify.md), hand check 3): `templates.promsDueSms/Email` and `templates.promsReminderSms/Email`. Everything is captured locally, so this is a go-live check (plan C10), beside the instrument licences.
- **Signing in as another staff user leaves the older tab saying "Hospital not found."** ([test report 8](sessions/S58-proms-followups/test-report-8.md), exploring 6): there is one session cookie for the whole browser, so signing in as Bea Author replaced Cara's everywhere and the next action in Cara's tab failed with a red "Hospital not found." rather than something like "You're signed in as someone else". Correct behaviour, cryptic wording; **cosmetic, and not S58's** — it affects every tester with two tabs open.
- **The questionnaires answered before the operation move from above the follow-ups to below them** ([test report 6](sessions/S58-proms-followups/test-report-6.md), exploring 2): before the first due day the patient's card reads "Questions you answered before your operation" → "After your operation" → the coming line; once the hospital asks, the follow-up group heads the card and that block drops beneath it. Deliberate (the live questionnaire belongs at the top, [decisions.md](decisions.md) §2), but the jump is a little unsettling. **Still open after S59** (13 Dec), with the "two PROMs blocks" item above: for the next session that touches the patient's home.
- **A change of procedure drops a follow-up the patient has already been asked for** when the new plan doesn't ask for that line (Rahul, 7 Dec, answer 9: "drop the old procedure's follow-ups nobody has started"). Since verification 6 (7 Dec) a line the **new plan still asks at the same time point** is kept untouched, and a started one always survives, so this is now only the genuinely-dropped case: the General notes line says so, but nothing tells the patient the questionnaire they were texted about has gone. Worth a look if it ever happens in practice.
- **A staff opt-out on a read-only episode with a blank reason answers 400, not 409** ([verification 7](sessions/S58-proms-followups/verify.md)): `readPromsOptOut` (`apps/api/internal/httpapi/proms_followups.go`) checks the reason before `readOnly`, so `POST …/proms/opt-out` on a **cancelled or archived** episode with no reason says "Say why the follow-up questionnaires are being stopped." instead of the read-only 409. API only — the panel isn't drawn on a read-only episode — and both refuse the write. Minor.

### From S57's build (28 Nov; [build notes](sessions/S57-proms-plans-baseline/build-notes.md))

- **Check the HQ's year box for the typed-number trap** found in S57: the patient's form saves as they type, and SurveyJS refuses a number outside a box's min/max and keeps the last one it took. The HQ's number questions use a validator (safe), but a date question with the year format has `min: 1900` (`fields.ts`). A year typed key by key is below 1900 until the last digit, so it's likely fine, but a year past its max may keep an old one. PROMs sections are fixed (`withTypedNumbers`).
- **The HQ's reminders don't mention a baseline not yet completed** (S57 question 5 (a)); S58's PROMs messages are the place.
- **From [S57's verification 1](sessions/S57-proms-plans-baseline/verify.md) (28 Nov; notes, not fixed):**
  - **For S58, before it makes check-in forms:** `proms.Allowed` gets the stored key as it is (`promsAllowedHere`, `hqProms`, `sendStartedProms`, `homePromsOf`), and a check-in's `checkin:<id>` isn't one it knows, so a check-in form would always be refused or hidden. Map the key in one helper (note 3).
  - **A PROMs send isn't checked on the server for having any answer** (note 4): a direct POST or a stale tab can freeze an empty form (Completed, Incomplete). A PROMs section the patient started and then emptied also counts as started, so the HQ's Send sends it, and its dialog says so. Consider with S58's sends.
  - ~~**Opening a PROMs section not started loads the HQ again**, which drops an HQ set's typed draft whose save had failed (note 5).~~ *Fixed 30 Nov with test report 3's F1.*
  - **Repeated reads** in `hqProms`, `prefillProms` and `patientHome` (note 6), and `hqProms` builds its `setPrefill` by hand instead of with `prefillOf` (note 7). Fine at today's sizes.

- **From [S57's test report 3](sessions/S57-proms-plans-baseline/test-report-3.md) (30 Nov):**
  - **The patient's red "We couldn't reach the server" banner stays after the next save works**, until it's closed (seen on an HQ section; cosmetic).
  - **The pre-fill marker under a section's last question touches the card's bottom edge at phone width** (cosmetic; S25's marker).
  - ~~**Two tabs:** a tab that loaded an untouched baseline before the HQ's answer changed still shows the old answer, and its card's button isn't refused (a refill keeps revision 1).~~ *Fixed 30 Nov (test report 4, F1): the button is refused with a Reload.*

- **From [S57's test report 4](sessions/S57-proms-plans-baseline/test-report-4.md) (30 Nov):**
  - **Leaving from the sections list drops an unsaved change without asking** (exploring 3; **for Rahul to decide**): with a failed save, "Your questionnaires" pressed on the list (not inside a section) goes home, and the HQ then opens with the old answer, Complete. The HQ's own sections do the same, so it's older than S57.

- **From [S57's verification 2](sessions/S57-proms-plans-baseline/verify.md) (1 Dec; notes, not fixed):**
  - **For S58: the HQ's Send scores its PROMs one after another in its transaction** (note 4): with the evaluate service hanging, each adds up to 5 s with the episode's row locked. Skip the rest after the first failed call.
  - **"Not at Hospital A2" ignores the procedure's own "Offered at"** (note 6, `promsPlan.ts`; cosmetic).
  - **For S58: `TrustPublishedCheckIns` and `ForEpisode` ignore a check-in's `hospital_id`** (note 7); nothing creates a hospital's own check-in today.

- **From [S57's verification 3](sessions/S57-proms-plans-baseline/verify.md) (4 Dec, Verified; notes, not fixed):**
  - **For S58:** a PROMs form asked separately can be sent by a direct POST before the HQ is (answers 4 offer it only once the HQ is sent). This is beside verification 1's note 4 (no answer checked).
  - **The PROMs card offers "Fill in for the patient" on a form its hospital has since opted out of** (`PromsPanel.tsx`), which leads to a 403 page. Hide it where the instrument isn't allowed now.
  - **The PROMs card's button keeps the HQ's audit actions** (`link.prefill_*`, `behalf.prefill_*`), while the other PROMs routes have `*.proms_*`. Consider `*.proms_prefill_*`.
  - **For S58: `withTypedNumbers` only rewrites number boxes directly on a page** (`proms.ts`), not those in a panel. A trust's check-in might have one.
  - **A flaky test, older than S57:** `TestStatusMessages/AWS_reports_a_status_message_undelivered…` failed once ("Ready for admission message sent by email." was the last note), then passed 5 of 5. Probably two General notes lines with the same time, read in either order.

- **From [S57's test report 6](sessions/S57-proms-plans-baseline/test-report-6.md) (4 Dec, all passed; exploring):**
  - **The pre-fill card's spinner shows on Check each answer whichever button was pressed** (exploring 1, cosmetic; `SetForm` in `PatientHQ.tsx` gives `loading` to that button for both choices). Older than S57, but since verification 2 Everything is still correct on the HQ's last section waits for the HQ to reload, so on a slow connection the wrong button spins for longer. Fix: put the spinner on the button pressed.
  - **All sections pressed while a baseline loads** (exploring 2; **for Rahul to decide**): the list shows (that section's button spinning, the others greyed), then the baseline opens on its card anyway once the load finishes. Nothing is lost. Options: let All sections cancel the move (recommended), or disable it while loading.
  - **EQ-5D-5L's Your health today shows two messages for -5** ("Please write a whole number from 0 to 100." and "Please write a number from 0 to 100."; exploring 3, cosmetic, S56's `promsSurvey`); 150 and 55.5 show one each.

- **From [S57's test report 5](sessions/S57-proms-plans-baseline/test-report-5.md) (30 Nov, all passed):**
  - **A failed send's message is hidden behind the Send dialog** (F1, Minor; **for Rahul to decide**): when the send fails (no connection, or a refusal such as "These answers have already been sent."), the dialog stays open and the message is on the page underneath, so at phone size **Send my answers** looks as if it does nothing until **Not yet**. The code is the same before S57 (`send` in `PatientHQ.tsx` sets the page's error and leaves the dialog open), in every HQ; S57's own PROMs forms use the same dialog. Nothing is lost. The fix: show the message inside the dialog, with a journey that makes the send fail.

### From S56's build (28 Nov; [build notes](sessions/S56-proms-instruments/build-notes.md); go-live items, none blocking now)

- **The PROMs licences, before any hospital uses one for real** (Rahul, S56 answers 2: "we will have it when we go to prod"):
  - **EQ-5D-5L:** EuroQol. Free for non-commercial users after registration; commercial use pays (about €7,000 for the UK English digital version, §11). EuroQol supplies the **digital version's wording**: today the visual scale uses the paper version's text with "mark an X on the line" replaced by "write the number" (`proms.ts`). Swap in the licensed digital wording.
  - **Oxford Hip and Knee Scores:** Oxford University Innovation. Free for publicly funded healthcare; commercial use has an unpublished fee. The wording is from an NHS trust's published copy of the forms, checked word for word (28 Nov); check it against OUI's licensed copy.
  - **Ask both:** can a trust's own licence cover use through Preopsis (§11)?
- **The Oxford scores' rule for missing answers.** Today any item missing makes the score Incomplete. The owner's guidance drops a score with more than two missing; what it says for one or two (often quoted as "use the mean of the others") is in the user manual (£150). Buy it with the licence and follow it (`promsResult` in `packages/clinical/src/proms.ts`).
- **EQ-5D-5L's value set** is the UK EQ-5D-5L value set (Rowen et al. 2026), NICE's preferred approach since 27 Aug 2026, in its **interim** methods statement. Check it's still current when NICE's manuals are updated (PMG36, PMG20; due later in 2026). A new set is one entry in `EQ5D5L_VALUE_SETS` plus `EQ5D5L_VALUE_SET`.
- **The check-in editor's Add bar still offers clinician-only elements** (Clinical Summary, Signature…), and its pages say "Clinical Page". Publish lists and blocks them up front (S56 test report 1). Hide them for a check-in if authors trip on it.
- **The Publish window drops any Go 422 problem that isn't a key problem** once it fetches the key problems again. Today every such check also runs in the browser (`publishProblems`, `checkInProblems`), so nothing is lost; a new Go-only publish check must do the same.
- **From test report 2 (28 Nov, all passed; for S57, when patients see these boxes):**
  - **"1e2" typed in a number box becomes 12** (the browser drops the "e", as it drops a minus sign), with no message. The box and the result agree, so no wrong number shows, but a patient's odd typing silently becomes another number. Consider a text box with the whole-number rule for "Your health today" in S57's patient form.
  - **A Calculation with no formula publishes** (in a check-in; the tester didn't check an HQ). Decide whether an empty Calculation should be a publish problem everywhere.
- **A check-in's new version can be made and published with PROMs off for the trust** (builder's choice; it reaches no patient until S57's plans, which check `proms.Allowed`).
- **From S56's verification 1 (28 Nov; [verify.md](sessions/S56-proms-instruments/verify.md); minor):**
  - **The console's Clear and Follow trust on a licence note fail silently.** If the PATCH fails, no error shows (`TrustPage.tsx`'s `LicenceTable` calls `change` with `inForm = true` and ignores the message it gets back).
  - **A suspended hospital's opt-in still counts as "PROMs on for the trust"** (`trustPlaces` in `httpapi/proms.go` reads suspended hospitals too), for the PROMs page, its link, New check-in and the preview. Decide in S57 whether a suspended hospital counts.
  - **EQ-5D-5L's wording is the UK English version for every deployment.** Only the value set is country config. A new country needs EuroQol's version for that country (a new-country item, with the licence).
  - ~~**Question for Rahul (before S57):** may a check-in's patient question carry disclosures (flags and codes for staff)?~~ *Answered 28 Nov (Rahul): yes, allowed as built; S57–S59 show them to staff with the check-in's results (decisions.md).*
  - **`/api/me` reads each whole-trust role's trust and hospital settings** (`promsOnInTrust`). A hospital settings row that won't decode would make `/api/me` return 500 for that trust's super clinicians and admins.
  - **Cleanup:** `settings.IsOptIn` has no callers outside its test, and its comment counts licence notes as opt-ins. `adminTrust.effectiveLicences` always equals `licences`. `trustPlaces` is a fourth copy of the "trust plus hospitals → effective settings" logic.

### From S55's test reports (21 and 27 Nov; [report 2](sessions/S55-printed-documents/test-report-2.md), [report 4](sessions/S55-printed-documents/test-report-4.md); none blocking)

- **A PDF prints a script its font lacks as one "�"** (Chinese, Japanese, Korean, Arabic, Hindi…: DejaVu Sans covers Latin, Greek and Cyrillic). A name such as "王小明" prints as "�", with no warning; the screen shows it. *Accepted for now (Rahul, 27 Nov: UK records almost always hold names in Latin letters).* **Go-live or a new country:** embed fallback fonts (e.g. Noto Sans for the scripts needed; the CJK one is about 16 MB per weight, so loaded only when a document needs it), or warn on the document page.
- **The template editor doesn't warn about unsaved changes** (S54): leaving the page drops the edits silently.
- **A patient's name limit counts bytes, not characters** (S13, `patients.go`: `len(name) > 100`; `accounts.go` counts characters): a Greek, Cyrillic or Chinese name is "too long" at about 33 to 50 characters.
- **A long hospital number crowds the next column on the episode page's details card** (S13/S19; cosmetic): `H55NOHYPHENLONGHOSPITALNUMBER1141ABCDEFGHIJ` runs up to the "Procedure" label beside it (S55 test report 3).
- **`test_audit.py`'s bad-filters journey can time out after the CSV journey** on a long-lived dev database (S55 verification 1's run: the Audit page's first rows took over 15 s just after the 1.8 GB CSV was streamed; it passes alone). Same cause as below.
- **J5's suggested-ASA journey can time out on the same database** (S55 test report 4's fix run): the episode page's "Suggested ASA" line didn't appear within 15 s once; it passed alone in 19 s.
- **The console's Document templates list doesn't mark Preopsis's default document** (S55 test report 4, X-3; a suggestion): a platform admin renaming or retiring it can't see that every hospital without a choice falls back to it.
- **Enter doesn't submit "New template"** (S54; S55 test report 4, X-4): in the console's and the trust's New template form, typing a name and pressing Enter does nothing; Create must be clicked.
- **Print's tab can't be reloaded after a minute** (S55 test report 4, X-5): the PDF's `blob:` address is freed after 60 s (verification 1, V-3), so a reload there fails; pressing Print again makes a new one. A friendlier message only if Rahul wants one.
- **From S55 verification 2 (28 Nov; [verify.md](sessions/S55-printed-documents/verify.md); minor, none blocking):**
  - **Once Preopsis's default document is retired, nothing can move the mark** (`platform_default`): every hospital without a choice falls back to the first template offered, and the seed marks one only when none is marked. Fix with the console's X-3 above: let a platform admin choose Preopsis's default.
  - **A hospital's own default, retired, falls back to Preopsis's, not to the trust's choice** that it overrode (`defaultDocument` reads only the effective value). That's what the brief and the Settings help say; ask Rahul whether the trust's choice should come first.
  - **`documents.default` keeps an id as it was sent** (`settings.Validate` only parses it): an uppercase or braced id works in Go but the Settings page wouldn't match it and would say the chosen one is retired. Only a hand-made request can send one; store `uuid.String()`.
  - **`test_audit.py`'s CSV journey counts rows once, without waiting for the list to settle** (`shown = rows.count()`): in verification 2's full run it saw 20, then 22. It passed alone (6 of 6).
- **The whole-trust audit CSV is huge** (1.8 GB for 194,481 rows on the dev database): S11's "Listed episodes" rows each name every patient listed. Worth a look before a real trust's log grows.

### From S54's build (19 Nov; [build notes](sessions/S54-document-templates/build-notes.md); none blocking)

- **Before go-live (C10): a clinician checks what Preopsis's "Anaesthetist summary" and "GP letter" hold** (S54 answers 2: made up for now; `packages/clinical/src/documents.ts` `PLATFORM_TEMPLATES`). A deployment already seeded keeps its old ones: change them in the console, or by a migration.
- **For Rahul: the seed puts back a platform template a platform admin renamed** (S54 verification 1, finding 5; `cmd/seed/main.go` `seedTemplates` matches by name). Renaming "GP letter" to "GP referral letter" and running `make seed` (or a QA deploy) adds "GP letter" back, and every hospital with no template of its own is offered both. **Recommended: fixed ids for the three** (`ON CONFLICT (id)`, as the demo data), so a rename sticks; until then, retire instead of renaming.
- **A hospital admin may be refused a name they can't see** (verification 1, finding 6): names are unique across the trust, but an A1 admin doesn't see A2's own templates, so Copy's "Copy of GP letter" can be a 409 naming a template they can't find. Minor; it reveals only that the name is used in their own trust.
- **Tidy-up (verification 1, finding 7, optional):** `DocumentView.tsx` and `DocumentPage.tsx` import `SetSection`, `Detail` and `byLine` from the page module `PoaSummary.tsx`, so the console's editor loads the whole POA page; move them to a shared module (e.g. `features/episodes/poaParts.tsx`). `TemplateEditor.tsx` fetches the whole Templates list (and the trust's hospitals) to show one template; a GET for one would do.
- **From verification 2 (20 Nov; [verify.md](sessions/S54-document-templates/verify.md), minor, none fixed):**
  - A document always reads the HQ (an `answers.view` audit row), even for a template with no block that shows it (`DocumentPage.tsx`); read it only when `needs` says so.
  - The editor's For box defaults to the first choice, not the hospital the page is open at; this only matters for an admin of two or more hospitals who isn't a whole-trust admin.
  - A suspended hospital is offered in the For box (`ListOrgHospitals` includes suspended ones).
  - A clinician-only set with no clinician row yet is credited "Patient on …" (`byLine`), on the POA Summary and in a document alike.
  - The preview's made-up patient has a UK-shaped mobile and identifier (`SAMPLE_DOCUMENT`); make them country-neutral.
  - `SetSection` picks link styling by comparing functions (`answerLink === plainAnswer`); `DocumentsButton` refetches on every open.
- **A template can't be moved to another hospital** (or to every hospital) after it's made: copy it. Add a "For" box to the editor if a trust asks.
- **A Question Set block names a set by typing its name.** A trust whose HQs call the same set different names needs one block per name. A picker would need the template tied to an HQ.
- **No drag to reorder blocks,** and no per-block options beyond Patient details' fields and the Question Set block's answers (e.g. tasks: open only; notes: comments only). Add when asked.
- **There is no seeded admin of one hospital:** the manual test makes Sue Super one through Staff (test plan T-14). Add one to the seed if hospital admins get more to do.
- **From test report 1's exploring (19 Nov; [report](sessions/S54-document-templates/test-report-1.md); all minor, none fixed):**
  - Enter in the New template or Copy form's Name box doesn't create it; only the button does.
  - Leaving the editor with unsaved changes loses them without a warning ("Unsaved changes" shows, nothing more).
  - The Documents list sits over the episode's details while open, and closes only from its own button (not Escape or a click elsewhere).
  - A double-click on Retire retires it once, then shows "changed somewhere else" for the second click.
  - The preview's made-up lines aren't worded like real ones (dates with no year; "open · added by" against "Open · Added by … on …").
  - The editor allows any block twice, a second Header or Sign-off footer too. **For Rahul:** leave it, or allow only the Question Set summary to repeat?
  - With every template of a trust retired, the Templates page doesn't say clinicians are back on Preopsis's (the line shows only when the trust has none at all).
  - A name is cut at 100 characters as it's typed, with no message.
- **A document isn't audited as a document:** opening one writes the episode's usual read rows (`episode.view`, `answers.view`, and the observations, assessments, files and tasks lists it shows), not a "document opened" row naming the template. *S55: each Print or Download PDF now writes a `document.print` row naming the template (answers 3); opening one still doesn't.*

### From S52's build (15 Nov; [build notes](sessions/S52-hq-file-question/build-notes.md); none blocking)

- **From S52's test report 3 (16 Nov; [report](sessions/S52-hq-file-question/test-report-3.md), all passed, 13 of 13; none blocking):**
  - **Cosmetic:** on the POA Summary, a refused Download (e.g. a file staff removed) moves its button right, lining up with the red message under it (the shared `FileDownload` is a right-aligned column; Validate's row is already right-aligned). Fix: let the POA Summary put the message on its own line.
  - **A repeating group's row Remove deletes a row holding a file without asking**, unlike the file's own Remove ("Remove this file? …"). The save is right (the file is marked taken out, "Taken out of the answer to “…”."). Rahul may want the row's Remove to ask when the row holds a file (SurveyJS's `confirmDelete` on the group, or our own ask).
  - **Repro for "a file uploaded but never saved into an answer" (below):** close the browser about a second after an upload; the file is in the episode's files (as the patient's upload) but no answer names it.
- **From S52's verification 2 (16 Nov; [verify.md](sessions/S52-hq-file-question/verify.md); Verified, none blocking):**
  - **"[object Object]" for a file inside a repeating group** when a clinician changes that group: Validate's "Patient answered: GP letter [object Object]" and the POA Summary's "Changed by the clinician" line. `packages/clinical`'s `describeAnswer` (`respondent.ts:385`) names files only for a top-level file question; a row's file list falls through to the generic join. Older than S52 (the base64 answer read the same), but S52 owns file answers' words. Fix: in the row join, describe an array of `{fileId, name}` with `fileAnswerText`. The POA Summary's file captures (`poa.ts`) are top-level only too; a repeating group's file is still downloadable from the Files section.
  - **A dynamic matrix column with `cellType: "file"`** isn't a file question to Go (`chapter.FileQuestions` looks for `type: "file"` elements), so such a cell's answer wouldn't be checked or marked removed. The editor never makes one (only text, number and dropdown columns); an imported HQ could. Refuse it at publish, or treat it as a file question.
  - **The save check doesn't lock the file rows** it reads (`AnswerFiles`): a staff Remove landing between the read and the commit lets a patient's save name that file as new. Narrow, and the file stays removed in the record.
  - **e2e: `test_trusts.py::test_trust_wide_staff_see_all_hospitals_and_others_only_their_own` now times out locally** (twice in S52's verification 2, once alone; not S52 code): the local database holds over 6,000 Trust A episodes from earlier runs, and the "All hospitals" list draws every row, so after the reload the row's click takes about 10 s and the episode's heading another 9 s, past the 5 s wait. The episode page itself opens in under 3 s. Either page the episodes list (the real fix, before a trust has years of episodes), or reset the local data between full runs. `test_j6_onboarding.py::test_a_trust_admin_gives_one_hospital_its_own_settings` failed once in the full run and passed alone (load).
  - **Quality:** `fileLink` (`episodes/files.ts`) isn't yet used by `FilesPanel.tsx` and `PatientFiles.tsx`'s own download fetches, and `PatientHQ.tsx` repeats `PatientFiles.tsx`'s three-step upload; `saveForm` (`patient.go`) has two save paths building the same parameters.
- **From S52's verification 1 ([verify.md](sessions/S52-hq-file-question/verify.md); F1 and N1, N2, N4, N5's Download fixed 15 Nov):**
  - **N3:** a hand-made patient save could name one of their own Files-section uploads (S51) in an HQ answer and then take it out, which marks it removed (S51 answer 3 says the patient can't remove those); and a file named in two Question Sets is marked removed when one drops it. Only a hand-made request does either (the form names only files it uploaded itself). A fix would record which uploads came from the HQ's question.
  - **N5 (part):** `packages/clinical`'s `FILE_RULES_TEXT` (the editor's card and settings) repeats Go's list and 25 MB as words; the patient's form takes them from Go. Change it if the list changes, or send it to the editor from Go.

- **A file question in a clinician-only Question Set takes no file:** Validate shows file answers read-only (the patient's files), and the clinician has no upload there. The editor still offers File upload in a clinician set. Either hide it there, or let a clinician upload a staff file into the answer (Rahul to decide if it's wanted).
- **With Files turned off at a hospital, its HQs' file questions can't be answered** ("Hospital A1 isn't taking files here at the moment."); a required one then holds the set back from Finish. Publish doesn't warn. Worth a check before a trust turns Files off.
- **Old base64 file answers** (saved before S52) can't be saved again (400); local data only, made up. None are moved (S52 answers 1).
- **A file uploaded but never saved into an answer** (the patient closes the page mid-upload, or the save fails) stays in the episode's files as the patient's upload, not removed. Staff can remove it.
- **The Remove ask says "The hospital won't keep it." to staff filling in for the patient too** (S52 test report 1's note; cosmetic): staff's take-out adds a General notes line, so the words are a little off for them.
- **The frozen answers drop a file question a condition hid at send** (S44a's `keepSent`) without marking its file removed (the form clears such answers as they're hidden, so it's rare).
- **Known e2e flake: `test_audit.py::test_bad_filters_say_so_and_never_leave_old_rows_on_screen`** fails under the full `make e2e` run's load (S51's verification, S52's last full run): the unfiltered audit table doesn't show within 15 s, as the local audit log grows with every run. It passes alone (`test_audit.py` 6 of 6). Likely fix: a longer wait for the first table, or a narrower default date range in the journey.

### From S51's test report 1 (15 Nov; [report](sessions/S51-patient-files/test-report-1.md), all passed, 20 of 20)

- **Cancelling an episode signs out a patient whose session came from that episode's invite link** (older than S51: the link-session behaviour on cancel). Their next request is a 401 ("For your security, you've been signed out…"); signing in again with a sign-in link shows the cancelled card. Harmless, but a patient on their home sees a sign-out rather than "cancelled". Decide whether a cancel should leave an invite-link session open to the home.
- *Fixed in S51 (15 Nov):* the "file shared" template's "must include {{link}}" error said "…so the patient can open their questionnaire"; it now says "…so the patient can sign in to see the document" (`Def.LinkFor`).

### From S53's build (18 Nov; [build notes](sessions/S53-files-bucket-aws/build-notes.md); none blocking)

- ~~**The jobs Lambda has `FILES_BUCKET` but no right to it.**~~ **Done 29 Dec** (after S64): it may list the bucket and delete objects (FilesStack's `JobsFilesAccess`); it never reads or writes one.
- **The presigned links last as long as the Lambda's own credentials at most**: a form (15 minutes) or a link (5 minutes) signed just before the function's role credentials are renewed stops working when they expire. AWS renews them well ahead, so it hasn't been seen; a "Try again" covers it.
- **J12 fails when run against QA from the Mac** (6 tests, every time; they pass locally and in the pipeline, which runs inside AWS): its `add` helper (`e2e/journeys/test_j12_observations.py`) clicks **Save reading** and doesn't wait for the save, so with a slow network the next reading's clicks are lost. Fix: wait for the save to finish in `add` (e.g. the new row, or the form ready again). Not S53's (test-only, before S53).
- **Emptying QA's bucket before `make destroy-stacks`** is a hand step (infra/README.md): no auto-delete function, so nothing but the two APIs can delete files.

### From S53's verification (19 Nov; [verify.md](sessions/S53-files-bucket-aws/verify.md); none blocking)

- ~~**A Lambda timeout between the copy and the commit leaves an object with no row** at its final key, where no lifecycle rule applies.~~ **Done in S64:** the daily housekeeping job removes any object over a day old that no `files` row names (`internal/jobs/retention.go` `sweepStorage`).
- **The move has no time limit while it holds the episode's lock** (`context.WithoutCancel` drops the deadline too). Lambda's 25 s limit bounds it today; wrap it in `context.WithTimeout`.
- **A copy the SDK sends again answers 412** (`storage/s3.go` `Move`, `If-None-Match: *`), so the record is a 500, both objects are deleted and the user uploads again. To do better: on 412, check the object at the final key and carry on if it's this upload's.
- **C10: versioning on the files bucket.** Both APIs may delete any object, and a wrong delete of a recorded file can't be undone. Decide with retention and KMS.
- **C10's runbook: a real stage's bucket is kept (`Retain`) with a fixed name**, so a failed first deploy or a stack made again needs the bucket imported or deleted by hand. And on a stage's first deploy the APIs point at the bucket before FilesStack makes it.
- **`STAGING_PREFIX` in `infra/files_stack.py` is a hand copy of Go's `uploads/`**: add a test that reads Go's value, so the lifecycle rule can't drift.
- **`keepUpload`'s comments on `moved`** still say "it's at its final key"; it now means the move was tried.
- **The CDK test for who may use the bucket** reads only inline policies with `s3:` actions; a managed policy or `*` would pass it.

### From S50's verification 1 (15 Nov; [verify.md](sessions/S50-file-storage-staff-files/verify.md); the minor cleanups, none blocking)

- `filesOn`/`filesFeature` are a third copy of the observations and assessments opt-in helpers (`httpapi/files.go`); one helper taking the setting's key would do.
- The read-only status check is copied into a fifth panel (`FilesPanel.tsx`).
- `S3.Head` makes two calls (HeadObject, then a ranged GetObject); one ranged GetObject would do, except for a zero-byte object (refused anyway).
- (Verification 2) `removeFile` repeats `requiredReason` as `optionalReason` plus an empty check (it answers 422, not `requiredReason`'s 400); the visibility check and its message are written twice in `httpapi/files.go`.

### From S50's test report 1 (15 Nov; [report](sessions/S50-file-storage-staff-files/test-report-1.md), all passed, 21 of 21; none blocking)

- **A removed file still shows its visibility badge** ("Shared with the patient") beside Removed, on the episode page and the POA Summary. Consider muting or dropping it once removed (the patient no longer sees it).
- ~~**A stale tab's Download of a file removed elsewhere** doesn't reload the list.~~ *Fixed with verification 1's fixes (15 Nov): a 409 on Download reloads the list.*
- **A row's error stays** under it after later actions on other rows, until a reload.
- (Test report 3) **The Add a file box's "Choose a file first."** stays through unrelated actions (on the list's rows) until a new file is picked.
- **A name over 200 characters is refused only at Upload** (by Go's `upload-url`, still before any bytes are sent); the type, empty and size checks refuse as the file is chosen. The panel could check the length too.

### From S50's build (15 Nov; [build notes](sessions/S50-file-storage-staff-files/build-notes.md))

- ~~**Don't push S50 before S53 is ready (QA would stop starting).** With `CONFIG_STRICT` (AWS) the API now needs `STORAGE=s3` and `FILES_BUCKET`, and refuses the local store; QA's stacks don't set them until S53 adds the bucket. Push S50–S52 together with S53, or have S53's infra change first.~~ *S53 (18 Nov): QA's stacks set them; push S50–S53 together.*
- **C10, the hazard and security logs: A-14 (no virus scan).** Record the accepted risk and its mitigations as built: the type list (PDF, JPG, PNG, HEIC, DOC, DOCX) checked by extension and declared type before an upload is signed, the upload's policy pinning the type and 25 MB, the first bytes checked against the type's signature when the file is recorded (a mismatch is deleted and refused); every download an attachment (`Content-Disposition: attachment`, `nosniff`), never shown inside our site, served from S3's domain on AWS (S53). Known limit: a DOCX is only checked to be a zip, and a PDF's or Word file's insides aren't scanned (macros, scripts).
- ~~**C10, retention:** a removed file stays in storage (S50 answers 2); the retention job must delete the storage objects with the episode's rows.~~ **Done in S64:** the retention job deletes the episode's objects **before** its rows, so a run that dies half-way is safe to run again.
- ~~**S53: a lifecycle rule on the bucket's `uploads/` prefix**~~ *Built in S53 (Rahul, 18 Nov: `uploads/` only, 1 day).* (S50 verification 1): an upload form writes only under `uploads/` (the staging key); recording moves the file to its final key. An upload posted but never recorded (the tab closed) stays under `uploads/`, so expire it there after a day. Locally such files stay in `apps/api/local-files/uploads/` (harmless; delete the folder at will).
- ~~**S53: the patient-api Lambda needs the bucket too**~~ *Done in S53: both APIs, J13's patient half passed on QA (18 Nov); the real iPhone is S53's hand check H-2.* (S51): the patient's routes (`/api/p/episodes/{eid}/files…`) sign uploads and downloads and move and read the uploads, so give the patient-api function `STORAGE=s3`, `FILES_BUCKET` and the same S3 permissions as staff-api, and check a patient's upload and download on QA on a real iPhone (Take a photo, a HEIC, the download).
- **S53: check S3's own error page in the download frame** (S50 verification 1): Download loads the signed link in a hidden frame; an attachment loads nothing, an error page loads and the card says "The file couldn't be downloaded. Try again." Proven on Chromium locally (J13); check an expired S3 link on QA, and on Safari. *S53: J13 now matches S3's link too, but the answer is still the test's own 403, and the expired-link checks on QA used `curl`; S3's real error page in the frame is S53's hand check H-2, in Safari and Chrome (S53 verification 1, finding 1).*
- **S53: the record's move on S3** (S50 verification 3; none blocking, the S3 path isn't used until S53):
  - ~~If `S3.Move`'s `CopyObject` succeeds but its reply is lost~~ *Fixed in S53 (Rahul, 18 Nov): `moved` first, the move `WithoutCancel`; `TestRecordFile`'s lost-reply case.* (the caller leaves and the request's context is cancelled mid-call), `recordFile` (`httpapi/files.go`) leaves `moved` false, so the cleanup deletes only the staging key and the final object has no row. Fix: set `moved` before calling `Move` (deleting a final key that isn't there is no error; no other row can hold it, since `AddFile` ran under the lock), and run the move and the cleanup with `context.WithoutCancel`. Test it with the fake S3 client.
  - ~~The copy, `HeadObject` and ranged `GetObject` run inside the transaction that holds the episode's row lock. Measure a 25 MB record on QA; if it's slow, consider moving outside the lock (the unique key and `IfNoneMatch` already keep two records of one key apart).~~ *Measured in S53 (18 Nov): a 25 MB CopyObject took about 1.1 s from the Mac with the CLI's own start-up, so well under a second from inside AWS. Left inside the lock.*
  - A `Move` that finds the staging object gone (two tabs recording one upload, one refused and its upload deleted) is a 500 "record file"; map `storage.ErrNotFound` there to the 400 "The file didn't arrive. Try adding it again."
- **Small (S50 verification 3):** `optionalReason` (`httpapi/statuses.go`, used by every reason) counts the 1,000 limit in bytes, while the UI and the database count characters, so a long reason in accented or non-Latin text is refused early with a message that says characters. `Local.Head` answers a data file with no `.type` with a raw error (500), not `ErrNotFound` (dev store only).

### From S48's test report 1 (6 Nov; [report](sessions/S48-dasi-prisma-apfel/test-report-1.md), all passed; none blocking)

- **Go accepts a `profile` age or sex that differs from the patient's record.** *Rahul, 7 Nov: refuse it (400). Fixed 7 Nov: `assessment.ProfileProblem`, on every save and Confirm.* Only a hand-made request does it. A Confirm with `patientSex: "male"` on a patient recorded as Other gave a confirmed PRISMA-7 of 4 (Increased risk), shown on the card and the POA Summary as "Profile". *Recommended:* Go refuses a mismatch (400). It holds the date of birth, the sex and the hospital's time zone, so it can compare without evaluating anything.
- **For Rahul: "answer the item highlighted" when the highlighted item is the record's sex** (Other or Not known: PRISMA-7's 2, Apfel's 1, STOP-Bang's G). The card can't answer it; the note under the card explains. *Recommended:* the headline says the record has no male or female instead. *Answered 14 Nov (Rahul): say the record has no male or female → S49a.* *Built in S49a (14 Nov): the headline says so; the note under the card no longer repeats it.*
- **Cosmetic:**
  - the result badge is in capitals, so "6.9 METs" reads "6.9 METS" (`tt="none"` on the badge);
  - the POA Summary's assessment values start about 25 px right of the other values' column.
- **A Poor DASI (or an Increased risk PRISMA-7) doesn't hold auto-triage:** the default rules don't know them. Add rules or defaults with the rules work (after C7), if trusts want it.
- **Unsaved changes on an assessment card are lost on reload without a warning** (as before S48), and **option points reach the patient's browser** (as for STOP-Bang; nothing is shown).

### From S49a's test report 1 (14 Nov; [report](sessions/S49a-c7-followups/test-report-1.md); none blocking, none new in S49a)

- **For Rahul: in Validate, "Saved" shows while a changed number isn't saved yet** (exploring 1). The clinician's Validate copy saves a number only when its box loses focus (the patient's form saves while typing: `textUpdateMode = "onTyping"`, set only in `PatientHQ.tsx`). A reload with the cursor still in the box loses the change, and the header said "Saved". **Recommended:** the same "onTyping" in Validate (and a check that "Saved" waits for the save); a small follow-up.
- **Fixed 30 Dec (the demo HQs have S62's disclosures, and the seed updates an old copy):** ~~**The seeded Demo HQs with a number question are always auto-triaged on send** (exploring 2): the default rules' Low risk fires and no answer gives a grade or a red flag, so a sent one goes to Ready for admission with read-only sets. A test plan that validates one needs another HQ.~~
- **Cosmetic: the Preview's and Test the whole HQ's Sample patient → Age box keeps its up/down arrows** and Up/Down step it (Mantine `NumberInput`, `HqTestPage.tsx`; exploring 3). It's a sample patient's age, not an answer; `hideControls` would match the answer boxes.
- **Cosmetic: the assessment cards' number boxes have no `inputMode`,** so a tablet shows the full keyboard (Observations use `inputMode="decimal"`; exploring 4).
- **For C10: the audit log grows with every list view** (exploring 5): locally each Episodes list logs every id in the hospital (about 4,380), and each page load logs it twice in the same second (likely React's development double fetch; check in a production build). Cara's CSV alone was 441 MB. The split works; a busy clinician's export on a real trust will be large.
- **For a privacy review: the Audit page's Patient filter puts the patient's name in the address** (`…/audit?patient=…`, so in browser history and proxy logs; S11's design; exploring 6).
- **Minor: the Questionnaires search may cap its results,** so "Demo risk" didn't show Demo risk HQ among dozens of "E2E J12 …" HQs matched by description (exploring 7).

### From S49a's verification 2 (14 Nov; [verify.md](sessions/S49a-c7-followups/verify.md); none blocking)

- **Cosmetic: with the record's sex Other or Not known, an assessment card still says "Confirm once every item has an answer."** under Confirm (`AssessmentsPanel.tsx`), though the headline now says the score can't be worked out. Hide the hint when the only missing item is the sex.
- **For Rahul / C10 accessibility: number boxes ignore Up/Down but are still `spinbutton`s to a screen reader** (`lib/numberBoxes.ts`, the builder's addition beyond the brief). *Recommended:* keep it, and check it in C10's accessibility review; dropping the arrow-key part is one line. *Answered 14 Nov (Rahul): keep it; check it in C10's accessibility review.*
- **Cosmetic, Preview only: a stale "A number"** under an earlier-answers box when a saved test case loads a number over a mistyped one (`PlainNumber` in `EarlierAnswers.tsx` keeps what was typed).
- **Trivial: `TestAuditCSVSplitsALongList` checks cells in runes, not UTF-16 units** (its UUIDs make them equal; `TestCellParts` guards the UTF-16 rule).

### From S49a's test report 2 (14 Nov; [report](sessions/S49a-c7-followups/test-report-2.md); cosmetic, none new in S49a)

- **Cosmetic: the editor's BMI button is greyed out with no reason** (exploring 1). A BMI must be alone on its page (`AddContentBar.tsx`), so on a page with any question the button is disabled, and hovering says nothing. A tooltip ("A BMI needs a page of its own") would tell the author to add a page.
- **Cosmetic: the Preview's earlier-answers error says only "A number"** under a box holding `abc` (exploring 3); other number checks say a full sentence. Author's Preview only.
- Also seen again: the assessment cards' number boxes have no `inputMode` (report 1, exploring 4, above); today's audit CSV for Cara alone was 90 MB, 12,070 rows (report 1, exploring 5, above).

### From S49's build (7 Nov; [build notes](sessions/S49-must-falls-vte-rockwood/build-notes.md); go-live items, none blocking now)

- **Licences before go-live (C10; S49 answers 2):**
  - **MUST:** BAPEN's permission, a signed licence and a fee for commercial use (its form lists £20,000 + VAT per country for an EPR that trusts pay for; 12-month contracts). Keep the cut-offs and scores unchanged, call it a *screening* tool, and show BAPEN's attribution line (in `MUST.source`).
  - **Clinical Frailty Scale:** ask Dalhousie through its permission portal; a vendor "may require a license", fees by duration and scope.
  - **Morse Fall Scale:** the author's (Dr Janice Morse's) permission; free of charge.
  - **VTE:** © Crown copyright 2010, free under the Open Government Licence; confirm the attribution wording.
- **A clinician checks the wording and bands before go-live:**
  - **MUST:** the weight lost as a % of the weight before (now + lost), rounded to 1 decimal place and scored as shown; the patient's two questions are ours. Two edges to decide (S49 verification 3): 89.6 kg now and 10 kg lost is 10.04%, shown "10%" and scored 1 (BAPEN's >10% is 2); 95.8 kg and 5 kg is 4.96%, shown "5%" and scored 1 (BAPEN's <5% is 0). Scoring the unrounded figure would fix both but could show "10%" beside a score for over 10%.
  - **Morse:** the bands 0–24 Low, 25–44 Moderate, 45+ High (Morse leaves the cut-offs to each hospital); the patient's two questions and the clinician's option labels are ours.
  - **VTE:** the form's mobility step is left out (every pre-op patient is surgical); the result's band names are ours; the patient's 9 questions are ours.
  - **Clinical Frailty Scale:** the level names only, no descriptions; check that clinicians want the descriptions (they're Dalhousie's copyright).
- **The VTE card is long (30 Yes/No items, 19 for the clinician).** A "No to the rest" button would save clicks but is a blanket answer; add it only if clinicians ask.
- **For Rahul: the mouse wheel changes a focused number answer** (S49 test report 1, exploring 1). On a desktop, scrolling over a number box that has focus moves its value (a patient's 6 kg became 5). It's the browser's behaviour for every number question in every HQ, older than S49; phones are unaffected. A fix would stop the wheel changing number boxes in the patient's form (and the clinician's). **Recommended:** fix it in the next small session, since a number feeds scores. *Answered 14 Nov (Rahul): no wheel and no spinner on any number box → S49a.* *Built in S49a (14 Nov): no wheel, arrow keys or spinner on any number box ([build notes](sessions/S49a-c7-followups/build-notes.md)).*
- **For Rahul: should the audit log's "Listed episodes" row keep every episode id?** (S49 verification 3; older than S49, S11.) One list request's row holds every id listed, and its export cell grows with the hospital's list: a spreadsheet cell holds 32,767 characters, about 860 episodes. Options: keep them all (the log is complete), or store the count and the filter and export the ids elsewhere. *Answered 14 Nov (Rahul): keep every id; the CSV splits a long row → S49a.* *Built in S49a (14 Nov): "part 1 of N" rows.*
- **For a clinician: a confirmed assessment card hides its "since Confirm" line while it has unsaved changes** (S49 test report 8, exploring 3). The yellow line ("The HQ now gives 3 kg…") is worked out only for the card as confirmed (`!changed`, S47 answers 6); once an item is changed it goes, and Save takes the HQ's new value for the items not typed. Undo brings the line back. Ask a clinician whether the line should stay while editing.
- **For a clinician: a saved MUST weight can't be emptied back to the hospital's** (S49 test report 8, exploring 2). Emptying a box that had a value asks for one ("Enter a number"), and Undo goes back to the saved card, so the hospital's numbers have to be typed in. As designed since S47; noted in case clinicians want a "use the hospital's" action.
- **Cosmetic: an assessment card's menu list opens to the right of its box** (S49 test report 6, exploring 3). On the Morse card the Gait menu's open list starts about 110 px right of the closed box (`comboboxProps` width 300, position `bottom-end` in `AssessmentsPanel.tsx`). Readable, and each choice can be picked. *→ S49a (Rahul, 14 Nov).* *Built in S49a (14 Nov): it opens lined up under its box.*
- **Go accepts any source but profile on an assessment item** (S49 verification 1, finding 4): `Check` refuses only an observation on a choice item, so a hand-made save could call the CFS level "HQ" or MUST's weight lost "observation". Provenance only, from an authorised clinician; the score is the same. Tighten it (each item's allowed sources in the content, beside `labels`) if audits need it.
- **MUST, Morse, VTE and the CFS don't feed the rules or auto-triage** (out of scope, as DASI's and PRISMA-7's).
- **Flaky e2e: J7 can find 2 captured texts for its "new" mobile** (S49 verification 7). `made_up_mobile` picks one of 1,000 numbers, and a local database with thousands of captured messages makes a repeat likely. Ofcom's drama range has only these 1,000. Fix: also filter the captured messages by time, or by the patient's surname. *→ S49a (Rahul, 14 Nov).* *Built in S49a (14 Nov): J7 counts only the texts captured after it starts (by message id).*
- **For Rahul: on MUST, changing a saved BMI that was typed where the hospital has no height empties the hospital weight on screen** (S49 verification 7, finding 1). A reload brings the weight back, as Rahul's 13 Nov rule says. `withDraft` takes "typed into a gap" to mean "had no source", and a saved BMI has one. The card goes Incomplete until the weight is typed again: it never under-scores. **Recommended:** fix it in the next small session with a gap flag worked out once in `assessmentItems`, which also removes the pairing rule's duplication. *Answered 14 Nov (Rahul): fix it → S49a.* *Built in S49a (14 Nov): `fillsGap`, worked out once in `assessmentItems`.*

### From S48's build (6 Nov; [build notes](sessions/S48-dasi-prisma-apfel/build-notes.md); go-live items, none blocking now)

- **Licences before go-live (C10; S48 answers 1),** beside STOP-Bang's from UHN:
  - **DASI:** a licence from Greenlight Health, its exclusive licensor (for Dr Mark Hlatky), "based on use case"; no fee is published.
  - **PRISMA-7:** permission from CESS (Centre d'expertise en santé de Sherbrooke) for an electronic version.
  - **Apfel:** no licence found (a published risk score); confirm.
- **A clinician checks the wording and bands before go-live:**
  - **DASI:** the twelve items as Hlatky et al. (1989) are commonly reproduced (US wording: "a block or two", "yardwork"); check them against the licensed version. The band "Poor functional capacity" at 34 or less is from Wijeysundera et al. (BJA 2020).
  - **PRISMA-7:** the wording and scoring of the BCGuidelines.ca form (2017), every Yes one point, question 6 too. The lower band's label, "Not at increased risk", is ours (the source names only the 3-or-more band).
  - **Apfel:** the three questions' wording is ours (Apfel names risk factors, not questions): "Do you smoke?", the PONV or travel sickness question, and "Will the patient be given opioids after surgery?". The bands are named by the published incidence ("PONV risk about 39%"); Apfel defines no low, moderate or high.
- **The Rules page's "(not in this HQ)" scores are STOP-Bang's only,** as the default rules name it. A rule on DASI's or PRISMA-7's band is written in an HQ that holds the score.

### From S47's answers 6 (6 Nov; [build notes](sessions/S47-assessments-stopbang/build-notes.md), not blocking)

- **A confirmed assessment's "changed since" line has no "Use the new values" button.** To take a new hospital BMI the clinician types it, so B says "Entered by clinician", not "Hospital BMI". A button that drafts the fresh items with their sources (then Confirm) would keep the source. Add it if clinicians ask. It would also clear a box whose only lines are the record's age or sex: today that needs another item changed, as a change back to the confirmed value isn't a change (S47 test report 4).

### From S47's verification 2 (6 Nov; [verify.md](sessions/S47-assessments-stopbang/verify.md), minor, none blocking)

- **"Today" in the Assessments card is the browser's clock, but the Confirm day is the server's `now()`.**
  - Since S47's answers 7, a Confirm stores the age the card worked out: the browser's "today", taken when the card's items were last built (`prefillFrom` → `patientOn`). It isn't taken at the click.
  - So a card left open across midnight before the patient's 51st birthday, or a browser whose clock is a day off, can store 50 against a Confirm dated the birthday. The score is then one point (A) lower than the day's.
  - The next load's yellow box then says "The patient's record now gives an age of 51 that day (50 when confirmed)", so it shows itself.
  - Fix if it matters: take the age at the click, or have Go stamp the Confirm with the day the browser sent (S47 verification 4).
- **From S47's verification 3 (minor, none blocking):**
  - **`questionnaire_versions.updated_by` and `chapters.updated_by` may now be NULL for a trust's rows too** (migration 00038; only `questionnaires` has the owner check). Every Go write passes a real user, so only hand-written SQL could do it. Such a version would drop out of the trust's list (the editor join is an inner join). Fix: a check or trigger tying a NULL `updated_by` to a platform questionnaire.
  - **A JSON `null` answer to the BMI gets the BMI's limits message** ("BMI: a number from 5 to 150."), as `fits`/`isNumber` read `null` as 0. Only a hand-made request sends one, and it's still refused (400). Cosmetic. *Fixed in S48: Go refuses any empty (`null`) answer as "that answer isn't one this assessment takes", the age's too (which `fits` had let through).*
- **`useEpisodeHQ` keeps its error after a later reload succeeds** (`apps/web/src/features/episodes/hq.ts`, from before S47). The Assessments card then stays blocked with "Reload the page to save or confirm", which is the remedy, so it fails safe. Clear the error on success when the hook is next touched.

### From S44c's build (28 Oct; [build notes](sessions/S44c-c6-last-answers/build-notes.md), none blocking)

- **Checked clicked while an auto-triaged episode is On hold (or Not ready) ends the held message** (no text), so an Undo back to Ready for admission afterwards sends nothing: the clinician has checked it. Keeping it held would need Checked to wait for the status too; say if that matters.
- **A Question Set cleared because another set's change hid it loses its pre-filled answers too** (they were shown before the change), so if the patient flips back, the set opens empty, without its "Your earlier answers" card. As Rahul's "clear on hide" intends; noted in case the pre-fill should come back.

### From S44c's test report 3 (28 Oct; [report](sessions/S44c-c6-last-answers/test-report-3.md), none blocking)

- **Cosmetic (editor):** on a page that already holds a question, the BMI and Ready-made score buttons are greyed out with no tooltip; "BMI goes on its own page" would tell the author why.

### From S44c's test report 5 (28 Oct; [report](sessions/S44c-c6-last-answers/test-report-5.md), none blocking)

- **Wording:** when a rule's "score isn't in a band" names an author's score that's been deleted, the Publish window's auto-triage line leaves that test out ("ASA I–II, no red flags → Ready for admission"). Publish is refused anyway (F5's problem), so nothing goes out with it.

### From S44c's verification 4 (28 Oct; [verify.md](sessions/S44c-c6-last-answers/verify.md), notes from `/code-review high`, none blocking)

- **N9: `writeChapterGone` (`chapters.go`) treats any error re-reading the version as "This Question Set has been deleted." (409)**, a database failure included; a 500 would be truer. Rare.
- **N10: a save marked `cleared` that unticks one box of a checkbox answer also counts as a clearing save** (`["a","b"]` → `["a"]` passes `<@`), so Start fresh stays open. Only a hand-made request can do it (the form marks only its own clearing saves, which drop whole answers), and it only lets the patient start their own set fresh. Tighten to "the same keys or fewer, each unchanged" if it ever matters.
- **For knowing: a clearing save still moves `revision`, so the row's `started` is true.** No effect today: `started` is read per form (any set started), and a clearing save follows the patient's own save in another set, which is already started.

### From S44c's verification 1 (28 Oct; [verify.md](sessions/S44c-c6-last-answers/verify.md), notes, none blocking)

- **N1, for Rahul before go-live: Checked clicked while an auto-triaged episode is On hold or archived drops a held message for good** (`CheckEpisodeTriage` clears it), so an Undo back to Ready for admission then sends nothing. As decided in S44c (the brief scopes the re-hold to "not yet Checked"); confirm with Rahul. (Same as the first note under "From S44c's build".)
- **N2: a content save racing another author's delete still says "Someone else changed this chapter…"** (`saveContent`'s no-row branch); rename and delete say "This Question Set has been deleted.". A small wording gap; re-check whether the set still exists there too.
- **N3: `notBand` passes when the score is Incomplete.** Only auto-triage is held for an Incomplete score, so an author's own `notBand` rule with a task, flag or suggestion still fires when the band couldn't be decided. The defaults are safe (auto-triage only). Consider holding such a rule, or warning authors.
- **N4: another trust's Question Set id gets 404 "This Question Set has been deleted."** Nothing leaks (a missing id gets the same), but the wording is odd for an id that never existed. The builder's choice.
- **N6 (verification 2): `clearHidden` (`PatientHQ.tsx`) updates `lastSaved` before the clearing saves of other sets come back.** If one fails (not a conflict), later comparisons no longer see those answers as shown, so the server keeps them until the send drops them; and it replaces that set's draft with the server's copy minus the hidden answers, so an earlier failed, unsaved draft there is lost. Both rare (a failed save already shows "Not saved"); the send's backstop covers the first.
- **Verification 2 (for knowing):** the new defaults reach only new HQs (as the brief says), so the seeded and QA HQs keep the old Low risk rule.
- **N7 (verification 3): two ways a hidden answer stays saved until Finish or the send** (the screen agrees with the model; S44a's backstop drops it at send): the save made when leaving a set by an in-app link within the 0.6 s pause doesn't call `onSaved`, so answers that change hid in *other* sets aren't cleared then (the next `clearHidden` moves `lastSaved` past them). The second way (a typed change showing a question that's then hidden again before the save) was fixed with F4: a question such a change shows is remembered as shown.
- ~~**N8 (verification 3): a clearing save could stop Start fresh on a pre-filled set never opened.**~~ *Answered 28 Oct (Rahul, answers.md 8): a clear the app makes mustn't count; built in S44c (`cleared_saves`, migration 00036).*
- **J7 is flaky on a long-lived local database (not S44c's):** `made_up_mobile()` picks from the 1,000 made-up numbers, so the captured-messages page can find earlier runs' messages to the same mobile ("count 1, got 2" or 3, three times in S44c's runs; it passes alone). Filter by the invite's text or time, or use a number not used before.
- **N5, tidy-ups for later:** `clearedAnswers` turns every other set's JSON into text on each autosave; `shownToPatient` repeats `shownAnswersOnce`'s visibility walk, and Validate builds every patient set's survey to read one; "is the held message still for this status" is written twice (`episodes.go`, `statuses.go`); `samplePatient.ts` only re-exports `SEXES`.

### From S44c's test report 2 (28 Oct; [report](sessions/S44c-c6-last-answers/test-report-2.md), none blocking)

- **Cosmetic:** in a stale editor tab, the red "This Question Set has been deleted." banner stays at the top after choosing another set; it's replaced only by the next error.
- **The POA Summary shows no STOP-Bang answers or score** (either tab); the score's value, including Incomplete, shows only on Validate. Older than S44c; say if the score should be on the POA Summary.
- **Wording (S44b's):** General notes say "Anaesthetist ASA grade set to 3" / "changed from 3 to 4", while the rest of the page says "ASA III" / "ASA IV".
- **Test data:** an e2e run moves the QA jobs clock forward and runs the jobs over every open episode, so manual-test episodes get future-dated reminder and "Not responding" notes. Harmless.
- **Keyboard:** on Validate, Tab from the last answer goes to the header's hospital select, not the Validate button (an existing layout matter).
### From S44a's build (27 Oct; [build notes](sessions/S44a-c6-followups/build-notes.md), none blocking)

- ~~**The old local database is kept as `sj_before_s44a`**~~ (the reset renamed it; dropping it was refused). Drop it when happy: `docker compose exec -T db psql -U sj -d postgres -c "DROP DATABASE sj_before_s44a"`. *Dropped 28 Oct (Rahul, by the S44c conductor).*
- ~~**`form_outputs` now also holds what was sent**~~ *Verification 1, finding 6: fixed; the stored result leaves `sent` out (`Result.Stored`).*
- ~~**"Keep only what the form showed" is one pass**~~ *Verification 1, finding 2: fixed; it repeats until nothing changes, so what's frozen is what every view shows.*
- ~~**For Rahul (S44a verification 1, finding 2): the patient's own form can show a follow-up that won't be kept.**~~ SurveyJS keeps a hidden question's value until the form is completed, so in a chain (B Yes shows A, A Yes shows C; then B back to No) the patient's screen still shows C, through A's old answer, but on send A and C are both dropped (now repeated until stable), as every later view would hide C. Options: (a) **recommended:** keep it (rare; what's stored is consistent with every staff view, and the clinician's correction brings the questions back empty); (b) the patient's form clears an answer when its question is hidden (SurveyJS's `clearInvisibleValues: "onHidden"`), so screen and stored answers always agree, but a patient who flips a question loses the follow-up's answers. *Answered 28 Oct (Rahul): Clear on hide → [S44c](sessions/S44c-c6-last-answers/brief.md).* *Built in [S44c](sessions/S44c-c6-last-answers/build-notes.md) (28 Oct).*
- ~~**For Rahul (S44a verification 1, finding 5): a held auto-triage message can be lost after an Undo or an un-archive.**~~ Every status change by hand now ends the wait (the fix for the double send), but Undo and un-archive send no message of their own. E.g. auto-triaged to Ready for POA with "wait for Checked": On hold, then Undo (or archive, then un-archive) → back at Ready for POA with nothing pending, so Checked sends nothing and the patient is never told. Options: (a) **recommended:** keep the message pending when a change lands back on the auto-triaged status; (b) leave it (the clinician can send the status by hand). *Answered 28 Oct (Rahul): Keep it held → [S44c](sessions/S44c-c6-last-answers/brief.md).* *Built in [S44c](sessions/S44c-c6-last-answers/build-notes.md) (28 Oct).*
- ~~**For Rahul (S44a test report 3, not S44a's): a high STOP-Bang alone doesn't stop the default Low risk rule.**~~ In the Preview, STOP-Bang 8 (High risk) with no ASA grade still fires "Low risk: auto-triage to Ready for admission": the rule tests the suggested ASA and red flags, and a score's band is neither. An author who wants it to count adds a rule on the band, or gives the High band a red flag or an ASA grade. Say if the platform defaults should include one. *Answered 28 Oct (Rahul): A High STOP-Bang holds back the default Low risk auto-triage → [S44c](sessions/S44c-c6-last-answers/brief.md).* *Built in [S44c](sessions/S44c-c6-last-answers/build-notes.md) (28 Oct).*
- ~~**From S44a's test report 4 (wording, for Rahul):**~~ on Validate for a set the patient never saw (one their form hid when they sent), a clinician's answer adds "Patient answered: no answer" under it. Accurate, but it could read as the patient skipping the question; "Not asked of the patient" would be plainer if the wording matters. *Answered 28 Oct (Rahul): No "patient answered" line at all on a question the patient never saw; the clinician answers it → [S44c](sessions/S44c-c6-last-answers/brief.md).* *Built in [S44c](sessions/S44c-c6-last-answers/build-notes.md) (28 Oct).*
- **From S44a's verification 2 (minor, not blocking):**
  - ~~**Complete review refused on an episode past review**~~ (On hold, Not ready, or auto-triaged straight past Ready for review, which nobody reviewed) says "The HQ review is already complete." (`reviewNotOpen`). The old wording was as loose; "This episode isn't waiting for review any more." would be plainer for those. *Answered 28 Oct (Rahul): Fix → [S44c](sessions/S44c-c6-last-answers/brief.md).* *Built in [S44c](sessions/S44c-c6-last-answers/build-notes.md) (28 Oct).*
  - **S45 should also measure Publish's evaluate call:** Publish holds the version's row `FOR UPDATE` for the whole call, so every save to that draft waits on it (S44a's "what's checked is what's published"; answer 12 already says measure the calls under locks in S45). *Measured on QA in [S45](sessions/S45-evaluate-lambda/build-notes.md) (29 Oct): a cold start loads in about 230 ms, a send's call takes 150–350 ms, Publish's 1–12 ms, Complete review's under 1 ms, all well under the 1 s that would need Rahul (S44a answer 12), so the calls stay inside the locks.*
  - ~~**`scoreAsShown`'s cache of parsed scores is never cleared**~~ (`scores.ts`, keyed by expression text). Small in practice and a Lambda recycles it; bound it if S45 keeps a warm process. *Built in [S45](sessions/S45-evaluate-lambda/build-notes.md): emptied once it holds 500 (a Lambda's process serves many calls while warm).*
- **From S44a's verification 3 (minor, not blocking; wording and a stamp, no wrong data):**
  - ~~**A published version's "last changed by" can name an author whose save landed just before Publish.**~~ `touch` (`chapters.go`, `TouchVersion`) runs after the save as its own statement with no draft check, so it can wait for Publish and then overwrite the publisher's `updated_by`/`updated_at`. Older than S44a. Fix: `AND status = 'draft'` in `TouchVersion`. *Answered 28 Oct (Rahul): Fix → [S44c](sessions/S44c-c6-last-answers/brief.md).* *Built in [S44c](sessions/S44c-c6-last-answers/build-notes.md) (28 Oct).*
  - ~~**A clinician's save that waited for a Complete review is refused with "someone else saved" wording**~~ (`validation.go`, `saveAnswers`: the message comes from the status read before the wait). Re-read the status after no row, as `saveContent` now does. *Answered 28 Oct (Rahul): Fix → [S44c](sessions/S44c-c6-last-answers/brief.md).* *Built in [S44c](sessions/S44c-c6-last-answers/build-notes.md) (28 Oct).*
  - ~~**Renaming or deleting a Question Set another author has just deleted says "Only draft versions can be changed."**~~ (`updateChapter`/`deleteChapter` treat 0 rows as published meanwhile). "This Question Set has been deleted." would be right for that case. *Answered 28 Oct (Rahul): Fix → [S44c](sessions/S44c-c6-last-answers/brief.md).* *Built in [S44c](sessions/S44c-c6-last-answers/build-notes.md) (28 Oct).*
- **Efficiency (S44a verification 1, finding 7):** a send builds the patient-view surveys several times (`shownAnswers`'s passes, then `hqSets` again for `patientSets`; `hqSets` could return each set's hidden names); Validate reruns `hqSuggestedAsa` on every change; the Publish window sends one `/codes` search per distinct code (and the ASA warning quietly doesn't show if the search misses the exact code); `keepSent` re-reads `ListEpisodeAnswers` that `evaluateSent` just loaded.
- **Validate works out the suggested ASA on every change** (every set's survey); debounce it if a big HQ feels slow.
- **Display ages** ("age 46" on the episode and patient pages) still use the browser's date; only the age the HQ's rules use is at the hospital's time zone.
- **From S44a's test report 1 (exploring, not changed):**
  - E2: a score's card counts a deleted question as "in earlier Question Sets". S38's, listed below; Publish names it.
  - E5: a rule's suggested status writes no General notes line. As S43 built it: only tasks, flags and a new requirement get one; CLAUDE.md's "each with an automatic General notes line" is loose.
  - E6: the POA Summary shows a score's value only through its band's disclosure.
  - E7: once, the Preview's score card lagged the outputs panel after a sample-sex change. Not reproduced.
  - E8: a hidden set's Validate page opens by URL, empty. Fine, since a correction may bring it back.
- **`test_audit.py::test_a_list_row_names_ten_patients_and_counts_them_all` is flaky:** the "N patients" tooltip sometimes doesn't appear on hover. It failed twice in a row in S44a's runs, then passed twice alone; the audit page wasn't changed.

### From S44's test report 1 (27 Oct; all passed, 15 of 15; exploring notes, no code change; [test-report-1.md](sessions/S44-server-checks/test-report-1.md))

- **A repeated Complete review says "The HQ review is already complete, so the answers can't be changed."** (two at once: one 204, the other this 409). The wording suits a save, not a second Complete review; it's `notInReview` in `validation.go`, older than S44. A plainer line for this case would be "The HQ review is already complete." *Answered 27 Oct (Rahul): Fix → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
- **The "Send your answers?" window's text stays in the page after a send** (`get_page_text` finds it below "Thank you"); it's closed and not visible. Cosmetic, probably older.
- **Hand check for Rahul:** the patient's form at 390×844 (T-01, T-02, T-05); the tester's window couldn't be resized. S44 adds nothing visible.
- **Fixed 30 Dec (the seed publishes the new version):** ~~**Data note:** Trust A's published Demo pre-op HQ in the local database is v5 (23 Oct) with no rules, so its sends aren't auto-triaged; re-seeding doesn't replace it.~~

### From S44's verification 1 (27 Oct; [verify.md](sessions/S44-server-checks/verify.md), none blocking)

- **A save that clears a validation can slip past Complete review's check.** `SaveClinicianAnswers` checks the episode is Ready for review without taking the row lock that Complete review holds. So if a second clinician re-saves a set without Validate at the same instant, the review can still complete. A `FOR SHARE OF e` in the save would close this. *Answered 27 Oct (Rahul): Fix → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
- **Complete review's evaluator call holds the episode row** for up to 5 s if the service is slow. The send has done the same since S41. Watch it with S45's Lambda cold starts. *Measured on QA in [S45](sessions/S45-evaluate-lambda/build-notes.md) (29 Oct): a cold start loads in about 230 ms, a send's call takes 150–350 ms, Publish's 1–12 ms, Complete review's under 1 ms, all well under the 1 s that would need Rahul (S44a answer 12), so the calls stay inside the locks.*
- **The patient's age at sending:** Go works it out in the hospital's time zone and the browser in the viewer's. They can disagree on a birthday around midnight, so Go could name an age-conditioned set the page doesn't show. *Answered 27 Oct (Rahul): The browser uses the hospital's time zone → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
- **Cleanups:**
  - `submitForm` reads the answers twice.
  - `unvalidatedSets` makes an extra query only for the time zone.
  - The set-building loop is copied in `evaluateSent` and `unvalidatedSets`.
  - `Recorder.Hide` doesn't clone its slice.

### From S43's test report 1 (27 Oct; [test-report-1.md](sessions/S43-rule-actions/test-report-1.md), exploring)

- **Cosmetic, narrow windows (about 500 px):** a long flag name (up to 100 characters) squeezes the Flags card's **Clear** button to "Cle"; the greyed "Undo: back to Ready for admission (add the anaesthetist's ASA grade first)" is cut off (the red line under it still says why). ([test report 3](sessions/S43-rule-actions/test-report-3.md), notes 1–2)
- **One send's flags and tasks list in a random order:** they share one `created_at`, so `ORDER BY created_at, id` falls back to the UUIDs. The rules' order would read better (e.g. a sequence column, or ordering by insert). Nothing is wrong or missing. (Note 3)
- **Accessibility:** two rule tasks with the same title for different teams both have the button name "Complete: Book anaesthetic review"; the name could include the team. (Note 4)
- **S20's Undo chain, to confirm:** after an Undo back to Ready for admission, the next Undo offered goes back to the change before the undone one ("back to Ready for POA"), not to the status just left (On hold). Probably intended (undo walks back through the history); not S43's. (Note 5)
- **The General notes word ASA grades as numbers** ("Anaesthetist ASA grade set to 3", S20's wording) while the page says "ASA III" everywhere else. Cosmetic; changing it means changing the older tests that check the line.
- **From verification 2 (minor):** the red "… Add it on the POA Summary." line also shows on a cancelled or archived episode, whose grades can't be changed (`StatusControl.tsx`). The requirement is checked in four places (`applyStatus`, `statusView`'s moves and undo, `autoTriage`), not in `internal/episode`'s table; folding it into `episode.Check`/`Options` would cover any new path into Ready for admission. `ActionsOf`'s flag-name check copies `asarules.Check`'s instead of sharing a helper.
- **Test fix in verification 2:** `TestRuleActionsOnSend`'s two-teams case assumed the tasks' order, which is random within one send (note 3 above), so it failed about half the time; it now compares the teams as a set.

### From S26's test report 1 (23 Oct; [test-report-1.md](sessions/S26-prefill-clinician-cross-trust/test-report-1.md), exploring)

- **Validate shows a false "Patient answered: no answer" under a repeating list's column** (Your allergies, "What happens when you have it?") when the patient's and the clinician's rows are identical. It's older than S26 (also on an episode with no pre-fill), and the POA Summary isn't affected. Look at `showCorrections` (`corrections.ts`) for questions inside a dynamic panel: it compares a row's cell by its name against the set's top-level answers.
- **From S26's verification 1 (notes):** a list row that loses only some cells (columns the new list lacks) drops them without a word, as S25 decided; this matters more across trusts. Every open re-reads each other trust (since S27: every one with a sent HQ for the account, not only agreed ones), and writes a `prefill.read` row under it, while some patient set has no row. ValidateSet's "N answers here were pre-filled" line is counted once at load, while the markers redraw.
~~- **Rahul to judge: another trust's answers become the form's own trust's once sent.** Answers copied from Trust B into a Trust A HQ are Trust A's patient answers once sent. A later Trust A HQ is then pre-filled from them, marked only with the Trust A HQ, even after Trust B switched its setting off. This fits "answers already copied stay" (S26 answers Q2), but the clinician can't see that the value first came from Hospital B1. Options: carry the original source along when a pre-filled answer is copied again, or say it in the hazard log (OPS-04, C10).~~ *Settled 24 Oct (Rahul): fine — decisions.md §2, 24 Oct.*

### From S26's verification 2 (23 Oct; [verify.md](sessions/S26-prefill-clinician-cross-trust/verify.md), minor)

~~- **Rahul to judge: what the patient's Yes covers.** The consent question names only the hospital and month of the trust's newest sent HQ ("Use the answers you gave Hospital B1 in October 2026?"). A Yes, though, lets Go use every HQ the person ever sent to that trust, at any of its hospitals and on any date, for every later HQ at any trust that allows it (stored per account and source trust, as answers.md Q3 says). The card says "We'll only ask you this once" but not that later HQs use them too. Options: say so on the card ("…and in later questionnaires"), or name the trust rather than one hospital.~~ *Settled 24 Oct: the question goes away; answers are always copied, with a message (decisions.md §2, 24 Oct).*
- **Hazard log (OPS-04, C10): a platform library key that one trust rewords.** Across trusts a platform library key matches "by link" even if one trust changed the question's text before its first publish (Rahul's rule after S26 verification 1). Choices are mapped by option text, so a different option set doesn't fill, but a Yes/No question reworded to mean something else ("Do you smoke?" → "Have you ever smoked?") would. Keys are generated (`q_xxxxxx`), so a trust's own question can't take a library key by accident. The build notes' hazard-log section (line 216, "by wording only") predates Rahul's rule; update it when C10 writes the log.
- **A repeating group's row with only a clinician-only cell refuses the whole list** (`prefill.fitRows`): that cell counts as an answer but isn't copied. On the safe side; count only cells that would be copied.
- **`PrefillEntry.fromForm` is typed as always present** (`packages/clinical/src/prefill.ts`), but Go leaves it out for another trust's entry. Nothing reads it; make it optional.

### From S25's verification (23 Oct; [verify.md](sessions/S25-prefill/verify.md), minor)

- ~~**For S26: a pre-filled row has revision 0, the same as "no row yet"**, so a tab loaded before a set was pre-filled can overwrite it on its first save without a 409 (`SavePatientAnswers`). The patient's typed answers win, but the `prefill` map then describes answers no longer in the row, so "changed by patient" would mislead. Give pre-filled rows their own starting revision, or refuse revision 0 against an existing row.~~ *Done in S26: a pre-filled row starts at revision 1 (migration 00026; `TestPrefillRevision`).*
- ~~**For S26: a repeating-list row whose only non-empty cells are in columns the new list lacks is dropped** (`prefill.fitRows`). It can't happen within one trust (S23's lock, `SameWording`). For other trusts, refuse the whole answer instead ("if in doubt, don't fill").~~ *Done in S26: such a row refuses the whole answer, for every trust (`TestEmptiedRowRefusesTheList`).*
- ~~**For S26: a Question Set hidden by a set condition is pre-filled too** and sent as it is; the clinician's view and the POA Summary skip hidden sets. The clinician's markers should mark only shown sets and questions.~~ *Done in S26: the markers come from `prefillMarks` over the questions shown, in the sets shown (`shownSets`); still pre-filled and sent, as before.*
- **A second, different card button (another tab) returns 204** and that tab carries on as if its choice were recorded; Go keeps the first. Return the stored choice so the page follows it.
- **Small:** `awaitsCheck` builds a second SurveyJS model per pre-filled set on each list render; ~~the "started" rule is copied in `accounts.sql` and `jobs.sql` (one SQL function would do);~~ (*S26: one generated column, `episode_answers.started`*) `showPrefillMarkers`' clean-up is never called (harmless: the model is built once per set).

### From S25's build (23 Oct)

- **Before demoing pre-fill on QA:** QA's Neon database has neither the library-based Demo pre-op HQ (above) nor the seeded **Demo follow-up HQ**. The seed adds the follow-up HQ on the next `make seed` there, but it shares keys with the new Demo HQ only.
- **Pre-fill reads every earlier submitted form's Question Sets in full on each first open** (`ListPrefillSources`), and repeats until each set has a row. Fine at today's sizes. If a patient ever has many long HQs, cache or limit to the newest few forms.
- **`ListPrefillSources` adds one more copy of the HQ-form join** (`f.kind = 'hq'`). The `episode_hq` view idea (S18 verification, item 5) still stands for C7/C9.
- **A hidden pre-filled answer is sent if the patient sends without finishing that section** (as a hidden typed answer is). Outputs and the POA Summary skip hidden questions, ~~but S26's clinician markers should only mark questions shown~~ and so do S26's clinician markers.
- **The patient's details box shows "Sex female" in lower case** (S25 test report 1, found 2): the profile block's template prints `{patientSex}` as stored. Older than S25; capitalise it, or map it to a label, in the template.
- **The audit journey's tooltip check flakes** (`test_audit.py::test_a_list_row_names_ten_patients_and_counts_them_all`, seen in S25's e2e runs): the hover's tooltip sometimes doesn't appear; it passes on its own.
- **The statuses journey's stale-tab check flakes under the full run's load** (`test_statuses.py::test_a_stale_tab_is_told_and_keeps_its_input`, S20's; seen in S22's, S24's and S27's verification 3 runs): the second tab's Save went through with no "changed since you opened it", as if the tab had loaded after the first tab's save. It passes on its own. Likely fix: wait for the second tab's ASA fields to show before the first tab saves.
- **The hazard log (OPS-04, C10)** should cover: the newest-form rule, wording matches, "Everything is still correct" skipping the patient's re-reading, and the recorded button.

### From S24's build (22 Oct)

- **Fixed 30 Dec (the seed publishes the new version):** ~~**QA's Neon database keeps its old Demo pre-op HQ** (q_smokes Yes/No…): the seed never changes a published demo HQ. Before demoing S25's pre-fill on QA, reset QA's demo HQs (or publish a library-based new version by hand).~~
- **From S24's test report 1:** a "Same as…" candidate refused for two reasons (its ID already in this HQ, and another kind of answer) shows only the first; and the seeded Demo pre-op HQ asks "Is there any chance you could be pregnant?" of every patient, men included (no condition on sex; authors add one with Logic). Neither changed.
- **From S24's test report 2 (Rahul to judge; no change):**
  - ~~**"Same as…" is offered on a question that already has a key from the library or a published HQ,** and Use this replaces that key (the question stops being linked to its old one). Allowed in a draft, as any key change is; a warning ("This question is already linked to …") could be added if authors trip over it.~~ *Decided 25 Oct (Rahul): warn before Use this replaces the link. For S29 (decisions.md §2, "the open items after S28 answered").*
  - **A library question may have no text** (the API accepts an empty title; the row then shows its ID). Harmless; the editor's own questions always have text unless the author clears it.
  - **The local database's HJE Full HQ description names the incumbent** (local data only, not in the repo); Rahul may want to edit it.
  - The read-only editor still shows "Add content or drag and drop…" in an empty Group or Section (not S24).
- ~~"Same as…" drops the question's own disclosures and doesn't map conditions on its old option values (the logic-problem button flags them).~~ *Corrected 23 Oct (S24 verification 1, finding 1): that check didn't exist. Now conditions are mapped to the new option with the same text, the logic-problem check (and Publish) flags a condition testing an answer a choice question doesn't have, and the Same as… window says what will be lost before Use this. The question's own disclosures are still dropped, by design (said in the window).*
- **From S24's test report 3 (21 of 21 passed; cosmetic, not changed, recorded at the end of the run's test rounds):**
  - The Same as… row's **Use this** button is squeezed to a sliver when the "In …" list of HQ names is long (e.g. a key published in ~40 HQs). Fix: `wrap="nowrap"` on the button's side / `flexShrink: 0`, and cap the list ("In Demo pre-op HQ and 39 others").
  - The **Save to library** window reopens on "Saved." for the same question; it should start afresh each time, like the other windows (reset on opening, as `SameAsWindow` does).
  - A condition left testing a removed answer shows the raw value on the card ("Displays when … is o_glyj"); "(a removed answer)" would read better. The logic problem already flags it.
  - Not S24: the editor's page header says "Clinical Page" on a patient Question Set's page (`Canvas.tsx`, since 1 Oct); an expired staff session (12 hours) shows only as "Please sign in." inside the window that made the request.
- **From S24's test report 4 (21 of 21 passed; the last round, no code changed):**
  - **⌘Z after "Same as…" restores only the current Question Set:** another set's Question Set condition that the adoption renamed keeps the new key (e.g. `{ponv_history} = 'o_qunt'`), which is no longer in the HQ. Not silent: Publish refuses it ("…it tests something that isn't in an earlier Question Set (ponv_history)"), and the author fixes it by hand. A fix would make the editor's undo span the sets one adoption changed (one undo step across chapters), or rename them back on undo.
  - **Save to library reopens on "Saved." for the same question** even after selecting another question and coming back (report 3 saw it reset); a reload resets it. Already noted above (report 3); the fix is to reset on opening.
  - The "fresh if any copy is fresh" rule shows "Always ask fresh, like the original" on keys the automated tests' HQs mark fresh (e.g. `q_smokes`): as designed.
- **From S24's verification 1 (minor, not changed):** a library repeating group keeps its row questions' own conditions (they name siblings in the group, so they still work); `keySources` repeats `publishedQuestions`' newest-version walk; Same as… walks every published version of the trust on each search (fine at today's sizes, as S23's route).
- **From S24's verification 3 (23 Oct; minor, none silent, not changed):**
  - **The unknown-answer checks read expressions with regexes:** `unknownAnswers` (`logic.ts`) compares case-sensitively (a hand-written `{q} = 'Yes'` against `yes` works in SurveyJS but is refused at Publish) and doesn't judge a reversed `'v' = {q}` or a double-quoted value (only the Code tab writes those); `adoptionLosses` and `rewriteReferences` have their own regexes. Move all three onto SurveyJS's `ConditionsParser`, as the rest of `logic.ts` does.
  - **Saving a repeating group to the library checks only its own key** (`library.go` `saveToLibrary`): its row questions' keys aren't checked against the library or the trust's published questions, so the library can hold a row key twice. An HQ using it is still refused at Publish by S23's lock.
  - **A saved question keeps its option conditions, and a repeating group its rows' conditions** (only the top-level ones are dropped). Publish refuses one that names the source HQ's questions.
  - **`keys.Compatible` passes any choice question, but `adoptKey` copies options only from a `choices` array:** a published question with `choicesFromQuestion` would give its key without its options (refused at Publish; no such question today).
  - Small: a Yes/No question adopting two other options stays labelled "Yes / No"; the seed doesn't check a new platform key against the trusts' own library items (only matters if `library.json` gains a key); a punctuation-only Same as… search lists every candidate; `renameIn` repeats `doc.ts`'s rewrite loop.

### From S23's test report 1 (22 Oct; all passed)

- **A medication question's type isn't frozen yet** (S23 verification 3): a published medication key can switch Prescribed → Recreational and publish. **Carried into S24's brief as its first build item**, so it's fixed before S25 copies answers by key.
- **The editor's badges can go stale until the next content save** (S23 verification 3, from `/code-review`): changing a Question Set's audience, or adding or deleting a set, doesn't re-fetch `question-keys`; the editor also fetches it twice as it opens. The Publish window always re-fetches, so publishing isn't affected.
- **If the re-fetch after a 422 fails, the Publish window shows "ready" again** (S23 verification 3): the refusal is cleared and Publish is enabled; clicking gives the same 422. Go still refuses, so nothing wrong is published. Rare (the GET has to fail).
- **`keyPlace` walks the whole document for each card on every render** (S23 verification 3): fine at today's sizes; pass the place down through `ElementList` if a big set feels slow.
- ~~**The editor's pre-fill badge isn't reachable from the keyboard**~~ *Fixed after test report 3: it's a button; Escape closes its list.*
- ~~**`GET …/question-keys` can be large**~~ *Fixed after verification 1: the route no longer sends the published options; Go returns the key problems instead.* It still walks every published chapter of the trust on each call (once per save); add a key table if that gets slow (S23 answers, Q1).
- **A key-linked question whose options were changed in the draft still shows "Pre-fills from 1 other HQ · by link"**; only the Publish window warns. Publish blocks it, so nothing reaches a patient (5).
- **Not S23:** a question in a clinician Question Set still shows the grey PATIENT chip on its editor card (7).
~~- **The phone format's refusal shows its raw pattern** (test report 5, found 3): "…changed from any text to the pattern “^\+?[0-9 ()-]{7,20}$”". Go names only "email address"; naming the editor's other formats ("phone number"…) in Go would copy `fields.ts`'s TEXT_FORMATS, some of them country-specific (A-20). Cosmetic; Rahul to judge.~~ *Decided 24 Oct: name the formats in words. Built in S27 (`keys.textFormatNames`, kept equal to `fields.ts` by a test).*
~~- **Not S23 (test report 5, found 4):** the editor's Text Format list offers "NHS number" and "UK postcode" (`fields.ts` TEXT_FORMATS), country-specific options outside the config (A-20). They predate S23.~~ *Decided 24 Oct: stays hardcoded for now, a recorded A-20 exception.*
- **Not S23 (test report 3, found 6):** the delete dialog for any question says "… will be deleted, with its options and disclosures", even for Text or Number questions, which have no options.
- **A race older than S23 (verification 1, item 8):** a chapter save that has passed its draft check can commit between Publish's key checks and the publish itself, so a just-saved change could be published unchecked. Closing it needs the save to take the trust's lock too (or re-check the status under it).
- ~~**Hand checks for Rahul:** R-05 and R-02 at 390×844~~ *Both passed in test reports 3 and 4 (R-05 after the old "S02 test HQ" data was removed).*

### From S29's verification 1 (25 Oct; none blocking, details in [verify.md](sessions/S29-s28-followups/verify.md))

- ~~**On AWS a gateway's 5xx is JSON (`{"message": …}`), so it still shows "Something went wrong"** (`apps/web/src/lib/api.ts`): the plain network message is given only for a 5xx with no JSON body (the brief's wording; the dev proxy's empty 502 works). Use it for any 5xx whose body has no `error`.~~ *Rahul, 25 Oct: fix it. Fixed in S30 (tested 25 Oct).*
- ~~**The "answers were cleared" card hides every error, not only network ones** (`PatientHQ.tsx`): a Reload refused for another reason (e.g. cancelled meanwhile) shows no new message. Hide only `NETWORK_ERROR` there.~~ *Rahul, 25 Oct: fix it. Fixed in S30 (tested 25 Oct).*
- ~~**For Rahul: "Same as…" warns on almost every question in a later draft**, naming its own earlier published wording (`keys.LinkedTo` counts this questionnaire's own versions, as recorded in decisions.md). Limit it to library and other-HQ keys if that reads oddly.~~ *Settled 25 Oct (Rahul): keep it. The warning shows only inside the Same as… window, when an author deliberately relinks a question that already has a key, which is rare; and it's true, since Use this breaks the link to the earlier version that pre-fill relies on (decisions.md §2).*
- **A refused pre-fill press still gets the old shared label** ("Checked pre-filled answers…") for new rows; a neutral label would be clearer. A second press in another tab (204, nothing recorded) is logged as the button pressed.
- **`reportedBmi` builds a model for every shown set** (could skip sets with no BMI, height or weight), and decides "shown" with the clinician's view (a patient-only height would be skipped; no HQ does this).
- ~~**J8 is flaky on a long-lived database:** its mobile is one of 1,000 (`+447700900NNN`), so `captured(mobile)` can find another run's texts. Widen the range or filter by episode.~~ *Rahul, 25 Oct: fix it. Fixed in S30 (tested 25 Oct): J8 counts only texts carrying a link this episode's emails carry.*
- `EpisodeList.tsx` uses `openTaskCount` only as a truthiness check and renders `e.openTasks` directly (tidy-up).

### From S42's verification (27 Oct; [verify.md](sessions/S42-auto-triage/verify.md))

- **A held Ready for admission message can go twice** (only with the HQ's `messageAfterCheck` on): auto-triaged with the message held → a clinician sets On hold, then Ready for admission (that Set sends it) → Checked sends it again, as `triage_message_pending` is cleared only by a re-open. Fix: clear it on every status change by hand (`SetEpisodeStatus`), as builder's decision 6 intends. *Answered 27 Oct (Rahul): Fix → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
- **For Rahul: the Incomplete guard counts clinician sets' scores.** `evaluate()` answers only the patient's sets, so a Calculation in a clinician set needing a clinician-entered input (a measured neck size, a nurse's BMI) is always Incomplete at send and that HQ never auto-triages. Fails safe; no current HQ is affected. Options: keep it (recommended until C7's observations), or count only scores whose inputs are all patient questions. *Answered 27 Oct (Rahul): Keep it; warn the author → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
- `autoTriage` reads `messageAfterCheck` with its own struct and ignores a decode error (send at once); decode through `asarules.RuleSet` instead (tidy-up; `asarules.Check` already refuses a bad value on save).
- Tidy-ups: `automaticStatusMessage` nearly copies `statusMessage`; `triage.Decide`'s Blocked strings repeat its `guards` map; `in_worklist`'s `auto_triaged` branch re-reads `episodes` per row (pass `triaged_at`, `triage_checked_at` as arguments); `AutoTriageEpisode` updating 0 rows fails the whole send with a 500 (unreachable in the same transaction); a second import from `./StatusControl` in `EpisodePage.tsx`.

### From S42's build (27 Oct; [build notes](sessions/S42-auto-triage/build-notes.md))

- **For Rahul (S42 test report 2): the patient is told two different things on an auto-triaged send.** The thank-you page says "A member of the team will review them.", and seconds later the hospital's Ready for admission text says the assessment is complete and they're ready for their operation. Options: a thank-you page that says what happens next without promising a review (recommended: one neutral wording for every send, since the page can't know whether the rules will move it on before the send returns), or a page that reads the episode's status after the send. *Answered 27 Oct (Rahul): One neutral wording → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
- **The refused Checked's message says "Reload to see the latest"** although the card already shows "Checked by…" (S42 test report 2, cosmetic): it's the app's standard stale wording. A Checked-specific message ("Someone checked this while you had it open.") would read better. *Answered 27 Oct (Rahul): Fix → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*

- **The hazard log (OPS-04, C10) must cover auto-triage.** *Hazard:* an episode goes to Ready for admission (or Ready for POA, POA complete) when the patient sends the HQ, with nobody involved, and by default the patient's status message goes at once (S42 answers 2); a wrong rule, a wrong ASA guide grade or an answer the rules can't see would move an unfit patient on. *Mitigations:* the rules are written, tested (whole-HQ test cases, checked again by the server at publish, S41) and signed off with the HQ by the trust's clinicians; the guards that can't be switched off (the server's check ran, no red or amber flag, no score Incomplete, no rule asking for the anaesthetist's ASA first); every auto-triaged episode is on the **Auto-triaged** worklist until a clinician clicks **Checked**; the HQ can hold the message until Checked; a super clinician can re-open the review (EPI-07); and if the evaluate service fails, nothing moves (Ready for review, "The automatic checks didn't run"). **Before go-live (C10) the trust's clinical safety officer signs off the default (send at once)** (DCB0160; NHS England expects supervised triage).
- **Fixed 30 Dec for the Demo pre-op and follow-up HQs:** ~~**The seeded demo HQs auto-triage every patient** (they give no ASA grade and have no flags, and the default rules count no grade as ASA I). Expected with the defaults; J5's started-fresh journey re-opens its episode before Cara validates it (`Api.review_by_hand`). On QA, `make deploy-qa` seeds the same rules (S40's note above).~~
- **A non-required question feeding a guarded score stops auto-triage when skipped** (the score is Incomplete). As agreed ("no score is Incomplete"); authors who want such patients auto-triaged make the question required.
- **The status message's default wording** ("…your pre-operative assessment is complete and you are ready for your operation") was written in S21 for a clinician's decision. It doesn't say "fit for surgery", so it was kept; a trust can change it per hospital. Rahul may want softer default words for auto-triage ("Your answers mean you don't need a pre-op appointment…", the research's example) before go-live.

### From S46's test reports (29–30 Oct; minor, not fixed in S46)

- ~~**Print:** in the POA Summary's print layout the Hospital BMI value wraps ("25.5 (measured 29/10/2026, / 17:19)") and sits slightly left of its column.~~ *Closed 20 Nov (S55): the web page is no longer printed; Print opens the default document, whose PDF puts each value in its own column beside its label.*
- **An earlier-timed reading** sorts below the newer ones (newest measured first), often off screen, with no other sign it was saved. A short "Saved" note, or briefly highlighting it, would help.
- **The Tasks card's Complete button is cut off** ("Comple") at 390 px wide (S21's card).
- **Two "Opened an episode's clinical records" audit rows per page load** (the action was renamed in S73) in dev: React's development double effects (and the POA Summary's own load). Check the count on QA.
- **From test reports 3 and 4 (cosmetic):** at 390 px a reading's text gets about 107 px beside its two buttons, so a correction's line takes five or six short lines, and a 395-character note is about 650 px tall.
- **From S46's verification 2 (31 Oct; [verify.md](sessions/S46-observations/verify.md)):** reasons are limited in bytes, not characters (`statuses.go`), so about 340 characters of a three-byte script is refused as "too long (1,000 characters at most)". It matters once a country uses a non-Latin script (A-20).
- **From test report 5 (31 Oct; cosmetic):** a red refusal stays while a new value is typed (the yellow box closes, so the two differ); the Settings page's message pushes Save down the page, so a second click on the same spot misses it.
- **From test report 6 (31 Oct; cosmetic):** a corrected long note shows twice, once after "Corrected to" on the old row and again on the new one (about 2,000 characters each for a long ECG note); the Add a reading note box grows with its text, so after a long paste Save reading sits at the bottom of a tall form.
- **From S46's verification 3 (2 Nov; [verify.md](sessions/S46-observations/verify.md); small, none blocking):**
  - `auditStatus` turns any 5xx into Cancelled (499) once the caller has gone, so a real failure just before a browser leaves shows grey. If that's ever confusing, record 499 only when the error is `context.Canceled`.
  - `useObservations` doesn't guard against loads finishing out of order: two quick saves could leave the older list showing until the next change (more likely on a cold Lambda).
  - A Measured at time in the spring-forward gap (01:30 on the day the clocks go forward) is stored an hour later; a reading can only be corrected, not edited.
  - Tidying: `features/settings/obsRanges.ts` imports `parseNumber` from `features/episodes/observations`; it belongs in `src/lib`.
- **The audit log's old rows still say Refused (500)** for callers who left before 31 Oct: the log is append-only, so about 90 local rows stay as they are. New ones say Cancelled.
- **From test report 4 (31 Oct):**
  - **A reading can be dated the day before the date of birth** (by design: the limit is the earliest that date starts in any zone, 14 hours ahead of UTC), though the message says "can't be before".
  - **Save reading moves up** when the Measured at hint goes (cosmetic).
- **From test report 2 (cosmetic):** the "Respiratory rate (breaths/min)" label wraps at desktop width and pushes its row down; the reading kind dropdown can't be typed into to jump to an item (11 kinds; Mantine's `searchable`). One `Listed episodes … REFUSED (500)` audit row for Cara at 17:53 on 29 Oct, during an e2e run before the retest, not from S46's routes: worth a look if it comes back.

### From S45's verification (29 Oct; minor, none blocking; [verify.md](sessions/S45-evaluate-lambda/verify.md))

- **Before a real customer, reserve concurrency for the evaluate Lambda too.** Each send uses two concurrent executions (the API and the function). QA's account allows 1000, but a new production account can start at 10 (infra/README, "Reserved concurrency"); there a burst would throttle the evaluate calls and send HQs to Ready for review unchecked. Add it to the existing "raise the limit, then reserve some for patient-api" step.
- **Lambda's 6 MB request limit** gives the same never-fixed-by-retry 503 as the 10 MB edge below: a version over 6 MB couldn't be published. The largest HQ today is about 36 KB; watch for it if C8 ever inlines files.
- **Small tidy-ups:** the function's 20 s timeout outlives Go's 5 s wait on a send or a review; `scoreAsShown`'s cache empties itself entirely at 500 entries (evict the oldest instead); `EVALUATE_FUNCTION` refuses `name:alias`; `make build-lambdas` doesn't empty `dist/evaluate/` before bundling.

### From S41's build (26 Oct; [build notes](sessions/S41-evaluate-service/build-notes.md))

- ~~**S45 must set `EVALUATE_URL` on AWS before the push:**~~ it's required with CONFIG_STRICT, and QA's Lambdas (staff, patient and jobs) would refuse to start without it. Also copy the `EVALUATE_FAILED` marker into the alarm, as `DELIVERY_FAILED`'s is. *Built in [S45](sessions/S45-evaluate-lambda/build-notes.md) (28 Oct; deployed to QA by hand 29 Oct): infra sets `EVALUATE_FUNCTION` (the evaluate Lambda) on the three Go functions instead, and the `poised-<env>-evaluate-failures` alarm counts `EVALUATE_FAILED`.*
- **The stored result's titles use an empty patient name** (the service isn't sent the name): a question titled with `{patientName}` is stored as "How are you, ?". Nothing reads titles from it yet.
- **A chapter or rules save racing Publish** can still slip in between the server's check and the publish (as it could for the key checks before S41). The rules are read by `loadQuestionnaire` before the transaction (`questionnaires.go:249`, `row.Rules`), and the check can take up to 20 s, so a second tab's rules save in that window is published unchecked. Re-reading the version row `FOR UPDATE` (and its chapters) inside the transaction would close it (S41 verification 1). *Answered 27 Oct (Rahul): Fix → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
- **The evaluate calls run inside transactions holding locks:** publish holds the trust's `LockOrgQuestionnaires` advisory lock while the checks run (up to 20 s), so other creates and publishes in the trust wait; a send holds the form's and episode's rows for up to 5 s. Fine locally; reconsider for Lambda and Neon's small pool in S45 (check before the lock, or evaluate after the send commits) (S41 verification 1). *Measured on QA in [S45](sessions/S45-evaluate-lambda/build-notes.md) (29 Oct): a cold start loads in about 230 ms, a send's call takes 150–350 ms, Publish's 1–12 ms, Complete review's under 1 ms, all well under the 1 s that would need Rahul (S44a answer 12), so the calls stay inside the locks.*
- **Size and address edges (tidy-up, S41 verification 1):** the service refuses a body over 10 MB (`apps/evaluate/src/handler.ts:13`) and Go turns that 413 into the 503 "Try again in a minute", which a retry never fixes; `EVALUATE_URL`'s check accepts a query, fragment or user info (`config.go:370`), and the service takes only its port (`portOf`), so an `https://` or other-host value makes the two sides disagree silently. `evaluate.Problem` copies `keys.Problem`, and `cmpDuration` is `cmp.Or`.
- **The 5 s timeout holds the send's transaction** (the form's row) while the service works; fine locally, worth watching on Lambda cold starts (S45). *Measured on QA in [S45](sessions/S45-evaluate-lambda/build-notes.md) (29 Oct): a cold start loads in about 230 ms, a send's call takes 150–350 ms, Publish's 1–12 ms, Complete review's under 1 ms, all well under the 1 s that would need Rahul (S44a answer 12), so the calls stay inside the locks.*

### From S40's build (26 Oct; none blocking; [build notes](sessions/S40-asa-rules/build-notes.md))

- ~~**Go's publish doesn't check the rules or their whole-HQ test cases** (the browser's `publishProblems` does): the API alone can publish a version whose rule test case fails. **S41** makes the server check through the evaluate service; it must pass the version's rules (and each set's audience) to `publishProblems(sets, rules)`.~~ *Done in S41: publish asks the evaluate service (`checkPublish`, each set's audience and the stored rules); 422 with the problems, 503 when it can't be reached.*
- **A rule naming a procedure offered only at another hospital** of the trust shows the procedure's id, not its name, on the Rules page of a hospital that doesn't offer it (the page reads this hospital's offered list).
- **A whole-HQ test case keeps its answers by question key**: renaming a key with "Same as…" after saving it leaves that answer unused, so the case may fail; re-save it.
- **From S40's verification 1 (not blocking):**
  - ~~**The Publish window checks the rules loaded when the editor opened** (`ruleSetOf(q.rules)`), and Publish sends no rules revision: with a second tab changing the rules, Publish can be enabled over rules that changed since. As for chapters today; S41/S44's server check closes it.~~ *S41: the server's check reads the rules and chapters as stored when Publish is pressed (a save during the check itself can still slip in; see S41's notes above).*
  - **The Preview reads the rules of the HQ's latest version** (`GET …/questionnaires/{qid}`), not those of the previewed chapter's version; it matters only when an older version's chapter is previewed by its URL.
  - `HqTestPage.tsx` filters with `audience === "patient"`, not `isPatientSet` (the same today: every chapter from the API has an audience).
  - `publishProblems(sets, rules)` runs every whole-HQ case (building SurveyJS models) on each render of the Publish window, unmemoised; the Preview's `setFiredRules` and the test page rebuild models on every answer. Fine at today's sizes.
  - The held wording ("no auto-triage: no ASA grade") is written in `HqTestPage.tsx` and `PreviewPage.tsx` as well as in `firedLine`.
- **From S40's verification 2 (not blocking):**
  - **Test the whole HQ rebuilds the survey after every rules save and every keystroke in the sample patient's name or age** (`HqTestPage.tsx`: `sets` is memoised on the whole `hq`, and the model on `sample`). Answers are kept, but a multi-page set goes back to its first page. Memoise on `hq.sets`, and debounce the sample patient or keep it out of the rebuild.
  - **The Preview's Rules that fire, in the clinician view, counts the author's answers to clinician-only questions** (`PreviewPage.tsx` passes `model.data` to `setFiredRules`). On send the patient never answers those, so the Preview can show a rule the patient's own answers wouldn't fire. Filter to the patient's answers first.
  - **The seed gives the rules to demo versions that are already published** (`cmd/seed/main.go`, `ON CONFLICT DO UPDATE SET rules = coalesce(…)`; the builder's decision 10, made-up data). On QA (`make deploy-qa` seeds Neon), S41/S42 will then auto-triage sends on those published versions. That's fine for made-up data, but keep it in mind before any trust's data is seeded.
  - `HqTestPage.tsx` works out the opened case's pass or fail itself, rather than calling `runHqTestCase`. It's the same today, but the two could drift.
- **From S40's test report 4 (minor UX, none blocking):**
  - **Add rule while an Edit form is open drops the unsaved edit without asking** (one form shows at a time). Hide or disable Add rule while a form is open, or ask first.
  - Enter in the rule form's Name box doesn't save (it does in the test case name box).
  - Cancel stays enabled while Save rule is saving (harmless: the save still lands).
- **From S40's test report 3 (cosmetic, authors only):** Test the whole HQ (and probably the Preview) shows SurveyJS's own "The survey doesn't contain any visible elements." for a Question Set with no questions. Set our own words (`emptySurveyText`) if it matters.
- **From S40's test report 2 (E-8, cosmetic):** New episode's Health questionnaire box is a plain select (no typing to filter); on a long-lived local database with many "E2E …" HQs it means scrolling. Make it `searchable` if real trusts have many HQs.
- **From S40's test report 1 (E-6, probably not S40's):** in the editor, a Select One question added to a **Clinician** Question Set shows a **PATIENT** badge on its card. Look at what the badge means there.
- **The local audit CSV is too big for `test_audit.py`** (about 435 MB for Trust A: each "Listed episodes" row names every episode listed, and the local database holds thousands of e2e episodes): `test_another_trusts_admin_sees_nothing_of_trust_a` fails reading it ("Cannot create a string longer than 0x1fffffe8"). Not caused by S40; resetting the local database (decisions.md §4) clears it. *S40 verification 1:* `test_a_list_row_names_ten_patients_and_counts_them_all` fails the same way (the "N patients" tooltip on a row listing thousands of e2e episodes doesn't appear within 15 s). Consider capping what a "Listed episodes" row names, or the e2e test reading the CSV as a stream. *Answered 27 Oct (Rahul): Reset the local database; the test reads the CSV as a stream; no cap on the audit rows → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*

### From S39's build (26 Oct; for Rahul, none blocking; [build notes](sessions/S39-suggested-asa/build-notes.md))

- **Before go-live (C10): a clinician checks the ASA guide** (`apps/api/internal/asaguide/guide.json`): every example's words and grade against the ASA statement, which codes each covers, and adds the missing ones (only codes in today's seeded list are covered). Codes whose only example is a children's one are left out on purpose.
- **A trust's own ASA examples** (research §5.2: they raised agreement from 74% to 91%) need a screen and a table; later.
- **A score band's disclosure has no codes, so the ASA guide offers nothing there** (e.g. BMI 40 or more → III): the author types the grade by hand. The research suggested BMI bands with ASA in the starter library; the library has no BMI Calculation yet.
- **A reason no code on the disclosure offers any more is kept** (S39 test report 2, exploring): only a disclosure saved before report 1's F1 fix can be in this state (e.g. "Smoker · ASA III (COPD)" on the tester's draft "MT S39 1750 ASA"). Left as is: dropping a reason silently when a disclosure is opened could also drop one a later guide change no longer lists. The author sees the reason line in the editor and can change it.
- **From S39's test report 3 (exploring; for Rahul):**
  - **A saved "No ASA grade" isn't remembered:** reopening such a disclosure shows the guide box with nothing selected, and adding another code with several examples asks again. Nothing wrong is saved. Storing the author's "no grade" (e.g. `asa: null` with a marker) would remember it; not done, as an older disclosure without a grade looks the same. *Answered 27 Oct (Rahul): Remember it → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
  - **"(emergency)" marks only a reason below the top grade:** when the E disclosure is itself at the top grade ("Suggested ASA IIE: Smoker… – Current smoker"), its line doesn't say which one made it E. Mark every E reason if clinicians find it unclear.
- **From S39's verification 1 (not blocking):**
  - **`chapterConditionProblems` treats a missing `audience` as a patient set** (fails closed). Every caller passes it today; ~~**S41's evaluate service must pass each set's audience to `publishProblems`**~~ *it does (S41; the publish fixture has a clinician set testing the suggested ASA)*, or a valid clinician set testing the suggested ASA is refused.
  - **The preview and test cases can't work out the suggested ASA from answers given by hand**, so an earlier clinician set's `{suggestedAsa}` condition is decided as "no grade" (0) there (as an episode with no grade). An earlier set shown only from ASA III is counted hidden in the preview's earlier answers. Narrow: it needs a cross-set score fed by an ASA-conditioned clinician set.
  - **Removing a code in the half second before its ASA guide examples arrive** (a disclosure opened for editing looks them up, one code search per code) keeps a grade that came from it. The reason line still shows it, and the author can change it.
  - **An HQ with a `{suggestedAsa}` condition takes `hqSets`' slow path**, so each set's survey is built (and `hqSuggestedAsa` builds them again). Fine for HQs of today's size; have `hqSets` return the outputs if it gets slow.
  - `SuggestedAsaLine` (the episode page) repeats `suggestedAsaText`'s wording.
- **From S39's verification 2 (not blocking; for Rahul):**
  - **A saved test case can change its expected line:** E now comes from any disclosure counted, so an HQ whose answers give ASA IV plus an ASA II emergency now gives "Suggested ASA IVE" where before S39 it gave "IV"; a draft's test case expecting "IV" fails and blocks Publish until re-saved. No published HQ changes (its test cases aren't re-run). Clinically right (E is the case, not one condition), but say if test cases should be re-baselined instead. *Answered 27 Oct (Rahul): Update the local drafts by script (S44a); for production, a regression check and pinning (C10).* *S44a: after the local database's reset no draft has a test case, so no script was needed.*
  - **"From the code library" leaves a code with several ASA examples ungraded** (e.g. E11.9): the window tells the author to choose it in the option's disclosure, but nothing makes them, and reopening the disclosure doesn't require a choice. Consider a publish warning for a disclosure whose codes offer examples but which has no grade (and no stored "No ASA grade"). *Answered 27 Oct (Rahul): Publish warns → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
  - **The episode page's suggested ASA line shows for any status but HQ not complete**, so an episode cancelled before the patient sent shows a suggestion from unsent answers. Gate on `patientSubmittedAt` if that matters. *Answered 27 Oct (Rahul): Only after sending → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
- **The suggested ASA isn't on the Validate page itself** (it's on the episode page and the POA Summary), so a clinician correcting an answer sees the change only after going back. *Answered 27 Oct (Rahul): Show it there → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*

### From S38's build, test reports 1–5 and verifications 1–2 (26 Oct; for Rahul, none blocking; [build notes](sessions/S38-scores-across-sets/build-notes.md))

- **For Rahul: a score input a condition hides counts as missing**, so the score is **Incomplete** (the builder's safest reading of "never low risk"). An author who puts a conditional question in a score (e.g. "How many pillows?" only if breathless) gets Incomplete for every patient it's hidden from. Alternative: a question hidden on purpose adds 0. Same for a hidden Question Set. *Answered 27 Oct (Rahul): A hidden input adds 0 → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
- **STOP-Bang's wording** is ours, close to the published updated form; a clinician checks it against the licensed form when the UHN licence is in place (C10).
- **Authors can't give their own bands an "also when" condition** yet (only STOP-Bang has one); the research suggested it. *Answered 27 Oct (Rahul): Add it → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
- **A chapter test case can't expect a score or band** (its lines are disclosures, codes, flags and the ASA); S40's whole-HQ test cases may want it.
- **J7 is flaky on a long-lived database**, as J8 was: its text count (`captured(mobile)`) finds earlier runs' texts to the same made-up mobile (one of 1,000). Filter by this episode's link, as S30 did for J8.
- **The Preview's earlier-answers box accepts a negative BMI** (test report 3; Preview only, harmless). It could refuse it.
- **The Preview counts a question hidden inside an earlier set that is shown, and doesn't work out an earlier set's Calculations** from the answers given (it doesn't build each earlier set's survey): a later set's `band('<earlier calc>')` is empty unless the author types the Calculation's value. The real flow and Validate do both.
- **`hqPatient` works out the age on the day of sending in the browser's time zone**, not the trust's (as every age was before S38): near midnight on a birthday a clinician elsewhere could see a different age. *Answered 27 Oct (Rahul): The hospital's time zone → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
- **A score's card counts a deleted question as "in earlier Question Sets"** (the card has no earlier sets to look in); Publish names it.
- **`settings.expressionQuestionTrackDependencies = false` is global:** every Calculation re-runs on every change. Fine at today's sizes; revisit if a large HQ feels slow.
- **Test report 4, not reproduced:** once, after a (synthetic) drag attempt on a STOP-Bang question, clicks on other cards didn't change the selection until a reload. Watch for it.
- **For Rahul (test report 5): a clinician's correction can bring back a Question Set that was hidden when the patient sent their answers, showing the patient's old, unsent answers to it.** E.g. Snoring Yes → follow-up answered Yes → Snoring changed to No (the follow-up goes) → Send; then the clinician corrects Snoring to Yes on Validate: the follow-up set is listed again (Not started), and its Validate shows the old "Yes" as the patient's answer, though that set wasn't part of what the patient sent. It follows "the clinician's correction counts" (T-12). Options: (a) keep it; (b) show such a set's old answers as not sent (or clear them); (c) on Send, have Go drop answers of sets hidden at that moment. No code change until Rahul decides. *Answered 27 Oct (Rahul): A send keeps only what the form showed, so it starts empty → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
- **For Rahul: a condition on a clinician-only score can't work in the patient's form** (Go strips clinician-only content before it reaches the patient, so the score isn't there): e.g. "show the sleep follow-up set when Sleep risk is High" shows it only if the score is visible to patients. It was so before S38 for a band in the same set. S41's evaluate service could decide it on the server. *Answered 27 Oct (Rahul): Publish refuses it → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
- **`hqSets` builds a survey for every shown set** (Validate needs only the earlier ones; the POA Summary builds each set again). Fine at today's sizes.
- **The delete warning puts a score under "Their conditions will no longer work"**: for a score it's the total that breaks (cosmetic).
- **Copying a page holding STOP-Bang** gives a renamed copy that Publish refuses as changed; the editor could leave it out of the copy.
- **Verification 3 (minor, none blocking):**
  - **Validate's "Patient answered: …" under a patient-visible cross-set score shows the stale saved value.** E.g. Snoring No, Tiredness saved (its score 0), Snoring changed to Yes, sent: Validate Tiredness shows the score **1** (right) with "Patient answered: 0", though the patient's own answers give 1 (`features/episodes/corrections.ts` compares with the saved value). Compare a Calculation with the value the patient's answers give (a patient-side `earlierContexts`), or show no "Patient answered" under a Calculation.
  - **A Question Set condition on a clinician-only cross-set score** (the open question above): the patient's form never shows the set, but the clinician's episode page and Validate work the score out and list the set as Not started (probe, `shownSets` with `viewer` patient vs clinician). Publish could warn when a patient set's condition tests a clinician-only element.
  - **The score picker lists scored questions inside a repeating group** (`scoredQuestions`, as the picker did before S38). `score()` can't find them, so a score using one is Incomplete for every patient (before S38 it silently added 0). Leave them out, as `pointsSubjects` does. *Answered 27 Oct (Rahul): Fix → S44a.* *Built in [S44a](sessions/S44a-c6-followups/build-notes.md) (27 Oct).*
  - **Deleting a page or a whole Question Set** lists only dependents in the same set, not a later set's score that uses its questions (deleting one element does; Publish catches it).
  - ~~**A patient whose sex is "Other"**~~ gets no "male" point in STOP-Bang and a definite band (build notes, decision 4); only "Not known" makes it Incomplete. Rahul may want "Other" Incomplete too. *Answered 28 Oct (Rahul): Incomplete for "Other" → [S44c](sessions/S44c-c6-last-answers/brief.md).* *Built in [S44c](sessions/S44c-c6-last-answers/build-notes.md) (28 Oct).*
  - **Age:** staff views use the age on the day the answers were sent (`hqPatient`), the patient's form today's; after a re-open past a birthday, the two could differ.
  - **Speed:** the episode page's `shownSets` (`EpisodePage.tsx:260`) isn't memoised, so for an HQ with a cross-set score it builds every set's survey on each render; `PatientHQ`'s cache key stringifies every set's saved answers on each render.

### From S37's test report 1 (26 Oct; all passed, 17 of 17; minor, no code change; [test-report-1.md](sessions/S37-summary-no-conditions/test-report-1.md))

- **The Logic tab's Code view saves one field at a time:** emptying "Required if", switching to "Enable if" without Save logic, then saving keeps the Required if. Older behaviour, but a summary with two conditions (only from the API) needs two saves, and its warning doesn't say so. Keep the unsaved text per field, or warn on switching.
- **"Display: Always" can't remove a summary's required-if or enable-if** (only from the API): the Builder shows only Display. The warning says "Display: Always, or the Code tab"; it could name the Code tab alone in that case.
- **Two summaries with the same title and a condition give one problem line** (identical messages are de-duplicated); fixing one still lists the other, so nothing is missed.
- **A summary's delete window** says "“Clinical summary” will be deleted, with its options and disclosures" for an untitled one (not its "Heart summary" name), and summaries have neither options nor disclosures.
- **A patient Question Set's page heading reads "Clinical Page"** in the editor (older wording, noted only).

### From S37's verification 1 (26 Oct; Verified; minor, none blocking; [verify.md](sessions/S37-summary-no-conditions/verify.md))

- **Go's publish doesn't check summaries** (any of the summary rules: two in one place, one in a repeating group, one with a condition), so the API alone can publish one the editor refuses. Same as logic problems and test cases (plan 2.1). If the API is ever used to publish without the editor, move the structural summary checks into Go (it may walk the JSON).
- **The HQ importer can put a condition on a summary** (`hqimport/convert.go`: the incumbent's renderIf/visibleIf is copied onto every element, a `ClinicalPageSummary` too). The imported draft then shows the publish problem until the author removes it. The importer could drop it with a warning.
- **On a summary that already has a condition, the Logic Builder can also add one** (e.g. Display: Conditionally on one with only a required-if). Only for drafts made outside the editor; Publish still refuses it. A removal-only view would be tighter.

### From S36's verification 1 (26 Oct; Verified; minor, none blocking; [verify.md](sessions/S36-patient-information-time/verify.md))

- ~~**Question for Rahul: what "copied onto the episode" means (S36 answers 2).** The episode gets a copy of the procedure's **list** (which items), so changing the procedure's list later leaves booked patients alone. But each copied row still points at the library item, so **editing** an item (its title or link) reaches booked patients, and **retiring** one hides it from every patient (the brief's "Retired items stop showing", manual-test focus 4). The alternative is freezing each item's title and link onto the episode, so a retired or edited item stays as it was for booked patients. Keep as built (recommended: a fixed link or a withdrawn leaflet should reach everyone), or freeze?~~ *Settled 26 Oct (Rahul): as built. The list is fixed at booking; each item shows its latest version, and a retired item disappears.*
- **The estimate counts questions inside a hidden Group or page** (`visible: false`): `packages/clinical/src/estimate.ts` skips the element itself but walks its children, and checks only `clinicianOnly` on pages. Rare (conditions use `visibleIf`, which counts on purpose); skip hidden containers' children when next there.
- **`telHref` keeps a trunk 0 after a country code** (`apps/web/src/features/information/info.ts`): "+44 (0)20 7946 0000" links to `tel:+4402079460000`. Drop a "(0)" before taking the digits.
- **The Procedures table's Information summary counts retired items** ("1 video, 1 leaflet" when the leaflet is retired), which patients don't see (`ProceduresPage.tsx`). Count active ones, or add "(1 retired)".
- **Adding or removing an episode's Information reads its status before writing, without a lock** (`information.go`): a cancel committed in between lets one change through. Low impact.
- **Changing an episode's procedure swaps its copied Information without a General notes line** saying so (`episodes.go`, `swapProcedureInfo`).
- Cleanups: one shared picker for the procedure and episode forms (`EpisodeInformation.tsx`, `ProceduresPage.tsx`); `estimateText(estimatedMinutes(...))` computed once per render (`Canvas.tsx`, `PatientHQ.tsx`).

### From S36's test report 1 (26 Oct; all passed, 28 of 28; cosmetic, no code change)

- ~~**A Question Set with nothing to answer** (empty, or only an Information block) still says "About 1 minute", in the editor and on the patient's tile: the "at least 1 minute" rule (S36 answers 3). For Rahul: hide the estimate when a set has no questions and no video, or keep it.~~ *Settled 26 Oct (Rahul): keep "About 1 minute", as built.*
- **A cancelled or closed card on the patient's home** says "Please contact them if you have any questions", but the hospital's phone and email are only under Information, which those cards don't offer. Consider showing the hospital's contact details on those cards.
- **The episode's Information card on a cancelled or archived episode** loses its Remove buttons and picker without saying why (the Tasks card says "This episode is cancelled, so its tasks can't be changed"), and still says "changes here are for this patient only".
- *Fixed after the report (wording only):* the Content library's intro said a retired item's users "keep their copy"; it now says questionnaires keep their own copy of a video, but the item disappears from every patient's Information.

### From S35's verification 2 (25 Oct; Verified; minor, none blocking; [verify.md](sessions/S35-information-element/verify.md))

- **Editing an old statement reads its lines as marks.** An old statement opens as its plain lines; once edited, a line such as `# of tablets`, `1. Stop aspirin` or `*note*` becomes a heading, a numbered list or italic. The live preview shows it before the author leaves the box, and the editor and the import only ever wrote escaped plain text, so links or bold can't be lost; only hand-made HTML would lose them. A fix: escape a leading `#`, `-`, `1.` and stars when an old statement is first turned into text.
- **A class of plain words is kept on any allowed tag** (`sanitizeHtml`), so HTML written through the content API could borrow the app's own classes (e.g. `sd-btn` to look like a button). Nothing runs, and only staff who can change questionnaires can write it. Allowing only the classes the app writes (`sj-…`) would close it.
- **The safe drawing of `html` elements is registered by importing `InformationQuestion.tsx`** on each page that shows a survey (PatientHQ, ValidateSet, PreviewPage). A new page that shows a survey must import it too, or SurveyJS draws the raw HTML again (and Information blocks show nothing). Registering it once at app start would remove that trap.
- **A picture inside a link** (`[words ![p](https://…)](https://…)`) isn't understood: it shows as a broken link. The hint doesn't offer it; worth supporting if authors ask.
- **Small:** `[words]()` lists an empty address in the orange note; a named character without its `;` (`&amp chips`, in hand-made HTML only) shows literally; `elementLabel` formats a whole block to take its first 60 characters.

### From S35's test report 3 (25 Oct; all passed, 7 of 7; after verification 1's fixes; no code change)

- **A `{placeholder}` in a picture's description or a link's address shows as written** (e.g. `alt="{q_note}"`, `https://example.org/{q_note}`). By design since verification 1 (F1): values are filled only between tags, never into an address or attribute. An author is unlikely to want it; if one does, fill an `alt` with the value escaped (never an address).
- **Validate's orange "Patient answered: …" note** under a changed long text answer doesn't wrap: with a long answer it runs about 200px past the question card's right edge (not off the page). Probably since S04's corrections note; a `overflow-wrap: anywhere` on it would do.
- **A blank line between numbered steps** gives a bigger gap in the Settings Preview (about 80px) than on the card (about 60px): Mantine's and the card's paragraph spacing differ. Both read fine.

### From S35's test report 2 (25 Oct; all passed, 10 of 10; cosmetic, no code change)

- **Hand-made HTML on the editor card:** a block with loose words between two paragraphs (e.g. `<p>a</p>b<p>c</p>`, which nobody can type and the incumbent import doesn't write) shows those words closer to the next line than to the one before. It's the browser's spacing for text outside a paragraph; the Settings Preview spaces them evenly, and once the block is edited it's saved as three paragraphs.

### From S35's test report 1 (25 Oct; exploring notes, not S35, no code change)

- ~~**The patient's set list at 390px** cuts the status badge to "COMPL…" and the Review button to "Revie" (also seen after S34; Mantine's Badge hides overflow, see the S33 gotcha).~~ *Fixed in S36: the tile's row wraps and the badge and button never shrink (`WholeBadge`); J10 checks it at phone size.*
- **A reload inside a set** takes the patient back to the sections list (the URL doesn't name the set).
- **Not confirmed:** opening Preview while the header says "Saving…" may show the chapter without the last edit; reopening it shows it.
- **A question:** the editor's page header says "Clinical Page" above a page of a patient Question Set.

### From S35's build (25 Oct; for Rahul, none blocking)

- **Patients can't choose a language yet.** Every text can be translated (LNG-01), and the editor's Preview shows each language, but the patient's form always shows English: nothing sets the survey's language for a patient. S35 tests Information translations in the Preview, as S34 did for videos. A patient language choice (e.g. from the hospital's setting or a picker) needs a plan step.
- **A picture's site sees the patient's IP address** when the picture loads (it's fetched from that site; the page sends no referrer, so not which page). Uploading pictures to our own storage comes with C8.
- **An Information block's text is checked only when shown**, not when saved: Go stores whatever JSON the editor sends (as for every element), and every survey cleans it before display (`sanitizeHtml`).

### From S34's test report 1 (25 Oct; all passed, 24 of 24; none blocking, no code change)

- ~~**The patient's set list is cut short at 390px (before S34):** on the patient's questionnaire page, a set's status badge reads "PLEASE CHE…" / "IN PROGR…" and the **Continue** button "Continu" when the set's name wraps to two lines ("Question Set 1"). Mantine's Badge hides overflow (the S33 gotcha); use a badge that doesn't shrink, or let the row wrap (`PatientHQ.tsx`).~~ *Fixed in S36 (above).*
- **A required "I have watched this video" tick has no marker of its own:** the red asterisk is on the video's title, and an optional tick shows no "(optional)" to the patient (the editor's card does). Consider a "(required)" or asterisk beside the tick.
- **A link's start time is dropped:** `…watch?v=<id>&t=42s` is accepted, but the player starts at 0:00, because its address is built from the video ID only (by design: nothing from the link but a checked ID reaches the iframe). If authors want start times, add a checked `start=<seconds>`.
- ~~**YouTube Shorts links (`youtube.com/shorts/<id>`) are refused** (not in the agreed link list, S33). For Rahul: allow them (same 11-character ID) or not.~~ *Settled 26 Oct (Rahul): keep refusing Shorts links.*
- **Small wording (before S34):** deleting a Clinical Summary titled "Group summary" asks "“Clinical summary” will be deleted" (the delete dialog uses the element's stored title, and an untitled summary has none); a patient Question Set's page header in the editor says "Clinical Page".
- **Hand checks for Rahul (S34):** full screen on a real phone (iPhone Safari and Android); a Vimeo video really playing (YouTube was played in testing; Vimeo's player loaded but wasn't played); a real video playing on QA, whose pages send `Referrer-Policy: no-referrer`.

### From S34's verification 1 (25 Oct; none blocking; [verify.md](sessions/S34-video-element/verify.md))

- **A stale Length error** (`VideoSettings.tsx`): on a video with no length, typing "abc", tabbing out, then clearing the field leaves "Type the length as minutes and seconds…" under the empty field (should be "Add the video's length."). Fix: `setLengthDraft(null)` before `patch({ videoLength: undefined })`.
- **The library picker shows the last search for 250 ms when reopened**, and each opening sends the unfiltered search twice (tags and list). Reset `debounced` with the search, and take the tags from the list's first answer.
- **Go's 409 for an unticked required video always says the default “I have watched this video”** (`uncheckedTicks`), not the tick's own (translated) words. The browser stops the patient first, so only an API call sees it.
- **`chapter.RequiredTicks` treats only expressions as conditions:** a fixed `visible: false` or `readOnly: true` on a video or its container (not written by the editor today; possible in imported or hand-edited JSON) would make Go refuse every send. Treat both as conditions.
- **The tick check reads answers without a row lock**, so a save from a second device between the check and the submit could freeze an unticked required tick (the browser checks too; very unlikely).
- **Tidy-ups:** `ElementCard.tsx` repeats "I have watched this video" (use `DEFAULT_TICK_TEXT`); `content.ts` re-exports `formatLength`/`parseLength` (import from `@poised/clinical`).

### From S33's test reports (25 Oct; test report 3 all passed; none blocking)

- **At tablet width (768px) the content library's Retire / Bring back column is reached by scrolling the table sideways** (the items table is 820px in a 736px box; Edit shows without scrolling). Nothing is clipped. If every button should show at tablet width, narrow the table (e.g. the link under the title only, or actions in one column).
- **The PLATFORM ADMIN badge shows in the console's top bar on its refusal page** for someone who isn't a platform admin (S10 behaviour, seen again in S33).
- **A platform admin on a hospital URL gets "You don't have access to this hospital" with no top bar or Sign out** (S08 behaviour).
- ~~**S34 must run `apps/api/internal/content/testdata/video_links.json` in its TypeScript video check**~~ *Done in S34 (`packages/clinical/src/video.test.ts`).*
- **From S33's test report 4 (Minor, usability): a failed Retire or Bring back low on a long list shows its red message at the top of the page, off-screen** (`ContentLibrary.tsx`: the page scrolls to the top for a success `notice`, not for an `error`), so the admin sees nothing happen. Scroll to the message on an error too, or show the failure beside the row. Procedures' page (S19) behaves the same.
- **From S33's verification 1, for S34:** `GET /api/o/{oid}/content/search` refuses a super clinician of one hospital only (as the trust's questionnaires are changed only by whole-trust staff, decisions 12 Oct). If a hospital-only super clinician may ever edit their hospital's own questionnaire, the picker's role check must follow `canChange`. *S34 (builder): unchanged. The editor offers **Choose from library** only to whole-trust super clinicians and admins, as it does the question library (S24); anyone who can edit a questionnaire can still paste a video's link. New questionnaires are always the trust's (`createQuestionnaire`), so a hospital-only super clinician edits none today.*
- **From S33's verification 2 (none blocking; [verify.md](sessions/S33-content-library/verify.md)):**
  - **For Rahul: a retired starter question's key is still offered by "Same as…" through the trust's own questionnaires that already hold a copy** (`question_keys.go`: only the Library source drops it). Reading: a copy already in a trust's questionnaire is the trust's own question, so linking to it is still allowed; the library entry itself is no longer offered. If retiring should stop the key being adopted anywhere, filter retired keys from every source. *Answered 14 Nov (Rahul): keep as built.*
  - **The checklist's "+ topic" buttons ignore the 10-tag limit** (`ContentLibrary.tsx`): with 9 tags typed, three topic clicks make 12, and Go answers "Too many tags (10 at most)." on Add. Disable the buttons at 10.
  - **A length the form can't read ("1:2:3", "0:00", "10m") gets "Enter the video's length."** (`content.ts` `parseLength` sends null): say "Type the length as m:ss" instead.
  - **A trust's PATCH of a Preopsis item locks that platform row (`FOR UPDATE`) before its 403** (`GetContentItem`); harmless at today's scale, but checking ownership before locking would avoid it.
- **From S33's verification 1, optional tidy-ups:** the row → `contentItem` mapping is written three times (`httpapi/content.go`); `canSeeContent`/`canManageContent` could alias `canManageProcedures`/`canManageStaff`; "Same as…" walks `keySources` twice per search (offered and linked); `changeContent` takes its row lock before reading the body. The example videos are put back as active on every seed, unlike starter questions (deliberate: demo data).

### From S32's verification 1 (25 Oct; none blocking; [verify.md](sessions/S32-summary-element/verify.md))

- ~~**Rahul to decide: a summary with a condition** (`summary.ts`, `walk`): a hidden summary still takes its scope's notes, so Validate shows neither them nor its comments box, while the POA Summary prints them under its title. Options: the notes fall back to the next visible summary, or (simpler, recommended) the editor offers no Logic on a summary.~~ *Decided 26 Oct (Rahul): no conditions on summary boxes (the editor offers no Logic on a summary, and Publish refuses one with a condition). To build in a later session.*
- **A summary can reach a repeating group indirectly** (moving a Group that holds one, a nested Group, making its Group repeatable): Publish blocks it, but the Add bar and "Move into" check only the direct case.
- **The importer can make two summaries in one scope** (`hqimport/convert.go`) from an export with two at the same level: Publish names it. Unlikely (the incumbent allows one per page).
- **"Heart Summary" and "Heart summary" on one POA Summary** (the page's own block vs an untitled summary): pick one capitalisation.
- **Tidy-ups:** one walk for summaries and owners (`refreshClinicalSummaries` walks three times per answer change, copying old-switch content each time); a `defaultTitle` on `SummaryInfo` instead of cloning the chapter in `SummarySettings`; `title: undefined` drops a title's translations; use `chapter.SummaryType` in `keys.go` and `convert.go`.
- **Flaky e2e `test_audit.py::test_a_list_row_names_ten_patients_and_counts_them_all`** (not S32's): its hover tooltip didn't show once in a full `make e2e`; it passed on re-runs. A `wait_for` before the hover, or checking the tooltip text via its `title`/aria, would steady it.
- **Flaky `TestStatusMessages/AWS_reports_a_status_message_undelivered`** (not S32's): `lastNote` takes the last General notes row, but the bounce note is stamped by the test's `time.Now()` and the earlier note by the database clock. Find the note by its text, or pass a later time.

### From S32's test report 1 (25 Oct; all passed, 28 of 28, cosmetic exploring notes, no code change as the conductor asked)

- **Deleting a summary: the confirmation says the wrong thing** (`QuestionnaireEditor.tsx`, `remove`): "“Clinical summary” will be deleted, with its options and disclosures." It should name the summary by its title (e.g. "Breathing summary", from `summariesIn`), and a summary has no options or disclosures.
- **The greyed-out Clinical Summary button inside a repeating Group doesn't say why** (`AddContentBar.tsx`): no tooltip. BMI's disabled button behaves the same, so a tooltip for every disabled Add button would fix both.

### From S30's test report 1 (25 Oct; all passed, none blocking)

- **The cleared card's wording under a cancelled banner** (`PatientHQ.tsx`): when Reload after Start fresh is refused because the episode was cancelled meanwhile, the red banner says so (S30), but the card below still says "The questionnaire couldn't be loaded again just now. Please try again." with **Reload**, an action that can't succeed. A wording or layout change for a refusal that isn't a network failure (e.g. drop the card, or its Reload, once the refusal is final) would read better.

### From S29's test report 2 (25 Oct; all passed, exploring notes, none blocking)

- **The patient's cancelled, closed and not-found pages show no hospital name at the top right**, unlike the form pages (older than S29: the page has no form to take it from).
- **For Rahul: no action ("What") filter on the Audit page.** S29's brief mentioned one; the new labels show in the What column and the CSV only. Add a filter by action if wanted. *Rahul, 25 Oct: not a priority; keep as is, revisit later.*
- Known and already listed: a double-click on Save comment saves the note twice; the Same as… **Use this** button is squeezed when a key is in many HQs (the e2e runs publish many).

### From S28's test report 1 (25 Oct; all passed, exploring notes, none blocking)

- ~~**After a Start fresh whose reload fails, a red banner shows the raw browser error ("Failed to fetch")** above the friendly "The answers in this section were cleared" card (`PatientHQ.tsx`: `load()` sets the error as well). Cosmetic; could hide the banner while that card shows, or word network errors plainly in `api.ts`.~~ *Decided 25 Oct (Rahul): one plain network-error message in `api.ts` on every page, and the banner hidden while the cleared card shows. For S29 (decisions.md §2, "the open items after S28 answered").*
- ~~**The audit log can't tell the opening card's buttons apart:** Check each answer, Everything is still correct and Start fresh are all "Checked pre-filled answers with the patient" (`behalf.prefill`) or "Patient checked pre-filled answers" (`link.prefill`). Older than S28; the choice itself is on the answers row (`prefill_choice`). Could log Start fresh as its own action.~~ *Decided 25 Oct (Rahul): an audit action for each of the three buttons. For S29 (decisions.md §2, "the open items after S28 answered").*
- **Trust B's Who box still lists a Trust A staff member** from rows written before S28 (S27's on-behalf `prefill.read` rows, append-only). Every row since S28 says "Staff at Trust A". Only local test data has such rows; nothing was pushed with them.
- **Each staff page view writes two audit rows** in the dev build (React's double effect in development fetches twice). Not new; a production build fetches once.
- **From S28's verification 1 (none blocking; details in [verify.md](sessions/S28-s27-followups/verify.md)):**
  - ~~**For Rahul: "once per form" counts a first open that found nothing to read.** Say staff open Fill in for the patient first, and the record matches no account (for example the mobile differs). The form is then marked pre-filled, so the patient's own later open, which joins their account, gets nothing from other trusts. This follows answer 3 as written. Change it only if Rahul wants a later open to read the trusts a new join brings.~~ *Settled 25 Oct (Rahul): an edge case, no change; S28's "once per form" stands (decisions.md §2, "the open items after S28 answered", item 1, reversed the same day).*
  - ~~**`reportedBmi` reads answers whether or not their question or set is shown** (`packages/clinical/src/poa.ts`). A BMI, or a height and weight, still held after a condition hid it could give the Patient reported BMI. The demo HQs ask height and weight unconditionally.~~ *Decided 25 Oct (Rahul): use only answers that are shown. For S29 (decisions.md §2, "the open items after S28 answered").*
  - **A `prefill.read` row is written even if the pre-fill's transaction then fails** (`prefill.go`), so a rare failed first open can read again on the next one. The read did happen.

### From S27's test report 1 (24 Oct)

- ~~**For Rahul: staff filling in for a patient get another trust's answers only once this trust's record has joined the patient's account** (the patient entered their date of birth on one of this trust's links, S15). A patient who hasn't yet opened this trust's link gets only this trust's own answers on their behalf. Go never matches records across trusts by typed details (name, date of birth, contact) alone. Options:~~ *Decided 24 Oct (Rahul): join on the four fields (date of birth, mobile or email, first name, surname) when staff fill in, with an `account.join` audit row; on the IG/DPO list (C10). Built in S28 (25 Oct; decisions.md §2).*
  1. **Keep it** (recommended): no identity matching without the patient's proof.
  2. Match the record to an account by its details when staff fill in. This is a new identity and privacy decision, for the IG/DPO review (C10).

### From S27's test report 2 (24 Oct; all passed, exploring notes)

- **A staff-attributed `prefill.read` needs the patient to have joined through an earlier episode of this trust.** After the date of birth the patient's page lands on the section list, which loads (and pre-fills) the form, so in the corrected T-07 the read is the patient's, not Cara's. The tester checked a real on-behalf read with a second Trust A episode for a joined person: Trust B's audit names Cara Clinician. Test-plan note, not a bug (the test plan says so now).
- ~~**On a desktop staff page, a question that "Everything is still correct" (or a jump) brings to the top can sit partly under the sticky top bar**, its title hidden and its options showing (`focusQuestion` scrolls it to the very top). Cosmetic. Fix: a `scroll-margin-top` the size of the header on SurveyJS question roots in the staff layout.~~ *Decided 24 Oct (Rahul): fix it (`scroll-margin-top`). Built in S28 (25 Oct; decisions.md §2).*
- ~~**The patient's home says "The hospital has cancelled this, so there's nothing to fill in"** for a cancelled questionnaire the patient had already sent. Older than S27 (the home card, not the message template). Could say "The hospital has cancelled this. Please contact them…" for a sent one.~~ *Decided 24 Oct (Rahul): "The hospital has cancelled this. Please contact them if you have questions." for a sent one. Built in S28 (25 Oct; decisions.md §2).*
- **From S27's verification 1 (notes; details in [verify.md](sessions/S27-c4-followups/verify.md)):**
  - ~~**Every open of a form with a set that nothing matched reads every other trust again**, and writes another `prefill.read` row in each one's audit log. A set with nothing to fill never gets a row. S26 did this only after the patient's Yes; since S27 it applies to everyone with another trust's history, and to staff on their behalf. The rows are accurate but noisy. Possible change: read other trusts only on the form's first open.~~ *Decided 24 Oct (Rahul): read other trusts on the form's first open only. Built in S28 (25 Oct; decisions.md §2).*
  - ~~**A cancelled episode flagged "not responding" earlier still shows the red badge** (`notResponding` hides it only once archived, as briefed). The Not responding worklist already lists only HQ-not-complete episodes. Hide it once cancelled too?~~ *Decided 24 Oct (Rahul): hide it once cancelled too. Built in S28 (25 Oct; decisions.md §2).*
  - **Go names a pattern from `textFormatNames` even when the editor marked it "Custom pattern"** (a custom pattern copied from phone): Go says "phone number" where the editor says Custom pattern. Harmless, because the lock compares the same names on both sides.
- **From S27's verification 2 (none blocking; details in [verify.md](sessions/S27-c4-followups/verify.md)):**
  - **Start fresh reloads the whole HQ**, which replaces every set's saver. A save of another set still in flight when the reload returns (left within about 0.6 s of pressing Start fresh) would leave that set's saver one revision behind. Its next save then gets the "changed on another device" 409, which asks for a reload: nothing is lost silently. The confirm step makes the timing unlikely.
  - ~~**Rahul to judge: the POA Summary says nothing for a set started fresh.** Validate says it ("…chose “Start fresh” …"). The POA Summary lists only the pre-filled answers shown, and a set started fresh has none (PRE-04 as written). Add the line to the POA Summary too?~~ *Decided 24 Oct (Rahul): add the line, with Validate's wording. Built in S28 (25 Oct; decisions.md §2).*
  - **Go accepts Start fresh when the only other-trust entry is on a hidden question,** while the card doesn't offer it there. Only a stale tab or a hand-made request gets there. Kept deliberately in verification 1.
  - **The POA Summary's way back:**
    - a cmd/ctrl-click on an answer still saves the spot, which a later unrelated Back would use;
    - which accordion sets were closed isn't kept, so Back after closing some lands near the answer, not on it.

    Cosmetic.
  - ~~**For the IG/DPO review (C10): Trust B's audit log names the Trust A staff member, with their email, who filled in for a patient with a Trust B history** (`prefill.read`, actor = whoever caused the read). It's right for accountability, since Trust B as controller sees who read its patients' answers. List it with the cross-trust copying.~~ *Decided 24 Oct (Rahul): Trust B's log names only the trust (staff at Trust A); Trust A's own log keeps the person. Built in S28 (25 Oct; decisions.md §2).*
- **From S27's verification 3 (none blocking; details in [verify.md](sessions/S27-c4-followups/verify.md)):**
  - ~~**If the reload after Start fresh fails** (`PatientHQ.tsx` `choose` → `load()`, which catches its own error), the page shows the error but the card stays on "Yes, start fresh" with the old answers. Any button then gets Go's "…Please reload the page." 409, so nothing is saved wrongly; a browser reload recovers. Could have `choose` report the failed reload.~~ *Decided 24 Oct (Rahul): fix it (`choose` reports the failed reload). Built in S28 (25 Oct; decisions.md §2).*
  - ~~**The POA Summary's way back keeps polling for up to about a second** (`restoreSpot` in `jump.ts`, with no clean-up), so leaving the POA Summary within that second could scroll the next page once. Cosmetic.~~ *Decided 24 Oct (Rahul): fix it (clean up `restoreSpot`). Built in S28 (25 Oct; decisions.md §2).*
  - ~~**The read-only View of an archived episode still says "A member of the team will review them."** (`PatientHQ.tsx`, the sent card), though the hospital has closed the episode. Rahul to judge: drop the sentence once archived?~~ *Decided 24 Oct (Rahul): drop the sentence once archived. Built in S28 (25 Oct; decisions.md §2).*
- ~~**The POA Summary's "Patient reported BMI" shows "—"** until About you is validated, even when the patient gave height and weight. Probably by design (`reportedBmi` reads the summary's sets); confirm whether it should fall back to the patient's answers before validation.~~ *Decided 24 Oct (Rahul): fall back to the patient's own answers before validation. Built in S28 (25 Oct; decisions.md §2).*

### From S22's verification (21 Oct; none blocking, details in [verify.md](sessions/S22-archive/verify.md))

~~- **For Rahul: a patient's sent questionnaire loses its View once archived** (normally 30 days after discharge): the home shows "Closed by the hospital" and the form answers 403. Recommended: show an archived-after-sent questionnaire as Sent with a read-only View; or keep it closed if the patient's copy should end with the episode.~~ *Decided 24 Oct: keep a read-only View. Built in S27: Sent with View on the home; the form opens read-only (GET only), every write still refused.*
- **Closing an account can deadlock with an archive or cancel of one of its episodes in the same instant** (opposite lock order: `closeAccount` locks `jobs` then the episode; `applyStatus` and the auto-archive the reverse). One side gets a clean rollback and a 500. Fix: lock the records' episodes first in `closeAccount`.
- **A patient autosave racing an archive can still be saved** (`SavePatientAnswers` checks only that the form is open). Add `status <> 'archived'` to its SQL.
- **`RunDue` returns before the follow-ups if adding an auto-archive job fails;** log and carry on instead.
- ~~**An episode archived from Cancelled:** the patient's home says "Cancelled by the hospital", an old link's form says "This questionnaire is closed". Use the cancelled message for both.~~ *Decided 25 Oct (Rahul): use the cancelled message for both. For S29 (decisions.md §2, "the open items after S28 answered").*

### From S22's test report 1 (21 Oct)

- ~~**Archived rows still say "1 open task"** in the episode list (with Show archived) and on the episode's Tasks title. The tasks can't be changed while it's archived, so it may read as work outstanding. Cosmetic; Rahul to judge (hide the count on archived rows, or keep it as a record).~~ *Decided 25 Oct (Rahul): hide the count once archived; the tasks stay as a record. For S29 (decisions.md §2, "the open items after S28 answered").*
- **General notes look out of order after a future-dated run, then a real-time change** (test report 3): e.g. an auto-archive dated 31 days on by a /qa/jobs run, then an un-archive dated now; notes sort by their time. Testers' tool only.
~~- **An archived episode still shows the red NOT RESPONDING badge** beside ARCHIVED (test report 3). Harmless (the flag is history); Rahul to judge whether to hide it once archived.~~ *Decided 24 Oct: hide it. Built in S27 (`notResponding` in `status.ts`).*
- **/qa/messages shows a reminder's real send time, while its General note is dated with the "as of" run's time** (test report 2). Testers' tool only (the message log is capture mode's); on a real clock they're the same moment.
- **A run of /qa/jobs "as of" a later time dates what it writes as of then** (fixed in S22, F-2): its notes and the activity they mean are in that future, so the episode's General notes can list them after later real comments, and a simulated episode won't auto-archive until 6 months after the simulated time. Testers' tool only; on AWS and locally the run's time is the real time.

### From S21's verification (21 Oct; none blocking, details in [verify.md](sessions/S21-tasks-worklists/verify.md))

~~- **For Rahul: the default "Cancelled" message assumes an open HQ** ("…so you don't need to fill it in"), but Cancel is allowed from any status and sends it. Recommended: a neutral default ("…has cancelled your pre-operative assessment…"); or send it only while the HQ is open. Off by default and editable, so nothing is wrong today (`settings.go`, `episode.StatusMessage`).~~ *Decided 24 Oct: neutral wording. Built in S27 ("…has cancelled your pre-operative assessment. Please contact the hospital…").*
- **Ready for admission is sent again** each time the status is picked again (On hold → Ready for admission, or Undo then pick). A reasonable reading of answer 4; say if once per episode is wanted.
- **The "… message sent" General notes line uses the request's context** while the send doesn't (`statuses.go` `statusMessage` → `s.event`): a browser disconnect mid-send could lose the note (the `episode_messages` row stays). One-line fix: write the note with the uncancelled context.
- **`CountWorklists` skips `ListEpisodes`' inner joins** (patients, HQ form, version, questionnaire). Equal today, because every episode has its HQ form (S18); keep the two in step if that ever changes (`episodes.sql`).
- **Status email subjects are fixed in Go** (`invite.SendStatus`); a third status message would need its own subject.

### From S21's test report 1 (21 Oct; all passed, no code change, as the conductor asked)

- **General notes dates are ISO, not the locale** (older than S21: S19's and S20's lines): "Planned procedure date set to 2026-10-28", "Status changed to Admitted (admission date 2026-10-21)". The notes are stored text, so they'd need the date formatted when shown (or stored as a value beside the text).
- **"← Episodes" on the episode page goes to All, not the worklist the user came from** (browser Back does return to it). Could carry `?worklist=` (and `?hospitals=all`) through the episode link, or go back in history (`EpisodePage.tsx`).
- **The worklist tabs' help is a native `title` tooltip** (slow to show, not reliably read by screen readers), and **All** has none. The selected tab's help also shows as a line under the tabs. A Mantine `Tooltip` or a visible line for every tab would be better (`EpisodeList.tsx`).
- **A cancelled episode's Tasks title still counts its open tasks** ("(1 open)"), which can never be done now (accurate, read-only). Could say "(1 left open)" or hide the count once cancelled (`TasksPanel.tsx`).

### From S20's test report 1 (21 Oct)

- **An Undo form open in a stale tab retargets after Reload** (test report 2): its title changes to the new step back ("back to POA complete") and the reason stays, instead of closing as a no-longer-offered move does. Safe: nothing is sent without another click, and the title says what will happen. Could close too if the target changed (`StatusControl.tsx`, the `offered` check).
- **POA Summary at 500 px** (test report 2, cosmetic, older than S20): when the two ASA grade fields wrap, "Anaesthetist ASA grade" sits about 20 px further right than "Nurse ASA grade" (its `ml="lg"` in `PoaSummary.tsx`).
- **Staff's on-behalf form for a cancelled episode shows the patient's wording** ("…Please contact the hospital if you have any questions."), from the shared refusal in `patient.go` (`formCancelled`). Cosmetic: staff see the episode is cancelled.

- **Disclosures on "Other (please specify)":** not possible yet.
- **Question Set conditions:**
  - The one-set preview can't see answers from earlier sets. It explains the condition but decides it only when it tests just the patient.
  - There is no whole-questionnaire preview yet.
- **Questionnaire list:** no status filter or sorting (FRM-02). Search and paging work.
- **Found by the S01 manual test, 8 Oct** (all older than S01; details in [test-report-1.md](sessions/S01-integration-harness/test-report-1.md)):
  - **The delete dialog shows the previous error.** After a refused delete ("Only drafts can be deleted…"), opening Delete on another questionnaire still shows that message. The delete itself works.
  - **The list API's `total` is 0 on a page past the last one,** and every item carries a stray `total`. Both come from `count(*) OVER ()` in `ListQuestionnaires`.
  - **The access-error pages are dead ends.** "You don't have access to this hospital." and "Questionnaire not found." have no header, no Sign out and no way back.
  - **"chapter" shows in user-facing text:** the two-editor conflict message says "Someone else changed this chapter…" under a "Question Set" title.
  - **Small:**
    - Enter doesn't submit "Save these options as a list".
    - A saved list is deleted with one click, with no confirmation.
    - The viewer's ⋯ → View uses the pencil icon.
    - The State badge truncates to "D…" below about 760 px.
- **Found by the S02 manual test, 8 Oct** (all older than S02; details in [test-report-1.md](sessions/S02-workflow-route-tests/test-report-1.md)):
  - **Fixed 30 Dec:** ~~**A double-click on "Save comment" saves the note twice.** Notes are append-only, so the duplicate can't be removed, and it shows on the POA Summary. The button should be disabled while it saves.~~
  - ~~**The patient link's response (`GET /api/p/{token}`) includes the patient's last name, date of birth and sex,** though the page shows only the first name. **Decide before C2 (S14):** if patients sign in with magic link + date of birth, this response must not include the date of birth, or anyone holding the link can read the answer to the check.~~ *Done in S14 (13 Oct): the link alone returns only the hospital's name; after the date of birth, the HQ has the first name, full name, age and sex, never the date of birth or an identifier.*
  - **Sign out sometimes seemed not to sign out** (2 of about 10, on refusal pages reached by pasting an address). Unconfirmed; it may have been the testing tool's timing.
  - **Episode refusal pages:** the hospital picker is blank on "You don't have access to this hospital." (The questionnaire refusal pages have no header at all; see S01's item above.)
  - **"No episodes yet." shows when a status filter matches nothing,** though episodes exist.
  - **A PATCH with an unknown episode status gets 409** ("can't be changed to that now"), where 400 would be more accurate.
  - **The ASA grade controls work before the HQ review is complete,** while Episode status is locked. Check whether that's wanted.
  - **Small:** the patient's set page says "Saved" before any answer; the delete dialog's text flickers to `""` as it closes.
  - **From the retest (report 2):**
    - **A patient's section counts as complete once every required question is answered,** even without "Finish this section". Probably by design; confirm.
    - **"Send your answers?" can reappear over a section** if a click lands behind it as it animates in. Confirming it still submits correctly.
    - **The staff header wraps at narrow widths** (about 500 px), crowding the back link. Staff pages aren't phone-targeted.
- **Found by S02a's second verification, 11 Oct** (details in [S02a verify.md](sessions/S02a-answer-revisions/verify.md), "Verification 2"):
  - **Network errors show technical text** (finding 2, older than S02a): a failed fetch shows "TypeError: Failed to fetch" (patient banner) or "Failed to fetch" (staff). `apps/web/src/lib/api.ts` could turn a network failure into a plain message, such as "We couldn't reach the server. Check your connection." The patient page already says **Not saved** next to the section.
  - **If Reload fails on the clinician's set page, the page is stuck on the error** (finding 3, new in S02a): `ValidateSet.tsx` doesn't wait for or catch the reload, and the error from `useEpisode` / `useEpisodeHQ` is never cleared. Refreshing the browser recovers.
- **Found by the S02a manual test, 9 Oct** (older than S02a; [test-report-1.md](sessions/S02a-answer-revisions/test-report-1.md) item 3):
  - **The editor says "All changes saved" while a title edit is still in the focused field.** It saves only when the field loses focus. *Seen again in S10 test report 1: a typed question text was lost on reload without leaving the field.* So a stale editor tab finds out about a conflict only then, and an edit can look saved when it isn't.
- **Found by the S03 manual test, 12 Oct** (all older than S03; details in [test-report-1.md](sessions/S03-e2e-journeys/test-report-1.md), "Found while exploring"):
  - **A "comes later" logic problem opens an empty-looking condition.** Clicking the problem opens the Logic tab with a blank "Select a question…" picker, because the tested question isn't in the earlier-questions list, while the card still says "Displays when Do you smoke? is Yes". The author isn't shown the cause.
  - **A question in a Clinician Question Set is badged PATIENT** on its card ("Blood pressure" in Nurse checks).
  - **Undo can't be reached while a question is selected:** the Settings panel replaces the Structure panel, where Undo lives.
  - **The New episode "Health questionnaire" dropdown can't be searched.** Each `make e2e` run publishes four more `E2E …` HQs in Hospital A, so the list grows; rebuild the local database when it's cluttered. C2 rebuilds this page.
  - **Clicks straight after a page loads were sometimes ignored** (3 times, in dev mode). Possibly the testing tool's timing; unconfirmed.
- **Found by the S04 manual tests, 12 Oct** (all older than S04; details in [S04's build notes](sessions/S04-react-vite/build-notes.md). The "chapter" text, the dead-end refusal pages, the blank hospital picker and the delete dialog's flicker are listed above already):
  - **The POA Summary lists a clinician's change to a question that a later change hid.** E.g. the clinician changes "Do you vape?", then sets smoking to No, which hides it; the summary still says "Do you vape? Patient answered “No”, now “Yes”". Answers to hidden questions are kept (`packages/clinical`).
  - **An empty Question Set (no pages) can be published.** The patient sees it as Complete, and the validate screen shows SurveyJS's "The survey doesn't contain any visible elements."
  - **A non-clinician sees "New episode"** above "Only clinicians can see patients and episodes."
  - ~~**The printed POA Summary would include screen-only controls:** Add comment, the two tabs and the section chevrons (the print CSS hides only `.sj-no-print` and the header). Rahul to click Print once to check.~~ *Closed 20 Nov (S55): the web page is no longer printed (its print rules are gone); Print opens the default document, a PDF made by React-PDF with nothing from the screen in it.*
  - **Enter doesn't save a test case** in the preview's Test cases box; you must click **Save answers** (S04 report 3).
- **From S04's verification, 12 Oct** (minor; details in [S04 verify.md](sessions/S04-react-vite/verify.md)):
  - **The editor writes `?set=`/`&page=` with `window.history.replaceState`,** behind React Router's back (F-2). It works (it keeps the router's history state), but the router's own `location.search` goes stale. Use `useSearchParams` + `setSearchParams(…, { replace: true, preventScrollReset: true })` when `QuestionnaireEditor.tsx` is next touched.
  - **Leftovers from Next.js** (F-4, cosmetic): `PatientHQ`, `PoaSummary`, `ValidateSet` and `PreviewPage` keep default exports that only `next/dynamic` needed; the pages read params with `useParams() as {…}`, so a renamed `:param` would compile and pass `undefined`.
  - **No "loading" cue when a page is opened for the first time** (F-7). The old page stays until the new page's code arrives (0.34 MB gzipped for the SurveyJS pages). Add a thin progress bar (`useNavigation().state`) before patients use it on phones.
  - **Before the first deploy (S06), harden the reload-after-deploy screen** (S04 verification 2):
    - ~~`reloadOnce` (`apps/web/src/lib/chunkError.ts`) allows one reload per 10 seconds, so on a connection where each failed load takes longer than that, it reloads forever. Clear the flag only after a page renders, or widen the window.~~ *Done in S06: no time window; `Root` clears the flag once a page renders.*
    - ~~Keep `/assets/*` out of Amplify's SPA rewrite, so a missing file is a real 404. Otherwise Safari's "'text/html' is not a valid JavaScript MIME type" isn't recognised. Alternatively, add Vite's `vite:preloadError` listener as a backstop.~~ *Done in S06: the SPA rule (`infra/web_stack.py`) leaves files and `/assets/…` alone; `infra/tests` checks it.*
  - ~~**The error screen's "Go to the start page" sends a patient to the staff sign-in** (`RouteError.tsx`; `/` → `/login` when not signed in). Hide it on `/p/…` with S14/S15.~~ *Done in S15: on a patient's page it's "Go to your questionnaires" (`/home`).*
  - **Small:**
    - the staff `HospitalLayout` is in the first-load bundle, so the patient's link downloads it (make it lazy);
    - the Vite proxy key `/api` also matches `/api-…` (use `^/api/`);
    - in dev, StrictMode flashes "Something went wrong" just before the automatic reload.
- **From S05's verification, 12 Oct** (minor; details in [S05 verify.md](sessions/S05-lambda-entrypoints/verify.md)):
  - **Answer dates in notes, outputs and the POA Summary are still day/month/year** (`packages/clinical/src/outputs.ts` `formatDate`, `yyyy-MM-dd` → `dd/MM/yyyy`). The guard test can't see it (no locale literal). Fine while only the UK runs; **Rahul to decide** before a second country whether `packages/clinical` takes the locale (recommended: pass it in, as `format.ts` does).
  - ~~**`DEFAULT_LOCALE` is checked only for shape,** and some well-shaped tags (`en-12`, `en-gb-gb`) make the browser's `Intl.DateTimeFormat` throw, so every date on a page would crash it. Tighten the region part to `[A-Z]{2}` or three digits, or check the tag in `infra/countries.py` (S06).~~ *Done in S06: `countries.py` accepts only `language-REGION` (e.g. `en-CA`); the Go check is unchanged.*
  - ~~**The first render waits for `GET /api/config` with no timeout** (`apps/web/src/main.tsx`). A hung request leaves a blank page. Add a timeout (e.g. `AbortSignal.timeout(5000)`) before S06 (Lambda cold starts).~~ *Done in S06: `loadConfig` gives up after 5 seconds.*
  - **Small:** `APP_URL=/` trims to empty and passes strict mode (validate after trimming); the literal guard skips lines starting with `*` and reads only `.go`/`.ts`/`.tsx` files.
- **From S08's manual tests, 12 Oct** (minor; details in [S08 test-report-2.md](sessions/S08-trusts-permissions/test-report-2.md)):
  - **Cosmetic, older than S08: the editor's Disclosures dialog shows "No disclosures yet." while it fades out** after **Done** (report 4). The same fix as the other dialogs (keep the last content while closing) applies in `apps/web/src/features/editor/DisclosureModal.tsx`.
  - **Cosmetic: a long test-case name squeezes its PASS/FAIL and viewer badges** to "P.." in the Preview's Test cases list (report 4). The badges should keep their width (`flexShrink: 0`) and only the name be truncated (`features/preview/TestCases.tsx`).
  - **Keyboard: Enter in the Preview's test-case name box doesn't save**; only clicking **Save answers** does (report 4). Wrap the name box and button in a form.
  - **Staff pages aren't laid out for phones.** The header now scrolls sideways inside itself below about 768px (fixed in S08), but the Episodes table and other staff screens are still wider than a phone. Nothing requires staff phone layouts yet.
- **From S08's verification, 13 Oct** (minor; details in [S08 verify.md](sessions/S08-trusts-permissions/verify.md)):
  - ~~**For S10: `GET /api/me` leaves out a trust with no hospitals yet**~~ *Fixed in S10 (13 Oct): it's listed with `hospitals: []`, and the start page explains.*
  - **Once hospital-owned content exists:** the option-list buttons in the editor don't use `canChange` (a hospital-only super clinician on their hospital's own HQ would be offered "Save as a list" and get 403); `DraftNameExists` checks the whole trust, including hospital-owned drafts the caller can't see; and the refusal message always says "of the whole trust".
  - **`createVersion` checks the draft name without `LockOrgQuestionnaires`** (older than S08; the check is now trust-wide).
  - **`memberships` has no primary key** after migration 00006 (only `UNIQUE NULLS NOT DISTINCT`). Add a surrogate `id` before any logical replication (Neon → RDS, C10).
  - **Migration 00006's Down** fails on a questionnaire owned by a trust with no hospitals (none exist today).
- **From S09's build, 13 Oct** (minor; details in [S09 build-notes.md](sessions/S09-staff-invites/build-notes.md)):
  - **Every `make e2e` run adds two or three "Zoe E2E …" accounts to the dev sign-in list.** Their access is removed at the end of each journey, but accounts are never deleted (past actions keep their author). Reset the local database if the list gets long.
  - **A user's screen doesn't change until they reload** after an admin changes their role: what the server allows changes on their next request, but buttons (e.g. New Questionnaire) come from `/api/me`, read once per hospital page load. (Seen again in S09 report 2: after losing whole-trust access, the "Hospital | All hospitals" switch stayed until a reload.)
- **From S09's manual tests, 13 Oct** (minor or cosmetic; details in [S09 test-report-2.md](sessions/S09-staff-invites/test-report-2.md), "Found while exploring"):
  - **The Remove dialog can say someone loses a hospital they keep.** Removing "Hospital A1 · Clinician" from someone who also has the whole trust says "They lose access to Hospital A1 at once. Their other access stays.", but the whole-trust access still reaches A1. The dialog should say they keep A1 through their whole-trust access (`RemoveForm` in `apps/web/src/features/staff/StaffPage.tsx`). Also "access at the whole trust" should read "access to the whole trust" in its title.
  - **A change to your own access always sends you to the hospital picker with no message,** even **Add access**, which can't reduce what you can do (`done` in `StaffPage.tsx` navigates to `/` for any change to yourself). Only changes that may drop your whole-trust admin need to.
  - **Inviting someone already on this trust's staff to another access** says "…already had an account, so they were given access to… No new account was made." That's the wording for someone from another trust; for an existing member, "now also has access to…" (as Add access says) would be clearer.
- **From S09's verification, 13 Oct** (minor; details in [S09 verify.md](sessions/S09-staff-invites/verify.md)):
  - **The last-admin guard counts whole-trust admins who have never signed in,** even with an expired invite (`CountOtherTrustAdmins` in `apps/api/db/queries/staff.sql`). So the only working admin can step down in favour of someone who never signs in. S10's superadmin can recover a trust; decide whether "another admin" should mean one who has signed in.
  - **Invite state is per account, across trusts.** A new invite from trust A to an account that never signed in reopens sign-in for it, and the first sign-in accepts trust B's expired invite too, so the B access B granted becomes usable. This follows the agreed rule (access starts at the invite; 7 days is the first sign-in's deadline). The staff list's "Invited · expires …" can also show another trust's deadline (the invite join in `ListStaff` isn't limited to the trust). Revisit with S12 (Cognito).
  - **Inviting an email shows whether it has an account anywhere,** and the name another trust gave it (`existingAccount` and the stored name in the 201, and the 409 text). It's inherent in STF-02's "never a second account", but it does tell an admin about other tenants' staff.
  - **For S12:** the Cognito call runs inside the invite transaction, holding the trust's staff lock and a database connection for the round trip; and `serve.Main` always wires `cognito.Local{}`, so a deployed stack without the real Cognito would accept invites that send nothing.
  - **The admin check happens before the staff lock** (in `requireOrg`), so a request already past it can still commit just after the caller is demoted. A very narrow race.
- **From S10's build, 13 Oct** (minor; details in [S10 build-notes.md](sessions/S10-superadmin-console/build-notes.md)):
  - **Trusts and hospitals can't be deleted** (suspend them instead). *Editing their details was built in S10 round 1 (Rahul, 13 Oct).*
  - ~~**No licence-holder note per instrument** (PRM-08: "the admin can note who holds the licence and until when").~~ *Built in S56 (the console's Licence notes).*
  - **The console can't promote someone who already has another whole-trust role** to admin (409 "already has that access"); the trust's own admin must change it on Staff. Matters only when recovering a trust with no working admin.
  - **Every `make e2e` run adds three or four "E2E Trust …" trusts** (and their "Zoe E2E …" accounts) to the console and the sign-in list. Reset the local database when they get long.
  - **From S10's test report 2** (minor; [test-report-2.md](sessions/S10-superadmin-console/test-report-2.md), "Found while exploring"):
    - **The logo address message says "starting with https://", but `http://` is accepted** (`internal/settings/settings.go`, the URL kind allows http and https), on create and edit alike. Either require https (recommended: a page served over https would block an http image anyway) or change the message.
    - **On the dev sign-in page, a refusal (e.g. "Your trust or hospital is suspended…") appears at the top**, about 1,700px above a name far down the list, with no scroll, so nothing seems to happen. The page stands in for Cognito until S12.
    - **Turning a trust's opt-in default back to its platform default stores an explicit value** (e.g. `{"instrument.eq5d5l": false}`) rather than removing the key. It behaves the same; the console has no "use Poised's default" choice for the trust's opt-ins. `make seed` clears it for the demo trusts.
  - **From S10's verification 1** (minor; [verify.md](sessions/S10-superadmin-console/verify.md), findings 4–9):
    - **`make seed` can fail after hospitals or trusts are renamed in the console:** its upserts use `ON CONFLICT (id)` only, so re-seeding "Hospital A1" when another hospital of the trust is now called that (or a code another trust took) hits `hospitals_org_name_key` / `orgs_code_upper_key` and the reset aborts (`apps/api/cmd/seed/main.go`). Test data only; reset the database if it happens.
    - **The default HQ can only be a trust-level questionnaire** (`PublishedQuestionnairesInOrg` has `hospital_id IS NULL`), though the setting is hospital-overridable. Nothing reads it until S13: decide there whether a hospital's own published HQ may be its default.
    - **New trusts store every opt-in explicitly:** the New trust form sends all seven at their defaults (`NewTrustForm.tsx`), so console-made trusts never follow a later change to a Poised default, and the opt-in table has no "use Poised's default". Send only the changed keys when convenient (related to the explicit-`false` item above).
    - **Email checks exist three times with slightly different rules:** `normalizeEmail` (staff.go), the settings Email kind (`settings.go`, which accepts `help@trust.`) and `cmd/platform-admin`. Make one shared checker.
    - **Suspension is a `status = 'active'` filter repeated in six queries.** S13's patient records and S16's reminder job must apply it too (or patients of a suspended trust get reminders whose links answer 403); note it in those briefs, or move it into one view or helper.
    - **Small duplication:** the seed and apitest's `PlatformAdmin` fixture insert into `platform_admins` with raw SQL, though the `AddPlatformAdmin` query exists.
  - **From S10's test report 3** (minor; [test-report-3.md](sessions/S10-superadmin-console/test-report-3.md), "Found while exploring"):
    - **Wording when a trust's hospitals are all suspended:** in a session that was already open, the start page (`/`) tells the trust's own whole-trust admin "You don't have access to any hospital yet. Ask an admin of your trust to invite you." Something like "Your hospitals are suspended at the moment" would fit (`apps/web/src/pages/Home.tsx`; `/api/me` would need to say why a trust is missing). A new sign-in is refused with the suspended message, so it's rarely seen.
    - **The console header's "Your hospitals" link isn't refreshed** after the platform admin suspends or re-activates a trust or hospital where they're also staff; a reload shows the change (`AdminLayout.tsx` reads `/api/me` once).
  - **From S10's verification 2** (minor; [verify.md](sessions/S10-superadmin-console/verify.md), "Verification 2"):
    - **A trust whose hospitals are all suspended still answers its trust-level routes** (`/api/o/{oid}/staff`, `/settings`) to a whole-trust member who is already signed in or signs in through another trust: `ListOrgMemberships` checks only the trust's status, while `ListMyHospitals` and `SignInState` now treat such a trust as unusable. Not reachable from the UI (those pages sit under a hospital) and no patient data; fold it into the single "usable membership" helper suggested above.
    - **An empty hospital text setting means two things:** trust Settings stores `""` as the hospital's own value (e.g. no patient phone at A1, hiding the trust's), while the console's hospital edit treats `""` as "follow the trust", and its table then shows A1 as using the trust's phone. Decide one meaning before S15 shows contact details to patients (`trust_settings.go` `check`, `admin.go` `textSettings`).
    - **Editing a trust made before S10 runs the full new-trust checks** on all its stored details, so a migrated trust (code `migrated-<uuid>`, empty contact) can't have its name changed until its code and contact are fixed too (`admin.go` `adminUpdateOrg`). Local data only; status changes aren't affected.
    - **A PATCH with `"optIns": {}` is refused "Nothing to change."** even when it also changes the status or details (`admin.go` `statusPatch.validate`). The UI never sends it.
    - **The journeys assume the seeded Sam Superadmin is staff of no trust.** Test report 3 left him admin of QA Trust Seven, so his sign-in went to that hospital and two J6 journeys failed until `make seed` (which resets the demo users' memberships) was run. Run `make seed` before `make e2e` after a manual test round.
  - **Email subjects and per-status messages (EPI-08)** aren't settings yet; add them with the sessions that send them (S14–S16, C3).
- **The audit log (S11)** ([build notes](sessions/S11-audit-log/build-notes.md)):
  - ~~**The CSV export has no size limit and is buffered twice**~~ **Done in S64 (NFR-07):** Go writes the CSV to the private file storage a page of rows at a time and answers with a five-minute download link, so nothing holds the whole log. **What is left:** an export is capped at 400 MB (under a Lambda's `/tmp`), past which the caller is asked to narrow the filters. A trust whose **whole** log is bigger than that — the local database's Trust A is 3.25 GB, almost all of it "Listed episodes" rows naming every episode (S49a) — can only be exported in parts. Making the file in the jobs Lambda, with a streaming multipart upload, and having the page wait for it is the fix if a real trust ever needs it ([S64 build notes](sessions/S64-retention/build-notes.md) has the measurements).
  - **Export CSV is a plain download link** (`AuditPage.tsx`): a 400, 403 or 500 is saved as a file holding `{"error": …}`, and the page says nothing. Fetch it and show the error instead, when convenient (finding 6).
  - **The audit insert is a separate statement after the handler's own write** (`audited`): if it fails after a POST saved, the user gets a 500 for a change that happened and a retry duplicates the patient, episode or note; if a handler panics after saving, `recoverPanics` answers 500 and no row is written. Rare; the root fix is writing the row in the handler's transaction when handlers move to transactions, and a deferred status-500 row would close the panic case (finding 7).
  - **`heldResponse` hides the real writer** from `http.MaxBytesReader`, so an oversized body doesn't mark the connection to close. Harmless today; add an `Unwrap` or pass the real writer to the reader (finding 8).
  - **The screen shows the newest 500 rows** with no paging; the CSV has them all.
  - **Rows don't record the IP address or browser.** Add them if a trust or the DSPT asks.
  - **The "Who" filter's list is a `DISTINCT` over the trust's whole log** (`ListAuditUsers`); add an index or read it from memberships plus removed staff when the log is large.
  - **The audit log is never deleted**, and S64's retention doesn't touch it: it holds ids only and has no foreign key to a patient or an episode, so a deleted episode's rows stay (with a test). Whether a trust's log should itself be trimmed one day is Rahul's and the DPO's.
  - **Found by S11's test report 1** (cosmetic; [test-report-1.md](sessions/S11-audit-log/test-report-1.md)):
    - **The CSV's Patients column has names only,** while the screen shows "Name (hospital number)". The record IDs have their own column; add the hospital number to the CSV if admins want it (`writeAuditCSV` in `audit.go`).
    - **The Audit screen's Who dropdown is as narrow as its field,** so "Name (email)" options wrap onto two lines (`AuditPage.tsx`; e.g. Mantine `comboboxProps={{ width: "target" }}` → a wider dropdown).
  - **Found by S11's test report 3** (cosmetic; [test-report-3.md](sessions/S11-audit-log/test-report-3.md)):
    - **While a changed filter loads, the previous rows stay with no spinner** (the spinner shows only before the first table). On a slow connection the address already shows the new filter over the old rows for a moment. Show the spinner (or dim the table) whenever a load is in flight (`AuditPage.tsx`, `loading`).
    - **Opened straight onto a refused search, Who lists no people**, because the people come only from a successful load; it recovers after Clear. Send the people list with the refusal, or load it separately.
  - **Found by S11's verification 2** ([verify.md](sessions/S11-audit-log/verify.md); none blocks):
    - **Filtered by a patient, a list row's ten names usually don't include that patient** (`auditListRows` in `audit.go`): searching "Bloggs" gave 333 list rows, none naming Jo Bloggs among its ten. Put the matched patients first in each row when the `patient` filter is set. Small and worth doing soon: it's the main way the screen is used.
    - **Every list load writes every listed patient's ID into its row** (`listPatients`, `writeEpisodes`), so row size and GIN index writes grow with the trust (about 800 KB per row at 50k patients). This follows Rahul's "the record IDs it touched"; revisit (e.g. store the filters a list used instead) before a large trust goes live.
    - **A short Patient search ("a") records every patient it matches** as looked up by the admin, and sends them all to `ListAudit`'s `&&`. Consider a minimum length, or a cap on matches.
    - **`audited` sends the response without a row when the trust is unknown** (`audit.go`, the `e.org == uuid.Nil` branch). Today only an unknown patient link reaches it; a future route wrapped outside `requireHospital`/`requireOrg`, or a `/api/p/…` handler that skips `loadByToken`, would skip the log silently. Answer 500 there unless the response is a 404.
    - **The spinner can stay on** if a bad-day link loads while an earlier load is still running (`AuditPage.tsx`: the bad-day branch doesn't clear `loading`). Back or a link only; cosmetic.
    - **The export sends the browser's time zone,** which Go's zone database might not know; that export answers 400 and the plain link saves the error as the file (see "plain download link" above). `parseAuditFilter` also repeats `validTimeZone` (`admin.go`).
  - **AUD-01's questionnaire change history** (who changed what in authoring, before and after) isn't part of this log, which covers patient data only.
- **Patient accounts, sign-in links and the home (S15, [build notes](sessions/S15-patient-home/build-notes.md)):**
  - ~~**S06 must make the rate limit's client IP the real patient's** (`clientIP` in `accounts.go` reads `RemoteAddr`). Behind API Gateway and Amplify's rewrite that is a proxy's address unless the Lambda adapter sets it from the request context (or a trusted `X-Forwarded-For`): otherwise every patient shares one address, and 10 sign-ins an hour would be the whole country's.~~ *Built in S06: `internal/serve` sets `RemoteAddr` from `X-Forwarded-For` (`FORWARDED_HOPS`, set by `infra/api_stack.py`).*
    - **Still open (S06):** someone calling the HTTP API's own `execute-api` address directly, not through Amplify, has one hop fewer, so the address they put in `X-Forwarded-For` is the one counted, and they can dodge the limit. Closing it needs the API reachable only through Amplify (e.g. a custom domain with the default endpoint switched off, or a header only the rewrite adds).
  - **S14's X-1 is partly better:** leaving the form by **← Your questionnaires** or the browser's Back to the home is an in-app route change, so a waiting autosave is sent; a reload or closing the tab within ~0.6 s still loses it.
  - **An account keeps the date of birth proved when it was made.** If a hospital later corrects a record's date of birth, sign-in with the corrected date fails for that account (invites still work). A staff correction could update the account later.
  - **A patient can change or add a mobile or email, not remove one.**
  - **A first-time patient (never opened an invite) can't use `/signin`:** by design (PAT-06 is the returning patient's), and the screen says to use the hospital's link.
  - **Sign-in links' wrong dates of birth, and their joins when no record changed, are in no trust's log** (no trust); a security log may want them (as S14's probe item).
  - **A save that fails on the network shows the patient the raw "TypeError: Failed to fetch"** (S15 test report 4, exploring 1; S14's save-error display, also on the ordinary autosave). The page does stay with **Not saved**, and leaving later re-sends the change. Friendlier wording: "We couldn't save your latest change. Check your connection and try again." (`api.ts` could turn a network failure into that message.)
  - **A double tap on "← Your questionnaires" right after typing sends the save twice** (S15 test report 4, exploring 3, cosmetic): both 200, the revision moves by 2, the stored answer is right. Disabling the link while it saves would stop it.
  - **Accepted risk (Rahul, 13 Oct, S15 answers 10; verification 1, finding 1):** a person sharing a contact and date of birth with an account holder, whose own record isn't joined yet (an unjoined twin), signs in to the **other** person's account with a sign-in link, because the name step runs only when two or more accounts match. Rahul: too rare to change sign-in for. If it's ever revisited, the verifier's fix: ask for the name also when an unjoined record with the link's contact and that date of birth has another name (`signinDob`, `AccountsForSignin`).
  - **Migrations 00014 and 00015 aren't safe for a database with real accounts** (S15 verification 1, finding 3): they unjoin records merged under the old rules but leave the contacts those records filled into the account (which then still signs in to it), and leave open patient sessions running. Only local and test databases (made-up data) have run them. If a QA or real database ever needs them, a later migration should rebuild each account's contacts from its remaining records and end its open sessions.
  - **`POST /api/p/signin` still differs in timing for a contact with an account** (S15 verification 1, finding 4): only they wait for the send. *The failure half was fixed in S17 (14 Oct): a failed send answers 202 like "no account".* To close the timing half, send after answering, or from a job.
  - **A contact change revokes the earlier verification link before sending the new one** (S15 verification 1, finding 5; `requestContactChange`): if the send fails (502) both links are dead, and the failed request counted against the rate limit. Revoke only after the send succeeds.
  - **After signing out from a sign-in-link session, the card says "open the link in your text message or email again"** (S15 verification 1, finding 6, cosmetic; `PatientHome.tsx`): a sign-in link works once, so that link now says "expired" (the card's "You can also sign in…" line does cover it). Possible wording: "To come back, open your hospital's link again or sign in below."
  - **For Rahul: a person with two accounts can't join them** (S15 test report 3, exploring 1). Different contacts at two trusts (or a later surname change) give the same person two accounts and two homes; changing a contact to the other account's is refused ("already used by another account with your details… contact your hospital"), but **no staff tool joins accounts yet**. Decide whether staff (or PAT-08) get an account merge. *24 Oct (Rahul): later; revisit with C10.*
  - **That collision is refused only at Confirm** (S15 test report 3, exploring 1): `POST /api/p/contact` answers 202 and sends the confirmation, and only opening it says "already used". Refusing at the request (the same `ContactTaken` check) would save the wasted step and message. Rare: the same full name and date of birth on two accounts.
  - **The mobile box's refusals mention email** (S15 test report 3, exploring 2, cosmetic): `hello` gets "Enter a real mobile number or email address."; a mobile in another country gets "…Please use your email address instead." Box-specific wording would read better.
  - **Change / Add on the home doesn't put the cursor in the new box** (S15 test report 3, exploring 3, cosmetic; keyboard users must Tab). The sign-in name step does focus.
  - **The per-contact limit counts verification emails too** (S15 test report 3, exploring 4): two confirmations to a shared inbox plus one sign-in link use up its 3 in 15 minutes, and the 429 says "You've asked for 3 links". A limit on messages to that inbox, as intended; the wording could say "messages".
  - **From S15 verification 2's code review (all minor):**
    - **A session covers the whole account but lives and dies with the link it was opened with:** Trust A's Resend, or five wrong dates on Trust A's invite, also signs the patient out of Trust B's form (they're told what wasn't saved). Consider ending sessions per account, not per link.
    - **Confirming a contact change ends no open sessions** (`confirmContact`): a session left open on a shared phone carries on (up to 30 idle minutes) after the owner is told.
    - **`rate_limit_hits` keeps rows forever for keys never seen again** (`DropOldHits` deletes only the key being hit), and the keys hold plain emails and mobiles: drop every row older than a day (remove the key filter), or clean up from S16's jobs.
    - **`greeting` can prefer a capitalised lower-case name over an older properly-cased one** ("mary ann" newest, "Mary Ann" older → "Hello Mary ann"). Cosmetic.
- **Scheduled jobs and reminders (S16, [build notes](sessions/S16-jobs-reminders/build-notes.md)):**
  - **The invite is still sent in the Create request**, not from a job (C2's S14 status line had said S16 would move it; the brief didn't list it). Staff keep the immediate "Invite sent by …" note. **For S17 / Rahul:** move it to a job if retries or request time matter once real SMS and email are slow or fail.
  - **The jobs write no audit rows** (S11's actors are staff and patient). What they did is in the episode's General notes ("Automatic"). If a "system" actor is wanted in the audit log, it's a small change (`audit_log.actor`).
  - **A reminder whose sending fails isn't retried** (as an invite): the General notes say so and staff can resend. The reminder is counted before it's sent, so a crash between counting and sending loses that reminder rather than sending it twice.
  - ~~**"Not responding" is a badge on the episode only**; the worklist (EPI-02) is C3's.~~ *Built in S21: the Not responding worklist.*
  - **Old episodes have no follow-up:** only episodes whose first invite went after migration 00016 get one (no backfill: local data only).
  - **`rate_limit_hits` clean-up** (S15's item above) could now be a job.
  - ~~**For Rahul: on catch-up the reminder and "Not responding" can come together** (S16 test report 1, exploring 1): after a suspended hospital is re-activated past day 7 (or a run missed days 5–7), one run sends the day 5 reminder and flags the episode "Not responding" at the same moment. As designed (only the latest reminder, once); the alternative is to skip a reminder whose day is at or after the "not responding" day.~~ *Settled 25 Oct (Rahul): keep as designed, no change (decisions.md §2, "the open items after S28 answered").*
  - **Reword the staff lock banner (Rahul, 13 Oct, S16 answers 5):** it says "…every link sent to the patient for this episode is locked…", but a returning patient can still reach the episode through an S15 sign-in link (its own 5 tries, sent only to their contact), which Rahul keeps as a fair way back in. Say "the invite links are locked" (and perhaps "they can still sign in with their mobile or email") in `EpisodePage.tsx`.
  - **The signed-out card points to a now-locked link** (S16 test report 2, exploring 2, cosmetic, older than S16): after a lock ends an open session, "Please open the link in your text message or email again" leads to "This link is locked"; "Get a sign-in link" is just below. Could say "ask the hospital for a new link, or sign in below" when the session ended by a lock.
  - **`episodes.dob_failed_attempts` can go past 5** (S16 test report 2, exploring 3, no visible effect): wrong dates sent in parallel that were already waiting on the episode's row still add to the count after the lock (9 after 12 parallel tries); the lock happens at the fifth and a Resend resets it. Cap it with `least(…, max)` if anyone reads the column.
  - **From S16 verification 1 (minor; [verify.md](sessions/S16-jobs-reminders/verify.md)):**
    - **A Resend can hand out an already-locked link (race, fails closed):** a fifth wrong date that lands while the Resend's messages go also locks the new link (`FailInviteDob` locks every live link), and `settle` resets only the count. Fix: in `invite.settle` (First/Again) also clear the new link's `locked_at` and `failed_dob_attempts`.
    - **A reminder link made just after a lock comes out unlocked (race, negligible):** it goes only to the patient's contacts, and one wrong try re-locks it. A root fix is one `episodes.dob_locked_at` read by the link checks.
    - **QA "run as of":** `qaRunJobs` should use `context.WithoutCancel` (a closed tab can leave a reminder counted, not sent); a job's lease and backoff are taken from the "as of" time, so a job failing in a "+7 days" run waits for that real day.
    - **`GET /api/qa/jobs` says the timer is on for staff-api and patient-api** (`cfg.JobsTimer`, not whether this process runs it). For S17: pass the effective value.
    - **The staff "Last sent …" shows the newest reminder's time** (`GetEpisodeInvite` counts reminder links). Cosmetic.
    - **If `settle` fails after the messages went**, the note says "not sent" and a first invite doesn't start the follow-up (a database failure; S14's pattern).
    - **J7 and J8 flake:** their made-up mobiles are one of 1,000 (`07700 900nnn`) and the local database has texts to 177 of them, so "exactly one text" fails about one run in six. Filter by time or link, or widen the range.
    - **Cleanups:** a `settings.ForHospital(org, hospital)` helper for the decode-and-combine done in three places; one `FailLinkDob` call in `signinDob`; drop `invite.Sender.now()`.
  - **Cosmetic (S16 test report 1):** double-clicking **Run jobs** sends two requests (harmless: the second finds nothing due); the captured messages and automatic General notes show the real time, not the "as of" time, while `not_responding_at` holds the "as of" time (a test helper's quirk); each staff episode view writes two audit rows (React StrictMode in `make dev`, older than S16: see S11).
    - **`AccountsForSignin` / `AccountHasContact` match `mobile = $1 OR email = $1` without `<> ''`**, so the partial indexes may not be used under a generic plan. Add the guards as `FindAccountForRecord` does.
    - **`signinDob` picks the account before locking the link**: a contact change confirmed in that instant could still let the old contact's link sign in. Tiny window; re-check inside the transaction.
  - **On a shared phone or inbox, "your contact details were changed/added" notices reach the other person too** (S15 test report 3, exploring 5): expected with shared contacts; noted only.
  - **Invite texts don't name the patient** (S15 test report 2, exploring 10): on a shared phone a parent can't tell which twin's invite is which until after the date of birth (the home then says whose). A privacy trade-off; noted only.
  - **Emails must be plain ASCII** (S15 answers 7): `ü` addresses are refused, which may matter for other countries later (A-20).
  - **A surname change (marriage) keeps a separate account** (S15 answers 8, fails safe): the patient then signs in to each account separately until staff or PAT-08 offer a merge.
  - **View on a sent questionnaire shows only "Thank you, Sam"**, not the answers (S15 test report 1, exploring 7). A read-only view of what they sent would help.
  - **The patient cookie has no `Secure` flag locally** (http); it's set when `APP_URL` is https. S06 should check it on QA. *S06: the staff cookie and both sign-outs are now Secure on https too (integration test); on QA the staff cookie arrives `HttpOnly; Secure; SameSite=Lax` (checked 14 Oct).*
  - **Rahul to hand-check R-6:** suspend Trust B as Sam Superadmin; a patient's home then lists only Trust A's questionnaires; re-activate it (the tester's permissions refused Suspend).
  - **`test_audit.py`'s tooltip journey failed once** in a full `make e2e` run (S15 round 1) and passed alone and in the next full run: a hover flake to watch.
  - **No General notes entry when a patient changes their contact:** staff see the new contact on the record, and the trust's audit log has "Patient changed their contact details".
- **Patient invites and sign-in (S14, [build notes](sessions/S14-patient-invites/build-notes.md), [test report 1](sessions/S14-patient-invites/test-report-1.md)):**
  - ~~**The API accepts Send with no answers.** `POST /api/p/episodes/{eid}/submit` (and staff's on-behalf submit) doesn't check required answers: the web app keeps "Send my answers" disabled until every section is complete, but Go can't evaluate SurveyJS. **Needs C6's `evaluate` Lambda** to check on the server.~~ *Done in [S44](sessions/S44-server-checks/build-notes.md): both routes refuse (409, naming the set) while the evaluate service says a set the patient's form shows is incomplete; nothing is frozen. If the service can't be reached the send goes through as before (S41's fail-safe).*
  - **Send the full name and age only when a questionnaire uses them.** After the date of birth the HQ includes `{patientName}` (with the surname) and `{patientAge}` for every questionnaire (confirmed by Rahul, answers 2); a later refinement could send them only when the questionnaire's text or conditions use `{patientName}`/`{patientAge}`.
  - **"Entered by" stays on a set the patient changes afterwards** (by design: sticky per Question Set). Part of the set may then be the patient's own.
  - ~~**Cosmetic:** a patient opening someone else's episode address sees only the red "Episode not found." with no Poised bar or Sign out.~~ *Done in S15: inside the Poised bar, with ← Your questionnaires.*
  - **Opening a second link in the same browser doesn't end the first session on the server** (test report 2, item 2; low risk): the browser's cookie is replaced, but the first session's row stays valid until 30 minutes idle, usable only by someone who already copied that cookie. A fix: end the browser's previous session when a new one starts (the date-of-birth step can read the old cookie).
  - **Sign out ends only that browser's session** (test report 2, item 1; as intended): other sessions on the same link carry on until idle; a Resend or a lock ends them all. Rows ended by a Resend or a lock keep `ended_at` empty (refused through the link's state instead).
  - ~~**An answer changed after the session ended isn't saved, and no message says so** (test report 2, item 3).~~ *Fixed after S14 verification 1: the signed-out card names the section whose change wasn't saved, or says the answers weren't sent.*
  - **The patient's browser Back, a reload or closing the tab within about 0.6 s of typing loses that last input, silently** (S14 test report 4, X-1; minor; **Rahul, 13 Oct: skip for now, an edge case**, answers.md item 5). Opening a section isn't a history entry, so Back leaves the page; the waiting save is sent only by React's unmount cleanup, which doesn't run when the page unloads. **Suggested fix:** on `pagehide` (and `visibilitychange` to hidden), send the waiting save with `fetch(…, { keepalive: true })`. Staff's on-behalf form is unaffected (Back there is an in-app route change).
  - **A section with no required questions shows COMPLETE ("1 of 1 sections complete") before anything is answered**, and **Send my answers** is enabled (S14 test report 4, exploring 1): it follows from "nothing is required", but a patient may read COMPLETE as "done".
  - **While typing, the status says "Saved" until the 600 ms autosave fires** (S14 test report 4, exploring 2): no sign the latest keystrokes are still waiting. Showing "Saving…" (or "Not saved yet") from the first keystroke would help, and matters for X-1.
  - **A Resend whose messages went but whose settle step failed** (a database error in `settleInviteLink`; S14 verification 2) answers 500 and the notes say "No invite sent: something went wrong", though the patient got a working link and the older links weren't revoked. Rare; pressing Resend again puts it right.
  - **The journeys reuse made-up mobiles** (J3's fixed `+447700900123`; `made_up_mobile` picks from 1000) while `sent_messages` keeps growing in the dev database, so a count such as `to_have_count(1)` could one day see an old message (S14 verification 2; not seen yet).
  - **`loadForm` returns ok for an episode that isn't the caller's**, and each caller checks ownership itself (`patient.go`). Correct and tested today, but fragile for the next caller: pass the owner check into `loadForm` (S14 verification 2).
  - **The "Not saved" box doesn't survive a reload** (S14 test report 3, item 1): reloading the signed-out page after a refused change shows the plain "You've been signed out", and the hospital's name leaves the top bar. Acceptable: the patient has seen the box, and the reload starts a page that knows nothing about the old session.
  - **Cosmetic:** the section's name in the "Not saved" box ("About you") is plain text; the test plan showed it in bold (S14 test report 3, item 2).
  - **The patient's `{patientAge}` and the clinician views can disagree around a birthday** (S14 verification 1): the patient's age is worked out in Go on the hospital's date, the clinician views (`ageFrom`) on the browser's local date, so a condition such as `{patientAge} >= 70` can differ for a few hours.
  - **`/api/qa/messages?to=` treats `%` and `_` as wildcards** (ILIKE; the QA tool only).
  - **A signed-in patient trying another patient's episode id is in no audit log** (by design, so it doesn't land in the other trust's log); a security log may want it later.
  - **Capture mode holds full links in plain text** (`sent_messages`, `/qa/messages`): S17 must make sure capture can never run in a real deployment. *S15 adds the unauthenticated `DELETE /api/qa/rate-limits` (capture only); when real sending lands, S17 should add a router test that `/api/qa/messages` and `/api/qa/rate-limits` are 404 unless capture is on (S15 verification 1).*
  - **The date-of-birth boxes are fixed in day, month, year order, with the example "27 3 1985"** (`InviteLink.tsx`, and Go's error text; S14 verification 3; A-20). The boxes are labelled, so nothing is misread, and only the UK runs today. Before a second country, take the order and the example from the deployment's locale.
  - **The right date of birth resets the wrong-try count** (a builder decision), so someone holding a link gets 4 more guesses each time the real patient signs in (S14 verification 3). That's slow to exploit; a per-link rate limit would close it.
  - **Two Resends that cross:** the slower one's messages can arrive after the newer one's, with a link already revoked, so the newest-looking text says "This link doesn't work" (S14 verification 3; rare; Resend again fixes it). S16's jobs could send in order.
  - **The on-behalf form's unmount save ignores its result** (`PatientHQ.tsx`, the SetForm cleanup): staff who leave through the top bar within 0.6 s of typing, and whose save then fails (409 or 500), aren't told. ← Episode and Sign out do report it (S14 verification 3).
  - **A patient session opens every episode of that patient** (as designed and tested): a lock or Resend on episode B's link doesn't end a session opened through episode A's link (S14 verification 3). Revisit with S15's patient home. *S15: a session is now the account's, so it opens every joined record's episodes in every trust; it still ends only with the link it was opened with.*
- **Patient records (S13, [build notes](sessions/S13-patient-records/build-notes.md)):**
  - **Nothing edits a patient record or an episode's hospital number after Create.** Patients update their own contacts in S15 (PAT-10); staff editing (and who may) isn't planned yet.
  - **No merging of duplicate records:** "Create anyway" can make two records for one person, and a record created without an NHS number never gains one by linking.
  - **NHS numbers are shown as 10 digits,** not the usual 3-3-4 spacing (a display format per scheme in `internal/nationalid` would do it).
  - **The CSV's Patients column (S11) still has names only;** the screen now shows "Name (NHS number)".
  ~~- **For Rahul to decide: guessing a date of birth reveals a record (by design).** An NHS-number **mismatch** (409) tells a clinician the trust holds that NHS number; trying dates of birth until one matches then **links silently**, and the episode and patient pages show the trust's record (first name, mobile, email). Likewise name + date of birth + a guessed mobile links and shows the stored email. Every try is in the audit log ("Created an episode", refused 409), and a success creates a real episode. **Suggested follow-up:** a per-user limit on mismatches (e.g. 5 an hour, then refuse and alert the trust's admins), or an audit alert on repeated mismatches. (S13 test report 1, item 3.)~~ *Decided 24 Oct: leave as is.*
  - **Rapid clicks on Create episode can send several requests** (three synthetic clicks in one tick sent three POSTs; a real double-click sent one). With an NHS number the unique index refuses the extras; without one, two records could be made. Disable the button synchronously on the first click (`NewEpisodePage.tsx`). Low risk. (Test report 1, item 4.)
  - **Cosmetic (test report 1):** the Audit screen's Patient box placeholder says "Name or hospital number" though the NHS number works too (`AuditPage.tsx`). *(The patient page's Episodes highlight and the "not found" page's ← Episodes link were fixed after test report 2.)*
  - **Change patient also empties a hospital number staff typed themselves** (test report 2, item 2), not only one filled in from the chosen patient. The safe side of the round 1 fix; keep a typed one if it matters (`NewEpisodePage.tsx`, `changePatient`).
  - **The New episode search table has no visible "Patients found" heading** (it's the table's accessible name only). Cosmetic (test report 2).
  - **Found by S13's test report 3** (cosmetic; [test-report-3.md](sessions/S13-patient-records/test-report-3.md)):
    - **A patient chosen from the search isn't kept in the address,** so a reload drops the choice; one chosen from the patient page (`?patient=`) survives a reload. Consistent with "Change patient forgets the patient"; put `?patient=` on Choose too if wanted.
    - **`…/episodes/new?patient=<a patient not at this hospital>`** shows "Patient not found." at the bottom, above Create episode, easy to miss on a short screen; show it at the top (and drop the parameter).
    - **Cancel on New episode always goes to Episodes,** even when it was opened from a patient's page; returning there might be expected.
  - **Found by S13's verification** (minor; [verify.md](sessions/S13-patient-records/verify.md)):
    - **The `?patient=` load has no stale guard** (`NewEpisodePage.tsx`): Change patient clicked before it answers is undone by the late answer (the card shows again, so it's visible).
    - **Two staff creating the same patient without an NHS number at the same moment make two records** (`resolvePatient`): only the NHS number has a unique index. An advisory lock on (trust, date of birth) would serialise them.
    - **Name length counts bytes, not characters** (`patients.go`, `details`): non-Latin names are refused early (A-20).
    - **`TooBroad` says "an " + the identifier's label** (`patient.go`): wrong for another country's label (A-20); reword.
    - **The patient search ORs three conditions** (`patients.sql`, `SearchPatients`), so it can't use its indexes; a UNION of three indexed branches before a large trust.
    - **The Audit filter compares `national_id` without its type** (`audit.sql`, `MatchAuditPatients`); harmless with one scheme per deployment.
- **QA on AWS (S06, [test report 1](sessions/S06-aws-qa-stack/test-report-1.md)):**
  - ~~**QA is open to anyone who has its address until S12 (Rahul, 14 Oct: leave it; keep the URL private meanwhile).**~~ *Closed by S12 (14 Oct; deployed to QA by hand, tested and verified 14 Oct): Cognito sign-in, no dev login on AWS, the tools for platform admins only, Amplify's security headers.* Before S12, with no sign-in:
    - `GET /api/dev/users` lists every account, and `POST /api/dev/login` signs in as any of them, the superadmin included;
    - the captured messages (`/qa/messages`, `GET /api/qa/messages`) list every text and email, with live `/i/`, `/s/` and `/v/` links;
    - **Reset sign-in limits** undoes the 5 tries;
    - `/qa/jobs` runs the jobs or moves the clock;
    - the web app has no security headers, so it can be framed by another site.

    **S12 closes all of it:**
    - Cognito replaces the dev login;
    - the QA tool pages (captured messages, `/qa/jobs`, the rate-limit reset, `/api/qa/client`) are only for a signed-in platform admin;
    - Amplify custom headers add CSP `frame-ancestors`/`X-Frame-Options`, HSTS and `X-Content-Type-Options` ([S12 answers](sessions/S12-cognito-signin/answers.md) item 3).

    The data is made up.
  - ~~**An invited staff member who hasn't signed in yet is in the dev login's list**, and clicking them counts as their first sign-in (exploring 3; S09's design). It goes with the dev login in S12.~~ *Gone on QA with the dev login (S12); local only now.*
  - **Signing in from a pasted deep link lands on Episodes**, not the page asked for (exploring 6; older than S06). The login page could take a `?next=` path, kept to the app's own addresses.
  - **Reloading the patient's questionnaire part-way through a set goes back to the set list**, not the page they were on (exploring 7; older). The answers and the session are kept, and Continue reopens the set.
  - **The API Gateway address bypasses the rate limit's hop count:** a direct call to `https://<api id>.execute-api.<region>.amazonaws.com` with a made-up `X-Forwarded-For` of two or more addresses picks the one the caller chose (see S15's "Still open (S06)" above). Fix with the API reachable only through Amplify, or a secret header only the rewrite adds (Amplify can't add one today).
  - **The captured messages' "To" box has no label of its own** (its accessible name is the placeholder; exploring 9, cosmetic, older).
  - **From S06's verification, 14 Oct** (minor; details in [S06 verify.md](sessions/S06-aws-qa-stack/verify.md)):
    - **The `execute-api` bypass above must be closed before real patients** (C10 at the latest); add it to a brief (S07 or S12) when it fits.
    - **`FORWARDED_HOPS` isn't required under `CONFIG_STRICT` on Lambda** (`config.go`): the CDK always sets it (and a CDK test checks it), but strict mode would catch a stack that didn't.
    - **Docs:** CLAUDE.md's requirements line doesn't say `make test` now needs Python 3.12 (for the CDK tests); `infra/requirements.txt` mentions a `make infra-setup` target that doesn't exist.
    - **`make aws-setup` passes the Neon URL on the command line** (`aws ssm put-parameter --value`), briefly visible in the process list; `--cli-input-json` from a 0600 file would avoid it.
    - **Nits:** the token secret's name is CDK-generated (`TokenSecret…`, tagged `project=poised`); `serve.onLambda` and `config.Load` both test `AWS_LAMBDA_FUNCTION_NAME`.
- **The pipeline (S07, 14 Oct):**
  - **The idle-cost check is due 21 Oct 2026** (plan F4 Step 4): Rahul reads Cost Explorer for the week (tag `poised-env` = `uk-qa`, plus CodePipeline, CodeBuild and S3 for the pipeline) and records the monthly figure in F4's Status. Target: under £1/month for QA, excluding build minutes.
  - **The E2E JUnit report labels every journey `[chromium]`** (S07 test report 1, exploring 3): the patient journeys run on WebKit through the `phone` fixture (`e2e/conftest.py`), but `junit.xml` names only the page's browser, so it can't show which ran on WebKit. Tag the phone journeys (e.g. a `[webkit]` marker or a name suffix) if the report is ever read by machine.
  - **The pipeline's CodeBuild projects aren't named `poised…`** (S07 test report 1, exploring 4): CDK names them `PipelineBuildSynthCdkBuildP-…`, `PipelineukqaE2E…` and so on (only `poised-selfupdate` is). The runbook says how to find them. Giving each `CodeBuildStep` a `project_name` (`poised-synth`, `poised-<env>-e2e`, …) would make them easy to spot in a shared account.
  - **The journeys' test data is the UK's:** J3, J7, J8 and the patient-records journey type a UK mobile (`07700 900…`) or expect a UK date ("17 May 1980"), so in another country's QA they fail at those lines (seen in S07's us-east-1 proof, where J3 passed once given a US mobile and "May 17, 1980"). Before a second country's pipeline stage, make them read the phone country and locale from `GET /api/config` (e.g. a made-up number per country in `e2e/support.py`).
  - **From S07's verification (14 Oct):**
    - **Only one account:** the pipeline can deploy only to environments in its own account (`cross_account_keys=False`, and the Database-and-web and E2E roles live in the pipeline's account). An environment in another account needs `cross_account_keys=True` (a KMS key, about $1 a month) and cross-account roles for those two steps. Decide this before the first environment outside account 026090536258.
    - **Migrations run after the new Lambdas are live** (Database-and-web is a `post` step), so a push with a migration plus code that needs it can give QA a minute or two of 500s. For C10, run goose as a `pre` step and keep migrations expand-then-contract.
    - **Every environment gets the demo seed and the journeys** (nothing checks `stage`), so C10 must limit them to QA, or fail synth for a Training or Production entry, before adding those entries.
    - **Administrator rights in a shared account:** Poised's CDK bootstrap gives CloudFormation `AdministratorAccess` (`aws-setup.sh`), so any commit on `master` can create anything in the account. The self-mutation role may also assume any CDK bootstrap deploy or publishing role in the account, other projects' included: CDK's default condition matches by tag, not by qualifier. Before go-live (C10), give Poised its own account(s), or a scoped `--cloudformation-execution-policies` plus a permissions boundary.
    - **The Database-and-web role may deploy to any Amplify app** in its account and region (`apps/*`). Scope it to the WebStack's app.
- **Staff sign-in with Cognito (S12, 14 Oct):**
  - **Cognito's own email sends about 50 a day per pool** (invitations, password resets), from `no-reply@verificationemail.com`. Enough for QA and a demo; **a trust's onboarding needs SES** (a verified domain, out of the sandbox) as the pool's email (`UserPoolEmail.with_ses`), with Preopsis's own From address. Do it with S17's SES or before the first customer (C10).
  - **The managed login looks like Cognito's**, not Preopsis's (`CfnManagedLoginBranding` with Cognito's values). Add the logo and colours before a demo, in CDK (the branding's settings JSON). The logo and colours exist since 20 Oct: [brand/](brand/README.md).
  - **No adaptive authentication or compromised-password checks:** those are the Plus plan's (about $0.02 per active user, no free tier). Essentials still locks an account for a while after repeated wrong passwords. Decide with C10's security review.
  - ~~**The staff session cookie lasts 12 hours and Sign out only clears it in that browser.**~~ **Fixed in S63:** a staff session is a `staff_sessions` row, the cookie carries a random token, and 30 minutes idle / 12 hours at most apply. A copied cookie dies with the row.
  - **Training and Production stages have no test users**, so the pipeline's journeys couldn't sign in there (the E2E step fetches test users on QA only). Settle with S07 verification's "every environment gets the demo seed and the journeys" item, before adding those entries (C10).
  - **Two journeys run only locally** (`test_staff.py`, `test_j6_onboarding.py`, marked `dev_login`): they sign in as people they've just invited, and on QA that person's temporary password is in Cognito's email. Their API paths are covered by the integration tests on every push; the invite email itself is Rahul's hand check.
  - **Each authenticator code works once**, so a tester and the pipeline signing in as the same test user in the same 30 seconds can see "Invalid or expired code"; the journeys retry once with the next code, a tester just waits for it.
  - ~~**Another open tab keeps showing patient names after a sign-out in a different tab**~~ (S12 test report 2, exploring 1). **Fixed in S63:** any 401 from the staff API empties the page and goes to `/login`, and Sign out tells the other tabs over a `BroadcastChannel` so they do the same.
  - **Hand re-check (S12 test report 1, finding 3; S11/S15 tools, not S12):** the tester's automation couldn't make the captured-messages **To** filter or the Audit **Who** filter narrow the list (setting the value by script, then Show); typed and submitted by hand, the messages filter did narrow. Probably the automation and React's controlled inputs, but Rahul should try both filters by hand once on QA (as Sam: `/qa/messages`, To = a patient's email; as Ada: Audit, Who = Cara Clinician). The journeys (J7, J8, the audit journey) use both filters and pass, locally and on QA.
  - **Accounts in QA's database with no Cognito user** (e.g. the "Zoe E2E" invitees left by S06–S07's journeys) can't sign in until they're invited again: **Resend invite** creates the Cognito user when it's missing.
  - **From S12's verification, 14 Oct** (all Minor; details and line numbers in [S12 verify.md](sessions/S12-cognito-signin/verify.md)):
    - ~~**A failure after a successful callback leaves the Poised session alive**~~ **Fixed in S63:** `AuthCallback.tsx` posts `/api/logout` in its `catch` before `refuseSignIn`.
    - ~~**Sign-out skips Cognito's `/logout` when the config failed to load**~~ **Fixed in S63:** `signOut` loads the config again when it isn't there (`configLoaded()`), so it never assumes the dev login.
    - ~~**Every OAuth error from the token endpoint is "sign in again", unlogged**~~ **Fixed in S63:** only `invalid_grant` is `ErrCode`; any other error comes back naming the OAuth code, so `serverError` logs it and the person is told it's a fault of ours.
    - ~~**The email fallback re-links an account that already has another `cognito_sub`, silently**~~ **Fixed in S63:** it is refused (403 "There's a problem with your Preopsis account…") and logged with the account id; `SetCognitoSub` only writes where the column is NULL. **The cost: a pool re-created with the same emails locks everyone out**, because each account still names the old pool's user. The runbook line is one statement against that stage's database — `UPDATE users SET cognito_sub = NULL WHERE lower(email) = lower('…');` — after which the next sign-in links the new pool's user. Nothing in the app clears it (a platform admin's button is a candidate for S65).
    - **JWKS holds its lock across the fetch** (`cognito/idtoken.go`): reachable only after a successful code exchange, so one slow fetch delays at most the sign-ins happening at that moment. ~~**and a failed fetch isn't rate-limited**~~ **Fixed in S63:** `fetched` is set whether the fetch worked or not, and the failure is answered to callers until the next attempt is allowed.
    - **`cmd/qa-users setup` saves to SSM only at the end**, so a failure part-way loses the new secrets of users already re-made, and the next run keeps their stale ones. Save after each user.
    - **`make aws-platform-admin` for an email that already has a Poised account makes no pool user**, so that person can't sign in on AWS; it reports success.
    - **The pipeline's Cognito admin actions rely on `aws:ResourceTag/poised-env`** (Cognito's ABAC is "Partial" in its IAM docs): proven only by the first pipeline run (H-3).
    - **Nits:** `serve.go`'s comment still says `COGNITO_*`; `config/config_test.go` isn't gofmt-clean; the same `signOut(…)` call is in four places; `infra/scripts/lib.sh` became executable.
- **From S17 (jobs and real messaging on AWS, 14 Oct):**
  - **Before a real trust, in the demo account:**
    - SES production access, and a domain to send from. Until then QA's emails come "from" Rahul's Gmail address through SES and may land in spam.
    - SMS production access.
    - **Registration of the UK sender ID PREOPSIS** (POISED until 20 Oct): the UK form in the End User Messaging console (company details), or a sender ID of the trust's.
    - Raising the **$1 monthly SMS spend limit** (a support request; about 20 UK texts a month).
  - **A real undelivered text can't be tested in the UK sandbox.** AWS's SMS simulator numbers are American, which PAT-11 refuses, and QA sends to no unverified number. The path is covered by Go tests (`delivery`, the jobs Lambda's handler) and needs a check in production.
  - **The protect configuration's country list is AWS's on 14 Oct** (`infra/sms_countries.py`). A country AWS adds later is allowed until it's added there (CloudFormation drift shows it). Go's PAT-11 check still refuses it.
  - **The invite is still sent in the Create request,** not from a job. With real sending, a slow SES or SMS call slows Create; a refused send is noted and shown as undelivered, and isn't retried.
  - **Undelivered sign-in links and contact-change messages** count for the alarm but aren't shown anywhere: they belong to no episode.
  - **Cosmetic, from S17's test reports (S16's wording and behaviour):**
    - **The Run jobs summary can count more results than jobs**, e.g. "Ran 17 jobs …: 14 reminders sent, 17 marked 'not responding'". One follow-up can do both when "as of" jumps 7 days. Say "17 episodes checked" instead.
    - **The invite card's "Last sent" moves on when a reminder goes** (it shows the newest link's time), though it sits under "Patient's invite" and reads as the invite's own time. Say "Last message sent …", or show the invite's time.
  - **The jobs Lambda (`cmd/jobs`) logs nothing on a run with no due jobs** (S17 test report 1). Only Lambda's own START/END lines show it ran, and `/qa/jobs`'s last run shows it on QA. Log one line per run if a run's absence ever needs proving from the logs.
  - **From S17 verification 1 (15 Oct, minor; [verify.md](sessions/S17-aws-messaging-jobs/verify.md)):**
    1. **The "no retries" comments are wrong about Lambda:** the schedule and SNS invoke the jobs Lambda asynchronously, and with no EventInvokeConfig Lambda retries a failed run twice (`infra/api_stack.py` "A failed run isn't retried"; `delivery.go`'s "SNS tries again" is really Lambda's retry). Harmless (S16's lease makes runs overlap-safe), but correct the comments or set `retry_attempts`/`max_event_age` explicitly, keeping the SNS path's retries.
    2. **`make test-recipients` stores the list unchecked** (`infra/scripts/test-recipients.sh`): one entry Go refuses (a mobile with spaces, `07700…`) stops all three QA Lambdas at start-up. Validate it in the script first.
    3. **The `episode_messages` row is written after the send and a failed insert is only logged** (`invite.Sender.record`): a later bounce for that message is then dropped as "not an episode's". Record first, or return the error.
    4. **A repeated delivery event logs `DELIVERY_FAILED` again** (`delivery.Record`, "already noted"), so the alarm can re-fire for one message. Log repeats without the marker.
    5. **An unreadable failure event isn't counted by the alarm** (`delivery.HandleSNS` logs `delivery: …` without the marker).
    6. **The badge says "Invite not delivered" when only a reminder failed**, and shows in statuses without the invite card (no box or Resend there). Cosmetic: "Message not delivered".
    7. **The sending grants are account-wide** (`sms-voice:SendTextMessage` on the account's sms-voice resources; `ses:SendEmail` on `identity/*`). Narrow them to the configuration set, sender ID and SES identity before the account holds anything else (re-test the builder's simulator note now that POISED exists).
    8. **`POST /api/p/signin` answers 202 for any send failure**, including a database failure making the link, which gets no alarm. Consider the marker for non-AWS failures too.
    9. **Nits:** `serve/lambda.go`'s imports aren't gofmt-sorted; `undelivered.ts` repeats `delivery.Note`'s wording (the API could return the sentence); `serve.senders` loads the AWS config twice per cold start; `TestRecipients.allowed` re-normalises what config already did.
    10. **J3 flaked once** in a full `make e2e` (`test_j3_patient.py:74`, "In progress" after "All sections"); it passed 3 of 3 alone. Watch it.
  - **From the S18 build (20 Oct, minor; [build notes](sessions/S18-episode-forms/build-notes.md)):**
    1. **J7 (and J8, in the S18 verification) flake on a well-used local database:** it picks a random mobile among 1,000 (`07700 900000`–`999`) and expects exactly one captured text to it, but earlier runs have used most numbers (2,271 captured messages locally). It passed on a re-run. Give it a mobile unlikely to repeat, or count only messages sent after it starts.
    2. **A reminder racing a submit:** `CountReminder` and `MarkNotResponding` now check "the HQ form is still open" in a subquery, not on the row they update, so a submit committing at the same instant could let one extra reminder go. Before S18 the check was exact. *(Verifier: the reminder is sent after the count commits anyway, so the window was already there; `FOR SHARE` on the form row in the subquery would make both exact.)*
  - **From the S18 verification (20 Oct, minor; [verify.md](sessions/S18-episode-forms/verify.md)):**
    1. **The pipeline deploys the Lambdas before it migrates** (`infra/pipeline_stack.py`, `post=[db_web, e2e]`). A migration that isn't backward-compatible, like 00019, gives 500s between the two steps, and for longer if the migrate step fails. That's fine on QA; before a customer, use expand-then-contract migrations, or migrate before the deploy.
    2. **A patient save racing a submit can change the submitted answers:** `SavePatientAnswers` checks the form is open only in its `INSERT … SELECT`, and the `ON CONFLICT DO UPDATE` path doesn't re-check it. This was the same before S18. `FOR SHARE` on the form row fixes it.
    3. **Nothing in the database enforces "every episode has its HQ form",** yet every read inner-joins it, so an episode without one would vanish quietly and get no reminders. Keep every create path in one statement (S19's procedure-based create, C7/C9), or add a deferred constraint trigger.
    4. **Comment nits:**
       - 00019's header and the migration test say "the seed puts back the demo data", but the seed has no episodes;
       - `GetEpisode`'s comment says the JSON is unchanged, but it gains `hqFormId`.
    5. **The HQ-form join is copied into about 9 queries.** Consider an `episode_hq` view when C7/C9 add form kinds.
  - **From the S19 manual test (20 Oct, minor; [test-report-1.md](sessions/S19-procedures/test-report-1.md)):**
    1. **The header overflows for a whole-trust admin below about 1280 px:** at 1126 px Sign out is off-screen (Ada: Questionnaires, Episodes, Procedures, Staff, Settings, Audit). S19's Procedures link adds about 114 px, but without it Sign out would still end at about 1140 px. A menu for the trust's admin pages (Procedures, Staff, Settings, Audit) would fix it.
    2. **The New episode page's Health questionnaire select isn't searchable** (older than S19). With many published HQs (1,243 locally, from the journeys) it's hard to use; the Settings page's Default HQ select is searchable.
    3. **(Cosmetic) After Edit on a lower row of Procedures, the form's heading sits under the fixed header** (test report 4): the form scrolls into view with `block: "nearest"`, which puts its top about 17 px from the window's top, under the 56 px header. Name and the fields below are visible. A `scroll-margin-top` of the header's height on the form would fix it.
  - **From the S19 verification (21 Oct, minor; [verify.md](sessions/S19-procedures/verify.md)):**
    1. **The Procedures page's Default HQ choices come from `…/h/{hid}/published-hqs`** (which includes the hospital's own questionnaires), but the API accepts only the trust's (`PublishedQuestionnairesInOrg`). Not reachable while questionnaires can only be the trust's; fix it before hospital-only HQs can be made (list the trust-wide set, or let a hospital-only procedure take its hospital's HQ).
    2. **New episode: a procedure picked before the HQ list has loaded loses its default HQ** (`hqForProcedure` sees an empty list; the hospital's default fills in). A window of milliseconds; re-apply the pick when the HQs arrive, or enable the Procedure select only once both have loaded.
    3. **`episodes.procedure_id` and `procedures.default_questionnaire_id` are single-column FKs**, unlike the repo's composite `(org_id, …)` tenancy FKs. Go checks the trust on every write; a follow-up migration (unique `(org_id, id)` on procedures and questionnaires, then composite FKs) would make the database enforce it too.
    4. **QA push:** 00020 drops `episodes.procedure`, so as with S18 the episode routes return 500 on QA between the Lambda deploy and the migrate step.
- **Incumbent import:**
  - Conditions that cross Question Sets on pages and questions are still dropped with a warning.
  - The incumbent has no Question Set-level conditions to import.

## 4. Not started: Must

| Area | Requirements | Notes |
| --- | --- | --- |
| Versions | LCY-01, 02, 06, 07 | Draft → In review → Approved → Published → Retired. Published versions are read-only, with "Create new version" that keeps stable IDs. |
| Review, sign-off, publish | SGN-01, 02, 04, 05 | The approver must not be an editor of that version. Publishing must be blocked by logic problems and failing test cases. Both checks already exist in the editor and preview. |
| Duplicate questionnaire | FRM-05 | |
| Code library screen | COD-01, 02, 04, 05 | Today codes can only be picked inside disclosures. |
| Export and import between installations | EXP-01, 02, 03 | One file with all codes, and promotion from QA to Training to Production. |
| Audit trail | AUD-01 | |
| Accessibility check | PX-02 (WCAG 2.2 AA) | SurveyJS mostly covers it, but nobody has verified it. |
| Answers recorded against a version | OUT-03 | Needed once real patients fill in forms. |

## 5. Not started: Should

- **Outputs:**
  - an all-outputs screen (CLN-13)
  - outputs from combinations of answers (CLN-04)
  - outputs limited by a condition on the answer (CLN-03)
- **Panels:** Allergies (PNL-05), and library items: saved groups (PNL-06).
- **Versions:** compare (LCY-08) and retire (LCY-09).
- **Reviews and reports:**
  - reviewer comments on items (SGN-03)
  - reports: outputs across questionnaires, where a code is used, and options with no output (RPT-01/02/03)
- **Hospitals:** master templates and adopting their updates (TEN-03/04), and per-hospital settings (TEN-05).
- **Respondent experience:**
  - print or PDF with outputs (EXP-06)
  - the review view (VEW-03)
  - resuming later (PX-05)
  - pre-filling answers (PX-06)
  - hospital branding (PX-07)
- **Validated scoring tools** (PNL-07, Could): STOP-BANG, PHQ-9 and others, with locked wording.

### From S48's verification 1 (6 Nov; [verify.md](sessions/S48-dasi-prisma-apfel/verify.md); minor, none blocking)

- **A rename relabels every existing form** (`ListAssessmentForms` reads `q.name`, which the upsert changes). *Rahul, 7 Nov: each form keeps its own version's name; in S49's brief.*
- **A matching retired version is reused without being published again,** so after a rollback new forms sit on a "retired" version while a version no build serves stays "published". Harmless while nothing picks an assessment version by status.
- **Apfel's score has no `clinicianOnly`** (`ready.ts` `apfelClinicianPart`), unlike the other ready-made scores. No effect today (assessment content only); add it for consistency.
- **`itemsOf` guesses the assessment from its content's keys** (`packages/clinical/src/assessments.ts`); pass the row's `assessment` id instead before a variant shares another's keys.
- **The pre-fill's two caches rely on object identity** (web `hqParts` keeps `from.hq` stable for clinical's `WeakMap`); a spread of `from.hq` would silently bring back the per-keystroke cost.
- **A stray blank line** in `AssessmentsPanel.tsx` where the sex note was.

### From S60's test report 2 (15 Dec; cosmetic, nothing failed)

- **The procedure form's Care pathway menu and a step's Questionnaire menu can't be filtered by
  typing**, while the step's Video or leaflet menu and the episode form's Procedure menu can (Mantine
  `searchable`). With ~35 pathways locally — nearly all e2e leftovers — the list has to be scrolled.
  The same note as S40's E-8 and S46's: worth doing to all of them at once.
- **"Follow-up questionnaires stopped / started again" stays in the General notes** while the panel's
  own words no longer say "follow-up" (§2, 15 Dec). The notes are a record and nothing in them is
  wrong, but a trust reading a pre-operative-only pathway's history will see the word.
- **`make seed` never removes a trust's own questionnaires**, so check-ins left by earlier manual
  rounds keep appearing in a step's Questionnaire menu. Expected, but it means a test plan can't say
  "there are none published yet".
- **The whole-trust audit CSV can outlast the journeys' 120-second read** (`e2e/support.py`'s
  `stream_find`, `test_audit.py::test_another_trusts_admin_sees_nothing_of_trust_a`). On a
  long-lived local database Trust A's audit log holds every row every journey has ever written, and
  at the end of a full `make e2e` the read times out; the same file passes on its own in 83 s. It is
  the local database, not the export (nothing has changed in it since S11), but if a real trust's log
  grows the same way the export wants a date range by default or a streamed download with no
  server-side limit. The same flake was seen in S60 fix round 1 without a cause.

### From S60's test report 1 (15 Dec; minor, not S60's)

- **A backlog of auto-archives fills one job run.** `ClaimDueJob` puts the auto-archives first on
  purpose (S22 test report 1, F-2) and `maxPerRun` is 500, so where 500 or more are due in one run
  nothing else — reminders, PROMs messages, pathway tasks — runs until the next one. In production the
  runs are minutes apart, so it heals itself; locally one QA run as of a far-future date makes every
  idle episode archive-due at once (477 of them here), which is enough to starve the rest of that run.
  It was found as a **J8 failure that passes as soon as the jobs are run twice** (S60 fix round 1).
- **Dates in the General notes are written ISO-style** ("Planned procedure date set to 2027-02-13",
  `httpapi/episodes.go`'s `changes`, since S19), while the rest of the app writes 13/02/2027. Writing
  them as the app writes them elsewhere means a locale, which lives only in config (A-20), so it is a
  change of its own and touches every episode's history.

### From S63's test report 1 (23 Dec; all 20 cases passed, this came from exploring)

- **A dead session found on a *fresh page load* leaves the staff URL in the address bar.** Sign in in two
  browsers, end the session in the first (Sign out, Sign out everywhere, or losing the last access), then
  **reload** the second: the page is the sign-in page with the right line ("Your session has expired. Please
  sign in again."), but the address bar still reads `…/o/<trust>/h/<hospital>/episodes/<id>`. The
  already-open-tab path does land on `/login`. Cosmetic: no patient details are shown and the ids are
  UUIDs, and signing in there opens the page normally, so nothing was changed for it. **Part of the cause
  was found at S63's verification 1 (F-3) and fixed:** `AuthProvider`'s own `catch` used to run
  `navigate("/login", { replace: true })` for a 401 that `api.ts` had already dealt with
  (`staffUnauthorized` → `leaveForLogin` → `window.location.replace("/login")`), so two navigations
  raced; the client-side one has gone, and `lib/api` now owns leaving. What that race provably swallowed
  was the **line** saying why (a journey with a slow `/login` load pins it). The **address bar** itself
  couldn't be reproduced on a Mac afterwards — every fresh load ends on `/login` — so if a tester sees it
  again, watch the sequence in DevTools and say which navigation is missing.

### From S63's verification 2 (23 Dec; all minor, none of them stopped the verdict)

- **The `session.end_all` audit row doesn't say who was signed out.** It records the admin, the trust and
  the route pattern, so the log reads "Signed a staff member out everywhere" with no name — the audit entry
  (`httpapi/audit.go`'s `auditEntry`) has somewhere for patients, episodes and a document template (S55's
  `audit_log.document_template_id`), but nothing for a staff member. The brief asked only that it be
  audited, and no other staff-management action is audited at all, so nothing was changed. If staff actions
  are ever audited properly (S65's support access is the likely moment), give the row a target user.
- **The testers' jobs page keeps a staff session alive on AWS.** `features/qa/ScheduledJobs.tsx` polls
  `GET /api/qa/jobs/clock` every 15 seconds, and off the dev login (`qaTool`) that goes through
  `requireUser`, which touches `staff_sessions.last_seen_at`. So a platform admin who leaves `/qa/jobs`
  open never reaches the 30-minute idle limit, only the 12-hour one. It is their own browser and bounded
  by `auth.StaffLife`; worth a `no-store`-style exemption (a "don't touch the session" wrapper) if the
  tools ever go anywhere a ward computer can reach.
- **A staff request the caller abandons during `requireUser` is now logged as a 500.** The session query
  fails with `context.Canceled`, which isn't `pgx.ErrNoRows`, so `serverError` logs "staff session:
  context canceled" and answers 500 to nobody. Before S63 there was no query there, and `audited`'s own
  499 ("Cancelled") covered it. Nothing is read or written, so it is log noise only; if it shows up on
  AWS, treat a cancelled context in `requireUser` as 499 the way `auditStatus` does.

### From S62 (22 Dec; the walkthrough's cosmetic leftovers, not built)

- **The library's disclosures need a clinician's yes before go-live** (made up; [S62's brief](sessions/S62-walkthrough-fixes/brief.md)), above all "any regular medicine holds auto-triage", which sends most older patients to a person.
- **Built in S67** (the card lists the suggested ASA from the patient's own answers): ~~The auto-triage card says why the patient was moved on, not what they answered.~~
- **Built in S67** (the tab reads "Clinician's summary" until a Question Set is validated): ~~The POA Summary's first tab reads "Validated summary" for an auto-triaged episode too; the note under it says nobody validated it.~~
- **Built in S67** (patients read "Your health today", "Your hip" and "Your knee"; staff still see the official name): ~~Patients see the questionnaire's own name ("EQ-5D-5L").~~
- **Built in S67** (the option reads "With the HQ"): ~~Pathway editor: "With the HQ (before the operation)" is cut short in its box.~~
- **Built in S67** (past 30 days before the planned date the admission form warns, and the move still goes through): ~~Admitting a patient months before the planned date gives no warning.~~
- **Built in S67** (the gap is 10 pt, held against the font's own metrics by a unit test): ~~The PDF title's rule touches the tail of a "y".~~

### From S62's test report 1 (22 Dec; all 18 cases passed, these came from exploring)

- **"No ASA grade" can't be chosen on a disclosure that has no code.** S62's new warning tells the author
  to "choose No ASA grade if the answer doesn't matter", but `OutputEditor` draws that radio inside the
  ASA-guide box, which is hidden while the disclosure has no SNOMED or ICD-10 code — so an author who
  follows the warning literally has to add a code first. The editor behaved this way before S62; S62's
  wording is what points at it. A small fix: draw the radio whether or not there is a code.
- **An out-of-range number is reported as a missing answer** (cosmetic). On the clinician's Validate, a
  height of 29 shows "Please enter a number at least 30 and at most 250." on the question while the banner
  above reads "Some required questions have no answer yet." SurveyJS reports both as `hasErrors`, so
  telling them apart means reading each question's error kind.
- **The episode page fetches four things twice** on one load (`/episodes/{id}`, `…/hq`, `…/tasks`,
  `…/information`; all 200, no errors). Almost certainly React 18's StrictMode double-effect in dev —
  confirm against the production build before changing anything.

### From S62's test report 2 (22 Dec; the retest passed every case, these came from exploring)

- **The Rules page can name a question by its title from a moment ago** (cosmetic). Renaming a Yes/No
  question and opening **Rules** straight away showed the unweighed-question warning naming "Yes / No
  question"; the Publish window and a later visit both named the new title. It settles on its own, so it
  is a stale read of the draft, not a wrong warning.
- **The editor's Add content row greys the BMI block with no reason.** On a page with neither a height
  nor a weight question the **BMI** button is disabled and nothing says why, so an author can't tell it
  from a block that is broken. Not S62's (the block predates it); a tooltip would do.
- **The patient's old invite link is a dead end once the HQ is sent.** Opening `/i/<token>` after the
  answers have gone shows "Thank you … Your answers have been sent to the hospital" with no way on to
  `/home`, so a patient who kept the first text can't reach their episode from it. The PROMs messages
  point at `/signin`, so this may be intended; worth a link either way.

### From S62's verification (22 Dec; the two findings themselves were fixed in S62)

- **`make e2e` is slow and brittle on a local database nobody ever clears.** Trust A's `audit_log` was
  **296,651 rows** on 22 Dec, so `test_audit.py`'s honest "Trust B's log never names Trust A's episode"
  check streams two whole trust exports and takes over two minutes; it timed out under the full suite
  while passing on its own. S62 raised `stream_find`'s read timeout to 600 s, which is a plaster: the
  real answers are either a `make db-reset` for the e2e database or a filtered export in that journey.

- **Edit procedure greys the two date boxes with no reason beside them** once the patient is admitted,
  while the procedure box, under its own rule, says why it is greyed. Cosmetic; S67's pile.

### From S63's builder (23 Dec; not S63's, found running the full `make e2e`)

- **More than 500 hospitals in a database and the testers' "Run jobs" button can't reach any other
  job.** Rahul's local database has **527 hospitals in 524 trusts**, left behind by every e2e run
  that creates a trust. `POST /api/qa/jobs/run` first calls `MakeAutoArchivesDue`, which makes
  **every** hospital's auto-archive due as of that moment (S22), and `ClaimDueJob` takes the
  auto-archives first (S22 test report 1, F-2) while `RunDue` stops at `maxPerRun` = 500. So one
  press answers `{"jobs":500,"autoArchives":500,"reminders":0}` and the reminder, PROMs and pathway
  jobs never run, however many times it is pressed: `test_j8_reminders.py` fails on the day-2
  reminder (1 message instead of 2), on its own in three seconds. It is **not** a failure of the
  app a hospital runs: in a real deployment nothing makes every auto-archive due at once, and the
  timer comes back minutes later for what the cap left. The answers are the same two as S62's
  verification note below — a `make db-reset` for the e2e database, or a `make seed` that clears
  the trusts e2e made. The cheapest stopgap is to exclude the auto-archives from the cap, or to
  count them separately, so the button's budget is never spent entirely on them.

### From S61's test report 2 (21 Dec; minor, not S61's)

- **`episodes.invited_at` is stamped with the real clock, not the injected one.** `invite.First`
  records the send with `now()`, while every other automatic act of the jobs — a pathway message's
  claim (`episode_step_messages.tried_at`), each General notes line — uses the runner's own clock.
  The two agree in any real run, and differ only with the local `/qa/jobs` time machine, where the
  Pathway card's HQ step read "sent 21 Dec 2026" beside a General notes line saying "Automatic on
  17/06/2027". The card can't simply read the claim row instead (a pathway send that **failed**, then
  staff's Resend invite weeks later, would then name the failed day), so putting it right means
  S14's invite path taking the clock. Cosmetic, and local only.

### From S65's test report 1 (29 Dec; none of them S65's own, which were fixed in the session)

- **Fixed 29 Dec, after S65** (every press of Show asks again): ~~Due for deletion spins for ever if Show is pressed straight after ticking "Show every archived
  episode". S64's screen. Ticking the box fetches by itself, so pressing Show as well leaves the
  page loading for ever, while `GET …/retention?all=true` answers 200 in 282 ms. Reproduced twice,
  no console error. Ticking the box alone works, which is the order the test plan uses, so it was
  found only while exploring. A stale-request or in-flight guard like the one S64 added for the
  search is the likely fix.~~
- **Fixed 29 Dec, after S65** ("Looked at the patient's HQ"; `supportActions` in `httpapi/audit.go`): ~~A support read of the patient's form is recorded in the trust's log as "Opened the patient's HQ
  to fill in for them" (S28's words for the action). Nothing is filled in — every save is refused
  and the GET pre-fills nothing — and S65 fixed the words the *page* shows, but a trust reading its
  own log still reads that Preopsis typed into their patient's questionnaire. The action's own words
  would have to say what was done, not what the route is for.~~
- **Fixed 29 Dec, after S65** (support reads the list and each template, with nothing to change): ~~Preopsis support can't open a trust's document templates. `canBuildTemplates` is S54's admin
  check for *building* them, so the page answers "Only admins can build document templates." Every
  other trust-level screen is readable to support. The templates hold no patient data and a document
  made from one is readable on the episode, so this was left as it is; making the list readable
  (read-only) is a small follow-up if Rahul wants it.~~
- **Cosmetic, from the same report:** the Episode status card is empty for support (the status is in
  the title badge and the history, but the card itself has only its heading); a suspended trust looks
  the same to support as an active one (the console's red notice doesn't follow you in); and the HQ
  card's button still reads **Validate** for support although it opens read-only, where an
  auto-triaged set says **View**.

### From S65's verification 1 (29 Dec; all minor, none fixed in the session)

- **A `HEAD` of a page Preopsis support may read is refused, and logged as an attempted change.**
  `httpapi/middleware.go`'s `inPlace` refuses on `r.Method != http.MethodGet`, and Go's `ServeMux`
  routes `HEAD` to a `GET` pattern, so `curl -I …/episodes/{eid}` as support answers 403 **and**
  writes a `support.refused` row ("Preopsis support tried to change something"). Nothing leaks — a
  refused read is the safe side, and no browser sends HEAD — but the trust's own log says we tried
  to change something when we only looked. Widening the condition to allow HEAD is a one-liner.
- **Fixed 29 Dec, after S65** (the line, "Saved" and Send the answers are gone for support; the boxes are still typeable): ~~The patient's form still says "Answers are saved as you go" one line under the card that says
  nothing is saved (`features/patient/PatientHQ.tsx`, S14's dimmed sub-line), and Send the
  answers is still offered, though its POST is refused. S65 fixed the card above it
  (`onBehalfWords`); this belongs with the rough edge already recorded — the form is still the
  patient's own component and still typeable for support.~~
- **A platform admin with a *hospital-only* membership of a trust loses support at that trust's own
  screens, while the browser still offers them.** `requireOrg` falls back to support only when
  `ListOrgMemberships` is empty, so one hospital-level row makes the trust routes use that
  (hospital-scoped) role: proved live with Sam made a clinician at Hospital A1 —
  `…/h/{A2}/episodes` 200 as support, but `…/audit`, `…/settings` and `…/staff` 403 — while
  `features/support/support.ts`'s `supportNeeded`, which is per **hospital**, marks the page
  support and draws those links. The brief reads either way ("everything in it" against "a member
  keeps that role there") and no seeded user is in this position, so it is a question for Rahul.
