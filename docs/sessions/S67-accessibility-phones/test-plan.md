# S67 manual test plan: accessibility, phones and browsers

**Changed after test report 1 (round 2).** Two failures were fixed and two cases were wrong:

- **F1 — a list row can now be opened with the keyboard.** The patient's name in the **Episodes**
  list, the name in the **Questionnaires** list and the date in a patient's own episode list are
  real links: Tab reaches them, Enter opens them. Clicking anywhere in the row still works.
  **New case T-27.**
- **F2 — the orange "Patient answered: …" line on Validate is darker** (it missed AA by half a
  point). Three more hand-written colours were darkened with it: the "Changed by patient" mark, the
  "No notes" line in a Clinical Summary and a video's "this link no longer works" line. **T-08.**
- **A form that opens inside the page now takes the focus**: Add task, Add comment, the status
  form's first box, and New template on the Templates page. **New case T-28**, and it is why Tab
  after choosing a status no longer lands on "Cancel episode".
- **T-02 asked for an error summary at the top of a Question Set. There is none, and none was
  built** — each unanswered question gets its own spoken message and the focus moves to the first
  one. The case now says that.
- **T-16's bulleted branch needs a rule that gives an ASA grade.** With the seeded HQ only the "no
  answer gives a grade" wording can appear; that is correct, not a fault.
- **The accessibility statement** now says the staff top bar scrolls sideways in a narrow window
  instead of reflowing (report 1 found it at 200 %), so **T-21** should find the statement honest
  about it.

**What this session built.**

1. **Accessibility (WCAG 2.2 AA).** The patient's pages and the clinical pages now pass an automatic
   check (axe-core) that runs inside the end-to-end journeys on every page a patient or a clinician
   sees. Fixing what it found changed colours and labels **everywhere**: every small grey line, every
   coloured word, every light badge and alert, every outline and filled button is darker; every link
   inside a paragraph is underlined; every window's close cross and every page arrow has a name; and
   four buttons on the **Staff** page were relabelled. **Most of your job is to check that none of
   that broke anything, and that the app can be used with the keyboard alone.**
2. **Plain names for patients.** A patient is never shown "EQ-5D-5L", "Oxford Hip Score" or "Oxford
   Knee Score" any more: they read **"Your health today"**, **"Your hip"** and **"Your knee"**. Staff
   still see the official names everywhere — the episode's Pathway card, documents, the PROMs report
   and its CSV.
3. **Five leftovers from S62's walkthrough:** the POA Summary's first tab, the pathway editor's
   "Counted from" box, the gap under a PDF's title, what the auto-triage card says, and a warning
   when a patient is admitted long before the planned date.
4. **Firefox** joins the browsers the journeys run in (automatic only; nothing for you to do).
5. **An accessibility statement**, written as a draft in the repo. Nothing in the app shows it.

## Setup

In **your own terminal**, from the repo:

```sh
docker compose up -d db
make migrate seed
make dev          # leave it running: the API on :8080, the web app on :3000, evaluate on :8090
```

Open **http://localhost:3000** and sign in with the stub login.

| Who | What they are |
| --- | --- |
| **Alex Author** | super clinician of the whole of Trust A — publishes questionnaires |
| **Cara Clinician** | clinician at Hospital A1 only — makes episodes, validates |
| **Ada Admin** | admin of the whole of Trust A — Staff, Settings, Audit, Due for deletion |
| **Sam Superadmin** | the platform admin — the console, and the opt-ins each hospital has |

To change who you are, click **Sign out** (top right), then the next person.

Tools you will need:
- the captured texts and emails: **http://localhost:3000/qa/messages**
- the scheduled jobs: **http://localhost:3000/qa/jobs**

**If a sign-in link is refused** with "There have been too many requests from this network" (only 10
an hour are allowed), clear the count and carry on — it is a limit, not a fault, and not something to
report:

```sh
curl -X DELETE http://localhost:3000/api/qa/rate-limits
```

**Nothing in this session sends a real text or email.** **Never edit a file in the repo for this
plan.**

### PROMs have to be switched on for T-10…T-14

PROMs are **off** for Trust A on a freshly seeded database. As **Sam Superadmin**, open
**/admin/trusts** → **Trust A**, and switch on, **for Hospital A1**: **PROMs**, **EQ-5D-5L** and
**Oxford Hip Score**. Leave them on for the rest of the plan. If you can't, say so and skip
T-10…T-14 — they are the only cases that need them.

---

## A. Can it be used with the keyboard alone?

These are the heart of the session. Use **Tab** to move forwards, **Shift+Tab** back, **Enter** or
**Space** to press, the **arrow keys** inside a radio group or a dropdown, and **Escape** to close a
window. **Do not touch the mouse during a case** — if you have to, that is a failure, and say where.

### T-01 — The patient's whole questionnaire, keyboard only

1. As **Cara Clinician**, make an episode (Episodes → New episode) for a new made-up patient with a
   mobile and an email; pick **Knee arthroscopy** and the **Demo pre-op HQ**.
2. Open **/qa/messages**, find the invite, and open the patient's `/i/<token>` link in a new tab.
3. From the address bar, press **Tab** until something on the page has focus.
   - **Expected:** you can always see where the focus is — a visible ring or outline round the thing
     that has it. Say so if at any point you cannot tell.
4. Reach **Continue** with Tab and press **Enter**.
5. Fill in **Day**, **Month** and **Year** with the patient's date of birth, moving between them with
   Tab only, and press **Continue** with Enter.
6. Tab to the first Question Set's **Start** button and press Enter.
7. Answer every question using Tab to reach each one and the **arrow keys** to choose an option.
8. Reach **Next**, then **Finish this section**, with Tab and Enter.
9. Do the same for every remaining Question Set, then reach **Send my answers** and press Enter.
10. In the window that opens, press **Enter** on **Send my answers**.

**Expected:** every step above is possible with the keyboard alone; the focus is always visible; the
thank-you page appears. **Report any control you could not reach, or reach but not press.**

### T-02 — An error is read out, and the focus goes to it

1. Open the patient's link again (or a new episode's) and reach a Question Set.
2. Without answering anything, press **Next** (keyboard).
3. **Expected:** a message appears on each unanswered question ("Response required."), each read
   out as an alert, and the focus moves straight onto the first unanswered question. There is no
   summary at the top of the page, and none is meant to be there. Say exactly where the focus goes.
4. On the date-of-birth step, type a wrong year and press **Continue**.
5. **Expected:** the refusal appears as a message on the page (not only a colour change), and it is
   in the tab order or announced. Note whether Tab reaches it.

### T-03 — The clinician's work, keyboard only

As **Cara Clinician**, on a sent episode (use the one from T-01, or let the API set one up by
following T-05's episode):

1. From **Episodes**, reach the episode's link with Tab — it is the **patient's name**, now a link —
   and open it with Enter.
2. Reach **Validate** on the first Question Set and press Enter.
3. Change one answer with the arrow keys, reach **Next**, then **Validate**, and press each with
   Enter.
4. Back on the episode, reach **POA Summary** and open it.
5. On the POA Summary, move between the two tabs with the **left and right arrow keys** (not Tab).
6. Reach the **Episode status** dropdown with Tab, open it with Enter or the down arrow, choose
   **POA complete** with the arrow keys and Enter, then fill in the form and press **Change status**
   — all with the keyboard.
7. Reach **Add comment** in General notes, type a comment and save it.

**Expected:** every step is possible with the keyboard alone, and the focus is always visible.

### T-04 — Escape closes a window, and the focus comes back

1. On an episode page, open **Documents** (keyboard), then press **Escape**.
2. Open the **Send your answers?** window on the patient's form, then press **Escape**.
3. **Expected:** each closes, and the focus returns to the button that opened it, not to the top of
   the page. Note where it actually goes.
4. In any window with a close cross (×), Tab to it.
5. **Expected:** it is reachable and has a name — in Chrome's accessibility view it reads
   **"Close"**, not just "button". If you cannot see the name, say so and move on.

---

## B. Small screens and big text

### T-05 — The patient's pages at 320 px

1. Make the browser window **320 pixels wide** (the narrowest the standard asks for).
2. Open the patient's invite link and go all the way through: Continue, the date of birth, the
   sections list, one open Question Set, Send, the thank-you page.
3. On **every** one of those screens:
   - **Expected:** nothing is cut off, no text runs under anything else, and there is **no sideways
     scrolling** — you never have to scroll left and right to read a line.
4. Open **/signin**, ask for a link by email, open the link from **/qa/messages**, confirm the date
   of birth and look at **/home** at 320 px, including the **Information** and **Files** buttons on
   the card.

**Expected:** the same. Report any screen that scrolls sideways or cuts something off, with its name.

### T-06 — 200 % zoom

1. Back at a normal window size, set the browser's zoom to **200 %** (Chrome: ⌘ + the `+` key, or
   the zoom control in the menu).
2. Look at: the patient's sections list, one open Question Set, the clinician's **Episodes** list,
   an **episode page**, **Validate** and the **POA Summary**.
3. **Expected:** everything is still readable and usable, nothing is cut off, and nothing needs
   sideways scrolling to read a line of text. Buttons and links can still be pressed.
4. Put the zoom back to 100 %.

If Chrome's zoom can't be set from where you are, say so and mark this **Blocked** — Rahul checks it
by hand.

### T-07 — The patient's pages on a phone (390×844)

Repeat T-05's walk at **390×844**, the size the patient's own journeys use.

**Expected:** as before, plus: the badges on the section cards ("Complete", "In progress", "Please
check", "Optional") are **not cut short**, and the grey lines under each card are easy to read.

---

## C. Colours and labels after the accessibility fixes

### T-08 — Nothing lost its meaning

Walk through these and check the words are still readable and still mean what they did:

1. An **episode page** with a red **Not responding** or flag badge, and the **Tasks**, **Observations**,
   **Assessments** and **Files** cards.
2. **Validate**: the orange "Patient answered: Yes" line under a changed answer (darkened after
   report 1: it should now read comfortably against its pale band).
3. The **POA Summary**: the ASA section, the "Changed by clinician" marks.
4. **Settings** (Ada Admin): the help text under each setting, and the link **See what's due for
   deletion**.
5. The **Audit** page (Ada Admin): the filters and the table.

**Expected:** every grey line, coloured word and badge is dark enough to read comfortably. **A link
inside a sentence is underlined** (for example "Settings" in the Due for deletion page's note, and
"See what's due for deletion" in Settings). Report anything that now looks wrong, unreadable, or
where a link is underlined that clearly should not be.

### T-09 — The Staff page's buttons still do what they say

As **Ada Admin**, open **Staff**.

1. **Expected:** each row still has **Add access**, **Sign out everywhere** (for an active person),
   **Remove from trust**, and per access line **Change** and **Remove**.
2. Press **Add access** on Cara Clinician: the form opens and says "Give Cara Clinician more access".
3. Press **Back**/cancel, then **Sign out everywhere** on Cara: the confirmation names her.
4. **Expected:** both work exactly as before. (Only the hidden name each button carries for a screen
   reader changed, so that it begins with the words printed on it.)

---

## D. Plain names for patients (PROMs)

**Needs the opt-ins from Setup.**

### T-10 — The patient never reads "EQ-5D-5L"

1. As **Cara Clinician**, make an episode for a new made-up patient with the procedure **Total hip
   replacement** (its care pathway asks EQ-5D-5L and the Oxford Hip Score with the HQ).
2. Open the patient's invite link (phone size, 390×844).
3. **Expected:** under **A few more questions** the two extra sections read **"Your health today"**
   and **"Your hip"**. The words "EQ-5D-5L", "Oxford" and "Score" appear **nowhere** on the page.
4. Open **"Your hip"**.
5. **Expected:** the heading at the top of the open section reads **"Your hip"**, not "Oxford Hip
   Score". The questions themselves are unchanged.
6. Answer every question in both extra sections and the HQ's own, and **Send**.
7. **Expected:** the thank-you page appears and says nothing about "EQ-5D-5L".
8. Sign in again at **/signin** with the patient's email and open **/home**.
9. **Expected:** the episode's card lists **"Your health today"** and **"Your hip"**; neither
   official name appears.

### T-11 — Staff still see the official names

As **Cara Clinician**, open the same episode.

1. **Expected:** the **Pathway** card names **EQ-5D-5L** and **Oxford Hip Score**, with their
   results.
2. Open the **POA Summary** and then **Documents**.
   **Expected:** official names there too (where a PROMs block is shown at all).
3. As **Ada Admin**, open **PROMs** → **Show the report**, pick **Total hip replacement** and a date
   range that covers today, and also **Download CSV**.
   **Expected:** the official names, never "Your hip".

### T-12 — Filling a PROMs questionnaire in for the patient

1. As **Cara Clinician**, on a **new** episode for **Total hip replacement** whose HQ has **not**
   been sent, open the **Pathway** card and press **Fill in for the patient** on EQ-5D-5L (if the
   button isn't there, make the episode's HQ sent first and use the card on the patient's home
   instead; say what you did).
2. **Expected:** the blue banner at the top — which is addressed to **you**, not the patient — says
   "You're filling in &lt;name&gt;'s **EQ-5D-5L** for them." with the **official** name.
3. **Expected:** the form itself, including the heading and the section, reads **"Your health
   today"**.

### T-13 — A trust's own check-in keeps its own name

1. As **Alex Author**, open **Questionnaires** and press **New check-in**. Call it
   **"Six-week check-in"**, add one Question Set with one Yes/No question, and publish it.
2. **Expected:** nothing about it is renamed anywhere — the list, the editor and (if you add it to a
   pathway) the step all say "Six-week check-in".

### T-14 — The patient's follow-up message names no questionnaire

1. As **Ada Admin**, nothing to change. As **Cara Clinician**, take an episode for **Total hip
   replacement** through to **Discharged** (you may need to validate the HQ and complete the review
   first; use today's date).
2. Open **/qa/jobs** and run the jobs **as of** a date about 190 days after the discharge date.
3. Open **/qa/messages** and read the follow-up text and email.
4. **Expected:** they name **no** questionnaire at all — neither "EQ-5D-5L" nor "Your health today" —
   and they point at the sign-in page.

---

## E. S62's five leftovers

### T-15 — The POA Summary's first tab

1. As **Cara Clinician**, make an episode on the seeded **Demo pre-op HQ** and have the patient (or
   yourself, with Fill in for the patient) send it. The seeded HQ's rules **auto-triage** a low-risk
   patient, so the episode moves on with nobody validating anything.
2. Open the **POA Summary**.
3. **Expected:** the first tab reads **"Clinician's summary"**, not "Validated summary", because
   nobody has validated anything. The second is still **"Patient answers"**.
4. Now re-open the HQ review (**Re-open**), validate one Question Set, and come back to the POA
   Summary.
5. **Expected:** the first tab now reads **"Validated summary"**.
6. Reload the page and use the browser's **Back** button between the tabs.
   **Expected:** the name is whatever the state says, every time.

### T-16 — The auto-triage card says what the patient answered

On the auto-triaged episode from T-15 (before you re-opened it, or make another):

1. **Expected:** the green/grey **Auto-triaged by the rule "…"** card still names the rule, when it
   moved and that nobody validated it, **and underneath** a line beginning **"From the patient's own
   answers: Suggested ASA …"** with a bulleted list of the answers behind it — or, where no answer
   gives a grade, **"No answer of the patient's gives an ASA grade."**
2. Check that what it lists matches the **Suggested ASA** line on the **Health questionnaire** card
   lower down the same page.

**Note:** with the seeded Demo pre-op HQ no answer of the patient's gives a grade, so the second
wording is the only one you can reach. That is correct. Don't report the missing list.

### T-17 — The pathway editor's "Counted from" box

As **Alex Author** (or Ada Admin), open **Care pathways** and edit one (or add a step).

1. Add a **Questionnaire** step.
2. **Expected:** the **Counted from** box reads **"With the HQ"** in full — not cut off mid-word —
   and the line under the card still says "with the HQ".
3. Open the box: the other options are "listing", "the POA date", "the operation", "discharge", each
   shown in full.
4. On a **Task**, **Information** or **Message** step, open the same box.
   **Expected:** "With the HQ" is **not** offered (only a questionnaire can be asked with the HQ).

### T-18 — The gap under a PDF's title

1. As **Cara Clinician**, on a reviewed episode, open **Documents** → **Anaesthetist summary** (its
   title has a "y" with a tail). **Trust A has templates of its own, so its hospitals are not offered
   Preopsis's three**: do this at **Hospital B1** (Trust B), which has none (report 1 did). Any
   template whose name has a tailed letter will do.
2. Press **Download PDF** and open the file.
3. **Expected:** the horizontal rule under the title **does not touch** the tail of the "y" — there is
   clear daylight between them.
4. Press **Print** and look at the same thing in the tab that opens.

If you cannot open a downloaded PDF from where you are, mark this **Blocked** — Rahul checks it by
hand.

### T-19 — A warning when a patient is admitted long before the planned date

1. As **Cara Clinician**, on an episode whose review is complete, set the **planned procedure date**
   to about **three months from today** (Edit procedure and dates, if it is still offered; otherwise
   make a new episode with that planned date).
2. Take the episode to **Ready for admission**, then choose **Admitted** and leave the admission date
   as **today**.
3. **Expected:** an amber line appears beside the date: **"That is &lt;N&gt; days before the planned
   procedure date. Check the admission date."**
4. Change the admission date to a week before the planned date.
   **Expected:** the warning **goes**.
5. Put it back to today and press **Change status** anyway.
   **Expected:** it is **only a warning** — the move goes through, and the episode becomes Admitted.
6. Do the same on a **Discharged** move.
   **Expected:** **no** such warning there (it is about admission only).

---

### T-27 — A list row opens with the keyboard (report 1, F1)

As **Cara Clinician**, with the mouse untouched from step 2 on:

1. Open **Episodes**.
2. Press **Tab** until the focus is on the first row's **patient name**, then press **Enter**.
3. **Expected:** the episode opens. The focus ring is visible on the name on the way.
4. Press the browser's **Back**, once. **Expected:** you are on the list again (one press, not two).
5. Click the patient's name with the mouse. **Expected:** the same episode opens; Back once returns.
6. Open a patient's record (**Episodes → an episode → the patient's name at the top**, or
   `…/patients/…`). Tab to the **date** in their episode list and press Enter. **Expected:** that
   episode opens.
7. Open **Questionnaires**. Tab to the first row's **name** and press Enter. **Expected:** it opens.
8. Also check the rest of the row still works with the mouse: the **⋮** menu at the end of a
   questionnaire row (View / Edit / Delete) opens its menu and **not** the questionnaire.

### T-28 — A form that opens in the page takes the focus

As **Cara Clinician**, on any episode:

1. Press **Add task**. **Expected:** the cursor is already in the **Task** box — type without
   touching the mouse, then press **Back**.
2. Press **Add comment**. **Expected:** the cursor is already in the comment box.
3. Choose a status in **Episode status** (for example **On hold**). **Expected:** the form opens
   **and** the cursor is in its first box (the **Reason** box, or the date box where it asks for a
   date). Press **Tab**: it should move inside the form, not out to **Cancel episode**.
4. As **Ada Admin**, open **Templates → New template**. **Expected:** the cursor is in the **Name**
   box.

---

## F. A screen reader

### T-20 — VoiceOver on the patient's form

If you can turn VoiceOver on (⌘ + F5 on a Mac) and drive it, do this; otherwise mark it **Blocked**
and Rahul will.

1. Turn VoiceOver on and open the patient's invite link.
2. Move through the page with **VO + right arrow**.
3. **Expected:** every heading, button and question is read out with a sensible name; the Continue
   button is announced as a button; the day/month/year boxes are announced with their own names.
4. Open a Question Set and move to a Yes/No question.
   **Expected:** it is announced as a group of radio buttons with the question's own words, and each
   option by its own words.
5. Press **Next** with nothing answered.
   **Expected:** the error is announced without you going looking for it.
6. Turn VoiceOver off.

---

## G. The accessibility statement

### T-21 — Read it

Open `docs/accessibility-statement.md` in the repo (read it, don't change it).

**Expected:** it says at the top that it is a **draft**, that nothing in the app shows it, and lists
the four things only Rahul can fill in. Report anything in it that is **untrue** about what you have
just tested — for example a promise the app does not keep.

---

## H. Regression (earlier sessions)

### T-22 — The clinician's round still works (S18–S20)

Make an episode, have the patient send it, validate every Question Set, complete the review, change
the status, and add a comment. **Expected:** exactly as before.

### T-23 — Files on an episode (S50, S51)

Add a PDF to an episode as **Hospital only**, then share it with the patient, then remove it with a
reason. **Expected:** as before, including the struck-through removed row.

### T-24 — The audit log and its export (S11, S64)

As **Ada Admin**, open **Audit**, apply a filter, and press **Export CSV**. **Expected:** rows
appear and a CSV downloads.

### T-25 — Due for deletion (S64)

As **Ada Admin**, open **Settings** → **See what's due for deletion**. **Expected:** the page opens,
the note above the list reads sensibly, and the link in it ("Settings") is underlined and works.

### T-26 — Preopsis support (S65)

As **Sam Superadmin**, open **/admin/trusts** → **Trust A** → **Open** on Hospital A1. **Expected:**
the grape **Preopsis support** banner, the way back, and nothing that changes anything (no Add
access, no status change). The name, badge and **Sign out** are still visible at the top right.

---

## Out of scope — don't report these

- **The questionnaire designer** (the editor, its Rules page and the Preview) is **not** held to the
  full WCAG standard this session (Rahul, 29 Dec): it only has to work by keyboard. Don't report its
  colours, badges or screen-reader behaviour. If a control there **cannot be reached or pressed with
  the keyboard at all**, do report that.
- **Firefox** is covered by the automatic journeys. You don't need to open it.
- The **axe-core check itself** runs inside `make e2e`; you don't run it.
- Anything already in [pending.md](../../pending.md) that this session didn't touch — for example
  "No ASA grade" needing a code first, the out-of-range number reported as a missing answer, the
  greyed BMI block with no reason, or Edit procedure's greyed date boxes.
- A **PDF name in Chinese, Japanese, Korean, Arabic or Hindi** printing as "�": a known go-live item
  from S55.
- The exact shade of any colour. Report it only if something is **hard to read** or clearly wrong.
