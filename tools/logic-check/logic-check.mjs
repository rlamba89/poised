// The release check (plan C10, session S66; OPS-04, NFR-14): before a release, run every published
// and draft HQ's saved test cases, and the shared evaluate fixtures, on the **last release's build**
// of packages/clinical and on **this one**, and list every HQ whose result differs.
//
//   make logic-check                     this working tree against the last commit
//   make logic-check AGAINST=<ref>       against the build that is live (a tag, a branch, a commit)
//   make logic-check ARGS=--json         the same, as JSON
//
// It exits non-zero on a difference nobody has signed off. accepted.json names the ones that have
// been through the hazard log and the clinical safety officer, by whom, why, and whether each is a
// **safety** change — our own rule found unsafe, which reaches every live HQ at once (Rahul,
// 29 Dec; every other change waits until the trust publishes again).
//
// Why it works this way: the HQs live in the database, and only JavaScript can run a SurveyJS test
// case (CLAUDE.md's key rule), so Go reads the rows (apps/api/cmd/logic-cases) and this script runs
// them. The two builds are bundled separately and loaded side by side, so each has its own copy of
// survey-core and its own property registry and they cannot affect each other. The **inputs** are
// always this working tree's (the stored HQs, the fixtures in apps/api/internal/evaluate/testdata):
// only the code differs, which is the whole point.
//
// Known limit: both builds are bundled against the **installed** node_modules, so a release that
// changes the survey-core version is not covered by this check. Say so in the release notes.
import { build } from "esbuild";
import { execFileSync } from "node:child_process";
import { existsSync, mkdirSync, readFileSync, rmSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { caseKey, differences, freeKey, readAccepted, report } from "./compare.mjs";

const here = dirname(fileURLToPath(import.meta.url));
const repo = join(here, "..", "..");
const work = join(repo, ".logic-check"); // gitignored: the extracted baseline trees and their bundles
const fixtures = join(repo, "apps", "api", "internal", "evaluate", "testdata");

/** The version string both builds are given, so a difference is never just the build's own name. */
const VERSION = "logic-check";

function options(argv) {
  const o = { against: process.env.AGAINST || process.env.LOGIC_BASE || "HEAD", json: false, list: false, cases: "", accepted: join(here, "accepted.json") };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--json") o.json = true;
    else if (a === "--list") o.list = true;
    else if (a === "--against") o.against = argv[++i];
    else if (a.startsWith("--against=")) o.against = a.slice("--against=".length);
    else if (a === "--cases") o.cases = argv[++i];
    else if (a.startsWith("--cases=")) o.cases = a.slice("--cases=".length);
    else if (a === "--accepted") o.accepted = argv[++i];
    else if (a.startsWith("--accepted=")) o.accepted = a.slice("--accepted=".length);
    else {
      throw new Error(`logic-check: I don't know the option ${a}`);
    }
  }
  return o;
}

const git = (...args) => execFileSync("git", args, { cwd: repo, encoding: "utf8", stdio: ["ignore", "pipe", "ignore"] }).trim();

/**
 * The commit `ref` names. It is checked before anything slow, and before anything outside git is
 * read, so a mistyped AGAINST is one sentence rather than a database error (S66 verification 1).
 */
function baselineSha(ref) {
  try {
    return git("rev-parse", "--verify", `${ref}^{commit}`);
  } catch {
    throw new Error(`logic-check: there is no commit ${ref} (AGAINST=<a tag, branch or commit>)`);
  }
}

/** packages/clinical as it was at `sha`, unpacked into its own folder, and the folder's path. */
function baselineTree(ref, sha) {
  const dir = join(work, sha);
  if (!existsSync(join(dir, "packages", "clinical", "src", "index.ts"))) {
    rmSync(dir, { recursive: true, force: true });
    mkdirSync(dir, { recursive: true });
    const tar = execFileSync("git", ["archive", sha, "packages/clinical"], { cwd: repo, maxBuffer: 256 << 20 });
    execFileSync("tar", ["-x", "-C", dir], { input: tar, maxBuffer: 256 << 20 });
  }
  if (!existsSync(join(dir, "packages", "clinical", "src", "index.ts"))) {
    throw new Error(`logic-check: ${ref} has no packages/clinical to compare with`);
  }
  return { sha, dir: join(dir, "packages", "clinical") };
}

/**
 * One build of packages/clinical, bundled and loaded. The bundle is written inside the repo so
 * `survey-core` resolves from the installed node_modules, and loaded from a file (not a data: URL)
 * so a stack trace names something a person can open.
 */
async function load(clinicalDir, name) {
  mkdirSync(work, { recursive: true });
  const out = join(work, `${name}.mjs`);
  await build({
    entryPoints: [join(clinicalDir, "src", "index.ts")],
    bundle: true, format: "esm", platform: "node", outfile: out, logLevel: "error", legalComments: "none",
  });
  const mod = await import(`${out}?t=${Date.now()}`);
  mod.registerClinicalProperties(); // test cases need the clinical properties and question types
  return mod;
}

const read = (name) => JSON.parse(readFileSync(join(fixtures, name), "utf8"));

/**
 * A JSON file this run was given, read as a sentence rather than a bare JavaScript message: a
 * missing or half-written accepted file used to print `ENOENT …` or `Unexpected end of JSON input`
 * with nothing to say what it had been reading (S66 test report 1, note 5).
 */
function readJson(file, what) {
  let raw;
  try {
    raw = readFileSync(file, "utf8");
  } catch (e) {
    throw new Error(`logic-check: ${what} ${file} can't be read: ${e instanceof Error ? e.message : String(e)}`);
  }
  try {
    return JSON.parse(raw);
  } catch (e) {
    throw new Error(`logic-check: ${what} ${file} isn't JSON: ${e instanceof Error ? e.message : String(e)}`);
  }
}

/**
 * Every case this build gives an answer for, by key: an HQ's own test cases (each Question Set's,
 * then the version's rules'), then the shared fixtures. A case the build throws on is recorded as
 * its error, so a release that breaks one is a difference like any other.
 */
function results(mod, dump) {
  const out = new Map();
  const repeated = new Set();
  const run = (key, f) => {
    // Two cases may want one key (two questionnaires named the same, two cases named the same): the
    // second is numbered rather than replacing the first, which would drop it from the check
    // without a word (compare.mjs's freeKey; S66 verification 1, finding 3).
    const k = freeKey(out, key);
    if (k !== key) repeated.add(key);
    try {
      out.set(k, f());
    } catch (e) {
      out.set(k, { error: e instanceof Error ? `${e.name}: ${e.message}` : String(e) });
    }
  };
  for (const v of dump.versions) {
    const where = { trust: v.trust, questionnaire: v.questionnaire, version: v.version, status: v.status };
    v.sets.forEach((s, i) => {
      // The same inputs the editor and Publish give a case: the Question Sets before this one, for a
      // score that uses their answers (S38).
      const earlier = v.sets.slice(0, i).map((e) => ({ name: e.name, doc: e.content }));
      for (const tc of mod.testCasesOf(s.content)) {
        run(caseKey({ ...where, set: s.name, name: tc.name }), () => mod.runTestCase(s.content, tc, earlier).actual);
      }
    });
    const rules = mod.ruleSetOf(v.rules);
    if (rules) {
      // As publish.ts builds them: every set, in order, with its audience.
      const sets = v.sets.map((s, i) => ({ id: String(i), name: s.name, content: s.content, audience: s.audience }));
      for (const tc of rules.testCases ?? []) {
        run(caseKey({ ...where, set: "Rules", name: tc.name }), () => mod.runHqTestCase(sets, rules, tc).actual);
      }
    }
  }
  // The shared fixtures: the same inputs Go's client and the TypeScript tests use.
  const sent = read("evaluate.json");
  run(caseKey({ fixture: "evaluate" }), () => mod.evaluate(sent.input, VERSION));
  const reviewing = read("shown.json");
  run(caseKey({ fixture: "shown" }), () => mod.shownSetsFor(reviewing.input));
  for (const c of read("publish_problems.json").cases) {
    run(caseKey({ fixture: "publish-problems", name: c.name }), () => mod.checkPublish(c.input));
  }
  for (const c of read("proms.json").cases) {
    run(caseKey({ fixture: "proms", name: c.input.instrument }), () => mod.evaluateProms(c.input, VERSION).result);
  }
  return { cases: out, repeated };
}

/** Every published and draft HQ that holds a test case, from the database (apps/api/cmd/logic-cases). */
function loadCases(file) {
  if (file) return readJson(file, "the cases file");
  if (!process.env.DATABASE_URL) {
    throw new Error("logic-check: DATABASE_URL is not set, so the HQs can't be read (copy .env.example to .env)");
  }
  let raw;
  try {
    raw = execFileSync("go", ["run", "./cmd/logic-cases"], {
      cwd: join(repo, "apps", "api"), encoding: "utf8", maxBuffer: 512 << 20,
      // Go's own stderr is captured, not inherited, so a failure is only our one sentence.
      stdio: ["ignore", "pipe", "pipe"],
      env: { ...process.env, DATABASE_URL: process.env.DATABASE_URL },
    });
  } catch (e) {
    // A database that is down is one sentence beginning `logic-check:`, like every other refusal,
    // rather than a bare `Command failed: go run …` (S66 test report 1 note 5, verification 1).
    const why = String((e && e.stderr) || (e instanceof Error ? e.message : e) || "").trim().split("\n")[0];
    throw new Error(`logic-check: the HQs can't be read: ${why} (is the database up? docker compose up -d db)`);
  }
  try {
    return JSON.parse(raw);
  } catch (e) {
    throw new Error(`logic-check: the HQs can't be read: cmd/logic-cases didn't print JSON: ${e instanceof Error ? e.message : String(e)}`);
  }
}

async function main() {
  const o = options(process.argv.slice(2));
  const accepted = readAccepted(readJson(o.accepted, "the accepted file"));
  // The baseline is checked first: everything below it reads the database or unpacks a tree.
  const sha = baselineSha(o.against);
  const dump = loadCases(o.cases);
  const base = baselineTree(o.against, sha);
  const [then, now] = [await load(base.dir, `base-${base.sha.slice(0, 12)}`), await load(join(repo, "packages", "clinical"), "working-tree")];
  const before = results(then, dump);
  const after = results(now, dump);
  const diffs = differences(before.cases, after.cases);
  const repeated = [...after.repeated];
  const about = {
    base: `${o.against} (${base.sha.slice(0, 12)})`,
    cases: Math.max(before.cases.size, after.cases.size),
    hqs: dump.versions.length,
    withoutCases: dump.versionsWithoutCases ?? 0,
    logic: dump.logic,
    repeated,
  };
  // A name two cases share is said out loud: each later one is run and compared under `… #2`, so
  // none is dropped, but the names in a report (and in accepted.json) then need reading with care.
  const repeatedLine = repeated.length === 0 ? "" :
    `\n${repeated.length} case name${repeated.length === 1 ? " is" : "s are"} used by more than one case ` +
    `(each later one is listed as “… #2”): ${repeated.join("; ")}`;
  if (o.list) {
    for (const key of after.cases.keys()) console.log(key);
    console.log(`\n${after.cases.size} cases, from ${about.hqs} published or draft versions; ${about.withoutCases} versions hold no test case at all.${repeatedLine}`);
    return;
  }
  const out = report(diffs, accepted, about);
  if (o.json) {
    console.log(JSON.stringify({ about, differences: diffs, code: out.code }, null, 2));
  } else {
    console.log(out.text);
    console.log(
      `\n${about.hqs} published or draft version${about.hqs === 1 ? "" : "s"} hold a test case; ` +
        `${about.withoutCases} hold none. This build's clinical logic number is ${about.logic}.${repeatedLine}`,
    );
  }
  process.exitCode = out.code;
}

try {
  await main();
} catch (e) {
  console.error(e instanceof Error ? e.message : String(e));
  process.exitCode = 2;
}
