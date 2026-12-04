import { describe, expect, it } from "vitest";
import { baselineNote, laterText, notUsedText, stateText, type PanelForm, type PanelLine } from "./promsWords";

const day = (iso: string) => iso.slice(0, 10);
const form = (f: Partial<PanelForm>): PanelForm => ({
  id: "f", instrument: "eq5d5l", name: "EQ-5D-5L", at: "baseline", days: null, state: "not_started",
  submittedAt: null, submittedByName: null, enteredByName: null, result: null, resultError: null, ...f,
});

describe("the episode's PROMs panel (S57)", () => {
  it("says each form's state, and who sent it", () => {
    expect(stateText(form({}), day)).toBe("Not started");
    expect(stateText(form({ state: "started", enteredByName: "Cara Clinician" }), day)).toBe("Started (answers entered by Cara Clinician)");
    expect(stateText(form({ state: "completed", submittedAt: "2026-11-28T10:00:00Z" }), day)).toBe("Completed 2026-11-28 by the patient");
    expect(stateText(form({ state: "completed", submittedAt: "2026-11-28T10:00:00Z", submittedByName: "Cara Clinician" }), day))
      .toBe("Completed 2026-11-28 on the patient's behalf by Cara Clinician");
  });

  it("says the baseline isn't completed yet (S57 answers 5: it never holds the episode up)", () => {
    expect(baselineNote([form({ state: "completed" }), form({ name: "Oxford Hip Score", state: "started" })])).toBe("Baseline: not yet completed (Oxford Hip Score).");
    expect(baselineNote([form({ state: "completed" })])).toBe("");
    expect(baselineNote([])).toBe("");
  });

  it("names the lines the hospital can't use (answers 3), and those asked after discharge", () => {
    const lines: PanelLine[] = [
      { instrument: "eq5d5l", at: "baseline" },
      { instrument: "oxfordhip", at: "baseline", notAllowed: true },
      { instrument: "oxfordhip", at: "after_discharge", days: 180, window: 28, notAllowed: true },
      { instrument: "eq5d5l", at: "after_discharge", days: 180, window: 28 },
      { checkIn: "c1", at: "after_discharge", days: 7, window: 14 },
    ];
    expect(notUsedText(lines, "Hospital A2")).toBe(
      "Not used at Hospital A2, which hasn't opted in: Oxford Hip Score, before the operation; Oxford Hip Score, 180 days after discharge (open for 28 days).",
    );
    expect(laterText(lines)).toBe("After discharge: EQ-5D-5L, 180 days after discharge (open for 28 days); a recovery check-in, 7 days after discharge (open for 14 days).");
    expect(notUsedText([lines[0]], "Hospital A1")).toBe("");
    expect(laterText([lines[0]])).toBe("");
  });
});
