// A document's Print and Download PDF (S55, DOC-02, D-3). Each press first records it (POST
// …/documents/<template>/printed: one audit row, S55 answers 3), then builds the PDF in the browser
// with React-PDF (DocumentPdf.tsx, loaded only now). Download PDF saves the file; Print opens the
// same PDF in a new tab, where the browser's PDF viewer prints it. Nothing is printed from the web
// page itself.
import { useState } from "react";
import { Button, Group, Stack, Text } from "@mantine/core";
import { IconDownload, IconPrinter } from "@tabler/icons-react";
import type { DocBlock } from "@poised/clinical";
import { api } from "@/lib/api";
import { canEdit, useHospital, useMe } from "@/lib/auth";
import { nationalIdLabel, paperSize } from "@/lib/config";
import { formatDate, formatDateTime, formatDay } from "@/lib/format";
import { patientName, type Episode } from "@/features/episodes/types";
import { localDay, pageFooter, pageHeader, paperBlocks, pdfFileName } from "./paper";
import type { OfferedTemplate } from "./templates";
import { deliverPdf } from "./deliver";

type How = "print" | "download";

export function PdfButtons({ path, template, episode: e, blocks }: {
  path: string; template: OfferedTemplate; episode: Episode; blocks: DocBlock[];
}) {
  const me = useMe();
  // S65: each press records that the document was printed, which Preopsis support is refused, so
  // support reads the document on screen and makes no paper copy of it.
  const editable = canEdit(useHospital());
  const [busy, setBusy] = useState<How | null>(null);
  const [error, setError] = useState("");

  const make = async (how: How) => {
    setError("");
    const size = paperSize();
    if (!size) {
      setError("The paper size couldn't be loaded. Reload the page and try again.");
      return;
    }
    // Print's tab is opened now, while the click still counts: a tab opened after the PDF is made
    // would be blocked as a pop-up. It shows a line until the PDF replaces it.
    const tab = how === "print" ? window.open("", "_blank") : null;
    if (how === "print" && !tab) {
      setError("Your browser blocked the new tab. Allow pop-ups for this site, or use Download PDF and print the file.");
      return;
    }
    if (tab) {
      tab.document.title = "Preparing the PDF…";
      tab.document.body.textContent = "Preparing the PDF…";
    }
    setBusy(how);
    try {
      await api(`${path}/documents/${template.id}/printed`, { method: "POST" });
      const now = new Date();
      const name = patientName(e);
      const { pdfBlob } = await import("./DocumentPdf");
      const blob = await pdfBlob(paperBlocks(blocks, formatDay), {
        paperSize: size,
        title: template.name,
        author: me.user.name,
        header: pageHeader({
          name, dateOfBirth: formatDate(e.dateOfBirth), nationalIdLabel: nationalIdLabel(), nationalId: e.nationalId ?? "", hospitalNumber: e.hospitalNumber,
        }),
        footer: pageFooter({ templateName: template.name, generatedAt: formatDateTime(now.toISOString()), generatedBy: me.user.name }),
      });
      deliverPdf(blob, tab ? { tab } : { fileName: pdfFileName(template.name, name, localDay(now)) });
    } catch (err) {
      tab?.close();
      setError((err as Error).message || "The PDF couldn't be made. Please try again.");
    } finally {
      setBusy(null);
    }
  };

  if (!editable) {
    return <Text size="xs" c="dimmed" ta="right" maw={420} data-testid="pdf-help">Preopsis support can read this document but not print or download it.</Text>;
  }
  return (
    <Stack gap={4} align="flex-end" maw={420}>
      <Group gap="xs">
        <Button variant="default" leftSection={<IconDownload size={16} />} onClick={() => make("download")} loading={busy === "download"} disabled={busy !== null}>
          Download PDF
        </Button>
        <Button leftSection={<IconPrinter size={16} />} onClick={() => make("print")} loading={busy === "print"} disabled={busy !== null}>
          Print
        </Button>
      </Group>
      <Text size="xs" c="dimmed" ta="right" data-testid="pdf-help">
        Download PDF saves this document as a PDF file. Print opens the same PDF in a new tab: print it from there.
      </Text>
      {error && <Text size="sm" c="red.8" role="alert" ta="right">{error}</Text>}
    </Stack>
  );
}
