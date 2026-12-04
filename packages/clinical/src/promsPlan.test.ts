import { describe, expect, it } from "vitest";
import { DEFAULT_WINDOW, lineTimeWords, lineWords, newPlanLine, withTime, type PlanLine } from "./promsPlan";

describe("a procedure's PROMs plan (S57, PRM-01)", () => {
  it("adds a baseline line first", () => {
    expect(newPlanLine("eq5d5l")).toEqual({ instrument: "eq5d5l", at: "baseline" });
  });

  it("moves a line between before the operation and after discharge, with the default window", () => {
    const after = withTime(newPlanLine("oxfordhip"), "after_discharge");
    expect(after).toEqual({ instrument: "oxfordhip", at: "after_discharge", days: 180, window: DEFAULT_WINDOW });
    expect(withTime({ ...after, days: 42, window: 14 }, "baseline")).toEqual({ instrument: "oxfordhip", at: "baseline" });
    // A check-in is asked after discharge only (Go refuses one at baseline).
    expect(withTime({ checkIn: "c1", at: "after_discharge", days: 7, window: 14 }, "after_discharge")).toEqual({
      checkIn: "c1", at: "after_discharge", days: 7, window: 14,
    });
  });

  it("says a line in words", () => {
    const names = (l: PlanLine) => (l.instrument === "eq5d5l" ? "EQ-5D-5L" : "Wound check");
    expect(lineWords({ instrument: "eq5d5l", at: "baseline" }, names)).toBe("EQ-5D-5L, before the operation");
    expect(lineWords({ checkIn: "c1", at: "after_discharge", days: 7, window: 14 }, names)).toBe("Wound check, 7 days after discharge (open for 14 days)");
    expect(lineTimeWords({ instrument: "x", at: "after_discharge", days: 1, window: 1 })).toBe("1 day after discharge (open for 1 day)");
  });
});
