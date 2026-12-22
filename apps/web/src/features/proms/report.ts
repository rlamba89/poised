// The PROMs report's types and small rules (S59, PRM-06, answers 4). The numbers are Go's
// (internal/httpapi/proms_report.go): a group of fewer than five patients is suppressed there, so
// the browser never has the figures to show and the CSV can't carry them either.
import { promsMeasure, timeWords, type Anchor } from "@poised/clinical";

/** One hospital's one time point. Every number is missing from a suppressed row. */
export type ReportRow = {
  hospitalId: string;
  hospital: string;
  /** The stored key: an instrument's id, or a trust's check-in as "checkin:<id>". */
  instrument: string;
  name: string;
  /** What the days count from: "discharge", or "operation" (S62). */
  at: Anchor;
  days: number;
  /** Fewer than the report's minimum patients: nothing but "fewer than 5". */
  suppressed: boolean;
  patients: number | null;
  /** The patient was asked for it (texted and emailed on its due day). */
  sent: number | null;
  completed: number | null;
  missed: number | null;
  optedOut: number | null;
  /** Patients − Sent: never asked, so never counted against the completion rate. */
  notSent: number | null;
  /** Completed ÷ Sent, as a percentage. */
  rate: number | null;
  /** How many patients have both a baseline and a follow-up score: what the averages are over. */
  scored: number | null;
  avgBaseline: number | null;
  avgFollowUp: number | null;
  avgChange: number | null;
};

export type ReportData = {
  procedure: string;
  from: string;
  to: string;
  /** The fewest patients a group may have before its numbers are shown. */
  minGroup: number;
  rows: ReportRow[];
};

/** A row's time point in words: "180 days after discharge", "180 days after the operation". */
export const timePoint = (row: ReportRow): string => timeWords(row.at, row.days);

/** How many decimal places a row's averages are written to. */
export const places = (row: ReportRow): number => Math.max(promsMeasure(row.instrument)?.places ?? 1, 1);

/**
 * A cell: the number, "fewer than N" for a suppressed row, or "—" where there is none (a trust's
 * own check-in has no scores to average).
 */
export function cell(row: ReportRow, value: number | null, minGroup: number, decimals = 0): string {
  if (row.suppressed) return `fewer than ${minGroup}`;
  if (value === null) return "—";
  return value.toFixed(decimals);
}

/** The completion rate in words: "72.7%". */
export const rateText = (row: ReportRow, minGroup: number): string =>
  (row.suppressed ? `fewer than ${minGroup}` : row.rate === null ? "—" : `${row.rate.toFixed(1)}%`);

/** The average change with its direction: "+3.4 (better)", "−5.0 (worse)", "0 (no change)". */
export function changeText(row: ReportRow, minGroup: number): string {
  if (row.suppressed) return `fewer than ${minGroup}`;
  if (row.avgChange === null) return "—";
  const m = promsMeasure(row.instrument);
  const n = row.avgChange;
  const size = Math.abs(n).toFixed(places(row));
  if (n === 0) return `${size} (no change)`;
  const better = m ? (m.worse === "down" ? n > 0 : n < 0) : n > 0;
  return `${n > 0 ? "+" : "−"}${size} (${better ? "better" : "worse"})`;
}
