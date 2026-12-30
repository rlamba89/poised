// The PROMs library (S56, PRM-07): EQ-5D-5L and the Oxford Hip and Knee Scores, locked, each with
// its owner, licence and source; scored against published examples.
import { Model } from "survey-core";
import { describe, expect, it } from "vitest";
import goList from "../../../apps/api/internal/proms/list.json";
import goEq5d from "../../../apps/api/internal/proms/eq5d5l.json";
import goHip from "../../../apps/api/internal/proms/oxfordhip.json";
import goKnee from "../../../apps/api/internal/proms/oxfordknee.json";
import goValueSets from "../../../apps/api/internal/proms/valuesets.json";
import { allElements, type ChoiceJson } from "./doc";
import { EQ5D5L_VALUE_SETS, PROMS, promsContent, promsResult, promsSurvey, withTypedNumbers, type PromsAnswers } from "./proms";

const questions = (id: string) => allElements(promsContent(id)!).map(({ el }) => el).filter((el) => el.type !== "html");

describe("the library", () => {
  it("has the three instruments, each with its opt-in, owner, licence and source", () => {
    expect(PROMS.map((p) => [p.id, p.optIn])).toEqual([
      ["eq5d5l", "instrument.eq5d5l"],
      ["oxfordhip", "instrument.oxfordHip"],
      ["oxfordknee", "instrument.oxfordKnee"],
    ]);
    for (const p of PROMS) {
      expect(p.owner).not.toBe("");
      expect(p.licence).not.toBe("");
      expect(p.source).not.toBe("");
    }
    expect(promsContent("nope")).toBeUndefined();
  });
  it("gives each one a plain name for patients (S67): staff keep the official one", () => {
    expect(PROMS.map((p) => [p.name, p.patientName])).toEqual([
      ["EQ-5D-5L", "Your health today"],
      ["Oxford Hip Score", "Your hip"],
      ["Oxford Knee Score", "Your knee"],
    ]);
  });
  it("is what Go holds (apps/api/internal/proms): regenerate it with `npm run proms -w packages/clinical`", () => {
    expect(goList).toEqual(JSON.parse(JSON.stringify(PROMS)));
    expect(goEq5d).toEqual(JSON.parse(JSON.stringify(promsContent("eq5d5l"))));
    expect(goHip).toEqual(JSON.parse(JSON.stringify(promsContent("oxfordhip"))));
    expect(goKnee).toEqual(JSON.parse(JSON.stringify(promsContent("oxfordknee"))));
    expect(goValueSets).toEqual(Object.keys(EQ5D5L_VALUE_SETS)); // what Go's config accepts for EQ5D5L_VALUE_SET
  });
  it("asks every question of the patient: nothing clinician-only, every question required", () => {
    for (const p of PROMS) {
      for (const q of questions(p.id)) {
        expect(q.clinicianOnly).toBeUndefined();
        expect(q.isRequired).toBe(true);
      }
    }
  });
  it("keys stay stable: they're how a baseline is pre-filled and a follow-up compared (S57–S59)", () => {
    expect(questions("eq5d5l").map((q) => q.name)).toEqual([
      "eq5d_mobility", "eq5d_selfcare", "eq5d_activities", "eq5d_pain", "eq5d_anxiety", "eq5d_vas",
    ]);
    expect(questions("oxfordhip").map((q) => q.name)).toEqual(Array.from({ length: 12 }, (_, i) => `ohs_${i + 1}`));
    expect(questions("oxfordknee").map((q) => q.name)).toEqual(Array.from({ length: 12 }, (_, i) => `oks_${i + 1}`));
  });
});

describe("EQ-5D-5L", () => {
  const all = (profile: string, vas?: number): PromsAnswers => {
    const keys = ["eq5d_mobility", "eq5d_selfcare", "eq5d_activities", "eq5d_pain", "eq5d_anxiety"];
    const out: PromsAnswers = Object.fromEntries(keys.map((k, i) => [k, profile[i]]));
    if (vas !== undefined) out.eq5d_vas = vas;
    return out;
  };
  it("has the published UK English wording: five dimensions of five levels, and the visual scale 0–100", () => {
    const qs = questions("eq5d5l");
    expect(qs[0]).toMatchObject({ type: "radiogroup", title: "MOBILITY" });
    expect(qs[0].choices).toEqual([
      { value: "1", text: "I have no problems in walking about" },
      { value: "2", text: "I have slight problems in walking about" },
      { value: "3", text: "I have moderate problems in walking about" },
      { value: "4", text: "I have severe problems in walking about" },
      { value: "5", text: "I am unable to walk about" },
    ]);
    expect(qs[4].choices![4]).toEqual({ value: "5", text: "I am extremely anxious or depressed" });
    expect(qs[5]).toMatchObject({ type: "text", inputType: "number", min: 0, max: 100 });
  });

  // The UK EQ-5D-5L value set (Rowen et al. 2026): the paper's own worked examples (Table 4's notes)
  // first, then sums of its decrements.
  it.each([
    ["21111", 0.968],
    ["32432", 0.613],
    ["11111", 1],
    ["55555", -0.567],
    ["21345", 0.12],
    ["12121", 0.906], // 1 − (0.038 + 0.056)
    ["33333", 0.604], // 1 − (0.058 + 0.060 + 0.086 + 0.066 + 0.126)
  ])("the index of %s is %s with the UK value set", (profile, index) => {
    expect(promsResult("eq5d5l", all(profile, 70), "uk-5l-2026")).toEqual({ kind: "eq5d5l", profile, index, vas: 70 });
  });
  it("names its value set and where it comes from", () => {
    expect(EQ5D5L_VALUE_SETS["uk-5l-2026"].name).toMatch(/UK/);
    expect(EQ5D5L_VALUE_SETS["uk-5l-2026"].source).toMatch(/Rowen/);
  });
  it("without a value set for the country: the profile and the scale, no index", () => {
    expect(promsResult("eq5d5l", all("21345", 70), "")).toEqual({ kind: "eq5d5l", profile: "21345", index: undefined, vas: 70 });
    expect(promsResult("eq5d5l", all("21345", 70), "made-up")).toEqual({ kind: "eq5d5l", profile: "21345", index: undefined, vas: 70 });
  });
  it("a dimension left out: no profile and no index, never a wrong number; the scale stands alone", () => {
    const a = all("21345", 55);
    delete a.eq5d_pain;
    expect(promsResult("eq5d5l", a, "uk-5l-2026")).toEqual({ kind: "eq5d5l", profile: undefined, index: undefined, vas: 55, missing: ["PAIN / DISCOMFORT"] });
  });
  it("the scale left out, or out of range: no scale; the profile and index stand", () => {
    expect(promsResult("eq5d5l", all("11111"), "uk-5l-2026")).toEqual({ kind: "eq5d5l", profile: "11111", index: 1, vas: undefined, missing: ["Your health today"] });
    expect(promsResult("eq5d5l", all("11111", 101), "uk-5l-2026")).toMatchObject({ vas: undefined, missing: ["Your health today"] });
    expect(promsResult("eq5d5l", { ...all("11111"), eq5d_vas: "70" }, "uk-5l-2026")).toMatchObject({ vas: 70 });
  });
  it("a level that isn't one of the five is missing", () => {
    expect(promsResult("eq5d5l", { ...all("11111", 50), eq5d_mobility: "6" }, "uk-5l-2026")).toMatchObject({ profile: undefined, missing: ["MOBILITY"] });
  });
});

describe.each([
  ["oxfordhip", "ohs", "hip", "How would you describe the pain you usually had from your hip?"],
  ["oxfordknee", "oks", "knee", "How would you describe the pain you usually have from your knee?"],
])("the Oxford score %s", (id, prefix, joint, first) => {
  const answers = (points: number[]): PromsAnswers => Object.fromEntries(points.map((p, i) => [`${prefix}_${i + 1}`, String(p)]));
  it(`has 12 questions about the ${joint}, each of five options from 4 (best) to 0`, () => {
    const qs = questions(id);
    expect(qs[0].title).toBe(first);
    expect(qs).toHaveLength(12);
    for (const q of qs) {
      expect(q.type).toBe("radiogroup");
      expect(q.choices!.map((c) => [(c as ChoiceJson).value, (c as ChoiceJson).score])).toEqual([["4", 4], ["3", 3], ["2", 2], ["1", 1], ["0", 0]]);
    }
  });
  it("scores 0–48: every best answer 48, every worst 0, the rest added up", () => {
    expect(promsResult(id, answers(Array(12).fill(4)))).toEqual({ kind: "oxford", score: 48, max: 48 });
    expect(promsResult(id, answers(Array(12).fill(0)))).toEqual({ kind: "oxford", score: 0, max: 48 });
    expect(promsResult(id, answers([4, 3, 2, 1, 0, 4, 3, 2, 1, 0, 4, 3]))).toEqual({ kind: "oxford", score: 27, max: 48 });
  });
  it("an item left out: Incomplete, naming it, never a number", () => {
    const a = answers(Array(12).fill(4));
    delete a[`${prefix}_7`];
    expect(promsResult(id, a)).toEqual({ kind: "oxford", score: undefined, max: 48, missing: ["Question 7"] });
  });
  it("an answer that isn't one of the options counts as missing", () => {
    expect(promsResult(id, { ...answers(Array(12).fill(4)), [`${prefix}_1`]: "5" })).toMatchObject({ score: undefined, missing: ["Question 1"] });
  });
});

it("an instrument Preopsis hasn't: no result", () => {
  expect(promsResult("nope", {})).toBeUndefined();
});

// S56 test report 1, F-2: a number out of range is refused by SurveyJS, which keeps the old value;
// the result must never show that old value, and the box must say why.
describe("promsSurvey: the instrument as a survey, reporting the answers as typed", () => {
  const typed = (m: ReturnType<typeof promsSurvey>["model"], name: string, v: unknown) => {
    (m.getQuestionByName(name) as unknown as { inputValue: unknown }).inputValue = v;
  };
  it("reports each answer, and a refused number as typed, so the result never shows the old one", () => {
    let latest: PromsAnswers = {};
    const { model } = promsSurvey(promsContent("eq5d5l")!, (a) => (latest = a));
    model.setValue("eq5d_mobility", "2");
    typed(model, "eq5d_vas", 50);
    expect(latest).toMatchObject({ eq5d_mobility: "2", eq5d_vas: 50 });
    typed(model, "eq5d_vas", 101);
    expect(latest.eq5d_vas).toBe(101);
    expect(promsResult("eq5d5l", latest, "uk-5l-2026")).toMatchObject({ vas: undefined, missing: expect.arrayContaining(["Your health today"]) });
    expect(model.getQuestionByName("eq5d_vas").errors.map((e) => e.text).join()).toMatch(/100/);
    typed(model, "eq5d_vas", 60);
    expect(latest.eq5d_vas).toBe(60);
    expect(model.getQuestionByName("eq5d_vas").errors).toHaveLength(0);
  });
  it("a number that isn't whole says so, and doesn't count", () => {
    let latest: PromsAnswers = {};
    const { model } = promsSurvey(promsContent("eq5d5l")!, (a) => (latest = a));
    typed(model, "eq5d_vas", 72.5);
    expect(promsResult("eq5d5l", latest, "uk-5l-2026")).toMatchObject({ vas: undefined });
    expect(model.getQuestionByName("eq5d_vas").errors.map((e) => e.text).join()).toMatch(/whole number/);
  });
  it("clearing a box clears the answer", () => {
    let latest: PromsAnswers = {};
    const { model } = promsSurvey(promsContent("eq5d5l")!, (a) => (latest = a));
    typed(model, "eq5d_vas", 40);
    typed(model, "eq5d_vas", undefined);
    expect(latest.eq5d_vas).toBeUndefined();
  });
});

describe("withTypedNumbers: the patient's form keeps a number as typed (S57)", () => {
  // The patient's form (PatientHQ) builds its own survey, saving the model's answers as they're
  // typed. SurveyJS refuses a number outside a box's min and max and keeps the last one it took, so
  // "150" typed key by key was saved as 15, and the section counted as complete (found by hand).
  const box = (m: Model) => m.getQuestionByName("eq5d_vas");
  const type = (m: Model, v: unknown) => ((box(m) as unknown as { inputValue: unknown }).inputValue = v);
  it("takes each number typed, the limits only a check, so nothing out of range is ever stored as something else", () => {
    const model = new Model(withTypedNumbers(promsContent("eq5d5l")!));
    model.checkErrorsMode = "onValueChanged";
    for (const v of [1, 15, 150]) type(model, v);
    expect(model.data.eq5d_vas).toBe(150);
    expect(box(model).errors.map((e) => e.text).join()).toBe("Please write a number from 0 to 100.");
    expect(box(model).hasErrors()).toBe(true);
    type(model, 70);
    expect(model.data.eq5d_vas).toBe(70);
    expect(box(model).hasErrors()).toBe(false);
    type(model, -1);
    expect(box(model).hasErrors()).toBe(true);
  });
  it("leaves the content as Go holds it", () => {
    const content = promsContent("eq5d5l")!;
    const before = JSON.stringify(content);
    withTypedNumbers(content);
    expect(JSON.stringify(content)).toBe(before);
    expect(JSON.stringify(withTypedNumbers(promsContent("oxfordhip")!))).toBe(JSON.stringify(promsContent("oxfordhip")));
  });
});
