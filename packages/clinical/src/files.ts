// The HQ's "Upload a file" question (plan C8, session S52; FIL-02, FIL-03, A-14): SurveyJS's `file`
// question, but its file never goes into the answers. The patient's form uploads it into the
// episode's files (the patient's own upload), and the answer holds only each file's id and name:
// `[{ fileId, name }]`. In the Preview and test cases nothing is uploaded: the box takes a name only
// (`{ name }`, no id). Which files may be added, and how large, is Go's rule (internal/files: PDF,
// JPG, PNG, HEIC, DOC, DOCX, up to 25 MB), sent with the patient's form; Go also checks every save
// names only the patient's own files on that episode.

/** One file in a file question's answer: its id in the episode's files, and its name. No id in the Preview. */
export type FileItem = { fileId?: string; name: string };

/** SurveyJS's type for the file question. */
export const FILE_TYPE = "file";

/** What the editor's card says the question takes (Go's list and limit; display only). */
export const FILE_RULES_TEXT = "PDF, JPG, PNG, HEIC, DOC or DOCX, up to 25 MB";

/**
 * The files in an answer, in order. Anything else (the old base64 answer, `{name, type, content}`,
 * or junk) gives only what's well formed: an item with a name, and its id if it has one. The file's
 * content is never kept.
 */
export function fileItems(value: unknown): FileItem[] {
  if (!Array.isArray(value)) return [];
  const out: FileItem[] = [];
  for (const v of value) {
    if (!v || typeof v !== "object") continue;
    const { fileId, name } = v as { fileId?: unknown; name?: unknown };
    if (typeof name !== "string" || !name.trim()) continue;
    out.push(typeof fileId === "string" && fileId ? { fileId, name } : { name });
  }
  return out;
}

/** The answer with a file added: after the others when the question takes several, else in place of any. */
export function withFile(value: unknown, item: FileItem, several: boolean): FileItem[] {
  return several ? [...fileItems(value), item] : [item];
}

/** The answer without the file at `index`; undefined (no answer) once none is left. */
export function withoutFile(value: unknown, index: number): FileItem[] | undefined {
  const left = fileItems(value).filter((_, i) => i !== index);
  return left.length ? left : undefined;
}

/** The answer as words: the files' names ("IMG_2041.jpg, Letter.pdf"). */
export const fileAnswerText = (value: unknown) => fileItems(value).map((f) => f.name).join(", ");
