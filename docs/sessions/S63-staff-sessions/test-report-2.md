# S63 test report 2 (retest)

**Summary: 15 passed, 2 failed, 0 blocked** (17 cases run; T-02, T-07 and T-08 not re-run — see the table)

| | |
| --- | --- |
| Commit | `649951b` (`docs: S62 tested and verified`); S63's own work is still uncommitted, as the builder left it |
| Working tree | the S63 files in `git status` (53 entries), nothing else; test report 1's two fixes are in (`StaffPage.tsx`'s full stop, and `lib/api.ts` owning the leaving) |
| When | 23 Dec 2026, 17:48 – 19:55 (machine clock IST; the app's own clock Europe/London) |
| URL | http://localhost:3000 (API :8080), restarted by the conductor just before this round |
| Config | `GET /api/config` → `staffIdleSeconds: 1800`, `staffSignIn.devLogin: true` |
| Browsers | Chrome through Claude in Chrome (1456×829) for the staff cases; Playwright Chromium wherever a case needs a second independent sign-in (the plan's Setup allows it) |
| Phone size | 390×844 with touch, in Playwright (Chrome itself refuses a window narrower than 500 px) |

**Test data built this round** (through the UI unless said otherwise):

- Episode **Patsy MT63 Retest 1810** at Hospital A1, a made-up patient on *Demo pre-op HQ v1* (T-13, R-03).
- **Nina MT63 1800** (`nina.mt63.1800@example.test`): invited, role changed, a second access added and removed,
  signed in once, then **removed from the trust** again (R-02, T-11).
- Cara Clinician's role was changed to Super clinician and **put back to Clinician** (T-09).
  Nobody's access is different from how it was found; the Staff page ends the round as it began.

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 Sign out in one tab empties the other | Pass | the second tab was on `/login` with no names, no header and no Sign out; Back has nothing to go back to |
| T-02 A copied cookie stops working | Not re-run | passed in report 1; its substance (a browser holding a cookie whose session has ended) was met twice this round: "Your session has expired. Please sign in again." |
| T-03 The idle warning, and Stay signed in | Pass | no warning at 27 minutes; at 28 "You'll be signed out in 108 seconds…" with the "Nothing you've typed is lost" line, counting down each second (108 → 104 in four); Stay signed in kept the page, the `window` marker and the unsaved draft; 28 minutes later the warning came back. Timed with the page's own clock moved on — see the note below |
| T-04 Running out of time signs you out | Pass | the warning at 28 minutes, then at 30 the page emptied itself to `/login`: "You were signed out because you hadn't used Preopsis for a while. Please sign in again."; a real-time run (no clock tricks) also showed the episode URL then saying "Your session has expired. Please sign in again." with no patient details |
| T-05 An admin signs someone out everywhere | **Fail** | the sign-out itself works (Cara's other window went to `/login` on its next request, and she signed straight back in), but the green line said "**6 browsers**" when she was signed in on one — F-1 |
| T-06 Sign out everywhere: who may do it | **Fail** | the permissions are right (no Staff link for Alex or for Max at Hospital A2; Trust B's staff only at B1, no Cara) and the refusal now ends in a full stop, but step 4 gave "Bea Author has been signed out of **12 browsers**" where the plan expects "wasn't signed in anywhere." — F-1 again |
| T-07 Removing someone's last access signs them out | Not re-run | passed in report 1; the same code ran when Nina MT63 1800 was removed from the trust (R-02's tidy-up) with no trouble |
| T-08 One of two accesses: they keep working | Not re-run | passed in report 1; untouched by this round's fixes |
| T-09 A role change is not a sign-out | Pass | still signed in; the badge read SUPER CLINICIAN after a reload, and Clinician again once it was put back |
| T-10 Signing yourself out everywhere | Pass | Ada landed on the sign-in page at once and signed in again |
| T-11 An invited person who has never signed in | Pass | "INVITED · EXPIRES 30/12/2026" with Resend invite and **no** Sign out everywhere; ACTIVE **with** it after Nina's first sign-in |
| T-12 The audit log records it | Pass | "Signed a staff member out everywhere", Ada Admin, 23/12/2026 17:53 and 17:55 |
| T-13 The patient's side is untouched (390×844) | Pass | the patient answered and finished a Question Set while a staff member was signed out; the answers survived a reload; no sideways scroll (390/390) |
| T-14 Deep links and reloads after a sign-out | Pass | "Please sign in." on `/login` with no patient details; the same URL opened normally after signing in again |
| R-01 Everyone can still sign in | Pass | Cara → Episodes, Ada and Alex → the hospital picker, Sam → the platform console, Max → his two trusts |
| R-02 The Staff page still works | Pass | invite, change role, add a second access, remove it — each with its own green line |
| R-03 The patient's invite still works | Pass | captured invite → date of birth → questionnaire (inside T-13) |
| R-04 The audit log still loads | Pass | Who = Cara Clinician showed her rows |
| R-05 The console still works | Pass | Sam → Trusts → a trust's page opened |
| R-06 The testers' tools still work | Pass | `/qa/messages` and `/qa/jobs` both load; neither sends you to the sign-in page |
| Report 1, exploring 1 (the address bar) | **Fixed** | a fresh page load on a dead session now lands on `/login` in the address bar, with "Your session has expired. Please sign in again." |
| Report 1, exploring 2 (the full stop) | **Fixed** | Alex at `…/staff` reads "Only the trust's admins can manage staff." |

---

## Failures in detail

### F-1 · "Signed out of 171 browsers": the count includes sessions that ended long ago — Minor

**Where:** the Staff page's green line after **Sign out everywhere** (T-05 step 4, T-06 step 4).

**Steps:**
1. As **Ada Admin**, open **Staff** at Hospital A1.
2. Press **Sign out everywhere** on **Alex Author**, who is signed in **nowhere** (he last used the app
   hours earlier, long past the 30-minute idle limit).
3. Confirm.

- **Expected** (the plan): how many browsers he is signed in on — here "Alex Author wasn't signed in anywhere."
- **Actual:** "**Alex Author has been signed out of 171 browsers.**"

The same on Trust B as Max Multi: "**Bea Author has been signed out of 12 browsers.**" (she is signed in
nowhere), and on Cara at 17:53: "signed out of **6** browsers" when exactly **one** of her browsers was live.
Pressing the button a second time, when every row really is ended, does give "Alex Author wasn't signed in
anywhere." — so the wording is fine; the number is not.

**Why.** `EndStaffSessionsOf` (`apps/api/db/queries/sessions.sql`) counts every row with `ended_at IS NULL`,
while `TouchStaffSession` — the query that decides whether a session still works — also requires
`last_seen_at > idle_since` and `expires_at > now`. A session that died of the 30-minute idle limit or the
12-hour limit is never marked `ended_at`, so it is still counted, and those rows are kept (tidying them is
S64). Checked in the database at 19:30, beside the app's own numbers:

| Who | rows with `ended_at IS NULL` | really live (seen in the last 30 minutes, not past `expires_at`) |
| --- | --- | --- |
| Ada Admin | 72 | 0 |
| Alex Author | 171 | 0 |
| Bea Author | 12 | 0 |
| Cara Clinician | 2 | 0 |
| Sue Super | 11 | 2 (the two idle tabs) |

**Effect.** Nothing dangerous: the sessions it ends were dead anyway, and a live one is still ended. But the
admin is told a number that can be wrong by two orders of magnitude, and the reassuring "… wasn't signed in
anywhere." can never appear for anybody who has used the system before — which is exactly what the plan's
T-06 step 4 expects. (The same count is not shown anywhere else: `endSessionsIfNoAccess` ignores it.)

GIF: `~/Downloads/S63-F1-signed-out-of-171-browsers.gif`.

---

## How the two timed cases were run (T-03, T-04)

Both were run with **the page's own clock moved on** (Playwright's clock API: the page is loaded, left
alone, and its clock fast-forwarded), so each threshold could be read to the second:

| Idle | What the page did |
| --- | --- |
| 27:00 | nothing (no warning) |
| 28:10 | "Are you still there? — You'll be signed out in 108 seconds because you haven't used Preopsis for a while." with "Nothing you've typed is lost: staying signed in keeps this page as it is." and **Stay signed in** |
| +4 s | the number had gone 108 → 104 (it counts each second) |
| Stay signed in | the box closed, the URL was unchanged, a marker set on `window` before the wait was still there (so nothing reloaded), and the unsaved General notes draft was still in the box |
| +28:10 after that | the warning came back — the clock restarts from the last thing you do |
| (second tab) 30:20, untouched | the page emptied itself to `/login`: "You were signed out because you hadn't used Preopsis for a while. Please sign in again." |

A **real-time** run (two tabs opened at 17:50 and left alone, no clock tricks) ended the same way, with the
episode's URL afterwards saying "Your session has expired. Please sign in again." and no patient details —
but it took until +59 minutes rather than +30, and a second real-time attempt in two headed windows left
behind everything else logged nothing at all in 34 minutes. See exploring note 2: it is Chromium freezing a
background window's timers, not the app. Report 1 timed both cases in real time on a window in use, and the
server-side limits have their own automated tests.

## Found while exploring

1. **A dead session is noticed only at the next request** (by design, worth knowing). After an admin signs
   Cara out everywhere, her other browser still shows the episode list until something asks the server:
   clicking the nav link for the page she is *already* on makes no request, so nothing happens, while any
   real navigation or reload sends her to `/login` at once. Inside one browser S63's BroadcastChannel covers
   it (T-01); across browsers there is nothing to push.

2. **A frozen background window's countdown doesn't run.** With both idle tabs behind other windows (and
   headless, in my first attempt), Chromium froze their timers: the warning never appeared and one page only
   emptied itself at +59 minutes. The server session had ended on time throughout — every request from those
   pages was refused, and the page said the right thing when it finally woke — so nothing fresh could be
   loaded; a real user returning to the tab unfreezes it and it leaves within seconds. Not reported as a
   failure, but it is why a frozen tab can still show its last-loaded screen past the 30 minutes.

3. **Leftover accounts from earlier rounds are listed on the dev sign-in page** (`Rex Reg MT63`,
   `🙂@example.test`, many `Zoe E2E …`): removing someone from a trust keeps the account, which is what the
   confirmation promises. Only noted because it is what makes F-1's counts so large.

## Console and network errors

No console errors or warnings, and no unexpected 4xx or 5xx on any staff page this round (checked with
`read_console_messages` and `read_network_requests` on the Staff, Audit and Episodes pages).

## Hand checks for Rahul

None. Every case run here could be run by the tester.

Out of scope, as the plan says, and **not** tested: Cognito's managed login and this session's S12 fixes
(AWS only), the 12-hour limit (needs a movable clock on the server), and tidying old session rows (S64).

## Where the GIFs are

- `~/Downloads/S63-T01-retest-sign-out-empties-the-other-tab.gif` — the main happy path (T-01).
- `~/Downloads/S63-F1-signed-out-of-171-browsers.gif` — F-1.
- Screenshots of the timed cases (`t03-warning.png`, `t03-after-stay.png`, `t03-warning-again.png`,
  `t04-signed-out.png`) and of the patient's phone journey are in the run's scratchpad,
  `/private/tmp/claude-501/-Users-rahul-poised/f52e6ac8-1eb4-40c8-82a2-e1f338314f5f/scratchpad/mt/`.

## What I'd tell the builder

Both of report 1's cosmetic findings are fixed, and everything else — the idle warning, Stay signed in, the
30-minute sign-out, Sign out everywhere, the audit row, the patient's side, and all six regressions — passes.
The one new failure is F-1: the "signed out of N browsers" line counts session rows that had already died of
the idle or 12-hour limit, so an admin can be told "171 browsers" for somebody who is signed in nowhere.
