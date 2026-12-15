// PROMs results (plan C9, session S59; PRM-05): what a patient's answers to an instrument come to
// at each time point, how far that is from their baseline, and when a clinician should look.
//
// The outcome of PROMs is the **change from baseline** (§11). Each instrument has one number worth
// comparing — EQ-5D-5L's index, an Oxford score out of 48 — and one direction that means "worse"
// (both of ours: a fall). A fall of a trust's threshold or more is "much worse than baseline", which
// adds a task for the hospital's review team (S59 answers 1 and 2).
//
// Go holds the same measures (apps/api/internal/proms/measures.json, written from here by
// `npm run proms -w packages/clinical`) and makes the task when a follow-up is sent, because a task
// must be written in the send's transaction. The shared cases testdata/results.json keep the two
// sides in step, as internal/document's cases.json does for the document blocks.
//
// A trust's own recovery check-in has no measure: it is only ever asked after discharge (S57), so
// there is never a baseline to compare it with. It is listed and counted, never compared.
import { ANCHORS, type Anchor } from "./pathway";
import { PROMS, type PromsResult } from "./proms";

/** Which way a change means the patient is worse. Both of today's instruments are "down". */
export type PromsDirection = "down" | "up";

/** The number compared across an instrument's time points, and what a threshold on it means. */
export type PromsMeasure = {
  /** The instrument's id, which is also the threshold setting's key. */
  instrument: string;
  name: string;
  /** The name the review task uses: "Oxford Hip Score", "EQ-5D-5L index". */
  taskName: string;
  /** The number's own name on the panel and in the report: "Score", "Index". */
  label: string;
  /** How many decimal places the number and its threshold are written to. */
  places: number;
  /** Which way is worse. */
  worse: PromsDirection;
  /** The platform's threshold: a change this far in the "worse" direction is much worse than baseline. */
  default: number;
  /** The smallest and largest threshold a trust may set. */
  min: number;
  max: number;
  /** Where the platform's figure comes from. Made up for testing until a clinician confirms it. */
  source: string;
};

/**
 * PRM-05's thresholds, one per instrument, with the platform's default figure (S59 answers 1: a
 * trust's admins may change it, within these limits).
 *
 * **Every default is made up for testing until a clinician confirms it** (a go-live item, as the ASA
 * guide and the ASA rules' defaults are): the published "smallest change that matters" figures are
 * quoted in several forms, by method, and a trust may take its own view.
 */
export const PROMS_MEASURES: PromsMeasure[] = [
  {
    instrument: "eq5d5l", name: "EQ-5D-5L", taskName: "EQ-5D-5L index", label: "Index", places: 3, worse: "down",
    default: 0.07, min: 0.01, max: 1,
    source: "The EQ-5D's minimally important difference is usually quoted at about 0.03 to 0.08 of the index; 0.07 is the figure most often used for the UK (Walters and Brazier, Qual Life Res 2005). Made up for testing until a clinician confirms it.",
  },
  {
    instrument: "oxfordhip", name: "Oxford Hip Score", taskName: "Oxford Hip Score", label: "Score", places: 0, worse: "down",
    default: 8, min: 1, max: 48,
    source: "The Oxford scores' published minimal important change is of this order (Beard et al., J Clin Epidemiol 2015, on meaningful change in the Oxford hip and knee scores). Made up for testing until a clinician confirms it.",
  },
  {
    instrument: "oxfordknee", name: "Oxford Knee Score", taskName: "Oxford Knee Score", label: "Score", places: 0, worse: "down",
    default: 7, min: 1, max: 48,
    source: "The same paper as the hip score's; the knee score's figure is usually quoted a little lower. Made up for testing until a clinician confirms it.",
  },
];

/** The measure for an instrument's id, or undefined (a trust's check-in, or an unknown id). */
export const promsMeasure = (instrument: string): PromsMeasure | undefined =>
  PROMS_MEASURES.find((m) => m.instrument === instrument);

/** The measures as Go holds them (internal/proms/measures.json). */
export const goPromsMeasures = () => PROMS_MEASURES;

/**
 * The number compared, read from a form's stored result: EQ-5D-5L's index (nothing without a value
 * set, or with a level missing), an Oxford score (nothing while an item is missing). Nothing for an
 * instrument with no measure.
 */
export function promsValue(instrument: string, result: PromsResult | null | undefined): number | undefined {
  const m = promsMeasure(instrument);
  if (!m || !result) return undefined;
  const value = result.kind === "eq5d5l" ? result.index : result.score;
  return typeof value === "number" && Number.isFinite(value) ? value : undefined;
}

/**
 * Every instrument's threshold: the platform's figure, with the trust's over it where it has set
 * one (the trust setting proms.thresholds). Anything that isn't a number for a known instrument is
 * ignored, so a stored value Go hasn't checked can never make a task fire on nonsense.
 */
export function promsThresholds(stored: Record<string, unknown> | null | undefined): Record<string, number> {
  const out: Record<string, number> = {};
  for (const m of PROMS_MEASURES) {
    const own = stored?.[m.instrument];
    out[m.instrument] = typeof own === "number" && Number.isFinite(own) ? own : m.default;
  }
  return out;
}

/** How far worse than baseline, in the instrument's own units; negative means better. */
function worseBy(m: PromsMeasure, baseline: number, value: number): number {
  return m.worse === "down" ? baseline - value : value - baseline;
}

/**
 * The review task a completed follow-up needs (PRM-05), in the words the task is written with, or
 * "" for none. threshold is the figure in force (promsThresholds). There is no task without both
 * numbers: question 3's "no baseline" shows the score and asks for nothing.
 */
export function promsReview(instrument: string, baseline: number | undefined, value: number | undefined, threshold: number): string {
  const m = promsMeasure(instrument);
  if (!m || baseline === undefined || value === undefined) return "";
  // Rounded as it's written before it's compared, so the decision matches the number staff read:
  // 0.57 − 0.5 is 0.06999999999999995 in binary, which would read "fell by 0.070" and make no task.
  const by = round(worseBy(m, baseline, value), m.places);
  if (!(by >= threshold)) return "";
  const word = m.worse === "down" ? "fell" : "rose";
  return `Review PROMs: ${m.taskName} ${word} by ${by.toFixed(m.places)} since baseline`;
}

/** One PROMs form, as the episode's PROMs panel and the document get it. */
export type PromsFormResult = {
  id: string;
  /** An instrument's id, or a trust's check-in as "checkin:<id>". */
  instrument: string;
  name: string;
  /** Its time point: the pathway step's anchor ("baseline" is asked with the HQ, S60). */
  at: Anchor;
  days: number | null;
  /** The form's state; only a completed one has a result. */
  state: string;
  result: PromsResult | null;
};

/** One time point of an instrument, with its score and the change from baseline. */
export type PromsPoint = {
  formId: string;
  at: Anchor;
  days: number | null;
  /** The number compared; undefined when the score is Incomplete, or there's no value set. */
  value?: number;
  /** The change from baseline in the instrument's own units (a fall is negative); undefined without both. */
  change?: number;
  /** There is no baseline score to compare with (question 3): the score is shown, nothing is worked out. */
  noBaseline: boolean;
  /** A fall of the threshold or more: the follow-up that adds the review task. */
  muchWorse: boolean;
};

/** One instrument's results on an episode, baseline first. */
export type PromsSeries = {
  instrument: string;
  name: string;
  /** Undefined for a trust's check-in: listed, never compared. */
  measure?: PromsMeasure;
  /** The threshold in force; undefined where there's no measure. */
  threshold?: number;
  points: PromsPoint[];
};

/**
 * Each instrument's completed time points, in the PROMs library's order and then the order the
 * episode's own forms come in (which is already the baseline, then each follow-up by its day).
 * Forms nobody has completed aren't points; one completed with an item missing is a point with no
 * number, so the panel can say Incomplete rather than quietly leaving it out.
 */
export function promsResults(forms: PromsFormResult[], thresholds: Record<string, number>): PromsSeries[] {
  const done = forms.filter((f) => f.state === "completed");
  const order = (instrument: string) => {
    const i = PROMS.findIndex((p) => p.id === instrument);
    return i < 0 ? PROMS.length : i;
  };
  const keys: string[] = [];
  for (const f of done) if (!keys.includes(f.instrument)) keys.push(f.instrument);
  keys.sort((a, b) => order(a) - order(b));
  return keys.map((instrument) => {
    const mine = done.filter((f) => f.instrument === instrument);
    const m = promsMeasure(instrument);
    const threshold = m ? thresholds[instrument] ?? m.default : undefined;
    const baseline = promsValue(instrument, mine.find((f) => f.at === "baseline")?.result);
    const points = sortPoints(mine).map((f): PromsPoint => {
      const value = promsValue(instrument, f.result);
      const follow = f.at !== "baseline";
      const change = follow && baseline !== undefined && value !== undefined ? round(value - baseline, m?.places ?? 3) : undefined;
      return {
        formId: f.id, at: f.at, days: f.days,
        value, change,
        noBaseline: follow && !!m && baseline === undefined,
        muchWorse: follow && threshold !== undefined && promsReview(instrument, baseline, value, threshold) !== "",
      };
    });
    return { instrument, name: mine[0].name, measure: m, threshold, points };
  });
}

/** The baseline first, then each follow-up by its day. */
const sortPoints = (forms: PromsFormResult[]): PromsFormResult[] =>
  [...forms].sort((a, b) => ANCHORS.indexOf(a.at) - ANCHORS.indexOf(b.at) || (a.days ?? 0) - (b.days ?? 0));

/** Rounded as the measure is written, so a change never shows a floating-point tail. */
const round = (n: number, places: number) => Math.round(n * 10 ** places) / 10 ** places;
