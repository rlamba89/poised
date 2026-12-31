import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { levelOf, type Level, type ObservationRange, type ObservationRanges, type Reading } from "./observations";
import { latestCells, recordTable, type Box, type RecordLine } from "./records";

const goDir = new URL("../../../apps/api/internal/observation/", import.meta.url);
const readGo = (name: string) => JSON.parse(readFileSync(new URL(name, goDir), "utf8"));

const bloods: Box = { key: "bloods", label: "Blood results", kinds: ["haemoglobin", "sodium", "potassium"], onSummary: true };

// S74: a trust's own box, with a line of each type the table has to draw.
const mrsa: Box = { key: "b1", label: "MRSA screening", kinds: ["x1", "x2", "x3"], trust: true, onSummary: true };
const mrsaLines: Record<string, RecordLine> = {
  x1: { type: "date" },
  x2: { type: "choice", options: [{ id: "o1", label: "Negative" }, { id: "o2", label: "Positive", abnormal: true }] },
  x3: { type: "text" },
};

const ranges: ObservationRanges = {
  haemoglobin: { softMin: 120, softMax: 170, hardMin: 20, hardMax: 250, maleMin: 130, maleMax: 170, femaleMin: 120, femaleMax: 150 },
  sodium: { softMin: 133, softMax: 146, hardMin: 90, hardMax: 200 },
  potassium: { softMin: 3.5, softMax: 5.3, hardMin: 1, hardMax: 10 },
};

let n = 0;
const reading = (over: Partial<Reading> & Pick<Reading, "kind" | "entryId" | "takenAt">): Reading => ({
  id: `r${++n}`, value: 1, value2: null, unit: null, note: null, enteredAt: over.takenAt, enteredByName: "Cara Clinician",
  choice: null, valueDate: null,
  corrects: null, reason: null, supersededBy: null, errorAt: null, errorByName: null, errorReason: null, ...over,
});

/** The day a time falls on, as the hospital reads it: the date part is enough for these tests. */
const dayOf = (iso: string) => iso.slice(0, 10);

describe("levelOf: High, Low, usual or no range", () => {
  it("agrees with Go on the shared cases (apps/api/internal/observation/testdata/levels.json)", () => {
    const cases = readGo("testdata/levels.json") as { name: string; range: ObservationRange; value: number; sex: string; level: Level }[];
    expect(cases.length).toBeGreaterThan(11);
    for (const c of cases) expect(`${c.name}: ${levelOf(c.range, c.value, c.sex)}`).toBe(`${c.name}: ${c.level}`);
  });
});

describe("recordTable: a column per entry, a row per line", () => {
  it("reads two entries side by side, oldest first, with High and Low by sex", () => {
    const t = recordTable(bloods, [
      reading({ kind: "haemoglobin", value: 110, entryId: "e1", takenAt: "2026-03-01T09:00:00Z" }),
      reading({ kind: "sodium", value: 140, entryId: "e1", takenAt: "2026-03-01T09:00:00Z" }),
      reading({ kind: "haemoglobin", value: 125, entryId: "e2", takenAt: "2026-03-10T09:00:00Z" }),
    ], ranges, "female", dayOf);
    expect(t.columns.map((c) => c.at)).toEqual(["2026-03-01T09:00:00Z", "2026-03-10T09:00:00Z"]);
    expect(t.columns[0].cells.haemoglobin.level).toBe("low"); // under 120 for a woman
    expect(t.columns[1].cells.haemoglobin.level).toBe("usual"); // 125 is usual for a woman
    expect(t.columns[0].cells.sodium.level).toBe("usual");
    expect(t.columns[1].cells.sodium).toBeUndefined();
    // The change between the last two values that count on that line.
    expect(t.change).toEqual({ haemoglobin: [15] });
    expect(t.lines).toEqual([{ kind: "haemoglobin", filled: true, inError: false }, { kind: "sodium", filled: true, inError: false },
      { kind: "potassium", filled: false, inError: false }]);
  });

  it("marks the same values High for a man, and neither where the sex isn't male or female", () => {
    const rs = [reading({ kind: "haemoglobin", value: 125, entryId: "e1", takenAt: "2026-03-01T09:00:00Z" })];
    expect(recordTable(bloods, rs, ranges, "male", dayOf).columns[0].cells.haemoglobin.level).toBe("low");
    expect(recordTable(bloods, rs, ranges, "other", dayOf).columns[0].cells.haemoglobin.level).toBe("noRange");
    expect(recordTable(bloods, rs, ranges, "unknown", dayOf).columns[0].cells.haemoglobin.level).toBe("noRange");
  });

  it("puts entries of one day in one column while no line repeats, and heads both with the time when two share a day", () => {
    const t = recordTable(bloods, [
      reading({ kind: "haemoglobin", value: 130, entryId: "e1", takenAt: "2026-03-01T09:00:00Z" }),
      reading({ kind: "sodium", value: 140, entryId: "e2", takenAt: "2026-03-01T10:00:00Z" }),
      reading({ kind: "haemoglobin", value: 131, entryId: "e3", takenAt: "2026-03-01T11:00:00Z" }),
      reading({ kind: "sodium", value: 141, entryId: "e4", takenAt: "2026-03-02T09:00:00Z" }),
    ], ranges, "male", dayOf);
    expect(t.columns).toHaveLength(3);
    expect(t.columns[0].entryIds).toEqual(["e1", "e2"]); // two lines, no repeat: one column
    expect(t.columns[1].entryIds).toEqual(["e3"]); // haemoglobin again: its own column
    expect(t.columns[2].entryIds).toEqual(["e4"]);
    expect(t.columns.map((c) => c.withTime)).toEqual([true, true, false]);
  });

  // Each line of a merged column keeps its own entry, so one entry can be marked entered in error
  // without taking the other's values with it (S73 verification 1, F-1).
  it("keeps each line's own entry in a merged column", () => {
    const t = recordTable(bloods, [
      reading({ kind: "haemoglobin", value: 130, entryId: "e1", takenAt: "2026-03-01T09:00:00Z" }),
      reading({ kind: "sodium", value: 140, entryId: "e2", takenAt: "2026-03-01T10:00:00Z" }),
      reading({ kind: "potassium", value: 4.2, entryId: "e2", takenAt: "2026-03-01T10:00:00Z" }),
    ], ranges, "male", dayOf);
    expect(t.columns).toHaveLength(1);
    expect(t.columns[0].entryIds).toEqual(["e1", "e2"]);
    expect(t.columns[0].cells.haemoglobin.reading.entryId).toBe("e1");
    expect(t.columns[0].cells.sodium.reading.entryId).toBe("e2");
    expect(t.columns[0].cells.potassium.reading.entryId).toBe("e2");
  });

  it("shows a corrected value in place, with what it replaced, and leaves an entry all in error out of the table", () => {
    const first = reading({ kind: "sodium", value: 140, entryId: "e1", takenAt: "2026-03-01T09:00:00Z", supersededBy: "fix" });
    const t = recordTable(bloods, [
      first,
      reading({ id: "fix", kind: "sodium", value: 142, entryId: "e1", takenAt: "2026-03-01T09:00:00Z", corrects: first.id, reason: "Misread" }),
      reading({ kind: "potassium", value: 4.2, entryId: "e2", takenAt: "2026-03-02T09:00:00Z", errorAt: "2026-03-03T09:00:00Z", errorReason: "Wrong patient" }),
    ], ranges, "male", dayOf);
    expect(t.columns).toHaveLength(1);
    expect(t.columns[0].cells.sodium.reading.value).toBe(142);
    expect(t.columns[0].cells.sodium.corrected.map((r) => r.value)).toEqual([140]);
    expect(t.inError.map((e) => e.entryId)).toEqual(["e2"]);
    expect(t.lines.find((l) => l.kind === "potassium")?.filled).toBe(false);
    expect(t.change).toEqual({}); // one value counts on each line
  });

  // The table reads down the box's lines, so the entry's own history should too (S73 test report 1,
  // found while exploring: it read in the order the values happened to be entered).
  it("lists an entry entered in error in the box's line order, a correction under what it corrected", () => {
    const was = reading({ id: "was", kind: "sodium", value: 140, entryId: "e1", takenAt: "2026-03-01T09:00:00Z", supersededBy: "fix", errorAt: "2026-03-04T09:00:00Z", errorReason: "Wrong patient" });
    const t = recordTable(bloods, [
      reading({ id: "k", kind: "potassium", value: 4.2, entryId: "e1", takenAt: "2026-03-01T09:00:00Z", errorAt: "2026-03-04T09:00:00Z", errorReason: "Wrong patient" }),
      reading({ id: "fix", kind: "sodium", value: 142, entryId: "e1", takenAt: "2026-03-01T09:00:00Z", enteredAt: "2026-03-02T09:00:00Z", corrects: "was", reason: "Misread", errorAt: "2026-03-04T09:00:00Z", errorReason: "Wrong patient" }),
      was,
      reading({ id: "hb", kind: "haemoglobin", value: 130, entryId: "e1", takenAt: "2026-03-01T09:00:00Z", errorAt: "2026-03-04T09:00:00Z", errorReason: "Wrong patient" }),
    ], ranges, "male", dayOf);
    expect(t.columns).toEqual([]);
    expect(t.inError.map((e) => e.readings.map((r) => r.id))).toEqual([["hb", "was", "fix", "k"]]);
  });

  // Defensive (S73 verification 2, F-2): "no value that counts" is not the same as "entered in
  // error". A correction belongs to the entry of the value it corrects, so this shape can't be
  // saved; it is what rows backfilled by an earlier migration looked like, and it must read as a
  // corrected value with its history, never as a reading a clinician said was entered in error.
  it("never reads an unmarked entry as entered in error, and finds what a correction replaced in another entry", () => {
    const was = reading({ id: "was", kind: "sodium", value: 140, entryId: "e1", takenAt: "2026-03-01T09:00:00Z", supersededBy: "fix" });
    const t = recordTable(bloods, [
      was,
      reading({ id: "fix", kind: "sodium", value: 142, entryId: "e2", takenAt: "2026-03-01T09:00:00Z", enteredAt: "2026-03-02T09:00:00Z", corrects: "was", reason: "Misread" }),
    ], ranges, "male", dayOf);
    expect(t.inError).toEqual([]);
    expect(t.columns).toHaveLength(1);
    expect(t.columns[0].entryIds).toEqual(["e2"]);
    expect(t.columns[0].cells.sodium.reading.value).toBe(142);
    expect(t.columns[0].cells.sodium.corrected.map((r) => r.value)).toEqual([140]);
  });

  // One value of an entry whose others still count: the cell is empty, and what was marked is kept
  // on the column, so the table can open it (S74 test report 1, F-1 — it was nowhere at all, since
  // inError holds whole entries only).
  it("keeps a part-corrected entry in the table and marks only the values still in error", () => {
    const t = recordTable(bloods, [
      reading({ id: "a", kind: "sodium", value: 140, entryId: "e1", takenAt: "2026-03-01T09:00:00Z", errorAt: "2026-03-02T09:00:00Z", errorReason: "Mistyped" }),
      reading({ kind: "potassium", value: 4.2, entryId: "e1", takenAt: "2026-03-01T09:00:00Z" }),
    ], ranges, "male", dayOf);
    expect(t.columns).toHaveLength(1);
    expect(t.columns[0].cells.sodium).toBeUndefined();
    expect(t.columns[0].cells.potassium.reading.value).toBe(4.2);
    expect(t.inError).toEqual([]);
    expect(t.columns[0].errors.sodium.map((r) => r.id)).toEqual(["a"]);
    expect(t.columns[0].errors.potassium).toBeUndefined();
    // The line stays in the table, so the empty cell can be reached: "filled" is still what a
    // document prints, which is nothing at all here.
    expect(t.lines.find((l) => l.kind === "sodium")).toEqual({ kind: "sodium", filled: false, inError: true });
  });

  // The whole chain, newest first, so the panel reads as a value's history does: the correction
  // that was marked, then what it replaced.
  it("keeps a corrected value's whole chain on the column when the correction is marked in error", () => {
    const was = reading({ id: "was", kind: "sodium", value: 140, entryId: "e1", takenAt: "2026-03-01T09:00:00Z", supersededBy: "fix" });
    const t = recordTable(bloods, [
      was,
      reading({ id: "fix", kind: "sodium", value: 142, entryId: "e1", takenAt: "2026-03-01T09:00:00Z", enteredAt: "2026-03-02T09:00:00Z", corrects: "was", reason: "Misread", errorAt: "2026-03-03T09:00:00Z", errorReason: "Wrong patient" }),
      reading({ kind: "potassium", value: 4.2, entryId: "e1", takenAt: "2026-03-01T09:00:00Z" }),
    ], ranges, "male", dayOf);
    expect(t.columns[0].errors.sodium.map((r) => r.id)).toEqual(["fix", "was"]);
  });

  // A value that no longer counts because it was corrected is not "entered in error": its history
  // opens from the cell of the correction (S73 verification 2, F-2's rule, kept here).
  it("keeps nothing on the column for a value only corrected, or for an entry all in error", () => {
    const was = reading({ id: "was", kind: "sodium", value: 140, entryId: "e1", takenAt: "2026-03-01T09:00:00Z", supersededBy: "fix" });
    const t = recordTable(bloods, [
      was,
      reading({ id: "fix", kind: "sodium", value: 142, entryId: "e1", takenAt: "2026-03-01T09:00:00Z", corrects: "was", reason: "Misread" }),
      reading({ kind: "potassium", value: 4.2, entryId: "e2", takenAt: "2026-03-02T09:00:00Z", errorAt: "2026-03-03T09:00:00Z", errorReason: "Wrong patient" }),
    ], ranges, "male", dayOf);
    expect(t.columns.map((c) => c.errors)).toEqual([{}]);
    expect(t.inError.map((e) => e.entryId)).toEqual(["e2"]);
  });

  // Entries of one day share a column (S73): a line one of them has a value on and the other only
  // marked in error reads as the value, never as an empty cell beside it.
  it("leaves a merged column's line out of the errors when another entry of it has a value", () => {
    const t = recordTable(bloods, [
      reading({ id: "bad", kind: "sodium", value: 140, entryId: "e1", takenAt: "2026-03-01T09:00:00Z", errorAt: "2026-03-02T09:00:00Z", errorReason: "Mistyped" }),
      reading({ id: "good", kind: "sodium", value: 142, entryId: "e2", takenAt: "2026-03-01T11:00:00Z" }),
    ], ranges, "male", dayOf);
    expect(t.columns).toHaveLength(1);
    expect(t.columns[0].cells.sodium.reading.id).toBe("good");
    expect(t.columns[0].errors).toEqual({});
  });

  // The form keeps minutes, so several entries of one minute share a takenAt: they are read in the
  // order they were entered, which is to the second.
  it("orders entries measured in the same minute by when they were entered", () => {
    const same = "2026-03-01T09:00:00Z";
    const t = recordTable(bloods, [
      reading({ id: "late", kind: "sodium", value: 141, entryId: "e2", takenAt: same, enteredAt: "2026-03-01T09:00:40Z" }),
      reading({ id: "early", kind: "sodium", value: 140, entryId: "e1", takenAt: same, enteredAt: "2026-03-01T09:00:10Z" }),
    ], ranges, "male", dayOf);
    expect(t.columns.map((c) => c.cells.sodium.reading.value)).toEqual([140, 141]);
    expect(t.change).toEqual({ sodium: [1] });
  });

  it("gives nothing at all for a box with no readings", () => {
    const t = recordTable(bloods, [], ranges, "male", dayOf);
    expect(t.columns).toEqual([]);
    expect(t.lines.every((l) => !l.filled)).toBe(true);
  });

  // A blood pressure is two numbers, so its change is two.
  it("gives one change per measure of the line", () => {
    const vitals: Box = { key: "vitals", label: "Vital signs", kinds: ["bp"], onSummary: true };
    const t = recordTable(vitals, [
      reading({ kind: "bp", value: 128, value2: 82, entryId: "e1", takenAt: "2026-03-01T09:00:00Z" }),
      reading({ kind: "bp", value: 132, value2: 80, entryId: "e2", takenAt: "2026-03-02T09:00:00Z" }),
    ], {}, "male", dayOf);
    expect(t.change).toEqual({ bp: [4, -2] });
  });

  it("latestCells: the newest value of each line that has one, in the box's order", () => {
    const t = recordTable(bloods, [
      reading({ kind: "haemoglobin", value: 130, entryId: "e1", takenAt: "2026-03-01T09:00:00Z" }),
      reading({ kind: "sodium", value: 140, entryId: "e1", takenAt: "2026-03-01T09:00:00Z" }),
      reading({ kind: "haemoglobin", value: 128, entryId: "e2", takenAt: "2026-03-10T09:00:00Z" }),
    ], ranges, "male", dayOf);
    expect(latestCells(t).map((c) => [c.kind, c.cell.reading.value, c.cell.level])).toEqual([
      ["haemoglobin", 128, "low"],
      ["sodium", 140, "usual"],
    ]);
  });
});

describe("recordTable: a trust's own lines (S74)", () => {
  it("marks a choice Abnormal, and leaves a date, a text line and an unmarked choice usual", () => {
    const t = recordTable(mrsa, [
      reading({ kind: "x1", value: null, valueDate: "2026-03-01", entryId: "e1", takenAt: "2026-03-01T09:00:00Z" }),
      reading({ kind: "x2", value: null, choice: "o2", note: "Positive", entryId: "e1", takenAt: "2026-03-01T09:00:00Z" }),
      reading({ kind: "x3", value: null, note: "Made-up: nose", entryId: "e1", takenAt: "2026-03-01T09:00:00Z" }),
      reading({ kind: "x2", value: null, choice: "o1", note: "Negative", entryId: "e2", takenAt: "2026-03-10T09:00:00Z" }),
    ], {}, "female", dayOf, mrsaLines);
    expect(t.columns[0].cells.x2.level).toBe("abnormal");
    expect(t.columns[1].cells.x2.level).toBe("usual");
    expect(t.columns[0].cells.x1.level).toBe("usual");
    expect(t.columns[0].cells.x3.level).toBe("usual");
    // Nothing but a number has a change.
    expect(t.change).toEqual({});
  });

  it("marks nothing when the choice stored is no longer one of the line's", () => {
    const t = recordTable(mrsa, [
      reading({ kind: "x2", value: null, choice: "gone", note: "Was abnormal", entryId: "e1", takenAt: "2026-03-01T09:00:00Z" }),
    ], {}, "female", dayOf, mrsaLines);
    expect(t.columns[0].cells.x2.level).toBe("usual");
  });

  it("works with no lines given at all, as a box of ours does", () => {
    const t = recordTable(bloods, [reading({ kind: "sodium", value: 140, entryId: "e1", takenAt: "2026-03-01T09:00:00Z" })], ranges, "female", dayOf);
    expect(t.columns[0].cells.sodium.level).toBe("usual");
  });
});
