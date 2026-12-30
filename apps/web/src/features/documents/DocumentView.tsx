// A document's blocks, drawn in order (S54): the editor's preview and an episode's document both
// use it, so the preview is what the document looks like. Read-only: nothing here can be clicked or
// changed. The Question Set summaries are the POA Summary's own component (SetSection).
import { Fragment } from "react";
import { Divider, Group, Stack, Table, Text, Title } from "@mantine/core";
import type { DocBlock, DocItem } from "@poised/clinical";
import { Detail, SetSection } from "@/features/episodes/PoaSummary";

export function DocumentView({ blocks }: { blocks: DocBlock[] }) {
  return (
    <Stack gap="lg" data-testid="document">
      {blocks.map((b, i) => (
        <section key={`${b.kind}${i}`} data-testid="doc-block" data-kind={b.kind} aria-label={b.title}>
          <Block block={b} />
        </section>
      ))}
    </Stack>
  );
}

function Block({ block: b }: { block: DocBlock }) {
  if (b.kind === "header") {
    return (
      <Stack gap={2}>
        <Text size="sm" c="dimmed" data-testid="doc-hospital">{b.hospital}</Text>
        <Title order={2} data-testid="doc-title">{b.templateName}</Title>
        <Divider mt="xs" />
      </Stack>
    );
  }
  return (
    <Stack gap="xs">
      <Title order={4} c="blue">{b.title}</Title>
      {b.empty ? <Text size="sm" c="dimmed" data-testid="doc-empty">{b.empty}</Text> : <Body block={b} />}
    </Stack>
  );
}

function Body({ block: b }: { block: Exclude<DocBlock, { kind: "header" }> }) {
  switch (b.kind) {
    case "patientDetails":
    case "statusAsa":
    case "assessments":
    case "proms":
      return <Stack gap={6}>{b.rows.map((r) => <Detail key={r.label} label={r.label} value={r.value} />)}</Stack>;
    // S73: a table per clinical record box, its last entries side by side.
    case "observations":
      return (
        <Stack gap="md">
          {b.tables.filter((t) => t.rows.length > 0).map((t) => (
            <Stack key={t.key} gap={4} data-testid={`doc-box-${t.key}`}>
              <Text fw={700}>{t.name}</Text>
              <Table withTableBorder withColumnBorders striped>
                <Table.Thead>
                  <Table.Tr>{t.columns.map((c) => <Table.Th key={c} scope="col">{c}</Table.Th>)}</Table.Tr>
                </Table.Thead>
                <Table.Tbody>
                  {t.rows.map((row) => (
                    <Table.Tr key={row[0]}>
                      <Table.Th scope="row">{row[0]}</Table.Th>
                      {row.slice(1).map((cell, i) => <Table.Td key={t.columns[i + 1]}>{cell}</Table.Td>)}
                    </Table.Tr>
                  ))}
                </Table.Tbody>
              </Table>
            </Stack>
          ))}
        </Stack>
      );
    case "tasks":
    case "generalNotes":
    case "files":
      return <Items items={b.items} />;
    case "questionSet":
      return (
        <Stack gap="md">
          {b.sections.map((s) => (
            <Fragment key={`${s.setId}${s.heading}`}>
              <Stack gap={4} data-testid={`doc-set-${s.name}`}>
                <Group gap="xs" align="baseline">
                  <Text fw={700}>{s.name}</Text>
                  <Text size="sm" c="dimmed" data-testid="doc-set-answers">{s.heading}</Text>
                </Group>
                <SetSection set={s.set} byLine={s.by} validated={s.validated} />
              </Stack>
            </Fragment>
          ))}
        </Stack>
      );
    case "corrections":
      return (
        <Table withTableBorder verticalSpacing={6} fz="sm">
          <Table.Thead>
            <Table.Tr>
              <Table.Th>Question Set</Table.Th><Table.Th>Question</Table.Th><Table.Th>Patient answered</Table.Th><Table.Th>Now</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {b.changes.map((c, i) => (
              <Table.Tr key={i}>
                <Table.Td>{c.set}</Table.Td><Table.Td>{c.question}</Table.Td><Table.Td>{c.patient}</Table.Td><Table.Td>{c.clinician}</Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      );
  }
}

function Items({ items }: { items: DocItem[] }) {
  return (
    <Stack gap={6}>
      {items.map((it, i) => (
        <div key={i} data-testid="doc-item">
          <Text size="sm">{it.text}</Text>
          {it.detail && <Text size="xs" c="dimmed">{it.detail}</Text>}
        </div>
      ))}
    </Stack>
  );
}
