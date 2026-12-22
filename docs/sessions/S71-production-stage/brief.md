# S71: Production, the restore drill and the runbooks

**Plan:** C10, part 9. **Requirements:** OPS-01, OPS-05, NFR-09, NFR-10.
*AWS phase: runs with Rahul there, never in an automatic run unless Rahul names it. **It waits until a first customer is close** (A-11: nothing costs money while unused).*

**Depends on:** S70.

**Ask Rahul first:**
1. **How much downtime is acceptable if the database fails?** The requirement is back within 4 hours, with at most 15 minutes of work lost.
   - (a) **One database, restored from its backup.** Meets that, if the drill proves it.
   - (b) A standby copy that takes over in a minute or two. Doubles the database's cost.

   **Recommended: (a) for the first customer,** (b) if the contract asks for more.
2. **Who gets the alarm at night?**
   - (a) **You, by email and text; the contract promises working hours only.**
   - (b) A paid on-call service.

   **Recommended: (a).**

## Build

- Production's entry in `countries.py`, empty: no seed, no test users, no captured messages, no dev login (CDK checks each). The first platform admin by hand.
- **The restore drill:** restore to a point in time beside the live one, point Training at it, measure how long and how much was lost; write it down. Then every quarter.
- **Runbooks** (`docs/runbooks/`), each followed once by someone who didn't write it: deploy, roll back, restore, rotate secrets, suspend a trust, a lost admin, an incident or data breach (who to tell and by when), an engineer needing the database.
- A status page or a plain way to tell hospitals about planned work.

## Not in this session

- Real patients: not until S72 and the paperwork below are done.

## Manual test focus

1. The drill, from the runbook only.
2. A roll-back, from the runbook only.
3. Nothing made up is anywhere in Production.
