// How SurveyJS draws the HQ's "Upload a file" question (plan C8, session S52; FIL-02, FIL-03, A-14),
// in every survey. It replaces SurveyJS's own file box, which keeps the file in the answers and shows
// a picture inside our site: here the answer holds only each file's id and name, and a file is
// never shown, only named, with Download for staff (an attachment). What it offers depends on the
// survey's handler (handlers.ts): upload (the patient's form, Fill in for the patient), download
// (Validate), or a name only (the Preview and test cases). Importing this file registers it, so every
// page that shows a survey imports it once.
import { createElement, useEffect, useState } from "react";
import { ReactQuestionFactory, SurveyQuestionElementBase } from "survey-react-ui";
import type { QuestionFileModel } from "survey-core";
import { Alert, Button, FileButton, Group, Progress, Stack, Text, TextInput } from "@mantine/core";
import { IconCamera, IconFile, IconUpload } from "@tabler/icons-react";
import { fileItems, withFile, withoutFile, type FileItem } from "@poised/clinical";
import { acceptList } from "@/features/episodes/files";
import { checkChosen, PHOTO_ACCEPT } from "@/features/patient/files";
import { fileHandlerOf, uploadNote, type FileHandler, type FileUploads } from "./handlers";
import { FileDownload } from "./FileDownload";

export class SurveyQuestionFileAnswer extends SurveyQuestionElementBase {
  protected get question(): QuestionFileModel {
    return this.questionBase as unknown as QuestionFileModel;
  }

  protected renderElement() {
    const q = this.question;
    return <FileAnswer q={q} value={q.value} readOnly={q.isReadOnly} handler={fileHandlerOf(q.survey)} />;
  }
}

ReactQuestionFactory.Instance.registerQuestion("file", (props) => createElement(SurveyQuestionFileAnswer, props));

type Props = { q: QuestionFileModel; value: unknown; readOnly: boolean; handler?: FileHandler };

function FileAnswer({ q, value, readOnly, handler }: Props) {
  const items = fileItems(value);
  const several = !!q.allowMultiple;
  const canAdd = !readOnly && (several || items.length === 0) && handler?.kind !== "download";
  const remove = (i: number) => {
    q.value = withoutFile(q.value, i);
  };
  return (
    // sj-file-question: its words wrap (SurveyJS's question container doesn't; S52 test report 1, F1).
    <Stack gap="xs" className="sj-file-question" data-testid={`file-question-${q.name}`}>
      {items.length === 0 && (readOnly || handler?.kind === "download") && <Text size="sm" c="dimmed">No file added.</Text>}
      {items.map((f, i) => (
        <FileLine key={`${f.fileId ?? ""}${i}`} file={f} handler={handler} onRemove={readOnly || handler?.kind === "download" ? undefined : () => remove(i)} />
      ))}
      {canAdd && (handler?.kind === "upload" ? (
        <AddUpload q={q} handler={handler} several={several} />
      ) : (
        <AddName onAdd={(name) => (q.value = withFile(q.value, { name }, several))} />
      ))}
    </Stack>
  );
}

/** One file: its name, with Download (staff) or Remove (the form, before sending), never the file. */
function FileLine({ file, handler, onRemove }: { file: FileItem; handler?: FileHandler; onRemove?: () => void }) {
  const [confirming, setConfirming] = useState(false);
  return (
    <div data-testid="file-answer">
      <Group gap="xs" wrap="nowrap" justify="space-between" align="flex-start">
        <Group gap="xs" wrap="nowrap" style={{ minWidth: 0 }}>
          <IconFile size={18} style={{ flexShrink: 0 }} aria-hidden />
          <Text size="sm" fw={600} style={{ overflowWrap: "anywhere" }}>{file.name}</Text>
        </Group>
        {handler?.kind === "download" && file.fileId && <FileDownload name={file.name} link={() => handler.link(file.fileId!)} />}
        {onRemove && !confirming && (
          <Button size="compact-sm" variant="subtle" color="red" onClick={() => (handler?.kind === "upload" ? setConfirming(true) : onRemove())}
            aria-label={`Remove ${file.name}`} style={{ flexShrink: 0 }}>
            Remove
          </Button>
        )}
      </Group>
      {onRemove && confirming && (
        <Group gap="xs" mt={4} data-testid="file-answer-remove">
          <Text size="sm">Remove this file? The hospital won&apos;t keep it.</Text>
          <Button size="compact-sm" color="red" onClick={onRemove}>Yes, remove it</Button>
          <Button size="compact-sm" variant="default" onClick={() => setConfirming(false)}>Keep it</Button>
        </Group>
      )}
    </div>
  );
}

/** The patient's form: Take a photo or Choose a file, checked, then uploaded at once. */
function AddUpload({ q, handler, several }: { q: QuestionFileModel; handler: FileUploads; several: boolean }) {
  const [progress, setProgress] = useState<number | null>(null);
  const [error, setError] = useState("");
  const { rules, hospital } = handler;
  // While a file is uploading, Next and Finish wait for it (SurveyJS's own check).
  useEffect(() => {
    q.waitForUpload = true;
  }, [q]);

  if (!rules.on) return <Text size="sm" c="dimmed">{hospital} isn&apos;t taking files here at the moment.</Text>;

  const choose = async (f: File | null) => {
    if (!f || progress !== null) return;
    setError("");
    const checked = checkChosen(f.name, f.size, rules);
    if ("error" in checked) return setError(checked.error); // before anything is sent (FIL-03)
    setProgress(0);
    q.isUploading = true;
    try {
      const item = await handler.upload(f, checked.contentType, setProgress);
      q.value = withFile(q.value, item, several);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      q.isUploading = false;
      setProgress(null);
    }
  };
  const uploading = progress !== null;
  return (
    <Stack gap="xs" data-testid="file-question-add">
      <Group gap="xs">
        <FileButton onChange={choose} accept={PHOTO_ACCEPT} capture="environment" disabled={uploading}
          inputProps={{ "data-testid": "file-question-photo", "aria-label": "Take a photo" } as never}>
          {(props) => <Button {...props} size="sm" variant="default" leftSection={<IconCamera size={16} />}>Take a photo</Button>}
        </FileButton>
        <FileButton onChange={choose} accept={acceptList(rules)} disabled={uploading}
          inputProps={{ "data-testid": "file-question-choose", "aria-label": "Choose a file" } as never}>
          {(props) => <Button {...props} size="sm" variant="default" leftSection={<IconUpload size={16} />}>Choose a file</Button>}
        </FileButton>
      </Group>
      <Text size="xs" c="dimmed">{uploadNote(hospital, rules)}</Text>
      {uploading && <Progress value={Math.round((progress ?? 0) * 100)} aria-label="Upload progress" />}
      {error && <Alert color="red" p="xs" role="alert" data-testid="file-question-error">{error}</Alert>}
    </Stack>
  );
}

/** The Preview and test cases: nothing is uploaded, the box takes a name only. */
function AddName({ onAdd }: { onAdd: (name: string) => void }) {
  const [name, setName] = useState("");
  const add = () => {
    if (!name.trim()) return;
    onAdd(name.trim());
    setName("");
  };
  return (
    <Stack gap={4} data-testid="file-question-name">
      <Group gap="xs" align="flex-end" wrap="nowrap">
        <TextInput size="sm" label="File name" placeholder="photo.jpg" value={name} onChange={(e) => setName(e.currentTarget.value)}
          onKeyDown={(e) => e.key === "Enter" && (e.preventDefault(), add())} style={{ flex: 1 }} />
        <Button size="sm" variant="default" onClick={add} disabled={!name.trim()}>Add</Button>
      </Group>
      <Text size="xs" c="dimmed">In the preview nothing is uploaded: type a file&apos;s name to answer.</Text>
    </Stack>
  );
}
