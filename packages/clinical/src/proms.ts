// The PROMs library (plan C9, session S56; PRM-07): licensed instruments with locked wording and
// scoring, each with its owner, licence and source. A patient fills one in before their operation
// (the baseline, S57) and again after it (S58); the change between them is the outcome (S59).
//
// Go holds each one's SurveyJS JSON and the list (apps/api/internal/proms/<id>.json and list.json),
// written from here by `npm run proms -w packages/clinical`; proms.test.ts fails if they differ.
// Go never scores them: the browser does (promsResult), as for every other score (the key rule).
//
// The answers' values are strings, as everywhere in an HQ: EQ-5D-5L's levels "1"–"5", the Oxford
// scores' options "4" (best) to "0", each option carrying its points as `score` (OPT-03).
// The keys (eq5d_mobility…, ohs_1…, oks_1…) must never change: a baseline is pre-filled by key
// (S57), and a follow-up is compared with the baseline by key (S59).
import { Model } from "survey-core";
import type { ChapterJson, ChoiceJson, ElementJson } from "./doc";
import { withoutSurveyHtml } from "./information";

export type PromsInstrument = {
  id: string;
  name: string;
  /**
   * What a patient is told it is (S67, Rahul 29 Dec): "EQ-5D-5L" means nothing to them. Staff keep
   * the official `name` everywhere — the episode, the documents, the report and its CSV. The
   * instrument's own wording isn't touched, so neither licence's "don't change the questionnaire"
   * is in play (build notes).
   */
  patientName: string;
  /** The trust or hospital opt-in that lets a hospital use it (PRM-08), a setting's key in Go. */
  optIn: string;
  /** Who owns it. */
  owner: string;
  /** The licence its use needs. Every one is a go-live item (pending.md). */
  licence: string;
  /** Which published version, and where it comes from. */
  source: string;
};

export const PROMS: PromsInstrument[] = [
  {
    id: "eq5d5l",
    name: "EQ-5D-5L",
    patientName: "Your health today",
    optIn: "instrument.eq5d5l",
    owner: "EuroQol Research Foundation",
    licence: "© EuroQol Research Foundation. EQ-5D™ is a trade mark of the EuroQol Research Foundation. Free for non-commercial users after registration; commercial use needs a paid licence from EuroQol, which also supplies the digital version's wording.",
    source: "EQ-5D-5L, UK (English) v1.3, the paper self-complete version (EuroQol). The index uses the value set the deployment names (country config).",
  },
  {
    id: "oxfordhip",
    name: "Oxford Hip Score",
    patientName: "Your hip",
    optIn: "instrument.oxfordHip",
    owner: "Oxford University Innovation",
    licence: "© Oxford University Innovation Limited. Free for publicly funded healthcare (such as NHS trusts); commercial use needs a licence from Oxford University Innovation.",
    source: "Oxford Hip Score: Dawson J et al. J Bone Joint Surg Br 1996;78(2):185–90, scored 0–48 (each item 4 to 0) as in Murray DW et al. J Bone Joint Surg Br 2007;89(8):1010–4.",
  },
  {
    id: "oxfordknee",
    name: "Oxford Knee Score",
    patientName: "Your knee",
    optIn: "instrument.oxfordKnee",
    owner: "Oxford University Innovation",
    licence: "© Oxford University Innovation Limited. Free for publicly funded healthcare (such as NHS trusts); commercial use needs a licence from Oxford University Innovation.",
    source: "Oxford Knee Score: Dawson J et al. J Bone Joint Surg Br 1998;80(1):63–9, scored 0–48 (each item 4 to 0) as in Murray DW et al. J Bone Joint Surg Br 2007;89(8):1010–4.",
  },
];

// ---------------------------------------------------------------- EQ-5D-5L

/** A value set: one decrement per dimension and level (level 1 is 0); the index is 1 minus their sum. */
export type ValueSet = {
  name: string;
  source: string;
  /** By dimension, in EQ-5D's order (mobility, self-care, usual activities, pain, anxiety): levels 1–5. */
  decrements: [number, number, number, number, number][];
};

/**
 * The EQ-5D-5L value sets Preopsis knows, by the id a deployment names in its config
 * (EQ5D5L_VALUE_SET, A-20). A country with none shows the profile and the scale without an index.
 */
export const EQ5D5L_VALUE_SETS: Record<string, ValueSet> = {
  // NICE's preferred approach for adults since 27 Aug 2026 (interim methods statement, PMG51).
  // The paper's Table 4 (a random effects Tobit model with no constant), the same as EuroQol's
  // published scoring syntax UK-5L-Rowen-TTO-2026; both checked 28 Nov 2026.
  "uk-5l-2026": {
    name: "UK EQ-5D-5L value set (2026)",
    source: "Rowen D, Mukuria C, Bray N, et al. A United Kingdom Value Set for the EQ-5D-5L. Value Health 2026;29(5):858–69 (open access), Table 4.",
    decrements: [
      [0, 0.032, 0.058, 0.179, 0.279],
      [0, 0.038, 0.06, 0.162, 0.206],
      [0, 0.049, 0.086, 0.184, 0.212],
      [0, 0.056, 0.066, 0.371, 0.479],
      [0, 0.041, 0.126, 0.313, 0.391],
    ],
  },
};

const EQ5D_DIMENSIONS: [key: string, heading: string, statements: string[]][] = [
  ["eq5d_mobility", "MOBILITY", [
    "I have no problems in walking about",
    "I have slight problems in walking about",
    "I have moderate problems in walking about",
    "I have severe problems in walking about",
    "I am unable to walk about",
  ]],
  ["eq5d_selfcare", "SELF-CARE", [
    "I have no problems washing or dressing myself",
    "I have slight problems washing or dressing myself",
    "I have moderate problems washing or dressing myself",
    "I have severe problems washing or dressing myself",
    "I am unable to wash or dress myself",
  ]],
  ["eq5d_activities", "USUAL ACTIVITIES (e.g. work, study, housework, family or leisure activities)", [
    "I have no problems doing my usual activities",
    "I have slight problems doing my usual activities",
    "I have moderate problems doing my usual activities",
    "I have severe problems doing my usual activities",
    "I am unable to do my usual activities",
  ]],
  ["eq5d_pain", "PAIN / DISCOMFORT", [
    "I have no pain or discomfort",
    "I have slight pain or discomfort",
    "I have moderate pain or discomfort",
    "I have severe pain or discomfort",
    "I have extreme pain or discomfort",
  ]],
  ["eq5d_anxiety", "ANXIETY / DEPRESSION", [
    "I am not anxious or depressed",
    "I am slightly anxious or depressed",
    "I am moderately anxious or depressed",
    "I am severely anxious or depressed",
    "I am extremely anxious or depressed",
  ]],
];
const EQ5D_VAS = "eq5d_vas";
const VAS_TITLE = "Your health today";

function eq5dElements(): ElementJson[] {
  return [
    { type: "html", name: "eq5d_intro", markdown: "Under each heading, please choose the ONE answer that best describes your health TODAY." },
    ...EQ5D_DIMENSIONS.map(([name, title, statements]): ElementJson => ({
      type: "radiogroup", name, title, isRequired: true,
      choices: statements.map((text, i) => ({ value: String(i + 1), text })),
    })),
    {
      type: "text", name: EQ5D_VAS, title: VAS_TITLE, inputType: "number", min: 0, max: 100, isRequired: true,
      // A whole number (S56 test report 1, F-2): 72.5 says so rather than silently not counting.
      validators: [{ type: "regex", regex: "^[0-9]+$", text: "Please write a whole number from 0 to 100." }],
      // The paper version's instructions, with "mark an X on the line" left out for a screen; the
      // licensed digital version's own wording replaces it at go-live (pending.md).
      description:
        "We would like to know how good or bad your health is TODAY. This scale is numbered from 0 to 100. " +
        "100 means the best health you can imagine. 0 means the worst health you can imagine. " +
        "Please write the number, from 0 to 100, that shows how your health is TODAY.",
    },
  ];
}

// ---------------------------------------------------------------- The Oxford scores

const PAIN = ["None", "Very mild", "Mild", "Moderate", "Severe"];
const TROUBLE = ["No trouble at all", "Very little trouble", "Moderate trouble", "Extreme difficulty", "Impossible to do"];
const EASE = ["Yes, Easily", "With little difficulty", "With moderate difficulty", "With extreme difficulty", "No, Impossible"];
/** How long before the pain is severe: the last option is worded differently on the two forms. */
const walk = (last: string) => ["No pain/More than 30 minutes", "16 to 30 minutes", "5 to 15 minutes", "Around the house only", last];
const PAINFUL = ["Not at all painful", "Slightly painful", "Moderately painful", "Very painful", "Unbearable"];
const OFTEN = ["Rarely/never", "Sometimes, or just at first", "Often, not just at first", "Most of the time", "All of the time"];
const DAYS = ["No days", "Only 1 or 2 days", "Some days", "Most days", "Every day"];
const INTERFERE = ["Not at all", "A little bit", "Moderately", "Greatly", "Totally"];
const NIGHTS = ["No nights", "Only 1 or 2 nights", "Some nights", "Most nights", "Every night"];

// The Oxford scores' wording is as printed on the NHS forms (©Department of Public Health,
// University of Oxford; an NHS trust's published copy, checked word for word 28 Nov 2026). The two
// forms differ in small ways on purpose ("whichever you tend to use" / "would tend to use", "pain
// severe on walking" / "when walking", "had" / "have"): keep each as printed.

/** The Oxford Hip Score's twelve questions, in the published order. */
const OHS_ITEMS: [title: string, options: string[]][] = [
  ["How would you describe the pain you usually had from your hip?", PAIN],
  ["Have you had any trouble with washing and drying yourself (all over) because of your hip?", TROUBLE],
  ["Have you had any trouble getting in and out of a car or using public transport because of your hip? (whichever you tend to use)", TROUBLE],
  ["Have you been able to put on a pair of socks, stockings or tights?", EASE],
  ["Could you do the household shopping on your own?", EASE],
  ["For how long have you been able to walk before pain from your hip becomes severe? (with or without a stick)", walk("Not at all - pain severe on walking")],
  ["Have you been able to climb a flight of stairs?", EASE],
  ["After a meal (sat at a table), how painful has it been for you to stand up from a chair because of your hip?", PAINFUL],
  ["Have you been limping when walking, because of your hip?", OFTEN],
  ["Have you had any sudden, severe pain - 'shooting', 'stabbing' or 'spasms' - from the affected hip?", DAYS],
  ["How much has pain from your hip interfered with your usual work (including housework)?", INTERFERE],
  ["Have you been troubled by pain from your hip in bed at night?", NIGHTS],
];

/** The Oxford Knee Score's twelve questions, in the published order. */
const OKS_ITEMS: [title: string, options: string[]][] = [
  ["How would you describe the pain you usually have from your knee?", PAIN],
  ["Have you had any trouble with washing and drying yourself (all over) because of your knee?", TROUBLE],
  ["Have you had any trouble getting in and out of a car or using public transport because of your knee? (whichever you would tend to use)", TROUBLE],
  ["For how long have you been able to walk before pain from your knee becomes severe? (with or without a stick)", walk("Not at all - pain severe when walking")],
  ["After a meal (sat at a table), how painful has it been for you to stand up from a chair because of your knee?", PAINFUL],
  ["Have you been limping when walking, because of your knee?", OFTEN],
  ["Could you kneel down and get up again afterwards?", EASE],
  ["Have you been troubled by pain from your knee in bed at night?", NIGHTS],
  ["How much has pain from your knee interfered with your usual work (including housework)?", INTERFERE],
  ["Have you felt that your knee might suddenly 'give way' or let you down?", OFTEN],
  ["Could you do the household shopping on your own?", EASE],
  ["Could you walk down one flight of stairs?", EASE],
];

const OXFORD: Record<string, { prefix: string; joint: string; items: [string, string[]][] }> = {
  oxfordhip: { prefix: "ohs", joint: "hip", items: OHS_ITEMS },
  oxfordknee: { prefix: "oks", joint: "knee", items: OKS_ITEMS },
};

/** An option's points: the first (best) 4, down to the last 0. */
const oxfordChoices = (options: string[]): ChoiceJson[] =>
  options.map((text, i) => ({ value: String(4 - i), text, score: 4 - i }));

function oxfordElements(id: string): ElementJson[] {
  const { prefix, joint, items } = OXFORD[id];
  return [
    { type: "html", name: `${prefix}_intro`, markdown: `**Problems with your ${joint}.** During the past 4 weeks… Please choose one answer for every question.` },
    ...items.map(([title, options], i): ElementJson => ({
      type: "radiogroup", name: `${prefix}_${i + 1}`, title, isRequired: true, choices: oxfordChoices(options),
    })),
  ];
}

// ---------------------------------------------------------------- Content and results

/** An instrument's locked SurveyJS JSON (one page, for the patient), or undefined for one Preopsis hasn't. */
export function promsContent(id: string): ChapterJson | undefined {
  const p = PROMS.find((x) => x.id === id);
  if (!p) return undefined;
  const elements = id === "eq5d5l" ? eq5dElements() : oxfordElements(id);
  return { pages: [{ name: `p_${id}`, title: p.name, elements }] };
}

export type PromsAnswers = Record<string, unknown>;

/**
 * An instrument's result. Nothing missing is ever guessed: a missing answer leaves the number it
 * feeds undefined (Incomplete) and is named in `missing`.
 * - EQ-5D-5L: the profile (five digits, e.g. "21345"), its index with the value set given (none
 *   without one, or with a profile missing a digit), and the visual scale (0–100), which stands alone.
 * - The Oxford scores: 0–48, with every item answered. The owner's guidance drops a score with more
 *   than two items missing; what it says for one or two is in the user manual, which S56 couldn't
 *   read, so any item missing is Incomplete for now (the brief's fallback; pending.md).
 */
export type PromsResult =
  | { kind: "eq5d5l"; profile: string | undefined; index: number | undefined; vas: number | undefined; missing?: string[] }
  | { kind: "oxford"; score: number | undefined; max: 48; missing?: string[] };

const LEVELS = ["1", "2", "3", "4", "5"];

export function promsResult(id: string, answers: PromsAnswers, valueSet = ""): PromsResult | undefined {
  if (id === "eq5d5l") {
    const missing: string[] = [];
    const levels = EQ5D_DIMENSIONS.map(([key, heading]) => {
      const v = answers[key];
      if (typeof v === "string" && LEVELS.includes(v)) return Number(v);
      missing.push(heading);
      return 0;
    });
    const profile = missing.length === 0 ? levels.join("") : undefined;
    const set = EQ5D5L_VALUE_SETS[valueSet];
    const index = profile && set ? round3(1 - levels.reduce((sum, level, d) => sum + set.decrements[d][level - 1], 0)) : undefined;
    const raw = answers[EQ5D_VAS];
    const n = typeof raw === "number" ? raw : typeof raw === "string" && raw.trim() !== "" ? Number(raw) : NaN;
    const vas = Number.isInteger(n) && n >= 0 && n <= 100 ? n : undefined;
    if (vas === undefined) missing.push(VAS_TITLE);
    return { kind: "eq5d5l", profile, index, vas, ...(missing.length ? { missing } : {}) };
  }
  const ox = OXFORD[id];
  if (!ox) return undefined;
  const missing: string[] = [];
  let score = 0;
  ox.items.forEach((_, i) => {
    const v = answers[`${ox.prefix}_${i + 1}`];
    if (typeof v === "string" && ["0", "1", "2", "3", "4"].includes(v)) score += Number(v);
    else missing.push(`Question ${i + 1}`);
  });
  return missing.length ? { kind: "oxford", score: undefined, max: 48, missing } : { kind: "oxford", score, max: 48 };
}

/** Rounded to 3 decimal places, as the value set's weights are (no floating-point tail: 0.12, not 0.12000000000000011). */
const round3 = (n: number) => Math.round(n * 1000) / 1000;

/**
 * An instrument as a SurveyJS survey that reports its answers as typed (S56 test report 1, F-2).
 * SurveyJS refuses a number outside a box's limits and keeps the old value, so its data would show a
 * number the box no longer holds; here `onAnswers` gets the value as typed (which promsResult then
 * doesn't count), and each box says what's wrong as soon as it's left, not only on Complete. The S56
 * preview uses it; the patient's form (S57) should too.
 */
export function promsSurvey(content: ChapterJson, onAnswers: (answers: PromsAnswers) => void): { model: Model } {
  const model = new Model(withoutSurveyHtml(content));
  model.checkErrorsMode = "onValueChanged";
  let typed: PromsAnswers = {};
  const report = () => onAnswers({ ...model.data, ...typed });
  model.onValidateQuestion.add((_, o) => {
    if (o.value === undefined || o.value === null || o.value === "") delete typed[o.name];
    else typed = { ...typed, [o.name]: o.value };
  });
  model.onValueChanged.add((_, o) => {
    if (o.value === undefined || o.value === null || o.value === "") delete typed[o.name];
    else typed = { ...typed, [o.name]: o.value };
    report();
  });
  // A refused number fires no value change: report after its check instead.
  model.onValidatedErrorsOnCurrentPage.add(report);
  model.getAllQuestions().forEach((q) => q.registerFunctionOnPropertyValueChanged("errors", report, "promsSurvey"));
  return { model };
}

/**
 * The instrument's content for the patient's form (S57), whose number boxes keep what was typed:
 * each box's min and max become a check (a numeric validator) instead of SurveyJS's refusal. The
 * patient's form saves the model's answers as they're typed, and SurveyJS refuses a number outside
 * the limits and keeps the last one it took, so "150" typed key by key was stored as 15, with the
 * section complete (found by hand in S57). Now 150 is stored as 150, the box says what's wrong,
 * the section isn't complete, and promsResult doesn't count it. Returns a copy; Go's content is
 * unchanged.
 */
export function withTypedNumbers(content: ChapterJson): ChapterJson {
  const copy = JSON.parse(JSON.stringify(content)) as ChapterJson;
  for (const page of copy.pages ?? []) {
    for (const el of (page.elements ?? []) as (ElementJson & { min?: number; max?: number; validators?: unknown[] })[]) {
      if (el.type !== "text" || el.inputType !== "number" || (el.min === undefined && el.max === undefined)) continue;
      const { min, max } = el;
      delete el.min;
      delete el.max;
      const text = min !== undefined && max !== undefined ? `Please write a number from ${min} to ${max}.`
        : min !== undefined ? `Please write a number of at least ${min}.` : `Please write a number of at most ${max}.`;
      el.validators = [...(el.validators ?? []), { type: "numeric", minValue: min, maxValue: max, text }];
    }
  }
  return copy;
}
