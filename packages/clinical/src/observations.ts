// Observations (plan C7, session S46; OBS-01–04): the rules the web app needs for a clinician's
// readings. Go stores them and enforces the hard limits (internal/observation); here are which
// readings count, the hospital BMI, and the soft warning shown before a reading is saved.
// S47's assessments pre-fill from these (obs.*).

/** A reading as GET …/observations sends it. value is in the kind's stored unit; null for a note. */
export type Reading = {
  id: string;
  /** S73: what groups the values saved together into one entry; a reading saved on its own has its own. */
  entryId: string;
  kind: string;
  value: number | null;
  value2: number | null;
  unit: string | null;
  note: string | null;
  /**
   * S74, on a trust's own line: the option chosen on a choice or yes/no line (its words are in
   * note, frozen as they were when it was typed), and a date line's calendar date (YYYY-MM-DD).
   */
  choice: string | null;
  valueDate: string | null;
  takenAt: string;
  enteredAt: string;
  enteredByName: string;
  /** The reading this one corrects, with why. */
  corrects: string | null;
  reason: string | null;
  /** The reading that corrected this one: it no longer counts. */
  supersededBy: string | null;
  /** Entered in error: who, when and why. It no longer counts. */
  errorAt: string | null;
  errorByName: string | null;
  errorReason: string | null;
};

/**
 * One line's usual range and hard limits. A line whose usual range differs by sex (S73 answers 2)
 * also carries a band for men and one for women, which are the ones that apply; softMin and softMax
 * are then the two bands together.
 */
export type ObservationRange = {
  softMin: number; softMax: number; hardMin: number; hardMax: number;
  maleMin?: number; maleMax?: number; femaleMin?: number; femaleMax?: number;
};
export type ObservationRanges = Record<string, ObservationRange>;

/**
 * Where a value sits: against the usual range that applies (Go's observation.Level), or, on a
 * trust's choice or yes/no line, whether the choice is one its admin marked Abnormal (S74 answers 3).
 */
export type Level = "usual" | "high" | "low" | "noRange" | "abnormal";

/**
 * High, Low, usual, or no range at all, for the patient's recorded sex ("male", "female", "other",
 * "unknown"). A line with a band per sex gives "noRange" for anyone whose sex is neither, so the
 * table says why rather than marking a woman's normal result Low (S73 answers 2). Go says the same
 * (internal/observation's LevelOf; the cases are shared in its testdata/levels.json).
 */
export function levelOf(r: ObservationRange, value: number, sex: string): Level {
  let min = r.softMin;
  let max = r.softMax;
  if (r.maleMin !== undefined) {
    if (sex === "male") [min, max] = [r.maleMin, r.maleMax as number];
    else if (sex === "female") [min, max] = [r.femaleMin as number, r.femaleMax as number];
    else return "noRange";
  }
  if (value < min) return "low";
  if (value > max) return "high";
  return "usual";
}

/**
 * The heights (cm) and weights (kg) a person can have: the hard limits of internal/observation, and
 * the starter library's own questions' (S62). A patient's number outside them is a typing mistake.
 */
export const PLAUSIBLE = { height: { min: 30, max: 250 }, weight: { min: 1, max: 400 } };

/** The number given, if it's a height (cm) or weight (kg) someone could have: anything else is a typing mistake (S62). */
export function plausibleBody(v: unknown, measure: keyof typeof PLAUSIBLE): number | undefined {
  const n = v === undefined || v === null || v === "" ? Number.NaN : Number(v);
  return n >= PLAUSIBLE[measure].min && n <= PLAUSIBLE[measure].max ? n : undefined;
}

/**
 * The body mass index from a height in cm and a weight in kg, to one decimal place (the HQ's bmi()
 * too). Undefined from a height or weight nobody could have (S62 verification 2): Go never runs
 * SurveyJS's validators, so this is the only guard a direct save of the answers passes through.
 */
export function bmiOf(heightCm: number | undefined, weightKg: number | undefined): number | undefined {
  const cm = plausibleBody(heightCm, "height");
  const kg = plausibleBody(weightKg, "weight");
  if (cm === undefined || kg === undefined) return undefined;
  return Math.round((kg / (cm / 100) ** 2) * 10) / 10;
}

/** The readings that count: not corrected, not entered in error. */
export const counting = (readings: Reading[]) => readings.filter((r) => !r.supersededBy && !r.errorAt);

/** Oldest first, by when it was measured, then when it was entered: as times, since the API's strings differ in offset and fraction. */
export const byTime = (a: Reading, b: Reading) =>
  Date.parse(a.takenAt) - Date.parse(b.takenAt) || Date.parse(a.enteredAt) - Date.parse(b.enteredAt);

/** The newest reading of a kind that counts, by when it was measured (then when it was entered). */
export function latest(readings: Reading[], kind: string): Reading | undefined {
  return counting(readings).filter((r) => r.kind === kind).sort(byTime).at(-1);
}

/**
 * The hospital BMI (OBS-04): from the latest height and the latest weight that count on the episode,
 * with when the later of the two was measured. Undefined without both.
 */
export function hospitalBmi(readings: Reading[]): { bmi: number; at: string } | undefined {
  const h = latest(readings, "height");
  const w = latest(readings, "weight");
  const bmi = bmiOf(h?.value ?? undefined, w?.value ?? undefined);
  if (bmi === undefined || !h || !w) return undefined;
  return { bmi, at: Date.parse(h.takenAt) > Date.parse(w.takenAt) ? h.takenAt : w.takenAt };
}

/**
 * The measures whose value is outside the usual range that applies to this patient (OBS-03's soft
 * warning): the reading can still be saved. None when any value is outside its hard limits: the
 * server refuses that, with its reason.
 */
export function outsideUsual(ranges: ObservationRanges, measures: string[], values: (number | undefined)[], sex = ""): string[] {
  const refused = measures.some((m, i) => {
    const v = values[i];
    const r = ranges[m];
    return r !== undefined && v !== undefined && Number.isFinite(v) && (v < r.hardMin || v > r.hardMax);
  });
  if (refused) return [];
  return measures.filter((m, i) => {
    const v = values[i];
    const r = ranges[m];
    // S73: by the range that applies to this patient, so a line with a band per sex warns by theirs
    // and says nothing at all where neither applies.
    return r !== undefined && v !== undefined && Number.isFinite(v) && ["high", "low"].includes(levelOf(r, v, sex));
  });
}
