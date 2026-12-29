// The release check's rules (plan C10, session S66; OPS-04, NFR-14): what counts as a difference
// between two builds of our clinical logic, and whether somebody has signed it off.
//
// Pure functions only — no files, no git, no database (logic-check.mjs does all that) — so
// `node --test tools/logic-check/*.test.mjs` can check them, and `make test` runs it.

/**
 * One stable name for a test case, so the accepted file can name it:
 *   Trust A/Full HQ v3 (published)/Health/Diabetic      an HQ's own test case
 *   fixture/evaluate, fixture/proms/eq5d5l              a shared fixture
 */
export function caseKey(c) {
  if (c.fixture) return c.name ? `fixture/${c.fixture}/${c.name}` : `fixture/${c.fixture}`;
  return `${c.trust}/${c.questionnaire} v${c.version} (${c.status})/${c.set}/${c.name}`;
}

/**
 * The key to record a case under, given the cases already recorded: the key itself, or `… #2`,
 * `… #3` while that name is taken. Nothing stops a trust holding two questionnaires with the same
 * name (there is no unique index on `questionnaires (org_id, name)`), and nothing stops two test
 * cases in one Question Set sharing a name either, so two different cases can want one key.
 * Recording the second under the first's key dropped it from the check without a word, and in a
 * release gate a silently skipped case is the one failure mode that matters (S66 verification 1,
 * finding 3). Both builds walk the same cases in the same order, so the same case is numbered the
 * same on each side and the two still line up.
 */
export function freeKey(taken, key) {
  if (!taken.has(key)) return key;
  for (let n = 2; ; n++) {
    const k = `${key} #${n}`;
    if (!taken.has(k)) return k;
  }
}

const same = (a, b) => JSON.stringify(a ?? null) === JSON.stringify(b ?? null);

/**
 * Every case whose result changed, in the order the cases were run: each with the key, what the
 * last release's build gave and what this one gives. A case only one build has (a fixture or a
 * Question Set that came or went) counts too, with `undefined` on the side that hasn't got it.
 */
export function differences(before, after) {
  const out = [];
  for (const [key, was] of before) {
    const now = after.get(key);
    if (!after.has(key) || !same(was, now)) out.push({ key, before: was, after: after.has(key) ? now : undefined });
  }
  for (const [key, now] of after) if (!before.has(key)) out.push({ key, before: undefined, after: now });
  return out;
}

const text = (v) => typeof v === "string" && v.trim() !== "";

/**
 * The accepted file (tools/logic-check/accepted.json), checked: every entry must say what changed,
 * who accepted it, when, why, whether it is a safety change, and which cases it covers. A
 * half-filled entry is refused rather than quietly silencing a difference.
 */
export function readAccepted(raw) {
  if (!raw || !Array.isArray(raw.accepted)) throw new Error("accepted.json needs an `accepted` list (it may be empty)");
  const seen = new Set();
  raw.accepted.forEach((e, i) => {
    const at = `accepted[${i}]${text(e?.id) ? ` (${e.id})` : ""}`;
    if (!e || typeof e !== "object") throw new Error(`${at}: each accepted difference must be an object`);
    if (!text(e.id)) throw new Error(`${at}: needs an id (the same one as in packages/clinical's LOGIC_CHANGES, where there is one)`);
    if (!text(e.what)) throw new Error(`${at}: needs "what": the change, in one line`);
    if (!text(e.why) || e.why.trim().length < 20) throw new Error(`${at}: needs a "why" of at least 20 characters: the release notes and the hazard log quote it`);
    if (!text(e.acceptedBy)) throw new Error(`${at}: needs "acceptedBy": who signed this off`);
    if (!/^\d{4}-\d{2}-\d{2}$/.test(e.date ?? "")) throw new Error(`${at}: needs a "date" as YYYY-MM-DD`);
    if (typeof e.safety !== "boolean") throw new Error(`${at}: needs "safety": true only when one of our own rules was unsafe`);
    if (!Array.isArray(e.cases) || e.cases.length === 0 || !e.cases.every(text)) {
      throw new Error(`${at}: needs "cases": the case names it covers (a trailing * covers a whole HQ)`);
    }
    // Two entries with the same id let the second one sit unread behind the first, which is the
    // opposite of a sign-off record (S66 test report 1, note 4).
    if (seen.has(e.id)) throw new Error(`${at}: the id ${e.id} is already used by an earlier entry; give each sign-off its own id`);
    seen.add(e.id);
  });
  return { accepted: raw.accepted };
}

const covers = (pattern, key) => (pattern.endsWith("*") ? key.startsWith(pattern.slice(0, -1)) : pattern === key);

/** The differences somebody has signed off (with the entry that does), and the ones nobody has. */
export function splitAccepted(diffs, accepted) {
  const signed = [];
  const unsigned = [];
  for (const d of diffs) {
    const entry = accepted.accepted.find((e) => e.cases.some((p) => covers(p, d.key)));
    if (entry) signed.push({ ...d, accepted: entry });
    else unsigned.push(d);
  }
  return { signed, unsigned };
}

/**
 * The case names in the accepted file that no difference matched, entry by entry (`whole` when none
 * of that entry's names matched). They stop nothing, but the report names them: a sign-off is
 * deleted once the release that needed it is out, so it can never quietly silence a later change to
 * the same case. A name is reported even when the entry's other names still match, or a stale one
 * could sit in the file for ever behind a live one (S66 test report 1, note 3).
 */
export function staleAccepted(diffs, accepted) {
  const out = [];
  for (const e of accepted.accepted) {
    const cases = e.cases.filter((p) => !diffs.some((d) => covers(p, d.key)));
    if (cases.length > 0) out.push({ id: e.id, cases, whole: cases.length === e.cases.length });
  }
  return out;
}

/** How many differing fields one case may print before the rest are counted. */
const MAX_PATHS = 12;

const isBranch = (v) => typeof v === "object" && v !== null;
const show = (v) => (v === undefined ? "(nothing)" : JSON.stringify(v));

/**
 * Where inside two results they differ, as `sets[0].outputs[1].flag: "amber" → "red"`, so a
 * reshaped result says what moved rather than printing two walls of JSON. Beyond MAX_PATHS the rest
 * are counted: a release that changes everything is one decision, not fifty.
 */
export function pathDifferences(before, after) {
  const out = [];
  const walk = (a, b, at) => {
    if (same(a, b)) return;
    if (isBranch(a) && isBranch(b) && Array.isArray(a) === Array.isArray(b)) {
      const keys = Array.isArray(a)
        ? Array.from({ length: Math.max(a.length, b.length) }, (_, i) => i)
        : [...new Set([...Object.keys(a), ...Object.keys(b)])];
      for (const k of keys) walk(a[k], b[k], Array.isArray(a) ? `${at}[${k}]` : at === "" ? `${k}` : `${at}.${k}`);
      return;
    }
    out.push(`${at === "" ? "the whole result" : at}: ${show(a)} → ${show(b)}`);
  };
  walk(before, after, "");
  if (out.length > MAX_PATHS) {
    const more = out.length - MAX_PATHS;
    out.length = MAX_PATHS;
    out.push(`…and ${more} more`);
  }
  return out;
}

/** One difference in words: the lines that went and came, or the fields that changed. */
function body(d) {
  const lines = [];
  if (Array.isArray(d.before) && Array.isArray(d.after) && [...d.before, ...d.after].every((l) => typeof l === "string")) {
    for (const l of d.before.filter((l) => !d.after.includes(l))) lines.push(`    - ${l}`);
    for (const l of d.after.filter((l) => !d.before.includes(l))) lines.push(`    + ${l}`);
    if (lines.length === 0) lines.push("    the same lines in another order");
    return lines;
  }
  for (const p of pathDifferences(d.before, d.after)) lines.push(`    ${p}`);
  return lines;
}

/**
 * What `make logic-check` prints, and what it exits with: 0 when nothing differs or every
 * difference is signed off, 1 when one isn't.
 */
export function report(diffs, accepted, about) {
  const { signed, unsigned } = splitAccepted(diffs, accepted);
  const stale = staleAccepted(diffs, accepted);
  const staleNames = stale.reduce((n, e) => n + e.cases.length, 0);
  const staleLines = stale.length === 0 ? [] : [
    "",
    `${staleNames} case name${staleNames === 1 ? "" : "s"} in the accepted file no longer matches a difference:`,
    ...stale.map((e) => `  ${e.id}: ${e.cases.join(", ")}${e.whole ? " (the whole sign-off)" : ""}`),
    "Delete each one from tools/logic-check/accepted.json once the release that needed it is out, so it",
    "can never quietly silence a later change to the same case.",
  ];
  const out = [`Clinical logic check (S66): this working tree against ${about.base}.`, `  ${about.cases} cases run on both builds.`];
  if (diffs.length === 0) {
    out.push("", "No difference: every HQ gives the same result as it did at the last release.", ...staleLines);
    return { text: out.join("\n"), code: 0 };
  }
  out.push("", `${diffs.length} case${diffs.length === 1 ? " gives" : "s give"} a different result: ${signed.length} signed off, ${unsigned.length} not.`);
  for (const d of [...unsigned, ...signed]) {
    out.push("", `  ${d.key}`);
    out.push(...body(d));
    if (d.accepted) {
      out.push(`    signed off by ${d.accepted.acceptedBy} on ${d.accepted.date} as “${d.accepted.id}”${d.accepted.safety ? ", a safety change" : ""}: ${d.accepted.what}`);
    } else {
      out.push("    NOT SIGNED OFF");
    }
  }
  if (unsigned.length > 0) {
    out.push(
      ...staleLines,
      "",
      `${unsigned.length} difference${unsigned.length === 1 ? " is" : "s are"} not signed off. Nothing is released until each one has been through the`,
      "hazard log and the clinical safety officer and is named in tools/logic-check/accepted.json",
      "(see tools/logic-check/README.md).",
    );
    return { text: out.join("\n"), code: 1 };
  }
  out.push("", "Every difference is signed off. Name each one in the release notes, and tell each trust it reaches.", ...staleLines);
  return { text: out.join("\n"), code: 0 };
}
