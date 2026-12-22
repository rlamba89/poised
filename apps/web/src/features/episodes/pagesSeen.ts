// Validate vouches for a whole Question Set, so every page must have been opened first (S62: a set was
// validated from page 1 with an allergy and a difficult intubation unread on pages 2 and 3).

type Page = { name: string; title: string };

/** The pages shown that haven't been opened, in order. */
export const unopened = (pages: Page[], opened: ReadonlySet<string>): Page[] => pages.filter((p) => !opened.has(p.name));

/** What Validate says instead of validating: "Look at every page before you validate. Not opened yet: Allergies." */
export function unopenedText(pages: Page[]): string {
  return `Look at every page before you validate. Not opened yet: ${pages.map((p) => p.title || "a page with no title").join(", ")}.`;
}
