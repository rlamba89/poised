# S66: a release never quietly changes a live HQ's result

**Plan:** C10, part 4 ("Changes to our clinical logic", decided by Rahul 27 Oct: both the check and the pinning). **Requirements:** OPS-04, NFR-14.
*Local phase: runs on Rahul's Mac only. Email and SMS are captured, never sent.*

**Depends on:** S62.

**What exists today:**
- The rules for the ASA, scores and auto-triage are code (`packages/clinical`), the same for every HQ. Improve one, and every published HQ changes the same day. It happened in S39 (the "E" rule).
- Each stored result names the build that made it (`form_outputs.evaluator_version`).
- Every HQ can hold test cases (`testCases` in a set and in the version's rules), run in the browser and at Publish.

**Answered 29 Dec ([answers.md](answers.md)):** a published HQ keeps the logic it was published with until the trust publishes again, **except when we find our own rule is unsafe**: then the safe rule applies to every live HQ at once, is named in the release notes and each trust is told. For safety only.

## Build

- **Test-first.** **The logic number:** `questionnaire_versions.logic` is set at publish to `packages/clinical`'s current number (existing versions get 1). Go sends it to the evaluate service and the web app, so every view uses the same one.
- **Nothing is forked today.** The number is there so the next result-changing rule can say "from 2". Keep one small helper and one example test; don't build a plug-in system.
- **The safety exception:** the same small helper must be able to say "for every number" as well as "from 2", with the reason written beside it in the code. An example test covers both. No setting, no switch in the app: a safety fix is a release.
- **What is already stored doesn't change:** a safety fix never rewrites a result or a grade saved before it. The test proves it for `form_outputs`.
- **The release check:** `make logic-check` runs every published and draft HQ's test cases, and the shared fixtures, with the last release's build and with this one, and lists each HQ whose result differs (trust, HQ, case, before, after). It exits non-zero on a difference nobody has signed off (a file in the repo names the ones accepted, by whom and why, and whether each is a **safety** change).
- **Integration:** publish sets the number; a new version of an old HQ gets the new one; an old one keeps its own on send.

## Not in this session

- Running it in the pipeline before Training and Production: S70.
- Trusts being told in the app: the release notes do it, and for a safety change we contact each trust ourselves.

## Manual test focus

1. Change a rule on a branch as the test plan says: `make logic-check` names the HQ, the case and both results.
2. Publish, send, and read the number on the stored result.
