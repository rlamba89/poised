# S64 test report 3 — deleting old records, and the audit log's export (retest)

**Summary: 17 passed, 0 failed, 0 blocked**

| | |
| --- | --- |
| Tester | manual-test agent (auto mode, conductor run), retest round 3 |
| When | 24 December 2026, 15:39–16:14 IST |
| Commit | `ff7927e` (working tree dirty: S64's own uncommitted work, 64 paths) |
| URL | http://localhost:3000 (API :8080), local Postgres, `make dev` running |
| Browser | Chrome via Claude in Chrome, window 1456×829; T-15 in the repo's pinned Chromium at a true 390×844 |

**Report 2's F1 is fixed.** The over-long-reason refusal is now red text **inside the row you
pressed, directly under the buttons**: pressed on a row scrolled to below the fold (scrollY 1000),
the message sits at viewport y 735 in an 829-high window, and there is no page-level alert left
anywhere on the page. The row doesn't change, nothing is kept, and the 1,060 characters stay in
the box so they can be shortened — which I then did, and the row was kept.

**The loading race in T-02 step 8 is fixed too**: three times in a row I reloaded and, without
waiting for the table, ticked **Show every archived episode**, typed the surname and pressed
**Show** (once with Enter instead), and the patient was listed every time — never an empty table
and never the 90-day list.

Nothing regressed. The export cases, the refusals, the tombstone message and all six regression
cases pass. **Nothing failed this round, and there are no hand checks for Rahul.**

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 An admin finds the screen and reads the rule | **Pass** | The Settings help text reads "An episode's data is deleted automatically once this many years have passed since the day it was archived (EPI-06). The trust, as controller, chooses the number; to stop one record going, keep it on the Due for deletion screen." No "from the end of an episode", no promise that anyone confirms. The link opens Due for deletion, which states the same rule ("Trust A keeps an episode's data for 8 years after it was archived… Deletion can't be undone."), with the Patient box, Show, the tick box and a Settings link. Survives F5; Back returns to Settings. |
| T-02 Archived today isn't due, but can be found and kept | **Pass** | New episode as Cara for **Keeper MT S64 R3 1545**, archived by Alex Author at 15:43. Not in the default list. With the box ticked and the surname searched: grey **DUE**, due **24 Dec 2034**, Hospital A1, Files —. An unknown surname gives "No archived episode matches that." **Step 8 (this round's fix): three reload-and-search-at-once attempts, all listed the patient at the first press of Show.** Clearing the box and unticking puts the list back to the 90-day one, without my patient. |
| T-03 Keep this record, with a reason | **Pass** | The why box appears, **Keep this record** greyed while it is empty, then blue **KEPT** + "Complaint open, case 42" + "Kept by Ada Admin" + **Stop keeping**. Still listed with the box unticked **and** the search cleared. Survives F5. **Cancel** on another row's box closes it and changes nothing. |
| T-04 A kept record isn't deleted; Stop keeping lets it go | *Not re-run* | Needs a run 8 years ahead, which deletes for real. Passed in round 1; this round's change is two files of UI rendering (the refusal and the loading flag), nothing in the job, the hold or the routes. |
| T-05 A deleted episode's page says what happened | **Pass** | A tombstoned episode from round 1 (`85cf36ab…`) opens as "This record was deleted on 25 December 2034 under the trust's retention rule (Retention: 8 years after it was archived)." — not "Episode not found." |
| T-06 The patient's record goes with their last episode | *Not re-run* | Destructive, as T-04. |
| T-07 A patient's files go with the episode | *Not re-run* | Destructive, as T-04. |
| T-08 Refusals: who may see and change what | **Pass** | Cara Clinician, Sue Super and Alex Author all get "Only the trust's admins can see what's due for deletion" and no table. Max Multi on Trust A's address gets "You don't have access to this hospital". Signed out → the sign-in page ("Please sign in."). Also tried the other way: **Ada Admin on Trust B's retention address** gets "You don't have access to this hospital", never Trust B's list. |
| T-09 Export the whole log | **Pass** | With no filters the whole log is still refused at the size limit (that is T-14). With From = today the button shows **"Preparing the export…"** (read from the DOM mid-export), then `audit-2026-12-24-155321.csv` downloads (70 MB, **18,105 rows**), the page is unchanged and no new tab opens. Parsed with Python: columns exactly **Time, Who, Email, Action, Hospital, Patients, Patient record IDs, Episode IDs, Route, Result**, 0 malformed rows, strictly newest first, and its top rows are the page's top rows. The page showed only its newest 500. |
| T-10 Export a filtered log | **Pass** | Who = Cara Clinician + From = today → **12,891 rows**, every one Cara's and every one today's (the page showed its 500 cap). Adding Patient = "MT S64 R3 1545" → the page said **13 rows** and the file held exactly those 13, all that patient's. |
| T-11 A refused filter can't be exported | **Pass** | 105 characters → red "The patient search is too long.", no table, **Export CSV** `disabled`. **Clear** then **Show** → the table is back (500 rows) and the button is enabled again. The refusal is itself audited (REFUSED (400)). |
| T-12 The export shows an error when the file store is away | *Not re-run* | Passed in round 1; `internal/storage` is untouched since. Re-running means breaking the store under a live `make dev`, which I did not repeat for a UI-only round. |
| T-13 The export's link stops working after five minutes | *Not re-run* | Passed in round 2 (served at 4 min, 403 "The link has expired." at 6 min); nothing in the signing or the expiry changed this round. |
| T-14 A very big export asks for narrower filters | **Pass** | No filters → red "This export is too large to make in one go. Narrow the dates, the person or the patient and try again." No blank page, no "Something went wrong", the page stays where it was. From = today then exports fine. |
| T-15 The patient sees nothing of any of this (390×844) | **Pass** | Invite link → date of birth → the questionnaire page and `/home` at a true **390×844** (is_mobile): nothing about retention, deletion, archiving or exports anywhere (searched the text for retention/deletion/deleted/export/archive — none), and `document.documentElement.scrollWidth` is 390, so no sideways scroll. |
| T-16 A long keep reason / the why box / the refusal in the row | **Pass** | **Report 2's F1 is fixed** — see the detail below. Steps 1–5 still good: 398 characters give a box of `clientHeight` 143 px with `scrollHeight` 336 and `overflow-y: auto` (it stops at about six lines and scrolls), the button stays on screen, and the kept row shows the whole reason wrapped with **Archived** "25 Dec 2034" and **Due** "KEPT / 25 Dec 2042" as full dates and a full badge word. |
| R-01 Archive and un-archive (S22) | **Pass** | Archived from HQ not complete (reason optional): **ARCHIVED** badge, "This episode is archived… a super clinician can un-archive it", tasks locked. Un-archive refuses an empty reason ("Say why the episode is being un-archived.") and, with one, returns it to **HQ not complete**; the status history shows both lines with Alex Author's name. |
| R-02 The audit log's page (S11) | **Pass** | Newest first; Who / From / To / Patient filters all work; DONE and REFUSED (404 / 400 / 422) badges. "500 patients" on hover lists ten names then "and 490 more". |
| R-03 Files on an episode (S50/S51) | **Pass** | Added a PNG **shared with the patient**, downloaded it (byte-identical to the file uploaded, `cmp` clean), then **Removed** it with a reason: it stays, struck through, **REMOVED** badge, no Download link, "Removed by Cara Clinician on 24/12/2026, 16:04: MT S64 R3 regression: wrong file". |
| R-04 Staff sign-out (S63) | **Pass** | Sign out lands on the sign-in page, and the second tab left open on an episode goes to the sign-in page the moment it is used; `GET /api/me` from that tab is **401**. Done twice (see the one oddity under "Found while exploring"). |
| R-05 The scheduled jobs page (S16) | **Pass** | Says the local server runs the jobs every 60 seconds and when they last ran. "Now + 2 days" → "Ran 1133 jobs as of 26/12/2026, 16:02: 18 reminders sent, 0 marked "not responding", 0 episodes archived, 3 stored files with no record removed, 481 old staff sessions tidied." No deletions, correctly — nothing is due two days out. |
| R-06 Settings (S10) | **Pass** | 9 saved and stuck: Due for deletion then said "9 years" and the kept row's due date moved to 24 Dec 2035. Put back to "Use Preopsis's default" — 8 years and 24 Dec 2034 again. |

---

## Report 2's F1, re-checked in detail (T-16 steps 6–8)

**Where:** Due for deletion (`/o/<trust>/h/<hospital>/retention`) as **Ada Admin**, with **Show
every archived episode** ticked (200 rows).

**What I did:** scrolled well down the table (scrollY 1000), pressed **Keep this record** on
"Sam J3b 1512 181446 a599" — a row below the fold — typed **1,060 characters** by keyboard and
pressed **Keep this record** with a real mouse click.

**What happened:** red **"Keep the reason under 1000 characters."** appeared **inside that row,
immediately under the Keep this record / Cancel buttons**, at `getBoundingClientRect().top` =
**735** in an 829-high window, i.e. plainly on screen without scrolling anywhere. The page has
exactly one `role="alert"` element and it is that one — the old page-top Alert is gone. The row
itself didn't change, nothing was kept, and the 1,060 characters were still in the box.

Then: **Cancel** closed it cleanly; pressing **Keep this record** again opened an empty box with
no leftover refusal; a short reason was accepted and the row showed **KEPT** with "Kept by Ada
Admin". Both rows I kept during the case were put back with **Stop keeping**.

---

## Found while exploring

- **Exactly 1,000 characters is accepted, so the refusal's wording is a shade off.** A reason of
  exactly 1000 characters (counted in the DOM) was kept without complaint; 1,060 was refused with
  "Keep the reason **under** 1000 characters." The limit is really "1000 or fewer". The test plan
  asks for this exact wording, so I'm not calling it a failure — but someone may want
  "Keep the reason to 1000 characters or fewer."
- **Running the jobs as of a later date sweeps that day's audit exports early.** My three exports
  were gone from `apps/api/local-files/exports/` after the R-05 run "as of 26/12/2026": the run
  reported "**3 stored files with no record removed**", which is exactly them (an export object
  has no `files` row, and by the as-of clock it is over a day old). Harmless — the files had
  already been downloaded, and in a real deployment the jobs only ever run on the real clock — but
  worth confirming that housekeeping deliberately reads the as-of clock here, where S64 made it
  read the **real** clock for staff sessions.
- **Opening the "why" box doesn't move focus into it.** After pressing **Keep this record**,
  `document.activeElement` is `BODY` (the button it replaced is gone); one **Tab** reaches the
  textarea, so a keyboard user can still do it, but the typing doesn't start where they are
  looking. Minor.
- **One sign-out oddity I could not reproduce.** On my first R-04 attempt the first tab ended up
  on `/login` while the second tab's `GET /api/me` still answered **200** — i.e. the session
  looked alive after a sign-out. Two careful repeats (screenshotting the first tab right after the
  click) both ended the session properly: `/api/me` → **401** and the second tab fell to the
  sign-in page. The browser window had been resized by my own tooling between the calls of that
  first attempt, so the click may simply have landed somewhere else; I'm recording it only in case
  the builder sees the same thing.
- **Tenancy holds in both directions.** Ada Admin (Trust A) on Trust B's retention address gets
  "You don't have access to this hospital", never a list.
- **The page still makes its `GET …/retention` call twice per load** (React dev-mode double
  render), so "Opened what's due for deletion" is written twice in the audit log under `make dev`.
  Known from reports 1 and 2; not reported as a defect.
- Nothing else odd: the Patient box trims spaces, the Keep flow swallows a stale second press,
  the Back button from the retention page returns to Settings, and a reload mid-keep loses only
  the half-typed reason.

## Console and network errors

None unexpected. `read_console_messages` with `error|Error|warn|Warn|failed|Failed` found nothing
on the retention, audit, settings and episode pages. The retention page's own calls are all 200
(`/api/config`, `/api/me`, `GET …/retention`, `GET …/retention?all=true`). The only non-2xx
responses anywhere were the ones the cases caused: 404 for the deleted episode (T-05), 422 for the
over-size export and the over-long reason, 400 for the over-long patient search, 401 for the
signed-out `/api/me`.

## Hand checks for Rahul

**None.**

## The state of the local database

- **No deletions were run this round.** No episode was deleted; the only tombstones are round 1's.
- **The holds are back as I found them**: one row, "Sam Retention 2412 121723 890a", kept by Ada
  Admin (the e2e leftover). Checked in the database as well as on the page.
- The trust's "Keep episode data for (years)" is on **Use Preopsis's default** (8) again.
- **Left behind on purpose** (test data, clearly named): episode **Keeper MT S64 R3 1545**
  (`344d221c-a60d-4842-bd6a-e3f3684f5370`, patient `d11d57bb…`) at Hospital A1, back at **HQ not
  complete**, carrying three status-history lines (created, archived, un-archived) and one
  **removed** file from R-03.
- `make dev` was left running and untouched; the file store was not interfered with.
- In `~/Downloads`: `audit-2026-12-24-155321.csv` (70 MB), `audit-2026-12-24-155501.csv` (29 MB),
  `audit-2026-12-24-155642.csv` (3 KB), `mt-s64-r3.png` and the two GIFs below — all safe to
  delete. Disk is fine (78 GB free).

## GIFs

- `~/Downloads/S64-r3-happy-path-keep-record.gif` — the happy path: Due for deletion → tick
  **Show every archived episode** → search the patient → **Keep this record** with a reason → the
  **KEPT** badge → the box unticked and the search cleared, with the kept row still listed.
- `~/Downloads/S64-T16-refusal-inside-the-row.gif` — report 2's F1, now fixed: pressing **Keep
  this record** on a row below the fold with 1,060 characters and the red refusal appearing inside
  that row.
