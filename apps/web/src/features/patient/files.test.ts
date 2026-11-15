import { describe, expect, it } from "vitest";
import { formatShortDate } from "@/lib/format";
import { checkChosen, patientFileLine, type PatientFile } from "./files";

// The patient's files on their home (S51; FIL-02).
const file = (over: Partial<PatientFile> = {}): PatientFile => ({
  id: "f1", name: "Fasting leaflet.pdf", contentType: "application/pdf", size: 120_000, sharedAt: "2026-11-15T10:00:00Z",
  uploadedByPatient: false, ...over,
});
const view = {
  types: [
    { label: "PDF", contentType: "application/pdf", extensions: [".pdf"] },
    { label: "JPG", contentType: "image/jpeg", extensions: [".jpg", ".jpeg"] },
    { label: "HEIC", contentType: "image/heic", extensions: [".heic"] },
  ],
  maxSize: 25_000_000,
};

describe("patientFileLine", () => {
  it("says who it's from, its size and the day it was shared", () => {
    expect(patientFileLine(file(), "Hospital A1")).toBe(`From Hospital A1 · 120 kB · ${formatShortDate("2026-11-15T10:00:00Z")}`);
  });
  it("says the patient's own upload is theirs", () => {
    expect(patientFileLine(file({ uploadedByPatient: true, size: 2_400_000 }), "Hospital A1")).toBe(
      `You added this · 2.4 MB · ${formatShortDate("2026-11-15T10:00:00Z")}`);
  });
});

describe("checkChosen", () => {
  it("takes a photo from an iPhone (HEIC) or an Android phone (JPG), whatever the case of its name", () => {
    expect(checkChosen("IMG_0042.HEIC", 3_000_000, view)).toEqual({ contentType: "image/heic" });
    expect(checkChosen("IMG_20261115_101500.jpg", 3_000_000, view)).toEqual({ contentType: "image/jpeg" });
    expect(checkChosen("image.jpeg", 3_000_000, view)).toEqual({ contentType: "image/jpeg" });
  });
  it("refuses another type, an empty file and one over the limit in plain words, naming the file", () => {
    expect(checkChosen("setup.exe", 10, view)).toEqual({ error: "setup.exe can't be sent: only PDF, JPG or HEIC files can be added." });
    expect(checkChosen("Scan.pdf", 0, view)).toEqual({ error: "Scan.pdf can't be sent: the file is empty." });
    expect(checkChosen("Scan.pdf", 26_000_000, view)).toEqual({
      error: "Scan.pdf can't be sent: the file is larger than 25 MB (this one is 26 MB). Make it smaller and try again.",
    });
  });
});
