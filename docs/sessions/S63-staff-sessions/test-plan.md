# S63 manual test plan: staff sign-in sessions that really end

**Fixed after test report 2 (23 Dec):** the green line after **Sign out everywhere** (T-05 step 4,
T-06 step 4) counted session rows that had already died of the 30-minute or 12-hour limit, so it
said "171 browsers" for someone signed in nowhere. It now counts only the browsers really signed in,
so T-06 step 4 should give "Bea Author wasn't signed in anywhere." as the plan expects, and T-05
step 4 the number of windows you really left signed in. **Only T-05 and T-06 need re-running**;
the plan is otherwise unchanged. (A tester's own earlier windows count, so sign out of any you
opened for other cases first, or expect them in the number.)

**Corrected after test report 1 (23 Dec):** T-08's step 5 now says to add the Hospital A1 access
back **before** removing the Hospital A2 one. Doing it the other way round leaves the person with no
access anywhere for a moment, so every session they have correctly ends — which cost the first tester
one 28-minute idle run. Nothing else changed; the one code fix from that report is the full stop on
the Staff page's refusal (T-06), which the plan already expected.

**What changed.** A staff sign-in used to be nothing but a signed cookie: Sign out cleared it in
that browser alone, a copy of it worked for 12 hours, and another open tab went on showing patient
names. Now the session is a record on the server:

- it ends **30 minutes** after the last thing you do, and **12 hours** after you signed in, whichever
  comes first (a warning with **Stay signed in** shows 2 minutes before the idle end);
- **Sign out** really ends it, in every tab of that browser and for anyone holding a copy of the cookie;
- a trust's admin can **Sign out everywhere** for a staff member, from the Staff page;
- **removing someone's last access** signs them out at once.

## Setup

Rahul runs this in his own terminal first and leaves it running:

```sh
docker compose up -d db && make migrate seed && make dev
```

Open **http://localhost:3000**. Sign in on the stub login page by choosing a person:

| Who | What they are |
| --- | --- |
| Ada Admin | admin of the whole of Trust A (sees **Staff**) |
| Alex Author | super clinician, the whole of Trust A (no Staff) |
| Cara Clinician | clinician, Hospital A1 only |
| Val Clinician | clinician, Hospital A2 only — **her only access anywhere** |
| Max Multi | clinician at Hospital A2 **and** admin of the whole of Trust B |
| Sam Superadmin | a platform admin, in no trust |

Notes for the tester:

- **The whole browser shares one sign-in.** Two tabs of the same window are the same session; a
  second person needs a separate browser window with its own cookies (an incognito window, or
  Playwright's second browser context).
- Signing out really ends the session, so after any case that signs someone out, sign in again
  before the next case.
- There are no new settings and no new dev-only tools for this session.

## Test cases

### T-01 · Sign out in one tab empties the other (the main one)

1. Sign in as **Cara Clinician** and open **Episodes**. Note a patient's name on the list.
2. Open a **second tab in the same window** and go to the same Episodes list. The same names show.
3. In the first tab, press **Sign out** (top right).

**Expected:** the first tab goes to the sign-in page. Within a few seconds the **second tab goes to
the sign-in page by itself**, with no patient names, no trust name and no Sign out button left on
it — not a red "Please sign in." box under a still-showing header.

4. In the second tab, press the browser's **Back** button.

**Expected:** no patient names come back (the page was emptied before it left).

### T-02 · A copied cookie stops working

*If your tools can't read an httpOnly cookie, mark this **Blocked** — it is covered by an
automated API test and by an end-to-end journey.*

1. Sign in as **Cara Clinician**, open Episodes.
2. In DevTools → Application → Cookies → `http://localhost:3000`, copy the value of **`sj_token`**.
3. In a separate incognito window, add a cookie with the same name and value for the same address
   (DevTools → Application → Cookies → right-click → add), then open the same Episodes URL.

**Expected:** the incognito window shows the episode list (the copy works while the session is live).

4. In the first window, press **Sign out**. Reload the incognito window.

**Expected:** the incognito window goes to the sign-in page, with the line "Your session has expired.
Please sign in again." The copy is dead the moment the session ends.

### T-03 · The idle warning, and Stay signed in

> **In an automatic run, how to wait** (23 Dec: the first tester lost its whole round here). Start this
> case's untouched tab early and do the other cases in another browser meanwhile. **Never end your turn
> while waiting, and don't wait in the background:** your process stops the moment you do, and nothing is
> kept. Wait in the foreground, in commands of at most 9 minutes each, as many as it takes. Write each
> case's result into the report as soon as you have seen it, and mark this one "not run yet" until then.

*This one takes about half an hour of waiting. **Leave this tab completely alone** — no clicks, no
reloads — and do other cases meanwhile in a **separate browser window** (a separate window's
requests don't count for this tab).*

1. Sign in as **Cara Clinician** and open an episode's page.
2. Type something into **General notes** (don't save it) so there is unsaved work on the page.
3. Leave the tab untouched for about **28 minutes**.

**Expected:** a box appears: "Are you still there?" with "You'll be signed out in … because you
haven't used Preopsis for a while.", a line saying nothing typed is lost, and a **Stay signed in**
button. The number counts down each second.

4. Press **Stay signed in**.

**Expected:** the box closes, the page is exactly as it was, and what you typed into General notes
is still there. Nothing reloaded.

5. Leave it alone again for another 28 minutes.

**Expected:** the warning comes back (the clock starts again from the last thing you did).

### T-04 · Running out of time signs you out

1. As in T-03, leave a signed-in tab alone — this time for about **31 minutes**, and don't press
   Stay signed in when the warning appears.

**Expected:** the page empties itself and goes to the sign-in page, with the line "You were signed
out because you hadn't used Preopsis for a while. Please sign in again." Going back to the episode's
URL asks you to sign in.

*The 12-hour limit (a session ends 12 hours after signing in however busy you are) can't be tested by
hand in a session; it is covered by an automated API test with a movable clock.*

### T-05 · An admin signs someone out everywhere

1. In a **second browser window**, sign in as **Cara Clinician** and open **Episodes**. Leave it there.
2. In your first window, sign in as **Ada Admin** and open **Staff**.
3. On Cara Clinician's row, press **Sign out everywhere**.

**Expected:** a window titled "Sign Cara Clinician out everywhere?" explaining that anywhere she is
signed in the page empties itself, and that her access doesn't change.

4. Press **Sign out everywhere**.

**Expected:** a green line: "Cara Clinician has been signed out of 1 browser." (or "… 2 browsers" if
she had two).

5. In Cara's window, click any link, or reload.

**Expected:** it goes to the sign-in page with nothing of the patients left.

6. In Cara's window, sign in as Cara Clinician again.

**Expected:** she signs in normally and sees Hospital A1's episodes. Her access was never touched.

### T-06 · Sign out everywhere: who may do it

1. Sign in as **Alex Author** (super clinician, whole trust). Look at the top bar.

**Expected:** there is no **Staff** link.

2. With Alex signed in, type the Staff URL by hand: take the address of any of his pages and replace
   the last part with `/staff` (for example `http://localhost:3000/o/<trust>/h/<hospital>/staff`).

**Expected:** "Only the trust's admins can manage staff." and no list, no buttons.

3. Sign in as **Max Multi** (admin of Trust B, clinician at Hospital A2). While at **Hospital A2**
   (Trust A), look for **Staff**.

**Expected:** no Staff link at Hospital A2; switching to **Hospital B1** shows one, listing Trust B's
staff only — with **no Cara Clinician**, who is Trust A's.

4. As Max at Hospital B1, press **Sign out everywhere** on **Bea Author** (Trust B's own).

**Expected:** it is allowed (he is that trust's admin), with a green line saying either how many
browsers she was signed out of, or "Bea Author wasn't signed in anywhere." if she wasn't.

### T-07 · Removing someone's last access signs them out at once

1. In a second window, sign in as **Val Clinician** (Hospital A2 only) and open Episodes there.
2. In your first window, as **Ada Admin**, open **Staff** and press **Remove** on Val Clinician's
   "Hospital A2 · Clinician" line, then confirm **Remove**.
3. In Val's window, click any link or reload.

**Expected:** Val's page goes to the sign-in page (not a red "Hospital not found." box, and not
"You don't have access to this hospital") — that was her only access anywhere, so she is signed out.
4. **Put it back:** as Ada, **Invite** `val@…` (her email is shown on the Staff page) to
**Hospital A2** as **Clinician**, and check she can sign in again and see Hospital A2's episodes.

### T-08 · One of two accesses: they keep working

1. As **Ada Admin**, on the Staff page, **Add access** for **Cara Clinician**: **Hospital A2**,
   **Clinician**. Her row now shows two lines.
2. In a second window, sign in as Cara and open Episodes at **Hospital A2** (use the hospital picker).
3. As Ada, **Remove** Cara's "Hospital A1" line.
4. In Cara's window, reload.

**Expected:** Cara is **still signed in**. Hospital A2's episodes still open; Hospital A1 now says
"You don't have access to this hospital" if she picks it.

5. Put her back, **in this order**: as Ada, **Add access** for Cara at **Hospital A1** as
**Clinician** first, and only then **Remove** her Hospital A2 line. (The other way round leaves her
with no access anywhere for a moment, which correctly signs her out of every window you have open as
her — including the T-03 and T-04 tabs, if they are still counting down.)

### T-09 · A role change is not a sign-out

1. In a second window, sign in as **Cara Clinician**, open Episodes.
2. As **Ada Admin**, **Change** Cara's access at Hospital A1 to **Super clinician**.
3. In Cara's window, reload.

**Expected:** she is still signed in, and her role badge now says Super clinician (the change applies
at her next click, as before).
4. Change her back to **Clinician**.

### T-10 · Signing yourself out everywhere

1. Sign in as **Ada Admin**, open **Staff**, and press **Sign out everywhere** on **her own** row
   (it says "(you)").

**Expected:** it is allowed, and Ada ends up at the sign-in page (her own session was one of them).
She can sign in again straight away.

### T-11 · An invited person who has never signed in

1. As **Ada Admin**, **Invite** someone new: `zoe.<something>@example.test`, name "Zoe Test",
   **Hospital A1**, **Clinician**.

**Expected:** the new row says "Invited · expires …" and has **no Sign out everywhere** button
(there is nothing to sign out).
2. Sign in as Zoe Test from the sign-in page, then look at the Staff page again as Ada.

**Expected:** her row now says **Active** and **does** have Sign out everywhere.
3. Tidy up: as Ada, **Remove from trust** for Zoe Test.

### T-12 · The audit log records it

1. As **Ada Admin**, use **Sign out everywhere** on anybody (T-05).
2. Open **Audit**, set **Who** to Ada Admin, and press Show.

**Expected:** a row **"Signed a staff member out everywhere"** by Ada Admin, with today's date.

### T-13 · The patient's side is untouched · phone size 390×844

1. As **Cara Clinician**, create an episode for a made-up patient and open the captured invite at
   **http://localhost:3000/qa/messages** (filter by the patient's email).
2. In a phone-sized window (390×844), open the invite link, enter the date of birth, and open the
   questionnaire.
3. In a separate window, sign a staff member out (Sign out, or Sign out everywhere).
4. Back on the phone, move to the next Question Set and save an answer.

**Expected:** the patient is unaffected: their questionnaire keeps working, and nothing sends them
to the staff sign-in page.

### T-14 · Deep links and reloads after a sign-out

1. Sign in as **Cara Clinician**, open an episode's page, and copy its URL.
2. Press **Sign out**.
3. Paste the URL back into the same tab.

**Expected:** the sign-in page, with no patient details shown even for a moment.
4. Sign in as Cara again and paste the URL once more.

**Expected:** the episode opens as normal.

## Regression (earlier sessions)

- **R-01 (S08, S12): everyone can still sign in.** Sign in as each of Ada Admin, Alex Author, Cara
  Clinician and Sam Superadmin in turn. Each lands where they should (Cara on Episodes, Alex on
  Questionnaires, Sam on the platform admin console) and the header shows their name and role.
- **R-02 (S09): the Staff page still works.** As Ada, invite someone, change their access, add a
  second access, and remove it again; each step shows its green line and updates the row.
- **R-03 (S14): the patient's invite still works.** Create an episode, open the captured invite at
  `/qa/messages`, open the link, enter the date of birth, and see the questionnaire.
- **R-04 (S11): the audit log still loads.** As Ada, open **Audit**, filter by **Who** = Cara
  Clinician, press Show, and see her rows.
- **R-05 (S10): the console still works.** As Sam Superadmin, open the platform admin console and
  open a trust.
- **R-06 (S16): the testers' tools still work.** Open `/qa/messages` and `/qa/jobs` and check each
  page loads (they are open locally and must **not** send you to the sign-in page).

## Out of scope — please don't report these

- **Cognito's managed login** (AWS only): locally only the stub sign-in exists. The Cognito fixes in
  this session (a half-finished sign-in, OAuth errors, re-linking an account, the key set) can only
  be checked on AWS and are covered by automated tests.
- **The 12-hour limit** and anything needing a movable clock: automated tests cover it.
- **Tidying old session records** (they are kept, never deleted): that is S64's retention work.
- The look of the warning box, and anything about the pen test or Cognito's paid plan (S72).
