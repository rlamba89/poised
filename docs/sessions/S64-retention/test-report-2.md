# S64 test report 2 — deleting old records, and the audit log's export (retest)

**Summary: 17 passed, 1 failed, 0 blocked**

| | |
| --- | --- |
| Tester | manual-test agent (auto mode, conductor run), retest round 2 |
| When | 24 December 2026, 14:40–15:08 IST |
| Commit | `ff7927e` (working tree dirty: S64's own uncommitted work, 63 paths) |
| URL | http://localhost:3000 (API :8080), local Postgres, `make dev` running |
| Browser | Chrome via Claude in Chrome, window 1512×805; phone cases in headless Chromium at a true 390×844 |

**Report 1's F1 is fixed** and so is the first of its two cosmetic findings. The second one is
only half fixed: the "why" box no longer runs away (that part works), but the refusal it produces
is still drawn as a page-level alert at the top of the Due for deletion page, so when you keep a
record you had to scroll to, the press still looks as if nothing happened. That is the one
failure, **Cosmetic**.

Nothing else regressed. The export cases, the refusals, the tombstone message and all six
regression cases pass, and T-15 was this time done at a real 390×844, clearing report 1's only
hand check.

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 An admin finds the screen and reads the rule | **Pass** | **F1 fixed.** The help text now reads "An episode's data is deleted automatically once this many years have passed since the day it was archived (EPI-06). The trust, as controller, chooses the number; to stop one record going, keep it on the Due for deletion screen." No "from the end of an episode", no confirmation promise. The link opens Due for deletion, which states the same rule ("Trust A keeps an episode's data for 8 years after it was archived… Deletion can't be undone."), with the Patient box, Show and the tick box. Survives F5; Back returns to Settings. |
| T-02 Archived today isn't due, but can be found and kept | **Pass** | Archived an episode today (Sam J16b 2412 143318 7040): **not** in the default list, which held only the e2e leftover hold. With the box ticked and the surname searched: grey **DUE**, due **24 Dec 2034**, Hospital A1, Files 1. An unknown surname gives "No archived episode matches that." Episode un-archived afterwards. |
| T-03 Keep this record, with a reason | **Pass** | Why-box appears, **Keep this record** greyed while empty (and while the reason is only spaces), then blue **KEPT** + the reason + "Kept by Ada Admin" + **Stop keeping**. Still listed with the box unticked **and** the search cleared. Survives F5. Cancel closes without changing anything. |
| T-04 A kept record isn't deleted; Stop keeping lets it go | *Not re-run* | Needs a run 8 years ahead, which deletes for real. Passed in round 1; the builder changed only a help string and two props on the Due for deletion table, nothing in the job or the hold. |
| T-05 A deleted episode's page says what happened | **Pass** | Opened an episode deleted by round 1's run (`de6a5cea…`): "This record was deleted on 25 December 2034 under the trust's retention rule (Retention: 8 years after it was archived)." (The API answers 404; the page shows the tombstone message, not "Episode not found.") |
| T-06 The patient's record goes with their last episode | *Not re-run* | Destructive, as T-04. |
| T-07 A patient's files go with the episode | *Not re-run* | Destructive, as T-04. |
| T-08 Refusals: who may see and change what | **Pass** | Cara Clinician, Sue Super and Alex Author all get "Only the trust's admins can see what's due for deletion" and no table. Max Multi on Trust A's address gets "You don't have access to this hospital", never Trust A's list. Signed out → the sign-in page. |
| T-09 Export the whole log | **Pass** | With no filters the whole log is still refused at the size limit (that is T-14). With From = today the button shows "Preparing the export…", then `audit-2026-12-24-144915.csv` downloads (57 MB, **14,212 rows**), page unchanged, no new tab. Columns exactly **Time, Who, Email, Action, Hospital, Patients, Patient record IDs, Episode IDs, Route, Result**, newest first, and its top rows are the page's top rows. |
| T-10 Export a filtered log | **Pass** | Who = Cara Clinician + From = today → **10,295 rows**, every one Cara's and today's (the page showed its 500 cap). Adding Patient = "J16b 2412 143319" → **3 rows**, all that patient's, the same 3 the page listed. |
| T-11 A refused filter can't be exported | **Pass** | 105 characters → red "The patient search is too long.", no table, Export CSV `disabled`. **Clear** → table back (500 rows) and the button enabled again. |
| T-12 The export shows an error when the file store is away | *Not re-run* | Passed in round 1; `internal/storage` is untouched this round. Re-running means making the store fail under a live `make dev`, which I did not repeat for a cosmetic-only round. |
| T-13 The export's link stops working after five minutes | **Pass** | A signed link made at 09:21:54 UTC (`expiresInSeconds` 300) still served the CSV at 09:26:13, and at **09:27:46 returned 403 `{"error":"The link has expired."}`**. |
| T-14 A very big export asks for narrower filters | **Pass** | No filters → red "This export is too large to make in one go. Narrow the dates, the person or the patient and try again." No blank page, no "Something went wrong"; the page stays. From = today then exports fine. |
| T-15 The patient sees nothing of any of this (390×844) | **Pass** | Done at a real **390×844** this time (see "How T-15 was done"). Invite link → date of birth → the questionnaire home and `/home`: nothing about retention, deletion, archiving or exports anywhere, and `document.scrollWidth` is 390, so no sideways scroll. |
| T-16 A long keep reason / the why box doesn't run away | **Fail (Cosmetic)** | Steps 1–5 pass: the box stops at six lines and scrolls, and a long reason no longer squashes Archived and Due. Step 7 fails for any row you scrolled to — see **F1** below. |
| R-01 Archive and un-archive (S22) | **Pass** | Archived with a reason: ARCHIVED badge, "This episode is archived… a super clinician can un-archive it", tasks locked, status history line. Un-archive needs a reason (an empty one is refused with "Say why the episode is being un-archived.") and returns it to HQ not complete. |
| R-02 The audit log's page (S11) | **Pass** | Newest first, Who / From / To / Patient filters, DONE and REFUSED (422) badges. "402 patients" on hover shows ten names then "and 392 more". |
| R-03 Files on an episode (S50/S51) | **Pass** | Added a PNG shared with the patient, downloaded it (byte-identical to the file uploaded), then **Removed** it with a reason: struck through, **REMOVED** badge, no Download link, "Removed by Cara Clinician on 24/12/2026, 15:02: …". |
| R-04 Staff sign-out (S63) | **Pass** | Sign out lands on the sign-in page, and a second tab left open on the episode list was on the sign-in page when next used. |
| R-05 The scheduled jobs page (S16) | **Pass** | Says the local server runs the jobs every 60 seconds and when they last ran. "Now + 2 days" → "Ran 1122 jobs as of 26/12/2026, 14:59: 16 reminders sent, 0 marked "not responding", 0 episodes archived, 4 stored files with no record removed, 548 old staff sessions tidied." No deletions, correctly — nothing is due two days out. |
| R-06 Settings (S10) | **Pass** | 9 saved and stuck (Due for deletion then said "9 years"); put back to "Use Preopsis's default" and it says 8 again. |

---

## Failures

### F1 — Cosmetic — the over-long-reason refusal is still off-screen whenever you scrolled to the row

**Where:** Due for deletion (`/o/<trust>/h/<hospital>/retention`), as **Ada Admin**.
`apps/web/src/features/retention/RetentionPage.tsx`.

**Steps:**
1. Sign in as Ada Admin at Hospital A1 → Settings → See what's due for deletion.
2. Tick **Show every archived episode** (199 rows here).
3. Scroll down the table and press **Keep this record** on a row below the fold.
4. Paste more than 1,000 characters (I used 1,356) and press **Keep this record**.

**Expected** (test plan T-16 step 7): a red refusal, "Keep the reason under 1000 characters.",
**visible without scrolling**.

**Actual:** the refusal is rendered as a page-level Mantine Alert at the **top of the page**
(page y ≈ 253). With the viewport scrolled to the row (scrollY 517 in my run) its
`getBoundingClientRect().top` is **−263**, i.e. 263 px above the top of the window. The row does
not change and nothing else moves, so the press looks as if it did nothing until you scroll back
up. Confirmed with a real mouse click, not only a scripted one.

**What *is* fixed:** the textarea is now capped — 407 characters gives `clientHeight` 143 px with
`scrollHeight` 336 and `overflow-y: auto`, and 1,356 characters still gives 143 px. So report 1's
"thousands of pixels tall" is gone; the remaining gap is only the ~250 px between the alert and
the top of the table. Pressing on the **first** row of the table (button at y 330, scrollY 0) does
show the refusal, so the case passes there and fails anywhere further down.

**Why it matters:** only cosmetic — the limit itself works (422, nothing saved, audited as
REFUSED), and the data is never wrong. But an admin keeping a record they searched or scrolled to
gets no feedback at all.

**No GIF:** the defect is the *absence* of anything on screen; the measurements above are the
whole of it. The happy path is recorded instead (see **GIF**).

---

## Found while exploring

- **A double-click on "Keep this record" is handled correctly, quietly.** Two POSTs go out; the
  second returns **409** and is swallowed. One hold is made, the row renders right, no error is
  shown. Correct outcome; noted only because the 409 is invisible.
- **Odd input in the keep reason is handled as plain text.** Emoji (🧪), `<b>bold</b>`, straight
  quotes, `&`, an umlaut and an embedded newline all survive and are *displayed*, not rendered;
  leading and trailing spaces are trimmed; a reason of only spaces leaves the button disabled.
- **Tenancy holds on the other side too.** Max Multi, a whole-trust admin of **Trust B**, opens
  Trust B's own Due for deletion normally: it says "Trust B keeps an episode's data for 8 years…"
  and, with the box ticked, lists 200 rows all at Hospital B1 — never a Trust A row.
- **The Files column counts a removed file.** An episode whose only file is **Removed** shows
  Files "1". That looks right (the stored object still exists and still has to be deleted), but
  it is worth a glance from whoever owns S50's wording.
- **The page still makes its `GET …/retention` call twice per load** (React dev-mode double
  render, as report 1 noted), so "Opened what's due for deletion" is written twice in the audit
  log under `make dev`. Not reported as a defect.
- Nothing else odd: the Patient box trims spaces, a 105-character search is refused with "The
  patient search is too long.", Back from the retention page returns to Settings, and a reload in
  the middle of a keep loses only the half-typed reason.

## Console and network errors

None unexpected. `read_console_messages` with `error|Error|warn|Warn|failed|Failed` found nothing
across the retention, audit, settings and episode pages. Of 120 API calls the only non-2xx ones
were the ones the cases caused: 404 for the deleted episode (T-05), 409 for the second half of the
deliberate double-click, 422 for the over-size export and the over-long reason, 403 for the
expired export link. The `net::ERR_ABORTED, canceled` on `/api/dev/storage/download` is the hidden
-frame download pattern handing the file to Chrome; the file arrived byte-identical.

## Hand checks for Rahul

**None.** Report 1's only hand check (T-15 at exactly 390 × 844) is now done — see below.

## How T-15 was done

Chrome again refused to go below 500 px (`resize_window` reported "Chrome made the window …
500×844" and the page still reported `innerWidth` 1512), so the patient's pages were driven in the
repo's own pinned Chromium through `e2e/.venv` at a true `viewport 390×844, is_mobile=True`:
invite link → Continue → date of birth → `/home/episodes/<id>` and `/home`. No server was started
and nothing was written; the scripts are in the session scratchpad and the screenshots with them.

## The state of the local database

Everything I changed deliberately has been put back:

- **No deletions were run this round.** No episode was deleted; the only tombstones are round 1's.
- The two holds I made (on Sam J12 VTE man 2312 211238 bc59 and Sam J12 VTE 2212 222354 ff4c) were
  released; the Due for deletion list is back to the single e2e leftover hold it started with
  ("Sam Retention 2412 121723 890a", kept by Ada Admin), left exactly as found.
- The trust's "Keep episode data for (years)" is on "Use Preopsis's default" (8) again.
- The test episode used for R-01, R-03 and T-02 (Sam J16b 2412 143318 7040,
  `5cd962fd-a6e6-47f6-8741-6012cd95e411`) is back at **HQ not complete**; its four status-history
  lines and one removed file are the only marks left on it.
- `make dev` was left running and untouched; the file store was not interfered with this round.

This round left about **60 MB of exported CSVs in `~/Downloads`** (`audit-2026-12-24-*.csv`) and a
74-byte `mt-s64-r2.png`; all safe to delete.

## GIF

`~/Downloads/S64-r2-happy-path-keep-record.gif` — the main happy path: Settings → See what's due
for deletion → tick **Show every archived episode** → search the patient → **Keep this record**
with a reason → the **KEPT** badge, then the box unticked and the search cleared, showing the kept
row is still listed.
