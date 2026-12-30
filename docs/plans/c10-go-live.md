# C10: Go-live

**Goal:** Training and Production environments that are ready for the first customer and real patient data.

**Requirements:** OPS-01…06, NFR-01/03/05/07/09/10, D-2 (RDS from the first customer). **Depends on:** everything the first customer's contract needs.

## Infrastructure

- **Separate AWS accounts** for Training and Production, added as stages in the pipeline, with a **manual approval** before Production. QA must be green, including the end-to-end tests, before Training can be promoted.
- **Countries (A-20):** Production has one stage per country, each from its entry in `infra/countries.py`. Only the UK exists at go-live. Another country is added with the runbook in `infra/README.md`.
- **Database:**
  - **RDS for PostgreSQL** in our own account (`DataStack`, in the deployment's region; eu-west-2 for the UK): the smallest Graviton instance, encrypted, with point-in-time restore. Multi-AZ if the contract needs it.
  - Production **starts empty on RDS**. QA can stay on Neon.
  - The Lambdas move into the VPC, and outbound traffic goes through VPC endpoints or a NAT gateway (this fixed cost is accepted now).
- **Domains:** custom domains with TLS (ACM), one per country: `uk.<domain>` for the UK (A-20). The cookie domain is settled in F4.
- **Off in Training and Production:** `DEV_LOGIN` and `MESSAGING=capture` (CDK checks this). SES production access and the SMS sender ID must be approved (started in C2).

## Operations

- **Alarms (OPS-05):** Lambda errors, failed jobs, failed SMS and email deliveries, the database, and spend.
- **Undelivered invites** are shown to the hospital.
- **Backups:** a restore is tested before go-live and then every quarter (NFR-10).
- **Support access** for platform staff: they may view every trust's data, never change it, and each view is in the trust's audit log (OPS-06; Rahul, 29 Dec, in place of break-glass access).
- **Runbooks:** deploying, rolling back, restoring the database, rotating secrets, and suspending a trust.

## Compliance (start well before the date)

- DCB0129 hazard log and a clinical safety officer (OPS-04). It covers:
  - auto-triage straight to admission;
  - pre-fill;
  - identity linking;
  - no virus scanning.
- **Changes to our clinical logic** (Rahul, 27 Oct), when a release would make a live HQ give a different result (as S39's "E" rule did):
  - **a regression check before every release:** every trust's saved test cases, published and draft, run against the new code; each HQ whose results change is reported, goes through the hazard log and the clinical safety officer, and is named to its trust in the release notes;
  - **pinning for changes that affect results** (e.g. how the ASA or a score is worked out): a published HQ keeps the logic it was published with until the trust publishes a new version, **except when our own rule is found unsafe**: then every live HQ gets the safe rule at once, and each trust is told (Rahul, 29 Dec).
- NHS DSPT, Cyber Essentials Plus, a DPIA template for customers, and the data processing agreement (OPS-03).
- An independent pen test (NFR-05).

## Tests

- The end-to-end suite runs against Training after each promotion.
- A restore drill.
- A short load check of the patient journey at the contract's expected peak.

## Rahul's list: outside the code, and slow, so start these early

None of this needs a session, and most of it takes weeks. S68 drafts what can be drafted.

| What | Why it's slow | Needed for |
| --- | --- | --- |
| A clinical safety officer | A named, registered clinician with safety training must sign | The safety file (S68) |
| A clinician to go through the made-up content | About ten lists | Real patients |
| Licences: STOP-Bang (UHN), DASI (Greenlight Health), PRISMA-7 (CESS), MUST (BAPEN; its form lists £20,000 + VAT), Clinical Frailty Scale (Dalhousie), Morse, EQ-5D-5L (EuroQol, about €7,000), Oxford scores (OUI). Details in [pending.md](../pending.md) | Each owner answers in its own time. **Any one not held is simply switched off or left out at go-live** | The hospitals that use them |
| NHS DSPT and Cyber Essentials Plus | Audited | A trust's contract |
| A lawyer for the data processing agreement and the DPIA template | | A trust's contract |
| A domain; SES production access; the SMS sender ID | Approvals | S70 |
| A pen tester booked | Weeks of notice | S72 |

## Not in C10, for Rahul to decide

- **Nobody has to approve an HQ before it's published.** The authoring requirements call for a second person's sign-off, by someone who didn't edit it (SGN-01/02, "Must"; [pending.md](../pending.md) §4), and it isn't built. Today one super clinician can write an HQ that auto-triages and publish it alone. *Recommended:* a small session before S68, because the hazard log would name it as a protection.

## Status

**Split 22 Dec 2026** into S63–S72 ([sessions](../sessions/README.md)); **in progress: S63 verified 23 Dec** (staff sessions held on the server; all 20 cases passed on 23 Dec, [test report 3](../sessions/S63-staff-sessions/test-report-3.md), after three rounds, and [verification 2](../sessions/S63-staff-sessions/verify.md) found nothing). **S64 tested 27 Dec** ([test report 4](../sessions/S64-retention/test-report-4.md) **all passed**, after four rounds and [verification 1](../sessions/S64-retention/verify.md)'s two fixes on the Due for deletion screen, with no hand checks; [build notes](../sessions/S64-retention/build-notes.md)): old records deleted once the trust's years are up, counted from the archive, with the stored files, the patient's record and their account; a whole-trust admin's **Due for deletion** screen and "Keep this record"; a daily housekeeping of orphan objects and dead staff sessions; and the audit log's export written to the private file storage and downloaded by a five-minute link (NFR-07), which fixes the 500 on QA. **Verified 27 Dec** ([verification 2](../sessions/S64-retention/verify.md), no findings: both of verification 1's findings re-proved fixed in the browser, the five cases of every new route and of the export run against the live API, and every test green). **S65 verified 29 Dec** ([verification 1](../sessions/S65-support-access/verify.md): three minor findings, all to [pending.md](../pending.md); [test report 1](../sessions/S65-support-access/test-report-1.md) **all passed** at the first round, 24 of 24, no hand checks): every platform admin may open any trust from the console and read everything in it, **view only** — the access check lets a platform admin with no membership in as **Preopsis support** with a whole-trust admin's reach and refuses every request that isn't a GET, and every view is in **the trust's own** audit log as "Preopsis support", filterable and in the CSV (OPS-06, as Rahul changed it on 29 Dec: no approval, no time limit, the trust isn't told). **S66 tested 29 Dec** ([test report 2](../sessions/S66-clinical-logic-releases/test-report-2.md) **all passed**, every case run again after [verification 1](../sessions/S66-clinical-logic-releases/verify.md)'s three fixes; [test report 1](../sessions/S66-clinical-logic-releases/test-report-1.md) **all passed** at the first round too, 14 of 14 run, T-14 skipped because PROMs are off for Trust A; the tester's five notes left no failure, and three small ones in the sign-off record itself were fixed test-first): our clinical logic now belongs to a release — each published version is stamped with the clinical logic number it was published with (migration 00055) and is worked out with it until its trust publishes again, except for a rule of ours found unsafe, which reaches every live HQ at once (29 Dec); a stored result names the logic beside the build and is never rewritten; and **`make logic-check`** runs every published and draft HQ's test cases and the shared fixtures on the last release's build and on this one, naming every case whose result differs and failing unless a person has signed it off in `tools/logic-check/accepted.json`. **S67 verified 30 Dec** ([verification 1](../sessions/S67-accessibility-phones/verify.md): nothing blocking — the keyboard row link, the live contrast, the auto-triage card and the POA tab all re-proved against the running app, every suite green including a clean full `make e2e` (159 passed, 5 skipped); two findings in [pending.md](../pending.md), a filled button's hover colour and the number box's `spinbutton` role; [test report 2](../sessions/S67-accessibility-phones/test-report-2.md) **all passed**: 17 run, 0 failed, 1 blocked — VoiceOver, which no tester here can drive; [test report 1](../sessions/S67-accessibility-phones/test-report-1.md) found two, both fixed test-first): the patient's and the clinician's pages meet **WCAG 2.2 AA** (Rahul, 29 Dec; the authoring tool is held only to "works by keyboard"). **axe-core runs inside the journeys** on every page a patient or clinician sees and fails on a serious fault, **Firefox** joins the browsers, and two checks axe cannot make are held by tests of their own: `apps/web/src/globals.test.ts` resolves every colour we write by hand through the theme and fails any pair under 4.5:1, and a keyboard journey tabs to a list row and presses Enter. The theme now has an **ink table** of AA text colours, a clinician's lists open a row from a real link (`lib/rows.ts` keeps the row's own click and the link's apart, so Back takes one press), forms that open in the page take the focus with React's own `autoFocus` (Mantine's `data-autofocus` works only inside a window), and **patients see plain names** for the PROMs instruments — "Your health today", "Your hip", "Your knee" — while staff, documents, the report and the CSV keep the official ones and no instrument's own wording is touched (each licence checked: none requires its name in the respondent's view). S62's five cosmetic leftovers are done, and an **accessibility statement** is drafted in [docs/accessibility-statement.md](../accessibility-statement.md) with four blanks only Rahul can fill in and the staff top bar's narrow-window scroll named as a known gap. S63–S67 are local and need no customer. S68 is documents. S69–S72 are the AWS phase and **wait until a first customer is close** (A-11), because Training and Production cost money every month once they exist.
