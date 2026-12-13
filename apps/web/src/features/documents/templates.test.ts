import { describe, expect, it } from "vitest";
import type { TemplateBlock } from "@poised/clinical";
import { copyName, forLabel, moveBlock, needs, sameTemplate, setOption, toggleListValue, type Template } from "./templates";

const blocks: TemplateBlock[] = [{ kind: "header" }, { kind: "patientDetails", fields: ["name", "age"] }, { kind: "tasks" }];
const template = (over: Partial<Template> = {}): Template => ({
  id: "t1", platform: false, hospitalId: null, hospitalName: "", name: "GP letter", blocks, revision: 1, retired: false, editable: true,
  updatedAt: "2026-11-19T10:00:00Z", updatedByName: "Ada Admin", ...over,
});

describe("the editor's small rules", () => {
  it("moves a block up or down, and leaves the ends where they are", () => {
    expect(moveBlock(blocks, 2, -1).map((b) => b.kind)).toEqual(["header", "tasks", "patientDetails"]);
    expect(moveBlock(blocks, 0, 1).map((b) => b.kind)).toEqual(["patientDetails", "header", "tasks"]);
    expect(moveBlock(blocks, 0, -1)).toBe(blocks);
    expect(moveBlock(blocks, 2, 1)).toBe(blocks);
  });
  it("sets one block's option without touching the others", () => {
    const got = setOption(blocks, 1, "fields", ["name"]);
    expect(got[1]).toEqual({ kind: "patientDetails", fields: ["name"] });
    expect(got[0]).toBe(blocks[0]);
    expect(blocks[1].fields).toEqual(["name", "age"]);
  });
  it("ticks and unticks a list value, keeping the list's own order", () => {
    const all = ["name", "hospitalNumber", "age"];
    expect(toggleListValue(["name", "age"], "hospitalNumber", true, all)).toEqual(["name", "hospitalNumber", "age"]);
    expect(toggleListValue(["name", "age"], "name", false, all)).toEqual(["age"]);
    expect(toggleListValue(["name"], "name", true, all)).toEqual(["name"]);
  });
  it("knows whether anything changed since the template was loaded", () => {
    expect(sameTemplate({ name: "GP letter", blocks }, template())).toBe(true);
    expect(sameTemplate({ name: " GP letter ", blocks }, template())).toBe(true);
    expect(sameTemplate({ name: "GP letter 2", blocks }, template())).toBe(false);
    expect(sameTemplate({ name: "GP letter", blocks: moveBlock(blocks, 0, 1) }, template())).toBe(false);
  });
});

describe("the list's small rules", () => {
  it("names a copy so it doesn't clash, in any case", () => {
    expect(copyName("GP letter", ["GP letter"])).toBe("Copy of GP letter");
    expect(copyName("GP letter", ["GP letter", "copy of gp letter"])).toBe("Copy of GP letter (2)");
    expect(copyName("GP letter", ["Copy of GP letter", "Copy of GP letter (2)"])).toBe("Copy of GP letter (3)");
  });
  it("says whom a template is for", () => {
    expect(forLabel(template())).toBe("Every hospital");
    expect(forLabel(template({ hospitalId: "h1", hospitalName: "Hospital A1" }))).toBe("Hospital A1 only");
    expect(forLabel(template({ platform: true }))).toBe("Preopsis's");
  });
});

describe("needs: what a document must load for its blocks", () => {
  it("loads only what the template's blocks show", () => {
    expect(needs([{ kind: "header" }, { kind: "corrections" }])).toEqual({ observations: false, assessments: false, tasks: false, files: false, proms: false });
    expect(needs([{ kind: "observations" }, { kind: "tasks" }])).toEqual({ observations: true, assessments: false, tasks: true, files: false, proms: false });
    expect(needs([{ kind: "assessments" }, { kind: "files" }])).toEqual({ observations: false, assessments: true, tasks: false, files: true, proms: false });
    expect(needs([{ kind: "proms" }])).toEqual({ observations: false, assessments: false, tasks: false, files: false, proms: true });
  });
});
