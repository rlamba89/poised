# S65: platform admins can view every trust (support)

**Plan:** C10, part 3. **Requirements:** OPS-06, as Rahul changed it on 29 Dec ([answers.md](answers.md)).
*Local phase: runs on Rahul's Mac only. Email and SMS are captured, never sent.*

**Depends on:** S63 (sessions as rows).

**What exists today:** a platform admin (Preopsis staff) manages trusts and settings and **can't see any patient data**. If a hospital reports a problem with one episode, nobody at Preopsis can look. S10 and S11 have tests that say so: this session changes them on purpose.

**Answered** ([answers.md](answers.md)): every platform admin may view every trust and everything in it, at any time, without asking or telling the trust; **view only**; every view is in the trust's audit log as "Preopsis support".

## Build

- **Test-first, and simple:** no grants table, no time limit, no approval. The one place that decides is the access check (`requireOrg`, `requireHospital`): a platform admin with no membership of that trust gets in as **support**, which sees what a whole-trust admin sees.
- **View only, enforced once, on the server:** support is refused every request that isn't a read (403, "Preopsis support can look but not change anything."), in the access check itself and not route by route. A test walks the router's own list, so a new route can't be missed.
- **A read must not change anything either.** Look for GET routes that write (the first open of an HQ form pre-fills it, for one) and make sure support's visit leaves every row as it was, except the audit log. A test compares the episode's rows before and after.
- **A platform admin who is also a member of a trust** (a membership row) keeps that role there, changes included; support applies only where they have none.
- **The audit log:** every route that shows patient data already writes a row; support's says **"Preopsis support"** and the person's name, on the page and in the export, and can be filtered by. A refused change is recorded too. Check that no patient-data read goes unrecorded.
- **The way in:** the console's trust page gets **Open** for each hospital. While they're in, every page has a banner: "Preopsis support: viewing <trust>. You can look but not change anything", with a way back to the console. Buttons that change things are hidden or disabled where that's cheap (one shared check); the server's refusal is what counts.
- **A suspended trust** can still be viewed: that's often when support is needed.
- **Files** can be downloaded, as they're part of the data. **The bulk exports** (the audit log's and the PROMs report's CSV) are refused: looking into a problem doesn't need them.
- **The sign-in stays as strong as it is:** platform admins use the staff pool, whose two-step sign-in is compulsory. A CDK test proves it can't be turned off unnoticed.
- **Integration:** the five cases; support reads at two trusts; every non-read refused; a member of one trust who isn't a platform admin still gets a 404 at another; someone removed as a platform admin loses it at their next click; the audit rows.
- **E2E:** Sam opens a hospital from the console, reads an episode, and can't change it; Ada sees it in Audit.

## Not in this session

- Restrictions (time limits, a reason, the trust's approval, telling the trust): later, if Rahul or a customer wants them.
- Direct database access for engineers: a runbook in S71.
- The contract's and the data protection form's wording that says Preopsis staff can view a trust's data: S68.

## Manual test focus

1. Sam opens Trust A's hospital from the console, reads an episode, its files, its POA Summary and the settings, and can change none of them.
2. Ada finds each of those views in Audit as "Preopsis support".
3. The same at Trust B, and at a suspended trust.
4. An HQ the patient has been sent but never opened: Sam looks at the episode, and the patient's form is as it was.
5. Max (clinician at one trust, admin at another) gains nothing.
