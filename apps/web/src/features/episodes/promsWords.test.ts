import { describe, expect, it } from "vitest";
import { baselineNote, baselineText, canFillIn, followupColor, followupDatesText, followupStateText, formTimeWords, laterText, notUsedText, stateText, waitingFollowUps, type PanelForm, type PanelLine } from "./promsWords";

const day = (iso: string) => iso.slice(0, 10);
const date = (ymd: string) => ymd;
const form = (f: Partial<PanelForm>): PanelForm => ({
  id: "f", instrument: "eq5d5l", name: "EQ-5D-5L", at: "baseline", days: null, state: "not_started",
  submittedAt: null, submittedByName: null, enteredByName: null, result: null, resultError: null,
  dueAt: null, closesAt: null, lastDay: null, openedAt: null, remindedAt: null, told: false, closedReason: null, ...f,
});

describe("the episode's PROMs panel (S57)", () => {
  it("says each form's state, and who sent it", () => {
    expect(stateText(form({}), day)).toBe("Not started");
    expect(stateText(form({ state: "started", enteredByName: "Cara Clinician" }), day)).toBe("Started (answers entered by Cara Clinician)");
    expect(stateText(form({ state: "completed", submittedAt: "2026-11-28T10:00:00Z" }), day)).toBe("Completed 2026-11-28 by the patient");
    expect(stateText(form({ state: "completed", submittedAt: "2026-11-28T10:00:00Z", submittedByName: "Cara Clinician" }), day))
      .toBe("Completed 2026-11-28 on the patient's behalf by Cara Clinician");
  });

  it("says the baseline isn't completed yet (S57 answers 5: it never holds the episode up)", () => {
    expect(baselineNote([form({ state: "completed" }), form({ name: "Oxford Hip Score", state: "started" })])).toBe("Baseline: not yet completed (Oxford Hip Score).");
    expect(baselineNote([form({ state: "completed" })])).toBe("");
    expect(baselineNote([])).toBe("");
  });

  // Test report 4, "found while exploring" 2: with no baseline on the episode the sentence headed
  // nothing, straight above "After discharge".
  it("says how the baseline is asked, and nothing when there's no baseline", () => {
    expect(baselineText([form({})], true)).toBe("Before the operation, asked with the HQ as its last sections.");
    expect(baselineText([form({})], false)).toBe("Before the operation, asked once the HQ is sent.");
    expect(baselineText([form({ at: "after_discharge", days: 180 })], true)).toBe("");
    expect(baselineText([], true)).toBe("");
  });

  it("names the lines the hospital can't use (answers 3), and those asked after discharge", () => {
    const lines: PanelLine[] = [
      { instrument: "eq5d5l", at: "baseline" },
      { instrument: "oxfordhip", at: "baseline", notAllowed: true },
      { instrument: "oxfordhip", at: "after_discharge", days: 180, window: 28, notAllowed: true },
      { instrument: "eq5d5l", at: "after_discharge", days: 180, window: 28 },
      { checkIn: "c1", at: "after_discharge", days: 7, window: 14 },
    ];
    expect(notUsedText(lines, "Hospital A2")).toBe(
      "Not used at Hospital A2, which hasn't opted in: Oxford Hip Score, before the operation; Oxford Hip Score, 180 days after discharge (open for 28 days).",
    );
    expect(laterText(lines)).toBe("After discharge: EQ-5D-5L, 180 days after discharge (open for 28 days); a recovery check-in, 7 days after discharge (open for 14 days).");
    expect(notUsedText([lines[0]], "Hospital A1")).toBe("");
    expect(laterText([lines[0]])).toBe("");
  });
});

const followUp = (f: Partial<PanelForm>): PanelForm => form({
  at: "after_discharge", days: 180, dueAt: "2027-07-09T00:00:00Z", closesAt: "2027-08-06T00:00:00Z", lastDay: "2027-08-05", ...f,
});

describe("the PROMs follow-ups on the panel (S58)", () => {
  it("says where each one has got to", () => {
    expect(followupStateText(followUp({ state: "not_due" }), day)).toBe("Not due");
    expect(followupStateText(followUp({ state: "not_started", openedAt: "2027-07-09T00:00:00Z", told: true }), day)).toBe("Due");
    expect(followupStateText(followUp({ state: "started", openedAt: "2027-07-09T00:00:00Z", told: true }), day)).toBe("Started");
    expect(followupStateText(followUp({ state: "not_started", openedAt: "2027-07-09T00:00:00Z", told: true, remindedAt: "2027-07-16T00:00:00Z" }), day)).toBe("Reminded");
    // Question 5: nothing reached the patient, so staff can ring.
    expect(followupStateText(followUp({ state: "not_started", openedAt: "2027-07-09T00:00:00Z" }), day)).toBe("Not told");
    expect(followupStateText(followUp({ state: "missed" }), day)).toBe("Missed");
    expect(followupStateText(followUp({ state: "opted_out" }), day)).toBe("Opted out");
    expect(followupStateText(followUp({ state: "closed" }), day)).toBe("Closed");
    expect(followupStateText(followUp({ state: "completed", submittedAt: "2027-07-20T09:00:00Z" }), day)).toBe("Completed 2027-07-20 by the patient");
  });

  // The last day is the hospital's own date from the server (verification 1, finding 5), so the
  // closing moment is never turned into a day here.
  it("says when: its window, when the patient was asked and reminded, and why it ended", () => {
    expect(followupDatesText(followUp({ state: "not_due" }), day, date)).toBe("Due 2027-07-09, open until 2027-08-05");
    expect(followupDatesText(followUp({ state: "not_started", openedAt: "2027-07-09T08:00:00Z", told: true }), day, date))
      .toBe("Asked 2027-07-09, open until 2027-08-05");
    expect(followupDatesText(followUp({ state: "not_started", openedAt: "2027-07-09T08:00:00Z", told: true, remindedAt: "2027-07-16T08:00:00Z" }), day, date))
      .toBe("Asked 2027-07-09, reminded 2027-07-16, open until 2027-08-05");
    expect(followupDatesText(followUp({ state: "missed", closedReason: "the window closed without an answer" }), day, date))
      .toBe("Missed: the window closed without an answer");
    expect(followupDatesText(followUp({ state: "not_due", lastDay: null }), day, date)).toBe("Due 2027-07-09");
    expect(followupDatesText(form({}), day, date)).toBe(""); // a baseline has no dates
  });

  // Verification 3's browser check: an answered follow-up still carried "open until …", which
  // reads as if it were still waiting. The window only matters while it can still be answered.
  it("drops the window once the follow-up is answered", () => {
    expect(followupDatesText(followUp({ state: "completed", openedAt: "2027-07-09T08:00:00Z", told: true,
      submittedAt: "2027-07-20T09:00:00Z" }), day, date)).toBe("Asked 2027-07-09");
  });

  // Test report 1, F-2: the row's own line says the window ("open until …"), so its time point
  // never repeats it — and never as "(open for 0 days)", which the form's data can't fill in.
  it("says each form's time point, without the window", () => {
    expect(formTimeWords(followUp({}))).toBe("180 days after discharge");
    expect(formTimeWords(followUp({ days: 1 }))).toBe("1 day after discharge");
    expect(formTimeWords(followUp({ days: null }))).toBe("0 days after discharge");
    expect(formTimeWords(form({}))).toBe("before the operation");
  });

  // Test report 1, "found while exploring" 3: nothing to stop once they're all over.
  it("counts the follow-ups still waiting", () => {
    expect(waitingFollowUps([followUp({ state: "not_due" }), followUp({ state: "missed" })])).toHaveLength(1);
    expect(waitingFollowUps([followUp({ state: "not_started" }), followUp({ state: "started" })])).toHaveLength(2);
    expect(waitingFollowUps([followUp({ state: "missed" }), followUp({ state: "opted_out" }), followUp({ state: "closed" }),
      followUp({ state: "completed" })])).toHaveLength(0);
    expect(waitingFollowUps([form({ state: "not_started" })])).toHaveLength(0); // a baseline isn't a follow-up
  });

  // Verification 6, finding 4: from the local midnight the window closes until the job marks the
  // form Missed, the panel offered "Fill in for the patient" and the server refused it (the same
  // check as the patient's own side). On a machine where nobody runs the jobs that is for ever.
  it("offers Fill in for the patient only while the form can still be answered", () => {
    const asked = { state: "not_started" as const, openedAt: "2027-07-09T08:00:00Z", told: true };
    const inside = new Date("2027-07-20T09:00:00Z");
    const after = new Date("2027-08-06T09:00:00Z"); // past closesAt, before the job has looked
    expect(canFillIn(followUp(asked), inside)).toBe(true);
    expect(canFillIn(followUp({ ...asked, state: "started" }), inside)).toBe(true);
    expect(canFillIn(followUp(asked), after)).toBe(false);
    expect(canFillIn(followUp({ ...asked, closesAt: null }), after)).toBe(true); // no window to close
    expect(canFillIn(followUp({ state: "not_due" }), inside)).toBe(false); // nobody has been asked yet
    expect(canFillIn(followUp({ ...asked, state: "missed" }), inside)).toBe(false);
    expect(canFillIn(followUp({ ...asked, state: "completed" }), inside)).toBe(false);
    expect(canFillIn(form({}), after)).toBe(true); // a baseline has no window and is always fillable
    expect(canFillIn(form({ state: "completed" }), inside)).toBe(false);
  });

  it("colours a follow-up that needs attention", () => {
    expect(followupColor("not_due")).toBe("gray");
    expect(followupColor("missed")).toBe("red");
    expect(followupColor("opted_out")).toBe("gray");
    expect(followupColor("completed")).toBe("green");
    expect(followupColor("not_started")).toBe("blue");
  });
});
