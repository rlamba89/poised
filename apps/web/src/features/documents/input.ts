// What a document shows for one episode (S54): the episode page's and the POA Summary's data turned
// into @poised/clinical's DocInput, with every date already formatted for the country (lib/format).
// The same helpers the POA Summary uses give each line, so a block shows what the Summary shows.
import {
  ageFrom, asaHeading, DOC_COLUMNS, poaSummary,
  type DetailField, type DocItem, type DocRow, type DocSet, type DocTable, type SamplePatient, type SuggestedAsa,
} from "@poised/clinical";
import { formatDate, formatDateTime, formatDay, formatOptionalDate } from "@/lib/format";
import { asaLabel } from "@/features/episodes/asaGrades";
import { addedLine, fileLabel, type FilesView } from "@/features/episodes/files";
import { allCurrentAnswers, type EpisodeHQ } from "@/features/episodes/hq";
import { recordDocTables, type ObservationsView } from "@/features/episodes/observations";
import { promsDocRows } from "@/features/episodes/promsResults";
import type { PromsPanelData } from "@/features/episodes/promsWords";
import { openFirst, taskHistory, teamLabel, type Task } from "@/features/episodes/tasks";
import { patientName, STATUS_LABELS, type Episode, type EpisodeEvent } from "@/features/episodes/types";

/** The patient details block's values, by field; "" where the episode has none. */
export function detailValues(e: Episode, reportedBmi: number | undefined): Record<DetailField, string> {
  return {
    name: patientName(e),
    hospitalNumber: e.hospitalNumber,
    nationalId: e.nationalId ?? "",
    dateOfBirth: formatDate(e.dateOfBirth),
    age: String(ageFrom(e.dateOfBirth)),
    mobile: e.mobile,
    consultant: e.consultant,
    procedure: e.procedure,
    plannedDate: e.plannedDate ? formatOptionalDate(e.plannedDate) : "",
    poaDate: e.poaDate ? formatOptionalDate(e.poaDate) : "",
    anaesthetic: e.anaesthetic,
    reportedBmi: reportedBmi === undefined ? "" : String(reportedBmi),
  };
}

/** Status and ASA: the status, the suggested ASA with its reasons, and the nurse's and anaesthetist's grades. */
export function statusRows(e: Episode, suggested: SuggestedAsa | undefined): DocRow[] {
  const reasons = suggested?.reasons.map((r) => r.text).join("; ");
  return [
    { label: "Status", value: STATUS_LABELS[e.status] },
    {
      label: "Suggested ASA",
      // Only once the patient has sent, as on the episode page (S44a; verification 1, F2).
      value: !e.patientSubmittedAt
        ? "Not yet: the patient hasn't sent their answers"
        : suggested ? `${asaHeading(suggested).replace(/^Suggested /, "")}${reasons ? `: ${reasons}` : ""}` : "None: no answer gives an ASA grade",
    },
    { label: "Nurse ASA grade", value: asaLabel(e.nurseAsa) },
    { label: "Anaesthetist ASA grade", value: asaLabel(e.anaesthetistAsa) },
  ];
}

/**
 * Each clinical record box as a table (S73): a row per line that has a value and a column per
 * entry, the last DOC_COLUMNS of them, with the hospital BMI under Vital signs. null with clinical
 * records off at the hospital, so the block says so rather than looking empty.
 */
export function observationTables(view: ObservationsView | "off" | null, error: string, sex: string): DocTable[] | null {
  if (view === "off") return null;
  if (!view) {
    return error ? [{ key: "vitals", name: "Vital signs", columns: ["Line"], rows: [["Couldn't be loaded"]] }] : [];
  }
  return recordDocTables(view, sex, formatDay, formatDateTime, DOC_COLUMNS);
}

/** Each assessment's result as the POA Summary words it (poaLines); null with assessments off. */
export const assessmentRows = (lines: { name: string; text: string }[], on: boolean): DocRow[] | null =>
  (on ? lines.map((l) => ({ label: l.name, value: l.text })) : null);

export const taskItems = (tasks: Task[]): DocItem[] =>
  openFirst(tasks).map((t) => ({ text: t.title, detail: [teamLabel(t.team), t.doneAt ? "Done" : "Open", ...taskHistory(t)].join(" · ") }));

export const noteItems = (events: EpisodeEvent[]): DocItem[] =>
  events.map((ev) => ({ text: ev.text, detail: `${ev.automatic ? "Automatic" : (ev.userName ?? "Patient")} on ${formatDateTime(ev.createdAt)}` }));

/** The files that stand (a removed one isn't part of a document), by name; null with files off. */
export function fileItems(view: FilesView | "off" | null, error: string): DocItem[] | null {
  if (view === "off") return null;
  if (!view) return error ? [{ text: "The files couldn't be loaded.", detail: "" }] : [];
  // A patient's own upload already says so in its "added" line.
  return view.files.filter((f) => !f.removedAt).map((f) => ({ text: f.name, detail: f.uploadedByPatient ? addedLine(f) : `${fileLabel(f)} · ${addedLine(f)}` }));
}

/**
 * Each PROMs time point's score and change from baseline (S59, PRM-05); null with PROMs off at the
 * hospital, so the block says so rather than looking empty.
 */
export function promsRows(on: boolean, view: PromsPanelData | "off" | null, error: string): DocRow[] | null {
  if (!on || view === "off") return null;
  if (!view) return error ? [{ label: "PROMs", value: "Couldn't be loaded" }] : [];
  return promsDocRows(view);
}

/**
 * Each Question Set's two summaries, as the POA Summary's two tabs build them (poaSummary): from the
 * answers as they stand, and from the patient's own. `by` gives each its "Validated by … on …" line.
 */
export function docSets(hq: EpisodeHQ, vars: SamplePatient, by: (validated: boolean, setId: string) => string): DocSet[] {
  const current = poaSummary(hq.chapters, allCurrentAnswers(hq), "clinician", vars, hq.patient, hq.prefill);
  const own = poaSummary(hq.chapters.filter((c) => c.audience === "patient"), hq.patient, "patient", vars, undefined, hq.prefill);
  return hq.chapters.flatMap((c) => {
    const clinician = current.find((s) => s.id === c.id);
    const patient = own.find((s) => s.id === c.id);
    if (!clinician && !patient) return [];
    return [{
      id: c.id, name: c.name, validated: !!hq.clinician[c.id]?.validatedAt, clinician, patient,
      clinicianBy: by(true, c.id), patientBy: by(false, c.id),
    }];
  });
}
