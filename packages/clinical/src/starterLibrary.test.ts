// The platform's starter library as the seed has it (S62): what its answers mean. A patient with a
// past difficult intubation and an anaphylaxis to penicillin was auto-triaged as Low risk, and
// neither reached the POA Summary, because no library question had a disclosure.
import { describe, expect, it } from "vitest";
import defaults from "../../../apps/api/internal/asarules/defaults.json";
import library from "../../../apps/api/cmd/seed/library.json";
import type { ChapterJson } from "./doc";
import { validateOutput } from "./outputs";
import { poaSummary } from "./poa";
import { answersBySet, hqRuleResult, type RuleSet } from "./rules";
import type { ClinicalOutput } from "./types";
import { unweighedWarnings } from "./warnings";

const content = { pages: [{ name: "p", title: "Health", elements: library.questions.map((q) => q.element) }] } as unknown as ChapterJson;
const sets = [{ id: "s", name: "Health", content, audience: "patient" }];
const rules = defaults as unknown as RuleSet;
const patient = { name: "Pat", age: 40, sex: "female" };
const fit = {
  smoker: "never", alcohol_units: 4, snoring: "no", ponv_history: "no", anaesthetic_problems: "no", family_anaesthetic_problems: "no",
  height: 170, weight: 70, pregnant: "no",
};
const triaged = (answers: object) => hqRuleResult(sets, rules, { ...fit, ...answers }, patient).fired.some((f) => f.actions.some((a) => a.kind === "autoTriage"));

describe("the starter library's disclosures", () => {
  it("still auto-triages a fit patient, and one whose answers the anaesthetist needn't see first", () => {
    expect(triaged({})).toBe(true);
    expect(triaged({ smoker: "current" })).toBe(true); // ASA II
    expect(triaged({ smoker: "ex", snoring: "yes", ponv_history: "yes" })).toBe(true);
  });

  it.each([
    ["a problem with an anaesthetic", { anaesthetic_problems: "yes", anaesthetic_problems_details: "Difficult intubation" }],
    ["a family problem with one", { family_anaesthetic_problems: "yes", family_anaesthetic_problems_details: "Mum: malignant hyperthermia" }],
    ["an allergy", { allergies: [{ allergies_what: "Penicillin", allergies_reaction: "Face swelled" }] }],
    ["regular medicines", { regular_medicines: [{ regular_medicines_name: "Warfarin" }] }],
    ["a possible pregnancy", { pregnant: "not_sure" }],
  ])("never auto-triages %s", (_name, answers) => {
    expect(triaged(answers)).toBe(false);
  });

  it("puts them on the POA Summary in words", () => {
    const answers = answersBySet(sets, {
      ...fit, anaesthetic_problems: "yes", anaesthetic_problems_details: "Difficult intubation",
      allergies: [{ allergies_what: "Penicillin", allergies_reaction: "Face swelled" }, { allergies_what: "Latex" }],
      regular_medicines: [{ regular_medicines_name: "Ramipril", regular_medicines_dose: "10 mg", regular_medicines_how_often: "Daily" }],
    });
    const notes = poaSummary(sets, answers, "clinician", patient)[0].pages[0].blocks.flatMap((b) => b.notes.map((n) => n.text));
    expect(notes).toEqual([
      "Alcohol: 4 units a week", "Previous problem with an anaesthetic", "Anaesthetic problem: Difficult intubation",
      "Allergies: Penicillin (Face swelled); Latex", "Regular medicines: Ramipril (10 mg, Daily)",
    ]);
  });

  it("leaves nothing for Publish to warn about, and every disclosure is one the editor would save", () => {
    expect(unweighedWarnings(sets.map((s) => ({ name: s.name, doc: s.content, audience: s.audience })), rules)).toEqual([]);
    const all: ClinicalOutput[] = [];
    JSON.stringify(content, (k, v) => { if (k === "clinicalOutputs") all.push(...v); return v; });
    expect(all.length).toBeGreaterThan(10);
    expect(all.flatMap(validateOutput)).toEqual([]);
  });
});
