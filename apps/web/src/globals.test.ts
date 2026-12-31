// Every colour we write words in by hand must meet WCAG 2.2 AA (S67, NFR-11: 4.5:1 for normal
// text). Mantine's own colours go through theme.ts's ink table, which the journeys' axe check
// holds; globals.css is written by hand, and axe cannot see most of it: SurveyJS draws a
// pseudo-element behind these boxes, so axe reports "background could not be determined" and the
// node comes back incomplete, not failed (S67 test report 1, F2). This test is what holds them.
import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { DEFAULT_THEME } from "@mantine/core";
import { cssVariablesResolver, theme } from "./theme";

// The stylesheet itself, read from disk: Vitest stubs every CSS import, ?raw included, so this is
// the only way to read what the app loads. The file is type-checked with tsconfig.node.json
// (Node's types), because the browser's own code may not have them (apps/web/AGENTS.md).
const css = readFileSync(new URL("./globals.css", import.meta.url), "utf8");

/** Mantine's own palette, with ours over it, and the variables theme.ts overrides. */
const palette = { ...DEFAULT_THEME.colors, ...theme.colors };
const overrides = cssVariablesResolver(DEFAULT_THEME).light as Record<string, string>;

/** `var(--mantine-color-orange-0)` → `#fff4e6`, following one variable to the next. */
function hexOf(value: string): string {
  const v = value.trim();
  if (v.startsWith("#")) return v;
  const name = v.match(/^var\((--[a-z0-9-]+)\)$/)?.[1];
  if (!name) throw new Error(`not a colour this test can read: ${value}`);
  if (overrides[name]) return hexOf(overrides[name]);
  if (name === "--mantine-color-white") return "#ffffff";
  if (name === "--mantine-color-body") return "#ffffff"; // the light scheme's page
  const shade = name.match(/^--mantine-color-([a-z]+)-(\d)$/);
  if (shade && palette[shade[1]]) return palette[shade[1]]![Number(shade[2])]!;
  throw new Error(`no value for ${name}`);
}

function luminance(hex: string): number {
  const c = [1, 3, 5]
    .map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
    .map((v) => (v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4));
  return 0.2126 * c[0]! + 0.7152 * c[1]! + 0.0722 * c[2]!;
}

function contrast(a: string, b: string): number {
  const [light, dark] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (light! + 0.05) / (dark! + 0.05);
}

/**
 * Where a rule's words sit when its own block names no background: the page itself, unless the box
 * is drawn inside another of ours.
 */
const behind: Record<string, string> = {
  ".sj-summary-empty": "var(--mantine-color-yellow-0)", // inside .sj-summary
  ".sj-profile-note": "var(--mantine-color-gray-1)", // inside .sj-profile
};

/** Every rule in globals.css that writes words in a colour of its own. */
function colouredRules() {
  const rules: { selector: string; color: string; background: string }[] = [];
  for (const [, selector, body] of css.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
    const color = body!.match(/(?:^|[;\s])color:\s*([^;]+);/)?.[1];
    if (!color || !color.includes("var(--mantine-color-")) continue;
    const own = body!.match(/(?:^|[;\s])background(?:-color)?:\s*([^;!]+)/)?.[1];
    const key = selector!.trim().split(",")[0]!.trim();
    rules.push({ selector: key, color, background: own ?? behind[key] ?? "var(--mantine-color-white)" });
  }
  return rules;
}

describe("globals.css: the colours we write words in", () => {
  it("has rules to check", () => {
    expect(colouredRules().length).toBeGreaterThan(5);
  });

  // A renamed class would quietly be checked against the page's white instead of the box it sits in.
  it.each(Object.keys(behind))("still has %s, the rule its background is written down for", (selector) => {
    expect(css).toContain(selector);
  });

  it.each(colouredRules())("$selector reads at AA on its own background", ({ color, background }) => {
    expect(contrast(hexOf(color), hexOf(background))).toBeGreaterThanOrEqual(4.5);
  });
});

describe("theme.ts: a form's error words", () => {
  // The words under a wrong field, 12 px on white. Mantine's own red 6 is 3.28:1 (S74).
  it("read at AA on white", () => {
    expect(contrast(hexOf("var(--mantine-color-error)"), "#ffffff")).toBeGreaterThanOrEqual(4.5);
  });
});
