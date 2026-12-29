# S65 manual test plan: Preopsis support can view every trust

**What this session built.** Until now nobody at Preopsis could see a hospital's patient data, so a
reported problem with one episode couldn't be looked at. Now **a platform admin (Preopsis staff) can
open any trust from the console and read everything in it** — the episodes, the answers, the files,
the POA Summary, the settings, the audit log — **and change nothing at all**. A banner says so on
every page, and **every view they make is in that trust's own audit log**, as "Preopsis support",
with the person's name. The trust isn't asked first and isn't messaged.

**Changed after test report 1 (29 Dec):** nothing in the report failed, and no case was wrong. Two
of its exploring notes were fixed, and each has a new case at the end of the list: **T-19** (Sign out
on the screen) and **T-20** (the words over the patient's form).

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
| **Sam Superadmin** | **platform admin, in no trust** — this session is about him |
| **Ada Admin** | admin of the whole of Trust A — the only one who sees Trust A's Audit log |
| **Alex Author** | super clinician of the whole of Trust A |
| **Cara Clinician** | clinician at Hospital A1 only |
| **Bea Author** | super clinician of the whole of Trust B |
| **Max Multi** | clinician at Hospital A2; **admin of the whole of Trust B** |

To change who you are signed in as, click **Sign out** (top right), then the next person.

**The captured texts and emails** are at http://localhost:3000/qa/messages (nothing in this session
should send one).

**Set up one episode to look at** (you need it for most cases). As **Cara Clinician**, at Hospital
A1: **Episodes → New episode**, add a new patient (any made-up name; remember the surname), pick a
procedure, and create it. Then open the episode and add one thing of each kind so there is something
for Sam to read: a **task**, a **comment** in General notes, and (if the hospital takes files) a
**file**. Sign out.

## Test cases

### T-01 — The way in: Open on the console's trust page

1. Sign in as **Sam Superadmin**. You land on the **Platform admin** console (he is in no trust).
2. Click **Trusts**, then **Trust A**.
3. Look at the **Hospitals** table. Each row has **Open**, **Edit** and **Suspend**.
4. Click **Open** on **Hospital A1**.

**Expected:** you are taken to Hospital A1's **Episodes** list, inside the ordinary hospital pages
(the Preopsis header with Questionnaires, Episodes, Settings, Audit…).

### T-02 — The banner, the badge and the way back

1. Carry on from T-01.
2. Read the purple banner at the top of the page.
3. Look at the badge at the top right, beside Sign out.
4. Click **Back to the console** in the banner.

**Expected:**
- the banner says **"Preopsis support: viewing Trust A. You can look but not change anything"**;
- the badge says **Preopsis support** (not "Admin");
- **Back to the console** returns you to Trust A's page in the console;
- the banner is on **every** page you open while in there (check it again on Episodes, on an
  episode, on Settings and on Audit).

### T-02b — The browser console is clean

1. As Sam, with the browser's **console** open (⌥⌘J in Chrome), walk the pages of T-02 and T-03:
   Episodes, an episode, its POA Summary, Settings and Audit.

**Expected:** no red errors. In particular nothing about **"a change in the order of Hooks"** or
invalid HTML. (Two 401s from `/api/me` on the sign-in page are the usual, expected noise.)

### T-03 — Reading an episode, and nothing to change on it

1. As Sam, open Hospital A1 again and click the episode you made in Setup.
2. Read the page from top to bottom.

**Expected:** you can read everything — the patient's details, the Health questionnaire card, the
General notes, Tasks, Observations, Assessments, Files, Information, the Pathway card, the status
history — and **none** of these is offered:
- the **Episode status** dropdown and the Cancel / Re-open / Undo buttons (the card just says
  "Episode status");
- **Send invite** / **Resend invite** on the Patient's invite card (the card itself stays, because
  it is where an invite problem shows);
- **Edit procedure and dates**;
- **Add task**, **Add comment** (General notes), **Add a reading**, **Add assessment**,
  **Add a file**, the "Add a video or leaflet for this patient" box, **Remove** on an information
  item;
- **New episode** on the episodes list.

### T-04 — Reading the answers and the POA Summary

1. As Sam, on the episode, open a Question Set with **Validate**.
2. Go back, then click **POA Summary**.

**Expected:**
- the Question Set opens **read-only**, with a grey line: **"Preopsis support can read these answers
  but not change them."** No **Validate** button, and the questions can't be answered;
- the POA Summary opens and shows everything, with the banner at the top;
- there is **no Print button** on the POA Summary, and no status control;
- **Documents** still opens: pick a template, read the document, and check it says
  **"Preopsis support can read this document but not print or download it."** with no **Print** or
  **Download PDF** buttons.

### T-05 — Downloading a file is allowed

1. As Sam, on the episode, find the file you added in Setup (the **Files** card).
2. Click **Download**.

**Expected:** the file downloads. (Files are part of the data, so support may read them. There is no
Share / Stop sharing / Remove.)

### T-06 — Settings: readable, not saveable

1. As Sam, in Hospital A1, click **Settings**.
2. Read the settings for the trust, then pick a hospital in the dropdown and read those.

**Expected:** every setting is shown with its value, and there is **no "Save the trust's settings"
button** (nor one for the hospital).

### T-07 — The trust's own screens are readable

1. As Sam, in Hospital A1, open in turn: **Questionnaires**, **Procedures**, **Care pathways**,
   **Content library**, **Staff**, **Audit**, and **Due for deletion** (the link at the foot of
   Settings).

**Expected:** each page opens and lists the trust's own things, with the banner. None offers a
change: no **New questionnaire**, no **Add procedure**, no **Add a pathway**, no **Add** in the
content library, no **Invite** / **Change** / **Remove** / **Sign out everywhere** on Staff (each
person's row says **View only**), no **Keep this record** on Due for deletion.

### T-08 — Moving between the trust's hospitals

1. As Sam, in Hospital A1, use the **Hospital** dropdown at the top.

**Expected:** Trust A's hospitals (A1 and A2) are listed under "Trust A", and choosing **Hospital
A2** keeps you in the same section (Episodes stays Episodes) with the banner still there.

### T-09 — A second trust, and a suspended one

1. As Sam, go to the console → **Trusts** → **Trust B** → **Open** on its hospital. Read an episode
   there if there is one (make one as **Max Multi** first if not).
2. Go back to the console, open **Trust A**, and press **Suspend**, confirming it.
3. Now press **Open** on Hospital A1 and read the episode again.
4. Go back to the console and **Re-activate** Trust A. *(Do this: later cases need it active.)*

**Expected:** Trust B reads exactly like Trust A did; and a **suspended** trust can still be opened
and read by support (that is often when support is needed). Trust A's own staff still can't work in
it while it is suspended — check that too: sign in as **Cara Clinician** while it is suspended and
you should be told you have no access.

### T-10 — The exports are refused

1. As Sam, in Hospital A1, open **Audit** and press **Show**.
2. Press **Export CSV**.
3. If PROMs are on for the trust, open **PROMs → Show the report**, fill it in, and press the CSV
   download.

**Expected:** the Audit page lists the rows on screen, but **Export CSV** is refused with
**"Preopsis support can't download exports."** The same for the PROMs report's CSV. (Looking into
one problem doesn't need the whole log.)

### T-11 — The trust sees it in its own audit log

1. Sign out, and sign in as **Ada Admin** (Trust A's admin).
2. Open **Audit**. Type the Setup patient's **surname** in the **Patient** box and press **Show**.
3. Read the **Who** column on the rows from Sam's visit.
4. Clear the Patient box. Open the **Who** dropdown.
5. Choose **Preopsis support** and press **Show**.

**Expected:**
- Sam's reads are there — "Opened an episode", "Opened the answers", "Listed episodes", "Opened an
  episode's files", "Downloaded a file", "Viewed the audit log" and so on;
- the **Who** column reads **"Preopsis support: Sam Superadmin"** with his email under it, so the
  trust can see both that it was Preopsis and who;
- the **Who** dropdown has an option called **Preopsis support**;
- with it chosen, **only** Preopsis's rows are listed — none of Cara's or Ada's.

### T-12 — A refused change is recorded too

Support's pages offer no button that changes anything, so a refusal has to be asked for directly.

1. Sign in as **Sam**, open Hospital A1, and open any episode.
2. In the browser's **console** (⌥⌘J in Chrome), send a change by hand:

   ```js
   await (await fetch(location.pathname.replace("/o/", "/api/o/") + "/notes",
     { method: "POST", headers: { "Content-Type": "application/json" },
       body: JSON.stringify({ text: "support test", revision: 1 }) })).json()
   ```

3. Read what comes back.
4. Sign in as **Ada Admin**, open **Audit**, set **Who = Preopsis support**, press **Show**.

**Expected:**
- the answer is **403** with **"Preopsis support can look but not change anything."**;
- the episode is unchanged (no new comment in its General notes);
- Ada's log has a row **"Preopsis support tried to change something"** with the result **403**, so
  the trust can see that Preopsis tried something and was stopped.

If your tools can't run script in the page, mark this **Blocked** — an automated test covers it.
Also check, as part of T-10, that the refused **Export CSV** is in the log as
"Exported the audit log" with **403**.

### T-13 — Ada's export still names Preopsis support

1. Still as Ada, with **Who = Preopsis support**, press **Export CSV** and open the file.

**Expected:** it downloads (Ada is the trust's admin, so she may), and its **Who** column says
**"Preopsis support: Sam Superadmin"**.

### T-14 — A read changes nothing: the patient's form is as it was

1. Sign in as **Cara Clinician** and make a **new** episode for a **new** patient (a new surname).
   **Do not open "Fill in for the patient".** Sign out.
2. Sign in as **Sam Superadmin**, open that hospital, open the new episode, and press
   **View the patient's form** on the **Patient's invite** card (where staff see "Fill in for the
   patient"). Read the form, **without typing anything**, and go back. Sign out.
3. Sign in as **Cara Clinician** and open **Fill in for the patient** on the same episode.

**Expected:** the **Patient's invite** card is still shown to Sam (it is where an invite problem
shows), but with **no Send invite / Resend invite** button; Sam sees the patient's form **empty**
(nothing is filled in for him); and when Cara opens it the pre-fill behaves exactly as it always does — the "Please check" card on a set with
answers copied from an earlier HQ, if there is one, or an empty form. Sam's visit must not have used
the pre-fill up, and must not have changed anything the patient would see.

### T-15 — Max gains nothing

1. Sign in as **Max Multi** (clinician at Hospital A2; admin of the whole of Trust B).
2. Open Hospital A2's episodes — his ordinary pages.
3. In the address bar, replace the hospital with **Hospital A1's** id (copy it from a URL you used
   as Sam earlier), e.g. `/o/<trust A>/h/<hospital A1>/episodes`.

**Expected:** no banner anywhere (he is not Preopsis), his badge says his real role, and Hospital A1
says **"You don't have access to this hospital"**. Being an admin of another trust gives him nothing
at Trust A.

### T-16 — A member who is also a platform admin keeps their role

*(Only if you can add one: skip it otherwise and say so.)* There is no seeded person who is both, so
this is covered by the automated tests. If you want to try it, it needs a database change, which is
out of a tester's scope.

### T-17 — Reload, deep links and the back button

1. As **Sam**, open Hospital A1's episode page.
2. **Reload** the page (⌘R).
3. Copy the episode's URL, open a new tab and paste it.
4. Press the browser's **back** button a few times, then forward.

**Expected:** every time, the page loads with the banner and the read-only behaviour — nothing
flickers into an editable state, and the back button never leaves you on a page without the banner
that still shows Trust A's data.

### T-18 — A made-up address

1. As **Sam**, put a made-up trust id in the address: `/o/00000000-0000-0000-0000-000000000000/h/<any>/episodes`.
2. Then a real trust with a made-up hospital id.
3. Then **Trust A's** id with **Trust B's hospital** id.

**Expected:** all three say **"You don't have access to this hospital"**. Support is not a way to
guess at ids.

### T-19 — Sign out is on the screen (fixed after report 1, finding 1)

1. As **Sam**, open Hospital A1 from the console, with the browser window at its ordinary width
   (1440 px or narrower; try 1280 px too).
2. Look at the right-hand end of the top bar, without scrolling anything.

**Expected:** the user's name, the **PREOPSIS SUPPORT** badge and **Sign out** are all on the
screen, whole, at every width tried; the nav links scroll under them when there isn't room for
everything. Check the same as **Ada Admin** (badge ADMIN): her header is unchanged.

### T-20 — The patient's form says support is reading it (fixed after report 1, finding 3)

1. As **Sam**, open an episode whose HQ hasn't been sent, then **View the patient's form**.
2. Read the card at the top of the form.

**Expected:** a grape card, "Preopsis support can read <patient>'s health questionnaire but not
change it. Nothing typed here is saved." — **not** "You're filling in …". (The boxes are still
typeable: that is on purpose for now, and nothing typed is ever stored.) Then as **Cara Clinician**
open the same form by **Fill in for the patient**: her card is the blue "You're filling in …" one,
word for word as before.

## Regression (earlier sessions)

### R-01 — A clinician's ordinary day (S08, S13, S20)

As **Cara Clinician**: open Episodes, open an episode, add a **task**, add a **comment**, and change
the **status**. All of it must work exactly as before — no banner, no "View only".

### R-02 — The trust's admin still runs the trust (S09, S10, S11)

As **Ada Admin**: **Staff** (Invite, Change, Remove are all offered), **Settings** (Save works),
**Audit** (Show and Export CSV work).

### R-03 — The console still works (S10, S33)

As **Sam Superadmin**: in the console, **Edit** a hospital's details and save; **Suspend** and
**Re-activate** a hospital; add an item to Preopsis's **Content library**. All as before.

### R-04 — The patient's side (S14, S15)

Invite a patient from a new episode, open the link from `/qa/messages`, enter the date of birth, and
answer one Question Set. Unchanged.

### R-05 — Validate and the POA Summary (S04, S05)

As **Cara Clinician**, on an episode whose patient has sent their answers: **Validate** a Question
Set, change one answer, then open the **POA Summary** and press **Print**. All as before.

### R-06 — Due for deletion (S64)

As **Ada Admin**: Settings → **See what's due for deletion**, press **Show**, tick **Show every
archived episode**, and **Keep this record** with a reason on one row. As before.

## Out of scope — please don't report these

- Anything about a **time limit, a reason, the trust's approval or telling the trust** when support
  opens a trust: Rahul decided on 29 Dec that there are none, and restrictions can come later.
- The **console's own pages** (trusts, hospitals, opt-ins, licences, Preopsis's content and
  templates): S10 and S33 built those and nothing changed in them but the new **Open** button.
- **Direct database access** for engineers: that is a runbook in S71.
- The **contract's and the DPIA's wording** saying Preopsis staff can view a trust's data: S68.
- The exact **words of an audit action** that existed before this session.
- The known phone-width and print-dialog limits of the tester's tools: say "Blocked" and move on.
