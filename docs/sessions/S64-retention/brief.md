# S64: deleting old records (retention)

**Plan:** C10, part 2. **Requirements:** EPI-06, NFR-07, ORG-04.
*Local phase: runs on Rahul's Mac only. Email and SMS are captured, never sent.*

**Depends on:** S62. (Independent of S63.)

**What exists today:**
- The trust setting `retentionYears` (default 8) is on the Settings page and says old data is deleted. **Nothing deletes anything yet.**
- Deleting an `episodes` row takes its answers, notes, files' rows, tasks, grades and observations with it (`ON DELETE CASCADE`; the no-delete triggers let the episode's own delete through). **The stored files themselves don't go** ([pending.md](../../pending.md), S50 and S53).
- The audit log can't be changed or deleted, holds ids only, and has no foreign key to patients or episodes.
- `tasks.created_by_proms`'s `ON DELETE SET NULL` breaks `tasks_creator_check` (pending.md, S59's verification). Prove whether an episode's delete can hit it.
- **`staff_sessions` rows are never deleted** (S63): an ended or long-dead session is kept for ever, and nothing tidies them. They hold no patient data (a user id and a token hash), so this is housekeeping, not retention: a sweep of rows past `expires_at` fits this session's job.

**Ask Rahul first:**
1. **When does the clock start?** Example: discharged March 2027, archived April 2027.
   - (a) **From the day the episode was archived** (every finished episode ends up archived; un-archiving stops the clock).
   - (b) From the discharge date, or the cancel date.

   **Recommended: (a).** One date, always there, and never earlier than the discharge.
2. **When a patient's last episode is deleted, does their record go too?**
   - (a) **Yes:** name, date of birth, contacts and hospital number go; their Preopsis account goes when no trust has a record left.
   - (b) No, keep the patient's details.

   **Recommended: (a).** Keeping someone's details with no reason to is what the rule is meant to stop.
3. **Should a trust be able to stop one deletion** (a complaint or a court case)?
   - (a) **Yes: "Keep this record", with a reason,** by a whole-trust admin; and the admin sees what's due in the next 90 days before it goes.
   - (b) No, delete on the date.

   **Recommended: (a).** Deletion can't be undone, and an NHS trust will ask for this.

**The 8 years itself is the trust's to confirm** (the trust is the controller; children's and some other records are kept longer under the NHS records code). Check the current NHS Records Management Code while building, and record what it says.

## Build

- **Test-first.** A pure rule first (`episode.DeleteDue`: the archived date, the years, the hold), then the job.
- **Migration:** `episode_tombstones` (ids, trust, hospital, the dates, when and why deleted, how many files; no name and no answers); the hold (who, when, reason).
- **The job** (`internal/jobs`, once a day): for each episode due, delete the stored files, then the row, then write the tombstone. A crash half-way must be safe to run again: files first, and a missing file isn't an error. A limit per run.
- **Orphan files:** the same job removes stored objects with no `files` row that are over a day old (S53's gap).
- **The screen:** "Due for deletion" for whole-trust admins, with Keep / Stop keeping.
- **Pre-fill:** a deleted episode no longer fills anything (a test).
- **Integration:** due, not due, held, un-archived, another trust's years; the rows and the stored files are gone and the tombstone is there; the audit log is untouched; a run that fails after the files runs again cleanly.

## Not in this session

- Deleting because a patient asks (erasure), and a copy of everything held on a patient (access requests): S68 writes the procedure; build a tool only if a trust needs one.
- Handing a leaving trust its data and deleting it: the same.
- The jobs Lambda's right to delete from S3, and bucket versioning: S70.

## Manual test focus

1. With the QA clock 8 years on: an archived episode and its files are gone, and its page says the record was deleted.
2. A kept record stays; its reason shows. Stop keeping, and it goes.
3. A patient with another, newer episode keeps their record.
