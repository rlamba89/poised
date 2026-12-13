// PROMs results (S59, PRM-05): each instrument's comparable number, the change from baseline and
// the rule that asks a clinician to look.
import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import type { PromsResult } from "./proms";
import {
  goPromsMeasures, promsMeasure, PROMS_MEASURES, promsResults, promsReview, promsThresholds, promsValue, type PromsFormResult,
} from "./promsResults";

const goDir = new URL("../../../apps/api/internal/proms/", import.meta.url);
const readGo = (name: string) => JSON.parse(readFileSync(new URL(name, goDir), "utf8"));

const oxford = (score: number | undefined): PromsResult => ({ kind: "oxford", score, max: 48, ...(score === undefined ? { missing: ["Question 1"] } : {}) });
const eq5d = (index: number | undefined): PromsResult => ({ kind: "eq5d5l", profile: index === undefined ? undefined : "11111", index, vas: 80 });

const form = (over: Partial<PromsFormResult> & Pick<PromsFormResult, "id" | "instrument" | "at">): PromsFormResult => ({
  name: "Oxford Hip Score", days: null, state: "completed", result: null, ...over,
});

describe("the measures: what is compared for each instrument", () => {
  it("covers every licensed instrument, each a number where a fall means worse", () => {
    expect(PROMS_MEASURES.map((m) => m.instrument)).toEqual(["eq5d5l", "oxfordhip", "oxfordknee"]);
    expect(PROMS_MEASURES.every((m) => m.worse === "down")).toBe(true);
    for (const m of PROMS_MEASURES) {
      expect(m.default).toBeGreaterThan(m.min - 0.000001);
      expect(m.default).toBeLessThan(m.max + 0.000001);
      expect(m.source).not.toBe("");
    }
  });
  it("is what Go holds (regenerate with `npm run proms -w packages/clinical`)", () => {
    expect(readGo("measures.json")).toEqual(JSON.parse(JSON.stringify(goPromsMeasures())));
  });
  it("has none for a trust's own check-in, which is never compared with a baseline", () => {
    expect(promsMeasure("checkin:7f1b4f6a-0000-4000-8000-000000000001")).toBeUndefined();
    expect(promsMeasure("")).toBeUndefined();
  });
});

describe("promsValue: the number compared, from a stored result", () => {
  it("is an Oxford score out of 48, and EQ-5D-5L's index", () => {
    expect(promsValue("oxfordhip", oxford(31))).toBe(31);
    expect(promsValue("eq5d5l", eq5d(0.812))).toBe(0.812);
  });
  it("is nothing for an Incomplete score, a missing index or an instrument with no measure", () => {
    expect(promsValue("oxfordhip", oxford(undefined))).toBeUndefined();
    expect(promsValue("eq5d5l", eq5d(undefined))).toBeUndefined();
    expect(promsValue("oxfordhip", null)).toBeUndefined();
    expect(promsValue("checkin:x", oxford(10))).toBeUndefined();
  });
});

describe("promsThresholds: the platform's figures with the trust's over them", () => {
  it("falls back to the platform's for an instrument the trust hasn't set", () => {
    const d = Object.fromEntries(PROMS_MEASURES.map((m) => [m.instrument, m.default]));
    expect(promsThresholds(undefined)).toEqual(d);
    expect(promsThresholds({})).toEqual(d);
    expect(promsThresholds({ oxfordhip: 5 })).toEqual({ ...d, oxfordhip: 5 });
  });
  it("ignores anything that isn't a number for a known instrument", () => {
    const d = promsThresholds({});
    expect(promsThresholds({ oxfordhip: "5", shoeSize: 9, eq5d5l: null })).toEqual(d);
  });
});

describe("promsReview: the task rule (PRM-05)", () => {
  const hip = promsMeasure("oxfordhip")!;
  it("asks for review at the threshold and beyond, not just under it", () => {
    expect(promsReview("oxfordhip", 30, 22, 8)).toBe("Review PROMs: Oxford Hip Score fell by 8 since baseline");
    expect(promsReview("oxfordhip", 30, 21, 8)).toBe("Review PROMs: Oxford Hip Score fell by 9 since baseline");
    expect(promsReview("oxfordhip", 30, 23, 8)).toBe("");
  });
  it("says nothing when the patient is better, or the same", () => {
    expect(promsReview("oxfordhip", 20, 44, 8)).toBe("");
    expect(promsReview("oxfordhip", 20, 20, 8)).toBe("");
  });
  it("writes EQ-5D-5L's index to its own number of places", () => {
    expect(promsReview("eq5d5l", 0.812, 0.692, 0.07)).toBe("Review PROMs: EQ-5D-5L index fell by 0.120 since baseline");
  });
  it("says nothing without a baseline, without a score, or for a check-in (question 3)", () => {
    expect(promsReview("oxfordhip", undefined, 2, 8)).toBe("");
    expect(promsReview("oxfordhip", 30, undefined, 8)).toBe("");
    expect(promsReview("checkin:x", 30, 2, 8)).toBe("");
  });
  it("uses the threshold it's given, not the platform's", () => {
    expect(promsReview("oxfordhip", 30, 26, hip.default)).toBe("");
    expect(promsReview("oxfordhip", 30, 26, 4)).toBe("Review PROMs: Oxford Hip Score fell by 4 since baseline");
  });
  it("agrees with Go on the shared cases (apps/api/internal/proms/testdata/results.json)", () => {
    const cases = readGo("testdata/results.json") as {
      name: string; instrument: string; baseline: number | null; followUp: number | null; threshold: number; review: string;
    }[];
    expect(cases.length).toBeGreaterThan(8);
    for (const c of cases) {
      const got = promsReview(c.instrument, c.baseline ?? undefined, c.followUp ?? undefined, c.threshold);
      expect([c.name, got]).toEqual([c.name, c.review]);
    }
  });
});

describe("promsResults: each instrument's time points and the change from baseline", () => {
  const thresholds = promsThresholds({});
  it("puts the baseline first, then each follow-up by its day, with the change", () => {
    const series = promsResults([
      form({ id: "f3", instrument: "oxfordhip", at: "after_discharge", days: 365, result: oxford(44) }),
      form({ id: "f1", instrument: "oxfordhip", at: "baseline", result: oxford(20) }),
      form({ id: "f2", instrument: "oxfordhip", at: "after_discharge", days: 180, result: oxford(38) }),
    ], thresholds);
    expect(series).toHaveLength(1);
    expect(series[0].points.map((p) => [p.formId, p.value, p.change, p.muchWorse, p.noBaseline])).toEqual([
      ["f1", 20, undefined, false, false],
      ["f2", 38, 18, false, false],
      ["f3", 44, 24, false, false],
    ]);
    expect(series[0].threshold).toBe(promsMeasure("oxfordhip")!.default);
  });
  it("marks a follow-up much worse than baseline (PRM-05)", () => {
    const series = promsResults([
      form({ id: "b", instrument: "oxfordhip", at: "baseline", result: oxford(30) }),
      form({ id: "f", instrument: "oxfordhip", at: "after_discharge", days: 180, result: oxford(21) }),
    ], { ...thresholds, oxfordhip: 8 });
    expect(series[0].points[1]).toMatchObject({ change: -9, muchWorse: true, noBaseline: false });
  });
  it("shows a follow-up with no baseline, with no change and no task (question 3)", () => {
    const series = promsResults([
      form({ id: "f", instrument: "oxfordhip", at: "after_discharge", days: 180, result: oxford(5) }),
    ], thresholds);
    expect(series[0].points).toEqual([{ formId: "f", at: "after_discharge", days: 180, value: 5, change: undefined, muchWorse: false, noBaseline: true }]);
  });
  it("treats an Incomplete baseline as no baseline", () => {
    const series = promsResults([
      form({ id: "b", instrument: "oxfordhip", at: "baseline", result: oxford(undefined) }),
      form({ id: "f", instrument: "oxfordhip", at: "after_discharge", days: 180, result: oxford(2) }),
    ], thresholds);
    expect(series[0].points.map((p) => [p.value, p.noBaseline, p.muchWorse])).toEqual([[undefined, false, false], [2, true, false]]);
  });
  it("leaves out a form nobody has completed, and keeps a completed one whose score is Incomplete", () => {
    const series = promsResults([
      form({ id: "b", instrument: "oxfordhip", at: "baseline", result: oxford(30) }),
      form({ id: "open", instrument: "oxfordhip", at: "after_discharge", days: 180, state: "not_started" }),
      form({ id: "miss", instrument: "oxfordhip", at: "after_discharge", days: 365, state: "missed" }),
      form({ id: "part", instrument: "oxfordhip", at: "after_discharge", days: 730, result: oxford(undefined) }),
    ], thresholds);
    expect(series[0].points.map((p) => p.formId)).toEqual(["b", "part"]);
  });
  it("keeps the instruments apart, in the library's order, and counts a check-in without comparing it", () => {
    const series = promsResults([
      form({ id: "c", instrument: "checkin:abc", name: "Recovery check-in", at: "after_discharge", days: 42, result: oxford(3) }),
      form({ id: "h", instrument: "oxfordhip", at: "baseline", result: oxford(20) }),
      form({ id: "e", instrument: "eq5d5l", name: "EQ-5D-5L", at: "baseline", result: eq5d(0.7) }),
    ], thresholds);
    expect(series.map((s) => s.instrument)).toEqual(["eq5d5l", "oxfordhip", "checkin:abc"]);
    const checkIn = series[2];
    expect([checkIn.measure, checkIn.threshold]).toEqual([undefined, undefined]);
    expect(checkIn.points.map((p) => [p.value, p.muchWorse, p.noBaseline])).toEqual([[undefined, false, false]]);
  });
  it("is empty when nothing has been completed", () => {
    expect(promsResults([], thresholds)).toEqual([]);
    expect(promsResults([form({ id: "x", instrument: "eq5d5l", at: "baseline", state: "not_started" })], thresholds)).toEqual([]);
  });
});
