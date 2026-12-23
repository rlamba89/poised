# S63 test report 1

**Summary: 20 passed, 0 failed, 0 blocked**

| | |
| --- | --- |
| Commit | `649951b` (`docs: S62 tested and verified`); S63's own work is still uncommitted, as the builder left it |
| Working tree | the S63 files listed in `git status` (migration 00052, `session.ts`, `StaffSessionGuard`, …), nothing else |
| When | 23 Dec 2026, 12:30 – 14:30 (Europe/London app, machine clock the same day) |
| URL | http://localhost:3000 (API :8080) |
| Config | `GET /api/config` → `staffIdleSeconds: 1800`, `staffSignIn.devLogin: true` |
| Browsers | Chrome, through Claude in Chrome (1512×805 / 1456×829), and Playwright Chromium for every case needing two or more independent sign-ins — the plan's Setup allows "Playwright's second browser context" |
| Phone size | 390×844 with touch (T-13, and the Staff page while exploring) |

**Test data built for this round** (through the UI unless said otherwise):

- Episode **Patsy MT S63 1240** at Hospital A1, a made-up patient on *Demo pre-op HQ v1* (T-13, R-03).
- **Zoe Test MT63** (T-11) and **Rex Reg MT63** (R-02): invited, used, then removed from the trust again.
- Cara Clinician's and Val Clinician's access were changed and **put back as they were found**
  (Cara *Hospital A1 · Clinician*, Val *Hospital A2 · Clinician*). Nothing else was changed.

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 Sign out in one tab empties the other | Pass | the second tab was on `/login` within a second; no names, no header, no Sign out; Back gives a blank page, not the list |
| T-02 A copied cookie stops working | Pass | the copy listed episodes while the session lived; after Sign out it got "Your session has expired. Please sign in again." |
| T-03 The idle warning, and Stay signed in | Pass | the warning came at +28 min, counted down each second, Stay signed in kept the page and the unsaved note, and the warning came back 28 min later |
| T-04 Running out of time signs you out | Pass | at +30 min the page emptied itself: "You were signed out because you hadn't used Preopsis for a while."; the episode URL then asks you to sign in |
| T-05 An admin signs someone out everywhere | Pass | "Cara Clinician has been signed out of 1 browser."; her window emptied; she signed straight back in |
| T-06 Sign out everywhere: who may do it | Pass | no Staff link for Alex or for Max at Hospital A2; Max at B1 sees Trust B only; "Bea Author wasn't signed in anywhere." |
| T-07 Removing someone's last access signs them out | Pass | Val's page went to the sign-in page, not "Hospital not found."; re-invited and back in |
| T-08 One of two accesses: they keep working | Pass | still signed in at Hospital A2; Hospital A1 says "You don't have access to this hospital" |
| T-09 A role change is not a sign-out | Pass | still signed in, badge changed to SUPER CLINICIAN after a reload |
| T-10 Signing yourself out everywhere | Pass | Ada landed on the sign-in page and signed in again at once |
| T-11 An invited person who has never signed in | Pass | "Invited · expires 30/12/2026" with Resend invite and **no** Sign out everywhere; Active with it after her first sign-in |
| T-12 The audit log records it | Pass | "Signed a staff member out everywhere", Ada Admin, 23/12/2026, 12:51 |
| T-13 The patient's side is untouched (390×844) | Pass | the questionnaire kept saving through a staff sign-out; no sideways scroll |
| T-14 Deep links and reloads after a sign-out | Pass | the sign-in page with no patient details; the same URL opened normally after signing in again |
| R-01 Everyone can still sign in | Pass | Cara → Episodes, Sam → the platform console, Ada and Alex → the hospital picker (whole-trust users, as since S08) |
| R-02 The Staff page still works | Pass | invite, change role, add a second access, remove it — each with its own green line |
| R-03 The patient's invite still works | Pass | covered by T-13: captured invite → date of birth → questionnaire |
| R-04 The audit log still loads | Pass | Who = Cara Clinician showed her rows (500 on the page) |
| R-05 The console still works | Pass | Sam → Trusts → Trust A opened |
| R-06 The testers' tools still work | Pass | `/qa/messages` and `/qa/jobs` both load; neither sends you to the sign-in page |

---

## Found while exploring

Nothing here failed a case; they are observations, worst first.

### 1. The address bar keeps the staff URL when a dead session is found on a fresh page load — Cosmetic

Steps: sign in as Cara in two browsers (or copy the cookie), end the session in the first one
(Sign out, Sign out everywhere, or losing the last access), then **reload** the second one.

- Expected (by analogy with T-01, where the tab navigates to `/login`): the address bar shows `/login`.
- Actual: the page content is the sign-in page with the right line ("Your session has expired. Please
  sign in again."), but the address bar still shows
  `…/o/<trust>/h/<hospital>/episodes/<episode id>`, and stays there (watched for 12 seconds).

It is not a leak — no patient details are shown and the ids are UUIDs — and every case's stated
expectation is met, so I have not failed T-02, T-05, T-07 or T-10 for it. It differs from the
already-open-tab path (T-01), which does land on `/login`. Worth a look only if the address bar is
meant to match.

### 2. The refusal on the Staff page has no full stop — Cosmetic

As Alex Author at `…/staff` the page says "Only the trust's admins can manage staff" (no full stop).
The API's own message, and the plan's expected wording, are "Only the trust's admins can manage
staff." Everything else about T-06 is right.

### 3. Putting an access back the plan's way signs the person out (correct, but a trap for testers)

T-08's step 5 says to remove the Hospital A2 access and then invite her to Hospital A1 again. Between
those two steps she has **no** access anywhere, so `endSessionsIfNoAccess` correctly ends every
session she has — including unrelated windows a tester has left open. It cost me one 28-minute idle
run (I had the T-03/T-04 tabs open as Cara while doing T-08). Behaviour is right; the plan's step
order is what bites. Doing T-08's two steps the other way round (invite first, then remove) would
leave the tester's other windows alone.

### 4. The new route's permissions (checked through the API, with each person's own session cookie)

| Who | Call | Answer |
| --- | --- | --- |
| Ada (admin of Trust A) on Bea (Trust B) | `POST /api/o/<TrustA>/staff/<Bea>/sign-out` | 404 "That person isn't on this trust's staff." |
| Sue Super (super clinician, not an admin) | same route, on Cara | 403 "Only the trust's admins can manage staff." |
| Nobody signed in | same route | 401 "Please sign in." |
| Ada, a made-up user id | same route | 404 "That person isn't on this trust's staff." |

Ada typing Trust B's Staff URL by hand gets "You don't have access to this hospital" and no list.

### 5. Smaller things, all fine

- **Double-clicking** the confirmation's "Sign out everywhere" acts once: one green line, no second
  request, no error.
- **Keyboard**: you can focus a row's "Sign out everywhere", open it with Enter, and close it with
  Escape. The buttons carry real labels ("Sign Cara Clinician out everywhere"), so each row's button
  is distinguishable.
- **Phone size (390×844)**: the Staff page, with the extra button, has no sideways scroll.
- **Two tabs, signing yourself out everywhere**: the other tab emptied itself and reached `/login`
  within 10 seconds, with no patient names left.
- **Odd input**: an invite with a blank email says "Enter the person's email address."; `not-an-email`
  says "Enter a valid email address, like name@hospital.org."; a 300-character name is accepted.
  Reloading with the invite dialog half-filled leaves a clean Staff page.
- **Back button** after T-01's sign-out gives a blank page (the episodes page was replaced in
  history, not left behind), so no patient names come back.

## Console and network errors

The only 4xx seen all round were the two expected `400 POST …/staff/invites` from the invalid-invite
input above (with the matching "Failed to load resource" console lines). No 5xx, no unhandled
JavaScript errors, no slow screens.

## Where the GIFs are

- `~/Downloads/S63-T01-sign-out-empties-the-other-tab.gif` — the main happy path (T-01) in Chrome.
- Screenshots of each case are in the run's scratchpad
  (`/private/tmp/claude-501/-Users-rahul-poised/788691cb-1974-4b6b-9b9f-9ec3f4c6cc38/scratchpad/mt/`).

---

## The two timed cases, in detail (T-03 and T-04)

Run in Playwright Chromium, two windows signed in as Cara Clinician on an episode's page, both left
completely untouched from **13:30:20**. Nothing else was done as Cara while they ran.

**T-03 (the warning, and Stay signed in)**

| When | What |
| --- | --- |
| +28 min (13:58:27) | "Are you still there? — You'll be signed out in 111 seconds because you haven't used Preopsis for a while." with "Nothing you've typed is lost: staying signed in keeps this page as it is." and **Stay signed in** |
| 13:58:31 | the number had gone 111 → 107 in four seconds (it counts each second) |
| 13:58:34 | **Stay signed in** pressed: the box closed, the page was exactly as it was (a marker set on `window` before the wait was still there, so nothing reloaded), the URL unchanged, and the unsaved General notes draft "MT S63 idle draft 1330 do not save" was still in the box |
| +28 min after that (14:26:41) | the warning came back — the clock restarts from the last thing you do |
| +30 min after that (14:28:41) | left alone this time, the tab emptied itself to the sign-in page |

Screenshot: `t03-warning.png` (the box over the episode page, with the draft note visible behind it).

**T-04 (running out of time)**

| When | What |
| --- | --- |
| +28 min (13:58:44) | the same warning in the second window |
| +30 min (14:00:25) | the page emptied itself and went to the sign-in page: "You were signed out because you hadn't used Preopsis for a while. Please sign in again." |
| 14:00:28 | opening the episode's URL again asks you to sign in ("Your session has expired. Please sign in again."), with no patient details |

## Hand checks for Rahul

None. Every case in the plan could be run here.

Out of scope, as the plan says, and **not** tested: Cognito's managed login and this session's five
S12 fixes (AWS only), the 12-hour limit (needs a movable clock), and tidying old session rows (S64).

## What I'd tell the builder

All 20 cases passed, including the two half-hour idle ones. Only two cosmetic observations, both
above: the address bar keeps the staff URL when a reload finds a dead session (the page itself is
right), and the Staff page's refusal line is missing the API's full stop.
