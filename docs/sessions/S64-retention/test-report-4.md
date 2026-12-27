# S64 test report 4 — deleting old records, and the audit log's export (retest)

**Summary: 19 passed, 0 failed, 0 blocked** (5 cases not re-run; they are listed in the table with
the reason, and none of them is blocked.)

| | |
| --- | --- |
| Tester | manual-test agent (auto mode, conductor run), retest round 4 |
| When | 27 December 2026, 15:50–16:25 GMT |
| Commit | `ff7927e` (working tree dirty: S64's own uncommitted work) |
| URL | http://localhost:3000 (API :8080, evaluate :8090), local Postgres, `make dev` running |
| Browser | Chrome via Claude in Chrome, window 1512×805; **T-15 in the repo's pinned Chromium at a true 390×844** (the extension's resize wouldn't go below 500 px wide) |

**Verification 1's two findings are fixed.**

- **F-1 (must fix) is fixed.** Every row of **Due for deletion** now links to the episode **at its
  own hospital**. Checked both ways with a record made for this round at **Hospital A2**
  (`A2Keeper MTS64R4A2 1600`, episode `37a945d1…`): from Hospital **A1**'s retention page the row's
  href carries **A2**'s id (`…/h/…002a/episodes/37a945d1…`), the click opens the episode with the
  patient's name as the heading and an **ARCHIVED** badge — never "Episode not found" — and the top
  bar follows to Hospital A2. The reverse case verification called "worse" is fixed too: from
  Hospital **A2**'s retention page the default 90-day list's Hospital **A1** row
  (`Sam Retention 2412 121723 890a`, `87d15cc1…`) links to **A1**'s base and opens. The default list
  and the "Show every archived episode" list both carry each row's own hospital.
- **F-2 (minor) is fixed.** With the box ticked the note reads **"Showing the 200 most recently
  archived of 10206. Untick the box for the ones closest to deletion."** — the trust's whole count,
  not "200" — and exactly 200 rows are listed. Unticked, with nothing due inside 90 days, the note
  is **gone** (and no note at all when the search matches nothing). On **Trust B** the same note
  reads "of 998", so the count really is the trust's own.
- **The over-long-reason refusal now reads "Keep the reason to 1000 characters or fewer."**, which
  was report 3's "found while exploring" wording nit; it is still red text inside the row you
  pressed.

Nothing regressed: the export cases, the refusals, the tombstone message and all six regression
cases pass. **Nothing failed this round, and there are no hand checks for Rahul.**

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 An admin finds the screen and reads the rule | **Pass** | Settings help text reads "An episode's data is deleted automatically once this many years have passed since the day it was archived (EPI-06). The trust, as controller, chooses the number; to stop one record going, keep it on the Due for deletion screen." — no "from the end of an episode", nobody confirms anything. The link opens Due for deletion, which states the same rule ("Trust A keeps an episode's data for 8 years after it was archived. This lists what is due in the next 90 days, and every record being kept past that. Deletion can't be undone. Settings changes the number of years."), with the Patient box, Show, the tick box and a Settings link. Survives F5; Back returns to Settings. |
| T-02 Archived today isn't due, but can be found and kept | **Pass** | New episode by **Val Clinician at Hospital A2** for **A2Keeper MTS64R4A2 1600**, archived by Alex Author at 15:53. Not in the default list. Box ticked + surname searched: grey **DUE**, due **27 Dec 2034**, Hospital A2, Files —. An unknown surname gives "No archived episode matches that." **Step 8 (the loading race): twice I reloaded and, without waiting for the table, ticked the box, typed the surname and pressed Show (once with Enter) — the patient was listed first time, never an empty table and never the 90-day list.** |
| T-03 Keep this record, with a reason | **Pass** | The why box appears with **Keep this record** greyed while empty; a reason gives the blue **KEPT** badge, the reason, "Kept by Ada Admin" and **Stop keeping**. Still listed with the box unticked **and** the search cleared (all three kept rows show). Survives F5. |
| T-04 A kept record isn't deleted; Stop keeping lets it go | *Not re-run* | Needs a run 8 years ahead, which really deletes. Passed in round 1; this round's change is two lines of UI (the row's link base and the note's wording) plus a Go count field — nothing in the job, the hold or the deletion. |
| T-05 A deleted episode's page says what happened | **Pass** | A tombstoned episode from round 1 (`85cf36ab…`, confirmed in `episode_tombstones`) opens as "This record was deleted on 25 December 2034 under the trust's retention rule (Retention: 8 years after it was archived)." — not "Episode not found." |
| T-06 The patient's record goes with their last episode | *Not re-run* | Destructive, as T-04. |
| T-07 A patient's files go with the episode | *Not re-run* | Destructive, as T-04. |
| T-08 Refusals: who may see and change what | **Pass** | **Cara Clinician**, **Sue Super** and **Alex Author** each get "Only the trust's admins can see what's due for deletion" and no table. **Max Multi** on Trust A's retention address gets "You don't have access to this hospital". **Signed out** → the sign-in page with "Please sign in." Also seen in passing: **Bea Author** (Trust B) on a Trust A episode URL gets the same hospital refusal. |
| T-09 Export the whole log | **Pass** | With no filters the whole log is refused at the size limit (that is T-14). With **From = today**, `audit-2026-12-27-160324.csv` downloaded (198,832 bytes, **109 rows**), the page unchanged and no new tab. Parsed with Python: columns exactly **Time, Who, Email, Action, Hospital, Patients, Patient record IDs, Episode IDs, Route, Result**, 0 malformed rows, strictly newest first, and its top rows are the page's top rows. |
| T-10 Export a filtered log | **Pass** | Who = **Val Clinician** + From = today → the page listed **15** rows and the file held exactly 15, every one Val's and every one today's. Adding Patient = "MTS64R4A2" → the page listed **13** and the file held exactly those 13, all that one patient's. |
| T-11 A refused filter can't be exported | **Pass** | 105 characters → red "The patient search is too long.", **no table at all**, **Export CSV** `disabled`. **Clear** then the table is back (500 rows) and the button is enabled again. |
| T-12 The export shows an error when the file store is away | *Not re-run* | Passed in round 1; `internal/storage` is untouched since. Re-running means breaking the store under the conductor's live `make dev`, which I did not do for a UI-only round. |
| T-13 The export's link stops working after five minutes | *Not re-run* | Passed in round 2 (served at 4 minutes, 403 "The link has expired." at 6); nothing in the signing or the expiry changed. |
| T-14 A very big export asks for narrower filters | **Pass** | No filters → red **Export — "This export is too large to make in one go. Narrow the dates, the person or the patient and try again."** No blank page, no "Something went wrong", the page stays where it was, and the attempt is audited as **Exported the audit log — REFUSED (422)**. From = today then exports fine. |
| T-15 The patient sees nothing of any of this (390×844) | **Pass** | A fresh episode (**Pat MTS64R4Phone 1615**) with an email; its invite from `/qa/messages` followed in the pinned Chromium at a true **390×844** (`is_mobile`), date of birth confirmed, then the questionnaire page and `/home`. Nothing matching *retention / deletion / deleted / export / archiv* anywhere, and `document.documentElement.scrollWidth` is **390**, so no sideways scroll. (The only nearby wording is the patient's own "Close your account — Stop signing in to Preopsis. Your hospitals keep their records of you.", which is right.) |
| T-16 A long keep reason, the why box, and the refusal in the row | **Pass** | **398** characters: the box stops at `clientHeight` **143 px** with `scrollHeight` 315 and `overflow-y: auto`, the button stays on screen, and the kept row shows the whole reason wrapped with **Archived** "25 Dec 2034" and **Due** "KEPT / 25 Dec 2042" as full dates and a full badge word. **1,011** characters on a row **below the fold** (scrollY 1000): red **"Keep the reason to 1000 characters or fewer."** appears **inside that row, under the buttons**, at viewport y **723** in an 805-high window; the page has exactly **one** `role="alert"` and it is that one. The row didn't change, nothing was kept, and the 1,011 characters stayed in the box. **Cancel** closed it with no leftover refusal; a short reason was then accepted. Both rows I kept during the case were put back with **Stop keeping**. |
| **T-17 A record at another hospital of the trust opens from the list** | **Pass** | **This is verification F-1, now fixed** — see the detail below. Both directions (A1 → an A2 row, and A2 → an A1 row), from the "Show every archived episode" list **and** the default 90-day list. Back returns to Due for deletion on the hospital you started from (the search isn't kept, which the plan expects). |
| **T-18 The note above a cut-off list tells you how to find the rest** | **Pass** | **This is verification F-2, now fixed.** Ticked + empty Patient box: "Showing the 200 most recently archived of **10206**. Untick the box for the ones closest to deletion." and exactly **200** rows. Unticked: the note is **gone** (2 kept rows, nothing due inside 90 days on this database). An unmatched surname: "No archived episode matches that." and no note. The alternative wording for a cut-off *default* list could not be reached on this database — see "Found while exploring". |
| R-01 Archive and un-archive (S22) | **Pass** | New episode **Reg MTS64R4Reg 1610**, archived (reason optional): **ARCHIVED** badge, "Archived from HQ not complete … a super clinician can un-archive it", tasks locked. Un-archive refuses an empty reason ("Say why the episode is being un-archived.") and, with one, returns it to **HQ not complete**; the status history carries all three lines with Alex Author's name and the reason. |
| R-02 The audit log's page (S11) | **Pass** | Newest first; Who / From / To / Patient filters all work; **DONE** and **REFUSED (422)** badges. "3 patients" on hover lists the three names. The round's own retention actions are all there ("Opened what's due for deletion", "Kept a record past the retention period", "Stopped keeping a record past the retention period", "Exported the audit log"). |
| R-03 Files on an episode (S50/S51) | **Pass** | A PNG added **shared with the patient** (2.9 kB, "Added by Alex Author"), downloaded (**byte-identical** to the file uploaded, `cmp` clean), then **Removed** with a reason: it stays, struck through, **REMOVED** badge, no Download link, "Removed by Alex Author on 27/12/2026, 16:09: MT S64 round 4 regression: wrong file". (Done as Alex Author, a super clinician at Hospital A1, rather than Cara; the case doesn't turn on the role.) |
| R-04 Staff sign-out (S63) | **Pass** | Sign out in the first tab lands on the sign-in page, and the second tab, left open on Settings, is on the sign-in page the moment it is used; `GET /api/me` from it is **401**. |
| R-05 The scheduled jobs page (S16) | **Pass** | Says the local server runs the jobs every 60 seconds and when they last ran. "Now + 2 days" → "Ran 1135 jobs as of 29/12/2026, 16:11: 0 reminders sent, 0 marked "not responding", 0 episodes archived, 3 stored files with no record removed, 255 old staff sessions tidied." **No deletions**, correctly — nothing is due two days out. |
| R-06 Settings (S10) | **Pass** | 9 saved and stuck: Due for deletion then said "9 years" and the three kept rows' due dates moved to 2035. Put back to **Use Preopsis's default** — 8 years and 2034 again. |

---

## Verification 1's F-1, re-checked in detail (T-17)

**Set-up.** **Val Clinician** (Hospital A2 only) made a new episode for **A2Keeper MTS64R4A2 1600**;
**Alex Author** switched to Hospital A2 and archived it (`37a945d1-cc2c-450c-97c3-0ca7667fbd8d`).

**From Hospital A1** (`/o/…fa/h/…000a/retention`) as **Ada Admin**, box ticked, surname searched:

- one row, **Hospital** column reads **Hospital A2**, grey **DUE**, due **27 Dec 2034**;
- the patient's name links to
  `/o/…fa/h/00000000-0000-4000-8000-00000000002a/episodes/37a945d1…` — **Hospital A2's id**, not the
  A1 one in the address bar;
- the click opens the episode: heading "A2Keeper MTS64R4A2 1600", **ARCHIVED** badge, "Archived from
  HQ not complete on 27/12/2026, 15:53 by Alex Author", and the top bar now reads **Hospital A2**.
  No "Episode not found."
- **Back** returns to Due for deletion on **Hospital A1's** address with the list there again.

**The default 90-day list too.** Without the tick box, the two rows then listed were at Hospital A1
and Hospital A2 and each href carried its own hospital's id.

**From Hospital A2**, the same row opens the same episode, and the **Hospital A1** row
(`Sam Retention 2412 121723 890a`) opens at **A1**'s base — the case verification described as the
worse one.

---

## Found while exploring

- **The cut-off note prints the count with no thousands separator**: "Showing the 200 most recently
  archived of **10206**." A trust with tens of thousands of archived episodes will read a long run
  of digits. Cosmetic, and the plan only asks for "a number bigger than 200", so not a failure.
- **The default list's own cut-off wording could not be reached on this database**, so T-18 step 5's
  alternative ("Showing the 200 closest to deletion of N. Use the Patient box to find a particular
  record.") was not seen on screen. Round 1's run as of 2034 archived everything with `archived_at`
  in **2034**, so with 8 years nothing at all falls due inside the next 90 days, and the years
  setting can't be pushed low enough to change that. The wording is in
  `apps/web/src/features/retention/retention.ts`'s `moreWords`, and the ticked note it shares code
  with is right; worth a note for whoever verifies, not a failure.
- **Tenancy holds in both directions, and the note's count is per trust.** As **Max Multi**
  (admin of the whole of Trust B) on Trust B's own Due for deletion: "Trust B keeps an episode's
  data for 8 years…", "Showing the 200 most recently archived of **998**", and every row is at
  **Hospital B1** with a Trust B href. Trust A's figures never appear.
- **The Patient box is well behaved.** `   MTS64R4A2   ` (leading and trailing spaces) finds the
  row; `%` is not a wildcard; `🙂` and `' OR 1=1 --` both give "No archived episode matches that."
  with no error. **Enter** in the box submits, so the screen is usable from the keyboard.
- **Running the jobs as of a later date still sweeps that day's audit exports early** (report 3 saw
  this too). The R-05 run "as of 29/12/2026" reported "3 stored files with no record removed", which
  were exactly my three exports, and `apps/api/local-files/exports/` is now empty. Harmless — they
  had been downloaded, and in a real deployment the jobs only run on the real clock — but it is
  housekeeping reading the as-of clock where S64 deliberately made it read the **real** clock for
  staff sessions.
- **The retention page still makes `GET …/retention` twice per load** (React dev-mode double
  render), so "Opened what's due for deletion" is written twice in the audit log under `make dev`.
  Known from rounds 1–3; not reported as a defect.
- **An earlier round-4 attempt had already started before this one.** The database already held a
  kept record named "Ann A2Keeper R4 1518" with the reason "Complaint open, case 42 (MT S64 R4)",
  and `~/Downloads` holds `S64-r4-T17-other-hospital-row-opens.gif` dated 26 Dec. Nothing about it
  affected this round's results; recording it so the leftovers aren't a surprise.

## Console and network errors

None unexpected. `read_console_messages` with `error|Error|warn|Warn|failed|Failed` found nothing on
the retention, audit, settings and episode pages. The retention page's own calls are all 200
(`/api/config`, `/api/me` ×2, `GET …/retention` ×2). The only non-2xx responses anywhere were the
ones the cases caused: 422 for the over-size export and the over-long reason, 400 for the over-long
patient search, 401 for the signed-out `/api/me`, 404 for the tombstoned episode.

## Hand checks for Rahul

**None.** (The three carried over from the build notes and verification 1 — a big export downloaded
in his own browser, a link watched expiring in a real browser, and T-15 at exactly 390×844 — are
unchanged; T-15 was cleared again this round in the pinned Chromium at a true 390×844.)

## The state of the local database

- **No deletions were run this round.** No episode was deleted; the only tombstones are round 1's.
- **Three records are being kept** (checked in the database as well as on the page):
  `87d15cc1…` at Hospital A1 (the e2e leftover), `73db0391…` at Hospital A2 (the earlier round-4
  attempt's), and `37a945d1…` at Hospital A2 (**mine, left on purpose** as T-03's evidence).
- The trust's "Keep episode data for (years)" is back on **Use Preopsis's default** (8), and the two
  rows I kept during T-16 were put back with **Stop keeping**.
- **Left behind on purpose** (test data, clearly named): **A2Keeper MTS64R4A2 1600** (archived, kept,
  Hospital A2), **Reg MTS64R4Reg 1610** (Hospital A1, back at HQ not complete, with one **removed**
  file from R-03), and **Pat MTS64R4Phone 1615** (Hospital A1, invite sent, used for T-15).
- `make dev` was left running and untouched; the file store was not interfered with.
- In `~/Downloads`: `audit-2026-12-27-160324.csv` (194 kB), `audit-2026-12-27-160413.csv`,
  `audit-2026-12-27-160433.csv`, `mt-s64-r4 (1).png` and the two GIFs below — all safe to delete.
  Disk is fine (81 GB free); `apps/api/local-files` is 4.3 MB and its `exports/` folder is empty.

## GIFs

- `~/Downloads/S64-r4-T17-other-hospital-row-opens.gif` — the main happy path and verification F-1's
  fix: Settings → Due for deletion → tick **Show every archived episode** → search the patient →
  the **Hospital A2** row → the episode opening at A2 → Back → the A1 row at A2's page opening at A1.
- `~/Downloads/S64-r4-T16-long-reason-refusal.gif` — T-16 steps 6–8: **Keep this record** on a row
  below the fold, 1,011 characters, and the red "Keep the reason to 1000 characters or fewer."
  appearing inside that row.
