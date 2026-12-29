# S70: Training, built like Production

**Plan:** C10, part 8. **Requirements:** D-2, OPS-02, OPS-05, NFR-08, NFR-10.
*AWS phase: runs with Rahul there, never in an automatic run unless Rahul names it. **It waits until a first customer is close** (A-11: nothing costs money while unused).*

**Depends on:** S69. From Rahul, started weeks before: a **domain**, SES out of its sandbox, the SMS sender ID approved for the new accounts.

**What it costs, all year round** (AWS list prices for London, 22 Dec 2026, before tax, storage and traffic): the smallest database about **$13 a month** (`db.t4g.micro`, $0.018 an hour) or $26 for the next size; double for a standby copy; one way out of the private network about **$36 a month** (NAT gateway, $0.05 an hour). So roughly **$50 to $65 a month for each of Training and Production**.

**Ask Rahul first:**
1. **Must Training have the same always-on database as Production?**
   - (a) **Yes:** the same set-up, the smallest size. A release is then proven on the real thing.
   - (b) Training stays on Neon, near free; only Production gets RDS.

   **Recommended: (a) once a customer has signed.** Until then neither exists.
2. **The domain and address.** `uk.<domain>` for Production (A-20). For Training:
   - (a) **`training-uk.<domain>`**
   - (b) Something else.

   **Recommended: (a).** Which domain is yours to choose and buy.

## Build

- **DataStack:** RDS for PostgreSQL, encrypted, point-in-time restore, no public address; the Lambdas in the VPC; endpoints or a NAT gateway, whichever is cheaper for what they call (Cognito, SES, SMS, S3, the evaluate Lambda). Check the docs and prices again on the day.
- The domain and its certificates; staff emails through SES from our own address; the sign-in page in our colours.
- Files: bucket versioning (the jobs Lambda can already list and delete, 29 Dec; with versioning on, a deletion must remove the old versions too), and a decision on our own encryption key, with its cost.
- **Alarms:** errors in every Lambda, the jobs, failed messages (exist), the database (space, connections, CPU), spend.
- `make logic-check` (S66) as a pipeline step. **The pipeline's checkout has no `.git`** (29 Dec: S66's own tests failed there), and the check needs the last release's commit, so the source action must be a full clone.
- **A load check:** the patient journey at a trust's peak morning, and the Episodes list with 5,000 episodes.
- The journeys that only need made-up data run against Training after each promotion.

## Not in this session

- Real patients. Production.

## Manual test focus

1. A made-up patient, by a real text and email on Rahul's own phone, from invite to PDF.
2. Break something on purpose: the alarm email arrives.
3. A new trust set up from nothing by following the runbook only.
