# S63 build notes: staff sign-in sessions that really end

**Brief:** [brief.md](brief.md). **Answers:** [answers.md](answers.md) — 30 minutes idle and 12 hours
at most, with a warning 2 minutes before; removing someone's last access ends every session at once.

## What was built

### 1. A staff session is a row (migration 00052)

`staff_sessions` (`apps/api/db/migrations/00052_staff_sessions.sql`): `user_id`, `token_hash`,
`created_at`, `last_seen_at`, `expires_at`, `ended_at`. The cookie (`sj_token`, unchanged in name)
now carries a **random 32-byte token**; only its SHA-256 is stored, exactly as a patient's link token
is (`auth.NewSessionToken` / `auth.HashSessionToken` reuse `NewLinkToken` / `HashLinkToken`).
`auth.Issue`, `auth.Verify` and `auth.TTL` are gone — nothing signs a staff token any more.

- `auth.StaffIdle` = 30 minutes, `auth.StaffLife` = 12 hours.
- `requireUser` became `(*server).requireUser`, so it has the clock and the queries. One query per
  request (`TouchStaffSession`) checks the row is open, was seen within `StaffIdle` and hasn't passed
  `expires_at`, **and** touches `last_seen_at`; it returns the user id and name (joined from `users`),
  which is where `auth.User` now comes from. No row → 401.
- Both sign-ins open one (`startStaffSession`, used by the dev login and the Cognito callback). The
  cookie's `MaxAge` is `StaffLife`; everything else is the row's business.
- `POST /api/logout` ends the row, so a copied cookie dies with it.
- `apitest.Client.SignedIn` writes a real row instead of signing a token.

### 2. Ending sessions

- **`POST /api/o/{oid}/staff/{uid}/sign-out`** (`signOutStaffEverywhere`), whole-trust admins only,
  **audited** as `session.end_all` ("Signed a staff member out everywhere"). It answers
  `{"ended": n}` so the page can say how many browsers. Their access is untouched.
- **Removing someone's last access anywhere** ends every session they have, inside the same
  transaction (`endSessionsIfNoAccess`, called by `removeStaffAccess` and `removeStaff`). "Last
  access" means **nothing left anywhere**: `HasAnyAccess` is a membership of *any* trust, or being
  one of Preopsis's platform admins, who belong to no trust (A-21) and must keep the console. A role
  *change* is not a removal and still applies at the next click.

### 3. The web app

- **`src/lib/session.ts`** (new) is the browser's side of the session and imports nothing else of
  ours, so `lib/api.ts` can call it without an import loop: the idle clock, `leaveForLogin`, the
  `BroadcastChannel`, the line `/login` shows (moved here from `signin.ts`), and `holdSignOut`.
- **`lib/api.ts`**: for every `isStaffRequest` path, a 401 calls `staffUnauthorized()` (empty the
  page, tell the other tabs, real page load of `/login`) and anything else calls
  `staffRequestMade()` (restart the idle clock). Not staff requests: `/p/…`, `/qa/…`, `/config`,
  `/health`, `/dev/…`, `/auth/…`.
- **`features/session/StaffSessionGuard.tsx`**, mounted inside `AuthProvider` (so every staff page
  has it): the idle warning with **Stay signed in** (one `GET /api/me`), and leaving when another tab
  signs out. Its state machine and words are the pure `features/session/idle.ts`.
- **`signin.ts`'s `signOut`** now announces the sign-out to the other tabs.
- **Staff page**: `Sign out everywhere` per person (active accounts only), with a confirmation.

### 4. S12's leftovers (all five)

| Leftover | Fix |
| --- | --- |
| A failure after a successful callback leaves the session alive | `AuthCallback.tsx` posts `/api/logout` in its `catch`, before `refuseSignIn` |
| Every OAuth error reads as "sign in again" | `cognito.AWS.Exchange`: only `invalid_grant` is `ErrCode`; any other error comes back naming the OAuth code, so `serverError` logs it and the caller is told it's our fault |
| An account with another `cognito_sub` is silently re-linked | `cognitoCallback` reads `CognitoSubOf` first and refuses (403, logged with the account id); `SetCognitoSub` now writes only where the column is NULL |
| Sign-out assumes the dev login when the config didn't load | `signOut` calls `loadConfig()` again when `configLoaded()` is false |
| A failed key-set fetch isn't rate-limited | `cognito.JWKS` stores `fetched` whether the fetch worked or not, and keeps `lastErr` so callers still learn why |

## Decided by the builder (automatic mode)

1. **No new setting for the idle time.** The answer fixes 30 minutes and 12 hours, so they live in
   `internal/auth` alone; `GET /api/config` sends `staffIdleSeconds` (filled by `httpapi` from
   `auth.StaffIdle`, so `internal/config` doesn't import `auth`) and the browser warns 2 minutes
   before. A tester can still see the warning by leaving one tab alone for 28 minutes while working
   in a separate window, because the browser's idle clock is per tab.
2. **An idle tab leaves quietly.** When the *browser's* clock says the limit has passed, the page
   empties itself and goes to `/login` but says **nothing** to the other tabs: they share the session,
   and another tab may have been in use all along, which keeps it alive on the server. Only a real
   401 proves the session has ended for everyone, and that is what tells the others.
3. **The testers' tools (`/qa/…`) are left out of the 401 redirect.** They already say "Sign in as a
   platform admin to use this page." with a Sign in link (S12, `features/qa/access.ts`), which is
   more use than being sent to `/login`, and `test_cognito_signin.py` checks that wording on QA.
4. **The refusal message store moved** from `signin.ts` to `session.ts` (same `sessionStorage` key,
   so `/login` reads it exactly as before), so `api.ts` → `session.ts` has no import loop.
5. **`session.end_all` is audited** even though it touches no patient data, because the brief asks
   for it: it is an admin acting on someone else's sign-in.
6. **A `forget_session(name)` helper in `e2e/support.py`.** On QA each test user signs in through
   Cognito once per run and the whole run shares that cookie, so a journey that ends their session
   has to forget it or every later journey would share a dead one.

## Differences from the brief

- The brief's `staff_sessions` column list said "ends"; it is `expires_at` (the absolute end) with
  `ended_at` for "ended", which reads better in SQL.
- The brief also mentioned (via pending.md) that JWKS holds its lock across the fetch. Only the
  rate-limit was asked for and only that was changed: holding the lock serialises fetches, so one
  slow fetch delays at most the sign-ins happening at that moment. Left noted in pending.md.

## Worth knowing (risks and follow-ups)

- **Refusing a Cognito re-link locks people out of a re-created pool.** Every account still names the
  old pool's user, so after a pool is re-created with the same emails, each person is refused with
  "There's a problem with your Preopsis account…". The runbook line is one statement against that
  stage's database — `UPDATE users SET cognito_sub = NULL WHERE lower(email) = lower('…');` — and
  nothing in the app clears it yet. Recorded in [pending.md](../../pending.md); a platform admin's
  button for it would fit S65.
- **`staff_sessions` rows are never deleted.** They are small, and tidying old records is S64's
  retention work; noted there rather than built here.
- **`/` (the hospital picker) and the testers' pages have no idle warning**, because the guard lives
  inside `AuthProvider` and those pages don't use it. Both are transient and hold no patient data;
  any request from them still gets the 401 redirect.
- **Tests that move the clock now have to sign in again.** Six existing tests moved the clock past 7
  or 8 days with a signed-in admin, or jumped it backwards and forwards (the audit log's "two days
  ago"), which now leaves the session idle. They re-sign-in where a real person would.

## TypeScript Rahul may want to read

Only two files hold new logic, and both are plain functions with no React:

- **`apps/web/src/lib/session.ts`** — the idle clock (`staffRequestMade`, `idleSeconds`), which paths
  count (`isStaffRequest`), `leaveForLogin` (empty `#root`, then a real page load of `/login`), the
  `BroadcastChannel` pair (`announceSignOut`, `onSignOutElsewhere`) and `staffUnauthorized`.
- **`apps/web/src/features/session/idle.ts`** — `idleState(idleSeconds, limit)` returning
  "nothing", "warn with N seconds left" or "ended", and the words.

`StaffSessionGuard.tsx` is the Mantine modal around them and holds no rules of its own.

## Tests

| Command | Result |
| --- | --- |
| `make lint` | clean (`go vet -tags integration ./...`, `tsc --noEmit` in all three workspaces) |
| `make test` | **Go: no FAIL**; web **600 passed**, evaluate **31 passed**, clinical **791 passed**, CDK **148 passed**, conductor **51 passed** |
| `make test-integration` | all packages **ok**, no FAIL (httpapi 46 s) |
| `make e2e` (after the F-1 fix, 23 Dec) | **144 passed, 1 failed, 5 skipped**: only `test_j8_reminders.py`, for the reason below, which is not S63's and fails the same way on its own. Earlier rounds: **not run by the builder**: a build round has no `make dev` of its own (the conductor starts the app for the test rounds and the verification). The new `e2e/journeys/test_staff_sessions.py` collects (3 journeys) and the two journeys whose expectations changed were updated. |

**Re-run after verification 1's three fixes (23 Dec):** `make lint` exit 0 (clean), `make test`
exit 0 (Go no FAIL; web **607 passed** — the seven new `signOut` and `leaving` cases — evaluate
**31**, clinical **791**, CDK **148**, conductor **51**), `make test-integration` exit 0, every
package ok, no FAIL (httpapi 38 s). `make e2e` isn't the builder's to run (no `make dev` of its own);
the changed journeys byte-compile and the F-2 and F-3 fixes were each run against a live app when
they were made (above).

**Re-run at the finish, after test report 3 (23 Dec):** `make lint` exit 0 (clean), `make test`
exit 0 (Go no FAIL; web **607 passed**, evaluate **31**, clinical **791**, CDK **148**, conductor
**51**), `make test-integration` exit 0, every package ok, no FAIL.

**Re-run after test report 1's one fix (23 Dec):** `make lint` clean (exit 0), `make test` exit 0
(web **600 passed**, evaluate **31**, clinical **791**, Go no FAIL), `make test-integration` exit 0
with no FAIL.

New automated tests:

- `internal/auth/token_test.go`: a 43-character random token, its hash (32 bytes, stable, not the
  token, different per token), and the two limits are 30 minutes and 12 hours.
- `internal/httpapi/staff_sessions_integration_test.go` (new, 4 tests, 20 sub-cases): the row and its
  hash, activity touching `last_seen_at`, a copied cookie dying with the session, a made-up token
  writing no row, Sign out ending only that browser; 30 minutes idle and 12 hours absolute with the
  fake clock; the five cases for `POST …/staff/{uid}/sign-out` including the audit row; and the
  removal rules (last access anywhere, one of two, another trust, a platform admin, a role change, a
  refused removal).
- `internal/cognito/aws_test.go`: only `invalid_grant` is `ErrCode`, and the error names the OAuth code.
- `internal/cognito/idtoken_test.go`: a failed key-set fetch is held off like an unknown key id.
- `internal/httpapi/cognito_integration_test.go`: another pool's sub for the same email is refused,
  not re-linked, and works once the sub is cleared.
- `apps/web/src/lib/session.test.ts`, `src/features/session/idle.test.ts`, and three new cases in
  `src/lib/api.test.ts`.
- `e2e/journeys/test_staff_sessions.py`: sign out in one tab and the other leaves the patient list; a
  copied cookie refused; an admin's Sign out everywhere (marked `dev_login`, for the reason above).

## Test round 1 (23 Dec)

[Test report 1](test-report-1.md): **20 of 20 passed, 0 failed, 0 blocked — nothing to fix.** The
tester ran both half-hour idle cases for real (the warning at +28 minutes counting down each second,
**Stay signed in** keeping the page and an unsaved General notes draft, the tab emptying itself at
+30 minutes), so the hand checks below are now only worth a look, not needed.

Its three exploring notes:

1. **The Staff page's refusal was missing its full stop** — the only code change this round:
   `StaffPage.tsx` now says "Only the trust's admins can manage staff." like the API, and
   `e2e/journeys/test_staff.py` asserts the full stop, so an automated test covers it.
   It was like this before S63 (S09's own wording), but S63 touched the file and the test plan's
   expected wording has the stop.
2. **A dead session found on a *fresh page load* leaves the staff URL in the address bar** while
   showing the sign-in page with the right line. **Not changed:** no patient details are shown, the
   ids are UUIDs, and signing in there opens the page normally; the already-open-tab path (T-01) does
   land on `/login`. On paper the first-load path should navigate too, so the cause isn't pinned down
   and whoever looks next should watch the sequence in DevTools first. Recorded in
   [pending.md](../../pending.md).
3. **T-08's step order signs the tester out of their other windows** (remove the last access, *then*
   invite again, which leaves them with no access in between). The behaviour is right —
   `endSessionsIfNoAccess` did exactly its job. The test plan now says to invite first and remove
   second, so a retest doesn't cost another idle run.

## Verification 1's fixes (23 Dec)

[verify.md](verify.md) gave **Needs fixes** with three findings, all in the browser's half. Each was
fixed test-first.

### F-1 · Sign out cancelled its own sign-out from Cognito (AWS only, security)

A `BroadcastChannel` message reaches every **other** channel object of the same name in the origin,
**including the ones in the tab that posted it**. So `signOut`'s own `StaffSessionGuard` heard the
announcement and ran `leaveForLogin()` → `window.location.replace("/login")`, which cancelled the
pending cross-origin `assign(logoutUrl(cognito))`: the managed login stayed signed in, and the next
**Sign in** on a shared computer would have gone straight back in as that person (S12 test report 1,
finding 2 again).

- **Fix:** `lib/session.ts` has a `leaving` flag, set by `announceSignOut()` and checked in
  `onSignOutElsewhere`'s handler. The tab that announces is already leaving by itself, so it never
  acts on its own message. `resetSessionForTests` clears it.
- **Tests (written first, both red before the fix):**
  - `lib/session.test.ts`: "the tab that announces never acts on its own message (S63 verification 1,
    F-1)"; the other-tab cases now post from a channel of their own (`anotherTabSignsOut`,
    `anotherTabListening`), which is what a real other tab is — it has its own copy of the module,
    so its `leaving` is false.
  - `lib/signin.test.ts`: **the first unit tests `signOut` has ever had**, five of them — the dev
    login's branch (POST /api/logout, the announcement, `toLogin`, no `assign`), the Cognito branch
    (the guard **not** called, **no** `location.replace`, `assign(logoutUrl)`, no `toLogin`), a
    failed `POST /api/logout` signing out anyway, the `configLoaded()` retry (the other untested
    S12 leftover: it loads `GET /api/config` again and still ends the managed login's session), and
    the fall back to `/login` when the config still can't be loaded.
- **And so the flag can't stick:** `staffRequestMade()` clears it, because a staff request that was
  answered proves this tab is signed in and isn't leaving after all. Without that, a 401 on `/login`
  itself (which announces but has nowhere to go) followed by a sign-in in that same page would leave
  the tab deaf to the other tabs for the rest of its life. One test covers it.

### F-2 · the session's own main journey failed on every run

`as_user("Cara Clinician").published_hq(…)` is a 403: Cara is a clinician of one hospital, and only
whole-trust super clinicians and admins may change the trust's questionnaires. Fixed: **Alex Author**
publishes the HQ and makes the episode; Cara is still who the journey signs in as.

### F-3 · the reason for being signed out was lost on a fresh page load

`AuthProvider` ran `navigate("/login", { replace: true })` on a 401 that `lib/api` had **already**
dealt with (`staffUnauthorized` → a real page load of `/login`). The two raced, and `/login` consumes
the line on its first render, so when the client-side render won the real load that followed told the
person nothing.

- **Fix:** `lib/api.ts` is the one owner of leaving. `AuthProvider`'s `catch` does nothing now, and
  `useNavigate` and `ApiError` are no longer imported there.
- **Test:** the race couldn't be made to fail on demand on this machine (the real load usually wins
  locally; it was the pipeline and the 20-minute full run that lost it), so the journey makes it
  deterministic: `slow_login` holds the `/login` **page itself** back 1.5 s, as a busy ward's network
  does, which makes the client-side render win every time. With the old `AuthProvider` the journey
  fails (checked: the sign-in page comes up with no line); with the fix it passes. Three runs of the
  file in a row, green.
  - The line that tab is shown is **"Please sign in."**, not the expired session's line: Sign out
    clears the cookie for the whole browser, so its next request arrives with no cookie at all. The
    copied cookie (its own browser, its own jar) is the one told "Your session has expired…".
  - This is also the cause of test report 1's exploring note 2 (a fresh page load keeping the staff
    URL in the address bar while showing the sign-in page), recorded in
    [pending.md](../../pending.md) with its cause unknown. Now known and fixed; the pending entry is
    struck out.
- Two gotos in the journey now use `wait_until="commit"`: a page that replaces itself with `/login`
  mid-load means Playwright's `goto` can never see the `load` event of the document it asked for
  (`net::ERR_ABORTED`, or a 30 s wait). What the journey waits for is the URL and the line.

**One flake seen and not changed:** `Page.goto` to the episodes URL timed out waiting to commit in
two runs out of about fifteen, on a machine running other test suites at the same time; eighteen
later runs (six with tracing off, twelve with it on) were green. It isn't the app: nothing happens
between the sign-out and that request. Worth another look if the pipeline shows it.

## Test round 2 (23 Dec)

[Test report 2](test-report-2.md): **15 passed, 2 failed** (T-02, T-07 and T-08 not re-run: they
passed in round 1 and nothing this round touched them). Both of round 1's exploring notes are
confirmed fixed. The two failures (T-05 and T-06) are the same one thing, F-1.

### F-1 · "signed out of 171 browsers" counted sessions that had already died

**What the tester saw:** after **Sign out everywhere** on Alex Author, who was signed in nowhere,
the green line said "Alex Author has been signed out of **171 browsers**"; Bea Author "12 browsers";
Cara, signed in on exactly one, "6 browsers". The reassuring "… wasn't signed in anywhere." could
never appear for anyone who had ever used the system. The tester found the cause too, and it was
right.

**Why.** `EndStaffSessionsOf` counted every row with `ended_at IS NULL`, while `TouchStaffSession`
— the query that decides whether a session still *works* — also wants `last_seen_at > idle_since`
and `expires_at > now`. A session that dies of the 30-minute idle limit or the 12-hour limit is
never marked `ended_at` (tidying those rows is S64), so every one of them was still counted.

**Fix** (`apps/api/db/queries/sessions.sql`, one query): the UPDATE still closes **every** open row
— those rows should be closed, and closing them is what makes a second press say "wasn't signed in
anywhere." — but it now returns `last_seen_at, expires_at` and the count applies
`TouchStaffSession`'s own two conditions, so the number is how many browsers were really signed in.
`endSessionsOf` passes `IdleSince: now.Add(-auth.StaffIdle)`, exactly as `requireUser` does; nothing
else changed, and `endSessionsIfNoAccess` still ignores the count.

**Tests** (red first, all three subtests failing with 2, 1 and 2):
`TestSignOutEverywhereCountsLiveSessionsOnly` in `staff_sessions_integration_test.go` — sessions
that died of the idle limit count 0 (and are still closed), a session past the 12-hour limit that
was seen minutes ago counts 0 (busy all day, a request every 25 minutes, then past `StaffLife`),
and with one dead and one live session the count is 1 and the live one really ends.

The web wording needed no change: `StaffPage.tsx` already says "wasn't signed in anywhere." at 0 and
"1 browser" at 1. The e2e journey's assertion stays loose ("has been signed out of"), because the
seeded Cara may hold live sessions from earlier journeys in the same run; the count itself is an
API → database question and is tested there.

### `make e2e` after the F-1 fix: 144 passed, 1 failed, 5 skipped — the failure isn't S63's

The full suite was run against the conductor's `make dev` (16 m 42 s). Everything passed but
`test_j8_reminders.py` (S16's day-2 reminder), which fails **on its own in three seconds** and has
nothing to do with sessions: the local database holds **527 hospitals in 524 trusts** left by every
earlier e2e run, `POST /api/qa/jobs/run` makes every one of their auto-archives due, `ClaimDueJob`
takes the auto-archives first and `RunDue` stops at `maxPerRun` = 500 — so a press answers
`{"jobs":500,"autoArchives":500,"reminders":0}` and no reminder job is ever reached. Confirmed by
pressing it four times by hand (500 auto-archives each time, 0 reminders). `apps/api/internal/jobs`
and `db/queries/jobs.sql` are untouched by S63 (last changed by S61), and the staff-session
journeys and both journeys S63 changed pass. Recorded in [pending.md](../../pending.md) with the
remedy (a reset of the e2e database, or keeping the auto-archives out of the cap).

## Test round 3 (23 Dec)

[Test report 3](test-report-3.md): **20 passed, 0 failed, 0 blocked — nothing to fix.** Report 2's
F-1 is confirmed fixed, proved three ways against the database at the moment of each press: Sue Super
had **17** open rows of which only **6** were live, and the page said "signed out of **6** browsers"
(report 2's code would have said 17); Cara on one window said "**1 browser**" (singular); Bea's 12
live sessions read 12, and a second press read "**Bea Author wasn't signed in anywhere.**" The large
numbers are the conductor's own `make e2e` run minutes earlier — every journey signs a seeded user in
and never signs out, so those sessions were genuinely live.

Everything else in the plan passed too, including the cases report 2 left out (T-02, T-07, T-08), the
two timed idle cases, the patient's side at 390x844 and all six regressions. **No hand checks** were
left: the tester could run every case this round.

Its five exploring notes need no code change: double-pressing the confirmation is harmless (one green
line, no second request); another trust's staff URL leaks nothing (the hospital picker and "You don't
have access to this hospital"); the row and its dialog work from the keyboard; a dead session is still
noticed only at the next request (by design, decided in automatic mode 2); and the dev sign-in page
still lists every leftover account from earlier rounds, which is what makes the e2e runs' session
counts large (removing someone from a trust keeps the account, as the confirmation promises).

## Hand checks for Rahul

- ~~**The idle warning after 28 minutes** and the sign-out after 31 (T-03, T-04)~~: **done by the
  tester** in test report 1, timed to the second, with a screenshot (`t03-warning.png`).
- ~~**Copying the `sj_token` cookie** (T-02)~~: **done by the tester** too (the copy listed episodes
  while the session lived, and was refused after Sign out).
- **The Cognito fixes** can only be seen on AWS (S69 onwards).

## Suggested commits

1. `api: staff sessions held in the database (S63)` — migration 00052, `internal/auth`,
   `db/queries/sessions.sql`, `requireUser`, `startStaffSession`, `logout`, the apitest harness, and
   the auth and session integration tests.
2. `api: an admin signs a staff member out everywhere, and losing the last access does too (S63)` —
   `signOutStaffEverywhere`, `endSessionsIfNoAccess`, the `session.end_all` audit action, the route,
   and their tests.
3. `api: S12's sign-in leftovers (S63)` — the Cognito re-link refusal, `Exchange`'s OAuth errors, the
   JWKS rate limit, `CognitoSubOf`, and their tests.
4. `web: any staff 401 empties the page, and the other tabs leave with it (S63)` — `lib/session.ts`,
   `lib/api.ts`, `signin.ts`, `AuthCallback.tsx`, `Login.tsx` and their tests.
5. `web: the idle warning, and Sign out everywhere on the Staff page (S63)` —
   `features/session/`, `lib/auth.tsx`, `lib/config.ts`, `StaffPage.tsx` and their tests.
6. `e2e: a staff sign-out really ends the session (S63)` — the new journey, `forget_session`, and the
   two journeys whose expectations changed.
7. `web: the Staff page's refusal ends in a full stop (S63)` — `StaffPage.tsx` and the tightened
   `test_staff.py` assertion (test report 1, exploring 2).
8. `api: "signed out of N browsers" counts only the browsers really signed in (S63)` —
   `db/queries/sessions.sql`, `endSessionsOf` and `TestSignOutEverywhereCountsLiveSessionsOnly`
   (test report 2, F-1).
9. `docs: S63 tested and verified` — the plan and session status, decisions.md, pending.md, CLAUDE.md
   and `apps/web/AGENTS.md`.
