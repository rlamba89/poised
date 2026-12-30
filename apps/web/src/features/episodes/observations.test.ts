import { afterEach, describe, expect, it } from "vitest";
import type { Reading } from "@poised/clinical";
import { formatDateTime } from "@/lib/format";
import { resetConfigForTests } from "@/lib/config";
import { fromLocalInput, toLocalInput } from "@/lib/localTime";
import {
  cellText, changeText, columnEntries, columnHeading, correctionRequest, emptyEntry, entryActionNames, entryActionsNote, entryActionsTitle, entryCountNote, entryRequest, entryWarnings, errorLine,
  historyLine, hospitalBmiRow, lineLabel, measuredAt, newestFirst, recordDocTables, tableName, unitOf, unmarkedLines, valueText, warningText,
  type EntryInputs, type ObservationsView,
} from "./observations";
import { recordTable } from "@poised/clinical";

const view: ObservationsView = {
  readings: [],
  maxNote: 20,
  boxes: [
    { key: "vitals", label: "Vital signs", kinds: ["weight", "bp", "heartRate", "glucose", "ecg"] },
    { key: "bloods", label: "Blood results", kinds: ["haemoglobin"] },
  ],
  kinds: [
    { key: "weight", label: "Weight", measures: ["weight"], note: false },
    { key: "bp", label: "Blood pressure", measures: ["systolic", "diastolic"], note: false },
    { key: "heartRate", label: "Heart rate", measures: ["heartRate"], note: false },
    { key: "glucose", label: "Blood glucose", measures: ["glucose"], note: false },
    { key: "ecg", label: "ECG", measures: [], note: true },
    { key: "haemoglobin", label: "Haemoglobin", measures: ["haemoglobin"], note: false },
  ],
  measures: [
    { key: "weight", label: "Weight", unit: "kg", decimals: 1 },
    { key: "systolic", label: "Systolic", unit: "mmHg", decimals: 0 },
    { key: "diastolic", label: "Diastolic", unit: "mmHg", decimals: 0 },
    { key: "heartRate", label: "Heart rate", unit: "beats/min", decimals: 0 },
    { key: "glucose", label: "Blood glucose", unit: "mmol/L", decimals: 1 },
    { key: "haemoglobin", label: "Haemoglobin", unit: "g/L", decimals: 0, bySex: true },
  ],
  ranges: {
    weight: { softMin: 35, softMax: 200, hardMin: 1, hardMax: 400 },
    systolic: { softMin: 90, softMax: 180, hardMin: 40, hardMax: 300 },
    diastolic: { softMin: 50, softMax: 110, hardMin: 20, hardMax: 200 },
    heartRate: { softMin: 50, softMax: 120, hardMin: 20, hardMax: 300 },
    haemoglobin: { softMin: 120, softMax: 170, hardMin: 20, hardMax: 250, maleMin: 130, maleMax: 170, femaleMin: 120, femaleMax: 150 },
  },
};

const at = "2026-10-29T09:00:00Z";
const r = (over: Partial<Reading>): Reading => ({
  id: "r1", entryId: "e1", kind: "weight", value: 82.5, value2: null, unit: "kg", note: null, takenAt: at, enteredAt: at, enteredByName: "Cara Clinician",
  corrects: null, reason: null, supersededBy: null, errorAt: null, errorByName: null, errorReason: null, ...over,
});

afterEach(() => resetConfigForTests());

describe("valueText", () => {
  it("shows the value with its unit, to the measure's decimals", () => {
    expect(valueText(r({}), view)).toBe("82.5 kg");
    expect(valueText(r({ value: 80 }), view)).toBe("80.0 kg");
    expect(valueText(r({ kind: "bp", value: 128, value2: 82, unit: "mmHg" }), view)).toBe("128/82 mmHg");
    expect(valueText(r({ kind: "ecg", value: null, unit: null, note: "Sinus rhythm" }), view)).toBe("Sinus rhythm");
  });
  it("names a kind it doesn't know by its key, rather than failing", () => {
    expect(valueText(r({ kind: "new", value: 3, unit: "x" }), view)).toBe("3 x");
  });
});

describe("unitOf (A-20)", () => {
  it("is the stored unit without the country's config", () => {
    expect(unitOf("glucose", "mmol/L")).toBe("mmol/L");
  });
});

describe("the history's words", () => {
  it("says who entered it and when", () => {
    expect(historyLine(r({}))).toBe(`Measured ${formatDateTime(at)} · entered by Cara Clinician`);
  });
  it("adds the reason on a correction", () => {
    expect(historyLine(r({ corrects: "r0", reason: "Scale not zeroed" }))).toBe(`Measured ${formatDateTime(at)} · corrected by Cara Clinician: Scale not zeroed`);
  });
  it("says who marked it entered in error, when and why", () => {
    const e = r({ errorAt: "2026-10-29T10:00:00Z", errorByName: "Val Clinician", errorReason: "Wrong patient" });
    expect(errorLine(e)).toBe(`Entered in error: marked by Val Clinician on ${formatDateTime("2026-10-29T10:00:00Z")}: Wrong patient`);
  });
  it("lists the newest measured first", () => {
    const old = r({ id: "a", takenAt: "2026-10-28T09:00:00Z" });
    const now = r({ id: "b" });
    expect(newestFirst([old, now]).map((x) => x.id)).toEqual(["b", "a"]);
  });
  it("newest first compares times, not text (S46 verification, F-5)", () => {
    // 10:30 at +01:00 is 09:30 UTC: earlier than 10:00Z, though it sorts later as text.
    const early = { id: "early", takenAt: "2026-10-20T10:30:00+01:00", enteredAt: "2026-10-20T10:30:00+01:00" } as Reading;
    const late = { id: "late", takenAt: "2026-10-20T10:00:00Z", enteredAt: "2026-10-20T10:00:00Z" } as Reading;
    expect(newestFirst([early, late]).map((x) => x.id)).toEqual(["late", "early"]);
  });
});

describe("warningText (OBS-03's soft range)", () => {
  it("is empty inside the usual range", () => {
    expect(warningText(view, "heartRate", [72])).toBe("");
  });
  it("names the value and the usual range outside it", () => {
    expect(warningText(view, "heartRate", [220])).toBe("Heart rate 220 beats/min is outside the usual range (50 to 120).");
    expect(warningText(view, "bp", [200, 82])).toBe("Systolic 200 mmHg is outside the usual range (90 to 180).");
  });
});

describe("warningText for a note (S46 test report 1, F-1)", () => {
  it("is empty, even if the kind's measures came as null", () => {
    const old = { ...view, kinds: view.kinds.map((k) => (k.note ? { ...k, measures: null as unknown as string[] } : k)) };
    expect(warningText(old, "ecg", [])).toBe("");
  });
});

describe("entryRequest (S73): one entry of a box", () => {
  const when = "2026-10-29T09:30";
  const typed = (values: Record<string, string[]>, notes: Record<string, string> = {}): EntryInputs => ({ values, notes });
  it("sends every line filled in, in the box's order, and leaves the blank ones out", () => {
    expect(entryRequest(view, "vitals", typed({ weight: ["82.5"], bp: ["128", "82"], heartRate: [""] }, { ecg: " Sinus rhythm " }), when)).toEqual({
      body: {
        box: "vitals", takenAt: fromLocalInput(when),
        values: [{ kind: "weight", value: 82.5 }, { kind: "bp", value: 128, value2: 82 }, { kind: "ecg", note: "Sinus rhythm" }],
      },
    });
  });
  it("needs at least one line", () => {
    expect(entryRequest(view, "vitals", emptyEntry(), when)).toEqual({ error: "Fill in at least one line." });
    expect(entryRequest(view, "vitals", typed({ weight: ["  "] }, { ecg: " " }), when)).toEqual({ error: "Fill in at least one line." });
  });
  it("refuses a time that isn't one, rather than failing with no message (S46 verification 2, F-2)", () => {
    const refused = { error: "When was it measured? Enter the date and time." };
    for (const bad of ["20266-10-31T15:52", "2026-13-45T15:52", ""]) {
      expect(entryRequest(view, "vitals", typed({ weight: ["80"] }), bad)).toEqual(refused);
    }
  });
  it("asks for what's missing on a line that was started", () => {
    expect(entryRequest(view, "vitals", typed({ bp: ["128", ""] }), when)).toEqual({ error: "Enter the diastolic." });
    expect(entryRequest(view, "vitals", typed({ weight: ["eighty"] }), when)).toEqual({ error: "Weight: enter a number." });
    expect(entryRequest(view, "vitals", typed({ heartRate: ["1e2"] }), when)).toEqual({ error: "Heart rate: enter a number." });
    expect(entryRequest(view, "vitals", typed({ bp: ["80", "120"] }), when)).toEqual({ error: "The diastolic must be lower than the systolic." });
  });
  it("says a note is too long, rather than cutting it (S46 test report 4)", () => {
    expect(entryRequest(view, "vitals", typed({}, { ecg: "x".repeat(21) }), when)).toEqual({ error: "The note is too long (20 characters at most)." });
    expect(entryRequest(view, "vitals", typed({}, { ecg: "\u{1F600}".repeat(20) }), when)).toHaveProperty("body"); // characters, as Go counts them
  });
  it("accepts a comma as the decimal mark", () => {
    const req = entryRequest(view, "vitals", typed({ weight: ["82,5"] }), when);
    expect("body" in req && req.body.values).toEqual([{ kind: "weight", value: 82.5 }]);
  });
  it("refuses a box it doesn't know", () => {
    expect(entryRequest(view, "made-up", typed({ weight: ["80"] }), when)).toEqual({ error: "The request could not be read." });
  });
});

describe("entryWarnings (S73): every value outside the usual range, by the patient's own range", () => {
  const typed = (values: Record<string, string[]>): EntryInputs => ({ values, notes: {} });
  it("names each one, and nothing inside the range", () => {
    expect(entryWarnings(view, "vitals", typed({ weight: ["82.5"], heartRate: ["220"] }), "male")).toEqual([
      "Heart rate 220 beats/min is outside the usual range (50 to 120).",
    ]);
    expect(entryWarnings(view, "vitals", typed({ weight: ["82.5"], heartRate: ["72"] }), "male")).toEqual([]);
  });
  it("uses the band for the patient's sex, and warns about nothing where neither applies", () => {
    expect(entryWarnings(view, "bloods", typed({ haemoglobin: ["125"] }), "male")).toEqual([
      "Haemoglobin 125 g/L is outside the usual range (130 to 170).",
    ]);
    expect(entryWarnings(view, "bloods", typed({ haemoglobin: ["125"] }), "female")).toEqual([]);
    expect(entryWarnings(view, "bloods", typed({ haemoglobin: ["10000"] }), "other")).toEqual([]);
  });
});

describe("the table's words (S73)", () => {
  const dayOf = (iso: string) => iso.slice(0, 10);
  const table = (sex: string) => recordTable(view.boxes[1], [
    r({ id: "a", entryId: "e1", kind: "haemoglobin", value: 118, unit: "g/L", takenAt: "2026-03-01T09:00:00Z" }),
    r({ id: "b", entryId: "e2", kind: "haemoglobin", value: 128, unit: "g/L", takenAt: "2026-03-10T09:00:00Z" }),
  ], view.ranges, sex, dayOf);
  it("a line's name carries its unit", () => {
    expect(lineLabel(view, "haemoglobin")).toBe("Haemoglobin (g/L)");
    expect(lineLabel(view, "bp")).toBe("Blood pressure (mmHg)");
    expect(lineLabel(view, "ecg")).toBe("ECG");
  });
  it("a cell says the value and High or Low in words", () => {
    const t = table("female");
    expect(cellText(t.columns[0].cells.haemoglobin, view)).toBe("118 Low");
    expect(cellText(t.columns[1].cells.haemoglobin, view)).toBe("128");
  });
  it("the change is signed, with a real minus sign, and says so when there is none", () => {
    expect(changeText(view, "haemoglobin", table("female").change.haemoglobin)).toBe("+10");
    expect(changeText(view, "haemoglobin", [-10])).toBe("\u221210");
    expect(changeText(view, "haemoglobin", [0])).toBe("No change");
    expect(changeText(view, "haemoglobin", undefined)).toBe("");
    expect(changeText(view, "bp", [4, -2])).toBe("+4/\u22122"); // both numbers of a blood pressure
  });
  it("a line nothing is marked on is named once under the table, not in every cell", () => {
    const t = table("unknown");
    expect(cellText(t.columns[0].cells.haemoglobin, view)).toBe("118");
    expect(unmarkedLines(t, view)).toEqual(["Haemoglobin (g/L)"]);
    expect(unmarkedLines(table("male"), view)).toEqual([]);
  });
  it("a column is headed by its date, and by its time too when another shares its day", () => {
    const day = (iso: string) => `day ${iso.slice(8, 10)}`;
    const dayTime = (iso: string) => `time ${iso.slice(11, 16)}`;
    const t = table("male");
    expect(columnHeading(t.columns[0], day, dayTime)).toBe("day 01");
    const same = recordTable(view.boxes[0], [
      r({ id: "a", entryId: "e1", kind: "weight", takenAt: "2026-03-01T09:00:00Z" }),
      r({ id: "b", entryId: "e2", kind: "weight", takenAt: "2026-03-01T11:00:00Z" }),
    ], view.ranges, "male", dayOf);
    expect(same.columns.map((c) => columnHeading(c, day, dayTime))).toEqual(["time 09:00", "time 11:00"]);
  });
  it("the scroll box is named by its box and how many columns it holds, counted in words", () => {
    expect(tableName(table("male"))).toBe("Blood results, 2 columns");
    const one = recordTable(view.boxes[0], [
      r({ id: "a", entryId: "e1", kind: "weight", takenAt: "2026-03-01T09:00:00Z" }),
    ], view.ranges, "male", dayOf);
    expect(tableName(one)).toBe("Vital signs, 1 column");
    // Two entries of one day share a column, so the count is the columns, not the entries.
    const sameDay = recordTable(view.boxes[0], [
      r({ id: "a", entryId: "e1", kind: "weight", takenAt: "2026-03-01T09:00:00Z" }),
      r({ id: "b", entryId: "e2", kind: "bp", takenAt: "2026-03-01T11:00:00Z" }),
    ], view.ranges, "male", dayOf);
    expect(tableName(sameDay)).toBe("Vital signs, 1 column");
  });
  it("recordDocTables gives the last columns only, with the hospital BMI in the newest", () => {
    const readings = [
      r({ id: "h", entryId: "e1", kind: "height", value: 180, unit: "cm", takenAt: "2026-03-01T09:00:00Z" }),
      r({ id: "w", entryId: "e1", kind: "weight", value: 100, unit: "kg", takenAt: "2026-03-01T09:00:00Z" }),
      r({ id: "w2", entryId: "e2", kind: "weight", value: 95, unit: "kg", takenAt: "2026-03-05T09:00:00Z" }),
      r({ id: "w3", entryId: "e3", kind: "weight", value: 90, unit: "kg", takenAt: "2026-03-09T09:00:00Z" }),
    ];
    const vitals = { key: "vitals", label: "Vital signs", kinds: ["height", "weight"] };
    const v = { ...view, boxes: [vitals], kinds: [...view.kinds, { key: "height", label: "Height", measures: ["height"], note: false }],
      measures: [...view.measures, { key: "height", label: "Height", unit: "cm", decimals: 1 }], readings };
    const [t] = recordDocTables(v, "male", dayOf, dayOf, 2);
    expect(t.columns).toEqual(["Line", "2026-03-05", "2026-03-09"]);
    expect(t.rows).toEqual([
      ["Height (cm)", "\u2014", "\u2014"],
      ["Weight (kg)", "95.0", "90.0"],
      ["Hospital BMI", "\u2014", "27.8"],
    ]);
  });
});

// A column holds several entries where they share a day and no line repeats (records.ts), so the
// … must name each of them: marking "the entry" took only the first away (S73 verification 1, F-1).
describe("a column's entries (S73 verification 1, F-1)", () => {
  const dayOf = (iso: string) => iso.slice(0, 10);
  const merged = recordTable(view.boxes[0], [
    r({ id: "w", entryId: "e1", kind: "weight", value: 70, unit: "kg", takenAt: "2026-03-01T08:00:00Z" }),
    r({ id: "b", entryId: "e2", kind: "bp", value: 128, value2: 82, unit: "mmHg", takenAt: "2026-03-01T14:00:00Z" }),
    r({ id: "h", entryId: "e2", kind: "heartRate", value: 72, unit: "beats/min", takenAt: "2026-03-01T14:00:00Z" }),
  ], view.ranges, "male", dayOf);

  it("names every entry of a merged column, oldest first, with its own values in the box's line order", () => {
    expect(merged.columns).toHaveLength(1); // one column, two entries
    expect(columnEntries(merged, merged.columns[0], view)).toEqual([
      { entryId: "e1", at: "2026-03-01T08:00:00Z", values: ["Weight (kg): 70.0"] },
      { entryId: "e2", at: "2026-03-01T14:00:00Z", values: ["Blood pressure (mmHg): 128/82", "Heart rate (beats/min): 72"] },
    ]);
  });

  it("names just the one entry of an ordinary column, High and Low included", () => {
    const one = recordTable(view.boxes[1], [
      r({ id: "a", entryId: "e9", kind: "haemoglobin", value: 118, unit: "g/L", takenAt: "2026-03-02T09:00:00Z" }),
    ], view.ranges, "female", dayOf);
    expect(columnEntries(one, one.columns[0], view)).toEqual([
      { entryId: "e9", at: "2026-03-02T09:00:00Z", values: ["Haemoglobin (g/L): 118 Low"] },
    ]);
  });

  it("keeps a corrected value with the entry it corrects, showing the value that counts", () => {
    const was = r({ id: "w0", entryId: "e1", kind: "weight", value: 70, takenAt: "2026-03-01T08:00:00Z", supersededBy: "w1" });
    const t = recordTable(view.boxes[0], [
      was,
      r({ id: "w1", entryId: "e1", kind: "weight", value: 71, takenAt: "2026-03-01T08:00:00Z", corrects: "w0", reason: "Scale not zeroed" }),
      r({ id: "b", entryId: "e2", kind: "bp", value: 128, value2: 82, unit: "mmHg", takenAt: "2026-03-01T14:00:00Z" }),
    ], view.ranges, "male", dayOf);
    expect(columnEntries(t, t.columns[0], view)).toEqual([
      { entryId: "e1", at: "2026-03-01T08:00:00Z", values: ["Weight (kg): 71.0"] },
      { entryId: "e2", at: "2026-03-01T14:00:00Z", values: ["Blood pressure (mmHg): 128/82"] },
    ]);
  });

  it("heads the panel and the … with how many entries the column holds", () => {
    expect(entryActionsTitle(1, "30 Dec 2026")).toBe("The entry of 30 Dec 2026");
    expect(entryActionsTitle(2, "30 Dec 2026")).toBe("The 2 entries of 30 Dec 2026");
  });

  it("says how many entries the column holds, and claims different times only where they differ", () => {
    // S73 test report 3, found while exploring 1: readings used to be saved one at a time, so every
    // column of a pre-S73 episode holds entries of the very same minute.
    expect(entryCountNote(["30/12/2026, 08:00", "30/12/2026, 14:00"])).toBe(
      "This column holds 2 entries, measured at different times. Each is marked on its own.",
    );
    expect(entryCountNote(["30/12/2026, 10:34", "30/12/2026, 10:34"])).toBe(
      "This column holds 2 entries. Each is marked on its own.",
    );
  });

  it("tells two buttons of the same minute apart by their values", () => {
    // S73 test report 3, found while exploring 1: both buttons carried one and the same name.
    const when = (iso: string) => iso.slice(11, 16);
    const height = { entryId: "e1", at: "2026-03-01T10:34:00Z", values: ["Height (cm): 170.0"] };
    const weight = { entryId: "e2", at: "2026-03-01T10:34:00Z", values: ["Weight (kg): 55.0"] };
    expect(entryActionNames([height, weight], when)).toEqual([
      "Mark the entry entered in error: measured 10:34, Height (cm): 170.0",
      "Mark the entry entered in error: measured 10:34, Weight (kg): 55.0",
    ]);
    // Different minutes: the time alone tells them apart, as it did before.
    expect(entryActionNames([height, { ...weight, at: "2026-03-01T14:00:00Z" }], when)).toEqual([
      "Mark the entry entered in error: measured 10:34",
      "Mark the entry entered in error: measured 14:00",
    ]);
    // One entry: the button's own words are name enough.
    expect(entryActionNames([height], when)).toEqual([undefined]);
  });

  it("says what a marking takes away, one entry at a time where the column holds several", () => {
    // S73 test report 2, found while exploring 5: words written for one entry read, over a column
    // of three, as if one press would take the lot.
    expect(entryActionsNote(1)).toBe(
      "Mark a whole entry entered in error, for example when another patient's results were typed in. " +
        "Every value of it that still counts stops counting and stays in the history.",
    );
    const several = entryActionsNote(3);
    expect(several).toContain("Mark one of these entries entered in error");
    expect(several).toContain("Every value of that entry that still counts stops counting and stays in the history.");
    expect(several).not.toContain("a whole entry");
  });
});

describe("correctionRequest", () => {
  it("keeps the reading's kind and needs a reason", () => {
    expect(correctionRequest(view, "weight", ["80.5"], "", "Scale not zeroed")).toEqual({ body: { value: 80.5, reason: "Scale not zeroed" } });
    expect(correctionRequest(view, "weight", ["80.5"], "", "  ")).toEqual({ error: "Say why the reading is corrected." });
    expect(correctionRequest(view, "weight", [""], "", "x")).toEqual({ error: "Enter the weight." });
  });
});

describe("the date-time box", () => {
  it("round-trips a time in the browser's own zone, to the minute", () => {
    const d = new Date(2026, 9, 29, 9, 30);
    expect(toLocalInput(d)).toBe("2026-10-29T09:30");
    expect(new Date(fromLocalInput("2026-10-29T09:30") ?? "").getTime()).toBe(d.getTime());
  });
});

describe("measuredAt (test report 1: the time could lag the save)", () => {
  const now = new Date(2026, 9, 29, 17, 20);
  it("is the time of Save while the box hasn't been changed", () => {
    expect(measuredAt(false, "2026-10-29T17:05", now)).toBe("2026-10-29T17:20");
  });
  it("is what the clinician typed once they changed it", () => {
    expect(measuredAt(true, "2026-10-28T08:00", now)).toBe("2026-10-28T08:00");
  });
});

describe("the Hospital BMI row on the POA Summary (S46 verification 2, F-3)", () => {
  const readings = [
    { kind: "height", value: 180, takenAt: "2026-10-29T09:00:00Z", enteredAt: "2026-10-29T09:00:00Z" },
    { kind: "weight", value: 100, takenAt: "2026-10-29T09:00:00Z", enteredAt: "2026-10-29T09:00:00Z" },
  ] as Reading[];
  it("shows the BMI once it's loaded", () => {
    expect(hospitalBmiRow({ ...view, readings }, "")).toContain("30.9");
  });
  it("says so when the readings couldn't be loaded, so it doesn't read as observations being off", () => {
    expect(hospitalBmiRow(null, "We couldn't reach the server.")).toBe("Couldn't be loaded");
  });
  it("has no row with observations off, or while loading", () => {
    expect(hospitalBmiRow("off", "")).toBeNull();
    expect(hospitalBmiRow(null, "")).toBeNull();
  });
  it("keeps the readings it has if a later load fails", () => {
    expect(hospitalBmiRow({ ...view, readings }, "We couldn't reach the server.")).toContain("30.9");
  });
});
