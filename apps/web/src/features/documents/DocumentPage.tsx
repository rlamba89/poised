// A document for one episode (S54 answers 4): the chosen template's blocks, in order, read-only,
// at its own address (…/episodes/:eid/documents/:tid), so it can be reloaded or bookmarked. It
// reads the episode through the routes the episode page uses (each an audit row), and only what
// the template's blocks show. S55: Print and Download PDF make a real PDF of it (PdfButtons).
import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router";
import { Alert, Anchor, Breadcrumbs, Card, Center, Group, Loader, Stack, Text } from "@mantine/core";
import { documentBlocks, hqSuggestedAsa, reportedBmi } from "@poised/clinical";
import { api } from "@/lib/api";
import { useHospital } from "@/lib/auth";
import { nationalIdLabel } from "@/lib/config";
import { poaLines, useAssessments } from "@/features/episodes/assessments";
import { useEpisode } from "@/features/episodes/EpisodePage";
import { useFiles } from "@/features/episodes/FilesPanel";
import { allCurrentAnswers, hqPatient, useEpisodeHQ } from "@/features/episodes/hq";
import { useObservations } from "@/features/episodes/ClinicalRecords";
import { usePromsPanel } from "@/features/episodes/PromsPanel";
import { byLine } from "@/features/episodes/PoaSummary";
import type { Task } from "@/features/episodes/tasks";
import { patientName } from "@/features/episodes/types";
import { DocumentView } from "./DocumentView";
import { PdfButtons } from "./PdfButtons";
import { assessmentRows, detailValues, docSets, fileItems, noteItems, observationTables, promsRows, statusRows, taskItems } from "./input";
import { needs, type OfferedTemplate } from "./templates";

/**
 * The template first: the episode is read only once it's known to be offered here, so a bookmark to
 * a retired template, or another hospital's, reads no patient data (verification 1, F4).
 */
export function DocumentPage({ base, episodeId, templateId }: { base: string; episodeId: string; templateId: string }) {
  const path = `${base}/episodes/${episodeId}`;
  // null while loading, "gone" if this hospital isn't offered it (retired, or another hospital's).
  const [template, setTemplate] = useState<OfferedTemplate | "gone" | null>(null);
  const [listError, setListError] = useState("");
  useEffect(() => {
    api<OfferedTemplate[]>(`${base}/document-templates`)
      .then((l) => setTemplate(l.find((t) => t.id === templateId) ?? "gone"))
      .catch((e: Error) => setListError(e.message));
  }, [base, templateId]);

  if (listError) return <Alert color="red">{listError}</Alert>;
  if (template === "gone") {
    return (
      <Stack maw={960} mx="auto">
        <Alert color="orange" title="This template isn't available here" data-testid="document-gone">
          It may have been retired, or it belongs to another hospital. Go back to the episode and choose another from Documents.
        </Alert>
        <Anchor component={Link} to={path} size="sm">Back to the episode</Anchor>
      </Stack>
    );
  }
  if (!template) return <Center h="40vh"><Loader /></Center>;
  return <EpisodeDocument base={base} episodeId={episodeId} template={template} />;
}

function EpisodeDocument({ base, episodeId, template }: { base: string; episodeId: string; template: OfferedTemplate }) {
  const { hospital } = useHospital();
  const path = `${base}/episodes/${episodeId}`;
  const need = useMemo(() => needs(template.blocks), [template]);

  const { data, error } = useEpisode(base, episodeId);
  const { hq, error: hqError } = useEpisodeHQ(base, episodeId);
  // Each is read only if a block shows it, and only once it's known whether the hospital has it.
  const on = (wanted: boolean, has: boolean | undefined) => (data ? wanted && !!has : undefined);
  const obs = useObservations(path, on(need.observations, data?.observationsOn));
  const assessments = useAssessments(path, on(need.assessments, data?.assessmentsOn));
  const files = useFiles(path, on(need.files, data?.filesOn));
  const proms = usePromsPanel(path, on(need.proms, data?.promsOn));
  const [tasks, setTasks] = useState<Task[] | null>(null);
  const [tasksError, setTasksError] = useState("");
  useEffect(() => {
    if (!need.tasks) return;
    api<Task[]>(`${path}/tasks`).then(setTasks).catch((e: Error) => setTasksError(e.message));
  }, [need.tasks, path]);

  // Drawn once everything it shows has loaded, so a document is never half a document.
  const waiting = !data || !hq
    || (need.observations && data.observationsOn && !obs.view && !obs.error)
    || (need.assessments && data.assessmentsOn && !assessments.view && !assessments.error)
    || (need.files && data.filesOn && !files.view && !files.error)
    || (need.proms && data.promsOn && !proms.view && !proms.error)
    || (need.tasks && !tasks && !tasksError);

  const blocks = useMemo(() => {
    if (waiting || !data || !hq) return null;
    const e = data.episode;
    const vars = hqPatient(e);
    const bmi = reportedBmi(hq.chapters, (id) => (hq.clinician[id]?.validatedAt ? hq.clinician[id].data : hq.patient[id]), vars);
    return documentBlocks(template.blocks, {
      templateName: template.name,
      hospital: hospital.name,
      nationalIdLabel: nationalIdLabel(),
      patientSent: !!e.patientSubmittedAt,
      details: detailValues(e, bmi),
      status: statusRows(e, hqSuggestedAsa(hq.chapters, allCurrentAnswers(hq), "clinician", vars)),
      // A block the hospital hasn't turned on says so (null); one the template hasn't got isn't drawn at all.
      observations: data.observationsOn ? observationTables(obs.view, obs.error, data.episode.sex) : null,
      assessments: assessmentRows(poaLines(assessments.view, e, assessments.error), data.assessmentsOn),
      tasks: tasksError ? [{ text: "The tasks couldn't be loaded.", detail: "" }] : taskItems(tasks ?? []),
      notes: noteItems(data.events),
      sets: docSets(hq, vars, (validated, setId) => byLine(validated, e, hq, setId)),
      files: data.filesOn ? fileItems(files.view, files.error) : null,
      proms: promsRows(data.promsOn, proms.view, proms.error),
    });
  }, [waiting, template, need, data, hq, hospital.name, obs.view, obs.error, assessments.view, assessments.error, files.view, files.error,
    proms.view, proms.error, tasks, tasksError]);

  const failed = error || hqError;
  if (failed) return <Alert color="red">{failed}</Alert>;
  if (!blocks || !data) return <Center h="40vh"><Loader /></Center>;

  return (
    <Stack maw={960} mx="auto">
      <Group justify="space-between" align="flex-start" wrap="wrap">
        <Breadcrumbs>
          <Anchor component={Link} to={`${base}/episodes`} size="sm">Episodes</Anchor>
          <Anchor component={Link} to={path} size="sm">{patientName(data.episode)}</Anchor>
          <Text size="sm" fw={600}>{template.name}</Text>
        </Breadcrumbs>
        <PdfButtons path={path} template={template} episode={data.episode} blocks={blocks} />
      </Group>
      <Card withBorder padding="lg">
        <DocumentView blocks={blocks} />
      </Card>
    </Stack>
  );
}
