// The procedure's PROMs plan editor's small rules (S57, PRM-01): which questionnaires a line can
// name (the trust's PROMs page data, GET /api/o/<trust>/proms), and where a line won't be used
// (S57 answers 3). The line itself is @poised/clinical's PlanLine; Go checks the plan's shape.
import { withTime, type PlanLine } from "@poised/clinical";
import type { PromsPageData } from "@/features/proms/proms";

/** A line's questionnaire as one menu value: "i:<instrument>" or "c:<check-in id>". */
export const lineValue = (l: PlanLine) => (l.checkIn ? `c:${l.checkIn}` : `i:${l.instrument}`);

/** The line with another questionnaire, keeping its time point (a check-in is asked after discharge only). */
export function lineFrom(value: string, was: PlanLine): PlanLine {
  const id = value.slice(2);
  const base: PlanLine = value.startsWith("c:") ? { checkIn: id, at: was.at } : { instrument: id, at: was.at };
  const kept = was.at === "after_discharge" ? { ...base, days: was.days, window: was.window } : base;
  return withTime(kept, value.startsWith("c:") ? "after_discharge" : was.at);
}

/** A check-in a plan can name: it has a published version (its latest, or an earlier one while a new draft is made). */
const offered = (c: PromsPageData["checkIns"][number]) => c.status === "published" || (c.status === "draft" && c.versionNo > 1);

/** The questionnaire menu: the licensed instruments, then the trust's check-ins. */
export function questionnaireChoices(data: PromsPageData): { value: string; label: string }[] {
  return [
    ...data.instruments.map((i) => ({ value: `i:${i.id}`, label: i.name })),
    ...data.checkIns.filter(offered).map((c) => ({ value: `c:${c.id}`, label: `Check-in: ${c.name}` })),
  ];
}

/** The line's questionnaire's name. */
export function lineName(l: PlanLine, data: PromsPageData): string {
  if (l.checkIn) {
    const c = data.checkIns.find((x) => x.id === l.checkIn);
    return c ? `Check-in: ${c.name}` : "A check-in no longer published";
  }
  return data.instruments.find((i) => i.id === l.instrument)?.name ?? l.instrument ?? "";
}

/** The hospitals where the line won't be used: not opted in to its instrument, or PROMs off there. */
export function notAt(l: PlanLine, data: PromsPageData): string[] {
  const instrument = data.instruments.find((i) => i.id === l.instrument);
  return data.hospitals
    .filter((h) => (l.checkIn ? !h.promsOn : !instrument?.hospitals.find((x) => x.id === h.id)?.allowed))
    .map((h) => h.name);
}
