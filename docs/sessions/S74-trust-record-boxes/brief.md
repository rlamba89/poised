# S74: a trust's own clinical record boxes

**Plan:** C11 ([c11-patient-services.md](../../plans/c11-patient-services.md)).
**Decision it follows:** Rahul, 30 Dec: "clinical records, not a blood-test feature"; trust admins make the boxes, any clinician at the hospital adds entries ([decisions.md](../../decisions.md)).
*Local phase: runs on Rahul's Mac only. Made-up data only.*

**Depends on:** S73 verified.

**Why now:** S73 built the table, with two boxes of ours. A hospital also records things we can't list for it: an MRSA screen, an echo result, a frailty clinic visit, a pregnancy test. Without this session, each one would be a request to us.

**What exists today** (S73; [build notes](../S73-clinical-records/build-notes.md)):
- **Boxes and lines are Go values** (`internal/observation`: `Boxes`, `Kinds`, `Measures`, `defaults`), sent whole by `GET …/episodes/{eid}/observations`, so the browser already draws whatever it's sent (`packages/clinical/src/records.ts`, `ClinicalRecords.tsx`).
- **Values** are `observations` rows, one per line: `kind` (letters and digits, 40 at most), `value`, `value2`, `unit` or `note`, grouped by `entry_id`. Never edited or deleted. **A value can't be below 0** (a check on the table and in `CheckRanges`), and a line is a number or a note, nothing else.
- **Entries:** `CheckEntry` (all or nothing), correct, entered in error for one value or a whole entry, each with a reason.
- **Ranges** for our lines are the trust setting `observations.ranges`, with a band per sex on three of them.
- **The document block's `boxes`** option is checked against a fixed list on both sides (`RECORD_BOXES`, `internal/document/list.json`). The POA Summary shows every box.
- **The pattern to copy** for a trust's library with stale-save checks and retiring: `pathways` (S60) and `document_templates` (S54).

**Ask Rahul first:** (answered 30 Dec, all three as recommended: [answers.md](answers.md); don't ask again)
1. **Can a trust add its own lines to our two boxes?** For example, adding CRP to Blood results.
   - (a) **Yes. Its lines come after ours. Ours can't be renamed, changed or removed**, because scores and assessments read them.
   - (b) No. CRP would go in a box of the trust's own, beside Blood results.

   **Recommended: (a).** CRP comes back on the same lab report as sodium. With (b) a clinician makes two entries for one report, and reads two tables.
2. **What can an admin change on a line that already has entries?** For example, renaming "Left knee" to "Right knee" would change what last month's results say.
   - (a) **Its name, type and unit are fixed once a clinician has used it.** To change them, the admin retires the line and adds a new one; the old line and its results stay on the patients who have them. Ranges, the order and new choices can still change.
   - (b) The name can change at any time; the type and unit are fixed.

   **Recommended: (a).** An old result must always say what it said when it was typed. The cost is that a spelling mistake noticed late also needs a new line.
3. **Can a choice be marked as abnormal?** For example, on "MRSA screen: Negative / Positive", Positive.
   - (a) **Yes. The admin may mark any choice, and Yes or No, as "Abnormal".** The table then says "Positive, Abnormal", as it says High for a number. It holds nothing up.
   - (b) No. Only numbers are marked.

   **Recommended: (a).** Otherwise a positive screen looks the same as a negative one, beside numbers that are marked.

**Already decided (don't ask again):** whole-trust admins make boxes, for every hospital of the trust or for one (as document templates); any clinician at the hospital adds entries; nothing marked High, Low or Abnormal holds the patient up; a box and a line are retired, never deleted.

## Build

- **The definition, a pure Go check, test-first** (`internal/observation`): a box has a name and up to 40 lines; a line has a fixed id, a name and a type:
  - **number:** a unit (optional), decimals (0–3), a usual range (optional, for everyone or one for men and one for women) and hard limits (required, so a slipped decimal point is caught). Below 0 is allowed here (base excess), which our own lines still refuse;
  - **choice:** 2–20 options, each with its words and, by question 3, Abnormal;
  - **yes/no**, **text** (2,000 characters, as today) and **date** (a calendar date, with no time and no time zone shift).

  A refusal names the line and says what's wrong (400).
- **Migration:** a `record_boxes` table (`org_id`, `hospital_id` NULL = every hospital, name unique in the trust in any case, `lines jsonb`, `on_summary`, `revision`, `retired`, who and when), with our two boxes' added lines (question 1) in it too, one row per trust and box. A line's id is made by Go, fits `observations.kind`, can't be one of our kinds, and is never used again.
- **Values:** `observations` keeps one row per value. Widen its checks for a value below 0 and for a choice, yes/no and date, and rebuild the no-edit trigger if a column is added. **Store the words the clinician chose, not only an id,** so a later change to the options can't change an old result. Existing rows aren't touched. The migration is tested by running the file itself on rows from before it (S73 verification 2's lesson).
- **One lookup of "the boxes at this hospital"** (ours, with the trust's added lines, then the trust's own by name) that the list, the entry, the correction, the documents and the summary all use, so none of them can disagree. `CheckEntry` takes the boxes it's given instead of the fixed list.
- **Routes:** `/api/o/{oid}/record-boxes` GET, POST and PATCH (`{bid}`, with the `revision` the page loaded: stale is 409 `code: "stale"`). Everyone in the trust reads; whole-trust admins change. Not audited: no patient data. Each has the five cases. A locked change (question 2) is a 409 naming the line, decided under a lock, so a first entry saved at the same moment can't slip past it.
- **The admin's page: "Clinical record boxes"**, linked from Settings beside the ranges: the list (ours first), New box, rename, retire and bring back, the lines editor (add, order, retire), "Show on the POA Summary", and a preview of the empty form as a clinician sees it. Used lines say why they're locked. Usable by keyboard, with labels on every field (S67).
- **The clinician's card:** the trust's boxes come after ours with nothing new to learn: the same form, table, correction and history.
  - The form gives each type its own control: a choice is a menu, yes/no two buttons with neither picked, a date a date box.
  - **Change** is for numbers only.
  - A **retired** box or line is shown on a patient who has entries in it, takes no new entry, and can still be corrected or marked in error.
  - A box or line retired while a clinician has the form open: refused with its name, and what they typed is kept.
- **The POA Summary** shows our boxes as now, and a trust's box when "Show on the POA Summary" is on. A box with no entries for this patient isn't shown.
- **Documents:** the Clinical records block's list offers the trust's boxes in a trust's template. Go checks each one is a box of that trust that the template's hospital may use (400); a Preopsis template offers ours only. Templates already saved don't change. A long text on paper must still print whole (the `Keep` note in [pending.md](../../pending.md), S73).
- **Scores, assessments and rules read our lines only.** A trust's line called "Haemoglobin" is never taken for ours.
- **Clinical records off** at the hospital (`feature.observations`): as S73. The admin's page needs it on for the trust or one of its hospitals.
- **Seed:** one example box in Trust A, "MRSA screening" (date taken, site, result), and CRP added to Blood results. Made up.

## Test

- **Go unit tests:** each type's checks and edges; a duplicate name; ranges out of order; a value below 0 on a trust's line and on ours.
- **Integration:** the five cases per route; another trust's box in an entry, in a template and by its id; one hospital's box at the other hospital; a locked change; a stale save; an entry of every type and its correction; a retired box; the migration on S73's rows.
- **Vitest:** the table with every type, Abnormal, retired lines and the change left blank; the documents.
- **e2e (a new journey):** an admin makes a box with a line of each type and adds CRP to Blood results; a clinician fills both in twice and corrects one; both show on the POA Summary and in a PDF; the admin renames a used line and is told why not, then retires it, and the patient's old results are still there. The axe check runs on the new page.

## Not in this session

- Charts; a file on an entry; a task or flag from a result; a trust's line in a score, rule or auto-triage; copying boxes between trusts; a platform library of boxes; the patient seeing their results; importing results.
