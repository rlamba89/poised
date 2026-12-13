// PRM-05's thresholds setting (S59 answers 1): "much worse than baseline", one figure per
// instrument, which a trust's admins may change from Preopsis's. Go checks each one against its
// instrument's limits (internal/proms's CheckThresholds); this only shapes the editor's value.
//
// Preopsis's figures come from @poised/clinical (PROMS_MEASURES), not from the setting's own
// default, which is {}: an instrument the trust hasn't named keeps the platform's figure, so a trust
// that changes one goes on following Preopsis's for the rest (as the observation ranges do).
import { PROMS_MEASURES } from "@poised/clinical";

/** The editor's value: a figure per instrument, kept exactly as typed until Save. */
export type ThresholdsValue = Record<string, number | string>;

/** Every instrument, in the library's order: the trust's figure where it has one, else Preopsis's. */
export function thresholdsDraft(value: unknown): ThresholdsValue {
  const own = (value ?? {}) as Record<string, unknown>;
  return Object.fromEntries(PROMS_MEASURES.map((m) => {
    const v = own[m.instrument];
    return [m.instrument, typeof v === "number" || typeof v === "string" ? v : m.default];
  }));
}

/** The value with one instrument's figure changed. */
export const withThreshold = (v: ThresholdsValue, instrument: string, n: number | string): ThresholdsValue =>
  ({ ...v, [instrument]: n });

/**
 * The value to save: a figure typed as a plain number becomes that number, anything else goes as
 * typed for Go to refuse, and only the instruments that differ from Preopsis's are sent.
 */
export function thresholdsForSave(v: ThresholdsValue): ThresholdsValue {
  const out: ThresholdsValue = {};
  for (const m of PROMS_MEASURES) {
    const x = v[m.instrument];
    const n = typeof x === "number" ? x : Number(String(x ?? "").trim());
    const value = String(x ?? "").trim() !== "" && Number.isFinite(n) ? n : x;
    if (value !== undefined && value !== m.default) out[m.instrument] = value;
  }
  return out;
}

/**
 * Whether the editor's value says the same as what's stored. Compared as Save would send each, as
 * the API returns the keys in the database's order (the same trap as the observation ranges').
 */
export function sameThresholds(value: ThresholdsValue, stored: unknown): boolean {
  const asSent = (v: ThresholdsValue) => JSON.stringify(thresholdsForSave(v));
  return asSent(value) === asSent(thresholdsDraft(stored));
}

/** Whether the value is Preopsis's figures throughout, for the read-only line. */
export const isPlatformThresholds = (value: unknown): boolean =>
  Object.keys(thresholdsForSave(thresholdsDraft(value))).length === 0;
