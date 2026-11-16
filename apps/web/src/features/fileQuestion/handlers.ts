// The HQ's "Upload a file" question (plan C8, session S52; FIL-02, FIL-03, A-14): what each survey
// does with its files. FileQuestion.tsx draws every `file` question in every survey; what it offers
// depends on the handler the page gave the survey (`setFileHandler`):
//   - "upload": the patient's form, and staff's Fill in for the patient. A chosen file or photo is
//     checked (Go's types and limit, sent with the form), uploaded into the episode's files as the
//     patient's own upload, and the answer gets its id and name ({fileId, name}); Remove takes it
//     out of the answer (Go then marks the file removed). Only before the answers are sent;
//   - "download": the clinician's Validate copy. Each file's name with Download (an attachment,
//     never shown inside our site); nothing can be added or removed;
//   - none: the Preview and test cases. Nothing is uploaded: the box takes a name only ({name}).
// The answer's rules (fileItems, withFile, withoutFile) are @poised/clinical's files.ts.
import type { FileItem } from "@poised/clinical";
import type { FileType } from "@/features/episodes/files";

/** Go's rules for the file question, as the patient's form sends them (internal/files). */
export type FileRules = { on: boolean; types: FileType[]; maxSize: number };

export type FileUploads = {
  kind: "upload";
  /** The hospital's name, for the words around the box. */
  hospital: string;
  rules: FileRules;
  /** Uploads the file (its type checked first) into the episode's files; the answer's item. */
  upload: (file: File, contentType: string, onProgress: (fraction: number) => void) => Promise<FileItem>;
};

export type FileDownloads = {
  kind: "download";
  /** A short-lived download link for the file. */
  link: (fileId: string) => Promise<string>;
};

export type FileHandler = FileUploads | FileDownloads;

const handlers = new WeakMap<object, FileHandler>();

/** Gives a survey (a SurveyJS model) its file handler; a survey with none takes names only. */
export const setFileHandler = (survey: object, handler: FileHandler) => handlers.set(survey, handler);

export const fileHandlerOf = (survey: object | null | undefined): FileHandler | undefined => (survey ? handlers.get(survey) : undefined);

/** What a refused download says: removed since (409), gone (404), or the API's own words. */
export function downloadRefusal(status: number | undefined, message: string): string {
  if (status === 409) return "This file has been removed from the episode's files.";
  if (status === 404) return "This file can't be found.";
  return message;
}

/** The words under the buttons: where the file goes. */
export const uploadNote = (hospital: string, rules: Pick<FileRules, "types" | "maxSize">) =>
  `The file goes to ${hospital} as soon as it's added (${rules.types.map((t) => t.label).join(", ")}; up to ${Math.round(rules.maxSize / 1_000_000)} MB).`;
