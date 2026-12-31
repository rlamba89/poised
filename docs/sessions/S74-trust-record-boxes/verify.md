# S74 verification — a trust's own clinical record boxes

## Verification 1 (31 Dec 2026, automatic run): **Verified**

**Verifier:** automatic run (`make run-sessions`), independent of the builder and the testers.
**Build:** `ef899c1` plus S74's working tree (43 files changed, 18 new; 1,261 insertions).
**Read:** [brief](brief.md), [answers](answers.md), [build notes](build-notes.md), [test plan](test-plan.md),
[report 1](test-report-1.md) and [report 2](test-report-2.md), plus plan C11 and S73's build notes.

**Verdict: Verified.** Everything the brief asks for is built, nothing big is there that it didn't ask
for, every automated test passes, and six checks of my own in the browser and against the running API
behaved. Nothing found is blocking; three notes for Rahul are below.

### Test results

```
make lint                 clean (go vet with the integration tag, tsc on every workspace)
make test                 ok (Go: every package · Vitest: web, evaluate, clinical · CDK · conductor)
make test-integration     ok (go test -tags integration ./... — every package)
make e2e (full)           163 passed, 5 skipped, 0 failed (22m21s), nothing edited while it ran
go test ./internal/repocheck   ok (the incumbent is named nowhere)
grep -rnE "eu-west-2|Europe/London|en-GB|\+44" apps packages infra
                          only pre-existing comments in format.ts and patient.go (A-20 clean)
```

The journeys S74 touches are all in that run: **J18 both tests**, J12's 22 (S73's records), J14
(documents), J5 (POA Summary), the axe journey (including the new page's form) and `test_support.py`.
J9's lifecycle, which flaked in the builder's first run only because files were being edited during it,
passed here with nothing changing.

### What I checked in the diff

- **Scope.** Every bullet of the brief is delivered: the pure definition and `CheckLines` in
  `internal/observation/boxes.go`, migration 00057 with its platform-row constraint and the widened
  `observations_one_value`, the one lookup (`observation.Set`) that the list, the entry, the
  correction, the documents and the POA Summary all read, the three routes, the admin's page, the
  clinician's card, the Summary tick, the document block, the seed, and the long-text paper fix
  (`tableRowLines`). The three answers are followed exactly. Nothing outside the brief except
  report 1's F-1 fix, which the build notes justify (it predates S74, on Preopsis's own lines).
- **Tests first.** The five cases are present per route (`record_boxes_integration_test.go:254–310`),
  with the wrong-role case covering a clinician, a trust super clinician *and* a hospital-only admin.
  The locked line is proved under the lock, the stale save, an entry and a correction of every type,
  another trust's box, one hospital's box at the other hospital, and the migration run over rows
  saved before it (`apitest/migrations_integration_test.go`). Unit tests cover every refusal branch;
  Vitest covers the table, the page's rules and the template's boxes; J18 is the journey.
- **Tenant isolation.** Every query is scoped: `ListRecordBoxes`/`GetRecordBox`/`UpdateRecordBox` by
  `org_id`, `UsedRecordLines` by `e.org_id`, `RecordBoxesAt`/`LockRecordBoxesAt` by `org_id` **and**
  `hospital_id`, `UsableRecordBoxes` by both. `createRecordBox` puts a named hospital through
  `checkHospital` (`HospitalInOrg`).
- **Security.** No secrets; no patient data in the boxes or in any log line; the routes are in
  `staffRoutes` only, so the patient API can't reach them; `inPlace` refuses Preopsis support every
  non-GET and `TestSupportIsRefusedEveryChange` walks `router.go`'s own list, so the new routes are
  covered automatically. A trust's line id is `x` + a uuid and no kind of ours begins with "x", so
  `TestATrustsLineIsNeverOneOfOurs` keeps "scores, assessments and rules read our lines only" true by
  construction.
- **Docs.** `docs/decisions.md`, `docs/pending.md`, `docs/plans/README.md`,
  `docs/plans/c11-patient-services.md`, `docs/sessions/README.md`, `CLAUDE.md` and
  `apps/web/AGENTS.md` are all updated.

### Checked myself, in the browser and against the running app

1. **A clinician is refused the page** — Cara at `/record-boxes` gets "Only admins of the whole trust
   can see the trust's clinical record boxes."; Ada sees the list with Preopsis's two first, marked
   PREOPSIS'S and with no Retire.
2. **Preopsis support reads but changes nothing** — Sam Superadmin: `GET` 200 with
   `canChange:false`; `POST` 403 *"Preopsis support can look but not change anything."*
3. **Another trust** — Trust B's whole-trust admin sees none of Trust A's boxes in his own trust, and
   his `POST` to Trust A is 403 (he is only a clinician there).
4. **One hospital's box stays at its hospital** — "A1 swabs" (Hospital A1 only) is absent from
   `GET …/observations` at Hospital A2, and an entry naming it there is refused 400.
5. **Report 1's F-1 fix** — the empty cell is a button named "Reported by entered in error on
   31 Dec 2026: its history" and opens a read-only panel with the struck-through value, who entered
   it and who marked it, when and why.
6. **The POA Summary tick** — the trust's boxes with it on are on the Summary; "MRSA screening", with
   it off, is not, even though the patient has entries in it.

### Notes for Rahul (none blocking, none fixed here)

1. **A used line's *Decimals* can still be changed, and that changes how its old values read.** The
   lock (answers 2) is name, type and unit, so the build follows the brief exactly; but the browser
   formats every stored value with its line's current decimals (`valueText` →
   `v.toFixed(m.decimals)`, `apps/web/src/features/episodes/observations.ts:68`), so lowering a used
   line's decimals from 1 to 0 makes a result typed as 36.5 read as "37". Nothing is lost — the
   stored value is untouched — but it brushes against "an old result must always say what it said".
   **Options:** lock `decimals` on a used line too (one line in `observation.locked`), or leave it and
   say so on the page. Your call; a one-line fix either way.
2. **A stale save that also drops a line can be refused as 400 rather than 409 `stale`.**
   `updateRecordBox` checks the lines against the *current* row before the revision
   (`httpapi/record_boxes.go:300–325`), so if the other tab removed a line, this tab's save is
   "The box's lines couldn't be read." instead of the Reload message. Narrow (a rename or an added
   line still gives the proper 409, as report 1's F-2 fix and J18 prove).
3. **A trust may give a line the same name as one of ours in the same box** — "Haemoglobin" added to
   Blood results is allowed and deliberately tested (it is its own line and feeds nothing of ours),
   but the table then shows two rows reading "Haemoglobin (g/L)". Worth a check in `CheckLines`
   against the box's platform lines if it ever bites.

### Hand checks for Rahul

- **B-1 (both test rounds): 200% browser zoom and a 320 px window.** The tester's Chrome can't resize
  itself or zoom; headless Chromium measured the same app instead — nothing cut off at 200%, and the
  320 px sideways scroll is shared with Procedures, Document templates, Care pathways and Settings,
  so it isn't an S74 fault. Please confirm 200% by eye, and say whether staff admin pages should fit
  320 px at all.
- **Mantine's error colour** (`red.6`, 3.28:1) fails WCAG 2.2 AA on every form, not only this one.
  S74's form uses `red.8`; a one-line theme change would fix the lot ([pending.md](../../pending.md)).
- **Every default range, limit and choice in the seed's example box is made up** until a clinician
  confirms it, as Preopsis's are (the S68 checklist).

### Suggested commits

As the build notes propose, one per step with its tests, docs last — see below for what was committed.
