# S66 verification

## Verification 2 — 29 December 2026 (automatic mode, conductor)

**Verdict: Verified.**

Verification 1's three findings are all genuinely fixed, and each fix was checked here from the
outside rather than taken on trust: `make test` now needs no database (both failing cases from
verification 1 pass with `DATABASE_URL` unset *and* pointing at a dead port), `logic.Of` guards both
store sites with `TestAnOldEvaluateBuildNeverStoresLogicZero` behind it, and `freeKey` numbers a
repeated case name instead of dropping the later case.

The whole change was read again line by line against the brief and plan C10 part 4. Everything the
brief asks for is there and nothing beyond it; every automated suite is green; the release gate was
proved to bite by changing a real clinical rule here (`packages/clinical/src/asa.ts`, restored, the
tree clean afterwards); and the new fields, the tenant checks and the staff and patient screens were
exercised against the running app.

### Findings

**None that block.** Three observations, none worth a fix now:

1. **`GetFormChecks` takes the latest `form_outputs` row, which may be an error row** —
   `apps/api/db/queries/episodes.sql:495`. The row's `evaluator_version` and `logic` are then NULL,
   so `episodeHQ` omits `checks` altogether even though an earlier successful result is still what
   the episode is shown from. Only reachable if a form is sent twice and the second call fails, and
   nothing reads the field yet (the brief adds no screen), so the honest reading of
   "what the stored result says about itself" holds. Worth a line if the field is ever drawn.
2. **`freeKey`'s numbering assumes both builds yield the same cases in the same order** —
   `tools/logic-check/compare.mjs:33`. They do, because the inputs are this working tree's, but a
   release that changed `testCasesOf` itself (how many cases a Question Set yields) would shift the
   `… #2` numbering and compare a different pair. The effect would be *extra* reported differences,
   never a silently dropped case, which is the failure mode that matters. The README's
   "What it does not cover" already warns about same-named cases.
3. **Preopsis's own published versions are stamped with `logic.Current()` directly**
   (`httpapi/assessments.go:157`, `httpapi/pathway_episode.go:134`), not through `s.logic()`, so a
   test can't play a release for an assessment's or an instrument's version as it can for a trust's.
   Deliberate (build notes, decision 4) and harmless: those versions are Preopsis's own and are
   republished whenever their wording changes.

Report 1's and report 2's standing note — **migration 00055 filling `form_outputs.logic = 1` on
results already stored** — is answered correctly and needs nothing. The migration *creates* the
column; filling it with 1 records the number those results were in fact worked out with, because
every build before S66 is logic 1 by definition (`FIRST_LOGIC`). The guarantee the brief asks for is
that **no release ever changes a result**, and that is kept by `form_outputs` being insert-only
(`TestNothingUpdatesOrDeletesAStoredResult`) and by `TestASentHQKeepsItsOwnLogicNumber`. Leaving the
column NULL on old rows would have made every reader guess, and the guess would have been 1.

---

### What was checked, and what held

**Verification 1's findings, each re-proved here**

| Finding | Proved by |
| --- | --- |
| 1. `make test` needed a database | `env -u DATABASE_URL node --test tools/logic-check/*.test.mjs` → **36 pass, 0 fail**; with `DATABASE_URL` at a dead port, **8 pass** in `cli.test.mjs`, including "checks the baseline before it reads anything". The order in `logic-check.mjs:216-219` is now `readJson` → `baselineSha` → `loadCases`, and a dead database is one `logic-check:` sentence with go's stderr captured, not inherited. |
| 2. `logic` 0 from an old evaluate build | `logic.Of(res.Logic)` at `httpapi/patient.go:884` and `proms_forms.go:306`; `Recorder.OldBuild()` leaves the number out of every reply; `TestAnOldEvaluateBuildNeverStoresLogicZero` covers a sent HQ and a sent PROMs form, both storing `logic.First()`. |
| 3. A repeated questionnaire name dropping a case | `freeKey` (`compare.mjs:33`) numbers the later case `… #2` and `results()` collects the names it happened to; the report's last line names them. Three new cases in `compare.test.mjs`. |

**Scope against the brief.** The number (`packages/clinical/src/logicVersion.ts`,
`apps/api/internal/logic`, written across by `npm run logic -w packages/clinical`, with
`logicVersion.test.ts` failing if the two drift); the one helper `logicApplies` with `LOGIC_CHANGES`
**empty** and both kinds of change in the example test, the `"every"` safety exception with its
reason written beside it; stamped at publish, carried to the evaluate service and to both browsers;
nothing stored rewritten; and `make logic-check` with a sign-off record. No new screen and no new
route, as the brief says. Nothing beyond it.

**Tests.** No new HTTP routes, so the five-case rule has nothing new to cover: the routes that
gained fields keep their own cases (`trusts_integration_test.go:71,94` for another trust's data and
no sign-in on `…/hq`, `validation_integration_test.go:119` for a made-up episode). New coverage:
`TestPublishStampsTheLogicNumber` (happy path, a release not restamping a published version, a
refused publish stamping nothing — the wrong-role case), `TestASentHQKeepsItsOwnLogicNumber`,
`TestNothingEverRewritesAStoredResult`, `TestAnOldEvaluateBuildNeverStoresLogicZero`, `TestCollect`,
`internal/logic`, `internal/repocheck/stored_results_test.go`, `logicVersion.test.ts` (8),
`evaluate.test.ts` (invalid input: a `logic` that isn't a number is refused on both ops),
`compare.test.mjs` (28) and `cli.test.mjs` (8).

**Tenant isolation**, proved live as Cara Clinician (Hospital A1 only) against the running app:

| | |
| --- | --- |
| `…/o/{A}/h/{A1}/episodes/{ep}/hq` | 200, `"logic": 1`, `"checks": {"evaluator":"clinical@f12f8cf626b1-dirty","logic":1}` |
| the same episode under **Trust B's** id | **404** `{"error":"Hospital not found."}` |
| the same episode under **Hospital A2** (not hers) | **404** `{"error":"Hospital not found."}` |
| a made-up episode id in Trust A | **404** `{"error":"Episode not found."}` |
| signed out | **401** `{"error":"Please sign in."}` |

`GetFormChecks` takes only a form id, but is reached only through `loadEpisode`'s `requireHospital`
with `e.HqFormID` from the scoped row, so it opens no new way in. `form_outputs.id` is a **bigint**
with the index `(episode_form_id, id)`, so `ORDER BY id DESC LIMIT 1` really is the latest row.
`cmd/logic-cases` reads questionnaire versions and chapters only — no patient data, no answers, and
it writes nothing.

**Nothing hardcoded for the UK (A-20):** the grep prints only pre-existing comments and test files
(`lib/format.ts`, `support.test.ts`, `format.test.ts`, `signin.test.ts`, `info.test.ts`); nothing new
and nothing in `tools/logic-check` or `internal/logic`.

**Security.** No secrets or connection strings added (`logic-check` reads `DATABASE_URL` from the
environment, and `go run ./cmd/logic-cases` is passed it explicitly). No patient data in logs or
messages: the new fields are two integers and a build string, and the error log still names only the
form id. The patient router gained only `logic` on the form; `chapter.ForPatient` is untouched. The
new `form_outputs` check `(result IS NULL) = (logic IS NULL)` holds on the failure path too, which
writes the error with no logic (`patient.go:877`, `proms_forms.go:303`).

**Generated code.** `make sqlc` regenerates `apps/api/internal/db` byte for byte — the committed
generated code matches the queries exactly (the same six files, the same line counts).

**Docs.** `docs/decisions.md` carries the full S66 entry with the verification round's three fixes,
`docs/plans/c10-go-live.md`, `docs/plans/README.md` and `docs/sessions/README.md` are current,
`CLAUDE.md` gained the architecture paragraph and the `make logic-check` line, and
`tools/logic-check/README.md` says what to do when a difference is found — including that an agent
never fills `accepted.json` in, and an honest "What it does not cover". Verification 1's one wrong
line (`no database needed`) is now true.

**The brief's hand check 1, done here, not taken on trust.** One line of
`packages/clinical/src/asa.ts:100` was changed so every suggested ASA becomes an emergency (S39's own
"E" scenario) and restored immediately (`git status` clean, no `.bak` left). `make logic-check`
reported exactly what the brief asks for:

```
3 cases give a different result: 0 signed off, 3 not.

  Trust A/E2E J11 0611 085028 31d9 v1 (draft)/Rules/Smoker
    - Suggested ASA II
    + Suggested ASA IIE
    NOT SIGNED OFF
  fixture/evaluate
    suggestedAsa.emergency: false → true
  fixture/publish-problems/the same version with a passing test case has no problems
    problems[0]: (nothing) → {"set":"Rules","message":"Test case “Heart failure is ASA III” fails"}
```

With the same change in place and a sign-off file in the scratchpad covering those three cases, the
run ends "Every difference is signed off", **exit 0**, and still names the one case name in the file
that matched nothing (`verify-2-try: a name nothing matches`) — test report 1's note 3, proved from
the outside.

**The real evaluate service, not the fake** (`:8090`, against the running `make dev`): `GET /health`
answers `{"ok":true,"evaluator":"clinical@f12f8cf626b1-dirty","logic":1}`; `POST /evaluate` with the
shared fixture answers `logic 1` for 1, **`logic 7` for 7** (so the number really is the version's and
not the build's), `logic 1` when none is sent, and **400 `logic must be a number`** for `"2"`. The
same guard is on `/proms`.

**In the browser** (Claude in Chrome, against the app the conductor left running): a patient resumed
their invite link, gave their date of birth and reached their own home and episode page; the staff
episode page, the POA Summary and a Question Set's Validate view all render as before. **Nothing on
any screen mentions a logic number**, as the brief intends, and no console errors or page errors on
any of them.

### Test results

```
make lint             exit 0 (go vet with the integration tag; tsc --noEmit in all three workspaces)
make test             exit 0 — Go ./... ok; web, evaluate, clinical, infra, conductor;
                      logic-check 36 pass, 0 fail (28 compare + 8 cli)
env -u DATABASE_URL node --test tools/logic-check/*.test.mjs   36 pass, 0 fail (finding 1 is gone)
DATABASE_URL=<dead port> node --test tools/logic-check/cli.test.mjs   8 pass, 0 fail
make test-integration exit 0 — every package ok, httpapi 32.4s, cmd/logic-cases, internal/logic, repocheck
go test -count=1 ./internal/repocheck   ok (the incumbent is named nowhere)
make sqlc             the generated db package is unchanged
make logic-check      1 difference (fixture/evaluate, `logic: (nothing) → 1` — S66's own, and it
                      goes once this work is committed); script exit 1, make exit 2 with its own line
make logic-check + a one-line change to asa.ts   3 differences, named as the brief asks; restored
make logic-check ARGS="--accepted <scratchpad>"  exit 0, signed off, and the stale name named
make e2e              exit 0 — **151 passed, 5 skipped** (17m 28s) against the running app
```

### Hand checks for Rahul

1. **The phone-size case (T-11)** was run by the tester in a real Chromium at 390×844, because the
   Claude in Chrome window on this machine refuses to go narrow. Nothing in this session changes a
   screen, so this is a two-minute look if you want it.
2. ~~**Changing one of our clinical rules to watch the check bite**~~ — done in both verifications.
3. **`accepted.json` is yours to write.** It ships empty, and no agent fills it in: the first real
   difference needs the hazard log, the clinical safety officer and your name in that file.

### Commits made

One per plan step, each with its tests, and the docs on their own. The fix round's and verification
round's changes sit in the step they belong to, because they are further hunks in the same files
(for example `logic.Of` at the two store sites is in `patient.go` and `proms_forms.go`, which step 2
rewrites), and splitting one file's hunks across two commits would leave neither building cleanly.

1. `clinical: the clinical logic number, with the one helper for a safety fix` — step 1:
   `packages/clinical/src/logicVersion.ts` and its test, `scripts/logic.mjs`, `src/index.ts`,
   `package.json`, `apps/api/internal/logic/`.
2. `api: a published HQ keeps the logic it was published with` — step 2: migration 00055, the
   queries and the generated `internal/db`, `internal/evaluate` with its fixtures, the httpapi
   handlers, `apitest`, `apps/evaluate`, `packages/clinical/src/evaluate.ts`, the web types, and
   their tests (`clinical_logic_integration_test.go`, `repocheck/stored_results_test.go`).
   Includes verification 1's finding 2 (`logic.Of` at both store sites, `Recorder.OldBuild()`).
3. `tools: make logic-check compares a release's results against the last one` — step 3:
   `tools/logic-check/`, `apps/api/cmd/logic-cases/`, the `Makefile` target, `.gitignore`.
   Includes the fix round (a stale case name, a repeated id, one-sentence refusals, the exit line)
   and verification 1's findings 1 and 3 (the baseline checked first, `freeKey`).
4. `docs: S66 built, tested and verified` — step 4: `docs/` and `CLAUDE.md`.

## Verification 1 — 29 December 2026 (automatic mode, conductor)

**Verdict: Needs fixes.**

One finding must be fixed: a test this session added to `make test` **needs the database**, and the
pipeline runs `make lint test` before it starts Postgres and with no `.env`, so `make test` fails
there. Two smaller findings are judgement calls for the builder.

Everything else holds up. The brief is done, the whole change was read line by line, every automated
suite is green, `make logic-check` was run four ways (including the brief's own hand check — a real
one-line change to `packages/clinical/src/asa.ts`, put straight back), and the new fields and the
tenant checks were proved against the running app in Chrome.

---

### Findings, worst first

#### 1. `make test` fails without a database, and would fail in the pipeline — `tools/logic-check/logic-check.mjs:181`

`main()` reads the HQs **before** it checks the baseline commit:

```js
const accepted = readAccepted(readJson(o.accepted, "the accepted file"));
const dump = loadCases(o.cases);        // line 181: needs DATABASE_URL and a live Postgres
const base = baselineTree(o.against);   // line 182: the commit is only checked here
```

So `cli.test.mjs:57` ("refuses a baseline that isn't a commit", `tools/logic-check/cli.test.mjs:57-62`)
reaches `loadCases` first. Its own header says *"It needs no database: each case is refused before
anything is read from one"*, and `docs/decisions.md` repeats *"(5 cases, in `make test`, no database
needed)"* — neither is true:

```
$ env -u DATABASE_URL node --test tools/logic-check/cli.test.mjs
  ✖ refuses a baseline that isn't a commit
    expected /^logic-check: there is no commit not-a-commit/
    actual   'logic-check: DATABASE_URL is not set, so the HQs can't be read …'

$ DATABASE_URL='…localhost:5999…' node --test tools/logic-check/cli.test.mjs   # database down
  ✖ refuses a baseline that isn't a commit
    actual   'Command failed: go run ./cmd/logic-cases … connection refused'
```

**Why it matters.** `make test` now runs `node --test tools/logic-check/*.test.mjs`
(`Makefile:74`), and CLAUDE.md states `make test` needs **no database**. More concretely,
`infra/pipeline_stack.py:36-41` runs

```
make lint test PYTHON=python3                 # ← here
docker run -d --name ci-db … postgres:17      # Postgres starts only after
make test-integration DB_UP=
```

A CodeBuild checkout has no `.env`, so `DATABASE_URL` is unset and this test fails — **the synth
step stops, and nothing deploys**. (The pipeline isn't running today, but S69–S71 turn it on, and
S70 is `logic-check` in the pipeline, so this would be found the hard way.) It also breaks `make
test` for anyone whose Docker isn't up.

**Suggested fix (small, test-first):** check the baseline before reading the cases — move
`baselineTree(o.against)` above `loadCases(o.cases)` in `main()`. Nothing else depends on the order.
While there, wrap the `go run ./cmd/logic-cases` failure in a `readJson`-style sentence
(`logic-check: the HQs can't be read: …`) so a database that is down is one line beginning
`logic-check:` like every other refusal — which is what the session's own note 5 was about. Add a
case to `cli.test.mjs` that runs with `DATABASE_URL` unset *and* one pointing at a dead port, so the
"no database" claim is kept by a test rather than by the shell that happens to run it.

#### 2. A stored result can be given logic `0`, a number the rest of the code says is impossible — `apps/api/internal/httpapi/patient.go:884` and `proms_forms.go:306`

```go
stored := int32(res.Logic)
… db.AddFormOutputParams{… Logic: &stored}
```

`res.Logic` is whatever the evaluate service answered. `decodeResult`
(`apps/api/internal/evaluate/evaluate.go:298-305`) only insists on `Evaluator != ""`, so a service
build from **before** S66 answers no `logic` and Go stores `0`. Nothing stops it: the migration's
only constraint on `form_outputs` is `(result IS NULL) = (logic IS NULL)`
(`00055_clinical_logic.sql`), and `questionnaire_versions`' `CHECK (logic >= 1)` doesn't apply here.
`logicVersion.test.ts:23` says of exactly this value: *"never stored, so not trusted"*.

This is reachable on AWS during a deploy — `staff-api`, `patient-api` and `evaluate` are separate
Lambdas updated one after another — and locally whenever `apps/evaluate` is stale. The harm is small
(nothing reads the column to decide anything yet, and `0` is obviously wrong rather than plausibly
wrong), but this column is the record the whole session exists to make trustworthy.

**Suggested fix:** `stored := int32(logic.Of(res.Logic))` in both places — `logic.Of` already means
"what a build with no number counts as", which is precisely right here — or a
`CHECK (logic IS NULL OR logic >= 1)` on `form_outputs` so it can never be written. A test with a
`Recorder` that answers no logic would pin it.

#### 3. Two HQs with the same name in one trust silently share a case key — `tools/logic-check/compare.mjs:12`

`caseKey` is `${trust}/${questionnaire} v${version} (${status})/${set}/${name}`, and `results()`
puts them in a `Map` (`logic-check.mjs:127`). `questionnaires` has **no** unique index on
`(org_id, name)` (checked: only `questionnaire_versions (questionnaire_id, version_no)`,
`questionnaires_assessment_key`, `questionnaires_proms_key`), so a trust may hold two
questionnaires called the same thing. Two cases would then collide and one would be **dropped from
the check without a word** — in a release gate, a silently skipped case is the one failure mode that
matters. No duplicate names exist in this database, so nothing is wrong today.

**Suggested fix:** either put the questionnaire's id (or the version's) in the key, or make
`results()` notice a key it has already set and say so. A line in the README's "What it does not
cover" would be the cheapest honest alternative.

---

### What was checked, and what held

**Scope against the brief.** All four build items are there and nothing beyond them:
the number (`packages/clinical/src/logicVersion.ts`, `apps/api/internal/logic`), one helper
(`logicApplies`) with `LOGIC_CHANGES` empty and both kinds of change in the example test, the
`"every"` safety exception with its reason written beside it, "nothing stored is rewritten"
(`internal/repocheck/stored_results_test.go` keeps `form_outputs` insert-only), and `make
logic-check` with a sign-off record. No new screen, as the brief says. No new HTTP routes, so the
five-case rule has nothing new to cover; the routes that gained fields keep their own cases, and
`TestPublishStampsTheLogicNumber` / `TestASentHQKeepsItsOwnLogicNumber` add the happy path, the
wrong role (a refused publish stamps nothing) and a release that must not restamp.

**Tenant isolation**, proved live as Cara Clinician against the running app:

| | |
| --- | --- |
| `…/o/{A}/h/{A1}/episodes/{ep}/hq` | 200, `"logic": 1`, `"checks": {"evaluator":"clinical@f12f8cf626b1-dirty","logic":1}` |
| the same episode under Trust B's ids | **404** `{"error":"Hospital not found."}` |
| a made-up episode id in Trust A | **404** `{"error":"Episode not found."}` |
| signed out (no cookie) | **401** `{"error":"Please sign in."}` |

`GetFormChecks` takes only the form id, but it is reached solely through `loadEpisode`'s
`requireHospital`, with `e.HqFormID` from the scoped row, so it adds no new way in. `cmd/logic-cases`
reads questionnaire versions and chapters only — no patient data, no answers.

**Nothing hardcoded for the UK (A-20):** the grep prints only pre-existing comments in
`apps/web/src/lib/format.ts` and `internal/patient/patient.go`; nothing new, and nothing in
`tools/logic-check`.

**Security:** no secrets or connection strings added; `logic-check` reads `DATABASE_URL` from the
environment. No patient data in logs or messages — the new fields are two integers and a build
string. The patient router gained only `logic` on the form (`writeForm`), and `chapter.ForPatient`
is untouched.

**Generated code:** `make sqlc` regenerates `apps/api/internal/db` byte for byte — the committed
generated code matches the queries.

**Docs:** `docs/decisions.md` has the full S66 entry (and the separate answers entry),
`docs/plans/c10-go-live.md`, `docs/plans/README.md` and `docs/sessions/README.md` are all updated,
and `tools/logic-check/README.md` says what to do when a difference is found, including that an
agent never fills `accepted.json` in. One line of `docs/decisions.md` is wrong because of finding 1
("no database needed").

**The brief's hand check 1, done here, not taken on trust.** One line of
`packages/clinical/src/asa.ts:100` was changed to make every suggested ASA an emergency (S39's own
"E" scenario) and restored immediately (`git status` clean). `make logic-check` reported exactly
what the brief asks for:

```
3 cases give a different result: 0 signed off, 3 not.

  Trust A/E2E J11 0611 085028 31d9 v1 (draft)/Rules/Smoker
    - Suggested ASA II
    + Suggested ASA IIE
    NOT SIGNED OFF
  fixture/evaluate
    suggestedAsa.emergency: false → true
  fixture/publish-problems/the same version with a passing test case has no problems
    problems[0]: (nothing) → {"set":"Rules","message":"Test case “Heart failure is ASA III” fails"}
```

**The sign-off mechanism**, exercised four ways: the unsigned run exits **1** and names the case; the
same run with a `--accepted` file in the scratchpad exits **0**, names who signed it off and when,
**and** reports the one case name in the file that matched nothing; a baseline that isn't a commit
and an unreadable accepted file are each one sentence beginning `logic-check:`, exit **2**. `make`'s
last line (`logic-check exited 1 (1 = …, 2 = …)`) does what test report 1's note 1 asked.

### Test results

```
make lint             exit 0 (go vet with the integration tag; tsc --noEmit in all three workspaces)
make test             exit 0 — Go ./... ok; apps/web 626; apps/evaluate 31; packages/clinical 800;
                      infra 150; conductor 55; logic-check 30 (node --test)
make test-integration exit 0 — every package ok, including httpapi (40.3s), cmd/logic-cases,
                      internal/logic and repocheck
go test ./internal/repocheck   ok (the incumbent is named nowhere)
make sqlc             the generated db package is unchanged
make e2e              exit 0 — 151 passed, 5 skipped (16m 58s) against the running app
make logic-check      1 difference (fixture/evaluate, `logic: (nothing) → 1` — S66's own, and it
                      goes once this work is committed), not signed off; script exit 1, make exit 2
make logic-check --accepted <a file in /tmp>   exit 0, signed off, and the stale name named
make logic-check AGAINST=not-a-commit          refused in one sentence, exit 2
env -u DATABASE_URL node --test tools/logic-check/cli.test.mjs   **1 of 5 fails** (finding 1)
```

### Hand checks for Rahul

1. **The phone-size case (T-11)** was run by the tester in a real Chromium at 390×844 rather than in
   the Claude in Chrome window, which refused every resize on that machine. Nothing in this session
   changes a screen, so this is a two-minute look if you want it.
2. ~~**Changing one of our clinical rules to watch the check bite**~~ — done in this verification,
   quoted above.

### Suggested commits (once the findings are settled)

1. `clinical: the clinical logic number, with the one helper for a safety fix` — `packages/clinical/src/logicVersion.ts`, `logicVersion.test.ts`, `scripts/logic.mjs`, `src/index.ts`, `package.json`, `apps/api/internal/logic/`.
2. `api: a published HQ keeps the logic it was published with` — migration 00055, the queries and generated `internal/db`, `evaluate.go`, `questionnaires.go`, `patient.go`, `proms_forms.go`, `assessments.go`, `pathway_episode.go`, `validation.go`, `router.go`, `apitest.go`, `apps/evaluate`, `packages/clinical/src/evaluate.ts`, the web types, the fixtures, and their tests (`clinical_logic_integration_test.go`, `repocheck/stored_results_test.go`).
3. `tools: make logic-check compares a release's results against the last one` — `tools/logic-check/`, `apps/api/cmd/logic-cases/`, the `Makefile` target, `.gitignore`.
4. `tools: the sign-off record names a stale case and refuses a repeated id` — the fix round, with `cli.test.mjs` and the Makefile's exit line.
5. `docs: S66 built and tested` — `docs/`, `CLAUDE.md`.
