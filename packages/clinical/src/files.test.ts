import { describe, expect, it } from "vitest";
import { newElement } from "./doc";
import { fileAnswerText, fileItems, withFile, withoutFile } from "./files";

const id = "3f1c2a4e-1b2c-4d5e-8f90-123456789abc";

describe("the HQ's file question (S52)", () => {
  it("is a file question whose file isn't kept in the answers, and is never previewed", () => {
    const el = newElement("upload", new Set());
    expect(el).toMatchObject({ type: "file", title: "Upload a file", storeDataAsText: false, showPreview: false, waitForUpload: true });
    expect(el).not.toHaveProperty("maxSize"); // the limit is Go's (S50's 25 MB)
    expect(el).not.toHaveProperty("acceptedTypes"); // and so is the list of types
  });

  it("reads an answer as its files' ids and names: a name alone in the Preview; never the file's content", () => {
    expect(fileItems([{ fileId: id, name: "IMG_2041.jpg" }, { name: "Letter.pdf" }])).toEqual([{ fileId: id, name: "IMG_2041.jpg" }, { name: "Letter.pdf" }]);
    // The old base64 answer: only its name is kept.
    expect(fileItems([{ name: "Old.jpg", type: "image/jpeg", content: "data:image/jpeg;base64,AAAA" }])).toEqual([{ name: "Old.jpg" }]);
    expect(fileItems(undefined)).toEqual([]);
    expect(fileItems("IMG.jpg")).toEqual([]);
    expect(fileItems([null, 3, { fileId: id }, { name: "  " }])).toEqual([]);
  });

  it("adds a file after the others when several are allowed, else in place of the one there", () => {
    const one = [{ fileId: id, name: "A.jpg" }];
    expect(withFile(one, { fileId: "b", name: "B.pdf" }, true)).toEqual([...one, { fileId: "b", name: "B.pdf" }]);
    expect(withFile(one, { fileId: "b", name: "B.pdf" }, false)).toEqual([{ fileId: "b", name: "B.pdf" }]);
    expect(withFile(undefined, { name: "C.png" }, true)).toEqual([{ name: "C.png" }]);
  });

  it("takes a file out; no answer once none is left", () => {
    const two = [{ fileId: "a", name: "A.jpg" }, { fileId: "b", name: "B.pdf" }];
    expect(withoutFile(two, 0)).toEqual([{ fileId: "b", name: "B.pdf" }]);
    expect(withoutFile([{ name: "A.jpg" }], 0)).toBeUndefined();
  });

  it("says an answer as the files' names", () => {
    expect(fileAnswerText([{ fileId: "a", name: "A.jpg" }, { name: "B.pdf" }])).toBe("A.jpg, B.pdf");
    expect(fileAnswerText(undefined)).toBe("");
  });
});
