import { describe, expect, it } from "vitest";
import { addDays, ceilMinute, offsetMinutes, runWords, whoRuns } from "./jobsTime";

describe("the jobs page's times", () => {
  it("rounds up to the next whole minute, so a preset is never early", () => {
    expect(ceilMinute(new Date(2026, 9, 15, 9, 5, 42, 10))).toEqual(new Date(2026, 9, 15, 9, 6));
    expect(ceilMinute(new Date(2026, 9, 15, 9, 59, 0, 1))).toEqual(new Date(2026, 9, 15, 10, 0));
    expect(ceilMinute(new Date(2026, 9, 15, 9, 5))).toEqual(new Date(2026, 9, 15, 9, 5));
  });
  it("adds whole days on the calendar", () => {
    const d = new Date(2026, 9, 13, 20, 30);
    expect(addDays(d, 2)).toEqual(new Date(2026, 9, 15, 20, 30));
    expect(d).toEqual(new Date(2026, 9, 13, 20, 30)); // unchanged
  });
  it("turns days and hours into minutes, refusing what the API would", () => {
    expect(offsetMinutes(2, 0)).toBe(2880);
    expect(offsetMinutes(0, 5)).toBe(300);
    expect(offsetMinutes(0, 0)).toBe(0);
    expect(offsetMinutes(-1, 0)).toBeNull();
    expect(offsetMinutes(1.5, 0)).toBeNull();
    expect(offsetMinutes(90, 1)).toBeNull(); // more than 90 days
    expect(offsetMinutes(90, 0)).toBe(129600);
  });
});

// What a run did (test report 1, "found while exploring" 5: the PROMs follow-up counts were
// missing, so a run that opened four follow-ups read "0 reminders sent").
describe("runWords", () => {
  const sum = { asOf: "2026-12-06T09:00:00Z", jobs: 2, reminders: 1, notResponding: 0, archived: 0, failed: 0,
    promsDue: 0, promsReminders: 0, promsMissed: 0, promsClosed: 0,
    deleted: 0, filesDeleted: 0, patientsDeleted: 0, orphanFiles: 0, staleSessions: 0 };
  const when = "6 Dec 2026, 09:00";
  it("says the HQ's own work, and nothing about PROMs when there was none", () => {
    expect(runWords(sum, () => when)).toBe('Ran 2 jobs as of 6 Dec 2026, 09:00: 1 reminder sent, 0 marked "not responding", 0 episodes archived.');
  });
  it("adds the PROMs follow-ups it asked for, reminded, missed and closed", () => {
    expect(runWords({ ...sum, promsDue: 4, promsMissed: 2 }, () => when)).toBe(
      'Ran 2 jobs as of 6 Dec 2026, 09:00: 1 reminder sent, 0 marked "not responding", 0 episodes archived, '
      + "4 questionnaires asked for, 2 missed.",
    );
    expect(runWords({ ...sum, promsReminders: 1, promsClosed: 3 }, () => when)).toBe(
      'Ran 2 jobs as of 6 Dec 2026, 09:00: 1 reminder sent, 0 marked "not responding", 0 episodes archived, '
      + "1 questionnaire reminded, 3 closed.",
    );
  });
  it("adds what the retention and housekeeping runs deleted, and nothing when they deleted nothing", () => {
    expect(runWords({ ...sum, deleted: 2, filesDeleted: 3, patientsDeleted: 1 }, () => when)).toBe(
      'Ran 2 jobs as of 6 Dec 2026, 09:00: 1 reminder sent, 0 marked "not responding", 0 episodes archived, '
      + "2 episodes deleted (3 files, 1 patient record).",
    );
    expect(runWords({ ...sum, deleted: 1 }, () => when)).toBe(
      'Ran 2 jobs as of 6 Dec 2026, 09:00: 1 reminder sent, 0 marked "not responding", 0 episodes archived, '
      + "1 episode deleted.",
    );
    expect(runWords({ ...sum, orphanFiles: 4, staleSessions: 7 }, () => when)).toBe(
      'Ran 2 jobs as of 6 Dec 2026, 09:00: 1 reminder sent, 0 marked "not responding", 0 episodes archived, '
      + "4 stored files with no record removed, 7 old staff sessions tidied.",
    );
  });
  it("says how many jobs failed", () => {
    expect(runWords({ ...sum, failed: 2 }, () => when)).toContain(", 2 failed (see the API's log).");
  });
});

// Who runs the jobs by themselves (S17): the local server's timer, or on AWS the jobs Lambda's schedule.
describe("whoRuns", () => {
  it("says the local timer, in seconds", () => {
    expect(whoRuns("timer", 60)).toBe("the local server runs the jobs every 60 seconds");
  });
  it("says AWS's schedule, in minutes", () => {
    expect(whoRuns("schedule", 900)).toBe("a schedule on AWS runs the jobs every 15 minutes");
    expect(whoRuns("schedule", 60)).toBe("a schedule on AWS runs the jobs every minute");
  });
});
