import { afterEach, describe, expect, it } from "vitest";
import { formatDateTime } from "@/lib/format";
import { resetConfigForTests } from "@/lib/config";
import { acceptList, addedLine, checkFile, fileLabel, removedLine, sizeText, uploadBody, visibilityLabel, type FileRow, type FilesView } from "./files";

const view: FilesView = {
  files: [],
  maxSize: 25_000_000,
  types: [
    { label: "PDF", contentType: "application/pdf", extensions: [".pdf"] },
    { label: "JPG", contentType: "image/jpeg", extensions: [".jpg", ".jpeg"] },
    { label: "PNG", contentType: "image/png", extensions: [".png"] },
    { label: "HEIC", contentType: "image/heic", extensions: [".heic"] },
    { label: "DOC", contentType: "application/msword", extensions: [".doc"] },
    { label: "DOCX", contentType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document", extensions: [".docx"] },
  ],
};

const row = (over: Partial<FileRow> = {}): FileRow => ({
  id: "f1", name: "ECG.pdf", contentType: "application/pdf", size: 1_200_000, visibility: "hospital",
  createdAt: "2026-11-15T10:00:00Z", uploadedByName: "Cara Clinician", uploadedByPatient: false, enteredByName: null,
  visibilityChangedAt: null, visibilityChangedByName: null, removedAt: null, removedByName: null, removedByPatient: false, removedReason: null, ...over,
});

afterEach(() => resetConfigForTests());

describe("checkFile: what the panel says before anything is sent", () => {
  it("allows the listed types, by extension in any case, with the type to declare", () => {
    expect(checkFile("ECG.PDF", 10, view)).toEqual({ contentType: "application/pdf" });
    expect(checkFile("photo.jpeg", 10, view)).toEqual({ contentType: "image/jpeg" });
    expect(checkFile("IMG_0001.HEIC", 10, view)).toEqual({ contentType: "image/heic" });
    expect(checkFile("letter.docx", 25_000_000, view)).toEqual({
      contentType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
    });
  });
  it("refuses another type, too large and empty, in plain words", () => {
    expect(checkFile("setup.exe", 10, view)).toEqual({ error: "Only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added." });
    expect(checkFile("notes", 10, view)).toEqual({ error: "Only PDF, JPG, PNG, HEIC, DOC or DOCX files can be added." });
    expect(checkFile("scan.pdf", 26_000_000, view)).toEqual({ error: "The file is larger than 25 MB (this one is 26 MB). Make it smaller and try again." });
    expect(checkFile("scan.pdf", 0, view)).toEqual({ error: "The file is empty." });
  });
});

describe("sizeText", () => {
  it("counts as a Mac does (1 MB = 1,000,000 bytes), in the locale", () => {
    expect(sizeText(1)).toBe("1 byte");
    expect(sizeText(999)).toBe("999 bytes");
    expect(sizeText(1_500)).toBe("1.5 kB");
    expect(sizeText(350_000)).toBe("350 kB");
    expect(sizeText(1_200_000)).toBe("1.2 MB");
    expect(sizeText(25_000_000)).toBe("25 MB");
  });
});

describe("the list's lines", () => {
  it("says who added it and when", () => {
    expect(addedLine(row())).toBe(`1.2 MB · Added by Cara Clinician on ${formatDateTime("2026-11-15T10:00:00Z")}`);
    // S51 (FIL-05): the patient's own upload.
    expect(addedLine(row({ uploadedByName: null, uploadedByPatient: true }))).toBe(`1.2 MB · Uploaded by the patient on ${formatDateTime("2026-11-15T10:00:00Z")}`);
    // S52: added on the patient's behalf (Fill in for the patient's file question).
    expect(addedLine(row({ uploadedByName: null, uploadedByPatient: true, enteredByName: "Cara Clinician" })))
      .toBe(`1.2 MB · Uploaded by the patient (entered by Cara Clinician) on ${formatDateTime("2026-11-15T10:00:00Z")}`);
  });
  it("says who removed it, when and why", () => {
    expect(removedLine(row())).toBe("");
    expect(removedLine(row({ removedAt: "2026-11-15T11:00:00Z", removedByName: "Cara Clinician", removedReason: "Wrong patient" })))
      .toBe(`Removed by Cara Clinician on ${formatDateTime("2026-11-15T11:00:00Z")}: Wrong patient`);
    // S52: taken out of the patient's HQ answer, by the patient.
    expect(removedLine(row({ removedAt: "2026-11-15T11:00:00Z", removedByPatient: true, removedReason: "Taken out of the answer to “A photo”." })))
      .toBe(`Removed by the patient on ${formatDateTime("2026-11-15T11:00:00Z")}: Taken out of the answer to “A photo”.`);
  });
  it("names the visibility", () => {
    expect(visibilityLabel("hospital")).toBe("Hospital only");
    expect(visibilityLabel("shared")).toBe("Shared with the patient");
  });
  it("labels the patient's own upload as theirs, not as shared (S51)", () => {
    expect(fileLabel(row({ visibility: "shared" }))).toBe("Shared with the patient");
    expect(fileLabel(row({ visibility: "hospital" }))).toBe("Hospital only");
    expect(fileLabel(row({ visibility: "shared", uploadedByName: null, uploadedByPatient: true }))).toBe("Uploaded by the patient");
  });
});

describe("the upload", () => {
  it("sends the signed fields first and the file last, as S3 requires", () => {
    const file = new Blob(["%PDF-"], { type: "application/pdf" });
    const body = uploadBody({ key: "k", "Content-Type": "application/pdf", policy: "p" }, file);
    expect([...body.keys()]).toEqual(["key", "Content-Type", "policy", "file"]);
  });
  it("offers the listed extensions in the file picker", () => {
    expect(acceptList(view)).toBe(".pdf,.jpg,.jpeg,.png,.heic,.doc,.docx");
  });
});
