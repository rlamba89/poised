# S66 manual test report 1

**Summary: 14 passed, 0 failed, 0 blocked, 1 skipped (T-14, exactly as the plan allows).**

| | |
| --- | --- |
| When | 29 December 2026, 13:56–14:20 (Europe/London) |
| Commit | `f12f8cf` (`git status` **not** clean: S66's own uncommitted work, as expected for this round) |
| Where | http://localhost:3000, API :8080, evaluate :8090, Postgres in Docker |
| Browser | Claude in Chrome; the phone-size case in a real Chromium at exactly 390×844 (see T-11) |
| Signed in as | Alex Author, Cara Clinician, Bea Author, Ada Admin, and three made-up patients |

**Test data made (all made up):** patients `MT S66 1356 Logic`, `MT S66 1412 Form`,
`MT S66 1430 Review`, each with a Cataract surgery episode at Hospital A1 on **Demo pre-op HQ v2**,
which I published in T-07. On `MT S66 1430 Review` I re-opened the HQ review once (reason recorded)
so that T-12's Validate path could be reached — see the note under T-12.

---

## Results

| Case | Result | Note |
| --- | --- | --- |
| T-01 `make logic-check` names the one difference | **Pass** | 125 cases, 1 difference, `fixture/evaluate`, `logic: (nothing) → 1`, not signed off. See the exit-code note below. |
| T-02 `--list` lists every case | **Pass** | 128 lines: trust / HQ + version + status / Question Set / case, then the 7 fixtures; closing count `125 cases, from 116 … 11430 hold none`. |
| T-03 a signed-off difference lets the release through | **Pass** | `1 signed off, 0 not`, names who and when, ends "Every difference is signed off…", exit 0. |
| T-04 a half-filled sign-off is refused | **Pass** | `accepted[0] (x): needs a "why" of at least 20 characters…`, nothing else printed, exit 2. |
| T-05 it says so plainly when it can't run | **Pass** | `logic-check: there is no commit not-a-commit (AGAINST=<a tag, branch or commit>)`, exit 2. |
| T-06 the evaluate service names its logic | **Pass** | `{"ok":true,"evaluator":"clinical@f12f8cf626b1-dirty","logic":1}`. |
| T-07 publishing stamps it; a sent HQ's result names it | **Pass** | New v2 published; the HQ GET holds `"logic": 1` and `"checks": {"evaluator":"clinical@f12f8cf626b1-dirty","logic":1}`. |
| T-08 the patient's form is given the same number | **Pass** | `/api/p/episodes/{id}` holds `"logic": 1` beside `questionnaireName`, `chapters`, `answers`. |
| T-09 another trust still can't read it | **Pass** | As Bea Author: **404** `{"error":"Hospital not found."}`, no `logic`, no `checks`, nothing about Trust A. |
| T-10 signed out, it answers nothing | **Pass** | **401** `{"error":"Please sign in."}`. |
| T-11 the patient's journey at phone size | **Pass** | 390×844: no horizontal overflow on any screen, answers kept over a reload *and* over a fresh session, thank-you page shown, no console errors. |
| T-12 Validate and the POA Summary | **Pass** | Validate, the "look at every page first" guard, Complete review only once all three sets are validated, POA Summary, Documents → Full POA → PDF (3 pages, patient and date at the top, "Page 1 of 2" footer). One route note below. |
| T-13 publishing refused for the wrong person | **Pass** | As Cara Clinician the HQ opens **v2 · PUBLISHED · READ ONLY** with only a Rules button: no New version, no Publish. Version unchanged afterwards. |
| T-14 a PROMs questionnaire | **Skipped** | PROMs are **off** for Trust A on this database (`/api/me` → `promsOn: false`, the episode GET → `promsOn: false`), so there is no PROMs panel. The plan says to skip in that case. |
| T-15 the audit log still records the views | **Pass** | Newest first, "Opened an episode", "Opened the answers", "Printed or downloaded “Full POA”", "Viewed the audit log", with Hospital and Result. |

## Failures

**None.**

## Notes worth the builder's eye (none is a failure)

1. **T-01's exit code is 2 through `make`, not 1.** The plan says `echo $?` prints **1** after
   `make logic-check`. The **script** does exit 1 (`node tools/logic-check/logic-check.mjs` → 1),
   but GNU make turns any recipe failure into its own exit **2**, so through `make` an unsigned
   difference (1) and a refusal to run (2) are indistinguishable. Either the plan's wording or the
   Makefile wants a line. Behaviour itself is right.
2. **T-12's Validate can only be reached after re-opening the review.** With the seeded
   *Demo pre-op HQ* nothing gives an ASA grade or a flag, so the default "Low risk" rule
   auto-triages every send straight to **Ready for admission** and the review is already finished:
   the Question Sets offer **View**, not **Validate**, and the set page says *"This HQ was
   auto-triaged and the review has finished… A super clinician can re-open the review."* I tried
   three different sets of patient answers (including smoker, 30 units, BMI 37.6, Yes to every
   anaesthetic question) and every one auto-triaged. To test T-12 I signed in as Alex Author and
   used **Re-open HQ review**; from there everything behaved as the plan expects. The plan's T-12
   would read better with that step in it.
3. **A sign-off may name a case that has no difference, and nothing says so.** A file naming
   `["fixture/shown","fixture/evaluate"]` passes with no remark about `fixture/shown` having no
   difference, so a stale sign-off can sit in `accepted.json` for ever unnoticed.
4. **Two `accepted` entries with the same `id` are allowed**; the first one silently wins.
5. **A broken or missing `--accepted` file prints a bare JavaScript message** —
   `Unexpected end of JSON input`, `ENOENT: no such file or directory, open '/tmp/…'` — without the
   `logic-check:` prefix and without naming what it was reading, unlike T-04's and T-05's wording.
   Exit 2 in both cases, so only the words are off.
6. **Migration 00055 does fill in `form_outputs.logic = 1` on the results already stored** (6060
   rows here). The migration's own comment says so and it is clearly deliberate, but it sits a
   little oddly beside "Nothing already stored is ever rewritten"; the verifier may want to say so
   in the notes.

## Found while exploring

- **Nothing on any screen shows the logic number** — I searched the POA Summary's rendered text for
  "logic" and found none, as the plan's "out of scope" section says.
- **Odd input:** the Audit page's Patient filter with leading spaces, an emoji, `' OR 1=1 --` and 60
  accented letters is refused cleanly with *"The patient search is too long."* and the refusal is
  itself recorded in the audit log as **REFUSED (400)**.
- **A made-up episode id** on the HQ route is **404** `{"error":"Episode not found."}` and is logged
  as **REFUSED (404)**. Trust B's id under Ada Admin is **404**.
- **The back button** out of a filtered audit URL restores the unfiltered page correctly.
- **Reloading mid-form**, and even signing in again in a brand-new browser, kept the patient's
  answers and the "IN PROGRESS" state.
- `make logic-check ARGS=--list` and a `--accepted` run both exit 0 and agree on the counts.
- An unknown option is refused: `logic-check: I don't know the option --wibble`, exit 2.

## Console and network errors

None seen. The patient journey at 390×844 ran with an empty console (errors *and* warnings
captured) and no unexpected 4xx/5xx; the only non-2xx responses anywhere were the ones a case asked
for (401, 404, 400).

## Hand checks for Rahul

- **Changing one of our clinical rules to watch the check bite.** A tester never edits code, so the
  only difference `make logic-check` could find here was S66's own. The build notes already list
  this as a hand check.
- **The phone-size case was run in a real Chromium window at 390×844** rather than in the Claude in
  Chrome window, because that window is full-screen on this machine and refused every resize
  (`resize_window` reported 500×844 but `window.innerWidth` stayed 2560). The journey, the reload
  and the layout were all checked at a true 390 px; if you want it re-checked in your own Chrome,
  that is a two-minute look.

## GIF

`~/Downloads/S66-T07.gif` — the T-07 patient journey (invite link → date of birth → both Question
Sets → Send my answers → thank you). No failure GIFs: nothing failed.
