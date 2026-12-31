// Which clinical record boxes a document template may name (S74). Preopsis's two are always there
// (@poised/clinical's RECORD_BOXES); a trust's own come with the Templates list, and a template may
// name only the boxes its hospital may use — a template for every hospital only the trust's
// trust-wide boxes, a template for one hospital those and its own. Go checks the same (its
// UsableRecordBoxes), so what the editor offers is what a save takes.

/** One of the trust's own boxes as GET …/document-templates offers it. */
export type RecordBoxChoice = { value: string; label: string; hospitalId: string | null };

/**
 * The trust's own boxes a template for `hospitalId` (null: every hospital of the trust) may name.
 * A Preopsis template is given none, so it offers ours only.
 */
export const boxChoicesFor = (boxes: RecordBoxChoice[], hospitalId: string | null, platform = false) =>
  platform ? [] : boxes.filter((b) => b.hospitalId === null || b.hospitalId === hospitalId);
