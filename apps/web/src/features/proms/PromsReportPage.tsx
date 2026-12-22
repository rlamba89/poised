// The PROMs report (S59, PRM-06, answers 4): pick a procedure and a range of discharge dates, and
// see, per hospital and time point, how many patients were asked, how many answered, how many
// Missed or opted out, the completion rate and the average baseline, follow-up and change.
//
// Every number is Go's (GET /api/o/<trust>/proms/report): **a group of fewer than five patients
// shows nothing but "fewer than 5"**, decided on the server, so neither this page nor the CSV ever
// has the figures. Export CSV is the same rows (…/report.csv).
//
// For whole-trust super clinicians and admins while PROMs are on, as the PROMs page is; the API
// refuses anyone else.
import { useEffect, useState } from "react";
import { Alert, Button, Group, Loader, Select, Stack, Table, Text, TextInput, Title } from "@mantine/core";
import { IconDownload } from "@tabler/icons-react";
import { api } from "@/lib/api";
import { canSeeProms, useHospital } from "@/lib/auth";
import { formatDate } from "@/lib/format";
import { cell, changeText, places, rateText, timePoint, type ReportData } from "./report";

/** A procedure, as GET /api/o/<trust>/procedures lists them (retired ones included). */
type Procedure = { id: string; name: string; code: string; retired: boolean };

/** The last day of the range, and a year before it, as YYYY-MM-DD: the range the page opens with. */
function defaultRange(): { from: string; to: string } {
  const today = new Date();
  const day = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
  const year = new Date(today);
  year.setFullYear(year.getFullYear() - 1);
  return { from: day(year), to: day(today) };
}

export function PromsReportPage() {
  const { trust } = useHospital();
  const allowed = canSeeProms(trust);
  const [procedures, setProcedures] = useState<Procedure[] | null>(null);
  const [procedure, setProcedure] = useState("");
  const [range, setRange] = useState(defaultRange);
  const [data, setData] = useState<ReportData | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  // The boxes as they were when Show was last pressed ("" : never). The report is fetched only
  // then, because every read is an audit row, and Export CSV asks for exactly what is on screen —
  // changing a box after showing a report doesn't quietly change what the CSV holds.
  const [applied, setApplied] = useState("");

  useEffect(() => {
    if (allowed) api<Procedure[]>(`/o/${trust.id}/procedures`).then(setProcedures).catch((e: Error) => setError(e.message));
  }, [allowed, trust.id]);

  const query = `procedureId=${encodeURIComponent(procedure)}&from=${encodeURIComponent(range.from)}&to=${encodeURIComponent(range.to)}`;
  const show = () => {
    setLoading(true);
    setApplied(query);
    api<ReportData>(`/o/${trust.id}/proms/report?${query}`)
      .then((v) => { setData(v); setError(""); })
      .catch((e: Error) => { setError(e.message); setData(null); })
      .finally(() => setLoading(false));
  };
  const csvHref = `/api/o/${trust.id}/proms/report.csv?${applied}`;

  // Said up front rather than when Show is pressed (S59 test report 1): a hospital-scoped
  // clinician who types the URL was offered the boxes and the whole trust's procedure menu for a
  // report they can never read. Go refuses the report itself the same way (promsAccess).
  if (!allowed) {
    return <Alert color="red" title="Only super clinicians and admins of the whole trust can see its PROMs." />;
  }

  return (
    <Stack>
      <Title order={3}>PROMs report</Title>
      <Text size="sm" c="dimmed" maw={820}>
        How patients answered the follow-up questionnaires after one procedure, and how their scores changed. Counts only:
        no patient is named here or in the export. A hospital and time point with fewer than {data?.minGroup ?? 5} patients
        shows “fewer than {data?.minGroup ?? 5}” instead of numbers.
      </Text>

      <Group align="flex-end" gap="sm" wrap="wrap">
        <Select label="Procedure" w={320} searchable allowDeselect={false} placeholder="Choose a procedure"
          nothingFoundMessage="No procedure has that name" data={(procedures ?? []).map((p) => ({ value: p.id, label: p.retired ? `${p.name} (retired)` : p.name }))}
          value={procedure} onChange={(v) => setProcedure(v ?? "")} disabled={!procedures} />
        <TextInput label="Discharged from" type="date" w={180} value={range.from}
          onChange={(e) => setRange({ ...range, from: e.currentTarget.value })} />
        <TextInput label="Discharged to" type="date" w={180} value={range.to}
          onChange={(e) => setRange({ ...range, to: e.currentTarget.value })} />
        <Button onClick={show} disabled={!procedure} loading={loading}>Show the report</Button>
        {/* No link while the report hasn't been shown, or was refused: it would download the error. */}
        <Button component="a" href={data ? csvHref : undefined} download variant="default" disabled={!data}
          leftSection={<IconDownload size={16} />}>
          Export CSV
        </Button>
      </Group>

      {error && <Alert color="red">{error}</Alert>}
      {loading && !data && <Loader />}
      {data && <Report data={data} />}
    </Stack>
  );
}

function Report({ data }: { data: ReportData }) {
  if (data.rows.length === 0) {
    return (
      <Alert color="blue" data-testid="proms-report-empty">
        No follow-up questionnaires for {data.procedure} with a discharge date from {formatDate(data.from)} to {formatDate(data.to)}.
      </Alert>
    );
  }
  return (
    <Stack gap="xs" data-testid="proms-report">
      <Text size="sm">
        <b>{data.procedure}</b>, discharged {formatDate(data.from)} to {formatDate(data.to)}.
      </Text>
      <Table.ScrollContainer minWidth={900}>
        <Table verticalSpacing={6} striped>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>Hospital</Table.Th>
              <Table.Th>Questionnaire</Table.Th>
              <Table.Th>Time point</Table.Th>
              <Table.Th>Patients</Table.Th>
              <Table.Th>Sent</Table.Th>
              <Table.Th>Completed</Table.Th>
              <Table.Th>Missed</Table.Th>
              <Table.Th>Opted out</Table.Th>
              <Table.Th>Not sent</Table.Th>
              <Table.Th>Completion rate</Table.Th>
              <Table.Th>Scores compared</Table.Th>
              <Table.Th>Average baseline</Table.Th>
              <Table.Th>Average follow-up</Table.Th>
              <Table.Th>Average change</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {data.rows.map((row) => (
              <Table.Tr key={`${row.hospitalId}-${row.instrument}-${row.at}-${row.days}`} data-testid={row.suppressed ? "proms-report-suppressed" : "proms-report-row"}>
                <Table.Td>{row.hospital}</Table.Td>
                <Table.Td>{row.name}</Table.Td>
                <Table.Td>{timePoint(row)}</Table.Td>
                <Table.Td>{cell(row, row.patients, data.minGroup)}</Table.Td>
                <Table.Td>{cell(row, row.sent, data.minGroup)}</Table.Td>
                <Table.Td>{cell(row, row.completed, data.minGroup)}</Table.Td>
                <Table.Td>{cell(row, row.missed, data.minGroup)}</Table.Td>
                <Table.Td>{cell(row, row.optedOut, data.minGroup)}</Table.Td>
                <Table.Td>{cell(row, row.notSent, data.minGroup)}</Table.Td>
                <Table.Td>{rateText(row, data.minGroup)}</Table.Td>
                <Table.Td>{cell(row, row.scored, data.minGroup)}</Table.Td>
                <Table.Td>{cell(row, row.avgBaseline, data.minGroup, places(row))}</Table.Td>
                <Table.Td>{cell(row, row.avgFollowUp, data.minGroup, places(row))}</Table.Td>
                <Table.Td>{changeText(row, data.minGroup)}</Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Table.ScrollContainer>
      <Text size="xs" c="dimmed" maw={820}>
        <b>Sent</b> is the patients who were asked for the questionnaire — texted and emailed on its due day.{" "}
        <b>Not sent</b> is those who weren’t: it isn’t due yet, or the episode ended, or the follow-ups were stopped first.{" "}
        <b>Completion rate</b> is Completed out of Sent. The averages are over the patients with both a baseline and a
        follow-up score.
      </Text>
    </Stack>
  );
}
