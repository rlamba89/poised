# S56 verification

## Verification 1 (28 Nov 2026)

**Verdict: Verified.** Everything the brief asks for is built, with Rahul's five answers. Every route has its five integration cases. Lint, unit and integration tests all pass. The e2e run passed 128 journeys; its 2 failures come from the patient sign-in's hourly per-network rate limit, which S56 doesn't touch (see Test results). My own API and browser checks of permissions, other trusts, the opt-in override, publish refusals and the published scoring all hold. Nothing blocks a commit. The findings below are minor and have gone to `pending.md`. One of them is a question for Rahul (finding 4).

### Findings (all minor, none blocking; added to `pending.md`)

1. **The console's Clear and Follow trust on a licence note fail silently** ([TrustPage.tsx:392](../../../apps/web/src/features/admin/TrustPage.tsx#L392)). These buttons call `change(…, inForm = true, …)`, which doesn't show the error because it expects a form to show it, and the button ignores the message it gets back. If the PATCH fails (for example, an expired session or a server error), nothing appears and the note stays as it was. Only a platform admin is affected, and only on a failure. The fix is to show the returned message, or call `change` with `inForm = false` for these two buttons.
2. **A suspended hospital's opt-in still counts as "PROMs on for the trust"** ([proms.go:68](../../../apps/api/internal/httpapi/proms.go#L68), and the preview's check at [proms.go:185](../../../apps/api/internal/httpapi/proms.go#L185)). `trustPlaces` reads `ListOrgHospitals`, which includes suspended hospitals. So if a trust's only opted-in hospital is suspended, the trust still gets the PROMs page, its link, New check-in and the preview. No patient data is involved. S57 should decide whether a suspended hospital counts, since its plans call `proms.Allowed`.
3. **EQ-5D-5L's wording is the UK English version for every deployment** ([proms.ts:37](../../../packages/clinical/src/proms.ts#L37)). The value set is country config (A-20), but the instrument's country and language version isn't. Another country would need EuroQol's version for that country, which today means a code change. This is a new-country item, beside the licence.
4. **Question for Rahul: may a check-in's patient question carry disclosures (flags and codes for staff)?** Publish allows them. I published a check-in whose "Leaking" option raises a flag, and it returned 204. They work like the optional score: the patient never sees them, and staff do. Answer 5 says "no clinician-only content", and `chapter.CheckInProblems` / `checkInProblems` read that as clinician-only *elements*. I think that reading is right for a recovery check-in ("wound leaking" is just what staff want flagged), but it should be decided before S57 shows check-in results to staff. **Answered 28 Nov (Rahul): yes, allow them, as built** (decisions.md).
5. **`/api/me` now reads each whole-trust role's trust settings and all its hospitals' settings** ([auth_handlers.go:221](../../../apps/api/internal/httpapi/auth_handlers.go#L221)). The questionnaire list does the same on every search. That's two queries per trust per call, which is small. But a hospital settings row that won't decode would now make `/api/me` return 500 for that trust's super clinicians and admins, not just break the PROMs page. Settings are validated when they're written, so that row would have to be corrupt.
6. **Cleanup:** the licence notes are marked `OptIn: true` so that they reuse the "platform admin only" guard. As a result, the admin code has to tell switches apart (`isSwitch`). `settings.IsOptIn` now has no callers outside its test, and its comment says licence notes are opt-ins ([settings.go:297](../../../apps/api/internal/settings/settings.go#L297)). Remove it, or rename it to say what it means.

**Review findings I checked and rejected or downgraded:**
- **"Check-ins can carry test cases":** allowed by the brief ("no test cases beyond the editor's own"). See finding 4 for the disclosures.
- **"`adminTrust.effectiveLicences` always equals `licences`":** true, because Preopsis's default is an empty note. It's redundant but harmless.
- **"`defsOf(isSwitch)` is O(n²)" and "the time zone is loaded per hospital in a loop":** a few dozen settings and a handful of hospitals. Not worth changing now.
- **"`trustPlaces` repeats the effective-settings logic":** true, and it's a fourth copy. A refactor for later, not a fault.

### Checklist

- **Scope:** everything the brief lists is done.
  - `proms.ts` holds the three instruments, locked, with their scoring. `scripts/proms.mjs` writes `internal/proms`, and a test fails if the two copies differ.
  - `proms.Allowed`, with the hospital's value winning.
  - The licence notes (console, PROMs page).
  - Migration 00046.
  - Check-ins: New check-in, no rules, Publish refuses clinician-only content in Go and in the browser, and a check-in is never offered as an HQ.
  - The PROMs page and the preview.
  - `EQ5D5L_VALUE_SET` as country config (Go config, `countries.py`, the API stack).
  - Rahul's answer 5 (an optional score) is built, and it's recorded as a difference from the brief.
  - Nothing out of scope was added: there's no episode or patient side.
- **Tests first:**
  - Every new route has its five cases: `TestAdminLicenceNotes`, `TestPromsPage`, `TestPromsPreview`, `TestCheckIns` and `TestPublishCheckIn` (`proms_integration_test.go`).
  - Unit tests: `proms.test.ts` (the published worked examples 21111 = 0.968, 32432 = 0.613, 55555 = −0.567), `checkIn.test.ts` and `checkin_test.go` against one shared cases file, `internal/proms` and `internal/settings`.
  - There's no new journey, which is right: no patient sees PROMs until S57, which adds J15.
- **Tenant isolation:** every new query is scoped by `org_id` (`ListTrustCheckIns`, and `trustPlaces` through `GetOrgForAdmin` and `ListOrgHospitals` with the route's trust). The PROMs routes need a whole-trust super clinician or admin. A hospital-scoped Sue gets 403, and Bea gets 404 for Trust A.
- **A-20:** the grep shows only older comments (`lib/format.ts`, `patient/patient.go`), none from S56. The value set is config, and `CONFIG_STRICT` requires it. See finding 3 for the wording.
- **Security:**
  - No secrets were added.
  - No patient data is involved, so not auditing is right.
  - The patient router gains no routes.
  - Licence notes can't be written through the trust's own Settings (403, "set by Preopsis's platform admin") or by anyone but a platform admin (403).
- **Docs:**
  - CLAUDE.md has the PROMs library.
  - decisions.md, pending.md (the licences, the Oxford missing-answer rule, the value set's interim status), the C9 plan and both READMEs are updated.
  - `repocheck` passes.

### Test results (28 Nov, my runs)

- **`make lint`:** passed.
- **`make test`:** passed.
  - Go passed, including `repocheck`.
  - Vitest: clinical **719**, web **495**, evaluate **25** passed.
  - CDK: **148** passed.
- **`make test-integration`:** passed (every package `ok`, including `httpapi`, `proms`, `settings` and `chapter`).
- **`make e2e`** (against Rahul's `make dev`, started 17:48 with S56's code): **128 passed, 2 failed, 5 skipped** (17 min).
  - The failures were `test_j7c_returning_patient.py::test_j7c_twins_on_one_phone_are_asked_their_name` and `test_j9b_cancel.py::test_j9b_cancel_with_a_reason_ends_the_patients_side`.
  - Both stopped on the patient sign-in page with "There have been too many requests from this network. Please try again in an hour." (`accounts.go:666`). That's the per-network limit on sign-in links, used up by the day's test runs (two testers' rounds, the builder's runs, then this one).
  - Rerun at once, J7c and J9b hit the same limit (4 failed, 1 passed), as expected within the hour.
  - S56 changes nothing in patient sign-in, J7c or J9b. **Hand check for Rahul:** rerun `cd e2e && .venv/bin/pytest journeys/test_j7c_returning_patient.py journeys/test_j9b_cancel.py` after an hour, or after a fresh database. They should pass.

### My spot-checks (Rahul's `make dev`; API through the dev login, then Chrome)

1. **Permissions and other trusts (API):**
   - PROMs off: Alex gets 403 with the "aren't switched on" message.
   - Sue (super clinician of A1 only) gets 403 with the role message. Bea gets 404 for Trust A's PROMs page, 404 for Alex's check-in, and 403 for a check-in in her own trust (PROMs off).
   - Ada can't write a licence note through Settings (403) or through the console's route (403).
   - The console refuses a licence note sent as an opt-in, an opt-in sent as a licence note, and a date of 30 Feb (400 each).
2. **The opt-in override (API):** with A1 opted in to PROMs and EQ-5D-5L only, the EQ-5D-5L preview gives 200, the Oxford Hip preview 403 ("No hospital of this trust has opted in…"), and an unknown instrument 404. `/api/me`'s `promsOn` is true for Alex. The list's `newCheckIn` is true for Alex and false for Sue.
3. **Check-ins (API):**
   - A new check-in has `rules: null`, and a rules PUT returns 400.
   - Publish with a clinician-only question returns 422 with the planned message. With patient questions only, it returns 204.
   - An episode on the published check-in's version is refused (400 "Choose a published HQ."), and the check-in isn't in `published-hqs`.
4. **Chrome:**
   - As Sam, the console's Licence notes show A1's past date in orange with **Expired**, and the trust and A2 show "Follows the trust: none".
   - As Alex, the PROMs page lists the three instruments with A1 Yes / A2 No, "(expired)" with "Licence date passed: still in use", and the trust's check-ins.
   - The EQ-5D-5L preview for 3,2,4,3,2 shows "Profile 32432" and "Index 0.613 (UK EQ-5D-5L value set (2026))", the paper's worked example.
5. **Put back:** afterwards Trust A's and its hospitals' settings were exactly as before (checked in the database). My test check-in, "Verify S56 checkin 4769" (published, one patient question), stays as made-up test data.

### Suggested commits

1. `S56: the PROMs instruments and their scoring (packages/clinical proms.ts, internal/proms)`: `packages/clinical/src/proms.ts`, `proms.test.ts`, `scripts/proms.mjs`, `package.json`, `index.ts`, `apps/api/internal/proms/`.
2. `S56: licence notes, the opt-in check, check-ins and the PROMs routes`: `internal/settings`, migration 00046, the queries and sqlc output, `internal/chapter/checkin.go` and its testdata, `packages/clinical/src/checkIn.ts` and its test, httpapi (admin, proms, questionnaires, rules, trust_settings, auth_handlers, router) and the integration tests, `apitest`, `internal/config`, and `infra/`.
3. `S56: the PROMs page and preview, New check-in, the console's licence notes`: `apps/web`.
4. `S56: docs`: CLAUDE.md, `apps/web/AGENTS.md`, `docs/`.
