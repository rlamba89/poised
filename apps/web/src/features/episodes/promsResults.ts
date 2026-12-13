// The episode's PROMs results in words (S59, PRM-05): each instrument's time points with its
// score and the change from baseline, for the panel's small table and for a document's PROMs block.
//
// The arithmetic is @poised/clinical's (promsResults, promsReview): which number each instrument is
// compared on, the change, and whether a fall is far enough to be "much worse than baseline". Go
// applies the same rule when a follow-up is sent, and makes the review task then (internal/proms).
//
// A trust's own recovery check-in has no measure — it is only ever asked after discharge, so there
// is never a baseline — so it isn't in the results; the panel's own rows still list it.
import { promsResults, type DocRow, type PromsPoint, type PromsSeries } from "@poised/clinical";
import { teamLabel, type Team } from "./tasks";
import type { PromsPanelData } from "./promsWords";

/** Each instrument's completed time points, with the thresholds the hospital has now. */
export function promsSeries(v: PromsPanelData): PromsSeries[] {
  const forms = v.forms.map((f) => ({ id: f.id, instrument: f.instrument, name: f.name, at: f.at, days: f.days, state: f.state, result: f.result }));
  return promsResults(forms, v.thresholds ?? {}).filter((s) => s.measure);
}

/** A point's time point: "before the operation", "180 days after discharge". */
export function pointTime(p: PromsPoint): string {
  if (p.at === "baseline") return "before the operation";
  const days = p.days ?? 0;
  return `${days} ${days === 1 ? "day" : "days"} after discharge`;
}

/** A point's score for a table cell: "38 out of 48", "0.692", or "Incomplete". */
export function scoreCell(s: PromsSeries, p: PromsPoint): string {
  if (p.value === undefined) return "Incomplete";
  const m = s.measure!;
  const n = p.value.toFixed(m.places);
  return m.instrument === "eq5d5l" ? n : `${n} out of 48`;
}

/**
 * A point's change from baseline in words: "18 better than baseline", "12 worse than baseline",
 * "No change", "No baseline" for a follow-up the patient has no baseline score for (question 3),
 * or "" for the baseline itself and for a score that couldn't be worked out.
 */
export function changeCell(s: PromsSeries, p: PromsPoint): string {
  if (p.at === "baseline") return "";
  if (p.noBaseline) return "No baseline";
  if (p.change === undefined) return "";
  if (p.change === 0) return "No change";
  const m = s.measure!;
  const better = m.worse === "down" ? p.change > 0 : p.change < 0;
  return `${Math.abs(p.change).toFixed(m.places)} ${better ? "better" : "worse"} than baseline`;
}

/**
 * The line under one instrument's table: what counts as much worse, and who is asked to look
 * (S59 answers 1 and 2). "" without a threshold.
 */
export function thresholdNote(s: PromsSeries, reviewTeam: string | undefined): string {
  if (s.threshold === undefined || !s.measure) return "";
  const m = s.measure;
  const word = m.worse === "down" ? "fall" : "rise";
  const team = teamLabel((reviewTeam ?? "nurse") as Team);
  return `A ${word} of ${s.threshold.toFixed(m.places)} or more since baseline asks the ${team} team to review it.`;
}

/**
 * The PROMs block's rows for a document (answers 5): one per time point, the instrument's name and
 * its time point, then the score and the change.
 */
export function promsDocRows(v: PromsPanelData): DocRow[] {
  return promsSeries(v).flatMap((s) =>
    s.points.map((p) => ({
      label: `${s.name}, ${pointTime(p)}`,
      value: [`${s.measure!.label} ${scoreCell(s, p)}`, changeCell(s, p)].filter(Boolean).join(" · "),
    })));
}
