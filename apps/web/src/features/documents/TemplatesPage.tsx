// The Templates page (S54, DOC-01/03): one component for the trust's templates (…/document-templates,
// for its admins) and Preopsis's ready-made ones in the platform admin's console
// (/admin/document-templates). The list, New, Copy, Retire and Offer again; a template's blocks are
// edited on its own page (TemplateEditor). A template is never deleted: a retired one isn't
// offered to clinicians any more. The forms are inline, not modals (decisions.md §4).
import { useCallback, useEffect, useState } from "react";
import { Link, useNavigate } from "react-router";
import { Alert, Badge, Button, Card, Center, Group, Loader, NativeSelect, Stack, Table, Text, TextInput, Title } from "@mantine/core";
import { IconPlus } from "@tabler/icons-react";
import { newBlock, type TemplateBlock } from "@poised/clinical";
import { api } from "@/lib/api";
import { formatDateTime } from "@/lib/format";
import { copyName, forLabel, type Template, type TemplateList } from "./templates";

const EVERY = "every"; // the "For" box's value for every hospital of the trust

/** What a new template starts with: enough to see something in the preview. */
const STARTER: TemplateBlock[] = [newBlock("header"), newBlock("patientDetails")];

type Form = { name: string; hospital: string; blocks: TemplateBlock[]; from: string };

export function TemplatesPage({ apiPath, pagePath, platform, support }: { apiPath: string; pagePath: string; platform: boolean; support?: boolean }) {
  const navigate = useNavigate();
  const [list, setList] = useState<TemplateList | null>(null);
  const [error, setError] = useState("");
  const [form, setForm] = useState<Form | null>(null);
  const [formError, setFormError] = useState("");
  const [busy, setBusy] = useState(false);

  const load = useCallback(
    () => api<TemplateList>(apiPath).then(setList).catch((e: Error) => setError(e.message)),
    [apiPath],
  );
  useEffect(() => {
    load();
  }, [load]);

  if (!list) return error ? <Alert color="red">{error}</Alert> : <Center h="40vh"><Loader /></Center>;

  const own = list.templates.filter((t) => t.platform === platform);
  const others = list.templates.filter((t) => t.platform !== platform); // Preopsis's, on a trust's page
  // Whom a new template may be for: every hospital (a whole-trust admin), or one of the user's hospitals.
  const forChoices = [
    ...(list.everyHospital ? [{ value: EVERY, label: "Every hospital" }] : []),
    ...list.hospitals.map((h) => ({ value: h.id, label: `${h.name} only` })),
  ];
  const openForm = (blocks: TemplateBlock[], name: string, from: string) => {
    setForm({ name, hospital: forChoices[0]?.value ?? EVERY, blocks, from });
    setFormError("");
  };

  const create = async () => {
    if (!form) return;
    setBusy(true);
    try {
      const made = await api<{ id: string }>(apiPath, {
        method: "POST",
        body: JSON.stringify({ name: form.name, blocks: form.blocks, hospitalId: platform || form.hospital === EVERY ? null : form.hospital }),
      });
      navigate(`${pagePath}/${made.id}`);
    } catch (e) {
      setFormError((e as Error).message);
      setBusy(false);
    }
  };

  const setRetired = async (t: Template, retired: boolean) => {
    try {
      await api(`${apiPath}/${t.id}`, { method: "PATCH", body: JSON.stringify({ retired, revision: t.revision }) });
      setError("");
    } catch (e) {
      setError((e as Error).message); // a stale one too: the list below is reloaded, so the next click works
    }
    load();
  };

  return (
    <Stack maw={960} mx="auto">
      <Group justify="space-between">
        <Title order={3}>Document templates</Title>
        {!form && !support && (
          <Button leftSection={<IconPlus size={16} />} onClick={() => openForm(STARTER, "", "")}>New template</Button>
        )}
      </Group>
      <Text size="sm" c="dimmed">
        {platform
          ? "Preopsis's ready-made templates. A hospital with no template of its own is offered these; a trust can copy one to start its own."
          : "A template is a list of blocks that makes a document for an episode, for example a GP letter. Clinicians open them from Documents on an episode."}
      </Text>
      {error && <Alert color="red" withCloseButton onClose={() => setError("")}>{error}</Alert>}

      {form && (
        <Card withBorder data-testid="template-form">
          <Stack gap="sm">
            <Text fw={600}>{form.from ? `Copy “${form.from}”` : "New template"}</Text>
            {formError && <Alert color="red">{formError}</Alert>}
            {/* autoFocus, not data-autofocus: this form is in the page, not a window (S67). */}
            <TextInput label="Name" placeholder="For example: GP letter" value={form.name} maxLength={100}
              onChange={(e) => setForm({ ...form, name: e.currentTarget.value })} autoFocus />
            {!platform && (
              <NativeSelect label="For" data={forChoices} value={form.hospital} onChange={(e) => setForm({ ...form, hospital: e.currentTarget.value })} />
            )}
            <Group gap="xs">
              <Button onClick={create} disabled={!form.name.trim() || busy}>{form.from ? "Make the copy" : "Create"}</Button>
              <Button variant="default" onClick={() => setForm(null)}>Cancel</Button>
            </Group>
          </Stack>
        </Card>
      )}

      {own.length === 0 ? (
        <Text c="dimmed" data-testid="no-templates">
          {platform ? "No templates yet." : "No templates of your own yet. Until there is one, clinicians are offered Preopsis's templates below."}
        </Text>
      ) : (
        <TemplateTable support={support} templates={own} pagePath={pagePath} showFor={!platform} names={list.templates.map((t) => t.name)}
          onCopy={(t, name) => openForm(t.blocks, name, t.name)} onRetire={setRetired} />
      )}

      {others.length > 0 && (
        <>
          <Title order={4} mt="md">Preopsis&apos;s templates</Title>
          <Text size="sm" c="dimmed">Ready-made. Clinicians at a hospital are offered these only while it has no template of its own.{support ? "" : " Copy one to change it."}</Text>
          <TemplateTable support={support} templates={others} pagePath={pagePath} showFor={false} names={list.templates.map((t) => t.name)}
            onCopy={(t, name) => openForm(t.blocks, name, t.name)} onRetire={setRetired} />
        </>
      )}
    </Stack>
  );
}

function TemplateTable({ support, templates, pagePath, showFor, names, onCopy, onRetire }: {
  support?: boolean; templates: Template[]; pagePath: string; showFor: boolean; names: string[];
  onCopy: (t: Template, name: string) => void; onRetire: (t: Template, retired: boolean) => void;
}) {
  return (
    <Table withTableBorder verticalSpacing="xs">
      <Table.Thead>
        <Table.Tr>
          <Table.Th>Name</Table.Th>
          {showFor && <Table.Th>For</Table.Th>}
          <Table.Th>Blocks</Table.Th>
          <Table.Th>Last changed</Table.Th>
          <Table.Th />
        </Table.Tr>
      </Table.Thead>
      <Table.Tbody>
        {templates.map((t) => (
          <Table.Tr key={t.id} data-testid={`template-row-${t.name}`}>
            <Table.Td>
              <Group gap="xs">
                <Text size="sm" fw={600} td={t.retired ? "line-through" : undefined}>{t.name}</Text>
                {t.retired && <Badge color="gray" variant="light">Retired</Badge>}
              </Group>
            </Table.Td>
            {showFor && <Table.Td><Text size="sm">{forLabel(t)}</Text></Table.Td>}
            <Table.Td><Text size="sm">{t.blocks.length}</Text></Table.Td>
            <Table.Td>
              <Text size="xs" c="dimmed">{formatDateTime(t.updatedAt)}{t.updatedByName ? ` by ${t.updatedByName}` : ""}</Text>
            </Table.Td>
            <Table.Td>
              <Group gap={6} justify="flex-end" wrap="nowrap">
                <Button component={Link} to={`${pagePath}/${t.id}`} size="compact-sm" variant="default">{t.editable && !t.retired ? "Edit" : "View"}</Button>
                {!support && <Button size="compact-sm" variant="default" onClick={() => onCopy(t, copyName(t.name, names))}>Copy</Button>}
                {t.editable && (
                  <Button size="compact-sm" variant="default" color={t.retired ? undefined : "red"} onClick={() => onRetire(t, !t.retired)}>
                    {t.retired ? "Offer again" : "Retire"}
                  </Button>
                )}
              </Group>
            </Table.Td>
          </Table.Tr>
        ))}
      </Table.Tbody>
    </Table>
  );
}
