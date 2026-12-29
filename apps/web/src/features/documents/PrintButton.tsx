// The POA Summary's Print (S55 answers 2): it opens the hospital's default document (the hospital
// setting documents.default; Preopsis's "Full POA" until an admin chooses one), where Print and
// Download PDF make the PDF. The web page itself is no longer printed. Go marks the default in the
// hospital's list of templates; listing them reads no patient data.
import { useState } from "react";
import { useNavigate } from "react-router";
import { Button, Stack, Text } from "@mantine/core";
import { IconPrinter } from "@tabler/icons-react";
import { api } from "@/lib/api";
import { canEdit, useHospital } from "@/lib/auth";
import type { OfferedTemplate } from "./templates";

export function PrintButton({ base, path }: { base: string; path: string }) {
  const editable = canEdit(useHospital()); // S65: support reads a document, never prints one
  const navigate = useNavigate();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const open = async () => {
    setBusy(true);
    try {
      const def = (await api<OfferedTemplate[]>(`${base}/document-templates`)).find((t) => t.default);
      if (!def) {
        setError("This hospital has no document to print yet. An admin can add a template.");
        return;
      }
      navigate(`${path}/documents/${def.id}`);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  if (!editable) return null;
  return (
    <Stack gap={4} align="flex-end">
      <Button leftSection={<IconPrinter size={16} />} onClick={open} loading={busy}>Print</Button>
      {error && <Text size="sm" c="red.8" role="alert">{error}</Text>}
    </Stack>
  );
}
