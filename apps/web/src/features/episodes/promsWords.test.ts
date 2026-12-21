import { describe, expect, it } from "vitest";
import { baselineNote, baselineText, canFillIn, stoppedBanner, followupColor, followupDatesText, followupStateText, formTimeWords, laterText, messageText, notUsedText, panelStepWords, stateText, stepWhen, waitingFollowUps, type PanelForm, type PanelStep } from "./promsWords";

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
    expect(baselineText([form({ at: "discharge", days: 180 })], true)).toBe("");
    expect(baselineText([], true)).toBe("");
  });

  it("names the steps the hospital can't use (answers 3), and those asked after discharge", () => {
    const steps: PanelStep[] = [
      { kind: "form", instrument: "eq5d5l", anchor: "baseline", day: null },
      { kind: "form", instrument: "oxfordhip", anchor: "baseline", notAllowed: true, day: null },
      { kind: "form", instrument: "oxfordhip", anchor: "discharge", days: 180, window: 28, notAllowed: true, day: null },
      { kind: "form", instrument: "eq5d5l", anchor: "discharge", days: 180, window: 28, day: null },
      { kind: "form", checkIn: "c1", anchor: "discharge", days: 7, window: 14, day: null },
      { kind: "information", content: "v1", name: "Getting fit for surgery", anchor: "operation", days: -7, day: "2027-03-01" },
    ];
    expect(notUsedText(steps, "Hospital A2")).toBe(
      "Not used at Hospital A2, which hasn't opted in: Oxford Hip Score, with the HQ; Oxford Hip Score, 180 days after discharge (open for 28 days).",
    );
    expect(laterText(steps)).toBe("After discharge: EQ-5D-5L, 180 days after discharge (open for 28 days); a recovery check-in, 7 days after discharge (open for 14 days).");
    expect(notUsedText([steps[0]], "Hospital A1")).toBe("");
    expect(laterText([steps[0]])).toBe("");
  });

  // Test report 1, F9: a questionnaire asked with the HQ was listed as "— Waits", which reads as a
  // fourth state beside "Waits for discharge"; it is in the patient's HQ now and waits for nothing.
  it("says when each step falls, and nothing for one asked with the HQ", () => {
    const step = (s: Partial<PanelStep>): PanelStep => ({ kind: "form", instrument: "eq5d5l", anchor: "discharge", days: 180, day: null, ...s });
    expect(stepWhen(step({ anchor: "baseline", days: undefined }), date)).toBe("");
    expect(stepWhen(step({}), date)).toBe("— Waits for discharge");
    expect(stepWhen(step({ anchor: "operation", days: -14 }), date)).toBe("— Waits for the operation date");
    expect(stepWhen(step({ day: "2027-03-01" }), date)).toBe("— 2027-03-01");
    expect(stepWhen(step({ notAllowed: true, day: "2027-03-01" }), date)).toBe("— not used at this hospital");
    expect(stepWhen(step({ kind: "information", content: "v1", anchor: "operation", days: -7, day: "2027-03-01" }), date))
      .toBe("— shown from 2027-03-01");
    expect(stepWhen(step({ kind: "task", team: "nurse", title: "Ring", days: 2, day: "2027-03-01" }), date)).toBe("— 2027-03-01");
    expect(stepWhen(step({ kind: "task", team: "nurse", title: "Ring", days: 2, day: "2027-03-01", done: true }), date)).toBe("— added");
  });

  // S61: a message and the HQ's invite each happen once, and the panel says which have.
  it("says whether a message and the HQ's invite have gone", () => {
    const step = (s: Partial<PanelStep>): PanelStep =>
      ({ kind: "message", anchor: "operation", days: -14, day: "2027-03-01", sms: "Hello {{firstName}}", ...s }) as PanelStep;
    expect(stepWhen(step({}), date)).toBe("— 2027-03-01");
    expect(stepWhen(step({ notSent: true }), date)).toBe("— 2027-03-01, not sent");
    expect(stepWhen(step({ day: null }), date)).toBe("— Waits for the operation date");
    expect(panelStepWords(step({ subject: "Getting ready" }))).toBe("Getting ready, 14 days before the operation");
    expect(panelStepWords(step({ kind: "hq", sms: undefined }))).toBe("Send the HQ, 14 days before the operation");
  });

  // Test report 1, F1: the card said "sent <the step's own day>", which for an invite sent today
  // by Send invite now was a date seven weeks in the future — and it moved again when the
  // operation date was edited. It says the day the message really went.
  it("says the day a message or the invite really went, not the day it was due", () => {
    const step = (s: Partial<PanelStep>): PanelStep =>
      ({ kind: "message", anchor: "operation", days: -14, day: "2027-03-01", sms: "Hello", ...s }) as PanelStep;
    expect(stepWhen(step({ done: true, sentOn: "2026-12-21" }), date)).toBe("— sent 2026-12-21");
    expect(stepWhen(step({ kind: "hq", sms: undefined, done: true, sentOn: "2026-12-21" }), date)).toBe("— sent 2026-12-21");
    // Nothing to show the day by: it still says it has gone, never the day it was due.
    expect(stepWhen(step({ done: true }), date)).toBe("— sent");
    expect(stepWhen(step({ done: true, sentOn: null }), date)).toBe("— sent");
  });

  // Test report 1, "found while exploring" 1: the card showed the words with their placeholders,
  // which is not what the patient was sent; the editor's own preview filled them in.
  it("fills a message step's placeholders in, and names the link", () => {
    const step = (s: Partial<PanelStep>): PanelStep =>
      ({ kind: "message", anchor: "operation", days: -14, day: "2027-03-01", ...s }) as PanelStep;
    const who = { firstName: "Pat61", hospital: "Hospital A1" };
    expect(messageText(step({ sms: "Hello {{firstName}}, {{hospital}} has a video: {{link}}" }), who))
      .toBe("Hello Pat61, Hospital A1 has a video: the sign-in link");
    expect(messageText(step({ sms: "No placeholders here" }), who)).toBe("No placeholders here");
    expect(messageText(step({ kind: "hq", sms: undefined }), who)).toBe("");
  });

  // Test report 2, failure 1: the grey line underneath was filled in, but the step's own title —
  // which is the email's subject, and takes the same placeholders — still read
  // "{{hospital}}: getting ready", so one raw placeholder was left on the card beside a filled one.
  it("fills the placeholders in a message step's title too", () => {
    const step = (s: Partial<PanelStep>): PanelStep =>
      ({ kind: "message", anchor: "operation", days: -14, day: "2027-03-01", sms: "Hi", ...s }) as PanelStep;
    const who = { firstName: "Pat62", hospital: "Hospital A1" };
    expect(panelStepWords(step({ subject: "{{hospital}}: getting ready" }), who))
      .toBe("Hospital A1: getting ready, 14 days before the operation");
    expect(panelStepWords(step({ subject: "{{firstName}}, your sign-in: {{link}}" }), who))
      .toBe("Pat62, your sign-in: the sign-in link, 14 days before the operation");
    // Every other kind is untouched, and a message with no subject keeps its fallback.
    expect(panelStepWords(step({ subject: undefined }), who)).toBe("A message, 14 days before the operation");
    expect(panelStepWords(step({ kind: "hq", sms: undefined }), who)).toBe("Send the HQ, 14 days before the operation");
  });

  // S61 answers 5: with care pathways off the card holds the questionnaire steps only, so the "not
  // used here" sentence is about questionnaires, never a message or a task.
  it("names only questionnaires as not used at the hospital", () => {
    const steps: PanelStep[] = [
      { kind: "message", anchor: "operation", days: -14, day: null, notAllowed: true, subject: "Hi" } as PanelStep,
      { kind: "form", instrument: "eq5d5l", anchor: "discharge", days: 180, window: 28, day: null, notAllowed: true },
    ];
    expect(notUsedText(steps, "Hospital A1")).toBe(
      "Not used at Hospital A1, which hasn't opted in: EQ-5D-5L, 180 days after discharge (open for 28 days).",
    );
  });
});

const followUp = (f: Partial<PanelForm>): PanelForm => form({
  at: "discharge", days: 180, dueAt: "2027-07-09T00:00:00Z", closesAt: "2027-08-06T00:00:00Z", lastDay: "2027-08-05", ...f,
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
    expect(formTimeWords(followUp({ days: null }))).toBe("on the day of discharge");
    expect(formTimeWords(form({}))).toBe("before the operation");
    // S60: a questionnaire can now be asked from any anchor, either side of it.
    expect(formTimeWords(followUp({ at: "operation", days: -14 }))).toBe("14 days before the operation");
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

  // Test report 2, "found while exploring" 2: the banner called them "Follow-up questionnaires"
  // right above a button that says "Stop these questionnaires", on an episode whose only dated
  // questionnaire was 14 days before the operation. The words name no point in the care, like the
  // messages and the closed reasons, and still say who stopped them, when and why.
  it("says who stopped an episode's questionnaires, without calling them follow-ups", () => {
    expect(stoppedBanner({ at: "2026-12-15T09:00:00Z", reason: "", byName: null }, day))
      .toBe("Questionnaires stopped by the patient on 2026-12-15.");
    expect(stoppedBanner({ at: "2026-12-15T09:00:00Z", reason: "They asked us to.", byName: "Cara Clinician" }, day))
      .toBe("Questionnaires stopped by Cara Clinician on 2026-12-15: They asked us to.");
    expect(stoppedBanner({ at: "", reason: "they asked", byName: "Cara Clinician" }, day))
      .toBe("Questionnaires stopped by Cara Clinician: they asked.");
    expect(stoppedBanner(null, day)).toBe("Questionnaires stopped by the patient.");
    expect(stoppedBanner(null, day)).not.toMatch(/follow-up/i);
  });

  it("colours a follow-up that needs attention", () => {
    expect(followupColor("not_due")).toBe("gray");
    expect(followupColor("missed")).toBe("red");
    expect(followupColor("opted_out")).toBe("gray");
    expect(followupColor("completed")).toBe("green");
    expect(followupColor("not_started")).toBe("blue");
  });
});
