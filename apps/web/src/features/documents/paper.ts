// A document on paper (S55, DOC-02): what each block puts in the PDF, in the template's order, as
// plain parts the PDF drawer (DocumentPdf.tsx) lays out. No React and no PDF library here, so the
// rules are tested on their own:
// - the same words as the screen's document (S54's DocumentView, the POA Summary's SetSection);
// - nothing to click: no links, no buttons, no tabs; a file is its name only (A-14);
// - which pieces stay on one page: a block that fits on a page isn't split; a longer one runs on,
//   but each summary, note, row and table row stays whole, and a table's header row repeats.
import {
  prefillChoiceText, prefillSourceText, startedFreshText, type BlockKind, type DocBlock, type DocItem, type DocRow, type DocSection, type PoaCapture,
} from "@poised/clinical";

/** A line of text; `tone` says how it's drawn (smaller and grey, bold, or a warning). */
export type PaperLine = { text: string; tone?: "dimmed" | "strong" | "warn" };

export type PaperPart =
  | { kind: "lines"; lines: PaperLine[] }
  /** Label and value pairs, the label in a column of its own so a long value wraps beside it. */
  | { kind: "rows"; rows: DocRow[] }
  /** Each item is kept whole: a line with a smaller one under it. */
  | { kind: "items"; items: DocItem[] }
  /** The header row repeats on every page the table runs onto; each row is kept whole. */
  | { kind: "table"; columns: string[]; rows: string[][] };

/**
 * A piece of a block with its own small heading, kept on one page where it fits. `lead`: about how
 * many lines of it must start on the same page: its heading with its first piece (a table's header
 * row and first row), so neither is left alone at the foot of a page (test report 4, F-1).
 */
export type PaperUnit = {
  heading?: string; parts: PaperPart[]; keepTogether: boolean; lead: number;
  /** Only a heading for the parts after it (a Question Set's name and whose answers): its lead takes in the next part's (test report 5, F-1). */
  intro?: boolean;
};

/**
 * One block on paper. `keepTogether`: the whole block fits on a page, so it isn't split. The header
 * block is the document's title: the template's name, with the hospital's under it.
 */
export type PaperBlock = { kind: BlockKind; title: string; subtitle?: string; units: PaperUnit[]; keepTogether: boolean; lead: number };

/**
 * How many lines of body text a block kept on one page may take: about 57 fit on A4 and 51 on
 * Letter under a 3-line page header (DocumentPdf.tsx's sizes), so this leaves room for the
 * estimate's error. A block estimated longer than this may be split.
 */
export const FITS_ON_A_PAGE = 45;
/** About how many characters fit on one line of body text, and in one table cell's line. */
const LINE_CHARS = 95;
const CELL_CHARS = 24;

const lines = (...ls: (PaperLine | false | "")[]): PaperPart => ({ kind: "lines", lines: ls.filter((l): l is PaperLine => !!l) });
const dimmed = (text: string): PaperLine => ({ text, tone: "dimmed" });
const lineCount = (text: string, width = LINE_CHARS) => Math.max(1, Math.ceil(text.length / width));

// What each part takes beyond its lines of text, in lines of body text (12.8 pt), from
// DocumentPdf.tsx's styles. A table row's padding and border is half a line again: counting a row
// as one line let a table of about 40 rows be kept on one page it didn't fit, and React-PDF then
// squeezed the page and lost its footer (verification 1, V-1).
const TABLE_ROW = 0.55; // 3 pt padding above and below, and the border
const LABEL_ROW = 0.15; // the gap under a label-and-value row
const ITEM = 0.25; // the gap under an item
const SMALL_LINE = 0.85; // a dimmed line, in a smaller size
const UNIT = 0.6; // the gap under a part's group
const UNIT_HEADING = 1.2;
const BLOCK = 2.7; // the block's title and the gap under the block

/**
 * How tall one table row is, in lines of body text. A row is drawn whole (never split) while it
 * fits on a page; a trust's text line may hold 2,000 characters (S74), so a row taller than
 * FITS_ON_A_PAGE must wrap instead, or React-PDF moves it to a page it doesn't fit and loses the
 * rest of it (DocumentPdf.tsx).
 */
export const tableRowLines = (cells: string[]) => Math.max(1, ...cells.map((c) => lineCount(c, CELL_CHARS))) + TABLE_ROW;

const tableRow = tableRowLines;
const lineHeight = (l: PaperLine) => (l.tone === "dimmed" ? SMALL_LINE : 1) * lineCount(l.text);
const rowHeight = (r: DocRow) => lineCount(r.value, LINE_CHARS - 30) + LABEL_ROW;
const itemHeight = (i: DocItem) => lineCount(i.text) + (i.detail ? SMALL_LINE : 0) + ITEM;
const sum = <T>(xs: T[], f: (x: T) => number) => xs.reduce((n, x) => n + f(x), 0);

/** An estimate of the lines a part takes on paper. */
function height(p: PaperPart): number {
  switch (p.kind) {
    case "lines":
      return sum(p.lines, lineHeight);
    case "rows":
      return sum(p.rows, rowHeight);
    case "items":
      return sum(p.items, itemHeight);
    case "table":
      return tableRow(p.columns) + sum(p.rows, tableRow);
  }
}

/** The lines of a part's first piece, which is never split: a line, a row, an item, or a table's header row with its first row. */
function firstPiece(p: PaperPart): number {
  switch (p.kind) {
    case "lines":
      return p.lines[0] ? lineHeight(p.lines[0]) : 0;
    case "rows":
      return p.rows[0] ? rowHeight(p.rows[0]) : 0;
    case "items":
      return p.items[0] ? itemHeight(p.items[0]) : 0;
    case "table":
      return tableRow(p.columns) + (p.rows[0] ? tableRow(p.rows[0]) : 0);
  }
}

/** A unit's lead: its heading and first piece, or, with a table, everything up to the table's first row. */
function lead(u: Pick<PaperUnit, "heading" | "parts">): number {
  const t = u.parts.findIndex((p) => p.kind === "table");
  const before = t < 0 ? 0 : sum(u.parts.slice(0, t), height);
  return (u.heading ? UNIT_HEADING : 0) + before + (u.parts[t < 0 ? 0 : t] ? firstPiece(u.parts[t < 0 ? 0 : t]) : 0);
}

const unitHeight = (u: Pick<PaperUnit, "heading" | "parts">) => (u.heading ? UNIT_HEADING : 0) + u.parts.reduce((n, p) => n + height(p), 0) + UNIT;

function unit(heading: string | undefined, ...parts: PaperPart[]): PaperUnit {
  const u = { heading, parts: parts.filter((p) => p.kind !== "lines" || p.lines.length > 0) };
  return { ...u, keepTogether: unitHeight(u) <= FITS_ON_A_PAGE, lead: lead(u) };
}

function block(kind: BlockKind, title: string, given: PaperUnit[]): PaperBlock {
  // From the last part back, so an intro's lead takes in the next part's, already worked out.
  const units = [...given];
  for (let i = units.length - 2; i >= 0; i--) {
    if (units[i].intro) units[i] = { ...units[i], lead: unitHeight(units[i]) + units[i + 1].lead };
  }
  return { kind, title, units, keepTogether: BLOCK + sum(units, unitHeight) <= FITS_ON_A_PAGE, lead: BLOCK + (units[0]?.lead ?? 0) };
}

/** The document's blocks on paper, in order. `day` formats a date (lib/format's formatDay). */
export function paperBlocks(blocks: DocBlock[], day: (iso: string) => string): PaperBlock[] {
  return blocks.map((b) => {
    if (b.kind === "header") return { kind: b.kind, title: b.templateName, subtitle: b.hospital, units: [], keepTogether: true, lead: 0 };
    if (b.empty !== undefined) return block(b.kind, b.title, [unit(undefined, lines(dimmed(b.empty)))]);
    switch (b.kind) {
      case "patientDetails":
      case "statusAsa":
      case "assessments":
      case "proms":
        return block(b.kind, b.title, [unit(undefined, { kind: "rows", rows: b.rows })]);
      // S73: a table per clinical record box, a row per line and a column per entry.
      case "observations": {
        const tables = b.tables.filter((t) => t.rows.length > 0);
        // Never a title with nothing under it: a block with no units could end a page on a heading.
        if (tables.length === 0) return block(b.kind, b.title, [unit(undefined, lines(dimmed("No clinical records entered.")))]);
        // The box's name is its own intro unit, as a Question Set's is: a unit heading above a table
        // leaves React-PDF unable to break inside the table, which pushes the whole box to the next
        // page and ends this one on a heading (S55's own rule).
        return block(b.kind, b.title, tables.flatMap((t) => [
          { ...unit(undefined, lines({ text: t.name, tone: "strong" })), intro: true },
          unit(undefined, { kind: "table", columns: t.columns, rows: t.rows }),
        ]));
      }
      case "tasks":
      case "generalNotes":
      case "files":
        return block(b.kind, b.title, [unit(undefined, { kind: "items", items: b.items })]);
      case "questionSet":
        return block(b.kind, b.title, b.sections.flatMap((s) => setUnits(s, day)));
      case "corrections":
        return block(b.kind, b.title, [unit(undefined, {
          kind: "table", columns: ["Question Set", "Question", "Patient answered", "Now"],
          rows: b.changes.map((c) => [c.set, c.question, c.patient, c.clinician]),
        })]);
    }
  });
}

/**
 * One Question Set's summary, as the POA Summary's SetSection draws it in a document (with no
 * links): its name and whose answers, then each Clinical Summary, each capture, the pre-filled
 * answers and, for validated answers, the clinician's changes.
 */
function setUnits(s: DocSection, day: (iso: string) => string): PaperUnit[] {
  const set = s.set;
  const choice = set.prefill && set.pages.some((p) => p.prefilled.length > 0) ? prefillChoiceText(set.prefill, day) : "";
  const fresh = startedFreshText(set.prefill, day);
  const out: PaperUnit[] = [{ ...unit(undefined, lines({ text: s.name, tone: "strong" }, dimmed(s.heading), choice && dimmed(choice), fresh && dimmed(fresh))), intro: true }];
  for (const p of set.pages) {
    for (const b of p.blocks) {
      out.push(unit(b.title, lines(
        dimmed(s.by),
        ...b.notes.map((n) => ({ text: s.validated && n.corrected ? `${n.text} (Changed by clinician)` : n.text })),
        b.comments !== "" && { text: `Clinical comments: ${b.comments}` },
      )));
    }
    for (const c of p.captures) out.push(unit(c.title, lines(dimmed(s.by)), capture(c)));
    if (p.prefilled.length > 0) {
      out.push(unit(`Pre-filled on ${p.title}`, lines(...p.prefilled.map((m) => ({
        text: `${m.title} — ${prefillSourceText(m.entry, day)}${m.changed ? `. Changed by patient: pre-filled “${m.was}”, patient answered “${m.now}”` : ""}`,
      })))));
    }
    if (s.validated && p.changes.length > 0) {
      out.push(unit(`Changed by the clinician on ${p.title}`, lines(...p.changes.map((c) => ({
        text: `${c.title} Patient answered “${c.patient}”, now “${c.clinician}”`,
      })))));
    }
  }
  return out;
}

const COLUMNS: Record<"medication" | "admissions", [string, string][]> = {
  medication: [["name", "Name"], ["dosage", "Dosage"], ["frequency", "Frequency"]],
  admissions: [["hospital", "Hospital Name"], ["anaesthetic", "Anaesthetic Type"], ["reason", "Reason for Admission"], ["year", "Year"]],
};

function capture(c: PoaCapture): PaperPart {
  if (c.kind === "file") return lines(...c.rows.map((r) => ({ text: String(r.name ?? "") }))); // the name only, never the file (A-14)
  if (c.kind === "bmi") {
    const r = c.rows[0] ?? {};
    return { kind: "rows", rows: [
      { label: "Height", value: `${String(r.height ?? "—")} cm` },
      { label: "Weight", value: `${String(r.weight ?? "—")} kg` },
      { label: "BMI", value: String(r.bmi ?? "—") },
    ] };
  }
  const cols = COLUMNS[c.kind];
  return { kind: "table", columns: cols.map(([, label]) => label), rows: c.rows.map((r) => cols.map(([k]) => String(r[k] ?? ""))) };
}

// --- Every page's header and footer ---

/** The patient on every page (S55), so a loose page can be matched: name, date of birth, identifier, hospital number. */
export function pageHeader(p: { name: string; dateOfBirth: string; nationalIdLabel: string; nationalId: string; hospitalNumber: string }): string {
  // Each label is joined to its value with no-break spaces, so a wrapped header never breaks inside
  // "NHS number —" (test report 1, C-1). The name keeps its spaces: a long one wraps between words.
  const bound = (label: string, value: string) => `${label} ${value}`.replace(/ /g, "\u00A0");
  const parts = [p.name, bound("Date of birth", p.dateOfBirth || "—"), bound(p.nationalIdLabel, p.nationalId || "—")];
  if (p.hospitalNumber) parts.push(bound("Hospital number", p.hospitalNumber));
  return parts.join(" · ");
}

/** Every page's footer (DOC-02): the template's name, when it was made and who made it. The page number is drawn beside it. */
export const pageFooter = (f: { templateName: string; generatedAt: string; generatedBy: string }): string =>
  `${f.templateName} · Generated ${f.generatedAt} by ${f.generatedBy}`;

/** "Full POA - Sam Sample - 2026-11-20.pdf", with any character a file name can't hold taken out. */
export function pdfFileName(templateName: string, patient: string, day: string): string {
  const clean = (s: string) => s.replace(/[\\/:*?"<>|]+/g, " ").replace(/\s+/g, " ").trim();
  return `${clean(templateName)} - ${clean(patient)} - ${day}.pdf`;
}

/** The day in the browser's time zone as YYYY-MM-DD, for a file name. */
export const localDay = (d: Date): string =>
  `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;

/** A run longer than this, with no hyphen or no-break space, may be cut (a reference in a narrow table cell). */
const LONG_RUN = 30;
const RUN_PIECES = /.{1,20}/gu;

/**
 * Where React-PDF may break a word that doesn't fit its line, as its hyphenation callback: the
 * pieces in order, with "" between two pieces where a break adds nothing. (React-PDF draws a
 * hyphen at a break between two non-empty pieces, which printed "Worthingt-" / "on" inside a
 * hyphenated name: test report 2, X-2.) A word breaks after each of its own hyphens; a run longer
 * than 30 characters with no hyphen is cut every 20, so it can't run out of a table cell. A label
 * joined to its value with no-break spaces (pageHeader) is never cut.
 */
export function wordPieces(word: string): string[] {
  if (!word.trim()) return [word];
  const pieces = word.split(/(?<=-)(?=.)/u).flatMap((p) =>
    [...p].length > LONG_RUN && !p.includes("\u00A0") ? p.match(RUN_PIECES) ?? [p] : [p]);
  return pieces.flatMap((p, i) => (i === 0 ? [p] : ["", p]));
}

/**
 * What the PDF prints in place of a character its font can't draw (an emoji such as 👍, a rare
 * symbol): the standard "can't be shown" mark. Without it React-PDF draws the character in a
 * fallback font that prints garbage over the next word (test report 1, X-1).
 */
export const NOT_IN_FONT = "\uFFFD";

// Characters with no ink of their own that build an emoji: the zero-width joiner and the
// text-style and emoji-style selectors. They're dropped; what they joined is checked on its own.
const JOINERS = /[\u200D\uFE0E\uFE0F]/gu;

/**
 * The text with each run of characters the font lacks (`has` is false) made one NOT_IN_FONT, so an
 * emoji built from several characters (a skin tone, a family) is one mark. Spaces and line breaks
 * are always kept: they have no glyph to draw.
 */
export function fitText(text: string, has: (codePoint: number) => boolean): string {
  let out = "";
  let missing = false;
  for (const ch of text.replace(JOINERS, "")) {
    const ok = /\s/u.test(ch) || has(ch.codePointAt(0)!);
    if (ok) out += ch;
    else if (!missing) out += NOT_IN_FONT;
    missing = !ok;
  }
  return out;
}

/** Every text that's drawn, fitted to the font: the blocks, the page header and the footer. */
export function forFont<T extends { blocks: PaperBlock[]; header: string; footer: string }>(drawn: T, has: (codePoint: number) => boolean): T {
  const fit = (v: unknown): unknown =>
    typeof v === "string" ? fitText(v, has)
      : Array.isArray(v) ? v.map(fit)
        : v && typeof v === "object" ? Object.fromEntries(Object.entries(v).map(([k, x]) => [k, k === "kind" || k === "tone" ? x : fit(x)]))
          : v;
  return { ...drawn, blocks: fit(drawn.blocks) as PaperBlock[], header: fitText(drawn.header, has), footer: fitText(drawn.footer, has) };
}
