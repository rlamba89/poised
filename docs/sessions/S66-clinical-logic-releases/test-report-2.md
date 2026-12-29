# S66 manual test report 2 (retest)

**Summary: 14 passed, 0 failed, 0 blocked, 1 skipped (T-14, exactly as the plan allows).**

| | |
| --- | --- |
| When | 29 December 2026, 15:16–15:40 (Europe/London) |
| Commit | `f12f8cf` (`git status` **not** clean: S66's own uncommitted work, as expected for this round — 51 entries) |
| Where | http://localhost:3000, API :8080, evaluate :8090, Postgres in Docker |
| Browser | Claude in Chrome ("Browser 1"); the phone-size case in a real Chromium at exactly 390×844 (see T-11 and the hand checks) |
| Signed in as | Alex Author, Cara Clinician, Bea Author, Ada Admin, and three made-up patients |

**Why a retest.** Report 1 found no failures, but the verification round afterwards changed code —
`tools/logic-check/logic-check.mjs` (the baseline commit is checked before the database is read; a
database that is down is one `logic-check:` sentence), the two Go store sites (`logic.Of` so an old
evaluate build can never store `logic` 0), `Recorder.OldBuild()`, and `compare.mjs`'s `freeKey` for
repeated case names — so **every case in the plan was run again**, not only the regression ones.

**Test data made (all made up):** I published **Demo pre-op HQ v3** as Alex Author, then made three
Cataract-surgery episodes at Hospital A1 on it: `MT S66 1530 Logic` (T-07, T-09, T-10, T-12),
`MT S66 1535 Form` (an episode with no contacts, left as it is) and `MT S66 1537 Phone` (T-11).
On `MT S66 1530 Logic` I re-opened the HQ review once, with a reason, exactly as the corrected
plan's T-12 now says.

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 `make logic-check` names the one difference | **Pass** | 127 cases, 1 difference, `fixture/evaluate`, `logic: (nothing) → 1`, `0 signed off, 1 not`; last line `logic-check exited 1 (1 = …, 2 = …)` and `echo $?` after `make` prints **2**, as the corrected plan says. |
| T-02 `--list` lists every case | **Pass** | 127 lines (`Trust A/<HQ> v1 (draft)/About you/Smoker`), the 9 fixtures last (`fixture/evaluate` … `fixture/proms/oxfordknee`), closing line `127 cases, from 118 published or draft versions; 11650 versions hold no test case at all.` |
| T-03 a signed-off difference lets the release through | **Pass** | `1 signed off, 0 not`, the line naming "nobody (a try-out)", 2026-12-29 and the id, ends "Every difference is signed off…", exit 0. |
| T-04 a half-filled sign-off is refused | **Pass** | `accepted[0] (x): needs a "why" of at least 20 characters: the release notes and the hazard log quote it`, nothing else printed, exit 2. |
| T-05 it says so plainly when it can't run | **Pass** | `logic-check: there is no commit not-a-commit (AGAINST=<a tag, branch or commit>)`; the missing file is `logic-check: the accepted file /tmp/s66-missing.json can't be read: ENOENT…` and the half-written one `logic-check: the accepted file /tmp/s66-broken.json isn't JSON: Unexpected end of JSON input`. All exit 2. **Report 1's note 5 is fixed.** |
| T-06 the evaluate service names its logic | **Pass** | `{"ok":true,"evaluator":"clinical@f12f8cf626b1-dirty","logic":1}`. |
| T-07 publishing stamps it; a sent HQ's result names it | **Pass** | New **v3** published as Alex Author; after the patient sent, the HQ GET holds `"logic": 1` and `"checks": {"evaluator":"clinical@f12f8cf626b1-dirty","logic":1}`. The episode auto-triaged to Ready for admission ("Low risk"), which the plan allows. |
| T-08 the patient's form is given the same number | **Pass** | `/api/p/episodes/{id}` keys: answers, archived, chapters, files, hospital, **logic**, patient, prefill, proms, questionnaireName, revisions, submitted — `logic: 1`. |
| T-09 another trust still can't read it | **Pass** | As Bea Author: **404** `{"error":"Hospital not found."}` both in the address bar and by fetch; no `logic`, no `checks`, nothing about Trust A. |
| T-10 signed out, it answers nothing | **Pass** | **401** `{"error":"Please sign in."}`. |
| T-11 the patient's journey at phone size | **Pass** | 390×844 real Chromium: no horizontal overflow on any screen (`scrollWidth == innerWidth == 390` at the invite, the date-of-birth page, the home, both Question Sets' pages and the thank-you), answers kept over a reload **and** over a brand-new browser session (smoker, 14 units, 171 cm, 88 kg all came back), thank-you page shown, console empty (errors *and* warnings captured). |
| T-12 Validate and the POA Summary | **Pass** | Re-open HQ review as Alex Author (reason recorded) → as Cara: the "look at every page before you validate. Not opened yet: Height and weight." guard fired, all three sets validated, **Complete HQ review** was disabled until the last one was, then Ready for POA. POA Summary shows both tabs; Documents → Full POA → Download PDF gives a 2-page PDF with the patient and date of birth at the top and "Full POA · Generated 29/12/2026, 15:28 by Cara Clinician · Page 1 of 2" at the foot. |
| T-13 publishing refused for the wrong person | **Pass** | As Cara Clinician the HQ opens **V3 · PUBLISHED · READ ONLY** with only Questionnaires and Rules — no New version, no Publish; the publish route itself answers **403** "Only super clinicians and admins of the whole trust can change the trust's questionnaires." The version is unchanged (still v3 published). |
| T-14 a PROMs questionnaire | **Skipped** | PROMs are **off** at Hospital A1 on this database (the episode GET's `promsOn: false`; no Pathway or PROMs panel on the episode page). The plan says to skip in that case. |
| T-15 the audit log still records the views | **Pass** | Newest first: "Viewed the audit log", the patient's own rows for `MT S66 1537 Phone`, Cara's "Opened an episode's …" rows for `MT S66 1530 Logic` and **"Printed or downloaded “Full POA”"**, each with Who, Patient, Hospital and Result. |

## Failures

**None.**

## Found while exploring

- **The verification round's "no database" fix holds.** `DATABASE_URL` pointing at a dead port gives
  exactly one line, `logic-check: the HQs can't be read: … (is the database up? docker compose up -d db)`,
  and nothing else; exit 2. An unknown option is `logic-check: I don't know the option --wibble`, exit 2.
- **`make logic-check ARGS=--json`** prints the same single difference with
  `"about": {base, cases: 127, hqs: 118, withoutCases: 11650, logic: 1, **repeated: []**}` and `"code": 1`.
- **A questionnaire sent before S66 reads back the same number.** An episode whose result was stored
  on **24 December** by an older build answers `"logic": 1` and
  `"checks": {"evaluator": "clinical@ff7927ec2691", "logic": 1}` — the old build's name is kept, with
  the logic number beside it.
- **Confirmed in the database** (only to check what I had seen): every one of the 11,773
  `questionnaire_versions` rows holds `logic = 1`, and **no** `form_outputs` row has a result without
  a logic number (0 of 6,174).
- **Someone else's ids are still refused:** a made-up episode id is 404 `{"error":"Episode not found."}`,
  and Trust B's ids under a Trust A address are 404 `{"error":"Hospital not found."}`.
- **Nothing on any screen mentions a logic number** — the episode page, the Question Set pages, the
  POA Summary, the Full POA document and its PDF, and the patient's own pages all say nothing about it,
  as the plan's "out of scope" says.
- **The back button** out of the POA Summary restores the Rules page correctly; a mid-form reload and
  even a fresh browser session keep the patient's answers and the section's **Complete** state.
- The published HQ's **Rules** page is correctly read-only for a published version ("Read only: this
  version is published. To change its rules, create a new version.").

## Still true from report 1 (not a new failure, for the verifier)

- **Migration 00055 fills `form_outputs.logic = 1` on the results already stored** (report 1's note 6).
  I saw it again: a result stored on 24 December by `clinical@ff7927ec2691` now carries `logic 1`.
  It is clearly deliberate (the migration says so), but it still sits a little oddly beside
  "Nothing already stored is ever rewritten".

## Console and network errors

None. The phone-size journey ran with an empty console (errors *and* warnings captured, plus page
errors); on the staff side every `/api/*` request on the episode and POA pages was 200, and the only
non-2xx anywhere were the ones a case asked for (401, 403, 404).

## Hand checks for Rahul

- **Changing one of our clinical rules to watch the check bite.** A tester never edits code, so the
  only difference `make logic-check` could find here was S66's own. The build notes already list this.
- **The phone-size case was run in a real Chromium window at 390×844**, not in the Claude in Chrome
  window: that window refuses to go narrow (`resize_window` reported 505×844 and `window.innerWidth`
  stayed 1512), the same as report 1. The journey, the reload, the fresh session and the layout were
  all checked at a true 390 px.
- **One of the three Chrome extensions connected to this machine ("Browser 3") cannot reach
  localhost** (`ERR_CONNECTION_REFUSED` on :3000 and :8090 while `curl` works). I switched to
  "Browser 1" and everything worked. Nothing to do with S66, but worth knowing if a later run stalls.

## GIF

`~/Downloads/S66-T07-retest.gif` — the T-07 patient journey (invite link → date of birth → both
Question Sets → Send my answers → thank you). No failure GIFs: nothing failed.
Phone-size screenshots from T-11 are in this session's scratchpad (`t11-home.png`, `t11-set1.png`,
`t11-thanks.png`).
