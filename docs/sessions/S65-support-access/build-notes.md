# S65 build notes: Preopsis support can view every trust

**Brief:** [brief.md](brief.md). **Answers:** [answers.md](answers.md) (Rahul, 29 Dec 2026).
**Plan:** C10, part 3. **Requirement:** OPS-06, as Rahul changed it on 29 Dec.

## What Rahul answered (and what it replaces)

1. Every platform admin may view every trust and everything in it, at any time, without asking or
   telling the trust, and with no time limit.
2. Nothing extra for urgent cases.
3. **View only.**
4. Every view is in **the trust's own audit log**, as **"Preopsis support"**.

This **replaces** two things that tests used to assert: OPS-06's break-glass access, and the rule
since S10 that a platform admin sees no patient data at all.

## Decided by the builder (automatic mode)

Small choices with an obvious default; nothing here needed Rahul.

- **The audit row keeps `actor = 'staff'` and gains a flag,** `audit_log.support` (migration 00054),
  rather than a third actor value. The row still names the person through `user_id`, which is what
  the trust needs ("who opened this patient's record"), and the existing actor checks didn't have to
  be reworked. The "Who" filter's value for it is `?user=support`, beside S28's `trust:<id>` and
  S11's `patient`.
- **A refused change is recorded with its own action,** `support.refused` ("Preopsis support tried
  to change something"), written by the access check itself. The access check doesn't know the
  handler's action, and the row carries `route`, which says exactly what was tried.
- **The way in is "Open" on each hospital row** of the console's trust page, going to that
  hospital's Episodes.
- **The banner's words** are the brief's, with a "Back to the console" link:
  "Preopsis support: viewing <trust>. You can look but not change anything".
- **The browser learns the trust from `/api/admin/orgs/{oid}`**, which a platform admin already
  reads, rather than `/api/me` listing every trust. `/api/me` would otherwise grow with the number
  of trusts (this local database has over 500 from the e2e runs).
- **The bulk exports are refused with their own message,** "Preopsis support can't download
  exports." A document's **Print** and **Download PDF** are hidden too, because each press records a
  `document.print` row, which is a change and is refused.

## How it works

### The access check decides, once (`internal/httpapi/middleware.go`)

`requireHospital` and `requireOrg` are now methods on `*server` (they need the clock and the audit
insert). When the caller has no membership of the trust in the path:

- `isSupport` asks `IsPlatformAdmin` — read on **every** request, so losing the row takes effect at
  the next click (A-21), exactly as the console's own check does;
- the trust or hospital is then checked for itself (`OrgExists`, `HospitalInOrg`), because
  `RolesAtHospital` answers nothing both for a stranger and for a hospital that isn't the trust's: a
  made-up id has to stay a 404;
- the place becomes `Support: true` with `Role` and `TrustRole` `role.Admin`, so support sees what a
  whole-trust admin sees, including "All hospitals" lists (`AllHospitals: p.Role != role.None`).

`inPlace` then puts the place in the context and, **for support, refuses every request that isn't a
GET**: one 403 with "Preopsis support can look but not change anything.", and one `support.refused`
row in the trust's log. No route has to remember, and
`TestSupportIsRefusedEveryChange` walks `router.go`'s own `mux.HandleFunc` lines so a route added
later is walked too.

A platform admin who **is** a member keeps that role there, changes included: the membership rows
are read first and support is only the fallback.

### The audit log

- Migration 00054 adds `audit_log.support` (a flag, with a check that only staff can be support) and
  a partial index for the filter.
- `writeAudit` sets it from the request's place, and only for the trust being looked at (a row
  written under *another* trust, S26's `prefill.read`, isn't support's).
- The list and the CSV both show **"Preopsis support: Sam Superadmin"** in their one "Who" column
  (`supportLabel`), and the JSON row carries `support` so the screen can style it.
- The "Who" filter gains one option, **Preopsis support**, offered once we have looked at the trust
  (`AuditHasSupport`), and `?user=support` shows those rows alone.

### A read stays a read

Two GETs used to write: `…/episodes/{eid}/patient-form` joins the patient's account
(`joinOnBehalf`, S28) and pre-fills the form (`prefillForm`/`prefillProms`, S25/S57, once per form).
Both are skipped for support (`isSupportHere`). `TestSupportReadChangesNoRow` hashes **every table**
before and after support reads seventeen routes and fails if any changed, and then proves the trust's
own staff still get their pre-fill afterwards.

### The browser (TypeScript Rahul may want to read)

- **`src/features/support/support.ts`** is the whole of it: `supportNeeded(me, orgId, hospitalId)`
  (a platform admin with no membership that reaches this hospital — so one who is a clinician at
  Hospital A1 works there as that clinician and is support at Hospital A2, which is what the server
  decides too), `useSupport` (loads `/api/admin/orgs/{oid}`) and `supportHere`
  (turns it into the page's `Here`, marked `support: true` with role "admin"). Pure parts are tested
  in `support.test.ts`; nothing here decides access, only what is drawn.
- **`src/lib/auth.tsx`** gains `support?: boolean` on `Trust` and `Here`, and **`canEdit(here)`**,
  the one shared check. `canChange`, `canManageContent` and `canBuildTemplates` now answer false for
  support, which hides the authoring buttons across the editor, option lists, the content library
  and the templates in one go.
- **`src/features/episodes/readOnly.ts`** is `useReadOnly(status)`: the episode's cards were already
  read-only when cancelled or archived, and that is now also true for support, so Tasks,
  Observations, Assessments, Files, Information and the flags needed one line each.
- `HospitalLayout` draws the banner, puts "Preopsis support" in the role badge, and adds the
  supported trust to the hospital picker so support can move between its hospitals.
- Buttons hidden for support, beyond those: New episode, Edit procedure and dates, Send invite and
  Resend invite (the invite card itself stays: it is where an invite problem shows),
  the status control (episode page and POA Summary), Checked, General notes, the ASA grades, PROMs
  Fill in / Stop / Resume, the staff list's actions, Settings' Save, Procedures and Care pathways
  add/edit/retire, Due for deletion's Keep, and the documents' Print and Download PDF. **Validate**
  opens read-only with "Preopsis support can read these answers but not change them."

### Infrastructure

`infra/tests/test_stacks.py` gained `test_every_pool_requires_two_step_sign_in`: it walks **every**
entry in `countries.py` plus a made-up second country at all three stages and asserts
`MfaConfiguration == "ON"`, `EnabledMfas == ["SOFTWARE_TOKEN_MFA"]` and no self sign-up, and that
`auth_stack.py` still says `cognito.Mfa.REQUIRED`. A stolen platform-admin sign-in would now open
every trust, so two-step sign-in can't be turned off unnoticed.

## Tests

| What | Where |
| --- | --- |
| The five cases, two trusts, a member of one trust at another | `TestSupportReadsEveryTrust` |
| A suspended trust can still be viewed | `TestSupportReadsASuspendedTrust` |
| Removed as a platform admin: 404 at the next click | `TestSupportEndsWhenThePlatformAdminRowGoes` |
| A platform admin who is also a member keeps their role | `TestAPlatformAdminWhoIsAlsoAMemberKeepsTheirRole` |
| Every non-read refused, walked from `router.go` | `TestSupportIsRefusedEveryChange` |
| The bulk exports refused | `TestSupportCannotExport` |
| A read changes no row at all | `TestSupportReadChangesNoRow` |
| The trust's log: the words, the filter, the CSV, the refusal | `TestSupportInTheTrustsAuditLog` |
| No patient-data read unrecorded | `TestSupportsReadsAreAllRecorded`, and `TestEveryPatientDataRouteIsAudited` walks `router.go` and fails if a route under `/episodes` or `/patients` is added without `audited` |
| A platform admin at one hospital is support at the trust's others | `TestAPlatformAdminAtOneHospitalIsSupportAtTheOthers` |
| The browser's rules | `apps/web/src/features/support/support.test.ts` |
| Two-step sign-in everywhere | `infra/tests/test_stacks.py` |
| The journey | `e2e/journeys/test_support.py` |

**Tests changed on purpose** (the brief says so): `TestPlatformAdminSeesNoPatientData` is now
`TestPlatformAdminBelongsToNoTrust` (the same routes, now 200 as support, and `/api/me` still lists
no trust); the content library's "wrong role" case expects 403 rather than 404; and
`TestAdminSuspendTrust`'s platform-admin-who-is-also-staff case now reads a suspended trust and is
refused a change there.

### Results (29 Dec, before the first test round)

- **`make lint`:** clean (`go vet` with the integration tag, `tsc` on every workspace).
- **`make test`:** all green — Go unit, `apps/web` 622, `apps/evaluate` 31, `@poised/clinical` 791,
  the CDK's 150 (the new MFA test among them) and the conductor's 55.
- **`make test-integration`:** all green, every package `ok`.
- **`make e2e`:** **150 passed, 5 skipped** (the 5 are the Cognito journeys, which need AWS),
  including the new `test_support.py`. J8, the journey that has failed on this local database
  before, passed this time too.
- A hand smoke test against the live API as Sam Superadmin: `GET …/episodes` 200,
  `POST …/notes` 403 "Preopsis support can look but not change anything.",
  `GET …/audit?format=csv` 403 "Preopsis support can't download exports."; and Ada's own
  `?user=support` view listed 47 rows, each "Preopsis support: Sam Superadmin", with the
  "Preopsis support" option in its Who list.

## Suggested commits

1. `api: Preopsis support may read every trust, view only (S65)` — migration 00054, the queries, the
   access check, the audit flag and label, the export refusal, the read-only reads, and
   `support_integration_test.go` with the three tests changed on purpose.
2. `web: the support banner, the way in, and one check for what support may change (S65)` —
   `features/support/`, `lib/auth.tsx`, `features/episodes/readOnly.ts`, the console's Open, the
   Audit page showing our rows in grape, and the buttons hidden. **With test report 1's two fixes:**
   the header's name, badge and Sign out sticky at the right edge (`HospitalLayout.tsx`), and
   `onBehalfWords` with the flag threaded through `PatientFormPage` to `PatientHQ`
   (`support.test.ts`'s two new cases).
3. `infra: two-step sign-in is required in every country and stage (S65)` — the CDK test.
4. `e2e: Preopsis support reads a trust and the trust sees it in the log (S65)` — the journey,
   including test report 1's two checks (Sign out's box within the viewport, and the words over the
   patient's form).
5. `docs: S65 built and tested` — the plan and session status, decisions.md (the entry for what
   was built, and two gotchas: a Mantine `Button component={Link}` is a **link** in Playwright, and
   a `Group` with `overflowX: "auto"` hides what is past the right edge with no scrollbar),
   CLAUDE.md, `apps/web/AGENTS.md`, and pending.md for the report's three leftover notes.

## Found while building

- **A React hooks-order error on the episode page** (seen in `make dev`'s own log, 84 times):
  `useEditable()` had been put after `EpisodePage`'s "still loading" early return, so the first
  render called one hook fewer than the next. Hoisted to the top of the component, above the early
  return, and every other new `useEditable`/`useReadOnly` call was checked for the same thing (none
  had it). The test plan now asks the tester to watch the console (T-02b), as decisions.md §4 says
  to after any UI change.

## Rough edges, kept on purpose

- **The patient's own form isn't drawn read-only for support.** The **Patient's invite** card stays
  (it is where an invite problem shows) and its button reads **"View the patient's form"**, but the
  form itself is the patient's own component, used outside the hospital layout as well, so making it
  read-only would mean threading a flag through it. Support can type in it; **every save is refused**
  with the view-only message and nothing is stored, and the GET pre-fills nothing. If Rahul wants it
  drawn read-only, that is a small follow-up.
- **A refused change's audit row names no patient or episode.** The access check refuses before any
  handler looks an id up, so the row carries the action, the person and the **route**, which says
  what was tried. The manual test plan says so (T-12).
- **Settings' boxes are still boxes for support**, with no Save button, so a change can't be sent.

## After test report 1 (all passed): two things fixed anyway

[Test report 1](test-report-1.md) passed every case it ran (24 passed, 0 failed, 0 blocked; T-16
skipped as the plan allows, T-10's PROMs part not applicable because PROMs are off for Trust A).
Nothing in it was a failure, so nothing had to change. Two of its five "found while exploring"
notes were S65's own doing and are fixed, each test-first:

1. **Support's header was too wide, so Sign out was off the screen** (finding 1). Support has the
   most links (the trust's eight plus Platform admin) and the longest badge, and the header's own
   sideways scroll has no visible scrollbar, so nothing on the page said Sign out was there.
   **The name, the badge and Sign out are now sticky at the right edge** of the header
   (`position: sticky; right: 0` with the body's background behind them), so the links scroll under
   them and the right-hand group is always in view — at any width, for every role, not only support.
   The red test is in `e2e/journeys/test_support.py`: Sign out's own box must end within the
   viewport (it was at x = 1582 in a 1440 px window before, past the right edge by 221 px).
2. **The patient's own form told support it was filling it in** (finding 3). The blue card read
   "You're filling in …'s health questionnaire for them. The answers are saved as theirs…", which is
   the opposite of the banner two lines above and of what happens (every save is refused and the GET
   pre-fills nothing). The words are now one pure function, **`onBehalfWords(patient, form, support)`**
   in `features/support/support.ts`, and support's read a grape card:
   "Preopsis support can read …'s health questionnaire but not change it. Nothing typed here is
   saved." The flag comes from `useHospital().support` through `PatientFormPage`'s `onBehalf`
   (`{ back, support }`), so the patient's own pages are untouched. Tested in `support.test.ts`
   (both sets of words) and in the journey, which opens the form as Sam and asserts the card.

   The form itself is still the patient's own component and still typeable (the rough edge below);
   what changed is that it no longer *says* anything is being saved. The audit action's own words
   ("Opened the patient's HQ to fill in for them") are S28's and out of this session's scope: noted
   in [pending.md](../../pending.md).

**Left alone, with the reason:**

- **Finding 2, Due for deletion spins for ever if Show is pressed after ticking the box.** S64's
  screen; S65 touches none of it, and the tester reproduced it as a pre-existing bug. Recorded in
  [pending.md](../../pending.md) rather than fixed here, so this session's diff stays its own.
- **Finding 4, support can't open the trust's document templates.** `canBuildTemplates` is an
  *admin* check that S54 wrote for building them, and support may change nothing, so the page
  refuses it. The templates hold no patient data, a document made from one is readable on the
  episode (T-04), and the brief's "everything in it" is about the trust's data. Left as it is;
  if Rahul wants the list readable it is a small follow-up, and [pending.md](../../pending.md)
  has it.
- **Finding 5, four cosmetic notes** (the Who dropdown's order on this local database, the empty
  Episode status card, a suspended trust looking the same, the HQ card's button still reading
  Validate). None is wrong behaviour; the first is this database's 500-odd e2e trusts.

## Hand checks for Rahul

None. Every case in the plan was run by the tester, and the only skipped one (T-16, a person who is
both a platform admin and a member) is covered by
`TestAPlatformAdminWhoIsAlsoAMemberKeepsTheirRole`.

## Test runs

| Round | What | Result |
| --- | --- | --- |
| Build | `make lint`, `make test`, `make test-integration`, `make e2e` | all green; e2e 150 passed, 5 skipped |
| Manual 1 | [test report 1](test-report-1.md) | **24 passed, 0 failed, 0 blocked** (T-16 skipped as planned); 5 notes found while exploring, 2 of them fixed above |
| After the fixes | `make lint`, `make test`, `make test-integration`, `make e2e` | all green: lint clean; Go unit ok, web **624** (the 2 new cases), evaluate 31, clinical 791, CDK 150, conductor 55; every integration package ok; **e2e 150 passed, 5 skipped in 16m 22s** (the 5 are the Cognito journeys, which need AWS), the support journey proving both fixes |
