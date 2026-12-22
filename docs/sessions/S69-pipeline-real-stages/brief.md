# S69: a pipeline safe enough for real stages

**Plan:** C10, part 7. **Requirements:** OPS-02, NFR-13, A-15, A-16, A-20.
*AWS phase: runs with Rahul there, never in an automatic run unless Rahul names it. **It waits until a first customer is close** (A-11: nothing costs money while unused).*

**Depends on:** S63–S66. Rahul there, with rights to create AWS accounts.

**What exists today** (all in [pending.md](../../pending.md), "The pipeline (S07)" and S06's verification):
- One stage, QA, in a temporary shared account. The pipeline can deploy only to its own account.
- **Every stage would get the demo data and the journeys**: harmless on QA, wrong on Production.
- Database changes run **after** the new code is live, so a release can give a minute or two of errors.
- The deploy role is a full administrator of a shared account.
- The API's own AWS address can be called directly, past our rate limit's assumptions.
- The pipeline and local service are on Node 22, the Lambda on Node 24.

**Ask Rahul first:**
1. **AWS accounts.**
   - (a) **Three new ones used only for Preopsis: QA (with the pipeline), Training, Production.**
   - (b) Two: QA with Training, and Production.

   **Recommended: (a).** Accounts are free, and nothing else can reach the patients' one.
2. **Training: what is it for?**
   - (a) **Hospitals practise on it with made-up patients.** It looks like Production, with its own demo trust.
   - (b) Our own last check before Production; hospitals never see it.

   **Recommended: (a).** It's also our last check.

## Build

- CDK tests first, then QA. Move QA to its account; nothing of value is in its database.
- Seed, test users and journeys by stage: QA everything; Training a demo trust; **Production nothing, and synth fails if it would**.
- Migrations before the new code (each works with the old code too: expand, then contract; write the rule down).
- Cross-account deploys, a **manual approval** before Training and before Production, deploy roles limited to what Preopsis uses.
- Close the direct API address; Node 24 everywhere; the small S06, S07, S12 and S53 infrastructure notes.

## Not in this session

- Training and Production themselves: S70 and S71.

## Manual test focus

1. A push deploys QA in its new account and the journeys pass.
2. The approval step stops the run, and says who may approve.
3. The API's own AWS address refuses a direct call.
