// The episode's Pathway panel's words (S57's PROMs panel, widened in S60): each questionnaire's
// state, a baseline not yet completed (S57 answers 5: it never holds the episode up), the steps the
// hospital can't use (answers 3), and every step of the pathway with its own day or what it waits
// for (S60 answers 3). Its data is GET …/episodes/<id>/proms.
import { PROMS, fillMessage, stepWords, timeWords, waitsFor, type Anchor, type EpisodeStep, type PromsResult, type StepKind } from "@poised/clinical";

/**
 * A step of the episode's copy of its pathway, as the panel gets it: the step itself, plus what the
 * server worked out — the day it falls on at the hospital (null while it waits for an anchor date),
 * an information item's name and whether it's retired, and whether a task step has made its task.
 */
export type PanelStep = EpisodeStep & {
  kind: StepKind;
  anchor: Anchor;
  day: string | null;
  name?: string;
  retired?: boolean;
  /** A task step: its task has been made. A message step or the HQ step (S61): it has been sent. */
  done?: boolean;
  /** A message or the HQ was tried and nothing went: the General notes say why, and it is never
   * retried (S61 answers 2). */
  notSent?: boolean;
  /**
   * The day the message really went, at the hospital (YYYY-MM-DD). It isn't `day`: the job may run
   * late, staff may send the invite early, and `day` itself moves when the operation date is
   * edited (S61 test report 1, F1).
   */
  sentOn?: string | null;
};

/** One PROMs form, as the panel gets it. */
export type PanelForm = {
  id: string;
  instrument: string;
  name: string;
  /** Its time point: the step's anchor ("baseline" is asked with the HQ). */
  at: Anchor;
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
  /** S61 answers 5: which of the two switches is on at the hospital. With care pathways off the
   * card holds the questionnaire steps only; with PROMs off they say they aren't used here. */
  pathwayOn?: boolean;
  promsOn?: boolean;
  /** Every step of the pathway the episode copied, in time order (S60). */
  steps: PanelStep[];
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

/** A step's own name: an instrument's, a check-in's, or a content item's title from the server. */
export const stepName = (s: PanelStep) => {
  if (s.kind === "information") return s.name ?? "a video or leaflet";
  if (s.checkIn) return "a recovery check-in";
  return PROMS.find((p) => p.id === s.instrument)?.name ?? s.instrument ?? "";
};

/** What the patient's own message reads in place of the link: the URL itself says nothing useful. */
const linkWords = "the sign-in link";

/**
 * What a message step sent the patient, for the panel: the text message itself, so staff reading the
 * episode can see what the patient has (S61 answers 2), filled in as the patient reads it. "" for
 * any other kind.
 *
 * The placeholders are filled here (test report 1, "found while exploring" 1): the card showed
 * "Hello {{firstName}}, {{hospital}} has …", which is not what anybody was sent, while the editor's
 * own preview filled them in. The link is named rather than printed, because a sign-in URL on the
 * episode page tells a clinician nothing.
 */
export const messageText = (s: PanelStep, who: { firstName: string; hospital: string }) =>
  s.kind === "message" ? fillMessage(s.sms ?? "", { firstName: who.firstName, hospital: who.hospital, link: linkWords }) : "";

/**
 * The step in words for a list: what it is and when ("EQ-5D-5L, 180 days after discharge …").
 *
 * A message step's own words are its email subject, which takes the same placeholders as the text
 * message, so with the episode's own names it is filled in like messageText (test report 2, failure
 * 1: the grey line underneath read "Hospital A1 has …" while the title above it still read
 * "{{hospital}}: getting ready"). who is left out where only questionnaire steps are listed
 * (notUsedText, laterText), which never have a subject, and by the editor, where a trust is writing
 * the words themselves and must see them as they are.
 */
export const panelStepWords = (s: PanelStep, who?: { firstName: string; hospital: string }) =>
  stepWords(who && s.kind === "message" && s.subject
    ? { ...s, subject: fillMessage(s.subject, { firstName: who.firstName, hospital: who.hospital, link: linkWords }) }
    : s, (x) => stepName(x as PanelStep));

/**
 * When the step falls, for the Pathway list: the day at the hospital, or what it waits for. A step
 * the hospital can't use says so instead, because its day never comes (S57 answers 3), and a
 * questionnaire asked with the HQ says nothing: it isn't waiting for anything — it is in the
 * patient's HQ now, and the step's own words already say "with the HQ" (test report 1, F9).
 * dayOf formats the server's YYYY-MM-DD, which is the hospital's own day.
 */
export function stepWhen(s: PanelStep, dayOf: (ymd: string) => string): string {
  if (s.notAllowed) return "— not used at this hospital";
  if (s.anchor === "baseline") return "";
  if (!s.day) return `— ${waitsFor(s.anchor)}`;
  if (s.kind === "information") return `— shown from ${dayOf(s.day)}`;
  if (s.kind === "task" && s.done) return "— added";
  // S61: a message and the HQ's invite each happen once. "Not sent" is the one that needs a person:
  // the General notes say why, and nothing tries again. A step that has gone says the day it really
  // went (sentOn), not the day it was due: the job may run late, staff may send the invite early
  // with Send invite now, and the due day itself moves when the operation date is edited, so
  // "sent <due day>" named a day that could be in the future and changed afterwards (test report
  // 1, F1).
  if (s.kind === "message" || s.kind === "hq") {
    if (s.notSent) return `— ${dayOf(s.day)}, not sent`;
    if (s.done) return s.sentOn ? `— sent ${dayOf(s.sentOn)}` : "— sent";
    return `— ${dayOf(s.day)}`;
  }
  return `— ${dayOf(s.day)}`;
}

/** The questionnaire steps the hospital couldn't use, in one sentence; "" for none. */
export function notUsedText(steps: PanelStep[], hospital: string): string {
  const not = steps.filter((s) => s.notAllowed && s.kind === "form");
  return not.length ? `Not used at ${hospital}, which hasn't opted in: ${not.map((x) => panelStepWords(x)).join("; ")}.` : "";
}

/** The questionnaire steps it can use that are asked after discharge, in one sentence; "" for none. */
export function laterText(steps: PanelStep[]): string {
  const later = steps.filter((s) => !s.notAllowed && s.kind === "form" && s.anchor === "discharge");
  return later.length ? `After discharge: ${later.map((x) => panelStepWords(x)).join("; ")}.` : "";
}

/**
 * A follow-up's state in words for the panel's badge (S58): Not due before its day, then Due,
 * Started or Reminded, Not told while no message reached the patient (question 5), and Completed,
 * Missed, Opted out or Closed once it's over. A baseline keeps stateText's words.
 */
export function followupStateText(f: PanelForm, day: (iso: string) => string): string {
  if (f.at === "baseline") return stateText(f, day);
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
  return timeWords(f.at, f.days ?? 0);
}

/**
 * The follow-ups still waiting: not due yet, asked for, or started. Once they're all over there's
 * nothing to stop, so the panel and the patient's home don't offer it (test report 1, "found while
 * exploring" 3).
 */
export function waitingFollowUps(forms: PanelForm[]): PanelForm[] {
  return forms.filter((f) => f.at !== "baseline" && (f.state === "not_due" || f.state === "not_started" || f.state === "started"));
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
  if (f.at === "baseline") return "";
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

/**
 * The panel's banner while an episode's questionnaires are stopped (PRM-04): who stopped them, when
 * and why. It doesn't call them follow-ups — a pathway asks some before the operation, and the
 * button right under it says "Stop these questionnaires" (test report 2, "found while exploring" 2)
 * — and it still says "the patient" where no staff member is named, because either side can stop
 * them. day formats the server's timestamp; optedOut null is the patient with nothing recorded.
 */
export function stoppedBanner(optedOut: PromsPanelData["optedOut"], day: (iso: string) => string): string {
  const who = optedOut?.byName ?? "the patient";
  const when = optedOut?.at ? ` on ${day(optedOut.at)}` : "";
  const said = (optedOut?.reason ?? "").trim();
  // The reason is a clinician's own sentence, so it keeps its own ending rather than gaining a
  // second full stop.
  const why = said ? `: ${said}${/[.!?]$/.test(said) ? "" : "."}` : ".";
  return `Questionnaires stopped by ${who}${when}${why}`;
}
