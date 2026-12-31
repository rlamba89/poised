// Document templates (S54, DOC-01/03): the Templates pages' types and small rules. The block list,
// the shape check and what a document shows are @poised/clinical's (documents.ts); Go stores a
// template and checks its shape again (/api/admin/document-templates, /api/o/<trust>/document-templates).
import type { TemplateBlock } from "@poised/clinical";
import type { RecordBoxChoice } from "./boxes";

/** One template, as the Templates pages list it (Go: docTemplate). */
export type Template = {
  id: string;
  /** Preopsis's own: a trust copies it, never changes it. */
  platform: boolean;
  /** null: every hospital of the trust. */
  hospitalId: string | null;
  hospitalName: string;
  name: string;
  blocks: TemplateBlock[];
  /** Counts the saves; a save sends the one the page loaded, and a stale one is refused (409). */
  revision: number;
  retired: boolean;
  /** Whether the signed-in user may change it. */
  editable: boolean;
  updatedAt: string;
  updatedByName: string;
};

/** GET the Templates page: the templates, and whom the user may build a new one for. */
export type TemplateList = {
  templates: Template[];
  hospitals: { id: string; name: string }[];
  everyHospital: boolean;
  /** S74: the trust's own clinical record boxes the Clinical records block may name. */
  recordBoxes?: RecordBoxChoice[];
};

/** A template a clinician may open a document with (GET /api/o/<trust>/h/<hospital>/document-templates). */
export type OfferedTemplate = {
  id: string; platform: boolean; name: string; blocks: TemplateBlock[];
  /** The hospital's default document: what the POA Summary's Print opens (S55). Exactly one is. */
  default: boolean;
};

/** The block at `index` moved one place up (-1) or down (1); the same list if it's already at that end. */
export function moveBlock(blocks: TemplateBlock[], index: number, by: -1 | 1): TemplateBlock[] {
  const to = index + by;
  if (to < 0 || to >= blocks.length) return blocks;
  const out = [...blocks];
  [out[index], out[to]] = [out[to], out[index]];
  return out;
}

export const setOption = (blocks: TemplateBlock[], index: number, name: string, value: unknown): TemplateBlock[] =>
  blocks.map((b, i) => (i === index ? { ...b, [name]: value } : b));

/** A list option after one tick or untick, in the order the option lists its values. */
export const toggleListValue = (chosen: string[], value: string, on: boolean, all: string[]): string[] =>
  all.filter((v) => (v === value ? on : chosen.includes(v)));

/** Whether the editor holds what was loaded (so there's nothing to save). */
export const sameTemplate = (draft: { name: string; blocks: TemplateBlock[] }, loaded: Pick<Template, "name" | "blocks">): boolean =>
  draft.name.trim() === loaded.name && JSON.stringify(draft.blocks) === JSON.stringify(loaded.blocks);

/** "Copy of GP letter", or "Copy of GP letter (2)" when that's taken (names are unique in any case). */
export function copyName(name: string, taken: string[]): string {
  const used = new Set(taken.map((t) => t.trim().toLowerCase()));
  const first = `Copy of ${name}`;
  if (!used.has(first.toLowerCase())) return first;
  for (let n = 2; ; n++) {
    const next = `${first} (${n})`;
    if (!used.has(next.toLowerCase())) return next;
  }
}

/** Whom a template is for. */
export const forLabel = (t: Pick<Template, "platform" | "hospitalId" | "hospitalName">): string =>
  t.platform ? "Preopsis's" : t.hospitalId ? `${t.hospitalName} only` : "Every hospital";

/**
 * What a document must load beyond the episode and its HQ, from its blocks: every read of patient
 * data is an audit row, so nothing is read for a block the template hasn't got.
 */
export function needs(blocks: TemplateBlock[]): { observations: boolean; assessments: boolean; tasks: boolean; files: boolean; proms: boolean } {
  const has = (kind: string) => blocks.some((b) => b.kind === kind);
  return { observations: has("observations"), assessments: has("assessments"), tasks: has("tasks"), files: has("files"), proms: has("proms") };
}
