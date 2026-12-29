# S66 build notes — a release never quietly changes a live HQ's result

**Brief:** [brief.md](brief.md). **Answers:** [answers.md](answers.md) (29 Dec: an unsafe rule of ours is fixed on every live HQ at once; an ordinary improvement waits for the trust to publish).

## Where this is up to

- [x] Step 1: the clinical logic number in `packages/clinical` and Go, with the "from 2" / "for every number" helper.
- [x] Step 2: the number stamped at publish, carried to the evaluate service, stored with the result, given to the browser; nothing stored is rewritten.
- [x] Step 3: `make logic-check`.
- [x] Step 4: the test plan and the docs.
- [x] **Test round 1 (29 Dec): [test report 1](test-report-1.md), 14 passed, 0 failed, 0 blocked, 1 skipped (T-14, PROMs are off for Trust A, which the plan allows). No failures.** The five notes the tester left are answered below.
- [x] **Verification 1 (29 Dec): [verify.md](verify.md), three findings, each fixed test-first** (answered below).
- [x] **Test round 2 (29 Dec): [test report 2](test-report-2.md), 14 passed, 0 failed, 0 blocked, 1 skipped (T-14 again). No failures.** Every case was run again, not only the regression ones, because the verification round changed code.
- [x] **Finished:** the plan's Status, `docs/plans/README.md`, `docs/sessions/README.md` and `docs/decisions.md` are up to date. Ready for `/verify-session S66` (round 2).

## Decided by the builder (automatic mode)

1. **One source for the number: TypeScript, copied into Go by a script** (`npm run logic -w packages/clinical` writes `apps/api/internal/logic/logic.json`, embedded by Go; `logicVersion.test.ts` fails if the two differ). It is the same pattern as `proms`, `assessments` and `documents`. The alternative — having the evaluate service report its number in the publish reply — would have changed the `Evaluator` interface and the shared publish fixture for no gain.
2. **The stored result names the logic number in its own column**, `form_outputs.logic`, beside `evaluator_version`, which already names the build. Go writes what the **service** answered (`EvaluateResult.logic`), not what it sent, so the column says what really worked the answers out. Migration 00055 gives results stored before S66 logic 1.
3. **A draft's `logic` is never read.** A draft is always worked out by the build its author is using; the publish stamps the number. (The column is NOT NULL DEFAULT 1 so every row that exists reads as 1.)
4. **Platform questionnaire versions are stamped too** (an assessment's and a PROMs instrument's locked versions, `logic.Current()`), so a PROMs result can say which logic scored it.
5. **A version with no test case at all isn't sent to the check** (`ListLogicVersions` filters on `testCases`), because there is nothing to run for it; the report says how many hold none (11,430 of 11,546 in this local database, almost all leftovers from earlier end-to-end runs). An HQ that auto-triages and has no test case is a real gap, and the number says so out loud.
6. **A tester never signs a difference off.** `accepted.json` ships **empty** and records a person's decision; the check takes `--accepted <file>` so a tester (and S70's pipeline) can try the mechanism with a file in `/tmp` without touching the repo's sign-off record. It also names **every case name in the file that no longer matches a difference** (after test report 1, note 3: one inside an otherwise-live entry too), so a stale one can't quietly silence a later change to the same case, and it refuses a repeated `id`.
7. **No new UI.** The number travels to the browser on `GET …/episodes/{eid}/hq` (`logic`, and `checks` = what the stored result says about itself) and on the patient's form, so every view has it; nothing draws it, because the brief adds no screen. A tester reads it by opening those API URLs in a tab (the test plan says how).
8. **A test knob for the number**, `httpapi.Deps.Logic func() int` (nil: this build's own) and `apitest.Client.Logic`, like the fake clock. Without it no test could play "a release happened", which is the whole guarantee.

## Step 1: the number and the one helper

- `packages/clinical/src/logicVersion.ts`: `CURRENT_LOGIC` (1 today), `FIRST_LOGIC` (1: what a version published before S66 counts as), `LogicChange` (`id`, `from: number | "every"`, `why`, `safety`), `LOGIC_CHANGES` (**empty**: nothing is forked today) and the one helper `logicApplies(change, logic)`. `logicOf(n)` reads a stored number, falling back to `FIRST_LOGIC`.
  - **For Rahul (TypeScript):** `logicApplies` is three words of logic — `change.from === "every" || logic >= change.from`. "every" is the safety exception; a number is the ordinary case. The reason for each change is written beside it in the file, because the release notes and the hazard log quote it.
- `logicVersion.test.ts` is the example test: an ordinary improvement "from 2" reaches versions 2 and 3 but not 1; a safety fix reaches 1, 2 and 99; only a safety fix may say "every".
- Go: `apps/api/internal/logic` (`Current()`, `First()`, `Of()`), embedding the generated `logic.json`.

## Step 2: stamped, carried, stored, never rewritten

- **Migration 00055:** `questionnaire_versions.logic int NOT NULL DEFAULT 1 CHECK (logic >= 1)`, and `form_outputs.logic int` paired with the result by a CHECK (results stored before S66 are backfilled to 1).
- **Publish:** `PublishVersion` sets `logic = s.logic()`; a refused publish stamps nothing.
- **Send:** `evaluateSent` sends `Logic: logic.Of(version's number)`; the service answers with the number it used; Go stores it beside the build. The same for a sent PROMs form.
- **The browser:** `GET …/episodes/{eid}/hq` answers `logic` and (once sent) `checks: {evaluator, logic}`; the patient's form answers `logic`. Both are carried in the web app's types (`EpisodeHQ.logic`, the patient's `HQ.logic`) for the first forked rule to read.
- **Nothing stored is rewritten:** `TestNothingUpdatesOrDeletesAStoredResult` (internal/repocheck) proves the only statement that touches `form_outputs` is its INSERT, and `TestASentHQKeepsItsOwnLogicNumber` proves a result stored before a release is byte-for-byte the same after one.

### Tests added in steps 1 and 2

| Test | What it proves |
| --- | --- |
| `logicVersion.test.ts` (Vitest, 8 cases) | the number, Go's copy being in step, and the example of both kinds of change |
| `evaluate.test.ts` (2 new cases) | `/evaluate` and `/proms` answer with the number they worked the answers out with, and refuse one that isn't a number |
| `internal/logic` (Go, 2) | `Of()` falls back to the first number |
| `TestPublishStampsTheLogicNumber` (integration, 3) | a publish stamps this build's number; a new version of an old HQ gets the new one and the old keeps its own; a refused publish stamps nothing |
| `TestASentHQKeepsItsOwnLogicNumber` (integration, 3) | the service is told the version's number; a result stored before a release isn't rewritten; the clinician's view and the patient's form are given the same number |
| `TestNothingEverRewritesAStoredResult` (integration) | reading and validating the HQ leaves the stored result alone |
| `TestNothingUpdatesOrDeletesAStoredResult` (repocheck) | no query updates or deletes `form_outputs` |

## Step 3: `make logic-check`

```
make logic-check                      # this working tree against the last commit
make logic-check AGAINST=v1.4.0       # against the build that is live (a tag, a branch, a commit)
make logic-check ARGS=--list          # every case it runs, by name
make logic-check ARGS=--json          # the differences as JSON
make logic-check ARGS="--accepted /tmp/try.json"   # another accepted file (a try-out, or S70)
```

- **`apps/api/cmd/logic-cases`** (read-only) prints every published and draft version that holds a test case, with its trust, Question Sets and ASA rules. Go can't run a SurveyJS test case (CLAUDE.md's key rule), so it hands the rows over.
- **`tools/logic-check/logic-check.mjs`** unpacks the baseline's `packages/clinical` with `git archive` into `.logic-check/<commit>/` (gitignored), bundles it and the working tree's **separately** with esbuild, and loads both: each gets its own `survey-core` and its own property registry, so they can't affect each other. The **inputs** are always this working tree's (the stored HQs, and the fixtures in `apps/api/internal/evaluate/testdata`), so only the code differs.
- **`tools/logic-check/compare.mjs`** holds the rules as pure functions — what differs, who signed it off, what is printed — checked by `compare.test.mjs` (22 cases), which **`make test`** now runs (`node --test tools/logic-check/*.test.mjs`).
- **`tools/logic-check/accepted.json`** is the sign-off record (empty today), and **[README.md](../../../tools/logic-check/README.md)** says what to do when a difference is found.
- Exit codes: **0** nothing differs or all signed off, **1** a difference nobody signed off, **2** it couldn't run.

### Proved by hand (the brief's manual test focus 1)

A tester may not edit code, so this was done here, in the builder session, and **put straight back**:
one line of `packages/clinical/src/asa.ts` was changed to make every suggested ASA an emergency
(S39's own "E" scenario), and `make logic-check` reported:

```
3 cases give a different result: 0 signed off, 3 not.

  Trust A/E2E J11 0611 085028 31d9 v1 (draft)/Rules/Smoker
    - Suggested ASA II
    + Suggested ASA IIE
    NOT SIGNED OFF

  fixture/evaluate
    suggestedAsa.emergency: false → true
    …
  fixture/publish-problems/the same version with a passing test case has no problems
    problems[0]: (nothing) → {"set":"Rules","message":"Test case “Heart failure is ASA III” fails"}
```

— the trust, the HQ with its version and status, the Question Set, the case and both results, which
is exactly what the brief asks for. `asa.ts` was restored from a copy and `git status` shows it
unchanged. **Hand check for Rahul (or the verifier):** repeat that one-line change on a branch and
confirm the same report, since no tester may make it.

## Tests added in step 3

| Test | What it proves |
| --- | --- |
| `tools/logic-check/compare.test.mjs` (22 cases, `node --test`, in `make test`) | the case key, what counts as a difference, the accepted file's checks, which differences are signed off, stale entries, the field-level diff and what the report prints and exits with |
| `TestCollect` (integration, `cmd/logic-cases`) | every published and draft version that holds a test case is sent, with its trust, whole Question Sets and rules; one with no case at all isn't |

## Test results (29 Dec, before the first test round)

```
make lint             go vet + tsc: clean
make test             Go ./... ok; apps/web 626; apps/evaluate 31; packages/clinical 800; infra 150 passed; conductor ok; logic-check 22 pass, 0 fail
make test-integration ok (every package, exit 0)
make logic-check      1 difference (fixture/evaluate: logic (nothing) → 1), not signed off, exit 1 — S66's own change, and it disappears once this work is committed
```

**`make e2e` was not run:** the app isn't running during the build phase and automatic mode says the
builder must not start or stop `make dev`. The conductor runs the app for the test round, and the
verifier runs `make e2e`. Nothing in this session changes a journey's behaviour: the API only gained
fields, and no screen changed.


## After test report 1 (29 Dec): no failures, five notes answered

Nothing failed, so no behaviour was wrong. Three of the tester's notes are real rough edges in the
**sign-off record** itself — the part of this that has to be trustworthy — so they were fixed
test-first; two needed only words.

| Note | What was done |
| --- | --- |
| 1. `make logic-check` exits 2 whatever happened, because make turns any failed recipe into its own 2, so "a difference nobody signed off" (1) and "it couldn't run" (2) looked the same | **Fixed in the Makefile:** the target now ends with `logic-check exited <n> (1 = a difference nobody has signed off, 2 = it couldn't run)`, so a person reading the terminal can tell which it was. The **script's** own codes are unchanged (0/1/2), which is what S70's pipeline will read. The README says so, and T-01, T-04 and T-05 in the test plan now expect make's 2 with that line. |
| 2. T-12's Validate can only be reached after re-opening the review, because the seeded HQ auto-triages every send | **Test plan corrected** (T-12 now starts by signing in as Alex Author and pressing **Re-open HQ review**). No code change: auto-triage on a Low risk rule is S42's own behaviour, and the tester reached the case. |
| 3. A sign-off could name a case that no longer differs and nothing said so, as long as **another** of its case names still matched | **Fixed:** `staleAccepted` now reports stale case names entry by entry, not whole entries only (`{id, cases, whole}`), and the report prints `  <id>: <the names>` with "(the whole sign-off)" where none matched. A stale name can no longer sit in the file for ever behind a live one — which is the whole point of naming them. |
| 4. Two `accepted` entries could share an `id`, and the first silently won | **Fixed:** `readAccepted` refuses a repeated id, naming it. A sign-off record where one entry hides behind another is not a record. |
| 5. A missing or half-written `--accepted` (or `--cases`) file printed a bare JavaScript message (`ENOENT …`, `Unexpected end of JSON input`) with nothing to say what it was reading | **Fixed:** one `readJson(file, what)` in `logic-check.mjs`, so every refusal is a sentence beginning `logic-check:` and naming the file, like T-04's and T-05's. Exit 2 as before. |
| 6. Migration 00055 fills in `form_outputs.logic = 1` on results already stored, which reads oddly beside "nothing already stored is ever rewritten" | **No change; for the verifier.** The migration *creates* the column and fills it with the number those results were in fact worked out with (logic 1: every build before S66 is logic 1 by definition, `FIRST_LOGIC`). The guarantee is that **no release ever changes a result**, which `TestNothingUpdatesOrDeletesAStoredResult` keeps by proving `form_outputs` is insert-only, and `TestASentHQKeepsItsOwnLogicNumber` by proving a result stored before a release is byte-for-byte the same after one. The alternative — leaving the column NULL on old rows — would have meant every reader guessing, and the guess would have been 1 anyway. |

### Tests added in the fix round

| Test | What it proves |
| --- | --- |
| `compare.test.mjs`, 3 new cases | a repeated `id` is refused; a stale case name inside an otherwise-live entry is reported, with `whole` false; the report names it (`one: gone`) and still exits 0, because a stale name stops nothing |
| `tools/logic-check/cli.test.mjs` (5 cases, `node --test`, in `make test`) | every refusal before anything is read from the database is one sentence beginning `logic-check:` and naming the file: an accepted file that isn't there, one that isn't JSON, a cases file that isn't JSON, an unknown option, a baseline that isn't a commit — each exit 2. It needs no database. |

### Test results (29 Dec, after the fix round)

```
make lint             go vet + tsc: clean (exit 0)
make test             exit 0; logic-check 30 pass, 0 fail (22 + 3 new in compare, 5 in cli)
make test-integration exit 0, every package ok
make logic-check      the same 1 difference (fixture/evaluate: logic (nothing) → 1), not signed off;
                      script exit 1, make exit 2, and the new last line says which
make logic-check AGAINST=not-a-commit   refused in one sentence; script exit 2, make exit 2
make e2e              151 passed, 5 skipped, exit 0 (17m 40s) against the running app
```

`make e2e` **was** run this time: the app was still up after the test round, so hand check 3 below is
done. Every journey passes.

## Hand checks for Rahul (a tester can't do these)

1. **Change one of our clinical rules and watch the check bite.** One line of
   `packages/clinical/src/asa.ts` was changed here and put straight back (the report is quoted
   above); repeat it on a branch to see the same. No tester may edit code, so the only difference
   `make logic-check` could find in the test round was S66's own.
2. **The phone-size case (T-11)** was run in a real Chromium at 390×844 rather than in the tester's
   own window, which refused every resize on that machine. A two-minute look in your own Chrome if
   you want it re-checked.
3. ~~**`make e2e`**~~ — done after the test round, against the app the conductor left running:
   **151 passed, 5 skipped**. Nothing here changes a journey (the API only gained fields and no
   screen changed), and nothing did.

## Suggested commits (updated)

1. `clinical: the clinical logic number, with the one helper for a safety fix` (step 1).
2. `api: a published HQ keeps the logic it was published with` (step 2, migration 00055).
3. `tools: make logic-check compares a release's results against the last one` (step 3).
4. `tools: the sign-off record names a stale case and refuses a repeated id` (the fix round: notes 3, 4 and 5, with `cli.test.mjs` and the Makefile's exit line).
5. `api: an evaluate build from before S66 never stores logic 0` (verification finding 2: `logic.Of` at both store sites, `Recorder.OldBuild()`, `TestAnOldEvaluateBuildNeverStoresLogicZero`).
6. `tools: logic-check needs no database to refuse, and never drops a case to a repeated name` (verification findings 1 and 3: the baseline checked first, the one-sentence "the HQs can't be read", `freeKey`, and the new cases in `cli.test.mjs` and `compare.test.mjs`).
7. `docs: S66 built, tested and verified` (step 4, the test-plan corrections, the plan and session status, and decisions.md).

## After verification 1 (29 Dec): three findings, each fixed test-first

| Finding | What was done |
| --- | --- |
| 1. `make test` needed a database, so the pipeline's `make lint test` (run **before** Postgres starts, with no `.env`) would have failed and nothing would deploy | **Fixed in `tools/logic-check/logic-check.mjs`:** the baseline commit is now checked **first** (`baselineSha`, split out of `baselineTree`, which keeps the unpacking), so nothing reads the database until a run is going to work; and a database that is down is one sentence beginning `logic-check:` (`the HQs can't be read: …`, with go's own stderr captured, not inherited, so it is the only line printed) like every other refusal — which is what test report 1's note 5 asked for. Three new cases in `cli.test.mjs` keep the "no database" claim: `DATABASE_URL` unset, a dead port, and a bad baseline with no `DATABASE_URL`. **Proved the pipeline's way:** `.env` moved aside and `make lint test` run — exit 0. |
| 2. A stored result could be given `logic` **0**, a number the rest of the code says is impossible, when the evaluate service answered none (a build from before S66; on AWS the Lambdas are updated one after another) | **Fixed:** `stored := int32(logic.Of(res.Logic))` at both store sites (`httpapi/patient.go`, `httpapi/proms_forms.go`) — `logic.Of` already means "what a build with no number counts as". The Recorder gained **`OldBuild()`**, which leaves the number out of every reply, and `TestAnOldEvaluateBuildNeverStoresLogicZero` (integration) covers a sent HQ and a sent PROMs form: both store `logic.First()`, never 0. |
| 3. Two questionnaires in one trust may share a name (there is no unique index on `questionnaires (org_id, name)`), and the second case's result **replaced** the first's in the comparison — a case silently dropped from a release gate | **Fixed:** `freeKey(taken, key)` in `compare.mjs` numbers a repeated name (`… #2`, `… #3`), `results()` uses it and collects the names it happened to, and the report's last line says which they were. Both builds walk the same cases in the same order, so the same case is numbered the same on each side and the two still line up. The README's "What it does not cover" says a sign-off naming such a case covers every case with that name. |

### Tests added in the verification round

| Test | What it proves |
| --- | --- |
| `tools/logic-check/cli.test.mjs`, 3 new cases (8 in all) | with `DATABASE_URL` unset, the refusal is `logic-check: DATABASE_URL is not set …`; with it pointing at a dead port, `logic-check: the HQs can't be read: …` and nothing else; and a baseline that isn't a commit is refused **before** either, so `make test` needs no database |
| `compare.test.mjs`, 3 new cases (28 in all) | `freeKey` keeps a free name, numbers the second case with the same name rather than replacing the first, and goes on numbering |
| `TestAnOldEvaluateBuildNeverStoresLogicZero` (integration, two subtests) | a reply with no clinical logic number stores `logic.First()`, not 0, for a sent HQ and for a sent PROMs form |

Proved by hand as well (a tester can't): a cases file with one version duplicated, run with `--list`, lists **128** cases instead of 127 and ends `1 case name is used by more than one case (each later one is listed as “… #2”): Trust A/… /Rules/Smoker`.

### Test results (29 Dec, after the verification round)

```
make lint                      exit 0
make test                      exit 0; logic-check 36 pass, 0 fail (28 compare + 8 cli)
make lint test  (with .env moved aside, as in CodeBuild)   exit 0 — finding 1 is gone
make test-integration          exit 0, every package ok (httpapi 44.8s)
make logic-check               the same 1 difference (fixture/evaluate: logic (nothing) → 1), not
                               signed off; script exit 1, make exit 2 with its own last line
make logic-check AGAINST=not-a-commit   refused in one sentence before any read; exit 2
make logic-check ARGS=--json   unchanged, with `repeated: []` beside the counts
```

`make e2e` was not re-run: nothing in this round touches a screen or a journey (two Go lines at the
store sites, a test-only Recorder knob, and the check tool). The verifier's run was green (151
passed, 5 skipped).

## After test report 2 (29 Dec): all passed, nothing to fix

[Test report 2](test-report-2.md) re-ran **every** case, not only the regression ones, because the
verification round had changed code (`logic-check.mjs`'s baseline-first order and its one-sentence
"the HQs can't be read", `logic.Of` at the two Go store sites, `Recorder.OldBuild()`, and
`compare.mjs`'s `freeKey`). **14 run, 14 passed, 0 failed, 0 blocked, T-14 skipped again** because
PROMs are off at Hospital A1 on a freshly seeded database, exactly as the plan allows.

The tester confirmed each of the three verification fixes from the outside:

| Finding | What the tester saw |
| --- | --- |
| 1. `make test` needed a database | `DATABASE_URL` at a dead port gives exactly one line, `logic-check: the HQs can't be read: … (is the database up? …)`, and nothing else; exit 2. An unknown option and a missing or half-written accepted file are each one `logic-check:` sentence too. |
| 2. `logic` 0 from an old evaluate build | A result stored on **24 December** by `clinical@ff7927ec2691` reads back `"logic": 1` with the old build's name kept; **0 of 6,174** `form_outputs` rows hold a result without a logic number. |
| 3. A repeated questionnaire name dropping a case | `--json` carries `repeated: []` beside the counts; `--list` still names 127 cases from 118 versions. |

**No code changed in this round.** The only edits are the docs this session owns: the plan's Status,
`docs/plans/README.md`, `docs/sessions/README.md` (S66 → Tested, report 2) and `docs/decisions.md`
(the re-test recorded under S66).

### Test results (29 Dec, after test report 2)

```
make lint   exit 0 (go vet with the integration tag + tsc --noEmit)
make test   exit 0; logic-check 36 pass, 0 fail (28 compare + 8 cli)
```

`make test-integration`, `make logic-check` and `make e2e` were not re-run: nothing but Markdown
changed since the verification round's green run (integration exit 0 every package, `make e2e` 151
passed / 5 skipped). `make test` was re-run because `internal/repocheck` reads the repository's own
files, so a docs edit can fail it; it didn't.

### The tester's one note for the verifier

Report 2 repeats report 1's note 6 — migration 00055 filling `form_outputs.logic = 1` on results
already stored reads a little oddly beside "nothing already stored is ever rewritten". It is
answered in full above (after test report 1, note 6) and in [decisions.md](../../decisions.md) §2:
the migration *creates* the column and fills it with the number those results were in fact worked out
with, and the guarantee — no release ever changes a result — is kept by
`TestNothingUpdatesOrDeletesAStoredResult` and `TestASentHQKeepsItsOwnLogicNumber`.
