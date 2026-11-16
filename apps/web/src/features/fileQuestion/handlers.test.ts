import { describe, expect, it } from "vitest";
import { downloadRefusal, fileHandlerOf, setFileHandler, uploadNote } from "./handlers";

describe("the file question's handlers (S52)", () => {
  it("belong to one survey; a survey with none takes names only", () => {
    const survey = {};
    const handler = { kind: "download" as const, link: async () => "" };
    setFileHandler(survey, handler);
    expect(fileHandlerOf(survey)).toBe(handler);
    expect(fileHandlerOf({})).toBeUndefined();
    expect(fileHandlerOf(undefined)).toBeUndefined();
  });

  it("say where the file goes, with Go's types and limit", () => {
    const types = ["PDF", "JPG", "PNG"].map((label) => ({ label, contentType: "", extensions: [] }));
    expect(uploadNote("Hospital A1", { types, maxSize: 25_000_000 })).toBe("The file goes to Hospital A1 as soon as it's added (PDF, JPG, PNG; up to 25 MB).");
  });

  it("say why a download was refused in plain words", () => {
    expect(downloadRefusal(409, "This file has been removed.")).toBe("This file has been removed from the episode's files.");
    expect(downloadRefusal(404, "File not found.")).toBe("This file can't be found.");
    expect(downloadRefusal(403, "Files aren't turned on at this hospital.")).toBe("Files aren't turned on at this hospital.");
  });
});
