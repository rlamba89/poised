import { describe, expect, it } from "vitest";
import { poaSetMarks } from "./poaDraft";

describe("poaSetMarks: a set the clinician started but hasn't validated (S54 test report 2)", () => {
  it("on the Validated summary tab, a started set not validated is a draft, said three ways", () => {
    const m = poaSetMarks(true, { validatedAt: null });
    expect(m.draft).toBe(true);
    expect(m.note).toBe("Not validated yet: these are the clinician's changes so far, not final.");
    expect(m.badge).toBe("Changed, not validated");
    expect(m.changesTitle("Smoking")).toBe("Changed by the clinician, not validated yet, on Smoking");
  });
  it("a validated set, a set the clinician hasn't started, and the patient's tab are as before", () => {
    for (const m of [poaSetMarks(true, { validatedAt: "2026-11-19T10:00:00Z" }), poaSetMarks(true, undefined), poaSetMarks(false, { validatedAt: null })]) {
      expect(m.draft).toBe(false);
      expect(m.note).toBe("");
      expect(m.badge).toBe("Changed by clinician");
      expect(m.changesTitle("Smoking")).toBe("Changed by the clinician on Smoking");
    }
  });
});
