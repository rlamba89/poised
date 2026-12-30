// The trust's care pathways (S60; PB-741) as the Go API returns them
// (apps/api/internal/httpapi/pathways.go), and the editor's small rules: which questionnaire a form
// step can name (the trust's PROMs page data, GET /api/o/<trust>/proms), which video or leaflet an
// information step can name (the content library, S33), and where a form step won't be used (S57
// answers 3). The step itself is @poised/clinical's Step; Go checks the shape.
import { ANCHORS, PROMS, anchorWords, hqAnchors, withAnchor, type Step, type StepKind } from "@poised/clinical";
import type { PromsPageData } from "@/features/proms/proms";
import type { LibraryItem } from "@/features/information/info";

/** GET /api/o/{trust}/pathways: the library for managing it, retired ones included. */
export type Pathway = {
  id: string;
  name: string;
  steps: Step[];
  /** S57 answers 4: a baseline asked inside the HQ, or separately once it's sent. */
  promsWithHq: boolean;
  /** Bumped on every save; a PATCH sends the one its page loaded (409 `code: "stale"` otherwise). */
  revision: number;
  retired: boolean;
  /** The procedures following it, so retiring one can say what it would leave. */
  procedureNames: string[];
};

/** A form step's questionnaire as one menu value: "i:<instrument>" or "c:<check-in id>". */
export const formValue = (s: Step) => (s.checkIn ? `c:${s.checkIn}` : `i:${s.instrument}`);

/** The step with another questionnaire, keeping its time point (a check-in is never asked with the HQ). */
export function formFrom(value: string, was: Step): Step {
  const id = value.slice(2);
  const checkIn = value.startsWith("c:");
  const { instrument: _i, checkIn: _c, ...rest } = was;
  const base: Step = { ...rest, ...(checkIn ? { checkIn: id } : { instrument: id }) };
  return checkIn && was.anchor === "baseline" ? withAnchor(base, "discharge") : base;
}

/**
 * The instruments a questionnaire step can name, with their names. They come from the platform's own
 * list (@poised/clinical's PROMS), not from GET /o/{trust}/proms, which is a 403 while PROMs are off
 * for the whole trust — a pathway editor then showed "eq5d5l" instead of "EQ-5D-5L" (S60
 * verification 1, finding 3). The PROMs page is still what says where a step won't be used.
 */
const instrumentChoices = () => PROMS.map((i) => ({ value: `i:${i.id}`, label: i.name }));

/** A check-in a step can name: it has a published version (its latest, or an earlier one while a new draft is made). */
const offered = (c: PromsPageData["checkIns"][number]) => c.status === "published" || (c.status === "draft" && c.versionNo > 1);

/** The questionnaire menu: the licensed instruments, then the trust's check-ins (none without the
 * PROMs page, which is where the check-ins come from). */
export function questionnaireChoices(data: PromsPageData | null): { value: string; label: string }[] {
  return [
    ...instrumentChoices(),
    ...(data?.checkIns ?? []).filter(offered).map((c) => ({ value: `c:${c.id}`, label: `Check-in: ${c.name}` })),
  ];
}

/** The form step's questionnaire's name. */
export function formName(s: Step, data: PromsPageData | null): string {
  if (s.checkIn) {
    const c = data?.checkIns.find((x) => x.id === s.checkIn);
    return c ? `Check-in: ${c.name}` : "A check-in no longer published";
  }
  // The platform's own list, so the name is right even where PROMs are off for the whole trust and
  // the PROMs page is a 403 (S60 verification 1, finding 3).
  return PROMS.find((i) => i.id === s.instrument)?.name ?? s.instrument ?? "";
}

/** The information step's item's title, from the content library. */
export function contentName(s: Step, library: LibraryItem[]): string {
  return library.find((l) => l.id === s.content)?.title ?? "An item no longer in the library";
}

/** A step's name, whatever its kind, for the editor's labels and the list. */
export function stepName(s: Step, data: PromsPageData | null, library: LibraryItem[]): string {
  if (s.kind === "information") return contentName(s, library);
  if (s.kind === "task") return s.title ?? "";
  if (s.kind === "message") return s.subject ?? "A message";
  if (s.kind === "hq") return "Send the HQ";
  return formName(s, data);
}

/** The hospitals where a form step won't be used: not opted in to its instrument, or PROMs off there. */
export function notAt(s: Step, data: PromsPageData | null): string[] {
  if (s.kind !== "form" || !data) return [];
  const instrument = data.instruments.find((i) => i.id === s.instrument);
  return data.hospitals
    .filter((h) => (s.checkIn ? !h.promsOn : !instrument?.hospitals.find((x) => x.id === h.id)?.allowed))
    .map((h) => h.name);
}

/**
 * What a step's number box should do with what Mantine's NumberInput reports. It gives a **string**
 * while a number is still being typed — "-" on its own, or "" for an empty box — and coercing that
 * to a number replaced the step's own value, so selecting "-7" and typing "-14" left "014" in the
 * box and saved 0 (test report 1, F1). A string is kept as the box's text and the step is left
 * alone until a real number arrives.
 */
export function typedNumber(v: number | string): { typing: string | null; value: number | null } {
  if (typeof v === "number" && Number.isFinite(v)) return { typing: null, value: v };
  return { typing: String(v), value: null };
}

/**
 * What a half-typed number box shows: its own text while one is being typed, else the step's value
 * (fallback where the step hasn't one yet).
 */
export function numberShown(typing: string | null, value: number | undefined, fallback: number): string | number {
  return typing ?? value ?? fallback;
}

/** "1 step", "4 steps", or "" for none, for the list's summary column. */
export const stepCount = (n: number) => (n === 0 ? "" : `${n} ${n === 1 ? "step" : "steps"}`);

/**
 * The anchors a step can count from, for the "Counted from" box: a questionnaire may be asked with
 * the HQ, nothing else may, and the HQ step itself is only ever before the operation (S61 answers 1).
 *
 * The baseline reads **"With the HQ"**: "With the HQ (before the operation)" was cut short in the
 * 180 px box (S62's walkthrough; fixed in S67), and the step's own line under the card already says
 * "with the HQ".
 */
export const anchorChoices = (kind: StepKind) =>
  (kind === "hq" ? hqAnchors() : ANCHORS.filter((a) => a !== "baseline" || kind === "form")).map((a) => ({
    value: a,
    label: a === "baseline" ? "With the HQ" : anchorWords(a),
  }));
