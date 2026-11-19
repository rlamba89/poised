# S56: The PROMs library: the licensed instruments and the trust's check-ins

**Plan:** C9 ([c9-documents-proms.md](../../plans/c9-documents-proms.md)), part 3 of 6.
**Requirements:** PRM-07, PRM-08, A-18, ORG-05 ([saas-requirements.md](../../saas-requirements.md) §0, §3, §11). §11's requirements are still marked *Proposed*: question 1 settles that.
*Local phase: runs on Rahul's Mac only. No AWS, and no real email or SMS.*

**Depends on:** S55 verified. (It doesn't use S54–S55's code, so it can run before them if Rahul wants PROMs first.)

**Why first of the PROMs sessions:** a plan (S57) can only name instruments that exist.

**What exists today:**
- **The opt-ins** (`internal/settings/settings.go:133-138`): `feature.proms`, `instrument.eq5d5l`, `instrument.oxfordHip`, `instrument.oxfordKnee`. All are hospital level, off by default, and set by the platform admin only. Nothing reads them yet. There's nowhere to note a licence's holder or expiry.
- **`episode_forms.kind` allows `proms`** (migration 00019), with `due_at` and `closes_at`. Nothing creates one.
- **The pattern for a locked platform instrument** (S47–S49): a platform questionnaire with no trust or author, whose JSON and scoring are written from `packages/clinical` into Go (`internal/assessment/<id>.json`, `list.json`; a test fails if they differ). The first use publishes it, and a change of wording publishes a new version.
- **Scores** (S38): `packages/clinical`'s scores add option points and give a band. A missing input makes a score Incomplete.
- **Licences** (§11's table): EQ-5D-5L is EuroQol's; the Oxford scores are Oxford University Innovation's. Decided 2 Oct: build them now, and don't contact the licensors for now.

**Ask Rahul first:**
1. **§11's requirements (PRM-01–08) are marked *Proposed*.** The plan (C9) was written from them.
   - (a) **Agreed as written**, with PRM-05's report and PRM-06 as Shoulds (S59).
   - (b) Changes first: say which.

   **Recommended: (a).**
2. **The instruments' wording.** Their text and scoring are copyrighted, and we hold no licence yet. STOP-Bang, MUST and the others went in from their published sources with the licence as a go-live item.
   - (a) **Build them from the owners' published versions, locked, off by default behind the opt-ins, with each licence a go-live item** (pending.md). No hospital can use one until a platform admin opts it in.
   - (b) Build the engine with made-up placeholder items, and put the real wording in when a licence is signed.

   **Recommended: (a).** It matches the 2 Oct decision and what C7 did. The scoring can only be checked against published examples if the items are the real ones. If you'd rather not hold the text in the repo before a licence, choose (b).
3. **EQ-5D-5L's value set.** The plan says "the UK value set". Which set England should use for the 5L has changed over the years (a mapping to the older 3L set, and a newer set made for the 5L).
   - (a) **The builder first checks EuroQol's and NICE's current guidance and reports back before scoring anything.** The profile (five digits) and the visual scale are stored and shown either way; the index uses the set that guidance names, and the value set is **country config**, not code (A-20).
   - (b) Show only the profile and the visual scale for now, with no index.

   **Recommended: (a).** A wrong value set gives numbers that can't be compared with anyone's.
4. **The licence note** (PRM-08: "the admin can note who holds the licence and until when").
   - (a) **Two optional fields beside each instrument's opt-in: the licence holder (text) and "until" (a date).** Shown to platform admins and the trust's admins. An expired date shows a warning; it doesn't switch the instrument off.
   - (b) Expiry switches the instrument off.

   **Recommended: (a).** Switching off a follow-up a patient is waiting for is worse than a late renewal.
5. **A trust's own recovery check-ins** (PRM-07: free, no licence).
   - (a) **A questionnaire of kind "check-in", built in the same editor as an HQ**, with versions and publish. For patients only: no clinician-only content, no ASA rules, no test cases beyond the editor's own. No score.
   - (b) Also with a score the trust defines.

   **Recommended: (a).** A score nobody validated shouldn't sit beside EQ-5D's.

## Build

- **`packages/clinical`, test-first (Vitest): `proms.ts`.**
  - Each instrument as a locked definition: its items, options, scoring, owner, licence and source (like `ready.ts`'s `ReadyScore`).
  - **Oxford Hip and Knee Scores:** 12 items, 0–48; an item left out follows the owner's published rule for missing answers (check the manual's summary; else Incomplete).
  - **EQ-5D-5L:** five items, the visual scale 0–100, the profile, and the index as question 3 decides. Tested against the published examples.
  - A change-proof test: the definitions written to Go match (below).
- **Go:** `internal/proms` holds the written JSON and the list, as `internal/assessment` does. Platform questionnaires get kind `proms` (a migration: `questionnaires.proms`, or one `kind` column replacing `assessment`; the builder picks the simpler and says why).
- **The opt-in check, one function** (`proms.Allowed(settings, instrument)`): `feature.proms` on, and the instrument's own opt-in on (a check-in needs only `feature.proms`). The hospital's value wins over the trust's (ORG-05). Unit-tested both ways. S57 and S58 call it.
- **The licence note** (question 4): stored with the trust's and the hospital's settings; edited where the opt-ins are (the admin console); the five integration cases on its route.
- **Check-ins** (question 5): the questionnaires list offers "New check-in" to whole-trust super clinicians when `feature.proms` is on for the trust. Publish refuses clinician-only content.
- **A PROMs page for the trust** (read-only): each instrument with its owner, licence, whether each hospital has opted in, and a **Preview** that fills it in and shows the score. The trust's check-ins are listed beside them.
- **Integration:** an instrument's preview is refused for a trust with no hospital opted in (403); the hospital override wins; another trust's check-in → 404.
- **Docs:** CLAUDE.md (PROMs library), decisions.md, pending.md (each licence as a go-live item; question 3's finding).

## Not in this session

- Plans on procedures, and anything on an episode or in front of a patient (S57).
- Follow-ups and messages (S58). Results and reports (S59).
- Other instruments (HOOS-PS, KOOS-PS, MMSE-2).

## Manual test focus

1. As Sam Superadmin, opt Hospital A1 in to EQ-5D-5L and the Oxford Hip Score, with a licence holder and date. Trust A's PROMs page shows A1 opted in and A2 not.
2. Preview each instrument: answer every item and check the score against a published example in the test plan.
3. Leave an item out: the score says Incomplete (or the owner's rule), never a wrong number.
4. As Alex, build and publish a check-in with three questions. Bea (Trust B) can't see it.
5. With `feature.proms` off for the whole trust, the PROMs page and "New check-in" are gone.
6. A licence date in the past shows the warning; the instrument still works.
