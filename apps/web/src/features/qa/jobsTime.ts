// Times on the scheduled-jobs page (/qa/jobs, S16). The date-and-time box's own helpers are in
// lib/localTime.ts.

/**
 * d rounded up to the next whole minute (unchanged if it's already whole). The box holds minutes
 * only, so "now + 2 days" written down would otherwise be up to a minute early, and miss a
 * reminder due two days after an invite sent seconds ago.
 */
export function ceilMinute(d: Date): Date {
  const out = new Date(d);
  if (out.getSeconds() || out.getMilliseconds()) out.setSeconds(60, 0);
  return out;
}

/** d moved on by whole calendar days, keeping its time of day. */
export function addDays(d: Date, days: number): Date {
  const out = new Date(d);
  out.setDate(out.getDate() + days);
  return out;
}

/** The timer's offset in minutes for days and hours ahead, or null outside 0 to 90 days (the API's limit). */
export function offsetMinutes(days: number, hours: number): number | null {
  if (!Number.isInteger(days) || !Number.isInteger(hours) || days < 0 || hours < 0) return null;
  const m = days * 24 * 60 + hours * 60;
  return m > 90 * 24 * 60 ? null : m;
}

/** "1 reminder", "2 reminders". */
const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

/** What one run did (POST /api/qa/jobs/run), as the summary it answers with. */
export type RunSummary = {
  asOf: string;
  jobs: number;
  reminders: number;
  notResponding: number;
  archived: number;
  /** S58: the pathway's questionnaires opened with their message, reminded, Missed and closed. */
  promsDue: number;
  promsReminders: number;
  promsMissed: number;
  promsClosed: number;
  /** S64 (EPI-06): what the retention and housekeeping runs deleted. */
  deleted: number;
  filesDeleted: number;
  patientsDeleted: number;
  orphanFiles: number;
  staleSessions: number;
  failed: number;
};

/**
 * A run in words. The PROMs follow-up and retention counts are said only when the run did some of
 * that work, so a run that opened four follow-ups no longer reads "0 reminders sent" and nothing
 * else (test report 1, "found while exploring" 5). `when` formats the moment.
 */
export function runWords(s: RunSummary, when: (iso: string) => string): string {
  const proms = [
    // "questionnaires", not "PROMs follow-ups": a pathway asks some of them before the operation,
    // so a count of follow-ups was wrong (S60 test report 1, F7).
    s.promsDue ? `${plural(s.promsDue, "questionnaire", "questionnaires")} asked for` : "",
    s.promsReminders ? `${plural(s.promsReminders, "questionnaire", "questionnaires")} reminded` : "",
    s.promsMissed ? `${s.promsMissed} missed` : "",
    s.promsClosed ? `${s.promsClosed} closed` : "",
  ].filter(Boolean);
  // S64: what the day's retention and housekeeping deleted. A deletion says what went with it in
  // brackets, because it can't be undone and the tester needs to see the record go too.
  const went = [
    s.filesDeleted ? plural(s.filesDeleted, "file", "files") : "",
    s.patientsDeleted ? plural(s.patientsDeleted, "patient record", "patient records") : "",
  ].filter(Boolean);
  const tidied = [
    s.deleted ? `${plural(s.deleted, "episode", "episodes")} deleted${went.length ? ` (${went.join(", ")})` : ""}` : "",
    s.orphanFiles ? `${plural(s.orphanFiles, "stored file", "stored files")} with no record removed` : "",
    s.staleSessions ? `${plural(s.staleSessions, "old staff session", "old staff sessions")} tidied` : "",
  ].filter(Boolean);
  return (
    `Ran ${plural(s.jobs, "job", "jobs")} as of ${when(s.asOf)}: ` +
    `${plural(s.reminders, "reminder", "reminders")} sent, ${s.notResponding} marked "not responding", ` +
    `${plural(s.archived, "episode", "episodes")} archived` +
    (proms.length ? `, ${proms.join(", ")}` : "") +
    (tidied.length ? `, ${tidied.join(", ")}` : "") +
    (s.failed ? `, ${s.failed} failed (see the API's log).` : ".")
  );
}

/**
 * Who runs the jobs by themselves (GET /api/qa/jobs `runner`): locally the API's timer (S16),
 * on AWS the jobs Lambda's schedule (S17), every intervalSeconds.
 */
export function whoRuns(runner: "timer" | "schedule", intervalSeconds: number): string {
  if (runner !== "schedule") return `the local server runs the jobs every ${intervalSeconds} seconds`;
  const minutes = Math.round(intervalSeconds / 60);
  return `a schedule on AWS runs the jobs every ${minutes === 1 ? "minute" : `${minutes} minutes`}`;
}
