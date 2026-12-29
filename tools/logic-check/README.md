# `make logic-check`: a release never quietly changes a live HQ's result

Plan [C10](../../docs/plans/c10-go-live.md) part 4, session [S66](../../docs/sessions/S66-clinical-logic-releases/brief.md). Requirements OPS-04, NFR-14.

Our clinical logic — the disclosures, the scores, the suggested ASA, the ASA rules and auto-triage —
is code in `packages/clinical`, the same for every HQ. So a release of ours could change what a
hospital's published questionnaire gives, with nobody asking for it. It happened in S39, with the
ASA's "E".

Two things stop that now:

1. **Each published version keeps the logic it was published with.** `questionnaire_versions.logic`
   is stamped at publish from `packages/clinical`'s `CURRENT_LOGIC`, and Go sends that number to the
   evaluate service and to the browser. A change of ours that would alter a result says which
   versions it reaches — `from: 2` for the HQs published from 2 on — through the one helper,
   `logicApplies` in `packages/clinical/src/logicVersion.ts`.
   **The one exception:** a rule of ours found to be **unsafe** says `from: "every"`, and reaches
   every live HQ on the day it is released, without its trust publishing again (Rahul, 29 Dec 2026).
   It is named in the release notes and each trust is told. **For safety only.**
   Nothing already stored is ever rewritten: a result, a validated answer or an ASA grade saved
   before the release stays exactly as it was saved.
2. **This check, before every release.** It runs every published and draft HQ's saved test cases,
   and the shared evaluate fixtures, on the **last release's build** of `packages/clinical` and on
   **this one**, and names every case whose result differs.

```sh
make logic-check                      # this working tree against the last commit
make logic-check AGAINST=v1.4.0       # against the build that is live (a tag, branch or commit)
make logic-check ARGS=--json          # the same, as JSON
make logic-check ARGS=--list          # every case it runs, by name, and nothing else
make logic-check ARGS="--accepted /tmp/try.json"   # another accepted file, leaving the repo's
                                                   # own sign-off record alone
```

It needs the database (`DATABASE_URL`, from `.env`) and changes nothing in it. It exits

- **0** when nothing differs, or every difference is signed off;
- **1** when a difference nobody has signed off is found;
- **2** when it couldn't run at all (no database, no such commit, an unreadable sign-off file).

`make` turns any failed recipe into its own exit **2**, so the target's last line names the script's
own code (`logic-check exited 1 …`). S70's pipeline runs the script itself and reads 0, 1 and 2.

## When it finds a difference

1. **Read it.** The report names the trust, the HQ, its version and status, the Question Set and the
   case, with the lines or the fields that changed.
2. **Decide whether the new result is right.** If it isn't, fix the code: that is what the check is for.
3. **If it is right,** it goes through the **hazard log** and the **clinical safety officer**
   (DCB0129, plan C10 and S68) before anything is released.
4. **Then add it to [accepted.json](accepted.json)**, which is the record that somebody accepted it:

   ```json
   {
     "id": "asa-e-after-the-grade",
     "what": "The emergency E now comes after the grade, as the ASA's own examples write it",
     "safety": false,
     "why": "…at least 20 characters: the release notes and the hazard log quote this line.",
     "acceptedBy": "<the person who signed it off>",
     "date": "2026-12-29",
     "cases": ["Trust A/Full HQ v3 (published)/Health/Diabetic", "Trust B/Short HQ v1 (draft)/*"]
   }
   ```

   - `cases` names the cases exactly as the report prints them; a trailing `*` covers a whole HQ.
   - `safety` is **true only** when one of our own rules was unsafe — the change that reaches every
     live HQ at once. Such a change also gets an entry in `LOGIC_CHANGES` with `from: "every"`.
   - Each `id` is used **once**: two entries with the same id are refused, so neither can sit unread
     behind the other.
   - **A builder or an agent never fills this file in.** It records a person's decision; it is
     Rahul's (and the clinical safety officer's) to write.
5. **Name every accepted difference in the release notes,** and tell each trust whose HQ it reaches.
6. **Delete the entry once that release is out.** The check names **every case name** in the file
   that no longer matches a difference — a whole sign-off, or one name inside an entry whose other
   names still match — so a stale one can't quietly silence a later change to the same case.

## How it works

- **The HQs are in the database and only JavaScript can run a SurveyJS test case** (CLAUDE.md's key
  rule), so Go reads the rows (`apps/api/cmd/logic-cases`, read-only) and
  [logic-check.mjs](logic-check.mjs) runs them.
- **The two builds are bundled separately** (esbuild) and loaded side by side, so each has its own
  copy of `survey-core` and its own property registry and they cannot affect each other. The
  baseline is unpacked with `git archive` into `.logic-check/<commit>/` (gitignored).
- **The inputs are always this working tree's** — the stored HQs, and the fixtures in
  `apps/api/internal/evaluate/testdata` — so only the code differs, which is the whole point.
- [compare.mjs](compare.mjs) holds the rules (what differs, who signed it off, what is printed) as
  pure functions, checked by `compare.test.mjs`, which `make test` runs.
- **A version with no test case at all is checked by nothing**, so the report says how many of those
  there are. An HQ that auto-triages and has no test case is a gap worth filling.

## What it does not cover

- **A change to a dependency.** Both builds are bundled against the **installed** `node_modules`, so
  a release that moves `survey-core` is not compared. Say so in the release notes.
- **Anything with no test case:** an HQ nobody wrote a case for, and any rule the fixtures don't
  exercise.
- **Telling apart two cases with the same name.** A trust may hold two questionnaires called the
  same thing, so two cases can want one name; each later one is run and compared under
  `… #2`, and the last line says which names that happened to. Nothing is dropped, but a sign-off
  in `accepted.json` naming such a case covers every case with that name.
- **Running it in the pipeline** before Training and Production: that is session S70.
