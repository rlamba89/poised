// The POA Summary's content (plan-workflow.md Step 5), laid out as the incumbent's: one section per
// Question Set shown, and in it, per page, one block per Clinical Summary with its disclosure notes
// and clinical comments (S32), plus the Medication, Admissions and BMI answers as tables, and a file
// question's files by name (S52).
// The same function builds both tabs: the validated summary (clinician answers) and the
// patient's original answers.
import type { Question } from "survey-core";
import { allElements, findElement, pagesOf, pageTitle, type ChapterJson } from "./doc";
import { computeOutputs, isClinicianOnlyInTree } from "./outputs";
import { bmiOf, PLAUSIBLE } from "./observations";
import { fileItems } from "./files";
import { registerClinicalProperties } from "./properties";
import { prefilledAnswers, prefillMarks, type PrefillMark, type SetPrefill } from "./prefill";
import { describeAnswer, hqSets, sameAnswer, shownSets, shownToPatient, type Answers } from "./respondent";
import { summariesIn, summaryOwners } from "./summary";
import { modelFor, type SamplePatient } from "./testcases";
import type { Viewer } from "./viewer";

export type PoaNote = { text: string; questionId: string; corrected: boolean };
export type CaptureKind = "medication" | "admissions" | "bmi" | "file";
export type PoaCapture = { questionId: string; kind: CaptureKind; title: string; rows: Answers[] };
/** An answer the clinician changed: what the patient said, and the final answer. */
export type PoaChange = { questionId: string; title: string; patient: string; clinician: string };
/**
 * One Clinical Summary's block (S32): its title, the notes it lists and its clinical comments. Notes
 * no summary covers go in a block named after the page ("<page> Summary"), so none are lost.
 */
export type PoaBlock = { name: string; title: string; notes: PoaNote[]; comments: string };
/**
 * blocks: the page's summaries with something to show, the page's own block (notes no summary
 * covers) first, then the summaries in the order they sit on the page.
 * prefilled: the page's pre-filled answers shown (S26, PRE-04), each saying whether the patient changed it.
 */
export type PoaPage = {
  name: string; title: string; blocks: PoaBlock[]; captures: PoaCapture[]; changes: PoaChange[]; prefilled: PrefillMark[];
};
/**
 * prefill: the set's pre-fill (S26), for the button the patient pressed; absent if nothing was
 * pre-filled. A set started fresh (S27) is kept though nothing else on it shows, for its line (S28).
 */
export type PoaSet = { id: string; name: string; pages: PoaPage[]; prefill?: SetPrefill };

const CAPTURES: CaptureKind[] = ["medication", "admissions", "bmi", "file"]; // S52: a file question's files, by name

type SetInput = { id: string; name: string; content: ChapterJson; audience?: string };

/**
 * The POA Summary for one set of answers.
 * - `viewer` "clinician" with the clinician's answers gives the validated summary; "patient"
 *   with the patient's answers gives the patient's original answers.
 * - `original`, the patient's answers, marks the clinician's corrections.
 * - `prefill`, where the patient's pre-filled answers came from (S26), marks them, and whether the
 *   patient changed each, comparing with the patient's answers (`original`, else `answers`).
 * Pages, summaries and Question Sets with nothing to show are left out, as in the incumbent. Unlike the
 * incumbent, notes no Clinical Summary covers are shown too, in a block named after the page.
 */
export function poaSummary(
  sets: SetInput[],
  answers: Record<string, Answers | undefined>,
  viewer: Viewer,
  patient: SamplePatient,
  original?: Record<string, Answers | undefined>,
  prefill?: Record<string, SetPrefill | undefined>,
): PoaSet[] {
  registerClinicalProperties();
  const out: PoaSet[] = [];
  // A score may use earlier sets' answers (S38).
  const { shown, earlier } = hqSets(sets, answers, viewer, patient);
  // What the patient's form showed for the answers they sent (S44c).
  const seen = original ? shownToPatient(sets, original, patient) : undefined;
  for (const set of shown) {
    const data = answers[set.id] ?? {};
    const model = modelFor(set.content, viewer, patient, earlier.get(set.id));
    model.data = data;
    const before = original?.[set.id];
    const pages = new Map<string, PoaPage>();
    const blocks = new Map<string, PoaBlock>(); // by summary name, and by page name for the page's own block
    pagesOf(set.content).forEach((p, i) => {
      const title = pageTitle(p, i);
      const own: PoaBlock = { name: p.name, title: `${title} Summary`, notes: [], comments: "" };
      blocks.set(p.name, own);
      pages.set(p.name, { name: p.name, title, blocks: [own], captures: [], changes: [], prefilled: [] });
    });
    for (const s of summariesIn(set.content)) {
      const comments = data[s.commentsId];
      const block: PoaBlock = { name: s.name, title: s.title, notes: [], comments: typeof comments === "string" ? comments.trim() : "" };
      blocks.set(s.name, block);
      pages.get(s.page)?.blocks.push(block);
    }
    const owners = summaryOwners(set.content);
    const pageOf = (questionId: string) => pages.get(findElement(set.content, questionId)?.page.name ?? "");

    // Corrections first, so notes from a corrected answer can be marked. A question the patient's
    // form didn't show when they sent isn't one (S44c): the clinician answered it, the patient never saw it.
    const corrected = new Set<string>();
    if (before) {
      const sawIt = seen?.get(set.id);
      for (const { el } of allElements(set.content)) {
        const q = model.getQuestionByName(el.name);
        if (!q || isClinicianOnlyInTree(q) || !sawIt?.has(el.name) || sameAnswer(before[el.name], data[el.name])) continue;
        corrected.add(el.name);
        pageOf(el.name)?.changes.push({
          questionId: el.name, title: q.title, patient: describeAnswer(q, before[el.name]), clinician: describeAnswer(q, data[el.name]),
        });
      }
    }

    for (const o of computeOutputs(model).outputs) {
      if (!o.noteText) continue;
      const block = blocks.get(owners.get(o.questionId) ?? pageOf(o.questionId)?.name ?? "");
      if (block && !block.notes.some((n) => n.text === o.noteText)) {
        block.notes.push({ text: o.noteText, questionId: o.questionId, corrected: corrected.has(o.questionId) });
      }
    }

    for (const q of model.getAllQuestions(true) as Question[]) {
      const kind = q.getType() as CaptureKind;
      if (!CAPTURES.includes(kind) || q.isEmpty()) continue;
      // A file question's rows are its files' ids and names (S52), never the file.
      const rows = kind === "file"
        ? (fileItems(q.value) as Answers[])
        : ((Array.isArray(q.value) ? q.value : [q.value]).filter((r: unknown) => r && typeof r === "object") as Answers[]);
      if (!rows.length) continue;
      pageOf(q.name)?.captures.push({ questionId: q.name, kind, title: q.title, rows });
    }

    const pre = prefill?.[set.id];
    for (const m of prefillMarks(model, prefilledAnswers(pre), before ?? data)) pageOf(m.questionId)?.prefilled.push(m);

    for (const page of pages.values()) page.blocks = page.blocks.filter((b) => b.notes.length || b.comments);
    const kept = [...pages.values()].filter((p) => p.blocks.length || p.captures.length || p.changes.length || p.prefilled.length);
    if (kept.length || pre?.choice === "start_fresh") out.push({ id: set.id, name: set.name, pages: kept, ...(pre ? { prefill: pre } : {}) });
    model.dispose();
  }
  return out;
}

/** The platform question library's keys for height (cm) and weight (kg) (apps/api/cmd/seed/library.json). */
const HEIGHT = "height";
const WEIGHT = "weight";

/** The number answered, if it's a height or weight someone could have. */
function plausible(v: unknown, measure: keyof typeof PLAUSIBLE): number | undefined {
  const n = v === undefined || v === null || v === "" ? NaN : Number(v);
  return n >= PLAUSIBLE[measure].min && n <= PLAUSIBLE[measure].max ? n : undefined;
}

/**
 * The patient reported BMI and the weight it was worked out from (S49: MUST's weight): the first
 * height and weight the patient gave, in a BMI question or the separate height and weight questions,
 * in a set and question shown. Without a height anywhere, the first weight alone (no BMI; S49
 * verification 1, finding 3). Undefined without a weight. A number nobody could have (17 cm) counts as
 * no answer (S62).
 */
export function reportedBody(sets: SetInput[], answersOf: (setId: string) => Answers | undefined, patient: SamplePatient): { bmi?: number; weight: number } | undefined {
  registerClinicalProperties();
  const answers = Object.fromEntries(sets.map((s) => [s.id, answersOf(s.id)]));
  let weightOnly: number | undefined;
  for (const set of shownSets(sets, answers, "clinician", patient)) {
    const data = answers[set.id] ?? {};
    const model = modelFor(set.content, "clinician", patient);
    model.data = data;
    const shown = new Set((model.getAllQuestions(true) as Question[]).map((q) => q.name)); // skips hidden pages and groups too
    model.dispose();
    const pairs: [unknown, unknown][] = [];
    for (const { el } of allElements(set.content)) {
      const v = data[el.name];
      if (el.type === "bmi" && shown.has(el.name) && v && typeof v === "object") pairs.push([(v as Answers).height, (v as Answers).weight]);
    }
    pairs.push([shown.has(HEIGHT) ? data[HEIGHT] : undefined, shown.has(WEIGHT) ? data[WEIGHT] : undefined]);
    for (const [h, w] of pairs) {
      const cm = plausible(h, "height");
      const kg = plausible(w, "weight");
      const bmi = bmiOf(cm, kg);
      if (bmi !== undefined && kg !== undefined) return { bmi, weight: kg };
      weightOnly ??= kg;
    }
  }
  return weightOnly === undefined ? undefined : { weight: weightOnly };
}

/**
 * The POA Summary's "Patient reported BMI" (S28; Rahul, 24 Oct): from the first Question Set, in
 * order, whose answers give a height and a weight, either a BMI question's or the library's height
 * and weight questions. `answersOf` says whose answers each set's are: the patient's until the set is
 * validated, then the clinician's. Rounded to one decimal place, as the BMI question shows it.
 *
 * Only answers that are shown count (S29; Rahul, 25 Oct): a set, page, group or question a condition
 * hides, for the answers in use, is skipped, though its answer is still held (as for disclosures).
 * The clinician's view of each set decides what is shown, as on the validated summary.
 */
export function reportedBmi(sets: SetInput[], answersOf: (setId: string) => Answers | undefined, patient: SamplePatient): number | undefined {
  return reportedBody(sets, answersOf, patient)?.bmi;
}
