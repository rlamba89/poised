import { describe, expect, it } from "vitest";
import { cell, changeText, places, rateText, timePoint, type ReportRow } from "./report";

const row = (over: Partial<ReportRow> = {}): ReportRow => ({
  hospitalId: "h1", hospital: "Hospital A1", instrument: "oxfordhip", name: "Oxford Hip Score", at: "discharge", days: 180,
  suppressed: false, patients: 10, sent: 10, completed: 8, missed: 2, optedOut: 0, notSent: 0, rate: 80,
  scored: 8, avgBaseline: 21.5, avgFollowUp: 38.2, avgChange: 16.7, ...over,
});

describe("the PROMs report's words (S59, PRM-06)", () => {
  it("names each time point", () => {
    expect(timePoint(row())).toBe("180 days after discharge");
    expect(timePoint(row({ at: "operation" }))).toBe("180 days after the operation"); // S62
    expect(timePoint(row({ days: 1 }))).toBe("1 day after discharge");
  });
  it("writes a number, and the averages to the instrument's own precision", () => {
    expect(cell(row(), 10, 5)).toBe("10");
    expect(cell(row(), row().avgBaseline, 5, places(row()))).toBe("21.5");
    expect(cell(row({ instrument: "eq5d5l" }), 0.6123, 5, places(row({ instrument: "eq5d5l" })))).toBe("0.612");
  });
  it("shows nothing but “fewer than 5” for a suppressed group, whatever it is asked for", () => {
    const small = row({ suppressed: true, patients: null, sent: null, completed: null, rate: null, avgChange: null });
    expect(cell(small, null, 5)).toBe("fewer than 5");
    expect(rateText(small, 5)).toBe("fewer than 5");
    expect(changeText(small, 5)).toBe("fewer than 5");
    // Even if the API ever sent a number with it, the row says nothing more.
    expect(cell(row({ suppressed: true }), 3, 5)).toBe("fewer than 5");
  });
  it("says the completion rate as a percentage, and nothing when nobody was asked", () => {
    expect(rateText(row(), 5)).toBe("80.0%");
    expect(rateText(row({ rate: null }), 5)).toBe("—");
  });
  it("says which way the average change went, for each instrument's own direction", () => {
    expect(changeText(row(), 5)).toBe("+16.7 (better)");
    expect(changeText(row({ avgChange: -5 }), 5)).toBe("−5.0 (worse)");
    expect(changeText(row({ avgChange: 0 }), 5)).toBe("0.0 (no change)");
    expect(changeText(row({ instrument: "eq5d5l", avgChange: 0.085 }), 5)).toBe("+0.085 (better)");
  });
  it("has no averages for a trust's own check-in, which is never compared", () => {
    const checkIn = row({ instrument: "checkin:abc", name: "Recovery check-in", scored: null, avgBaseline: null, avgFollowUp: null, avgChange: null });
    expect([cell(checkIn, checkIn.scored, 5), changeText(checkIn, 5)]).toEqual(["—", "—"]);
    expect(cell(checkIn, checkIn.completed, 5)).toBe("8");
  });
});
