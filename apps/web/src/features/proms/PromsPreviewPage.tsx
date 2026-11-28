// One licensed instrument's preview (S56): its locked wording as the patient will see it, filled
// in here (nothing is saved), with the result worked out as you answer (@poised/clinical's
// promsResult; EQ-5D-5L's index with the deployment's value set, GET /api/config).
import { useEffect, useMemo, useRef, useState } from "react";
import { Link } from "react-router";
import { Alert, Anchor, Badge, Button, Card, Grid, Group, Loader, Stack, Text, Title } from "@mantine/core";
import type { Model } from "survey-core";
import { Survey } from "survey-react-ui";
import "@/features/information/InformationQuestion"; // draws Information, cleaned (S35)
import "survey-core/survey-core.css";
import { EQ5D5L_VALUE_SETS, promsResult, promsSurvey, registerClinicalProperties, type ChapterJson } from "@poised/clinical";
import { api } from "@/lib/api";
import { useHospital } from "@/lib/auth";
import { eq5d5lValueSet } from "@/lib/config";
import { resultLines } from "./proms";

registerClinicalProperties();

type Instrument = { id: string; name: string; owner: string; licence: string; source: string; content: ChapterJson };

export function PromsPreviewPage({ instrument }: { instrument: string }) {
  const { trust, base } = useHospital();
  const [ins, setIns] = useState<Instrument | null>(null);
  const [error, setError] = useState("");
  const [answers, setAnswers] = useState<Record<string, unknown>>({});
  const [round, setRound] = useState(0); // a new survey on Start again

  useEffect(() => {
    api<Instrument>(`/o/${trust.id}/proms/${encodeURIComponent(instrument)}`).then(setIns).catch((e: Error) => setError(e.message));
  }, [trust.id, instrument]);

  const model = useMemo(() => {
    if (!ins) return null;
    // The answers as typed: a number SurveyJS refuses (101) is never shown as the old one (S56 test report 1, F-2).
    const { model: m } = promsSurvey(ins.content, setAnswers);
    m.showCompleteButton = false; // nothing is sent from a preview
    return m;
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ins, round]);

  // A replaced survey is disposed once the new one is showing (as the HQ preview does).
  const shown = useRef<Model | null>(null);
  useEffect(() => {
    const old = shown.current;
    shown.current = model;
    if (old && old !== model) old.dispose();
  }, [model]);

  const back = <Anchor component={Link} to={`${base}/proms`}>← PROMs</Anchor>;
  if (error) return <Stack>{back}<Alert color="red">{error}</Alert></Stack>;
  if (!ins || !model) return <Loader />;

  const setId = eq5d5lValueSet();
  const result = promsResult(ins.id, answers, setId);
  return (
    <Stack>
      {back}
      <Group justify="space-between">
        <Title order={3}>Preview: {ins.name}</Title>
        <Badge variant="light">Nothing is saved</Badge>
      </Group>
      <Text size="sm" c="dimmed">{ins.owner}. {ins.licence}</Text>
      <Grid>
        <Grid.Col span={{ base: 12, md: 8 }}>
          <Card withBorder p={0}>
            <Survey model={model} />
          </Card>
        </Grid.Col>
        <Grid.Col span={{ base: 12, md: 4 }}>
          <Card withBorder aria-label="Result" style={{ position: "sticky", top: 70 }}>
            <Title order={5} mb="xs">Result</Title>
            {result && (
              <Stack gap={4}>
                {resultLines(result, EQ5D5L_VALUE_SETS[setId]?.name).map((line) => (
                  <Text key={line} size="sm" fw={line.startsWith("Not answered") ? 400 : 600} c={line.startsWith("Not answered") ? "dimmed" : undefined}>
                    {line}
                  </Text>
                ))}
              </Stack>
            )}
            <Button mt="md" variant="default" size="xs" onClick={() => { setAnswers({}); setRound((n) => n + 1); }}>
              Start again
            </Button>
          </Card>
        </Grid.Col>
      </Grid>
      <Text size="xs" c="dimmed">{ins.source}</Text>
    </Stack>
  );
}
