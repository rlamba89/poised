import { describe, expect, it } from "vitest";
import { unopened, unopenedText } from "./pagesSeen";

describe("the pages a clinician hasn't opened (S62)", () => {
  const pages = [{ name: "p1", title: "Health" }, { name: "p2", title: "Anaesthetics" }, { name: "p3", title: "Allergies" }];
  it("lists them in order, and none once all are opened", () => {
    expect(unopened(pages, new Set(["p1"])).map((p) => p.name)).toEqual(["p2", "p3"]);
    expect(unopened(pages, new Set(["p3", "p2", "p1"]))).toEqual([]);
  });
  it("names them", () => {
    expect(unopenedText(pages.slice(1))).toBe("Look at every page before you validate. Not opened yet: Anaesthetics, Allergies.");
  });
});
