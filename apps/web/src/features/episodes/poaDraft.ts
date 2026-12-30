// The POA Summary's marks for a Question Set the clinician has started but not validated (S54 test
// report 2; Rahul, 19 Nov). On the Validated summary tab such a set shows the clinician's copy as it
// stands, so it says it's a draft: a line above it, and its changes marked "not validated yet", never
// as final. A document (S54) shows the patient's answers for such a set instead, marked the same way.
export type PoaSetMarks = {
  draft: boolean;
  /** The line above the set, or "". */
  note: string;
  /** The badge beside a note from a changed answer. */
  badge: string;
  /** The title of the page's box of changes. */
  changesTitle: (page: string) => string;
};

/** `validatedTab`: the Validated summary tab; `row`: the set's clinician row, if they've started it. */
export function poaSetMarks(validatedTab: boolean, row: { validatedAt: string | null } | undefined): PoaSetMarks {
  const draft = validatedTab && !!row && !row.validatedAt;
  return draft
    ? {
      draft,
      note: "Not validated yet: these are the clinician's changes so far, not final.",
      badge: "Changed, not validated",
      changesTitle: (page) => `Changed by the clinician, not validated yet, on ${page}`,
    }
    : { draft, note: "", badge: "Changed by clinician", changesTitle: (page) => `Changed by the clinician on ${page}` };
}

/**
 * What the POA Summary's first tab is called (S67; S62's walkthrough leftover). It used to say
 * "Validated summary" for an auto-triaged episode too, which nobody had validated — the note under
 * it said so, but the tab didn't. It is the clinician's summary until a Question Set is validated.
 *
 * `clinician` is the clinician's row per Question Set (EpisodeHQ.clinician).
 */
export const validatedTabName = (clinician: Record<string, { validatedAt: string | null }>): string =>
  Object.values(clinician).some((r) => r.validatedAt) ? "Validated summary" : "Clinician's summary";
