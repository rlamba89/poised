# S66: a release never quietly changes a live HQ's result

**Plan:** C10, part 4 ("Changes to our clinical logic", decided by Rahul 27 Oct: both the check and the pinning). **Requirements:** OPS-04, NFR-14.
*Local phase: runs on Rahul's Mac only. Email and SMS are captured, never sent.*

**Depends on:** S62.

**What exists today:**
- The rules for the ASA, scores and auto-triage are code (`packages/clinical`), the same for every HQ. Improve one, and every published HQ changes the same day. It happened in S39 (the "E" rule).
- Each stored result names the build that made it (`form_outputs.evaluator_version`).
- Every HQ can hold test cases (`testCases` in a set and in the version's rules), run in the browser and at Publish.

**Ask Rahul first:**
1. **Something in how we work out a score changes. A trust's live HQ was published before it. What should that HQ do?** You decided it keeps the old way until the trust publishes again. The one exception to settle: **we find our own rule is unsafe.**
   - (a) **We can force the new way on everyone,** named in the release notes and told to each trust.
   - (b) Never: each trust must publish again.

   **Recommended: (a).** Otherwise a known unsafe rule keeps running in a hospital that hasn't got round to it.

## Build

- **Test-first.** **The logic number:** `questionnaire_versions.logic` is set at publish to `packages/clinical`'s current number (existing versions get 1). Go sends it to the evaluate service and the web app, so every view uses the same one.
- **Nothing is forked today.** The number is there so the next result-changing rule can say "from 2". Keep one small helper and one example test; don't build a plug-in system.
- **The release check:** `make logic-check` runs every published and draft HQ's test cases, and the shared fixtures, with the last release's build and with this one, and lists each HQ whose result differs (trust, HQ, case, before, after). It exits non-zero on a difference nobody has signed off (a file in the repo names the ones accepted, by whom and why).
- **Integration:** publish sets the number; a new version of an old HQ gets the new one; an old one keeps its own on send.

## Not in this session

- Running it in the pipeline before Training and Production: S70.
- Trusts being told in the app; the release notes do it.

## Manual test focus

1. Change a rule on a branch as the test plan says: `make logic-check` names the HQ, the case and both results.
2. Publish, send, and read the number on the stored result.
