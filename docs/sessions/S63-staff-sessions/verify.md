# S63 verification

## Verification 2 (23 Dec 2026): **Verified**

Reviewed the whole working tree again (every modified and untracked file in `git status`) against
[brief.md](brief.md), [answers.md](answers.md), [the C10 plan](../../plans/c10-go-live.md),
[build-notes.md](build-notes.md) and [test reports 1–3](test-report-3.md); ran `make lint test
test-integration`, re-generated sqlc and ran the full `make e2e`; and checked the riskiest parts
live myself, including the one the last two rounds failed on. Automatic mode, so Rahul was asked
nothing.

**Verdict: Verified. No findings.** Verification 1's three findings are each fixed, with a test
apiece that fails without the fix; test report 2's F-1 is fixed in the one query and I proved it
again from the database; and nothing new turned up.

### Verification 1's three findings, re-checked

| | Fixed | How I checked it |
| --- | --- | --- |
| **F-1** Sign out cancelled its own sign-out from Cognito | Yes — `lib/session.ts`'s `leaving`, set by `announceSignOut`, read in `onSignOutElsewhere`'s handler, cleared by `staffRequestMade` | Read the fix and its tests. `signin.test.ts`'s fake `BroadcastChannel` delivers a message to every *other* channel object **including ones in the posting tab**, which is the real behaviour and what the bug turned on; the Cognito branch asserts `assign(logoutUrl)` and **no** `location.replace`. `signOut` had no unit test at all before; it has five now, the `configLoaded()` retry among them (the brief's fifth S12 leftover, previously untested) |
| **F-2** S63's own main journey was a 403 on every run | Yes — **Alex Author** publishes the HQ and makes the episode; Cara is still who signs in | `make e2e` below |
| **F-3** the reason for being signed out was lost on a fresh page load | Yes — `AuthProvider`'s `catch` no longer navigates; `lib/api.ts` owns leaving | Read `auth.tsx:79-86`; the journey pins the race by holding `/login` itself back 1.5 s, which is the only way to make it deterministic. `make e2e` below |

### Test report 2's F-1, re-proved from the database

`EndStaffSessionsOf` closes every open row but counts only the rows `TouchStaffSession` would still
accept. I made a staff member of my own (invited through the API, so no seeded user and no e2e run
was disturbed), opened **three** sessions, and killed two of them the two ways a session dies
without ever being stamped `ended_at`:

| Session | What I did to it | `GET /api/me` |
| --- | --- | --- |
| 1 | `last_seen_at` set back 40 minutes (the 30-minute idle limit) | 401 |
| 2 | `expires_at` set 1 minute ago, seen seconds ago (the 12-hour limit) | 401 |
| 3 | left alone | 200 |

With **three rows still `ended_at IS NULL`**, Ada's **Sign out everywhere** answered **`{"ended":1}`**
and left **0** rows open; session 3 was then refused; a second press answered **`{"ended":0}`**
("… wasn't signed in anywhere."). Report 2's code would have said 3, then 0. Both presses wrote a
`session.end_all` row, status 200.

### The rest, checked live

1. **The five refusals on the new route**, by hand against the running API: no cookie → **401**;
   Trust B's admin on Trust A → **404**; Alex (whole-trust super clinician) and Cara (clinician) →
   **403**; a user id that isn't on the trust's staff, a Trust B person, and a malformed id → **404**
   "That person isn't on this trust's staff."
2. **A copied cookie dies with the session.** Two jars holding one cookie both listed `/api/me`
   (200); `POST /api/logout` from one; the other → **401** "Your session has expired. Please sign in
   again."
3. **Only the hash is stored.** The cookie's token is 43 characters; `staff_sessions.token_hash` is
   32 bytes, equals `sha256(token)`, and the token's first 8 characters appear in no row.
4. **Removing the last access ends every session at once.** My staff member, signed in, removed from
   the trust by Ada → her next request **401**, 0 rows left open.
5. **Two tabs in Chrome** on Hospital A1's Episodes list as Cara; **Sign out** in one → the other
   went to `/login` by itself, with no patient names, no header and no Sign out button.

### Scope: the brief is done, and nothing else is

Everything in verification 1's scope table still holds (the server side was already good and is
unchanged apart from the count query). Added since: **Alex** publishes in the journey, the `leaving`
flag with the first `signOut` unit tests, `AuthProvider`'s `catch` emptied, the Staff page's full
stop (test report 1), and the count query (test report 2). All five of S12's leftovers are there.
Nothing is in the tree that the brief didn't ask for.

- **Tests first:** the new route has its five cases (happy path with the audit row and `ended == 2`,
  401, 403 for a super clinician / a clinician / a one-hospital admin, 404 both ways for another
  trust, three invalid inputs), and `TestRemovingAccessEndsSessions` has seven sub-cases of its own
  (last access, one of two, another trust, a platform admin, a role change, a refused removal).
  `TestSignOutEverywhereCountsLiveSessionsOnly` covers report 2's F-1 three ways. Unit tests:
  `internal/auth`, `internal/cognito` (both leftovers), `lib/session.ts`, `features/session/idle.ts`,
  `lib/signin.ts` and three new `lib/api.test.ts` cases.
- **Tenant isolation:** the route is `org(...)` + `staffAdmin` + `currentAccess`, so a non-member of
  the trust gets 404 and someone who isn't on that trust's staff gets 404 — checked live.
  `HasAnyAccess` is by user id alone, which is right: it asks "anything, anywhere".
- **A-20:** the grep prints nothing but comments in `format.ts` and `patient.go`, both older than
  S63; `go test ./internal/repocheck` passes.
- **Security:** no secret or connection string added; the session token is never logged; the patient
  router serves no `/api/o/…` route and `/api/logout` is staff-only; `chapter.ForPatient` untouched;
  `s.secret` is now the patient sessions' alone. `make sqlc` regenerates `internal/db` with no drift.
- **Docs:** `docs/decisions.md`, `docs/pending.md` (seven items struck out, three new), the C10 plan's
  Status, `docs/plans/README.md`, `docs/sessions/README.md`, `CLAUDE.md` and `apps/web/AGENTS.md` are
  all updated and accurate. I added one line to [S64's brief](../S64-retention/brief.md) (the
  `staff_sessions` rows nobody tidies, which the build notes said was noted there and wasn't).

### Three minor things recorded, none of them a finding

Written into [pending.md](../../pending.md) under "From S63's verification 2":

1. **The `session.end_all` audit row doesn't name the person signed out** — `auditEntry` has room for
   patients, episodes and a document template, but not a staff member. The brief asked only that it
   be audited, and no other staff-management action is audited at all.
2. **The testers' jobs page keeps a staff session alive on AWS:** it polls every 15 seconds through
   `requireUser`, which touches `last_seen_at`, so that browser only ever meets the 12-hour limit.
3. **A staff request the caller abandons inside `requireUser` is logged as a 500** (`context.Canceled`
   isn't `pgx.ErrNoRows`), where `audited`'s 499 used to cover it. Log noise only; nothing is read.

### Test results

```
make lint              exit 0   clean
make test              exit 0   Go no FAIL; web 607, evaluate 31, clinical 791, CDK 148, conductor 51
make test-integration  exit 0   every package ok, no FAIL (httpapi 36.7 s)
make sqlc              exit 0   internal/db unchanged (the generated code matches the queries)
make e2e               exit 2   144 passed, 1 failed, 5 skipped (16m11s)
```

The one failure is **`test_j8_reminders.py`**, which is **not S63's** — the known one recorded at
S60's, S61's and S62's verifications and again by this builder. The local database holds **532
hospitals in 529 trusts** left by every earlier e2e run; `POST /api/qa/jobs/run` makes every one of
their auto-archives due and `RunDue` stops at `maxPerRun` = 500 (`internal/jobs/jobs.go:71`,
untouched by S63, last changed at S61). I pressed it twice myself: both answered
`{"jobs":500,"autoArchives":500,"reminders":0}`, so day 2's reminder is never reached and the
journey sees one message instead of two. Everything else passed, **including all three of S63's own
journeys** (verification 1's F-2 and F-3) and both journeys S63 changed, `test_staff.py` 7/7 and
`test_trusts.py` 6/6. The two flakes verification 1 saw (`test_patient_records.py`, and a `goto`
timing out) did not come back.

### Hand checks for Rahul

- **The Cognito fixes** (four of S12's five leftovers, F-1's `leaving` flag among them) can only be
  seen on AWS, from S69 onwards: after **Sign out**, the managed login must really ask for the
  password again.
- The test reports left none: the tester ran both half-hour idle cases to the second and the copied
  cookie itself.

### Commits

The build notes' nine, as they stand, with the docs in their own commit (`run-state.md` left out).

---

## Verification 1 (23 Dec 2026): **Needs fixes**

Reviewed the whole working tree (every modified and untracked file in `git status`) against
[brief.md](brief.md), [answers.md](answers.md), [the C10 plan](../../plans/c10-go-live.md),
[build-notes.md](build-notes.md) and [test report 1](test-report-1.md); ran `make lint test
test-integration` and the full `make e2e`; re-generated sqlc; and spot-checked the riskiest parts
in Chrome. Automatic mode, so Rahul was asked nothing.

**The session is almost all there and the server side is good.** The three findings are all in the
browser's half of it, and one of them is a security regression that only shows on AWS.

### Findings, worst first

**F-1 · `apps/web/src/lib/signin.ts:99` — Sign out cancels its own sign-out from Cognito, so the
managed login stays signed in (AWS only, security).**

`signOut` calls `announceSignOut()` and then, on a Cognito deployment, `window.location.assign(
logoutUrl(cognito))` (`signin.ts:104`). A `BroadcastChannel` message is delivered to **every other
channel object of the same name in the same origin, including ones in the tab that posted it**, so
the signing-out tab's own `StaffSessionGuard` (`features/session/StaffSessionGuard.tsx:24` →
`lib/session.ts:114`) hears it one task later and runs `leaveForLogin()` →
`window.location.replace("/login")` (`lib/session.ts:88`). A cross-origin `assign` does **not**
change `window.location.pathname` synchronously, so `leaveForLogin`'s "already on /login" guard
doesn't fire, and the later same-origin `replace` cancels the pending navigation to the managed
login's `/logout`.

*Why it matters:* the managed login's session survives Sign out, so the next **Sign in** on a shared
ward computer goes straight back in as that person, with no way to sign in as someone else. That is
exactly S12 test report 1 finding 2, which `signOut` exists to prevent — struck out in
[pending.md](../../pending.md) and re-opened by this change.

*Why nothing caught it:* with the dev login, `toLogin()` is React Router's `navigate("/login",
{replace: true})`, whose `history.replaceState` changes `pathname` **synchronously**, so
`leaveForLogin` returns early and the local behaviour is right. Only the Cognito branch is hurt, and
that can't be exercised locally. `signOut` has **no unit test at all** — neither this nor the
`configLoaded()` retry (another of the brief's five S12 leftovers) is covered by any test.

*Checked in Chrome, three ways:*
1. two `BroadcastChannel` objects of the same name in one tab: the second receives the first's
   message (`{"sameTabDelivery": "signed-out"}`);
2. in the real app, signed in as Cara on the Episodes page, posting `"signed-out"` on
   `poised.staff-session` from the page made the **same tab** do a real page load of `/login`;
3. the ordering itself: `postMessage` → `location.assign("http://127.0.0.1:8080/…")` (another
   origin), with a listener that calls `location.replace("/login?replaced=1")` — the tab ended on
   `/login?replaced=1`, i.e. the replace won and the cross-origin navigation never happened.

*Fix (test-first, with the first unit test for `signOut`):* the tab that announces must not act on
its own message — for example a `leaving` flag set by `announceSignOut()` in `lib/session.ts` and
checked in `onSignOutElsewhere`'s handler. Cover both branches of `signOut` (Cognito and the dev
login) and the `configLoaded()` retry while you are there.

**F-2 · `e2e/journeys/test_staff_sessions.py:30` — S63's own main journey fails on every run.**

`as_user("Cara Clinician").published_hq(...)`: Cara is a hospital-scoped clinician, so
`POST /o/<trust>/h/<hospital>/questionnaires` is **403** — *"Only super clinicians and admins of the
whole trust can change the trust's questionnaires."* The journey never reaches its own subject.

*Why it matters:* `make e2e` is red, and so is the pipeline's E2E step on every push. The build notes
say `make e2e` wasn't run in the build round, which is how it got through.

*Reproduced:* in the full run and again on its own.

*Fix:* publish the HQ as a whole-trust super clinician (`as_user("Alex Author")`), as the other
journeys do, and keep Cara for the sign-in itself.

**F-3 · `apps/web/src/lib/auth.tsx:86` — the reason for being signed out is often lost on a fresh
page load.**

On a dead session, `api("/me")`'s 401 already sends the page away (`lib/api.ts` → `staffUnauthorized`
→ `leaveForLogin(note)`, a real page load of `/login`), and `AuthProvider`'s own `catch` *also* runs
`navigate("/login", { replace: true })`. The two race. `/login` consumes the note on its first render
(`pages/Login.tsx:22-23`: `useState(refusal)` then `useEffect(clearRefusal, [])`), so when the
client-side render wins, the real page load that follows finds nothing and the person is told
nothing about why they are there.

*Caught by S63's own journey:* `test_a_copied_cookie_stops_working_once_that_session_is_signed_out`
failed in the full run on exactly this (`/login` reached, "Your session has expired. Please sign in
again." missing) and passed on a re-run — so it is flaky, and will stay flaky in the pipeline. The
same race is the likeliest cause of test report 1's exploring note 1 (a fresh page load keeping the
staff URL in the address bar), which was recorded in [pending.md](../../pending.md) with its cause
unknown.

*Fix:* one of the two should own the leaving. `AuthProvider`'s `navigate("/login")` is now redundant,
since `lib/api.ts` handles every staff 401; take it out (or make `leaveForLogin` the only path) and
assert the line in the journey.

### Scope: everything the brief asked for is there

| The brief | Where | Verified |
| --- | --- | --- |
| `staff_sessions`, the cookie a random token, only its SHA-256 stored | migration `00052`, `internal/auth/token.go`, `db/queries/sessions.sql` | Yes; `auth.Issue`/`Verify`/`TTL` are gone, and `s.secret` is now the patient sessions' alone |
| `requireUser` reads and touches the row; 30 min idle, 12 h at most | `httpapi/middleware.go` `(*server).requireUser`, `TouchStaffSession` | Yes, one query, and `auth.User` comes from it |
| Both sign-ins open one | `startStaffSession` (dev login and the Cognito callback) | Yes |
| Sign out ends the row | `logout` | Yes |
| An admin's **Sign out everywhere**, audited | `POST /api/o/{oid}/staff/{uid}/sign-out`, `session.end_all` | Yes; checked live (below) |
| Removing the last access anywhere ends every session | `endSessionsIfNoAccess`, `HasAnyAccess` (any trust, or a platform admin) | Yes, inside the same transaction; a role change isn't a removal |
| Web: any staff 401 empties the page and goes to `/login`; the other tabs follow; the idle warning | `lib/session.ts`, `lib/api.ts`, `features/session/` | Yes — but see F-1 and F-3 |
| S12's five leftovers | `AuthCallback.tsx`, `cognito/aws.go`, `cognito/idtoken.go`, `cognitoCallback`, `signOut` | All five are there; the `signOut` one is the untested one in F-1 |
| Integration: five cases per route, a signed-out cookie, both expiries on the fake clock, a removed member | `staff_sessions_integration_test.go` (4 tests, 20 sub-cases) | Yes |
| E2E: sign out in one tab, the other leaves | `e2e/journeys/test_staff_sessions.py` | Written, but red: F-2 |

Nothing big is there that the brief didn't ask for. The builder's six decisions in the build notes
are all reasonable and recorded; decision 3 (`/qa/…` left out of the redirect) is right — every QA
page's requests really are `/qa/…` only, so the testers' pages still say "Sign in as a platform
admin…".

### Tests first, tenant isolation, A-20, security

- **The five cases** for `POST …/staff/{uid}/sign-out` are all present (happy path with the audit
  row, 401, 403 for a super clinician / clinician / one-hospital admin, 404 both ways for another
  trust, and four invalid-input shapes), and the removal rules have seven sub-cases of their own.
- **Unit tests:** `auth` (token, hash, both limits), `cognito` (only `invalid_grant` is `ErrCode`;
  a failed key-set fetch is rate-limited), `lib/session.test.ts`, `features/session/idle.test.ts`,
  three new `lib/api.test.ts` cases. **Gap:** `lib/signin.ts`'s `signOut` (F-1).
- **Tenancy:** the new route is under `org(...)`, needs a whole-trust admin (`staffAdmin`), and
  `currentAccess` 404s anyone not on that trust's staff; `HasAnyAccess` is by user id only, which is
  right — it is asking "anything, anywhere".
- **A-20:** the grep prints nothing outside config, seed, infra and tests;
  `go test ./internal/repocheck` passes.
- **Security:** no secret or connection string added; the session token is never logged (the only new
  log lines are `cognito callback: account <uuid> is already linked…` and `serverError`); the
  patient router has no staff route and `/api/logout` is staff-only; `chapter.ForPatient` is
  untouched. `make sqlc` regenerates `internal/db` byte-for-byte, so the generated code matches the
  queries.
- **Docs:** `docs/decisions.md`, `docs/pending.md` (five items struck out, two new ones), the plan's
  Status, `docs/plans/README.md`, `docs/sessions/README.md`, `CLAUDE.md` and `apps/web/AGENTS.md`
  are all updated and accurate.

### Spot-checked in Chrome

1. The `BroadcastChannel` same-tab delivery and the navigation race of F-1 (three checks, above).
2. Signed in as Cara: a `"signed-out"` broadcast made that very tab empty itself and load `/login`.
3. As **Alex Author** (whole-trust super clinician), the Staff URL typed by hand →
   "Only the trust's admins can manage staff." with the full stop, no list and no buttons.
4. As **Ada Admin**, `POST /api/o/<trust A>/staff/<Cara>/sign-out` → `200 {"ended": 4}`; a made-up
   user id → `404 "That person isn't on this trust's staff."`; Bea Author isn't in trust A's staff
   list at all.
5. The audit log then holds two `session.end_all` rows, "Signed a staff member out everywhere", by
   Ada Admin, at today's date.

### Test results

```
make lint              exit 0   clean
make test              exit 0   Go no FAIL; web 600, evaluate 31, clinical 791, CDK 148, conductor 51
make test-integration  exit 0   every package ok, no FAIL (httpapi 33 s)
make sqlc              exit 0   internal/db unchanged (generated code matches the queries)
make e2e               exit 2   141 passed, 4 failed, 5 skipped (20m24s)
```

The four e2e failures:

| Journey | Verdict |
| --- | --- |
| `test_staff_sessions.py::test_signing_out_in_one_tab_empties_the_others` | **S63's — F-2.** Deterministic: failed in the full run and again on its own |
| `test_staff_sessions.py::test_a_copied_cookie_stops_working_once_that_session_is_signed_out` | **S63's — F-3.** Flaky: failed in the full run, passed on a re-run |
| `test_j8_reminders.py` | **Not S63's.** The known one, recorded at S60's, S61's and S62's verifications (the local database's e2e hospitals fill `jobs.maxPerRun`, so day 2's reminder never goes). Fails the same way on a re-run; the jobs clock offset is 0 |
| `test_patient_records.py::test_a_wrong_nhs_number_and_a_mismatch_are_refused_without_showing_the_record` | **A flake.** Passed on a re-run |

### Hand checks for Rahul

- **The Cognito fixes** (four of the five S12 leftovers) can only be seen on AWS, from S69 onwards —
  including F-1 once it is fixed: after Sign out, the managed login must really ask for the password
  again.
- Test report 1 left none: the tester ran both half-hour idle cases and the copied cookie itself.

### Suggested commits (after the fixes)

The build notes' eight are a good split and still stand; add the fixes to the ones they belong to:

1. `api: staff sessions held in the database (S63)`
2. `api: an admin signs a staff member out everywhere, and losing the last access does too (S63)`
3. `api: S12's sign-in leftovers (S63)`
4. `web: any staff 401 empties the page, and the other tabs leave with it (S63)` — **with F-1's
   fix and the first `signOut` unit tests, and F-3's**
5. `web: the idle warning, and Sign out everywhere on the Staff page (S63)`
6. `e2e: a staff sign-out really ends the session (S63)` — **with F-2's fix**
7. `web: the Staff page's refusal ends in a full stop (S63)`
8. `docs: S63 tested and verified`
