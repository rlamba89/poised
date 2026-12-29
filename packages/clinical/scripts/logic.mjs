// Writes the clinical logic number for Go (apps/api/internal/logic/logic.json) from
// src/logicVersion.ts (S66), so Go stamps a published version with the same number the code that
// works the results out believes in. logicVersion.test.ts fails until it's run after a change.
// Run: npm run logic -w packages/clinical
import { build } from "esbuild";
import { mkdirSync, writeFileSync } from "node:fs";

/** One source file, bundled and imported, so a TypeScript module can be read here. */
async function load(file) {
  const src = new URL(`../src/${file}`, import.meta.url).pathname;
  const out = await build({ entryPoints: [src], bundle: true, write: false, format: "esm", platform: "node", logLevel: "error" });
  return import(`data:text/javascript;base64,${Buffer.from(out.outputFiles[0].text).toString("base64")}`);
}

const mod = await load("logicVersion.ts");
const dir = new URL("../../../apps/api/internal/logic/", import.meta.url).pathname;
mkdirSync(dir, { recursive: true });
const name = `${dir}logic.json`;
writeFileSync(name, `${JSON.stringify({ current: mod.CURRENT_LOGIC, first: mod.FIRST_LOGIC }, null, 2)}\n`);
console.log(`wrote ${name}`);
