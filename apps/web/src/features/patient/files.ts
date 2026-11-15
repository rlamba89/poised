// The patient's files on their home (plan C8, session S51; FIL-02): the shapes Go sends
// (apps/api/internal/httpapi/patient_files.go) and the small rules of the Files section, unit-tested
// in files.test.ts. Go decides what the patient sees (only files shared with them and their own
// uploads) and checks every upload again; these only explain a refusal before anything is sent.
import { formatShortDate } from "@/lib/format";
import { checkFile, sizeText, type FileType } from "@/features/episodes/files";

/** One file, as GET /api/p/episodes/:id/files lists it (newest shared first). */
export type PatientFile = {
  id: string;
  name: string;
  contentType: string;
  size: number;
  /** When it was shared with them (added as shared, or shared later), or added by them. */
  sharedAt: string;
  uploadedByPatient: boolean;
};

export type PatientFilesView = { files: PatientFile[]; types: FileType[]; maxSize: number };

/** "From Hospital A1 · 120 kB · 15/11/2026", or "You added this · …" for their own upload. */
export const patientFileLine = (f: PatientFile, hospital: string) =>
  `${f.uploadedByPatient ? "You added this" : `From ${hospital}`} · ${sizeText(f.size)} · ${formatShortDate(f.sharedAt)}`;

/**
 * Whether a chosen file or photo may be sent: the staff side's checkFile, in a sentence naming the
 * file ("IMG_1.gif can't be sent: only PDF, … files can be added."). A photo's name comes from the
 * phone (an iPhone's IMG_0042.HEIC, an Android's IMG_2026….jpg, a camera's image.jpg); its
 * extension, in any case, gives the type to declare.
 */
export function checkChosen(name: string, size: number, view: Pick<PatientFilesView, "types" | "maxSize">): { contentType: string } | { error: string } {
  const checked = checkFile(name, size, view);
  if ("error" in checked) return { error: `${name} can't be sent: ${checked.error.charAt(0).toLowerCase()}${checked.error.slice(1)}` };
  return checked;
}

/** The camera button's file picker: a photo (the phone offers its camera). */
export const PHOTO_ACCEPT = "image/*";
