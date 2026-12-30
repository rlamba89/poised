// Document templates (S54, DOC-01/03): the fixed block list, the shape check and what each block
// shows for an episode.
import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import {
  checkTemplate, DETAIL_FIELDS, DOCUMENT_BLOCKS, documentBlocks, goBlockList, newBlock, PLATFORM_TEMPLATES, SAMPLE_DOCUMENT, type DocBlock,
  type DocInput, type TemplateBlock,
} from "./documents";
import type { PoaSet } from "./poa";

const goDir = new URL("../../../apps/api/internal/document/", import.meta.url);
const readGo = (name: string) => JSON.parse(readFileSync(new URL(name, goDir), "utf8"));

const poaSet = (id: string, name: string, note: string, changes = 0): PoaSet => ({
  id, name,
  pages: [{
    name: "p1", title: "Page 1", captures: [], prefilled: [],
    blocks: [{ name: "p1", title: "Page 1 Summary", notes: [{ text: note, questionId: "q1", corrected: changes > 0 }], comments: "" }],
    changes: Array.from({ length: changes }, (_, i) => ({ questionId: `q${i + 1}`, title: `Question ${i + 1}`, patient: "Yes", clinician: "No" })),
  }],
});

const input = (over: Partial<DocInput> = {}): DocInput => ({
  templateName: "Anaesthetist summary", hospital: "Hospital A1", nationalIdLabel: "NHS number", patientSent: true,
  details: { name: "Pat Example", hospitalNumber: "H123", nationalId: "", dateOfBirth: "1 Jan 1970", age: "56", procedure: "Hip replacement" },
  status: [{ label: "Status", value: "Ready for review" }],
  observations: [], assessments: [], tasks: [], notes: [], sets: [], files: [], proms: [],
  ...over,
});

const one = (block: TemplateBlock, over: Partial<DocInput> = {}): DocBlock => documentBlocks([block], input(over))[0];

describe("the block list", () => {
  it("holds DOC-01's ten blocks, with S59's PROMs block", () => {
    expect(DOCUMENT_BLOCKS.map((b) => b.kind)).toEqual([
      "header", "patientDetails", "statusAsa", "observations", "assessments", "tasks", "generalNotes", "questionSet", "corrections", "files",
      "proms",
    ]);
  });
  it("leaves the PROMs block out of Preopsis's templates (S59 answers 5: a POA document is pre-operative)", () => {
    expect(PLATFORM_TEMPLATES.flatMap((t) => t.blocks).some((b) => b.kind === "proms")).toBe(false);
    expect(newBlock("proms")).toEqual({ kind: "proms" });
  });
  it("has no sign-off block any more (Rahul, 21 Nov: the app records who did what)", () => {
    expect(checkTemplate([{ kind: "signOff" }])).toEqual(["Block 1: “signOff” isn't a block a document can hold."]);
    expect(documentBlocks([{ kind: "signOff" } as unknown as TemplateBlock, { kind: "header" }], input()).map((b) => b.kind)).toEqual(["header"]);
  });
  it("is what Go checks against, and so are the platform's templates (regenerate with `npm run documents -w packages/clinical`)", () => {
    expect(readGo("list.json")).toEqual(JSON.parse(JSON.stringify(goBlockList())));
    expect(readGo("defaults.json")).toEqual(JSON.parse(JSON.stringify(PLATFORM_TEMPLATES)));
  });
  it("a new block has its options' defaults", () => {
    expect(newBlock("header")).toEqual({ kind: "header" });
    expect(newBlock("patientDetails")).toEqual({ kind: "patientDetails", fields: DETAIL_FIELDS.map((f) => f.key) });
    expect(newBlock("questionSet")).toEqual({ kind: "questionSet", answers: "validated", set: "" });
  });
});

describe("checkTemplate", () => {
  it("agrees with Go on the shared cases", () => {
    const cases = readGo("testdata/cases.json") as { name: string; blocks: unknown; ok: boolean }[];
    expect(cases.length).toBeGreaterThan(10);
    for (const c of cases) expect([c.name, checkTemplate(c.blocks).length === 0]).toEqual([c.name, c.ok]);
  });
  it("says what's wrong in plain words", () => {
    expect(checkTemplate([])).toEqual(["Add at least one block."]);
    expect(checkTemplate("x")).toEqual(["The template's blocks couldn't be read."]);
    expect(checkTemplate([{ kind: "header" }, { kind: "logo" }])).toEqual(["Block 2: “logo” isn't a block a document can hold."]);
    expect(checkTemplate([{ kind: "header", colour: "red" }])).toEqual(["Block 1 (Header): “colour” isn't one of its options."]);
    expect(checkTemplate([{ kind: "patientDetails", fields: [] }])).toEqual(["Block 1 (Patient details): choose at least one of “Fields”."]);
    expect(checkTemplate([{ kind: "patientDetails", fields: ["name", "shoeSize"] }])).toEqual(["Block 1 (Patient details): “shoeSize” isn't one of “Fields”."]);
    expect(checkTemplate([{ kind: "patientDetails", fields: ["name", "name"] }])).toEqual(["Block 1 (Patient details): “name” is in “Fields” twice."]);
    expect(checkTemplate([{ kind: "questionSet", answers: "all" }])).toEqual(["Block 1 (Question Set summary): “all” isn't one of “Answers”."]);
    expect(checkTemplate([{ kind: "questionSet", set: "x".repeat(201) }])).toEqual(["Block 1 (Question Set summary): “Question Set” is too long (200 characters at most)."]);
    expect(checkTemplate(Array.from({ length: 41 }, () => ({ kind: "header" })))).toEqual(["A template holds 40 blocks at most."]);
  });
  it("passes every platform template", () => {
    expect(PLATFORM_TEMPLATES.map((t) => t.name)).toEqual(["Full POA", "Anaesthetist summary", "GP letter"]);
    for (const t of PLATFORM_TEMPLATES) expect(checkTemplate(t.blocks)).toEqual([]);
    // "Full POA" holds every block but PROMs, which is after the operation (S59 answers 5).
    expect(PLATFORM_TEMPLATES[0].blocks.map((b) => b.kind).sort())
      .toEqual(DOCUMENT_BLOCKS.map((b) => b.kind).filter((k) => k !== "proms").sort());
  });
});

describe("documentBlocks", () => {
  it("gives the blocks in the template's order, and no others", () => {
    const got = documentBlocks([{ kind: "tasks" }, { kind: "header" }, { kind: "files" }], input());
    expect(got.map((b) => b.kind)).toEqual(["tasks", "header", "files"]);
  });
  it("skips a block it doesn't know (a newer template in an older page)", () => {
    expect(documentBlocks([{ kind: "logo" } as unknown as TemplateBlock, { kind: "header" }], input()).map((b) => b.kind)).toEqual(["header"]);
  });
  it("the header names the hospital and the template", () => {
    expect(one({ kind: "header" })).toMatchObject({ kind: "header", hospital: "Hospital A1", templateName: "Anaesthetist summary" });
  });
  it("patient details show the chosen fields in the list's order, a missing one as a dash", () => {
    const b = one({ kind: "patientDetails", fields: ["age", "nationalId", "name", "mobile"] });
    expect(b).toMatchObject({
      kind: "patientDetails", title: "Patient details",
      rows: [{ label: "Patient name", value: "Pat Example" }, { label: "NHS number", value: "—" }, { label: "Age", value: "56" }, { label: "Mobile", value: "—" }],
    });
  });
  // S73: the clinical record boxes the block names, each as a table.
  it("clinical records show the boxes chosen, and Vital signs only where none is chosen", () => {
    const tables = [
      { key: "vitals", name: "Vital signs", columns: ["Line", "1 March"], rows: [["Heart rate (beats/min)", "72"]] },
      { key: "bloods", name: "Blood results", columns: ["Line", "1 March"], rows: [["Sodium (mmol/L)", "140"]] },
    ];
    const both = one({ kind: "observations", boxes: ["vitals", "bloods"] }, { observations: tables });
    expect(both.kind === "observations" && both.tables.map((t) => t.key)).toEqual(["vitals", "bloods"]);
    expect(both.empty).toBeUndefined();
    const chosen = one({ kind: "observations", boxes: ["bloods"] }, { observations: tables });
    expect(chosen.kind === "observations" && chosen.tables.map((t) => t.key)).toEqual(["bloods"]);
    // A template saved before S73 names no box, and keeps showing Vital signs only.
    const old = one({ kind: "observations" }, { observations: tables });
    expect(old.kind === "observations" && old.tables.map((t) => t.key)).toEqual(["vitals"]);
    // A box chosen that has nothing in it: the block says so rather than drawing an empty table.
    const none = one({ kind: "observations", boxes: ["bloods"] }, { observations: [{ ...tables[1], rows: [] }] });
    expect(none.empty).toBe("No clinical records entered.");
  });
  it("patient details with no fields option show every field", () => {
    const b = one({ kind: "patientDetails" });
    expect(b.kind === "patientDetails" && b.rows.length).toBe(DETAIL_FIELDS.length);
  });
  it("a block with nothing to show says so and isn't dropped", () => {
    expect(one({ kind: "observations" }).empty).toBe("No clinical records entered.");
    expect(one({ kind: "assessments" }).empty).toBe("No assessments added.");
    expect(one({ kind: "tasks" }).empty).toBe("No tasks.");
    expect(one({ kind: "generalNotes" }).empty).toBe("No general notes.");
    expect(one({ kind: "questionSet" }).empty).toBe("No answers produce anything for the summary yet.");
    expect(one({ kind: "corrections" }).empty).toBe("No answers were changed by a clinician.");
    expect(one({ kind: "files" }).empty).toBe("No files.");
  });
  it("says when the hospital doesn't use observations, assessments or files", () => {
    expect(one({ kind: "observations" }, { observations: null }).empty).toBe("Clinical records aren't turned on at this hospital.");
    expect(one({ kind: "assessments" }, { assessments: null }).empty).toBe("Assessments aren't turned on at this hospital.");
    expect(one({ kind: "files" }, { files: null }).empty).toBe("Files aren't turned on at this hospital.");
  });
  it("assessments, tasks, notes and files pass their lines through", () => {
    expect(one({ kind: "assessments" }, { assessments: [{ label: "STOP-Bang", value: "5 (High risk)" }] })).toMatchObject({ rows: [{ label: "STOP-Bang", value: "5 (High risk)" }] });
    const items = [{ text: "Book an ECG", detail: "Nurse · open" }];
    expect(one({ kind: "tasks" }, { tasks: items })).toMatchObject({ items });
    expect(one({ kind: "generalNotes" }, { notes: items })).toMatchObject({ items });
    expect(one({ kind: "files" }, { files: items })).toMatchObject({ items });
  });

  describe("a Question Set block", () => {
    const sets: DocInput["sets"] = [
      { id: "s1", name: "About you", validated: true, clinician: poaSet("s1", "About you", "Ex-smoker", 1), patient: poaSet("s1", "About you", "Smoker") },
      { id: "s2", name: "Your heart", validated: false, clinician: poaSet("s2", "Your heart", "Angina"), patient: poaSet("s2", "Your heart", "Angina") },
      { id: "s3", name: "Clinician checks", validated: false, clinician: poaSet("s3", "Clinician checks", "Airway reviewed") },
    ];
    const sections = (block: TemplateBlock) => {
      const b = one(block, { sets });
      return b.kind === "questionSet" ? b.sections.map((s) => [s.name, s.heading, s.set.pages[0].blocks[0].notes[0].text, s.validated]) : [];
    };
    it("shows the validated answers by default; a set not validated yet shows the patient's, marked", () => {
      expect(sections({ kind: "questionSet" })).toEqual([
        ["About you", "Validated answers", "Ex-smoker", true],
        ["Your heart", "The patient's answers (not validated yet)", "Angina", false],
        ["Clinician checks", "Not validated yet", "Airway reviewed", false],
      ]);
    });
    it("shows the patient's own answers when asked", () => {
      expect(sections({ kind: "questionSet", answers: "patient" })).toEqual([
        ["About you", "The patient's answers", "Smoker", false],
        ["Your heart", "The patient's answers", "Angina", false],
      ]);
    });
    it("shows both, the patient's once", () => {
      expect(sections({ kind: "questionSet", answers: "both" })).toEqual([
        ["About you", "Validated answers", "Ex-smoker", true],
        ["About you", "The patient's answers", "Smoker", false],
        ["Your heart", "The patient's answers (not validated yet)", "Angina", false],
        ["Clinician checks", "Not validated yet", "Airway reviewed", false],
      ]);
    });
    it("shows one named set, whatever the capitals or spaces around it", () => {
      expect(sections({ kind: "questionSet", set: "  your HEART " })).toEqual([["Your heart", "The patient's answers (not validated yet)", "Angina", false]]);
      const b = one({ kind: "questionSet", set: "Your heart" }, { sets });
      expect(b.title).toBe("Your heart");
    });
    it("says so when the named set has nothing to show", () => {
      const b = one({ kind: "questionSet", set: "Allergies" }, { sets });
      expect(b).toMatchObject({ title: "Allergies", empty: "Nothing to show for “Allergies”." });
    });
  });

  it("corrections list every answer a clinician changed, by set", () => {
    const b = one({ kind: "corrections" }, { sets: [{ id: "s1", name: "About you", validated: true, clinician: poaSet("s1", "About you", "x", 2), patient: poaSet("s1", "About you", "y") }] });
    expect(b).toMatchObject({
      kind: "corrections",
      changes: [
        { set: "About you", question: "Question 1", patient: "Yes", clinician: "No" },
        { set: "About you", question: "Question 2", patient: "Yes", clinician: "No" },
      ],
    });
  });

  it("corrections leave out a set the clinician started but hasn't validated: a draft isn't a correction (verification 1, F1)", () => {
    const b = one({ kind: "corrections" }, {
      sets: [
        { id: "s1", name: "About you", validated: true, clinician: poaSet("s1", "About you", "x", 1), patient: poaSet("s1", "About you", "y") },
        { id: "s2", name: "Your health", validated: false, clinician: poaSet("s2", "Your health", "x", 1), patient: poaSet("s2", "Your health", "y") },
      ],
    });
    expect(b.kind === "corrections" && b.changes.map((c) => c.set)).toEqual(["About you"]);
    const none = one({ kind: "corrections" }, { sets: [{ id: "s2", name: "Your health", validated: false, clinician: poaSet("s2", "Your health", "x", 1) }] });
    expect(none.empty).toBe("No answers were changed by a clinician.");
  });

  it("the patient's answers before they're sent say so (verification 1, F2)", () => {
    const sets: DocInput["sets"] = [
      { id: "s1", name: "About you", validated: false, clinician: poaSet("s1", "About you", "Smoker"), patient: poaSet("s1", "About you", "Smoker") },
    ];
    for (const answers of ["validated", "patient", "both"]) {
      const b = one({ kind: "questionSet", answers }, { sets, patientSent: false });
      expect(b.kind === "questionSet" && b.sections.map((s) => s.heading)).toEqual(["The patient's answers so far (not sent yet)"]);
    }
  });

  it("the made-up patient fills every block of every platform template", () => {
    for (const t of PLATFORM_TEMPLATES) {
      const got = documentBlocks(t.blocks, { ...SAMPLE_DOCUMENT, templateName: t.name });
      expect(got.map((b) => b.kind)).toEqual(t.blocks.map((b) => b.kind));
      expect(got.filter((b) => b.empty).map((b) => b.kind)).toEqual([]);
    }
  });
});

// S59 (PRM-05, answers 5): the PROMs block, each time point's score and the change from baseline.
describe("the PROMs block", () => {
  const rows = [
    { label: "Oxford Hip Score, before the operation", value: "Score 20 out of 48" },
    { label: "Oxford Hip Score, 180 days after discharge", value: "Score 38 out of 48 · 18 better than baseline" },
  ];
  it("shows what it's given", () => {
    expect(one({ kind: "proms" }, { proms: rows })).toEqual({ kind: "proms", title: "PROMs", rows });
  });
  it("says so when there's nothing, and when PROMs aren't on at the hospital", () => {
    expect(one({ kind: "proms" }, { proms: [] })).toMatchObject({ rows: [], empty: "No PROMs questionnaires have been completed." });
    expect(one({ kind: "proms" }, { proms: null })).toMatchObject({ rows: [], empty: "PROMs aren't turned on at this hospital." });
  });
  it("has something in the editor's sample patient, so the live preview isn't empty", () => {
    expect((SAMPLE_DOCUMENT.proms ?? []).length).toBeGreaterThan(1);
  });
  // S59 test report 1: the sample showed an EQ-5D-5L row with "Health today 55 out of 100", which
  // a real document never holds (the block writes the measure and the change, nothing else), so an
  // author designing a template was promised the VAS.
  it("shows the sample as a real document is written: the measure, then the change", () => {
    const real = /^(Score \d+ out of 48|Index \d\.\d{3})( · (\d+(\.\d+)? (better|worse) than baseline|No change|No baseline))?$/;
    for (const row of SAMPLE_DOCUMENT.proms ?? []) {
      expect(row.value).toMatch(real);
    }
  });
});
