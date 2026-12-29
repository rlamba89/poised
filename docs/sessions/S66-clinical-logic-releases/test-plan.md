# S66 manual test plan: a release never quietly changes a live HQ's result

**Corrected after test report 1 (29 Dec):** T-01 now expects `make`'s own exit **2** with a last
line naming the script's code, and T-12 says to re-open the HQ review first, because the seeded
HQ auto-triages every send.

**What this session built.** Our clinical logic — the disclosures, the scores, the suggested ASA,
the ASA rules and auto-triage — is code, the same for every questionnaire. Until now, improving one
rule changed **every** published HQ the same day, with nobody asking for it. Two things stop that:

1. **Each published version now remembers the logic it was published with** (a plain number, 1
   today). The server sends that number to the service that works out the results and to the
   browser, so every view of one HQ uses the same rules, and a later release of ours can't change
   what a hospital's live HQ gives. *The one exception, for safety only: if one of our own rules
   turns out to be unsafe, the safe rule reaches every live HQ at once.* Nothing already saved is
   ever rewritten.
2. **A release check, `make logic-check`:** it runs every published and draft HQ's saved test cases,
   and the shared fixtures, on the **last release's build** and on **this one**, and names every
   case whose result differs. It fails unless somebody has signed each difference off in
   `tools/logic-check/accepted.json`.

**There is no new screen.** The number travels in the API's own answers, so some cases ask you to
open an API address in a browser tab (you are already signed in, so it answers with JSON).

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
| **Ada Admin** | admin of the whole of Trust A |
| **Bea Author** | super clinician of the whole of Trust B — the other trust |

To change who you are, click **Sign out** (top right), then the next person.

**The command-line cases (T-01…T-05)** are run in a **second terminal** in the repo, leaving
`make dev` running in the first. They only read the database; they change nothing.

**Nothing in this session sends a text or an email.** The captured ones are at
http://localhost:3000/qa/messages if you want to check that.

**Never edit any file in the repo for this plan.** Where a case needs a file, it is written in
`/tmp`, and the case says so.

---

## Command-line cases: the release check

### T-01 — `make logic-check` runs, and names the one difference this session itself makes

1. In the second terminal: `make logic-check`
2. Wait: it reads the HQs from the database and builds our clinical code twice (about half a minute).

**Expected:**
- The first lines say `Clinical logic check (S66): this working tree against HEAD (<a commit>)` and
  how many cases were run on both builds (over 100 on a database that has been used for a while).
- It finds **1 case with a different result: 0 signed off, 1 not**, and the case is
  **`fixture/evaluate`**, with the one field that changed: `logic: (nothing) → 1`.
  *(That difference is S66 itself: a sent questionnaire's stored result now names the logic number.
  It is there only until this work is committed, and it is exactly what the check is for.)*
- It ends saying the difference is **not signed off** and that nothing is released until it has been
  through the hazard log and the clinical safety officer, naming
  `tools/logic-check/accepted.json`.
- The last line says how many published or draft versions hold a test case and how many hold none.
- The very last line says `logic-check exited 1 (1 = a difference nobody has signed off, 2 = it
  couldn't run)`, and `echo $?` right after it prints **2** — the script exits 1, and `make` turns
  any failed recipe into its own 2, which is why that line is there.

### T-02 — it lists every case it runs, by name, with the trust and the HQ

1. `make logic-check ARGS=--list`

**Expected:** a line per case. Most read like
`Trust A/<HQ name> v1 (draft)/About you/Smoker` — the **trust**, the **HQ with its version and
status**, the **Question Set** and the **case's own name** — and the last few are the shared
fixtures (`fixture/evaluate`, `fixture/shown`, `fixture/publish-problems/…`, `fixture/proms/…`).
The closing line counts them and says how many versions hold no test case at all.

### T-03 — a difference that is signed off lets the release through

This tries the sign-off mechanism with a **try-out file in `/tmp`**. It is not a sign-off, and it
does not touch the repo.

1. Make the file:

   ```sh
   cat > /tmp/s66-try.json <<'JSON'
   {
     "accepted": [
       {
         "id": "s66-logic-number-in-the-result",
         "what": "A sent HQ's stored result now names the clinical logic number",
         "safety": false,
         "why": "A try-out while testing S66, to see what a signed-off difference looks like.",
         "acceptedBy": "nobody (a try-out)",
         "date": "2026-12-29",
         "cases": ["fixture/evaluate"]
       }
     ]
   }
   JSON
   ```
2. `make logic-check ARGS="--accepted /tmp/s66-try.json"`

**Expected:** the same difference, now **1 signed off, 0 not**, with a line under it naming who
signed it off, when, its id and what changed. It ends *"Every difference is signed off. Name each
one in the release notes, and tell each trust it reaches."* and `echo $?` prints **0**.

### T-04 — a half-filled sign-off is refused, and says what is missing

1. ```sh
   printf '{"accepted":[{"id":"x","what":"y","safety":false,"cases":["fixture/evaluate"]}]}' > /tmp/s66-bad.json
   ```
2. `make logic-check ARGS="--accepted /tmp/s66-bad.json"`

**Expected:** it refuses before running anything, in one line naming `accepted[0] (x)` and the first
thing missing (a **"why"** of at least 20 characters), then `logic-check exited 2 …`. `echo $?`
prints **2**. Nothing else is printed, and no difference is signed off.

### T-05 — it says so plainly when it can't run

1. `make logic-check AGAINST=not-a-commit`

**Expected:** one line, *"logic-check: there is no commit not-a-commit (AGAINST=<a tag, branch or
commit>)"*, then `logic-check exited 2 …`, and `echo $?` prints **2**.

Also try a sign-off file that isn't there at all,
`make logic-check ARGS="--accepted /tmp/s66-missing.json"`, and one that is half-written,
`printf '{"accepted":[' > /tmp/s66-broken.json`: each is one sentence beginning `logic-check:`
and naming the file, never a bare JavaScript message, and `echo $?` prints **2**.

---

## Browser cases: the number on a live HQ

### T-06 — the service that works out the results says which logic it is

1. Open **http://127.0.0.1:8090/health** in a tab.

**Expected:** `{"ok":true,"evaluator":"…","logic":1}` — the build and the clinical logic number
beside each other.

### T-07 — publishing stamps the number, and a sent HQ's stored result names it

1. Sign in as **Alex Author**. Go to **Questionnaires** at Hospital A1.
2. Open **Demo pre-op HQ**, press **New version**, then **Publish** it (fix nothing: it should
   publish as it is).
3. Sign out, sign in as **Cara Clinician** at Hospital A1. **Episodes → New episode**: add a new
   patient called `MT S66 <the time, e.g. 1432> Logic` with any made-up details, pick a procedure,
   and choose **Demo pre-op HQ** as the questionnaire if you are asked. Create it.
4. Open the new episode. Copy the address: it reads
   `/o/<trust>/h/<hospital>/episodes/<episode>`. Keep those three ids.
5. Open the patient's link: on the episode page use **Copy link** (or open
   http://localhost:3000/qa/messages and use the link in the invite), sign in as the patient with
   their date of birth, answer every question in every Question Set, and press **Send my answers**.
6. Back as **Cara Clinician**, reload the episode: it is **Ready for review** (or wherever the rules
   sent it).
7. In a new tab, open
   `http://localhost:3000/api/o/<trust>/h/<hospital>/episodes/<episode>/hq`

**Expected:** the JSON holds
- `"logic": 1` — the number the HQ's published version was stamped with, and
- `"checks": {"evaluator": "<a build>", "logic": 1}` — what the **stored result** of the send says
  about itself: which build worked it out and with which clinical logic.

(The JSON is long; use your browser's find, or Chrome's JSON view, to look for `"checks"`. It comes
after the Question Sets and answers.)

### T-08 — the patient's own form is given the same number

1. Make a second episode as **Cara Clinician**, as in T-07 (patient `MT S66 <time> Form`).
2. Open the patient's link and **sign in as the patient**, but don't send anything.
3. In the same browser, open
   `http://localhost:3000/api/p/episodes/<the episode id from the patient's address bar>`

**Expected:** the JSON holds `"logic": 1`, beside `"questionnaireName"`, `"chapters"` and
`"answers"`. (The patient's own page must still work normally — that is T-11.)

### T-09 — another trust still can't read it

1. Sign out; sign in as **Bea Author** (Trust B).
2. Open the T-07 address again:
   `http://localhost:3000/api/o/<Trust A>/h/<Hospital A1>/episodes/<episode>/hq`

**Expected:** a refusal — **404** with "not found" wording — and **no** `logic` and no `checks`.
Nothing about Trust A's episode is shown.

### T-10 — signed out, it answers nothing

1. Sign out completely.
2. Open the same `…/episodes/<episode>/hq` address.

**Expected:** a **401** refusal ("Sign in…" wording), with no episode data.

---

## Regression: what earlier sessions built must still work

### T-11 — the patient's journey still works, at phone size (390×844)

1. Resize the window to **390×844**.
2. Open the patient's link for the T-08 episode, sign in with the date of birth, answer one Question
   Set, reload the page, and check the answers came back. Then send the answers.

**Expected:** no layout breaks, no console errors, the answers are kept over the reload, and the
thank-you page appears after sending. Resize back afterwards.

### T-12 — Validate and the POA Summary (S44, S54/S55)

1. The seeded *Demo pre-op HQ* auto-triages every send (its default Low risk rule fires whatever the
   patient answers), so the review is already finished and the Question Sets offer **View**, not
   **Validate**. Sign in as **Alex Author** (a super clinician) first, open the T-07 episode and press
   **Re-open HQ review**, giving a reason.
2. As **Cara Clinician**, open the same episode, open each shown Question Set with **Validate**, and
   complete the review.
3. Open the **POA Summary**, then **Documents → Full POA**, and press **Download PDF**.

**Expected:** validation works as before, Complete review is allowed only once every shown set is
validated, the POA Summary shows the patient's and the clinician's answers, and the PDF downloads
and opens (check the patient's name and the date at the top).

### T-13 — publishing is still refused for the wrong person and the wrong version (S08, S23)

1. Sign in as **Cara Clinician** (a clinician at one hospital) and go to **Questionnaires**.

**Expected:** she cannot publish (no Publish button, or it is refused); the questionnaire's status is
unchanged afterwards.

### T-14 — a PROMs questionnaire, if PROMs are on at the hospital (S57–S59)

*Skip this case if the PROMs panel isn't shown on the episode page — PROMs are off for the trust.*

1. As **Cara Clinician**, open an episode with a **Pathway** card, and fill in and send a baseline
   PROMs questionnaire (or use **Fill in for the patient**).

**Expected:** it sends as before, the Results table shows the score, and nothing on the page mentions
a logic number.

### T-15 — the audit log still records the views (S11, S65)

1. Sign in as **Ada Admin**, open **Audit** at Hospital A1, press **Show**.

**Expected:** your own views of the T-07 episode are listed ("Looked at…"), newest first, as before.

---

## Out of scope — please don't report these

- **No screen shows the logic number.** By design: the number travels in the API's answers so every
  view works it out the same way. Reading it in an API tab (T-07, T-08) is how it is checked.
- **The one difference T-01 finds.** It is this session's own change, and it disappears once the
  work is committed. It is not a bug.
- **`make logic-check` being slow** (about half a minute): it builds our clinical code twice.
- **"11430 versions hold no test case at all"** or similar large numbers: the local database is full
  of leftovers from earlier end-to-end runs.
- **Changing a rule in the code to see the check bite.** That needs a code change, which a tester
  never makes; it is a hand check for Rahul, written up in the build notes.
- Anything about the pipeline running this check before Training or Production: that is session S70.
- Known items already in [pending.md](../../pending.md) (S64's Due-for-deletion spinner, support and
  document templates, and so on).
