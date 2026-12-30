import { describe, expect, it } from "vitest";
import { renderToBuffer } from "@react-pdf/renderer";
import { documentBlocks, newBlock, PLATFORM_TEMPLATES, SAMPLE_DOCUMENT, type DocBlock, type DocInput, type TemplateBlock } from "@poised/clinical";
import { CLEAR_OF_TAILS, descenderAt, fitToFont, fontCovers, PaperDocument, registerFonts, TITLE_RULE_GAP, TITLE_SIZE, type PdfMeta } from "./DocumentPdf";
import { FITS_ON_A_PAGE, fitText, NOT_IN_FONT, paperBlocks } from "./paper";

// The browser loads the fonts from their built address; here, from the files themselves.
const font = (name: string) => decodeURIComponent(new URL(`../../../../../node_modules/dejavu-fonts-ttf/ttf/${name}`, import.meta.url).pathname);
registerFonts(font("DejaVuSans.ttf"), font("DejaVuSans-Bold.ttf"));

const meta: PdfMeta = {
  paperSize: "A4", title: "Full POA", author: "Cara Clinician",
  header: "Sam Sample · Date of birth 1 January 1960 · NHS number 000 000 0000",
  footer: "Full POA · Generated 20 Nov 2026, 14:05 by Cara Clinician",
};

async function render(blocks: TemplateBlock[], m: PdfMeta = meta, input = SAMPLE_DOCUMENT) {
  const paper = paperBlocks(documentBlocks(blocks, { ...input, templateName: m.title }), (iso) => iso);
  const fitted = await fitToFont(paper, m); // as pdfBlob does
  const buffer = await renderToBuffer(<PaperDocument blocks={fitted.blocks} meta={fitted.meta} />);
  const raw = new TextDecoder("latin1").decode(buffer);
  return { raw, pages: raw.match(/\/Type \/Page\b/g)?.length ?? 0 };
}

describe("PaperDocument: the PDF itself (S55, React-PDF)", () => {
  it("is a real PDF of the Full POA", async () => {
    const { raw, pages } = await render(PLATFORM_TEMPLATES.find((t) => t.name === "Full POA")!.blocks);
    expect(raw.startsWith("%PDF-")).toBe(true);
    expect(pages).toBeGreaterThanOrEqual(1);
    expect(raw).toMatch(/\/MediaBox \[0 0 595\.28\d* 841\.89\d*\]/); // A4
    expect(raw).toContain("DejaVuSans"); // its own font, so every name's letters print
  });

  it("is laid out on the country's paper", async () => {
    const { raw } = await render([newBlock("header")], { ...meta, paperSize: "LETTER" });
    expect(raw).toMatch(/\/MediaBox \[0 0 612 792\]/);
  });

  it("draws every character in its own font: one it lacks is a mark, never the fallback font's garbage (test report 1, X-1)", async () => {
    const notes = [{ text: "Patient happy with plan 😀 thumbs up 👍 end ⭐", detail: "Nora Nurse 🩺" }];
    const { raw } = await render([newBlock("header"), newBlock("generalNotes")], { ...meta, header: "Sam 👍", footer: "Letter 🩺 · Generated" }, { ...SAMPLE_DOCUMENT, notes });
    expect(raw).toContain("DejaVuSans");
    expect(raw).not.toContain("Helvetica"); // React-PDF's fallback, which printed 👍 as "=M" over the next word
  });

  it("knows what DejaVu Sans can draw", async () => {
    const has = await fontCovers();
    expect(fitText("Łukasz Żółć-O'Brien · BMI ≥ 35 → ✓ “a” – b", has)).toBe("Łukasz Żółć-O'Brien · BMI ≥ 35 → ✓ “a” – b");
    expect(fitText("thumbs up 👍 end, star ⭐, 🩺", has)).toBe(`thumbs up ${NOT_IN_FONT} end, star ${NOT_IN_FONT}, ${NOT_IN_FONT}`);
    expect(has(NOT_IN_FONT.codePointAt(0)!)).toBe(true); // the mark itself prints
    expect(has(0xa0)).toBe(true); // the header's no-break space
  });

  it("runs a long document onto more pages", async () => {
    const notes = Array.from({ length: 150 }, (_, i) => ({ text: `Note ${i}: ${"a long line of words ".repeat(6)}`, detail: "Nora Nurse" }));
    const { pages } = await render([newBlock("header"), newBlock("generalNotes"), newBlock("tasks")], meta, { ...SAMPLE_DOCUMENT, notes });
    expect(pages).toBeGreaterThan(2);
  });
});

// --- Where the text lands on each page (verification 1, V-1) ---

type Matrix = [number, number, number, number, number, number];
const times = (m: Matrix, n: Matrix): Matrix => [
  m[0] * n[0] + m[1] * n[2], m[0] * n[1] + m[1] * n[3], m[2] * n[0] + m[3] * n[2], m[2] * n[1] + m[3] * n[3],
  m[4] * n[0] + m[5] * n[2] + n[4], m[4] * n[1] + m[5] * n[3] + n[5],
];

/**
 * For each page, how high each piece of text is drawn, in points from the bottom of the page.
 * React-PDF writes each page's drawing as a compressed stream that starts by flipping the page;
 * this follows its q/Q (save, restore) and cm/Tm (move) operators to each TJ (draw text).
 */
async function inflate(bytes: Uint8Array): Promise<string> {
  const stream = new Blob([bytes as BlobPart]).stream().pipeThrough(new DecompressionStream("deflate"));
  return new TextDecoder("latin1").decode(await new Response(stream).arrayBuffer());
}

/** A piece of text drawn: how high (points from the bottom of the page), whether it's bold, and its size. */
type Piece = { y: number; bold: boolean; size: number };
/** A line drawn (a border), as the box around its ends. */
type Stroke = { x0: number; x1: number; y0: number; y1: number };

/**
 * For each page, the text and the lines drawn. React-PDF writes each page's drawing as a compressed
 * stream that starts by flipping the page; this follows its q/Q (save, restore) and cm/Tm (move)
 * operators to each TJ (draw text) and each S (draw a line: a border is a path of m, l and c).
 */
async function pageMarks(pdf: Uint8Array): Promise<{ texts: Piece[]; strokes: Stroke[] }[]> {
  const raw = new TextDecoder("latin1").decode(pdf);
  // The bold font's name in the page's resources (React-PDF numbers them F1, F2…).
  const boldRefs = new Set([...raw.matchAll(/(\d+) 0 obj\s*<<[^>]*\/BaseFont \/\w+\+DejaVuSans-Bold/g)].map((m) => m[1]));
  const boldNames = new Set([...raw.matchAll(/\/(F\d+) (\d+) 0 R/g)].filter((m) => boldRefs.has(m[2])).map((m) => m[1]));
  const pages: { texts: Piece[]; strokes: Stroke[] }[] = [];
  for (const m of raw.matchAll(/\/Length (\d+)[^>]*>>\s*stream\r?\n/g)) {
    const start = m.index + m[0].length;
    // Exactly the stream's own length: Node 22.23 refuses the line break before "endstream" (the
    // pipeline's Node; 22 Dec), which other versions ignore.
    const ops = await inflate(pdf.subarray(start, start + Number(m[1])));
    if (!ops.startsWith("1 0 0 -1 0 ")) continue; // a font, not a page
    let ctm: Matrix = [1, 0, 0, 1, 0, 0];
    const saved: Matrix[] = [];
    let tm: Matrix = [1, 0, 0, 1, 0, 0];
    let nums: number[] = [];
    let name = "";
    let bold = false;
    let size = 0;
    let path: [number, number][] = [];
    const at = (x: number, y: number): [number, number] => [x * ctm[0] + y * ctm[2] + ctm[4], x * ctm[1] + y * ctm[3] + ctm[5]];
    const texts: Piece[] = [];
    const strokes: Stroke[] = [];
    for (const tok of ops.split(/\s+/)) {
      if (/^-?\d+(\.\d+)?$/.test(tok)) { nums.push(Number(tok)); continue; }
      if (tok.startsWith("/")) { name = tok.slice(1); nums = []; continue; }
      if (tok === "q") saved.push(ctm);
      else if (tok === "Q") ctm = saved.pop() ?? ctm;
      else if (tok === "cm") ctm = times(nums.slice(-6) as Matrix, ctm);
      else if (tok === "Tm") tm = nums.slice(-6) as Matrix;
      else if (tok === "Tf") { bold = boldNames.has(name); size = nums.at(-1) ?? 0; }
      else if (tok === "TJ" || tok === "Tj") texts.push({ y: times(tm, ctm)[5], bold, size });
      else if (tok === "m" || tok === "l" || tok === "c") path.push(at(nums.at(-2)!, nums.at(-1)!));
      else if (tok === "S" && path.length > 0) {
        const xs = path.map((p) => p[0]), ys = path.map((p) => p[1]);
        strokes.push({ x0: Math.min(...xs), x1: Math.max(...xs), y0: Math.min(...ys), y1: Math.max(...ys) });
        path = [];
      } else if (tok === "n" || tok === "f" || tok === "B") path = [];
      nums = [];
    }
    pages.push({ texts, strokes });
  }
  // Every check below loops over the pages, so finding none would pass without checking anything.
  expect(pages.length, "pages read from the PDF").toBe(raw.match(/\/Type \/Page\b/g)?.length);
  return pages;
}

async function textHeights(pdf: Uint8Array): Promise<number[][]> {
  return (await pageMarks(pdf)).map((p) => p.texts.map((t) => t.y));
}

/**
 * Every table on every page has a row under its header row (test report 4, F-1: a header row alone
 * at the foot of a page), and its frame is closed: each side line starts and ends on a line across
 * (F-2: no top line on a continued page, a side line hanging below the last row).
 */
async function expectWholeTables(blocks: DocBlock[], columns: number) {
  const paper = paperBlocks(blocks, (iso) => iso);
  const fitted = await fitToFont(paper, meta);
  const pages = await pageMarks(await renderToBuffer(<PaperDocument blocks={fitted.blocks} meta={fitted.meta} />));
  pages.forEach(({ texts, strokes }, i) => {
    const rows = new Map<number, Piece[]>();
    for (const t of texts) rows.set(Math.round(t.y), [...(rows.get(Math.round(t.y)) ?? []), t]);
    const headers = [...rows].filter(([, ps]) => ps.filter((p) => p.bold).length >= columns).map(([y]) => y);
    for (const y of headers) {
      expect(texts.some((t) => !t.bold && t.y < y - 5 && t.y > 50), `page ${i + 1}: a row under the header row at ${y}`).toBe(true);
    }
    // The page doesn't end on a heading: under its last bold line (a title, a heading, a table's
    // header row) there's body text (9.5 pt, not bold), or beside it (a label's value). A small grey
    // line under a heading isn't enough (test report 5: "Question Set 1" / "Validated answers").
    const bolds = texts.filter((t) => t.bold && t.y > 50);
    if (bolds.length > 0) {
      const lastBold = Math.min(...bolds.map((t) => t.y));
      const body = texts.some((t) => !t.bold && t.size === 9.5 && t.y > 50 && t.y <= lastBold + 1);
      expect(body, `page ${i + 1}: it doesn't end on a heading (the last bold line at ${lastBold.toFixed(1)})`).toBe(true);
    }
    const across = strokes.filter((s) => s.y1 - s.y0 < 2);
    const touches = (x: number, y: number) => across.some((h) => Math.abs(h.y0 - y) <= 1.5 && h.x0 - 1.5 <= x && x <= h.x1 + 1.5);
    for (const v of strokes.filter((s) => s.x1 - s.x0 < 2 && s.y1 - s.y0 >= 2)) {
      expect(touches(v.x0, v.y1), `page ${i + 1}: the side line at x ${v.x0.toFixed(1)} starts on a line (top ${v.y1.toFixed(1)})`).toBe(true);
      expect(touches(v.x0, v.y0), `page ${i + 1}: the side line at x ${v.x0.toFixed(1)} ends on a line (bottom ${v.y0.toFixed(1)})`).toBe(true);
    }
  });
  return pages.length;
}

/** Every page has its footer (in the bottom margin) and something between the header and the footer. */
async function expectSoundPages(blocks: DocBlock[], paperSize: PdfMeta["paperSize"] = "A4") {
  const paper = paperBlocks(blocks, (iso) => iso);
  const fitted = await fitToFont(paper, { ...meta, paperSize });
  const height = paperSize === "A4" ? 841.89 : 792;
  const pages = await textHeights(await renderToBuffer(<PaperDocument blocks={fitted.blocks} meta={fitted.meta} />));
  expect(pages.length).toBeGreaterThan(0);
  pages.forEach((ys, i) => {
    expect(ys.filter((y) => y > 0 && y < 50), `page ${i + 1}: its footer`).toHaveLength(2); // the template line and "Page N of M"
    expect(ys.some((y) => y > 70 && y < height - 70), `page ${i + 1}: something on it`).toBe(true);
  });
  return pages.length;
}

// Each sweep renders a few dozen PDFs: seconds on a busy machine, past Vitest's 5 s default.
const SWEEP = { timeout: 60_000 };

describe("a block kept on one page really fits one (verification 1, V-1)", SWEEP, () => {
  const change = (i: number) => ({ set: "About you", question: `Question ${i}`, patient: "Yes", clinician: "No" });
  const corrections = (n: number): DocBlock => ({ kind: "corrections", title: "Corrections", changes: Array.from({ length: n }, (_, i) => change(i)) });
  const header: DocBlock = { kind: "header", title: "Full POA", hospital: "Example Hospital", templateName: "Full POA" };
  const medicines = (n: number): DocInput => ({
    ...SAMPLE_DOCUMENT,
    sets: [{
      id: "m", name: "Medicines", validated: true,
      clinician: {
        id: "m", name: "Medicines", pages: [{
          name: "p", title: "Medicines", blocks: [], changes: [], prefilled: [],
          captures: [{ questionId: "q", kind: "medication", title: "Your medicines", rows: Array.from({ length: n }, (_, i) => ({ name: `Medicine ${i}`, dosage: "5 mg", frequency: "Daily" })) }],
        }],
      },
    }],
  });

  it("a table of 30, 40 or 44 corrections", async () => {
    expect(await expectSoundPages([header, corrections(30)])).toBeGreaterThanOrEqual(1);
    expect(await expectSoundPages([header, corrections(40)])).toBeGreaterThanOrEqual(2); // 40 rows of about 19 pt don't fit one page
    await expectSoundPages([header, corrections(44)]);
  });

  it("a medication list of 40", async () => {
    const blocks = documentBlocks([newBlock("header"), newBlock("questionSet")], { ...medicines(40), templateName: "Full POA" });
    expect(await expectSoundPages(blocks)).toBeGreaterThanOrEqual(2);
  });

  it("each kind of part at the estimate's limit", async () => {
    const rows = Array.from({ length: FITS_ON_A_PAGE - 3 }, (_, i) => ({ label: `Reading ${i}`, value: "120/80 mmHg" }));
    await expectSoundPages([header, { kind: "statusAsa", title: "Status and ASA", rows }]);
    const items = Array.from({ length: Math.floor((FITS_ON_A_PAGE - 2) / 2) }, (_, i) => ({ text: `Note ${i}`, detail: "Nora Nurse" }));
    await expectSoundPages([header, { kind: "generalNotes", title: "General notes", items }]);
    for (let n = 25; n <= 44; n++) {
      await expectSoundPages([header, corrections(n)]);
      await expectSoundPages([header, corrections(n)], "LETTER"); // the shorter paper
    }
    await expectSoundPages([header, { kind: "statusAsa", title: "Status and ASA", rows }], "LETTER");
  });
});

describe("a table that runs onto the next page (test report 4)", SWEEP, () => {
  const header: DocBlock = { kind: "header", title: "Full POA", hospital: "Example Hospital", templateName: "Full POA" };
  // Filler of a growing height, so the tables under it start at every point down the page.
  const readings = (n: number): DocBlock => ({
    kind: "statusAsa", title: "Status and ASA", rows: Array.from({ length: n }, (_, i) => ({ label: `Reading ${i}`, value: "120/80 mmHg" })),
  });
  const medicines = (n: number): DocInput => ({
    ...SAMPLE_DOCUMENT,
    sets: [{
      id: "m", name: "Medicines", validated: true,
      clinician: {
        id: "m", name: "Medicines", pages: [{
          name: "p", title: "Medicines", blocks: [], changes: [], prefilled: [],
          captures: [{ questionId: "q", kind: "medication", title: "Please add the prescribed medications you are taking", rows: Array.from({ length: n }, (_, i) => ({ name: `Medicine ${i}`, dosage: "5 mg", frequency: "Daily" })) }],
        }],
      },
    }],
  });
  const change = (i: number) => ({ set: "About you", question: `Question ${i}`, patient: "Yes", clinician: "No" });

  it("starts its header row only with a row under it, wherever the table starts", async () => {
    const meds = documentBlocks([newBlock("questionSet")], { ...medicines(40), templateName: "Full POA" });
    for (let n = 0; n <= 44; n += 2) {
      expect(await expectWholeTables([header, readings(n), ...meds], 3)).toBeGreaterThanOrEqual(2);
    }
  });

  it("the Corrections table too", async () => {
    const corrections: DocBlock = { kind: "corrections", title: "Corrections", changes: Array.from({ length: 50 }, (_, i) => change(i)) };
    for (let n = 0; n <= 44; n += 2) await expectWholeTables([header, readings(n), corrections], 4);
  });

  it("never leaves a block's title alone at the foot of a page", async () => {
    const notes = (n: number) => documentBlocks([newBlock("generalNotes")], {
      ...SAMPLE_DOCUMENT, templateName: "Full POA", notes: Array.from({ length: n }, (_, i) => ({ text: `Note ${i}`, detail: "Nora Nurse" })),
    });
    for (let n = 0; n <= 44; n += 2) await expectWholeTables([header, readings(n), ...notes(30)], 99);
  });

  // S73: a clinical record box is a table too, a row per line and a column per entry.
  it("a clinical records box is a whole table, wherever it starts", async () => {
    const records: DocBlock = {
      kind: "observations", title: "Clinical records",
      tables: [
        { key: "vitals", name: "Vital signs", columns: ["Line", "1 March", "8 March"], rows: Array.from({ length: 12 }, (_, i) => [`Line ${i}`, "120/80", "124/84"]) },
        { key: "bloods", name: "Blood results", columns: ["Line", "1 March"], rows: Array.from({ length: 10 }, (_, i) => [`Blood ${i}`, "140 High"]) },
      ],
    };
    for (let n = 0; n <= 44; n += 4) await expectWholeTables([header, readings(n), records], 2);
  });

  it("a short table that fits is a closed box", async () => {
    const corrections: DocBlock = { kind: "corrections", title: "Corrections", changes: [change(1), change(2)] };
    expect(await expectWholeTables([header, corrections], 4)).toBe(1);
  });
});

// S67 (S62's walkthrough leftover): the rule under the document title touched the tail of the "y"
// in "Anaesthetist summary". The gap is now larger than the font's own descender at that size, so
// no letter can reach the line.
describe("the document title and the rule under it", () => {
  it("leaves clear daylight under the font's tails", async () => {
    const drop = await descenderAt(TITLE_SIZE); // 3.77 pt for DejaVu Sans Bold at 16 pt
    expect(drop).toBeGreaterThan(0);
    // The old gap was 4 pt: 0.23 pt clear of the tail, which on paper is touching it. CLEAR_OF_TAILS
    // is the daylight a reader can see.
    expect(TITLE_RULE_GAP).toBeGreaterThanOrEqual(drop + CLEAR_OF_TAILS);
  });

  it("still draws a title with a tail in it", async () => {
    const { raw } = await render([newBlock("header")], { ...meta, title: "Anaesthetist summary" });
    expect(raw.startsWith("%PDF-")).toBe(true);
  });
});
