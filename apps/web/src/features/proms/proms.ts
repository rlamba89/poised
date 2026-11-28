// The PROMs page's small rules (S56): what a filled-in instrument gives, in words, and the licence
// note's line. The scoring itself is @poised/clinical's promsResult.
import type { PromsResult } from "@poised/clinical";

/** A licence note as Go sends it (S56 answers 4): who holds the licence, until when, and whether that's past. */
export type Licence = { holder: string; until: string; expired: boolean };

/** One instrument on the trust's PROMs page (GET /api/o/<trust>/proms). */
export type PromsInstrument = {
  id: string;
  name: string;
  owner: string;
  licence: string;
  source: string;
  hospitals: { id: string; allowed: boolean; licence: Licence | null }[];
};

export type PromsPageData = {
  hospitals: { id: string; name: string; promsOn: boolean }[];
  instruments: PromsInstrument[];
  checkIns: { id: string; name: string; hospitalId: string | null; versionNo: number; status: string }[];
};

/** A number with a true minus sign, e.g. −0.567. */
const signed = (n: number, places: number) => (n < 0 ? "−" : "") + Math.abs(n).toFixed(places);

/**
 * The result's lines: EQ-5D-5L's profile, index (with the value set's name; none without one) and
 * the scale; an Oxford score out of 48. A missing answer is "Incomplete", naming what's missing.
 */
export function resultLines(r: PromsResult, valueSetName: string | undefined): string[] {
  const missing = r.missing?.length ? [`Not answered: ${r.missing.join(", ")}`] : [];
  if (r.kind === "oxford") {
    return [r.score === undefined ? "Score: Incomplete" : `Score ${r.score} out of ${r.max}`, ...missing];
  }
  const index =
    r.index !== undefined ? `Index ${signed(r.index, 3)} (${valueSetName})`
      : !valueSetName ? "Index: no value set for this country"
        : "Index: Incomplete";
  return [
    r.profile ? `Profile ${r.profile}` : "Profile: Incomplete",
    index,
    r.vas === undefined ? "Health today: Incomplete" : `Health today ${r.vas} out of 100`,
    ...missing,
  ];
}

/** The licence note in words: the holder, until the date (formatted by `date`), "(expired)" when past. */
export function licenceLine(l: Licence | null, date: (iso: string) => string): { text: string; expired: boolean } {
  if (!l || (!l.holder && !l.until)) return { text: "No licence noted", expired: false };
  const until = l.until ? `${l.holder ? "until" : "Until"} ${date(l.until)}` : "";
  const text = [l.holder, until].filter(Boolean).join(", ") + (l.expired ? " (expired)" : "");
  return { text, expired: l.expired };
}
