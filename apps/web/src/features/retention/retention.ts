// The "Due for deletion" page's types and words (S64, EPI-06). The dates and the decision are Go's
// (internal/episode's DeleteDay and DueWithin, worked out at each hospital), so nothing here counts
// days of its own.

/** One archived episode, as GET /api/o/{trust}/retention sends it (httpapi's retentionRow). */
export type RetentionRow = {
  episodeId: string;
  hospitalId: string;
  hospitalName: string;
  patientId: string;
  patientName: string;
  nationalId: string;
  hospitalNumber: string;
  archivedAt: string;
  /** YYYY-MM-DD at the hospital: the day the data is deleted. */
  dueOn: string;
  overdue: boolean;
  held: boolean;
  heldBy: string;
  holdReason: string;
  files: number;
};

export type RetentionPage = {
  years: number;
  days: number;
  rows: RetentionRow[];
  /** Whether every archived episode was asked for, not only what is due soon. */
  all: boolean;
  /** More matched than the page shows: either list is cut at `limit` rows. */
  more: boolean;
  /** How many archived episodes matched in all, cut or not. */
  matched: number;
  limit: number;
};

/** The badge on a row: kept, overdue (the job hasn't run yet), or waiting for its day. */
export function dueWords(row: RetentionRow): string {
  if (row.held) return "Kept";
  if (row.overdue) return "Due now";
  return "Due";
}

/**
 * The note above the table when more matched than the page shows. Only "Show every archived
 * episode" is ever cut, so only that note names the box: the 90-day list used to be told to untick
 * a box that wasn't ticked (verification 1, F-2), and is sent to the Patient box instead.
 */
export function moreWords(page: RetentionPage): string {
  if (!page.more) return "";
  if (page.all) {
    return `Showing the ${page.limit} most recently archived of ${page.matched}. Untick the box for the ones closest to deletion.`;
  }
  return `Showing the ${page.limit} closest to deletion of ${page.matched}. Use the Patient box to find a particular record.`;
}
