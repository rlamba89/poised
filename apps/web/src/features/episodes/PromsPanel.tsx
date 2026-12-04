// The episode's PROMs card (S57, PRM-01, PRM-02): each baseline with its state and result (EQ-5D-5L:
// the profile, index and health today; an Oxford score out of 48), a note while one isn't
// completed (it never holds the episode up: S57 answers 5), the plan's lines the hospital can't use
// (answers 3) and those asked after discharge, and Fill in for the patient on each not completed
// (answers 6). GET …/episodes/<id>/proms, read once (and again after a change of procedure, which swaps
// the forms: S57 test report 1, F2): every read is an audit row. Gone while PROMs are
// off at the hospital (the episode GET's promsOn, or a 403).
import { useCallback, useEffect, useState } from "react";
import { Alert, Badge, Button, Card, Group, Stack, Text, Title } from "@mantine/core";
import { Link } from "react-router";
import { EQ5D5L_VALUE_SETS, lineTimeWords } from "@poised/clinical";
import { ApiError, api } from "@/lib/api";
import { eq5d5lValueSet } from "@/lib/config";
import { formatDay } from "@/lib/format";
import { resultLines } from "@/features/proms/proms";
import { baselineNote, laterText, notUsedText, stateText, type PromsPanelData } from "./promsWords";
import type { Episode } from "./types";

export function usePromsPanel(path: string, on: boolean | undefined) {
  const [view, setView] = useState<PromsPanelData | null | "off">(null);
  const [error, setError] = useState("");
  const load = useCallback(
    () =>
      api<PromsPanelData>(`${path}/proms`)
        .then((v) => {
          setView(v);
          setError("");
        })
        .catch((e: Error) => {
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

const STATE_COLOR = { not_started: "gray", started: "orange", completed: "green" } as const;

export function PromsPanel({ path, episode, proms }: { path: string; episode: Episode; proms: ReturnType<typeof usePromsPanel> }) {
  if (proms.view === "off") return null;
  if (!proms.view) return proms.error ? <Alert color="red">{proms.error}</Alert> : null;
  const v = proms.view;
  if (v.lines.length === 0 && v.forms.length === 0) return null; // no plan: nothing to show
  const valueSet = EQ5D5L_VALUE_SETS[eq5d5lValueSet()]?.name;
  const note = baselineNote(v.forms);
  const notUsed = notUsedText(v.lines, v.hospital);
  const later = laterText(v.lines);
  const canFill = episode.status !== "cancelled" && episode.status !== "archived";
  return (
    <Card withBorder data-testid="proms-panel">
      <Title order={4}>PROMs</Title>
      <Text size="sm" c="dimmed" mb="xs">
        {v.withHq ? "Before the operation, asked with the HQ as its last sections." : "Before the operation, asked once the HQ is sent."}
      </Text>
      <Stack gap="sm">
        {v.forms.map((f) => (
          <Card key={f.id} withBorder p="sm" data-testid={`proms-form-${f.name}`}>
            <Group justify="space-between" wrap="wrap" gap="xs">
              <div style={{ minWidth: 0 }}>
                <Text fw={600}>{f.name}</Text>
                <Text size="sm" c="dimmed">{lineTimeWords({ at: f.at, days: f.days ?? undefined, window: undefined })}</Text>
              </div>
              <Group gap="xs">
                <Badge color={STATE_COLOR[f.state]} variant="light">{stateText(f, formatDay)}</Badge>
                {f.state !== "completed" && canFill && (
                  <Button size="compact-sm" variant="default" component={Link} to={`${path}/patient-form/proms/${f.id}`}>Fill in for the patient</Button>
                )}
              </Group>
            </Group>
            {f.state === "completed" && (
              <Stack gap={0} mt="xs" data-testid="proms-result">
                {f.result
                  ? resultLines(f.result, valueSet).map((line) => <Text key={line} size="sm">{line}</Text>)
                  : <Text size="sm" c="orange.8">The score couldn&apos;t be worked out. The answers are kept.</Text>}
              </Stack>
            )}
          </Card>
        ))}
        {note && <Text size="sm" c="orange.8" data-testid="proms-baseline-note">{note}</Text>}
        {notUsed && <Text size="sm" data-testid="proms-not-used">{notUsed}</Text>}
        {later && <Text size="sm" c="dimmed" data-testid="proms-later">{later}</Text>}
      </Stack>
    </Card>
  );
}
