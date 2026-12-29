# S65 verification

## Verification 1 (29 Dec 2026): **Verified**

Reviewed the whole working tree (54 paths in `git status`, 47 changed files plus the new migration,
the support package, `readOnly.ts` and the journey) against [brief.md](brief.md),
[answers.md](answers.md), [the C10 plan](../../plans/c10-go-live.md),
[build-notes.md](build-notes.md) and [test report 1](test-report-1.md); ran `make lint`,
`make test`, `make test-integration` and `make e2e`; checked support's reads, refusals, tenant
isolation and audit rows against the **live** API with `curl` and the database with `psql`; and
drove the riskiest screens myself in Chrome. Automatic mode, so Rahul was asked nothing.

**Verdict: Verified.** Three minor findings, none of them a reason to hold the session: all three
are recorded in [pending.md](../../pending.md) rather than fixed here, because each is either a
wording leftover on a screen the brief already allows as a rough edge, or an edge case no seeded
user can reach, and fixing them would widen a diff that is already proved.

### What I checked, and how

**The one thing that matters most — the access check decides, and nothing else has to remember.**
`requireOrg`/`requireHospital` (`apps/api/internal/httpapi/middleware.go:148`, `:201`) fall back to
support only when the membership rows are **empty**, then prove the trust or hospital exists for
itself (`OrgExists`, `HospitalInOrg`), so a made-up id is still a 404. `inPlace`
(`middleware.go:239`) refuses every non-GET with one 403 and one `support.refused` row. I walked
`router.go` myself: all **112** `/api/o/…` routes go through `hosp(…)` or `org(…)`, including the
five whose handler runs onto the next line, so there is no route the check doesn't cover.

**Live, as Sam Superadmin (a platform admin in no trust):**

| What | Result |
| --- | --- |
| `GET …/episodes/{eid}`, `/hq`, `/files`, `/patient-form`, `…/patients/{pid}`, `/audit`, `/settings` at Trust A | 200 |
| Trust B's episode id under Trust A's path; Trust B's hospital under Trust A's path; a made-up patient id | 404 |
| `POST …/notes`, `PATCH …/episodes/{eid}`, `POST …/episodes`, `DELETE …/information/{cid}`, `POST …/files/upload-url` | 403 "Preopsis support can look but not change anything." |
| `GET …/audit?format=csv` | 403 "Preopsis support can't download exports." |
| Ada's `?user=support` | 478 rows, **every one** `support: true`, every Who "Preopsis support: Sam Superadmin", and the filter's own option present |

**Tenant isolation, from the other side.** Max Multi (clinician at Hospital A2, admin of Trust B,
**not** a platform admin) still gets 404 at Hospital A1 and 403 on Trust A's audit; Ada Admin still
gets 404 everywhere in Trust B. Support changes nothing for people who aren't platform admins.

**A read really is a read — proved on a fresh episode, not on the test's word.** I made a new
episode as Ada (`Verify S65 Check`, Hospital A1), read `prefilled_at` as NULL and
`episode_answers` as 0, had Sam open `…/patient-form` (200), and read them again: still NULL and
still 0. Ada then opened the same form and `prefilled_at` was stamped — so support's visit left the
trust's own pre-fill unspent, which is the part that would have been invisible had it gone wrong.

**In Chrome, as Sam** (1512×813): Open on the console's trust page lands on Hospital A1's Episodes;
the grape banner reads exactly "Preopsis support: viewing Trust A. You can look but not change
anything" with Back to the console; the badge reads PREOPSIS SUPPORT and **Sign out is fully inside
the viewport** (test report 1's finding 1 really is fixed by the sticky right-hand group); no New
episode. On an episode: no status control, no Add task, no Add comment, no Resend invite, and the
invite card offers **View the patient's form**. That form's card reads "Preopsis support can read
…'s health questionnaire but not change it. Nothing typed here is saved." A Question Set opens
read-only under "Preopsis support can read these answers but not change them." Settings shows every
value with **no Save button on the page**.

**Docs, tenancy and the rest of the checklist.** The plan's Status, `docs/plans/README.md`,
`docs/plans/c10-go-live.md` and `docs/sessions/README.md` are all updated; `docs/decisions.md` has
the session's entry and the two browser gotchas; `CLAUDE.md`, `apps/web/AGENTS.md` and
`docs/pending.md` are updated. `go test ./internal/repocheck` passes. The A-20 grep prints nothing
outside test files and comments. No secrets, no connection strings, no patient data in any new log
line or message (S65 sends no message at all). Clinician-only stripping (`chapter.ForPatient`) and
the patient router are untouched.

**Tests first, and the five cases.** S65 adds no route, so the five cases are asserted against the
*existing* routes as support reaches them, in `TestSupportReadsEveryTrust` (happy path over 14
routes, no sign-in, wrong role, another trust's data, invalid input). The rest of
`support_integration_test.go` is the brief's own list, and two of its tests are the right shape for
this session: `TestSupportIsRefusedEveryChange` walks `router.go`'s table rather than a hand-written
list (so a route added later is covered, with a floor of 40 so the regex can't silently match
nothing), and `TestSupportReadChangesNoRow` hashes **every** table around seventeen reads. The three
tests changed on purpose are the ones the brief said would change.

## Findings (all minor; recorded, not fixed)

**F-1 (minor) — a `HEAD` of a page support may read is refused, and logged as an attempted change.**
`middleware.go:242` refuses on `r.Method != http.MethodGet`, and Go's `ServeMux` routes `HEAD` to a
`GET` pattern, so `curl -I …/episodes/{eid}` as support is a 403 **and writes a `support.refused`
row** saying "Preopsis support tried to change something". Reproduced live. Nothing leaks (a refused
read is the safe side) and no browser issues HEAD, but the trust's log says we tried to change
something when we only looked. A one-line widening of the condition would fix it.

**F-2 (minor) — the patient's form still says "Answers are saved as you go" one line under the card
that says nothing is saved.** `PatientHQ.tsx:478` keeps S14's dimmed sub-line, and the "Send the
answers" button is still offered (its POST is refused). Test report 1's finding 3 was about this
area and the builder fixed the alert above it; the line below it still reads as the opposite. The
build notes already keep "the patient's form isn't drawn read-only for support" as a rough edge, so
this belongs with it.

**F-3 (minor) — a platform admin with a *hospital-only* membership of a trust loses support at that
trust's own screens, while the browser still offers them.** `requireOrg` falls back to support only
when `ListOrgMemberships` is empty, so one hospital-level membership is enough to make the trust
routes use that (hospital-scoped) role instead. Proved live: with Sam made a clinician at Hospital
A1, `…/h/{A2}/episodes` was 200 (support) but `…/audit`, `…/settings` and `…/staff` were **403**,
while `features/support/support.ts`'s `supportNeeded` — which is per *hospital* — would mark the
page support and draw those links. The membership row was removed again. The brief can be read
either way ("everything in it" vs "a member keeps that role there"), nothing leaks, and no seeded
user is in this position (which is why the tester skipped T-16), so it is a question for Rahul
rather than a fault.

## Test results

| What | Result |
| --- | --- |
| `make lint` | clean (`go vet` with the integration tag, `tsc --noEmit` in every workspace) |
| `make test` | all green: every Go package `ok`; `apps/web` **624**, `apps/evaluate` **31**, `@poised/clinical` **791**, CDK **150**, conductor **55** |
| `make test-integration` | all green, every package `ok` (`internal/httpapi` 37.6 s) |
| `make e2e` | **150 passed, 5 skipped in 16 m 29 s** (the 5 are the Cognito journeys, which need AWS); `test_support.py` passed |
| `go test ./internal/repocheck` | ok |
| Live API as Sam, Max and Ada | as the table above |

## Hand checks for Rahul

None. T-16 (a person who is both a platform admin and a member) is covered by
`TestAPlatformAdminWhoIsAlsoAMemberKeepsTheirRole` and
`TestAPlatformAdminAtOneHospitalIsSupportAtTheOthers`, and I reproduced the hospital-only half of it
live myself (F-3).

**Left in the local database by this verification:** one episode, `Verify S65 Check` at Hospital A1
(a made-up patient), made to prove the pre-fill is unspent.

## Suggested commits

1. `api: Preopsis support may read every trust, view only (S65)` — migration 00054, the queries and
   generated `internal/db`, the access check, the audit flag, label and filter, the export refusal,
   the two reads that no longer write, and `support_integration_test.go` with the three tests
   changed on purpose.
2. `web: the support banner, the way in, and one check for what support may change (S65)` —
   `features/support/`, `lib/auth.tsx`'s `canEdit`, `features/episodes/readOnly.ts`, the console's
   Open, the Audit page, the sticky header group and `onBehalfWords`, with `support.test.ts`.
3. `infra: two-step sign-in is required in every country and stage (S65)` — the CDK test.
4. `e2e: Preopsis support reads a trust and the trust sees it in the log (S65)` — the journey.
5. `docs: S65 built, tested and verified` — the plan and session status, decisions.md, CLAUDE.md,
   `apps/web/AGENTS.md`, pending.md (with this verification's three findings) and this file.
