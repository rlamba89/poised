# S56 build notes: the PROMs library

**Answers:** [answers.md](answers.md) (28 Nov 2026). In short: PRM-01–08 agreed; real wording, locked, off until opted in; the **new UK EQ-5D-5L value set** (NICE, 27 Aug 2026), as country config; a licence note that only warns; **a check-in is built like an HQ and may have a score** (not the brief's recommendation).

## Steps

1. **`packages/clinical/src/proms.ts`** (Vitest, `proms.test.ts`, 26 tests): the three instruments (`PROMS`: id, name, opt-in key, owner, licence, source), each one's locked SurveyJS JSON (`promsContent`), the UK value set (`EQ5D5L_VALUE_SETS["uk-5l-2026"]`) and `promsResult` (EQ-5D-5L's profile, index and visual scale; an Oxford score 0–48). `npm run proms -w packages/clinical` writes Go's copies (`apps/api/internal/proms/*.json`); the test fails if they differ.
2. **`internal/settings`**: a new kind **`licence`** and three settings `licence.eq5d5l`, `licence.oxfordHip`, `licence.oxfordKnee` (`{holder, until}`, opt-ins: the platform admin's, per trust and hospital), `LicenceKey`, `LicenceOf`, `LicenceNote.Expired`.
3. **`internal/proms`**: the embedded instruments (`All`, `Lookup`), `ValueSets`, and **`Allowed(settings, instrument)`**: `feature.proms` on and the instrument's opt-in on, with the hospital's value winning (ORG-05); `proms.CheckIn` needs only PROMs. Unit-tested both ways.
4. **Migration 00046**: `questionnaires.checkin` (a trust's check-in) and `questionnaires.proms` (the platform instrument's questionnaire, used from S57), with the owner check widened. A check-in is never an HQ: `ListPublishedVersions`, `CreateEpisode` and `PublishedQuestionnairesInOrg` leave it out (episode HQ, procedure default, hospital default).
5. **Routes**: the console's trust and hospital PATCH take `licences` (and answer with `licences`, `effectiveLicences`, `licenceDefs`); `GET /api/o/{oid}/proms` (the PROMs page) and `GET /api/o/{oid}/proms/{pid}` (an instrument's content for the preview; 403 unless a hospital of the trust may use it); `POST …/questionnaires` takes `kind: "checkin"` (403 while PROMs are off for the trust); a check-in's rules PUT is 400; publish refuses a check-in's clinician-only content (422, `chapter.CheckInProblems`); `/api/me` gives each trust `promsOn`; the questionnaires list gives `newCheckIn`.
6. **Config**: `EQ5D5L_VALUE_SET` (country config, A-20): `uk-5l-2026` for the UK, `none` for a country without one; `GET /api/config`'s `eq5d5lValueSet` ("" for none). `infra/countries.py` and the API stack pass it.
7. **Web**: the **PROMs** page (`…/proms`) and the **Preview** (`…/proms/:pid`) in `features/proms/`; the **PROMs** top-bar link (`canSeeProms`); **New check-in** and a **Check-in** badge on the Questionnaires list; the editor's **Check-in: for patients only** badge, with no **Rules** button; the console's **Licence notes** table under the opt-ins.

## Decided by the builder

- **One column each (`checkin`, `proms`), not one `kind` column replacing `assessment`.** Nothing that reads `assessment` changes. `proms` is unused until S57 publishes an instrument's questionnaire on first use (as assessments do).
- **"PROMs on for the trust" means on for the trust or any of its hospitals.** A hospital opted in on its own still needs the PROMs page and check-ins. The PROMs page, its link and New check-in follow it.
- **Who sees the PROMs page:** whole-trust super clinicians and admins (as the procedures and content library). They see the licence notes there too; the brief named trust admins, and a super clinician seeing who holds a licence does no harm. Not audited: no patient data.
- **The licence note** is a setting per instrument (kind `licence`, `{holder, until}`), so it follows the trust → hospital rule like the opt-in itself. An empty note is removed (the hospital follows the trust again). `expired` is worked out in Go, today in the hospital's time zone (the deployment's for the trust). The trust's own Settings page doesn't show these notes (it draws a field per kind); the PROMs page and the console do.
- **The value set is required config** (`uk-5l-2026` or `none`), so a new country has to choose; there's no silent default on AWS.
- **A check-in's publish check is in Go** (`chapter.CheckInProblems`, before the evaluate service's checks): a clinicians' Question Set, a clinician-only page, question or group, or a Clinical Summary is refused; a **Calculation is allowed** (its optional score, Rahul's answer 5; it's clinician-only by default, so the patient never sees it). The Publish window shows the refusal after the click (Go's 422), not before.
- **Oxford scores' missing answers:** any item missing is **Incomplete**. The owner's guidance drops a score with more than two missing (secondary sources say so); what it says for one or two is in the user manual (£150), which couldn't be read. The brief's fallback; pending.md.
- **The wording.** EQ-5D-5L from EuroQol's sample UK (English) v1.3 paper version, word for word; the visual scale's "mark an X on the line" is replaced with "write the number" for a screen (EuroQol's licensed digital version's wording replaces it). The Oxford scores from an NHS trust's published copy of the forms (©Department of Public Health, University of Oxford), word for word, including their small differences ("whichever you tend to use" / "would tend to use"; "pain severe on walking" / "when walking"). All checked in Rahul's Chrome on 28 Nov.
- **The value set** is the paper's Table 4 (open access), which matches EuroQol's scoring file; the tests use the paper's worked examples (21111 = 0.968, 32432 = 0.613, 55555 = −0.567).
- **The preview** fills the instrument in the browser and saves nothing; the result updates as you answer, with **Start again**.

## TypeScript for Rahul to review

- `packages/clinical/src/proms.ts`: the instruments as data (questions and options as printed), `promsResult` (the scoring: EQ-5D-5L's index is 1 minus the five decrements; an Oxford score adds each answer's points; anything missing leaves the number undefined and names it), and `EQ5D5L_VALUE_SETS`.
- `apps/web/src/features/proms/proms.ts`: `resultLines` (the result in words) and `licenceLine` (the note in words). The two pages are plain React.
- `apps/web/src/features/admin/TrustPage.tsx`: `LicenceTable` (Edit, Save, Clear or Follow trust per cell).

## Tests

- `make lint test`: all pass (Vitest: clinical 711, web 495, evaluate 25; Go; CDK 148).
- `make test-integration`: all pass. New: `TestAdminLicenceNotes`, `TestPromsPage`, `TestPromsPreview`, `TestCheckIns`, `TestPublishCheckIn` (`internal/httpapi/proms_integration_test.go`); `TestConfig` updated.
- `make e2e` (against the S56 build): **130 passed, 5 skipped** (16 min). A first run stopped at J10's Publish because the evaluate service went down while `make dev` restarted; the re-run passed.
- Smoke-tested in Chrome (a second copy on :3001/:8082, as Rahul's `make dev` was running the old API): the licence note with its Expired warning, the PROMs link and page, the EQ-5D-5L preview (21345 → 0.120), New check-in. Trust A's settings were put back afterwards.

## Suggested commits (after verification)

1. `S56: the PROMs instruments and their scoring (packages/clinical proms.ts, internal/proms)`: proms.ts and its test, scripts/proms.mjs, internal/proms.
2. `S56: licence notes, the opt-in check, check-ins and the PROMs routes`: settings, migration 00046, queries and sqlc, httpapi (admin, proms, questionnaires, rules, me), config, infra, the integration tests.
3. `S56: the PROMs page and preview, New check-in, the console's licence notes`: apps/web.
4. `S56: docs`.

## Test report 1 (28 Nov): 20 of 22 passed; two failures fixed

- **F-1: the Publish window didn't show a check-in's refusal.** Go refused it (422), but the window fetches the key problems again after a refusal and that replaced Go's list (the same for any 422 problem that isn't a key one). **Fix:** the check-in rule now runs in the browser too, as every other publish check does: `packages/clinical`'s `checkInProblems` (`checkIn.ts`), shown by the Publish window for a check-in (`checkIn` prop), so the problems are listed and Publish is disabled **before** the click. Go's `chapter.CheckInProblems` stays the guard. Both are checked against one cases file, `apps/api/internal/chapter/testdata/checkin.json` (`checkIn.test.ts`, `checkin_test.go`). Checked in Chrome on the tester's own check-in.
- **F-2: an out-of-range "Your health today" left the old value in the result, with no error.** SurveyJS refuses a number outside a box's limits and keeps the old value, and shows its error only on Complete (which the preview hasn't). **Fix:** `promsSurvey` (`proms.ts`) builds the instrument's survey: errors show as soon as a box is left (`checkErrorsMode: "onValueChanged"`), and the answers are reported **as typed** (`onValidateQuestion`), so 101 reads "Health today: Incomplete" with "The value should not be greater than 100" under the box, never the old 50. The scale also has a whole-number rule ("Please write a whole number from 0 to 100.", for 72.5). The preview uses it; S57's patient form should too. Tests: three new cases in `proms.test.ts`. Checked in Chrome.
- **From exploring, fixed:** the licence note form saves on Enter; saving an empty note says "cleared" (or "follows the trust"); the PROMs page's and the console's licence tables have fixed columns.
- **From exploring, left as is:**
  - **A check-in's new version can be made, and published, with PROMs off for the trust.** Builder's choice: a check-in does nothing on its own; S57's plans check `proms.Allowed` before anything reaches a patient. Rahul may decide otherwise.
  - The check-in editor's Add bar still offers clinician-only elements (Clinical Summary, Signature…) and "Clinical Page" headers. Publish now lists and blocks them up front (pending.md).
  - Enter in New check-in's Description adds a line (as New Questionnaire).
  - The HQ dropdowns hold thousands of e2e questionnaires (test-data clutter).
- **Tests after the fixes:** `make lint test` passes (clinical 719, web 495); `make test-integration`'s httpapi, chapter and proms packages pass; `make e2e` 129 passed, 5 skipped, and 1 failure (J's patient search, `test_patient_records.py`, which S56 doesn't touch) that passed when run alone: a timing flake. A first run was cut short by restarting `make dev` mid-run.

## Test report 2 (28 Nov): all passed, 11 of 11

F-1 and F-2 confirmed fixed (T-09, T-04), with T-16, T-17 and R-1. Two new exploring notes went to pending.md for S57: "1e2" in a number box becomes 12 with no message; a Calculation with no formula publishes. No code changed.
