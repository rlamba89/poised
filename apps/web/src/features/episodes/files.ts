// The episode's files (plan C8, session S50; FIL-01, FIL-03, FIL-05): the shapes Go sends and the
// small rules of the Files card and the POA Summary's list. The type list and the size limit are
// Go's (GET …/files sends them, internal/files); these only say so before anything is sent.
import { formatDateTime } from "@/lib/format";
import { locale } from "@/lib/config";
import { api } from "@/lib/api";

export type FileType = { label: string; contentType: string; extensions: string[] };

/** One file, as GET …/episodes/:id/files lists it (newest first, removed ones too). */
export type FileRow = {
  id: string;
  name: string;
  contentType: string;
  size: number;
  visibility: "hospital" | "shared";
  createdAt: string;
  uploadedByName: string | null;
  /** S51: the patient's own upload. */
  uploadedByPatient: boolean;
  /** S52: who added the patient's upload on their behalf (Fill in for the patient), if anyone. */
  enteredByName: string | null;
  visibilityChangedAt: string | null;
  visibilityChangedByName: string | null;
  removedAt: string | null;
  removedByName: string | null;
  /** S52: the patient took it out of their HQ answer. */
  removedByPatient: boolean;
  removedReason: string | null;
};

export type FilesView = { files: FileRow[]; types: FileType[]; maxSize: number };

const extensionOf = (name: string) => {
  const dot = name.trim().lastIndexOf(".");
  return dot < 0 ? "" : name.trim().slice(dot).toLowerCase();
};

const typesText = (types: FileType[]) => {
  const labels = types.map((t) => t.label);
  return `${labels.slice(0, -1).join(", ")} or ${labels[labels.length - 1]}`;
};

/** A size as a Mac counts it (1 MB = 1,000,000 bytes, as Go's 25 MB limit is), in the locale. */
export function sizeText(bytes: number): string {
  const n = (v: number) => new Intl.NumberFormat(locale(), { maximumFractionDigits: 1 }).format(v);
  if (bytes < 1000) return bytes === 1 ? "1 byte" : `${n(bytes)} bytes`;
  if (bytes < 1_000_000) return `${n(bytes / 1000)} kB`;
  return `${n(bytes / 1_000_000)} MB`;
}

/**
 * Whether a chosen file may be added (FIL-03), before anything is sent: its extension on the list
 * (the type to declare comes from it), not empty, at most the limit. Go checks all of it again,
 * and then the file's first bytes.
 */
export function checkFile(name: string, size: number, view: Pick<FilesView, "types" | "maxSize">): { contentType: string } | { error: string } {
  const ext = extensionOf(name);
  const type = view.types.find((t) => t.extensions.includes(ext));
  if (!type) return { error: `Only ${typesText(view.types)} files can be added.` };
  if (size <= 0) return { error: "The file is empty." };
  if (size > view.maxSize) {
    return { error: `The file is larger than ${sizeText(view.maxSize)} (this one is ${sizeText(size)}). Make it smaller and try again.` };
  }
  return { contentType: type.contentType };
}

/** The file picker's list of extensions. */
export const acceptList = (view: Pick<FilesView, "types">) => view.types.flatMap((t) => t.extensions).join(",");

export const visibilityLabel = (v: FileRow["visibility"]) => (v === "shared" ? "Shared with the patient" : "Hospital only");

/** The file's badge: who can see it, or, for the patient's own upload (always shared), that it's theirs (S51). */
export const fileLabel = (f: Pick<FileRow, "visibility" | "uploadedByPatient">) =>
  f.uploadedByPatient ? "Uploaded by the patient" : visibilityLabel(f.visibility);

/**
 * "1.2 MB · Added by Cara Clinician on …", or "… · Uploaded by the patient on …" (S51), or "… ·
 * Uploaded by the patient (entered by Cara Clinician) on …" from Fill in for the patient (S52).
 */
export const addedLine = (f: Pick<FileRow, "size" | "uploadedByPatient" | "uploadedByName" | "enteredByName" | "createdAt">) => {
  const who = f.uploadedByPatient
    ? `Uploaded by the patient${f.enteredByName ? ` (entered by ${f.enteredByName})` : ""}`
    : `Added by ${f.uploadedByName ?? "staff"}`;
  return `${sizeText(f.size)} · ${who} on ${formatDateTime(f.createdAt)}`;
};

/** "Removed by … on …: why" (S52: "Removed by the patient …", from their answer), or "" while it stands. */
export const removedLine = (f: Pick<FileRow, "removedAt" | "removedByName" | "removedByPatient" | "removedReason">) =>
  f.removedAt
    ? `Removed by ${f.removedByPatient ? "the patient" : (f.removedByName ?? "staff")} on ${formatDateTime(f.removedAt)}: ${f.removedReason ?? ""}`
    : "";

/** The upload form's body: the signed fields first, the file last (S3 ignores anything after it). */
export function uploadBody(fields: Record<string, string>, file: Blob): FormData {
  const body = new FormData();
  for (const [k, v] of Object.entries(fields)) body.append(k, v);
  body.append("file", file);
  return body;
}

/**
 * Posts the upload form to storage (S3, or the local store's dev route), reporting progress from 0
 * to 1. fetch can't report an upload's progress, so this is XMLHttpRequest. Any answer but 2xx, or
 * none, is an error in plain words.
 */
export function postUpload(url: string, body: FormData, onProgress: (fraction: number) => void): Promise<void> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open("POST", url);
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable) onProgress(e.loaded / e.total);
    };
    xhr.onload = () =>
      xhr.status >= 200 && xhr.status < 300 ? resolve() : reject(new Error("The file couldn't be uploaded. Try again."));
    xhr.onerror = () => reject(new Error("The file couldn't be uploaded. Check your connection and try again."));
    xhr.send(body);
  });
}

/**
 * Starts a download from a signed link, in a hidden frame, so the app's page is never replaced
 * (S50 verification 1): storage answers a good link with an attachment, which loads no page; an
 * expired link, or a file gone from storage, answers with an error page, which loads in the frame
 * and calls onError. The frame goes after a minute (a download already started carries on).
 */
export function startDownload(url: string, onError: () => void) {
  const frame = document.createElement("iframe");
  frame.hidden = true;
  frame.src = url;
  document.body.appendChild(frame);
  frame.onload = () => {
    onError();
    frame.remove();
  };
  setTimeout(() => frame.remove(), 60_000);
}

/** What the Files card says when storage refused a download link. */
export const DOWNLOAD_FAILED = "The file couldn't be downloaded. Try again.";

/** A short-lived download link for one of the episode's files (S50's route; S52: from a file question's answer). */
export const fileLink = async (episodePath: string, fileId: string) =>
  (await api<{ url: string }>(`${episodePath}/files/${fileId}/download`)).url;
