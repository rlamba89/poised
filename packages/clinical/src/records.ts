// Clinical records (plan C11, session S73): a box read as a table. A row per line, a column per
// entry, oldest to newest, so results are read side by side. Go stores the values one row each
// (internal/observation) and enforces the hard limits; this file is the table itself, used by the
// episode page's card, the POA Summary and the documents.
//
// Nothing here knows about Vital signs or Blood results: a box is a value (S74 adds a trust's own).
import { byTime, counting, levelOf, type Level, type ObservationRanges, type Reading } from "./observations";

/** A box as GET …/observations sends it: its name, and its lines in the order the table shows them. */
export type Box = { key: string; label: string; kinds: string[] };

/** One value in the table: the reading that counts, where it sits, and what it replaced. */
export type RecordCell = {
  reading: Reading;
  level: Level;
  /** The readings this one corrected, newest first: its history opens from the cell. */
  corrected: Reading[];
};

/** One column: the values of an entry, or of several entries of one day where no line repeats. */
export type RecordColumn = {
  entryIds: string[];
  /** When the column's values were measured (the earliest of them). */
  at: string;
  /** Another column shares its day, so the header shows the time as well as the date. */
  withTime: boolean;
  /** The cells by line (kind); a line this column has no value for has none. */
  cells: Record<string, RecordCell>;
};

/** An entry whose every value is entered in error: out of the table, kept in the history. */
export type RecordError = { entryId: string; at: string; entered: string; readings: Reading[] };

export type RecordTable = {
  box: Box;
  columns: RecordColumn[];
  /** Every line of the box, and whether this patient has a value on it (the rest hide behind "Show all lines"). */
  lines: { kind: string; filled: boolean }[];
  /**
   * The change between the last two values that count on a line, by kind: the newest less the one
   * before it, one number per measure of the line (two for a blood pressure).
   */
  change: Record<string, number[]>;
  inError: RecordError[];
};

/** The earliest of the times given. */
const earliest = (times: string[]) => [...times].sort((a, b) => Date.parse(a) - Date.parse(b))[0];

/**
 * The readings of one episode, grouped by the entry they were saved in, oldest entry first. An
 * entry's time is the earliest of its values', so a correction given another time can't move the
 * column; two entries measured in the same minute (the form keeps minutes) are put in the order
 * they were entered, which is to the second, before their ids.
 */
function entriesOf(readings: Reading[]): RecordError[] {
  const byEntry = new Map<string, Reading[]>();
  for (const r of [...readings].sort(byTime)) byEntry.set(r.entryId, [...(byEntry.get(r.entryId) ?? []), r]);
  return [...byEntry.entries()]
    .map(([entryId, rs]) => ({ entryId, at: earliest(rs.map((r) => r.takenAt)), entered: earliest(rs.map((r) => r.enteredAt)), readings: rs }))
    .sort((a, b) => Date.parse(a.at) - Date.parse(b.at) || Date.parse(a.entered) - Date.parse(b.entered) || a.entryId.localeCompare(b.entryId));
}

/**
 * The cells of one entry: the value that counts on each line, with what it corrected. The chain it
 * replaced is looked for among `all` the box's readings, not the entry's own, so the history is
 * whole even if a correction were ever to sit in another entry.
 */
function cellsOf(readings: Reading[], all: Reading[], ranges: ObservationRanges, sex: string): Record<string, RecordCell> {
  const out: Record<string, RecordCell> = {};
  for (const r of counting(readings)) {
    // The chain it replaced: each correction names the reading it corrected.
    const corrected: Reading[] = [];
    for (let was = all.find((x) => x.id === r.corrects); was; was = all.find((x) => x.id === was?.corrects)) {
      corrected.push(was);
    }
    const range = ranges[r.kind];
    out[r.kind] = { reading: r, level: r.value === null || !range ? "usual" : levelOf(range, r.value, sex), corrected };
  }
  return out;
}

/** Two entries clash, and so can't share one column of the table, when a line is in both. */
const clash = (a: Record<string, RecordCell>, b: Record<string, RecordCell>) => Object.keys(b).some((k) => k in a);

/**
 * One box as a table. `readings` is every reading of the episode (the box's own are picked out),
 * `sex` the patient's as recorded, and `dayOf` says which day a time falls on at the hospital, so
 * old readings taken one by one on the same day land in one column, on screen only (S73).
 */
export function recordTable(box: Box, readings: Reading[], ranges: ObservationRanges, sex: string, dayOf: (iso: string) => string): RecordTable {
  const mine = readings.filter((r) => box.kinds.includes(r.kind));
  const columns: RecordColumn[] = [];
  const inError: RecordError[] = [];
  for (const e of entriesOf(mine)) {
    const cells = cellsOf(e.readings, mine, ranges, sex);
    if (Object.keys(cells).length === 0) {
      // No value of it counts. It is only "entered in error" when a clinician really marked it
      // (errorAt): nothing else may be put to them in those words, whatever left the entry without
      // a value that counts (S73 verification 2, F-2). The history reads down the box's lines, as
      // the table does; within a line the values stay in the order they were measured and entered,
      // so a correction sits under what it corrected.
      if (e.readings.some((r) => r.errorAt !== null)) {
        inError.push({ ...e, readings: [...e.readings].sort((a, b) => box.kinds.indexOf(a.kind) - box.kinds.indexOf(b.kind)) });
      }
      continue;
    }
    const last = columns.at(-1);
    if (last && dayOf(last.at) === dayOf(e.at) && !clash(last.cells, cells)) {
      last.entryIds.push(e.entryId);
      Object.assign(last.cells, cells);
      continue;
    }
    columns.push({ entryIds: [e.entryId], at: e.at, withTime: false, cells });
  }
  for (const c of columns) c.withTime = columns.some((o) => o !== c && dayOf(o.at) === dayOf(c.at));
  const change: Record<string, number[]> = {};
  for (const kind of box.kinds) {
    const cells = columns.map((c) => c.cells[kind]).filter((c): c is RecordCell => !!c);
    if (cells.length < 2) continue;
    const [was, now] = cells.slice(-2).map((c) => [c.reading.value, c.reading.value2]);
    const diff = now.map((v, i) => (typeof v === "number" && typeof was[i] === "number" ? v - was[i] : undefined))
      .filter((d): d is number => d !== undefined);
    if (diff.length > 0) change[kind] = diff;
  }
  return {
    box,
    columns,
    lines: box.kinds.map((kind) => ({ kind, filled: columns.some((c) => kind in c.cells) })),
    change,
    inError,
  };
}

/** The latest column's cell for each line that has one, newest first: what the POA Summary and a document show. */
export const latestCells = (t: RecordTable): { kind: string; cell: RecordCell; at: string }[] =>
  t.box.kinds.flatMap((kind) => {
    for (let i = t.columns.length - 1; i >= 0; i--) {
      const cell = t.columns[i].cells[kind];
      if (cell) return [{ kind, cell, at: cell.reading.takenAt }];
    }
    return [];
  });
