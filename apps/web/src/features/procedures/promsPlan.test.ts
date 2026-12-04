import { describe, expect, it } from "vitest";
import type { PromsPageData } from "@/features/proms/proms";
import { lineFrom, lineName, lineValue, notAt, questionnaireChoices } from "./promsPlan";

const data: PromsPageData = {
  hospitals: [
    { id: "a1", name: "Hospital A1", promsOn: true },
    { id: "a2", name: "Hospital A2", promsOn: true },
    { id: "a3", name: "Hospital A3", promsOn: false },
  ],
  instruments: [
    { id: "eq5d5l", name: "EQ-5D-5L", owner: "", licence: "", source: "",
      hospitals: [{ id: "a1", allowed: true, licence: null }, { id: "a2", allowed: true, licence: null }, { id: "a3", allowed: false, licence: null }] },
    { id: "oxfordhip", name: "Oxford Hip Score", owner: "", licence: "", source: "",
      hospitals: [{ id: "a1", allowed: true, licence: null }, { id: "a2", allowed: false, licence: null }, { id: "a3", allowed: false, licence: null }] },
  ],
  checkIns: [
    { id: "c1", name: "Wound check", hospitalId: null, versionNo: 1, status: "published" },
    { id: "c2", name: "Draft check", hospitalId: null, versionNo: 1, status: "draft" },
    { id: "c3", name: "Changing check", hospitalId: null, versionNo: 2, status: "draft" },
  ],
};

describe("the procedure's PROMs plan editor (S57)", () => {
  it("offers the instruments, then the check-ins with a published version", () => {
    expect(questionnaireChoices(data).map((c) => c.label)).toEqual(["EQ-5D-5L", "Oxford Hip Score", "Check-in: Wound check", "Check-in: Changing check"]);
  });

  it("reads and writes a line's questionnaire, keeping its time point", () => {
    expect(lineValue({ instrument: "eq5d5l", at: "baseline" })).toBe("i:eq5d5l");
    expect(lineValue({ checkIn: "c1", at: "after_discharge", days: 7, window: 14 })).toBe("c:c1");
    expect(lineFrom("c:c1", { instrument: "eq5d5l", at: "baseline" })).toEqual({ checkIn: "c1", at: "after_discharge", days: 180, window: 28 });
    expect(lineFrom("i:oxfordhip", { checkIn: "c1", at: "after_discharge", days: 7, window: 14 })).toEqual({ instrument: "oxfordhip", at: "after_discharge", days: 7, window: 14 });
  });

  it("names the line's questionnaire, one gone since too", () => {
    expect(lineName({ instrument: "oxfordhip", at: "baseline" }, data)).toBe("Oxford Hip Score");
    expect(lineName({ checkIn: "c1", at: "after_discharge" }, data)).toBe("Check-in: Wound check");
    expect(lineName({ checkIn: "gone", at: "after_discharge" }, data)).toBe("A check-in no longer published");
  });

  it("says where a line won't be used (S57 answers 3): not opted in, or PROMs off there", () => {
    expect(notAt({ instrument: "oxfordhip", at: "baseline" }, data)).toEqual(["Hospital A2", "Hospital A3"]);
    expect(notAt({ instrument: "eq5d5l", at: "baseline" }, data)).toEqual(["Hospital A3"]);
    expect(notAt({ checkIn: "c1", at: "after_discharge" }, data)).toEqual(["Hospital A3"]);
  });
});
