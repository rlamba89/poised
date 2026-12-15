# S60 verification: the care-pathway timeline

## Verification 1 (15 Dec 2026, automatic mode)

**Verdict: Verified.**

The diff does what [the brief](brief.md) and [answers.md](answers.md) ask, and nothing much more. The
five integration cases are there for every new route, the tenancy is scoped, nothing is hardcoded for
the UK, and `make lint`, `make test` and `make test-integration` are all green on a fresh run from
this tree. `make e2e` is 138 passed / 1 failed, and the one failure is this local database, proved
below — it is S16's journey, and nothing S60 touched is in its path.

### What I checked myself

**Read:** [brief.md](brief.md), [answers.md](answers.md), [build-notes.md](build-notes.md),
[test-plan.md](test-plan.md), [test-report-1.md](test-report-1.md) (13/2/2, F1–F12) and
[test-report-2.md](test-report-2.md) (**17 passed, 0 failed, 0 blocked**, every finding re-checked).
There is no plan row: S60's plan column is "—" (PB-741), and C9 was marked Done by S59.

**Scope.** Everything the brief's Build list asks for is present: `internal/pathway` (steps, five
anchors, three kinds, `Read`, `Anchors.Dates`/`Day`, the words) with the schedule left in
`internal/proms`; migration 00050 (the `pathways` table, `procedures.pathway_id`, every PROMs plan
moved to a pathway named after its procedure, `episodes.pathway`, the anchors on `episode_forms`,
`episode_info_items.shown_from`/`pathway_step`, `tasks.created_by_step`, the job kind); the three
routes; `scheduleSteps` at creation, on the PATCH and on the discharge and its undo; the job's task
steps; information on its day; the Care pathways page, the procedure's picker and the Pathway panel;
the seed's two pathways. Nothing big is there that the brief didn't ask for.

**Tests first.** `pathways_integration_test.go` has all five cases — happy path, no sign-in, wrong
role (a hospital clinician *and* a hospital-scoped super clinician), another trust (404, and A's
check-in and video refused by name), and invalid input (nine messages, each naming its step) — plus
the stale save and the procedure's picker. `pathway_steps_integration_test.go` covers the brief's
Integration list case by case. `internal/pathway/pathway_test.go` has 14 unit tests (every anchor, a
negative offset, a missing anchor date, a moved one, each kind, the opt-in). `TestPathwaysMigration`
runs 00050 up and down. J15's pathway-editor journey replaces S57's plan-editor one.

**Tenant isolation.** `pathways` carries `org_id`; every query takes it; the FK on
`(org_id, pathway_id)` means a procedure can only ever point at its own trust's. The Pathway panel's
content titles go through `TrustContentItems` with the trust's id. The new routes are in
`staffRoutes` only, so the patient API can't reach them, and the patient's own
`GET /api/p/episodes/{eid}/information` gains only a date filter.

**Live checks (my own, against `make dev`).**

| Check | Result |
| --- | --- |
| `GET /api/o/{A}/pathways` as Cara (hospital clinician), Sue (hospital super clinician), Alex, anon, Bea (trust B) | 200, 200, 200, **401**, **404** |
| `PATCH …/pathways/{id}` as Cara / Sue / Bea | **403** / **403** / **404 "Trust not found."**, and Alex's revision was unchanged after |
| Stale `PATCH` (old revision) | **409 `code: "stale"`**, "This care pathway was changed somewhere else since you opened it." — F6 fixed, no "episode" |
| `days: 900` | 400 "Pathway, step 1: the days must be from 730 before to 730 after." |
| An information step naming an id that isn't the trust's | 400 "Pathway, step 1: choose a video or leaflet from the trust's content library." |
| The editor in Chrome: add an information step and a task step, save with an empty task title | "**Pathway, step 2**: enter what the task says." — the number matches the card on screen (F10) |
| Typing `-14` over the selected `2` in a Days box | reads `-14`, "14 days before discharge" — F1 fixed |
| A new episode (operation 10 Feb 2027) on a pathway with an information step at −7 and a task step at discharge −14 | the panel's steps are `day: 2027-02-03` and `day: null`; staff Information says **Shown from 2027-02-03** |
| Moving the operation date to 10 Mar 2027 | the step and the stored `shown_from` both move to 2027-03-03 |
| Clearing the operation date | the item goes, the step waits (`day: null`), with a General notes line |

**Nothing hardcoded for the UK.** The A-20 grep prints nothing new: every hit is a pre-existing
comment or test (`lib/format.ts`'s doc comments, `internal/patient`'s E.164 examples). The
information day is taken at the hospital's own zone (`s.today(f.Timezone)`), and the step's day is
sent as a YYYY-MM-DD date, not a moment.

**Security.** No secrets or connection strings; the four `templates.proms*` defaults still have no
placeholder for the procedure or the instrument, and `TestReasonsNameNoPointInTheCare` holds every
closed reason to the same rule; a task step's team and title never leave the staff routes;
`chapter.ForPatient` is untouched. `go test ./internal/repocheck` passes.

**Docs.** [CLAUDE.md](../../../CLAUDE.md) has the S60 paragraph and the corrections to S58's;
[decisions.md](../../decisions.md) has three new §2 entries (14 Dec, and two on 15 Dec);
[pending.md](../../pending.md) has the build's gaps and both reports' cosmetic items; the
[sessions README](../README.md) row is set to Verified by this verification. There is no plan row to
move.

### Findings

None blocking.

**Cosmetic, for S61 or a later tidy — not fixed here:**

1. **`apps/api/internal/httpapi/pathway_episode.go:386`** — clearing the operation date writes
   "1 video or leaflet **no longer in the pathway**, so it was taken out of the patient's
   Information". The pathway still holds the step; only its date went. "no longer dated" or "its date
   isn't known any more" would be true in both cases. (Found in my own live check; T-05 passed
   without noticing it.)
2. **`apps/api/internal/httpapi/proms_followups.go:57`, `:58`, and the two staff reason prompts** —
   `promsAlreadyStopped`, `promsNotStopped` and "Say why the **follow-up questionnaires** are being
   stopped / started again" still name a point in the care, which the 15 Dec decision says nothing an
   episode's questionnaires say should. The panel's own words, the templates and the closed reasons
   were fixed; these four strings were missed. The settings labels ("PROMs follow-up text message")
   are the same family.
3. **With PROMs off for the whole trust the pathway editor shows a step's instrument id**
   (`eq5d5l`, not "EQ-5D-5L"), because the names come from `GET /o/{oid}/proms`, which is 403 then.
   The page says why and **Add a questionnaire** is disabled, so it is coherent, and those steps are
   inert at such a hospital anyway. It is the same gap as the "Pathway card hidden where PROMs are
   off" item the builder put in [pending.md](../../pending.md).
4. **`rescheduleAfterChange` runs on every episode PATCH**, not only when the procedure or a date
   changed. It is idempotent and writes no note when nothing moves (the `DO UPDATE` guard), so this
   is a few queries, not a defect.

### Test results

```
make lint              clean
make test              Go: every package ok; Vitest 564 (web), 31 (evaluate), 762 (clinical); CDK 148; conductor 51
make test-integration  36 packages ok, no FAIL
                       (the ten S60 tests re-run with -v: all PASS)
make e2e               1 failed, 138 passed, 5 skipped (15m06s), on a freshly `make migrate seed`ed database
```

**The one e2e failure is this database, not the code, and I proved it.**
`test_j8_reminders.py::test_j8_reminders_then_not_responding` (S16's HQ reminders — nothing S60
touched is in its path) fails because this local database has **487 hospitals**, left by months of
e2e runs. `RunAllAsOf` deliberately makes **every** hospital's auto-archive due on every QA run
(`MakeAutoArchivesDue`), `ClaimDueJob` puts the auto-archives first (S22 test report 1, F-2) and
`jobs.maxPerRun` is 500 — so a QA run reports `jobs: 500, autoArchives: 487` and only 13 slots are
left for everything else, ordered by `run_at`, which the journey's own brand-new follow-up job loses.
I confirmed the numbers against the running server and the `jobs` table.

**Correction to the build notes:** they say "running the jobs once more drains the backlog and the
journey passes". That is no longer true — every QA run re-makes all 487 due, so the journey is now
permanently red on **this** database (it failed on its own, 24 s, with nothing else running). It will
pass on a fresh one, and on CI. The real gap is already in [pending.md](../../pending.md) ("A backlog
of auto-archives fills one job run"); what it needs is a bigger `maxPerRun`, or a per-run share for
the auto-archives, or `make e2e` on a fresh database. **This is the thing to look at before the next
`make e2e`, and it is S22's, not S60's.**

### Hand checks for Rahul

1. **T-11, phone size (390×844) in Chrome.** Neither test round could resize the window: Chrome stays
   at 1512×805 while `resize_window` reports success. All three phone-size cases passed in the repo's
   own Playwright at 390×844 (report 2), and J3b runs the patient's HQ at that size, so this is a
   look, not a gap in cover.
2. **The licences** of EQ-5D-5L and the Oxford scores are still go-live items (S56), unchanged here.

### Suggested commits

The builder's list, with the two fix rounds folded into the commits that touch the same files.

1. `api: the care-pathway timeline's steps, anchors and kinds (S60)`
2. `db: pathways, and every PROMs plan moved onto one (S60)`
3. `api: the pathway library's routes (S60)`
4. `api: an episode's steps, scheduled from its own dates (S60)`
5. `web: the Care pathways page and the episode's Pathway panel (S60)`
6. `seed: a care pathway per joint replacement (S60)`
7. `e2e: J15's pathway editor, and S58's PROMs settings locator`
8. `docs: S60, the care-pathway timeline`
