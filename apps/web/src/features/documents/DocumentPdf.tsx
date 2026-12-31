// A document as a real PDF (S55 answers 1, D-3): React-PDF (@react-pdf/renderer) builds the file in
// the browser from paper.ts's parts. No HTML is printed: the PDF is the same in every browser, with
// the patient's header and the footer on every page and "Page N of M". It's loaded only when a
// clinician presses Print or Download PDF (PdfButtons.tsx imports it then), so the library and
// its font stay out of every other page.
//
// For a reviewer who doesn't read TypeScript: React-PDF's <Page>, <View> and <Text> are like a
// page, a box and a line of text. `fixed` draws an element on every page (the header, the footer,
// a table's header row); `wrap={false}` keeps an element on one page (moved to the next page whole
// if it doesn't fit); `minPresenceAhead` moves an element to the next page unless that much of what
// follows it fits on this one (see Keep).
import { Document, Font, Page, pdf, StyleSheet, Text, View } from "@react-pdf/renderer";
import { FITS_ON_A_PAGE, forFont, tableRowLines, wordPieces, type PaperBlock, type PaperPart, type PaperUnit } from "./paper";

/** What every page says besides the blocks, and the paper (the country's PAPER_SIZE). */
export type PdfMeta = { paperSize: "A4" | "LETTER"; title: string; author: string; header: string; footer: string };

const FAMILY = "DejaVu Sans";
let registered = false;

/**
 * The PDF's font: DejaVu Sans, embedded (only the letters used), so any name prints, "Łukasz" or
 * "≥ 35" too; PDF's built-in fonts have only Western European letters. Once per page load.
 */
export function registerFonts(regular: string, bold: string) {
  if (registered) return;
  Font.register({ family: FAMILY, fonts: [{ src: regular }, { src: bold, fontWeight: 700 }] });
  // Where a word may break (paper.ts's wordPieces): after its own hyphens, or anywhere in a run too
  // long for a narrow column; never with a hyphen added (test report 2, X-2).
  Font.registerHyphenationCallback(wordPieces);
  registered = true;
}

/** The PDF file for a document. */
export async function pdfBlob(blocks: PaperBlock[], meta: PdfMeta): Promise<Blob> {
  const [regular, bold] = await Promise.all([
    import("dejavu-fonts-ttf/ttf/DejaVuSans.ttf?url"),
    import("dejavu-fonts-ttf/ttf/DejaVuSans-Bold.ttf?url"),
  ]);
  registerFonts(regular.default, bold.default);
  const fitted = await fitToFont(blocks, meta);
  return pdf(<PaperDocument blocks={fitted.blocks} meta={fitted.meta} />).toBlob();
}

/**
 * Whether both weights of the PDF's font can draw a character (fontkit, through React-PDF's font
 * store; loads the fonts the first time).
 */
export async function fontCovers(): Promise<(codePoint: number) => boolean> {
  const fonts = [400, 700].map((fontWeight) => Font.getFont({ fontFamily: FAMILY, fontWeight }));
  await Promise.all(fonts.map((f) => f.load()));
  return (cp) => fonts.every((f) => f.data?.hasGlyphForCodePoint(cp) ?? false);
}

/**
 * The document with every character the font lacks replaced by one mark (paper.ts's fitText).
 * React-PDF would otherwise draw it in its fallback font, which prints garbage over the next word
 * (an emoji such as 👍 came out as "=M"; test report 1, X-1).
 */
export async function fitToFont(blocks: PaperBlock[], meta: PdfMeta): Promise<{ blocks: PaperBlock[]; meta: PdfMeta }> {
  const fitted = forFont({ blocks, header: meta.header, footer: meta.footer }, await fontCovers());
  return { blocks: fitted.blocks, meta: { ...meta, header: fitted.header, footer: fitted.footer } };
}

/** The document title's size in points. */
export const TITLE_SIZE = 16;

/**
 * The gap in points between the document title and the rule under it (S67; S62's walkthrough
 * leftover). It was 4, and the tail of a "y" in "Anaesthetist summary" touched the line.
 * `descenderAt` says how far a tail really drops at this size, and DocumentPdf.test.tsx holds the
 * two apart, so this can't quietly shrink again.
 */
export const TITLE_RULE_GAP = 10;

/** The daylight a reader can see under a tail, in points: the old 4 pt gap cleared it by 0.23 pt. */
export const CLEAR_OF_TAILS = 2;

/**
 * How far below the baseline the font's tails drop, in points, at `size` (fontkit's own metrics for
 * the embedded DejaVu Sans; loads the fonts the first time, as fontCovers does).
 */
export async function descenderAt(size: number): Promise<number> {
  const font = Font.getFont({ fontFamily: FAMILY, fontWeight: 700 });
  await font.load();
  const data = font.data!;
  return (Math.abs(data.descent) / data.unitsPerEm) * size;
}

// Black on white, no shadows; sizes in points (1/72 inch).
const s = StyleSheet.create({
  page: { fontFamily: FAMILY, fontSize: 9.5, lineHeight: 1.35, color: "#000", paddingTop: 24, paddingBottom: 54, paddingHorizontal: 46 },
  // In the page's flow, not placed absolutely: a long name wraps the header onto more lines, and
  // each page's content starts below it however many (test report 2, X-1: it ran into the page).
  header: { fontSize: 8, borderBottom: "0.5pt solid #000", paddingBottom: 4, marginBottom: 18 },
  // Not a row: a row holding the page number (drawn per page) is placed off the page by React-PDF
  // 4.9; the page number sits at the right on its own instead.
  footer: { position: "absolute", bottom: 22, left: 46, right: 46, fontSize: 8, borderTop: "0.5pt solid #000", paddingTop: 4 },
  footerText: { paddingRight: 80 },
  pageNumber: { position: "absolute", right: 0, top: 4 },
  hospital: { fontSize: 9 },
  docTitle: { fontSize: TITLE_SIZE, fontWeight: 700, marginBottom: TITLE_RULE_GAP },
  rule: { borderBottom: "1pt solid #000", marginBottom: 12 },
  block: { marginBottom: 14 },
  blockTitle: { fontSize: 12, fontWeight: 700, marginBottom: 4 },
  unit: { marginBottom: 7 },
  unitHeading: { fontSize: 10, fontWeight: 700, marginBottom: 1 },
  dimmed: { fontSize: 8, color: "#333" },
  strong: { fontSize: 10.5, fontWeight: 700 },
  warn: { fontWeight: 700 },
  row: { flexDirection: "row", marginBottom: 1.5 },
  label: { width: 150, fontWeight: 700, paddingRight: 8 },
  value: { flex: 1 },
  item: { marginBottom: 3 },
  // Each row draws its own frame, the header row its top line too, so each page's part of a table
  // is a closed box. A frame on the table itself loses its top line on a continued page and runs
  // its side line down to the bottom margin (test report 4, F-2).
  table: { marginTop: 2 },
  tr: { flexDirection: "row", borderBottom: "0.5pt solid #000", borderLeft: "0.5pt solid #000" },
  headerRow: { flexDirection: "row", borderTop: "0.5pt solid #000", borderBottom: "0.5pt solid #000", borderLeft: "0.5pt solid #000" },
  th: { flex: 1, padding: 3, fontWeight: 700, borderRight: "0.5pt solid #000" },
  td: { flex: 1, padding: 3, borderRight: "0.5pt solid #000" },
});

/** A line of body text in points (the page's font size and line height): paper.ts counts in lines. */
const LINE = 9.5 * 1.35;

/**
 * Nothing drawn: it moves itself and what follows to the next page unless about `lines` lines of
 * what follows fit on this one, so a heading isn't left alone at the foot of a page, nor a table's
 * header row with no row under it (test report 4, F-1). It goes *before* a block or part: React-PDF
 * never breaks before the first thing in a box, so `minPresenceAhead` on a block's own title did
 * nothing, and a table's repeated header row counts as something on the page, keeping the table there.
 */
function Keep({ lines }: { lines: number }) {
  return lines > 0 ? <View minPresenceAhead={lines * LINE} /> : null;
}

export function PaperDocument({ blocks, meta }: { blocks: PaperBlock[]; meta: PdfMeta }) {
  return (
    <Document title={meta.title} author={meta.author} creator="Preopsis" producer="Preopsis">
      <Page size={meta.paperSize} style={s.page}>
        <Text fixed style={s.header}>{meta.header}</Text>
        {blocks.flatMap((b, i) => [<Keep key={`k${i}`} lines={b.lead} />, <Block key={`${b.kind}${i}`} block={b} />])}
        <View fixed style={s.footer}>
          <Text style={s.footerText}>{meta.footer}</Text>
          <Text style={s.pageNumber} render={({ pageNumber, totalPages }) => `Page ${pageNumber} of ${totalPages}`} />
        </View>
      </Page>
    </Document>
  );
}

function Block({ block: b }: { block: PaperBlock }) {
  if (b.kind === "header") {
    return (
      <View wrap={false}>
        {b.subtitle && <Text style={s.hospital}>{b.subtitle}</Text>}
        <Text style={s.docTitle}>{b.title}</Text>
        <View style={s.rule} />
      </View>
    );
  }
  return (
    <View style={s.block} wrap={!b.keepTogether}>
      <Text style={s.blockTitle}>{b.title}</Text>
      {/* The first part's lead is in the block's own (before the block, with its title). */}
      {b.units.flatMap((u, i) => [i > 0 && <Keep key={`k${i}`} lines={u.lead} />, <Unit key={i} unit={u} />])}
    </View>
  );
}

function Unit({ unit: u }: { unit: PaperUnit }) {
  return (
    <View style={s.unit} wrap={!u.keepTogether}>
      {u.heading && <Text style={s.unitHeading}>{u.heading}</Text>}
      {u.parts.map((p, i) => <Part key={i} part={p} />)}
    </View>
  );
}

function Part({ part: p }: { part: PaperPart }) {
  switch (p.kind) {
    case "lines":
      return <>{p.lines.map((l, i) => <Text key={i} style={l.tone ? s[l.tone] : undefined}>{l.text}</Text>)}</>;
    case "rows":
      return (
        <>
          {p.rows.map((r, i) => (
            <View key={i} style={s.row} wrap={false}>
              <Text style={s.label}>{r.label}</Text>
              <Text style={s.value}>{r.value || "—"}</Text>
            </View>
          ))}
        </>
      );
    case "items":
      return (
        <>
          {p.items.map((it, i) => (
            <View key={i} style={s.item} wrap={false}>
              <Text>{it.text}</Text>
              {it.detail !== "" && <Text style={s.dimmed}>{it.detail}</Text>}
            </View>
          ))}
        </>
      );
    case "table":
      return (
        <View style={s.table}>
          <View style={s.headerRow} fixed>{p.columns.map((c) => <Text key={c} style={s.th}>{c}</Text>)}</View>
          {p.rows.map((r, i) => (
            // A row is kept whole while it fits on a page; one taller than that (a trust's text
            // line holds 2,000 characters, S74) wraps, so all of it is printed.
            <View key={i} style={s.tr} wrap={tableRowLines(r) > FITS_ON_A_PAGE}>{r.map((c, j) => <Text key={j} style={s.td}>{c}</Text>)}</View>
          ))}
        </View>
      );
  }
}
