// The evaluate service's operations (plan C6, sessions S41 and S44; D-1). Go never evaluates SurveyJS
// (CLAUDE.md's key rule); this is the one agreed exception: when an HQ is sent, Go sends the
// published version, the patient's answers and the patient context here, and stores what comes back.
// When a version is published, Go asks here for the browser's publish checks, so the API alone can't
// publish a version whose test cases fail. On Complete review (S44), Go asks which sets are shown for
// the answers that count now, so it can refuse while one isn't validated.
//
// All are pure functions of their input: no database, no state, nothing logged. apps/evaluate
// serves them over HTTP (npm run evaluate); S45 runs the same functions in a Lambda. The shared
// fixtures in apps/api/internal/evaluate/testdata keep this file and Go's client in step.
import type { SuggestedAsa } from "./asa";
import type { ChapterJson } from "./doc";
import type { ProducedOutput, ScoreResult } from "./outputs";
import { promsResult, type PromsAnswers, type PromsResult } from "./proms";
import { publishProblems, type PublishProblem } from "./publish";
import { logicOf } from "./logicVersion";
import { hqResult, hqSets, isSetComplete, shownAnswers, shownSets, type Answers } from "./respondent";
import { firedLine, firedRules, isPatientSet, ruleSetOf, type HeldReason, type RuleAction } from "./rules";
import type { SamplePatient } from "./testcases";
import type { ReviewFlag } from "./types";

/** A Question Set of the published version, as stored (Go sends it whole, clinician-only parts too). */
export type EvaluateSet = { id: string; name: string; audience: string; content: ChapterJson };

/** What Go sends when an HQ is sent. */
export type EvaluateInput = {
  /** The episode form's id: the only thing an error log may name. */
  formId?: string;
  /**
   * The clinical logic number the version was published with (S66,
   * questionnaire_versions.logic; FIRST_LOGIC when it isn't sent). Nothing is forked today, so
   * nothing here reads it apart from the answer: the next result-changing rule of ours will,
   * through logicApplies (logicVersion.ts).
   */
  logic?: number;
  /** Every Question Set of the published version, in order. */
  sets: EvaluateSet[];
  /** The version's ASA rules as stored (S40); null for a version published before rules existed. */
  rules: unknown;
  /** The patient's answers, by set id. Only the patient's sets count. */
  answers: Record<string, Answers>;
  /** The patient's age on the day they sent their answers, and sex. No name or other details. */
  patient: { age?: number; sex?: string };
  /** The episode's procedure (a trust procedure id), if it has one. */
  procedureId?: string | null;
};

/** A disclosure with a review flag, in words ("Do you get chest pain?: Yes"). */
export type EvaluateFlag = { level: ReviewFlag; setId: string; questionId: string; text: string };

/** A rule that fires: its actions (auto-triage taken out when `held`, and why: S42), and the line test cases write. */
export type EvaluateRule = { id: string; name: string; actions: RuleAction[]; held: boolean; heldReason?: HeldReason; line: string };

/** What comes back: the same result the clinician's view shows for the patient's answers, before any validation. */
export type EvaluateResult = {
  /** Which code worked it out (apps/evaluate's build). */
  evaluator: string;
  /** The clinical logic number it was worked out with (S66): what Go stores beside the build. */
  logic: number;
  /** The Question Sets shown (the clinician's view), in order. */
  shown: string[];
  /** Each shown set's disclosures, and its scores with their bands. */
  sets: { id: string; outputs: ProducedOutput[]; scores: ScoreResult[] }[];
  /** The suggested ASA with its reasons (S39), or null for none. */
  suggestedAsa: SuggestedAsa | null;
  /** Every red and amber flag, in order. */
  flags: EvaluateFlag[];
  /** The rules that fire, in order (S40). */
  rules: EvaluateRule[];
  /** The sets the patient's own form shows, and whether each is complete (S44 refuses an incomplete send). */
  patientSets: { id: string; complete: boolean }[];
  /**
   * The patient's answers as their form showed them (S44a): every patient set, without the answers
   * to questions a condition hid, and {} for a set its condition hid. Go stores these as what was sent.
   */
  sent: Record<string, Answers>;
};

/** An input that isn't what Go sends: the service answers 400. Its message never holds an answer. */
export class EvaluateInputError extends Error {}

const isObject = (v: unknown): v is Record<string, unknown> => typeof v === "object" && v !== null && !Array.isArray(v);

function checkSets(sets: unknown, needId: boolean): void {
  if (!Array.isArray(sets)) throw new EvaluateInputError("sets must be a list");
  for (const s of sets) {
    if (!isObject(s) || (needId && typeof s.id !== "string") || typeof s.name !== "string" || typeof s.audience !== "string" || !isObject(s.content)) {
      throw new EvaluateInputError("each set needs its id, name, audience and content");
    }
  }
}

/** The sets, the answers by set and the patient: what both /evaluate and /shown are sent. */
function checkAnswered(input: { sets: unknown; answers: unknown; patient: unknown }): void {
  if (!isObject(input)) throw new EvaluateInputError("the input must be an object");
  checkSets(input.sets, true);
  if (!isObject(input.answers) || !Object.values(input.answers).every(isObject)) throw new EvaluateInputError("answers must be an object of objects, by set id");
  const p = input.patient;
  if (!isObject(p) || (p.age !== undefined && typeof p.age !== "number") || (p.sex !== undefined && typeof p.sex !== "string")) {
    throw new EvaluateInputError("patient must give a number age and a text sex");
  }
}

function checkInput(input: EvaluateInput): void {
  checkAnswered(input);
  if (input.procedureId != null && typeof input.procedureId !== "string") throw new EvaluateInputError("procedureId must be text");
  if (input.logic !== undefined && typeof input.logic !== "number") throw new EvaluateInputError("logic must be a number");
}

/**
 * What a sent HQ's answers give, worked out as the clinician's view does before any validation
 * (rules.ts hqRuleResult, S40): every set, with answers only in the patient's sets, so a clinician
 * score worked out from them (STOP-Bang) counts and a clinician set's own questions never do. Then,
 * in the patient's own view, which of their sets are shown and complete. Only the answers the
 * patient's form showed count (S44a: `sent`, which Go stores as the frozen answers).
 */
export function evaluate(input: EvaluateInput, version: string): EvaluateResult {
  checkInput(input);
  const patient: SamplePatient = { name: "", age: input.patient.age, sex: input.patient.sex };
  const given: Record<string, Answers> = {};
  for (const s of input.sets) if (isPatientSet(s)) given[s.id] = input.answers[s.id] ?? {};
  // What the patient's form showed is what was sent (S44a), and what the result is worked out from.
  const own = input.sets.filter(isPatientSet);
  const answers = shownAnswers(own, given, "patient", patient);

  const r = hqResult(input.sets, answers, "clinician", patient);
  const rules = ruleSetOf(input.rules);
  const fired = rules
    ? firedRules(rules, { suggestedAsa: r.suggestedAsa, outputs: r.outputs, scores: r.scores, procedureId: input.procedureId ?? undefined })
    : [];
  const flags: EvaluateFlag[] = r.outputs
    .filter((o) => o.output.flag)
    .map((o) => ({ level: o.output.flag!, setId: o.setId, questionId: o.questionId, text: `${o.questionTitle}: ${o.answerLabel}` }));

  const view = hqSets(own, answers, "patient", patient);
  const patientSets = view.shown.map((s) => ({ id: s.id, complete: isSetComplete(s.content, answers[s.id], "patient", patient, view.earlier.get(s.id)) }));

  return {
    evaluator: version,
    logic: logicOf(input.logic),
    shown: r.shown.map((s) => s.id),
    sets: r.sets,
    suggestedAsa: r.suggestedAsa ?? null,
    flags,
    rules: fired.map((f) => ({
      id: f.rule.id, name: f.rule.name, actions: f.actions, held: f.held, ...(f.heldReason ? { heldReason: f.heldReason } : {}), line: firedLine(f),
    })),
    patientSets,
    sent: answers,
  };
}

/** What Go sends on Complete review (S44): the version's sets, the answers that count now, and the patient. */
export type ShownInput = {
  /** The episode form's id: the only thing an error log may name. */
  formId?: string;
  /** Every Question Set of the published version, in order. */
  sets: EvaluateSet[];
  /** The answers that count now, by set id: the clinician's copy where there is one, else the patient's. */
  answers: Record<string, Answers>;
  /** The patient's age on the day they sent their answers, and sex. */
  patient: { age?: number; sex?: string };
};

/**
 * The Question Sets shown, in order, for the answers that count now, as the episode page works them
 * out before it enables Complete HQ review (EpisodePage's shownSets over allCurrentAnswers, in the
 * clinician's view): every set's answers count, a clinician set's too. Go refuses Complete review
 * while one of these has no validated copy (S44).
 */
export function shownSetsFor(input: ShownInput): { shown: string[] } {
  checkAnswered(input);
  const patient: SamplePatient = { name: "", age: input.patient.age, sex: input.patient.sex };
  return { shown: shownSets(input.sets, input.answers, "clinician", patient).map((s) => s.id) };
}

/** What Go sends when a version is published: its Question Sets in order (with their audience) and its rules. */
export type PublishInput = { sets: Omit<EvaluateSet, "id">[]; rules: unknown };

/** The browser's publish checks (publish.ts), run on the server: each set's audience counts (S39). */
export function checkPublish(input: PublishInput): { problems: PublishProblem[] } {
  if (!isObject(input)) throw new EvaluateInputError("the input must be an object");
  checkSets(input.sets, false);
  const sets = input.sets.map((s) => ({ name: s.name, doc: s.content, audience: s.audience }));
  return { problems: publishProblems(sets, ruleSetOf(input.rules)) };
}

/**
 * What Go sends when a PROMs form is sent (S57): the instrument, the patient's answers and the
 * deployment's EQ-5D-5L value set, with the clinical logic number the form's version was published
 * with (S66), as /evaluate takes.
 */
export type PromsInput = { formId?: string; instrument: string; answers: PromsAnswers; valueSet: string; logic?: number };

/** A sent PROMs form's result (proms.ts's promsResult), as the episode's PROMs panel shows it. */
export function evaluateProms(input: PromsInput, version: string): { evaluator: string; logic: number; result: PromsResult } {
  if (!isObject(input) || !isObject(input.answers) || typeof input.valueSet !== "string" || typeof input.instrument !== "string") {
    throw new EvaluateInputError("the input must be an instrument, its answers and a value set");
  }
  if (input.logic !== undefined && typeof input.logic !== "number") throw new EvaluateInputError("logic must be a number");
  const result = promsResult(input.instrument, input.answers, input.valueSet);
  if (!result) throw new EvaluateInputError("there's no such instrument");
  return { evaluator: version, logic: logicOf(input.logic), result };
}
