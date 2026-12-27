# S64 test report 1 — deleting old records, and the audit log's export

**Summary: 20 passed, 1 failed, 0 blocked**

| | |
| --- | --- |
| Tester | manual-test agent (auto mode, conductor run) |
| When | 24 December 2026, 13:09–14:05 IST |
| Commit | `ff7927e` (working tree dirty: S64's own uncommitted work, 60 paths) |
| URL | http://localhost:3000 (API :8080), local Postgres, `make dev` running |
| Browser | Chrome via Claude in Chrome, window 1512×805 |

The feature works. Every case in the plan behaved as written, including the deletions, the hold,
the tombstone message, the refusals and all five export cases. One **Minor** defect: the Settings
help text beside the new link still describes the pre-S64 rule.

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 An admin finds the screen and reads the rule | **Fail (Minor)** | The Due for deletion page itself is right; the **Settings** help text above its link is stale — see **F1**. Everything else in the case passed: reload survives, Back returns to Settings. |
| T-02 Archived today isn't due, but can be found and kept | Pass | Not listed by default; found with the box ticked, grey **DUE** badge, due 24 Dec 2034, Hospital A1, Files "—". Unknown surname → "No archived episode matches that." |
| T-03 Keep this record, with a reason | Pass | Why-box appears, button greyed while empty, blue **KEPT** badge + reason + "Kept by Ada Admin" + Stop keeping; still listed with the box unticked; survives F5; Cancel closes without changing anything. |
| T-04 A kept record isn't deleted; Stop keeping lets it go | Pass | Run as of 25/12/2034 → "50 episodes deleted (50 patient records)". Keeper still there and Kept, Goes gone. Stop keeping → badge back to DUE; next run → "1 episode deleted (1 patient record)" and Keeper gone from the list and the patient search. |
| T-05 A deleted episode's page says what happened | Pass | "This record was deleted on 25 December 2034 under the trust's retention rule (Retention: 8 years after it was archived)." |
| T-06 The patient's record goes with their last episode | Pass | After the first episode went, Tom Twice was still found by the patient search; after the second went, "No patients at this hospital match." |
| T-07 A patient's files go with the episode | Pass | Run line read "40 episodes deleted (**1 file**, 37 patient records)"; `apps/api/local-files/<org>/<episode>/` is now empty. |
| T-08 Refusals: who may see and change what | Pass | Cara, Sue and Alex all get "Only the trust's admins can see what's due for deletion" and no table; Max Multi gets "You don't have access to this hospital" for A1 **and** the trust-admin refusal for A2 (never Trust A's list); signed out → the sign-in page. |
| T-09 Export the whole log | Pass | Button shows "Preparing the export…" (disabled) while it works, then the .csv downloads, page unchanged, no new tab. On this machine the *whole* log is refused at the 400 MB limit (that is T-14); with From = today the file is `audit-2026-12-24-132658.csv`, 44 MB, 7,353 rows, columns exactly Time, Who, Email, Action, Hospital, Patients, Patient record IDs, Episode IDs, Route, Result, newest first, matching the page's top rows and far more than its 500. |
| T-10 Export a filtered log | Pass | Who = Cara + today → 5,275 rows, every row Cara's and today's. Adding Patient = "Twice MT64" → 47 rows, all Tom Twice's, and the page listed 47. |
| T-11 A refused filter can't be exported | Pass | 101 characters → red "The patient search is too long.", no table, Export CSV `disabled=true`; Clear → table back and the button works again. |
| T-12 The export shows an error when the file store is away | Pass | Store made unavailable (see "How T-12 was done") → red **Export** panel "Something went wrong. Please try again.", no download, page intact; restored → the export works again. |
| T-13 The export's link stops working after five minutes | Pass | `expiresInSeconds` is 300; the same signed link fetched ~6½ minutes later returned **403 `{"error":"The link has expired."}`**. |
| T-14 A very big export asks for narrower filters | Pass | Trust A has 318,154 audit rows here. No filters → red "This export is too large to make in one go. Narrow the dates, the person or the patient and try again." — no blank page, no "Something went wrong", and the refusal is audited as REFUSED (422). From = today then exports fine. |
| T-15 The patient sees nothing of any of this | Pass | Patient home and episode home carry nothing about retention, deletion or exports. (Chrome would not go below 500 px wide — see "Hand checks for Rahul".) |
| R-01 Archive and un-archive (S22) | Pass | Archived badge, read-only banner, tasks locked; un-archive with a reason returned it to HQ not complete. |
| R-02 The audit log's page (S11) | Pass | Newest first, Who/From/To/Patient filters, outcome badges, "2 patients" hover showing the names. |
| R-03 Files on an episode (S50/S51) | Pass | Added, shared with the patient, downloaded, then Removed with a reason: struck through, REMOVED badge, no Download link. |
| R-04 Staff sign-out (S63) | Pass | Sign out lands on the sign-in page, and the second tab left open was on the sign-in page when next used. |
| R-05 The scheduled jobs page (S16) | Pass | Says who runs the jobs and when they last ran; "Now + 2 days" reported "17 reminders sent … 8 stored files with no record removed, 518 old staff sessions tidied". |
| R-06 Settings (S10) | Pass | 9 saved and stuck (Due for deletion then said "9 years" and 24 Dec 2035); put back to "Use Preopsis's default" (8) and the page says 8 again. |

---

## Failures

### F1 — Minor — Settings still describes the old retention rule, right above the new link

**Where:** Settings → Whole trust → **Keep episode data for (years)**, as **Ada Admin**
(`/o/<trust>/h/<hospital>/settings`). The text comes from
`apps/api/internal/settings/settings.go:164`.

**Steps:** sign in as Ada Admin at Hospital A1 → Settings → read the help text under
"Keep episode data for (years)" (it sits directly above the new "See what's due for deletion" link).

**Expected:** wording that matches what S64 built — the years are counted **from the day the
episode was archived**, and the deletion is **automatic** (Rahul, 24 Dec: no one approves each one).

**Actual:**

> After this many years from the end of an episode, its data is deleted (EPI-06). The trust, as
> controller, confirms it.

Both halves are now wrong. "From the end of an episode" is not the rule the Due for deletion page
(one click away) states — "Trust A keeps an episode's data for 8 years after it was **archived**" —
and "The trust, as controller, confirms it" tells an admin they will be asked to approve each
deletion, which never happens.

**Why it matters:** this is the only place a trust admin reads the rule before following the link,
and it promises a confirmation step that doesn't exist for records that really are deleted for good.

**No GIF:** it is static text; the quote above is the whole defect.

---

## Found while exploring

- **C1 (cosmetic).** A long "keep" reason (anything over roughly 150 characters, still inside the
  1000-character limit) stretches the Keep column so far that **Archived** and **Due** collapse:
  the badge truncates to "D…" / "K…" and the dates wrap onto three lines. Tested with a 486-character
  reason on the Due for deletion table.
- **C2 (cosmetic).** The "Why is this record being kept?" box grows without limit as you type, so a
  very long reason pushes the page down by thousands of pixels; the red refusal
  "Keep the reason under 1000 characters." is then rendered correctly but far above the fold, and
  the press looks as if it did nothing until you scroll back up. (The 1000-character limit itself
  works, is refused with 422 and is audited as REFUSED.)
- **Nothing else odd.** Leading and trailing spaces in the **Patient** box are trimmed; emoji,
  quotes and `<b>` tags are handled as plain text; a search over 100 characters is refused with
  "The search is too long."; **Enter** in the Patient box submits; an unknown episode id still says
  "Episode not found." while a deleted one gives the retention message, so the two are not confused.
- **Audit rows look right:** "Opened what's due for deletion" (naming the patients), "Kept a record
  past the retention period", "Stopped keeping a record past the retention period", "Exported the
  audit log" (DONE, and REFUSED (422) for the over-size export).
- **Housekeeping really does clear the exports:** after a run far ahead,
  `apps/api/local-files/exports/<org>/` was empty again.
- The Due for deletion page makes its `GET …/retention` call **twice** on each load (and so writes
  two audit rows). That is React's dev-mode double render — `/api/me` doubles the same way on every
  page — so it is not reported as a defect, but it will double-count "Opened what's due for deletion"
  in the audit log while running `make dev`.

## Console and network errors

None. `read_console_messages` found no errors or warnings on the Due for deletion, Audit or episode
pages, and the only non-2xx responses seen were the ones the cases expected (400 for the over-long
search, 422 for the over-size export and the over-long reason, 403 for the expired export link,
404 for the deleted and unknown episodes).

## Hand checks for Rahul

- **T-15 at exactly 390 × 844.** Chrome refused to make the window narrower than 500 px
  (`resize_window` reported "Chrome made the window … 500×844, not the 390×844 asked for", and the
  page kept reporting `innerWidth` 1512), so the patient's pages were read at desktop width instead.
  The substance of the case — that nothing about retention, deletion or exports appears anywhere on
  the patient's home or episode pages — was checked and is fine; only the phone-width layout pass
  is outstanding.

## How T-12 was done

Renaming `apps/api/local-files` alone does not make the store fail: `storage.Local.Put` calls
`os.MkdirAll`, so it would simply recreate the folder. To make it genuinely unavailable I renamed
the folder to `local-files-off` **and** left an ordinary file at `apps/api/local-files` so the
`MkdirAll` failed, pressed Export CSV, then deleted the file and renamed the folder back. Both
states were confirmed by a working export afterwards. Nothing else was touched.

## The state of the local database

The deletion cases really did delete, as the plan warned:

- three runs as of **25 December 2034** deleted **91 episodes** in all (50 + 40 + 1), with their
  files and 88 patient records, and wrote the matching `episode_tombstones` rows;
- the same runs **auto-archived about 1,712 episodes** (dated 25 Dec 2034), so most of what is left
  in Trust A is now archived and will come due in December 2042;
- the housekeeping job tidied old staff sessions (518 + 38) and removed stored files with no row.

Everything I changed deliberately has been put back: the trust's retention years is on
"Use Preopsis's default" again, the file store is restored, and the two holds I made while exploring
were released. The e2e leftover hold ("Sam Retention …", kept by Ada Admin) was left exactly as
found. **If you want a clean start, the builder can re-seed** — nothing in this report depends on
the current data.

One housekeeping note: this round left about **107 MB of exported CSVs in `~/Downloads`**
(`audit-2026-12-24-*.csv`); they are safe to delete.

## GIF

`~/Downloads/S64-happy-path-keep-record.gif` — the main happy path: Due for deletion → tick
**Show every archived episode** → find the patient → **Keep this record** with a reason → the
**KEPT** badge, and the box unticked showing the kept row is still listed.
