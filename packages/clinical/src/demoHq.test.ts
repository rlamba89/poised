// The seeded Demo pre-op HQ, worked out as the server does when the patient sends it: who goes
// straight to Ready for admission, and who waits for a clinician (30 Dec).
import { describe, expect, it } from "vitest";
import defaults from "../../../apps/api/internal/asarules/defaults.json";
import demo from "../../../apps/api/cmd/seed/demo-hq.json";
import type { ChapterJson } from "./doc";
import { evaluate, checkPublish, type EvaluateInput } from "./evaluate";

const sets = demo.chapters.map((c, i) => ({ id: `s${i}`, name: c.name, audience: c.audience, content: c.content as unknown as ChapterJson }));
const about = { smoker: "never", alcohol_units: 4, height: 170, weight: 70 };
const health = {
  q_diabetes: "o_no", snoring: "no", pregnant: "no", ponv_history: "no", anaesthetic_problems: "no", family_anaesthetic_problems: "no",
};
const sent = (answers: Record<string, unknown>) => {
  const own = (first: boolean) => Object.fromEntries(Object.entries(answers).filter(([k]) => k in about === first));
  const input = { sets, rules: defaults, answers: { s0: { ...about, ...own(true) }, s1: { ...health, ...own(false) } }, patient: { age: 40, sex: "female" } };
  return evaluate(input as EvaluateInput, "test");
};
const triaged = (answers: Record<string, unknown>) => sent(answers).rules.some((r) => !r.held && r.actions.some((a) => a.kind === "autoTriage"));

describe("the Demo pre-op HQ", () => {
  it("auto-triages a fit patient, and one whose answers give ASA II at most", () => {
    expect(triaged({})).toBe(true);
    expect(triaged({ smoker: "current", weight: 115 })).toBe(true); // BMI 39.8
  });

  it.each([
    ["diabetes", { q_diabetes: "o_yes" }],
    ["a problem with an anaesthetic", { anaesthetic_problems: "yes", anaesthetic_problems_details: "Difficult intubation" }],
    ["an allergy", { allergies: [{ allergies_what: "Penicillin" }] }],
    ["regular medicines", { regular_medicines: [{ regular_medicines_name: "Warfarin" }] }],
    ["a BMI of 40", { weight: 115.6 }],
  ])("holds a patient with %s for a clinician", (_name, answers) => {
    expect(triaged(answers)).toBe(false);
  });

  it("suggests ASA III for a BMI of 40 or more, with the reason, and never shows the patient the BMI", () => {
    const r = sent({ weight: 130 });
    expect(r.suggestedAsa?.grade).toBe("III");
    expect(JSON.stringify(r.suggestedAsa)).toContain("BMI 40 or more");
    expect(Object.keys(r.sent.s0).sort()).toEqual(["alcohol_units", "height", "smoker", "weight"]);
    expect(sent({}).suggestedAsa).toBeNull();
  });

  it("would pass Publish", () => {
    expect(checkPublish({ sets, rules: defaults }).problems).toEqual([]);
  });
});
