# S54: Document templates

**Plan:** C9 ([c9-documents-proms.md](../../plans/c9-documents-proms.md)), part 1 of 6.
**Requirements:** DOC-01, DOC-03 ([saas-requirements.md](../../saas-requirements.md) §8). The PDF (DOC-02, D-3) is S55's.
*Local phase: runs on Rahul's Mac only. No AWS, and no real email or SMS.*

**Depends on:** S53 verified (plan C8 done).

**Why first:** the templates and their renderer come before anything can be printed. S55 lays the same blocks out for paper.

**What exists today:**
- **The POA Summary** (`apps/web/src/features/episodes/PoaSummary.tsx`), built from `packages/clinical`'s `poa.ts`. It already shows everything DOC-01's blocks name: patient details, status and ASA, observations, assessments and scores, tasks, General notes, each Question Set's summary, corrections and the Files list.
- **No document templates:** no table, route or page.
- **Patterns to copy:**
  - a platform row and a trust's rows in one table (`content_items`: `org_id` NULL = Preopsis's, seen by every trust; S33);
  - a trust-wide row or one hospital's (`procedures.hospital_id` NULL = every hospital; S19);
  - items are retired, never deleted (S33);
  - a save sends the revision the page loaded, and a stale one is a 409.
- **Key rule:** the browser works out what a document shows, from `packages/clinical`. Go stores a template and checks only its shape.

**Ask Rahul first:**
1. **Who builds templates.** DOC-01 says "trust or hospital admins".
   - (a) **A whole-trust admin builds the trust's templates, each for every hospital or for one hospital.** Any clinician at a hospital uses them.
   - (b) Hospital-scoped admins also build templates for their own hospital.

   **Recommended: (a).** It's how procedures and the content library already work, and it adds no new permission.
2. **The platform's templates** (DOC-03).
   - (a) **One default, "Full POA": every block, in the POA Summary's order.** Platform admins edit it in the admin console. A trust copies it to start its own.
   - (b) Three ready-made ones: "Full POA", "Anaesthetist summary" and "GP letter".

   **Recommended: (a).** The other two need a clinician to say what belongs in them. A trust can build them itself in minutes.
3. **Which answers a Question Set block shows.** DOC-01 says "validated or patient answers".
   - (a) **An option on the block: the validated answers (the default), the patient's, or both.** An unvalidated set shows the patient's, marked as not validated.
   - (b) Always what the POA Summary shows.

   **Recommended: (a).** A GP letter wants the validated answers only; an audit copy wants both.
4. **Where a clinician opens a document.**
   - (a) **A "Documents" menu on the episode page and the POA Summary** listing the hospital's templates. It opens the document at its own address (`…/episodes/{eid}/documents/{tid}`).
   - (b) Only from the POA Summary.

   **Recommended: (a).**

## Build

- **Migration** (next number, after 00041): `document_templates`:
  - id, `org_id` (NULL = the platform's), `hospital_id` (NULL = every hospital), name, `blocks jsonb`, revision, retired, updated_by and times;
  - the name is unique within its trust (or within the platform's).
- **`packages/clinical`, test-first (Vitest): `documents.ts`.**
  - The fixed block list, each with its options: header; patient details (which fields); status and ASA; observations; assessments and scores; tasks; General notes; a Question Set's summary (question 3; one block for every set, or one named set); corrections; files list; sign-off footer.
  - `checkTemplate`: an unknown block or option is a problem, said in plain words.
  - `documentBlocks(template, poa)`: what each block shows for an episode, from the same data as `poa.ts`. A block with nothing to show says so ("No observations recorded") and isn't dropped.
- **Go** (`internal/document`): the shape check only (the known block kinds and option names, from a JSON list written by `packages/clinical`, as `internal/assessment/list.json` is; a test fails if they differ).
- **Routes,** each with the five integration cases (happy path, no sign-in, wrong role, another trust's data → 404, invalid input):
  - the trust's: `GET/POST /api/o/{oid}/document-templates`, `PATCH …/{tid}` (rename, blocks, retire; question 1's role);
  - the platform's: `/api/admin/document-templates` (platform admins);
  - for a hospital: `GET /api/o/{oid}/h/{hid}/document-templates` lists the active ones it may use (the trust's for every hospital, its own, and the platform's default when the trust has none: DOC-03).
  - Templates hold no patient data, so they aren't `audited`. Opening a document reads the episode through the existing audited routes.
- **Web:**
  - **Templates page** (the trust's settings area; the admin console for the platform's): the list, New, Copy, Retire.
  - **The editor: a simple list.** Add a block from the fixed list, remove it, move it up or down (buttons, and drag if it's cheap), and set its options in a small form. A live preview beside it uses a made-up patient. **Not** a free-form designer.
  - **The document page** (question 4): the chosen blocks in order, drawn with the POA Summary's components, read-only. It shows the template's name.
- **E2E:** **J14 starts** (`e2e/journeys/test_j14_documents.py`): Ada builds "Anaesthetist summary" with four blocks and reorders two; Cara opens it on an episode, and it shows those blocks in that order and no others. Update `e2e/README.md`.
- **Docs:** CLAUDE.md's content model (document templates), decisions.md.

## Not in this session

- Print and PDF, and the POA Summary's own print layout (S55).
- Storing or sending a document (D-3: a server-side PDF comes later).
- A free-form designer, logos beyond the header's hospital name, and per-block styling.

## Manual test focus

1. As Ada, build a template: add, remove and reorder blocks; set the patient details fields; the preview follows each change.
2. As Cara, open it on an episode with observations, an assessment, a task and a file: each block shows what the POA Summary shows.
3. A trust with no template of its own is offered the platform's default; once it has one, it sees its own.
4. A template for Hospital A1 only isn't offered at Hospital A2. Trust B never sees Trust A's.
5. Cara (a clinician) can't open the editor. A retired template is no longer offered.
6. Two tabs editing one template: the second save is refused, with a plain message.
