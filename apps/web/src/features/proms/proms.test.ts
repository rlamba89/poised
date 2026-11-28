import { describe, expect, it } from "vitest";
import { licenceLine, resultLines } from "./proms";

describe("resultLines: what the preview says a filled-in instrument gives", () => {
  it("EQ-5D-5L with the UK value set", () => {
    expect(resultLines({ kind: "eq5d5l", profile: "21345", index: 0.12, vas: 70 }, "UK EQ-5D-5L value set (2026)")).toEqual([
      "Profile 21345",
      "Index 0.120 (UK EQ-5D-5L value set (2026))",
      "Health today 70 out of 100",
    ]);
  });
  it("EQ-5D-5L without a value set for the country: no index, and says why", () => {
    expect(resultLines({ kind: "eq5d5l", profile: "11111", index: undefined, vas: 100 }, undefined)).toEqual([
      "Profile 11111",
      "Index: no value set for this country",
      "Health today 100 out of 100",
    ]);
  });
  it("EQ-5D-5L with a dimension left out: Incomplete, naming it; never a wrong number", () => {
    expect(resultLines({ kind: "eq5d5l", profile: undefined, index: undefined, vas: undefined, missing: ["MOBILITY", "Your health today"] }, "UK")).toEqual([
      "Profile: Incomplete",
      "Index: Incomplete",
      "Health today: Incomplete",
      "Not answered: MOBILITY, Your health today",
    ]);
  });
  it("a negative index keeps its sign and three places", () => {
    expect(resultLines({ kind: "eq5d5l", profile: "55555", index: -0.567, vas: 0 }, "UK")[1]).toBe("Index −0.567 (UK)");
  });
  it("an Oxford score", () => {
    expect(resultLines({ kind: "oxford", score: 27, max: 48 }, undefined)).toEqual(["Score 27 out of 48"]);
    expect(resultLines({ kind: "oxford", score: undefined, max: 48, missing: ["Question 7"] }, undefined)).toEqual([
      "Score: Incomplete",
      "Not answered: Question 7",
    ]);
  });
});

describe("licenceLine: the licence note, with its warning", () => {
  it("names the holder and the date; a past one is expired, but the instrument still works", () => {
    expect(licenceLine({ holder: "Trust A NHS", until: "2027-03-31", expired: false }, (d) => `[${d}]`)).toEqual({ text: "Trust A NHS, until [2027-03-31]", expired: false });
    expect(licenceLine({ holder: "Trust A NHS", until: "2020-01-01", expired: true }, (d) => d)).toEqual({ text: "Trust A NHS, until 2020-01-01 (expired)", expired: true });
  });
  it("either part may be missing; none is 'No licence noted'", () => {
    expect(licenceLine({ holder: "Trust A", until: "", expired: false }, (d) => d).text).toBe("Trust A");
    expect(licenceLine({ holder: "", until: "2027-03-31", expired: false }, (d) => d).text).toBe("Until 2027-03-31");
    expect(licenceLine(null, (d) => d)).toEqual({ text: "No licence noted", expired: false });
  });
});
