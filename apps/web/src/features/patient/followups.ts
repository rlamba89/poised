// The patient's PROMs follow-ups on their home (S58; PRM-03, PRM-04). A follow-up only appears
// once the hospital has asked for it (the job opened it on its due day), so these words are about
// something waiting now, not a plan: when it was asked for ("6 months after your operation"), the
// last day it can be answered, and, once it's over, why. It never names the instrument's time
// point in clinicians' words ("180 days after discharge").

/** One PROMs questionnaire on an episode's card, as GET /p/home gives it. */
export type HomeProm = {
  id: string;
  name: string;
  /** to_do, in_progress and sent are a baseline's too (S57); the rest are a follow-up's end (S58). */
  state: "to_do" | "in_progress" | "sent" | "missed" | "opted_out" | "closed";
  /**
   * Its time point: the pathway step's anchor (S60). "baseline" is asked with the HQ, "discharge"
   * is a recovery follow-up, and the others are before the operation.
   */
  at: "baseline" | "listing" | "poa" | "operation" | "discharge";
  /** Days from its anchor; null for a baseline. A recovery follow-up's are days after discharge. */
  days: number | null;
  /** When its window closes: the day after the last one it can be answered. */
  closesAt: string | null;
  /**
   * The last day it can be answered, as the hospital's own date (YYYY-MM-DD). The server works it
   * out: a window closes at the hospital's local midnight, so a browser elsewhere would read that
   * moment as another day (verification 1, finding 5). Null for a baseline.
   */
  lastDay: string | null;
};

/**
 * Whether the questionnaire is one of the follow-ups after the operation (S58): counted from
 * discharge. A pathway step before the operation (S60) has days too, so the days alone would read
 * as "14 days after your operation", which is the wrong way round.
 */
export const isFollowUp = (p: HomeProm) => p.at === "discharge";

/**
 * "6 months after your operation" from the days after discharge: whole years, else whole months
 * (of 30 days, as the plan counts them), else whole weeks, else days.
 */
export function afterOperationWords(days: number): string {
  const units: [number, string][] = [
    [365, "year"],
    [30, "month"],
    [7, "week"],
  ];
  for (const [size, unit] of units) {
    if (days % size === 0) return plural(days / size, unit);
  }
  return plural(days, "day");
}

const plural = (n: number, unit: string) => `${n} ${unit}${n === 1 ? "" : "s"} after your operation`;

/**
 * The heading over the follow-ups the card lists: their time point and how many, when they share
 * one ("6 months after your operation: 2 short questionnaires"), else just how many. "" for none.
 * It picks the follow-ups out of the episode's questionnaires itself, so the heading always counts
 * exactly the rows under it: counting only the ones still waiting read "1 short questionnaire"
 * over a pair with one already sent (test report 4, "found while exploring" 1).
 */
export function followupTitle(proms: HomeProm[], words: (days: number) => string): string {
  const after = proms.filter(isFollowUp);
  if (after.length === 0) return "";
  const many = `${after.length} short questionnaire${after.length === 1 ? "" : "s"}`;
  const days = after[0].days;
  if (days == null || after.some((p) => p.days !== days)) return `${many} about how you are`;
  return `${words(days)}: ${many}`;
}

/**
 * The line under one follow-up: the last day it can be answered while it's waiting, or why it's
 * over. "" for one already sent, and for a baseline (no last day). date formats the server's
 * YYYY-MM-DD, which is the hospital's own day wherever the patient reads it.
 */
export function followupNote(p: HomeProm, date: (ymd: string) => string): string {
  switch (p.state) {
    case "missed":
      return "The time for answering this has passed.";
    case "opted_out":
      // Nothing: the row's own badge reads Stopped, and stoppedNote under the card says the rest
      // once (test report 2, "found while exploring" 3 — the sentence was read twice over). It
      // would be wrong here anyway once the hospital has started them again, which leaves a row
      // whose own window closed while they were stopped.
      return "";
    case "closed":
      return "The hospital has closed this.";
    case "sent":
      return "";
  }
  if (!p.lastDay) return "";
  return `Please answer by ${date(p.lastDay)}.`;
}

/**
 * The heading over the questionnaires asked before the operation (S57's baselines). While one is
 * still waiting it says how many; once they are all sent it says plainly that they were asked
 * before the operation, because they used to share one heading with the follow-ups still to come
 * and sat right above "we'll let you know when each one is ready" (verification 4, finding 3).
 * "" for none, and a follow-up is never one of them: it heads itself.
 */
export function baselineTitle(proms: HomeProm[]): string {
  const before = proms.filter((p) => !isFollowUp(p));
  if (before.length === 0) return "";
  const waiting = before.filter((p) => p.state === "to_do" || p.state === "in_progress").length;
  if (waiting === 0) {
    // Some may have been missed or stopped (S60), so they weren't all answered (S62).
    return before.every((p) => p.state === "sent") ? "Questions you answered before your operation" : "Questionnaires before your operation";
  }
  return waiting === 1 ? "One more short questionnaire" : `${waiting} more short questionnaires`;
}

/**
 * The line in place of the Stop button once an episode's follow-ups are stopped. Either side can
 * stop them — the patient here, or staff on the episode with a reason (PRM-04) — and the home is
 * told only that they are stopped, so the words don't claim the patient asked for it (test report
 * 6, "found while exploring" 1). Only the hospital can start them again.
 */
export const stoppedNote =
  "These questionnaires have been stopped. If you change your mind, please contact the hospital.";

/** The heading over comingNote: it is about the time after the operation, not about now. */
export const comingTitle = "After your operation";

/**
 * The line that says follow-ups are coming, for the card with none for the patient to answer yet.
 * A follow-up only appears once the hospital has asked for it, so from the discharge until the
 * first due day the card would otherwise draw "Stop these follow-up questionnaires" on its own,
 * offering the patient a way to stop something nobody has told them about (verification 2,
 * finding 3). followUps is Go's promsFollowUps: a follow-up is still waiting, asked for or not.
 * "" once a listed follow-up is theirs to answer now, which heads itself, and when none is
 * waiting. A listed one that is over doesn't silence it (test report 7, "found while exploring"
 * 2): after a corrected discharge date the card can hold an answered follow-up with the next one
 * not asked for yet, and the patient was told nothing of it.
 */
export function comingNote(proms: HomeProm[], followUps: boolean): string {
  const toAnswer = (p: HomeProm) => isFollowUp(p) && (p.state === "to_do" || p.state === "in_progress");
  if (!followUps || proms.some(toAnswer)) return "";
  return "We'll ask you some short questions about how you are after your operation. We'll let you know when each one is ready.";
}
