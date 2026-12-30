# S73: clinical records, the boxes and the table (Vital signs and Blood results)

**Plan:** C11 ([c11-patient-services.md](../../plans/c11-patient-services.md)). **Jira:** PB-828 (blood results). It unblocks P-POSSUM (PB-836).
**Decision it follows:** Rahul, 30 Dec: one design for **anything a hospital records more than once**, not a blood-test feature ([decisions.md](../../decisions.md), 30 Dec).
*Local phase: runs on Rahul's Mac only. Made-up data only.*

**Depends on:** S67 verified.

**The idea.** A **box** has a name and **lines** (what's filled in). A clinician adds an **entry** to a box: a date and time, and any of its lines. Every entry stays. The box is a table: a row per line, a column per entry, so results are read side by side.
- **The HQ is what the patient tells us, once. Clinical records are what the hospital measures or finds, as often as needed.** Neither replaces the other.
- **S73 (this one):** the boxes, the table, and two boxes of ours: **Vital signs** (today's Observations) and **Blood results**.
- **S74:** trust admins make their own boxes and lines, and choose which show on the POA Summary and in documents.
- **Later, only if asked:** charts, a file on an entry, a task from an abnormal result, results from an earlier episode, a lab connection (A-10 rules it out).

**What exists today** (S46; [answers](../S46-observations/answers.md)):
- `observations` (migration 00037): one row per reading (`kind`, `value`, `value2`, `unit`, `note`, `taken_at`), never edited or deleted (triggers); **Correct** and **Entered in error**, each with a reason.
- `internal/observation`: the kinds, one stored unit each, the usual range (a warning) and the hard limits (refused), and the trust's own ranges (`observations.ranges`, whole-trust admins).
- Routes `…/episodes/{eid}/observations` (GET, POST, `{obsid}/correct`, `{obsid}/entered-in-error`), audited; `feature.observations`; `observationsOn` on the episode GET.
- **Used by:** the hospital BMI (`packages/clinical`'s `hospitalBmi`), the assessments' items (`assessmentItems`, by `measure`), the POA Summary, the document block `observations`, the Settings page's ranges.
- The card (`ObservationsPanel.tsx`) adds **one kind at a time** and lists readings newest first. Entering eight blood results would take eight forms.

**Ask Rahul first:** (answered 30 Dec, both as recommended: [answers.md](answers.md); don't ask again)
1. **Which blood tests first?**
   - (a) **Haemoglobin, white cells, platelets, HbA1c, ferritin, sodium, potassium, urea, creatinine and eGFR.**
   - (b) PB-828's shorter list (no platelets or eGFR).

   **Recommended: (a).** Labs usually report platelets and eGFR with the others, and a trust can't add its own line until S74.
2. **Do normal ranges differ for men and women?** Haemoglobin's, ferritin's and creatinine's usually do, and today a line has one range.
   - (a) **A line may have a range for men and one for women.** A patient whose recorded sex is neither, or not known, gets no High or Low on that line, and the table says why.
   - (b) One range for everyone.

   **Recommended: (a).** With one range, a normal result for a woman could be marked Low.

**Already decided (30 Dec; don't ask again):** trust admins make boxes, any clinician at the hospital adds entries; a result outside the usual range is marked High or Low and **holds nothing up**; we supply default ranges and each trust can change them; a line used by a score has a fixed name and unit.

## Build

- **Data, the smallest change that works:** keep `observations`, one row per value, so today's rows, triggers, corrections and assessments stay as they are. Add what groups the rows saved together into one entry (an `entry_id`; each existing row is an entry of its own). A box and its lines are platform definitions in Go in this session (`internal/observation`, a `Box` with its kinds), shaped so that S74 can add a trust's own from a table. Record any different choice in `build-notes.md`.
- **Lines (Go, test-first):** the blood tests with their stored units, the usual ranges (question 2) and hard limits. **The ranges are made up for testing until a clinician confirms them**: say so in the code, and add them to pending.md for S68's clinician's checklist. The units are the UK's stored ones; a country's display units follow S46's rule (A-20).
- **High and Low:** one pure helper says High, Low, usual, or no range, from the value, the ranges that apply and the patient's sex. The API sends the ranges and the browser marks them, as now, with shared cases checked by both sides if both work it out.
- **Adding an entry:** one form per box: the date and time (default the time of Save, S46), and every line; blank lines aren't saved; at least one is needed. One request saves all or nothing, in one transaction. Outside the usual range: one "Save anyway?" that names each value. Outside the hard limits: refused, naming the line, with everything typed kept. A second press does nothing while it saves.
- **Correct and Entered in error** stay per value, with a reason. **Entered in error for a whole entry** is new (the wrong patient's results typed in): one reason, every value still counting, in one transaction.
- **The table** (`features/episodes`): a card per box; lines down the side with their unit; a column per entry, oldest to newest, headed with its date (and the time where two share a day); each value with **High** or **Low** in words, not colour alone; a **Change** column between the last two values that count on that line. A corrected value is marked and its history opens from it (who, when, why, and the old value). An entry whose every value is in error leaves the table and stays in the history.
  - Old readings taken one by one would each make a column: put entries of one box on the same day in one column where no line repeats, on screen only.
  - Lines never filled in for this patient are hidden behind "Show all lines".
  - Many columns: the newest are in view and the table scrolls sideways inside its card, with the line names fixed. It must be usable by keyboard and readable by a screen reader (WCAG 2.2 AA, S67): real table headers, and the scroll box focusable.
- **ECG and urinalysis** notes stay in Vital signs as text lines.
- **The POA Summary and documents:** both boxes show their latest entries with the date and High or Low. The document block `observations` gains an option for which boxes; saved templates keep showing Vital signs only. On paper, at most the last three columns.
- **Settings:** the ranges table gains the blood tests, by sex where the answer to question 2 says so. A trust's saved ranges keep working; the stale-save 409 stays.
- **Words:** the card "Observations" becomes **Clinical records**, holding the two boxes. `feature.observations` stays the switch for both (its label changes).
- **Tenancy, audit, support:** the new and changed routes are audited, get the five cases, and refuse Preopsis support's changes (S65). Suspended, cancelled and archived episodes as S46.

## Test

- **Go unit tests:** each line's limits, High and Low by sex and at each edge, no recorded sex.
- **Integration:** an entry of several lines makes its rows; one bad line saves nothing; the whole-entry error mark; another trust's episode; old readings still read, correct and feed the assessments; the migration on a database with S46's rows.
- **Vitest:** the table's columns (same-day grouping, corrected and error values, the change), and the documents.
- **e2e (J12 widened):** enter a haemoglobin that is Low, then a later one, and read both with the change; correct one; mark an entry in error; read them on the POA Summary and in a PDF; the axe check on the open form and the table.

## Not in this session

- A trust's own boxes and lines (S74); charts; files on an entry; tasks or flags from a result; blood results in the HQ, rules or auto-triage; P-POSSUM; the patient seeing results.
