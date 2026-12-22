import { describe, expect, it } from "vitest";
import {
  afterOperationWords,
  baselineTitle,
  comingNote,
  comingTitle,
  followupNote,
  followupTitle,
  stoppedNote,
  type HomeProm,
} from "./followups";

const prom = (p: Partial<HomeProm>): HomeProm => ({ id: "f", name: "EQ-5D-5L", state: "to_do", at: "discharge", days: 180, closesAt: null, lastDay: null, ...p });

describe("the patient's PROMs follow-ups (S58)", () => {
  it("says how long after the operation, in whole months, weeks or days", () => {
    expect(afterOperationWords(365)).toBe("1 year after your operation");
    expect(afterOperationWords(730)).toBe("2 years after your operation");
    expect(afterOperationWords(180)).toBe("6 months after your operation");
    expect(afterOperationWords(90)).toBe("3 months after your operation");
    expect(afterOperationWords(30)).toBe("1 month after your operation");
    expect(afterOperationWords(14)).toBe("2 weeks after your operation");
    expect(afterOperationWords(7)).toBe("1 week after your operation");
    expect(afterOperationWords(10)).toBe("10 days after your operation");
    expect(afterOperationWords(1)).toBe("1 day after your operation");
  });

  it("heads the group by its time point and how many are waiting", () => {
    expect(followupTitle([prom({})], afterOperationWords)).toBe("6 months after your operation: 1 short questionnaire");
    expect(followupTitle([prom({}), prom({ id: "g" })], afterOperationWords)).toBe("6 months after your operation: 2 short questionnaires");
    // Two time points at once: the heading says only how many.
    expect(followupTitle([prom({}), prom({ id: "g", days: 7 })], afterOperationWords)).toBe("2 short questionnaires about how you are");
    expect(followupTitle([], afterOperationWords)).toBe("");
  });

  // Test report 4, "found while exploring" 1: the card lists every follow-up, so the heading counts
  // every one of them (a pair with one already sent read "1 short questionnaire" over two rows),
  // and a baseline, which heads itself below, is never one of them.
  it("heads every follow-up listed, the sent ones too, and never a baseline", () => {
    expect(followupTitle([prom({ state: "sent" }), prom({ id: "g" })], afterOperationWords))
      .toBe("6 months after your operation: 2 short questionnaires");
    expect(followupTitle([prom({}), prom({ id: "b", at: "baseline", days: null })], afterOperationWords))
      .toBe("6 months after your operation: 1 short questionnaire");
    expect(followupTitle([prom({ id: "b", at: "baseline", days: null })], afterOperationWords)).toBe("");
    // S60: a questionnaire asked before the operation isn't a follow-up either, though it has days.
    expect(followupTitle([prom({ id: "c", at: "operation", days: -14 })], afterOperationWords)).toBe("");
  });

  // The last day is the hospital's own date, worked out by the server (verification 1, finding 5):
  // nothing here turns a closing moment into a day, so a patient abroad reads the same date.
  it("says the last day to answer, or why it's over", () => {
    const date = (ymd: string) => ymd;
    expect(followupNote(prom({ lastDay: "2027-08-05", closesAt: "2027-08-05T22:00:00Z" }), date)).toBe("Please answer by 2027-08-05.");
    expect(followupNote(prom({ lastDay: null }), date)).toBe("");
    expect(followupNote(prom({ state: "sent", lastDay: "2027-08-05" }), date)).toBe("");
    expect(followupNote(prom({ state: "missed" }), date)).toBe("The time for answering this has passed.");
    // Test report 2, "found while exploring" 3: the row's own badge says Stopped and the card's
    // one line under it explains it, so repeating the sentence per row said it twice; and once
    // the hospital has started them again, a row left over from the stop isn't "stopped" any more.
    expect(followupNote(prom({ state: "opted_out" }), date)).toBe("");
    expect(followupNote(prom({ state: "closed" }), date)).toBe("The hospital has closed this.");
  });

  // Verification 2, finding 3: a follow-up is only listed once the hospital has asked for it, so
  // between the discharge and the first due day the card would otherwise offer "Stop these
  // follow-up questionnaires" with nothing above it.
  it("says follow-ups are coming while none is listed yet", () => {
    expect(comingNote([], true)).toContain("after your operation");
    expect(comingNote([prom({ at: "baseline", days: null })], true)).toContain("after your operation"); // a baseline only
    expect(comingNote([], false)).toBe(""); // nothing waiting: nothing to say
    expect(comingNote([prom({})], true)).toBe(""); // one is listed, with its own heading
  });

  // Test report 7, "found while exploring" 2: a corrected discharge date can leave a follow-up
  // already answered on the card and the next one not asked for yet, so "one is listed" isn't the
  // test. The line is about a follow-up still waiting that the card can't list, so it goes on
  // saying one is coming until a listed follow-up is the patient's to answer now.
  it("still says one is coming when the ones listed are all over", () => {
    expect(comingNote([prom({ state: "sent" })], true)).toContain("after your operation");
    expect(comingNote([prom({ state: "missed" })], true)).toContain("after your operation");
    expect(comingNote([prom({ state: "sent" }), prom({ id: "g" })], true)).toBe(""); // one to answer now
    expect(comingNote([prom({ state: "in_progress" })], true)).toBe("");
    expect(comingNote([prom({ state: "sent" })], false)).toBe(""); // all over, none waiting
  });

  // Verification 4, finding 3: the questionnaires asked before the operation had the same heading
  // as the ones still to come, and the "we'll let you know when each one is ready" line sat right
  // under them, so a pair already answered read as if it were still coming.
  it("heads the questionnaires asked before the operation, and says so once they're answered", () => {
    const before = (p: Partial<HomeProm>) => prom({ at: "baseline", days: null, ...p });
    expect(baselineTitle([before({ state: "to_do" })])).toBe("One more short questionnaire");
    expect(baselineTitle([before({ state: "in_progress" }), before({ id: "g", state: "sent" })]))
      .toBe("One more short questionnaire");
    expect(baselineTitle([before({ state: "to_do" }), before({ id: "g", state: "to_do" })]))
      .toBe("2 more short questionnaires");
    expect(baselineTitle([before({ state: "sent" }), before({ id: "g", state: "sent" })]))
      .toBe("Questions you answered before your operation");
    // S62: one not answered in time isn't "one more" to do.
    expect(baselineTitle([before({ state: "sent" }), before({ id: "g", state: "missed" })])).toBe("Questionnaires before your operation");
    expect(baselineTitle([before({ state: "to_do" }), before({ id: "g", state: "missed" })])).toBe("One more short questionnaire");
    expect(baselineTitle([])).toBe("");
    expect(baselineTitle([prom({})])).toBe(""); // a follow-up heads itself
  });

  // Test report 6, "found while exploring" 1: staff stop an episode's follow-ups too, with their
  // own reason, so nothing the home says may tell the patient they asked for it. The card's own
  // line is the one that says they're stopped (a row says it with its badge, test report 2,
  // "found while exploring" 3), and it is true whoever stopped them.
  it("never tells the patient they asked for the stop", () => {
    const date = (ymd: string) => ymd;
    for (const words of [stoppedNote, followupNote(prom({ state: "opted_out" }), date)]) {
      expect(words).not.toMatch(/you(r|'ve| )? ?(asked|request)/i);
    }
    expect(stoppedNote).toMatch(/stopped/);
    expect(stoppedNote).toContain("contact the hospital");
  });

  it("heads the coming line with the time it is about", () => {
    expect(comingTitle).toBe("After your operation");
  });
});
