import { describe, expect, it } from "vitest";
import { forLabel, lineProblems, linesForSave, lockedBecause, moveLine, newLine, ownLines, typeLabel, type BoxLine } from "./recordBoxes";

const num = (over: Partial<BoxLine> = {}): BoxLine => ({ label: "CRP", type: "number", unit: "mg/L", decimals: 1, hardMin: 0, hardMax: 500, ...over });

describe("newLine", () => {
  it("gives a number its limits, a choice two empty choices and a yes/no its own two", () => {
    expect(newLine("number")).toMatchObject({ type: "number", decimals: 0, hardMin: 0, hardMax: 100 });
    expect(newLine("choice").options).toHaveLength(2);
    expect(newLine("yesno").options).toEqual([{ id: "yes", label: "Yes" }, { id: "no", label: "No" }]);
    expect(newLine("date").options).toBeUndefined();
  });
});

describe("linesForSave", () => {
  it("leaves Preopsis's own lines out and sends only what each kind takes", () => {
    const lines: BoxLine[] = [
      { id: "weight", label: "Weight", type: "number", platform: true, used: true },
      num({ id: "x1", usual: { min: 0, max: 5 } }),
      { label: " Site ", type: "text" },
      { label: "Result", type: "choice", options: [{ id: "o1", label: " Negative " }, { label: "Positive", abnormal: true }] },
      { label: "Old", type: "date", retired: true },
    ];
    expect(linesForSave(lines)).toEqual([
      { id: "x1", label: "CRP", type: "number", unit: "mg/L", decimals: 1, hardMin: 0, hardMax: 500, usual: { min: 0, max: 5 } },
      { label: "Site", type: "text" },
      { label: "Result", type: "choice", options: [{ id: "o1", label: "Negative", abnormal: false }, { label: "Positive", abnormal: true }] },
      { label: "Old", type: "date", retired: true },
    ]);
    expect(ownLines(lines)).toHaveLength(4);
  });
});

describe("lineProblems", () => {
  it("names each line", () => {
    expect(lineProblems([{ label: "  ", type: "text" }], 20)).toEqual(["Every line needs a name."]);
    expect(lineProblems([num({ hardMin: 10, hardMax: 1 })], 20)).toEqual(["CRP: give the hard limits, lowest first."]);
    expect(lineProblems([num({ usual: { min: 1, max: 900 } })], 20)).toEqual(["CRP: the usual range must be inside its hard limits, lowest first."]);
    expect(lineProblems([num({ male: { min: 1, max: 2 } })], 20)).toEqual(["CRP: give a usual range for men and one for women."]);
    expect(lineProblems([{ label: "X", type: "choice", options: [{ label: "a" }] }], 20)).toEqual(["X: give 2 to 20 choices."]);
    expect(lineProblems([{ label: "X", type: "choice", options: [{ label: "a" }, { label: " A " }] }], 20))
      .toEqual(["X: two choices read the same."]);
    expect(lineProblems([{ label: "Site", type: "text" }, { label: " site ", type: "text" }], 20))
      .toEqual(["There are two lines called “Site”."]);
    expect(lineProblems([num({ usual: { min: 0, max: 5 } }), { label: "Site", type: "text" }], 20)).toEqual([]);
  });
});

describe("the small words", () => {
  it("says why a line is locked, what a type is called and whom a box is for", () => {
    expect(lockedBecause({ label: "Height", type: "number", platform: true })).toContain("Preopsis's own");
    expect(lockedBecause({ label: "CRP", type: "number", used: true })).toContain("name, type, unit and decimals are fixed");
    expect(lockedBecause({ label: "CRP", type: "number" })).toBe("");
    expect(typeLabel("yesno")).toBe("Yes or no");
    expect(forLabel({ platform: "bloods", hospitalId: null, hospitalName: "" })).toBe("Preopsis's");
    expect(forLabel({ platform: "", hospitalId: null, hospitalName: "" })).toBe("Every hospital");
    expect(forLabel({ platform: "", hospitalId: "h1", hospitalName: "Hospital A1" })).toBe("Hospital A1 only");
  });
  it("moves a line up and down, and nowhere past the ends", () => {
    const lines: BoxLine[] = [{ label: "a", type: "text" }, { label: "b", type: "text" }];
    expect(moveLine(lines, 0, 1).map((l) => l.label)).toEqual(["b", "a"]);
    expect(moveLine(lines, 0, -1)).toBe(lines);
    expect(moveLine(lines, 1, 1)).toBe(lines);
  });
});
