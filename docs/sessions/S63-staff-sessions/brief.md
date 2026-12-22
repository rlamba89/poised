# S63: staff sign-in sessions that really end

**Plan:** C10 ([c10-go-live.md](../../plans/c10-go-live.md)), part 1.
**Requirements:** NFR-04, NFR-05 (what a pen test would find first).
*Local phase: runs on Rahul's Mac only. Email and SMS are captured, never sent.*

**Depends on:** S62.

**What exists today:**
- A staff session is a signed token in a cookie (`internal/auth`, `auth.TTL` = 12 hours) with no row on the server. Sign out clears it in that browser only: a copied cookie works until it expires. Patients' sessions are already rows in the database (`patient_sessions`, S14; 30 minutes idle).
- A 401 shows a red "Please sign in." on the page it happened on. **Another open tab keeps showing patient names after a sign-out** (S12 test report 2, [pending.md](../../pending.md), "Staff sign-in with Cognito").
- S12's verification left small sign-in faults in the same pending.md section.

**Ask Rahul first:**
1. **How long may a staff member be idle before they're signed out?** Example: a nurse leaves a ward computer open on a patient's page.
   - (a) **30 minutes idle, and 12 hours at most** (the patients' idle time).
   - (b) 15 minutes idle. Safer on a shared computer, more signing in.
   - (c) No idle limit, 12 hours as today.

   **Recommended: (a).** A warning shows 2 minutes before, with "Stay signed in".
2. **When an admin removes or changes a staff member's access, what happens to a session they have open?**
   - (a) **Removing their last access ends every session at once;** a role change applies at their next click, as today.
   - (b) As today: memberships are read on every request, so they lose access anyway, but the session itself stays alive.

   **Recommended: (a).** It costs one line once sessions are rows.

## Build

- **Test-first.** Migration: `staff_sessions` (the token's hash, never the token; user, made, last used, ends, ended). The cookie holds a random token. `requireUser` reads the row. The dev login and the Cognito callback both make one.
- **Sign out** ends the row. **An admin's "Sign out everywhere"** for a staff member on the Staff page (audited).
- **The web app:** any staff 401 empties the page and goes to `/login`; signing out in one tab does the same in the others (`BroadcastChannel`); the idle warning.
- **S12's leftovers:** end the session when the callback fails half-way; only `invalid_grant` reads as "sign in again", other errors are logged; an account that already has another `cognito_sub` isn't silently re-linked (refused, and logged); sign-out never assumes the dev login when the config didn't load; the key-set fetch is rate-limited on failure.
- **Integration:** the five cases for each new route; a signed-out cookie sent again is a 401; idle and absolute expiry with the fake clock; a removed member's session is ended.
- **E2E:** sign out in one tab, the other tab leaves the patient list.

## Not in this session

- Cognito's paid Plus plan (compromised-password checks): S72, with the pen test. Closing the direct API Gateway address: S69.

## Manual test focus

1. Two tabs on the Episodes list; sign out in one. The other shows no patient names.
2. Copy the cookie, sign out, send it again: refused.
3. Idle: the warning, then the sign-out; "Stay signed in" keeps the page and what was typed.
4. An admin removes a staff member who is signed in elsewhere.
