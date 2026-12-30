// The observations' ranges setting (plan C7, session S46 answers 1): the soft range and hard limits
// per measure, which a trust's admins may change from Preopsis's defaults. Go checks them
// (internal/observation's CheckRanges); this only shapes the editor's value. The boxes keep exactly
// what's typed (a minus sign included: S46 test report 1, F-3); Save converts it.
import { parseNumber } from "@/features/episodes/observations";

export type Limit = "softMin" | "softMax" | "hardMin" | "hardMax" | "maleMin" | "maleMax" | "femaleMin" | "femaleMax";
const PLAIN: Limit[] = ["softMin", "softMax", "hardMin", "hardMax"];
/** S73 answers 2: a line whose usual range differs by sex takes a band for men and one for women. */
const BY_SEX: Limit[] = ["maleMin", "maleMax", "femaleMin", "femaleMax", "hardMin", "hardMax"];
type Range = Partial<Record<Limit, number | string>>;
export type RangesValue = Record<string, Range>;

/** The limits a line takes, the same list as Go's observation.Limits. */
export const limitsOf = (bySex: boolean | undefined): Limit[] => (bySex ? BY_SEX : PLAIN);

/** Which limits a measure takes, worked out from Preopsis's own range for it. */
const limitsFor = (key: string, base: Record<string, Range>): Limit[] => limitsOf(base[key]?.maleMin !== undefined);

const ordered = (limits: Limit[], r: Range, fallback: Range): Range =>
  Object.fromEntries(limits.map((l) => [l, r[l] ?? fallback[l] ?? ""]));

/** The editor's value: every measure (missing ones from the defaults), in Go's order, so an unchanged table compares the same. */
export function rangesDraft(value: unknown, defaults: unknown): RangesValue {
  const own = (value ?? {}) as Record<string, Range>;
  const base = (defaults ?? {}) as Record<string, Range>;
  const keys = [...new Set([...Object.keys(base), ...Object.keys(own)])].sort();
  return Object.fromEntries(keys.map((k) => [k, ordered(limitsFor(k, base), own[k] ?? {}, base[k] ?? {})]));
}

/** The value with one limit changed. */
export const withLimit = (v: RangesValue, measure: string, limit: Limit, n: number | string): RangesValue => ({
  ...v,
  [measure]: { ...v[measure], [limit]: n },
});

/**
 * The value to save: each limit typed as a plain number becomes that number; anything else goes as
 * typed, for Go to refuse. Only the measures that differ from Preopsis's are sent, so a trust that
 * changes one keeps following the defaults for the rest (S46 verification).
 */
export function rangesForSave(v: RangesValue, defaults: unknown): RangesValue {
  const base = (defaults ?? {}) as Record<string, Range>;
  const typed = Object.entries(v).map(([k, r]) => {
    const limits = limitsFor(k, base);
    return [k, limits, Object.fromEntries(limits.map((l) => {
      const x = r[l];
      if (typeof x === "number") return [l, x];
      const n = parseNumber(String(x ?? ""));
      return [l, Number.isFinite(n) ? n : x];
    })) as Range] as const;
  });
  return Object.fromEntries(typed.filter(([k, limits, r]) => limits.some((l) => r[l] !== base[k]?.[l])).map(([k, , r]) => [k, r]));
}

/**
 * Whether the editor's value says the same as what's stored. Compared as Save would send each,
 * since the API returns the keys in the database's order: as text they never match, so an unchanged
 * table was sent, and a page left open undid another admin's limit (S46 verification 2, F-1).
 */
export function sameRanges(value: RangesValue, stored: unknown, defaults: unknown): boolean {
  const asSent = (v: RangesValue) => JSON.stringify(rangesForSave(v, defaults));
  return asSent(value) === asSent(rangesDraft(stored, defaults));
}
