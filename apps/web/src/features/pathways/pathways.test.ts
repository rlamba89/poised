import { describe, expect, it } from "vitest";
import type { Step } from "@poised/clinical";
import { anchorChoices, contentName, formFrom, formName, formValue, notAt, numberShown, questionnaireChoices, stepCount, stepName, typedNumber, notAt as notAtHospitals } from "./pathways";
import type { PromsPageData } from "@/features/proms/proms";

// The pathway editor's small rules (S60; PB-741), which don't need React. The step's own shape and
// its words are @poised/clinical's pathway.ts; Go checks the shape when it's saved.

const data = {
  promsOn: true,
  instruments: [
    { id: "eq5d5l", name: "EQ-5D-5L", hospitals: [{ id: "h1", name: "A1", allowed: true }, { id: "h2", name: "A2", allowed: false }] },
    { id: "oxfordhip", name: "Oxford Hip Score", hospitals: [{ id: "h1", name: "A1", allowed: false }, { id: "h2", name: "A2", allowed: false }] },
  ],
  checkIns: [
    { id: "c1", name: "Wound check", status: "published", versionNo: 1 },
    { id: "c2", name: "A draft", status: "draft", versionNo: 1 },
    { id: "c3", name: "A new draft of a published one", status: "draft", versionNo: 2 },
  ],
  hospitals: [{ id: "h1", name: "A1", promsOn: true }, { id: "h2", name: "A2", promsOn: false }],
} as unknown as PromsPageData;

const library = [{ id: "v1", kind: "video", title: "Getting fit for surgery" }] as never;

describe("the questionnaire menu", () => {
  it("offers the platform's instruments and the check-ins with a published version", () => {
    expect(questionnaireChoices(data).map((c) => c.value)).toEqual(["i:eq5d5l", "i:oxfordhip", "i:oxfordknee", "c:c1", "c:c3"]);
  });
  // S60 verification 1, finding 3: with PROMs off for the whole trust the PROMs page is a 403, and
  // the editor used to show a step's instrument id. The names come from the platform's own list.
  it("names the instruments with no PROMs page at all", () => {
    expect(questionnaireChoices(null).map((c) => c.label)).toContain("EQ-5D-5L");
    expect(formName({ kind: "form", anchor: "baseline", instrument: "eq5d5l" }, null)).toBe("EQ-5D-5L");
  });
  it("reads a step's questionnaire as one value", () => {
    expect(formValue({ kind: "form", anchor: "baseline", instrument: "eq5d5l" })).toBe("i:eq5d5l");
    expect(formValue({ kind: "form", anchor: "discharge", checkIn: "c1" })).toBe("c:c1");
  });
});

describe("formFrom", () => {
  it("swaps the questionnaire and keeps the time point", () => {
    const was: Step = { kind: "form", anchor: "discharge", days: 180, window: 28, instrument: "eq5d5l" };
    expect(formFrom("i:oxfordhip", was)).toEqual({ ...was, instrument: "oxfordhip" });
  });
  it("moves a check-in off the baseline, which it may not use", () => {
    expect(formFrom("c:c1", { kind: "form", anchor: "baseline", instrument: "eq5d5l" })).toEqual({
      kind: "form", anchor: "discharge", checkIn: "c1", days: 180, window: 28,
    });
  });
  it("drops the instrument when a check-in is chosen, and the other way round", () => {
    expect(formFrom("c:c1", { kind: "form", anchor: "discharge", days: 7, window: 14, instrument: "eq5d5l" }).instrument).toBeUndefined();
    expect(formFrom("i:eq5d5l", { kind: "form", anchor: "discharge", days: 7, window: 14, checkIn: "c1" }).checkIn).toBeUndefined();
  });
});

describe("names", () => {
  it("names a questionnaire, a check-in no longer published, a video and a task", () => {
    expect(formName({ kind: "form", anchor: "baseline", instrument: "eq5d5l" }, data)).toBe("EQ-5D-5L");
    expect(formName({ kind: "form", anchor: "discharge", checkIn: "c1" }, data)).toBe("Check-in: Wound check");
    expect(formName({ kind: "form", anchor: "discharge", checkIn: "gone" }, data)).toBe("A check-in no longer published");
    expect(contentName({ kind: "information", anchor: "operation", content: "v1" }, library)).toBe("Getting fit for surgery");
    expect(contentName({ kind: "information", anchor: "operation", content: "gone" }, library)).toBe("An item no longer in the library");
    expect(stepName({ kind: "task", anchor: "discharge", days: 2, team: "nurse", title: "Ring the patient" }, data, library)).toBe("Ring the patient");
  });
});

describe("notAt", () => {
  it("names the hospitals that won't use a questionnaire step, and never an information or task step", () => {
    expect(notAt({ kind: "form", anchor: "baseline", instrument: "eq5d5l" }, data)).toEqual(["A2"]);
    expect(notAt({ kind: "form", anchor: "baseline", instrument: "oxfordhip" }, data)).toEqual(["A1", "A2"]);
    expect(notAt({ kind: "form", anchor: "discharge", checkIn: "c1" }, data)).toEqual(["A2"]);
    expect(notAtHospitals({ kind: "information", anchor: "operation", content: "v1" }, data)).toEqual([]);
    expect(notAt({ kind: "form", anchor: "baseline", instrument: "eq5d5l" }, null)).toEqual([]);
  });
});

describe("stepCount", () => {
  it("counts the steps for the list", () => {
    expect(stepCount(0)).toBe("");
    expect(stepCount(1)).toBe("1 step");
    expect(stepCount(4)).toBe("4 steps");
  });
});

// Test report 1, F1: typing "-14" over a selected "-7" left "014" in the box and saved 0, because
// Mantine's NumberInput reports "-" (a string) while the number is still being typed and that was
// coerced to 0, which then replaced what the box showed.
describe("a step's number box while it's being typed", () => {
  it("keeps the half-typed text and leaves the step's own value alone", () => {
    expect(typedNumber(-14)).toEqual({ typing: null, value: -14 });
    expect(typedNumber(0)).toEqual({ typing: null, value: 0 });
    expect(typedNumber("-")).toEqual({ typing: "-", value: null });
    expect(typedNumber("")).toEqual({ typing: "", value: null });
  });

  it("shows the half-typed text, else the step's value", () => {
    expect(numberShown("-", -7, 0)).toBe("-");
    expect(numberShown("", 7, 0)).toBe("");
    expect(numberShown(null, -14, 0)).toBe(-14);
    expect(numberShown(null, undefined, 28)).toBe(28);
  });

  it("types -14 over -7 one keystroke at a time", () => {
    // "-" replaces the selection, then "1" and "4" come: only the real numbers reach the step.
    let typing: string | null = null;
    let days = -7;
    for (const v of ["-", -1, -14] as (number | string)[]) {
      const next = typedNumber(v);
      typing = next.typing;
      if (next.value !== null) days = next.value;
    }
    expect(days).toBe(-14);
    expect(numberShown(typing, days, 0)).toBe(-14);
  });
});

// S67 (S62's walkthrough leftover): "With the HQ (before the operation)" was cut short in the
// "Counted from" box, which is 180 px wide. Every option now fits it.
describe("the Counted from menu", () => {
  it("calls the baseline 'With the HQ', short enough for the box", () => {
    expect(anchorChoices("form").map((c) => c.label)).toEqual([
      "With the HQ", "listing", "the POA date", "the operation", "discharge",
    ]);
  });
  it("offers the baseline only to a questionnaire, and never to the HQ step", () => {
    expect(anchorChoices("task").map((c) => c.value)).toEqual(["listing", "poa", "operation", "discharge"]);
    expect(anchorChoices("hq").map((c) => c.value)).toEqual(["listing", "poa", "operation"]);
  });
  it("keeps every option inside the box: at most 18 characters", () => {
    for (const kind of ["form", "information", "task", "message", "hq"] as const) {
      for (const c of anchorChoices(kind)) expect(c.label.length).toBeLessThanOrEqual(18);
    }
  });
});
