# S63 test report 3 (retest)

**Summary: 20 passed, 0 failed, 0 blocked**

| | |
| --- | --- |
| Commit | `649951b` (`docs: S62 tested and verified`); S63's own work is still uncommitted, as the builder left it (54 entries in `git status`) |
| When | 23 Dec 2026, 20:23 – 20:50 (machine clock IST; the app's own clock Europe/London) |
| URL | http://localhost:3000 (API :8080), restarted by the conductor just before this round |
| Config | `GET /api/config` → `staffIdleSeconds: 1800`, `staffSignIn.devLogin: true`, `paperSize: A4` |
| Browsers | Chrome through Claude in Chrome (1456×829) for the staff cases; Playwright Chromium wherever a case needs a second independent sign-in or a copied cookie (the plan's Setup allows it) |
| Phone size | 390×844 with touch, in Playwright (Chrome itself refuses a window narrower than 500 px) |

**What this round was for.** Test report 2's one failure, **F-1** ("signed out of 171 browsers": the
count included sessions that had already died of the idle or 12-hour limit). The plan's note says only
**T-05** and **T-06** need re-running; I also re-ran **T-07** and **T-08**, which report 2 left out, the
plan's regressions, and the main happy paths. **F-1 is fixed** (see below). Nothing new failed.

**Test data built this round** (through the UI unless said otherwise):

- Episode **Patsy MT63 R3 2055** at Hospital A1, a made-up patient on *Demo pre-op HQ v1* (T-13, R-03, T-14).
- **Zoe Test MT63 2041** (`zoe.mt63.2041@example.test`): invited, signed in once, then **removed from the
  trust** again (T-11). The account stays, as the confirmation promises.
- Val Clinician's and Cara Clinician's access was removed and put back (T-07, T-08), and Cara's role was
  changed to Super clinician and **back to Clinician** (T-09). Checked in the database at the end: Trust A's
  memberships are exactly as they were found (Ada whole trust admin, Alex whole trust super clinician, Cara
  A1 clinician, Max A2 clinician, Sue A1 super clinician, Val A2 clinician). Trust B is untouched.

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 Sign out in one tab empties the other | Pass | the second tab went to `/login` by itself, no names, no header, no Sign out; Back had nothing to go to ("Cannot find a next page in history") |
| T-02 A copied cookie stops working | Pass | run in Playwright, which can read the httpOnly `sj_token`: the copy in a separate context listed episodes while the session was live, and after Sign out it reloaded to `/login` with "Your session has expired. Please sign in again." |
| T-03 The idle warning, and Stay signed in | Pass | with the page's own clock moved on: nothing at 27 min; at 28:10 "Are you still there?"; the countdown read **104** four seconds after 108 (it counts each second); **Stay signed in** closed the box, kept the URL, kept a marker set on `window` (so nothing reloaded) and kept the unsaved General notes draft |
| T-04 Running out of time signs you out | Pass | the same tab, 31 minutes on from Stay signed in, emptied itself to `/login`: "You were signed out because you hadn't used Preopsis for a while. Please sign in again." |
| T-05 An admin signs someone out everywhere | **Pass** | the confirmation says what it should; with Cara signed in on exactly one browser the green line read "**Cara Clinician has been signed out of 1 browser.**" (singular). Her window then went to `/login` on its next request and she signed straight back in to Hospital A1's episodes; her access was never touched |
| T-06 Sign out everywhere: who may do it | **Pass** | no Staff link for Alex; his typed `…/staff` says "Only the trust's admins can manage staff." with no list and no buttons; no Staff link for Max at Hospital A2, and at Hospital B1 the list is Trust B's only (Bea, Max, one expired Trust B invite — **no Cara**). Sign out everywhere on Bea gave "**signed out of 12 browsers**", matching the 12 sessions she really had live, and pressing it again gave "**Bea Author wasn't signed in anywhere.**" |
| T-07 Removing someone's last access signs them out | Pass | Val's window went to `/login` ("Your session has expired…"), not a "Hospital not found." box; the Invite put her back ("Val Clinician already had an account, so they were given access to Hospital A2 as Clinician. No new account was made.") and she signed in to Hospital A2 again |
| T-08 One of two accesses: they keep working | Pass | with A1 removed Cara stayed signed in, A2's episodes opened and A1 said "You don't have access to this hospital"; put back in the plan's order, she was still signed in throughout |
| T-09 A role change is not a sign-out | Pass | still signed in; the badge read SUPER CLINICIAN after a reload, and Clinician again once it was put back |
| T-10 Signing yourself out everywhere | Pass | Ada landed on `/login` with "Your session has expired. Please sign in again." and signed in again at once |
| T-11 An invited person who has never signed in | Pass | "INVITED · EXPIRES 30/12/2026" with Resend invite and **no** Sign out everywhere; ACTIVE **with** it after Zoe's first sign-in; Remove from trust then sent her window to `/login` on its next request |
| T-12 The audit log records it | Pass | four rows "Signed a staff member out everywhere", Ada Admin, 23/12/2026 20:25–20:26 |
| T-13 The patient's side is untouched (390×844) | Pass | the patient opened the invite, confirmed their date of birth, answered a Question Set, and — while a staff member was signed out in another window — saved an answer and moved to the next page; the answers were still there on a fresh load. No sideways scroll (390/390) |
| T-14 Deep links and reloads after a sign-out | Pass | "Please sign in." on `/login` with no patient details; the same URL opened normally after signing in again |
| R-01 Everyone can still sign in | Pass | Cara → Episodes, Ada and Alex → the hospital picker, Max → his two trusts, Sam → the platform console |
| R-02 The Staff page still works | Pass | invite, change role, add a second access, remove it, remove from trust — each with its own green line (covered across T-07, T-08, T-09, T-11) |
| R-03 The patient's invite still works | Pass | captured invite → date of birth → questionnaire (inside T-13) |
| R-04 The audit log still loads | Pass | Who = Cara Clinician showed her rows |
| R-05 The console still works | Pass | Sam → Trusts → a trust's page opened, with its hospitals and opt-ins |
| R-06 The testers' tools still work | Pass | `/qa/messages` and `/qa/jobs` both load; neither sends you to the sign-in page |
| Report 2, F-1 (the browser count) | **Fixed** | see below |

---

## F-1 is fixed: the count is now the browsers really signed in

The query now closes every open row but counts only the ones that were live by `TouchStaffSession`'s own
rules. Checked three ways, each time against the database taken at the moment of the press:

| Who | rows open | really live | what the page said |
| --- | --- | --- | --- |
| **Sue Super** | **17** | **6** | "Sue Super has been signed out of **6** browsers." |
| Cara Clinician (the e2e run's leftovers) | 35 | 35 | "… signed out of 35 browsers." |
| Cara Clinician (T-05, one window) | 1 | 1 | "… signed out of **1 browser**." (singular) |
| Cara Clinician (exploring, four windows) | 4 | 4 | "… signed out of 4 browsers." |
| Bea Author, then pressed again | 12 → 0 | 12 → 0 | "… 12 browsers.", then "**Bea Author wasn't signed in anywhere.**" |

Sue Super is the one that proves it: 17 rows were closed and the page said 6, and afterwards the database
confirmed 17 rows newly stamped `ended_at`, of which exactly 6 had been seen in the last 30 minutes and were
not past their absolute end. Under report 2's code that line would have read "17 browsers".

**Why some numbers are large.** The conductor ran the end-to-end journeys a few minutes before this round
(the newest questionnaires are stamped 20:17–20:19), and every journey signs a seeded user in and never
signs out, so Alex had 138, Cara 35 and Bea 12 sessions that were **genuinely live**. Those counts are
right, not a bug — the plan's T-06 step 4 expects "wasn't signed in anywhere." only for someone who really
is signed in nowhere, which is what the second press showed.

## Found while exploring

1. **Double-pressing the confirmation is harmless.** A double-click on **Sign out everywhere** in the
   dialog gave one green line and no error, no second message and no failed request.
2. **Another trust's staff URL leaks nothing.** As Ada (Trust A), typing Trust B's
   `…/o/<trust B>/h/<hospital B1>/staff` gives "You don't have access to this hospital" and a hospital
   picker — no names, no buttons.
3. **The row is reachable and usable from the keyboard.** 35 Tab presses from the top of the Staff page
   reach "Sign Sue Super out everywhere"; Enter opens the dialog, and Tab to "Sign out everywhere" plus
   Enter carries it out.
4. **A dead session is still noticed only at the next request** (report 2's note 1, unchanged and by
   design): a signed-out person's other browser keeps showing its last screen until something asks the
   server, then goes to `/login` at once.
5. **The dev sign-in page still lists every leftover account** from earlier rounds (`Rex Reg MT63`,
   `🙂@example.test`, dozens of `Zoe E2E …`), because removing someone from a trust keeps the account. Only
   noted again because it is what makes the e2e runs' session counts so large.

## Console and network errors

No console errors or warnings on the Staff, Audit, Episodes or episode pages, and every `/api/*` request
seen on the Staff page returned 200 (`/api/config`, `/api/me`, `/api/o/{oid}/staff`; the duplicates are
React's development double-render, as before).

## Hand checks for Rahul

None. Every case in the plan could be run by the tester this round, including T-02 (the copied cookie) and
the two timed cases.

Out of scope, as the plan says, and **not** tested: Cognito's managed login and this session's S12 fixes
(AWS only), the 12-hour limit (needs a movable clock on the server), and tidying old session rows (S64).

## Where the GIF is

- `~/Downloads/S63-T01-retest3-sign-out-empties-other-tab.gif` — the main happy path (T-01): Cara signs in,
  two tabs show the list, Sign out in one, and the other is on `/login` with nothing of the patients left.
- Screenshots of the timed cases (`t03-after-stay.png`, `t04-signed-out.png`) and of the patient's phone
  journey (`p-*.png`) are in this run's scratchpad,
  `/private/tmp/claude-501/-Users-rahul-poised/27df9e16-66e1-4681-982a-b6d0b022857c/scratchpad/mt/`.

## What I'd tell the builder

Report 2's F-1 is fixed and the number an admin is shown is now the browsers they really signed someone out
of — proved on a person with 17 open rows of which only 6 were live. Everything else in the plan passes
too: the idle warning and Stay signed in, the 30-minute sign-out, the copied cookie, Sign out everywhere and
who may do it, losing the last access, keeping one of two, a role change, the audit row, the patient's side
at phone size, and all six regressions. Nothing failed and nothing was blocked.
