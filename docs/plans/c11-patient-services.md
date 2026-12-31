# C11: Blood results, consent, reports and the NHS App

**Goal:** the features Rahul chose on 30 Dec 2026 to build next, before the clinical safety file (S68) and the AWS go-live sessions (S69–S72).

**Order (Rahul, 30 Dec):** clinical records (which began as blood results), digital consent, the patient experience report, then two-way messages, appointment booking and NHS login, then the patient's HQ inside the NHS App. The split below is *proposed*; each session's questions are asked before it's built.

| Session | Feature | Notes |
| --- | --- | --- |
| [S73](../sessions/S73-clinical-records/brief.md) | **Clinical records: the boxes and the table** (PB-828) | Vital signs (today's Observations) and Blood results, every entry side by side with its date, High/Low and the change. Typed by a clinician; no lab connection (A-10). Unblocks P-POSSUM (PB-836). |
| [S74](../sessions/S74-trust-record-boxes/brief.md) | **A trust's own boxes** | Trust admins make a box and its lines (a number, a choice, text, yes/no, a date), and choose where it shows. |
| S75–S76 | **Digital consent** (CW05) | The form and who signs first, then the patient's signature, the PDF and withdrawing consent. |
| S77 | **Patient experience report** (PX-12) | Per hospital: time to complete, where patients stop, % sent within 7 days. |
| S78 | **Two-way messages** | Reverses A-15's "no messaging" (Rahul, 30 Dec). |
| S79–S80 | **Appointment booking** | For the pre-op clinic's own slots: with no hospital system connected (A-10), Preopsis can't see any other diary. |
| S81 | **NHS login** | An added way in beside the magic link, off by default. England only, so it's country config (A-20). |
| S82 | **The HQ in the NHS App** | The same web pages, shown inside the NHS App. |

**Status:** **S73 verified** (30 Dec 2026): clinical records as boxes and tables, manual test reports 1 (25 passed), 2 (17 passed, after verification 1's fix) and 3 (20 passed, after verification 2's fix); [verification 3](../sessions/S73-clinical-records/verify.md) found nothing blocking. **S74 verified** (31 Dec 2026; [verification 1](../sessions/S74-trust-record-boxes/verify.md) found nothing blocking): a trust's own boxes and lines, its own lines on Preopsis's two boxes, the POA Summary tick and the documents' Boxes option; manual test reports [1](../sessions/S74-trust-record-boxes/test-report-1.md) (19 passed, 2 failed, both fixed test-first) and [2](../sessions/S74-trust-record-boxes/test-report-2.md) (**15 passed, 0 failed**, one case blocked by the tester's browser: 200% zoom and a 320 px window, a hand check for Rahul). Awaiting `/verify-session S74`. S75 onwards not started.

## NHS login and the NHS App: what the official pages say (read 30 Dec 2026)

- **NHS login is the single sign-on, and the NHS App needs it first.** The NHS App shows a supplier's own website in a web view and passes the sign-in on, so there's no separate native app to build ([web integration](https://digital.nhs.uk/services/nhs-app/how-to-integrate-with-the-nhs-app/nhs-app-web-integration), [developer guide](https://nhsconnect.github.io/nhsapp-developer-documentation/web-integration-guidance)).
- **It's standard OpenID Connect.** At identity levels P5 and P9 it can return the NHS number, date of birth and surname ([scopes](https://nhsconnect.github.io/nhslogin/scopes-and-claims)): enough to match our record (PAT-04). The patient must not be shown an NHS number NHS login traced.
- **The test environment (sandpit) lists no requirements,** and requests are processed within 24 hours ([environments](https://nhsconnect.github.io/nhslogin/compare-environments)). So S81 can be built before a customer. Made-up people only.
- **Going live needs an NHS customer.** The service must be "commissioned or sponsored by an NHS organisation or local authority", free to the patient and for England ([apply](https://digital.nhs.uk/services/nhs-login/nhs-login-for-partners-and-developers/nhs-login-integration-toolkit/apply-for-nhs-login)). It also needs the safety file, the DSPT, a pen test, a conformance checklist and a signed agreement ([integrate](https://digital.nhs.uk/services/nhs-login/nhs-login-for-partners-and-developers/nhs-login-integration-toolkit/integrate)): S68 and S72 come first. Typically 3 to 4 months.
- **The NHS App also asks for** a commissioner and an NHS procurement framework (G-Cloud is one of its examples), pages in the NHS design style, and a sign-in that works from the app. File downloads don't work the usual way inside it, so leaflets and PDFs need its own JavaScript.
- **Not settled:** whether a hospital questionnaire goes in as a plain web integration or through the Patient Care Aggregator (Wayfinder), which is written for appointment systems and also asks for ISO 27001. Ask NHS England in the introductory meeting. Cost isn't stated beyond NHS login's help being free.
