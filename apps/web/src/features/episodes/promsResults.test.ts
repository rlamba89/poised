import { describe, expect, it } from "vitest";
import type { PromsResult } from "@poised/clinical";
import { changeCell, pointTime, promsDocRows, promsSeries, scoreCell, thresholdNote } from "./promsResults";
import type { PanelForm, PromsPanelData } from "./promsWords";

const oxford = (score?: number): PromsResult => ({ kind: "oxford", score, max: 48 });
const eq5d = (index?: number): PromsResult => ({ kind: "eq5d5l", profile: "11111", index, vas: 80 });

const form = (over: Partial<PanelForm> & Pick<PanelForm, "id" | "instrument" | "at">): PanelForm => ({
  name: "Oxford Hip Score", days: null, state: "completed", submittedAt: null, submittedByName: null, enteredByName: null,
  result: null, resultError: null, dueAt: null, closesAt: null, lastDay: null, openedAt: null, remindedAt: null,
  told: false, closedReason: null, ...over,
});

const panel = (forms: PanelForm[], over: Partial<PromsPanelData> = {}): PromsPanelData => ({
  hospital: "Hospital A1", withHq: true, lines: [], forms,
  thresholds: { eq5d5l: 0.07, oxfordhip: 8, oxfordknee: 7 }, reviewTeam: "nurse", ...over,
});

const hip = [
  form({ id: "b", instrument: "oxfordhip", at: "baseline", result: oxford(20) }),
  form({ id: "f", instrument: "oxfordhip", at: "after_discharge", days: 180, result: oxford(38) }),
];

describe("the episode's PROMs results", () => {
  it("gives one series per instrument, baseline first", () => {
    const s = promsSeries(panel(hip));
    expect(s).toHaveLength(1);
    expect(s[0].points.map((p) => [pointTime(p), scoreCell(s[0], p), changeCell(s[0], p)])).toEqual([
      ["before the operation", "20 out of 48", ""],
      ["180 days after discharge", "38 out of 48", "18 better than baseline"],
    ]);
  });
  it("says which way a change went, and when there was none", () => {
    const worse = panel([hip[0], form({ id: "f", instrument: "oxfordhip", at: "after_discharge", days: 180, result: oxford(9) })]);
    const s = promsSeries(worse)[0];
    expect(changeCell(s, s.points[1])).toBe("11 worse than baseline");
    expect(s.points[1].muchWorse).toBe(true);
    const same = promsSeries(panel([hip[0], form({ id: "f", instrument: "oxfordhip", at: "after_discharge", days: 180, result: oxford(20) })]))[0];
    expect(changeCell(same, same.points[1])).toBe("No change");
  });
  it("says “No baseline” for a follow-up the patient never gave a baseline for (question 3)", () => {
    const s = promsSeries(panel([form({ id: "f", instrument: "oxfordhip", at: "after_discharge", days: 180, result: oxford(5) })]))[0];
    expect([scoreCell(s, s.points[0]), changeCell(s, s.points[0]), s.points[0].muchWorse]).toEqual(["5 out of 48", "No baseline", false]);
  });
  it("says Incomplete, with nothing worked out, for a score with an item missing", () => {
    const s = promsSeries(panel([hip[0], form({ id: "f", instrument: "oxfordhip", at: "after_discharge", days: 180, result: oxford(undefined) })]))[0];
    expect([scoreCell(s, s.points[1]), changeCell(s, s.points[1])]).toEqual(["Incomplete", ""]);
  });
  it("writes EQ-5D-5L's index to three places", () => {
    const forms = [
      form({ id: "b", instrument: "eq5d5l", name: "EQ-5D-5L", at: "baseline", result: eq5d(0.812) }),
      form({ id: "f", instrument: "eq5d5l", name: "EQ-5D-5L", at: "after_discharge", days: 180, result: eq5d(0.692) }),
    ];
    const s = promsSeries(panel(forms))[0];
    expect([scoreCell(s, s.points[0]), scoreCell(s, s.points[1]), changeCell(s, s.points[1])])
      .toEqual(["0.812", "0.692", "0.120 worse than baseline"]);
    expect(s.points[1].muchWorse).toBe(true);
  });
  it("leaves out a trust's own check-in, which has no baseline to compare with", () => {
    const s = promsSeries(panel([form({ id: "c", instrument: "checkin:abc", name: "Recovery check-in", at: "after_discharge", days: 42, result: null })]));
    expect(s).toEqual([]);
  });
  it("uses the trust's own threshold, and says it with the review team", () => {
    const tight = panel([hip[0], form({ id: "f", instrument: "oxfordhip", at: "after_discharge", days: 180, result: oxford(16) })],
      { thresholds: { oxfordhip: 4 }, reviewTeam: "anaesthetist" });
    const s = promsSeries(tight)[0];
    expect(s.points[1].muchWorse).toBe(true);
    expect(thresholdNote(s, tight.reviewTeam)).toBe("A fall of 4 or more since baseline asks the Anaesthetist team to review it.");
  });
  it("falls back to Preopsis's threshold and the nurse team when the panel has neither", () => {
    const s = promsSeries(panel(hip, { thresholds: undefined, reviewTeam: undefined }))[0];
    expect(thresholdNote(s, undefined)).toBe("A fall of 8 or more since baseline asks the Nurse team to review it.");
  });
  it("is empty while nothing is completed", () => {
    expect(promsSeries(panel([form({ id: "x", instrument: "oxfordhip", at: "baseline", state: "not_started" })]))).toEqual([]);
  });
});

describe("the document's PROMs block rows", () => {
  it("names the instrument and its time point, then the score and the change", () => {
    expect(promsDocRows(panel(hip))).toEqual([
      { label: "Oxford Hip Score, before the operation", value: "Score 20 out of 48" },
      { label: "Oxford Hip Score, 180 days after discharge", value: "Score 38 out of 48 · 18 better than baseline" },
    ]);
  });
  it("is empty with nothing completed, so the block says so itself", () => {
    expect(promsDocRows(panel([]))).toEqual([]);
  });
});
