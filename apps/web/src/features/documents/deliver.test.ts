import { afterEach, describe, expect, it, vi } from "vitest";
import { deliverPdf } from "./deliver";

describe("deliverPdf: the PDF shown in Print's tab or saved, then its address freed (verification 1, V-3)", () => {
  afterEach(() => vi.useRealTimers());

  function fakeUrls() {
    const made = vi.spyOn(URL, "createObjectURL").mockReturnValue("blob:pdf-1");
    const freed = vi.spyOn(URL, "revokeObjectURL").mockImplementation(() => undefined);
    return { made, freed };
  }

  it("shows it in the tab Print opened, and frees the address a minute later", () => {
    vi.useFakeTimers();
    const { freed } = fakeUrls();
    const tab = { location: { href: "about:blank" } } as unknown as Window;
    deliverPdf(new Blob(["%PDF-"]), { tab });
    expect(tab.location.href).toBe("blob:pdf-1");
    expect(freed).not.toHaveBeenCalled(); // the tab is still loading it
    vi.advanceTimersByTime(60_000);
    expect(freed).toHaveBeenCalledWith("blob:pdf-1");
  });

  it("saves it under its file name, and frees the address a minute later", () => {
    vi.useFakeTimers();
    const { freed } = fakeUrls();
    const link = { href: "", download: "", click: vi.fn(), remove: vi.fn() };
    const doc = { createElement: () => link, body: { append: vi.fn() } } as unknown as Document;
    deliverPdf(new Blob(["%PDF-"]), { fileName: "Full POA - Sam Sample - 2026-11-27.pdf" }, doc);
    expect(link).toMatchObject({ href: "blob:pdf-1", download: "Full POA - Sam Sample - 2026-11-27.pdf" });
    expect(link.click).toHaveBeenCalled();
    expect(link.remove).toHaveBeenCalled();
    vi.advanceTimersByTime(60_000);
    expect(freed).toHaveBeenCalledWith("blob:pdf-1");
  });
});
