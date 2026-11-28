// Writes each PROMs instrument's locked JSON for Go (apps/api/internal/proms/<id>.json) and the
// list of them (list.json) from src/proms.ts (S56), so both sides hold one definition.
// proms.test.ts fails until it's run after a change. Run: npm run proms -w packages/clinical
import { build } from "esbuild";
import { mkdirSync, writeFileSync } from "node:fs";

const src = new URL("../src/proms.ts", import.meta.url).pathname;
const out = await build({ entryPoints: [src], bundle: true, write: false, format: "esm", platform: "node", logLevel: "error" });
const mod = await import(`data:text/javascript;base64,${Buffer.from(out.outputFiles[0].text).toString("base64")}`);
const dir = new URL("../../../apps/api/internal/proms/", import.meta.url).pathname;
mkdirSync(dir, { recursive: true });
const write = (name, value) => {
  writeFileSync(dir + name, `${JSON.stringify(value, null, 2)}\n`);
  console.log(`wrote ${dir}${name}`);
};
write("list.json", mod.PROMS);
write("valuesets.json", Object.keys(mod.EQ5D5L_VALUE_SETS)); // the ids EQ5D5L_VALUE_SET may name (Go's config)
for (const { id } of mod.PROMS) write(`${id}.json`, mod.promsContent(id));
