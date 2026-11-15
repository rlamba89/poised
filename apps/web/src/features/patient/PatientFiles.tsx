// The patient's Files for one episode (plan C8, session S51; FIL-02), on its card on their home
// (S51 answers 2), under Information: a Files button that opens the files the hospital has shared
// with them and their own uploads, each with Download (saved, never shown inside our site, A-14),
// then Add a file: Take a photo (the phone offers its camera) or Choose a file. A chosen file is
// checked first (its type and size, in plain words, before anything is sent), then shown with
// "Send to the hospital", since it can't be taken back (S51 answers 3: they ask the hospital).
// The upload goes straight to storage with a form Go signs, then Go records it, as on the staff side.
//
// Everything shown came from the hospital or the patient, as plain text (React escapes it).
import { useState } from "react";
import { Alert, Button, FileButton, Group, Loader, Progress, Stack, Text } from "@mantine/core";
import { IconChevronDown, IconChevronUp, IconFile, IconCamera, IconUpload } from "@tabler/icons-react";
import { api, ApiError } from "@/lib/api";
import { acceptList, DOWNLOAD_FAILED, postUpload, startDownload, uploadBody } from "@/features/episodes/files";
import { checkChosen, patientFileLine, PHOTO_ACCEPT, type PatientFile, type PatientFilesView } from "./files";

export function PatientFiles({ episodeId, hospital }: { episodeId: string; hospital: string }) {
  const [open, setOpen] = useState(false);
  const [view, setView] = useState<PatientFilesView | null>(null);
  const [error, setError] = useState("");
  const path = `/p/episodes/${episodeId}/files`;

  const load = () =>
    api<PatientFilesView>(path)
      .then((v) => {
        setView(v);
        setError("");
      })
      .catch((e: Error) => setError(e.message));

  const toggle = () => {
    if (!open && !view) {
      setError("");
      load();
    }
    setOpen(!open);
  };

  return (
    <div data-testid="home-files">
      <Button variant="light" size="sm" onClick={toggle} aria-expanded={open}
        rightSection={open ? <IconChevronUp size={16} /> : <IconChevronDown size={16} />}>
        Files
      </Button>
      {open && (
        <Stack gap="md" mt="sm" data-testid="home-files-list">
          {error && <Alert color="red" p="xs">{error}</Alert>}
          {!view && !error && <Loader size="sm" />}
          {view && (
            <>
              {view.files.length === 0 ? (
                <Text size="sm" c="dimmed">There are no files here yet.</Text>
              ) : (
                <Stack gap="sm">
                  {view.files.map((f) => <FileRow key={f.id} f={f} path={path} hospital={hospital} />)}
                </Stack>
              )}
              <AddFile path={path} view={view} hospital={hospital} onSent={load} />
            </>
          )}
        </Stack>
      )}
    </div>
  );
}

function FileRow({ f, path, hospital }: { f: PatientFile; path: string; hospital: string }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const download = async () => {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      const { url } = await api<{ url: string }>(`${path}/${f.id}/download`);
      startDownload(url, () => setError(DOWNLOAD_FAILED));
    } catch (e) {
      // 404: the hospital stopped sharing or removed it since the list was loaded.
      setError(e instanceof ApiError && e.status === 404 ? "This file isn't available any more. Please reload the page." : (e as Error).message);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div data-testid="patient-file">
      <Group gap="xs" wrap="nowrap" align="flex-start" justify="space-between">
        <Group gap="xs" wrap="nowrap" align="flex-start" style={{ minWidth: 0 }}>
          <IconFile size={20} style={{ flexShrink: 0, marginTop: 2 }} aria-hidden />
          <div style={{ minWidth: 0 }}>
            <Text size="sm" fw={600} style={{ overflowWrap: "anywhere" }}>{f.name}</Text>
            <Text size="xs" c="dimmed">{patientFileLine(f, hospital)}</Text>
          </div>
        </Group>
        <Button size="compact-sm" variant="default" onClick={download} loading={busy} aria-label={`Download ${f.name}`} style={{ flexShrink: 0 }}>
          Download
        </Button>
      </Group>
      {error && <Text size="sm" c="red" role="alert" mt={4}>{error}</Text>}
    </div>
  );
}

function AddFile({ path, view, hospital, onSent }: { path: string; view: PatientFilesView; hospital: string; onSent: () => void }) {
  const [file, setFile] = useState<File | null>(null);
  const [progress, setProgress] = useState<number | null>(null);
  const [error, setError] = useState("");
  const [sent, setSent] = useState("");
  const uploading = progress !== null;

  const choose = (f: File | null) => {
    setError("");
    setSent("");
    if (!f) return;
    const checked = checkChosen(f.name, f.size, view);
    if ("error" in checked) {
      setFile(null);
      setError(checked.error); // before anything is sent (FIL-03)
      return;
    }
    setFile(f);
  };

  const send = async () => {
    if (!file || uploading) return;
    const checked = checkChosen(file.name, file.size, view);
    if ("error" in checked) return setError(checked.error);
    const meta = { name: file.name, contentType: checked.contentType, size: file.size };
    setError("");
    setProgress(0);
    try {
      const signed = await api<{ key: string; url: string; fields: Record<string, string> }>(`${path}/upload-url`, {
        method: "POST", body: JSON.stringify(meta),
      });
      await postUpload(signed.url, uploadBody(signed.fields, file), setProgress);
      await api(path, { method: "POST", body: JSON.stringify({ ...meta, key: signed.key }) });
      setSent(file.name);
      setFile(null);
      onSent();
    } catch (e) {
      setError((e as Error).message);
      // Go refused the file itself (its type, size or contents): choose again. A network failure keeps it.
      if (e instanceof ApiError && e.status === 400) setFile(null);
    } finally {
      setProgress(null);
    }
  };

  const types = view.types.map((t) => t.label).join(", ");
  return (
    <Stack gap="xs" data-testid="patient-file-add">
      <Text size="sm" fw={600}>Add a file</Text>
      <Text size="xs" c="dimmed">
        Send {hospital} a photo or a document ({types}; up to {Math.round(view.maxSize / 1_000_000)} MB).
      </Text>
      {!file && (
        <Group gap="xs">
          <FileButton onChange={choose} accept={PHOTO_ACCEPT} capture="environment" disabled={uploading}
            inputProps={{ "data-testid": "patient-file-photo", "aria-label": "Take a photo" } as never}>
            {(props) => <Button {...props} size="sm" variant="default" leftSection={<IconCamera size={16} />}>Take a photo</Button>}
          </FileButton>
          <FileButton onChange={choose} accept={acceptList(view)} disabled={uploading}
            inputProps={{ "data-testid": "patient-file-choose", "aria-label": "Choose a file" } as never}>
            {(props) => <Button {...props} size="sm" variant="default" leftSection={<IconUpload size={16} />}>Choose a file</Button>}
          </FileButton>
        </Group>
      )}
      {file && (
        <Stack gap="xs" data-testid="patient-file-chosen">
          <Text size="sm" style={{ overflowWrap: "anywhere" }}>{file.name}</Text>
          <Text size="xs" c="dimmed">Once it&apos;s sent, you can&apos;t remove it yourself. To have it removed, contact {hospital}.</Text>
          {uploading && <Progress value={Math.round((progress ?? 0) * 100)} aria-label="Upload progress" />}
          <Group gap="xs">
            <Button size="sm" onClick={send} loading={uploading}>Send to the hospital</Button>
            <Button size="sm" variant="subtle" onClick={() => { setFile(null); setError(""); }} disabled={uploading}>Cancel</Button>
          </Group>
        </Stack>
      )}
      {error && <Alert color="red" p="xs" role="alert" data-testid="patient-file-error">{error}</Alert>}
      {sent && <Alert color="green" p="xs" data-testid="patient-file-sent">{sent} has been sent to {hospital}.</Alert>}
    </Stack>
  );
}
