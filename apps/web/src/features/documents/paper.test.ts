import { describe, expect, it } from "vitest";
import { documentBlocks, newBlock, PLATFORM_TEMPLATES, SAMPLE_DOCUMENT, type DocInput, type TemplateBlock } from "@poised/clinical";
import { FITS_ON_A_PAGE, fitText, tableRowLines, forFont, localDay, NOT_IN_FONT, pageFooter, pageHeader, paperBlocks, pdfFileName, wordPieces, type PaperBlock } from "./paper";

const day = (iso: string) => iso.slice(0, 10);
const full = PLATFORM_TEMPLATES.find((t) => t.name === "Full POA")!;
const draw = (blocks: TemplateBlock[], input: DocInput = SAMPLE_DOCUMENT) => paperBlocks(documentBlocks(blocks, { ...input, templateName: "Full POA" }), day);

/** Every line of text a block puts on paper, in order. */
function words(b: PaperBlock): string[] {
  const out = [b.title, ...(b.subtitle ? [b.subtitle] : [])];
  for (const u of b.units) {
    if (u.heading) out.push(u.heading);
    for (const p of u.parts) {
      if (p.kind === "lines") out.push(...p.lines.map((l) => l.text));
      if (p.kind === "rows") out.push(...p.rows.map((r) => `${r.label}: ${r.value}`));
      if (p.kind === "items") out.push(...p.items.flatMap((i) => [i.text, i.detail].filter(Boolean)));
      if (p.kind === "table") out.push(p.columns.join(" | "), ...p.rows.map((r) => r.join(" | ")));
    }
  }
  return out;
}

describe("paperBlocks: what a document puts on paper (S55)", () => {
  it("keeps the template's blocks, in its order, and nothing else", () => {
    const blocks = draw([newBlock("header"), newBlock("generalNotes"), newBlock("statusAsa"), newBlock("tasks")]);
    expect(blocks.map((b) => b.title)).toEqual(["Full POA", "General notes", "Status and ASA", "Tasks"]);
    expect(blocks[0]).toMatchObject({ kind: "header", subtitle: "Example Hospital" });
  });

  it("shows every block of the Full POA with its content", () => {
    const blocks = draw(full.blocks);
    expect(blocks.map((b) => b.kind)).toEqual(full.blocks.map((b) => b.kind));
    const text = blocks.flatMap(words).join("\n");
    for (const expected of [
      "Patient name: Sam Sample", "Suggested ASA: ASA II", "STOP-Bang: 3 (Intermediate risk)",
      // S73: each clinical record box is a table, with its own heading.
      "Vital signs", "Line | 1 February | 1 March", "Hospital BMI | 27.4 | 27.4", "Blood results", "Haemoglobin (g/L) | 118 Low",
      "Book an ECG", "Nurse · open · added by Nora Nurse", "Ex-smoker, stopped 5 years ago", "Validated by Nora Nurse",
      "About you | Do you smoke? | Yes | No, stopped 5 years ago", "ECG report.pdf",
    ]) {
      expect(text).toContain(expected);
    }
  });

  it("marks a clinician's change beside its note, and the page's changes, on validated answers only", () => {
    const [set] = draw([newBlock("questionSet")]);
    const text = words(set).join("\n");
    expect(text).toContain("Ex-smoker, stopped 5 years ago (Changed by clinician)");
    expect(text).toContain("Changed by the clinician on Lifestyle");
    expect(text).toContain("Do you smoke? Patient answered “Yes”, now “No, stopped 5 years ago”");
    // "Your heart" isn't validated: the patient's answers, marked, with no change lines.
    expect(text).toContain("The patient's answers (not validated yet)");
    const patientOnly = draw([{ kind: "questionSet", answers: "patient", set: "" }])[0];
    expect(words(patientOnly).join("\n")).not.toContain("Changed by clinician");
  });

  it("lists a file question's files by name only (A-14)", () => {
    const input: DocInput = {
      ...SAMPLE_DOCUMENT,
      sets: [{
        id: "s", name: "Letters", validated: true, clinicianBy: "Validated by Nora Nurse",
        clinician: {
          id: "s", name: "Letters", pages: [{
            name: "p", title: "Letters", blocks: [], changes: [], prefilled: [],
            captures: [{ questionId: "q", kind: "file", title: "Your letters", rows: [{ fileId: "f1", name: "GP letter.pdf" }] }],
          }],
        },
      }],
    };
    const text = words(draw([newBlock("questionSet")], input)[0]).join("\n");
    expect(text).toContain("Your letters");
    expect(text).toContain("GP letter.pdf");
    expect(text).not.toContain("f1");
  });

  it("draws medication as a table whose header row repeats", () => {
    const input: DocInput = {
      ...SAMPLE_DOCUMENT,
      sets: [{
        id: "m", name: "Medicines", validated: true,
        clinician: {
          id: "m", name: "Medicines", pages: [{
            name: "p", title: "Medicines", blocks: [], changes: [], prefilled: [],
            captures: [{ questionId: "q", kind: "medication", title: "Your medicines", rows: [{ name: "Ramipril", dosage: "5 mg", frequency: "Daily" }] }],
          }],
        },
      }],
    };
    const unit = draw([newBlock("questionSet")], input)[0].units.find((u) => u.heading === "Your medicines")!;
    expect(unit.parts).toContainEqual({ kind: "table", columns: ["Name", "Dosage", "Frequency"], rows: [["Ramipril", "5 mg", "Daily"]] });
  });

  it("says when a block has nothing to show, rather than leaving it out", () => {
    const [tasks] = draw([newBlock("tasks")], { ...SAMPLE_DOCUMENT, tasks: [] });
    expect(words(tasks)).toEqual(["Tasks", "No tasks."]);
  });

  it("keeps a block on one page where it fits, and lets a long one run on", () => {
    const short = draw(PLATFORM_TEMPLATES.find((t) => t.name === "Anaesthetist summary")!.blocks);
    expect(short.every((b) => b.keepTogether)).toBe(true);

    const notes = Array.from({ length: FITS_ON_A_PAGE * 2 }, (_, i) => ({ text: `Note ${i}`, detail: "Nora Nurse" }));
    const [long] = draw([newBlock("generalNotes")], { ...SAMPLE_DOCUMENT, notes });
    expect(long.keepTogether).toBe(false);
    // A very long line still counts as several.
    const [wide] = draw([newBlock("generalNotes")], { ...SAMPLE_DOCUMENT, notes: [{ text: "x".repeat(95 * FITS_ON_A_PAGE), detail: "" }] });
    expect(wide.keepTogether).toBe(false);
  });

  it("says how much of each block and part must start on the same page: its heading with its first piece (test report 4, F-1)", () => {
    const meds = Array.from({ length: 40 }, (_, i) => ({ name: `Medicine ${i}`, dosage: "5 mg", frequency: "Daily" }));
    const input = {
      ...SAMPLE_DOCUMENT,
      sets: [{
        id: "m", name: "Medicines", validated: true,
        clinician: { id: "m", name: "Medicines", pages: [{ name: "p", title: "Medicines", blocks: [], changes: [], prefilled: [], captures: [{ questionId: "q", kind: "medication" as const, title: "Your medicines", rows: meds }] }] },
      }],
    };
    const [set] = draw([newBlock("questionSet")], input);
    const table = set.units.find((u) => u.parts.some((p) => p.kind === "table"))!;
    // The heading (1.2), the "Validated by" line (0.85), the header row and the first row (1.55 each).
    expect(table.lead).toBeCloseTo(1.2 + 0.85 + 1.55 * 2);
    // The set's name and "Validated answers" are only a heading for what follows (test report 5,
    // F-1): their lead is all of them, a part's gap, and the next part's lead.
    expect(set.units[0].lead).toBeCloseTo(1 + 0.85 + 0.6 + table.lead);
    expect(set.lead).toBeCloseTo(2.7 + set.units[0].lead); // the block's title with its first part's lead
    const [notes] = draw([newBlock("generalNotes")], { ...SAMPLE_DOCUMENT, notes: [{ text: "One", detail: "Nora Nurse" }, { text: "Two", detail: "" }] });
    expect(notes.units[0].lead).toBeCloseTo(1 + 0.85 + 0.25); // the first note, whole
  });
});

describe("the page's header and footer (DOC-02)", () => {
  const spaced = (s: string) => s.replaceAll("\u00A0", " ");

  it("names the patient on every page, so a loose page can be matched", () => {
    expect(spaced(pageHeader({ name: "Sam Sample", dateOfBirth: "1 January 1960", nationalIdLabel: "NHS number", nationalId: "000 000 0000", hospitalNumber: "EX1" })))
      .toBe("Sam Sample · Date of birth 1 January 1960 · NHS number 000 000 0000 · Hospital number EX1");
    // No identifier: it says so; no hospital number: left out.
    expect(spaced(pageHeader({ name: "Sam Sample", dateOfBirth: "1 January 1960", nationalIdLabel: "NHS number", nationalId: "", hospitalNumber: "" })))
      .toBe("Sam Sample · Date of birth 1 January 1960 · NHS number —");
  });

  it("keeps each label with its value when the header wraps (test report 1, C-1)", () => {
    const parts = pageHeader({ name: "Maximiliana Featherstonehaugh", dateOfBirth: "3 March 1950", nationalIdLabel: "NHS number", nationalId: "", hospitalNumber: "H1" }).split(" · ");
    expect(parts[0]).toBe("Maximiliana Featherstonehaugh"); // a long name may still wrap between its words
    for (const p of parts.slice(1)) expect(p).not.toContain(" "); // no break inside "NHS number —"
  });

  it("says which template, when and who made it", () => {
    expect(pageFooter({ templateName: "Full POA", generatedAt: "20 Nov 2026, 14:05", generatedBy: "Cara Clinician" }))
      .toBe("Full POA · Generated 20 Nov 2026, 14:05 by Cara Clinician");
  });

  it("names the file after the template, the patient and the day, without characters a file name can't hold", () => {
    expect(pdfFileName("Full POA", "Sam O'Sample", "2026-11-20")).toBe("Full POA - Sam O'Sample - 2026-11-20.pdf");
    expect(pdfFileName("A/B: letter?", "Sam  Sample", "2026-11-20")).toBe("A B letter - Sam Sample - 2026-11-20.pdf");
  });

  it("dates the file by the day where it's made", () => {
    expect(localDay(new Date(2026, 10, 3, 0, 30))).toBe("2026-11-03");
  });
});

describe("only characters the PDF's font can draw (test report 1, X-1)", () => {
  // A made-up font: letters, digits and spaces, but no emoji or stars.
  const has = (cp: number) => cp < 0x2000;

  it("replaces a character the font lacks with one mark, keeping the words after it", () => {
    expect(fitText("thumbs up 👍 end", has)).toBe(`thumbs up ${NOT_IN_FONT} end`);
    expect(fitText("star ⭐ end", has)).toBe(`star ${NOT_IN_FONT} end`);
    expect(fitText("Łukasz ≥", (cp) => cp < 0x2000 || cp === 0x2265)).toBe("Łukasz ≥");
  });

  it("makes one mark of an emoji built from several characters", () => {
    expect(fitText("a 👍🏽 b", has)).toBe(`a ${NOT_IN_FONT} b`); // with a skin tone
    expect(fitText("a 👨‍👩‍👧 b", has)).toBe(`a ${NOT_IN_FONT} b`); // joined with zero-width joiners
    expect(fitText("a ❤️ b", (cp) => cp < 0x2000 || cp === 0x2764)).toBe("a ❤ b"); // its emoji-style selector, which has no ink, dropped
  });

  it("keeps line breaks and spaces, which have no glyph of their own", () => {
    expect(fitText("one\ntwo\u00A0three", (cp) => cp > 0x20 && cp !== 0xa0)).toBe("one\ntwo\u00A0three");
  });

  it("fits every text on paper: the blocks, the header and the footer", () => {
    const blocks = draw([newBlock("header"), newBlock("generalNotes")], { ...SAMPLE_DOCUMENT, notes: [{ text: "Happy 👍", detail: "Nora 🩺" }] });
    const fitted = forFont({ blocks, header: "Sam 👍", footer: "Letter 🩺 · Generated" }, has);
    expect(fitted.header).toBe(`Sam ${NOT_IN_FONT}`);
    expect(fitted.footer).toBe(`Letter ${NOT_IN_FONT} · Generated`);
    expect(words(fitted.blocks[1]).join("\n")).toContain(`Happy ${NOT_IN_FONT}`);
    expect(words(fitted.blocks[1]).join("\n")).not.toMatch(/👍|🩺/u);
    expect(fitted.blocks[1].kind).toBe("generalNotes");
  });
});

describe("wordPieces: where the PDF may break a long word (test report 2, X-2)", () => {
  // "" between two pieces is a break that adds nothing; React-PDF adds a hyphen at any other.
  it("leaves a word that fits alone", () => {
    expect(wordPieces("plan")).toEqual(["plan"]);
    expect(wordPieces("O'Brien-Smith")).toEqual(["O'Brien-", "", "Smith"]);
    expect(wordPieces("  ")).toEqual(["  "]);
  });

  it("breaks a hyphenated name only after its own hyphens, adding none", () => {
    expect(wordPieces("Featherstonehaugh-Cholmondeley-Worthington-Montgomery")).toEqual(
      ["Featherstonehaugh-", "", "Cholmondeley-", "", "Worthington-", "", "Montgomery"]);
  });

  it("cuts a run longer than 30 characters with no hyphen into pieces, adding no hyphen", () => {
    expect(wordPieces("Wolfeschlegelsteinhausenbergerdorff")).toEqual(["Wolfeschlegelsteinha", "", "usenbergerdorff"]);
    expect(wordPieces("a".repeat(30))).toEqual(["a".repeat(30)]);
    expect(wordPieces("REF0123456789012345678901234567890").join("")).toBe("REF0123456789012345678901234567890");
  });

  it("never cuts a label joined to its value (C-1)", () => {
    const bound = "Date\u00A0of\u00A0birth\u00A030\u00A0September\u00A01948";
    expect(wordPieces(bound)).toEqual([bound]);
  });
});

// S74: a trust's text line may hold 2,000 characters, so a table row can be taller than a page. A
// row that tall must wrap rather than be kept whole, or React-PDF moves it to a page it doesn't fit
// and the rest of it is lost (the `Keep` note in pending.md, S73).
describe("tableRowLines: how tall one table row is", () => {
  it("counts a short row as about one line and a long text cell as many", () => {
    expect(tableRowLines(["Site", "Nose"])).toBeLessThan(2);
    expect(tableRowLines(["Site", "x".repeat(2000)])).toBeGreaterThan(FITS_ON_A_PAGE);
  });
  it("counts by the tallest cell of the row", () => {
    expect(tableRowLines(["Site", "x".repeat(48), "Nose"])).toBeGreaterThan(2);
  });
});
