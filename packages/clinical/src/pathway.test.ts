import { describe, expect, it } from "vitest";
import {
  ANCHORS,
  DEFAULT_WINDOW,
  STEP_KINDS,
  beforeOperation,
  fillMessage,
  hqAnchors,
  newHqStep,
  newMessageStep,
  pastOperation,
  anchorWords,
  formTimeWords,
  inOrder,
  kindWords,
  newFormStep,
  newInfoStep,
  newTaskStep,
  scheduled,
  stepWords,
  teamWords,
  timeWords,
  waitsFor,
  withAnchor,
  withDays,
  type Step,
} from "./pathway";

// The care-pathway timeline (S60; PB-741): the steps a trust builds, and the words a clinician
// reads. Go checks the shape (apps/api/internal/pathway) and says the same words.

describe("a new step", () => {
  it("starts a questionnaire with the HQ, information before the operation and a task after discharge", () => {
    expect(newFormStep("eq5d5l")).toEqual({ kind: "form", anchor: "baseline", instrument: "eq5d5l" });
    expect(newInfoStep("c1")).toEqual({ kind: "information", anchor: "operation", days: -7, content: "c1" });
    expect(newTaskStep()).toEqual({ kind: "task", anchor: "discharge", days: 2, team: "nurse", title: "" });
  });
});

describe("withAnchor", () => {
  it("gives a questionnaire its days and window, and takes them away at the baseline", () => {
    const after = withAnchor(newFormStep("oxfordhip"), "discharge");
    expect(after).toEqual({ kind: "form", anchor: "discharge", instrument: "oxfordhip", days: 180, window: DEFAULT_WINDOW });
    expect(withAnchor({ ...after, days: 42, window: 14 }, "baseline")).toEqual({ kind: "form", anchor: "baseline", instrument: "oxfordhip" });
  });
  it("puts a step before an anchor that comes before the operation", () => {
    expect(withAnchor(newFormStep("eq5d5l"), "operation")).toEqual({
      kind: "form", anchor: "operation", instrument: "eq5d5l", days: -7, window: 7,
    });
  });
  it("never gives information or a task a window", () => {
    expect(withAnchor(newInfoStep("c1"), "discharge")).toEqual({ kind: "information", anchor: "discharge", days: -7, content: "c1" });
    expect(withAnchor(newTaskStep(), "poa").window).toBeUndefined();
  });
  it("keeps the days a step already has", () => {
    expect(withAnchor({ kind: "task", anchor: "discharge", days: 5, team: "nurse", title: "x" }, "operation").days).toBe(5);
  });
});

describe("the words", () => {
  it("says a time point either side of its anchor", () => {
    expect(timeWords("baseline")).toBe("with the HQ");
    expect(timeWords("operation", -14)).toBe("14 days before the operation");
    expect(timeWords("operation", -1)).toBe("1 day before the operation");
    expect(timeWords("operation", 0)).toBe("on the day of the operation");
    expect(timeWords("discharge", 180)).toBe("180 days after discharge");
    expect(timeWords("poa", -7)).toBe("7 days before the POA date");
    expect(timeWords("listing", 2)).toBe("2 days after listing");
  });
  it("adds a questionnaire's window", () => {
    expect(formTimeWords({ kind: "form", anchor: "discharge", days: 180, window: 28 })).toBe("180 days after discharge (open for 28 days)");
    expect(formTimeWords({ kind: "form", anchor: "baseline" })).toBe("with the HQ");
  });
  it("names a step", () => {
    const nameOf = (s: Step) => (s.kind === "information" ? "Getting fit for surgery" : "EQ-5D-5L");
    expect(stepWords({ kind: "form", anchor: "discharge", days: 180, window: 28, instrument: "eq5d5l" }, nameOf)).toBe(
      "EQ-5D-5L, 180 days after discharge (open for 28 days)",
    );
    expect(stepWords({ kind: "information", anchor: "operation", days: -7, content: "c1" }, nameOf)).toBe(
      "Getting fit for surgery, 7 days before the operation",
    );
    expect(stepWords({ kind: "task", anchor: "discharge", days: 2, team: "nurse", title: "Ring the patient" }, nameOf)).toBe(
      "Nurse team: Ring the patient, 2 days after discharge",
    );
  });
  it("says what waits for a date that isn't known yet", () => {
    expect(waitsFor("operation")).toBe("Waits for the operation date");
    expect(waitsFor("discharge")).toBe("Waits for discharge");
    expect(waitsFor("listing")).toBe("Waits");
  });
  it("names the anchors, the teams and the kinds", () => {
    expect(ANCHORS.map(anchorWords)).toEqual(["with the HQ", "listing", "the POA date", "the operation", "discharge"]);
    expect(teamWords("anaesthetist")).toBe("Anaesthetist team");
    expect(kindWords("information")).toBe("Information");
  });
});

describe("inOrder", () => {
  it("reads forwards through time, anchor by anchor", () => {
    const steps: Step[] = [
      { kind: "form", anchor: "discharge", days: 180, window: 28, instrument: "eq5d5l" },
      { kind: "task", anchor: "discharge", days: 2, team: "nurse", title: "Ring" },
      { kind: "information", anchor: "operation", days: -7, content: "c1" },
      { kind: "form", anchor: "baseline", instrument: "eq5d5l" },
      { kind: "form", anchor: "operation", days: -14, window: 14, instrument: "oxfordhip" },
    ];
    expect(inOrder(steps).map((s) => timeWords(s.anchor, s.days))).toEqual([
      "with the HQ",
      "14 days before the operation",
      "7 days before the operation",
      "2 days after discharge",
      "180 days after discharge",
    ]);
  });
});

describe("scheduled", () => {
  it("is every anchor but the baseline", () => {
    expect(ANCHORS.filter(scheduled)).toEqual(["listing", "poa", "operation", "discharge"]);
  });
});

// --- S61: the message and HQ kinds, and "flag if not answered" ---

describe("the new kinds (S61)", () => {
  it("names each kind as a clinician reads it", () => {
    expect(STEP_KINDS.map(kindWords)).toEqual(["Questionnaire", "Information", "Task", "Message", "The HQ"]);
  });

  it("reads a message step by its subject and the HQ step by what it does", () => {
    const message = newMessageStep();
    expect(stepWords(message, () => "")).toBe("A message from {{hospital}}, 14 days before the operation");
    expect(stepWords(newHqStep(), () => "")).toBe("Send the HQ, 42 days before the operation");
  });

  // S62: the old default ("A message from Hospital A1:" and a link) saved as it was and told the
  // patient nothing. Go refuses an empty text or email, so the author has to write them.
  it("leaves a new message's text and email for the author to write", () => {
    const step = newMessageStep();
    expect(step.subject).toContain("{{hospital}}");
    expect([step.sms, step.email]).toEqual(["", ""]);
  });

  it("fills a preview's placeholders from made-up names", () => {
    const filled = fillMessage("Hello {{firstName}}, {{hospital}}: {{link}}",
      { firstName: "Pat", hospital: "Hospital A1", link: "https://example.test/signin" });
    expect(filled).toBe("Hello Pat, Hospital A1: https://example.test/signin");
    // A placeholder nothing is given for comes out empty, not as itself.
    expect(fillMessage("Hi {{firstName}}", {})).toBe("Hi ");
  });

  it("offers the HQ step only the anchors before the operation", () => {
    expect(hqAnchors()).toEqual(["listing", "poa", "operation"]);
  });
});

describe("beforeOperation", () => {
  it("is listing, the POA date and the operation with a negative offset", () => {
    expect(beforeOperation("listing", 30)).toBe(true);
    expect(beforeOperation("poa", -7)).toBe(true);
    expect(beforeOperation("operation", -14)).toBe(true);
    expect(beforeOperation("operation", 0)).toBe(false);
    expect(beforeOperation("discharge", 180)).toBe(false);
    expect(beforeOperation("baseline")).toBe(false);
  });

  it("drops a questionnaire's flag when it moves past the operation", () => {
    const flagged: Step = { kind: "form", anchor: "operation", days: -14, window: 14, instrument: "eq5d5l", flagIfMissed: true };
    expect(withAnchor(flagged, "poa").flagIfMissed).toBe(true);
    expect(withAnchor(flagged, "discharge").flagIfMissed).toBeUndefined();
  });

  // Verification 1: the Days box dropped the tick nowhere, so a step flagged at the operation, -20
  // kept its flag at +20, where the checkbox is no longer drawn and only Go's refusal says so.
  it("drops a questionnaire's flag when its offset moves past the operation", () => {
    const flagged: Step = { kind: "form", anchor: "operation", days: -20, window: 14, instrument: "eq5d5l", flagIfMissed: true };
    expect(withDays(flagged, -5).flagIfMissed).toBe(true);
    expect(withDays(flagged, 20).flagIfMissed).toBeUndefined();
    expect(withDays(flagged, 0).flagIfMissed).toBeUndefined();
    expect(withDays(flagged, 20).days).toBe(20);
  });

  it("keeps every other step's own fields when its offset moves", () => {
    const info: Step = { kind: "information", anchor: "operation", days: -7, content: "c1" };
    expect(withDays(info, 3)).toEqual({ kind: "information", anchor: "operation", days: 3, content: "c1" });
    const task: Step = { kind: "task", anchor: "listing", days: 2, team: "nurse", title: "Ring the patient" };
    expect(withDays(task, 40)).toEqual({ ...task, days: 40 });
  });
});

// S62: a questionnaire 7 days before the operation stayed open for 28, so its "not answered" flag
// came three weeks after the operation.
describe("a questionnaire's window before the operation (S62)", () => {
  const step: Step = { kind: "form", anchor: "discharge", days: 180, window: 28, instrument: "eq5d5l" };
  it("ends by the operation when a step is moved there, and is left alone when it already does", () => {
    expect(withAnchor({ ...step, days: -10 }, "operation").window).toBe(10);
    expect(withAnchor({ ...step, days: -60 }, "operation").window).toBe(28);
    expect(withAnchor({ ...step, days: 14 }, "operation").window).toBe(28); // after it: nothing to end by
  });
  it("says when it runs past the operation", () => {
    expect(pastOperation({ ...step, anchor: "operation", days: -7, window: 28 })).toBe(21);
    expect(pastOperation({ ...step, anchor: "operation", days: -7, window: 7 })).toBe(0);
    expect(pastOperation({ ...step, anchor: "operation", days: 7 })).toBe(0);
    expect(pastOperation(step)).toBe(0);
    expect(pastOperation({ kind: "task", anchor: "operation", days: -7 })).toBe(0);
  });
});
