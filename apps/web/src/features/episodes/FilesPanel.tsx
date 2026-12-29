// The episode page's Files card (plan C8, session S50; FIL-01, FIL-03, FIL-05): Add a file (choose
// it, then Hospital only or Shared with the patient; a type not on the list, an empty file or one
// over 25 MB is explained before anything is sent), with its progress; then the list, newest
// first: name, size, who, when and who can see it, with Download, Share / Stop sharing and Remove
// (a reason). A patient's own upload (S51) says "Uploaded by the patient" and stays shared with them:
// staff can only remove it. A removed file stays, struck through, with who, when and why, and can't be
// downloaded. Nothing is ever shown inside our site: Download saves the file (A-14).
//
// The upload goes straight to storage: Go signs a form (…/files/upload-url), the browser posts the
// file to it, then Go records it (…/files), checking it arrived and that its first bytes are its
// type's. A cancelled or archived episode's files are listed and downloaded only. With files off
// at the hospital (filesOn false) the card isn't shown and the routes aren't called.
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { Alert, Badge, Button, Card, FileInput, Group, Progress, Radio, Stack, Text, TextInput, Title } from "@mantine/core";
import { api, ApiError } from "@/lib/api";
import { useReadOnly } from "./readOnly";
import type { Episode } from "./types";
import {
  acceptList, addedLine, checkFile, DOWNLOAD_FAILED, fileLabel, postUpload, removedLine, startDownload, uploadBody, visibilityLabel, type FileRow, type FilesView,
} from "./files";

/**
 * The episode's files, loaded again after each change; null while loading, "off" with files off.
 * `on` is the episode's filesOn (undefined until it's loaded): off, the route isn't called, as a
 * refused call would write an audit row on each page open.
 */
export function useFiles(path: string, on: boolean | undefined) {
  const [view, setView] = useState<FilesView | null | "off">(null);
  const [error, setError] = useState("");
  const load = useCallback(
    () =>
      api<FilesView>(`${path}/files`)
        .then((v) => {
          setView(v);
          setError("");
        })
        .catch((e: Error) => {
          // Turned off while the page was open: the card goes, as observations' and assessments' do.
          if (e instanceof ApiError && e.status === 403) setView("off");
          else setError(e.message);
        }),
    [path],
  );
  useEffect(() => {
    if (on) load();
  }, [load, on]);
  return { view: on === false ? ("off" as const) : view, error, load };
}

export function FilesPanel({ path, episode, files, onChanged }: {
  path: string; episode: Episode; files: ReturnType<typeof useFiles>; onChanged: () => void;
}) {
  const { view, error, load } = files;
  const readOnly = useReadOnly(episode.status); // cancelled or archived (S22), or Preopsis support (S65)
  if (view === "off") return null;
  const changed = () => {
    load();
    onChanged(); // the General notes line
  };
  return (
    <Card withBorder data-testid="files">
      <Title order={4}>Files</Title>
      {error && <Alert color="red" mt="xs">{error}</Alert>}
      {view && (
        <Stack gap="sm" mt="xs">
          {!readOnly && <AddFile path={path} view={view} onAdded={changed} />}
          {view.files.length === 0 ? (
            <Text size="sm" c="dimmed">No files yet.</Text>
          ) : (
            <Stack gap={6} data-testid="file-list">
              {view.files.map((f) => <FileEntry key={f.id} f={f} path={path} readOnly={readOnly} onChanged={changed} />)}
            </Stack>
          )}
        </Stack>
      )}
    </Card>
  );
}

function AddFile({ path, view, onAdded }: { path: string; view: FilesView; onAdded: () => void }) {
  const [file, setFile] = useState<File | null>(null);
  const [visibility, setVisibility] = useState("");
  const [progress, setProgress] = useState<number | null>(null);
  const [error, setError] = useState("");
  const choose = (f: File | null) => {
    setError("");
    if (f) {
      const checked = checkFile(f.name, f.size, view);
      if ("error" in checked) {
        setFile(null);
        setError(`${f.name}: ${checked.error}`); // before anything is sent (FIL-03)
        return;
      }
    }
    setFile(f);
  };
  const upload = async (ev: FormEvent) => {
    ev.preventDefault();
    if (progress !== null) return;
    if (!file) return setError("Choose a file first.");
    const checked = checkFile(file.name, file.size, view);
    if ("error" in checked) return setError(checked.error);
    if (!visibility) return setError("Choose who can see the file.");
    const meta = { name: file.name, contentType: checked.contentType, size: file.size };
    setError("");
    setProgress(0);
    try {
      const signed = await api<{ key: string; name: string; url: string; fields: Record<string, string> }>(`${path}/files/upload-url`, {
        method: "POST", body: JSON.stringify(meta),
      });
      await postUpload(signed.url, uploadBody(signed.fields, file), setProgress);
      await api(`${path}/files`, { method: "POST", body: JSON.stringify({ ...meta, key: signed.key, visibility }) });
      setFile(null);
      setVisibility("");
      onAdded();
    } catch (err) {
      setError((err as Error).message);
      // Go refused the file itself (its type, size or contents): clear it, as the checks before
      // sending do; a network failure keeps it, to try again.
      if (err instanceof ApiError && err.status === 400) setFile(null);
    } finally {
      setProgress(null);
    }
  };
  const uploading = progress !== null;
  return (
    <Card withBorder component="form" onSubmit={upload} noValidate bg="gray.0" data-testid="file-add">
      <Stack gap="sm">
        <FileInput label="Add a file" placeholder="Choose a file" accept={acceptList(view)} value={file} onChange={choose} clearable
          description={`${view.types.map((t) => t.label).join(", ")}; up to ${Math.round(view.maxSize / 1_000_000)} MB.`} disabled={uploading} />
        <Radio.Group label="Who can see it?" value={visibility} onChange={setVisibility}>
          <Group mt={4}>
            <Radio value="hospital" label="Hospital only" disabled={uploading} />
            <Radio value="shared" label="Shared with the patient" disabled={uploading} />
          </Group>
        </Radio.Group>
        {uploading && <Progress value={Math.round((progress ?? 0) * 100)} aria-label="Upload progress" data-testid="file-progress" />}
        {error && <Text size="sm" c="red" role="alert">{error}</Text>}
        <Group>
          <Button type="submit" loading={uploading}>Upload</Button>
        </Group>
      </Stack>
    </Card>
  );
}

function FileEntry({ f, path, readOnly, onChanged }: { f: FileRow; path: string; readOnly: boolean; onChanged: () => void }) {
  const [removing, setRemoving] = useState(false);
  const [reason, setReason] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const removed = !!f.removedAt;
  const run = async (fn: () => Promise<unknown>) => {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      await fn();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  };
  const download = () =>
    run(async () => {
      try {
        const { url } = await api<{ url: string }>(`${path}/files/${f.id}/download`);
        startDownload(url, () => setError(DOWNLOAD_FAILED));
      } catch (err) {
        if (err instanceof ApiError && err.status === 409) onChanged(); // removed in another tab: show it so
        throw err;
      }
    });
  const share = (visibility: FileRow["visibility"]) =>
    run(async () => {
      try {
        await api(`${path}/files/${f.id}/visibility`, { method: "PUT", body: JSON.stringify({ visibility }) });
      } finally {
        onChanged(); // a 409 (another tab changed it): show the list as it is now
      }
    });
  const remove = (ev: FormEvent) => {
    ev.preventDefault();
    if (!reason.trim()) return setError("Say why the file is removed.");
    run(async () => {
      await api(`${path}/files/${f.id}/remove`, { method: "POST", body: JSON.stringify({ reason: reason.trim() }) });
      setRemoving(false);
      onChanged();
    });
  };
  return (
    <div data-testid="file" data-removed={removed ? "true" : "false"}>
      <Group justify="space-between" wrap="nowrap" align="flex-start">
        <div style={{ minWidth: 0, overflowWrap: "anywhere" }}>
          <Group gap="xs">
            <Text size="sm" fw={600} td={removed ? "line-through" : undefined} c={removed ? "dimmed" : undefined}>{f.name}</Text>
            <Badge size="xs" variant="light" color={f.uploadedByPatient ? "blue" : f.visibility === "shared" ? "teal" : "gray"}>{fileLabel(f)}</Badge>
            {removed && <Badge size="xs" color="gray" variant="outline">Removed</Badge>}
          </Group>
          <Text size="xs" c="dimmed" td={removed ? "line-through" : undefined}>{addedLine(f)}</Text>
          {removed && <Text size="xs" c="dimmed" data-testid="file-removed">{removedLine(f)}</Text>}
        </div>
        {!removed && !removing && (
          <Group gap={4} wrap="nowrap" style={{ flexShrink: 0 }}>
            <Button size="xs" variant="subtle" onClick={download} disabled={busy} aria-label={`Download ${f.name}`}>Download</Button>
            {/* A patient's own upload stays shared with them (S51): staff can only remove it. */}
            {!readOnly && !f.uploadedByPatient && (f.visibility === "hospital" ? (
              <Button size="xs" variant="subtle" color="gray" onClick={() => share("shared")} disabled={busy} aria-label={`Share ${f.name} with the patient`}>
                Share with the patient
              </Button>
            ) : (
              <Button size="xs" variant="subtle" color="gray" onClick={() => share("hospital")} disabled={busy} aria-label={`Stop sharing ${f.name}`}>
                Stop sharing
              </Button>
            ))}
            {!readOnly && (
              <Button size="xs" variant="subtle" color="red" onClick={() => { setRemoving(true); setReason(""); setError(""); }} aria-label={`Remove ${f.name}`}>
                Remove
              </Button>
            )}
          </Group>
        )}
      </Group>
      {removing && !removed && (
        <Card withBorder component="form" onSubmit={remove} noValidate mt="xs" bg="gray.0" data-testid="file-remove-form">
          <Stack gap="sm">
            <TextInput label="Why is it removed?" maxLength={1000} value={reason} onChange={(e) => setReason(e.currentTarget.value)} autoFocus />
            <Text size="xs" c="dimmed">It stays in the list, struck through, and is kept for the record. The patient won&apos;t see it.</Text>
            {error && <Text size="sm" c="red" role="alert">{error}</Text>}
            <Group gap="xs">
              <Button type="submit" color="red" variant="light" loading={busy}>Remove file</Button>
              <Button variant="default" onClick={() => { setRemoving(false); setError(""); }}>Back</Button>
            </Group>
          </Stack>
        </Card>
      )}
      {error && !removing && <Text size="sm" c="red" role="alert">{error}</Text>}
    </div>
  );
}

/** The POA Summary's Files list (FIL-05): name, who, when and who can see it; a removed one struck through. */
export function FilesList({ files }: { files: ReturnType<typeof useFiles> }) {
  const { view, error } = files;
  if (view === "off") return null;
  if (error) return <Text size="sm" c="red">Couldn&apos;t be loaded: {error}</Text>;
  if (!view) return <Text size="sm" c="dimmed">Loading…</Text>;
  if (view.files.length === 0) return <Text size="sm" c="dimmed">No files.</Text>;
  return (
    <Stack gap={4} data-testid="poa-files">
      {view.files.map((f) => (
        <div key={f.id} data-testid="poa-file">
          <Text size="sm" td={f.removedAt ? "line-through" : undefined}>
            <b>{f.name}</b> · {f.uploadedByPatient ? addedLine(f) : `${visibilityLabel(f.visibility)} · ${addedLine(f)}`}
          </Text>
          {f.removedAt && <Text size="xs" c="dimmed">{removedLine(f)}</Text>}
        </div>
      ))}
    </Stack>
  );
}
