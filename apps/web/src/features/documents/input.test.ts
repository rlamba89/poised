import { afterEach, describe, expect, it } from "vitest";
import type { Reading } from "@poised/clinical";
import { resetConfigForTests } from "@/lib/config";
import { formatDateTime } from "@/lib/format";
import type { FileRow, FilesView } from "@/features/episodes/files";
import type { ObservationsView } from "@/features/episodes/observations";
import type { Task } from "@/features/episodes/tasks";
import type { Episode, EpisodeEvent } from "@/features/episodes/types";
import { assessmentRows, detailValues, fileItems, noteItems, observationTables, statusRows, taskItems } from "./input";

afterEach(() => resetConfigForTests());

const episode = {
  firstName: "Pat", lastName: "Example", hospitalNumber: "H1", nationalId: null, dateOfBirth: "1970-01-01", mobile: "", consultant: "Dr Who",
  procedure: "Hip replacement", plannedDate: null, poaDate: "2026-12-01", anaesthetic: "", status: "ready_for_poa", nurseAsa: 2, anaesthetistAsa: null,
  patientSubmittedAt: "2026-11-18T09:00:00Z",
} as unknown as Episode;

const reading = (over: Partial<Reading>): Reading => ({
  id: "r", entryId: over.entryId ?? over.id ?? "r", kind: "weight", value: 80, value2: null, unit: "kg", note: null, choice: null, valueDate: null,
  takenAt: "2026-11-10T09:00:00Z", enteredAt: "2026-11-10T09:00:00Z",
  enteredByName: "Cara Clinician", corrects: null, reason: null, supersededBy: null, errorAt: null, errorByName: null, errorReason: null, ...over,
} as Reading);

const view = (readings: Reading[]): ObservationsView => ({
  readings, maxNote: 20, ranges: {},
  boxes: [{ key: "vitals", label: "Vital signs", kinds: ["height", "weight", "bp"], onSummary: true }],
  kinds: [
    { key: "height", label: "Height", measures: ["height"], type: "number" },
    { key: "weight", label: "Weight", measures: ["weight"], type: "number" },
    { key: "bp", label: "Blood pressure", measures: ["systolic", "diastolic"], type: "number" },
  ],
  measures: [
    { key: "height", label: "Height", unit: "cm", decimals: 0 },
    { key: "weight", label: "Weight", unit: "kg", decimals: 1 },
    { key: "systolic", label: "Systolic", unit: "mmHg", decimals: 0 },
    { key: "diastolic", label: "Diastolic", unit: "mmHg", decimals: 0 },
  ],
});

describe("a document's lines", () => {
  it("patient details: every field as the POA Summary shows it, an empty one left empty", () => {
    const d = detailValues(episode, 27.1);
    expect(d).toMatchObject({ name: "Pat Example", hospitalNumber: "H1", nationalId: "", consultant: "Dr Who", procedure: "Hip replacement", plannedDate: "", reportedBmi: "27.1" });
    expect(d.poaDate).not.toBe("");
    expect(Number(d.age)).toBeGreaterThan(50);
    expect(detailValues(episode, undefined).reportedBmi).toBe("");
  });
  it("status and ASA: the status, the suggested ASA and both grades", () => {
    expect(statusRows(episode, undefined)).toEqual([
      { label: "Status", value: "Ready for POA" },
      { label: "Suggested ASA", value: "None: no answer gives an ASA grade" },
      { label: "Nurse ASA grade", value: "ASA II" },
      { label: "Anaesthetist ASA grade", value: "Not recorded" },
    ]);
    expect(statusRows(episode, { grade: "III", emergency: false, reasons: [{ text: "Angina" }, { text: "COPD" }] } as never)[1])
      .toEqual({ label: "Suggested ASA", value: "ASA III: Angina; COPD" });
  });
  it("status and ASA: no suggested ASA until the patient has sent their answers, as on the episode page (verification 1, F2)", () => {
    const unsent = { ...episode, patientSubmittedAt: null } as Episode;
    expect(statusRows(unsent, { grade: "III", emergency: false, reasons: [{ text: "Angina" }] } as never)[1])
      .toEqual({ label: "Suggested ASA", value: "Not yet: the patient hasn't sent their answers" });
  });
  // S73: each box as a table, a column per entry; an entry entered in error isn't one.
  it("clinical records: a table per box, the newest entries, with the hospital BMI", () => {
    const tables = observationTables(view([
      reading({ id: "w1", value: 80, takenAt: "2026-11-10T09:00:00Z" }),
      reading({ id: "w2", value: 82.5, takenAt: "2026-11-12T09:00:00Z" }),
      reading({ id: "w3", value: 99, takenAt: "2026-11-13T09:00:00Z", errorAt: "2026-11-13T10:00:00Z" }),
      reading({ id: "h1", kind: "height", value: 170, unit: "cm" }),
    ]), "", "male");
    expect(tables).toHaveLength(1);
    const [t] = tables ?? [];
    expect(t.name).toBe("Vital signs");
    expect(t.columns).toHaveLength(3); // Line, then the two entries that count
    expect(t.rows).toEqual([
      ["Height (cm)", "170", "\u2014"],
      ["Weight (kg)", "80.0", "82.5"],
      ["Hospital BMI", "\u2014", "28.5"],
    ]);
  });
  it("clinical records: none entered is an empty table; off is null; a failed load says so", () => {
    expect(observationTables(view([]), "", "male")?.map((t) => t.rows)).toEqual([[]]);
    expect(observationTables("off", "", "male")).toBeNull();
    expect(observationTables(null, "Boom", "male")).toEqual([{ key: "vitals", name: "Vital signs", columns: ["Line"], rows: [["Couldn't be loaded"]] }]);
  });
  it("assessments: each one's line; off is null", () => {
    expect(assessmentRows([{ name: "STOP-Bang", text: "5 (High risk)" }], true)).toEqual([{ label: "STOP-Bang", value: "5 (High risk)" }]);
    expect(assessmentRows([], true)).toEqual([]);
    expect(assessmentRows([], false)).toBeNull();
  });
  it("tasks: open ones first, each with its team, whether it's done and who did what", () => {
    const task = (over: Partial<Task>): Task => ({
      id: "t", title: "Book an ECG", team: "nurse", createdAt: "2026-11-10T09:00:00Z", createdByName: "Cara Clinician", createdByRule: null, fromProms: false,
      doneAt: null, doneByName: null, reopenedAt: null, reopenedByName: null, ...over,
    });
    const got = taskItems([task({ id: "a", title: "Done one", doneAt: "2026-11-11T09:00:00Z", doneByName: "Val Clinician" }), task({ id: "b" })]);
    expect(got.map((t) => t.text)).toEqual(["Book an ECG", "Done one"]);
    expect(got[0].detail).toBe(`Nurse · Open · Added by Cara Clinician on ${formatDateTime("2026-11-10T09:00:00Z")}`);
    expect(got[1].detail).toContain("Nurse · Done · ");
    expect(got[1].detail).toContain("Completed by Val Clinician");
  });
  it("general notes: who wrote each, as the POA Summary says it", () => {
    const ev = (over: Partial<EpisodeEvent>): EpisodeEvent => ({ id: "e", kind: "comment", text: "Prefers mornings", createdAt: "2026-11-10T09:00:00Z", userName: "Cara Clinician", automatic: false, ...over });
    expect(noteItems([ev({}), ev({ id: "2", userName: null }), ev({ id: "3", userName: null, automatic: true })]).map((n) => n.detail)).toEqual([
      `Cara Clinician on ${formatDateTime("2026-11-10T09:00:00Z")}`, `Patient on ${formatDateTime("2026-11-10T09:00:00Z")}`, `Automatic on ${formatDateTime("2026-11-10T09:00:00Z")}`,
    ]);
  });
  it("files: by name, without the removed ones; off is null", () => {
    const file = (over: Partial<FileRow>): FileRow => ({
      id: "f1", name: "ECG.pdf", contentType: "application/pdf", size: 1_200_000, visibility: "hospital", createdAt: "2026-11-15T10:00:00Z",
      uploadedByName: "Cara Clinician", uploadedByPatient: false, enteredByName: null, visibilityChangedAt: null, visibilityChangedByName: null,
      removedAt: null, removedByName: null, removedByPatient: false, removedReason: null, ...over,
    });
    const files: FilesView = { files: [file({}), file({ id: "f2", name: "Wrong.pdf", removedAt: "2026-11-16T10:00:00Z" })], types: [], maxSize: 1 };
    const got = fileItems(files, "");
    expect(got?.map((f) => f.text)).toEqual(["ECG.pdf"]);
    expect(got?.[0].detail).toContain("Hospital only · ");
    expect(got?.[0].detail).toContain("Added by Cara Clinician");
    const patients = fileItems({ ...files, files: [file({ uploadedByPatient: true, visibility: "shared", uploadedByName: null })] }, "");
    expect(patients?.[0].detail.match(/Uploaded by the patient/g)).toHaveLength(1);
    expect(fileItems("off", "")).toBeNull();
    expect(fileItems(null, "Boom")).toEqual([{ text: "The files couldn't be loaded.", detail: "" }]);
  });
});
