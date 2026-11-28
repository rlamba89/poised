// The Settings page's "Default document" (S55 answers 2): the templates a trust's default, or one
// hospital's, may name. Go checks the choice again (checkDocumentTemplates) and sends the list
// (settingsView.documentTemplates: active templates only).

/** A template the default document may name (Go: documentChoice). `platformDefault`: Preopsis's default document. */
export type DocumentTemplateChoice = { id: string; name: string; platform: boolean; hospitalId: string | null; platformDefault: boolean };

/**
 * What's used while none is chosen: Preopsis's default document, by the template marked, not by a
 * name (verification 1, V-2); with it retired, Go opens the first template offered.
 */
function fallback(templates: DocumentTemplateChoice[]): string {
  const marked = templates.find((t) => t.platformDefault);
  return marked ? `Preopsis's “${marked.name}”` : "the first template offered";
}

/**
 * The choices: none (Preopsis's Full POA), Preopsis's templates, the trust's for every hospital,
 * and, for one hospital (`hospitalId`), its own. A value no longer offered (retired) stays, named so.
 */
export function documentChoices(templates: DocumentTemplateChoice[], hospitalId: string | null, value: string): { value: string; label: string }[] {
  const none = fallback(templates);
  const out = [{ value: "", label: `None chosen: ${none}` }];
  for (const t of templates) {
    if (t.hospitalId !== null && t.hospitalId !== hospitalId) continue;
    out.push({ value: t.id, label: t.platform ? `${t.name} (Preopsis's)` : t.name });
  }
  if (value && !out.some((c) => c.value === value)) out.push({ value, label: `A retired template: ${none} is used` });
  return out;
}

/** A value in words, for the read-only view. */
export const documentName = (templates: DocumentTemplateChoice[], value: unknown): string =>
  templates.find((t) => t.id === value)?.name ?? fallback(templates);
