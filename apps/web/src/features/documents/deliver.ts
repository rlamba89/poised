// The last step of Print and Download PDF (S55): the PDF made in the browser is shown in the tab
// Print opened, or saved as a file. Either way its blob: address is freed a minute later, once the
// tab or the download has read it; this is a single-page app, so leaving the page wouldn't free it
// (verification 1, V-3).
const FREE_AFTER_MS = 60_000;

export function deliverPdf(blob: Blob, to: { tab: Window } | { fileName: string }, page?: Document): void {
  const url = URL.createObjectURL(blob);
  if ("tab" in to) {
    to.tab.location.href = url;
  } else {
    const doc = page ?? document;
    const a = doc.createElement("a");
    a.href = url;
    a.download = to.fileName;
    doc.body.append(a);
    a.click();
    a.remove();
  }
  setTimeout(() => URL.revokeObjectURL(url), FREE_AFTER_MS);
}
