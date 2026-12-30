// A table row that opens a page (the episodes list, the questionnaires list, a patient's episodes).
//
// The row is clickable with the mouse, as it always has been, and its first cell holds a real link
// so the keyboard reaches it with Tab and opens it with Enter (S67, WCAG 2.1.1 Keyboard; test
// report 1, F1: the rows were <tr onClick> with nothing focusable inside them, so a keyboard-only
// clinician could not open an episode at all).
//
// A click on that link, or on any other control in the row, belongs to the control: the row must
// not navigate as well, or the history would hold the same page twice and Back would need two
// presses.

/** The controls in a row that answer a click themselves. */
const CONTROLS = "a, button, input, [role='menuitem']";

/** What the browser hands us as the click's target: any element knows `closest`. */
type Clicked = { closest?: (selector: string) => unknown } | null | undefined;

export function rowOpens(target: Clicked): boolean {
  return !target?.closest?.(CONTROLS);
}
