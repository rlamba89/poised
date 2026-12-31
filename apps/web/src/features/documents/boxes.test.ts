import { describe, expect, it } from "vitest";
import { boxChoicesFor, type RecordBoxChoice } from "./boxes";

const boxes: RecordBoxChoice[] = [
  { value: "b1", label: "MRSA screening", hospitalId: null },
  { value: "b2", label: "A1 echo", hospitalId: "h1" },
  { value: "b3", label: "A2 echo", hospitalId: "h2" },
];

describe("boxChoicesFor (S74)", () => {
  it("offers a template for every hospital only the trust's trust-wide boxes", () => {
    expect(boxChoicesFor(boxes, null).map((b) => b.value)).toEqual(["b1"]);
  });
  it("offers a template for one hospital those and its own", () => {
    expect(boxChoicesFor(boxes, "h1").map((b) => b.value)).toEqual(["b1", "b2"]);
    expect(boxChoicesFor(boxes, "h2").map((b) => b.value)).toEqual(["b1", "b3"]);
  });
  it("offers a Preopsis template none of a trust's", () => {
    expect(boxChoicesFor(boxes, null, true)).toEqual([]);
  });
});
