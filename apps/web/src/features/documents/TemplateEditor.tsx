// One template's editor (S54, DOC-01): a simple list, not a free-form designer. Add a block from
// the fixed list, remove it, move it up or down, and set its options in a small form; the preview
// beside it shows the document with a made-up patient and follows every change. Save sends the
// whole template with the revision this page loaded; if someone else saved meanwhile, Go refuses
// it (409) and the page says so, with Reload. A template the user may only look at (Preopsis's on
// a trust's page, a retired one) shows the same page with nothing to change.
import { useCallback, useEffect, useMemo, useState } from "react";
import { Link } from "react-router";
import {
  ActionIcon, Alert, Anchor, Badge, Button, Card, Center, Checkbox, Group, Loader, NativeSelect, Radio, SimpleGrid, Stack, Text, TextInput, Title,
} from "@mantine/core";
import { IconArrowDown, IconArrowUp, IconTrash } from "@tabler/icons-react";
import {
  blockDef, checkTemplate, DOCUMENT_BLOCKS, documentBlocks, listValues, MAX_BLOCKS, newBlock, RECORD_BOXES_OPTION, RECORDS_BLOCK, SAMPLE_DOCUMENT,
  type BlockKind, type OptionSpec, type TemplateBlock,
} from "@poised/clinical";
import { api } from "@/lib/api";
import { nationalIdLabel } from "@/lib/config";
import { isStale, SaveError } from "@/features/episodes/StatusControl";
import { boxChoicesFor } from "./boxes";
import { DocumentView } from "./DocumentView";
import { forLabel, moveBlock, sameTemplate, setOption, toggleListValue, type Template, type TemplateList } from "./templates";

export function TemplateEditor({ apiPath, pagePath, templateId, support }: { apiPath: string; pagePath: string; templateId: string; support?: boolean }) {
  const [loaded, setLoaded] = useState<Template | "gone" | null>(null);
  // S74: the trust's own clinical record boxes this template may name, beside Preopsis's two.
  const [boxes, setBoxes] = useState<ReturnType<typeof boxChoicesFor>>([]);
  const [loadError, setLoadError] = useState("");
  const [name, setName] = useState("");
  const [blocks, setBlocks] = useState<TemplateBlock[]>([]);
  const [adding, setAdding] = useState<BlockKind>(DOCUMENT_BLOCKS[0].kind);
  const [error, setError] = useState("");
  const [stale, setStale] = useState(false);
  const [saving, setSaving] = useState(false);
  const [savedNote, setSavedNote] = useState(false);

  const load = useCallback(
    () =>
      api<TemplateList>(apiPath)
        .then((l) => {
          const t = l.templates.find((x) => x.id === templateId) ?? "gone";
          setLoaded(t);
          setBoxes(t === "gone" ? [] : boxChoicesFor(l.recordBoxes ?? [], t.hospitalId, t.platform));
          if (t !== "gone") {
            setName(t.name);
            setBlocks(t.blocks);
          }
          setError("");
          setStale(false);
        })
        .catch((e: Error) => setLoadError(e.message)),
    [apiPath, templateId],
  );
  useEffect(() => {
    load();
  }, [load]);

  // The preview: the made-up patient through the same function a real document uses.
  const preview = useMemo(
    () => documentBlocks(blocks, { ...SAMPLE_DOCUMENT, templateName: name.trim() || "Untitled template", nationalIdLabel: nationalIdLabel() }),
    [blocks, name],
  );
  const problems = useMemo(() => checkTemplate(blocks, boxes), [blocks, boxes]);

  if (loadError) return <Alert color="red">{loadError}</Alert>;
  if (!loaded) return <Center h="40vh"><Loader /></Center>;
  if (loaded === "gone") {
    return (
      <Stack maw={960} mx="auto">
        <Alert color="orange" title="Template not found">It isn&apos;t one of the templates you can open here.</Alert>
        <Anchor component={Link} to={pagePath} size="sm">Back to Document templates</Anchor>
      </Stack>
    );
  }

  const readOnly = !loaded.editable || loaded.retired;
  const changed = !sameTemplate({ name, blocks }, loaded);
  const change = (next: TemplateBlock[]) => {
    setBlocks(next);
    setSavedNote(false);
  };

  const save = async () => {
    setSaving(true);
    try {
      const got = await api<{ revision: number }>(`${apiPath}/${loaded.id}`, {
        method: "PATCH", body: JSON.stringify({ name: name.trim(), blocks, revision: loaded.revision }),
      });
      setLoaded({ ...loaded, name: name.trim(), blocks, revision: got.revision });
      setName(name.trim());
      setError("");
      setStale(false);
      setSavedNote(true);
    } catch (e) {
      setError((e as Error).message);
      setStale(isStale(e));
    }
    setSaving(false);
  };

  return (
    <Stack>
      <Anchor component={Link} to={pagePath} size="sm">← Document templates</Anchor>
      <Group justify="space-between" align="flex-end">
        <Group gap="sm" align="center">
          <Title order={3}>{loaded.name}</Title>
          <Badge variant="light">{forLabel(loaded)}</Badge>
          {loaded.retired && <Badge color="gray" variant="light">Retired</Badge>}
        </Group>
        {!readOnly && (
          <Group gap="sm">
            {changed && <Text size="sm" c="orange" data-testid="unsaved">Unsaved changes</Text>}
            {savedNote && !changed && <Text size="sm" c="teal" data-testid="saved">Saved</Text>}
            <Button onClick={save} disabled={!changed || problems.length > 0 || !name.trim() || saving}>Save</Button>
          </Group>
        )}
      </Group>
      {readOnly && (
        <Alert color="gray" data-testid="template-read-only">
          {support
            ? "Preopsis support can read this template but not change it."
            : loaded.retired
            ? "This template is retired, so it can't be changed. Offer it again from the list to change it."
            : "You can look at this template but not change it. Copy it from the list to make your own."}
        </Alert>
      )}
      <SaveError error={error} stale={stale} onReload={load} />

      <SimpleGrid cols={{ base: 1, md: 2 }} spacing="lg">
        <Stack gap="sm">
          <TextInput label="Name" value={name} maxLength={100} disabled={readOnly} onChange={(e) => { setName(e.currentTarget.value); setSavedNote(false); }}
            error={name.trim() ? undefined : "Enter a name for the template."} />
          <Text fw={600} mt="xs">Blocks, in the order the document shows them</Text>
          {problems.length > 0 && (
            <Alert color="orange" data-testid="template-problems">
              {problems.map((p) => <Text key={p} size="sm">{p}</Text>)}
            </Alert>
          )}
          {blocks.map((b, i) => {
            const def = blockDef(b.kind);
            const label = def?.label ?? String(b.kind);
            return (
              <Card key={i} withBorder padding="sm" data-testid="template-block" data-kind={b.kind}>
                <Group justify="space-between" wrap="nowrap" align="flex-start">
                  <div>
                    <Text fw={600} size="sm">{i + 1}. {label}</Text>
                    <Text size="xs" c="dimmed">{def?.description}</Text>
                  </div>
                  {!readOnly && (
                    <Group gap={4} wrap="nowrap">
                      <ActionIcon variant="default" aria-label={`Move ${label} up`} disabled={i === 0} onClick={() => change(moveBlock(blocks, i, -1))}>
                        <IconArrowUp size={16} />
                      </ActionIcon>
                      <ActionIcon variant="default" aria-label={`Move ${label} down`} disabled={i === blocks.length - 1} onClick={() => change(moveBlock(blocks, i, 1))}>
                        <IconArrowDown size={16} />
                      </ActionIcon>
                      <ActionIcon variant="default" color="red" aria-label={`Remove ${label}`} onClick={() => change(blocks.filter((_, j) => j !== i))}>
                        <IconTrash size={16} />
                      </ActionIcon>
                    </Group>
                  )}
                </Group>
                {def && Object.entries(def.options).map(([optionName, o]) => (
                  <Option key={optionName} spec={withTrustBoxes(def.kind, optionName, o, boxes)} value={b[optionName]} disabled={readOnly}
                    onChange={(v) => change(setOption(blocks, i, optionName, v))} />
                ))}
              </Card>
            );
          })}
          {!readOnly && (
            <Group align="flex-end" gap="xs">
              <NativeSelect label="Add a block" value={adding} onChange={(e) => setAdding(e.currentTarget.value as BlockKind)}
                data={DOCUMENT_BLOCKS.map((d) => ({ value: d.kind, label: d.label }))} style={{ flex: 1 }} />
              <Button variant="default" disabled={blocks.length >= MAX_BLOCKS} onClick={() => change([...blocks, newBlock(adding)])}>Add</Button>
            </Group>
          )}
        </Stack>

        <Card withBorder padding="lg" data-testid="template-preview">
          <Text size="xs" c="dimmed" mb="sm">Preview with a made-up patient. Nothing here is a real person.</Text>
          <DocumentView blocks={preview} />
        </Card>
      </SimpleGrid>
    </Stack>
  );
}

/** The Clinical records block's Boxes option with the trust's own boxes added (S74); others as they are. */
function withTrustBoxes(kind: string, name: string, spec: OptionSpec, boxes: { value: string; label: string }[]): OptionSpec {
  if (spec.type !== "list" || kind !== RECORDS_BLOCK || name !== RECORD_BOXES_OPTION || boxes.length === 0) return spec;
  return { ...spec, values: [...spec.values, ...boxes.map((b) => ({ value: b.value, label: b.label }))] };
}

/** One option's small form: ticks for a list, a choice of one, or a text box. */
function Option({ spec, value, disabled, onChange }: { spec: OptionSpec; value: unknown; disabled: boolean; onChange: (v: unknown) => void }) {
  if (spec.type === "text") {
    return (
      <TextInput mt="xs" size="xs" label={spec.label} description={spec.help} maxLength={spec.max} disabled={disabled}
        value={typeof value === "string" ? value : ""} onChange={(e) => onChange(e.currentTarget.value)} />
    );
  }
  if (spec.type === "choice") {
    return (
      <Radio.Group mt="xs" size="xs" label={spec.label} value={typeof value === "string" ? value : spec.default} onChange={onChange}>
        <Group gap="md" mt={4}>
          {spec.values.map((v) => <Radio key={v.value} size="xs" value={v.value} label={v.label} disabled={disabled} />)}
        </Group>
      </Radio.Group>
    );
  }
  const all = spec.values.map((v) => v.value);
  const chosen = listValues(spec, value); // left out: the option's own meaning (S73: Vital signs only)
  return (
    <Stack gap={4} mt="xs">
      <Text size="xs" fw={500}>{spec.label}</Text>
      <SimpleGrid cols={2} spacing={4} verticalSpacing={4}>
        {spec.values.map((v) => (
          <Checkbox key={v.value} size="xs" label={v.value === "nationalId" ? nationalIdLabel() : v.label} disabled={disabled}
            checked={chosen.includes(v.value)} onChange={(e) => onChange(toggleListValue(chosen, v.value, e.currentTarget.checked, all))} />
        ))}
      </SimpleGrid>
    </Stack>
  );
}
