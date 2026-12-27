import { describe, expect, it } from "vitest";
import { dueWords, moreWords, type RetentionPage, type RetentionRow } from "./retention";

const row = (over: Partial<RetentionRow> = {}): RetentionRow => ({
  episodeId: "e1", hospitalId: "h2", hospitalName: "Hospital A2", patientId: "p1",
  patientName: "Sam Retention", nationalId: "", hospitalNumber: "", archivedAt: "2027-04-10T09:00:00Z",
  dueOn: "2035-04-10", overdue: false, held: false, heldBy: "", holdReason: "", files: 0, ...over,
});

const page = (over: Partial<RetentionPage> = {}): RetentionPage => ({
  years: 8, days: 90, rows: [row()], all: false, more: false, matched: 1, limit: 200, ...over,
});

describe("dueWords", () => {
  it("says kept, due now or due", () => {
    expect(dueWords(row({ held: true, overdue: true }))).toBe("Kept");
    expect(dueWords(row({ overdue: true }))).toBe("Due now");
    expect(dueWords(row())).toBe("Due");
  });
});

// Verification 1, F-2: only "Show every archived episode" is capped, and the note used to tell an
// admin of the 90-day list to untick a box that wasn't ticked.
describe("moreWords", () => {
  it("names the box only for the list the box asked for", () => {
    expect(moreWords(page({ all: true, more: true, matched: 1204 }))).toBe(
      "Showing the 200 most recently archived of 1204. Untick the box for the ones closest to deletion.",
    );
  });
  it("sends the admin to the Patient box for the 90-day list", () => {
    const note = moreWords(page({ all: false, more: true, matched: 231 }));
    expect(note).toBe("Showing the 200 closest to deletion of 231. Use the Patient box to find a particular record.");
    expect(note).not.toContain("box for the ones");
  });
  it("is nothing when the page holds everything that matched", () => {
    expect(moreWords(page({ more: false, matched: 7 }))).toBe("");
  });
});
