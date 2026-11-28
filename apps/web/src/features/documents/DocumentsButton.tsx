// The "Documents" button on the episode page and the POA Summary (S54 answers 4): the templates a
// clinician at this hospital may use (the trust's for it, or Preopsis's while it has none), each a
// link to the document at its own address. The list opens inline, not as a dropdown menu: testers'
// browser tabs can hide Mantine's dropdowns (decisions.md §4). Templates hold no patient data, so
// listing them writes no audit row.
import { useEffect, useState } from "react";
import { Link } from "react-router";
import { Anchor, Button, Paper, Stack, Text } from "@mantine/core";
import { IconFileDescription } from "@tabler/icons-react";
import { api } from "@/lib/api";
import type { OfferedTemplate } from "./templates";

export function DocumentsButton({ base, path }: { base: string; path: string }) {
  const [open, setOpen] = useState(false);
  const [list, setList] = useState<OfferedTemplate[] | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    if (!open) return;
    api<OfferedTemplate[]>(`${base}/document-templates`)
      .then((l) => {
        setList(l);
        setError("");
      })
      .catch((e: Error) => setError(e.message));
  }, [open, base]);
  return (
    <div style={{ position: "relative" }}>
      <Button variant="default" leftSection={<IconFileDescription size={16} />} aria-expanded={open} onClick={() => setOpen((o) => !o)}>
        Documents
      </Button>
      {open && (
        <Paper withBorder shadow="sm" p="sm" data-testid="documents-list" style={{ position: "absolute", right: 0, zIndex: 5, minWidth: 240 }}>
          <Stack gap={6}>
            {error && <Text size="sm" c="red.8">{error}</Text>}
            {!error && !list && <Text size="sm" c="dimmed">Loading…</Text>}
            {list?.length === 0 && <Text size="sm" c="dimmed">This hospital has no document templates yet.</Text>}
            {list?.map((t) => (
              <Anchor key={t.id} component={Link} to={`${path}/documents/${t.id}`} size="sm">
                {t.name}{t.default && <Text span size="xs" c="dimmed"> (default)</Text>}
              </Anchor>
            ))}
          </Stack>
        </Paper>
      )}
    </div>
  );
}
