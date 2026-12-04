// A procedure's PROMs plan (plan C9, session S57; PRM-01): which instruments the patient is asked,
// and when. Go checks the shape when it's saved (apps/api/internal/proms/plan.go, ReadPlan), with
// messages naming the line, so the browser only builds lines from menus and says them in words.
//
// A line is an instrument (proms.ts's PROMS) or one of the trust's check-ins, before the operation
// (the baseline, asked with the HQ: S57 answers 4) or N days after discharge, open for a window of
// days (S58 sends those). A check-in is asked after discharge only.

export type PlanTime = "baseline" | "after_discharge";

export type PlanLine = {
  /** A licensed instrument's id (eq5d5l, oxfordhip, oxfordknee), or none for a check-in. */
  instrument?: string;
  /** One of the trust's published check-ins, by questionnaire id. */
  checkIn?: string;
  at: PlanTime;
  /** After discharge only: how many days (1–730) and how long it stays open (1–90 days). */
  days?: number;
  window?: number;
};

/** A follow-up's window when a line is added (PRM-01). */
export const DEFAULT_WINDOW = 28;
/** A follow-up's days when a line is moved after discharge: the national programme's 6 months. */
export const DEFAULT_DAYS = 180;

/** A new line for an instrument, before the operation. */
export const newPlanLine = (instrument: string): PlanLine => ({ instrument, at: "baseline" });

/** The line at the other time point: a baseline has no days or window; after discharge gets the defaults. */
export function withTime(line: PlanLine, at: PlanTime): PlanLine {
  const { days, window, ...rest } = line;
  if (at === "baseline") return { ...rest, at };
  return { ...rest, at, days: days ?? DEFAULT_DAYS, window: window ?? DEFAULT_WINDOW };
}

const plural = (n: number, one: string) => `${n} ${one}${n === 1 ? "" : "s"}`;

/** The line's time point in words: "before the operation", "180 days after discharge (open for 28 days)". */
export function lineTimeWords(line: PlanLine): string {
  if (line.at === "baseline") return "before the operation";
  return `${plural(line.days ?? 0, "day")} after discharge (open for ${plural(line.window ?? 0, "day")})`;
}

/** The line in words, with its questionnaire's name: "EQ-5D-5L, before the operation". */
export const lineWords = (line: PlanLine, nameOf: (line: PlanLine) => string) => `${nameOf(line)}, ${lineTimeWords(line)}`;
