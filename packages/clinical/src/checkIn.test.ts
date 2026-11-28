// A trust's recovery check-in is for patients only (S56). The same cases as Go's
// chapter.CheckInProblems (apps/api/internal/chapter/testdata/checkin.json), so the Publish window
// shows, and blocks on, what Go would refuse (S56 test report 1, F-1).
import { describe, expect, it } from "vitest";
import cases from "../../../apps/api/internal/chapter/testdata/checkin.json";
import { checkInProblems } from "./checkIn";
import type { ChapterJson } from "./doc";

describe("checkInProblems", () => {
  it.each(cases.map((c) => [c.name, c] as const))("%s (Go's cases)", (_, c) => {
    expect(checkInProblems([{ name: "Set A", audience: c.audience, doc: c.content as ChapterJson }])).toEqual(
      c.problems.map((message) => ({ set: "Set A", message })),
    );
  });
  it("names each Question Set", () => {
    const sets = [
      { name: "Wound", audience: "patient", doc: { pages: [] } },
      { name: "Nurse", audience: "clinician", doc: { pages: [] } },
    ];
    expect(checkInProblems(sets).map((p) => p.set)).toEqual(["Nurse"]);
  });
});
