// One file answer's Download button (S52), for Validate (FileQuestion.tsx) and the POA Summary: a
// short-lived link from Go, opened in a hidden frame (an attachment, never shown inside our site),
// one request at a time, with a refusal in plain words under it.
import { useState } from "react";
import { Button, Stack, Text } from "@mantine/core";
import { ApiError } from "@/lib/api";
import { DOWNLOAD_FAILED, startDownload } from "@/features/episodes/files";
import { downloadRefusal } from "./handlers";

export function FileDownload({ name, link, size = "compact-sm" }: { name: string; link: () => Promise<string>; size?: string }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const download = async () => {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      startDownload(await link(), () => setError(DOWNLOAD_FAILED));
    } catch (e) {
      setError(downloadRefusal(e instanceof ApiError ? e.status : undefined, (e as Error).message));
    } finally {
      setBusy(false);
    }
  };
  return (
    <Stack gap={2} align="flex-end" style={{ flexShrink: 0 }}>
      <Button className="sj-no-print" size={size} variant="default" onClick={download} loading={busy} aria-label={`Download ${name}`}>Download</Button>
      {error && <Text size="xs" c="red" role="alert">{error}</Text>}
    </Stack>
  );
}
