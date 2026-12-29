// What `make logic-check` says when it can't even start (plan C10, session S66). The rules
// themselves are compare.test.mjs's; this only checks that every refusal is a sentence naming
// what it was reading, with the `logic-check:` prefix, and exits 2 — S66 test report 1, note 5.
// Run by `make test` (node --test tools/logic-check). It needs no database: each case is refused
// before anything is read from one.
import { strict as assert } from "node:assert";
import { describe, it } from "node:test";
import { execFileSync, spawnSync } from "node:child_process";
import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const repo = join(here, "..", "..");

// The pipeline's checkout is a copy of the files with no .git, so there HEAD names nothing and every
// case below would stop at "there is no commit HEAD" (the push of 29 Dec). Each run is pointed at a
// small repository of the tests' own, with one empty commit.
const GIT_DIR = join(mkdtempSync(join(tmpdir(), "logic-check-git-")), ".git");
execFileSync("git", ["init", "-q", dirname(GIT_DIR)]);
execFileSync("git", ["-c", "user.name=test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false",
  "commit", "-q", "--allow-empty", "-m", "a release"], { cwd: dirname(GIT_DIR) });

const run = (...args) => runWith({}, ...args);

/** The same, with these changes to the environment (null removes a variable). */
const runWith = (changes, ...args) => {
  const env = { ...process.env, GIT_DIR, ...changes };
  for (const [k, v] of Object.entries(changes)) if (v === null) delete env[k];
  const r = spawnSync(process.execPath, [join(here, "logic-check.mjs"), ...args], { cwd: repo, encoding: "utf8", env });
  return { code: r.status, err: r.stderr.trim(), out: r.stdout };
};

describe("logic-check: a refusal is a sentence, not a JavaScript message", () => {
  it("names the accepted file it could not find", () => {
    const missing = join(tmpdir(), "logic-check-no-such-file.json");
    const r = run("--accepted", missing);
    assert.equal(r.code, 2);
    assert.match(r.err, /^logic-check: /);
    assert.match(r.err, new RegExp(missing.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")));
  });

  it("names the accepted file it could not read", () => {
    const dir = mkdtempSync(join(tmpdir(), "logic-check-"));
    const broken = join(dir, "accepted.json");
    writeFileSync(broken, "{ \"accepted\": [");
    const r = run("--accepted", broken);
    assert.equal(r.code, 2);
    assert.match(r.err, /^logic-check: /);
    assert.match(r.err, /accepted\.json/);
  });

  it("names the cases file it could not read", () => {
    const dir = mkdtempSync(join(tmpdir(), "logic-check-"));
    const broken = join(dir, "cases.json");
    writeFileSync(broken, "not json at all");
    const r = run("--cases", broken);
    assert.equal(r.code, 2);
    assert.match(r.err, /^logic-check: /);
    assert.match(r.err, /cases\.json/);
  });

  it("refuses an option it doesn't know", () => {
    const r = run("--wibble");
    assert.equal(r.code, 2);
    assert.match(r.err, /^logic-check: I don't know the option --wibble/);
  });

  it("refuses a baseline that isn't a commit", () => {
    const r = run("--against", "not-a-commit");
    assert.equal(r.code, 2);
    assert.match(r.err, /^logic-check: there is no commit not-a-commit/);
  });
});

// `make test` runs this file and needs no database: a CodeBuild checkout has no .env, so
// DATABASE_URL is unset there, and the pipeline runs `make lint test` before it starts Postgres
// (S66 verification 1, finding 1). Both cases below used to reach `go run ./cmd/logic-cases`.
describe("logic-check: no database, no .env", () => {
  it("says so when DATABASE_URL is not set, in one sentence", () => {
    const r = runWith({ DATABASE_URL: null });
    assert.equal(r.code, 2);
    assert.match(r.err, /^logic-check: DATABASE_URL is not set/);
  });

  it("says so when the database can't be reached, in one sentence", () => {
    const r = runWith({ DATABASE_URL: "postgres://sj:sj@127.0.0.1:5999/sj?sslmode=disable" });
    assert.equal(r.code, 2);
    assert.match(r.err, /^logic-check: the HQs can't be read/);
  });

  it("checks the baseline before it reads anything, database or not", () => {
    const r = runWith({ DATABASE_URL: null }, "--against", "not-a-commit");
    assert.equal(r.code, 2);
    assert.match(r.err, /^logic-check: there is no commit not-a-commit/);
  });
});
