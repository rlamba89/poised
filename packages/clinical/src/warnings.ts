// Warnings for authors (S44a): things worth knowing before publishing that don't block it, shown in
// the Publish window (and, for auto-triage, on the Rules page): auto-triage that can't work, and a
// code the ASA guide grades left without a grade. The author may go ahead anyway.
import type { AsaChoice } from "./asa";
import { allElements, elementLabel, optionsOf, textOf, type ChapterJson, type ElementJson } from "./doc";
import { bandsOf } from "./logic";
import { normalizeOutput } from "./properties";
import type { ClinicalOutput, CodeRef } from "./types";
import { clinicianOnlyIn } from "./questionSets";
import type { RuleSet } from "./rules";
import { ALL_ANSWERED, bandWhenInputs, isGuardedScore } from "./scores";

type Sets = { name: string; doc: ChapterJson; audience?: string }[];

/** The inputs a score names in allAnswered(…): its questions, `q.bmi` as `q`, the patient's age and sex. */
function inputsOf(expression: string): string[] {
  const m = new RegExp(`${ALL_ANSWERED}\\(([^)]*)\\)`).exec(expression);
  return m ? [...m[1].matchAll(/'([^']*)'/g)].map((x) => x[1].split(".")[0]) : [];
}

/**
 * Why auto-triage can't move a patient on for this HQ (S44a, Rahul 27 Oct): a score that needs
 * answers a clinician enters (a clinician-only question, or one in a clinician Question Set, or a
 * score that needs them) is Incomplete when the patient sends, and an Incomplete score stops
 * auto-triage (S42's guard, rightly: the clinician enters them and carries on). One line per such
 * score, naming the inputs; none when no rule auto-triages.
 */
export function autoTriageWarnings(sets: Sets, rules: RuleSet | null | undefined): string[] {
  if (!rules?.rules.some((r) => r.then.some((a) => a.kind === "autoTriage"))) return [];
  const clinicianEntered = new Map<string, ElementJson>();
  const scores: ElementJson[] = [];
  for (const s of sets) {
    for (const [name, el] of clinicianOnlyIn(s.doc, s.audience ?? "patient")) if (el.type !== "expression") clinicianEntered.set(name, el);
    for (const { el } of allElements(s.doc)) if (el.type === "expression" && isGuardedScore(el.expression)) scores.push(el);
  }
  // A score that needs a score which is always incomplete is too: work it out until nothing changes.
  const needs = new Map<string, ElementJson[]>();
  for (let changed = true; changed; ) {
    changed = false;
    for (const sc of scores) {
      if (needs.has(sc.name)) continue;
      const names = [...inputsOf(String(sc.expression)), ...bandWhenInputs(sc.name, sc.bands).map((n) => n.split(".")[0])]; // "also when" too (S44a)
      const inputs = names.flatMap((n) => (clinicianEntered.has(n) ? [clinicianEntered.get(n)!] : needs.has(n) ? needs.get(n)! : []));
      if (inputs.length) {
        needs.set(sc.name, [...new Set(inputs)]);
        changed = true;
      }
    }
  }
  return scores.filter((sc) => needs.has(sc.name)).map((sc) => {
    const inputs = needs.get(sc.name)!.map((el) => `“${elementLabel(el)}”`).join(", ");
    return `Auto-triage won't move patients on for this HQ: the score “${elementLabel(sc)}” needs answers a clinician enters (${inputs}), so it's always incomplete when the patient sends. These patients go to Ready for review.`;
  });
}

/** A code's examples in the ASA guide (GET /api/codes' asaChoices); undefined while not known. */
export type AsaGuide = (code: CodeRef) => AsaChoice[] | undefined;

/** Every disclosure on an element, with where it is: the question, an option, a band or a grid cell. */
function disclosuresOf(el: ElementJson): { where: string; output: ClinicalOutput }[] {
  const q = elementLabel(el);
  const out: { where: string; output: ClinicalOutput }[] = [];
  for (const o of el.clinicalOutputs ?? []) out.push({ where: `“${q}”`, output: o });
  for (const c of optionsOf(el)) for (const o of c.clinicalOutputs ?? []) out.push({ where: `“${q}” answered “${textOf(c.text) || c.value}”`, output: o });
  for (const b of bandsOf(el)) for (const o of b.clinicalOutputs ?? []) out.push({ where: `“${q}” band “${b.label ?? ""}”`, output: o });
  const cells = (el.cellOutputs ?? {}) as Record<string, Record<string, ClinicalOutput[]>>;
  for (const row of Object.values(cells)) for (const list of Object.values(row)) for (const o of list) out.push({ where: `“${q}”`, output: o });
  return out.map((d) => ({ ...d, output: normalizeOutput(d.output) }));
}

/**
 * A disclosure with a code the ASA guide gives examples for, but no ASA grade and no deliberate
 * "No ASA grade" (S44a, S39 verification 2): e.g. "From the code library" left a code with several
 * examples ungraded. One line each, naming the set, the question and the code.
 */
export function ungradedAsaWarnings(sets: Sets, guide: AsaGuide): string[] {
  const out: string[] = [];
  for (const s of sets) {
    for (const { el } of allElements(s.doc)) {
      for (const { where, output } of disclosuresOf(el)) {
        if (output.asa || output.asaNone) continue;
        const graded = output.codes.filter((c) => (guide(c) ?? []).length > 0);
        if (!graded.length) continue;
        const grades = [...new Set(graded.flatMap((c) => guide(c)!.map((x) => x.grade)))].join(" or ");
        const names = graded.map((c) => `“${c.display} (${c.code})”`).join(", ");
        out.push(`${s.name}: ${where} has ${names}, which the ASA guide grades ASA ${grades}, but no ASA grade was chosen. Choose one in its disclosure, or No ASA grade.`);
      }
    }
  }
  return out;
}

/** The kinds of question whose answers a rule could need to know about: a choice, or a list the patient adds to. */
const WEIGHABLE = new Set(["radiogroup", "dropdown", "checkbox", "tagbox", "boolean", "imagepicker", "matrix", "matrixdynamic", "medication", "admissions", "paneldynamic"]);
/** The most questions one warning names. */
const MOST_NAMED = 5;

/**
 * The patient's questions whose answers auto-triage can't see (S62): no disclosure on them has an ASA
 * grade, a review flag, a deliberate "No ASA grade" or a code a rule tests, and no score uses them.
 * With "no ASA grade counts as ASA I" (S40), a patient who answers Yes to a past difficult intubation
 * would be Low risk. A note alone doesn't count: it's shown to the clinician but holds nothing back.
 * One line; none when no rule auto-triages. Free text and numbers aren't named: they mostly explain
 * the choice before them.
 */
export function unweighedWarnings(sets: Sets, rules: RuleSet | null | undefined): string[] {
  if (!rules?.rules.some((r) => r.then.some((a) => a.kind === "autoTriage"))) return [];
  const tested = rules.rules.flatMap((r) => (r.when.code ? [r.when.code] : []));
  const scored = sets.flatMap((s) => allElements(s.doc)).filter(({ el }) => el.type === "expression").map(({ el }) => String(el.expression ?? ""));
  const inScore = (name: string) => scored.some((x) => x.includes(`'${name}'`) || x.includes(`{${name}}`));
  const weighed = (el: ElementJson): boolean =>
    inScore(el.name)
    || disclosuresOf(el).some(({ output: o }) => o.asa || o.asaNone || o.flag || o.codes.some((c) => tested.some((t) => t.set === c.set && t.code === c.code)))
    || (el.type === "paneldynamic" && (el.templateElements ?? []).some(weighed));
  const missing: string[] = [];
  const walk = (els: ElementJson[], hidden: Map<string, ElementJson>) => {
    for (const el of els) {
      if (hidden.has(el.name)) continue;
      if (el.type === "panel") walk(el.elements ?? [], hidden);
      else if (WEIGHABLE.has(el.type) && !weighed(el)) missing.push(`“${elementLabel(el)}”`);
    }
  };
  for (const s of sets) {
    if ((s.audience ?? "patient") !== "patient") continue;
    for (const p of s.doc.pages ?? []) walk(p.elements ?? [], clinicianOnlyIn(s.doc, "patient"));
  }
  if (!missing.length) return [];
  const more = missing.length - MOST_NAMED;
  const named = `${missing.slice(0, MOST_NAMED).join(", ")}${more > 0 ? ` and ${more} more` : ""}`;
  return [
    missing.length === 1
      ? `Auto-triage ignores what patients answer to ${named}: it has no ASA grade, review flag or score, so every answer counts as low risk. Add one to a disclosure on it, or choose No ASA grade if the answer doesn't matter.`
      : `Auto-triage ignores what patients answer to ${named}: none has an ASA grade, a review flag or a score, so every answer counts as low risk. Add one to a disclosure on each, or choose No ASA grade if the answer doesn't matter.`,
  ];
}

/** Everything the Publish window warns about without blocking (S44a). `guide` is the ASA guide, once fetched. */
export function publishWarnings(sets: Sets, rules: RuleSet | null | undefined, guide?: AsaGuide): string[] {
  return [...autoTriageWarnings(sets, rules), ...unweighedWarnings(sets, rules), ...(guide ? ungradedAsaWarnings(sets, guide) : [])];
}
