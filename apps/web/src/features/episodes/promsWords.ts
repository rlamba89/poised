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
  state: "not_due" | "not_started" | "started" | "completed" | "missed" | "opted_out" | "closed";
  submittedAt: string | null;
  /** Staff who sent it on the patient's behalf; null: the patient. */
  submittedByName: string | null;
  /** Staff who entered answers for the patient, if any. */
  enteredByName: string | null;
  result: PromsResult | null;
  /** The evaluate service couldn't work the result out. */
  resultError: string | null;
  /** A follow-up's window and where it has got to (S58); all null for a baseline. */
  dueAt: string | null;
  closesAt: string | null;
  /**
   * The last day it can be answered, as the hospital's own date (YYYY-MM-DD), worked out by the
   * server: a window closes at the hospital's local midnight, which a browser in another time zone
   * would read as a different day (verification 1, finding 5).
   */
  lastDay: string | null;
  openedAt: string | null;
  remindedAt: string | null;
  /** A message reached the patient; false once it's open is "Not told" (S58 question 5). */
  told: boolean;
  /** Why it ended without an answer (internal/proms's reasons). */
  closedReason: string | null;
};

/** A form's state, as Go gives it: a follow-up's adds not_due and the three ways of ending. */
export type PanelState = PanelForm["state"];

export type PromsPanelData = {
  hospital: string;
  withHq: boolean;
  lines: PanelLine[];
  forms: PanelForm[];
  /** S59 (PRM-05): each instrument's "much worse than baseline" figure in force (the trust's, over
   * Preopsis's), by instrument id. */
  thresholds?: Record<string, number>;
  /** The team a review task goes to at this hospital (S59 answers 2). */
  reviewTeam?: string;
  /** PRM-04: the follow-ups are stopped — by staff (byName) or by the patient (null). */
  optedOut?: { at: string; reason: string; byName: string | null } | null;
};

/** The form's state in words, with who sent it. */
export function stateText(f: PanelForm, day: (iso: string) => string): string {
  if (f.state === "not_started") return "Not started";
  if (f.state === "started") return f.enteredByName ? `Started (answers entered by ${f.enteredByName})` : "Started";
  const when = f.submittedAt ? ` ${day(f.submittedAt)}` : "";
  return f.submittedByName ? `Completed${when} on the patient's behalf by ${f.submittedByName}` : `Completed${when} by the patient`;
}

/**
 * How the baseline is asked, over the baseline forms; "" when the episode has none, where the
 * sentence headed nothing (test report 4, "found while exploring" 2).
 */
export function baselineText(forms: PanelForm[], withHq: boolean): string {
  if (!forms.some((f) => f.at === "baseline")) return "";
  return withHq
    ? "Before the operation, asked with the HQ as its last sections."
    : "Before the operation, asked once the HQ is sent.";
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

/**
 * A follow-up's state in words for the panel's badge (S58): Not due before its day, then Due,
 * Started or Reminded, Not told while no message reached the patient (question 5), and Completed,
 * Missed, Opted out or Closed once it's over. A baseline keeps stateText's words.
 */
export function followupStateText(f: PanelForm, day: (iso: string) => string): string {
  if (f.at !== "after_discharge") return stateText(f, day);
  switch (f.state) {
    case "not_due":
      return "Not due";
    case "missed":
      return "Missed";
    case "opted_out":
      return "Opted out";
    case "closed":
      return "Closed";
    case "completed":
      return stateText(f, day);
  }
  // Open and asked for. "Not told" comes first: it's the one that needs a phone call.
  if (!f.told) return "Not told";
  if (f.remindedAt) return "Reminded";
  return f.state === "started" ? "Started" : "Due";
}

/**
 * A form's time point: "before the operation", "180 days after discharge". The window itself isn't
 * said here — the follow-up's own line gives the exact days ("open until 5 August"), and a form
 * doesn't carry its plan line's window to repeat (test report 1, F-2).
 */
export function formTimeWords(f: PanelForm): string {
  if (f.at === "baseline") return "before the operation";
  const days = f.days ?? 0;
  return `${days} ${days === 1 ? "day" : "days"} after discharge`;
}

/**
 * The follow-ups still waiting: not due yet, asked for, or started. Once they're all over there's
 * nothing to stop, so the panel and the patient's home don't offer it (test report 1, "found while
 * exploring" 3).
 */
export function waitingFollowUps(forms: PanelForm[]): PanelForm[] {
  return forms.filter((f) => f.at === "after_discharge" && (f.state === "not_due" || f.state === "not_started" || f.state === "started"));
}

/**
 * When: a follow-up's window (open until the last day it can be answered, the hospital's own day
 * from the server), when the patient was asked and reminded, or why it ended. "" for a baseline.
 * day formats a moment, date the server's YYYY-MM-DD.
 *
 * Once it's answered the window is dropped: "open until …" beside a Completed row read as if the
 * hospital were still waiting for it (verification 3's browser check). A row that ended without an
 * answer says its reason instead, above.
 */
export function followupDatesText(f: PanelForm, day: (iso: string) => string, date: (ymd: string) => string): string {
  if (f.at !== "after_discharge") return "";
  if (f.closedReason) return `${followupStateText(f, day)}: ${f.closedReason}`;
  const parts: string[] = [];
  if (f.openedAt) parts.push(`Asked ${day(f.openedAt)}`);
  else if (f.dueAt) parts.push(`Due ${day(f.dueAt)}`);
  if (f.remindedAt) parts.push(`reminded ${day(f.remindedAt)}`);
  if (f.lastDay && f.state !== "completed") parts.push(`open until ${date(f.lastDay)}`);
  return parts.join(", ");
}

/**
 * Whether staff may fill a form in for the patient: a baseline not yet completed (S57 answers 6),
 * or a follow-up the patient has been asked for and can still answer.
 *
 * The window is checked here too (verification 6, finding 4): a follow-up can't be answered once
 * closes_at has passed, even before the job has marked it Missed (the server refuses it in the
 * patient's own words), and on a machine where nobody runs the jobs that is for ever. now is
 * passed in, so the panel's offer follows the same clock as everything else on the page.
 */
export function canFillIn(f: PanelForm, now: Date): boolean {
  if (f.state !== "not_started" && f.state !== "started") return false;
  if (f.at === "baseline") return true;
  return f.openedAt != null && (!f.closesAt || now < new Date(f.closesAt));
}

/** The badge's colour for a state. */
export function followupColor(state: PanelState): string {
  switch (state) {
    case "missed":
      return "red";
    case "completed":
      return "green";
    case "started":
      return "orange";
    case "not_due":
    case "opted_out":
    case "closed":
      return "gray";
    default:
      return "blue";
  }
}
