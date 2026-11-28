import { describe, expect, it } from "vitest";
import { documentChoices, documentName, type DocumentTemplateChoice } from "./documentChoices";

const t: DocumentTemplateChoice[] = [
  { id: "full", name: "Full POA", platform: true, hospitalId: null, platformDefault: true },
  { id: "gp", name: "GP letter", platform: true, hospitalId: null, platformDefault: false },
  { id: "trust", name: "Trust letter", platform: false, hospitalId: null, platformDefault: false },
  { id: "a1", name: "A1 summary", platform: false, hospitalId: "h-a1", platformDefault: false },
  { id: "a2", name: "A2 summary", platform: false, hospitalId: "h-a2", platformDefault: false },
];

describe("the default document's choices (S55)", () => {
  it("offers the trust Preopsis's and its every-hospital templates", () => {
    expect(documentChoices(t, null, "")).toEqual([
      { value: "", label: "None chosen: Preopsis's “Full POA”" },
      { value: "full", label: "Full POA (Preopsis's)" },
      { value: "gp", label: "GP letter (Preopsis's)" },
      { value: "trust", label: "Trust letter" },
    ]);
  });

  it("adds a hospital's own for that hospital only", () => {
    const values = documentChoices(t, "h-a1", "").map((c) => c.value);
    expect(values).toEqual(["", "full", "gp", "trust", "a1"]);
  });

  it("keeps a chosen template that's since been retired, saying so", () => {
    expect(documentChoices(t, null, "gone").at(-1)).toEqual({ value: "gone", label: "A retired template: Preopsis's “Full POA” is used" });
  });

  it("names Preopsis's default by the template marked, whatever it's called (verification 1, V-2)", () => {
    const renamed = t.map((x) => (x.id === "full" ? { ...x, name: "Full POA (2026)" } : x));
    expect(documentChoices(renamed, null, "")[0]).toEqual({ value: "", label: "None chosen: Preopsis's “Full POA (2026)”" });
    expect(documentName(renamed, "")).toBe("Preopsis's “Full POA (2026)”");
    // None marked (it's retired): Print opens the first template offered.
    const none = t.filter((x) => x.id !== "full");
    expect(documentChoices(none, null, "")[0]).toEqual({ value: "", label: "None chosen: the first template offered" });
  });

  it("names a value for the read-only view", () => {
    expect(documentName(t, "trust")).toBe("Trust letter");
    expect(documentName(t, "")).toBe("Preopsis's “Full POA”");
  });
});
