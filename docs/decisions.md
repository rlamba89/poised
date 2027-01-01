# Decisions, conventions and lessons

**What this file is:** the project's memory. It replaces the Claude chat history, which doesn't travel to other machines or developers.

- **What it holds:** every decision made in the Claude sessions so far, the reason for each, Rahul's working preferences, and environment gotchas.
- **Keeping it current:** add new decisions at the top of §2 in the same format.
- **Superseded decisions:** mark them as superseded, with the date and what replaced them; never delete them.

Related:
- [CLAUDE.md](../CLAUDE.md): the short hand-over for Claude;
- [plans/README.md](plans/README.md): the roadmap;
- [saas-requirements.md](saas-requirements.md) §0: the SaaS decision table, in more detail.

## 1. Working with Rahul (the product owner)

- **Simplest thing that works.** He pushes back on extra services, steps and abstractions. Explain the cost and the reason up front, especially for managed cloud services.
- **Simple English, short and to the point** (25 Oct). No essays. Explain and ask in plain words, without internal names or jargon.
  - **Questions (28 Oct):** give a little context first (what the thing is, with an everyday example such as "the patient answers *Do you smoke?* No"), then one simple question with short options. No dense or technical wording; if he asks "what is this?", the question was too dense.
- **Don't reopen settled decisions** (25 Oct). Check §2 first; if something was decided, follow it and don't ask again. Only raise it if Rahul brings it up.
- **Ask, with a recommendation.** For stack and product choices, give 2–4 options with the recommended one first, then wait. Don't decide alone. But fix routine problems yourself (e.g. "you can fix the docker yourself and then start").
- **Check the official docs before planning** (SurveyJS, AWS, Amplify…). Several plans changed because the docs said otherwise: Amplify supports Next.js ≤ 15 only; Cognito has no native magic link; Aurora Serverless takes about 15 s to wake.
- **He reads Go, not TypeScript.** Keep backend logic in Go, and explain TypeScript he must review.
- **The incumbent is not the architecture reference** (2 Oct). The incumbent (the product he knows well) is evidence of what hospitals need. Never justify a tech choice with "the incumbent does it".
- **Functionality over content fidelity.** Gaps in copied incumbent questionnaire content aren't a priority; working features are.
- **Show the tests running.** He likes a visible-browser run (headed) when checking a flow.
- **Personal account only.** The code lives in his private GitHub (`rlamba89/poised`). Nothing goes to the incumbent's org. Neither the incumbent product's name nor its company's GitHub organisation name may appear anywhere in the repo: file names, code, docs or commit messages (the org name since 2 Oct, the product name since 22 Oct). Say "the incumbent".
- **Messages he'll send on** (e.g. IT tickets) shouldn't mention Claude.
- **Healthcare: nothing may break silently.** Hence the testing rules (§2, 2 Oct).
- **Ready, not built** (8 Oct). Don't build for a market or feature before a customer needs it. But don't hardcode anything that would make it a rewrite later: another country must be config, not code.
- **The local dev database is disposable** (8 Oct). Rahul is the only developer and nothing is in production, so a builder may drop and rebuild the local `sj` database to match the code, and needn't keep other branches working. Copy back anything that can't be recreated from the repo (today: HJE Full HQ, see §4).

## 2. Decision log (newest first)

Format: **decision**, then the reason, then where it's recorded in more detail.

### 1 Jan 2027: QA's database reads far less, and the journeys' leftovers go (Rahul)

Neon warned that QA had used 84% of its free 5 GB of transfer for the month (at 100% Neon suspends the database until the next billing period). The API had sent out only about 0.6 GB in December. Measured on a laptop, per query: on a database grown by test runs, one query was 59% of every byte read.

- **A published version's questions are read from the database once per running copy of the API** (`publishedCache` in `httpapi/question_keys.go`), not on every save and publish. **Why:** the key checks (S23) read every published Question Set of the trust each time. A published version never changes, so nothing goes out of date; the list of versions is still read every time, per trust. Still no table of keys.
- **The pipeline removes what the last run of the journeys left before the next** (`cmd/qa-clean`, `infra/scripts/qa-clean.sh`): only rows whose name carries `unique()`'s stamp, and only where nothing a person made uses them. QA only, in one transaction; `make qa-clean` is a preview that changes nothing. **Not removed:** the audit log (append-only on purpose), and so the trusts, staff and document templates it names.
- **Gotcha: every name a journey makes must come from `support.unique()`,** or the clean-up can't tell it from a person's.
- **Stay on Neon's free plan** for now: nothing real is on QA.

### 31 Dec 2026: a slow answer never replaces a newer one (found by QA's journeys after S74)

- **A list or a set of records that is asked for again keeps only the newest request's answer** (`asked`, a counter in a ref, as `RetentionPage` had already): the episode list and its worklist counts, the questionnaires list and an episode's clinical records. **Why:** two worklist tabs pressed quickly on QA left the first tab's patients under the second one; after two quick saves, a clinical record's older reload took the newer entry off the screen.
- **Each value's panel on the Clinical records card is its own** (`key` on `ValueHistory`), and a save closes only the panel it was sent from. **Why:** a second value opened while the first one's correction was open kept the first one's half-filled form, one press from correcting the wrong value.
- **Gotcha: a journey that waits on a word must wait on the right one.** J18 waited for "Corrected", which the open form's own label ("Why is it corrected?") already matched, so it went on before the save was done. That is how QA, slower than a laptop, found the fault above.

### 31 Dec 2026: S74's three notes fixed (Rahul)

- **A used line's decimals are fixed too,** with its name, type and unit (`observation.locked`; a 409 naming the line). **Why:** every result is drawn with its line's decimals, so going from 1 to 0 made an old 36.5 read as 37.
- **A stale save of a box is told so before anything it sent is checked** (`updateRecordBox`). **Why:** a page out of date may name a line another tab has taken away, and it was answered "The box's lines couldn't be read." instead of being offered Reload.
- **Every form's error words are our own red** (`--mantine-color-error` in `apps/web/src/theme.ts` is the ink red, #b02525), in place of Mantine's red 6 (3.28:1, short of WCAG 2.2 AA's 4.5:1). `globals.test.ts` holds it, and the axe journey now shows a field's error on purpose.

### 31 Dec 2026: what S74's build settled (the builder, in automatic mode)

Rahul's three answers are the 31 Dec entry below ([S74 answers](sessions/S74-trust-record-boxes/answers.md)); these are the choices the build made inside them. Detail: [S74 build notes](sessions/S74-trust-record-boxes/build-notes.md).

- **Lines a trust adds to one of Preopsis's boxes are the whole trust's**, never one hospital's (`record_boxes.hospital_id` NULL, never retired, always on the POA Summary, one row per trust per box of ours). **Why:** our boxes are the platform's and apply everywhere, so lines hung off them do too; it also keeps "the boxes at this hospital" one plain query. A box of the trust's **own** is still for every hospital or for one, as a document template is. *If one hospital ever needs its own extra blood result, it makes a box of its own* ([pending.md](pending.md)).
- **A line's id is `x` + a uuid with no dashes, and the option ids are `o1`, `o2`… within the line.** **Why:** the id has to fit `observations.kind` and can never collide with one of our kinds, none of which begins with "x" — which is what makes "a trust's line is never read by a score, an assessment or a rule" true by construction (`TestATrustsLineIsNeverOneOfOurs`). A used line's choices keep their id and their words for ever, so a stored result always says what it said.
- **A used line's *name, type and unit* are fixed (and its decimals: the entry above); its ranges, its order and new choices are not**, and a locked change is a **409 naming the line** while a malformed one is a 400 (`CheckLines`'s third result tells them apart). **Why:** the brief asks for the 409; a bad request is still a bad request.
- **A line's hard limits are required, its usual range optional.** With no usual range the line is simply not in the `ranges` map: nothing is ever High or Low on it and nothing warns before a save.
- **A trust's number line may go below 0** (base excess), so `observations`' `value >= 0` and `value2 >= 0` checks are gone and each line's own limits are enforced in Go; "a number always has a unit" went with them (a trust's number line may have none). Every row saved before migration 00057 is still valid under the new `observations_one_value` check.
- **One lookup, `observation.Set`.** *The boxes at this hospital* — Preopsis's two with the trust's added lines, then the trust's own by name — is built from one query and read by the list, the entry, the correction, the documents and the POA Summary alike. The wire shape of `GET …/observations` is unchanged: a trust's line simply joins `kinds` (and, for a number, `measures` and `ranges`), so the browser draws it without knowing whose it is and **no screen can read a line from two places**.
- **The lock the brief asks for is two statements:** an entry save reads the boxes `FOR SHARE` (`LockRecordBoxesAt`) inside its own transaction, and a change reads the row `FOR UPDATE` before it counts the used lines. A first entry saved at the same moment as a locking change either comes first (and the change is refused) or waits for it (and is refused).
- **A document's table row is kept whole only while it fits a page** (`paper.ts`'s `tableRowLines`, `DocumentPdf.tsx`). **Why:** a trust's text line holds 2,000 characters, so a row can be taller than a page, and React-PDF would move an unbreakable row to a page it doesn't fit and lose the rest. Every cell was a number or a short High/Low until now, which is why `wrap={false}` was safe.
- **Gotcha: `omitempty` hides a real 0.** `observation.Line` had it on `decimals`, `hardMin` and `hardMax`, so a line whose decimals are 0 came back to the page with those boxes empty — the admin then had to retype limits that were already stored (test report 1, exploring 4). On a shape the browser *draws a form from*, a zero is a value, not an absence.
- **Gotcha: a 409 with no message shows nothing at all.** `BoxForm.save` set only the stale mark, and `SaveError` returns null without a message, so a stale save was refused in silence and the admin went on believing it had saved (test report 1, **F-2** (Major)). Every other page that uses `SaveError` sets both. The page now draws its own `role="alert"` with **Reload** inside it, rather than giving `SaveError` a role, which would change what `page.get_by_role("alert")` finds on the pages already using it.
- **Gotcha: a value marked entered in error inside an entry that still counts was in no part of the table** (test report 1, **F-1**; it predates S74, on Preopsis's own lines, because S73 grouped readings into entries and `inError` holds *whole* entries only). A column now carries its `errors` and the empty cell is a button that opens the value's read-only history. **"Retired, never deleted" is worth nothing if a clinician can't see what they struck out.**
- **Mantine's default error colour fails WCAG 2.2 AA** — `red.6` on white at 12 px is **3.28:1** — and S67 missed it only because no page happened to be showing a field error while the axe journey ran. S74's form uses `red.8`; the one-line theme fix for every form at once is done (the entry above).

### 30 Dec 2026: what S73's build settled (the builder, in automatic mode)

- **A reading on its own is an entry of one value**, so `POST …/observations` takes an entry and the old single-reading body is gone: two ways in would be dead weight. The whole entry can be marked entered in error with one reason (`…/observations/entries/{entryid}/entered-in-error`), for the wrong patient's results typed in; a correction keeps its entry, so the corrected value stays in the same column.
- **The data stays one row per value** (migration 00037); migration 00056 only adds `entry_id`, so today's rows, triggers, corrections and the assessments' pre-fill are untouched and each old reading is an entry of its own — except a correction already saved, which the backfill puts in the entry of the reading it corrects, the rule the live code keeps (verification 2, F-2: given an entry of its own, the value it replaced sat alone with nothing counting in it, which the table read as "entered in error").
- **"Clinical records" is used everywhere the old word was**: the card, the setting group, `feature.observations`, the ranges setting, the document block, the 409 the ranges' stale save answers ("Someone else changed the **clinical record ranges**", which supersedes the wording recorded under 31 Oct) and all five audit actions, the read included (S73 test report 1 found the read still saying "observations"; `TestObservationActionsSayClinicalRecords` now keeps every `observation.*` label honest). The table keys and the Go package keep the name `observation`, as `poised` does.
- **A document and the POA Summary show the last three columns** (`DOC_COLUMNS`), on screen as well as on paper, so the page and the paper say the same thing; the episode page's card is where every column is read.
- **A box's name on paper is its own small heading inside its own unit**, not a unit heading above the table: React-PDF cannot break inside a table that sits under a unit heading, so the whole box was pushed to the next page.
- **A column's … covers every entry the column holds, naming each one and marking each on its own** (verification 1, F-1): entries of one day share a column while no line repeats, and marking "the entry" took only the first away, leaving the rest under the same heading with no way to reach the second at all. The panel now names each entry's time and the values it holds; a column of one entry still opens straight on its reason box, as it did.
- **Words written for one entry are rewritten where a column holds several** (test report 2, found while exploring): the … panel's standing explanation said "Mark a **whole entry** entered in error… Every value of **it** that still counts stops counting", which over a merged column read as if one press would take the lot. It is now `entryActionsNote(entries)` (`features/episodes/observations.ts`): several entries read "Mark **one of these entries**… Every value of **that entry**…". Cosmetic, no behaviour change — but the words are the only thing a clinician reads before marking someone's results away.
- **Two entries of one minute are told apart by their values, not their time** (test report 3, found while exploring): readings used to be saved one at a time, so every pre-S73 column holds entries stamped the same minute. The … panel claimed they were "measured at different times" and both buttons carried the identical accessible name. `entryCountNote(whens)` now claims different times only where they differ, and `entryActionNames(entries, when)` names each entry by its time, adding that entry's values where another shares the minute. Cosmetic; it matters to a screen-reader user, who heard the same words twice.
- **Gotcha: a merged column is a display rule, so anything acting on a column must act on every entry in it.** The unit test proved the merge and the journey marked an entry, but nothing exercised the two together; `columnEntries` (`features/episodes/observations.ts`) is now the one place that turns a column back into its entries.
- **Gotcha: a rename needs its tests re-read, not just re-run.** `TestObservationRangesLeftOpen` still asserted the old 409 wording and went unnoticed until after the manual test; a `make test-integration` line in build notes is only as good as the moment it was run.

### 30 Dec 2026: clinical records, not a blood-test feature (Rahul)

- **Anything a hospital records more than once goes in a "box" on the episode** ([S73](sessions/S73-clinical-records/brief.md)): a box has a name and lines, every entry has its date and stays, and the entries are read side by side in one table with High, Low and the change. Observations becomes the first box and blood results the second; then trusts make their own (S74). **Why:** Rahul first asked why the HQ couldn't hold blood results. It locks once the review is complete and keeps one value per question, while hospitals want the second result as well as the first, with both dates.
- **The HQ is what the patient tells us, once; clinical records are what the hospital measures, as often as needed.**
- **Trust admins make the boxes; any clinician at the hospital adds entries.** A line that a score uses keeps a fixed name and unit; a trust may change only its ranges.
- **High or Low is shown and holds nothing up.** A line may have its own range for men and for women; with no recorded male or female sex, neither is shown.

### 31 Dec 2026: a trust's own clinical record boxes (Rahul, [S74 answers](sessions/S74-trust-record-boxes/answers.md))

- **A trust may add its own lines to Vital signs and Blood results**, after ours; ours stay fixed. **Why:** CRP comes back on the same lab report as sodium, and one report should be one entry.
- **A line's name, type and unit are fixed once it's been used;** the admin retires it and adds a new one. **Why:** an old result must always say what it said when it was typed. The cost is that a late spelling fix needs a new line.
- **A choice may be marked "Abnormal"**, shown in words like High and Low, and it holds nothing up.

### 30 Dec 2026: feature work before the safety file (Rahul)

- **S68 (the clinical safety file) waits; features come first.** Rahul has already arranged the clinical safety officer, so S68's one question is answered when it's planned. Nothing else in C10 changes: S69–S72 still wait until a first customer is close.
- **The features, in order: blood results, digital consent, the patient experience report, two-way messages, appointment booking, NHS login, then the HQ in the NHS App** ([plan C11](plans/c11-patient-services.md), S73–S82 proposed). It reverses A-15's "no messaging". **NHS login is the sign-on the NHS App needs too**: we can build it on NHS login's test environment now, but it goes live only with an NHS customer, the safety file and a pen test.

### 30 Dec 2026: four small fixes after S67

Rahul agreed the first three; the fourth is S67's own.

- **The demo data's daily jobs go back to their real time after a tester's "run as of" date** (`Tick`, `DropFarDailyJobs`; local and QA only). *Reason:* that run rescheduled the auto-archive, the retention and the housekeeping from its pretend date, so QA's stopped running at night (none on 30 Dec), and the local ones waited until 31 January. The next run on the real clock drops any daily job waiting more than two days ahead, and the runner adds it again at its real next 02:00, 03:00 or 04:00.
- **The seed publishes a new version of a demo HQ whose file has changed** (`updateDemoHQ`); the old version is retired and its episodes keep it, and an open draft moves up one number. *Reason:* a published version never changed, so QA and local kept the Demo pre-op HQ from before S62 and auto-triaged a patient with an allergy or a past anaesthetic problem. It also puts back a demo HQ a tester published a change to, as the seed does for the rest of the demo data.
- **The Demo pre-op HQ suggests ASA III for a BMI of 40 or more** (a clinician-only Calculation, `demo_bmi`; the ASA's own published example), so that patient waits for a clinician. A smoker with a lower BMI is ASA II and still auto-triaged: that is the default rules' line, a clinician's to change. `packages/clinical/src/demoHq.test.ts` holds who waits and who doesn't.
- **Save comment saves once on a double-click** (the only save on the episode page without the guard).
- **The pipeline's browser tests install Firefox's system packages too** (`infra/pipeline_stack.py`): S67 added Firefox to the journeys but not to that step.

### 30 Dec 2026: S67's two failures, and three framework gotchas behind them

[Test report 1](sessions/S67-accessibility-phones/test-report-1.md) found two faults that the automatic check could not see; both are fixed, each with a test that fails without the fix, and [test report 2](sessions/S67-accessibility-phones/test-report-2.md) passed every case (17 run, 1 blocked: VoiceOver).

- **A clinician's list opens a row from a real link, and `lib/rows.ts` keeps the row's own click apart from it.** Every row was a `<tr onClick>` with nothing focusable inside, so Tab went straight past the table and a keyboard-only clinician could not open an episode at all (WCAG 2.1.1). The **patient's name** (Episodes), the **day it was created** (a patient's own episodes) and the **questionnaire's name** are now `Anchor component={Link}` to the episode at **its own** hospital; the row still opens on a click anywhere in it, and `rowOpens(target)` answers "is this click the row's?" by asking whether what was clicked sits inside a link, a button, an input or a menu item (`Element.closest`). *Reason:* without that one rule the row and the link both push the same path and the browser's Back needs two presses. Held by `lib/rows.test.ts` and by a keyboard journey that tabs to the row and presses Enter.
  - **Gotcha: axe cannot see a click handler on a row that nothing can focus.** The automatic check was green on that page throughout. A keyboard hand check, or a journey that really tabs, is the only thing that finds it.
- **A colour we write by hand must name the ink table's token, never a Mantine shade.** `globals.css` named `--mantine-color-orange-9` and three others directly, which goes round S67's ink table: "Patient answered: …" on Validate was **3.96:1**. The four rules now use `-text` tokens and `--mantine-color-dimmed` (6.7:1 to 7.7:1, same hue). **`apps/web/src/globals.test.ts`** reads the stylesheet, finds every rule that writes words in a colour of its own, resolves each colour and its background through Mantine's palette, our `brand` tuple and `theme.ts`'s own overrides, and fails any pair under 4.5:1. *Reason:* axe reports eleven nodes on Validate as *incomplete*, not failed, because SurveyJS draws a pseudo-element behind them, so a green axe run says little about that page's colours.
  - **Gotcha: Vitest stubs every CSS import, `?raw` included,** so a test about CSS must read the file from disk. Reading a file needs Node's types, which `apps/web/src` may not have, so `globals.test.ts` alone is listed in `tsconfig.node.json` and excluded from `tsconfig.json`; `make lint` checks both, and `process.env` in `src/` still fails the type check.
- **A form that opens in the page takes the focus with React's own `autoFocus`.** **Gotcha: Mantine honours `data-autofocus` only inside a window** (its focus trap), so five in-page forms carried it and focused nothing — which is why the tester found "Add comment doesn't move the cursor into the box" and "Tab from the status dropdown reaches Cancel episode before the form it just opened". Add task, Add comment, the status form (its date box, else its reason box), New template and Remove file now use `autoFocus`; the status form's `Card` is keyed by the move, so choosing another status opens it afresh and its first box takes the focus again.
- **The staff top bar stays as it is, and the accessibility statement says so.** At 200 % zoom (a 756 px viewport) the **Episodes** pill slides under the sticky name-badge-Sign out group. That group is sticky on purpose (S08 test report 2; S65 test report 1, finding 1: Sign out was off the screen with nothing to say so) and every control stays reachable, so the statement's "zoom to 200 %" promise now says the patient's pages reflow in full and on staff's pages everything but the top bar does, with a **known gap** naming it. *Reason:* making it wrap would undo two earlier sessions' deliberate fixes; it is a later choice, not a fault to fix quietly.
- **No error summary at the top of a Question Set, and none was built.** SurveyJS gives each unanswered question "Response required." in a `role="alert"` box and the focus moves to the first one, which meets 3.3.1 and 3.3.3. The test case's wording was wrong and is corrected in the test plan.

### 29 Dec 2026: S67 built, accessibility checked and fixed, plain PROMs names

- **The automatic accessibility check lives in the journeys** (`e2e/axe.py`, `e2e/journeys/test_accessibility.py`): **axe-core 4.14.1**, a dev dependency of the repo root, injected from `node_modules` so nothing is downloaded while the journeys run. It runs the WCAG 2.0, 2.1 and 2.2 **A and AA** rule sets (not axe's "best practice" rules, which aren't the standard) on every page a patient or a clinician sees, and **fails a journey on a serious or critical fault**. *Reason:* no new Python package, one pinned version, and the check is a journey like any other, so it runs in `make e2e` and in the pipeline's E2E step.
  - **Gotcha: wait for the page's fades before reading it, and for more than one frame** (`axe.settle`). A dialog caught half-open really is grey on grey for a fifth of a second, and axe reported "insufficient colour contrast of 1.97 (#9d9d9d on #dcdcdc)". It waits until `document.getAnimations()` has reported nothing running for **ten frames in a row**, giving up after four seconds because a spinner animates for ever. One frame wasn't enough: Playwright calls a dialog visible the moment it is in the page and its fade starts a frame or two later, so the first look found nothing running — which failed only inside the full suite, never when the journey ran on its own, and was found by reading the failure's Playwright trace.
  - **One axe rule is ignored, in one place, with its reason:** Mantine draws a dropdown's options in a scrolling box whose items carry no `tabindex`, because the combobox keeps the focus and names the active option (`aria-activedescendant`) — the ARIA pattern, which axe's "scrollable region must have keyboard access" can't see. The keyboard-only hand check is what covers a dropdown.
- **Every accessibility fault axe found was in Mantine's defaults, so every fix is one place** (`apps/web/src/theme.ts`):
  - `--mantine-color-dimmed` is grey 6, **3.1:1** on white, and it is the small grey line under half the cards in the app → grey 7 (8.2:1), with `--mantine-color-placeholder`.
  - Mantine's light scheme writes a colour's words in **shade 6** (1.8:1 to 3.6:1): `c="red"`, every `variant="light"` badge and alert, every outline button → one `ink` table for the nine colours we use, applied to `-text`, `-light-color`, `-outline` and `-filled`, each at least 6:1 on white **and** on its own pale background, hue kept. The 29 places that named a shade (`c="orange.8"`…) now name the colour, so they read the token.
  - A window's close cross and a long list's page arrows had **no name at all** (critical) → theme defaults for `Modal`, `Drawer`, `Alert` and `Pagination`. **Gotcha:** `Alert` names its cross with `closeButtonLabel` (a string), not `closeButtonProps`; passing the props object lands it on the DOM and logs a React warning, which the content library's journey watches for.
  - A link inside a paragraph was told apart only by its colour (1.4.1) → `Anchor: {underline: "always"}`.
  - The **Staff** page's row buttons failed 2.5.3 (Label in Name): "Add access" was labelled "Give Ada Admin more access" → every label now begins with the words printed on the button.
- **Firefox joins the journeys' browsers** (NFR-12): `make e2e-setup` installs it, `conftest.py` has a `firefox_page` fixture, and `test_j17_firefox.py` always runs the clinician's round and the patient's round there. The whole suite can run in it: `make e2e ARGS="--browser firefox"`.
- **Patients see plain PROMs names, staff the official ones** (Rahul, 29 Dec): "Your health today", "Your hip", "Your knee". **One helper decides**, `proms.PatientName(key, name)` (Go), from `patientName` in `packages/clinical`'s `proms.ts`; it is applied at three places on the patient's own form and home (`writeForm`'s `questionnaireName` and its Question Set names, `hqProms`, `homePromsOf`), and nowhere else — the episode's Pathway card, documents, the report and its CSV keep the official name. A trust's own check-in keeps the name the trust gave it.
  - **The licences allow it** (checked 29 Dec; S67's build notes have the detail): EuroQol's and Oxford University Innovation's terms forbid *changing the questionnaire* and require the copyright notice; neither requires the instrument's name in the respondent's view, and EuroQol's own patient-facing form is headed "Health questionnaire (EQ-5D-5L)" with "YOUR HEALTH TODAY" over its scale. We change no wording inside a questionnaire, only our own label for the task. No licence is held yet, so this is settled only as far as the published terms go.
  - **The one line on the patient's form addressed to staff keeps the official name:** `writeForm` also sends `officialName`, and "You're filling in Pat's **EQ-5D-5L** for them." uses it, so a nurse knows what they are filling in while the form in front of them reads "Your health today".
- **S62's five walkthrough leftovers** (each a pure rule with a unit test): the POA Summary's first tab is **"Clinician's summary"** until something is validated; the pathway editor's "Counted from" box says **"With the HQ"** (and no option is longer than the 18 characters it shows); a PDF's title clears the font's tails by **2 pt of daylight** (`TITLE_RULE_GAP` 10 pt against a 3.77 pt descender, read from the embedded font through fontkit — the old 4 pt cleared them by a quarter of a point, which on paper is touching); the **auto-triage card now lists what the patient answered** (the suggested ASA from their own answers, with its reasons); and admitting a patient more than **30 days** before the planned procedure date shows an amber warning beside the box, which **only warns**.
- **The accessibility statement is a draft in the repo and nothing shows it** ([docs/accessibility-statement.md](accessibility-statement.md)): it makes public claims, so it goes live only with Rahul's yes, and it is **one statement per deployment, not per product** (A-20) — this is the UK one, naming UK law and the UK enforcement body.
- **The authoring tool is not held to the full standard** (Rahul, 29 Dec): it must work by keyboard, which the test plan checks by hand. Nothing in `features/editor`, the Rules page or the Preview is scanned.

### 29 Dec 2026: the pipeline has no git history

- **Gotcha: the pipeline's checkout is a copy of the files with no `.git`** (and no `.env`), so a test in `make test` may not ask git about the repo. S66's `cli.test.mjs` did (`HEAD`), which stopped the push of 29 Dec at the build; it now makes a small repository of its own. To check a change the pipeline's way: `git archive HEAD | tar -x -C <empty folder>`, then `make lint test PYTHON=python3` there with `DATABASE_URL` unset.

### 29 Dec 2026: S67 answered, accessibility and plain names

- **The patient's and the clinician's pages meet WCAG 2.2 AA in full; the authoring tool works by keyboard** ([answers](sessions/S67-accessibility-phones/answers.md)): only a few trained authors use the editor (NFR-11).
- **Patients see plain names for the PROMs questionnaires** ("Your health today", "Your hip", "Your knee"), as "EQ-5D-5L" means nothing to them; staff see the official ones. Only where the licence allows it, which the builder checks first.

### 29 Dec 2026: Back to the POA Summary holds the place

- **Coming back to the POA Summary, the answer is held where it was for three seconds, or until the clinician scrolls, taps, clicks or types** (`hold` in `features/episodes/jump.ts`, shared with Validate's jump to a question). It used to be put back once; the Hospital BMI row then arrived above it and pushed it off a short screen. Found by QA's e2e on 29 Dec (one run in two), there since the late rows were added. **Gotcha:** the browser's own scroll anchoring hides this when the answer is mid-screen with the patient's details scrolled away, so the journey (`test_back_to_the_poa_summary_keeps_the_place_while_the_rest_loads`) puts the answer at the foot of a short window and slows the late requests.

### 29 Dec 2026: S66 built, a published HQ keeps the logic it was published with

- **The clinical logic number.** `questionnaire_versions.logic` (migration 00055) is stamped at publish with the number of the logic the version was published with (`packages/clinical`'s `CURRENT_LOGIC`, 1 today; every version that existed got 1), and Go sends it to the evaluate service and to the browser, so every view of one HQ works it out with the same rules. **One helper decides who a change of ours reaches:** `logicApplies` (`packages/clinical/src/logicVersion.ts`) — a number means "the HQs published from that number on", and `"every"` means every live HQ at once, which is the **safety** exception agreed on 29 Dec. `LOGIC_CHANGES` is **empty**: nothing is forked today, and the example of both kinds is in the test. *Reason:* the brief's "keep one small helper and one example test; don't build a plug-in system".
- **One source for the number, copied into Go by a script:** `npm run logic -w packages/clinical` writes `apps/api/internal/logic/logic.json`, which Go embeds, and `logicVersion.test.ts` fails if the two differ — the same pattern as `proms`, `assessments` and `documents`. *Reason:* the alternative (the evaluate service reporting its number in the publish reply) would have changed the `Evaluator` interface and the shared publish fixture for no gain.
- **The stored result names the logic number beside the build** (`form_outputs.logic`, written from what the **service** answered, as `evaluator_version` already is; results stored before S66 were backfilled to 1). **Nothing stored is ever rewritten:** `TestNothingUpdatesOrDeletesAStoredResult` (`internal/repocheck`) proves the only statement that touches `form_outputs` is its INSERT, so neither a release nor a safety fix can go back over a result a clinician has read.
- **A draft's number is never read** (a draft is always worked out by the build its author is using); the publish stamps it. Preopsis's own locked versions — an assessment's, a PROMs instrument's — are stamped with `logic.Current()` when they are published.
- **`make logic-check`** (`tools/logic-check`, [README](../tools/logic-check/README.md)) runs every published and draft HQ's saved test cases **and** the shared evaluate fixtures on the last release's build of `packages/clinical` and on this one, and names every case whose result differs (trust, HQ with its version and status, Question Set, case, and the lines or fields that changed). It exits 1 on a difference nobody has signed off in `tools/logic-check/accepted.json` — which names what changed, who accepted it, when, why, and whether it is a **safety** change — and 2 when it can't run. Go reads the rows (`cmd/logic-cases`, read-only) because only JavaScript can run a SurveyJS test case; the two builds are bundled separately so each has its own `survey-core` and property registry. **A builder or an agent never fills `accepted.json` in:** it records a person's decision. The check also names **every case name in the file that no longer matches a difference**, so a stale one can't quietly silence a later change, and it refuses two entries with the same `id`.
- **Known limits, written in the README:** a release that changes a dependency (`survey-core`) isn't compared, because both builds are bundled against the installed `node_modules`; and an HQ nobody wrote a test case for is checked by nothing, so the report says how many versions hold none.
- **No screen shows the number** (the brief adds none): it rides on `GET …/episodes/{eid}/hq` (`logic`, and `checks` = what the stored result says about itself) and on the patient's form, and the web app carries it in its types for the first forked rule to read.
- **Tested at the first round, nothing to fix** ([test report 1](sessions/S66-clinical-logic-releases/test-report-1.md): 14 run, 14 passed, 0 failed, T-14 skipped because PROMs are off for Trust A on a freshly seeded database, which the plan allows). The tester's five notes held no failure; three were real rough edges in the **sign-off record itself** and were fixed test-first, because that record is the part of this that has to be trustworthy: a repeated `id` is refused; a case name that no longer matches a difference is named **even when the entry's other names still do** (otherwise a stale name could sit behind a live one for ever); and a missing or half-written `--accepted` or `--cases` file is one sentence beginning `logic-check:` and naming the file, not a bare `ENOENT` or `Unexpected end of JSON input`. A new `tools/logic-check/cli.test.mjs` (8 cases, in `make test`, no database needed) keeps all of that.
- **Verified at the first round with three fixes** ([verify.md](sessions/S66-clinical-logic-releases/verify.md)), each done test-first: (1) `make logic-check` checked the baseline commit **after** reading the HQs, so `cli.test.mjs` reached the database and `make test` needed one — which the pipeline's `make lint test` runs **before** it starts Postgres and with no `.env`, so the synth step would have stopped; the baseline is now checked first, a database that is down is one sentence beginning `logic-check:` like every other refusal, and three cases pin the "no database" claim (`DATABASE_URL` unset, a dead port, and a bad baseline with no `DATABASE_URL`). (2) Go stored **`logic` 0** when the evaluate service answered no number — which really happens, since the Lambdas are updated one after another — so both store sites now use `logic.Of(res.Logic)`, never 0; the Recorder's `OldBuild()` plays such a build and `TestAnOldEvaluateBuildNeverStoresLogicZero` covers a sent HQ and a sent PROMs form. (3) Two questionnaires in one trust may share a name (there is no unique index), and the second case's result **replaced** the first's in the comparison — a silently skipped case, the one failure mode a release gate must not have; `freeKey` now numbers a repeated name (`… #2`) and the report's last line says which names that happened to.
- **Re-tested after those three fixes, all passed** ([test report 2](sessions/S66-clinical-logic-releases/test-report-2.md), 29 Dec): because the verification round changed code, **every** case was run again, not only the regression ones — 14 run, 14 passed, 0 failed, T-14 skipped again (PROMs off for Trust A). The tester confirmed each fix in place: a dead `DATABASE_URL` gives exactly one `logic-check:` line and exit 2; a result stored on 24 December by `clinical@ff7927ec2691` reads back `logic 1` with the old build's name kept; and `--json` carries `repeated: []` beside the counts. Also checked in the database (to confirm what was on screen): all 11,773 `questionnaire_versions` rows hold `logic = 1`, and none of the 6,174 `form_outputs` rows holds a result without a logic number.
- **Migration 00055 fills `form_outputs.logic = 1` on the results already stored, and that is not a rewrite** (the tester asked): the migration *creates* the column and fills it with the number those results were in fact worked out with, since every build before S66 is logic 1 by definition (`FIRST_LOGIC`). The guarantee is that **no release ever changes a result**, kept by `TestNothingUpdatesOrDeletesAStoredResult` (`form_outputs` is insert-only) and `TestASentHQKeepsItsOwnLogicNumber` (a result stored before a release is byte-for-byte the same after one). Leaving the column NULL would only have made every reader guess, and the guess would have been 1.
- **Verified at the second round** ([verification 2](sessions/S66-clinical-logic-releases/verify.md)): nothing blocking. Verification 1's three fixes were each re-proved from the outside (`make test` with `DATABASE_URL` unset and at a dead port, `logic.Of` at both store sites, `freeKey`), the release gate was proved to bite by a real one-line change to `packages/clinical/src/asa.ts` (restored), the real evaluate service was shown to answer with the **version's** number and refuse one that isn't a number, and `make e2e` passed 151 journeys. Three observations only, none worth a fix: `GetFormChecks` takes the latest `form_outputs` row, which may be an error row; `freeKey`'s numbering assumes both builds yield the same cases in the same order; and Preopsis's own versions are stamped with `logic.Current()` rather than the test knob.

### 29 Dec 2026: S66 answered, an unsafe rule of ours is fixed everywhere at once

- **When we find that one of our own clinical rules is unsafe, every live HQ gets the safe rule at once**, without its trust publishing again ([answers](sessions/S66-clinical-logic-releases/answers.md)); it is named in the release notes and each trust is told. Otherwise a hospital that hasn't got round to publishing would go on using a rule we know is unsafe. It is the one exception to 27 Oct's pinning, for safety only.

### 29 Dec 2026: S65 built and tested, Preopsis support reads every trust

- **One place decides: the access check.** `requireOrg`/`requireHospital` let a platform admin with no membership of the trust in as **support** (a whole-trust admin's reach, `Place.Support`), and `inPlace` **refuses every request that isn't a GET** — one 403, "Preopsis support can look but not change anything.", and a `support.refused` audit row. *Reason:* the brief's "view only, enforced once, on the server": no route has to remember, and `TestSupportIsRefusedEveryChange` walks `router.go`'s own list, so a route added later is covered. The membership rows are read first, so a platform admin who **is** a member keeps that role there, changes included.
- **The audit row keeps `actor = 'staff'` and gains a flag,** `audit_log.support` (migration 00054), rather than a third actor value. *Reason:* the row must still name the person (`user_id`), which is what the trust needs, and no existing actor check had to be reworked. The page, the CSV and the **Who** filter (`?user=support`) show "Preopsis support: <name>".
- **A read must change nothing but the audit log.** The two GETs that used to write — S28's account join and S25/S57's pre-fill, both on `…/patient-form` — are skipped for support; `TestSupportReadChangesNoRow` hashes every table before and after seventeen reads. *Reason:* "view only" has to mean the database too, not only the HTTP verb.
- **Two-step sign-in can't be turned off unnoticed** (`infra/tests/test_stacks.py`, every country and stage, plus a made-up second country). *Reason:* a stolen platform-admin sign-in now opens every trust.
- **Tested at the first round, nothing to fix** ([test report 1](sessions/S65-support-access/test-report-1.md): 24 of 24 passed, 0 failed, 0 blocked, no hand checks). Two of its exploring notes were S65's own and were fixed anyway: **the header's name, badge and Sign out are now sticky at the right edge** (support has nine links and the longest badge, so Sign out sat at x = 1582 in a 1440 px window, with the header's sideways scroll showing no scrollbar — the journey now measures Sign out's own box), and **the patient's form no longer tells support it is filling it in** (`onBehalfWords`: a grape card saying nothing typed there is saved, since every save is refused and the GET pre-fills nothing).
- **Left as it is, with the reason:** support can't open the trust's **document templates** (S54's `canBuildTemplates` is an admin check for *building* them; they hold no patient data and a document made from one is readable on the episode), the patient's form is still **typeable** for support (it is the patient's own component, used outside the hospital layout; every save is refused), and the audit action's own words for that read are still S28's "Opened the patient's HQ to fill in for them". All three, and S64's Due-for-deletion spinner the tester found, are in [pending.md](pending.md).

### 29 Dec 2026: three fixes after S65

- **Preopsis support reads a trust's document templates** (Rahul: yes, support sees everything in a trust), every hospital's own among them, with nothing to change, copy or make: `listTrustTemplates` marks none editable for support, and the web app's `canBuildTemplates` is now `canSeeTemplates`.
- **Neither the patient's form nor the trust's log says support filled anything in.** The log reads "Looked at the patient's HQ" (or "…a PROMs questionnaire of the patient's") for support's row (`supportActions` in `httpapi/audit.go`: the stored action is unchanged, so earlier rows read right too); staff keep S28's words. The form shows support no "saved as you go", no "Saved" and no Send the answers. Its boxes can still be typed in; nothing is kept.
- **Due for deletion asks again on every press of Show** (S64's bug: Show cleared the list, but a new one was fetched only when the search or the tick box had changed, so any repeated Show spun for ever).

### 29 Dec 2026: S65 verified

- **Verified at the first verification** ([verify.md](sessions/S65-support-access/verify.md)), with **three minor findings recorded rather than fixed**, so the session's diff stays the one that was tested: a `HEAD` of a page support may read is refused and written to the trust's log as "Preopsis support tried to change something" (Go's `ServeMux` routes HEAD to a `GET` pattern, and `inPlace` tests `r.Method != http.MethodGet`); the patient's form still says "Answers are saved as you go" one line under the card saying nothing is saved; and **a platform admin with a *hospital-only* membership of a trust loses support at that trust's own screens** — `requireOrg` falls back to support only when `ListOrgMemberships` is empty, while the browser's `supportNeeded` is per hospital, so it would draw Settings, Staff and Audit links that answer 403. The last one is a question for Rahul: the brief says both "everything in it" and "a member keeps that role there". All three are in [pending.md](pending.md).
- **What the verification re-proved itself,** rather than taking the build notes or the test report on trust: all 112 `/api/o` routes go through `requireOrg`/`requireHospital`; support's reads, refusals, the two export refusals and the audit rows against the **live** API; the pre-fill left unspent on a **fresh** episode (support read it, nothing was written, the trust's own admin then got it); Max Multi and Ada Admin gaining nothing; and the banner, the read-only episode, Validate, Settings and the patient's form in Chrome. `make lint`, `make test`, `make test-integration` all green; `make e2e` 150 passed, 5 skipped.

### 29 Dec 2026: S65 answered, Preopsis staff may view every trust

- **Every platform admin may view every trust's data at any time, without asking or telling the trust** ([answers](sessions/S65-support-access/answers.md)). *Rahul:* most production problems are fixed without the trust doing anything; restrictions can come later. It replaces OPS-06's break-glass access and the rule since S10 that a platform admin sees no patient data.
- **View only, and every view is in the trust's audit log as "Preopsis support".** *Rahul, as Claude recommended:* the trust is the controller and must be able to say who opened a patient's record.
- **What follows from it:** the contract and the DPIA must say so (S68); a stolen platform admin's sign-in would open every trust, so two-step sign-in stays compulsory for them; a country that bars support from outside it needs its own rule first.

### 29 Dec 2026: three fixes after S64, before its push to QA

- **The retention job locks the episode and checks it again before it deletes the first file** (`deleteEpisode`). It used to delete the files first, so a record kept in those seconds lost them; and one un-archived and archived again was deleted on its old date. The lock is held while the files go. *From S64's verification 2; `TestRetentionDecidesAgainBeforeDeletingFiles`.*
- **The jobs Lambda may list the files bucket and delete its objects, and nothing else** (FilesStack's `JobsFilesAccess`). Brought forward from S70: S64's daily jobs would have failed on QA without it.
- **The conductor waits for the network for as long as it takes** (it gave up after 3 hours, which stopped S64 on 25 and 26 Dec). An agent starts again only once Claude's API has answered five times in a row, 30 seconds apart, on a Mac that didn't sleep in between: with its lid closed a Mac wakes for seconds at a time, and an agent started then only loses the network again.

### 24 Dec 2026: S64 built and tested, deleting old records and the audit log's export

**Tested 27 Dec** ([test report 4](sessions/S64-retention/test-report-4.md), all 19 cases run passed
after four rounds, nothing to fix and no hand checks; five destructive or storage-breaking cases were
not re-run because nothing under them had changed). **Verification 1 (26 Dec) found two problems on
the Due for deletion screen** ([verify.md](sessions/S64-retention/verify.md)), both fixed the same day
(the last two bullets below) and both re-proved in the browser by report 4 (T-17 and T-18).
**Verified 27 Dec** ([verification 2](sessions/S64-retention/verify.md), **no findings**: both
findings re-proved fixed in Chrome, the five cases of all three routes and of the export run against
the live API, and three things recorded in [pending.md](pending.md) as notes — the orphan sweep
restarting at the beginning of the key space each run, the files going before the episode is re-read
under its lock, and three comments left contradicting the code after the F-2 fix).
[Build notes](sessions/S64-retention/build-notes.md).

- **The retention clock is a column, `episodes.archived_at`**, set exactly while the episode is
  archived (a check constraint), not a read of the status history: a deletion can't be undone, so
  one value the database checks is worth more than a derived one. Un-archiving clears it, which is
  how "un-archiving stops the clock" is kept honest.
- **Files first, then the row, then the tombstone.** A run that dies half-way is safe to run again,
  because a missing object is no error, while a row deleted before its files would leave files
  nothing names. The tombstone (`episode_tombstones`, migration 00053) holds ids and dates only, is
  frozen by a trigger, and its `patient_id` has **no foreign key**, because the patient's record goes
  with their last episode at the trust.
- **`tasks.created_by_proms` is now `ON DELETE CASCADE`** (pending.md's own item, S59's
  verification). Tried with the old `SET NULL` put back: an episode's delete does **not** hit the
  creator check on Postgres 17, because a statement's cascades are queued first in, first out and
  the task row has already gone when the SET NULL fires. That order holds only while the
  `episode_forms` foreign key is older than the `tasks` one, which nothing promises. Two other keys
  really did refuse the delete: `login_links.episode_id` and `login_links.patient_id` had no action,
  and `patient_sessions.link_id` followed them.
- **The daily housekeeping is one job for the deployment** (orphan objects over a day old with no
  `files` row, the audit log's exports past their day, and the `staff_sessions` rows nothing would
  accept any more, which S63 left for ever). **The staff-session sweep uses the real clock, not a
  run's "as of" time**, because `requireUser` judges a session by the real clock too and a tester's
  "run the jobs as of 2035" would otherwise sign them out of a live session.
- **The audit log's export is written to the private file storage and answered as a five-minute
  download link** (NFR-07), a page of rows at a time, with its own key prefix (`exports/…`) and a
  day's life (an S3 lifecycle rule; the housekeeping job for a local store). It used to be built in
  memory and returned, which a Lambda refuses over 6 MB (QA, 22 Dec).
  - **The index is what makes paging work:** `audit_log (org_id, at DESC, id DESC)` and a whole-row
    comparison. The first version filtered instead of seeking and was quadratic — 87 ms a page
    150,000 rows in, 156 pages.
  - **Measured** (local, 24 Dec): ordinary rows go at about **80,000 a second** (57,841 rows and
    12.6 MB in 0.7 s; Trust B's whole log, 12,877 rows and 28.4 MB, in 0.3 s), so a real trust's
    whole log is seconds, well inside API Gateway's 30. **The local database's Trust A log is
    311,179 rows and 3.25 GB and takes 52 s**, almost all of it "Listed episodes" rows naming every
    one of 3,600 episodes (S49a keeps every id, Rahul 14 Nov) — which no design would answer in 30
    seconds, and which wouldn't fit a Lambda's 512 MB `/tmp` either. So the export is **capped at
    400 MB** and asks for narrower filters past it, rather than timing out. *Builder's decision,
    24 Dec; Rahul to confirm.*
- **A refusal belongs to the row that caused it, not the top of the page** (test report 2). **Keep
  this record** put its 422 in a page-level alert; with hundreds of archived episodes listed, an
  admin who had scrolled or searched to a row saw nothing happen at all. The page now keeps the
  load error and the change error apart, and draws the change error inside the Keep cell of the one
  row it belongs to. Worth copying anywhere a table's rows each have their own action.
- **A list that reloads from several triggers needs a request counter.** Ticking "Show every
  archived episode" and pressing **Show** while the first request was in flight left whichever
  answer came back last on screen, so the searched episode was simply absent until the admin pressed
  **Show** again. One `useRef` counter, incremented when a request starts and compared before the
  answer is written, fixes it: the Go equivalent of dropping a reply with a stale sequence number.
- **The words have to say the rule.** The over-long keep reason was refused with "under 1000
  characters" while exactly 1,000 is accepted (test report 3, found while exploring). The message is
  now "Keep the reason to 1000 characters or fewer." and the integration test asserts it word for
  word beside both statuses, so the limit and its words can't drift apart.
- **A trust-wide list links through `hospitalBase(trust.id, row.hospitalId)`, never the page's own
  `base`** (verification 1, F-1). Due for deletion lists the whole trust's archived episodes and has
  a Hospital column, but each patient's name linked to the hospital in the address bar, so every row
  from another hospital opened "Episode not found." — the episode's route is hospital-scoped. The
  episode list's All hospitals rows already did it the right way (`EpisodeList.tsx`). **Test it from
  the other hospital:** every test and every manual case had put the episode at Hospital A1 while
  looking from Hospital A1, which is why three rounds missed it.
- **Both retention lists are capped at 200, and the page is told how many matched** (verification 1,
  F-2). The cut-off note used to describe the "Show every archived episode" list whichever list it
  sat above, telling an admin of the 90-day list to untick a box that wasn't ticked. The 90-day list
  is **not** bounded by its 90 days — eight years of archives at a busy trust is tens of thousands of
  episodes, and hundreds can fall due in one quarter — so uncapping it would send them all in one
  response and name every patient in one audit row. Instead `matched` comes with the page and each
  list has its own words, the 90-day one pointing at the Patient box. *Builder's decision, 26 Dec.*
- **The NHS Records Management Code** (NHS England; checked 24 Dec, from search summaries — the
  pages themselves are blocked to this machine, so **confirm before go-live**): **8 years** for adult
  health records not covered elsewhere, counted from when the record stops being in use; **10 years**
  with an implant or a medical device; **until the 25th birthday (26th if they were 17 when
  treatment ended)** for children's and young people's records; the periods are **minimums** and the
  organisation holding the record decides. Our default of 8 and "the trust sets it" match it; **one
  number per trust can't express the children's rule**, which is now in [pending.md](pending.md).

### 24 Dec 2026: S64 answered, deleting old records

- **Deleted automatically once the trust's years are up, counted from the day the episode was archived** ([answers](sessions/S64-retention/answers.md)). The patient's record goes with their last episode at the trust; a whole-trust admin sees what's due in the next 90 days and can keep a record, with a reason. *Rahul.* Why delete at all: personal data mustn't be kept for longer than it's needed (UK GDPR's storage limitation), and the Settings page already says it happens. Turned down: an admin approving every deletion, because records would stay too long if nobody looked at the list.
- **S64 also fixes the audit log's export**, which fails on AWS over 6 MB ([brief](sessions/S64-retention/brief.md)). *Rahul, 23 Dec.*

### 23 Dec 2026: S63, staff sessions held on the server

**S63 passed manual testing on 23 Dec** ([test report 3](sessions/S63-staff-sessions/test-report-3.md):
**20 of 20 passed, 0 failed, 0 blocked**, nothing to fix and no hand checks left, after three rounds and
one verification). The tester ran both half-hour idle cases for real: the warning at +28 minutes counting
down each second, **Stay signed in** keeping the page and an unsaved General notes draft, and the tab
emptying itself to the sign-in page at +30 minutes.

- **A staff session is a row, not a signed token** (migration 00052, `staff_sessions`). The cookie
  carries a random token and only its SHA-256 is stored, exactly as a patient's link token is, so a
  copied cookie dies with the row. `auth.Issue`, `auth.Verify` and `auth.TTL` are gone. `requireUser`
  reads and touches the row in one query (`TouchStaffSession`), which is also where `auth.User` now
  comes from. **Why:** Sign out used to clear the cookie in one browser only, and nothing could end a
  session from the server (NFR-04/05; the old item is struck out in [pending.md](pending.md)).
- **30 minutes idle and 12 hours at most** (`auth.StaffIdle`, `auth.StaffLife`; Rahul's answer, 22 Dec).
  **No setting for them:** the answer fixes both figures, so they live in `internal/auth` alone, and
  `GET /api/config` sends `staffIdleSeconds` (filled by `httpapi`, so `internal/config` doesn't import
  `auth`) for the browser's warning two minutes before.
- **Ending sessions from outside the browser.** A whole-trust admin has **Sign out everywhere**
  (`POST /api/o/{oid}/staff/{uid}/sign-out`, audited `session.end_all` — audited although it touches no
  patient data, because it is an admin acting on someone else's sign-in), and **removing someone's last
  access anywhere** ends every session they have in the same transaction (`endSessionsIfNoAccess`). "Last
  access" means nothing left anywhere: a membership of *any* trust, or being a platform admin (A-21),
  keeps them signed in. A role **change** is not a removal and still applies at their next click.
- **Any staff 401 empties the page and tells the other tabs** (`lib/session.ts`, a `BroadcastChannel`),
  which was S12 test report 2's open item: a list of patients could stay readable in another tab on a
  shared workstation. **An idle tab leaves quietly**, saying nothing to the other tabs: they share the
  session and another may have been in use all along, so only a real 401 proves it has ended for everyone.
  **The testers' tools (`/qa/…`) are left out of the redirect**, because they already say "Sign in as a
  platform admin to use this page." with a link, which is more use.
- **S12's five sign-in leftovers are fixed** (all struck out in [pending.md](pending.md)). The one with a
  cost: **an account already tied to another `cognito_sub` is never re-linked** (403, logged), so **a pool
  re-created with the same emails locks everyone out** until `users.cognito_sub` is cleared by hand
  (`UPDATE users SET cognito_sub = NULL WHERE lower(email) = lower('…');`). Nothing in the app clears it;
  a platform admin's button is a candidate for S65.
- **Gotcha: a `BroadcastChannel` message reaches the tab that posted it** (its *other* channel objects,
  not the posting one), so the tab announcing a sign-out must ignore its own message — `lib/session.ts`'s
  `leaving` flag. Without it, Sign out's own guard did a same-origin page load of `/login` that cancelled
  the navigation to Cognito's `/logout`, leaving the managed login signed in on a shared ward computer
  (S63 verification 1, F-1: S12 test report 1's finding 2 coming back, visible only on AWS).
- **Gotcha: only one thing may send the page to `/login`.** `lib/api.ts` owns it (`staffUnauthorized` →
  a real page load); `AuthProvider`'s own `navigate("/login")` on a 401 raced that load, and `/login`
  consumes the one line saying why on its first render, so the person was told nothing. It has gone
  (S63 verification 1, F-3; the journey holds `/login` back 1.5 s so the race is decided every time).
- **Gotcha: "signed out of N browsers" must count what the *reading* query accepts, not what the
  writing query closes.** A session dies of the 30-minute idle limit or the 12-hour limit without ever
  being stamped `ended_at` (tidying those rows is S64), so counting every row with no `ended_at` told an
  admin they had signed someone out of 171 browsers when that person was signed in nowhere, and the
  reassuring "… wasn't signed in anywhere." could never appear for anyone who had ever used Preopsis.
  The one query now still **closes** every open row — that is what makes a second press truthful — but
  counts only the rows `TouchStaffSession` itself would have accepted (`last_seen_at` within
  `auth.StaffIdle`, `expires_at` still ahead). Proved on someone with 17 open rows of which 6 were live
  (S63 test report 2's F-1, confirmed in test report 3).
- **Gotcha: a test that moves the clock must sign in again.** Six existing tests jumped the clock past 7
  or 8 days (or backwards and forwards, for the audit log's "two days ago") with a signed-in admin, which
  now leaves the session idle. They re-sign-in where a real person would.
- **`staff_sessions` rows are never deleted.** They are small; tidying them is S64's retention work.
- The report's two notes are cosmetic. The Staff page's refusal was missing its full stop (**fixed**, and
  the e2e assertion tightened to it). The other is in [pending.md](pending.md): a dead session found on a
  *fresh page load* shows the sign-in page while the address bar keeps the staff URL — no patient details,
  and signing in there opens the page normally, so it was left as it is. Verification 1 found the race
  behind part of it (F-3, above) and fixed it; the address bar itself couldn't be reproduced afterwards.

### 22 Dec 2026: plan C10 split into S63–S72; why QA had stopped updating

- **C10 is ten sessions** ([sessions](sessions/README.md)): S63–S67 local, S68 documents in a chat, S69–S72 on AWS. *Proposed by Claude with the split Rahul asked for; each brief's questions are still his.* **The AWS ones wait until a first customer is close** (A-11): Training and Production cost about $50 to $65 a month each once they exist (AWS list prices for London, 22 Dec).
- **Found while splitting: nobody has to approve an HQ before it's published** (SGN-01/02, a "Must", not built). For Rahul to decide ([the plan](plans/c10-go-live.md)).
- **Gotcha: the pipeline had been failing since 28 Nov, unnoticed.** Five PDF tests passed on the Mac (Node 23.7) and failed on the pipeline (Node 22.23.5), whose `DecompressionStream` refuses anything after the end of a compressed stream: the tests' own PDF reader handed it the line break too, hid the error in a `catch`, and found no pages. The PDFs were right. Now the reader takes exactly the stream's length, and reading a different number of pages than the PDF has is a failure. **Test with the pipeline's Node when a push fails only there** (`npm i node@<version>` in a scratch folder, then put its `bin` first in `PATH`), and **look at the pipeline after every push**.

- **Gotcha: a test's "midday on day N" must be a date, not "now + 12 hours".** The next push stopped at two of S61's integration tests, which passed only before noon UTC. All 21 such places in the pathway tests now use `midday(n)` (`pathway_steps_integration_test.go`).
- **S63 answered** ([answers](sessions/S63-staff-sessions/answers.md)): staff are signed out after 30 minutes idle and 12 hours at most; removing someone's last access ends their sessions at once.

### 22 Dec 2026: S62, the fixes from the hands-on walkthrough

Rahul asked for one patient's whole journey by hand before C10 ("better and more trustworthy"), then for every
issue it raised to be fixed. The list is [S62's brief](sessions/S62-walkthrough-fixes/brief.md). The rules worth keeping:

- **Auto-triage must not ignore an answer in silence.** S40's "no ASA grade counts as ASA I" stays, but it is only safe
  where each question says what its answers mean. So the starter library's questions have disclosures, and Publish and
  the Rules page **warn** (never block) about a patient's choice or list question with no ASA grade, review flag, score
  or deliberate No ASA grade. A note alone doesn't count: it is shown, but holds nothing back.
- **Any regular medicine or allergy is amber,** so it holds auto-triage: nothing can tell warfarin from a vitamin. The
  library's disclosures are made up until **a clinician confirms them (go-live item)**.
- **Validate vouches for every page,** so each must have been opened first.
- **The planned and POA dates change until admission** (this replaces S19's "until the review is complete" for the dates;
  the procedure's rule is unchanged): operations are postponed after the review too, and the pathway counts from them.
- **A message step starts with no words,** because a default that says nothing gets sent as it is.

**S62 passed manual testing on 22 Dec** ([test report 1](sessions/S62-walkthrough-fixes/test-report-1.md):
18 of 18, 0 blocked, **nothing to fix**), with **no code changed because of it**. What the round settled:

- **Test an HQ change on a new HQ built from the library.** A published version never changes and the
  seed's chapter insert is `ON CONFLICT DO NOTHING`, so an existing local demo HQ keeps its pre-S62
  questions; the **library questions themselves are upserted**, so a fresh HQ carries the disclosures and
  the 30–250 cm / 1–400 kg limits. The brief says the same ("Existing data"); it cost the test plan a
  setup step, and will cost QA one too.
- **Preopsis's own document templates are hidden once a trust has its own** (S54's rule, met for the first
  time by a tester): Hospital A1's **Documents** menu offers only Trust A's templates, so a test plan may
  not name "Anaesthetist summary". Corrected in [the test plan](sessions/S62-walkthrough-fixes/test-plan.md).
- **Another hospital's episode URL is refused with "You don't have access to this hospital"** and a
  **Choose a hospital** link, not a not-found page: `requireHospital` answers 404 and the web app draws
  that page from it. Right behaviour, so test plans should say it this way.
- Four small things found while exploring are in [pending.md](pending.md), for S67 or a session of their
  own: the **"No ASA grade" radio is drawn only once a disclosure has a code**, so an author following
  S62's own new warning has to add a SNOMED or ICD-10 code first; an out-of-range number is reported in the
  banner as a missing answer; and the episode page fetches four things twice in dev.

**S62's verification (22 Dec) found two things**
([verify.md](sessions/S62-walkthrough-fixes/verify.md)), both fixed in the same session:

- **An e2e journey may not name one of Preopsis's document templates either.** The test plan learned this
  in test report 1; the session's own journey still clicked "Anaesthetist summary", which Trust A isn't
  offered, so `make e2e` was red. A journey now reads `GET …/document-templates` and opens whichever
  document the hospital really offers (the default, or the first that summarises the Question Sets) — a
  test that only passes on a trust that has never built a template breaks on QA as soon as anyone does.
- **A guard belongs in the shared function, not at one caller.** "No BMI from a height or weight nobody
  could have" was put into the POA Summary's `reportedBody` alone, so the HQ's own `bmi()` still turned
  17 cm into a BMI of 2837 in a banded score. It is now in `bmiOf` itself (`plausibleBody`, shared with
  `poa.ts`), which is the only guard a direct save of the answers passes through: **Go never runs
  SurveyJS's validators**, so a browser-side `min`/`max` is not a limit.

**Both fixes were re-tested in the browser** ([test report 2](sessions/S62-walkthrough-fixes/test-report-2.md):
18 of 18, 0 failed, 0 blocked, every case in the plan re-run, nothing to fix). Two things it is worth knowing
about this local database: a trust's **opt-ins are not sticky across a reseed** (PROMs, EQ-5D-5L and the Oxford
Hip Score were off again at the start of the round, so a test plan has to turn them on as a setup step), and
**STOP-Bang's own BMI box refuses 5–150**, which guards the neighbour of the `bmiOf` fix.
**And a gotcha for every session after this one:** a local database nobody clears makes `make e2e`
brittle — Trust A's `audit_log` reached **296,651 rows**, so `test_audit.py`'s two whole-trust CSV
streams timed out under the full suite while passing on their own. The read now allows 600 s
(`e2e/support.py`), which only buys time; the lasting answers are a reset of the e2e database or a
filtered export in that journey ([pending.md](pending.md)).

**S62 is verified (23 Dec, [verification 2](sessions/S62-walkthrough-fixes/verify.md)):** no findings.
The same local backlog bites `make e2e` twice over — besides the audit export above, `test_j8_reminders.py`
fails because this database has **803 jobs due** against `jobs.maxPerRun`'s **500**, so a new episode's
reminder never runs. It is the failure S60's and S61's verifications recorded; worth proving rather than
assuming each time, since a real reminder fault would look identical.

### 21 Dec 2026: S61 passed manual testing (reports 1–4), and what the four rounds settled

[Test report 4](sessions/S61-pathway-messages/test-report-4.md) passed every case (20 of 20, 0
blocked) with nothing to fix and no hand checks, after
[report 3](sessions/S61-pathway-messages/test-report-3.md) (17 of 17, nothing to fix) and reports
[1](sessions/S61-pathway-messages/test-report-1.md) (13 passed, 4 failed, 2 blocked) and
[2](sessions/S61-pathway-messages/test-report-2.md) (19 passed, 1 failed). The fixes settled four
rules worth keeping:

- **Wherever the episode page shows a trust's own words, every `{{placeholder}}` is filled** — the
  email **subject** (which is the Pathway card's step title) as well as the text message, with
  `{{link}}` written as "the sign-in link" rather than a URL. Only the **pathway editor** shows them
  raw, because a trust writing the words must see its own placeholders; it has its own filled preview
  beside the boxes. Report 1's exploring note 1 fixed the text and report 2's F1 the title, which is
  why it is recorded as one rule.
- **A step's card says the day its message really went**, at the hospital
  (`episode_step_messages.tried_at`, or `episodes.invited_at` for the HQ step), never the step's own
  due day; with nothing to go on it says "— sent". A row that exists with nothing sent is "tried and
  nothing went", which is how the HQ step's "not sent" is told from "its day hasn't come".
- **A flag or task made by a pathway step is the pathway's, not a rule's:** amber, captioned
  "Added automatically from the care pathway" (following S59's "Added automatically from the PROMs
  results"), with `ListTasks` sending `fromStep`. A rule's stay red.
- **The episode page refetches the episode and the Pathway card together, through one `reloadAll`.**
  Four of its five actions did both and `onSent` did not, which is why **Send invite now** needed an
  F5; one callback is the only way another path can't be missed.

The round-1 fix to the four automatic notes (stop, resume, cancel, archive) finished
[S60's rule](#15-dec-2026-nothing-an-episodes-questionnaires-say-names-a-point-in-the-care-s60-test-report-2):
nothing an episode's questionnaires say names a point in the care, so there is now one
`pathway.AfterDischarge` and one `pathway.FormsNote`/`ClosedNote` for every such line.

**Verification 1 added a fifth rule: every box that can move a step's time point drops a flag the new
time point can't carry.** `withAnchor` dropped a questionnaire's `flagIfMissed` when its **anchor**
moved past the operation, but the **Days** box kept it, so a step flagged at "the operation, −20"
still held the flag at +20 — where the checkbox is no longer drawn and only Save's refusal said so,
with nothing on screen to change. `packages/clinical`'s new `withDays` is `withAnchor`'s twin and the
editor now calls it; the editor can again build nothing Go would refuse. Report 4 re-checked that
box in full: at +20 the tick goes, back at −20 the checkbox returns **unticked** (dropped, not
hidden), and saving is accepted.

### 21 Dec 2026: S61 built, the rest of the care pathway (PB-741)

The builder's decisions, where the brief left the shape to it. All of them are small, and all are
recorded in [S61's build notes](sessions/S61-pathway-messages/build-notes.md).

- **The two new step kinds are `message` and `hq`**, and a form step's flag is `flagIfMissed`.
- **A message step holds all three of its words** — a text message, an email subject and an email
  body — and all three are required. One channel only would need a rule for what happens when the
  patient has just the other, and the editor fills them in from a sample when the step is added.
- **"Before the operation"** is `listing`, `poa`, or the operation anchor with a **negative** offset
  (`pathway.BeforeOperation`): the day of the operation is not before it. It is what the HQ step may
  use and what may be flagged when it isn't answered.
- **A step's message is claimed on its own row before it is sent** (`episode_step_messages`,
  migration 00051), as S58's forms are, so it can never go twice; a failure is noted and never
  retried, exactly as every other message to a patient is.
- **No new column for a waiting invite.** Whether one is waiting is worked out from the episode's own
  steps and `episodes.invited_at`, so there is nothing to keep in step when a date moves.
- **A pathway step's flag holds nothing up.** The auto-triage guard reads the HQ's own red and amber
  disclosures, not `episode_flags`, and no worklist or status move reads flags at all — so an amber
  "Not answered" flag is a note for a clinician and nothing more (the brief asked for this to be
  checked and recorded).
- **Send invite now sits on the episode's "Patient's invite" card**, where every other invite action
  is; the Pathway card shows the HQ step and the day it goes. Two send buttons on one page would
  invite a double send.

### 21 Dec 2026: S61's questions, the rest of the care pathway (PB-741, Rahul)

- **The HQ invite can be a pathway step** ("Send the HQ", once per pathway): it waits until its day, at 09:00 at the hospital; staff can send it now; S16's reminders count from the invite that went. No such step: the invite goes when the episode is made, as before.
- **A message step carries its own words** (a text and an email), with the template placeholders; the editor warns not to name the operation in a text.
- **No repeating steps.** Claude recommended "every N days, up to M times"; Rahul chose none.
- **A questionnaire before the operation that is Missed raises an amber episode flag** (S43's), if the step asks for it, cleared with a reason. Claude recommended a task, as S59 chose for PROMs; Rahul chose the flag.
- **Care pathways get their own hospital switch, `feature.pathways`** (Claude recommended none). Off, nothing but the questionnaires runs and the invite goes at once; PROMs keep working either way.

Recorded in [S61's answers](sessions/S61-pathway-messages/answers.md) and its brief.

### 15 Dec 2026: nothing an episode's questionnaires say names a point in the care (S60 test report 2)

[Test report 2](sessions/S60-pathway-timeline/test-report-2.md) passed every case (17 of 17) and found
three wording faults while exploring, all the same family as report 1's F2 and F7 and all fixed:

- **The closed reasons don't say "follow-up" either** (`proms.ReasonPatientOptOut`,
  `ReasonStaffOptOut` are now "the patient / the hospital stopped **these questionnaires**"). They are
  shown to the patient as well as to staff, and an episode whose only dated questionnaire was 14 days
  **before** the operation read "Opted out: the patient stopped the follow-up questionnaires".
  `TestReasonsNameNoPointInTheCare` holds every reason to the rule the four templates already keep.
- **The job's General notes lines are "The message for …" and "The reminder for …"**, each
  questionnaire's own time point already beside its name.
- **The staff panel's banner is "Questionnaires stopped by <who> on <day>: <reason>"**
  (`promsWords.ts`'s `stoppedBanner`, which is where it can be tested), above a button that has said
  "Stop these questionnaires" since report 1. Only the General notes keep S58's "Follow-up
  questionnaires stopped": the test plan puts those out of scope, and a record of what happened is
  not wrong.
- **The patient's home says a thing once.** A stopped row's badge reads **Stopped** and the card's one
  line explains it; the row repeated the whole sentence, and would have been wrong anyway on a row
  left over after the hospital started them again.
- **"1 day after discharge", not "1 days".** The compact after-discharge note puts one unit after the
  whole list of days, so a lone 1 takes the singular.
- **`internal/proms/plan.go` and `FollowupLines` are deleted.** `internal/pathway` replaced them in
  S60 and nothing but their own tests used them. The general rule: a session that replaces a package's
  work deletes what it replaced in the same session, or a reader can't tell which one is live.

Recorded in [S60's build notes](sessions/S60-pathway-timeline/build-notes.md) (fix round 2).

### 15 Dec 2026: what a questionnaire before the operation tells the patient (S60 test report 1)

A pathway can now ask a questionnaire **before** the operation, and S58's words for one asked after
discharge were read out to a patient a fortnight before theirs
([test report 1](sessions/S60-pathway-timeline/test-report-1.md), F2 and F3).

- **The four `templates.proms*` defaults name no point in the care.** The email said "how you are
  getting on **since your operation**". A pathway asks some of these before the operation, so the
  words may not assume the patient has had it; the help text says so for a hospital writing its own.
- **One switch, one name: "Stop these questionnaires".** The message tells the patient to sign in and
  choose it, and it must exist: their home offers it whenever **anything the opt-out would reach** is
  waiting (`promsStoppable`, the home query's `has_open_proms` — any open scheduled questionnaire,
  one before the operation counting once they have really been asked for it). Keeping it to recovery
  (the 14 Dec note) left them told to press a button that wasn't there, and no other way to stop it.
  The staff panel's button says the same. The General notes keep S58's "Follow-up questionnaires
  stopped": they are a record, and nothing about them is wrong.
- **A re-scheduling touches only the questionnaires whose dates really move.** The episode's steps are
  written again whenever *any* of its dates moves, so a discharge re-wrote the steps counted from the
  operation too: it deleted and re-made a questionnaire that was already **Missed** before anyone
  could be asked, putting it back to Not due and counting it as newly scheduled (F4, F5).
  `DeleteUnstartedFollowupForms`'s `keep` now spares **every** row at a time point still wanted, and
  `AddFollowupForm`'s `DO UPDATE` fires only when the version or the dates differ.
- **A questionnaire at another anchor is a "questionnaire", not a "PROMs follow-up"** — in the General
  notes for the ones removed as well as the ones made, and on `/qa/jobs` (F7).

### 14 Dec 2026: S60, the care-pathway timeline, built (PB-741)

Built as the brief and `answers.md` say. The choices the builder made along the way
([build notes](sessions/S60-pathway-timeline/build-notes.md)):

- **A new package `internal/pathway` holds the steps; the schedule stays in `internal/proms`.** S58 wrote `Dates`, `Decide` and `NextSend` over anchor + offset + window on purpose, and they know nothing about PROMs. `pathway` needs `proms` (for the instruments and `Allowed`), so it imports it and adds the anchors and the kinds on top. Moving the schedule would have churned `jobs` and `httpapi` without changing behaviour.
- **The baseline is a fifth anchor, `baseline`.** S57's baseline is asked *with the HQ* (or once it's sent), not on a date, so it isn't anchor + offset. Keeping it as an anchor value leaves S57 and S58 unchanged and makes the migration a straight move. The four dated anchors are `listing`, `poa`, `operation` and `discharge`.
- **`episode_forms.proms_at` is the step's anchor:** `after_discharge` became `discharge`, and `proms_days` takes −730…730. Every query that said `proms_at = 'after_discharge'` now says `proms_at <> 'baseline'` — "a questionnaire with dates" — **except** the "PROMs follow-up" mark and worklist, which stay `= 'discharge'` (the brief: the worklist is unchanged).
- **Steps carry an `id`.** An information step's episode row (`episode_info_items.pathway_step`) and a task step's task (`tasks.created_by_step`) name it, so a step shows its item once, makes its task once, and a change of the dates finds the same row again. **Form rows keep S58's key** (the questionnaire, the anchor and the days), because a change of procedure must keep a form the patient was already asked for when the **new** pathway asks the same questionnaire at the same time point (S58 verification 6), and that holds across different step ids.
- **The job kind is renamed `proms_followup` → `pathway`:** it opens questionnaires at any anchor and makes the task steps' tasks, so the old name would be wrong.
- **The opt-out covers every scheduled questionnaire**, before the operation as well as after discharge. Answer 5 distinguishes *kinds* (questionnaires vs information vs tasks), not time points, and one switch per episode is what the patient's button says. **The job stays alive for the tasks** while they're stopped. The "coming after your operation" line stays about recovery only (`has_follow_ups` is still `proms_at = 'discharge'`), but **the button is "Stop these questionnaires"** and is offered for any of them (see 15 Dec below).
- **`proms_with_hq` moved onto the pathway** (the brief's default): it is how *that pathway* asks its baseline.
- **The episode's Pathway panel keeps the route `GET …/episodes/{eid}/proms`** (audited `proms.list`), widened to carry `steps`. A new path would have cost an audit action and a round of churn for no behaviour.
- **Admission is not an anchor** (answer 3 names listing, the POA date, the operation and discharge), so the Admit move and its undo schedule nothing.
- **A step whose anchor date isn't known writes nothing at all** — no form row, no information row — so there is never a row the patient could see early. "Waits for the operation date" is read from the episode's own steps.

Recorded in [CLAUDE.md](../CLAUDE.md) and [S60's build notes](sessions/S60-pathway-timeline/build-notes.md).

### 14 Dec 2026: S60's questions, the care-pathway timeline (PB-741, Rahul)

- **Two sessions:** S60 builds the timeline (four anchors; three kinds of step: a form, information, a staff task; the editor; re-dating). S61 adds patient messages, the HQ sent by the timeline, repeats and non-completion flags.
- **Pathways are a shared library of the trust's, and a procedure points to one.** At first Claude recommended keeping the pathway on the procedure, in place of `proms_plan`. Rahul asked why not a library. Claude's reason, that it kept S57 and S58 as they are, didn't hold: episodes copy the steps when they're made either way. Information and tasks are usually common to many procedures, so a library changes them once. Episodes keep their own copy, so a change reaches new episodes only.
- **Anchors:** listing, the POA date, the planned operation and discharge, before or after. A step waits for a date not yet known, and moves when its date moves unless it's done.
- **Information** appears quietly on its day (no message in S60). **The patient's opt-out** stops the questionnaires only.

Recorded in [S60's answers](sessions/S60-pathway-timeline/answers.md) and its brief.

### 13 Dec 2026: S59, PROMs results, the review task and the report

Built as the brief and `answers.md` say (Rahul chose the recommended option for all five questions,
13 Dec). **Plan C9's last session.** The choices the builder made along the way
([build notes](sessions/S59-proms-results/build-notes.md)):

- **Each instrument has one comparable number and one "worse" direction**
  (`packages/clinical/src/promsResults.ts`, `PROMS_MEASURES`): EQ-5D-5L's index (3 places) and an
  Oxford score out of 48, both "a fall is worse". A future instrument where a rise is worse needs a
  line of data, not code. A trust's own recovery check-in has **no** measure, because it is only
  ever asked after discharge, so there is never a baseline to compare it with.
- **A drop is rounded as it is written before it is compared**, so a decision always matches the
  number staff read: 0.57 − 0.5 is 0.06999999999999995 in binary, which would print "fell by 0.070"
  and make no task. Both sides round the same way, and the shared cases
  (`apps/api/internal/proms/testdata/results.json`) keep them in step.
- **The arithmetic is in Go as well as the browser.** The task has to be written in the send's
  transaction, so `internal/proms` holds `Value`, `Thresholds`, `Change`, `Review` and `ReviewNote`
  from `measures.json`; the browser keeps `promsResults` for the panel and the document. This isn't
  the key rule's "Go never evaluates": it is plain arithmetic over two stored numbers, not a
  SurveyJS expression.
- **The thresholds' limits are checked in the handler, not in `settings`.** `internal/proms` imports
  `internal/settings` (for `Allowed`), so `settings` can't import `proms`. `settings.Validate` checks
  only that `proms.thresholds` is an object; `httpapi.checkPromsThresholds` applies each
  instrument's limits, exactly as `checkDocumentTemplates` does for S55's default document. The
  setting's platform default is `{}`: an instrument it doesn't name keeps Preopsis's figure.
- **A table setting's stale save is now general** (`settings.Def.Table()`,
  `settingsPatch.staleTable`): S46's observation ranges and S59's thresholds are both one table in
  one setting, so a page left open must send what it loaded, and `Def.Changed` gives each one its
  own words in the 409.
- **The review task names the form it came from** (`tasks.created_by_proms`, migration 00049), so the
  Tasks panel can say "Added automatically from the PROMs results" rather than naming a rule
  (`created_by_rule`, S43's), and it can never be made twice. 00022's "a person or a rule" check is
  now "a person, a rule or the PROMs results", exactly one of them.
- **"Sent" in the report means the patient was asked** (`episode_forms.opened_at`), so the
  completion rate is completed ÷ asked. A follow-up nobody was asked for — not due yet, or the
  episode ended first — is counted in **Not sent** and never against the rate.
- **The report reads one row per follow-up form and groups them in Go.** Doing the counts and
  averages in SQL would mean writing each instrument's measure again as `result->>'score'` or
  `result->>'index'`; this way the measure stays in one place. Fine for a trust's procedure over a
  date range; `pending.md` says what to do if a very large trust ever makes it slow.
- **Suppression is Go's** (`httpapi.MinReportGroup`, 5): a small group's reply holds nothing but
  `suppressed: true`, so neither the page nor the CSV ever has the numbers.
- **No chart on the panel.** The brief allows one only if Mantine's chart package is already in use;
  `@mantine/charts` (and `recharts`) aren't dependencies of `apps/web`, so the results are a table.
- **The thresholds' defaults are a go-live item.** Preopsis's figures — a fall of 8 in the Oxford Hip
  Score, 7 in the Oxford Knee Score, 0.07 in the EQ-5D-5L index — carry their sources in
  `promsResults.ts` and are marked "made up for testing until a clinician confirms it", as the ASA
  guide and the ASA rules' defaults are (`pending.md`).
- **Nothing new for the patient:** they are not shown their own scores (the brief's own decision),
  which is in `pending.md` for Rahul.

From **test report 1** (13 Dec), both of which reach beyond this session:

- **A plain number is never defused in a CSV** (`httpapi.csvSafe`): the guard that puts an apostrophe
  in front of a cell starting with `= + - @` now leaves a cell that is only a number (`-6.0`) alone.
  The PROMs report's average change is negative on every "worse" row, and an apostrophe makes a
  spreadsheet hold that whole column as text, so it can't be totalled, sorted or charted. A
  spreadsheet reads `-6.0` as the number it is; anything else — `-1+SUM(A1:A9)`, `-6.0 (worse)`, a
  `+44…` mobile, `=HYPERLINK(…)` — is defused exactly as before. This also applies to the audit
  log's export, which shares the guard.
- **The Settings page's stale save answers `code: "stale"`** and shows the shared `SaveError` with a
  **Reload** button, as every other stale 409 in the app does. It had the right words and no button,
  so an admin had to reload by hand; **this fixes S46's observation ranges too**, since both are one
  Settings page over `settingsPatch.staleTable`.

**Test report 2 (13 Dec) passed every case, 23 of 23, with nothing to fix**, and cleared report 1's
blocked phone-width case by rendering the patient's home at a real 390×844 in the repo's own
Playwright, so **S59 leaves no hand checks**. The two fixes above were confirmed in the browser, and
so were the two exploring fixes (the report page refuses a hospital-scoped clinician up front, in the
API's own words; the template editor's sample PROMs rows are the shape a real row has).

### 5 Dec 2026: S58, PROMs follow-ups after discharge

Built as the brief and `answers.md` say. The choices the builder made along the way
([build notes](sessions/S58-proms-followups/build-notes.md)):

- **The schedule is "anchor + offset + window", not PROMs** (PB-741, "PROMs now, timeline-ready"):
  `internal/proms/schedule.go` holds `Dates(anchor, days, window, zone)` and
  `Decide(followups, optedOut, now)`, neither of which knows what is being asked or which date the
  anchor is. A later session adds anchors and kinds by naming them. The line shape stays S57's
  `proms.Line` (`days`, `window`), so nothing in the plan editor or the procedure's JSON changed.
- **A follow-up's job state lives on the form, not the job** (`episode_forms.opened_at`,
  `reminded_at`, `told_at`; migration 00048), so `Decide` is pure and the patient's home and the
  worklist read `opened_at` rather than the clock — a tester moving the QA clock sees one answer
  everywhere.
- **A follow-up form ends in one of four ways:** `submitted`, or `missed`, `opted_out` or `closed`
  with `closed_reason` in words a patient could read (`internal/proms`'s `Reason…`). Only a
  follow-up may hold one; a CHECK keeps an HQ, an assessment and a baseline to open or submitted.
- **A window that closes while the hospital may not ask for the instrument** (PRM-08, the opt-in
  turned off since discharge) **is Closed, not Missed:** it isn't the patient's miss. Until then
  the form waits, in case the opt-in comes back.
- **A follow-up is never asked for once less than a day of its window is left** (6 Dec, test report
  1, F-1): a job whose first look comes very late (a stopped runner, a long outage, a QA clock
  jumped forward) would otherwise text a patient about a questionnaire that shuts before they
  could answer it. Such a form is **Missed** with the reason "the window closed before the patient
  could be asked" (`proms.ReasonNotAsked`), so staff can see nobody was ever asked. A window of a
  day or less still opens on its one day. It's a duration, not a calendar day, so no zone is
  needed (`proms.tooLateToAsk`).
- **Every automatic line about a follow-up names it**, and one line per episode carries the count
  ("2 PROMs follow-ups closed: the patient closed their account"), so two follow-ups on an episode
  never write the same line twice (6 Dec, test report 1).
- **Found while testing, not fixed (a gap for plan C9):** when staff fill the HQ in for a patient
  who never signed in, there is **no patient account**, so the follow-up message's "please sign in"
  route has nothing to send them (the sign-in page's neutral wording is right for privacy). Such a
  patient has to use their original invite link first. Worth an invite, or a staff-sent link, when
  C9's follow-up work is finished.
- **Auto-archive still runs before the follow-up job in one run** (S22's ordering), so the run that
  marks the last follow-up Missed doesn't archive the episode; the next one does. In real
  operation the window closes at local midnight and the auto-archive runs at 02:00, so that is the
  same night.
- **The PROMs follow-up worklist is shown only where PROMs are on** (`episode.Worklists(soonDays,
  promsOn)`), but `IsWorklist` still accepts it, so asking for the list elsewhere gives an empty
  one rather than a refusal.
- **The patient may stop the follow-ups before being asked:** a follow-up that isn't due yet still
  offers "Stop these follow-up questionnaires" on their home (the card lists nothing), because that
  button is the only way to say no in advance; once every follow-up is over, nothing is offered and
  the "These follow-up questionnaires have been stopped…" line stays (6 Dec, test report 1;
  reworded 7 Dec, test report 6).
- **"Not told" is a badge, not an extra line**, and comes before Reminded, Started and Due, because
  it's the state that needs a phone call; the dates line still says when the patient was asked.
- **A follow-up is never pre-filled from the pre-operative HQ** (6 Dec, verification 1): S57's
  "pre-fill a baseline from this episode's HQ" (PRM-02) applies to `proms_at = 'baseline'` only.
  A trust's recovery check-in is built in the HQ editor from the same starter library, so its
  questions carry the **same keys** as the HQ's and would have opened months later already filled
  in with the patient's pre-operative answers. Carrying answers forward is right for the next HQ
  (S25) and wrong for a measure of how the patient is now, which is the point of PRM-03.
- **A discharge while an episode's follow-ups are stopped makes them Opted out, not open** (6 Dec,
  verification 1). An open form nobody may be asked for would hold up the auto-archive for ever
  (`ArchiveDue` waits for open follow-ups), stay off the PROMs follow-up worklist (which needs
  `opened_at`) and never come back, because a resume reopens only `opted_out` rows. Made Opted out,
  a resume brings back the ones whose window hasn't closed. The discharge's General notes line
  counts only the rows actually written, and says they won't be asked for while they're stopped.
- **The whole PROMs block on the patient's home follows the episode's state and PROMs at the
  hospital** (6 Dec, verification 1), as the staff mark and the worklist do: a cancelled or
  archived episode, or one at a hospital with `feature.proms` off, shows nothing about follow-ups,
  not even "These follow-up questionnaires have been stopped…".
- **A form is started once any of its Question Sets is** (6 Dec, verification 1): a licensed
  instrument has one set, but a trust's check-in has as many as it was built with, so the panel and
  the home read the whole form (`formsStarted`), not its first set.
- **The last day a follow-up can be answered is worked out on the server** (`lastDay`, the
  hospital's own YYYY-MM-DD; 6 Dec, verification 1). A window closes at the hospital's local
  midnight, so a browser in another time zone turned that moment into a different day and told the
  patient the wrong date. The web app now formats a date, not a moment (`formatDayOf`).
- **One follow-up message a run, however many questionnaires are due** (6 Dec, verification 2).
  The due message and the reminder name no procedure and no instrument (answers 3), so a message
  per form was literally the same text and the same email twice over — and the seed's own hip and
  knee plan asks two instruments at every time point, so it was the default, not an edge case.
  PRM-03 reads "the patient gets **an** SMS and email", and the patient's own wording is one line
  for the group ("6 months after your hip replacement: 2 short questionnaires"). The per-form steps
  (`opened_at`, `reminded_at`) are unchanged, so nothing is asked for twice; `told_at` is stamped on
  every form the one message covered, so "Not told" still means nobody was told; the General notes
  get a line per form opened plus one send line naming the follow-ups it covered. Same shape as
  S51's "file shared" message, which is also once per episode.
- **A follow-up can't be answered once its window has closed** (6 Dec, verification 2). Between the
  hospital's local midnight and the job's next look (a backoff of up to 6 hours, a stopped runner,
  an outage — locally, for ever until a tester presses "Run as of") the form is still `open`, and
  the patient could open, save and send it as though it were in time. PRM-03's window is what makes
  a "6-month" score a 6-month score, and S59 will report on these as if it held, so `followupOpen`
  refuses past `closes_at` in the same words as a Missed one, and `SubmitPromsForm` checks it too (a
  baseline has no window). The form is left `open` for the job to mark Missed, so nothing else
  changes.
- **The patient's home says follow-ups are coming before it offers to stop them** (6 Dec,
  verification 2). The home lists a follow-up only once the hospital has asked for it, so from the
  discharge until the first due day — up to 180 days on the seeded plan — the card drew **Stop these
  follow-up questionnaires** with no heading and nothing above it, offering a way to stop something
  the patient had never been told about. One line now says what's coming (`comingNote`). The button
  still shows that early, because it's the only way to say no in advance.
- **A group heading counts the rows it heads** (7 Dec, test report 4). The patient's home lists
  every follow-up at a time point, answered or not, but the heading counted only the ones still
  waiting, so a pair with one already sent read "6 months after your operation: **1** short
  questionnaire" over two rows. `followupTitle` now picks the follow-ups out of the episode's
  questionnaires itself, so the heading and the rows can't disagree; the alternative, dropping the
  count, loses the one number a patient reading several groups wants.
- **The PROMs card names the baseline only when the episode has one** (7 Dec, test report 4). "Before
  the operation, asked with the HQ as its last sections." stood as a heading with nothing under it,
  straight above "After discharge", on a procedure whose plan is follow-ups only — which is what a
  check-in-only or late-PROMs procedure looks like. It's now the pure `baselineText(forms, withHq)`,
  "" when no form is a baseline.
- **A change of procedure remakes a discharged episode's follow-ups** (7 Dec, verification 3,
  answer 9). S57's "a change of procedure swaps the PROMs forms nobody started" deleted every open
  PROMs form, so once S58 added follow-ups it swept those up too — and only baselines were made
  again, because the follow-ups are made at discharge. Correcting the procedure after the operation
  ("it was a hip, not a knee") is exactly when someone changes it, and the plan's instruments depend
  on it, so the opened follow-up disappeared with no General notes line, the panel showed "After
  discharge" with nothing under it, and the episode auto-archived without the patient ever being
  asked. Now `DeleteUnstartedBaselineForms` takes the baselines only, and a **discharged** episode
  goes through `remakeFollowups`: the old plan's unstarted follow-ups go, the new plan's are
  scheduled from the stored discharge date, the job follows, and one General notes line says both.
  A started or completed follow-up stays, with its answers. Before the discharge there is nothing
  to remake: the forms are made then, from the plan the episode holds by then.
- **A follow-up message goes at 09:00 at the hospital, not at local midnight** (7 Dec, verification
  3, answer 10). `Dates` put the due moment at the local start of the day and the jobs Lambda runs
  every 15 minutes, so the "how are you getting on?" text and email reached the patient within a
  quarter of an hour of **00:00** — six months after a hip replacement, in the middle of the night.
  The rest of the codebase never picks its own moment to message: the HQ's reminders keep the
  invite's hour (`jobs.Due` counts from `invited_at`), and the auto-archive runs at 02:00 *because
  it sends nothing*. `proms.SendHour` is 09:00 in the hospital's own zone, which is a working hour
  in every zone and keeps the due *day* the plan's day; the one reminder follows 7 days later at the
  same hour, because it counts from the due moment. The window still closes at local midnight, so
  `lastDay` is unchanged. **Not a setting** (Rahul): one decent hour everywhere.
- **A cancelled episode's follow-ups can't be stopped or started again, and the auto-archive closes
  them** (7 Dec, verification 3). The staff opt-out routes refused an archived episode but not a
  cancelled one, so a resume after a cancellation flipped `opted_out` rows back to `open` for ever:
  the job finishes on its first run (it leaves cancelled episodes out), nothing is ever asked for,
  and the episode wore the "PROMs follow-up" mark. Both routes now use the same `readOnly(status)`
  as every other write to an episode (the patient's own route was already refused by `loadForm`).
  And `Runner.archive` closes the open follow-ups with `proms.ReasonArchived` and the same General
  notes line a clinician's Archive writes: `ArchiveDue` waits for an open follow-up under the
  discharge rule, but the "months without activity" rule covers a cancelled episode and doesn't.
  The wording now lives in `internal/proms` (`FormsNote`, `ClosedNote`), so the handlers and the
  job can't drift apart.
- **An answered follow-up no longer says "open until …"** (7 Dec, verification 3's browser check):
  the window beside a **Completed** row read as if the hospital were still waiting for it.
- **Tested 6 Dec 2026:** [test report 2](sessions/S58-proms-followups/test-report-2.md), all passed
  (27 of 27, 1 blocked), then [test report 3](sessions/S58-proms-followups/test-report-3.md) after
  verification 1's fixes, **all passed** (30 of 30, 0 blocked): VT-1…VT-5, the cases they point back
  to and the regression set. **Phone width (390×844) is no longer a hand check:** the round-3 tester
  rendered the patient's home, the Stop confirmation and the stopped state in a real 390×844 Chrome
  viewport with the repo's own Playwright (`e2e/.venv`), with `scrollWidth == clientWidth == 390`
  and no console errors. No hand checks are left.
- **The test plan's VT-2 described a button the UI doesn't offer** (test report 3): **Stop the
  follow-up questionnaires** is shown only while a follow-up is waiting, so it isn't on the PROMs
  card before the discharge. That's the intended rule, so the plan was corrected to the reachable
  route (discharge → stop → undo → discharge again), which proves the same finding.
- **Tested again 7 Dec 2026:** [test report 4](sessions/S58-proms-followups/test-report-4.md),
  **all passed** (27 of 27, 0 blocked) after verification 2's three fixes — VT-6…VT-8, the cases
  they reworded, the whole regression set and the main happy paths. The two wording faults it found
  while exploring are the two bullets above, fixed test-first the same day; VT-9 and VT-10 cover
  them in the test plan.
- **Claude in Chrome can go unreachable for a whole test round** (7 Dec, environment, on Rahul's
  Mac): `tabs_context_mcp` and `navigate` timed out five times while the extension reported two
  connected browsers, usually a modal or wedged tab left in that Chrome by an interrupted earlier
  round. The round isn't lost: the repo's own Playwright (`e2e/.venv`) drives a real Chromium
  through the ordinary UI, including a true 390×844 viewport, which is how reports 3 and 4 ran their
  phone-size cases.
- **A `datetime-local` input can't be *typed* into through Claude in Chrome, but its value can be
  set** (7 Dec, test report 6; corrected 8 Dec, test report 8's "found while exploring" 3,
  environment): synthetic keystrokes don't move between the segments, so "14122026" landed in
  `/qa/jobs`'s **Run as of** as the year 202603 — but the extension's `form_input`, which sets the
  value rather than typing it, works, React picks it up and the run reports the exact moment back.
  That is the easy route; the **Now + N days** buttons and **ArrowUp** on a segment still work, and
  are how reports 6 and 7 set their run moments. The app is fine in a real browser; it was the
  extension's typing only.
- **A held PROMs follow-up is looked at again each morning, not only when its window ends**
  (7 Dec, verification 4, finding 1; Rahul's alternative left open as a preference). A follow-up
  the hospital may not ask for **now** (PRM-08) waits rather than being Missed, but the job used to
  set its next wake to `closes_at` alone, and nothing else ever wakes it, so the opt-in coming back
  changed nothing: an instrument switched off for the one due day lost the whole window for every
  episode due that day, silently. The hold now wakes at the earlier of `closes_at` and
  `proms.NextSend(now, zone)` — the next `proms.SendHour` at the hospital. **Why daily re-looking
  rather than closing the form at once** (the verifier's other option): the opt-ins are meant to be
  switched (ORG-05), and PRM-03 exists to collect PROMs, so the default that keeps more of them
  wins; the window's end still closes the form, so nothing is lost without a reason either way. One
  line reverses it if Rahul prefers.
- **The patient's home never names a follow-up they weren't asked for** (7 Dec, verification 4,
  finding 2). `homePromsOf` skipped only `not_due`, so a follow-up that ended **before** the job
  opened it (Missed because the window was nearly over, Opted out by a discharge while they were
  stopped, Closed because the hospital stopped using the instrument) was listed with "The time for
  answering this has passed." about something the patient was never shown. The rule is now
  "no `opened_at`, whatever the status", beside the baseline's "not until the HQ is sent".
- **The questionnaires answered before the operation have their own heading** (7 Dec, verification
  4, finding 3; report 5's "found while exploring" 1): "Questions you answered before your
  operation" once they are sent, with "After your operation" over the line saying more are coming.
  One heading over both read as if the answered pair were still to come.
- **Tested again 7 Dec 2026:** [test report 6](sessions/S58-proms-followups/test-report-6.md),
  **all passed** (19 of 19, 0 blocked) after verification 4's three fixes — VT-15…VT-17, the two
  cases they reworded (T-10, T-17), the whole regression set and the main happy paths. The staff
  side ran through Claude in Chrome; phone width 390×844 was rendered in the repo's own Playwright
  Chromium again, because `resize_window` is a no-op in that Chrome window. The one wording fault
  it found while exploring is the next bullet, fixed test-first the same day.
- **The patient's home never says the patient asked for the stop** (7 Dec, test report 6's "found
  while exploring" 1). Either side can stop an episode's follow-ups — the patient on their home, or
  staff on the episode with a reason (PRM-04) — but the home said "You've asked us to stop these
  follow-up questionnaires" either way, telling a patient they had made a request they never made
  (the tester's case: "clinical team decision, patient not asked"). The home is told only *that*
  they are stopped (`promsStopped`), so the words are now true whoever stopped them:
  `stoppedNote` = "These follow-up questionnaires have been stopped. If you change your mind,
  please contact the hospital.", and a stopped row's own line is "These questionnaires have been
  stopped." **Why not two sentences** (a new `promsStoppedByHospital` on the home): naming the
  hospital would be as wrong the other way round when the patient did ask, and one neutral sentence
  needs no API field; staff still see exactly who stopped them, when and why.
- **The answered baselines sit below the follow-ups once the hospital has asked for them** (7 Dec,
  test report 6's "found while exploring" 2, left as it is). Before the first due day the card
  reads "Questions you answered before your operation" → "After your operation" → the coming line;
  afterwards the follow-up group comes first and that block drops beneath it. The block moving is a
  little unsettling, but the thing the patient must act on belongs at the top of the card, and both
  groups carry their own heading, so nothing reads wrongly. Reversing it would bury a live
  questionnaire under questions already answered.
- **A follow-up nobody was asked for belongs to the discharge that dated it, not to its status**
  (7 Dec, verification 5, finding 1). A PROMs follow-up means "N days after **this** discharge",
  but every path that removed or re-dated one looked only at `status = 'open'`. A form the patient
  had never been asked for whose status had moved on — Opted out by a stop (or by a discharge made
  while they were stopped), Missed because the window was nearly over, Closed because the hospital
  stopped using the instrument — could then neither be removed by the undo of the very discharge
  that dated it nor moved by a corrected date. Two ordinary staff actions went wrong: stop → undo →
  start again left ghost rows and a live job on an **Admitted** episode, so the patient would be
  texted about an operation the record says didn't finish; and stop → undo → re-discharge on the
  right date left the forms dated from the wrong one, with `AddFollowupForm` conflicting for ever,
  so the time point was lost in silence and the General notes said nothing. Both queries now take
  `status <> 'submitted' AND (status = 'open' OR opened_at IS NULL)` with no patient answers, and
  `AddFollowupForm`'s `DO UPDATE` sets `status` and `closed_reason` from the new discharge as well
  as the dates. **Why not "no `opened_at`" alone** (the verifier's wording): that kept an
  opened-but-unanswered form through a change of procedure, which contradicts answer 9 ("the old
  plan's **unstarted** follow-ups go"). The rule above keeps answer 9 and still keeps a Missed or
  Closed form the patient really was asked for, because that row records that they were asked.
  **Why not also refuse a resume unless the episode is Discharged** (the verifier's belt-and-
  braces): staff legitimately stop the follow-ups **before** the operation and start them again
  while the episode is Admitted, and with the removal fixed there is no ghost row left to revive.
- **Tested again 7 Dec 2026:** [test report 7](sessions/S58-proms-followups/test-report-7.md),
  **all passed** (28 of 28, 0 blocked) after verification 5's fix — VT-18(a/b/c), the five cases
  the round-9 wording touched, the whole regression set R-1…R-6 and the main happy paths. Staff
  side through Claude in Chrome; phone width 390×844 in the repo's Playwright Chromium again. The
  one wording fault it found while exploring is the next bullet, fixed test-first the same day; its
  other notes were corrections to the test plan, not the code (a re-discharge's note is honestly
  singular when it writes one row; `/signin` rightly sends nothing to a patient with no account).
- **The patient's home goes on saying follow-ups are coming until one is theirs to answer** (7 Dec,
  test report 7's "found while exploring" 2). `comingNote` fell silent as soon as **any** follow-up
  was listed, but a listed one may be over: after a corrected discharge date the card held an
  answered EQ-5D-5L while a newly scheduled Oxford Hip Score, not yet due, was invisible to the
  patient (nothing with no `opened_at` is listed), so the card promised nothing about a
  questionnaire that was coming. The test is now "is a listed follow-up the patient's to answer
  now" (to do or in progress), not "is one listed". **Why not a new field from Go**: the home
  already says whether a follow-up is still waiting (`promsFollowUps`, `status = 'open'`), so the
  browser has everything it needs; the line still disappears the moment there is something to
  answer, which is what verification 2's finding 3 asked for.
- **A change of procedure never re-asks a follow-up the patient has already been asked for**
  (7 Dec, verification 6, finding 1). `remakeFollowups` deleted every open unanswered follow-up and
  then made the new plan's, so a plan asking the **same instrument at the same time point** got a
  brand-new row: the patient was texted and emailed a second time for the same questionnaire, and
  `opened_at`, `told_at`, the reminder clock and the window they had been given all restarted. The
  seed's own Total hip and Total knee plans both ask EQ-5D-5L at 180 days, so correcting hip → knee
  inside a window did it. `DeleteUnstartedFollowupForms` now takes **`keep`** — the lines the
  caller is about to write, as `'<proms>:<days>'` — and spares a row with `opened_at IS NOT NULL`
  that is in it; `AddFollowupForm`'s own guard then leaves it alone and counts nothing, so the note
  stays honest. A line the new plan does **not** ask for still goes, asked for or not (answer 9).
  **The undo passes no lines**, so it still removes an open follow-up even when the patient was
  asked for it: an undo says the discharge never happened, so the asking must stop (the one
  question the verifier left open; Rahul can settle it either way with one line). **Watch the
  `coalesce` on the argument**: `= ANY(NULL)` is NULL, so a nil array would have made the delete
  match nothing and silently broken the undo.
- **A General notes line names each time point once, with how many forms** (7 Dec, verification 6,
  finding 2): "2 PROMs follow-ups scheduled: 180 days after discharge", not "180 and 180 days".
  The count is `proms.FormsNote`, as every other follow-up line, and the days are sorted and
  deduplicated.
- **The PROMs follow-up worklist's list follows the opt-in, not just its tab** (7 Dec, verification
  6, finding 3): `GET …/episodes?worklist=proms_followup` answers an empty list where PROMs are
  off (the hospital's effective settings, or `promsOnInTrust` for "All hospitals"). Nothing leaked
  — they were the caller's own hospital's episodes — but the tab was hidden while the URL typed by
  hand still listed them, and the episode's own `promsFollowUp` mark already followed the opt-in.
  The key is `episode.PromsFollowupWorklist`; `IsWorklist` still accepts it everywhere, because
  whether a place may ask for that list is the handler's check, not a 400.
- **"Fill in for the patient" goes when the window closes, not when the job notices** (7 Dec,
  verification 6, finding 4): `canFillIn(f, now)` (`promsWords.ts`, moved out of `PromsPanel.tsx`
  so it is tested) also asks that now is before `closes_at`. Between the window's local midnight
  and the job's next look the panel offered a button `followupOpen` refuses — for ever on a machine
  where nobody runs the jobs.
- **Tested again 8 Dec 2026:** [test report 8](sessions/S58-proms-followups/test-report-8.md),
  **all passed** (28 of 28, 0 blocked) after verification 6's four fixes — VT-19…VT-22, the three
  cases the round-12 wording touched, the whole regression set R-1…R-6 and the main happy paths.
  **Nothing in the code changed because of it:** all three of its notes from exploring are about
  the test harness, and `test-plan.md` now says so (the next two bullets, plus the corrected
  `datetime-local` bullet above).
- **A tester's "run the jobs as of <day>" must be past 09:00 *at the hospital*** (8 Dec, test
  report 8, environment). `proms.SendHour` is 09:00 in the hospital's own zone, so on Rahul's Mac
  (IST, +5:30) the test plan's "D + N days at 10:00" is 04:30 in London and opens nothing — the run
  reports no PROMs work and the follow-ups stay Not due, which reads like a fault. Report 8 used
  **21:00 local** (15:30 London) for every run. The product is right; it's the plan's clock
  arithmetic, and the same trap waits for anyone testing from outside the deployment's country.
- **Backdating a discharge races the local jobs timer** (8 Dec, test report 8, environment). The
  local runner ticks every 60 seconds as of **real** time, so the moment an episode is discharged
  with a date 11 days ago its follow-ups are marked "Missed: the window closed before the patient
  could be asked" before a tester can press "Run as of" an earlier moment. Fill in both forms
  first, then submit the discharge and run the jobs straight after. Only a harness problem — real
  time never runs backwards — but it costs a round of setup if you don't know it.
- **Verified 13 Dec 2026** ([verification 7](sessions/S58-proms-followups/verify.md)): all four of
  verification 6's findings fixed and checked, `make lint test test-integration` green, and the
  riskiest parts walked again in the browser (the worklist gate with PROMs off *and* on, the panel,
  Trust B refused on every follow-up route including the new opt-out, and the patient's home
  reading the hospital's own last day from a browser at +05:30). One minor thing went to
  `pending.md` under Rahul's answer 15 and didn't block.
- **The seed resets a seeded trust's and hospital's settings to `{}`** (13 Dec, verification 7;
  `apps/api/cmd/seed/main.go`). `feature.proms` defaults to **false**, so any `make migrate seed` —
  which a conductor restart runs — switches PROMs off for Trust A again and the PROMs card, the
  tab and the patient's follow-ups all vanish. Turn the opt-ins back on from the platform console
  before testing PROMs, as the test plan's Setup says; it is not a fault in the work.
- **No end-to-end test for the timing** (plan C9: journeys don't time-travel). The job is covered
  by unit tests on `Decide` and by API → database tests that move the clock.

### 5 Dec 2026: sessions run by a script, with fresh agents (Rahul)

- **S58's answers (asked in chat before its first scripted run):** every recommended option. The episode stays Discharged with a "PROMs follow-up" mark; follow-ups are made at discharge; new due and reminder templates; opt-out per episode; "Not told" on the worklist; cancel or archive closes them. ([answers.md](sessions/S58-proms-followups/answers.md))
- **PB-741, the general care-pathway timeline: "PROMs now, timeline-ready"** (Rahul). S58 builds only PROMs follow-ups, but as a pure Go schedule over "anchor + offset + window" lines, so a later session can add anchors (listing, POA date, planned operation), kinds (HQ send, information, task, message) and an editor without rewriting it. **Why:** no buyer has asked for pathways beyond PROMs yet, and widening S58 would roughly double it and push S59 and C10 back. Building S58 this way keeps that later session cheap. **That session comes after S59; its brief isn't written yet** (§5). PB-741's Decision field in Jira still needs this text (Jira couldn't be reached on 5 Dec).

- **Automatic runs now go through a script conductor, `make run-sessions FROM=S58 [TO=S59]` (`tools/conductor/conductor.py`).** Every builder, tester and verifier is a fresh headless `claude -p` process (permission mode `auto`) that has seen nothing before it. A new builder does the build and every fix round, picking up from `build-notes.md`.
  - **Why:** the in-chat `/run-sessions` still needed watching. It lives in one chat that must stay open, its agents died on network errors or sat idle (S52: three `ENOTFOUND`s, then 5 hours idle), and S57 went past its limits. The script runs in a terminal, retries an agent that crashes or prints nothing for 45 minutes (3 tries, killing anything the agent started), restarts the app before each test round and verification, and works out where a session stands from its folder plus `.conductor/<id>.json` (gitignored). Run it again after any stop and it carries on.
  - **It stops for Rahul only** for unanswered questions (the brief's "Ask Rahul first" with no `answers.md`, or a builder's `questions.md`), a limit or a BLOCKED agent, with a Mac notification. Answers go in the session's `answers.md`.
  - **Rejected:** hardening `/run-sessions` (still one long chat); a Workflow (also inside one chat, and can't stop to ask); Claude cloud sessions (below). `/run-sessions` stays for runs in a chat.
  - The decisions (`after`, `infer_step`, `read_folder`, `prompt`, `session_range`) are pure functions with unit tests (`tools/conductor/test_conductor.py`, part of `make test`). Details: [sessions/README.md](sessions/README.md), "Automatic runs with no chat open".
- **Limits raised to 6 test reports and 3 verifications per session** (from 4 and 2, 12 Oct), for the script and `/run-sessions`. **Why:** S57 needed exactly 6 and 3. Running the script again after a limit means "one more round".
- **Claude cloud sessions: not now.** They cost the same (plan usage, no charge for the machine), but they clone from GitHub, so every run starts with a push of `master`, which also starts the pipeline. The repo is public (23 Oct), and the Claude in Chrome tester isn't documented for cloud sessions. Revisit for overnight runs once the repo is private, the tester can use headless Playwright, and work branches don't deploy.
- **Jira brought up to date with what's built** (Rahul asked): PB-183, PB-193, PB-373, PB-410 and PB-414 (the Build sub-tasks of C5, C6, C7 and C9's documents) and the story PB-372 (auto-triage, by the PB-420 rule of 19 Nov: development done, clinical sub-tasks stay open) are **Done**. PB-129/PB-130 (FIL-06 photo requests not built), PB-234, PB-408, PB-409, PB-413 and PB-182 got a comment saying what's built and what's left. The 12 "Already have" stories were left alone: their sub-tasks are real work still to do.

### 1 Dec 2026: S57 verification 2 (needs fixes: three faults, fixed test-first; retested 4 Dec, test report 6 all passed)

([verify.md](sessions/S57-proms-plans-baseline/verify.md); [build notes](sessions/S57-proms-plans-baseline/build-notes.md))
- **The card's button on a PROMs form fills an untouched form again itself, under the episode's lock, before comparing `shown`.** Reason: the check from test report 4 compared with the stored row, which is only as new as the last load, so a page that skipped the load could confirm an answer the patient had since changed (against Rahul's answer 7). The browser loads first too.
- **An instrument's platform version is looked for before it's locked, and locks are taken in order of instrument.** Reason: the lock is shared by every trust and was held to the end of each New episode's transaction; two plans in opposite orders deadlocked (a 500).
- **Gotcha: inside a transaction, read only through its own `q`, never `s.q`** (or a helper that uses it, such as `hospitalSettings`; use `settingsIn`). A second connection can stop the whole API when the pool is used up. `withOneConnection` in `proms_concurrency_integration_test.go` tests a route for it.

### 30 Nov 2026: S57 test report 4 (8 of 8 passed; one fault from exploring, fixed; test report 5 all passed, 7 of 7)

([test report 4](sessions/S57-proms-plans-baseline/test-report-4.md); [build notes](sessions/S57-proms-plans-baseline/build-notes.md))
- **A PROMs form's card button sends the answers its card showed (`shown`), and Go refuses it (409, with a Reload) if they aren't the stored ones**, also once another tab has answered the card. Reason: an untouched baseline is filled again from the HQ at the same revision (it must stay at 1, so it isn't "started"), so an out-of-date tab could confirm, then save over, answers it never showed (F1). Chosen over moving the revision on at each refill, which would need a migration changing `episode_answers.started`. The HQ's own cards are unchanged: they're filled once (S28).

### 30 Nov 2026: S57 test report 3 (12 of 12 passed; one fault from exploring, fixed; to be retested)

([test report 3](sessions/S57-proms-plans-baseline/test-report-3.md); [build notes](sessions/S57-proms-plans-baseline/build-notes.md))
- **An untouched pre-filled baseline follows the HQ (Rahul, 30 Nov).** Each time it's loaded, a PROMs form the patient hasn't saved and whose card they haven't answered is filled again from the HQ's answers now (changed or cleared); once touched it's never changed. Reason: the patient was shown, and could confirm, an answer they had since changed in the HQ. (`RefillPromsAnswers`, `ClearUntouchedPromsPrefill`; it stays at revision 1, so it still isn't started.) The HQ's own pre-fill is unchanged: once per form (S28).
- **A PROMs answer whose save failed holds the HQ's Send back**, and the list says which one ("Open it to try again before you send."). Reason: Send froze the answer it replaced, so the score was wrong (F1). The HQ's own sets already did this (S02a).
- **Opening a PROMs section doesn't reload the HQ while any section has an unsaved change**, which the reload would drop (verification 1, note 5).

### 29 Nov 2026: S57 verification 1 (needs fixes: two faults, both fixed test-first; to be retested)

([verify](sessions/S57-proms-plans-baseline/verify.md); [build notes](sessions/S57-proms-plans-baseline/build-notes.md))
- **The browser's "started" for a PROMs section is Go's rule exactly** (`setStarted`, `features/patient/prefill.ts`, the same as `episode_answers.started`): saved past the revision it was made with, or its card answered. Reason: the HQ's Send dialog said a pre-filled, untouched PROMs form "is sent too" when Go rightly leaves it open (finding 1).
- **The HQ's Send skips a PROMs form that was sent on its own meanwhile** (`sendStartedProms`): the other send has its result and note. Reason: it made the patient's whole HQ send fail with a 500 (finding 2).

### 28 Nov 2026: S57 test report 1 (21 of 23 passed; both failures fixed; test report 2 all passed, 11 of 11)

([test report 1](sessions/S57-proms-plans-baseline/test-report-1.md); [build notes](sessions/S57-proms-plans-baseline/build-notes.md))
- **The PROMs plan's number boxes don't clamp** (`clampBehavior="none"` on "Days after discharge" and "Open for (days)", `ProceduresPage.tsx`): what's typed goes to Go, whose `proms.ReadPlan` message is the only check. Reason: Mantine's NumberInput clamps to its `min`/`max` on blur, so 800 was saved as 730 without a word (F1).
- **The episode's PROMs card is read again after a change of procedure** (`EpisodePage.tsx`, the Edit procedure's `onSaved`, only while `promsOn`). Reason: the change swaps the PROMs forms, and the card, read once because each read is an audit row, kept the old ones with a Fill in link to a deleted form (F2).
- **Fill in for the patient on a PROMs form names the questionnaire** in its banner, and a form of one section says "0 of 1 section complete" (the HQ's count too).

### 28 Nov 2026: S57 built (the PROMs plans and the baseline; builder's choices; for manual testing)

([build notes](sessions/S57-proms-plans-baseline/build-notes.md))
- **A plan line is `{instrument | checkIn, at, days, window}`**, `at` being `baseline` or `after_discharge`; a baseline has no days or window (they're the follow-up's: S58), and **a check-in is asked after discharge only** (a recovery check-in). Go alone checks the shape (`proms.ReadPlan`, a 400 naming the line); the editor builds lines from menus. Reason: no second copy of the rules to keep in step.
- **The PROMs forms use the HQ's own handlers and form screens,** with `{pfid}` naming the form (not `{fid}`: the patient's file download already uses it). Reason: the saving, stale-save checks, pre-fill card and markers, Fill in for the patient and the audit come with them; only the send differs.
- **Inside the HQ, the PROMs are kept as their own forms:** the HQ's GET sends them, each section saves on its own form's routes, and the HQ's Send sends each one started in the same transaction. One not started stays open on the home card. Reason: S57 answers 4 and 5, and the 6-month comparison (S59) needs each instrument as its own form.
- **A baseline is pre-filled from this episode's HQ on each open while it has no answers** (*extended 30 Nov: and while it's untouched, see S57 test report 3*; not once per form, as an HQ is), so a section opened after the HQ's sets were answered gets them; the HQ's form loads again before opening one not started. Nothing typed is ever overwritten.
- **The score is the evaluate service's new `proms` operation** (packages/clinical's `promsResult`), stored in `form_outputs` like an HQ's result; a failure is stored and the send goes through. Reason: the key rule (Go never scores) and S41's fail-safe.
- **A PROMs section's number boxes keep what was typed** (`withTypedNumbers`: the min and max become a check). Reason: found by hand: the patient's form saves as they type, and SurveyJS keeps the last number in range, so "150" was stored as 15 with the section Complete. **Gotcha:** any patient-form number box with min/max has this trap; the HQ's own number boxes use a validator instead, but its year box has a min (1900): to check (pending.md).
- **Not built:** the HQ's reminders don't mention a baseline not yet sent (the brief's question 5 (a) suggested it; S58's PROMs messages are the place), and no `episode_hq` view (the HQ joins stay as they are; nothing needed it).

### 28 Nov 2026: S57's answers (Rahul, asked at the start of `/build-session S57`)

([S57 answers](sessions/S57-proms-plans-baseline/answers.md))
- **A procedure's PROMs plan is set by whoever manages procedures** (whole-trust super clinicians and admins), on the procedure's page.
- **The plan is copied onto the episode when it's made,** like Information; changing the procedure swaps only the forms nobody has started; a later plan edit changes new episodes only. Reason: a patient who was given a baseline shouldn't see it vanish.
- **A plan may name an instrument a hospital hasn't opted in to;** an episode there skips that line, and the episode page says why. Reason: ORG-05, some hospitals in a trust can have a feature and others not.
- **The baseline is asked inside the HQ by default** (*changed from the brief*, Rahul's suggestion): to the patient it's one questionnaire, the PROMs as the HQ's last sections with one Send, but each stays its own form underneath. The procedure's plan chooses "Ask with the HQ" (default) or "Ask separately after the HQ is sent". Reason: separate things to fill in meet resistance; kept separate underneath because the 6-month repeat is compared with it, the licence is per hospital while an HQ is shared, the instrument follows the operation, and its wording is locked.
- **A baseline never holds up the episode;** inside the HQ the patient may send without it ("not completed"; a half-answered Oxford score is Incomplete). Reason: a missing PROM mustn't delay a pre-assessment.
- **Staff may fill in a baseline** through Fill in for the patient, recorded as on the patient's behalf. Reason: baselines are often taken in clinic.

### 28 Nov 2026: S56 verification 1, finding 4 (Rahul)

- **A check-in's patient questions may carry disclosures** (flags and codes for staff; e.g. "How is your wound?" → "Leaking" flags "Wound problem"). Publish keeps allowing them; only clinician-only *elements* are refused (`chapter.CheckInProblems`, `checkInProblems`), so answer 5's "no clinician-only content" means elements. Reason: warning staff when a recovery answer needs attention is what a check-in is for, as with HQ answers; the patient never sees them, like the optional score. The PROMs sessions (S57–S59) show them to staff with the check-in's results. ([verify.md](sessions/S56-proms-instruments/verify.md), finding 4.)

### 28 Nov 2026: S56 test report 1 (20 of 22 passed; both failures fixed; test report 2 all passed, 11 of 11)

([test report 1](sessions/S56-proms-instruments/test-report-1.md); [build notes](sessions/S56-proms-instruments/build-notes.md))
- **A check-in's publish rule runs in the browser too** (`checkInProblems`, `packages/clinical/src/checkIn.ts`), with Go's `chapter.CheckInProblems` as the guard; one cases file (`apps/api/internal/chapter/testdata/checkin.json`) keeps both in step. Reason: the Publish window replaced Go's 422 problems with the key problems it fetched again, so a refused check-in showed nothing (F-1).
- **A PROMs instrument's survey reports its answers as typed and shows its errors at once** (`promsSurvey` in `proms.ts`); EQ-5D-5L's scale needs a whole number. Reason: SurveyJS keeps the old value when a number is out of range, so the result showed a number the box no longer held (F-2). S57's patient form should use `promsSurvey`.
- **Gotcha (SurveyJS 3.1):** a `text` number box with `min`/`max` *refuses* an out-of-range value (the model keeps the old one, no value-changed event) and shows the error only in `checkErrorsMode: "onValueChanged"`; `onValidateQuestion` still sees the typed value.

### 28 Nov 2026: S56 built (the PROMs library; builder's choices; for manual testing)

([build notes](sessions/S56-proms-instruments/build-notes.md); [test plan](sessions/S56-proms-instruments/test-plan.md))
- **The instruments are `packages/clinical`'s `proms.ts`** (wording, options, owner, licence, source, scoring), written to Go's `internal/proms` by `npm run proms -w packages/clinical`; Go never scores them. Reason: as the assessments (S47): one definition, the key rule.
- **The wording was checked word for word on 28 Nov:** EQ-5D-5L against EuroQol's sample UK (English) v1.3; the Oxford scores against an NHS trust's published copy of the forms (the two differ slightly on purpose, kept as printed). The value set against the paper's Table 4 (open access), whose worked examples are the tests.
- **Oxford scores: any item missing is Incomplete,** until the owner's manual is read (pending.md). Reason: the brief's fallback; never a wrong number.
- **`proms.Allowed`** is the one opt-in check (S57 and S58 call it): `feature.proms` and the instrument's opt-in, at the hospital (its own value wins); a check-in needs only `feature.proms`.
- **"PROMs on for the trust" means on for the trust or any of its hospitals;** the PROMs page, its top-bar link (`/api/me`'s `promsOn`) and New check-in follow it. Reason: a hospital opted in on its own needs them too.
- **The PROMs page is for whole-trust super clinicians and admins,** with the licence notes; not audited (no patient data).
- **The licence note is a setting of kind `licence` per instrument** (`licence.eq5d5l`…), set only in the console like the opt-in, following trust → hospital; an empty note is removed. Reason: it follows ORG-05's rule with no new table.
- **`EQ5D5L_VALUE_SET` is required country config** (`uk-5l-2026` or `none`). Reason: A-20; a new country must choose.
- **Check-ins:** `questionnaires.checkin` (and `questionnaires.proms` for S57's platform instruments: one column each, not a `kind` column replacing `assessment`). A check-in has no ASA rules (NULL), is never offered as an HQ, and Publish refuses its clinician-only content except a Calculation (Rahul's answer 5).

### 28 Nov 2026: S56's answers (Rahul, asked at the start of `/build-session S56`)

([S56 answers](sessions/S56-proms-instruments/answers.md))
- **§11's PROMs requirements (PRM-01–08) are agreed as written,** with PRM-05 and PRM-06 as Shoulds. Reason: the instruments and timing are the NHS national PROMs programme's (EQ-5D and the Oxford score before surgery and about 6 months after); the one reminder, the 28-day window and the task for a large drop are our proposal, settable per plan later. Rahul: "if it's industry standard, then yes go ahead."
- **EQ-5D-5L and the Oxford Hip and Knee Scores go in with their real wording, locked, off until a hospital is opted in;** the licences are sorted before production (go-live items in pending.md). Reason: as C7's instruments; the scoring can only be checked against real items.
- **EQ-5D-5L's index uses the new UK EQ-5D-5L value set** (Rowen et al., Value in Health 2026), with EuroQol's published weights (`UK-5L-Rowen-TTO-2026`; 11111 = 1, 55555 = −0.567); the set is country config (A-20). Reason: NICE made it its preferred approach on 27 Aug 2026 (interim methods statement, PMG51), replacing the 2017 position (map to the 3L set). The paper's Table 4 and EuroQol's scoring file agree (checked 28 Nov); its worked examples are the tests.
- **The licence note:** an optional holder and "until" date beside each instrument's opt-in; a past date warns and never switches the instrument off. Reason: switching off a follow-up a patient is waiting for is worse than a late renewal.
- **A trust's recovery check-in is built like an HQ, and may have a score** (the editor's Calculation, optional, as in an HQ). *Not the brief's recommendation (no score).* Still patients' questions only: no clinician-only content, no ASA rules.

### 27 Nov 2026: S55 test reports 4 and 5 (table and heading faults fixed)

([test report 4](sessions/S55-printed-documents/test-report-4.md), [build notes](sessions/S55-printed-documents/build-notes.md))
- **In the PDF, a heading or a table's header row starts a page only with its first piece under it** (`paper.ts`'s `lead`, `DocumentPdf.tsx`'s `Keep` marker before each block and part). Reason: a 40-medicine table left its heading and header row alone at the foot of page 1 (F-1). See §4 for React-PDF's two traps.
- **Each table row draws its own frame lines** (the header row its top line too), so each page's part of a table is a closed box (F-2).
- **A Question Set's name in the PDF is only a heading for what follows** (`intro` in `paper.ts`): it starts a page only with the set's first question and its first piece, so a block's title and the set's name aren't left alone at the foot of a page (test report 5, F-1).
- **Settings' Default document help no longer names "Full POA"**: it says "Preopsis's default document", and the box names the one in use (X-1; a platform admin may rename it).

### 27 Nov 2026: S55 verification 1's fixes

([verify.md](sessions/S55-printed-documents/verify.md), [build notes](sessions/S55-printed-documents/build-notes.md))
- **A PDF block's height is estimated with each part's padding and gaps** (a table row is about 1.5 lines, not 1). Reason: a table of about 40 rows was kept on one page it didn't fit, and React-PDF squeezed the page, losing its footer (V-1). `DocumentPdf.test.tsx` now reads where the text lands on each page and checks every page has its footer and content, on A4 and Letter.
- **Preopsis's default document is marked (`document_templates.platform_default`, migration 00045), not found by the name "Full POA".** Reason: a platform admin may rename it (V-2). The seed marks "Full POA" once; Settings names the marked one.
- **Print's PDF address is freed a minute after the tab loads it**, as Download's is (V-3; a single-page app never "leaves the page").
- **The hospital's Documents list, default included, is in the database's order** (one query), not re-sorted by Go (V-4).

### 27 Nov 2026: S55 test report 2 (all passed; two header fixes; another script's letters accepted)

([build notes](sessions/S55-printed-documents/build-notes.md))
- **A PDF's page header is part of each page's flow,** not placed absolutely, so a long name that wraps it onto 3 lines pushes the page's content down instead of running into it (X-1).
- **A long word breaks in the PDF only after its own hyphens, or (a run of over 30 characters with no hyphen) every 20 characters, never with a hyphen added** (X-2: "Worthingt-" / "on" inside a hyphenated name). `wordPieces` in `apps/web/src/features/documents/paper.ts` is React-PDF's hyphenation callback; an empty piece is a break that adds nothing.
- **A name in a script DejaVu Sans lacks (e.g. Chinese) prints as one "�": accepted for now** (Rahul, 27 Nov: UK records almost always hold names in Latin letters). Fallback fonts or a warning are a go-live or new-country item ([pending.md](pending.md)).

### 21 Nov 2026: S55 test report 1 (all passed; two fixes from exploring; the sign-off block removed)

([build notes](sessions/S55-printed-documents/build-notes.md))
- **A character the PDF's font lacks prints as one "�" mark** (an emoji such as 👍 or ⭐; an emoji built from several characters is one mark; 😀 and other characters DejaVu Sans has print as they are). Reason: React-PDF otherwise draws it in its Helvetica fallback, which printed 👍 as "=M" over the next word and hid it (X-1). The mark shows something was there without guessing; the screen still shows the emoji. Builder's choice: `fitText` in `apps/web/src/features/documents/paper.ts`.
- **The sign-off block is removed** (Rahul, asked about test report 1's C-2: "why do we need signoff?"). Reason: the app already records who did what, and every PDF page's footer says who generated it and when; blank lines for a wet signature add nothing. DOC-01 now lists ten blocks. Migration 00044 takes it out of every saved template (Preopsis's three included), keeping the other blocks, and bumps each one's revision; a template left with no blocks is retired. Go's shape check refuses it (`testdata/cases.json`).
- **The page header keeps each label with its value** ("NHS number —" never splits across lines; no-break spaces). The patient's name still wraps between its words.

### 20 Nov 2026: S55 built (documents as a PDF; builder's choices; for manual testing)

([build notes](sessions/S55-printed-documents/build-notes.md); [test plan](sessions/S55-printed-documents/test-plan.md))
- **The PDF's font is DejaVu Sans, embedded** (`dejavu-fonts-ttf`). Reason: PDF's built-in fonts can't print "Łukasz", and Noto Sans (tried first) has no "≥", "→" or "✓", which notes use. Only the letters used are embedded (a PDF is about 30 KB).
- **A block that fits on a page is never split; a longer one runs on with each note, row and table row whole,** a table's header row repeating. The fit is an estimate in lines (`FITS_ON_A_PAGE` in `paper.ts`).
- **The default document is always in the hospital's list,** even beside its own templates. Reason: Preopsis's "Full POA" is the default until an admin chooses, and must open at every hospital. Chosen → Full POA → the first offered.
- **Print opens a new tab on the click and fills it with the PDF;** the POA Summary's Print goes to the default document's page (it doesn't print by itself). Reason: a tab opened after the PDF is made is blocked as a pop-up.
- **The audit row is written before the PDF is made;** no row, no PDF. The row's template is a new column, `audit_log.document_template_id` (migration 00043), shown as "Printed or downloaded “Full POA”".
- **No PDF without `PAPER_SIZE` from the config** (the page asks for a reload): no guessed paper.
- **J14 reads the downloaded PDF with pypdf** (pinned in `e2e/requirements.txt`; run `make e2e-setup` once) instead of Playwright's `page.pdf()`, which would print the web page.
- **Gotcha (React-PDF 4.9):** a `fixed` footer laid out as a row with the page number (`render`) is drawn far below the page. Keep the page number out of a row; J14 checks every page's footer is on the page.

### 20 Nov 2026: S55's answers (Rahul, asked at the start of `/build-session S55`)

([S55 answers](sessions/S55-printed-documents/answers.md))
- **A document's PDF is a real PDF built in the browser with React-PDF (`@react-pdf/renderer`, MIT), not the browser's print of a web page.** *Not the brief's recommendation.* Reason (Rahul): "we don't want HTML in the PDF; it should be a proper PDF." The browser's Save as PDF prints the HTML page, may add its own date and web address, and Safari can't number pages "1 of 3". With React-PDF the file is the same in every browser, with the patient's header and the footer ("Page N of M") on every page. **Download PDF** saves it; **Print** opens the same PDF to print. No server; the library loads only on the document page. The cost: each block is drawn a second time for the PDF.
- **D-3 agreed in that form:** the PDF is made in the browser; a server-side PDF (headless Chromium) stays for later, when PDFs must be stored or sent.
- **The POA Summary's Print opens the hospital's default document** (the hospital setting `documents.default`; Preopsis's "Full POA" until an admin chooses one). The old print of the web page goes. Reason: the 24 Oct decision that the web page's print isn't good enough.
- **One audit row per Print or Download PDF** (`document.print`: who, when, which episode and template), no General notes line. It means "asked to print". Reason: a printed document is patient data leaving the system.
- **The paper size is country config** (`PAPER_SIZE`, A4 for the UK, sent by `GET /api/config`). Reason: A-20.

### 19 Nov 2026: "chronic health pathways", Buddy Healthcare, and the backlog (Claude's review; Rahul agreed the Jira changes)

([tender-research.md §6d](market/tender-research.md); the Jira stories named)
- **Why:** someone in a meeting said Buddy Healthcare fits chronic care pathways better than pre-op. Rahul asked what that means for us.
- **"Chronic health pathway" has two meanings, and we do them in this order:**
  - **(A) optimising long-term conditions before surgery ("waiting well") comes first.** It's a contract duty for acute trusts (NHS Standard Contract SC3.18) and builds on what we have.
  - **(B) long-term condition programmes with no operation wait for a named buyer.** Their buyers are ICBs, PCNs and community trusts, not pre-op services, and alerts on home readings are probably MDR Class IIa.
- **Buddy Healthcare has been VitalHub's since July 2026.** It's a generic timed care-pathway engine with light pre-op depth, which is why it fits chronic pathways. Our gap is the opposite one: deep pre-op, but no timeline engine. The details are in §6a and §6d.
- **PB-741 (the pathway timeline) is raised to High, with the Proposal "Do now".** The Proposal is to make C9's PROMs schedule (S57, S58) the general timeline: a step has an anchor date, an offset, an optional repeat and a kind (form, information, checklist task or message). *Proposed only:* Rahul's Decision isn't recorded yet (§5).
- **New Jira stories:**
  - **PB-828:** clinicians type in blood results (Hb, WBC, HbA1c, ferritin, U&Es). Do later. It blocks PB-435, PB-448 and PB-836.
  - **PB-831:** long-term condition programmes. Do later, and only with a named buyer.
  - **PB-836:** P-POSSUM. It was split out of PB-389 because no plan ever had it. It's blocked by PB-828 for its blood results.
- **PB-420 (observations) and PB-389 (ASA and scores) are marked Done.**
  - **Why:** C7 (S39–S40, S46–S49) met every acceptance criterion, but both stories had stayed To Do. The 23 Oct rule "when a session builds a feature, mark its PB story Done" wasn't followed.
  - **Their sub-tasks that aren't development stay open:**
    - PB-421, PB-390 and PB-392: a clinician's check and the hazard log, before go-live (C10);
    - PB-393: VTE's SNOMED codes, waiting on A-10.
  - **PB-389 is renamed** "ASA grade and validated risk scores (STOP-Bang, frailty, VTE)".
- **The docs/market changes are committed locally** (`396e861`) and **not pushed**: the repo is public (23 Oct).

### 19 Nov 2026: S54's answers (Rahul, asked at the start of `/build-session S54`)

([S54 answers](sessions/S54-document-templates/answers.md))
- **Hospital admins build templates too,** for their own hospital, beside whole-trust admins (who build for every hospital or for one). Not the brief's recommendation (whole-trust admins only, as procedures and the content library). So the trust's template routes check the hospital a template is for, not only the trust role.
- **The platform ships three ready-made templates:** "Full POA", "Anaesthetist summary" and "GP letter". Not the brief's recommendation (one). What the last two hold is the builder's guess, to be checked by a clinician (a go-live item).
- **A Question Set block has an answers option:** the validated answers (the default), the patient's, or both. A set not validated yet shows the patient's, marked as not validated.
- **A "Documents" menu on the episode page and the POA Summary** lists the hospital's templates; a document opens at `…/episodes/{eid}/documents/{tid}`.
- **The C9 planning docs were committed first** (locally, `cdbcbaa`, with Rahul's yes), so S54's diff holds only S54's work.

### 19 Nov 2026: the POA Summary marks a Question Set saved but not validated (Rahul, after S54's test report 2)

([test report 2](sessions/S54-document-templates/test-report-2.md), finding 1)
- **On the POA Summary's Validated summary tab, a set the clinician has started but not validated is marked as a draft:** a line above it ("Not validated yet: these are the clinician's changes so far, not final."), its changed notes badged "Changed, not validated", and its box titled "Changed by the clinician, not validated yet, on …". A validated set is as before. Reason: the tab showed a draft change as final, and S54's documents (which show the patient's answers for such a set, and leave its changes out of Corrections) then disagreed with it. Rahul chose to fix the POA Summary rather than make documents follow it. The rule is `features/episodes/poaDraft.ts`.
- *Corrects verification 1's premise:* the POA Summary's `validated` was the tab, not the set's validation.

### 19 Nov 2026: S54 verification 1's fixes (builder; for a retest)

([verify.md](sessions/S54-document-templates/verify.md); [build notes](sessions/S54-document-templates/build-notes.md))
- **A document's Corrections block lists only validated Question Sets' changes,** as the POA Summary does. Reason: a clinician's unvalidated copy is a draft; listing it read as a correction beside a set headed "not validated yet".
- **Before the patient sends, a document shows no suggested ASA** ("Not yet: the patient hasn't sent their answers"), as the episode page (S44a), **and heads their answers "so far (not sent yet)".** Reason: S55 prints documents, and a half-filled HQ mustn't print as final.
- **A template's PATCH checks only what it sends.** Reason: a template stored under an older block list must still be retirable, or it stays offered.
- **A document reads the episode only once its template is known to be offered here.** Reason: every read is an audit row, and a stale bookmark shouldn't read patient data.

### 19 Nov 2026: S54 built (document templates; builder's choices; tested 19 Nov, test report 1 all passed, 20 of 20; for verification)

([build notes](sessions/S54-document-templates/build-notes.md); [test plan](sessions/S54-document-templates/test-plan.md))
- **The block list and what a document shows are `packages/clinical`'s `documents.ts`; Go checks only the shape,** from `internal/document/list.json`, which `npm run documents -w packages/clinical` writes with Preopsis's templates (`defaults.json`). One cases file (`internal/document/testdata/cases.json`) is checked by both sides. Reason: the key rule (the browser works out what's shown), and one definition.
- **Only two blocks have options:** Patient details (which fields) and Question Set summary (which answers; every set or one named set). The rest show what the POA Summary shows. Reason: simplest thing that covers DOC-01; more options when a trust asks.
- **A hospital is offered Preopsis's templates while it has none it may use,** decided per hospital, not per trust: with only a Hospital A1 template in the trust, Hospital A2 still gets Preopsis's. Reason: otherwise A2 would be offered nothing.
- **Preopsis's three templates come from the seed,** added by name if missing; a platform admin's changes and retirements are left alone. What "Anaesthetist summary" and "GP letter" hold is made up until a clinician checks it (pending.md).
- **A hospital admin sees the trust's every-hospital templates read-only (to copy), and not other hospitals' own.** Whole-trust admins see and change all. The API route is the trust's (`/api/o/{oid}/document-templates`), checking the template's hospital against the caller's roles (`place.HospitalRoles`, new).
- **A template's hospital is set when it's made and never changed;** names are unique per trust in any case, and a trust may reuse Preopsis's names.
- **Every change, a Retire too, sends the revision the page loaded** (409 `code: "stale"` otherwise). The editor keeps the whole template in the page and saves on **Save**: no autosave.
- **A named Question Set is typed and matched by name in any case.** Reason: a template belongs to a trust, not to one HQ, so there's no list of sets to choose from.
- **Patient reported BMI is a Patient details field,** not under Assessments: it's the patient's own, and is there with assessments off.
- **A document reads only what its blocks show,** through the existing audited routes (the episode and HQ always; observations, assessments, files, tasks if the template has that block). Templates themselves aren't audited (no patient data).
- **The document's Files list leaves out removed files and has no Download;** its answers and notes are plain words, not links. Reason: it's for reading and, from S55, paper.
- **The Templates page is a top-bar link,** not inside Settings (whole-trust admins only), so a hospital admin reaches it. The top bar's links sit closer together so a whole-trust admin's nine still fit at 1400 px.
- **The Documents button opens an inline list, not a dropdown** (§4: testers' tabs hide Mantine's dropdowns).
- **No drag to reorder:** up and down arrows (the brief allowed drag only if cheap).

### 19 Nov 2026: plan C9 split into S54–S59; S53 verified and committed

([sessions](sessions/README.md); Rahul asked for the split after S53's verification)
- **S53 is Verified** ([verify.md](sessions/S53-files-bucket-aws/verify.md)) and committed locally in four commits, not pushed. Plan C8 is done. Rahul's hand checks: the pipeline after the push (H-1), and a real iPhone plus S3's error page in the download frame (H-2). The verification's minor notes are in pending.md.
- **Six sessions:** S54 document templates; S55 the paper layout and PDF; S56 the PROMs instruments, opt-in check and check-ins; S57 plans and the baseline; S58 follow-ups; S59 results and the report. Their questions are in each brief, with recommendations. Nothing is agreed until Rahul answers them.
- **No AWS session for C9:** the jobs Lambda, messaging and the pipeline's journeys exist already.
- **§11's PROMs requirements and D-3 are still marked *Proposed*.** S56's question 1 and S55's question 1 ask Rahul to agree them before anything is built on them.
- **To check before building (S56):** which EQ-5D-5L value set England uses now. The plan says "the UK value set"; the builder reads EuroQol's and NICE's current guidance first, and the value set is country config (A-20).
- **Found while splitting:**
  - there's nowhere to note a licence's holder or expiry yet (PRM-08), so S56 adds it;
  - an episode's consultant is free text (`episodes.consultant`), so S59 recommends the PRM-06 report per hospital only;
  - there's no `recovery` status in the code (`internal/episode`), and S58 recommends not adding one.

### 18 Nov 2026: S53, the files bucket on AWS (builder, with Rahul; deployed to QA by hand; tested 19 Nov, test report 1 all passed, 14 of 14)

([build notes](sessions/S53-files-bucket-aws/build-notes.md); [answers](sessions/S53-files-bucket-aws/answers.md))
- **The bucket's stack is `FilesStack` (`poised-<env>-files`), after WebStack**, granting staff-api's and patient-api's roles there (as AuthStack does for invites). Reason: its CORS rule needs the web address, which WebStack makes and which itself needs ApiStack's address; ApiStack only names the bucket (`FILES_BUCKET`), so there's no cycle. The plan called it `DataStack`; it holds only the bucket.
- **The bucket is `poised-<env>-files-<account>`** (`countries.py`'s `Environment.files_bucket`, A-20). Reason: bucket names are global across AWS.
- **One lifecycle rule: `uploads/` expires after 1 day** (Rahul, 18 Nov, answers 1). Only never-recorded uploads; a recorded file is never expired (retention stays C10's).
- **Only staff-api and patient-api may use it: put, get, delete objects, and list the bucket.** List only so a missing object is a 404: without it S3 answers 403 and Go would answer 500 instead of "The file didn't arrive". The jobs Lambda gets the name (Go's strict config) but no right; the evaluate Lambda neither.
- **QA's bucket is deleted with the stack once emptied by hand; a real stage's is kept.** No auto-delete function, which would be one more thing allowed to delete files.
- **S3's move cleans up a copy whose reply was lost** (Rahul, 18 Nov, answers 2; S50 verification 3): `moved` is set before the move, which runs `WithoutCancel`.
- **The S3 client checks a response's checksum only when asked** (`ResponseChecksumValidation: WhenRequired`). Found on QA: Go reads only a file's first 16 bytes, which S3 can't checksum, and the SDK logged a DEBUG line for every read into the APIs' logs.
- **Checked on QA:** S3 refuses a 26 MB upload (EntityTooLarge), a changed Content-Type or key (policy condition), a read without a signature or over http, and an expired link; downloads come from S3's own address as attachments; `If-None-Match: *` on CopyObject answers 412; CORS allows only QA's address. A 25 MB copy takes well under a second, so it stays inside the episode's lock.
- **CORS doesn't stop another site's upload being stored, only it reading S3's answer** (test report 1, finding 1). A multipart form POST is a "simple" request with no preflight, so S3 stores it at the form's `uploads/` key. Nothing to change: the signed form pins the key, type and size for 15 minutes, a file exists in the app only after `POST …/files` with a session, and the `uploads/` rule deletes the rest. A form can also be posted again until it expires (finding 3), fine for the same reasons. Don't describe CORS as what keeps files safe.
- **Gotcha: in Claude's zsh, `docker` isn't on PATH** (on Rahul's Mac): `make test-integration` fails with `docker: No such file or directory`. Prefix `PATH="/Applications/Docker.app/Contents/Resources/bin:$PATH"`. And a variable holding several `aws` options (`P="--profile … --region …"`) isn't split by zsh; export `AWS_PROFILE` and `AWS_REGION` instead.

### 15 Nov 2026: S52, the HQ's file question uses the file store (builder, automatic run; tested 15 Nov, test report 2 all passed, 8 of 8; verification 1's fixes tested 16 Nov, test report 3 all passed, 13 of 13)

([build notes](sessions/S52-hq-file-question/build-notes.md); Rahul's answer is "S50–S52 answered" below)
- **The answer is `[{fileId, name}]`, so the question is drawn by our own renderer** (`apps/web/src/features/fileQuestion/`, like Video and Information), not SurveyJS's file box with `onUploadFiles`: SurveyJS's box stores `{name, type, content}` and previews a picture from `content` inside our page (A-14). It shows a file by name only: upload in the patient's form, Download in Validate and the POA Summary, a name only in the Preview and test cases.
- **Taking a file out of the patient's answer marks it removed, done by Go on save:** a patient's (or on-behalf) save that no longer names a file its saved answers held marks the file removed, by the patient (no user; migration 00041 allows it) or the staff member, "Taken out of the answer to “<question>”.". So it holds for Remove and for a condition clearing the answer (S44c), and a refused save removes nothing. A file answer saves at once, so a quick Remove after an upload still counts.
- **The patient may change or remove the file until they send; their take-out adds no General notes line** (Rahul, 15 Nov, S52 answers 2: "let them change until HQ is removed… since patient is still deciding what they want to upload, it is fine"). The file is still marked Removed in the record, never deleted (S50 answer 2). Staff's take-out on the patient's behalf keeps its line. Once sent, the answers are frozen, so no file can be taken out. S51's answer 3 (no removal by the patient) still holds for the Files section on their home.
- **Every save of HQ answers names only the episode's patient's own uploads, under their own names** (400 otherwise, and for the old base64 answer). The patient's save can't add a removed file, but may keep one staff removed since; the clinician's copy keeps the patient's files (Validate shows them read-only).
- **Fill in for the patient's upload is the patient's own, entered by staff** (`files.entered_by`; `…/patient-form/files/upload-url` and `…/patient-form/files`): shared, no "file shared" message, shown "Uploaded by the patient (entered by …)".
- **The file question's own words wrap** (`sj-file-question`, `white-space: normal`): SurveyJS's question container is `white-space: nowrap`, which cut off the refusal, the hint and long file names at phone width (test report 1, F1). Gotcha for any custom SurveyJS renderer with free text.
- **Pre-fill never copies a one-off answer, in a repeating group's rows too** (verification 1, F1, 16 Nov): `prefill`'s `children` and a list's columns skip `keys.OneOff` types (file, signature pad), as the top level always did; the rest of the row is copied. Reason: a copied file id is another episode's file, and S52's check refuses the save.
- **Only a file question's answer names files** (verification 1, N1): `chapter.FileRefs` reads file questions' answers (top level or in a repeating group's rows), never a `fileId` elsewhere; the saved answers are read leniently (`HeldFileRefs`, N2). Fill in for the patient can't upload once the HQ is sent (409, N4).
- **Gotcha: Docker's VM clock can fall behind the Mac's after sleep** (16 Nov, up to an hour): tests comparing Postgres's `now()` with Go's clock (`TestArchiveMigration`) then fail. Check with `date -u` and `SELECT now()` in the db container; it caught up by itself.
- **Go's types and 25 MB apply to every trust:** the editor's per-question "Allowed files" and "Largest file" are gone; the form gets the rules with the HQ (`files`), and with Files off at the hospital the question says it isn't taking files (pending.md).

### 15 Nov 2026: S51, the patient's files and the "file shared" message (builder, automatic run; tested 15 Nov, test report 1 all passed, 20 of 20)

([build notes](sessions/S51-patient-files/build-notes.md); Rahul's answers are "S50–S52 answered" below)
- **Several files shared at once send one message: one "file shared" message per episode per 15 minutes** (`files.MessageWindow`). The first share sends it; another within 15 minutes of it sends none and notes `No new "file shared" message: one was sent less than 15 minutes ago.` Reason: the staff panel adds one file per Upload, so "at once" can only be a short time; a claim (`episodes.file_message_at`, one UPDATE) stops two shares at once both sending, and a message that didn't go gives the claim back, so the next share tries again.
- **The message goes to whichever contacts the patient has**: a missing mobile or email is only a problem in the notes when neither works (a status message's switches are each the hospital's choice, so it notes either). Its template **must hold `{{link}}`** (the sign-in page), and has no placeholder for the file, so no wording can name it. Settings group "Message when a file is shared", right after the status messages.
- **The patient sees Files while the episode is open**: not once it's cancelled or archived (even if they'd sent the HQ), as staff can't change its files then; the home's `filesOn` says so, and the routes refuse (403/409). The list shows only shared, unremoved files, newest shared first (a file shared later by its share date); a hidden or removed file's download is 404, as an unknown one.
- **A patient's own upload stays shared**: staff can't stop sharing it (409; no button), only remove it. Reason: it's theirs, and hiding it from them would look like it was lost. Its General notes line is the patient's (no staff name), and no message is sent for it.
- **A template's "must include {{link}}" refusal says why in its own terms** (`settings.Def.LinkFor`; the file message's: "so the patient can sign in to see the document"; S51 test report 1's note).
- **The patient confirms before sending** ("Send to the hospital", with "you can't remove it yourself"), since they can't take it back (answers 3). **Take a photo** asks the phone for its camera (`capture="environment"`); the type comes from the file's extension in any case (`.HEIC`, `.jpg`).

### 15 Nov 2026: S50 verification 2's fixes (builder, automatic run; tested 15 Nov, test report 3 all passed, 5 of 5)

([verify.md](sessions/S50-file-storage-staff-files/verify.md), Verification 2; no question for Rahul)
- **A file is checked again at its final key, after the move, inside the episode's lock** (size, stored type, first bytes); a mismatch refuses the record (400) and deletes the moved object. Reason: the form can be posted again between the first check and the move (the verifier recorded unchecked bytes that way); the final key is the only place no form writes.
- **On S3 the move's copy never replaces** (`If-None-Match: *`), and **once copied, the move is done**: a staging copy that can't be deleted is left for S53's lifecycle rule on `uploads/`.

### 15 Nov 2026: S50 verification 1's fixes (builder, automatic run)

([verify.md](sessions/S50-file-storage-staff-files/verify.md); no question for Rahul)
- **An upload form writes only to a staging key** (`files.StagingKey`: `uploads/{org}/{episode}/{uuid}`). Recording checks the staging object, then moves it to its final key (`Storage.Move`: a rename locally, CopyObject then DeleteObject on S3), which no form can write to. Reason: the form works for 15 minutes, and posting it again after the check used to replace the recorded file's bytes unchecked (the verifier reproduced it).
- **Any refusal of a record deletes the upload** (a bad field, the episode cancelled or archived meanwhile, already recorded); a failed record after the move deletes the moved object. So every object in storage has its row. Uploads never recorded stay under `uploads/`: S53 adds a lifecycle rule (pending.md).
- **Download opens the signed link in a hidden frame**: an attachment loads nothing; an error page (an expired link, a file gone) loads there and the card says "The file couldn't be downloaded. Try again.", never replacing the app. A 409 (removed in another tab) reloads the list.
- **A 403 on the files list hides the card** (files turned off while the page was open), as observations' and assessments'.
- **Only a `*storage.Local` gets the dev storage routes** (was any store with a `Routes` method).
- **A file Go refuses (400) is cleared from the Add a file box**, as the checks before sending do; a network failure keeps it to try again (test report 2's note; tested 15 Nov, test report 2 all passed, 16 of 16).

### 15 Nov 2026: S50, file storage and the clinician's files (builder, automatic run; tested 15 Nov, test report 1 all passed, 21 of 21; its four minor notes in pending.md)

([build notes](sessions/S50-file-storage-staff-files/build-notes.md); the answers are the entry below)
- **The rules are Go's `internal/files`; storage is `internal/storage`** (`Deps.Storage`: `Local`, `S3`, and `Recorder` for the tests). The API never carries a file's bytes: it signs an upload form (S3's presigned POST; locally a policy signed with a key made from `TOKEN_SECRET`, checked by the dev route `POST /api/dev/storage/upload`), the browser posts the file to it, and the API records it after checking it's there with the size and type declared and its first bytes match. Downloads are a 5-minute signed link (`GET /api/dev/storage/download` locally), always `Content-Disposition: attachment` with `nosniff`. Reason: one shape for local and AWS, so S53 only swaps the store.
- **25 MB is 25,000,000 bytes**, as a Mac counts (the web app shows sizes the same way). Reason: a file a Mac says is 26 MB is refused whichever way "MB" is read.
- **`STORAGE` defaults to `local` (`FILES_DIR`, default `local-files` under `apps/api`, gitignored); `CONFIG_STRICT` requires `STORAGE=s3` and `FILES_BUCKET`, and refuses `local`** (Rahul's answer 1: hosted environments use S3). Consequence: **don't push S50 until S53 sets them on QA** (pending.md).
- **A removed file can't be downloaded, shared or removed again (409)**; staff still see it in the list. Reason: a file removed because it's the wrong patient's shouldn't be handed out again.
- **Adding, sharing, unsharing and removing a file each write a General notes line by the staff member**, and none bumps the episode's revision (as observations). A visibility change to what it already is, or a second record of one upload, is a 409.
- **A DOCX's first bytes only show it's a zip**, so any zip renamed `.docx` passes the second check (a known limit, in pending.md's A-14 item).

### 15 Nov 2026: S50–S52 answered (Rahul, all as recommended)

(asked by the conductor; each session's `answers.md`)
- **S50, storage: Go's own local store (`STORAGE=local`), for local build and test only.** Hosted environments (QA, then production) keep files in AWS S3 (S53). Reason: like the dev login and the captured messages, it adds no new service or image. MinIO is gone (below).
- **S50, removing a file: staff mark it Removed, with a reason.** It stays in storage. Staff see it struck through with who, when and why, and the patient no longer sees it. It's deleted only when the trust's retention period ends (C10). Reason: a file is part of the clinical record.
- **S50, the type check (FIL-03): two checks.** Before signing, the extension and the declared type must be on the list, and the policy pins the type and 25 MB. When the file is recorded, Go checks its first bytes against the type's signature (PDF, JPEG, PNG, HEIC, DOC, DOCX). A mismatch is removed from storage and refused (400). Reason: with no virus scan (A-14), the type list is the main guard.
- **S50, visibility: staff can share a hospital-only file later, or stop sharing one.** Sharing sends S51's message, and each change adds an automatic General notes line.
- **S51, the "file shared" message (FIL-01): on for every hospital by default**, by SMS and email to whichever contacts the patient has. Several files shared at once send one message. Its template is in Settings beside the status messages. The text never names the file.
- **S51, where: a Files section under each episode's card on the patient's home**, like Information, with **Add a file** (a camera photo or a file).
- **S51: the patient can't remove their own upload.** They ask the hospital, and staff mark it removed.
- **S52 goes ahead: the HQ's "Upload a file" question uploads into the episode's files.** The answer holds the file's id, and S50's types and 25 MB apply. Nothing is uploaded in the Preview and test cases, and no existing answers are moved. Reason: one store and one set of rules, small answers, and A-14's gap closed.

### 15 Nov 2026: plan C8 split into S50–S53

([sessions](sessions/README.md); Rahul asked for the split)
- **Four sessions:** S50 storage and the clinician's files; S51 the patient's files and the "file shared" message; S52 the HQ's file question; S53 the bucket on AWS (with Rahul there). Their questions are in each brief, with recommendations.
- **S52 is new, not in the plan.** The HQ's "Upload a file" question stores the file as base64 inside the answers (5 MB) and shows it inside the site, which A-14's mitigation rules out. If Rahul keeps it as it is, S52 is dropped.
- **Gotcha: MinIO no longer ships images or binaries** (since October 2025; unmaintained since), so the plan's local stand-in is gone. S50's question 1 recommends a local store in Go, like the dev login and the captured messages.
- **Checked:** the Go AWS SDK signs presigned POSTs (`service/s3`'s `PresignPostObject`, with extra policy conditions, v1.114). The web app's headers have no `connect-src`, so a browser upload straight to S3 isn't blocked.

### 14 Nov 2026: S49a verification 2 (Verified)

([verify.md](sessions/S49a-c7-followups/verify.md), verification 2)
- **Number boxes keep ignoring Up/Down as well as the wheel** (Rahul, 14 Nov, on verification 2's finding 2): a number feeds scores, so no key or wheel should change it by accident. The `spinbutton` a screen reader announces is checked in C10's accessibility review (pending.md).
- **Verified.** All four of verification 1's findings are fixed. Four minor findings are in pending.md ("From S49a's verification 2"). One of them is for Rahul: blocking Up/Down on number boxes leaves a `spinbutton` with inert arrow keys. Recommended: keep it, and check it in C10's accessibility review.
- **Gotcha: `make test-integration` and `make e2e` need `docker` on the PATH** (their `db-up` step). A shell without Docker Desktop's `/Applications/Docker.app/Contents/Resources/bin` fails with "docker: No such file or directory".

### 14 Nov 2026: S49a verification 1 (Needs fixes; fixed 14 Nov; test report 2 all passed)

([verify.md](sessions/S49a-c7-followups/verify.md))
- **Fixed (builder):** the Preview's earlier-answers number boxes are plain text boxes too (`PlainNumber`, `typedNumber`), as every other number answer; the audit CSV's cell limit counts UTF-16 units, as a spreadsheet does; the Audit journey folds a split request's rows back into one.
- **Gotcha: `make dev` doesn't rebuild Go on a change.** After a Go change, restart it (or the second stack's API) before running a journey, or the journey tests the old API (S49a's first full e2e did).

### 14 Nov 2026: S49a built and tested (builder's choices; test report 1 all passed)

([build notes](sessions/S49a-c7-followups/build-notes.md))
- **Number boxes: one app-wide fix, and the arrow keys too.** `apps/web/src/lib/numberBoxes.ts` (installed in `main.tsx`): a wheel over a focused `<input type="number">` takes the focus off it (the page still scrolls), and Up/Down don't step it; `globals.css` hides the spinner. Why: SurveyJS draws every Number question as one, in every view, and a plain box doesn't step on the arrow keys either. Easy to drop the arrow keys if Rahul prefers.
- **Gotcha: React 19 sets an input's `type` again on every update** (react-dom's `updateInput`), so turning SurveyJS's number box into `type="text"` from `onAfterRenderQuestion` doesn't hold. The box stays a number box, so SurveyJS's checks are unchanged.
- **Gotcha: only Chromium steps a focused number on the wheel;** WebKit (the journeys' `phone` fixture) doesn't. A journey checking it runs on Chromium at 390×844.
- **The audit CSV splits any row whose list cell would pass 32,767 characters,** "(part N of M)" in the Action, the same request on each part. The log and the screen are unchanged.
- **An assessment card no longer repeats the record's sex under the card:** the headline says it (Rahul's 14 Nov answer).

### 14 Nov 2026: S49 verification 7 (Verified)

([verify.md](sessions/S49-must-falls-vte-rockwood/verify.md), verification 7)
- **Verified with one minor finding left open:** on MUST, changing a saved BMI typed where the hospital has no height empties the hospital weight on screen, though a reload brings it back (pending.md, for Rahul). It wasn't held against the session: it never under-scores, and nothing wrong can be confirmed.
- **Gotcha:** `make test-integration` starts the database with `docker compose`. Where `docker` isn't on the shell's PATH but Postgres is already up, run `make test-integration DB_UP=`, as the pipeline does.

### 14 Nov 2026: C7's open items answered (Rahul; → S49a)

- **A follow-up session, S49a, before C8** ([brief](sessions/S49a-c7-followups/brief.md)): MUST's saved typed BMI keeps the hospital weight when changed (verification 7, finding 1); J7's flaky mobile; the Gait menu's position; and number boxes.
- **Number answers have no mouse wheel and no spinner, anywhere** (Rahul: "we should not have it at all; keep it a simple input box"). Why: on a desktop a scroll over a focused number box changed a patient's 6 kg to 5, and numbers feed scores.
- **The audit log keeps every listed episode id** (as on 27 Oct); only the CSV export splits a row too long for a spreadsheet cell. Why: the log is the record of who saw which patients.
- **When an assessment's sex item can't be answered (the record says Other or Not known), the card says the record has no male or female sex,** not "answer the item highlighted".
- **A retired starter question's key stays offered by "Same as…" through a trust's own copies,** as built: a copy in a trust's questionnaire is the trust's own question.

### 14 Nov 2026: S49 verification 6 (Needs fixes; fixed 14 Nov; test report 9 all passed)

([verify.md](sessions/S49-must-falls-vte-rockwood/verify.md), verification 6)
- **Fixed (builder):** on an assessment card the draft keeps only the boxes whose value still changes the card. `draftAfter` drops every key whose removal leaves every item as shown, not only the box just typed in, so a MUST box typed in earlier counts as untouched again once the other box is put back, and the pairing rule clears it on the next change. Why: otherwise the old BMI stayed "Entered by clinician" beside a new weight, which under-scored and could be confirmed. A side effect: beside a BMI the clinician saved, the hospital's own weight typed back is now the clinician's (verification 4's rule).

### 13 Nov 2026: S49 verification 5, Rahul's answer (Needs fixes; fixed 13 Nov; test report 7's F-1 fixed 13 Nov; test report 8 all passed, 14 Nov)

([verify.md](sessions/S49-must-falls-vte-rockwood/verify.md), verification 5)
- **On a MUST card where the hospital has a weight but no height, the BMI the clinician types keeps the hospital's weight beside it** (still "Hospital weight"). A BMI or weight typed over a pre-filled one still empties the other (13 Nov). Why: the BMI box is empty only because the hospital has no height, so the clinician is filling in the BMI for that weight; making them retype the weight they can see added nothing. Asked by the builder; Rahul chose it over leaving the 13 Nov rule as written.
- **Built (builder):** a box typed in and put back counts as untouched (`draftAfter` in `packages/clinical`: the draft keeps what changed, not every box typed in), so a mistyped BMI put right no longer counts as the clinician's when a weight is then typed (finding 1). A box the pairing rule emptied doesn't ask for a value once touched (`shownWithout`, finding 2). A number from the HQ that changed since Confirm reads "The HQ now gives 3 kg for … (2 kg when confirmed)." (finding 3).

### 13 Nov 2026: S49 verification 4 (Needs fixes; fixed 13 Nov; test report 6 all passed)

([verify.md](sessions/S49-must-falls-vte-rockwood/verify.md), verification 4)
- **On a MUST card, once the clinician has typed one of the BMI and the weight, a number typed in the other box is theirs too, even the hospital's own number typed back.** Why: a value typed back to the one shown otherwise keeps its source, so the pairing rule cleared it again and the true weight (or BMI) couldn't be entered on the screen, verification 1's case included (a hospital weight with no height, the BMI typed). Typed back with the other untouched, it still keeps its source.
- **The pairing rule runs on the screen only when a BMI or weight changed there,** so a confirmed card shows exactly what was confirmed (it had been applied to every card, an unchanged confirmed one included).

### 13 Nov 2026: S49 verification 3, Rahul's answer (Needs fixes; built 13 Nov; test report 5 all passed)

([verify.md](sessions/S49-must-falls-vte-rockwood/verify.md), verification 3)
- **On a MUST card, a weight the clinician types clears a pre-filled BMI, and a typed BMI clears a pre-filled weight.** The cleared item is Missing, so the clinician enters it before Confirm. Why: as built, the 8 Nov one-source rule held only for the pre-fill. A typed weight of 50 kept "Hospital BMI 20.8" (from 60 kg) beside it, and the card scored Medium risk where the true BMI (17.3) is High. Rahul chose this over a warning line and over leaving it to the source labels.
- **Built (builder, 13 Nov):** `unpaired` in `packages/clinical`'s `assessments.ts`, applied to the pre-fill (a saved, unconfirmed clinician's value too) and to the screen's changes; a confirmed card shows exactly what was confirmed. A card with a BMI only is unchanged. A confirmed MUST whose BMI is now left Missing beside a hospital weight says "The hospital has a weight but no height now (BMI 25.7 when confirmed)."
- **Gotcha:** the audit export's "Listed episodes" row holds every id listed, so on a local database with thousands of e2e episodes one CSV field passes Python's 131,072-character default; the audit journey raises `csv.field_size_limit`.

### 13 Nov 2026: S49 verification 2, Rahul's answers (asked by the builder; fixed 13 Nov; test report 4 all passed)

([verify.md](sessions/S49-must-falls-vte-rockwood/verify.md), verification 2)
- **S49's four recent-time questions are always asked fresh** (`alwaysFresh`), never copied from an earlier HQ: MUST's "lost weight without trying in the last 3 to 6 months?" and "about how much (kg)?", Morse's "a fall in the last 3 months?", VTE's "pregnant, or had a baby in the last 6 weeks?". Why: an answer from months ago would open the assessment marked "HQ", as the library's own weight and pregnancy questions already avoid. The assessments' copies don't carry the mark, so their JSON is unchanged (no new platform versions).
- **With observations' precedence off, MUST prefers the hospital's full pair over a patient's weight without a height** (the patient's own pair, when it gives a BMI, still comes first; a patient's weight alone still beats a hospital weight alone). Why: the card then opens with both numbers, from one source.
- **Fixed (builder):** an assessment's result is Incomplete while any of its results is (VTE's bleeding count has its own inputs), and the card offers Confirm only once no item is missing.

### 8 Nov 2026: S49 verification 1, Rahul's answers (Needs fixes; fixed 8 Nov; test report 3 all passed, 13 Nov)

([verify.md](sessions/S49-must-falls-vte-rockwood/verify.md))
- **MUST's BMI and weight always come from one source.** With a hospital weight but no hospital height, MUST takes the hospital weight and leaves the BMI for the clinician (highlighted Missing); it never shows a BMI worked out from a weight other than the one shown. Why: as built, the patient's own BMI (from their HQ weight) sat beside the hospital weight, two different bodies, and the BMI step could under-score malnutrition risk.
- **VTE's pregnancy, oestrogen contraceptive and HRT questions are hidden in the HQ for a patient recorded as male.** Why: as built, every patient was asked "Are you pregnant…?".
- **How they were built (builder, 8 Nov):** a card with both a BMI and a weight (MUST) takes them as a pair, the hospital's whenever it has a weight (by the precedence); a card with a BMI only (STOP-Bang, VTE) is unchanged. The VTE assessment keeps its own copy of the HQ part **without** those conditions, so the clinician answers all 30 items (a man's ticked HRT counts), a question the HQ hid pre-fills nothing, and the assessment's JSON didn't change (no new platform version). The patient's weight without a height now fills MUST's weight. Go still accepts any non-profile source on an item (provenance only; pending.md).
- **Gotcha:** `make seed` never overwrites a published demo HQ, so a changed seed HQ reaches an existing local database only by hand (S49's Demo risk HQ was updated in place on Rahul's Mac).

### 7 Nov 2026: S49 built (MUST, Morse, VTE and the Clinical Frailty Scale; builder's choices; tested 8 Nov: test report 1, 20 of 21, F-1 cosmetic fixed; test report 2 all passed)

([build notes](sessions/S49-must-falls-vte-rockwood/build-notes.md))
- **Sources read before building:** BAPEN's MUST flowchart; the Morse Fall Scale as the Fall TIPS trial shows it (Dykes et al., JAMA 2010, whose worked example scores 65); the DoH VTE form (2010) in full; Dalhousie's CFS guidance (version 2.0's level names). NICE, AHRQ and LOINC refused automated reads.
- **MUST's weight lost is a percentage of the weight before (now + lost), to 1 decimal place, scored as shown.** The assessment holds the kg lost (a No in the HQ pre-fills 0); the HQ's Yes/No stays in the HQ. MUST's BMI and weight follow the trust's `observations.precedence`, as STOP-Bang's BMI does.
- **Morse's bands are 0–24 Low, 25–44 Moderate, 45+ High** (Morse leaves cut-offs to each hospital); the patient's two questions and the option labels are ours.
- **VTE leaves out the form's mobility step** (every pre-op patient is surgical); its result is the thrombosis count (age over 60 and a BMI over 30 count as ticks) with our band names, and the bleeding count.
- **The Clinical Frailty Scale shows the level names only, not Dalhousie's descriptions;** it's never pre-filled or in an HQ; its hints are DASI's and PRISMA-7's results as confirmed.
- **An assessment item is a `choice` (was `yesNo`) or a `number` filled by a `measure` (BMI, weight) or the HQ (`fromHq`).** No Go logic changed; Go's checks handled all four.
- **Gotcha:** the "Same as…" list shows the first 50 candidates; a seeded HQ can push a question out of the unfiltered list, so e2e checks shouldn't expect a particular one there (S24's journey changed).
- **Open for Rahul:** the mouse wheel changes a focused number answer on desktops (every HQ, older than S49), in pending.md.

### 7 Nov 2026: S49's answers (Rahul, asked at the start of `/build-session S49`)

([S49 answers](sessions/S49-must-falls-vte-rockwood/answers.md))
- **Falls risk: the Morse Fall Scale is built now,** not left until a trust names its tool (the brief's recommendation). Rahul chose to have one to show; a trust that uses another tool gets it added the same way.
- **MUST, the DoH VTE risk assessment, the Clinical Frailty Scale and Morse are built now; their licences are go-live items,** as DASI's and PRISMA-7's are. The builder checked the terms first:
  - VTE: © Crown copyright 2010, reusable free under the Open Government Licence (with attribution);
  - MUST: © BAPEN; commercial use needs a signed licence and a fee (their form lists £20,000 + VAT per country for an EPR that trusts pay for); cut-offs and scores unchanged, called a *screening* tool, BAPEN's attribution line;
  - Clinical Frailty Scale: © Dalhousie; a vendor "may require a license" (fees by duration and scope), asked through their permission portal;
  - Morse Fall Scale: "free of charge but permission from the author is required".
- **MUST's weight loss is asked in the HQ** (unplanned weight loss in the last 3–6 months, and how much); today's weight and BMI come from the observations (S47's precedence). No reading across episodes.

### 7 Nov 2026: S48 verification 1, Rahul's answers

([verify.md](sessions/S48-dasi-prisma-apfel/verify.md))
- **Go refuses an assessment's `profile` age or sex that differs from the patient's record (400),** built as a fix commit on top of S48, before S49. A "Profile" source must always be the record's: Go works out the age from the date of birth on the day of Confirm, in the hospital's time zone, and compares the sex. Go still evaluates nothing; this is a comparison with stored data.
- **Each assessment form keeps the name of its own version:** a renamed assessment changes the name on new forms only, not on episodes already holding an older version. Carried into S49 (read the version's chapter name, not the questionnaire's).
- **S48 is committed as five local commits** (not pushed).

### 6 Nov 2026: S48 built (DASI, PRISMA-7 and Apfel; builder's choices; tested 6 Nov, test report 1 all passed, 17 of 17; verified 6 Nov, verification 1: minor notes only, one decision for Rahul (Go refusing a profile age or sex that differs from the record), [verify.md](sessions/S48-dasi-prisma-apfel/verify.md))

([build notes](sessions/S48-dasi-prisma-apfel/build-notes.md))
- **Sources:** DASI from Hlatky 1989 (weights; METs = (0.43 × DASI + 9.6) / 3.5) with the 34 cut-off from Wijeysundera 2020; PRISMA-7's wording and scoring from the BCGuidelines.ca form (2017); Apfel from Apfel 1999. The CESS guide and the Apfel and Gan full texts couldn't be read (403 or paywalled), so a clinician checks wording and bands before go-live (pending.md).
- **PRISMA-7 scores every Yes, question 6's too,** as the form says ("3 or more 'yes' answers"); "older than 85" means 86 and up. Its lower band, "Not at increased risk", is ours.
- **Apfel's bands are named by the published incidence** ("PONV risk about 39%"), not low/moderate/high, which Apfel doesn't define. Its three questions' wording is ours; the smoking question's No scores.
- **DASI's score is rounded to 2 places, its METs to 1;** 34 is Poor. The result reads "34 (Poor functional capacity), 6.9 METs" on the card and the POA Summary.
- **An assessment's content carries `labels`** (what Go's messages call each item) and **`list.json`** the list, both written by `npm run assessments`, so Go names no instrument. STOP-Bang's assessment therefore publishes a version 2 on its next add; episodes keep version 1.
- **Go:** an observation fills only a number item; an empty answer is refused; a Confirm needs the age and sex the content names; any version with the same content is reused (published or retired); a renamed assessment's questionnaire takes its new name.
- **The Rules page's "(not in this HQ)" scores stay STOP-Bang's only** (the default rules name it).

### 6 Nov 2026: S48's answers (Rahul, asked at the start of `/build-session S48`)

All four are the recommended options. ([S48 answers](sessions/S48-dasi-prisma-apfel/answers.md))
- **DASI, PRISMA-7 and Apfel are built now; their licences are go-live items.** DASI's exclusive licensor is Greenlight Health (licences "based on use case"). PRISMA-7 is © CESS Sherbrooke (an electronic version needs its permission). Apfel has no licence found. Add both to the go-live list beside STOP-Bang's.
- **DASI gives its score, the METs, and one band, "Poor functional capacity", at 34 or less** (Wijeysundera et al., BJA 2020). A clinician checks it before go-live.
- **All three are both assessments and ready-made scores for the HQ,** from one definition, as STOP-Bang is.
- **The HQ's Apfel is the patient's items only, with no score:** smoking and sickness after an anaesthetic or travel sickness (the sex is the profile's). Post-op opioids is the clinician's, so a score in the HQ would be Incomplete at every send and hold auto-triage. The Apfel assessment waits only for that item.

### 6 Nov 2026: S47 verification 3: Rahul's answers (to make in S47 before it's committed)

Asked after verification 3 found S47 Verified ([verify.md](sessions/S47-assessments-stopbang/verify.md)). All three are the recommended options. Rahul chose to have them built into S47 first, then re-verified, then committed.

1. **STOP-Bang's pre-fill uses the clinician's copy of a Question Set as soon as they've started it** (not only once it's validated), like the rest of the episode page: the Question Sets card, the suggested ASA and Complete review (`currentAnswers` in `hq.ts`). Until they start, it uses the patient's sent answers. This changes the brief's "the clinician's validated copy".
2. **A confirmed assessment says when a value it used has changed since,** e.g. "The hospital BMI is now 24.7 (37 when confirmed)". It's one line on the card, and nothing changes until a clinician confirms again, so the confirmed record stays what was signed.
3. **Age and sex are frozen at Confirm.** They're stored with the confirmed answers (source `profile`), so a later correction to the patient record's date of birth or sex never moves a confirmed score. With answer 2, the card says the record has changed (e.g. "The patient's record now says Female (Male when confirmed)"). This reverses the builder's decision 2 for assessments ("a confirmed score follows the record"). The HQ's own scores still follow the record.

**Built 6 Nov, verified 6 Nov in verification 4 (builder's choices; [build notes](sessions/S47-assessments-stopbang/build-notes.md), "After verification 3"):**
- **The started copy is the clinician's row, whatever it holds.** Validate starts from the patient's answers, so it holds every answer. `countingHqAnswers` now matches `currentAnswers`.
- **The age and sex are stored as `patientAge` and `patientSex` (source `profile`) on every save.** Only a Confirm's are read back. `assessmentResult` takes stored values over the patient it's given, so the card and the POA Summary can't drift apart. Go accepts them only with source `profile`, only where the content names `{patientAge}` / `{patientSex}`, as a whole number from 0 to 150 and as `male` or `female`. A row confirmed before this has none stored, and falls back to the record on the day of Confirm.
- **"Changed since" compares with a fresh pre-fill taken with the record as of the day of Confirm,** so a birthday since isn't a change but a corrected date of birth is. The clinician's own answers aren't compared. The line shows only while the assessment is shown as confirmed and unchanged (`sinceConfirmed` in `apps/web/src/features/episodes/assessments.ts`).
- **No "Use the new values" button** (Rahul's answer was one line). To use a new value the clinician changes the item and confirms again, so a typed BMI says "Entered by clinician". A button is in pending.md if clinicians want one.
- **Once a confirmed assessment is changed, its age and sex are the record's as of today** (test report 4, F-1: they had stayed frozen, so a new Confirm stored the old ones again). The other items keep their confirmed values until changed (`changedItems`). If only the record's age or sex has changed, the box can't be cleared without changing another item: **Rahul, 6 Nov: leave it** (rare; answers.md 8), and fold it into the pending "Use the new values" button if clinicians ask.

### 5 Nov 2026: S47 built (assessments with STOP-Bang; builder's choices, for testing and verification)

- **An assessment is a platform questionnaire with real versions** (`questionnaires.assessment`, no trust or author; migration 00038), so an episode's form points at the exact wording its clinician saw, and the answers sit in `episode_answers` as the HQ's do. Its locked JSON is Go's `internal/assessment/<id>.json`, written from `packages/clinical` (`npm run assessments -w packages/clinical`; a Vitest test fails if they differ). The first add publishes it; changed wording publishes a new version, and episodes keep theirs. No seed or deploy step. ([build notes](sessions/S47-assessments-stopbang/build-notes.md))
- **The trust's questionnaire queries cast `org_id` and `created_by`** (`sqlc.arg(org_id)::uuid`) now that the columns may be NULL, so sqlc's Go types didn't change (about 35 call sites otherwise).
- **No score is stored:** the browser works a confirmed assessment's score out from its answers and the patient's age and sex on the day of Confirm (as the HQ uses the day of sending). Confirm is the clinician row's `validated_at`; a save without it clears it.
- **The patient's HQ answers count only once they've sent them;** an unconfirmed assessment is pre-filled afresh on each open, keeping what the clinician entered; a confirmed one shows what was confirmed.
- **`observations.precedence` (the brief's `obs_precedence`) chooses which BMI comes first;** the other still fills a missing one.
- **Sex Other or Not known leaves STOP-Bang's G missing,** so it stays Incomplete and can't be confirmed, as in the HQ (S44c).
- **After test report 1:**
  - **A change back to the value shown keeps where that value came from** (the HQ, say), and isn't counted as a change.
  - **Save and Confirm wait while the BMI box holds anything that isn't a BMI within its limits,** so a mistake can't quietly save the number typed before it.
  - Go's refusal names the limits ("BMI: a number from 5 to 150.").
  - After report 2: while the box holds a mistake or is emptied, **B counts as missing,** so the count and score never use a value the box no longer shows.
- **After verification 1:**
  - **A changed assessment's score uses today's age,** the day a Confirm records. The Confirm day's age is used only while it's shown as confirmed and unchanged.
  - **The card can't be saved or confirmed until the HQ and the observations have loaded,** and it says which failed. Otherwise the BMI could quietly be the patient's, against `observations.precedence`.
  - **Go refuses a Confirm with an item unanswered** (400, by walking the JSON; no evaluation). A pre-filled BMI outside the question's limits isn't used.
  - ([build notes](sessions/S47-assessments-stopbang/build-notes.md#fixes-after-verification-1-5-nov))
- **After verification 2 (6 Nov):** if the assessments fail to load, **the POA Summary says "Assessments: Couldn't be loaded"** rather than leaving a confirmed assessment out. ([build notes](sessions/S47-assessments-stopbang/build-notes.md#fixes-after-verification-2-6-nov))
  - ([build notes](sessions/S47-assessments-stopbang/build-notes.md#fixes-after-test-report-1-5-nov))
- **The seed adds two made-up Trust A HQs for testing:** Demo sleep HQ (S, T, O and P by STOP-Bang's keys) and Demo STOP-Bang HQ (the ready-made group).

### 5 Nov 2026: S47's answers (Rahul, asked at the start of `/build-session S47`)

All four are the recommended options. ([S47 answers](sessions/S47-assessments-stopbang/answers.md))
- **A clinician adds an assessment from the episode page** ("Add assessment → STOP-Bang"). Adding one automatically, or per procedure, can follow once trusts say which procedures need which assessments.
- **STOP-Bang's neck item is a Yes or No the clinician answers,** in the published wording (collar over 43 cm for men, 41 cm for women). It adds no neck observation kind.
- **A trust setting, `obs_precedence`, on by default, picks the BMI a score uses** (OBS-04): on, the hospital BMI when there is one, else the patient's; off, the patient's. Each item says which it used.
- **An HQ that already holds STOP-Bang fills every item, and the clinician still confirms.** Every assessment is confirmed by a clinician, recording who and when.

### 31 Oct 2026: S46's test report 5 (Rahul's answers)

- **A save that changes a trust's observation ranges is refused if someone changed them since the page loaded** (409, "Someone else changed the observation ranges. Reload to see them, then make your change again."; *the setting was renamed in S73, so it now says "the clinical record ranges"*). Chosen over merging rows, which would leave two admins changing one row silently overwriting each other, and over last save wins, as other settings work. The ranges are one setting, so a page left open would otherwise put back every row, unseen, on a clinical limit. The page sends what it loaded (`loaded`), and Go compares it under the lock it already takes. No migration. Other settings are unaffected. (`staleRanges`)
- **A caller who leaves mid-request is audited as Cancelled (status 499), not Refused (500).** A browser moving to another page cancels its requests, which fails the query. Found chasing unexplained 500s in the audit log: 40 dropped requests gave 40 new 500 rows. The row stays, as the request happened; a timeout is still our failure. Holds on every audited route. (`auditStatus`)
- **A note over the limit is refused, not cut:** the box has no `maxLength` now, and the panel says "The note is too long (2000 characters at most)." with what was pasted still there, so a long ECG report can't lose its end unseen. Go sends the limit (`maxNote`).
- **With observations off, the web app doesn't call their routes,** so a hospital without them gets no refused audit row per page open. The episode's GET sends `observationsOn`. The routes still answer 403.

### 30 Oct 2026: S46's verification (Rahul's answers and the fixes)

- **A correction marked entered in error doesn't bring back the value it replaced** (Rahul: no harm, they can correct it again). Nothing counts until someone enters a value, and the Entered in error form on a correction says so: "The value it corrected won't count again. To put a value back, use Correct." **This differs from S44b's ASA grades on purpose:** an older grade was a valid judgement, but a corrected reading is one a clinician has already said was wrong, so it shouldn't come back without anyone choosing it. S46's answer 2 stands otherwise. ([verify.md](sessions/S46-observations/verify.md), F-2)
- **A correction gets the same "Save it anyway?" as a new reading** (OBS-03): it's a value typed by hand, as likely to be mistyped. (F-1)
- **A reading can't be dated before the patient's date of birth** (400), for a new reading and a correction: the panel can't change a saved time, so a mistyped year would otherwise stay. The limit is the start of that date anywhere, 14 hours ahead of UTC, so a birthday reading in any zone passes. (Rahul, 30 Oct)
- **The ranges editor sends only the measures that differ from Preopsis's defaults,** so a trust that changes one limit keeps following the defaults for the rest, including the clinician-checked values when they ship. (Rahul, 30 Oct; replaces the builder's choice to save all ten)
- **A reading's times are compared as times, never as text** (`byTime` in `@poised/clinical`): the API's strings differ in offset and fraction. (F-5)

### 30 Oct 2026: S46 passed manual testing (builder's choices from the fix loop)

- **A reading's Measured at is the time of Save unless the clinician changes it,** not the time the form opened; the box says so until it's changed. A reading entered a few minutes after the form opened would otherwise carry the wrong time. ([build notes](sessions/S46-observations/build-notes.md))
- **The Settings page's range boxes are plain text boxes, not number inputs:** Mantine's NumberInput dropped a typed minus, so "-1" was saved as 1. What's typed goes to Go, which refuses it with its own message.
- **The reading boxes take only plain decimals (a comma allowed),** so "1e2" and "0x10" are refused, not read as numbers.
- **A missing, empty, text or `null` range limit is refused, naming its measurement** ("Weight: give all four limits as numbers."). Before, `null` read as 0.

### 29 Oct 2026: plan C7 split into S46–S49, and S46's answers (Rahul)

- **C7 is split into four sessions:** S46 observations; S47 assessments with STOP-Bang first (attach, pre-fill with sources, Confirm, `obs_precedence`), which makes C7 usable by itself, as the plan's "ship STOP-Bang alone first" asks; S48 DASI, PRISMA-7 and Apfel; S49 MUST, falls risk, VTE and Rockwood. Each later brief's questions are asked when its session starts. ([sessions/README.md](sessions/README.md), Plan C7)
- **Observation ranges are platform defaults that each trust can change** (Rahul chose this over the recommended platform-only list). Go holds the defaults (made up until a clinician checks them), and a trust's whole-trust admins can change each kind's soft range and hard limits as a trust-level setting. **Some checks stay fixed in Go whatever a trust sets:** no negatives, a diastolic not above its systolic, no future time, and a hard range must contain its soft range (a trust value that breaks one is refused, 400). ([S46 answers](sessions/S46-observations/answers.md), 1)
- **A reading is corrected, or marked entered in error, each with a reason; the old row is always kept** (superseded), as S44b's ASA grade history works, so clinicians meet one pattern. ([S46 answers](sessions/S46-observations/answers.md), 2)
- **One stored unit per observation kind; each country's display units come from Go's country config** (A-20). The UK's display units are the stored ones; nothing converts until a second country needs it (e.g. mg/dL glucose, °F). ([S46 answers](sessions/S46-observations/answers.md), 3)
- **S45 was committed locally on 29 Oct (4 commits, not pushed)** after verification 1, with Rahul's yes; H-2 (a green pipeline) waits for his push.

### 29 Oct 2026: S46 built (observations; builder's choices)

- **Readings don't change the episode's revision or write General notes lines:** they have their own history (who, when, why), and saving one never makes another tab's episode edit stale. The routes still take the episode's lock and refuse a cancelled or archived episode (409). ([build notes](sessions/S46-observations/build-notes.md))
- **Observations off at a hospital: every observation route is a 403,** and the card and the POA Summary's Hospital BMI line are hidden.
- **The panel never warns about a value outside the hard limits:** it sends it, and Go's refusal shows (found by J12). A correction keeps the reading's kind and time. The diastolic must be strictly lower than the systolic. Height, weight, temperature and glucose take one decimal place, the rest whole numbers.
- **Gotcha:** `GLUCOSE_UNIT` and `TEMPERATURE_UNIT` are required with `CONFIG_STRICT`, so QA's functions refuse to start without them; `infra/countries.py` sets them, deployed with the push.

### 29 Oct 2026: S45 on QA (with Rahul; deployed by hand; tested 29 Oct, test report 1 all passed)

- **The evaluate calls stay inside the locks.** Measured on QA: a cold start loads in about 230 ms, a send's call takes 120–350 ms, Publish's and Complete review's 1–12 ms, so the worst case is about 0.6 s, under the 1 s that would have needed Rahul (S44a answer 12). No provisioned concurrency. ([build notes](sessions/S45-evaluate-lambda/build-notes.md), "QA deploy and measurements"; pending.md's four lock items)
- **To break the function on purpose, set its reserved concurrency to 0** (`aws lambda put-function-concurrency … --reserved-concurrent-executions 0`; mend with `delete-function-concurrency`): every call is refused, nothing is deleted, and no test deploy is needed. A CDK deploy doesn't undo it, so always mend it by hand. Used for H-1 ([infra/README.md](../infra/README.md), "The evaluate Lambda on QA").
- **Rahul asked what QA costs:** practically nothing. The function and its logs are pay-per-use (inside the free tier at QA's volume), and its alarm is the third of CloudWatch's free 10.
- **Gotcha:** the first `make e2e` against QA after an idle spell can say "The app isn't answering": QA's Neon database was asleep. Run it again.

### 28 Oct 2026: the evaluate Lambda on Node 24 (Rahul, asked by Claude during S45)

- **The evaluate Lambda runs on Node 24 now** (`nodejs24.x`; its bundle targets `node24`), because AWS drops Node 22 Lambdas around April 2027. **The repo, the local service and the pipeline stay on Node 22 and move to 24 before go-live.** The bundle uses no Node built-in, so the gap is small. ([build notes](sessions/S45-evaluate-lambda/build-notes.md))

### 28 Oct 2026: S45, the evaluate Lambda (code part; builder, no AWS access; QA deploy and measurements to do with Rahul)

- **On AWS the Go APIs invoke the Lambda `poised-<env>-evaluate`** (Node 24, arm64, 1024 MB, 20 s; no database, settings, secrets or VPC; its role only writes its logs) through `evaluate.Lambda` (AWS SDK `Invoke`, payload `{op, input}` → `{status, body}`, the HTTP service's same body). **`EVALUATE_FUNCTION`** names it; `EVALUATE_URL` stays for local; `CONFIG_STRICT` needs one, and **both set is refused**. A function error, a failed invoke or a status other than 200 fails safe as before (`EVALUATE_FAILED`). ([build notes](sessions/S45-evaluate-lambda/build-notes.md))
- **Only staff-api and patient-api may invoke it.** The jobs Lambda gets the name (Go's strict config needs it to start) but no permission.
- **The alarm `poised-<env>-evaluate-failures`** counts `EVALUATE_FAILED` in the two APIs' logs, to the existing alert topic. `make build-lambdas` bundles the function into `apps/api/dist/evaluate/index.js`; the pipeline is unchanged.
- **Gotcha:** the pipeline's checkout has no `.git`, so `build.mjs` takes the evaluator's version from `CODEBUILD_RESOLVED_SOURCE_VERSION` there.

### 28 Oct 2026: S44c, C6's last open items (builder, automatic run; test report 1: F1 fixed (the sample patient's Sex offers Other and Not known); tested 28 Oct, test report 2 all passed; verification 1 needed fixes (opening a set cleared answers; the STOP-Bang choice on the Rules page), done; test report 3 all passed; verification 2 needed one fix (a typed number's follow-up wiped while editing), done; tested again 28 Oct, test report 4 all passed; verification 3 needed fixes (F4, F5) and Rahul's answer 8, done; tested again 28 Oct, test report 5 all passed; verified 28 Oct, verification 4)

Rahul's 28 Oct answers built as briefed ([build notes](sessions/S44c-c6-last-answers/build-notes.md)); the builder's own choices:
- **Clear on hide:** the patient's form (and staff's Fill in for the patient) uses SurveyJS's `clearInvisibleValues: "onHiddenContainer"`, switched on after the answers load so opening a set clears nothing (`loadForPatient`; verification 1, F1): an answer goes the moment its question, page or group is hidden, and that clearing is a change the form autosaves. **An answer hidden when the set opens** (e.g. pre-filled into a question whose condition is false) stays until the patient finishes the set, and a send drops it (S44a's backstop). **Another Question Set** a change hides (or questions there): after each save, `clearedAnswers` compares what the form showed before and after the change and saves the other sets without the answers the change hid; only what this change hid, so an answer already hidden is left for the send. It runs only when another set mentions a changed answer (a cheap check), as the form saves on each pause in typing.
- **A held auto-triage message stays held through any change that sends no message of its own** (On hold, Not ready, Admit, archive, Undo, un-archive); a change that sends one (Ready for admission by hand, Cancel) or a re-open ends it (`SetEpisodeStatus`'s `end_wait`). Checked sends it only at the auto-triaged status (as before), and the episode's `triageMessagePending` is shown true only there, so the card doesn't promise a message while On hold. Checked clicked away from that status ends it (pending.md).
- **A rule can test that a score isn't in some bands** (`when.notBand`, Go's `asarules.When.NotBand`, the same shape check as `band`): the simplest shape for "unless STOP-Bang is High", and it holds in an HQ without the score, so the defaults work in every HQ. The defaults' Low risk rule has `notBand: stopbang_score / b_high`. In words: "…and STOP-Bang score isn't High risk", with "(not in this HQ)" when the HQ hasn't it; the Publish window's line leaves it out then. Only a band the score doesn't have is a publish problem. The Rules page's form has "and a score isn't in a band".
- **"Other" is Incomplete only for the ready-made STOP-Bang** (`allAnswered` knows its score's key); an author's own score with a sex line still scores "Other" (no male point), as before. The score's settings say "A patient whose sex is Not known or Other makes STOP-Bang Incomplete."
- **No "Patient answered" line on a question the patient never saw:** `shownToPatient` works out, from the answers the patient sent, which questions their form showed (a send keeps only those, S44a); Validate and the POA Summary give a line (and the POA's "Changed by clinician" badge) only for those.
- **Verification 3 (F4): the test is turned round: only a choice clears at once** (radio, checkbox, dropdown, tag box, image picker, boolean, rating, ranking); every other change (text, numbers, a BMI's height and weight, a Calculation a number feeds, lists) waits for the autosave. A question such a change shows is remembered as shown, so hiding it again before the save still clears it. **F5:** a "score isn't in a band" test on an author's own score the HQ no longer has is a publish problem ("its score isn't in this HQ any more"); only a ready-made score (STOP-Bang) may be missing.
- **A clearing save made by the form doesn't stop Start fresh** (Rahul, answers.md 8): the other set's save is marked `cleared`, and Go counts it (`episode_answers.cleared_saves`, migration 00036) only if the new answers are contained in the old (`<@`, so nothing changed or added); Start fresh then allows `revision = 1 + cleared_saves`. The "started" column (reminders, "In progress") is unchanged.
- **Verification 2 (F3): a choice clears hidden answers at once, a typed answer only at the autosave** (after the pause in typing), so a number edited 20 → 2 → 25 doesn't wipe the follow-up it shows. SurveyJS's `clearInvisibleValues` isn't used any more (its default clears on Finish); `loadForPatient` compares the questions shown at the last check with those shown now and clears the answers that went, repeated for a chain. It's built in the same `useMemo` as the model (React builds a memo twice in development, so a ref set inside it could belong to the discarded model).
- **Verification 1:** the patient's form loads a set's answers **before** switching on the clearing (`loadForPatient`), so opening a set never clears or saves anything; the Rules page's "Score not in a band" always offers "STOP-Bang score (not in this HQ)" when the HQ hasn't it (`notBandChoices`).
- **The sample patient** in the Preview and Test the whole HQ offers every sex a patient record can have (Female, Male, Other, Not known; test report 1, F1), so an author can try STOP-Bang's Incomplete before publishing.
- **Small fixes:** `TouchVersion` stamps only a draft; a clinician's save refused after no row re-reads the status (review complete → its wording); Complete review says "This episode isn't waiting for review any more." when the episode moved on before anyone reviewed it (`review_completed_at` empty), else "already complete"; a rename, delete or content save of a Question Set that's gone says "This Question Set has been deleted." (409 when it went while the request waited; 404 once gone, which is also what another trust's set gets).

### 28 Oct 2026: C6's last open items answered (Rahul, asked by Claude in chat after the S44a–S44b run)

Every item is in [S44c's answers](sessions/S44c-c6-last-answers/answers.md); built in S44c, before S45 (brief written 28 Oct).
- **The patient's form clears an answer as soon as its question is hidden** (SurveyJS "clear on hide"), so the screen and what's stored always agree, even in a chain (B shows A, A shows C; B back to No). Rahul accepted that a patient who flips a question loses the follow-up's answers. S44a's server-side "keep only what the form showed" stays as the backstop.
- **A held auto-triage message stays held after Undo or un-archive** back to the auto-triaged status, so Checked still tells the patient. A status set by hand still ends the wait (S44a), so nothing goes twice.
- **A High STOP-Bang holds back the default "Low risk" auto-triage** (the platform defaults), so a clinician sees a patient with likely sleep apnoea first. Only new HQs, and new versions of HQs without rules, get it; authors can change it.
- **STOP-Bang is Incomplete when the patient's sex is "Other"**, as for "Not known" (fails safe). *Supersedes* S38's build-notes decision 4 ("Other" gets no male point and a definite band).
- **A question the patient never saw has no "patient answered" line** on Validate or the POA Summary. Rahul: it's obvious the clinician answers it, and nothing goes back to the patient; if it isn't answered, the review can't go forward (S44's check).
- **Re-adding the anaesthetist's grade that already counts is allowed** (as built in S44b: "confirmed as 3", with a reason).
- **S44c also takes four small fixes** from S44a's verifications 2–3 (`TouchVersion` only on a draft, and three clearer refusal messages).

### 27 Oct 2026: S44b, the anaesthetist's ASA grade as a history (builder, automatic run; test report 1: 18 of 19, F1 cosmetic fixed; tested 28 Oct, test report 2 all passed; verification 1 needed fixes (the reason rule, a delete guard), done; test report 3 all passed; verified 28 Oct, verification 2)

Rahul's 27 Oct answers built as briefed ([build notes](sessions/S44b-asa-grade-history/build-notes.md)); the builder's own choices:
- **`anaesthetist_asa_grades`** (migration 00035): grade, `given_by` (NULL only for a grade carried over: "Recorded before the history", its time that of the General notes line that set it), `given_at`, `reason`, and `error_by`/`error_at`/`error_reason`. **`episodes.anaesthetist_asa` is dropped**: `GetEpisode` works out the grade that counts (the latest not entered in error) with a join, so the episode's JSON keeps `anaesthetistAsa`; the locked paths (status moves, auto-triage, the grade routes) read it with `CountingAnaesthetistGrade` *after* `LockEpisodeStatus`, in a statement of its own (a join in the locking statement could see the grades as they were before the lock was granted). **Triggers refuse any change to a grade's row** except marking it entered in error once, **and any delete** except the episode's own deletion (the cascade; verification 1), so even a wrong query can't edit, unmark or delete one.
- **A reason is required for every grade after the episode's first** (422 "Say why the grade is changed."), including the correct grade after one entered in error (*verification 1*: Rahul's answer 2 says "every grade after the first"; the builder had first required it only while a grade counted). Nothing counting, the note reads "set to N: <reason>".
- **"Ready for admission or later"** is Ready for admission, Admitted and Discharged; at On hold or Not ready the only grade can be marked (a move back to Ready for admission is then refused until a grade counts, as S43 built). Cancelled and archived episodes' grades are read-only (409), as their flags and tasks are.
- **General notes:** "Anaesthetist ASA grade set to 3" (S20's wording, for the first), "Anaesthetist ASA grade changed from 3 to 4: New echo result", "Anaesthetist ASA grade 4 marked entered in error: Wrong patient". The same grade as the one that counts is accepted (with a reason) and reads "confirmed as 3" (test report 1; whether to refuse it instead is in pending.md).
- **The POA Summary** shows the history newest first, each with "Given by … on …: reason", the one that counts badged **Counts**, one entered in error struck through with "Entered in error: marked by … on …: why"; **Add grade** and **Entered in error** are inline forms (no modals). The Go `changeEpisode` helper gained `changeLockedEpisode` (the change sees the locked episode and words its own note).

### 27 Oct 2026: S44a, the C6 follow-ups (builder, automatic run; test report 1: 26 of 27, F1 and E1/E3/E4 fixed; tested 27 Oct, test report 2 all passed; verification 1 needed fixes (the calendar, chained follow-ups, Question Set writes racing Publish, the stored `sent`), done; tested again 27 Oct, test report 3 all passed; verification 2 needed one fix (a reorder's lock deadlocking with a content save: `LockDraftVersion` takes NO KEY UPDATE), done; tested again 27 Oct, test report 4 all passed; for verification 3)

Rahul's 27 Oct answers built as briefed ([build notes](sessions/S44a-c6-followups/build-notes.md)); the builder's own choices:
- **A hidden score input adds 0 in one place** (`packages/clinical` `scores.ts`): `inputHidden` (this set's question, group or page hidden; an earlier set's key in the new `Earlier.hidden`), so `allAnswered` passes it, `score()` skips it, and a points line testing it is left out by **wrapping SurveyJS's `SurveyModel.prototype.beforeExpressionRunning` once** (every survey any view builds gets it). A band's "also when" runs with a hidden input's value removed.
- **On send, the evaluate service returns `sent`** (the patient's answers as their form showed them, `shownAnswers`, one pass), works its result out from it, and Go's `keepSent` only *removes* the keys it left out, with their pre-fill entries. The service failing, or a reply naming no set, keeps everything. `form_outputs` stores the reply whole, so it holds `sent` too.
- **A patient condition on clinician-only content is a publish problem** (`patientConditionProblems`): a patient set's, page's, question's, option's or skip rule's condition testing a clinician-only element, or anything in an earlier clinician Question Set.
- **Warnings that don't block** (`warnings.ts`): auto-triage that can't work (a score needing clinician-entered answers), on the Rules page and in the Publish window; a code the ASA guide grades left with no grade and no deliberate **No ASA grade**, which is now stored (`asaNone: true`).
- **The suggested status hides once reached or passed** (`reachedOrPassed`: the main path; the history for On hold and Not ready; an undone change doesn't count).
- **The four defects:** `SetEpisodeStatus` always clears a held message; `SaveClinicianAnswers` takes the episode row **`FOR NO KEY UPDATE`** (*not* the brief's FOR SHARE: the touch trigger updates the row in the same statement, so two SHARE holders would deadlock); Publish re-reads the version **`FOR UPDATE`** and checks its rules as locked, and **Question Set saves take the version `FOR SHARE`** (and save only into a draft), so neither can slip past a Publish; the score picker leaves out repeating-group questions.
- **A band's "also when" inputs are score inputs:** one unanswered makes the score Incomplete (the band can't be decided). Authors build it from the points lines' menus plus "The score"; a ready-made score's rule shows as words.
- **The age the HQ's rules use is at the hospital's time zone in the browser too:** `GET …/episodes/{eid}` gives `hospitalTimeZone` (null: the deployment's); `ageFrom(dob, at, timeZone)` reads the date there.
- **The local database was reset by renaming the old one `sj_before_s44a`** (the drop was refused); no draft had a test case afterwards, so S39's "E" script wasn't needed.
- **Test report 1, F1:** when every answer of a set is dropped on send, the row no longer names who entered it (`updated_by` cleared), so a set staff filled in shows no "entered by" marker once it holds nothing. A refused second Complete review now reloads the page (E4).
- **Verification 1 fixes:** the age's date is read in the **Gregorian calendar** whatever the browser's locale (`dateIn`: th-TH gave 2569); **`shownAnswers` repeats until nothing changes**, so a follow-up shown only through a hidden answer is dropped too and what's frozen is what every view shows; **every Question Set write (add, rename/audience, delete, reorder, content) holds the version `FOR SHARE` and writes only into a draft**, answering "Only draft versions can be changed." when Publish got there first; **`form_outputs` no longer stores `sent`** (data minimisation). Two questions for Rahul (the patient's screen showing a chained follow-up that won't be kept; a held message lost after Undo or un-archive) are in pending.md.
- **Gotcha (e2e):** on a freshly seeded database the Demo pre-op HQ is v1 with the default rules, so a journey that validates its send must re-open it first (`Api.review_by_hand`), as J16 now does.

### 27 Oct 2026: C6's open items answered (Rahul, asked by Claude in chat after the S38–S44 run)

Every item is in [S44a's answers](sessions/S44a-c6-followups/answers.md) and [S44b's answers](sessions/S44b-asa-grade-history/answers.md).
- **Two follow-up sessions before S45:** S44a (the follow-ups and the verifiers' defects) and S44b (the ASA grade history, on its own because it's a migration, routes, a UI and clinical). Then S45, then the push.
- **A score input that a condition hides adds 0 points;** a shown question left unanswered still makes it Incomplete. *Supersedes* S38's "a hidden input makes the score Incomplete" (26 Oct, builder's reading). Otherwise any conditional question in a score would stop auto-triage for every patient it's hidden from.
- **On send, only what the patient's form showed is kept.** Answers to sets (and questions) hidden at that moment are dropped, so a set a clinician's correction brings back starts empty: the clinician answers it during validation, and nothing goes back to the patient. The stored record is what the patient sent.
- **Publish refuses a patient condition that tests clinician-only content** (it can never be true in the patient's form).
- **The thank-you page has one neutral wording** for every send ("…sent to the hospital. We'll contact you about what happens next."), because it can't know whether the rules will move the episode on.
- **Clinician-entered score inputs rightly stop auto-triage** (the clinician enters them and carries on), but the authoring tool **warns** the author that auto-triage won't work for that HQ, and why, and lets them go ahead anyway.
- **The rules' suggested status shows until the episode reaches or passes it** (and not once cancelled, archived or admitted).
- **The anaesthetist's ASA grade is never changed or cleared, in any status.** Grades are a history: each is kept with who and when; a re-grade needs a reason; a mistake is marked "entered in error" (struck through, still visible), and then the one before it counts again. Rahul: changing a grade is too risky. (S44b)
- **Production policy for changes to our clinical logic** (when a release would make a live HQ give a different result): **both** a regression check before every release (every trust's test cases, published and draft, run against the new code; each change is reported, signed off and told to the trust) **and pinning** for changes that affect results (a published HQ keeps its logic until the trust publishes a new version). For C10 ([c10-go-live.md](plans/c10-go-live.md)). For now, the local drafts whose test cases S39's "E" rule changed are updated by a one-off script.
- **All four verifier defects are fixed before S45** (S42's message sent twice, S44's Complete review race, S41's rules save racing Publish, S38's score picker offering repeating-group questions). The small improvements chosen are the two clearer messages, the ASA guide nudges, the suggested ASA on Validate and only after sending, and the age in the hospital's time zone. Authors' own bands get "also when" too.
- **S45 measures the evaluate call on QA before changing anything:** if it takes more than about 1 s while locks are held, the builder asks before moving the calls out of the locks. No provisioned concurrency (it costs money even when idle).
- **The local database is reset** (in S44a, keeping HJE Full HQ), and `test_audit.py` reads the audit CSV as a stream. **The audit log's "Listed episodes" rows are not capped:** the audit log is the record of who saw which patients, so it stays complete (Claude's correction to its own suggestion, the same day).
- **Saved option lists stay copies** (as built, OPT-02): a list change doesn't reach existing questions.

### 27 Oct 2026: S44, the server's checks on send and on Complete review (builder, automatic run; tested 27 Oct, test report 1 all passed; verified 27 Oct, verification 1: four non-blocking notes in pending.md)

- **Send** (both routes): the one evaluator call S41 makes also decides the send. A set the patient's form shows that isn't complete → **409 "Please finish “Your health” before sending your answers."**, every such set named; the check runs after the freeze in the send's transaction and a refusal rolls it all back, so nothing is frozen and the status is unchanged. The service failing → accepted as before (S41's fail-safe). Closes pending.md's "The API accepts Send with no answers". ([build notes](sessions/S44-server-checks/build-notes.md))
- **Complete review:** Go asks the service a new question, **`POST /shown`** (`shownSetsFor` in `packages/clinical`: the episode page's own `shownSets`, clinician's view, over the answers that count now: the clinician's copy where there is one, else the patient's; the patient as on the day they sent). A shown set with no validated copy → **409 "Validate every Question Set first: “About you” isn't validated."**; a set its condition hides doesn't count. The service failing → allowed, with one `EVALUATE_FAILED complete review, form <id>` log line (no note, nothing stored). Closes pending.md's "Complete review isn't checked on the server". *Builder's choice:* a third call rather than reusing `/evaluate`, which counts only the patient's answers. S45's Lambda routes `/shown` too.
- **Gotcha (tests):** an integration test that completes a review must validate every set first (`validateAll`), and an e2e journey that sends through the API must give every required answer (J16b's `sendable()` for Trust B's Demo pre-op HQ).

### 27 Oct 2026: S43, tasks, flags and the anaesthetist's ASA from rules (builder, automatic run; test report 1: 16 of 17, F-1 fixed (a stale Clear's form now closes after Reload once its flag is cleared); tested 27 Oct, test report 2 all passed; verification 1 needed fixes (a rule's same-titled task for a second team was lost; the Undo into Ready for admission now blocked too; flag-name limits; each flag name once), done; test report 3 all passed; for verification)

- **Rahul's answer (26 Oct):** a rule's flag (e.g. "Anaesthetic review") is cleared by **any clinician at the hospital with one click and a short reason**; who, when and why are recorded; it comes back if a later send fires the rule again. ([build notes](sessions/S43-rule-actions/build-notes.md))
- **On send** (both routes, in the send's transaction, before S42's auto-triage), `internal/triage.ActionsOf` turns the fired rules into writes, each with an automatic General notes line: a **task** for the rule's team (`tasks.created_by_rule`, "Added by rule: High risk"), a **flag** (`episode_flags`, migration 00034), the **anaesthetist's ASA requirement** (`episodes.anaesthetist_asa_required_by`, met while an anaesthetist's grade is saved) and **suggested statuses** (`episodes.rule_suggestions`, shown, never applied). The evaluator failing → none. *Builder's reading of "no duplicate":* no second open task or standing flag from the same rule; a done task or cleared flag comes back on a later send that fires the rule.
- **While the requirement is unmet, a move into Ready for admission is refused** (409 "Add the anaesthetist's ASA grade first."): a pick and an undo, not un-archive (it restores exactly what was archived). The status control greys the move out and says why (`episode.Option.Blocked`). Auto-triage is held by S42's guard, and also by a requirement standing from an earlier send.
- **Clearing:** `POST …/episodes/{eid}/flags/{fid}/clear {reason, revision}`, audited `flag.clear`; 409 when already cleared, stale, cancelled or archived.

### 27 Oct 2026: S42, auto-triage and the Auto-triaged worklist (builder, automatic run; test report 1: 18 of 19, F-1 and E-1/E-2 fixed; tested 27 Oct, test report 2 all passed; for verification)

- **Rahul's answers (26 Oct):** an episode leaves the **Auto-triaged** list when a clinician clicks **Checked** (name and time recorded); **a setting on each HQ decides when the patient's message goes, by default at once** (answers 2: "auto-triage should go straight to ready and the comms go out; configurable when the HQ is created"), with guards that can't be switched off. **Before go-live (C10) the trust's clinical safety officer signs off this default** (hazard log lines in pending.md). ([build notes](sessions/S42-auto-triage/build-notes.md))
- **On send** (both routes, in the send's transaction), Go reads the stored result (`internal/triage.Decide`): the **first fired rule with an auto-triage action** wins; the episode moves from Ready for review to its target as the new system-only move **`auto_triage`** (`episode.CheckAutomatic`; never in `Check` or `Options`, so no role can make it by hand; the history names the rule, no user), with an **automatic** General notes line "Auto-triaged by the rule “Low risk”: ASA II, no red or amber flags → Ready for admission". **The guards:** the evaluator ran; no red or amber flag; no score Incomplete; no fired rule requiring the anaesthetist's ASA when the target is Ready for admission (S43's action, honoured now). A guard that stops it writes "Not auto-triaged by the rule “…”: <why>. Review this HQ by hand." The rules' test cases are guaranteed by publish (S41's server check), not re-checked on send.
- **Stored on the episode** (migration 00033): `triage_rule`, `triage_summary`, `triaged_at`, `triage_message_pending`, `triage_checked_by/at`; **a re-open clears them** (a person reviews it now: off the list, no stamp, a held message never goes; the history keeps what happened). The `move` CHECK gains `auto_triage`; `in_worklist` gains `auto_triaged` (triaged, unchecked, not cancelled or archived), shown second, after Ready for review.
- **Checked:** `POST …/episodes/{eid}/triage-checked {revision}` (audited `triage.checked`), any clinician at the hospital; 409 unless auto-triaged and unchecked (and not cancelled or archived), stale revision 409. A held message goes on Checked only if the episode is still Ready for admission.
- **The HQ's setting is `messageAfterCheck`** in the rules JSON (off by default; `defaults.json` names it; a set from before S42 reads as off), on the Rules page. *Builder's choice:* the research's third option, "suggest only", wasn't built as a setting: an author gets it by replacing the rule's auto-triage action with "suggest Ready for admission" (S43 shows suggestions).
- **Test report 1 (E-2): the guards live in `packages/clinical` too.** `firedRules` holds a rule's auto-triage for a red or amber flag, an Incomplete score or the anaesthetist's ASA (as for no grade), with `heldReason`, so the Preview, Test the whole HQ, test cases and the server agree (the C6 plan's rule); the Publish window's line names the guards. Go's `triage.Decide` reads `heldReason` for its note and still checks the guards itself.
- **The message's wording** stays S21's hospital setting (it doesn't say "fit for surgery"); see pending.md.
- **e2e:** `Api.published_hq` takes the default rules' auto-triage out unless `auto_triage=True` (the older journeys check the review by hand); `Api.without_auto_triage` for an HQ published in the browser, `Api.review_by_hand` re-opens an episode a seeded demo HQ auto-triaged. **Gotcha:** the seeded demo HQs give no ASA grade and no flags, so their sends are auto-triaged to Ready for admission.

### 26 Oct 2026: S41, the evaluate service, run locally (builder, automatic run; test report 1: 15 of 17, F-1 fixed; tested 27 Oct, test report 2 all passed; verified 27 Oct, verification 1: four minor findings to pending.md, none blocking)

- **The server works out a sent HQ's results itself** (D-1's exception to "Go never evaluates SurveyJS"): `packages/clinical/src/evaluate.ts` holds two pure functions, `evaluate` (what the patient's answers give, as the clinician's view shows them before validation: shown sets, each set's disclosures and scores, the suggested ASA with reasons, red and amber flags, the rules that fire with their actions and lines, and which of the patient's sets are shown and complete in their own view) and `checkPublish` (the browser's `publishProblems`, with each set's audience). **`apps/evaluate`** serves them on 127.0.0.1 (`npm run evaluate`; **`make dev` starts it as a third process**; built with esbuild; the evaluator's version is the git commit). ([build notes](sessions/S41-evaluate-service/build-notes.md))
- **Go calls it through `internal/evaluate`** (`Evaluator`; `HTTP` at `EVALUATE_URL`, default `http://127.0.0.1:8090`, **required with CONFIG_STRICT**; `Recorder` in the integration tests). It sends the published version whole, the patient's answers, their age (worked out by Go at the hospital's time zone) and sex, and the procedure; **never the patient's name**. Shared fixtures (`internal/evaluate/testdata`) keep the Go and TypeScript sides in step.
- **On send** (both submit routes, in the send's transaction) the reply is stored in **`form_outputs`** (migration 00032; one row per send; result or error). **Nothing acts on it yet** (S42). **It fails safe:** if the call fails (down, 5 s timeout, bad reply) the send still succeeds and goes to Ready for review, the error is stored, one `EVALUATE_FAILED form <id>: …` line is logged (never an answer), and the General notes say "The automatic checks didn't run. Review this HQ by hand." (an **automatic** line, shown "Automatic" whoever sent it, written at the transaction's time right after the status line: `AddAutomaticEpisodeEventNow`; test report 1, F-1)
- **Publishing re-checks through the service**: its problems are refused in the same 422 as the key checks (*the brief said 400; the builder kept today's refusal, which the Publish window already lists*); if it can't be reached, **503 "The checks couldn't run. Try again in a minute."**, so nothing is published unchecked. This also closes S40's "Publish checks the rules loaded when the editor opened": the server checks the stored rules.
- **Gotcha (S45 must fix before the push):** QA's Lambdas run with CONFIG_STRICT and don't set `EVALUATE_URL` yet, so with this code they wouldn't start. Nothing is pushed until S45 (S41 answer 1).
- **Gotcha:** `make dev`'s evaluate service holds port **8090**; a stray copy left running (e.g. a tester's `make evaluate`) makes the next one fail to start while the old one keeps answering with old code. Check `lsof -nP -iTCP:8090 -sTCP:LISTEN` when restarting.

### 26 Oct 2026: S40, ASA rules on the HQ (builder, automatic run; test report 1: 23 of 24, F-1 and the exploring findings fixed; tested 26 Oct, test report 2 all passed; verification 1 needed F1–F2, done; test report 3 found a save race, fixed; test report 4 all passed; verified 26 Oct, verification 2)

- **Rules are stored with each questionnaire version** (`questionnaire_versions.rules`, migration 00031, one JSON object: the rules in order, `noGradeAutoTriage`, and the whole-HQ test cases; `rules_revision` makes a stale save a 409, as chapters' revision does). NULL only for versions published before S40 (they have no rules); the migration gave existing drafts the defaults. **The platform defaults are a Go file** (`internal/asarules/defaults.json`): Low risk (ASA ≤ II and no red flags → auto-triage to Ready for admission) and High risk (ASA ≥ III → task "Book anaesthetic review" for the anaesthetists, flag "Anaesthetic review", require the anaesthetist's ASA). A new HQ, the seed's demo HQs and a new version of an HQ with no rules get them (S40 answers 1); a new version otherwise copies its rules. ([build notes](sessions/S40-asa-rules/build-notes.md))
- **Go checks the shape only** (`asarules.Check`: known actions, auto-triage to Ready for admission, Ready for POA or POA complete, at most once per rule; a suggested status after review and before admission; a task as `episode.TaskInput`; procedures must be the trust's) and answers in plain words ("Rule “High risk”: Enter the task."). `PUT …/questionnaires/{qid}/rules` (whoever may edit the chapters; 409 on a published version), not audited. **Which rules fire is `packages/clinical`'s `rules.ts`.**
- **No ASA grade counts as ASA I; the HQ's setting (on by default) decides whether such a patient can be auto-triaged** (S40 answers 2): with it off, a rule still fires but its auto-triage is taken out ("no auto-triage: no ASA grade"). *Builder's reading: the setting is about auto-triage only; the rule's other actions still apply.*
- **Rules look at the patient's answers as the clinician's view shows them before any validation** (what S41's brief says the server will work out on send): every Question Set, with answers only in the patient's sets, so a clinician-only score worked out from them (STOP-Bang) counts, and a clinician set's own questions never do. Every rule that matches fires, in order. "No red flags" means no red flag; an amber one doesn't stop it (the brief's words; S42's own safety check adds amber).
- **Whole-HQ test cases** (S40 answers 4; the per-set test cases are unchanged): made on **Test the whole HQ** (the patient's sets as tabs, a sample patient and procedure), stored with the rules, answers by question key (they survive new versions, whose chapter ids change). Their lines: "Suggested ASA II" (or "No suggested ASA") and one "Rule fires: <name> (<actions in words>)" per rule, so a changed limit, target, task or name fails them. They run after every change on the Rules page; `publishProblems(sets, rules)` blocks Publish on a failing one and on a rule whose score, band or code the HQ no longer has.
- **Test report 1 fixes:** the Preview's Rules that fire is worked out in the clinician's view whichever view is shown (`setFiredRules`), so a clinician-only score counts as it will on send; **whole-HQ test case names are unique** (Go checks), and saving a case under its name replaces it; ranges read "is I to VI", never "at most". After test report 2: a whole-HQ test case lists the ASA line first, then the rules in their order (compared as a set).
- **A rules save names the version the page loaded** (verification 1): Go refuses it (409) once another version is the latest, as publish does, so a stale page never writes onto a new draft.
- **The Rules page saves one change at a time** (test report 3): while a save is in flight nothing else is sent (`oneAtATime`) and every saving control is disabled, so two saves never carry the same revision.
- **Grades are written in Roman numerals** in rules ("the suggested ASA is I or II", "ASA I–II"), as everywhere else in the app (*builder's choice; the brief's examples used 1–2*).
- **Gotcha:** the local database's audit log has grown so Trust A's audit CSV is about 435 MB ("Listed episodes" rows name every episode listed), so `test_audit.py::test_another_trusts_admin_sees_nothing_of_trust_a` fails reading it ("Cannot create a string longer than 0x1fffffe8"). Not S40's; resetting the local database fixes it (pending.md). *30 Nov (S57): the log is now 242,661 rows, 913 MB, and that journey takes 60 to 96 s alone, so it can pass its 120 s limit while another suite runs; run it on its own before suspecting the code.*

### 26 Oct 2026: S39, the ASA guide and the suggested ASA (builder, automatic run; test report 1: 22 of 22, two exploring failures (F1, F2) fixed; tested 26 Oct, test report 2 all passed; verification 1 needed two fixes, done; tested again 26 Oct, test report 3 all passed; verified 26 Oct, verification 2)

- **The ASA guide is a file in Go, not a `codes.asa` column** (`apps/api/internal/asaguide/guide.json`, embedded): the ASA statement's own examples (2020, adults, children, pregnancy), each with the seeded codes it covers. `GET /api/codes` sends each code's examples as `asaChoices` (`{grade, example, group}`, lowest grade first; `[]` for none). **Why:** Rahul's answer gives one code several grades (diabetes II or III), which one column can't hold; a file needs no migration or seed step. A unit test checks every code in it is in `db/seed/codes/codes.csv`. **Made up for testing: a clinician checks every line before go-live (C10).** Codes whose only example is a children's single one (AF, AICD, autism, cancer) are left out, so no child's grade fills in an adult form by itself. *Differs from the brief* (a nullable `codes.asa` loaded by the seed).
- **Verification 1 fixes:** once the author chooses **No ASA grade**, adding another code fills in nothing and asks nothing (its examples join the box; No ASA grade stands). Removing a code keeps the **Emergency (E)** tick on the grade that replaces it. Answers given by hand (the preview, test cases) count the suggested ASA as 0 (none), as an episode with no grade does.
- **Test report 1 fixes:** removing the code a grade came from takes the grade and its words away, and the codes left decide again (`afterCodeRemoved`); a disclosure edited later offers its existing codes' examples too (looked up through the code search), but only adding a code makes the choice required.
- **The editor:** adding a code to a disclosure with no grade fills in the only example's grade, with its words copied as `asa.reason`; with several, nothing is filled in and **Save is refused until the author picks one or "No ASA grade"** ("no silent grade"). A grade the disclosure already has is kept. A grade picked by hand takes the guide's words only when exactly one example has that grade. "From the code library" (options from codes) fills in single-example codes only.
- **The suggested ASA for the whole HQ** (`hqSuggestedAsa` in `respondent.ts`, on `hqSets`, so hidden sets and questions don't count and scores use earlier sets): the highest grade, and each disclosure at that grade as a reason ("Heart failure unspecified (I50.9) – Moderate reduction of ejection fraction"; codes, else the note, else question: answer). Shown on the POA Summary's ASA section (both tabs; the nurse's and anaesthetist's grades stay on the validated tab only; each reason links to Validate, as S27's answers do) and as one line at the top of the episode page's Health questionnaire card once the patient has sent. Not on the Validate page itself.
- **E (emergency) comes from any disclosure counted**, not only the top grade's (one below it is listed "(emergency)"). *Builder's default; before S39 an E below the top grade was dropped.* Written "IIIE", as test cases write it.
- **The suggested ASA in conditions (S39 answers 2):** only a **clinician** Question Set's own condition may test `{suggestedAsa}` (1–6, **0 for none**, so "is at most II" includes none), from the sets shown before it; offered as "Suggested ASA is at least / at most / is I–VI". A patient set's is a publish problem ("only a clinician's Question Set can test the suggested ASA").
- **Not done:** the research's "BMI bands with ASA in the starter library" (the library has no BMI Calculation; not in Rahul's answer).

### 26 Oct 2026: S38, scores across Question Sets (builder, automatic run; tested 26 Oct, test report 3 all passed; verification 1 needed fixes (F1–F3), done; test report 4 all passed; verification 2 needed F4, done; test report 5 all passed; verified 26 Oct, verification 3)

- **A score may use questions from earlier Question Sets (by key), never later ones**, and gets "Add N points when…" lines from menus (Patient: age, sex; Measurements: BMI; Other scores: a band; answers in this or an earlier set). The form writes `iif(allAnswered(…), score(…) + iif(<rule>, N, 0), '')`; nobody types it. **Only Calculations** may use earlier sets; a question's own condition still may not. ([build notes](sessions/S38-scores-across-sets/build-notes.md))
- **Incomplete:** a score with any input unanswered has no value and no band. **A question or set hidden by a condition counts as unanswered** (the builder's safest reading; open for Rahul in pending.md: should a hidden-on-purpose question add 0?). Older `score('q_a', 'q_b')` formulas keep totalling what's answered.
- **One helper, `earlierContexts`** (`packages/clinical/src/respondent.ts`), gives each shown set the earlier shown sets' answers (shown questions only, plus Calculations' values) in the patient's form, Validate, the POA Summary; S41's evaluate service should call it. The Preview and test cases use `givenEarlier` (answers typed in, sets the sample patient wouldn't see left out).
- **The age the HQ's rules use is the patient's on the day they sent their answers** (`hqPatient`), so a score never changes later.
- **STOP-Bang (updated version) is ready-made and locked** (`ready.ts`): fixed keys `stopbang_*`, so once per HQ; BMI from a BMI question or Calculation in this or an earlier set, age and sex from the record ("unknown" sex → Incomplete). Only the Group's condition and disclosures may change; Publish refuses anything else. Its published scoring is checked by `ready.test.ts` (Vitest), not by HQ test cases. A clinician checks its wording against the licensed form with the UHN licence (C10).
- **A Question Set's condition sees an earlier set's Calculations as worked out now, not as saved** (`hqSets`, verification 2): a cross-set score's saved value goes stale when the patient changes an earlier set. Older HQs (no cross-set score) still use the saved answers.
- **Gotcha: SurveyJS skips re-running a Calculation whose `{…}` variables didn't change**, and can't see `score('q_a')`'s dependency, so `settings.expressionQuestionTrackDependencies = false` (Calculations always re-run). Also, SurveyJS's `clear()` drops survey variables: the Preview's Clear answers rebuilds the survey instead.

### 26 Oct 2026: C6's questions answered (Rahul, asked by the conductor; research in [research/c6-scores-asa.md](research/c6-scores-asa.md))

- **Extra score points come from menu lines, never typed formulas** ("Add 1 point when Patient › Age is over 50"); a score with a missing input is **Incomplete, never low risk** (S38).
- **STOP-Bang ships now (S38) as a locked, by-the-book score**; other ready-made scores stay in C7. *Supersedes Rahul's first answer the same day ("later, in C7").* **Before go-live (C10):** a commercial licence for STOP-Bang from University Health Network.
- **Suggested ASA comes from a file built from the ASA's own published examples;** where the grade depends on severity, the author picks which. The anaesthetist gives the final grade (S39). **The suggested ASA can be used in conditions on clinician sets** (S39).
- **Rules (S40):** new versions start with the default rules; rules run once, when the patient sends; **rules are tested with whole-HQ test cases**; **whether a patient with no ASA grade can be auto-triaged is a per-HQ setting, on by default.**
- **Push only after S45** (the evaluate Lambda on QA), so QA never runs half-working (S41).
- **Auto-triage is a per-HQ setting; by default an auto-triaged episode goes straight to Ready and the patient's messages go out at once,** with fixed safety checks (server check ran, no Incomplete score, no amber/red flags, rules pass their tests); it still shows on the Auto-triaged list until a clinician clicks Checked; wording avoids "fit for surgery" (S42). **Before go-live (C10):** the trust's clinical safety officer signs off the default.
- **A rule's flag is cleared by a clinician with one click and a reason** (S43).
- Details in each session's `answers.md`.

### 26 Oct 2026: plan C6 split into sessions S38–S45 (Claude, for Rahul to answer)

- **Eight sessions, in this order:** S38 scores across Question Sets; S39 the suggested ASA with its reasons; S40 the ASA rules on the HQ; S41 the `evaluate` service, run locally; S42 auto-triage and the Auto-triaged worklist; S43 rule-made tasks, flags and the anaesthetist's ASA requirement; S44 the server checks on send and Complete review; **S45 the Lambda on AWS (AWS phase, with Rahul)**. **Why:** the browser-side parts first (scores → ASA → rules), so the service only wraps code that's already tested; then acting on its result one action at a time. ([sessions/README.md](sessions/README.md))
- **The `evaluate` service runs on the Mac first** (local first, 12 Oct): one pure TypeScript function in `packages/clinical`, served by `npm run evaluate` (started by `make dev`), behind Go's `Evaluator` interface with a recording fake in the integration tests and a shared fixture file both sides test against. S45 swaps in the Lambda by config. As the plan says.
- **J11 is built up:** its authoring half in S40, its patient half in S42; J11b in S43.
- **Each brief's "Ask Rahul first" items are open** (12 questions; S44 and S45 have none). S41's question 1 is about pushing while the service exists only on the Mac.
- Proposed differences from the plan are in the plan's Status section ([c6-scores-asa-triage.md](plans/c6-scores-asa-triage.md)).

### 26 Oct 2026: S37, no conditions on summary boxes (builder, automatic run; tested 26 Oct, test report 1 all passed, 17 of 17; verified 26 Oct, [verification 1](sessions/S37-summary-no-conditions/verify.md))

- **Publish refuses a Clinical Summary with a shown, required or read-only condition** (`summaryProblems` in `packages/clinical/src/summary.ts`): "<Question Set> · The clinical summary “<title>” has a condition: remove it (a summary is always shown)". An empty or spaces-only condition counts as none. **Go's publish doesn't check it** (it checks only question keys; summaries, logic and test cases are the browser's, plan 2.1), so there's no integration test, and the API alone can still publish one. ([build notes](sessions/S37-summary-no-conditions/build-notes.md))
- **The editor offers Logic on a summary only while it already has a condition** (`logicOffered`), so a condition made outside the editor can be removed (Display: Always, or the Code tab, which now also lists Required if / Enable if on such an element). **Why:** the brief asked for no Logic tab and for removal in the Code tab, which sits inside Logic. A summary with a condition shows an orange warning in its Settings (not to read-only viewers).
- **Publish problems stay plain text** ("Question Set · message"); none links to its item yet, so the new one doesn't either.
- **Published versions are never rewritten:** a published summary with a condition still keeps it in the clinician view.

### 26 Oct 2026: questions from the C5 run answered (Rahul, asked by the conductor after S36)

- **A Clinical Summary box can't have a condition.** The editor offers no Logic on it, and Publish refuses one that has a condition. **Why:** a hidden box would hide its notes. *Built in S37 (entry above).*
- **YouTube Shorts links stay refused** (S34's link list unchanged).
- **A booked patient's Information list is fixed at booking, but each item shows its latest version, and a retired item disappears** (as S36 built it). This is how S36 answer 2 is read.
- **"About 1 minute" stays on a Question Set with nothing to answer** (S36's "at least 1 minute" rule).
- Details in pending.md ("From S32's…", "From S34's…", "From S36's…" sections).

### 26 Oct 2026: S36, the patient's Information and the estimated time (builder, automatic run; tested 26 Oct, test report 1 all passed, 28 of 28)

- **A procedure's Information list is copied onto each new episode** (Rahul, S36 answers 2; `episode_info_items`, migration 00030), as a list of content library items, not frozen copies: an edit to a library item reaches booked patients, and **a retired item disappears from every patient's Information** (and shows again if brought back). Changing the procedure's list later changes only new episodes. ([build notes](sessions/S36-patient-information-time/build-notes.md))
- **Changing an episode's procedure swaps the items copied from the old procedure for the new one's;** items a clinician added stay. Anyone at the hospital may add the library's active items to one episode, or remove any; each change is audited and in the General notes. Adding or removing doesn't use the episode's revision (a repeat add is a 409).
- **The patient opens Information on the episode's card on their home** (S36 answers 1): videos (S34's player address), leaflets (https links), and "Questions? Contact <hospital>" with its phone and email for patients (its settings). Not on a cancelled or closed card. Everything is plain text, never HTML. **Another trust's items are never sent:** every read joins only Preopsis's and the episode's own trust's items.
- **The estimated time** is `ceil((questions the patient may see × SECONDS_PER_QUESTION + video seconds) / 60)`, at least 1 (S36 answers 3). **`SECONDS_PER_QUESTION` is Go config (default 15, 1–600, kept under CONFIG_STRICT: not per-country), sent by `GET /api/config`;** without the config the web app shows no estimate rather than a guess. What counts follows Go's patient strip (no clinician-only content, no summaries); Information, the profile, calculations and hidden questions don't count; **a question behind a condition counts** (the patient might see it). Shown on the patient's set tiles and the editor's Question Set header.
- **The patient's set tiles wrap on a phone, and their badge and button never shrink** (the cut-short "COMPL…"/"Revie" found after S34 and S35); `WholeBadge` is now shared (`apps/web/src/lib/WholeBadge.tsx`).

### 25 Oct 2026: S35, the Information element (builder, automatic run; test report 1: 23 of 24, F1 (heading sizes) fixed; tested 25 Oct, test report 2 all passed; verification 1 needed fixes (answers in placeholders, list numbers, survey-level HTML, translations' lines, entities), done; tested again 25 Oct, test report 3 all passed; verified 26 Oct, verification 2)

- **Statement becomes Information, still SurveyJS's `html` type** (so keys, pre-fill and the incumbent import need no change). **The author's text is stored as typed in `markdown`** (translatable), not as HTML; old statements keep `html`, show as before, open in the editor as their plain text, and **move to `markdown` when saved** (their translations become their plain text). ([build notes](sessions/S35-information-element/build-notes.md))
- **The marks:** `#`/`##`/`###` headings (shown as h2–h4), `**bold**`, `*italic*`, `- ` or `* ` lists, `1. ` lists, `[words](link)`, `![what it shows](picture)`. **One paragraph per line** (as statements were), and **a blank line is a gap** (an empty paragraph, as statements had; changed after test report 1, so an edited old statement looks the same). Everything else is escaped, so typed HTML shows as text. **Links: https, mailto and tel only** (opening in a new tab, `rel="noopener noreferrer"`); **pictures: https only** (sent with no referrer). Any other link shows as the text typed, and the editor says so.
- **Every `html` element in every survey is drawn through `sanitizeHtml`** (`packages/clinical/src/information.ts`; the web app's `InformationQuestion.tsx` replaces SurveyJS's own drawing): old statements, imported ones, the Profile block and the Clinical Summary lists too. It rebuilds the HTML from scratch with a short list of tags, `class` of plain words, and the link and picture rules; no library. **Why:** the HQ's JSON can be written by anyone with the API, and SurveyJS puts `html` on the page as it is; answers put into a statement (`{q1}`) were not escaped either.
- **A `{placeholder}`'s value is always plain text** (verification 1, F1): filled in after the text is turned into HTML and cleaned, escaped, on one line; never inside a link's address. So a patient's answer shown back can't become a link or picture in front of a clinician. **Numbered lists keep the author's numbers** (`<ol start>`). **Survey-level HTML** (`completedHtml` and the like, never written by the editor) **is dropped** wherever a survey is built.
- **Headings have fixed sizes** (`#` 20px, `##` 18px, `###` 16px) in the editor and every survey; SurveyJS's own `.sd-html` sizes (48px on a phone) are overridden (test report 1, F1).
- **No Go change** beyond wording ("Information block" in the library's refusal and the keys' kind names): Go stores and never renders it.

### 25 Oct 2026: S34, the Video element (builder, automatic run; tested 25 Oct, test report 1 all passed, 24 of 24; verified 25 Oct, verification 1)

- **A video is the SurveyJS type `video`** (`videoUrl`, `videoLength` in seconds, `watchTick`, translatable `tickText`, `isRequired`), drawn by the web app (`features/video/VideoQuestion.tsx`). **Its tick is its answer (`true`)**; it's required only with the tick, and **read-only and never required for clinicians**. ([build notes](sessions/S34-video-element/build-notes.md))
- **The player's address is built only from a recognised video ID:** `youtube-nocookie.com/embed/<id>`, or `player.vimeo.com/video/<id>?dnt=1` (with a private link's `&h=<hash>`). The TypeScript check runs Go's `video_links.json`, so the two stay in step.
- **The iframe sends `referrerPolicy="strict-origin-when-cross-origin"`.** **Why:** YouTube's player needs the embedding site's referrer (YouTube's "Required minimum functionality", which recommends this policy), and QA's pages say `no-referrer`. No infra change: QA's CSP sets only `frame-ancestors`.
- **A library video is copied in** (link, title, length; S34 answers 1), and **the tick is never pre-filled** (`video` in Go's `keys.notAnswered`; S34 answers 2).
- **A video needs a YouTube or Vimeo link and a length to publish** (the length as for library videos, S33, for S36's estimated time).
- **Go refuses a send (409) while a required tick that every patient sees isn't ticked** (`chapter.RequiredTicks`: no condition on the video, its groups, page or set). **Why:** Go never evaluates conditions; a tick behind one is the browser's check, like every other required question.
- **Choose from library is for whole-trust super clinicians and admins** (as the question library); anyone who can edit can paste a link. No video inside a repeating group; no Clinical switch on a video.

### 25 Oct 2026: S33, the content library (builder, automatic run; tested 25 Oct, test report 3 all passed; verification 1 needed fixes; tested again 25 Oct, test report 4 all passed; verified 25 Oct, verification 2)

- **`content_items` (migration 00029):** Preopsis's items (`org_id` NULL, seen by every trust when active) and each trust's own; kind video or leaflet; never deleted, only retired, and a retired item can be brought back. **Why:** a questionnaire keeps its own copy of a library video (S34 answers), so retiring only stops it being offered. ([build notes](sessions/S33-content-library/build-notes.md))
- **A video must be a YouTube or Vimeo link** (watch, `youtu.be`, embed, `youtube-nocookie.com` embed; `vimeo.com/<id>`, the private `vimeo.com/<id>/<hash>`, `player.vimeo.com/video/<id>`), https only, checked in Go (`internal/content`). **The cases are a file** (`internal/content/testdata/video_links.json`); S34's TypeScript check must run the same file, which keeps the two in step.
- **A video's length is required** (1 second to 4 hours, typed as m:ss), so S36's estimated time always has it. **A leaflet is any https link**, not only one ending `.pdf`.
- **A link is stored with its scheme and host in lower case** (`content.Link`; verification 1: a phone keyboard's `Https://` passed the check but broke the table's case-sensitive CHECK, a 500). **A new item is always active** (a POST with another status is refused). The question library now uses the same tag rule (`content.Tags`).
- **Who:** platform admins manage Preopsis's (`/api/admin/content`); a trust's whole-trust admins change its own, and its whole-trust super clinicians read the page (read-only) and search it (`/api/o/{oid}/content/search`, for S34's picker). Not audited: no patient data.
- **PX-13's checklist is 11 topics in Go** (`content.Checklist`), offered as "+ topic" buttons under Tags (no dropdown: it covered the form's buttons); a topic is covered once an active item visible on that page has it as a tag, in any case.
- **A retired starter question** (`library_questions.retired`) isn't offered by Insert from library or "Same as…"'s candidates, but still counts for `linkedTo`, the library's key check and cross-trust pre-fill, so questions already inserted keep working. **It stays retired through `make seed`** (a platform admin's decision, not test data); the example videos are put back on each seed.
- **The seed's three example videos** ("Example: …") all point to the Blender Foundation's "Big Buck Bunny" on YouTube (`aqz-KE-bpKQ`). Real ones replace them before go-live.
- **Gotcha: Mantine's Badge hides overflow**, so a narrow table column squeezes it to "MEASUREME…" at phone width. The library pages use a `WholeBadge` (overflow visible, no shrinking) inside `Table.ScrollContainer` (S33 test reports 1–2).

### 25 Oct 2026: S32, the Clinical Summary element (builder, automatic run; tested 25 Oct, test report 1 all passed, 28 of 28; verified 25 Oct)

- **A summary is one small element, `{ type: "clinicalsummary", name: "cs_<id>", title?, clinicianOnly: true }`,** which the clinician view expands into the old panel (notes `cs_notes_<id>`, comments `cs_comments_<id>`). **Why:** storing the whole panel would add two extra "questions" to every walk (keys, pre-fill, the editor's cards); the small element keeps the old comments key and view. ([build notes](sessions/S32-summary-element/build-notes.md))
- **The old page switch is read, everywhere, as a page summary at the end of the page named `cs_<page>`,** so saved comments keep their key. The editor converts a draft in memory when it opens it, and saves it with the next edit; published versions are never rewritten.
- **An untitled summary is called "<Group, Section or page name> summary" and follows renames;** a typed title is kept.
- **The POA Summary shows, per page, the page's own block first** ("<page> Summary", the notes no summary covers), **then one block per summary in page order.** A summary with only a comment shows; an empty one doesn't.
- **A summary inside a patient Group stays in the Group's (left) column** of the clinician view; a page-level one goes to the clinician column as before.
- **Patients never get a summary, by its type as well as its flag** (Go's `chapter.ForPatient` and TypeScript's `stripClinicianOnly`).
- **SGN-04** now blocks "two clinical summaries cover the same Group, Section or page"; QT-09 changed to match ([requirements.md](requirements.md)).

### 25 Oct 2026: C5's questions answered (Rahul, asked by the conductor in chat)

- **No capture blocks for now (S31 dropped; CAP-01/02 deferred).** **Why:** a Question Set with the "Clinician" audience is already clinician-only and on the POA Summary. Add a nurse-only part inside a patient set only if a hospital asks.
- **Several Clinical Summaries per page; each note shows once, under the nearest summary** (S32).
- **Content library (S33):** a few made-up example videos; a leaflet is a PDF link until C8; free tags plus the checklist topics as ready-made tags; a simple superadmin screen to see and retire the platform's starter questions.
- **Video (S34):** a questionnaire keeps its own copy of a library video; "I have watched this" is never pre-filled.
- **Information (S35):** Markdown-style marks with a live preview (no Tiptap); Statement becomes Information; pictures by https link until C8.
- **Patient Information (S36):** on the episode's card on the home page; **the procedure's list is copied onto the episode when it's made** (a booked patient keeps their list; Rahul chose this over the recommendation); the estimated time is 15 seconds per shown question plus video lengths, **with the seconds per question in config** (`internal/config`, default 15), not hardcoded.
- Details in each session's `answers.md`.

### 25 Oct 2026: plan C5 split into sessions S31–S36 (Claude; answered by Rahul the same day, entry above)

- **Six sessions, in this order** (*S31 dropped 25 Oct, entry above*): S31 capture blocks; S32 the Clinical Summary element; S33 the content library; S34 the Video element; S35 the Information element; S36 the patient's Information per episode and the estimated time. **Why:** the small editor-only parts first; the library before the video picker that searches it; the estimated time last, because it counts video lengths. ([sessions/README.md](sessions/README.md))
- **J10 is built up:** started in S31 (*S32 now, as S31 is dropped*), completed in S34 as the plan describes, extended in S35 and S36.
- **INF-04 is in C5 (S36):** the plan lists INF-01…05, and S19 already added `procedures.info_content` for it.
- **The superadmin list of the platform's starter questions** (promised to C5 in S24's answers) is in S33.
- ~~**Each brief's "Ask Rahul first" items are open** (14 questions).~~ *All answered 25 Oct (entry above).* The plan's Tiptap-or-Markdown choice is S35's question 1.

### 25 Oct 2026: S29's open item answered (Rahul, in chat, after S29 was verified)

- **"Same as…" keeps warning on any question that already has a key, this questionnaire's own earlier versions included** (as S29 built it; no change). **Why:** the warning shows only inside the Same as… window, when an author deliberately relinks a question that already has a key, which should be rare; and it's true, because Use this breaks the link to the earlier version that pre-fill relies on. ([pending.md](pending.md), "From S29's verification 1")

### 25 Oct 2026: S29, the follow-ups after S28 (builder, automatic run; test report 1 blocked by Chrome before any case ran; tested 25 Oct, test report 2 all passed, 17 of 17)

- **Each opening-card button has its own audit action:** `behalf.prefill_<choice>` and `link.prefill_<choice>` (`check_each`, `still_correct`, `start_fresh`), set in `prefillChoice` once the choice is valid. The row names the button pressed, even a second press in another tab that records nothing. A request refused before the choice is read keeps the old `behalf.prefill` / `link.prefill`, whose labels stay for rows written before S29 (append-only). ([build notes](sessions/S29-s28-followups/build-notes.md))
- **No action ("What") filter on the Audit page:** the brief's "What filter" was read as the What column, since the page filters only by Who, days and Patient. *Builder's reading; Rahul to say if an action filter is wanted.*
- **Archived from Cancelled, the patient's form says cancelled** (`code: "cancelled"`), sent or not, with no View, matching the home. Archived from any other status keeps "closed", and a sent one its read-only View (S27). Staff keep the archived 409.
- **"Same as…" counts a key as linked when the library or any published or retired version of the trust's questionnaires has it, this questionnaire's own included** (`keys.LinkedTo`; the search's `linkedTo`). The warning is a line in the window, not an extra confirmation.
- **Patient reported BMI decides "shown" with the clinician's view of each set** and the answers in use (`reportedBmi` now takes the patient's age and sex).
- **Network errors:** `api.ts` gives `NETWORK_ERROR` for a failed `fetch` and for a 5xx with no JSON body (the dev proxy answers an empty 502 when the Go API is down); an API's own JSON message always wins.

### 25 Oct 2026: the open items after S28 answered (Rahul, asked by the conductor after S28 was verified)

All to be built in a new small session **S29**, before plan C5 ([brief](sessions/S29-s28-followups/brief.md)), except items 1 and 7.

1. ~~**A later join can bring one more pre-fill.** If a join since the form's last pre-fill brings a trust that wasn't read yet, the next open reads that trust once, for sets nobody has changed yet (one `prefill.read` per newly joined trust). **Why:** with strict "once per form" (S28 answers 3), staff opening the form before the record joins left the patient's own later open with nothing from other trusts. This refines S28's answer 3; it doesn't reverse it. ([pending.md](pending.md), "From S28's verification 1")~~ *Reversed 25 Oct by Rahul (asked while writing S29's brief): "a pretty edge case", so nothing is built and S28's "once per form" stands. Staff opening the form before the record joins still leaves the form without other trusts' answers. ([S29 answers](sessions/S29-s28-followups/answers.md))*
2. **The POA Summary's "Patient reported BMI" uses only answers that are shown.** A hidden height, weight or BMI never feeds it. **Why:** a hidden answer must not feed a clinical number, as with disclosures and outputs.
3. **The opening card's three buttons each get their own audit action** (Check each answer, Everything is still correct, Start fresh), for both `behalf.prefill` and `link.prefill`. **Why:** the log alone should show that answers were cleared, and who cleared them.
4. **Network errors get one plain message on every page** (`apps/web/src/lib/api.ts`, e.g. "We couldn't reach the server. Check your connection and try again."), and the error banner is hidden while the "answers were cleared" card shows. **Why:** "Failed to fetch" is the browser's raw text.
5. **Archived episodes hide the open-task count** (list rows with Show archived, and the Tasks title); the tasks stay visible as a record. **Why:** the tasks can't be changed once archived, so the count reads as work outstanding.
6. **An episode archived from Cancelled shows the cancelled message on an old link's form too**, not "This questionnaire is closed", so the patient sees one reason wherever they arrive.
7. **On catch-up, a reminder and Not responding may still come on the same run: kept as designed** (only the latest reminder, once). **Why:** it still nudges the patient, and it's rare (it needs a suspension or missed runs). No change.
8. **"Same as…" warns before replacing a question's existing link** (a key from the library or a published HQ): the window says, for example, "This question is already linked to '…'. Using this replaces that link." before Use this. **Why:** otherwise pre-fill quietly changes what the question matches.

### 25 Oct 2026: S28, the follow-ups after S27 (builder, automatic run; tested 25 Oct, test report 1 all passed, 18 of 18; verified 25 Oct, [verification 1](sessions/S28-s27-followups/verify.md))

- **Pre-fill runs once per form** (`episode_forms.prefilled_at`, **migration 00028**): the first open locks the form row, fills, and marks it; later opens (and a second open at the same moment, which waits) never read earlier HQs again. Forms that already had patient answers were marked by the migration. ([build notes](sessions/S28-s27-followups/build-notes.md))
- **The staff-side four-field join** (`joinOnBehalf`): on Fill in for the patient, only while the record has no account and the form is neither sent nor pre-filled yet; `FindAccountForRecord`, then `JoinAccount` of this record only; an `account.join` row by the staff member in the record's trust's log (no hospital, as the patient's own join).
- **Another trust's audit row stores no user id at all:** a staff request's row under another trust holds `audit_log.actor_org_id` (the staff member's trust) instead of `user_id`. Its log, CSV and Who filter (`?user=trust:<id>`) say "Staff at <trust>", with no email. Rows from before S28 stay as written (append-only).
- **Patient reported BMI** reads a BMI question or the platform library's `height`/`weight` questions (the demo HQs use those), from the clinician's answers once the set is validated, else the patient's; the same on both POA Summary tabs.
- **The POA Summary keeps a set started fresh** even with nothing else to show, for its line (`startedFreshText`, shared with Validate).

### 25 Oct 2026: S28's questions answered (Rahul, in chat)

- **The staff-side four-field join happens when staff open Fill in for the patient**, just before the form is pre-filled, so only when staff actually fill in.
- **It joins only that record, and only to an account that already exists:** no new account, no sweep of the person's other records, and no contacts copied either way, so Trust A staff never see a mobile or email only Trust B holds. One `account.join` row in Trust A's log names the staff member.
- **The whole pre-fill runs once per form**, on its first open, from this trust and other trusts alike; the form records it, and later opens never read earlier HQs again. *Narrows S25's "while a set has no answers" re-reads.* ([answers.md](sessions/S28-s27-followups/answers.md))

### 24 Oct 2026: S27's open items answered (Rahul, asked by the conductor after S27 was verified)

All to be built in a new small session **S28**, before plan C5 ([brief](sessions/S28-s27-followups/brief.md)).

- **On the patient's behalf, a record joins an account on the four fields.** When staff fill in on the patient's behalf, a record whose **date of birth, mobile or email, first name and surname** all match an account joins it (S15's join rule), with an `account.join` audit row naming the staff member; other trusts' answers then fill in. **Why (Rahul):** patients are filled in for because of low literacy, so they won't open a link; a mistype finds no account (fails safe); staff are trusted and audited, as with guessing a date of birth (24 Oct). **Risk accepted:** someone who knows a person's details could read their other trusts' history; on the IG/DPO review list (C10). *Supersedes S27's "On the patient's behalf, other trusts' answers need this trust's record joined to the account" below.*
- **Another trust's audit log names only the trust, not the staff member.** A cross-trust `prefill.read` caused by Trust A staff shows in Trust B's log as staff at Trust A, with no name or email; Trust A's own log still names the person. Changes S27's on-behalf actor.
- **Other trusts are read only on a form's first open** (one `prefill.read` per form per trust), not on every open (S27 verification 1 note). A Trust B HQ sent after that first open doesn't fill the form.
- **The POA Summary says when a Question Set was started fresh**, with Validate's wording.
- **An archived episode's read-only View drops "A member of the team will review them."**
- **A cancelled questionnaire the patient had already sent** shows on their home as "The hospital has cancelled this. Please contact them if you have questions." (not "…nothing to fill in").
- **NOT RESPONDING is hidden once an episode is cancelled**, as well as once archived.
- **The POA Summary's "Patient reported BMI" falls back to the patient's own answers** until About you is validated.
- **S28 also takes S27's small fixes:** a `scroll-margin-top` so the sticky staff top bar doesn't hide a jumped-to question; `choose` reporting a failed reload after Start fresh; a clean-up for `restoreSpot` (`jump.ts`). ([pending.md](pending.md))

### 24 Oct 2026: S27, the follow-ups after plan C4 (builder, automatic run; test report 1: 19 of 21, F2 fixed and F1's plan step corrected; tested 24 Oct, test report 2 all passed; verification 1 needed fixes (a stale card after Start fresh, the card's wording); tested again 24 Oct, test report 3 all passed; verification 2 needed one fix (an e2e journey that assumed Cara never appears in Trust B's log); tested again 24 Oct, test report 4 all passed; **verified 24 Oct, verification 3**, a round Rahul added)

- **Another trust's answers are copied at the first open, for the patient and for staff on their behalf** (answers 3), from every active trust where the person's account has a sent HQ (`ListPrefillTrusts`), each read by its own `org_id` and audited under it (`prefill.read`, now without "(they agreed)"; on behalf its actor is the staff member). **Migration 00027** drops `patient_prefill_consents` and every stored `crossTrustPrefill`; the setting, the consent screen and `POST …/prefill-consent` are gone. Answers already copied stay. ([build notes](sessions/S27-c4-followups/build-notes.md))
- **Start fresh** (answers 1–2) is the card's third button **only when the set holds another trust's answer**: Go empties the set's patient row (`prefill_choice` `start_fresh`, the revision moves on so a stale tab gets the 409), keeps the `prefill` map as the record, and refuses it once the set changed (revision past 1) or another button was pressed. *Builder's defaults:* it asks first, inline ("This can't be undone"); after it nothing in the set counts as pre-filled (`prefilledAnswers`), and the clinician sees one line saying the patient started fresh.
- **A sent, then archived questionnaire stays Sent with its View** (the same thank-you page as a sent one); only the patient's GET is allowed, every write is still refused. Archived unsent stays "Closed by the hospital". **NOT RESPONDING is hidden once archived** (`notResponding`, `status.ts`).
- **After Start fresh, a card still open elsewhere can't go on:** its other buttons get a 409 ("…cleared with “Start fresh” somewhere else… Please reload the page."), so an emptied set is never sent as checked (verification 1, finding 1). **Start fresh is offered from the answers the card shows**, and a card whose answers all came from one other hospital names it without "including" (findings 2–3).
- **The Cancelled defaults:** "…has cancelled your pre-operative assessment. Please contact the hospital if you have any questions."; the email's fixed subject too: "<hospital>: your pre-operative assessment was cancelled" (test report 1, F2).
- ~~**On the patient's behalf, other trusts' answers need this trust's record joined to the account** (the patient's date of birth on one of its links, S15): Go never matches records across trusts by typed details alone (test report 1, F1: the plan step was corrected, not the code; for Rahul in pending.md).~~ *Superseded 24 Oct by the four-field join on the patient's behalf (above, S28).*
- **The publish refusal names text formats in words** (`keys.textFormatNames`: phone number, NHS number, UK postcode); a test keeps the patterns equal to `fields.ts`'s TEXT_FORMATS.
- **Clickable POA Summary answers** (answers 5): disclosures, capture titles, pre-filled lines and the clinician's changes link to `…/sets/:cid?q=<question>`; Validate opens the question's page, centres it and marks it `data-jumped` for 3 s, with **← POA Summary** (`navigate(-1)`). The tab is in the POA Summary's URL (`?tab=patient`). **Gotcha:** React Router's `ScrollRestoration` runs before the summary's data loads, so Back landed at the top; the link clicked and its place on the screen go in session storage and are put back once drawn (`jump.ts`). A highlight on a SurveyJS question must be a data attribute: React rewrites its `className`.
- **Gotcha: run the whole e2e suite on the shared dev database, not only a fresh one** (verification 2). `test_audit.py`'s "another trust sees nothing" assumed Cara never appears in Trust B's log, which S27's on-behalf `prefill.read` rows rightly break. It passed on the builder's fresh `sj_s27` and failed on the conductor's `sj`. It now checks only its own episode and record. The pipeline's e2e runs on QA's persistent database too.

### 24 Oct 2026: after plan C4 — pre-fill across trusts without asking, and small follow-ups (Rahul, in chat with the conductor)

- **Answers from another trust are always copied, without asking anyone first.** The trusts' `crossTrustPrefill` setting is removed (from the gate and from the trust's settings), and the patient isn't asked "Use the answers you gave …?". Instead, a pre-filled section from another trust shows an **informative message** ("We've copied answers from your questionnaire at Hospital B1…") with a way to **start fresh** (clear the copied answers). Matching is unchanged: a platform library key with choices mapped by option text, else exact wording with every safeguard. **Why:** it's the patient's own data, and to the patient it's one episode whichever trust holds it; asking trusts to opt in is a poor sales story. *Supersedes the gate in 22 Oct (S26 answers Q2–Q3) and 23 Oct (S26) below.* To be built in a small session before C5 (not yet written); it decides what happens to S26's `patient_prefill_consents` table and route. **Open (C10):** confirm with an information-governance lead / DPO before go-live, since each trust is a separate data controller under UK GDPR.
- **Settled with it:** a Yes covering every HQ of a trust, and copied answers becoming the receiving trust's own once sent, are both fine ("it doesn't matter to the patient"). ([pending.md](pending.md))
- **An archived episode keeps a read-only View of the patient's sent questionnaire**, and **hides the NOT RESPONDING badge**. (pending.md, S22)
- **The default "Cancelled" message gets neutral wording** (it's sent from any status). (pending.md, S21)
- **The editor's "NHS number" and "UK postcode" text formats stay hardcoded for now: a recorded exception to A-20** (`packages/clinical/src/fields.ts` TEXT_FORMATS). Move them to the per-country config when a second country comes.
- **The publish lock's refusal names a text format in words** ("phone number", …), not its raw pattern.
- **Two accounts for one person:** no merge tool yet; revisit with C10. **Guessing a date of birth:** left as is (staff are trusted, and every try is audited).
- **POA Summary, new requirements:** (a) **a print-designed PDF** made for paper, not a print of the web page (today's Print shows tabs and web elements) — in plan C9; (b) **the patient's and the validated answers, and the disclosure links, are clickable** and open the clinician at that question in the HQ — in the small session before C5.
- **Testers test downloads and printing themselves** (Rahul): a downloaded file lands in `~/Downloads` and is read and checked; a print layout is rendered to PDF and inspected. Neither is a hand check any more. Suspending and re-activating a trust locally is allowed in a test. (`.claude/skills/manual-test/SKILL.md`)

### 23 Oct 2026: the tender market research, and the backlog lives in Jira (Rahul)

- **The tender market research is in [docs/market/tender-research.md](market/tender-research.md)** (with [the appendix](market/tender-research-appendix.md)): 310 UK, Irish and European tenders, 625 features buyers ask for ranked by demand, 178 competitors, pricing, the first-sale gate (§10.6) and why stand-alone pre-op tenders are mostly a UK thing (§11). Live web only; every claim links its source.
- **The product backlog lives in Jira project PB "Preopsis Backlog"** (`preopsis.atlassian.net`, Jira Free: no issue cap). 18 epics (the 13 suite modules plus the compliance gate, company and bids, delivery, core product, hosting), 270 feature stories (the 625 features grouped, every id kept as a label), 539 sub-tasks split by who does the work (components Build, Integrate, Clinical, Assurance, Commercial, Service, Partner). Priority comes from demand (P1 High, P2 Medium, P3 Low, gate Highest). **Rahul records decisions in each story's Decision field**; Proposal is Claude's suggestion. **Why:** Rahul finds markdown in VS Code hard to read; Linear Free caps at 250 issues; Jira Free has no cap. **No sync back to the repo** (Rahul, 23 Oct): Jira is the record for backlog decisions. When a session builds a feature, mark its PB story Done. Loader and id→key map: the session's scratchpad (`jira_load.py`, `jira-map.json`); the API token is `JIRA_API_KEY` in `~/.zshrc`, user `lamba.rahul89@gmail.com`.
- **Rahul's preference:** everything a research or analysis finds goes into the shared document, never only into chat.
- **Gotcha: the GitHub repo is public.** `gh repo view` reports `rlamba89/poised` as PUBLIC, although this file and CLAUDE.md say private. Don't push `docs/market/` (competitive research) until Rahul decides the repo's visibility.

### 23 Oct 2026: S26, the clinician's pre-fill markers and answers from other trusts (builder, automatic run; test report 1: 20 of 20, two exploring notes fixed (audit label "read to pre-fill", a bad orgId's message); tested 23 Oct, test report 2 all passed; verification 1 needed fixes (cross-trust key matches, trust B's form id) and Rahul chose the library-key rule; tested again 23 Oct, test report 3 all passed; **verified 23 Oct, verification 2**; plan C4 Done)

- *Gate superseded 24 Oct (entry above): no trust setting, no question; always copied with a message.* ~~**Another trust's answers are used only with both trusts' `crossTrustPrefill` on and the patient's Yes**, asked once per account and source trust before the first Question Set ("Use the answers you gave Hospital B1 in October 2026?"; `patient_prefill_consents`, migration 00026; `POST /api/p/episodes/{eid}/prefill-consent`, audited). Never on the patient's behalf. A suspended trust's answers aren't offered. ([answers.md](sessions/S26-prefill-clinician-cross-trust/answers.md), [build notes](sessions/S26-prefill-clinician-cross-trust/build-notes.md))~~
- **They're read one trust per query** (`ListPrefillSources` with that trust's `org_id`), only after both checks. Deciding whether to ask reads no answers, only that trust's settings and its newest sent HQ's hospital and date (`ListPrefillOffers`). **Each read writes a `prefill.read` audit row under the source trust**, at the source episode's hospital, naming its episode and record. The form's own trust's row never names them. *Builder's choice:* the episode id stands for "the source form ID" (answers Q5); `audit_log` has no form column. Its label says the answers were **read** to pre-fill, not "used" (test report 1, found 4): the form's own trust may have covered every question.
- **Another trust's answers match by key only for a platform library key** (`library_questions` with no trust, the same in every trust, children of a library group included), **otherwise by exact wording with every wording safeguard; either way every choice is mapped by its option's text, and a text that doesn't match means no fill** (Rahul, 23 Oct, after S26's verification 1; [answers.md](sessions/S26-prefill-clinician-cross-trust/answers.md) "After verification 1"). **Why:** S23's lock freezes keyed options within one trust only, so a trust's own `q_smokes` may mean something else at another trust. The clinician's marker says "matched by link" for a library key and "matched by same wording" otherwise. ~~Another trust's answers match by wording only, never by key~~ *(the builder's first fix, superseded the same day by this rule).* **Trust A keeps no trust B id:** another trust's pre-fill entry has no `fromForm`.
- **The form's own trust's earlier forms decide first:** another trust's are tried only for questions none of them asked (`prefill.Source.OtherTrust`). *Builder's reading of "Yes fills only what's still empty, after same-trust pre-fill"*, "if in doubt, don't fill".
- **While a consent question is open, nothing is pre-filled for the patient** (the question comes before the sets), and the next open fills from every source at once, only into sets with no answers. *Builder's default:* no merge into existing rows, so a set staff or the patient already started gets nothing from another trust.
- **The pre-fill map stores the questionnaire's name, and for another trust's answer `otherTrust` and the hospital**, so the clinician's marker never reads another trust's records.
- **The clinician's markers (PRE-04):** Validate and the POA Summary mark each pre-filled answer **shown**: "Pre-filled from Demo pre-op HQ, 3 Mar 2026 (matched by link / by same wording)", "at Hospital B1 (another trust)", "Changed by patient: pre-filled “Yes”". A line per set gives the count and the card's button ("The patient chose “Everything is still correct” on …, so these pre-filled answers weren't checked one by one", or "Cara Clinician chose … with the patient"). The rules are in `packages/clinical/src/prefill.ts`.
- **A pre-filled row starts at revision 1**, so a stale tab's "no row yet" (0) gets the 409 (S25 verify). **"Started" is one generated column**, `episode_answers.started`. **A repeating-list row that would lose all its answers refuses the whole answer** (S25 verify).

### 23 Oct 2026: S25, pre-fill and the patient's confirmation screens (builder, automatic run; test report 1: 18 of 19, T-03 and two findings fixed; tested 23 Oct, test report 2 all passed; **verified 23 Oct, verification 1**, minor leftovers in pending.md)

- **`internal/prefill` (Go) fills a new HQ form's patient Question Sets from the patient's earlier submitted HQs in the same trust**, by key, else by exact wording (S23's `keys.SameWording`), when the form is first opened, by the patient or by staff for them. It's stored as the patient's answers (revision 0) with `episode_answers.prefill` `{key: {fromForm, answeredAt, value, comment?, matchedBy}}` (migration 00025). ([build notes](sessions/S25-prefill/build-notes.md))
- **The newest earlier form that asked a question decides; if its answer is empty or doesn't fit, nothing is filled** (no older answer). The clinician's validated copy is used whole per Question Set. A choice answer must map to the new question's options (by value for a key, by option text for wording), all or nothing; rows are copied keeping only the new columns. *Builder's defaults, "if in doubt, don't fill".*
- **The opening card's button is stored beside the map** (`prefill_choice`, `_at`, `_by`; the first press kept), via `POST …/prefill/{cid}` (patient and on-behalf, audited). **A pre-filled set doesn't count as complete until its card is answered**, so Send waits for it. *Builder's default (safety).*
- **"Started" is now a patient row with revision > 0, or a pre-filled set's card answered** (after test report 1, found 1: confirming is acting on it). An untouched pre-filled HQ still gets reminders and shows To do on the home.
- **After "Everything is still correct" the page scrolls the question itself to the top and keeps it there while SurveyJS settles its phone layout** (`focusQuestion`): SurveyJS's `question.focus()` left the question's text off a phone's screen (test report 1, F1). *Gotcha for any future "jump to a question".*
- **A set with nothing to fill gets no row**, so a later open may still fill it while the patient hasn't saved anything there. *Builder's default.*
- **Seed: a "Demo follow-up HQ" for Trust A** shares the Demo pre-op HQ's questions (one by wording only), for seeing pre-fill. The local `sj` was migrated and seeded (not reset).
- **Hidden answers:** SurveyJS's default `clearInvisibleValues` (`onComplete`) is kept. A pre-filled answer its condition hides is kept until the set is finished with it hidden, and isn't counted on the card.

### 22 Oct 2026: S24, the question library and "Same as…" (builder, automatic run; test report 1 all passed, two exploring items fixed; tested 22 Oct, test report 2 all passed; verification 1 needed fixes, 23 Oct; tested again 23 Oct, test report 3 all passed; verification 2 needed one fix, 23 Oct; tested again 23 Oct, test report 4 all passed; **verified 23 Oct, verification 3**, minor leftovers in pending.md)

- **A medication question's type (prescribed, non-prescribed, recreational) is part of its frozen answer** and of the wording match (`keys.formatOf`; no type = prescribed). **Why:** S23's verification 3; pre-fill must never copy prescribed medicines into a recreational-drugs list. ([build notes](sessions/S24-question-library/build-notes.md))
- **The question library is `library_questions`** (migration 00024): org_id NULL = the platform's starter set, seeded from `cmd/seed/library.json` with the codes (every deployment, not only the demo data); each trust's own, saved and removed by whole-trust super clinicians and admins (`/api/o/{oid}/library-questions`; listing too: nobody else authors the trust's questionnaires). A library question keeps its key and option values; its conditions and `linkedFrom` are dropped on save; a question that differs from the trust's published one with that key can't be saved (409). Not audited (no patient data).
- **"yes/no + details" in the starter library is a group** of a Yes/No question and a details box shown on Yes (`anaesthetic_problems_group`, `family_anaesthetic_problems_group`), both keeping their keys. *Builder's default:* a library item is one element, and the editor already builds this pattern.
- **`keys.Compatible` and `keys.Candidates` (Go only) decide "Same as…"**: the same kind of answer; choices whatever their options (adopting copies them); other kinds need the same unit, format, medication type, scale, rows and labels already (*builder's default*: only the key is copied for them, so a difference would be refused at Publish). Repeating lists are never offered. The route is `POST /api/o/{oid}/h/{hid}/questionnaires/{qid}/question-keys/search` (the brief said `/api/o/{oid}/question-keys/search`), as S23's GET, to know the HQ for "already in this HQ".
- **Adopting a key** (`adoptKey` in `packages/clinical/src/library.ts`) copies the chosen question's options without their disclosures, keeps the question's own text, renames conditions that tested it, and records `linkedFrom` (information only).
- **The seeded Demo pre-op HQ is built from library questions** (S25 needs shared keys). The seed never changes a published demo HQ, so **the local `sj` database was reset on 22 Oct (S24)** with HJE Full HQ put back; QA keeps the old Demo HQ until it's reset (pending.md).
- **PNL-06 changed in requirements.md:** library inserts keep their IDs.
- **After S24's verification 1 (Rahul, 23 Oct): "Same as…" copies Always ask fresh** when the chosen question (library or published) has it on; the author may switch it off afterwards. **Why:** a linked copy of `pregnant` or `weight` would otherwise pre-fill an old answer ("if in doubt, don't fill"). ([answers.md](sessions/S24-question-library/answers.md))
- **The logic-problem check (and so Publish) refuses a condition that compares a choice question with an answer it doesn't have** (`unknownAnswers`, `packages/clinical/src/logic.ts`). "Same as…" maps old options to new ones with the same text first, and warns before Use this what it would lose. *Builder's fix for verification 1, finding 1, which found the earlier note "the logic-problem check shows it" untrue.* ~~Adopting leaves conditions on old option values for the logic-problem check to flag.~~ *Superseded 23 Oct by this entry.*
- **After S24's verification 2 (23 Oct): a Question Set condition that tests an answer an earlier question doesn't have is a problem** (`chapterConditionProblems`), shown in the header and refused at Publish, so a whole set can't be hidden from patients unnoticed; Same as… counts other sets' conditions in its warning and renames test cases' answers. *Builder's fix, verification 2 finding 1.*
- **A repeating list's row question never goes in the library on its own** (test report 1, found 1): the editor offers Save to library on the repeating group only, and Go refuses a key that's a published row question or already inside a library item. **Why:** the same key alone would mean a single answer, not the list's rows. *Builder's fix, in scope.*

### 22 Oct 2026: the incumbent is never named

- **The incumbent product's name is removed from the whole repo** (Rahul, 22 Oct): code, comments, docs, old session notes, tools and file names. Write "the incumbent" instead. **Reason:** Rahul asked that not one mention remain.
  - **Renamed:** `internal/<name>` → `internal/hqimport`, `cmd/import-<name>` → `cmd/import-hq`, `db/seed/<name>/` → `db/seed/codes/`, `tools/export-<name>-hq.js` → `tools/export-hq.js` (it now downloads `hq-export-<id>.json`), and the UI notes → `docs/incumbent-ui-notes.md`.
  - **Guard:** `TestIncumbentNameAppearsNowhere` (`apps/api/internal/repocheck`, in `make test`) walks every file and path in the repo, in any letter case, and fails on the name. The name is base64-encoded in the test, so the test doesn't contain it. It replaces the old org-name grep in `/update-wiki` and `/verify-session`.
  - **Git history** was rewritten with `git filter-repo` on 22 Oct, as on 2 Oct, so no commit, file or commit message has the name. Anyone with an older clone must clone again.

### 22 Oct 2026: S23, question keys in the editor (builder, automatic run; test report 1 all passed; verification 1 needed fixes; test report 3: R-05 failed on old local data, fixed; test report 4 all passed; verification 2 needed fixes (date and text formats); tested 22 Oct, test report 5 all passed; **verified 22 Oct**, verification 3)

- **`internal/keys`** (Go) reads a questionnaire's keys from its JSON: `Walk` (every element but groups, at any depth, with its kind of answer, text, options, columns, clinician-only and `alwaysFresh`), `Duplicates`, `LockProblems`, and the PRE-05 matching (`Normalize`, `SameWording`, `RepeatedTexts`, `Matches`) that S25's pre-fill can reuse. ([build notes](sessions/S23-question-keys/build-notes.md))
- *Superseded after verification 1 (the whole answer is frozen, below): the lock compared options only.* ~~**Publish refuses key problems with 422** `{error, problems: [{set, message}]}`: a key used twice in the HQ (naming both sets), or a keyed question whose options differ (added, removed or reworded) from the newest published or retired version of **each** of the trust's questionnaires holding the key. Publishing runs under the trust's advisory lock, so two publishes can't race past the check. Option order, translations and the question's own text may change. *Builder's default for "which published version" and the order.*~~
- **The editor's route is `GET /api/o/{oid}/h/{hid}/questionnaires/{qid}/question-keys`** (the brief proposed `/api/o/{oid}/question-keys?questionnaire=`): it reuses the questionnaire's hospital scoping, and lets a hospital-only super clinician, who views the editor, see the label. Super clinician and above; not audited. It's fetched when the editor opens **and after every save**, so new or reworded questions get the right label. *Builder's default.*
- **The editor's placeholder texts ("Text question", "Select One question"…) never match by wording**: nobody chose them, and an untouched new question would otherwise "pre-fill" from every HQ with one. *Builder's default, found by the e2e run.*
- *Superseded after verification 1: grids, ratings and Yes/No switches are locked too (below).* ~~**The lock covers every question with options**, clinician-only ones and repeating-group children included; grids, ratings and Yes/No switches have no options here.~~ **"Always ask fresh" is offered on a repeating group** but not inside one, nor on clinician-only content or in a clinician set. *Builder's default.*
- **After verification 1 (Rahul, 22 Oct): the lock freezes every kind of answer**, not only options: the kind of answer, unit, options (values and wording), a Yes/No switch's labels, a grid's rows and columns, a rating's scale, a repeating list's columns. Changing any needs a new question with a new key. ([answers.md](sessions/S23-question-keys/answers.md), "After verification 1")
- **Signatures, file uploads and the BMI block never pre-fill** (no label, no "Always ask fresh"); wording matches also compare grid rows/columns, rating scales and list columns. *Builder's default for the BMI block (its weight changes, and it can't be marked "Always ask fresh").*
- **The key checks live only in Go:** the Publish window shows Go's problems from `GET …/question-keys` (`problems`), fetched as it opens and after a refusal, instead of a TypeScript copy of the checks. *Builder's choice after verification 1.*
- **The route lists the names of all the trust's questionnaires to any super clinician in the trust**, a hospital-scoped one included (other hospitals' own HQs too): no patient data, and pre-fill is trust-wide. *Builder's default, accepted by the verifier.*
- **After test report 3 (Rahul, 22 Oct): keep the strict rule.** A draft's keyed question is compared with **every** published question holding that key in the trust; conflicting old data is cleaned up, not accommodated. When the published copies already disagree, Publish gives **one** problem per question saying so. The local `sj` database's three "S02 test HQ" questionnaires (8–9 Oct, before the lock) were removed for this; `cmd/seed/keys_test.go` keeps the seeded Demo HQ and the e2e questionnaires agreeing on shared keys. ([answers.md](sessions/S23-question-keys/answers.md), "After test report 3")
- **The editor's default names ("Group", "Section", "Text question"…) never match by wording.** *Builder's default.*
- **After verification 2 (Rahul, 22 Oct): a date's format and a text question's input format are part of the frozen answer and of the wording match.** A date's format is day, month and year / month and year / year only; a text question's input format is any text, email address or its pattern (phone, the national ID, postcode, custom). One line or several lines of text (Text vs a long-answer box) is the same answer. **A number's range and decimal places are limits, not the kind of answer, and stay unlocked.** A repeating group reports only a question added or removed; its questions are checked as questions of their own (their text may change). ([answers.md](sessions/S23-question-keys/answers.md), "After verification 2")
- **The local `sj` database was reset to migrated + seeded on 22 Oct (S23)**, with HJE Full HQ (a draft) put back as it was; the e2e journeys now accept any published version of the seeded Demo pre-op HQ.
- **Verification 3 (22 Oct): Verified, with one gap carried into S24:** a medication question's type (prescribed, non-prescribed, recreational) isn't yet part of the frozen answer. It's S24's first build item, so it's closed before S25 copies answers by key. *Verifier's call: no answer is copied before S25, and the run had no further S23 round.* ([verify.md](sessions/S23-question-keys/verify.md))
- **Gotcha:** the integration fixtures `basic.json` and `workflow.json` give `q_smokes` two meanings (a switch vs Yes/No options). A test that publishes one where the other is published in the same trust is now refused, rightly; pick the fixture that matches the trust's.

### 22 Oct 2026: plan C4's questions answered (Rahul, asked by the `/run-sessions S23 S26` conductor)

- **Pre-fill matches by key, then by exact wording** (Rahul, changing the plan's key-only rule). **Why:** a patient should never re-answer something they already answered. Key-only matching would miss questions worded the same but written separately, and almost every question from another trust (they share keys only through the platform library). The rule:
  1. the same key is always a match (library inserts, "Same as…", new versions);
  2. otherwise the same question text (ignoring case, spaces and punctuation), the same kind of answer and, for choices, every option **text** the same; a choice answer is mapped by option text to the new question's own value;
  3. safeguards: a text used more than once in either questionnaire (e.g. "Please give details") never matches by wording; a repeating list matches only if its text and column texts match; **if in doubt, don't fill**. Authors can stop any question pre-filling with "Always ask fresh".
  
  ([S23 answers](sessions/S23-question-keys/answers.md), [S25 answers](sessions/S25-prefill/answers.md))
- **A published keyed question's options are frozen completely: values and wording, no adding, no removing** (Rahul chose this over the recommended "add and reword, never remove"). Go's publish compares each option's value and text with the published one, across every HQ in the trust holding that key. ([S23 answers](sessions/S23-question-keys/answers.md), Q2)
- **The publish lock freezes a keyed question's whole answer shape, for every kind of question** (Rahul, after S23's verification 1): the kind of answer, the unit, a grid's rows and columns, a rating's scale, a repeating panel's columns and the options (values and wording). **Why:** an old answer must always fit the question it pre-fills. ([S23 answers](sessions/S23-question-keys/answers.md), "After verification 1")
- **The editor's label (PRE-05) counts both kinds of match and says how** ("by link" or "by same wording"); `prefill` stores how each answer matched (`{key: {fromForm, answeredAt, value, matchedBy}}`), and the clinician sees it (PRE-04). ([S23](sessions/S23-question-keys/answers.md) Q5, [S25](sessions/S25-prefill/answers.md) Q4, [S26](sessions/S26-prefill-clinician-cross-trust/answers.md) Q1)
- **Everything else as the briefs recommended:** keys found by walking the trust's chapter JSON (no table); keys unique across an HQ (editor and publish); "Always ask fresh" on patient questions; the 11-question starter library; trust library kept by whole-trust super clinicians and admins; "Same as…" copies the key and options and keeps the title; `keys.Compatible` by kind of answer, Go only; pre-fill on a Question Set's first open from every submitted same-trust HQ, validated copy first, newest first; the opening card and markers, recording the button pressed; cross-trust only with both trusts' setting on and the patient's Yes, asked once per trust (*superseded 24 Oct: always copied, with a message*); never another trust's answers on the patient's behalf; an audit row under the source trust too. (Each session's `answers.md`)

### 21 Oct 2026: plan C4 split into sessions S23–S26 (Claude, for Rahul to confirm)

- **Four sessions, in this order:**
  1. S23, question keys in the editor;
  2. S24, the question library and "Same as…";
  3. S25, pre-fill from the same trust, with the patient's screens;
  4. S26, the clinician's markers and pre-fill from another trust.

  **Why:** keys must be trustworthy (unique in an HQ, option values locked) before anything copies answers by them. Pre-fill needs shared keys to show, which the library brings. Other trusts come last, because they're the only part that reads another trust's patient data. ([sessions/README.md](sessions/README.md))
- **C4's journeys are J16 and J16b**, because J9 is C3's lifecycle and C5–C9's plans already name J10–J15.
- **`store.ForOrg` isn't used:** it was dropped with A-19 on 8 Oct. S26's cross-trust read queries one trust at a time by `org_id`, only after both trusts' settings and the patient's agreement pass.
- **`crossTrustPrefill` already exists** (S10, trust-only, default off), so S26 adds only the patient's agreement.
- *Answered 22 Oct (entry above): the matching rule and the option lock differ from what this line proposed.* ~~**Each brief's "Ask Rahul first" items are open.** They're asked when the session starts, or up front by `/run-sessions`. The ones that shape the design: the option lock allows adding but not removing values (S23); "Same as…" copies the chosen question's options (S24); pre-fill runs once per Question Set on first load and stores the copied value (S25); the patient agrees once per other trust, and staff filling in on the patient's behalf get same-trust answers only (S26).~~

### 21 Oct 2026: S22, archive, auto-archive and closing a patient account (builder, automatic run; test report 1: 21 of 23, both failures fixed; test report 2: the plan's T-18 corrected, a Settings decimal fixed; tested 21 Oct, test report 3 all passed; verified 21 Oct, [verify.md](sessions/S22-archive/verify.md); plan C3 done)

- **Archive and un-archive are a super clinician's** (answers 1), from any status; un-archive needs a reason and goes back to **exactly** `archived_from`. Routes `POST …/archive` {reason?, revision} and `…/unarchive` {reason, revision}, audited, through S20's transition table and status history. ([build notes](sessions/S22-archive/build-notes.md))
- **An archived episode is read-only** (answers 2): every other write is 409, **notes included** (a cancelled episode still takes notes). It's in no worklist (`in_worklist`), and left out of the episode lists unless `?archived=true` ("Show archived") or `?status=archived`; search and the patient's page find it. The patient's form is closed (403 `code: "archived"`); their home shows "Closed by the hospital".
- **Archiving keeps the patient's invite link but stops the reminders; un-archiving doesn't restart them.** *Builder's default:* archive stays exactly undoable; reminders long overdue would arrive at once.
- **`episodes.last_activity_at` is kept by database triggers** on the General notes, status history, tasks, messages and answers (answers 3), not in each handler, so a later write path can't forget it. *Builder's default.*
- **`episode.ArchiveDue`** (pure, unit-tested): discharged → due on discharge date + N at the hospital (N from the later of discharge and the last un-archive, so it isn't re-archived the next night); before admission **or cancelled** → M months after the last activity; admitted never. The rule is recorded as "Auto-archive: 30 days after discharge" / "Auto-archive: 6 months without activity". *Builder's default for cancelled and the un-archive clock.*
- **The auto-archive job** (answers 4): kind `auto_archive`, one per hospital, at 02:00 in its zone, rescheduling itself. **Every `RunDue` first adds the job for any hospital without one**, so new hospitals and fresh databases need nothing else. Nothing is archived while the trust or hospital is suspended. **The testers' "run the jobs as of" also runs every hospital's auto-archive** as of that time (capture mode only), so test cases don't depend on date order. *Builder's default.*
- **A job run is one moment** (test report 1, F-2): what it writes (notes, the auto-archive's status event) is dated with the run's time, `last_activity_at` follows a row's own time, and the hospitals' auto-archives run before the follow-ups in the same run, so a reminder due in that run can't make an idle episode look active. On a real clock the run's time is now; on /qa/jobs it's the "as of" time. Messages sent still count as activity (answers 3). *Builder's fix, as the conductor directed.*
- **Number settings aren't clamped in the browser** (test report 1, F-1): a value out of range stays as typed and Save shows the API's refusal, rather than quietly saving the nearest allowed value.
- **Closing an account (EPI-09, answers 5):** `POST /api/p/account/close` unlinks the trust's records (they and their episodes stay, each episode noted "The patient closed their account on YYYY-MM-DD."), revokes their invite links and finishes their reminders, revokes unused sign-in links to the account's contacts **unless another account shares the contact**, deletes the sessions, verify links and the account, and writes an audit row per trust. A later invite makes a new account. *Builder's default for the invite links, reminders and shared contacts.*

### 21 Oct 2026: S21, tasks, worklists and status messages (builder, automatic run; tested 21 Oct, test report 1 all passed; verified 21 Oct, [verify.md](sessions/S21-tasks-worklists/verify.md))

- **`tasks`** (TSK-01): episode_id, title (one line, 1–200 characters), **team** (`nurse | anaesthetist | admin`, answers 1), `created_by` or `created_by_rule` (C6), `done_by` + `done_at`, `reopened_by` + `reopened_at`. Routes `GET/POST …/episodes/{eid}/tasks`, `PATCH …/tasks/{tid}` `{done, revision}`, audited (`task.list`, `task.create`, `task.update`). Anyone at the hospital adds, completes or re-opens any task. ([build notes](sessions/S21-tasks-worklists/build-notes.md))
- **A task change is an episode change:** it sends and bumps the episode's revision (stale → 409 `stale`), writes a General notes line, and is refused on a cancelled episode (S20: read-only except notes). *Builder's default.*
- **The six worklists' rules are one SQL function, `in_worklist`** (migration 00022), used by `GET …/episodes?worklist=<key>` and by **`GET …/worklists`** (the tabs' labels, help lines and counts; also `/api/o/{oid}/worklists` for All hospitals), so a count is always its list's length. Counts carry no names or IDs and aren't audited; the lists are. *Builder's default for the route.*
- **The rules:** Ready for review (the status); Not responding (S16's flag while still HQ not complete); Anaesthetic review needed (an open anaesthetist task); **Procedure within N days: from today to today + N inclusive at the hospital**, not Ready for admission / Admitted / Discharged / Cancelled; On hold; Open tasks. **A cancelled episode is in none.** N is `worklists.soonDays` (per hospital, default 14, answers 3); "All hospitals" labels the tab "Procedure soon", since hospitals may differ. *Builder's default for the edges.*
- **Status messages (EPI-08, answers 4):** four switches (`statusMessages.readyForAdmissionSms|Email`, `…cancelledSms|Email`, per hospital, **off by default**) beside four templates in a new Settings group, "Messages when the status changes". A status template may leave out `{{link}}` (`settings.Def.LinkOptional`); an invite's or reminder's still can't. **`{{link}}` is the patient's sign-in page (`/signin`), not a token link.** Sent only on a clinician's **pick of Ready for admission** and on **Cancel** (not on an undo that lands on Ready for admission), after the move is committed; recorded in `episode_messages` (kind `status`, with the status); a failure is noted in General notes and shown on the episode as "Message not delivered", never refused. *Builder's default for the link and the moves.*

### 21 Oct 2026: S20, every status, cancel and re-open (builder, automatic run; tested 21 Oct, test report 2 all passed; verified 21 Oct)

- **The transition table is Go's** (`internal/episode`: `allowed[(from, to)] → Rule{move, least role, reason, date}`, `Check`, `Options`, `UndoTarget`), unit-tested on every pair of statuses × every move × every role. The patient's submit and Complete HQ review go through it too. The web app shows only the moves Go sends (`moves`, `undo` in `GET …/episodes/{eid}`). ([build notes](sessions/S20-statuses/build-notes.md))
- **"Any other of these five" includes Ready for POA as a target** (the accepted table read literally), so On hold → Ready for POA can be picked by hand. *Builder's default.*
- **Undo** (answer 2) is its own route, `POST …/undo` {reason, revision}. It steps back the newest pick, Admit or Discharge not yet undone, and clears an admission or discharge date with it; the workflow's moves, re-open, cancel and undo itself stop it. *Builder's default for the route and the stopping points.* **Settled 21 Oct (Rahul, asked by the conductor): keep as built.** Undo stops at completing the review, an on-behalf submit, re-open, cancel and an earlier undo. **Reason:** undoing the review would be a re-open by any clinician, which answer 1 gives only to a super clinician; re-open stays the way back ([verify.md](sessions/S20-statuses/verify.md)).
- **The status history is a new table, `episode_status_events`** (move, from, to, reason, user, rule, undone_at, ordered by an identity `seq`); General notes still get a readable line. Creating an episode records its first status; episodes made before 00021 have no history.
- **The episode revision** counts the changes staff make and the workflow's (submit, review), not the jobs' bookkeeping or a resent invite. Every staff write from a page must send it (400 without it); a stale one gets **409 with `code: "stale"`**, which the page shows with Reload, keeping what was typed. This closes the two pending.md §1a items (ASA grades overwriting each other; the 409 compared the wrong status). The details `PATCH …/episodes/{eid}` no longer takes `status` (400 if sent). Complete HQ review sends none: its guard is the status.
- **Admission and discharge dates** are `date` columns (`admitted_at`, `discharged_at`, as the brief names them), required with their move, not in the future at the hospital, discharge not before admission. *Builder's default.*
- **A cancelled episode is read-only except for notes**; cancel revokes its invite links (ending the sessions opened from them), finishes its jobs, and the follow-up queries skip cancelled episodes in case a runner had already claimed the job. The patient's form answers 403 `code: "cancelled"`; the home's state is `cancelled`. Details are optional for the three fixed cancel reasons, required for Other. *Builder's default for the details.*
- **The status forms are inline (no modals)**, as S19's procedure forms, with `noValidate` and the date's `validity.badInput` check.
- **Reasons are one line, and Enter sends the form** (test report 1, F-1): a reason is a sentence, kept on one line in the history and General notes, and Enter sends every other form in the app; a textarea with Ctrl/Cmd+Enter would be the only such key rule. At most 1,000 characters in the UI, as the API.

### 20 Oct 2026: S19, procedures and episode dates (builder, automatic run; tested 21 Oct, test report 4 all passed; verified 21 Oct)

- **`procedures`** is the trust's list (PRC-01): org_id, `hospital_id` (NULL = every hospital, S19 answers 2), name (unique in the trust in any case, retired ones included), code, specialty, `default_questionnaire_id`, `info_content` and `proms_plan` (answers 3: empty JSON lists until C5/C9 define their items; returned by the API, not yet editable), retired (answers 5), updated_by and times. Routes: `GET/POST /api/o/{oid}/procedures`, `PATCH /api/o/{oid}/procedures/{prid}`; POST and PATCH write audit rows (`procedure.create`, `procedure.update`). ([build notes](sessions/S19-procedures/build-notes.md))
- **Who manages it: whole-trust super clinicians and admins** (answers 1). A super clinician of one hospital only (Sue Super) can't, even for that hospital's own procedures, as for the trust's questionnaires. Everyone in the trust reads the list (hospital-only members see the trust's and their hospitals' own). *Builder's default for the hospital-only case.*
- **The default HQ names a questionnaire, not a version** (the plan said `default_version_id`): a new episode gets its published version at the time, so a new version doesn't strand it, as with S10's `defaultHq`. **Go resolves the HQ a procedure picks** at a hospital (`GET …/procedures?hospital=`: its own default if published and used there, else the hospital's effective `defaultHq`, else none); the New episode page applies it, and also opens with the hospital's default HQ (`published-hqs` now marks it `isDefault`). That wires up S10's `defaultHq` for the first time. *Builder's default.*
- **Specialty is optional**, like the code. Carried-over procedures have none, and requiring it would block retiring them. *Builder's default.*
- **The episode's free-text procedure is carried across, not re-seeded** (answers 4a): migration 00020 makes each trust's distinct texts (trimmed, any case once) its procedures and links the episodes. Unlike S18's reshape, this is a cheap and exact data migration, and it keeps any episode made since 00019 (locally and on QA). *Builder's default, within the conductor's note.*
- **The procedure and both dates can be changed until the HQ review is complete** (409 after), and each change writes a General notes entry ("Procedure set to …", "POA appointment date set to 2026-10-28"; ISO dates in the note text, since notes are stored text). The episode keeps a retired procedure; a new choice must be offered at its hospital. *Builder's default for the notes.*
- **The seed adds one published "Demo pre-op HQ" per trust** (made up, the e2e journeys' HQ; created once, never reset) and six procedures (four in Trust A, one of them for Hospital A1 only and one with no default HQ; two in Trust B), put back as seeded on every run. Without a seeded HQ the procedures couldn't have a default HQ. *Builder's default.*
- **Forms that Enter sends are `noValidate`** (S19 test report 2): a real `<form>` with a `required` field otherwise shows the browser's own "Please fill in this field." bubble, in the browser's language, instead of the app's message. **And a browser date input typed only in part has the value ""** (test report 1): check `validity.badInput` before sending, or the date is dropped silently (`features/episodes/dates.ts`).
- **Scroll to a message after the list reloads, instantly** (test report 3): a smooth scroll started before a reload is cut short by the page changing under it.
- **Gotcha:** "Changes are audited like the other admin changes" (the brief): the Staff and Settings changes are in fact not in the audit log (only patient data and the log's own reads are). The procedure changes are, with no patient or episode IDs.

### 20 Oct 2026: S18, episode forms (builder, automatic run; tested 20 Oct, test report 1 all passed; verified 20 Oct)

- **`episode_forms`** holds an episode's questionnaires: id, episode_id, version_id, kind (`hq|assessment|proms`), status, due_at, closes_at, submitted_at, plus submitted_by and created_at. Every episode gets its HQ form in the same statement that creates it, and a unique index allows one HQ per episode. ([build notes](sessions/S18-episode-forms/build-notes.md))
- **A form's status is `open` or `submitted`** for now, and a CHECK keeps it in step with `submitted_at`. C7 and C9 add other values if they need them. *Builder's default.*
- **`patient_submitted_by` (PAT-09) moved to the form as `submitted_by`**, beside `submitted_at`, though the brief named only the submit time. *Builder's default.*
- **The answers are keyed by `(episode_form_id, chapter_id, actor)`**, with the S02a revisions as they were.
- **The episode's JSON is unchanged:** `versionId`, `patientSubmittedAt` and `patientSubmittedByName` now come from the HQ form under their old names. One field is added: `hqFormId`.
- **"Reshape and re-seed" (S18 answers 2) is migration 00019 itself.** It deletes every episode, with its answers, notes, messages, follow-up jobs, invite links and the sessions opened from them, and keeps patients, accounts, sign-in links and questionnaires. The seed has no episodes, so there's nothing to re-seed. **QA needs no hand reset:** the pipeline's migrate step does it on the next push (this replaces the §5 item). A migration test proves it on a database in the old shape. *Builder's default; simpler and safer than editing migration 00004, which would have needed every database dropped by hand.*

### 20 Oct 2026: answers to the S18–S22 briefs (Rahul, asked by the `/run-sessions` conductor)

The full answers are in each session's `answers.md`. Every answer not listed here took the brief's recommendation. Rahul chose differently on these:
- **S18: `episode_forms` gets the plan's full column set now:** id, episode_id, version_id, kind (`hq|assessment|proms`), due_at, closes_at, status, submitted_at. The brief had recommended only the columns used today. ([S18 answers](sessions/S18-episode-forms/answers.md))
- **S18: reshape the tables and re-seed, with no data migration.** The local database is disposable (§1). **QA on Neon needs the same reset when this is pushed**, and that's Rahul's step at push time. (§5)
- **S18: today's URLs stay.** They resolve the episode's one HQ form on the server (recommended).
- **S19: the INF-04 information content and PRM-01 PROMs plan columns are added to procedures now**, not in C5/C9. ([S19 answers](sessions/S19-procedures/answers.md))
- **S20: any clinician may undo any manual status move, one step at a time and as often as needed, with a reason.** Each undo goes back to the status before the latest move. The brief had recommended a super clinician, limited to admitted→ready_for_admission and discharged→admitted. Cancel stays final. ([S20 answers](sessions/S20-statuses/answers.md))
- **S22: archive and un-archive both need a super clinician** (un-archive with a reason). The brief had recommended that any clinician could archive. ([S22 answers](sessions/S22-archive/answers.md))

### 20 Oct 2026: plan C3 split into sessions S18–S22 (Rahul)

- **Five sessions, in this order:**
  1. S18, episode forms;
  2. S19, procedures;
  3. S20, statuses, cancel and re-open;
  4. S21, tasks, worklists and status messages;
  5. S22, archive, auto-archive and closing an account.

  Each ends with something a tester can try. The forms reshape stays its own session, not mixed into a features diff. ([sessions/README.md](sessions/README.md))
- **`episode_forms` now, in C3, not deferred to C7.** C4–C6 add more code that reads answers, so reshaping first means less to change later. ([S18 brief](sessions/S18-episode-forms/brief.md))
- **EPI-08 (status messages to the patient, a Should) is in C3**, in S21, though the plan allowed cutting it. ([S21 brief](sessions/S21-tasks-worklists/brief.md))
- **EPI-09 (a patient closes their account, a Must missing from C3's plan text) goes in S22**, with archive. ([S22 brief](sessions/S22-archive/brief.md))
- **C3's end-to-end journeys are J9 (the full lifecycle) and J9b (cancel)**, because `test_j8_reminders` already uses J8.
- ~~**Each brief's "Ask Rahul first" items are still open.**~~ *Answered 20 Oct* (the entry above, and each session's `answers.md`).

### 20 Oct 2026: a sales brochure for Dutch hospitals (Rahul, 19–20 Oct)

- ~~**The name is written PreOpsis** (capital O), and the wordmark shows **Op** in teal (Rahul, 20 Oct).~~ *Superseded 20 Oct (Rahul): it's **Preopsis**, one word with a capital P only, as in the app, `docs/brand/` and the rename entry below. **The brochures and the seller sheet still say PreOpsis and need changing back.***

- **The Netherlands is a target market.** Rahul asked for a brochure a salesperson can use to sense-check Preopsis with Dutch hospitals. It covers pre-operative screening and post-op recovery, and is written around the hospital's concerns.
- **Where it is: `sales/nl/`.** It holds:
  - the Dutch brochure (primary, 4 A4 pages) and an English copy;
  - an internal 2-page seller sheet;
  - To rebuild: `e2e/.venv/bin/python sales/nl/build.py`. It renders the PDFs with Playwright's Chromium, writes a PNG of every page to `sales/nl/preview/`, and fails if text overflows a page.
  - The copy for both languages is in `sales/nl/src/copy_text.py`, and one template is `src/brochure.template.html`.
  - The brochure uses the brand in [brand/README.md](brand/README.md).
  - All illustrations are HTML/SVG. Rahul offered AI image generation, but the only image tool connected was a Figma account in someone else's name with paid credits, so none was used.
- **How the brochure presents features (agreed 19 Oct):**
  - **the full offer in the present tense, with no "roadmap" or status tags;**
  - EHR integration worded as *set up per hospital* ("ingericht per ziekenhuis");
  - one footer line: "Functionaliteit en planning in overleg" (functionality and timing by arrangement).
  - **Reason:** Rahul wanted it to read as a complete product. **The limit agreed with it:** no claims of certification (NEN 7510, ISO 27001, CE/MDR), no customer names and no statistics presented as our own results. Making those claims would be false and a risk in a tender.
  - **The true status of each feature is in the seller sheet** ("What exists today": Live / Planned / Not in plan), so the seller never promises a date or a certificate.
- **⚠ The brochure offers more than the plans.** These features have no plan:
  - HiX, Epic and Nexus integration via FHIR/HL7, which contradicts **A-10** (EHR integration out of scope, saas-requirements §0);
  - BSN as the identifier;
  - hosting in the EU;
  - Dutch and other languages for patients;
  - DigiD, if hospitals ask for it.
  - **Rahul to decide** whether to change A-10 and add plans for these, or to word the brochure more cautiously. Until then, the seller sheet marks them "Not in plan".
- **What desk research found about the Dutch market (20 Oct; sources in the seller sheet):**
  - **EHR shares:** ChipSoft HiX has about 71% of hospitals, Epic 14% and Nexus 11% (M&I/Partners, 1 Jan 2024).
  - **HiX already runs questionnaire-based POS triage** with a provisional ASA. At Diakonessenhuis, 55% of screenings are digital.
  - **Dräger E-POS** is in use at WZA and Noordwest.
  - **PROMs:** the LROI's set includes EQ-5D-5L and HOOS-PS/KOOS-PS.
  - **Medical device risk:** under EU MDR Rule 11, suggested ASA and auto-triage are likely **Class IIa**, which needs a notified body. That matters for plan C6 in the Netherlands.
  - **The pitch is "alongside your EHR"**, not a replacement for it.

### 20 Oct 2026: the product is renamed Preopsis, with a logo and a teal brand (Rahul)

- **Name: Preopsis** (was Poised). **Reason:** Rahul didn't like "Poised". "Preopsis" is "pre-op" plus *-opsis* ("view", as in Synopsis, the incumbent UK pre-op product's name), so it reads as a pre-op product to clinicians and to a patient getting a text.
  - **Dropped after checks:** Optima (Optima Health, a UK occupational health provider), Fitfor (several UK FITFOR companies; "Fit 4 Surgery" is a University of Birmingham prehab app in NHS trials), Circa (a US clinical-documentation AI), Paratus (Paratus Health, YC: AI patient intake), Fettle (SH:24's UK health service).
  - **Checks for Preopsis (20 Oct):** no web use, no UK company, and `.com`, `.co.uk`, `.health` and `.io` looked unregistered (by DNS only). **Still to do (Rahul):** register the domains.
  - **UKIPO search (20 Oct, trademarks.ipo.gov.uk; covers UK marks and international marks designating the UK):**
    - **No PREOPSIS mark.** The "Similar" search found only unrelated words (PROPESS, SPIROSEP, PHORESIS; PROMESIS in 9/42 has expired).
    - **The word OPSIS is registered**, and "Preopsis" contains it whole. None of those marks covers healthcare software:
      - **Opsis AB / Opsis Holding AB** (Sweden): class 9 since 1988, and class 42 ("scientific and technological services… industrial analysis"). Air and emissions monitoring.
      - **Halliburton**: class 9 (2022), oil-well pressure gauges.
      - **Icare Finland**: class 10 (2022), eye-imaging devices for retinal disease and glaucoma, for medical use. This is the nearest to healthcare, but it covers hardware, not software or services.
      - **OPSIS THERAPEUTICS**: classes 5 and 10 (medicines).
    - **SYNOPSIS is registered only in classes 3, 5 and 10** (cosmetics, pharma, medical devices); there's no SYNOPSIS mark in 9 or 42, so the worry about VitalHub's name is smaller than thought.
    - **Verdict:** clear enough to use, and to file PREOPSIS in classes 9, 42 and 44. **Before filing**, ask an attorney whether the OPSIS owners (Opsis AB and Icare above all) could oppose. They're in different fields, which makes confusion unlikely.
- **Renamed: everything a person reads.** The web app (tab title, headers, patient pages, admin and settings text), the API's messages, the patients' sign-in and contact emails and texts, the email From name, Cognito's invitation and reset emails, and **the UK SMS sender ID: `PREOPSIS`** (`infra/countries.py`).
  - **The sender ID changes on the next deploy.** CDK makes a new `AWS::SMSVOICE::SenderId` and deletes POISED. Like POISED, it's unregistered (pending.md).
  - Texts are 2 characters longer ("Preopsis:" for "Poised:").
- **Kept as `poised` on purpose** (as the 2 Oct rename kept `sj`): the GitHub repo `rlamba89/poised` and the local folder, the Go module path, the npm packages `@poised/*`, the patient cookie `poised_patient` (renaming it signs every patient out), the browser storage keys, and **every AWS name** (`poised-<env>-…` stacks, functions, topics and configuration sets, the Cognito pool and its domain prefix, the pipeline and `poised-github`, the CDK bootstrap qualifier `poised`, the cost tag `poised-env`). Renaming those would replace live QA resources, such as the staff pool with its users, and would need the GitHub connection approved again. The seed's `@poised.example` test emails stay too.
- **Brand:** the logo is an eye with a tick (seen and checked before the operation), and the wordmark shows **op** in teal. The primary colour is **teal `#0f766e`** (Mantine's `brand`, shade 7, about 5.5:1 against white), deliberately not NHS blue. The patient bar is now teal. The files and rules are in [brand/README.md](brand/README.md). In the app the logo is `<Logo />` (`apps/web/src/features/brand/Logo.tsx`), and the favicon is `apps/web/public/icon.svg`.

### 15 Oct 2026: S17 tested; QA's staff-side manual tests run locally (Rahul, S17 answers 10)

- **From now on, the staff-side cases of a QA session's manual test run locally** on `make dev` (the same code, the dev login, captured messages). **Reason:** the tester and verifier agents won't type a password into Cognito's hosted sign-in page on a non-local site, so S17's test report 1 on QA was blocked for every staff case.
  - Agents still check on QA whatever needs no staff sign-in: read-only AWS checks, the Lambdas' logs, the patient's pages.
  - What only QA can show (e.g. a real SES bounce) becomes a hand check for Rahul, backed by the builder's own run on QA and the automated tests.
- **S17 tested 15 Oct:** test report 2 (local) all passed. Report 1 (QA) was blocked at sign-in, but its AWS checks passed. The hand checks are in [S17's build notes](sessions/S17-aws-messaging-jobs/build-notes.md).

### 14 Oct 2026: S17, the jobs Lambda and real SES/SMS on AWS (builder, automatic run; deployed to QA by hand; tested 15 Oct)

- **QA keeps capturing every message, and really sends only to named test recipients** (builder's choice in automatic mode, within answers 4–5). This is `messaging.TestRecipients`, enabled by `qa_test_recipients=True` on `uk-qa`. The list is the SSM SecureString `/sj/qa/messaging-test-recipients` (Rahul's own email and mobile; never in the repo). SES's mailbox simulator (`@simulator.amazonses.com`) is always allowed.
  - **Reason:** switching QA to `send` for a test run would break the journeys and testers, who read the captured messages, and in the sandbox the made-up mobiles would fail. With test recipients, nobody but Rahul can receive anything from QA, even after the account leaves the sandbox.
  - **CDK refuses at synth:** `capture` outside QA; `send` on QA; `qa_test_recipients` outside QA.
  - `make test-recipients` / `-verify` / `-status` / `-off` manage the list and the sandbox verifications, and print no contact.
- **QA's jobs run every 15 minutes; Training and Production every 5** (Rahul, answers 7). The setting is `jobs_every_minutes` in `countries.py`.
  - **Reason:** each run wakes QA's Neon database, which sleeps after 5 idle minutes. A 5-minute schedule would keep it awake about 180 compute-hours a month, against the free plan's 100.
  - The EventBridge Scheduler schedule has no retries; the next run comes soon.
  - `/qa/jobs` says "a schedule on AWS runs the jobs every 15 minutes" (`JOBS_SCHEDULE_MINUTES`; `JOBS_TIMER=false` on AWS).
- **The UK sender ID `POISED` is made by CDK and kept** (answers 9).
  - The account had no origination identity, so AWS refused every text, even the sandbox's verification code, with `NO_ORIGINATION_IDENTITIES_FOUND`.
  - The sender ID shows a **$0.00 monthly fee** and works **unregistered**: the verification code and a real invite text reached Rahul from POISED.
  - Registering it (the UK form) is paperwork for the demo account (pending.md).
- **Undelivered messages (OPS-05):**
  - **Recording:** every text and email about an episode is recorded in `episode_messages` with the sender's ID. A send that's refused, or that AWS later reports undelivered, is marked failed with a reason in words.
    - SES events arrive through its configuration set: bounce, reject, rendering failure.
    - SMS events arrive through its configuration set: the ten `TEXT_*` failure types.
    - Both publish to the topic `poised-<env>-deliveries`, which runs the jobs Lambda.
  - **What staff see:** an "Invite not delivered" badge and a "Not delivered" box on the episode, covering everything since the latest invite or Resend, plus an Automatic General note.
  - **The alarm:** it counts `DELIVERY_FAILED` log lines from all three functions. A second alarm covers jobs Lambda errors. Both email `/sj/alert-email` through `poised-<env>-alarms`.
  - **Proven on QA:** an episode for `bounce@simulator.amazonses.com` showed the failure within about a second, and the alarm fired.
- **SMS goes only to the deployment's country, enforced twice:** a protect configuration on the SMS configuration set allows only the entry's phone country and blocks the other 244 codes (AWS's default is ALLOW; the list is in `infra/sms_countries.py`, fetched from AWS 14 Oct), as well as PAT-11's check in Go.
- **A failed sign-in-link send now answers 202, like "no account"** (pending.md's "For S17" item, S15 verification 1 finding 4). Before, it was a 502 only for contacts with an account. The timing difference for a slow send remains (pending.md).
- **Gotchas:**
  - **CloudFormation's `AWS::SMSVOICE::SenderId` takes capitals only** (`^[A-Z0-9_-]+$`), so "Poised" failed early validation. `countries.py` checks for capitals.
  - **AWS's SMS error messages contain the phone number** (and SES's the address). The real senders log and return only AWS's error code; `test-recipients.sh` hides AWS's error text.
  - **The functions read the test recipients at cold start.** `make test-recipients` / `-off` therefore change the three functions' description, which makes them start afresh.
  - **With no origination identity, the Lambda's `SendTextMessage` failed as `AccessDeniedException`** (the policy allows the account's sms-voice resources). It went away once POISED existed.
- **Details:** [S17 build notes](sessions/S17-aws-messaging-jobs/build-notes.md); `infra/README.md` ("Texts and emails on QA").

### 14 Oct 2026: S12, staff sign-in with Cognito and MFA (builder, automatic run; deployed to QA by hand; tested 14 Oct, test report 2 all passed; verified 14 Oct, [verify.md](sessions/S12-cognito-signin/verify.md); plan C1 done)

- **The Cognito feature plan is Essentials** (S12 answers item 1: the builder checks the docs and picks the cheapest with managed login + TOTP). **Reason (AWS docs, 14 Oct 2026):** managed login exists only in Essentials and Plus (Lite has only the classic hosted UI); TOTP MFA is in every plan; Lite and Essentials are both **free to 10,000 monthly active users** (a permanent free tier), then $0.0055 vs $0.015 per user; Plus has no free tier. So Essentials costs £0 until a deployment has more than 10,000 active staff. Clear-cut, so not asked.
- **`AuthStack` (`poised-<env>-auth`) comes after WebStack:** the app client's callback and sign-out addresses are the web address, which is Amplify's own until there's a domain. So it writes the pool's IDs to SSM (`<prefix>/cognito-user-pool-id`, `-client-id`, `-domain`), which the Lambdas read at cold start like the web address, and it attaches staff-api's `AdminCreateUser` permission (this pool only) itself: ApiStack never refers to it, so there's no cycle.
- **The pool:** email is the username (case-insensitive, and **not changeable**: the API trusts the verified email); **TOTP required** (no SMS or email codes); no self sign-up; reset by email; temporary password 7 days (the invite's deadline, S09); passwords ≥ 12 with all four kinds. **Cognito's own email** (`COGNITO_DEFAULT`), so invitations reach any address while SES is in the sandbox (about 50 a day; SES before a trust: pending.md). The invitation names the app's address. QA's pool is deleted with its stack; a real stage's is retained with deletion protection. The managed login's domain prefix is `poised-<env>-<8 hex of sha256(account)>` (prefixes are unique across accounts in a region).
- **The sign-in:** `/login` → **Sign in** → the managed login (code flow with **PKCE**, a public client with no secret; verifier and state in the tab's `sessionStorage`) → `/auth/callback` posts `{code, verifier}` to **`POST /api/auth/callback`** → Go exchanges the code at the token endpoint, **verifies the ID token** (RS256 against the pool's JWKS, cached per Lambda instance and refetched at most once a minute for an unknown key; issuer, our client as audience, `token_use=id`, expiry, `email_verified`), finds the user **by `cognito_sub`, else by the verified email (then stores the sub)**, and sets **our own session cookie** (the same `startStaffSession` as the dev login: the suspended-trust and expired-invite refusals, S09/S10). **No account is ever created at sign-in** (only invites make accounts): someone Cognito knows but Poised doesn't gets 403. The browser never holds a token. **Sign out** also signs out of the managed login (its `/logout`, back to `/login`), or the next Sign in would skip the password.
- **The real `cognito.AWS` client:** `AdminCreateUser` (email marked verified, emailed invitation); an email the pool already has is fine (they sign in with it); **Resend** (`RESEND`) creates the user if the pool lacks it (e.g. a re-created pool) and does nothing if they already set a password.
- **No dev login on AWS, enforced twice:** `countries.py` has no `dev_login` field any more (an entry can't ask for it; a CDK test checks no stack sets `DEV_LOGIN`), and **Go refuses `DEV_LOGIN` with `CONFIG_STRICT`** (supersedes S05's "strict doesn't refuse DEV_LOGIN", which was only for QA until S12). Under strict the pool is required.
- **The testers' tools need a signed-in platform admin where the dev login is off** (S12 answers item 3): `/api/qa/messages`, `DELETE /api/qa/rate-limits`, `/api/qa/client`, `/api/qa/jobs` (and run, clock): 401 signed out, 403 for anyone else. **Locally (dev login on) they stay open**, because anyone can sign in as the superadmin there anyway. The pages say "Sign in as a platform admin to use this page." with a link.
- **Amplify sends security headers on every path:** `X-Frame-Options: DENY`, CSP `frame-ancestors 'none'` (only that directive, so nothing of the app breaks), HSTS one year, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer` (S14's suggestion).
- **QA test users** (S12 answers item 2): **`cmd/qa-users`** (QA only: refuses any other `STAGE`) gives each **seeded** staff account (by the seed's fixed ids) a pool user with a generated password and an enrolled authenticator (it signs in with `ADMIN_USER_PASSWORD_AUTH`, which the app client allows **on QA only**, and completes `MFA_SETUP`), and stores `{name, email, password, totpSecret}` in the SecureString **`/sj/qa/test-users`**. Idempotent (keeps stored secrets, puts the password back; re-makes a user whose secret it doesn't know). **The pipeline runs it after each seed** (its role may use the Cognito admin actions only on the pool tagged `poised-env=<env>`); `make qa-users` by hand. Testers: `make qa-code WHO=…` prints the current code, `make qa-password WHO=…` copies the password to the clipboard (never printed).
- **The journeys on QA sign in through the managed login** (Playwright + `pyotp`), once per user per run, reusing the session cookie (Cognito takes each code once); the tools are used as Sam Superadmin. `make e2e-users` (or the pipeline's E2E step) fetches the test users to the gitignored `e2e/.qa-users.json`. **`test_staff.py` and `test_j6_onboarding.py` are `dev_login`-only** (they sign in as people they've just invited, whose temporary password is in an email; and Cognito's email allows about 50 a day); **`test_cognito_signin.py` is `cognito_only`**.
- **`make aws-platform-admin ENV=… EMAIL=…`** runs `cmd/platform-admin` against an AWS environment (its database URL and pool from SSM): the new superadmin gets Cognito's invitation email.
- **Gotcha: the variables are `STAFF_POOL_ID`, `STAFF_POOL_CLIENT_ID`, `STAFF_POOL_DOMAIN`, not `COGNITO_*`:** Rahul's `.env` holds another project's `COGNITO_*` values, which `make` exports, and the API (rightly) refused a partial pool.
- **Gotcha: the Go AWS SDK can't refresh an SSO sign-in that the AWS CLI still can** ("refresh cached SSO token failed … InvalidGrantException"), so the scripts that run Go against AWS with a named profile hand it the CLI's credentials (`aws configure export-credentials --format env`, into the process only).
- **Gotcha (test fix): the audit journey read the list before it reloaded** after a filter; on QA the patient's rows can be as many as Cara's, so the count check passed early. It now waits for the patient's rows to go first.
- **Shared workstations (S12 test report 1, findings 1 and 2; the conductor's direction):**
  - **Pages are never stored** (`Cache-Control: no-store` on every path from Amplify), while the hashed files under `/assets/` are kept for good (`public, max-age=31536000, immutable`; they were revalidated on every load before). **Staff Sign out empties the page** before leaving for the managed login's sign-out, and **a page the browser restores from its back/forward cache reloads** (`pageshow` with `persisted`), so Back after a sign-out never shows the previous person's patient list.
  - **A sign-in Poised refuses after the managed login let the person in** (suspended trust, expired invite, no Poised account, a bad state) **also signs out of the managed login** (its `/logout`, back to `/login`, the message carried in the tab's `sessionStorage`), so the next person at the computer gets the password page instead of being signed straight back in as the refused person.
- **Open (test report 2, exploring 1; older than S12):** another open tab keeps showing patient names after a sign-out in a different tab until a click. In pending.md with the fix (a 401 goes to `/login`, and the sign-out tells the other tabs).
- **Gotcha: Amplify applies changed custom headers only from the branch's next deployment** (a CloudFormation update alone changes nothing you can see). The pipeline deploys the web app after the stacks, so it's automatic; by hand, run `make deploy-web` after `make deploy-stacks`. Two patterns (`'**'` and `'assets/**'`) are merged, the more specific one's `Cache-Control` winning (checked on QA).
- **Details:** [S12 build notes](sessions/S12-cognito-signin/build-notes.md).

### 14 Oct 2026: S07, the pipeline (builder, automatic run; test report 1: 17 of 17 passed; verified 14 Oct)

- **The pipeline follows `master`,** the GitHub repo's default branch and the local branch (`PIPELINE.branch` in `infra/countries.py`). **Reason:** plan F4 said `main`, but renaming would change the GitHub default and every clone for no gain. Amplify's branch `main` is unrelated (it's only where the web zips go).
- **The pipeline's home (account, region, repo, branch) is `PIPELINE` in `infra/countries.py`,** so no stack names a region (A-20). The environments' stages live inside the pipeline stack, so hand deploys name `pipeline/<env>/*` (`make deploy-stacks` does); the stack names are unchanged.
- **The GitHub connection `poised-github` is created by CDK** (Pending) and approved once in the console (S07 answers item 4); the click-path is in `infra/README.md`. Everything else is `make aws-setup` + `make deploy-pipeline`, then a push.
- **Synth on arm64 Amazon Linux 2023; the journeys on Ubuntu x86** (CodeBuild `standard:8.0`). **Reason:** the Lambdas are arm64 and the AL2023 arm image has Go 1.26, Node 22 and Python 3.12; Playwright's WebKit supports only Ubuntu and Debian.
- **The integration tests' Postgres in the pipeline comes from ECR Public** (`public.ecr.aws/docker/library/postgres:<compose's major>`), because Docker Hub limits anonymous pulls from shared build hosts. `make test-integration DB_UP=` skips docker compose.
- **The journeys' results** (JUnit report, traces of failed journeys) are copied to an S3 bucket after every E2E run, passed or failed, and kept 30 days. Not a CodeBuild report group: CodeBuild creates those outside CloudFormation, so they'd outlive `cdk destroy`.
- **The seed has a run-twice integration test** (`cmd/seed`), since the pipeline seeds QA after every deploy.
- **The "add a country" proof (14 Oct): a throwaway `us-qa` in us-east-1 took about 10 minutes** from the new entry to J1–J5 passing, then was destroyed; nothing is left in us-east-1. **The journeys' test data is the UK's** (a UK mobile, UK dates), so they need to read the country before a second country's pipeline stage (pending.md).
- **Pushes are Rahul's (S07 answers item 5):** in the automatic run, Claude Code's permission system refused the builder's `git push`, so S07 was committed locally before verification and Rahul pushed each commit himself (S07's code, then the visible change, the failing test and its revert). He approved the connection only after S07's code was on GitHub, so the self-updating pipeline never ran from code without its own definition.
- **Gotcha (S07 test report 1): a failed Synth log ends with `no matching base directory path found for infra/cdk.out`,** a side effect (the artifact upload after a failed build). The real failure is the `Command did not exit successfully …` line about 20 lines above it (`infra/README.md`). **The pipeline's CodeBuild projects are named `Pipeline…` by CDK, not `poised…`** (pending.md).
- **The pipeline is proven (14 Oct):** pushes go green through QA e2e in 11 to 15 minutes (43 journeys); a failing unit test stops the run at Synth in under 3 minutes, before any deploy.
- **Verification 1 (14 Oct): verified.** It confirmed in AWS that runs R1, R2 and R4 and the tester's run were green, that R3 ran no deploy action, and that no secret is in any build log or CodeBuild variable. **The follow-ups are in pending.md:** the pipeline reaches only its own account (decide before an environment elsewhere); migrations run after the new Lambdas; C10 must keep the demo seed and the journeys to QA; and the CDK bootstrap's `AdministratorAccess` in a shared account (CDK's default) needs Poised's own account, or a scoped execution policy, before go-live.

### 14 Oct 2026: S06, the Lambda adapter, the CDK app and QA on AWS (builder, automatic run; test report 1: 19 of 19 passed on QA; tested 14 Oct)

- **QA stays open to anyone with its address until S12 (Rahul, 14 Oct, S06 answers item 8).** Test report 1 found that, with no sign-in, anyone can: use the dev login (any account, the superadmin too); read the captured messages with live links; reset the sign-in limits; and run `/qa/jobs`. The web app also sends no security headers. **Rahul:** leave it and keep the URL private, because the data is made up and **S12 closes it**: Cognito replaces the dev login, **the QA tool pages (captured messages, `/qa/jobs`, the rate-limit reset, `/api/qa/client`) need a signed-in platform admin**, and **Amplify adds security headers** (CSP `frame-ancestors`/`X-Frame-Options`, HSTS, `X-Content-Type-Options`) (S12 answers item 3). After S12 nothing on QA works without credentials.

- **Poised has its own CDK bootstrap:** qualifier `poised`, stack `poised-cdk-toolkit` (`make aws-setup`; `infra/cdk.json`, `infra/stage.py`). **Reason:** the account's `CDKToolkit` belongs to another project; re-bootstrapping it could change it, and depending on it would break when that project changes or leaves.
- **Where the Lambdas' values come from** (`internal/config` `Resolve`, at cold start): the **database URL** from the SSM SecureString `/sj/<stage>/database-url` (`DATABASE_URL_PARAM`); the **token secret** from Secrets Manager (`TOKEN_SECRET_ARN`; generated by CDK, deleted with the stack); the **web address** from the SSM String `/sj/<stage>/app-url` (`APP_URL_PARAM`), **written by WebStack**. **Reason for the last:** with no domain the address is Amplify's own, known only once the Amplify app exists, and the app's rewrite needs the HTTP API's address, so passing it as an environment variable would be a cycle. A value set both ways is refused; on Lambda `CONFIG_STRICT=true` is required.
- **The budget alarm counts only the environment's resources,** by the tag `poised-env=<env>` on every resource; $6 a month (about £5; AWS Budgets bills in USD); emails at 80% actual and 100% forecast. **The address is in SSM (`/sj/alert-email`, put there by `make aws-setup` from `ALERT_EMAIL`)**, so it's not in the repo. **Reason:** the account hosts another project, whose costs would otherwise trip it. Billing learns a new tag only after a day's costs, so `make aws-setup` activates the tag on a later run.
- **F4's first check passed: cookies go through Amplify's reverse proxy both ways** (Set-Cookie out, Cookie in; staff and patient), so QA needs no custom domain for them. **QA is at https://main.d33kh0gi8vk83v.amplifyapp.com** (until there's a domain; a re-created Amplify app gets a new address).
- **The patient's address behind the proxies:** `FORWARDED_HOPS` (3 on AWS, measured on QA: `X-Forwarded-For` is "<browser>, <CloudFront edge>, <Amplify's outbound address>"; `GET /api/qa/client` shows it) tells `internal/serve` which `X-Forwarded-For` address is the browser's; addresses the browser sent itself are ignored. Calling the `execute-api` address directly can still dodge the rate limit (pending.md). **`GET /api/qa/client`** (capture mode only, like the other QA routes) shows the address the API counts and the header it got.
- **The session cookies are `Secure` on https** (staff and patient, and their sign-outs), as the patient's already was.
- **The "reload once" after a deploy has no time window:** `Root` clears the flag once a page renders (pending.md, S04 verification 2). **The SPA rewrite leaves files and `/assets/…` alone**, so a file gone after a deploy is a real 404. **`GET /api/config` gives up after 5 seconds.**
- **`countries.py` accepts only `language-REGION` locales** (e.g. `en-CA`), so a tag the browser can't use never reaches it.
- **Lambda pool:** `MaxConns=2`, `MaxConnIdleTime` 1 minute.

### 14 Oct 2026: the AWS phase starts, in a temporary account (asked up front by the conductor)

- **QA goes in AWS account `026090536258` (SSO profile `AdministratorAccess-026090536258`, eu-west-2) for now.**
  - **Reason (Rahul):** it's for his own testing until the demo; before sales it moves to another account.
  - The account also hosts another project's staging stacks; Poised's stacks must never touch them.
- **The CDK must need no manual AWS work**, so the stacks can be deleted here and re-created in a new account at any time. This widens S06:
  - an idempotent `make aws-setup` (CDK bootstrap; the Neon URL into SSM from an env var);
  - CDK generates the token secret in **Secrets Manager** (about £0.30/month per secret);
  - the £5/month budget alarm is in CDK.
  - Only the GitHub connection approval, the Neon sign-up and SES/SMS production access stay manual (CloudFormation can't do them).
- **Permissions for the AWS-phase run (Rahul, 14 Oct):** deploy and destroy Poised's own QA stacks; push to `rlamba89/poised`; S07's throwaway second-region proof. **No real messages** without a separate yes.
- **SES and SMS are in the sandbox in this account.** S17 tests in the sandbox to Rahul's own verified email and phone; production access is requested later in the demo account.
- **No domain yet:** QA uses Amplify's default address.
- **S12:** a QA-only command creates test staff users with a known password and TOTP secret.
- **Details:** the `answers.md` files of S06, S07, S12 and S17.

### 13 Oct 2026: S16, scheduled jobs, reminders and "not responding" (builder, automatic run; test report 1: 20 passed, 1 failed (X-1); tested 13 Oct, test report 2 all passed; verified 13 Oct)

- **Rahul (13 Oct, S16 answers 3–5):** the jobs' "Automatic" episode notes are enough (no audit rows), as built; answers staff enter for the patient count as "started", as built; **a returning patient can still reach a locked episode through an S15 sign-in link** (its own 5 tries, sent only to their own contact): kept as a fair way back in. The staff banner's "every link … is locked" is to be reworded to "the invite links are locked" later (pending.md); no extra round.

- **S14's lock rule extended to reminders (S16 test report 1, X-1; the conductor's direction):** **wrong dates of birth are counted per episode, not per link.** All of an episode's live invite links (the invite and each reminder's) share the five tries, and **the fifth locks them all together** (`episodes.dob_failed_attempts`; `locked_at` set on every live link, so every existing lock check, sessions included, still applies). A right date on any of them starts the count again. **Only staff's Resend clears a lock** (new link, older ones revoked, the count reset). **A locked episode gets no reminders:** a reminder day that passes while locked is counted but not sent (a reminder's new link would undo the lock), with a General notes entry ("Day 5 reminder not sent: the patient's link is locked…"), and isn't sent later; after a Resend the later reminder days carry on from the first invite as usual. "Not responding" still comes on day 7. **The staff banner shows the episode's lock** (any live link locked: `GetEpisodeInvite`). Sign-in links (S15) keep their own per-link count. Migration 00017. **Reason:** S14 promised five tries, then staff; per-link counts gave five per link (15 with the default reminders), and a reminder after a lock handed out a working link with no staff action.

- **Rahul's answers (12 Oct, S16 answers):** reminders go **at any time** (no 09:00–19:00 window), and **starting the HQ stops them** (any answer saved), not only submitting. Both over the recommendation.
- **Jobs are one function, `jobs.Runner.RunDue(ctx, now)`** (`internal/jobs`), with no server memory or disk (Lambda-ready for S17). **One `followup` job per episode** (`jobs` table), rescheduled to its next due time. Due rows are **claimed one at a time with `FOR UPDATE SKIP LOCKED`, which moves the row's `run_at` on by a 10-minute lease**, so nothing stays locked while a job runs. **Reason:** an earlier version held the row lock for the whole job and deadlocked when several runners shared a small connection pool (found by the four-runners test).
- **The decision is a pure function, `jobs.Due(followup, schedule, now)`:** reminders on the hospital's `reminders.days` (2, 5) while the patient hasn't started; **"not responding" once on `reminders.notRespondingDay` (7) if the HQ isn't sent, started or not** (EPI-02: "no submit"); nothing after submit or without an invite; suspended trust or hospital → nothing, look again hourly; **missed runs send only the latest reminder, once**. **Day n is the invite's local time n calendar days later in the hospital's zone.** Days count from the **first invite that reached the patient** (`episodes.invited_at`); a Resend doesn't restart them.
- **No double sending:** a reminder is counted on the episode (`CountReminder`, compare-and-set) **before** it's sent; a failed send is noted and not retried.
- **"Started" includes answers staff enter on the patient's behalf** (PAT-09).
- **A reminder sends a new link and the patient's earlier links keep working** (a Resend still revokes them). **Reason:** the patient may tap the original invite after the reminder, and a reminder mustn't end an open session; only a token's hash is stored, so the old link can't be resent.
- **The sending moved to `internal/invite`** (`Sender.Send`, kinds First/Again/Reminder), shared by the API and the jobs; reminders use S10's reminder templates. **The invite itself is still sent in the Create request** (not moved to a job; pending.md).
- **The local timer:** `cmd/api` (`make dev`) runs the jobs every minute (`Runner.Every`/`Tick`); **`JOBS_TIMER=false`** turns it off (`internal/config`). staff-api and patient-api never run it.
- **Testers' controls, `MESSAGING=capture` only (no sign-in, like the captured messages):** `POST /api/qa/jobs/run {asOf}`, `GET /api/qa/jobs`, `PUT /api/qa/jobs/clock {offsetMinutes}` (the timer's clock ahead by 0–90 days, in `qa_jobs_clock`; **`make seed` sets it back**), and the page **`/qa/jobs`**.
- **The episode shows a red "Not responding" badge** until the HQ is sent; General notes written by the jobs show **"Automatic"** (`episode_events.automatic`). **The jobs write no audit rows** (not a person's view or change; pending.md).
- **Details:** [S16 build notes](sessions/S16-jobs-reminders/build-notes.md).

### 13 Oct 2026: S15, patient accounts across trusts, sign-in links and the home (builder, automatic run; test report 1: 23 passed, 1 blocked; test report 2: 27 passed; tested 13 Oct, test report 3 all passed; verification 1's fix retested, test report 4 all passed; for re-verification)

- **Rahul confirmed (13 Oct, S15 answers 3–5):** matching by date of birth + contact; sign-in for returning patients only; a patient's contact change goes to every trust's record and the old contact is told; verification links last 24 hours.
- **Accepted risk (Rahul, 13 Oct, S15 answers 10, after verification 1's finding 1):** someone who shares a contact **and** a date of birth with an account holder but hasn't opened their own invite yet (e.g. a twin whose record isn't joined) can use a sign-in link on the shared phone or inbox to sign in to the **other** person's account: the name step is asked only when two or more accounts match. **Sign-in is not changed.** **Reason (Rahul):** "the twin use case is a very rare scenario; let's not mess up other things because of a 0.00001% chance." It needs the same date of birth and access to the shared phone or inbox (which already receives the other person's invite). In pending.md.
- **"← Your questionnaires" saves the answer just typed before it leaves** (S15 verification 1, finding 2), like Sign out and the on-behalf Episode link; if the save is refused it stays, with "Not saved".
- **The surname counts too** (**Rahul, 13 Oct, S15 answers 8**, after test report 2 found two people with the same first name, birthday and phone but different surnames merged): a record joins an account only when the **date of birth, the mobile or email, the first name and the surname** match, each ignoring case and spaces. A changed or mistyped surname keeps a separate account (fails safe). When several accounts share a sign-in link's contact and the date of birth, the link asks for the **first name and surname** (409 `code: "name"`, not a try; a wrong name is a try). Migration 00015 unjoined records merged under another surname. **Supersedes the first-name-only rule below.**
- **Wording (S15 answers 9):** the home greets by a capitalised first name; a sign-in link to a contact changed since it was sent is "expired", not a wrong date.
- ~~**Twins: the first name counts too**~~ *Superseded 13 Oct by the surname rule above (S15 answers 8).* (**Rahul, 13 Oct, S15 answers 6**, after test report 1 found twins on a parent's phone merged into one account). A record joins an account only when the **date of birth, the mobile or email, and the first name** (ignoring case and spaces: the SQL function `name_key`) match, at the invite, at sign-in and in the sweep. Another spelling stays unjoined and uses its own invite links (fails safe). When twins share the contact a sign-in link asks for the first name too (409 `code: "first_name"`, not a try). **Each home card says whose questionnaire it is.** Migration 00014 unjoined records already merged under another first name.
- **Rahul, 13 Oct (S15 answers 7), all five built:** adding a contact where there was none tells the existing contacts (as a change does); each contact box takes only its own kind; a record that joins later takes the account's contacts it lacks (never replaces one); an `account.join` audit row whenever a record joins an account; emails must be plain ASCII, at most 254 characters with a local part of at most 64 (staff-typed ones too).
- **Testers reset the rate limits themselves:** `DELETE /api/qa/rate-limits` and **Reset sign-in limits** on `/qa/messages`, in capture mode only (builder, after test report 1: one machine is one IP address, and the tester can't run `make seed`).

- **An account is one person: `patient_accounts` holds their sign-in mobile and email, the date of birth they proved, and (since round 1) their first name's key** (builder, automatic mode; confirmed by Rahul). A trust's record joins the account with **the same date of birth and the same mobile or email** (PAT-07 plus the date of birth), so a couple sharing an email or a parent and child sharing a phone stay two accounts. **Reason:** joining by contact alone would show one person another's questionnaires.
- **Records join at a right date of birth:** an invite's joins its record (making the account from it if none matches), and **also the person's other unjoined records, in any trust, with that date of birth and a contact that just reached them**; a sign-in link's joins the records with its contact and that date. **Reason:** otherwise a second trust's questionnaire wouldn't show on the home until its own invite was opened. Each join is in its trust's audit log (`account.join`).
- **A patient session belongs to the account** (`patient_sessions.account_id`), so it opens every joined record's episodes in every trust; it still ends with the link it was opened with (Sign out, Resend, lock) or 30 minutes idle. A link's expiry governs only opening it.
- **Sign-in links (PAT-06):** `POST /api/p/signin {contact}` (one box: mobile or email), then `/s/<token>` → Continue → date of birth → `/home`. **The link belongs to the contact; the date of birth picks the account.** Works once, within 15 minutes; five wrong dates lock it. **The answer is the same whether an account exists or not**; only accounts get a link (a first-time patient uses their invite).
- **Rate limits (S15 answers 2):** 3 messages per contact per 15 minutes and 10 per IP address per hour, counted in the database (`rate_limit_hits`, Lambda-safe), for sign-in links and contact verification alike; refused requests don't count. **`make seed` clears them.** A mobile outside the deployment's country is refused before counting (PAT-11).
- **The home (`GET /api/p/home`)**: every episode of the account, every trust, newest first, one query, with the hospital's name, questionnaire, procedure and state (to do, in progress, sent); suspended trusts and hospitals left out. **The patient's contacts are shown in part** (`•••123`, `s•••@example.org`), keeping S14's "no identifiers they didn't type".
- **Patients change their own mobile or email (PAT-10, S15 answers 1):** a link (`/v/<token>`, 24 hours) goes to the new contact; confirming it (no session needed) changes **the account and every trust's record**, and **the old contact is told**. Refused if another account born the same day uses that contact. **Reason:** S13 kept silent links from editing records and named PAT-10 as the deliberate way; reminders must reach the new contact.
- **`audited` can write several rows per request**, one per trust and hospital touched (`auditEntry.also`): the home (`home.view`, a row per hospital), joins and contact changes (a row per trust).
- **Behind AWS, the rate limit's client IP must be the patient's** (S06; pending.md).
- **Details:** [S15 build notes](sessions/S15-patient-home/build-notes.md).

### 13 Oct 2026: S14, patient invites and magic-link sign-in (builder, automatic run; test reports 1–3 all passed; verification 2's fix retested in test report 4: passed, with X-1 skipped by Rahul; verified 13 Oct, verification 3)

- **The patient's link shows nothing by itself** (S14 answers 1). The invite link is `/i/<token>`: **Continue** (a POST, so a link scanner can't use anything) returns only the hospital's name; the **date of birth** then starts a session. **After the check, the HQ has the patient's first name, full name, age (worked out in Go on the hospital's day) and sex** (**confirmed by Rahul 13 Oct**, answers 2: the check has passed, the name reassures them, age and sex drive the questions). Never the date of birth, NHS number, hospital number, mobile, email or record id.
- **Only a link token's SHA-256 is stored** (`login_links`); `episodes.patient_token` and `/p/:token` are gone. **Five wrong dates of birth lock a link; the right date resets the count.** **A resend makes a new link and revokes the episode's older ones** (which also clears a lock: PAT-05's "ask for a new one").
- **Invite links have no expiry date until C3** (**Rahul 13 Oct**, answers 3): they work while the episode exists; when C3 adds statuses, closing an episode ends its links.
- **Patient sessions are held in the database** (**Rahul 13 Oct**, answers 4, after test report 1 found a copied cookie still worked after Sign out): a `patient_sessions` row per right date of birth, tied to the link it was opened with. **Sign out, a resend (link revoked) or a lock (link locked) ends it at once**, and so do 30 minutes without a request (`last_seen_at`). One query per patient request checks and touches the row (Lambda-safe: no server memory). **The cookie (`poised_patient`, HttpOnly, SameSite=Strict, Path=/api/p) names only the session, signed; never the patient's record.**
- **An invite's link replaces the old one only once a message has gone** (S14 verification 1): the messages are built, the new link stored, the messages sent; then, with the episode's row locked (`FOR UPDATE`), the links older than the new one are revoked, or, if nothing went, the new link is. A failed Resend leaves the patient's working link and session alone, "Last sent" stays truthful, and two Resends at once leave only the newer link working.
- **`MESSAGING` must be set explicitly with `CONFIG_STRICT=true`** (S14 verification 1): `capture` serves the unauthenticated `GET /api/qa/messages`, so an AWS stack opts in to it, as to `DEV_LOGIN`; only local dev defaults to it.
- **Leaving the patient's form never drops the answer just typed** (S14 verification 2): **Sign out** and the on-behalf form's **← Episode** link first send any change waiting for its 600 ms autosave (and text answers count as typed: `textUpdateMode = "onTyping"`); if that save fails, Sign out's card shows "Not saved" and the on-behalf form stays with the save's message. Leaving the set any other way (Back) sends the waiting save instead of cancelling it.
- **Skipped for now: the patient's browser Back or a reload within ~0.6 s of typing loses that last input** (Rahul, 13 Oct, S14 answers 5, after test report 4's X-1: an edge case). Logged in pending.md with the fix (send the waiting save on `pagehide` with a `keepalive` fetch). S14 is verified and committed as is.
- **A save or Send refused because the session ended says what was lost** (S14 verification 1, "nothing may break silently"): the signed-out card names the section whose latest change wasn't saved, or says the answers weren't sent, and how to get back in.
- **Every `/api/p` response is `Cache-Control: no-store`**, and **the web app's page has `<meta name="referrer" content="no-referrer">`** so the link's code never leaves in a Referer (answers 4). F4's hosting should send a `Referrer-Policy: no-referrer` header too.
- **Messaging:** `Deps.SMS` and `Deps.Email` (`internal/messaging`): `Capture` stores in `sent_messages` (**`MESSAGING=capture`, the default and only mode until S17**), `Recorder` is the test fake. `GET /api/qa/messages?to=` and the **captured-messages page `/qa/messages`** (no sign-in) read them. Creating an episode sends the invite (SMS and/or email, the hospital's S10 templates); what went, and what didn't, is a General notes entry; a failed send never fails the Create. **The default invitation SMS is PAT-03's wording.** **PAT-11:** a text goes only to a number with the deployment's country calling code.
- **Staff can fill in the HQ on the patient's behalf** (PAT-09, `…/episodes/{eid}/patient-form`): the answers are the patient's, with `updated_by` = the staff member ("entered by", sticky per Question Set), and `episodes.patient_submitted_by`.
- **Details:** [S14 build notes](sessions/S14-patient-invites/build-notes.md).

### 13 Oct 2026: S13, patient records (builder, automatic run; tested 13 Oct, test report 3 all passed; verified 13 Oct, verification 1)

- **A patient record is the trust's, identified by `national_id` + `national_id_type`** (A-20, S13 answers 1), unique per trust when set. **The scheme is a per-deployment setting, `NATIONAL_ID_TYPE`** (`internal/config`; local default `nhs`), validated by `internal/nationalid` (only the NHS number's Modulus 11 check exists). `GET /api/config` returns `nationalId: {type, label}`, so screens say "NHS number" without a literal. **Reason:** A-20 (another country's identifier is a new validator plus config).
- **The hospital number is on the episode** (`episodes.hospital_number`, PAT-01b), each hospital's own label; the migration copied it from the patient.
- **Mobiles are stored in E.164**, read with `github.com/nyaruka/phonenumbers` (**kept, Rahul 13 Oct**, S13 answers 4: it keeps a new country config-only, where hand-written parsing would end up UK-only) (a number without a country code is the deployment's `PHONE_COUNTRY`). Only the number's length for its country is checked, so Ofcom's made-up 07700 900xxx numbers pass; "mobiles in the deployment's country only" (PAT-11) is checked when sending (S14). Emails are stored in lower case.
- **The New episode page (`…/episodes/new`) replaced the drawer.** It searches **this hospital's patients only** (at least one episode here; S13 answers 3): `GET …/patients?q=&dob=` by NHS number (exact), hospital number here (exact) or surname prefix, needing 3 characters (or 1 with a date of birth), at most 20 results (name, date of birth, NHS number, hospital number; never contacts). `POST …/patients` is gone: a patient is created with their first episode (`POST …/episodes` with `patientId` of this hospital's patient, or typed `patient` details).
- **Matching typed details** (`patient.Decide`; decisions 11 Oct and S13 answers 2): the NHS number with the same date of birth and surname → **linked silently**; with another date of birth or surname → **409 "mismatch"**, no stored values, nothing written. Without a known NHS number: the same first name, surname and date of birth **and** the same email or mobile → linked silently; the same name and date of birth otherwise → **409 "possible duplicate"**, which lists only **this hospital's** matches ("Use this record") and never one known only elsewhere, and **Create anyway** (`createAnyway`) makes a new record.
- **A silent link never edits the trust's record** (builder; **confirmed by Rahul 13 Oct**, S13 answers 5): what staff typed isn't written over its first name or contacts, and the pages show the stored record. **Reason:** a link mustn't silently change someone else's data; updating contacts is a separate, deliberate action (patients: S15, PAT-10).
- **After a link, the episode and patient pages show the trust's record** (builder, following the S08 answer that a hospital's staff see the trust's patient record): nothing is shown **before** the episode exists (Create returns only the episode id), and other hospitals' episodes and hospital numbers are never shown.
- **The Episode card's hospital number follows the chosen patient** (S13 test report 1): choosing a patient fills in their newest number here (from the search or from their patient page), and **Change patient** empties it, so a new patient's episode never carries the previous one's number.
- **A patient page, `…/patients/:pid`** (`GET …/patients/{pid}`, audited `patient.view`): the trust's record and the patient's **episodes at this hospital only**; 404 for a patient with no episode here.
- **Details:** [S13 build notes](sessions/S13-patient-records/build-notes.md).

### 13 Oct 2026: S11, the audit log (builder, automatic run; tested 13 Oct; verification 1's fixes retested, test report 3 all passed; verified 13 Oct, verification 2)

- **One `audit_log` row per request that reads or changes patient data**, list screens included (Rahul, 12 Oct, S11 answers 1): when, trust, hospital (NULL on a trust route), actor (`staff` or `patient`), user, action (e.g. `episode.view`), the **route pattern** (never the path: the patient's path holds their link's token), the HTTP status, and the IDs of the patients and episodes touched. **No patient values**; names are read when the log is read. List screens record every patient and episode they showed, so a patient filter also finds the lists that showed them.
- **Written by Go middleware, `audited(action, handler)`** (`internal/httpapi/audit.go`), inside `requireHospital`/`requireOrg`. Handlers note records with `auditOf(r).touched(patient, episode)`; `loadEpisode` and `loadByToken` do it for every per-episode and patient-link route. **A new patient-data route must be wrapped in `audited` in `router.go`**, with an integration case in `TestAuditRowsWritten`.
- **No row, no data:** the response is held until its row is written; if the insert fails the caller gets a 500 and nothing else (a change already saved stays saved). **Reason:** STF-06 says every view is logged; a view that can't be logged mustn't happen.
- **Only requests that passed the sign-in and membership checks are logged**, each with its status, so a probe for another hospital's episode shows as "Refused (404)". Refusals before that, and unknown patient links, write nothing (no trust the caller belongs to). **The patient's own link is logged** with the patient as actor.
- **Append-only** (NFR-06): a trigger refuses UPDATE, DELETE and TRUNCATE; foreign keys don't cascade. **Nothing is deleted for now** (S11 answers 2); removing rows past the trust's retention period will need a deliberate change to that trigger.
- **`GET /api/o/{oid}/audit`**, for whole-trust admins only (as Staff and Settings): filters `user` (an id, or `patient`), `from`/`to` (exact times; the web app sends the browser's midnights, so no zone is in the code), `patient` (name in either order, hospital number or record id, the trust's own patients only). The screen shows the newest 500; **`?format=csv`** exports every match, times in the browser's zone (`tz`, else the deployment's), with formula-looking cells defused. **Reading and exporting the log are logged too** (AUD-01: exports are recorded).
- **The Audit screen gets at most ten patients (named) and ten episode ids per row, plus their counts**; the CSV has them all (S11 verification 1). **Reason:** a list screen's row touches every patient in the trust, and naming them all made the page 4 MB at 337 patients, past Lambda's 6 MB response limit at about 600.
- **A patient-filtered view or export of the log is recorded against the patients it matched** (S11 verification 1); unfiltered views name nobody. **Reason:** looking up a patient's history reads their data (STF-06).
- **A refused export is logged as an export** ("Exported the audit log", with its 400), not as a view (S11 test report 2): the action comes from what was asked for, before the filters are checked.
- **In `make dev`, most views are logged twice**, because React's StrictMode runs each page's first load twice in development; production loads once.
- **Details:** [S11 build notes](sessions/S11-audit-log/build-notes.md).

### 13 Oct 2026: S10, the superadmin console, trusts, hospitals and settings (builder, automatic run; tested 13 Oct, test report 2 all passed; verification 1's fixes retested, test report 3 all passed; for re-verification)

- **Settings are one Go package, `internal/settings`:** `Defs` lists every ORG-04 setting (label, group, level, kind, default, limits); `Effective(platform, org, hospital)` resolves platform default → trust → hospital, taking a hospital's value only for settings a hospital may override. Values are stored as flat JSON objects in `orgs.settings` / `hospitals.settings`; a missing key is "not set here". **Every ORG-04 setting exists now** (Rahul, 12 Oct, S10 answers 2), though most are read only by later sessions.
  - **Defaults:** retention 8 years, cross-trust pre-fill off; assessments, files and observations on, PROMs and the three licensed instruments off; reminders on days 2 and 5, "not responding" on day 7; archive 30 days after discharge or after 6 months without activity; default texts for "what happens next" and four patient message templates (invitation and reminder, by text and email). Templates may use only `{{firstName}}`, `{{hospital}}`, `{{link}}`, and must include `{{link}}`.
  - **The web app has no list of settings:** the Settings screen draws one field per *kind* from the definitions Go sends.
- **The opt-ins (feature switches and licensed instruments) are set only by the platform admin** (PRM-08: they can be sold as add-ons). Trust admins see them on Settings; the API answers 403 if they try.
- **Only whole-trust admins see and change the trust's Settings** (`GET/PATCH /api/o/{oid}/settings`), as for Staff (S09).
- **The trust's contact (name, email, phone) is for Poised only** (`orgs.contact_*`). The patients' phone and email are the `contact.*` settings: the trust's default, which a hospital overrides. **The logo is the `branding.logoUrl` setting** (an http(s) address now; an upload in C8).
- **Suspension is enforced** (ORG-03): suspended trusts and hospitals drop out of every membership query, so a signed-in member's next request is 404 and `/api/me` leaves them out. **Sign-in is refused** (403) only when *all* of someone's memberships are suspended (S12's Cognito sign-in must check `SignInState` too). **The patient's link is closed** (403) while its trust or hospital is suspended. A suspended hospital's episodes leave "All hospitals". Nothing is deleted.
- **`GET /api/me` lists a trust that has no hospitals yet** (`hospitals: []`), and the start page explains that the platform admin adds them (S08 verification follow-up).
- **A platform admin can always sign in**, even when every trust they're staff of is suspended, so they can reach the console to re-activate it (S10 verification 1). The suspended trusts still stay out of their `/api/me` and every trust and hospital route. S12's Cognito sign-in must use the same check (`signInAllowed`).
- **A trust whose hospitals are all suspended is treated like a suspended trust for its staff:** it's left out of `/api/me`, and someone with no other usable access can't sign in. Only a trust with **no hospitals yet** is listed with `hospitals: []` (S10 verification 1).
- **The console's routes** (`/api/admin/…`, platform admins only, re-read on every request; others 403): list/create trusts (with the first admin invited by S09's invite, now `inviteTo` in `staff.go`), view a trust, add hospitals, `PATCH` a trust or hospital (status, opt-ins). Two small routes beyond the brief: `POST /api/admin/orgs/{oid}/admins` (re-invite an expired first admin, or recover a trust without a working admin) and `GET /api/admin/opt-ins` (the New trust form's checkboxes).
- **Codes** are 2–12 letters, digits or hyphens, kept in capitals, unique whatever their case; **hospital names** are unique within a trust; a hospital's **time zone** is chosen from the browser's IANA list, with the deployment's as the default (A-20: no zone in the code).
- **`cmd/platform-admin add <email> [name]`** / `make platform-admin EMAIL=…` adds a superadmin (A-21): the account if new (Cognito too), and the `platform_admins` row. Its test uses the apitest database harness, a stated exception to "integration tests are API → database only", because the command has no API.
- **The platform admin edits a trust's and a hospital's details at any time** (Rahul, 13 Oct, S10 answers 3): name, code, address, contact, logo address and time zone, through the same `PATCH` routes as status and opt-ins; only the fields sent change. The trust's own admins can't.
- **Opt-ins are the platform admin's only** (Rahul, 13 Oct, S10 answers 4: "opt-ins are what we sell; we set them from the agreed pricing and features"). Confirms the builder's choice.
- **`make seed` puts the demo trusts and hospitals back to how they were seeded** each run: active, their names, codes, contacts and addresses, the deployment's time zone and Poised's default settings, so every test round starts clean.
- **Switching hospital from the header keeps Staff and Settings wherever the user manages the target trust**, not only within the same trust (`switchPath`, S10 test report 1).
- **A change's message is shown where the change was made** (beside Save, or by the table changed), not at the top of a long page (S10 test report 1, F2).
- **Details:** [S10 build notes](sessions/S10-superadmin-console/build-notes.md).

### 13 Oct 2026: S09, staff invites, roles and removing access (builder, automatic run; verified 13 Oct)

- **Only a trust's whole-trust admins manage its staff** (`GET/POST/PATCH/DELETE /api/o/{oid}/staff…`). An admin of one hospital gets 403, like a clinician or super clinician; non-members get 404. **Reason:** Rahul's S08 rule that only whole-trust staff change trust-level things, and these are trust routes. The web app shows **Staff** only to them (`canManageStaff` in `apps/web/src/lib/auth.tsx`).
- ~~**One membership per person per trust.**~~ *Superseded 13 Oct by Rahul's answer below.*
- **A person can hold several memberships in one trust** (Rahul, 13 Oct, S09 answers; STF-02 "a role in each"): the whole trust and/or some of its hospitals, each with its own role, e.g. clinician at A1 and A2 but not A3.
  - **Routes:** `PATCH/DELETE /api/o/{oid}/staff/{uid}/access/{scope}` change or remove **one** membership, where `{scope}` is `trust` or a hospital id (PATCH body `{hospitalId|null, role}`, both required: it can move the membership and/or change its role; moving onto a scope they already hold is 409). `DELETE /api/o/{oid}/staff/{uid}` removes all of their memberships in that trust (the account and invite rows stay). The person-level PATCH was dropped.
  - **Inviting** someone already in the trust to a scope they don't hold **adds** that membership; to a scope they hold is 409 ("already has that access") unless their account is still waiting for its first sign-in, when it resends with that role.
  - **`GET …/staff`** returns one row per person with `access: [{hospitalId, hospitalName, role}]`, the whole trust first. The Staff screen shows each access on its own line with **Change** and **Remove**, and per person **Add access**, **Resend invite** and **Remove from trust**.
- **The membership is added when the invite is made. The 7-day expiry is the deadline for a new account's first sign-in**, matching Cognito's temporary password (AdminCreateUser, 7 days, RESEND when expired).
  - An account is "waiting" while it has an invite with no `accepted_at`. Its first sign-in accepts them all, unless every one has expired: then sign-in is **403 "Your invitation has expired…"** (the dev login now; S12's Cognito sign-in must call the same `checkInvites`).
  - Inviting an account that has signed in or was seeded only adds the membership (STF-02); its invite row is accepted at once and Cognito isn't called.
  - Inviting a waiting account again (from this trust or another) adds that access here (or takes the new role where they already hold it), keeps their other access, opens a new 7-day invite and calls `ResendInvite`: the Staff screen's **Resend invite**.
- **The last whole-trust admin can't be removed, demoted or narrowed to one hospital** (409). **Reason:** otherwise a trust could lock itself out until the superadmin (S10) steps in.
- **Emails are unique whatever their case** (migration 00007: `users_email_key` is a unique index on `lower(email)`); new accounts are stored in lower case. **Reason:** STF-02 (never a second account).
- **The invite takes an optional name;** without one, the email is the account's name until S12 knows better.
- **`httpapi.Deps` gained `Cognito` (`internal/cognito.Client`: `CreateUser`, `ResendInvite`) and `Clock` (`internal/clock`).** `cognito.Local` (the local servers) only logs; `cognito.Recorder` and `clock.Fake` are the test fakes, on every `apitest` client (`c.Cognito`, `c.Clock`). `Cognito` is required (a missing one panics at start-up); a nil `Clock` is the system clock. The session token's expiry still uses the system clock.
- **The Cognito call is the last step inside the invite's transaction,** so its failure rolls everything back (500).
- **Testing two signed-in people in one browser: `http://tester.localhost:3000`** reaches the same dev server and keeps its own cookie (found by the S09 tester). `http://[::1]:3000` works too, but Claude in Chrome refuses to open it; `127.0.0.1` doesn't answer (Vite listens on the IPv6 loopback only).
- **Dialogs that collect input start afresh each time they open** (S09 test report 1, F-1: the Invite dialog kept the last access and role, so the next person could get "Whole trust · Admin" unnoticed). The Staff page remounts its dialog's form with a `key` bumped on every open.
- **Rahul confirmed (13 Oct)** the other S09 choices: only whole-trust admins manage staff; access starts at the invite, with 7 days for the first sign-in; the last whole-trust admin is protected.
- **Details:** [S09 build notes](sessions/S09-staff-invites/build-notes.md).

### 12 Oct 2026: S08, trusts, hospitals and the role ladder (builder, automatic run; for verification)

- **Every staff route is under `/api/o/{oid}/h/{hid}/…`**, plus one trust route, `GET /api/o/{oid}/episodes` ("All hospitals", STF-03). The web app mirrors it: `/o/:orgId/h/:hospitalId/…`, and `/` is the hospital picker.
  - **Reason:** keeping the hospital in every URL meant the existing per-hospital queries and screens changed only by their prefix, and the middleware (`requireHospital`) can check the trust, the hospital and the role in one query. The plan's `/api/o/{oid}/…` shape is kept; C2's `/api/h/{hid}/…` routes become `/api/o/{oid}/h/{hid}/…`.
  - **Non-members get 404, not 403**, including a hospital-scoped user at another hospital of their trust, and someone whose membership was just removed. C1's "removed membership → 403" is a 404 here, matching NFR-04 (trusts and hospitals can't be probed).
- **Content belongs to the trust** (`questionnaires.org_id`, `option_lists.org_id`; `hospital_id` NULL = every hospital of the trust, as the brief says). Everything created so far, and everything created now, is the trust's. A row with a `hospital_id` is shown only at that hospital (tested), but nothing creates one yet. Draft names and option-list names are unique per trust.
  - ~~Open for Rahul: whether a *hospital-scoped* super clinician may edit the trust's shared questionnaires. As built, yes.~~ *Superseded 12 Oct by Rahul's answer below.*
- **Only whole-trust super clinicians and admins change the trust's questionnaires and option lists** (Rahul, 12 Oct, S08 answers 5; the recommendation had been "yes, as built"). A super clinician or admin of one hospital only can see them but not create, edit, publish, version or delete them; they can change only content that is their hospital's own (none is created yet). Deleting a draft takes its creator (with that right) or a whole-trust admin. The API checks it (`canChange` in `internal/httpapi/middleware.go`, from the caller's whole-trust role) and the web app mirrors it (`canChange` in `apps/web/src/lib/auth.tsx`). The seed adds **Sue Super**, a super clinician of Hospital A1 only, to show it.
- **Outputs are normalised when read** (`normalizeOutput` in `packages/clinical/src/properties.ts`, S08 round 3): a saved output may lack `codes` or its note's `category` (the e2e fixtures, older content), so every reader gets `codes: []` and `category: ""`. A note without a category is written `Note: …` in test cases. **Reason:** two test rounds found crashes from the same missing field in different places; one normaliser at the source fixes all readers.
- **Switching hospital from the header keeps the section** (Episodes stays Episodes, Questionnaires stays Questionnaires), after S08 test report 1. Elsewhere it goes to the role's start page.
- **Patient records belong to the trust** (`patients.org_id`; `hospital_id` dropped), as answered on 12 Oct. Each hospital lists all the trust's patient records when creating an episode, but sees only its own episodes. `hospital_number` stays on the patient until S13 moves it to the episode (PAT-01b).
- **Everyone in a hospital is at least a clinician**, so the episode routes have no role check, and their "wrong role" integration case became "a clinician at the trust's other hospital gets 404". Authoring, publishing and new versions need super clinician; deleting someone else's draft needs admin.
- **`hospitals.timezone` is nullable: NULL means the deployment's `DEFAULT_TIME_ZONE`** (A-20). `GET /api/me` returns each hospital's effective zone. Screens still show times in the browser's zone; reminders (S16) are the first to use it.
  - **Reason:** a migration can't know the deployment's zone, and the seed and migrations can't hold a zone literal (the A-20 guard test).
- **Migration 00006 carries existing data over:** each old hospital becomes the only hospital of a trust of its own; roles map as agreed (author/reviewer/publisher → super clinician, hospital_admin → admin, viewer/clinician → clinician, keeping the highest). **`make seed` then adopts** the trust holding Hospital A (renamed Hospital A1) as Trust A, and Hospital B's as Trust B, so HJE Full HQ and other local data stay. On a fresh database the trusts get fixed ids.
- **Seed users:** Ada Admin (Trust A admin), Alex Author (Trust A super clinician), Cara Clinician (A1 only), **Val Clinician** (A2 only; was Val Viewer), Bea Author (Trust B super clinician), **Max Multi** (clinician at A2 and Trust B's admin: the two-trust user), **Sam Superadmin** (`platform_admins`, no trust). Every seed run resets the demo users' memberships.
- **`GET /api/me` is `{user, platformAdmin, trusts: [{id, name, code, role, hospitals: [{id, name, timeZone, role}]}]}`.** A trust's `role` is the trust-wide one (null for hospital-only members); a hospital's is the higher of trust-wide and hospital roles. The role ladder is `internal/role` in Go and `atLeast` in `apps/web/src/lib/auth.tsx`.
- **The fake-querier route tests were deleted** (`httpapi_test.go`, `versions_test.go`, `validation_test.go`, `optionlists_test.go`, most of `episodes_test.go`): every route moved, and each already had API → database tests (testing rule 4). The input checks stay as unit tests.
- **Suspended trusts and hospitals** (`status`) are stored but not enforced; S10 does that.
- **Details:** [S08 build notes](sessions/S08-trusts-permissions/build-notes.md).

### 12 Oct 2026: S05, per-country config and the router split (builder, automatic run)

- **`internal/config` is the only home for per-country values** (A-20). It reads `APP_URL`, `DEFAULT_TIME_ZONE`, `DEFAULT_LOCALE` and `PHONE_COUNTRY` from the environment.
  - **Locally,** a missing one falls back to the UK.
  - **With `CONFIG_STRICT=true`** (AWS, from S06), a missing one stops start-up, and one error names them all. A bad value (an unknown zone, `en_GB`, `gb`) stops start-up in both modes.
  - **A guard test** (`internal/config/literals_test.go`) fails on a locale, IANA zone or AWS region literal in `apps/api`, `apps/web/src` or `packages/clinical/src` (tests and comments aside).
  - **Reason:** A-20 rule 2, enforced by a test rather than by review.
- **The time-zone database is built into the Go binary** (`time/tzdata`). **Reason:** a zone mustn't depend on what the host (Lambda's base image) has installed.
- **The dev login, `/api/dev/users` included, exists only when `DEV_LOGIN=true`.** `make dev` and `make staff-api` set it; nothing else does. **Reason:** F3 Step 1. The user list is part of the stub and lists everyone.
- **`GET /api/config` returns only `{locale, timeZone}`.** It needs no sign-in, and both routers serve it. **Reason:** the sign-in page and the patient's link need it first, and nothing secret or internal (web address, phone country) needs to reach the browser yet.
- **The web app loads `/api/config` once, before the first render** (`apps/web/src/main.tsx`, `src/lib/config.ts`), and every date goes through `src/lib/format.ts`.
  - If the fetch fails, it renders anyway with the browser's locale and logs a console error. The pages show their own "can't reach the server" errors.
  - **Times are still shown in the browser's time zone;** only the locale comes from config. S08's hospital time zones can decide which zone staff screens use.
- **`httpapi.Deps` is `{Pool, Config}`.** The token secret comes from the config, so there's one source for every setting.
- **Routers:** `NewStaffRouter` and `NewPatientRouter` run one each (`cmd/staff-api`, `cmd/patient-api`, through `internal/serve`). `NewRouter` mounts both for `make dev` (`cmd/api`) and the tests.
  - A route a router doesn't serve gets Go's plain-text 404. **Reason:** a JSON catch-all would also turn every wrong-method 405 into a 404.
- **`make patient-api` / `make staff-api` (`ADDR`, default `:8081`)** run one part alone beside `make dev`. Point a second Vite at it with `API_URL=http://localhost:8081 npm run dev -w apps/web -- --port 3001`.
- **Tests:** `apitest.NewWith(t, Options{Router, Env})` starts a test server with another router or environment, through the real `config.Load`.
- ~~**`CONFIG_STRICT=true` doesn't refuse `DEV_LOGIN=true`** (S05 verification). **Reason:** the QA environment on AWS runs strict *and* needs the dev login (F4); the guard against the dev login in Training or Production is F4's CDK synth check.~~ *Superseded 14 Oct by S12: QA signs staff in with Cognito, so strict now refuses DEV_LOGIN.*
- **Accepted after testing (report 1):** `DEFAULT_LOCALE` is checked only for shape, so a well-formed but unknown tag (`zz-ZZ`) starts, and the browser quietly uses its own locale. **Reason:** each country's value is set once, in `infra/countries.py` (S06), and Go has no list of locales the browser knows without adding a library. `/api/config` has no `Cache-Control` header; it's fetched once per full page load, which is cheap.

### 12 Oct 2026: answers for the local phase, asked up front by the conductor

Rahul answered every "Ask Rahul first" question for S05–S16 at the start of the first `/run-sessions` run. Each session's full answers are in its `answers.md` (`docs/sessions/<id>-*/answers.md`).
- **Git:** the 12 Oct planning-doc changes (skills, plans, briefs, S17) were **left uncommitted** at the start of the run. Each verifier commits its own session's files. Where a file holds both (e.g. `docs/plans/README.md`), the planning changes go into that session's docs commit.
- **S05: dates use the locale from `GET /api/config`,** not a hardcoded `en-GB`. **Reason:** it removes a UK assumption (A-20).
- **S08:**
  - **a time zone per hospital** (A-20). **Reason:** Canada, the US and Australia span several zones.
  - **Roles map** as author/reviewer/publisher → super clinician, hospital_admin → admin, viewer and clinician → clinician, with a reseed.
  - **The `dev` branch (`557be2c`) is ignored entirely.** Builders don't read or reuse it.
  - **A hospital-scoped user sees the trust's patient record** (name, date of birth, contacts), but only their own hospital's episodes.
- **S10:**
  - **a logo URL field now,** replaced by an upload in C8;
  - **all of ORG-04's settings are built now** (trust-only and hospital-overridable), even ones nothing reads until later sessions. This widens the brief at Rahul's choice; the recommendation was only what's used now.
- **S11: one audit row per request** that reads or changes patient data, list screens included. **Nothing is deleted for now.**
- **S13:**
  - **`national_id` + `national_id_type`** (A-20);
  - **patient search** as in C2's "New episode page" design (confirmed);
  - **duplicate matching uses email and mobile too.** On Create:
    - the same first name, surname, date of birth **and** the same email or mobile → link silently to the trust's record, as with a matching NHS number;
    - the same name and date of birth with a different or missing contact → a warning plus "Create anyway". Nothing about the other record is shown.
  - **Reason (Rahul):** in the incumbent, email is what has helped here, and the NHS number is often empty. Name + date of birth alone was rejected, because two people in a large trust can share both.
- **S14: before the date-of-birth check, the patient API returns only the hospital's name.** After the check, it returns the HQ without the date of birth or any identifier the patient didn't type. This settles the 8 Oct open item ([pending.md](pending.md) §3).
- **S15:**
  - **patients can update their own email or mobile now (PAT-10),** verified before use. This widens the brief at Rahul's choice.
  - **Sign-in links are rate-limited** to 3 per contact per 15 minutes and 10 per IP address per hour.
- **S16:**
  - **reminders are sent at any time,** with no 09:00–19:00 window;
  - **starting the HQ stops reminders,** not only submitting it.
  - Both are Rahul's choice over the recommendation.

### 12 Oct 2026: local first, and automatic session runs (session ae16fe2f)

- **Local only until the first demo or customer.** No AWS for now. **Reason:** nothing needs AWS until someone outside Rahul's laptop must use the app, and building locally lets automatic runs go without AWS stops.
  - **This reverses the 2 Oct order** (F3–F4 before C1). The cost is that the AWS hosting setup and its near-£0 idle cost are proven later.
  - **The local phase:** S04, S05, S08–S11, S13–S16.
  - **The AWS phase**, later and with Rahul there: S06 (it now also takes the Lambda half of F3), S07, S12, and a new **S17** (jobs Lambda, EventBridge schedule, real SES/SMS).
  - **Details:** [sessions/README.md](sessions/README.md).
- **Stand-ins for the AWS pieces:**
  - **email and SMS:** capture mode, with a captured-messages page;
  - **staff sign-in:** the dev login instead of Cognito;
  - **files:** MinIO instead of S3 (C8);
  - **scheduled jobs:** a timer in the local server instead of EventBridge.
- **Write the code as if it already runs on Lambda,** so the AWS phase is wiring, not a rewrite:
  - jobs are one function, `jobs.RunDue(ctx, now)`;
  - no state in the server's memory;
  - no reliance on local disk;
  - files go through presigned URLs.
- **Docker is unchanged:** only Postgres runs in it (later MinIO too). The API, web and jobs run on the Mac with `make dev`. Rahul asked about dockerising everything. It was kept as is (the 1 Oct decision) for fast feedback, and because Docker is unreliable on his Mac (§4).
- **Automatic runs: a conductor session (`/run-sessions`).**
  - **What it does:** for each session in the run order, it runs:
    1. a builder agent;
    2. a new tester agent for every test round, with the reports going back to the same builder;
    3. a verifier agent;
    4. a local commit.
  - **What it handles:**
    - it asks every brief's questions up front;
    - it restarts `make dev` before each test round, because `make dev` doesn't reload Go;
    - it sends phone notifications;
    - it resumes from `docs/sessions/run-state.md`.
  - **Rahul's standing permission (12 Oct):** the verifier commits locally to **`master`** after a Verified verdict, without asking. **Nothing is ever pushed.**
  - **Limits:** at most **4 test reports** and **2 verifications** per session, then it stops and asks.
  - **Testers mark cases their tools can't do** (blocking a network request, the real print dialog) as **hand checks for Rahul**, not failures.
  - **Checked 12 Oct:** an agent started by a session can use Claude in Chrome. It needs `createIfEmpty: true` to get its own tab group.
  - **Rejected:** a scripted workflow, and a shell loop over `claude -p`. Neither can pause to ask Rahul a question and carry on.

### 12 Oct 2026: S04, the frontend on React + Vite

- **The UI is renamed from the old name to "Poised" in S04** (Rahul, 12 Oct). This covers the browser tab title, the hospital header, the login page title (the old name becomes "Poised") and the patient page header. Code comments that cite the incumbent as layout evidence stay.
  - **Reason:** every layout is rewritten in S04 anyway, and it's the only visible change S04 allows.
  - **Details:** [S04 brief](sessions/S04-react-vite/brief.md).
- **Node 22.22 or newer is required** (was 20.9; S04 builder). React Router 8 needs it.
  - **Reason:** React Router 8 is the current major version, and Node 20 has been end-of-life since April 2026. F4's build images and the `evaluate` Lambda should use Node 22 or newer.
- **Each page's code loads when the page is first opened** (React Router's route `lazy`, in `apps/web/src/routes.tsx`; S04 builder).
  - **Reason:** with plain imports, any first page load downloaded every screen (2.3 MB of JavaScript), the editor included on the patient's phone. Next.js had split the code per page by itself. Now the first load is 0.53 MB of JavaScript.
- **Pages are keyed by their URL IDs, and the hospital layout by the hospital** (S04 builder).
  - **Reason:** Next.js started a page afresh when the ID in its URL changed; React Router reuses the component. Keying keeps the old behaviour, so one episode's or hospital's state never lingers on the next.
- **A page whose code can't be downloaded reloads the app once, then shows "Something went wrong" with Reload** (S04, after verification 1). The root route's error screen is `apps/web/src/pages/RouteError.tsx`; a `sessionStorage` timestamp allows at most one automatic reload in 10 seconds.
  - **Reason:** with per-page loading, anyone with the app open across a deploy gets a missing file on the next page they open (and a patient on a patchy signal can too). Next.js recovered with a full page load; React Router's default is a raw error screen with no way out.
- **Details:** [S04 build notes](sessions/S04-react-vite/build-notes.md).

### 12 Oct 2026: S03, the end-to-end journeys (builder's choices, for verification)

- **The patient's journey (J3) runs in WebKit with Playwright's iPhone 13 profile,** not in Chromium at phone size.
  - **Reason:** it's the closer match to a real iPhone (Safari's engine), and F1 already installs WebKit.
  - The `phone` fixture keeps its trace through pytest-playwright's private `_artifacts_recorder`; check it when upgrading pytest-playwright.
- **Each journey sets up its own data through the API** (`e2e/support.py`), as the seeded users, with unique names. J4 sends the patient's answers through the patient-link API; J5 also validates and completes the review through the API. Nothing is deleted.
  - **Reason:** journeys must not depend on each other or their order (testing rule 5), and the UI is used only for the journey being tested.
- **No `data-testid` was added.** Everything is found by role or label, apart from three ids that already existed, listed in `e2e/README.md`.
- **`make e2e ARGS=…` passes options to pytest** (e.g. `ARGS=--headed`), and **`make e2e-setup PYTHON=…`** names the Python 3.12+ to use (default `python3.12`).
- **Details:** [S03 build notes](sessions/S03-e2e-journeys/build-notes.md), [e2e/README.md](../e2e/README.md).

### 11 Oct 2026: finding the patient when creating an episode

- **Matching a patient to an existing record is silent, and shows nothing from other hospitals** (Rahul, 11 Oct).
  - **What staff see:** they type the patient's details from the referral, and the server links the episode to the trust's existing record when the identifiers agree.
  - **What staff never see:**
    - which other hospital has seen the patient;
    - the patient's episodes, answers or notes there;
    - any stored value they didn't type.
  - **A mismatch** (same NHS number, different date of birth or name) is reported without showing the stored values.
  - **Other trusts' records are never searched.**
  - **Reason:** privacy, and no sharing of information Hospital A doesn't need. Claude's first proposal showed "last seen at Hospital B" and earlier episodes, and Rahul rejected it.
- **The New episode page is rebuilt in C2,** as a dedicated page. It replaces the drawer and its Existing/New patient tabs (Rahul, 11 Oct).
  - **Reason:** silent matching needs C2's trust-wide records keyed by NHS number.
  - **Staff can search patients, but only their own hospital's** (Rahul, 11 Oct). C2's plan had a trust-wide search, and it's now hospital-scoped.
  - **The search must work with millions of patients:** today's dropdown doesn't.
  - **The design** is in [plans/c2-patients-signin.md](plans/c2-patients-signin.md): server-side search as you type, at most 20 results, and a precise term required. Its details (what counts as "this hospital's patient", the search terms) are Claude's proposal, for C2's build session to confirm with Rahul.


- **The patient's autosave gets the same revision check as the clinician's** (`PUT /api/p/{token}/answers/{cid}`).
  - **Reason:** a patient with the link open on a phone and a laptop loses answers in the same way when the older one saves last, and just as silently. It's the same pattern on the same table.
  - **Details:** [S02a brief](sessions/S02a-answer-revisions/brief.md).
- **S02a also fixes the episode PATCH status write-back.**
  - **The fix:** the UPDATE succeeds only while the status is still the one loaded; otherwise the PATCH gets a 409.
  - **Its own commit,** test-first.
  - **Reason:** it's small and the same idea. It was found by S02's verification (pending.md §1a, and S02's verify.md item 2).
- **S03's J4 gains a two-tab step:** a stale tab's save gets the "changed somewhere else" message.
  - **Reason:** the integration tests prove the 409, but only an end-to-end test can guard the browser's message and Reload.
- **Any 409 on an answers save stops autosaving and offers Reload,** not only a stale revision. That includes "the review is already complete" and the patient's "already sent" (S02a builder; it passed manual testing on 9 Oct).
  - **Reason:** in every case the page is out of date, and Reload shows the truth. The refused change stays on screen, locked, until Reload, so nothing typed vanishes before the user reads why.
- **The patient page doesn't save a section the server already has** (S02a builder, 9 Oct; corrected after S02a's verification the same day). Leaving a section used to save it every time.
  - **"Already has" means what the server accepted, not the page's own copy.** The first version compared with the page's copy, so a failed save was never sent again (verify.md finding 1).
  - **The section list, "Complete" and "Send my answers" go by what the server has,** so a section whose save failed can't look complete or be sent.
  - **And a section with a change that hasn't saved isn't complete either** (corrected again after verification 2, 11 Oct). A section that was already complete, then changed while offline, used to stay Complete, and the HQ could be sent without the change. `isSetReadyToSend` in `packages/clinical` decides it. After a failed save, the section's label says "Not saved".
  - **Reason:** with the revision check, a tab left open on another device would otherwise get the conflict message for doing nothing. Before S02a, it would have overwritten newer answers with stale ones. The clinician page already worked this way.
  - **Details:** [S02a build notes](sessions/S02a-answer-revisions/build-notes.md).
- **Race tests make the race happen in a fixed order with `meanwhile`** (`apps/api/internal/httpapi/cast_integration_test.go`).
  - **How:** the conflicting change holds a row lock until `pg_stat_activity` shows the request waiting, and only then commits.
  - **Reason:** two concurrent HTTP requests would pass or fail by timing. This way it goes through the real API and database, with no fakes.
  - **Use it for any future "between the read and the write" bug.**

### 8 Oct 2026: S02, what the workflow integration tests prove

- **Lost updates on answers are prevented by a revision check, not a lock** (Rahul, 8 Oct). Each answers row gets a revision. A save must send the revision it started from; if someone saved in between, it's a 409 and nothing is written. This is the same pattern as Question Set saves.
  - **Reason:** S02's manual test found that a stale tab's Validate silently overwrote a newer answer (X-1). A per-person lock wouldn't stop one person's two tabs. A lock needs expiry, a "still here" signal and a take-over button, and still needs this check after a lock expires.
  - **Built in session S02a** ([brief](sessions/S02a-answer-revisions/brief.md)), after S02 and before S03.

- **The integration tests prove what Go enforces, not the two workflow rules the browser applies** (Rahul, 8 Oct). Two of F1's "must also cover" items are browser rules:
  - **"Complete review is refused until every set is validated."** The server refuses only when the episode isn't Ready for review. The browser enables the button once every *visible* set is validated, and visibility depends on Question Set conditions, which Go can't evaluate (the key rule in CLAUDE.md).
  - **"The first write copies the patient's answers."** The browser pre-fills the clinician view from the patient's row and sends the full data. The server stores a separate clinician row and leaves the patient's row as it was.
  - **Reason:** S02 makes no behaviour changes beyond the two its brief asked for (the episode PATCH `null` fix and the recover middleware), and the server can't know which sets are visible without evaluating expressions. S03's J4 covers both rules end-to-end. The gap is in [pending.md](pending.md) §1a, for C6 (the `evaluate` Lambda can work out the visible sets).

### 8 Oct 2026: S01, the integration test harness (session a8c9de3a)

All of these are detailed in [sessions/S01-integration-harness/build-notes.md](sessions/S01-integration-harness/build-notes.md) and the F1 Status section.

- **Integration tests: one Postgres database per test, copied from a template.** `apitest.Main` migrates `sj_test_template` with goose (as a library); `apitest.New(t)` copies it (about 0.3 s) and serves the real router over `httptest`.
  - **Reason:** every test starts clean and tests run in parallel, with no clean-up code in the tests.
- **A Postgres advisory lock is held while a test package runs, and leftover `sj_test_…` test databases are dropped at the start.**
  - **Reason:** `go test ./...` runs packages in parallel, and two packages would otherwise drop each other's template. Killed runs would otherwise leave databases filling the disk.
- **`make test-integration` uses `-count=1`, and `make lint` vets with `-tags integration`.**
  - **Reason:** Go's test cache doesn't know the database changed, and untagged vet would skip the integration test files.
- **How the five cases apply where one can't exist** (agreed by Rahul, 8 Oct):
  - for a read route, the "wrong role" case asserts that a viewer **can** read;
  - for codes and categories (reference data shared by every hospital), the "another hospital" case asserts a user in another hospital gets the same results;
  - every refusal also asserts that nothing was written.
- **A bug found by the integration tests is fixed with a unit test of a small pure function, and committed before the route tests.**
  - **Reason:** each commit must pass on its own, and the route-test commit already contains the case that exposed the bug.
  - S01 found two bugs: a 500 on `?page=99999999999` in the questionnaire list, and a crash on a `null` field in a chapter PATCH.

### 7–8 Oct 2026: countries, superadmin and the platform features (session ae16fe2f)

- **Rahul's six platform features are already planned in C1 and C2.** No new plan was needed. The six:
  - superadmin;
  - hospital onboarding;
  - staff and patient invites;
  - permissions;
  - staff in several hospitals;
  - patients in several hospitals.
- **Superadmin: only Rahul, created by hand, with no screen** (A-21).
  - Reason: there will be one or very few, and no screen means nothing to build or attack.
  - A small command creates the Cognito user and the `platform_admins` row. It's run once per environment and country ([plans/c1-trusts-staff.md](plans/c1-trusts-staff.md)).
- **Residency rules usually cover where data is processed and accessed, not only where it's stored.** Rahul expected storage only. Research on 8 Oct covered Canada, the US, the EU, Ireland, Australia and New Zealand ([report](../reports/Health%20data%20residency%20storage%20vs%20processing.md); notes in `research_notes/`). It found:
  - **Storage-only rules exist only in Texas, Florida and France (HDS).**
  - **The EU's GDPR counts remote access from the UK as a transfer.** It's allowed only because of the UK adequacy decision, renewed until Dec 2031.
  - **Some rules cover access, use or processing:** Nova Scotia, Quebec and Alberta; Germany, Italy and Spain; Australian state rules.
  - **Hospital tenders and contracts often add support location,** e.g. an HSE tender's "supported from within the EEA" and Texas Medicaid contracts.
  - **London is lawful with the right contract** under US federal law (HIPAA), and in Ontario, New Zealand and Irish law.
  - **It's research, not legal advice.** A local lawyer confirms the rules before the first contract in a new country.
- **One deployment per country, each at its own web address. Only the UK runs now, and nothing is hardcoded for the UK** (A-20, which supersedes A-19).
  - **How we got there:**
    - 7 Oct: Claude proposed a copy per country. Rahul rejected it as too much to maintain alone.
    - Rahul then proposed code in London with each country's database in that country (the same idea as A-19). The research showed that only helps in Texas, Florida and France.
    - 8 Oct: Rahul agreed to build only the UK, but to make a new country quick to spin up, at its own subdomain.
  - **Why it's little extra maintenance:** one codebase, one build and one pipeline. A fix is one push that deploys every country, and every country's alarms go to one email.
  - **Details:** [saas-requirements.md §13 "Countries"](saas-requirements.md). The groundwork is in F3 (`internal/config`) and in F4:
    - `infra/countries.py`;
    - a CDK test that synthesises a made-up second country;
    - the "add a country" runbook.
  - **Dropped from A-19:**
    - `data_region`;
    - `store.ForOrg`;
    - the control-plane / data-cell split;
    - `account_records`;
    - the jobs loop over regions.
- **The plans are built in work sessions** (8 Oct; [sessions/README.md](sessions/README.md)). F1–F4 and C1–C2 are split into S01–S16, each with a `brief.md`.
  - **Three roles, each in its own Claude session,** run by project skills:
    - **builder** (`/build-session`): builds test-first and writes `test-plan.md`;
    - **tester** (`/manual-test`): a new session for every round, which drives Chrome like a manual tester and never edits code;
    - **verifier** (`/verify-session`): reviews, runs everything, spot-checks, and offers the commits.
  - **The loop:** the builder fixes what each test report finds, until a report says everything passed.
  - **Nothing is committed until verified,** and a session starts only when the one before it is verified and committed.
  - **Reason:** Rahul wants to start each session himself, with independent manual testing in a real browser, and a check before anything is committed.
- ***Proposed, not agreed*** (to confirm when C1 and C2 start):
  - `national_id` + type instead of an `nhs_number` column; *agreed 12 Oct (S13 answers)*;
  - a time zone per hospital; *agreed 12 Oct (S08 answers)*;
  - dates formatted in the deployment's locale; *agreed 12 Oct (S05 answers)*;
  - the UK on `uk.<domain>` from day one;
  - one AWS account per environment, with a region per country;
  - support tooling that never shows patient answers, plus customer-approved break-glass access (OPS-06).

### 2 Oct 2026: SaaS productionisation (session bf5d9b3a)

All of these are in [saas-requirements.md](saas-requirements.md) §0 and [plans/](plans/README.md).

- **Name: Poised** (was sj-demo). *Superseded 20 Oct: renamed Preopsis (see 20 Oct).*
  - Go module `github.com/rlamba89/poised/apps/api`; npm packages `poised`, `@poised/web`, `@poised/clinical`.
  - **Kept on purpose:** the CSS prefix `sj-`, the local Postgres user and database `sj`, and the docker volume `sj-demo_dbdata`, pinned in `docker-compose.yml` so local data survives the folder rename.
- **Repo:** private, at `github.com/rlamba89/poised`, branch `master`. On 2 Oct the history was rewritten with `git filter-repo` to remove the incumbent's organisation name, and the GitHub repo was deleted and recreated so no old commits remain. On 22 Oct it was rewritten again to remove the product's name.
- **Fresh app, no historic data:** schemas can be reshaped freely before go-live.
- **Tenancy:** a **trust** (the tenant and data controller) has many **hospitals**. Settings resolve platform default → trust → hospital, and each setting says whether a hospital can override it.
- **Roles:** `clinician < super_clinician < admin`, plus our platform admin. **Everyone in a hospital sees all its data**; roles only limit what people can do.
- **Patients:** one login account, plus a record per trust identified by **NHS number** (optional, check-digit validated). The hospital number is only a label on the episode.
- **Patient sign-in:** a **magic link (SMS or email) + date of birth**, built in Go.
  - Reason: Cognito has no native magic link; codes are friction for older patients.
  - A **Continue** button before using the link stops email scanners from consuming it.
- **Staff sign-in:** **Cognito** (managed login + TOTP MFA). After the OAuth callback, Go sets our own session cookie.
- **Pre-fill:** any question answered in an earlier HQ is pre-filled in a new one, **with no expiry**.
  - Matching is by **question key** (the SurveyJS `name` / stable ID). *Widened 22 Oct: by key, then by exact wording (§2, 22 Oct).*
  - There's a "Same as…" link, "Always ask fresh", and locked option values.
- **ASA:** platform defaults per code, which can be changed per HQ.
  - **Rules per HQ.** Defaults: ASA 1–2 with no red flags → **auto-triage straight to Ready for admission**; ASA ≥ 3 → a "Book anaesthetic review" task + flag + anaesthetist ASA required.
  - The clinician can change the target per HQ.
- **D-1: server-side evaluation.** A Node **`evaluate` Lambda** runs `packages/clinical` on patient submit.
  - Reason: a patient's browser isn't trusted, and Go can't evaluate SurveyJS.
  - This **supersedes, for this one case, the 30 Sep rule "no Node service"**.
- **"Capture" Group/Section:** filled in only by clinicians.
- **More than one Clinical Summary per page:** the summary becomes an element. This needs SGN-04 in requirements.md updated.
- **Videos:** hosted on **YouTube or Vimeo** (no-cookie / `dnt=1` embeds), never by us. There's a built-in suggested library plus author links.
- **Assessments:** **STOP-Bang first**, then DASI, PRISMA-7, Apfel, MUST, Falls, VTE, Rockwood. **MMSE is deferred** (copyrighted).
- **PROMs:** a baseline plus follow-ups after discharge.
  - **EQ-5D-5L and the Oxford Hip/Knee Scores are built now.** Each is **opt-in per trust, with a per-hospital override**, and the licence cost may become a customer add-on. Licensors aren't contacted for now.
  - Free recovery check-ins are always available.
- **Files:** **no virus scanning**, a 25 MB limit, and no patient–clinician messaging yet.
- **Out of scope:** EPR integration.
- **Cloud: AWS eu-west-2**, serverless, **near-£0 when idle before the first customer**.
  - Other **data** regions per trust must be possible later (code stays in London). The groundwork is a `data_region` per trust, `store.ForOrg`, no cross-trust SQL joins of patient data, and no patient data in control-plane tables.
  - *Superseded 8 Oct by one deployment per country (A-20); see the 7–8 Oct entry above.*
- **Compute: 4 Lambdas from one Go codebase** (`staff-api`, `patient-api`, `jobs`) + the Node `evaluate`.
  - Reason: separate permissions and blast radius for the public patient API, without one function per route.
  - Lambda Managed Instances, durable functions and SnapStart were checked; none is needed.
- **Database: plain Postgres.** **Neon** (AWS London, free, scales to zero) until the first customer, then **RDS**.
  - RDS rejected for now: it can't scale to zero, and it needs a VPC + NAT.
  - Aurora DSQL rejected: no extensions (we use `pg_trgm`).
  - Aurora Serverless v2 rejected: about 15 s to wake.
  - Supabase rejected: the free tier pauses after 7 days.
- **Frontend: a React + Vite + React Router SPA on Amplify Hosting** (plan F2).
  - Reason: Amplify supports Next.js ≤ 15 (we're on 16.3), and the app uses no server features.
  - Vercel rejected: $20/seat, no commercial use on Hobby, a second platform, and its proxy would carry patient data.
  - A static S3 export was rejected by Rahul.
- **Infrastructure: AWS CDK in Python + CodePipeline** (CDK Pipelines). No SAM.
- **Messaging:** SES (email) and AWS End User Messaging (SMS).
- **Testing:**
  - TDD unit tests;
  - **integration tests (preferred) = API → real database only**;
  - **Playwright + Python e2e in `e2e/`**, in this repo, not a separate one.
  - Full rules in [plans/README.md](plans/README.md).
- **Plan structure:** foundation first (F1 tests → F2 React/Vite → F3 Lambda entry points → F4 AWS + pipeline), then core C1–C10, each testable before the next starts.

### 1–2 Oct 2026: the episode workflow (sessions dc7d83c0, 74e1fcfc, 57814611)

Mostly recorded in [plan-workflow.md](plan-workflow.md).

- **Build the whole workflow thinly end to end first**; platform work (auth, hospitals, accounts) later. Reason: see the core flow working first.
- **Answers per actor:** the patient's copy is frozen at submit, and the clinician's working copy is final. The POA Summary marks changed answers, and the patient's originals are kept for audit.
- **Triage is only a status** (Ready for review), set on submit.
- **The patient link `/p/<token>` needs no login, and Publish is one click.** Validation is per Question Set; statuses follow the incumbent's list. (The link is superseded by magic-link sign-in in plan C2.)
- **Go strips clinician-only content** for patients, and disclosures are computed in the browser at view time.
- **Clinician answers are locked** after the review is complete. There's no re-open yet (plan C3 adds it).
- **Clinician boxes sit in the row of the patient question above them**, with no "linked to" setting. Same as the incumbent's layout.
- **Only Postgres runs in Docker.** The API and web run with `make dev`, so there's no image rebuilding.
- **The manual test plan** ([manual-test-plan.md](manual-test-plan.md), MT-01…MT-68) was fully automated headless (63/63 passing on 1 Oct) using gitignored scripts in `spikes/mt/`. Plan F1 replaces these with committed Playwright tests.

### 1 Oct 2026: incumbent-style redesign and SurveyJS features (session 5ac0c8c2)

Mostly recorded in [plan-redesign.md](plan-redesign.md), [plan-features.md](plan-features.md) and [incumbent-ui-notes.md](incumbent-ui-notes.md).

- **Our own editor; the SurveyJS Creator is dropped.**
  - Reasons: no Creator licence is needed, and content is edited as plain JSON data. survey-core still runs the preview, runtime and outputs.
  - **Copy the incumbent's layout and behaviour, not its styling**: the Structure tree, card canvas, Settings / Disclosures / Logic panel, and incumbent terms (Question Set, Page, Disclosures).
- **Our output model stays richer than the incumbent's:** review flags + ASA on disclosures. The incumbent has no flags, and its ASA is disabled.
- **"Create the HQ" means rebuilding the HJE Full HQ content** in our tool, from screenshots ([hje-full-hq-content.md](hje-full-hq-content.md)).
  - Sets 1–4 were imported.
  - All 11 sets + disclosures need `tools/export-hq.js` run in the incumbent's authoring tool, which hasn't been done yet.
- **The logic Builder uses SurveyJS's own `ConditionsParser`**, so the Builder and the Code tab always agree. It grew from a single Is / Is not condition to All / Any / None / Not all at any depth.
- **Other choices:**
  - **Test cases** are stored in the chapter JSON (`testCases`) and stripped for patients.
  - **Question Set conditions** use `chapterVisibleIf`.
  - **Skip rules** record their `page`.
  - `calcKind` and `textFormat` are stored explicitly, not inferred.
- **Saved option lists are copied into a question, not linked.** This protects stable IDs. *Still awaiting Rahul's confirmation.*
- **Editor implementation choices** (not in other docs):
  - **Selection is kept in the URL** (`?set=&page=`).
  - **Autosave** is debounced at 600 ms, with the 409 revision guard. Undo is a list of snapshots.
  - **The Structure tree stays mounted** (hidden) while Settings is open; unmounting it collapsed the expanded sets.
  - **Mantine multi-selects are `searchable`**, otherwise the input can't be clicked.
  - **Decide behaviour by question type, not `inputType`.**
- **Clinician two-column layout:**
  - The grid sits on `.sd-page__content`, and `.sd-row:has(.sj-clinician)` goes in column 2.
  - The clinical summary panel `cs_<page>` (`cs_notes_` / `cs_comments_`) is injected in the clinician view only.

### 30 Sep 2026: first plan and demo slice (sessions 684ab54e, 28534d3d)

Recorded in [plan.md](plan.md) (§2, §6, §10, §12) and the README's "Deviations" table.

- **Stack:**
  - a monorepo (npm workspaces + a Go module + a Makefile);
  - Next.js + Mantine (*superseded 2 Oct by React + Vite*);
  - Go stdlib `net/http`, REST;
  - Postgres with sqlc + goose;
  - **SurveyJS 3.1.2, pinned exactly**;
  - one SurveyJS JSON per chapter;
  - stub login, local only.
- **No Go port of SurveyJS, and no Go evaluation of expressions.**
  - Reason: no non-JS evaluator exists, and a port would drift silently, which is a clinical safety risk.
  - Also rejected: a restricted condition subset, and **goja** (JS inside Go, untried).
- **Trust the frontend** (Rahul's choice over a recommended Node evaluate service).
  - All answer replay (preview, test cases, outputs) runs in the browser through `packages/clinical`, and Go stores and enforces.
  - Test results are tied to the chapter revision.
  - *Partly superseded 2 Oct (D-1): patient submits are evaluated server-side.*
- **Use real incumbent codes; never invent codes.** Seed CSVs are in `apps/api/db/seed/codes/` (276 codes; 21 have no category; ICD-10 `F17.1` text is broken at source).
- **Stable IDs are the SurveyJS `name` / option `value`.** They're letters only (`q_kfbwpx`, `o_tqmd`) and never change once published.
- **Content rules:** clinician-only content is stripped for patients; our own preview page; `/api/*` is proxied; Tabler icons; drafts are hard-deleted.
- **sqlc settings** (`apps/api/db/sqlc.yaml`):
  - `uuid.UUID` and `time.Time` overrides, camelCase JSON tags, pointers for nulls;
  - `emit_interface`, so handlers take `db.Querier` (the fake-querier unit tests use it; new tests use the real database);
  - search arguments joined with `||` need a `::text` cast.
- **Two test HQs** were built for manual testing: "General pre-operative assessment" and "Comprehensive pre-operative assessment (test)" (7 chapters, 76 questions, every option type).
  - They exist **only in Rahul's local database**. The generator script wasn't saved.


## 3. SurveyJS findings (v3.1.2, exact pin)

- **`clinicalOutputs`:** held in memory in an immutable `{ items }` box behind `outputsOf` / `setOutputs`; the JSON stays a plain array. Reason: `setPropertyValue` overwrites existing arrays in place, which breaks redo. (README "Deviations")
- **`useElementTitles: true`** replaces the deprecated `showTitlesInExpressions`.
- **"None of these"** is a normal option with `isExclusive: true`. The built-in None, Other, Don't know and Refuse options don't save custom properties, so outputs on them would be lost.
- **"Yes / No"** is a Select One preset, not a boolean.
- **Question CSS:** `cssClasses.mainRoot` is the question's box; `root` is only the inner input.
- **`model.validate(false)`** checks required answers without showing errors.
- **`showCompleteButton`** (v3) lets the clinician's Validate button replace Complete.
- **Warning-type validators** (`notificationType: "warning"`) don't block Next.
- **No non-JS evaluator exists**, so Go must never evaluate expressions (exception: the `evaluate` Lambda, D-1).
- **`setPropertyValue`** copies into an existing array, which breaks redo. Untyped custom properties default to `string`, so edits within 1 s merge into one undo step.
- **`question.isVisible` stays true inside a hidden panel.** Use `getAllQuestions(true)`.
- **There's no "render if"**; use visible-if, enable-if and required-if.
- **"Is not" / `notcontains` is true when the question is unanswered.** The incumbent behaves the same way.
- **A matrix has `choices`.** Date lists, Medication and Admissions were mistaken for choice questions, and their disclosures never fired (fixed). Branch on the question type.
- **Dispose the old survey model** when switching view or language. Otherwise ResizeObserver throws "scrollWidth" errors (seen with Rating and File upload).
- **Unit tests must call the custom-property registration first**, or every custom flag is reported as unknown.
- **A skip rule fires only once the page's required questions are answered.**

## 4. Environment gotchas

- **`make <target>` hides the command's own exit code (29 Dec, S66 test report 1).** GNU make turns
  any failed recipe into its own exit **2**, so a script that exits 1 for "a difference nobody signed
  off" and 2 for "it couldn't run at all" looks the same through `make`. Where the number matters,
  the recipe must say it: `make logic-check` ends with
  `logic-check exited <n> (1 = …, 2 = …)` (Makefile), and anything reading the codes (S70's pipeline)
  runs `node tools/logic-check/logic-check.mjs` itself.

- **`make seed` between test rounds puts every setting back (13 Dec, S59 test report 2).** The
  conductor's setup for each round runs `make migrate seed`, and the seed leaves every trust and
  hospital with **no settings of their own** (by design, so a seeded database is the platform's
  defaults). So a second round opens with **PROMs off for the trust**, the PROMs thresholds and the
  observation ranges back at Preopsis's, and a procedure's **PROMs plan back at the seeded figures**
  — while the patients, episodes and answers the earlier round made are all still there. A test
  plan whose setup switches features on or changes a plan must say to **check and redo that setup at
  the start of every round**, not only the first.

- **Mantine's `Button component={Link}` is a link, not a button (29 Dec, S65).** In Playwright that
  means `get_by_role("link", name=…)`; `get_by_role("button", …)` waits the whole 30 seconds and
  times out. (And the Python API is `get_by_test_id`, not `get_by_testid`.)

- **A `Group` with `overflowX: "auto"` hides whatever is past the right edge, with no scrollbar
  (29 Dec, S65 test report 1).** macOS draws no scrollbar until something scrolls, so the header's
  own sideways scroll gave no sign that Sign out was off the screen. Anything that must stay
  reachable in that header goes in a group with `position: "sticky", right: 0` and the body's
  background behind it, so the rest scrolls under it (`pages/hospital/HospitalLayout.tsx`).

- **A tester's Chrome won't narrow to phone width (6 Dec, S58 reports 1–3).** Claude in Chrome's
  `resize_window` reports success while the viewport stays at the window's real width (about 1512 px
  on Rahul's Mac; it wouldn't go below ~500 px for either tester), so a 390×844 case can't be done
  that way. **Instead, render the page in a real 390×844 viewport with the repo's own Playwright**
  (`e2e/.venv`, driving the live `make dev` through the ordinary sign-in) and check
  `document.scrollWidth == clientWidth` plus the console, as S58's round-3 tester did. That closes
  the case rather than handing it to Rahul.
- **Script conductor (5 Dec):**
  - **On macOS, `os.killpg` says `EPERM` (not `ESRCH`) once a process group's leader has exited**, so `tools/conductor` treats both as "already gone".
  - **A headless `claude -p --chrome` sees the connected browsers under their own names**, here only "Browser 1": the name "trk" that Rahul gave a browser through `switch_browser` in a chat didn't show there. With one browser connected an agent just uses it. So before a run, leave only the testers' Chrome connected, or pass `BROWSER=` with the name `claude -p` sees.
- **React-PDF 4.9 page breaks (S55 test report 4):**
  - `minPresenceAhead` on the **first** child of a box does nothing: React-PDF never breaks before the first thing in a box. Put an empty `<View minPresenceAhead={…} />` *before* the box instead (`Keep` in `apps/web/src/features/documents/DocumentPdf.tsx`).
  - A `fixed` child (a table's repeated header row) counts as content, so a table whose first row moves on still starts on the page with only its header row.
  - A split box loses its top border, and its part is as tall as the space left on the page: draw a table's frame on its rows.
- **Jira's REST API names a Blocks link backwards** (found 19 Nov, twice).
  - In `POST /rest/api/3/issueLink` with type `Blocks`, **the blocker goes in `inwardIssue`** and the blocked story goes in `outwardIssue`.
  - The other way round, "A blocks B" shows as "A is blocked by B". Read the issue's `issuelinks` back after creating a link.
  - The PB fields: Decision is `customfield_10049` (Rahul's only), Proposal is `customfield_10050` and Effort is `customfield_10051`.
  - The sub-task issue type's id is `10007`, and the Done transition's id is `31`.
- **`make dev` doesn't rebuild the Go API on a change** (S49a verification 1). Restart it after a Go change before a journey run or a manual test, or they test the old code.
- **Docker keeps dying / the disk fills up (on Rahul's Mac).**
  - **Cause:** Microsoft Defender's network extension (`com.microsoft.wdav.netext.systemextension`) isn't pre-approved by the Mac's management (Jamf). It loops, copying 121 MB into `/Library/SystemExtensions/.staging` every 12–20 s (~29 GB/hour).
  - **Check:** `df -h /System/Volumes/Data`, `ls /Library/SystemExtensions/.staging | wc -l`, `mdatp health`, `systemextensionsctl list`.
  - **Real fix:** allow the extension and give Defender Full Disk Access in System Settings, or IT approves it.
  - **Temporary:** restart, or clear `.staging` with `sudo` (keep the newest copy).
  - Quit Docker before the disk fills. **Never factory-reset Docker**, because it wipes other projects' data.
  - If Docker hangs after a disk-full dialog, force-kill its backend process.
- **Postgres won't start after a full disk** ("bogus data in lock file"):
  ```sh
  docker run --rm -v sj-demo_dbdata:/data alpine rm /data/postmaster.pid
  docker compose up -d --force-recreate db
  ```
- **Long-running dev servers started by Claude** are stopped after their time limit (max 2 h). Run `make dev` in your own terminal for long sessions.
- **Headless browser checks** (`spikes/ui-*.ts`, gitignored, so they won't exist on a new machine; *superseded 12 Oct 2026 by the committed journeys in `e2e/`*):
  - They use Playwright's `chrome-headless-shell` from `~/Library/Caches/ms-playwright/`, via `CHROME_PATH`.
  - A visible run needs `HEADED=1 SLOWMO=100 HEADED_CHROME_PATH=<full Chromium>`.
  - Use an explicit browser context to open several tabs.
  - Plan F1 replaced all this with `e2e/` (S03, 12 Oct).
- **Driving the incumbent's training site from a script:**
  - It redirects `/author` URLs to `/hospitals` until a hospital is picked.
  - Clicking from VS Code needs "Allow JavaScript from Apple Events" in Chrome.
  - When capturing, screenshot only the Chrome window (`screencapture -l <CGWindowID>`): other apps are open.
- **zsh treats `===` specially**, so avoid it in `echo` separators.
- **npm:** a workspace package needs a `version` field before npm will link it.
- **Go 1.26** is required because sqlc (run as a Go tool) needs it.
- **Docker Desktop hangs:** `docker info` and CLI calls can hang, including on the `docker-ai` plugin. Force-quitting the backend fixes it, but it also stops other projects' containers, so ask first.
- **Invalid HTML in React** (e.g. a Mantine `<Badge>` (a div) inside `<Text>` (a p)) shows as a console error. Check the console after UI changes. (Under Next.js it also showed in the dev overlay's "Issues"; *Next.js removed 12 Oct, S04*.)
- **Mantine's NumberInput clamps to its `min`/`max` on blur** (800 becomes 730, silently). Where Go should refuse an out-of-range number with its own message, set `clampBehavior="none"` (S57 test report 1, F1); for a minus sign, see the Settings range boxes (S46).
- **Playwright selectors:** Mantine `Select` isn't exposed as a textbox, so find it by label or placeholder. The code picker needs a short pause after selecting.
- **Expected console noise:** two 401s from `/api/me` on the login page, and 409s in the duplicate-name and two-editor tests.
- **The exact headless Chrome path used:** `CHROME_PATH=$HOME/Library/Caches/ms-playwright/chromium_headless_shell-1223/chrome-headless-shell-mac-arm64/chrome-headless-shell npx tsx spikes/ui-<name>.ts`.
- **Leftover test data:** published "Workflow test …" questionnaires stay in Hospital A, because published versions can't be deleted. Reset the local database if it gets cluttered.
- **After using another branch, master's tools break** (found 8 Oct, after the `dev` branch ran on 7 Oct).
  - **The local `sj` database keeps that branch's schema** (its migrations 5–8), so `make seed` and the app fail. Rebuild it:
    ```sh
    docker compose exec -T db psql -U sj -d postgres -c "DROP DATABASE sj WITH (FORCE)" -c "CREATE DATABASE sj OWNER sj"
    make migrate seed
    ```
  - **`apps/web/.next/dev/types/` keeps that branch's routes,** so `tsc` in `make lint` fails with "Cannot find module '…/page.js'". Delete the folder; `next dev` regenerates it. (*Only on branches older than S04; master has no Next.js since 12 Oct.*)
- **HJE Full HQ can't be recreated from the repo:** it was transcribed from screenshots. Before rebuilding the database, save it, then load it back after `make migrate seed`:
  ```sh
  docker compose exec -T db pg_dump -U sj --data-only -t questionnaires -t questionnaire_versions -t chapters sj > hje.sql
  ```
  (This works while the database holds only HJE Full HQ; otherwise filter the rows.)
- **On Rahul's Mac, the `docker` CLI isn't on the PATH of Claude's shells** (builder and tester sessions). Docker itself runs; Claude prefixes `PATH="/Applications/Docker.app/Contents/Resources/bin:$PATH"` for `make test-integration`.
- **Claude in Chrome's tab can stay "hidden" even with Chrome in front** (S02a testing, 9 and 11 Oct).
  - **Symptoms:**
    - `document.visibilityState` is `hidden`, and no animation frames run;
    - Mantine drawers, modals and dropdowns are in the page but never appear, and screen clicks on them are lost;
    - timers can be slowed to about once a minute.
  - **Check:** run `requestAnimationFrame` in the page; if it doesn't fire within a second, the tab is hidden.
  - **Workaround the testers used:**
    - click the app's own controls from script, and confirm results in the page text and the request log;
    - send a dialog's request directly when its content can't show, and say so in the report;
    - run long scripts in the background and poll their results, because the tool times out after 45 s.
- **End-to-end journeys (`e2e/`, found in S03, 12 Oct):**
  - **SurveyJS hides the real radio input** behind a drawn one, so Playwright's `check()` waits forever ("intercepts pointer events"). Tap the option's text instead: `support.choose(page, question, option)`.
  - **`make dev` adds a Next.js tools button** whose name contains "Next", so `get_by_role("button", name="Next")` matches two buttons. Use `exact=True` (until F2 removes Next.js). *Superseded 12 Oct (S04): Next.js is gone; the journeys keep `exact=True`, which is harmless.*
  - **A failed journey keeps one trace per browser plus one for the API set-up** (`trace-1.zip`…, in no fixed order), in `e2e/test-results/<journey>/`.
  - **To stop a pytest run with one clean message, raise `pytest.UsageError` in `pytest_sessionstart`.** `pytest.exit` from a fixture prints it twice, with pytest noise.
  - **On Rahul's Mac, `python3` is 3.10;** `python3.12` and `python3.13` come from Homebrew. `make e2e-setup` uses `python3.12`.
  - **A `make e2e` within an hour of other journey runs can fail on the patient's sign-in** (found verifying S47, 6 Nov). It shows "There have been too many requests from this network…": the limit is 10 sign-in links per IP per hour, and one machine is one IP. That isn't a code failure. Run `curl -X DELETE http://localhost:8080/api/qa/rate-limits` (or `make seed`) first, or rerun the failed journeys after it.
  - **For F4's pipeline:** CodeBuild needs Python 3.12+ (`PYTHON=` if it isn't `python3.12`), and the journeys sign in with the dev stub, so QA needs it until S12.
- **`docker` may not be on a Claude Code shell's PATH on Rahul's Mac** (found verifying S03, 12 Oct), so `make test-integration` stops at `db-up` with "docker: No such file or directory". Prefix the command with `PATH="/Applications/Docker.app/Contents/Resources/bin:$PATH"`.
- **`.env` wins over the shell for make (found in S06, 14 Oct):** the Makefile loads `.env` and exports it, so an `AWS_PROFILE` there beats the one in your shell. So every AWS target takes **`PROFILE=<profile>`** (e.g. `make aws-setup PROFILE=AdministratorAccess-026090536258`), which wins over both; Rahul's `.env` names another project's profile. Every AWS script prints the profile and account first and stops before doing anything if the account is wrong.
- **Make variables named `CDK…` break the CDK CLI** (S06): the Makefile exports every variable, and the CLI reads `CDK_*` environment variables as options ("Unknown option(s): --"). Hence `AWS_CDK` and `AWS_CDK_VERSION`.
- **Node 23 prints a large "end-of-life" banner from jsii** on every CDK Python run (S06). Harmless; `export JSII_SILENCE_WARNING_END_OF_LIFE_NODE_VERSION=23` hides it, or use Node 22 or 24.
- **The Claude in Chrome network log shows every `204 No Content` as 503** (found in S01 testing, 8 Oct). `fetch` and `curl` both return the real 204. Testers should ignore a 503 on a route that answers 204, such as a DELETE, publish or logout. Other error codes are reported correctly.
- **The database's clock and Go's clock are a few milliseconds apart** (found finishing S58, 7 Dec), because Postgres runs in Docker Desktop's own VM. An integration test that stamps a row itself (`time.Now()`) and expects it to sort **after** one the database stamped (`episode_events.created_at` defaults to `now()`) is a coin toss: it passes alone and fails every so often under `make test-integration`'s load. `TestStatusMessages`'s undelivered case failed that way. Take the moment from the database instead — `dbNow` in `internal/httpapi/statuses_integration_test.go` — or count the matching rows rather than reading the last one.

## 5. Open items (as of 8 Oct 2026)

- ~~**Rahul to decide (19 Nov):** should C9's PROMs schedule be built as the general pathway timeline (PB-741)?~~ **Answered 5 Dec: PROMs now, timeline-ready** (§2, 5 Dec). Built as S60 and S61 (both Verified 15 and 21 Dec); **PB-741 marked Done in Jira on 21 Dec, Decision "Do now"** (the field is a fixed list, so "PROMs now, timeline-ready" itself isn't in it). **S61 finishes PB-741** (tested 21 Dec): marking the story Done in Jira is Rahul's, as the builder can't reach it.
- ~~**Jira stories may be stale (19 Nov):** PB-420 and PB-389 had stayed To Do after C7 built them, so other stories built since S18 may also still say To Do. Check them against the sessions.~~ **Done 5 Dec:** the built Build sub-tasks are marked Done (§2, 5 Dec).
- ~~Rahul to decide (S47 verification 2): which HQ answers STOP-Bang's pre-fill uses mid-validation~~ **Answered 6 Nov (Rahul):** the clinician's copy once started. See 6 Nov "S47 verification 3: Rahul's answers" in §2.
- ~~Rahul to decide (S47, 5 Nov): should a confirmed assessment say when a value it used has changed since~~ **Answered 6 Nov (Rahul):** yes, a line on the card. See the same entry in §2.
- **Next work (26 Oct):** plan C4 done (S23–S26, 23 Oct). S27, the 24 Oct follow-ups (§2: cross-trust copy without asking, archived View and badge, Cancelled wording, the format names, clickable POA Summary answers), is verified (24 Oct, verification 3). Rahul answered S27's open items the same day (§2, "S27's open items answered"). **S28** (those answers plus S27's small fixes) verified 25 Oct ([verification 1](sessions/S28-s27-followups/verify.md); its minor follow-ups are in pending.md, "From S28's test report 1"). Rahul answered S28's open items on 25 Oct (§2, "the open items after S28 answered"). **S29** (those answers; [brief](sessions/S29-s28-followups/brief.md)) verified 25 Oct ([verification 1](sessions/S29-s28-followups/verify.md); all pushed 25 Oct; its minor follow-ups are in pending.md, "From S29's verification 1"). **S30** (three of S29's findings Rahul asked to fix, 25 Oct; [brief](sessions/S30-s29-followups/brief.md)) verified 25 Oct ([verification 1](sessions/S30-s29-followups/verify.md); its notes are in pending.md, "From S30's test report 1"). **Plan C5 is split into S31–S36** (25 Oct; [sessions/README.md](sessions/README.md)). Rahul answered all its questions on 25 Oct and dropped S31 (capture blocks). Next: run S32–S36 in order (`/run-sessions S32 S36`). **S32** (the Clinical Summary element) verified 25 Oct ([verification 1](sessions/S32-summary-element/verify.md)); its notes are in pending.md, "From S32's test report 1" and "From S32's verification 1" (one question for Rahul: a summary with a condition). **S33** (the content library) tested 25 Oct (test report 3 all passed); verification 1 needed fixes (a capitalised link's 500, a stale error), done, and test report 4 all passed; its notes are in pending.md, "From S33's test reports". S33 verified 25 Oct ([verification 2](sessions/S33-content-library/verify.md)). **S34** (the Video element) tested 25 Oct (test report 1 all passed) and verified 25 Oct ([verification 1](sessions/S34-video-element/verify.md)); its notes are in pending.md, "From S34's test report 1" and "From S34's verification 1". **S35** (the Information element) tested 25 Oct (test report 2 all passed); verification 1 needed fixes (a patient's answer in a `{placeholder}` became a link or picture, and four smaller ones), done, and test report 3 all passed; S35 verified 26 Oct ([verification 2](sessions/S35-information-element/verify.md)); its notes are in pending.md, "From S35's build", "From S35's test reports 1–3" and "From S35's verification 2". **S36** (the patient's Information and the estimated time, plan C5's last session) tested 26 Oct (test report 1 all passed, 28 of 28); its notes are in pending.md, "From S36's test report 1". S36 verified 26 Oct ([verification 1](sessions/S36-patient-information-time/verify.md); its notes and one question for Rahul are in pending.md, "From S36's verification 1"). **Plan C5 is done (26 Oct).** **S37** (no conditions on summary boxes, Rahul's 26 Oct answer) tested 26 Oct (test report 1 all passed, 17 of 17); its notes are in pending.md, "From S37's test report 1". S37 verified 26 Oct ([verification 1](sessions/S37-summary-no-conditions/verify.md)), not pushed; everything up to `389cbe5` (plan C5 and Rahul's answers) is pushed. **Plan C6 is split into S38–S45** (26 Oct; [sessions/README.md](sessions/README.md); S45 is AWS phase). Rahul answered all its questions on 26 Oct (§2). **S38** (scores across Question Sets, STOP-Bang ready-made) tested 26 Oct (test report 3 all passed; verification 1's fixes retested in test report 4 and verification 2's in test report 5, all passed); its notes and one question for Rahul are in pending.md, "From S38's build, test reports 1–5 and verifications 1–2" (two questions for Rahul), and "Verification 3". **S38 verified 26 Oct** ([verification 3](sessions/S38-scores-across-sets/verify.md)), not pushed. Next: S39–S44 (`/run-sessions S38 S44`; Rahul will run them in a new Claude session), then S45 with Rahul, then push. **Before go-live (C10):** IG/DPO sign-off on copying answers across trusts without asking, and on the four-field join when staff fill in on the patient's behalf; a STOP-Bang licence from University Health Network; the clinical safety officer's sign-off of the auto-triage default.
- **Next work:** S17 (plan C2's last session) verified 15 Oct ([verify.md](sessions/S17-aws-messaging-jobs/verify.md), verification 1; **plan C2 done**); its minor follow-ups are in [pending.md](pending.md) §3, and Rahul's hand checks are in its verify.md. S17 is committed, so **the push is now safe**: one push brings the pipeline up to S07's docs, S12 and S17 (what its first run should show: S17's verify.md, "Pushing after this commit"). Next: plan C3. Earlier: S12 (Cognito staff sign-in, plan C1's last session) verified 14 Oct ([verify.md](sessions/S12-cognito-signin/verify.md), verification 1; **plan C1 done**); its minor follow-ups are in [pending.md](pending.md) §3. **QA now needs credentials** (test users: `make qa-users`, infra/README.md "Signing in on QA"). S12 is committed, so **the push is now safe** (it brings the pipeline up to S12; H-3 is its first run). Earlier: S06 (F3's Lambda half and F4 Step 1: QA on AWS at https://main.d33kh0gi8vk83v.amplifyapp.com) verified 14 Oct ([verify.md](sessions/S06-aws-qa-stack/verify.md), verification 1; F3 done; minor follow-ups in [pending.md](pending.md) §3); then S07 (the pipeline). QA stays open until S12 (Rahul, 14 Oct). The local phase is done. S16 (plan C2, jobs and reminders) verified 13 Oct ([verify.md](sessions/S16-jobs-reminders/verify.md), verification 1); its minor follow-ups are in [pending.md](pending.md) §3. Next is the AWS phase, with Rahul there (S06 first; S17 finishes C2). S15 (plan C2, patient home) verified 13 Oct ([verify.md](sessions/S15-patient-home/verify.md), verification 2; answers 6–9: first name and surname in every account match; answers 10: the unjoined-twin sign-in is an accepted risk); its follow-ups are in [pending.md](pending.md) §3 (**Rahul to decide** whether staff get a tool to join one person's two accounts). **Rahul to hand-check R-6** (suspending Trust B hides its questionnaires from a patient's home) ([build notes](sessions/S15-patient-home/build-notes.md)). S14 (plan C2, patient invites) verified 13 Oct ([verify.md](sessions/S14-patient-invites/verify.md), verification 3); X-1 skipped by Rahul; its follow-ups are in [pending.md](pending.md) §3. Earlier: S13 (plan C2, patient records) verified 13 Oct ([verify.md](sessions/S13-patient-records/verify.md), verification 1); its follow-ups are in [pending.md](pending.md) §3. **Rahul to decide** the date-of-birth guessing exposure (pending.md §3, S13). S11 (plan C1, the audit log) verified 13 Oct ([verify.md](sessions/S11-audit-log/verify.md), verification 2); its follow-ups are in [pending.md](pending.md) §3. **Rahul to hand-check** a real Export CSV download and the patient journey in a real 390×844 window. S10 (plan C1, the superadmin console and settings) tested 13 Oct (test report 2 all passed; verification 1's fixes retested in report 3, all passed), awaiting re-verification; its minor follow-ups are in [pending.md](pending.md) §3 ([build notes](sessions/S10-superadmin-console/build-notes.md)). S09 (plan C1, staff invites) verified 13 Oct ([verify.md](sessions/S09-staff-invites/verify.md)); its minor follow-ups are in [pending.md](pending.md) §3. Next: S10. S08 (trusts and permissions) verified 13 Oct; its minor follow-ups are in [pending.md](pending.md) §3. Plan **F3** ([plans/f3-lambda-entrypoints.md](plans/f3-lambda-entrypoints.md)), session S05 (the local half) verified 12 Oct; its minor follow-ups are in [pending.md](pending.md) §3. F3's Lambda half is S06 (AWS phase). Plan F2 is done (S04 verified 12 Oct; the verifier checked T-19 in the production build, so no hand check is needed). **Rahul to click Print once** on a POA Summary. Plan F1 is done (S03 verified 12 Oct); its six minor e2e follow-ups are in [S03's verify.md](sessions/S03-e2e-journeys/verify.md).
- **The `dev` branch** (on `origin` too; commit `557be2c`, 7 Oct): *settled 12 Oct: ignored entirely* (§2). Delete it later if wanted.
- **Build order: decided 12 Oct.** Local first (S04, S05, S08–S11, S13–S16), then the AWS phase (S06, S07, S12, S17), as in §2.
- **No domain chosen yet.** `<domain>` in the docs is a placeholder.
- ~~**QA's Neon database needs a reset and re-seed when S18 is pushed**~~ *Not needed (S18 builder, 20 Oct): migration 00019 removes the made-up episodes itself, so the pipeline's migrate step does the reset* (§2, "S18, episode forms"). Know that the push **deletes every episode on QA**. *Verifier, 20 Oct:* the pipeline deploys the Lambdas before it migrates, and 00019 isn't backward-compatible, so expect a few minutes of 500s on QA's episode routes between the two steps (pending.md, "From the S18 verification").
- **The Dutch brochure (`sales/nl/`, 20 Oct):**
  - **Rahul to decide** A-10 versus the brochure's EHR integration offer, and the other unplanned features (§2, 20 Oct).
  - It needs a native Dutch speaker to proofread it.
  - It has no contact details (Rahul removed the placeholder line, 20 Oct). The salesperson hands them over in person.
  - The brochures and the seller sheet say "PreOpsis"; change them to "Preopsis" (Rahul, 20 Oct).
  - Check the seller sheet's status table before each meeting.
- **Research files:** `research_notes/` and `reports/` at the repo root are untracked. Either keep them (e.g. move them to `docs/research/` and fix the links in saas-requirements §0 and §13 and in this file) or delete them.
- **What the patient link returns:** *settled 12 Oct* (§2, S14). S14 builds it.
- **The proposed parts of A-20** (above, 7–8 Oct): the national ID, the per-hospital time zone and the locale were agreed 12 Oct. `uk.<domain>`, one AWS account per environment and the support tooling still need Rahul's yes (the AWS phase).
- **App branding** still shows the old name in the UI (`apps/web/src/app/layout.tsx`, `h/[hospitalId]/layout.tsx`, `PatientHQ.tsx`). Rename it to Poised. *Done in S04 (12 Oct), pending verification.*
- **S04's manual tests and verification found small items, none blocking:** they're in [pending.md](pending.md) §3 ("Found by the S04 manual tests" and "From S04's verification"). The worst: the POA Summary lists a clinician's change to a question that a later change hid. **Rahul to click Print once** on a POA Summary (no tester could open the real dialog).
- **Unanswered:** should clinician-only Question Sets render full width in `ValidateSet.tsx`, rather than in an empty two-column grid?
- **Unconfirmed:** whether saved option lists should be copied (as built) or linked.
- **Unsaved test data:**
  - **The comprehensive test HQ is gone.** On 8 Oct the local database held only HJE Full HQ. Rebuild it from `apps/api/internal/apitest/testdata` fixtures if it's needed again.
  - **HJE Full HQ exists only in local databases.** Consider saving it as a file in the repo (§4 has the commands).
- **Content:** HJE Full HQ sets 5–11 and their disclosures still wait on a real incumbent export (`tools/export-hq.js`). Low priority (functionality over content).
- **Small issues:**
  - "Years since a date" opens with an empty list and no message.
  - The Medication, Admissions and date-list disclosure fixes have no test-plan cases.
- **Stale docs:**
  - README says there's no publish workflow, and its seed-user table lacks Cara Clinician and Alex's publisher role.
  - `pending.md` §4 lists Versions and publish as not started.
