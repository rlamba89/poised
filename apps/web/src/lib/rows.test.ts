import { describe, expect, it } from "vitest";
import { rowOpens } from "./rows";

/** The element clicked, with the tags above it, as the browser's `closest` reads them. */
const clicked = (...ancestors: string[]) => ({
  closest: (selector: string) =>
    ancestors.some((tag) => selector.split(",").map((s) => s.trim()).includes(tag)) ? {} : null,
});

describe("rowOpens: a click on a row that is its own link", () => {
  it("opens the row when the click is on the row itself", () => {
    expect(rowOpens(clicked("td", "tr", "table"))).toBe(true);
  });

  it("leaves a click on the row's own link to the link, so Back takes one press", () => {
    expect(rowOpens(clicked("a", "td", "tr", "table"))).toBe(false);
  });

  it("leaves a click on a button in the row to the button", () => {
    expect(rowOpens(clicked("button", "td", "tr", "table"))).toBe(false);
  });

  it("opens the row when the browser tells us nothing", () => {
    expect(rowOpens(null)).toBe(true);
  });
});
