// The clinical logic number (plan C10, session S66; OPS-04, NFR-14).
//
// Our own clinical logic — the suggested ASA, the scores, the disclosures, the ASA rules and
// auto-triage — is code in this package, the same for every HQ. Improve one, and until S66 every
// published HQ changed the same day (it happened in S39, with the "E" rule).
//
// So each published version of a questionnaire is stamped with the number of the logic it was
// published with (questionnaire_versions.logic, set at publish; versions published before S66 count
// as FIRST_LOGIC). A published HQ keeps that logic until its trust publishes again
// (Rahul, 27 Oct), **except** when one of our own rules is found to be unsafe: then the safe rule
// reaches every live HQ at once, is named in the release notes and each trust is told (Rahul,
// 29 Dec, S66 answers 1). For safety only.
//
// Nothing is forked today: LOGIC_CHANGES is empty, and the number is here so the next
// result-changing rule can say "from 2" — or, for a safety fix, "for every number". The examples of
// both are in logicVersion.test.ts. Nothing already stored is ever rewritten: a result in
// form_outputs, a validated answer or an ASA grade saved before a release stays as it was saved.

/** What a version published before the number existed counts as, and what Go's migration gave them. */
export const FIRST_LOGIC = 1;

/** What a publish stamps on a version today. Raise it in the same commit as a change it guards. */
export const CURRENT_LOGIC = 1;

/**
 * One change of ours that would give a published HQ a different result.
 *
 * `from` says which published HQs it reaches:
 *   - a number: the HQs published with that logic number or later, so a live HQ keeps the logic it
 *     was published with until its trust publishes again (Rahul, 27 Oct);
 *   - `"every"`: every live HQ at once, whatever it was published with. The one exception, for a
 *     rule of ours found to be unsafe (Rahul, 29 Dec): a hospital that hasn't got round to
 *     publishing would otherwise go on using a rule we know is unsafe.
 *
 * `why` is written beside it here, because the hazard log and the release notes quote it.
 */
export type LogicChange = {
  /** A short name, used in the release notes and in tools/logic-check/accepted.json. */
  id: string;
  from: number | "every";
  /** Why the rule changed and, for `"every"`, why it couldn't wait for the trust to publish. */
  why: string;
  /** True only for a `"every"` change: one of our own rules was unsafe. */
  safety: boolean;
};

/**
 * Every result-changing change of ours that is still forked, oldest first.
 *
 * Empty: nothing is forked today (S66 brief). Add an entry in the same commit as the rule it
 * guards, and name the difference in tools/logic-check/accepted.json so `make logic-check` passes.
 */
export const LOGIC_CHANGES: LogicChange[] = [];

/** Whether a change of ours applies to an HQ published with this logic number. */
export function logicApplies(change: LogicChange, logic: number): boolean {
  return change.from === "every" || logic >= change.from;
}

/** The logic number to work an HQ out with: what was sent, or FIRST_LOGIC when nothing usable was. */
export function logicOf(logic: number | undefined): number {
  return typeof logic === "number" && Number.isInteger(logic) && logic >= FIRST_LOGIC ? logic : FIRST_LOGIC;
}
