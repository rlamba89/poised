// A trust's recovery check-in (S56) is for patients only: Publish refuses a clinicians' Question
// Set, a clinician-only page, question or group, and a Clinical Summary; a Calculation (its optional
// score, clinician-only by default) is allowed (S56 answers 5). Go's chapter.CheckInProblems is the
// guard; this is the same rule in the browser, so the Publish window lists the problems and blocks
// before the click (S56 test report 1, F-1). Both are checked against
// apps/api/internal/chapter/testdata/checkin.json.
import type { ElementJson, LocString, PageJson, ChapterJson } from "./doc";
import type { PublishProblem } from "./publish";

const forClinicians = "This Question Set is for clinicians. A check-in is for patients only: make it a patient Question Set or remove it.";

/** A title in its default language, else the name (as Go's label). */
function label(title: LocString | undefined, name: string): string {
  if (typeof title === "string" && title) return title;
  if (title && typeof title === "object" && title.default) return title.default;
  return name;
}

function elementProblems(els: ElementJson[] | undefined, out: string[]) {
  for (const el of els ?? []) {
    if (el.type === "clinicalsummary") out.push("A Clinical Summary is for clinicians only. A check-in is for patients: remove it.");
    else if (el.clinicianOnly && el.type !== "expression") {
      out.push(`“${label(el.title as LocString | undefined, el.name)}” is for clinicians only. A check-in is for patients: make it a patient question or remove it.`);
    } else {
      elementProblems(el.elements, out);
      elementProblems(el.templateElements, out);
    }
  }
}

/** Why each Question Set can't be published in a check-in, in order. */
export function checkInProblems(sets: { name: string; doc: ChapterJson; audience?: string }[]): PublishProblem[] {
  const out: PublishProblem[] = [];
  for (const s of sets) {
    const msgs: string[] = [];
    if ((s.audience ?? "patient") !== "patient") msgs.push(forClinicians);
    else {
      for (const p of (s.doc.pages ?? []) as PageJson[]) {
        if (p.clinicianOnly) {
          msgs.push(`The page “${label(p.title as LocString | undefined, p.name)}” is for clinicians only. A check-in is for patients: make it a patient page or remove it.`);
        } else elementProblems(p.elements, msgs);
      }
    }
    for (const message of msgs) out.push({ set: s.name, message });
  }
  return out;
}
