// The clinical logic number (plan C10, session S66; OPS-04, NFR-14): which release's rules a
// published HQ is worked out with, and the one exception for a rule of ours found to be unsafe.
import { describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";
import { CURRENT_LOGIC, FIRST_LOGIC, LOGIC_CHANGES, logicApplies, logicOf, type LogicChange } from "./logicVersion";

const goLogic = JSON.parse(readFileSync(new URL("../../../apps/api/internal/logic/logic.json", import.meta.url), "utf8"));

describe("the number itself", () => {
  it("is a whole number, at least the first one", () => {
    expect(Number.isInteger(CURRENT_LOGIC)).toBe(true);
    expect(CURRENT_LOGIC).toBeGreaterThanOrEqual(FIRST_LOGIC);
    expect(FIRST_LOGIC).toBe(1);
  });

  it("is what Go holds (regenerate with `npm run logic -w packages/clinical`)", () => {
    expect(goLogic).toEqual({ current: CURRENT_LOGIC, first: FIRST_LOGIC });
  });

  it("counts a result worked out without a number as the first one, as versions published before S66 are", () => {
    expect(logicOf(undefined)).toBe(FIRST_LOGIC);
    expect(logicOf(2)).toBe(2);
    expect(logicOf(0)).toBe(FIRST_LOGIC); // never stored, so not trusted
    expect(logicOf(-1)).toBe(FIRST_LOGIC);
    expect(logicOf(1.5)).toBe(FIRST_LOGIC);
  });
});

// The example of both kinds. Nothing is forked today (S66 brief), so LOGIC_CHANGES is empty and
// these two stand in for the next one: an ordinary improvement, and a safety fix.
const improvement: LogicChange = {
  id: "example-improvement",
  from: 2,
  why: "An example only: an ordinary improvement waits until the trust publishes again (Rahul, 27 Oct).",
  safety: false,
};
const safetyFix: LogicChange = {
  id: "example-safety-fix",
  from: "every",
  why: "An example only: a rule of ours found unsafe reaches every live HQ at once (Rahul, 29 Dec).",
  safety: true,
};

describe("logicApplies: which published HQs a change of ours reaches", () => {
  it("an ordinary improvement reaches only the HQs published from its number on", () => {
    expect(logicApplies(improvement, 1)).toBe(false);
    expect(logicApplies(improvement, 2)).toBe(true);
    expect(logicApplies(improvement, 3)).toBe(true);
  });

  it("a safety fix reaches every live HQ, whatever it was published with", () => {
    expect(logicApplies(safetyFix, 1)).toBe(true);
    expect(logicApplies(safetyFix, 2)).toBe(true);
    expect(logicApplies(safetyFix, 99)).toBe(true);
  });

  it("marks a safety fix as one, and only a safety fix reaches every number", () => {
    expect(safetyFix.safety && safetyFix.from === "every").toBe(true);
    expect(improvement.safety).toBe(false);
    for (const c of LOGIC_CHANGES) expect(c.safety).toBe(c.from === "every");
  });
});

describe("LOGIC_CHANGES: what is forked today", () => {
  it("is empty: nothing is forked, the number is there for the next change", () => {
    expect(LOGIC_CHANGES).toEqual([]);
  });

  it("would say why, and name every change once", () => {
    expect(new Set(LOGIC_CHANGES.map((c) => c.id)).size).toBe(LOGIC_CHANGES.length);
    for (const c of LOGIC_CHANGES) expect(c.why.length).toBeGreaterThan(20);
  });
});
