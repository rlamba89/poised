# S64 manual test plan: deleting old records, and the audit log's export

**Changed after verification 1 (round 4):**
- **F-1 fixed:** every row of **Due for deletion** now opens the episode **at its own hospital**.
  The list is the whole trust's, but each patient's name linked to the hospital you happened to be
  on, so a record at another hospital opened "Episode not found." **New T-17** covers it, at
  **Hospital A2** — no round so far looked at a row from another hospital.
- **F-2 fixed:** the note above a cut-off list said "Showing the 200 most recently archived. Untick
  the box…" whichever list it sat above. It now says how many matched in all, and names the box
  only for the list the box asked for. **New T-18** covers it.
- Nothing else changed: no route's rules, no deletion, no export.

**Changed after test report 2 (round 3):**
- **F1 fixed:** the refusal from **Keep this record** (and from **Stop keeping**) is no longer an
  alert at the top of the page. It is now red text **inside the row you pressed**, under the
  buttons, so it is on screen wherever the row is. **T-16 steps 6–8** re-check it, deliberately on
  a row you have scrolled to.
- **Also fixed while fixing it:** ticking **Show every archived episode** or pressing **Show**
  while the page was still loading could leave the list showing the previous answer, so the episode
  you searched for was missing until you pressed **Show** again. **T-02** covers it.
- Nothing else changed: no route, no deletion, no export, no setting.

**Changed after test report 1 (round 2):**
- **F1 fixed:** the **Settings** help text above "See what's due for deletion" described the old
  rule. **T-01 now has steps 3 and 4** asking you to read it; everything after it moved down a
  number.
- **Two cosmetic fixes** on the Due for deletion page, from "Found while exploring": a long keep
  reason no longer squashes the **Archived** and **Due** columns, and the "Why is this record being
  kept?" box stops growing at six lines so its refusal stays on screen. **T-16** re-checks both.
- Nothing else changed. The pages, the routes, the deletions and the exports are as they were.

**What this session built:** a trust's episodes are deleted automatically once its "Keep episode
data for (years)" are up, counted from the day each episode was archived; a whole-trust admin sees
what is due in the next 90 days and can keep one record, with a reason. And the audit log's export
is now written to the server's file store and downloaded with a short-lived link, so a big trust's
export works instead of failing.

## Setup

In **your own terminal**, from the repo:

```sh
docker compose up -d db
make migrate seed
make dev          # leave it running: the API on :8080, the web app on :3000
```

Open **http://localhost:3000** and sign in with the stub login.

**Signing in.** Click the person you need on the sign-in page:

| Who | What they are |
| --- | --- |
| **Ada Admin** | admin of the whole of Trust A — the only one who sees Audit and Due for deletion |
| **Alex Author** | super clinician of the whole of Trust A — can archive and un-archive |
| **Cara Clinician** | clinician at Hospital A1 only |
| **Sue Super** | super clinician, Hospital A1 only |
| **Max Multi** | clinician at Hospital A2; **admin of the whole of Trust B** |
| **Sam Superadmin** | platform admin, in no trust |

**The testers' tools** (no sign-in needed locally):

- **http://localhost:3000/qa/jobs** — "Run the jobs as of" a date and time. **This is how you move
  the clock eight years on.** Type the date in the box and press Run.
- **http://localhost:3000/qa/messages** — the captured texts and emails.

### ⚠️ Read this before you run the jobs far ahead

**Running the jobs as of a date eight years from now really does delete every archived episode in
the local database whose years are up.** That is the feature, and the local database is
disposable — but it means:

- do the cases that delete (T-04 onwards) **after** T-01 to T-03, which only look at screens, and
- if you want a clean start afterwards, say so in the report; the builder can reset the database.

A run far ahead also auto-archives everything else and marks old questionnaires missed. That is
expected; don't report it.

**Exports take disk space while you test.** Each one is written to `apps/api/local-files/exports/`
and removed a day later by the same daily housekeeping. If you export the whole log a few times and
your disk gets tight, say so in the report (deleting that folder is safe).

---

## Test cases

### Due for deletion: the screen

**T-01 — An admin finds the screen and reads the rule**

1. Sign in as **Ada Admin** at Hospital A1.
2. In the top bar, click **Settings**.
3. Read the help text under **Keep episode data for (years)** — the line directly above the
   **See what's due for deletion** link.
4. Expected (this is report 1's F1): it says the data is deleted **automatically** once the years
   have passed **since the day it was archived**, that the trust chooses the number, and that a
   record is stopped from going by **keeping** it on the Due for deletion screen. It must **not**
   say "from the end of an episode", and it must **not** say the trust confirms each deletion —
   nobody is ever asked to.
5. Click **See what's due for deletion**.
6. Expected: the **Due for deletion** page opens. It says Trust A keeps an episode's data for
   **8 years** after it was archived, that it lists what is due in the next **90 days**, and that
   deletion can't be undone, with a link back to Settings. There is a **Patient** box with **Show**,
   and a **Show every archived episode** tick box. The rule it states matches the Settings help text
   you just read.
7. Reload the page (F5) and then use the browser's **Back** button.
8. Expected: the page survives a reload, and Back returns you to Settings.

**T-02 — An episode archived today isn't due, but can still be found and kept**

1. As **Cara Clinician** at Hospital A1, make a new episode (**Episodes → New episode**) for a new
   patient with a surname you'll recognise, for example "Keeper Test". Note the name.
2. Sign in as **Alex Author** (Hospital A1), open that episode, and use **Episode status → Archive**
   (the reason is optional).
3. As **Ada Admin**, open **Due for deletion** (Settings → See what's due for deletion).
4. Expected: your patient is **not** listed — archived today, it isn't due for eight years.
5. Tick **Show every archived episode**, type your patient's surname into **Patient** and press
   **Show**.
6. Expected: your patient appears, with a grey **Due** badge and its due date about eight years from
   today, the hospital, and the number of files.
   *(The trust may have thousands of archived episodes on this machine: only 200 are listed at a
   time, so the Patient box is how you find one. T-18 checks the line that says so.)*
7. Type a surname nobody has and press **Show**. Expected: "No archived episode matches that."
8. **Fixed this round:** reload the page and, **as soon as it appears and without waiting for the
   table**, tick **Show every archived episode**, type your patient's surname and press **Show**.
   Expected: your patient is listed — not an empty table or the 90-day list you started from.
   Try it two or three times; it must never need a second press of **Show**.
9. Clear the box, press **Show**, and untick **Show every archived episode**.
10. Expected: your patient is not listed (not due for eight years).

**T-03 — Keep this record, with a reason**

1. Still as **Ada Admin**, with **Show every archived episode** ticked and your patient's surname in
   the **Patient** box, find your "Keeper Test" row.
2. Press **Keep this record**.
3. Expected: a "Why is this record being kept?" box appears, and the **Keep this record** button
   beside it is greyed out while the box is empty.
4. Type a reason ("Complaint open, case 42") and press **Keep this record**.
5. Expected: the row now shows a blue **Kept** badge, your reason, "Kept by Ada Admin", and a
   **Stop keeping** button.
6. **Untick** Show every archived episode.
7. Expected: the kept row is **still listed** — a record being kept is always shown, whatever its
   date. (That is the point: the admin can see what is being held.)
8. Reload the page (F5). Expected: everything above is still there.
9. Press **Cancel** on another row's "why" box if you opened one: it closes and nothing changes.

**T-04 — A kept record isn't deleted; Stop keeping lets it go**

> **Read the ⚠️ note above before this case.**

1. As **Cara Clinician**, make a second episode for a **different** new patient ("Goes Test"), and
   have **Alex Author** archive it too.
2. Open **http://localhost:3000/qa/jobs** and run the jobs as of **a date 8 years and 1 day from
   today** (if today is 24 December 2026, use 25 December 2034).
3. Expected: the run's line includes **"… episode(s) deleted …"**, with the files and patient
   records that went with them in brackets when there were any.
4. As **Ada Admin**, open **Due for deletion** with **Show every archived episode** ticked (search
   for each surname in turn in the **Patient** box).
5. Expected: **"Keeper Test" is still there, still Kept** — the hold stopped its deletion. **"Goes
   Test" is gone** — it was deleted.
6. Press **Stop keeping** on "Keeper Test".
7. Expected: the badge and the reason go; the row stays while the box is ticked (it is still an
   archived episode).
8. Run the jobs again as of the same date.
9. Expected: "Keeper Test" is now gone from the list too, and searching **Episodes** for that
   surname finds nothing.

**T-05 — A deleted episode's page says what happened**

1. Before running a deletion, copy the full address of an episode that is about to be deleted
   (`…/episodes/<id>`).
2. After the run that deletes it, paste that address back into the browser.
3. Expected: the page says **"This record was deleted on <date> under the trust's retention rule
   (Retention: 8 years after it was archived)."** — not "Episode not found."

**T-06 — The patient's record goes with their last episode, and not before**

1. As **Cara Clinician**, make **two** episodes for the **same** patient (search for the patient the
   second time, don't type them again). Give them a surname you'll recognise.
2. As **Alex Author**, archive **one** of them.
3. Run the jobs as of 8 years and 1 day from today.
4. Expected: the archived episode is gone; the patient is **still** found by **Episodes → the
   patient search** (or Patients), because they still have the other episode.
5. Archive the second episode and run the jobs again as of the same date.
6. Expected: the patient's record is gone too — searching for the surname finds nothing.

**T-07 — A patient's files go with the episode**

1. As **Cara Clinician**, make an episode, open it, and in the **Files** card add a file
   (any PDF, JPG or PNG under 25 MB) as **Hospital only**.
2. Download it once, to prove it is there.
3. As **Alex Author**, archive the episode; run the jobs as of 8 years and 1 day from today.
4. Expected: the episode is gone. The run's line mentions the files deleted.
5. (Optional, if you can see the repo's folders) `apps/api/local-files/` no longer holds that file.

**T-08 — Refusals: who may see and change what**

1. As **Cara Clinician**, put `…/retention` on the end of the hospital's address in the address bar
   (for example `http://localhost:3000/o/<trust>/h/<hospital>/retention`).
2. Expected: "Only the trust's admins can see what's due for deletion." and no table.
3. Do the same as **Sue Super** and as **Alex Author** (a super clinician of the whole trust).
   Expected: the same refusal.
4. As **Max Multi**, switch to **Hospital B1** (Trust B), then put Trust **A**'s retention address in
   the bar.
5. Expected: you can't see Trust A at all ("You don't have access to this hospital" or similar) —
   never Trust A's list.
6. Signed out (use Sign out, then paste the retention address).
7. Expected: the sign-in page, never the list.

### The audit log's export

**T-09 — Export the whole log**

1. As **Ada Admin**, open **Audit** from the top bar.
2. Press **Export CSV**.
3. Expected: the button says **"Preparing the export…"** while it works, then a **.csv** file is
   downloaded, named `audit-<date>-<time>.csv`. The page stays where it was: no blank page, no new
   tab.
4. Open the file in a spreadsheet (Numbers, Excel or LibreOffice).
5. Expected: it opens whole, with the columns **Time, Who, Email, Action, Hospital, Patients,
   Patient record IDs, Episode IDs, Route, Result**, and the newest rows first.
6. Expected: the rows match what the page shows at the top of the list (the same times, people and
   actions). The file has **more** rows than the page, which shows only the newest 500.

**T-10 — Export a filtered log**

1. Still on **Audit**, choose **Who → Cara Clinician**, set **From** to today, and press **Show**.
2. Note how many rows the page says.
3. Press **Export CSV** and open the file.
4. Expected: the file holds **only Cara's rows from today**, and the same number the page listed
   (unless the page said "Showing the newest 500 rows", in which case the file has more).
5. Type a patient's surname into **Patient** and press **Show**, then export again.
6. Expected: only that patient's rows.

**T-11 — A refused filter can't be exported**

1. On **Audit**, type 101 or more characters into **Patient** (hold a key down) and press **Show**.
2. Expected: a red message "The patient search is too long." and **no table**.
3. Expected: the **Export CSV** button is greyed out and can't be pressed.
4. Clear the filters (**Clear**) and press **Show**.
5. Expected: the table is back and **Export CSV** can be pressed again.

**T-12 — The export shows an error on the page when the file store is away**
*(Blocked is fine: you may not be able to stop the store.)*

1. If you can, stop the API's file store: in your terminal, **rename** the folder
   `apps/api/local-files` to `apps/api/local-files-off` while `make dev` keeps running.
2. As **Ada Admin**, open **Audit** and press **Export CSV**.
3. Expected: a red **Export** message on the page (for example "The export couldn't be made. Try
   again." or the server's own words). **No file is downloaded, and the page isn't replaced.**
4. Rename the folder back and press **Export CSV** again: it works.
5. If you can't do this, mark the case **Blocked** and say why.

**T-13 — The export's link stops working after five minutes**
*(Blocked is fine: five minutes is a long wait inside a case.)*

1. As **Ada Admin**, press **Export CSV** and let the file download.
2. In the browser's **Downloads**, find the download's source address (right-click → Copy link
   address, if your browser offers it).
3. Wait **more than five minutes**, then paste that address into a new tab.
4. Expected: it is refused ("The link has expired."), not the file.
5. If your browser won't give you the address, mark the case **Blocked**.

**T-14 — A very big export asks for narrower filters**
*(Only if Trust A's log on this machine is very large. Skip otherwise.)*

1. As **Ada Admin**, open **Audit**, clear every filter and press **Export CSV**.
2. Expected, if the log is huge: a red message **"This export is too large to make in one go.
   Narrow the dates, the person or the patient and try again."** — never a blank page or a
   "Something went wrong".
3. Set **From** to today, press **Show**, and export again. Expected: it works.
4. If the whole export downloads fine, say so and mark this case **Passed (not reached)**.

### Phone size

**T-15 — The patient sees nothing of any of this (390×844)**

1. Put the browser into phone size (390 × 844).
2. Follow a patient's invite link (`/qa/messages` has one for a new episode), enter the date of
   birth, and look at their home.
3. Expected: nothing about retention, deletion or exports anywhere on the patient's pages.

### Fixed after report 1

**T-16 — A long keep reason doesn't break the table, and the why box doesn't run away**

1. As **Ada Admin**, open **Due for deletion**, tick **Show every archived episode**, find any
   archived episode and press **Keep this record**.
2. Paste a very long reason — about 400 characters, several sentences, no line breaks.
3. Expected while you type: the **Why is this record being kept?** box grows to about six lines and
   then **stops growing and scrolls**. The **Keep this record** button stays on screen.
4. Press **Keep this record**.
5. Expected: the row shows the whole reason, wrapped, and the **Archived** and **Due** columns still
   read as full dates with a full badge word ("Kept", "Due now" or "Due") — not "K…" or "D…", and
   the dates not wrapped onto three lines.
6. Now **scroll well down the table** (with **Show every archived episode** ticked there are
   hundreds of rows), press **Keep this record** on a row **below the fold**, and paste **more
   than 1,000 characters** (for example the same paragraph three times), then press the button.
7. Expected: a red refusal, **"Keep the reason to 1000 characters or fewer."**, **inside that row, right
   under the buttons** — visible without scrolling anywhere. The row itself doesn't change, no
   record is kept, and what you typed stays in the box so it can be shortened.
8. Press **Cancel** on that row, then shorten the reason test: press **Keep this record** again,
   type a short reason and keep it — the refusal must be gone and the row shows **Kept**.
9. Press **Stop keeping** on both the row from step 4 and the row from step 8 to put them back.

### Fixed after verification 1

**T-17 — A record at another hospital of the trust opens from the list**

1. Sign in as **Val Clinician** (**Hospital A2**) and make a new episode (**Episodes → New
   episode**) for a new patient with a surname you'll recognise, for example "A2 Keeper".
2. Sign in as **Alex Author** and switch to **Hospital A2** with the Hospital box in the top bar.
   Open that episode and use **Episode status → Archive**.
3. Sign in as **Ada Admin** and make sure the top bar says **Hospital A1**. Open **Settings →
   See what's due for deletion**.
4. Tick **Show every archived episode**, type your patient's surname into **Patient**, press
   **Show**.
5. Expected: one row, and its **Hospital** column reads **Hospital A2**.
6. Click the **patient's name** in that row.
7. Expected (this is verification F-1): **the episode opens** — the patient's name as the heading,
   the status **Archived**. It must **not** say "Episode not found." Check the address bar: it holds
   Hospital **A2**'s id, not the A1 one you were on.
8. Press the browser's **Back** button. Expected: you are back on **Due for deletion**, still on
   Hospital A1's address, and the list is there again (you may need to press **Show** again — the
   page doesn't keep the search, which is expected).
9. Now switch the top bar to **Hospital A2** and repeat steps 4–7 from there. Expected: the same row
   opens the same episode. A record must open from either hospital's page.

**T-18 — The note above a cut-off list tells you how to find the rest**

1. As **Ada Admin** on **Due for deletion**, tick **Show every archived episode** with the
   **Patient** box empty, and press **Show**.
2. Expected (there are thousands of archived episodes on this machine): a line above the table that
   reads **"Showing the 200 most recently archived of N. Untick the box for the ones closest to
   deletion."**, with **N** a number bigger than 200 — the trust's whole count, not "200".
3. Count the rows (scroll to the bottom): there are 200.
4. Untick **Show every archived episode**.
5. Expected: the note is **gone** (nothing is due in the next 90 days on a fresh database, so there
   is nothing to cut). If your database does have more than 200 due inside 90 days, the note must
   instead read **"Showing the 200 closest to deletion of N. Use the Patient box to find a
   particular record."** — it must **never** tell you to untick a box that isn't ticked.
6. Type a surname that matches nothing and press **Show**. Expected: "No archived episode matches
   that." and no note.

---

## Regression (what earlier sessions built)

**R-01 — Archive and un-archive still work (S22)**
As **Alex Author**, archive an episode (a reason is optional), check it is read-only and carries an
**Archived** badge, then **Un-archive** it (a reason is required) and check it comes back to the
status it was archived from.

**R-02 — The audit log's page itself (S11)**
As **Ada Admin**, open **Audit**: the newest rows first, the **Who**, **From**, **To** and
**Patient** filters, and the outcome badges. A list row says "N patients" with the first ten names
on hover.

**R-03 — Files on an episode (S50/S51)**
As **Cara Clinician**, add a file to an episode, share it with the patient, download it, and then
**Remove** it with a reason: it stays, struck through, and can't be downloaded.

**R-04 — Staff sign-out (S63)**
Sign out as Ada Admin and check you land on the sign-in page; a second tab left open also goes to
the sign-in page when you use it.

**R-05 — The scheduled jobs page (S16)**
Open `/qa/jobs`: it says who runs the jobs and when they last ran, and a run "as of" a couple of
days ahead reports reminders sent.

**R-06 — Settings (S10)**
As **Ada Admin**, change **Keep episode data for (years)** to 9, save, reload, and check it stuck.
Put it back to 8.

---

## Out of scope: don't report these

- Anything about **AWS or QA** — this session is local only.
- The jobs run far ahead archiving or missing other episodes and questionnaires: that is expected.
- Known items already in [pending.md](../../pending.md).
- **The patient asking for their data to be deleted (erasure), or a copy of everything held on
  them**: not built (S68 writes the procedure).
- **Handing a leaving trust its data**: not built.
- **The years not changing for children's records**: known and recorded (the trust sets one number
  for the whole trust).
- The look and wording of pages this session didn't touch.
