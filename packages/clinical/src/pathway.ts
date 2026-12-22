// A trust's care pathway (session S60; PB-741): a list of timed steps, each procedure pointing at
// one. It replaces S57's PROMs plan, which could time only PROMs, and only from discharge.
//
// A step is **anchor + offset + kind**: "14 days before the operation, show the 'Getting fit for
// surgery' video", "180 days after discharge, ask EQ-5D-5L, open for 28 days", "2 days after
// discharge, a task for the nurse team". Go checks the shape when it's saved
// (apps/api/internal/pathway, Read), with messages naming the step, so the browser only builds
// steps from menus and says them in words. This file is what both the editor and the episode's
// Pathway panel read, so the words are written once.

/** The dates a step counts from (S60 answers 3). "baseline" is not a date: it is S57's PROMs
 * baseline, asked inside the HQ or once it's sent, and only a questionnaire may use it. */
export type Anchor = "baseline" | "listing" | "poa" | "operation" | "discharge";

/** The anchors in the order a pathway reads, forwards through time. */
export const ANCHORS: Anchor[] = ["baseline", "listing", "poa", "operation", "discharge"];

/** What a step does (S60 answers 1; S61 answers 1 and 2 add the HQ and a message to the patient). */
export type StepKind = "form" | "information" | "task" | "message" | "hq";

/** The kinds in the order the editor offers them. */
export const STEP_KINDS: StepKind[] = ["form", "information", "task", "message", "hq"];

/** The teams a task step can be for (S21). */
export const TEAMS = ["nurse", "anaesthetist", "admin"] as const;
export type Team = (typeof TEAMS)[number];

export type Step = {
  /** The step's own id within the pathway; Go fills one in for a step the editor sends without one. */
  id?: string;
  kind: StepKind;
  anchor: Anchor;
  /** Days from the anchor: negative is before it, 0 is on the day. A baseline has none. */
  days?: number;
  /** How long a questionnaire stays open for the patient, in days. */
  window?: number;
  /** A questionnaire step asks an instrument (proms.ts's PROMS) or one of the trust's check-ins. */
  instrument?: string;
  checkIn?: string;
  /** An information step shows one content library item (S33). */
  content?: string;
  /** A task step makes one task for a team, with its title (S21). */
  team?: Team;
  title?: string;
  /** A message step's own words (S61 answers 2): the text message, and the email's subject and
   * body, with {{firstName}}, {{hospital}} and an optional {{link}} (the sign-in page). */
  sms?: string;
  subject?: string;
  email?: string;
  /** A questionnaire before the operation raises one amber flag if its window closes unanswered
   * (S61 answers 4). */
  flagIfMissed?: boolean;
};

/** A message step's limits, the same as the hospital's own templates' (Go's internal/pathway). */
export const MAX_SMS = 600;
export const MAX_SUBJECT = 200;
export const MAX_EMAIL = 5000;

/** What a message step's words may use. */
export const PLACEHOLDER_HELP = "Use {{firstName}}, {{hospital}} and {{link}}.";

/** Why a text message shouldn't name the operation (S61 answers 2: a warning, not a check). */
export const MESSAGE_PRIVACY =
  "Someone else may read the patient's text messages. Don't name the operation or anything about their health.";

/** An episode's copy of a step: notAllowed where its hospital can't use the questionnaire (S57 answers 3). */
export type EpisodeStep = Step & { notAllowed?: boolean };

/** A questionnaire's window when a step is added (PRM-01). */
export const DEFAULT_WINDOW = 28;
/** A questionnaire's days after discharge when a step is moved there: the national programme's 6 months. */
export const DEFAULT_DAYS = 180;
/** How far either side of its anchor a step may be (2 years), and the longest window. */
export const MAX_DAYS = 730;
export const MAX_WINDOW = 90;

/** Whether a questionnaire's time point has dates: every anchor but the baseline. */
export const scheduled = (anchor: Anchor) => anchor !== "baseline";

/** A new questionnaire step, asked with the HQ. */
export const newFormStep = (instrument: string): Step => ({ kind: "form", anchor: "baseline", instrument });

/** A new information step, a week before the operation, and a new task step, two days after discharge. */
export const newInfoStep = (content: string): Step => ({ kind: "information", anchor: "operation", days: -7, content });
export const newTaskStep = (): Step => ({ kind: "task", anchor: "discharge", days: 2, team: "nurse", title: "" });

/**
 * A new message step, two weeks before the operation, and the HQ six weeks before it (S61). The text
 * and the email start empty (S62): Go refuses them empty, so nobody saves a message that says nothing.
 */
export const newMessageStep = (): Step => ({
  kind: "message",
  anchor: "operation",
  days: -14,
  sms: "",
  subject: "A message from {{hospital}}",
  email: "",
});
export const newHqStep = (): Step => ({ kind: "hq", anchor: "operation", days: -42 });

/** Whether a step's time point is before the operation: what may be flagged when a questionnaire
 * isn't answered (S61 answers 4), and how late the HQ step may go (answers 1). The day of the
 * operation is not before it. */
export function beforeOperation(anchor: Anchor, days = 0): boolean {
  if (anchor === "listing" || anchor === "poa") return true;
  return anchor === "operation" && days < 0;
}

/** The anchors the HQ step may use: it is sent before the operation, so never after it. */
export const hqAnchors = (): Anchor[] => ["listing", "poa", "operation"];

/** Fills a message's placeholders, for the editor's preview, from made-up names (S61). */
export function fillMessage(text: string, vars: Record<string, string>): string {
  return text.replace(/\{\{([^{}]*)\}\}/g, (_m, name: string) => vars[name] ?? "");
}

/**
 * The step moved to another anchor: a baseline has no days or window, and every other anchor gets
 * them (a questionnaire keeps its window; information and a task never have one).
 */
export function withAnchor(step: Step, anchor: Anchor): Step {
  const { days, window, flagIfMissed, ...rest } = step;
  if (anchor === "baseline") return { ...rest, anchor };
  const moved: Step = { ...rest, anchor, days: days ?? defaultDays(anchor) };
  if (step.kind === "form") {
    moved.window = window ?? DEFAULT_WINDOW;
    moved.window -= pastOperation(moved); // asked before the operation, answered before it (S62)
  }
  // Only a questionnaire before the operation can be flagged when it isn't answered (S61 answers 4),
  // so moving one to discharge drops the flag rather than saving a step Go would refuse.
  if (flagIfMissed && step.kind === "form" && beforeOperation(anchor, moved.days)) moved.flagIfMissed = true;
  return moved;
}

/**
 * The step at another offset: only a questionnaire before the operation can be flagged when it
 * isn't answered (S61 answers 4), so moving one past the operation drops the flag, as moving its
 * anchor does. Without this the editor hid the checkbox while the flag was still set, and only
 * Go's refusal said so (verification 1).
 */
export function withDays(step: Step, days: number): Step {
  const moved: Step = { ...step, days };
  if (moved.flagIfMissed && !beforeOperation(moved.anchor, days)) delete moved.flagIfMissed;
  return moved;
}

/**
 * How many days a questionnaire asked before the operation stays open after it (S62); 0 for none.
 * Its answers are then no longer "before the operation", and its "not answered" flag comes too late.
 */
export function pastOperation(step: Step): number {
  if (step.kind !== "form" || step.anchor !== "operation" || (step.days ?? 0) >= 0) return 0;
  return Math.max(0, (step.window ?? DEFAULT_WINDOW) + (step.days ?? 0));
}

/** The offset a step gets when it is first put on an anchor: before the operation, after discharge. */
const defaultDays = (anchor: Anchor) => (anchor === "discharge" ? DEFAULT_DAYS : -7);

const plural = (n: number, one: string) => `${n} ${one}${n === 1 ? "" : "s"}`;

/** The anchor as a clinician reads it. */
export function anchorWords(anchor: Anchor): string {
  return { baseline: "with the HQ", listing: "listing", poa: "the POA date", operation: "the operation", discharge: "discharge" }[anchor];
}

/** What the panel says about a step whose anchor date isn't known yet (S60 answers 3). */
export function waitsFor(anchor: Anchor): string {
  return { poa: "Waits for the POA date", operation: "Waits for the operation date", discharge: "Waits for discharge" }[
    anchor as "poa" | "operation" | "discharge"
  ] ?? "Waits";
}

/** A step's timing in words: "with the HQ", "14 days before the operation", "180 days after discharge". */
export function timeWords(anchor: Anchor, days = 0): string {
  if (anchor === "baseline") return anchorWords("baseline");
  if (days === 0) return `on the day of ${anchorWords(anchor)}`;
  if (days < 0) return `${plural(-days, "day")} before ${anchorWords(anchor)}`;
  return `${plural(days, "day")} after ${anchorWords(anchor)}`;
}

/** A questionnaire step's timing with its window: "180 days after discharge (open for 28 days)". */
export function formTimeWords(step: Step): string {
  const words = timeWords(step.anchor, step.days);
  if (!scheduled(step.anchor) || !step.window) return words;
  return `${words} (open for ${plural(step.window, "day")})`;
}

/**
 * The step in words, with the name of whatever it does: "EQ-5D-5L, 180 days after discharge (open
 * for 28 days)", "Getting fit for surgery, 7 days before the operation", "Nurse team: Ring the
 * patient, 2 days after discharge". nameOf gives a questionnaire's or a content item's name.
 */
export function stepWords(step: Step, nameOf: (step: Step) => string): string {
  if (step.kind === "task") return `${teamWords(step.team)}: ${step.title ?? ""}, ${timeWords(step.anchor, step.days)}`;
  if (step.kind === "message") return `${step.subject ?? "A message"}, ${timeWords(step.anchor, step.days)}`;
  if (step.kind === "hq") return `Send the HQ, ${timeWords(step.anchor, step.days)}`;
  if (step.kind === "information") return `${nameOf(step)}, ${timeWords(step.anchor, step.days)}`;
  return `${nameOf(step)}, ${formTimeWords(step)}`;
}

/** The team as a clinician reads it: "Nurse team", "Anaesthetist team", "Admin team". */
export const teamWords = (team?: string) => `${(team ?? "").charAt(0).toUpperCase()}${(team ?? "").slice(1)} team`;

/** What the step is, in words, for a heading: "Questionnaire", "Information", "Task". */
export const kindWords = (kind: StepKind) =>
  ({ form: "Questionnaire", information: "Information", task: "Task", message: "Message", hq: "The HQ" })[kind];

/** The steps in the order a pathway reads: anchor by anchor through time, earliest offset first. */
export function inOrder<T extends Step>(steps: T[]): T[] {
  return [...steps].sort((a, b) => ANCHORS.indexOf(a.anchor) - ANCHORS.indexOf(b.anchor) || (a.days ?? 0) - (b.days ?? 0));
}
