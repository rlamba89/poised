# S65: support access to a trust's data (break-glass)

**Plan:** C10, part 3. **Requirements:** OPS-06; [saas-requirements.md](../../saas-requirements.md) §13 "Support access" (*Proposed*, so agree it first).
*Local phase: runs on Rahul's Mac only. Email and SMS are captured, never sent.*

**Depends on:** S63 (sessions as rows).

**What exists today:** a platform admin (Preopsis staff) manages trusts and settings and **can't see any patient data**. If a hospital reports a problem with one episode, nobody at Preopsis can look.

**Ask Rahul first:**
1. **How does Preopsis staff get to see a trust's data when there's a problem?**
   - (a) **The trust lets them in:** a trust admin presses "Give Preopsis support access", picks the person, how long (1, 4 or 24 hours) and why. That person can look, not change. Everything they open is in the trust's audit log.
   - (b) Preopsis staff open it themselves with a reason, and the trust is emailed.
   - (c) Build nothing: support works from ids and a screen-share with the hospital.

   **Recommended: (a).** The trust stays in charge of its data, which is the easiest thing to say in its data protection form. (c) is fair for a first small customer; choose it to save a session.
2. **What if it's urgent and no trust admin can be reached?**
   - (a) **Nothing special:** they wait, or use (c)'s screen-share.
   - (b) A platform admin may open it alone, and a second one must approve.

   **Recommended: (a).** We have no second person on call yet.

## Build

- **Test-first.** Migration: `support_grants` (trust, person, reason, from, until, ended).
- A granted platform admin gets **read-only** clinician views of that trust until it ends: every write route refuses them (a test walks the router's list, so a new route can't be missed). No downloads of patients' files unless Rahul says otherwise.
- A banner on every page while it's on, "End now" for both sides, and the audit log says "Preopsis support".
- **Integration:** the five cases; expired, ended early, another trust, every write refused.

## Not in this session

- Direct database access for engineers: a runbook in S71.

## Manual test focus

1. Ada gives Sam access for an hour; Sam opens an episode, can't change it; Ada sees every page in Audit.
2. It ends by time, and by "End now", with Sam's page open.
3. Sam can't see Trust B.
