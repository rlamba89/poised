# S72: the pen test, its fixes, and the go-live check

**Plan:** C10, part 10; C10 is done after it. **Requirements:** NFR-05.
*AWS phase: runs with Rahul there, never in an automatic run unless Rahul names it. **It waits until a first customer is close** (A-11: nothing costs money while unused).*

**Depends on:** S71, and an independent pen tester **booked by Rahul weeks before** (they test Training, which matches Production and holds no real patients).

**Ask Rahul first:** nothing until the report is in. Then: which findings we accept, if any, and why.

## Build

- **Before they start:** our own pass (`/security-review`, dependency and secret scans in the pipeline), so their time goes on what we can't find.
- Decide Cognito's paid Plus plan (compromised passwords, odd sign-ins) with their advice.
- **Fix what they report,** worst first, each with a test that failed before; they re-test.
- **The go-live check:** one page that must be all ticked: the safety file signed, the clinician's checklist done, licences held, DSPT and Cyber Essentials Plus passed, the trust's DPIA and agreement signed, the drill done, no open serious finding.

## Not in this session

- The first trust's own set-up and training.
