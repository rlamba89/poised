// The Clinical records card's small rules (plan C7, session S46; plan C11, session S73; OBS-01–03):
// how a value reads, its history lines, the soft warning, and a form turned into a request. Go
// checks the hard limits (internal/observation); which values count, the hospital BMI, High and Low
// and the table itself are @poised/clinical's (observations.ts, records.ts).
import {
  byTime, hospitalBmi, outsideUsual, recordTable, type Box, type DocTable, type Level, type ObservationRanges, type RecordCell, type RecordColumn,
  type RecordLine, type RecordTable, type Reading,
} from "@poised/clinical";
import { observationUnit } from "@/lib/config";
import { formatDateTime, formatDayOf } from "@/lib/format";
import { fromLocalInput, toLocalInput } from "@/lib/localTime";

/**
 * One line of a box as GET …/observations sends it. `type` says what it holds — a number (its
 * measures), text, a choice, yes/no or a date — and S74's trust lines carry their choices, whether
 * they are the trust's own and whether they are retired (shown where the patient has values on
 * them, taking no new one).
 */
export type ObservationKind = {
  key: string; label: string; measures: string[];
  type: "number" | "text" | "choice" | "yesno" | "date";
  options?: { id: string; label: string; abnormal?: boolean }[];
  trust?: boolean;
  retired?: boolean;
};
export type ObservationMeasure = { key: string; label: string; unit: string; decimals: number; bySex?: boolean };

/** GET …/observations. */
export type ObservationsView = {
  readings: Reading[];
  /** S73: the boxes, in the order the cards are shown, each with its lines (S74: the trust's too). */
  boxes: Box[];
  kinds: ObservationKind[];
  measures: ObservationMeasure[];
  ranges: ObservationRanges;
  maxNote: number;
};

const measureOf = (view: ObservationsView, key: string) => view.measures.find((m) => m.key === key);
export const kindOf = (view: ObservationsView, key: string) => view.kinds.find((k) => k.key === key);
export const boxOf = (view: ObservationsView, key: string) => view.boxes.find((b) => b.key === key);

/** What the table needs to know about each line (S74): its type and, for a choice, its choices. */
export const linesOf = (view: ObservationsView): Record<string, RecordLine> =>
  Object.fromEntries(view.kinds.map((k) => [k.key, { type: k.type, options: k.options }]));

/** The lines of a box a new entry may fill in: a retired line takes no new value (S74). */
export const formLines = (view: ObservationsView, box: Box): string[] =>
  box.kinds.filter((kind) => !kindOf(view, kind)?.retired);

/** Whether a line is retired, so it is shown only where this patient has values on it. */
export const lineRetired = (view: ObservationsView, kind: string): boolean => !!kindOf(view, kind)?.retired;

/** The unit a measure is shown in: the country's for glucose and temperature (GET /api/config, A-20), else the stored one. */
export const unitOf = (measure: string, stored: string) => observationUnit(measure) ?? stored;

/**
 * "82.5 kg", "128/82 mmHg", an ECG's note, a choice's own words, or a date (S74); without the unit
 * where the table's row carries it. A date is the same day in every time zone (formatDayOf).
 */
export function valueText(r: Reading, view: ObservationsView, withUnit = true): string {
  if (r.valueDate) return formatDayOf(r.valueDate);
  if (r.value === null) return r.note ?? "";
  const kind = kindOf(view, r.kind);
  const keys = kind?.measures ?? [r.kind];
  const fixed = (v: number, key: string) => {
    const m = measureOf(view, key);
    return m ? v.toFixed(m.decimals) : String(v);
  };
  const first = measureOf(view, keys[0]);
  const unit = withUnit ? unitOf(keys[0], first?.unit ?? r.unit ?? "") : "";
  const shown = r.value2 !== null && keys[1] ? `${fixed(r.value, keys[0])}/${fixed(r.value2, keys[1])}` : fixed(r.value, keys[0]);
  return unit ? `${shown} ${unit}` : shown;
}

/** A line's name with its unit, for the table's row and the form's box: "Haemoglobin (g/L)", "ECG". */
export function lineLabel(view: ObservationsView, kind: string): string {
  const k = kindOf(view, kind);
  if (!k) return kind;
  const units = [...new Set(k.measures.map((m) => unitOf(m, measureOf(view, m)?.unit ?? "")).filter(Boolean))];
  return units.length === 1 ? `${k.label} (${units[0]})` : k.label;
}

/**
 * High or Low in words (never colour alone, WCAG 2.2 AA). A line whose usual range is one per sex
 * is marked for nobody else (S73 answers 2): the table says why underneath, once (unmarkedLines).
 */
export const LEVEL_WORDS: Record<Level, string> = { usual: "", high: "High", low: "Low", noRange: "", abnormal: "Abnormal" };

/**
 * What a cell shows: the value, then High, Low or Abnormal. A choice reads "Positive, Abnormal"
 * (S74 answers 3), because the mark is about the choice rather than about a number's size.
 */
export const cellText = (cell: RecordCell, view: ObservationsView): string =>
  [valueText(cell.reading, view, false), LEVEL_WORDS[cell.level]].filter(Boolean).join(cell.level === "abnormal" ? ", " : " ");

/**
 * The change between the last two values that count on a line: "+15", "−0.4", "+4/−2" for a blood
 * pressure, or "" where there's only one value. A real minus sign, not a hyphen.
 */
export function changeText(view: ObservationsView, kind: string, change: number[] | undefined): string {
  if (!change || change.length === 0) return "";
  const measures = kindOf(view, kind)?.measures ?? [kind];
  const parts = change.map((n, i) => {
    const shown = Math.abs(n).toFixed(measureOf(view, measures[i] ?? kind)?.decimals ?? 0);
    return Number(shown) === 0 ? "0" : `${n > 0 ? "+" : "\u2212"}${shown}`;
  });
  return parts.every((p) => p === "0") ? "No change" : parts.join("/");
}

/**
 * The lines of a box nothing is marked on, because their usual range is one per sex and the
 * patient's recorded sex is neither male nor female (S73 answers 2).
 */
export const unmarkedLines = (t: RecordTable, view: ObservationsView): string[] =>
  t.lines.filter((l) => t.columns.some((c) => c.cells[l.kind]?.level === "noRange")).map((l) => lineLabel(view, l.kind));

/** A column's heading: its date, with the time too where another column shares its day. */
export const columnHeading = (c: RecordColumn, day: (iso: string) => string, dayTime: (iso: string) => string) =>
  (c.withTime ? dayTime : day)(c.at);

/** One entry a column holds: when it was measured, and the values of it that still count. */
export type ColumnEntry = { entryId: string; at: string; values: string[] };

/**
 * The entries a column holds, oldest first, each with its own values in the box's line order.
 *
 * Entries of one day share a column while no line repeats (records.ts), so a column's … may stand
 * for more than one entry. It names each of them and marks each on its own, because marking "the
 * entry" of a merged column took only the first away and left the rest under the same heading,
 * with no way to reach them (S73 verification 1, F-1).
 */
export function columnEntries(t: RecordTable, c: RecordColumn, view: ObservationsView): ColumnEntry[] {
  return c.entryIds.flatMap((entryId) => {
    const cells = t.box.kinds.map((kind) => c.cells[kind]).filter((cell): cell is RecordCell => cell?.reading.entryId === entryId);
    if (cells.length === 0) return []; // every value of it was corrected into another entry or marked
    const at = cells.map((cell) => cell.reading.takenAt).sort((a, b) => Date.parse(a) - Date.parse(b))[0];
    return [{ entryId, at, values: cells.map((cell) => `${lineLabel(view, cell.reading.kind)}: ${cellText(cell, view)}`) }];
  });
}

/** The … panel's heading, and the button's name: one entry, or the several the column holds. */
export const entryActionsTitle = (entries: number, when: string) =>
  `The ${entries === 1 ? "entry" : `${entries} entries`} of ${when}`;

/**
 * What marking takes away. Over a column of several entries the words say "one of these entries",
 * because words written for one read as if a single press would take the lot (S73 test report 2,
 * found while exploring 5).
 */
export const entryActionsNote = (entries: number) =>
  entries === 1
    ? "Mark a whole entry entered in error, for example when another patient's results were typed in. " +
      "Every value of it that still counts stops counting and stays in the history."
    : "Mark one of these entries entered in error, for example when another patient's results were typed in. " +
      "Every value of that entry that still counts stops counting and stays in the history.";

/**
 * The standing line over a column of several entries. It claims they were "measured at different
 * times" only where their times really differ: readings used to be saved one at a time, so every
 * column of a pre-S73 episode holds entries of the very same minute (S73 test report 3, found
 * while exploring 1). The times come formatted, because that is what the clinician reads.
 */
export const entryCountNote = (whens: string[]) =>
  `This column holds ${whens.length} entries${new Set(whens).size === whens.length ? ", measured at different times" : ""}. ` +
  "Each is marked on its own.";

/**
 * Each entry's button name, in the entries' own order. Several buttons of a column carry the same
 * words, so each says which entry it is for; where two share a minute the time alone told them
 * apart to nobody, so the values are named too (S73 test report 3, found while exploring 1). One
 * entry needs no name: its own words are enough.
 */
export function entryActionNames(entries: ColumnEntry[], when: (iso: string) => string): (string | undefined)[] {
  if (entries.length < 2) return entries.map(() => undefined);
  const whens = entries.map((e) => when(e.at));
  return entries.map((e, i) => {
    const clash = whens.some((w, j) => j !== i && w === whens[i]);
    return `Mark the entry entered in error: ${[`measured ${whens[i]}`, ...(clash ? e.values : [])].join(", ")}`;
  });
}

/**
 * The scroll box's name for a screen reader: the box and how many columns it holds. Columns, not
 * entries, because entries of one day share a column (S73 test report 1, found while exploring).
 */
export const tableName = (t: RecordTable) =>
  `${t.box.label}, ${t.columns.length} ${t.columns.length === 1 ? "column" : "columns"}`;

/**
 * Every box of the episode as a table (S73), in the order the API sends them. A retired box (S74) is
 * left out unless this patient has entries in it: it is shown where it is needed and nowhere else.
 */
export const tablesOf = (view: ObservationsView, sex: string, dayOf: (iso: string) => string): RecordTable[] =>
  view.boxes.map((box) => recordTable(box, view.readings, view.ranges, sex, dayOf, linesOf(view)))
    .filter((t) => !t.box.retired || t.columns.length > 0 || t.inError.length > 0);

/**
 * Each box as a document's or the POA Summary's table: a row per line that has a value, the last
 * `limit` columns, and the hospital BMI under Vital signs. `day` and `dayTime` format a time.
 */
export function recordDocTables(view: ObservationsView, sex: string, day: (iso: string) => string, dayTime: (iso: string) => string, limit: number): DocTable[] {
  return tablesOf(view, sex, day).map((t) => {
    const columns = t.columns.slice(-limit);
    const rows = t.lines.filter((l) => l.filled).map((l) => [
      lineLabel(view, l.kind),
      ...columns.map((c) => (c.cells[l.kind] ? cellText(c.cells[l.kind], view) : "\u2014")),
    ]);
    // The hospital BMI (OBS-04) is worked out, not recorded, so it goes in the newest column only.
    const bmi = t.box.key === "vitals" ? hospitalBmi(view.readings) : undefined;
    if (bmi) rows.push(["Hospital BMI", ...columns.map((_, i) => (i === columns.length - 1 ? String(bmi.bmi) : "\u2014"))]);
    return { key: t.box.key, name: t.box.label, columns: ["Line", ...columns.map((c) => columnHeading(c, day, dayTime))], rows };
  });
}

/** The hospital BMI line (OBS-04). */
export function hospitalBmiText(readings: Reading[]): string {
  const b = hospitalBmi(readings);
  return b ? `${b.bmi} (measured ${formatDateTime(b.at)})` : "Not measured yet (needs a height and a weight)";
}

/**
 * The POA Summary's Hospital BMI row, or null for no row (observations off, or still loading). A
 * failed load says so: a BMI that exists but didn't load mustn't look like observations being off.
 */
export function hospitalBmiRow(view: ObservationsView | "off" | null, error: string): string | null {
  if (view === "off") return null;
  if (view) return hospitalBmiText(view.readings);
  return error ? "Couldn't be loaded" : null;
}

/** Who entered it and when it was measured; a correction's reason. */
export const historyLine = (r: Reading) =>
  `Measured ${formatDateTime(r.takenAt)} · ${r.corrects ? `corrected by ${r.enteredByName}: ${r.reason}` : `entered by ${r.enteredByName}`}`;

/** For a reading entered in error: who marked it, when and why. */
export const errorLine = (r: Reading) => `Entered in error: marked by ${r.errorByName} on ${formatDateTime(r.errorAt ?? "")}: ${r.errorReason}`;

/** Newest measured first (then newest entered). */
export const newestFirst = (rs: Reading[]) => [...rs].sort((a, b) => byTime(b, a));

/** OBS-03's soft warning for values about to be saved, or "" inside the usual range. Names the first value outside it. */
export function warningText(view: ObservationsView, kind: string, values: (number | undefined)[], sex = ""): string {
  const k = kindOf(view, kind);
  if (!k || k.type !== "number" || !k.measures) return "";
  const out = outsideUsual(view.ranges, k.measures, values, sex)[0];
  if (!out) return "";
  const m = measureOf(view, out);
  const r = view.ranges[out];
  const v = values[k.measures.indexOf(out)];
  // The range that applies to this patient: a line with a band per sex names theirs (S73 answers 2).
  const [lo, hi] = sex === "male" && r.maleMin !== undefined ? [r.maleMin, r.maleMax]
    : sex === "female" && r.femaleMin !== undefined ? [r.femaleMin, r.femaleMax]
      : [r.softMin, r.softMax];
  return `${m?.label ?? out} ${v} ${unitOf(out, m?.unit ?? "")} is outside the usual range (${lo} to ${hi}).`;
}

/** A number typed in a box ("82.5", "-1" or "82,5"), or NaN: only plain decimals, never 1e2 or 0x10. */
export function parseNumber(s: string): number {
  const t = s.trim().replace(",", ".");
  return /^-?(\d+\.?\d*|\.\d+)$/.test(t) ? Number(t) : Number.NaN;
}

/**
 * Whether a number has no more decimal places than its line takes, and how to say it isn't: Go's own
 * check and words (internal/observation's decimalsOK and decimalsText), said here first so that a
 * value Go will refuse never comes with an "outside the usual range" warning the clinician is asked
 * to confirm (S74 test report 1, found while exploring 3).
 */
const decimalsOK = (v: number, decimals: number) => {
  const scaled = v * 10 ** decimals;
  return Math.abs(scaled - Math.round(scaled)) < 1e-6;
};
const decimalsText = (decimals: number) =>
  (decimals === 0 ? "enter a whole number" : `use at most ${decimals} decimal place${decimals === 1 ? "" : "s"}`);

type Values = { value?: number; value2?: number; note?: string; choice?: string; date?: string };

/** The values of one line from the form, or what's missing. */
function valuesOf(view: ObservationsView, kind: string, inputs: EntryInputs): { values: Values } | { error: string } {
  const k = kindOf(view, kind);
  if (!k) return { error: "Choose what was measured." };
  if (k.type === "text") {
    const text = (inputs.notes[kind] ?? "").trim();
    // A trust's text line says its own name; ours are ECG and urinalysis notes (S74).
    if (!text) return { error: k.trust ? `Enter the ${k.label.toLowerCase()}.` : `Enter the ${k.label} note.` };
    // By characters, as Go counts them. Said here, as the box no longer cuts a paste off (test report 4).
    if ([...text].length > view.maxNote) return { error: `The note is too long (${view.maxNote} characters at most).` };
    return { values: { note: text } };
  }
  if (k.type === "choice" || k.type === "yesno") {
    const choice = inputs.choices[kind] ?? "";
    if (!(k.options ?? []).some((o) => o.id === choice)) return { error: `${k.label}: choose one of its choices.` };
    return { values: { choice } };
  }
  if (k.type === "date") {
    const date = (inputs.dates[kind] ?? "").trim();
    if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) return { error: `${k.label}: enter the date.` };
    return { values: { date } };
  }
  const typed = inputs.values[kind] ?? [];
  const out: number[] = [];
  for (const [i, key] of k.measures.entries()) {
    const m = measureOf(view, key);
    const label = m?.label ?? key;
    const s = typed[i] ?? "";
    if (!s.trim()) return { error: `Enter the ${label.toLowerCase()}.` };
    const v = parseNumber(s);
    if (!Number.isFinite(v)) return { error: `${label}: enter a number.` };
    if (m && !decimalsOK(v, m.decimals)) return { error: `${label}: ${decimalsText(m.decimals)}.` };
    out.push(v);
  }
  if (out.length === 2) {
    // Go refuses it too; said here first, so no "outside the usual range" warning comes before it (F-2).
    if (out[1] >= out[0]) return { error: "The diastolic must be lower than the systolic." };
    return { values: { value: out[0], value2: out[1] } };
  }
  return { values: { value: out[0] } };
}

/** POST …/observations/{id}/correct's body (the kind is the reading's; its time stays), or what to fix. */
export function correctionRequest(view: ObservationsView, kind: string, inputs: EntryInputs, reason: string):
  { body: Values & { reason: string } } | { error: string } {
  const v = valuesOf(view, kind, inputs);
  if ("error" in v) return v;
  if (!reason.trim()) return { error: "Say why the reading is corrected." };
  return { body: { ...v.values, reason: reason.trim() } };
}

/**
 * An entry's lines as the form holds them, by kind: the number boxes typed (one per measure), the
 * text boxes, the choices picked and the dates (S74).
 */
export type EntryInputs = {
  values: Record<string, string[]>;
  notes: Record<string, string>;
  choices: Record<string, string>;
  dates: Record<string, string>;
};

export const emptyEntry = (): EntryInputs => ({ values: {}, notes: {}, choices: {}, dates: {} });

/** Whether anything at all is filled in on a line. */
function typedOn(view: ObservationsView, inputs: EntryInputs, kind: string): boolean {
  switch (kindOf(view, kind)?.type) {
    case "text": return !!(inputs.notes[kind] ?? "").trim();
    case "choice": case "yesno": return !!(inputs.choices[kind] ?? "");
    case "date": return !!(inputs.dates[kind] ?? "").trim();
    default: return (inputs.values[kind] ?? []).some((s) => (s ?? "").trim() !== "");
  }
}

/**
 * POST …/observations's body for one entry of a box (S73): every line filled in, in the box's order.
 * Blank lines aren't saved, and at least one is needed. takenAtLocal is the date-time box's value.
 */
export function entryRequest(view: ObservationsView, box: string, inputs: EntryInputs, takenAtLocal: string):
  { body: { box: string; takenAt: string; values: (Values & { kind: string })[] } } | { error: string } {
  const b = boxOf(view, box);
  if (!b) return { error: "The request could not be read." };
  const values: (Values & { kind: string })[] = [];
  for (const kind of formLines(view, b)) {
    if (!typedOn(view, inputs, kind)) continue;
    const v = valuesOf(view, kind, inputs);
    if ("error" in v) return v;
    values.push({ kind, ...v.values });
  }
  if (values.length === 0) return { error: "Fill in at least one line." };
  const takenAt = fromLocalInput(takenAtLocal);
  if (!takenAt) return { error: "When was it measured? Enter the date and time." };
  return { body: { box, takenAt, values } };
}

/** Every value of the entry outside the usual range (OBS-03): the "Save anyway?" names each of them. */
export function entryWarnings(view: ObservationsView, box: string, inputs: EntryInputs, sex: string): string[] {
  const b = boxOf(view, box);
  if (!b) return [];
  return formLines(view, b).flatMap((kind) => {
    if (!typedOn(view, inputs, kind)) return [];
    const msg = warningText(view, kind, (inputs.values[kind] ?? []).map(parseNumber), sex);
    return msg ? [msg] : [];
  });
}

/** The Measured at time to send: what the clinician typed, else the time of Save (not when the form opened). */
export const measuredAt = (touched: boolean, typed: string, now: Date) => (touched ? typed : toLocalInput(now));
