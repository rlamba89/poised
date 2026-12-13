import { describe, expect, it } from "vitest";
import { PROMS_MEASURES } from "@poised/clinical";
import { isPlatformThresholds, sameThresholds, thresholdsDraft, thresholdsForSave, withThreshold } from "./promsThresholds";

const platform = Object.fromEntries(PROMS_MEASURES.map((m) => [m.instrument, m.default]));

describe("the PROMs thresholds setting (S59 answers 1)", () => {
  it("shows every instrument, Preopsis's figure where the trust has none", () => {
    expect(thresholdsDraft(undefined)).toEqual(platform);
    expect(thresholdsDraft({})).toEqual(platform);
    expect(thresholdsDraft({ oxfordhip: 5 })).toEqual({ ...platform, oxfordhip: 5 });
    expect(Object.keys(thresholdsDraft({ shoeSize: 9 }))).toEqual(PROMS_MEASURES.map((m) => m.instrument));
  });
  it("sends only what differs from Preopsis's, so the rest keeps following them", () => {
    expect(thresholdsForSave(thresholdsDraft({}))).toEqual({});
    expect(thresholdsForSave(withThreshold(thresholdsDraft({}), "oxfordhip", 5))).toEqual({ oxfordhip: 5 });
    expect(thresholdsForSave(withThreshold(thresholdsDraft({ oxfordhip: 5 }), "oxfordhip", platform.oxfordhip))).toEqual({});
  });
  it("sends what was typed when it isn't a number, for Go to refuse in its own words", () => {
    expect(thresholdsForSave(withThreshold(thresholdsDraft({}), "oxfordhip", "nine"))).toEqual({ oxfordhip: "nine" });
    expect(thresholdsForSave(withThreshold(thresholdsDraft({}), "oxfordhip", "5"))).toEqual({ oxfordhip: 5 });
    expect(thresholdsForSave(withThreshold(thresholdsDraft({}), "oxfordhip", ""))).toEqual({ oxfordhip: "" });
  });
  it("says whether anything changed, whatever order the API returned the keys in", () => {
    const stored = { oxfordknee: 4, oxfordhip: 5 };
    expect(sameThresholds(thresholdsDraft(stored), stored)).toBe(true);
    expect(sameThresholds(withThreshold(thresholdsDraft(stored), "oxfordhip", 6), stored)).toBe(false);
  });
  it("knows when the trust is on Preopsis's figures throughout", () => {
    expect(isPlatformThresholds(null)).toBe(true);
    expect(isPlatformThresholds({ oxfordhip: platform.oxfordhip })).toBe(true);
    expect(isPlatformThresholds({ oxfordhip: 5 })).toBe(false);
  });
});
