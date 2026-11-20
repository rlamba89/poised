// Writes the document templates' block list for Go's shape check (apps/api/internal/document/list.json)
// and the platform's ready-made templates for Go's seed (defaults.json), from src/documents.ts (S54),
// so both sides hold one definition. documents.test.ts fails until it's run after a change.
// Run: npm run documents -w packages/clinical
import { build } from "esbuild";
import { writeFileSync } from "node:fs";

const src = new URL("../src/documents.ts", import.meta.url).pathname;
const out = await build({ entryPoints: [src], bundle: true, write: false, format: "esm", platform: "node", logLevel: "error" });
const mod = await import(`data:text/javascript;base64,${Buffer.from(out.outputFiles[0].text).toString("base64")}`);
const write = (name, value) => {
  const file = new URL(`../../../apps/api/internal/document/${name}`, import.meta.url).pathname;
  writeFileSync(file, `${JSON.stringify(value, null, 2)}\n`);
  console.log(`wrote ${file}`);
};
write("list.json", mod.goBlockList());
write("defaults.json", mod.PLATFORM_TEMPLATES);
