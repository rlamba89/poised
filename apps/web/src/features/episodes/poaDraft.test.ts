import { describe, expect, it } from "vitest";
import { poaSetMarks, validatedTabName } from "./poaDraft";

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

describe("validatedTabName: what the first tab is called (S67; S62's leftover)", () => {
  it("says 'Validated summary' once a Question Set has been validated", () => {
    expect(validatedTabName({ a: { validatedAt: "2026-12-01T10:00:00Z" } })).toBe("Validated summary");
    expect(validatedTabName({ a: { validatedAt: null }, b: { validatedAt: "2026-12-01T10:00:00Z" } })).toBe("Validated summary");
  });
  it("says 'Clinician's summary' when nobody has validated anything: an auto-triaged episode", () => {
    expect(validatedTabName({})).toBe("Clinician's summary");
    expect(validatedTabName({ a: { validatedAt: null } })).toBe("Clinician's summary");
  });
});
