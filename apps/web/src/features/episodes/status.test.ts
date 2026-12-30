import { describe, expect, it } from "vitest";
import {
  asaRequirement, awaitingCheck, datesEditable, earlyAdmission, editButton, flagAddedBy, historyText, inviteWhenText, isAmberFlag, lockedText, pathwayCardOn, pickLabel, standingFlagNames, suggestionLines, historyWho, notResponding, pickOptions, statusRequest, triageAnswers, triageStamp, type StatusEvent, type StatusOption,
} from "./status";
import type { SuggestedAsa } from "@poised/clinical";
import { STATUS_LABELS, type EpisodeStatus } from "./types";

const onHold: StatusOption = { to: "on_hold", label: "On hold", move: "set", needsReason: false, needsDate: false };
const admit: StatusOption = { to: "admitted", label: "Admitted", move: "admit", needsReason: false, needsDate: true };
const cancel: StatusOption = { to: "cancelled", label: "Cancelled", move: "cancel", needsReason: true, needsDate: false };
const form = { reason: "", details: "", date: "" };

describe("pickOptions", () => {
  it("lists the picks, Admitted and Discharged, not cancel, re-open or archive (they have buttons)", () => {
    const reopen: StatusOption = { to: "ready_for_review", label: "Ready for review", move: "reopen", needsReason: true, needsDate: false };
    const archive: StatusOption = { to: "archived", label: "Archived", move: "archive", needsReason: false, needsDate: false };
    expect(pickOptions([reopen, onHold, admit, cancel, archive]).map((o) => o.to)).toEqual(["on_hold", "admitted"]);
  });
});

describe("statusRequest", () => {
  it("a pick, with an optional reason trimmed, and the revision", () => {
    expect(statusRequest({ ...form, kind: "pick", to: onHold }, 4)).toEqual({ path: "/status", body: { to: "on_hold", reason: "", revision: 4 } });
    expect(statusRequest({ ...form, kind: "pick", to: onHold, reason: " Bloods " }, 4)).toMatchObject({ body: { reason: "Bloods" } });
  });
  it("Admitted needs its date", () => {
    expect(statusRequest({ ...form, kind: "pick", to: admit }, 1)).toEqual({ error: "Enter the admission date as a date." });
    expect(statusRequest({ ...form, kind: "pick", to: admit, date: "2026-10-21" }, 1)).toEqual({
      path: "/status", body: { to: "admitted", reason: "", date: "2026-10-21", revision: 1 },
    });
  });
  it("cancel needs a reason from the list, and Other a sentence", () => {
    expect(statusRequest({ ...form, kind: "cancel" }, 2)).toEqual({ error: "Choose why the episode is cancelled." });
    expect(statusRequest({ ...form, kind: "cancel", reason: "other", details: "  " }, 2)).toEqual({ error: "Say why the episode is cancelled." });
    expect(statusRequest({ ...form, kind: "cancel", reason: "other", details: " Emigrated " }, 2)).toEqual({
      path: "/cancel", body: { reason: "other", details: "Emigrated", revision: 2 },
    });
    expect(statusRequest({ ...form, kind: "cancel", reason: "patient_withdrew" }, 2)).toMatchObject({ path: "/cancel" });
  });
  it("archive takes an optional reason; un-archive needs one (S22)", () => {
    expect(statusRequest({ ...form, kind: "archive" }, 5)).toEqual({ path: "/archive", body: { reason: "", revision: 5 } });
    expect(statusRequest({ ...form, kind: "archive", reason: " Duplicate " }, 5)).toEqual({ path: "/archive", body: { reason: "Duplicate", revision: 5 } });
    expect(statusRequest({ ...form, kind: "unarchive", reason: " " }, 6)).toEqual({ error: "Say why the episode is being un-archived." });
    expect(statusRequest({ ...form, kind: "unarchive", reason: "Mistake" }, 6)).toEqual({ path: "/unarchive", body: { reason: "Mistake", revision: 6 } });
  });
  it("re-open and undo need a reason", () => {
    expect(statusRequest({ ...form, kind: "reopen", reason: " " }, 3)).toEqual({ error: "Say why the HQ review is being re-opened." });
    expect(statusRequest({ ...form, kind: "undo" }, 3)).toEqual({ error: "Say why the status change is being undone." });
    expect(statusRequest({ ...form, kind: "undo", reason: "Mistake" }, 3)).toEqual({ path: "/undo", body: { reason: "Mistake", revision: 3 } });
  });
});

describe("the history", () => {
  const ev = (e: Partial<StatusEvent>): StatusEvent => ({
    id: "1", move: "set", fromStatus: "ready_for_poa", toStatus: "on_hold", reason: "", rule: null, undoneAt: null,
    createdAt: "2026-10-21T10:00:00Z", userName: "Cara Clinician", ...e,
  });
  it.each([
    [ev({}), "Ready for POA → On hold"],
    [ev({ move: "create", fromStatus: null, toStatus: "hq_not_complete" }), "Created: HQ not complete"],
    [ev({ move: "submit", fromStatus: "hq_not_complete", toStatus: "ready_for_review" }), "HQ sent: HQ not complete → Ready for review"],
    [ev({ move: "cancel", toStatus: "cancelled" }), "Cancelled: Ready for POA → Cancelled"],
    [ev({ move: "undo", fromStatus: "admitted", toStatus: "ready_for_admission" }), "Undone: Admitted → Ready for admission"],
    [ev({ move: "archive", fromStatus: "discharged", toStatus: "archived" }), "Archived: Discharged → Archived"],
    [ev({ move: "unarchive", fromStatus: "archived", toStatus: "discharged" }), "Un-archived: Archived → Discharged"],
    [ev({ move: "auto_triage", fromStatus: "ready_for_review", toStatus: "ready_for_admission" }), "Auto-triaged: Ready for review → Ready for admission"],
  ])("%#: %s", (e, want) => {
    expect(historyText(e, STATUS_LABELS)).toBe(want);
  });
  it("says who: the clinician, the patient, or the rule", () => {
    expect(historyWho(ev({}))).toBe("Cara Clinician");
    expect(historyWho(ev({ userName: null }))).toBe("Patient");
    expect(historyWho(ev({ userName: null, rule: "auto-triage" }))).toBe("Automatic (auto-triage)");
    expect(historyWho(ev({ userName: null, rule: "Auto-archive: 30 days after discharge" }))).toBe("Automatic (Auto-archive: 30 days after discharge)");
  });
});

// S27 (pending.md, S22): the flag is history once the episode is archived; S28: or cancelled.
describe("notResponding (the red badge)", () => {
  const at = "2026-10-01T10:00:00Z";
  it("while flagged and the HQ isn't sent, unless the episode is archived or cancelled", () => {
    expect(notResponding({ status: "hq_not_complete", notRespondingAt: at, patientSubmittedAt: null })).toBe(true);
    expect(notResponding({ status: "hq_not_complete", notRespondingAt: null, patientSubmittedAt: null })).toBe(false);
    expect(notResponding({ status: "ready_for_review", notRespondingAt: at, patientSubmittedAt: at })).toBe(false);
    expect(notResponding({ status: "archived", notRespondingAt: at, patientSubmittedAt: null })).toBe(false);
    expect(notResponding({ status: "cancelled", notRespondingAt: at, patientSubmittedAt: null })).toBe(false);
  });
});

// S42: an auto-triaged episode's stamp, and whether it waits for a clinician's Checked.
describe("auto-triage", () => {
  const triaged = { status: "ready_for_admission" as const, triageRule: "Low risk", triageSummary: "ASA II, no red or amber flags",
    triagedAt: "2026-10-27T10:00:00Z", triageCheckedAt: null };
  it("stamps each set with the rule's words while the auto-triage stands", () => {
    expect(triageStamp(triaged)).toBe("Auto-triaged (ASA II, no red or amber flags)");
    expect(triageStamp({ ...triaged, triageCheckedAt: "2026-10-27T11:00:00Z" })).toBe("Auto-triaged (ASA II, no red or amber flags)");
    expect(triageStamp({ ...triaged, triageRule: null, triageSummary: null, triagedAt: null })).toBeNull(); // never, or re-opened
  });
  it("waits for Checked until a clinician clicks it; never once cancelled or archived", () => {
    expect(awaitingCheck(triaged)).toBe(true);
    expect(awaitingCheck({ ...triaged, triageCheckedAt: "2026-10-27T11:00:00Z" })).toBe(false);
    expect(awaitingCheck({ ...triaged, triagedAt: null, triageRule: null, triageSummary: null })).toBe(false);
    expect(awaitingCheck({ ...triaged, status: "cancelled" })).toBe(false);
    expect(awaitingCheck({ ...triaged, status: "archived" })).toBe(false);
  });
});

// S43: the rules' requirement of the anaesthetist's ASA grade, their suggestions, and the status control's blocked move.
describe("asaRequirement", () => {
  it("is null when no rule requires the anaesthetist's grade", () => {
    expect(asaRequirement({ anaesthetistAsaRequiredBy: null, anaesthetistAsa: null })).toBeNull();
  });
  it("says what's needed while it's unmet", () => {
    expect(asaRequirement({ anaesthetistAsaRequiredBy: "High risk", anaesthetistAsa: null })).toEqual({
      met: false,
      text: "Ready for admission needs the anaesthetist's ASA grade first (the rule “High risk”).",
    });
  });
  it("says it's met once the grade is saved", () => {
    expect(asaRequirement({ anaesthetistAsaRequiredBy: "High risk", anaesthetistAsa: 3 })).toEqual({
      met: true,
      text: "The anaesthetist's ASA grade is added, as the rule “High risk” asks.",
    });
  });
});

describe("suggestionLines", () => {
  it("words each status the rules suggest, with its rule", () => {
    expect(suggestionLines([{ rule: "Fit", status: "ready_for_poa" }, { rule: "Wait", status: "on_hold" }])).toEqual([
      { text: "The HQ's rules suggest: Ready for POA", rule: "Fit" },
      { text: "The HQ's rules suggest: On hold", rule: "Wait" },
    ]);
    expect(suggestionLines([])).toEqual([]);
  });

  // S44a (Rahul, 27 Oct): until the episode reaches or passes the status; never once it's over.
  const poa = [{ rule: "Fit", status: "ready_for_poa" as const }];
  const ev = (toStatus: EpisodeStatus, undoneAt: string | null = null) => ({ toStatus, undoneAt });
  it("shows a suggestion until the episode reaches or passes it on the main path", () => {
    expect(suggestionLines(poa, { status: "ready_for_review" })).toHaveLength(1);
    expect(suggestionLines(poa, { status: "ready_for_poa" })).toEqual([]);
    expect(suggestionLines(poa, { status: "poa_complete" })).toEqual([]);
    expect(suggestionLines(poa, { status: "ready_for_admission" })).toEqual([]);
  });
  it("shows none once cancelled, archived, admitted or discharged", () => {
    for (const status of ["cancelled", "archived", "admitted", "discharged"] as const) {
      expect(suggestionLines(poa, { status }, [ev("ready_for_review")])).toEqual([]);
    }
  });
  it("uses the history for On hold and Not ready", () => {
    // On hold straight after the review: it never reached Ready for POA, so the suggestion stands.
    expect(suggestionLines(poa, { status: "on_hold" }, [ev("ready_for_review"), ev("on_hold")])).toHaveLength(1);
    // It was at Ready for POA (or past it) before going on hold.
    expect(suggestionLines(poa, { status: "on_hold" }, [ev("ready_for_review"), ev("ready_for_poa"), ev("on_hold")])).toEqual([]);
    expect(suggestionLines(poa, { status: "not_ready" }, [ev("ready_for_review"), ev("ready_for_admission"), ev("not_ready")])).toEqual([]);
    // A change undone doesn't count.
    expect(suggestionLines(poa, { status: "on_hold" }, [ev("ready_for_review"), ev("ready_for_poa", "2026-10-27T10:00:00Z"), ev("on_hold")])).toHaveLength(1);
    // A suggested On hold: shown until the episode has been on hold.
    const hold = [{ rule: "Wait", status: "on_hold" as const }];
    expect(suggestionLines(hold, { status: "ready_for_poa" }, [ev("ready_for_review"), ev("ready_for_poa")])).toHaveLength(1);
    expect(suggestionLines(hold, { status: "on_hold" }, [ev("on_hold")])).toEqual([]);
    expect(suggestionLines(hold, { status: "ready_for_poa" }, [ev("on_hold"), ev("ready_for_poa")])).toEqual([]);
  });
});

describe("pickLabel", () => {
  it("adds why a blocked move is refused for now", () => {
    const rfa: StatusOption = { to: "ready_for_admission", label: "Ready for admission", move: "set", needsReason: false, needsDate: false };
    expect(pickLabel(rfa)).toBe("Ready for admission");
    expect(pickLabel({ ...rfa, blocked: "Add the anaesthetist's ASA grade first." })).toBe("Ready for admission (add the anaesthetist's ASA grade first)");
  });
});

// Verification 1, finding 4: two rules may add the same flag; the header shows each standing name once.
describe("standingFlagNames", () => {
  const flag = (name: string, clearedAt: string | null = null) => ({ name, clearedAt });
  it("lists the standing flags' names, each once, in order", () => {
    expect(standingFlagNames([flag("Anaesthetic review"), flag("Airway", "2026-10-27T09:00:00Z"), flag("Anaesthetic review"), flag("Diabetes")]))
      .toEqual(["Anaesthetic review", "Diabetes"]);
    expect(standingFlagNames(undefined)).toEqual([]);
  });
});

// S61 answers 1: the invite waits for the pathway's "Send the HQ" step, and the page says when it
// goes — or what it is waiting for, where the anchor date isn't known yet.
describe("inviteWhenText", () => {
  const day = (ymd: string) => `[${ymd}]`;
  it("says the day the care pathway sends the invite", () => {
    expect(inviteWhenText({ day: "2027-03-03", when: "42 days before the operation", waits: "" }, day))
      .toBe("The care pathway sends the invite on [2027-03-03] (42 days before the operation).");
  });
  it("says what it waits for with no date yet", () => {
    expect(inviteWhenText({ day: null, when: "42 days before the operation", waits: "Waits for the operation date" }, day))
      .toBe("The care pathway sends the invite (42 days before the operation). Waits for the operation date.");
  });
  it("is nothing for an episode with no HQ step", () => {
    expect(inviteWhenText(null, day)).toBe("");
  });
});

// S61 answers 4: a care pathway's "not answered" flag is amber; a rule's is red.
describe("isAmberFlag", () => {
  it("is the flag that came from a pathway step", () => {
    expect(isAmberFlag({ pathwayStep: "s1" })).toBe(true);
    expect(isAmberFlag({ pathwayStep: null })).toBe(false);
    expect(isAmberFlag({})).toBe(false);
  });

  // Test report 1, F3: a step's flag has no rule, so the Flags card read `Added by the rule “”`.
  it("says who added the flag", () => {
    expect(flagAddedBy({ rule: "High risk" })).toBe("Added by the rule “High risk”");
    expect(flagAddedBy({ rule: null, pathwayStep: "s1" })).toBe("Added automatically from the care pathway");
  });
});

// Test report 1, F2: the Pathway card was re-fetched after a change of dates only where PROMs were
// on, so with care pathways on and PROMs off it kept the old dates until the page was reloaded.
describe("pathwayCardOn", () => {
  it("is on while either switch is", () => {
    expect(pathwayCardOn({ promsOn: true, pathwayOn: false })).toBe(true);
    expect(pathwayCardOn({ promsOn: false, pathwayOn: true })).toBe(true);
    expect(pathwayCardOn({ promsOn: false, pathwayOn: false })).toBe(false);
    expect(pathwayCardOn({})).toBe(false);
    expect(pathwayCardOn(null)).toBe(false);
  });
});

describe("what can still be changed (S62)", () => {
  it("lets the dates change until admission", () => {
    expect((["hq_not_complete", "ready_for_review", "ready_for_poa", "on_hold", "ready_for_admission"] as const).every(datesEditable)).toBe(true);
    expect((["admitted", "discharged", "cancelled", "archived"] as const).some(datesEditable)).toBe(false);
  });
  it("offers what can be changed, and nothing when neither can", () => {
    const at = "2026-12-01T09:00:00Z";
    expect(editButton({ status: "ready_for_review", reviewCompletedAt: null })).toBe("Edit procedure and dates");
    expect(editButton({ status: "ready_for_admission", reviewCompletedAt: at })).toBe("Edit dates");
    expect(editButton({ status: "discharged", reviewCompletedAt: null })).toBe("Edit procedure"); // auto-triaged
    expect(editButton({ status: "discharged", reviewCompletedAt: at })).toBe("");
    expect(editButton({ status: "cancelled", reviewCompletedAt: null })).toBe("");
  });
  it("never says an auto-triaged HQ was reviewed, and says who can re-open it", () => {
    expect(lockedText({ status: "ready_for_admission", reviewCompletedAt: null })).toBe(
      "This HQ was auto-triaged and no clinician has reviewed it. These answers can't be changed as it stands. A super clinician can re-open the review.");
    expect(lockedText({ status: "ready_for_poa", reviewCompletedAt: "2026-12-01T09:00:00Z" })).toBe(
      "The HQ review is complete, so these answers can't be changed. A super clinician can re-open the review.");
    expect(lockedText({ status: "discharged", reviewCompletedAt: "2026-12-01T09:00:00Z" })).toBe("The HQ review is complete, so these answers can't be changed.");
  });
});

describe("triageAnswers: what the patient answered, on the auto-triage card (S67)", () => {
  const asa = {
    grade: "III", emergency: false,
    reasons: [{ text: "Smoking: Smoker", questionId: "q_smokes" }, { text: "Heart failure (84114007) – moderate", questionId: "q_hf" }],
  } as unknown as SuggestedAsa;
  it("names the grade their answers give, and each reason", () => {
    expect(triageAnswers(asa)).toEqual({
      heading: "From the patient's own answers: Suggested ASA III.",
      lines: ["Smoking: Smoker", "Heart failure (84114007) – moderate"],
    });
  });
  it("says so plainly when no answer gives a grade", () => {
    expect(triageAnswers(undefined)).toEqual({ heading: "No answer of the patient's gives an ASA grade.", lines: [] });
  });
});

describe("earlyAdmission: admitting well before the planned date (S67)", () => {
  it("warns, with how many days, past a month", () => {
    expect(earlyAdmission("2027-01-04", "2027-03-03")).toBe("That is 58 days before the planned procedure date. Check the admission date.");
    expect(earlyAdmission("2027-01-04", "2027-02-04")).toBe("That is 31 days before the planned procedure date. Check the admission date.");
  });
  it("says nothing for a month or less, the day itself, or a date after it", () => {
    for (const planned of ["2027-02-03", "2027-01-04", "2026-12-01"]) {
      expect(earlyAdmission("2027-01-04", planned)).toBeNull();
    }
  });
  it("says nothing without both dates, or while one is half typed", () => {
    expect(earlyAdmission("2027-01-04", null)).toBeNull();
    expect(earlyAdmission("2027-01-04", "")).toBeNull();
    expect(earlyAdmission("", "2027-03-03")).toBeNull();
    expect(earlyAdmission("0202-01-0", "2027-03-03")).toBeNull();
  });
  it("reads the day out of a date that carries a time with it", () => {
    expect(earlyAdmission("2027-01-04", "2027-03-03T00:00:00Z"))
      .toBe("That is 58 days before the planned procedure date. Check the admission date.");
  });
});
