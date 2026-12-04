// The episode's PROMs panel's words (S57): each baseline's state, the baseline not yet completed
// (S57 answers 5: it never holds the episode up), the plan's lines the hospital can't use (answers
// 3) and those asked after discharge (S58 sends them). Its data is GET …/episodes/<id>/proms.
import { lineWords, PROMS, type PlanLine, type PromsResult } from "@poised/clinical";

/** A line of the episode's copy of its plan; notAllowed: the hospital couldn't use it. */
export type PanelLine = PlanLine & { notAllowed?: boolean };

/** One PROMs form, as the panel gets it. */
export type PanelForm = {
  id: string;
  instrument: string;
  name: string;
  at: "baseline" | "after_discharge";
  days: number | null;
  state: "not_started" | "started" | "completed";
  submittedAt: string | null;
  /** Staff who sent it on the patient's behalf; null: the patient. */
  submittedByName: string | null;
  /** Staff who entered answers for the patient, if any. */
  enteredByName: string | null;
  result: PromsResult | null;
  /** The evaluate service couldn't work the result out. */
  resultError: string | null;
};

export type PromsPanelData = { hospital: string; withHq: boolean; lines: PanelLine[]; forms: PanelForm[] };

/** The form's state in words, with who sent it. */
export function stateText(f: PanelForm, day: (iso: string) => string): string {
  if (f.state === "not_started") return "Not started";
  if (f.state === "started") return f.enteredByName ? `Started (answers entered by ${f.enteredByName})` : "Started";
  const when = f.submittedAt ? ` ${day(f.submittedAt)}` : "";
  return f.submittedByName ? `Completed${when} on the patient's behalf by ${f.submittedByName}` : `Completed${when} by the patient`;
}

/** "Baseline: not yet completed (Oxford Hip Score).", or "" when every baseline is completed. */
export function baselineNote(forms: PanelForm[]): string {
  const open = forms.filter((f) => f.at === "baseline" && f.state !== "completed").map((f) => f.name);
  return open.length ? `Baseline: not yet completed (${open.join(", ")}).` : "";
}

const nameOf = (l: PlanLine) => (l.checkIn ? "a recovery check-in" : (PROMS.find((p) => p.id === l.instrument)?.name ?? l.instrument ?? ""));

/** The lines the hospital couldn't use, in one sentence; "" for none. */
export function notUsedText(lines: PanelLine[], hospital: string): string {
  const not = lines.filter((l) => l.notAllowed);
  return not.length ? `Not used at ${hospital}, which hasn't opted in: ${not.map((l) => lineWords(l, nameOf)).join("; ")}.` : "";
}

/** The lines it can use that are asked after discharge, in one sentence; "" for none. */
export function laterText(lines: PanelLine[]): string {
  const later = lines.filter((l) => !l.notAllowed && l.at === "after_discharge");
  return later.length ? `After discharge: ${later.map((l) => lineWords(l, nameOf)).join("; ")}.` : "";
}
