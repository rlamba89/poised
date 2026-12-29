// The release check's own rules (plan C10, session S66): what counts as a difference, and whether
// somebody has signed it off. Run by `make test` (node --test tools/logic-check).
import { strict as assert } from "node:assert";
import { describe, it } from "node:test";
import { caseKey, differences, freeKey, pathDifferences, readAccepted, report, splitAccepted, staleAccepted } from "./compare.mjs";

const key = (over = {}) => caseKey({ trust: "Trust A", questionnaire: "Full HQ", version: 3, status: "published", set: "Health", name: "Diabetic", ...over });

describe("caseKey: one stable name per test case", () => {
  it("names the trust, the HQ, its version and status, the Question Set and the case", () => {
    assert.equal(key(), "Trust A/Full HQ v3 (published)/Health/Diabetic");
  });
  it("names a shared fixture without a trust", () => {
    assert.equal(caseKey({ fixture: "evaluate" }), "fixture/evaluate");
    assert.equal(caseKey({ fixture: "proms", name: "eq5d5l" }), "fixture/proms/eq5d5l");
  });
});

describe("freeKey: no case is ever dropped because two share a name", () => {
  it("keeps the name when nothing has it", () => {
    assert.equal(freeKey(new Map(), key()), "Trust A/Full HQ v3 (published)/Health/Diabetic");
  });

  it("numbers the second case with the same name, rather than replacing the first", () => {
    const taken = new Map([[key(), ["Suggested ASA II"]]]);
    assert.equal(freeKey(taken, key()), "Trust A/Full HQ v3 (published)/Health/Diabetic #2");
  });

  it("goes on numbering while the name is taken", () => {
    const taken = new Map([[key(), 1], [`${key()} #2`, 2]]);
    assert.equal(freeKey(taken, key()), "Trust A/Full HQ v3 (published)/Health/Diabetic #3");
  });
});

describe("differences: what the two builds gave", () => {
  const before = new Map([["a", ["Suggested ASA II"]], ["b", ["Code SNOMED 1 x"]], ["c", { shown: ["s1"] }]]);

  it("finds none when every case gives the same", () => {
    assert.deepEqual(differences(before, new Map(before)), []);
  });

  it("names each case whose result changed, with both results", () => {
    const after = new Map([["a", ["Suggested ASA III"]], ["b", ["Code SNOMED 1 x"]], ["c", { shown: ["s1"] }]]);
    assert.deepEqual(differences(before, after), [{ key: "a", before: ["Suggested ASA II"], after: ["Suggested ASA III"] }]);
  });

  it("counts a case one build could not work out at all", () => {
    const after = new Map([["a", ["Suggested ASA II"]], ["b", { error: "boom" }], ["c", { shown: ["s1"] }]]);
    assert.deepEqual(differences(before, after), [{ key: "b", before: ["Code SNOMED 1 x"], after: { error: "boom" } }]);
  });

  it("counts a case only one build has: a question set or fixture that came or went", () => {
    const after = new Map([...before, ["d", ["new"]]]);
    after.delete("c");
    assert.deepEqual(differences(before, after), [
      { key: "c", before: { shown: ["s1"] }, after: undefined },
      { key: "d", before: undefined, after: ["new"] },
    ]);
  });
});

describe("readAccepted: the file that names the differences somebody has signed off", () => {
  const entry = {
    id: "asa-e-rule", what: "The emergency E now follows the grade", safety: false,
    why: "The ASA's own examples put the E after the grade, and nothing clinical changes with it.",
    acceptedBy: "Rahul Lamba", date: "2026-12-29", cases: ["Trust A/Full HQ v3 (published)/Health/Diabetic"],
  };

  it("reads a file with no entries", () => {
    assert.deepEqual(readAccepted({ accepted: [] }).accepted, []);
  });

  it("refuses an entry that doesn't say who accepted it and why", () => {
    for (const missing of ["id", "what", "why", "acceptedBy", "date", "cases"]) {
      const bad = { ...entry };
      delete bad[missing];
      assert.throws(() => readAccepted({ accepted: [bad] }), new RegExp(missing), `${missing} was allowed to be missing`);
    }
    assert.throws(() => readAccepted({ accepted: [{ ...entry, why: "too short" }] }), /why/);
    assert.throws(() => readAccepted({ accepted: [{ ...entry, date: "29 Dec 2026" }] }), /date/);
    assert.throws(() => readAccepted({ accepted: [{ ...entry, safety: "yes" }] }), /safety/);
    assert.throws(() => readAccepted({ accepted: [{ ...entry, cases: [] }] }), /cases/);
    assert.throws(() => readAccepted({}), /accepted/);
  });

  it("refuses two entries with the same id, so neither can hide behind the other", () => {
    assert.throws(() => readAccepted({ accepted: [entry, { ...entry, what: "something else" }] }), /asa-e-rule/);
  });

  it("keeps a safety change, which says so", () => {
    const safety = { ...entry, id: "unsafe-low-risk", safety: true };
    assert.equal(readAccepted({ accepted: [safety] }).accepted[0].safety, true);
  });
});

describe("splitAccepted: which differences nobody has signed off", () => {
  const accepted = readAccepted({
    accepted: [
      { id: "one", what: "w", why: "A long enough reason for the hazard log to quote.", acceptedBy: "Rahul Lamba",
        date: "2026-12-29", safety: false, cases: ["Trust A/Full HQ v3 (published)/Health/Diabetic"] },
      { id: "two", what: "w", why: "A long enough reason for the hazard log to quote.", acceptedBy: "Rahul Lamba",
        date: "2026-12-29", safety: true, cases: ["Trust B/Short HQ v1 (draft)/*"] },
    ],
  });

  it("matches a case by its whole name, and a whole HQ by a trailing star", () => {
    const diffs = [
      { key: "Trust A/Full HQ v3 (published)/Health/Diabetic" },
      { key: "Trust B/Short HQ v1 (draft)/About you/Smoker" },
      { key: "Trust C/Other HQ v1 (published)/About you/Smoker" },
    ];
    const { signed, unsigned } = splitAccepted(diffs, accepted);
    assert.deepEqual(signed.map((d) => d.key), [diffs[0].key, diffs[1].key]);
    assert.deepEqual(signed.map((d) => d.accepted.id), ["one", "two"]);
    assert.deepEqual(unsigned.map((d) => d.key), [diffs[2].key]);
  });

  it("signs nothing off when the file names nothing", () => {
    const { signed, unsigned } = splitAccepted([{ key: "a" }], readAccepted({ accepted: [] }));
    assert.deepEqual(signed, []);
    assert.equal(unsigned.length, 1);
  });
});

describe("pathDifferences: where inside a result the two builds differ", () => {
  it("names each field that changed, with both values", () => {
    assert.deepEqual(
      pathDifferences({ a: 1, b: { c: "x" } }, { a: 1, b: { c: "y" } }),
      ["b.c: \"x\" → \"y\""],
    );
  });

  it("says when a field came or went", () => {
    assert.deepEqual(pathDifferences({ a: 1 }, { a: 1, logic: 2 }), ["logic: (nothing) → 2"]);
    assert.deepEqual(pathDifferences({ a: 1, old: true }, { a: 1 }), ["old: true → (nothing)"]);
  });

  it("walks into lists by position", () => {
    assert.deepEqual(pathDifferences({ xs: [{ f: "amber" }] }, { xs: [{ f: "red" }] }), ['xs[0].f: "amber" → "red"']);
    assert.deepEqual(pathDifferences([1, 2], [1, 2, 3]), ["[2]: (nothing) → 3"]);
  });

  it("stops after a few, so one reshaped result can't fill the screen", () => {
    const before = Object.fromEntries(Array.from({ length: 30 }, (_, i) => [`k${i}`, i]));
    const after = Object.fromEntries(Array.from({ length: 30 }, (_, i) => [`k${i}`, i + 1]));
    const found = pathDifferences(before, after);
    assert.equal(found.length, 13);
    assert.match(found.at(-1), /18 more/); // 30 fields differ, 12 are printed
  });
});

describe("staleAccepted: entries that no longer match anything", () => {
  const accepted = readAccepted({
    accepted: [
      { id: "one", what: "w", why: "A long enough reason for the hazard log to quote.", acceptedBy: "Rahul Lamba",
        date: "2026-12-29", safety: false, cases: ["a"] },
      { id: "two", what: "w", why: "A long enough reason for the hazard log to quote.", acceptedBy: "Rahul Lamba",
        date: "2026-12-29", safety: false, cases: ["b"] },
    ],
  });

  it("names the entries no difference matched, so they are deleted once their release is out", () => {
    assert.deepEqual(staleAccepted([{ key: "a" }], accepted).map((e) => e.id), ["two"]);
    assert.deepEqual(staleAccepted([], accepted).map((e) => e.id), ["one", "two"]);
    assert.deepEqual(staleAccepted([{ key: "a" }, { key: "b" }], accepted), []);
  });

  it("names a case an entry covers that no longer differs, even when its other cases do", () => {
    const partly = readAccepted({
      accepted: [
        { id: "one", what: "w", why: "A long enough reason for the hazard log to quote.", acceptedBy: "Rahul Lamba",
          date: "2026-12-29", safety: false, cases: ["a", "gone"] },
      ],
    });
    assert.deepEqual(staleAccepted([{ key: "a" }], partly), [{ id: "one", cases: ["gone"], whole: false }]);
    assert.deepEqual(staleAccepted([], partly), [{ id: "one", cases: ["a", "gone"], whole: true }]);
  });

  it("says so in the report, without failing", () => {
    const out = report([], accepted, { cases: 1, base: "x" });
    assert.match(out.text, /no longer/i);
    assert.match(out.text, /one: a/);
    assert.match(out.text, /two: b/);
    assert.equal(out.code, 0);
  });

  it("names a half-stale entry in the report too, beside the difference it does cover", () => {
    const partly = readAccepted({
      accepted: [
        { id: "one", what: "w", why: "A long enough reason for the hazard log to quote.", acceptedBy: "Rahul Lamba",
          date: "2026-12-29", safety: false, cases: ["a", "gone"] },
      ],
    });
    const out = report([{ key: "a", before: ["x"], after: ["y"] }], partly, { cases: 1, base: "x" });
    assert.match(out.text, /one: gone/);
    assert.equal(out.code, 0, "a stale case name stops nothing");
  });
});

describe("report: what it prints", () => {
  const accepted = readAccepted({
    accepted: [{ id: "one", what: "The Low risk rule no longer fires for a High STOP-Bang", safety: true,
      why: "Our own rule sent a patient with severe sleep apnoea straight to admission.",
      acceptedBy: "Rahul Lamba", date: "2026-12-29", cases: ["Trust A/Full HQ v3 (published)/Rules/High STOP-Bang"] }],
  });

  it("says there is nothing to report when nothing changed", () => {
    const out = report([], accepted, { cases: 42, base: "HEAD (abc1234)" });
    assert.match(out.text, /42/);
    assert.match(out.text, /No difference/);
    assert.equal(out.code, 0);
  });

  it("names the trust, the HQ, the case and both results, and that it was signed off", () => {
    const out = report(
      [{ key: "Trust A/Full HQ v3 (published)/Rules/High STOP-Bang", before: ["Auto-triage: Ready for admission"], after: [] }],
      accepted, { cases: 1, base: "HEAD (abc1234)" },
    );
    assert.match(out.text, /Trust A\/Full HQ v3 \(published\)\/Rules\/High STOP-Bang/);
    assert.match(out.text, /- Auto-triage: Ready for admission/);
    assert.match(out.text, /safety/i);
    assert.match(out.text, /Rahul Lamba/);
    assert.equal(out.code, 0, "a signed-off difference passes");
  });

  it("counts the cases in plain English", () => {
    const one = report([{ key: "a", before: ["x"], after: ["y"] }], accepted, { cases: 1, base: "x" });
    assert.match(one.text, /1 case gives a different result/);
    const two = report([{ key: "a", before: ["x"], after: ["y"] }, { key: "b", before: ["x"], after: ["y"] }], accepted, { cases: 2, base: "x" });
    assert.match(two.text, /2 cases give a different result/);
  });

  it("fails when a difference nobody signed off is found", () => {
    const out = report([{ key: "Trust Z/HQ v1 (published)/Set/Case", before: ["a"], after: ["b"] }], accepted, { cases: 1, base: "x" });
    assert.equal(out.code, 1);
    assert.match(out.text, /not signed off/i);
    assert.match(out.text, /\+ b/);
  });

  it("names the fields that changed when the result isn't a list of lines", () => {
    const out = report(
      [{ key: "fixture/evaluate", before: { suggestedAsa: { grade: "II" } }, after: { suggestedAsa: { grade: "III" } } }],
      accepted, { cases: 1, base: "x" },
    );
    assert.match(out.text, /suggestedAsa\.grade: "II" → "III"/);
  });
});
