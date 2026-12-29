// Due for deletion (plan C10, S64; EPI-06). A trust's data is deleted by itself once its
// "Keep episode data for (years)" are up, counted from the day each episode was archived; a daily
// job does it. This page is what a whole-trust admin sees alongside (Rahul's answer 3, 24 Dec):
// what is due in the next 90 days, and **Keep this record** with a reason, for a complaint or a
// court case. A kept record is never deleted until Stop keeping.
//
// Only whole-trust admins see it; the API (/api/o/{trust}/retention) refuses everyone else. Every
// load, and every change, is written to the audit log, because the list names patients.
import { useCallback, useEffect, useRef, useState } from "react";
import { Alert, Anchor, Badge, Button, Checkbox, Group, Loader, Paper, Stack, Table, Text, Textarea, TextInput, Title } from "@mantine/core";
import { Link } from "react-router";
import { api } from "@/lib/api";
import { canEdit, canSeeAudit, hospitalBase, useHospital } from "@/lib/auth";
import { formatDay, formatDayOf } from "@/lib/format";
import { dueWords, moreWords, type RetentionPage as Page, type RetentionRow } from "./retention";

export function RetentionPage() {
  const here = useHospital();
  const { trust, base } = here;
  const allowed = canSeeAudit(trust); // whole-trust admins, as for the audit log and Settings
  const editable = canEdit(here); // S65: Preopsis support reads the list and keeps no record
  const [page, setPage] = useState<Page | null>(null);
  const [error, setError] = useState(""); // loading the list
  // A refusal from Keep this record or Stop keeping belongs beside the button that caused it: at
  // the top of the page it was off-screen for any row an admin had scrolled or searched to, so the
  // press looked as if it had done nothing (S64 test report 2, F1).
  const [changeError, setChangeError] = useState<{ episodeId: string; message: string } | null>(null);
  const [busy, setBusy] = useState(""); // the episode being changed
  const [keeping, setKeeping] = useState(""); // the episode whose "why" box is open
  const [reason, setReason] = useState("");
  // "Show every archived episode": a complaint or a court case rarely waits for the last 90 days,
  // so an admin can keep a record long before its years are up.
  const [all, setAll] = useState(false);
  const [search, setSearch] = useState(""); // the box
  const [find, setFind] = useState(""); // what Show applied: a list of patients is an audit row

  // Every press of Show asks again, even when neither the search nor the box has changed: Show clears
  // the list, so without this the spinner stayed for ever (S65 test report 1, finding 2).
  const [presses, setPresses] = useState(0);

  // Only the newest request's answer is kept: ticking the box or pressing Show while the first
  // load is still in flight used to leave the page showing the list that came back last, which was
  // the 90-day one, and nothing asked again (found by the e2e journey, fix round 2).
  const asked = useRef(0);

  const load = useCallback(() => {
    const mine = ++asked.current;
    const q = new URLSearchParams();
    if (all) q.set("all", "true");
    if (find) q.set("q", find);
    api<Page>(`/o/${trust.id}/retention${q.size ? `?${q}` : ""}`)
      .then((p) => {
        if (mine !== asked.current) return;
        setPage(p);
        setError("");
        setChangeError(null);
      })
      .catch((e: Error) => {
        if (mine !== asked.current) return;
        setPage(null);
        setError(e.message);
      });
  }, [trust.id, all, find]);
  useEffect(() => {
    if (allowed) load();
  }, [allowed, load, presses]);

  if (!allowed) {
    return <Alert color="red" title="Only the trust's admins can see what's due for deletion" />;
  }

  const change = async (row: RetentionRow, keep: boolean) => {
    setBusy(row.episodeId);
    setChangeError(null);
    try {
      const path = `/o/${trust.id}/retention/${row.episodeId}/hold`;
      if (keep) await api(path, { method: "POST", body: JSON.stringify({ reason: reason.trim() }) });
      else await api(path, { method: "DELETE" });
      setKeeping("");
      setReason("");
      load();
    } catch (e) {
      setChangeError({ episodeId: row.episodeId, message: (e as Error).message });
    } finally {
      setBusy("");
    }
  };

  return (
    <Stack>
      <div>
        <Title order={3}>Due for deletion</Title>
        <Text size="sm" c="dimmed">
          {page
            ? `${trust.name} keeps an episode's data for ${page.years} ${page.years === 1 ? "year" : "years"} after it was archived. ` +
              `This lists what is due in the next ${page.days} days, and every record being kept past that.`
            : `What is due for deletion in ${trust.name}.`}
        </Text>
        <Text size="sm" c="dimmed">
          Deletion can't be undone. <Anchor component={Link} to={`${base}/settings`}>Settings</Anchor> changes the number of years.
        </Text>
      </div>
      <form
        onSubmit={(ev) => {
          ev.preventDefault();
          setPage(null);
          setKeeping("");
          setChangeError(null);
          setFind(search.trim());
          setPresses((n) => n + 1);
        }}
      >
        <Group align="end" wrap="wrap">
          <TextInput label="Patient" placeholder="Name or hospital number" w={240} value={search}
            onChange={(e) => setSearch(e.currentTarget.value)} />
          <Button type="submit">Show</Button>
          <Checkbox label="Show every archived episode" checked={all} mb={8}
            onChange={(e) => {
              setAll(e.currentTarget.checked);
              setPage(null);
              setKeeping("");
              setChangeError(null);
            }} />
        </Group>
      </form>
      {error && <Alert color="red">{error}</Alert>}
      {!page && !error && <Loader size="sm" aria-label="Loading what's due for deletion" />}
      {page && page.rows.length === 0 && (
        <Text c="dimmed">
          {find
            ? "No archived episode matches that."
            : page.all
              ? "This trust has no archived episodes."
              : `Nothing is due for deletion in the next ${page.days} days.`}
        </Text>
      )}
      {page && page.more && (
        <Text size="sm" c="dimmed">{moreWords(page)}</Text>
      )}
      {page && page.rows.length > 0 && (
        <Table striped verticalSpacing="xs" aria-label="Due for deletion">
          <Table.Thead>
            <Table.Tr>
              <Table.Th>Patient</Table.Th>
              <Table.Th>Hospital</Table.Th>
              <Table.Th>Archived</Table.Th>
              <Table.Th>Due</Table.Th>
              <Table.Th>Files</Table.Th>
              <Table.Th w={260}>Keep</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {page.rows.map((row) => (
              <Table.Tr key={row.episodeId}>
                <Table.Td>
                  {/* The list is the whole trust's, so the episode is at the row's own hospital, which
                      isn't always the one being viewed: the episode's route is hospital-scoped, so
                      the current base gave "Episode not found." (verification 1, F-1). */}
                  <Anchor component={Link} to={`${hospitalBase(trust.id, row.hospitalId)}/episodes/${row.episodeId}`}
                    size="sm">{row.patientName}</Anchor>
                  {row.nationalId && <Text size="xs" c="dimmed">{row.nationalId}</Text>}
                  {row.hospitalNumber && <Text size="xs" c="dimmed">Hospital number {row.hospitalNumber}</Text>}
                </Table.Td>
                <Table.Td><Text size="sm">{row.hospitalName}</Text></Table.Td>
                <Table.Td style={{ whiteSpace: "nowrap" }}>{formatDay(row.archivedAt)}</Table.Td>
                <Table.Td style={{ whiteSpace: "nowrap" }}>
                  <Badge variant="light" color={row.held ? "blue" : row.overdue ? "orange" : "gray"}>{dueWords(row)}</Badge>
                  <Text size="xs" c="dimmed">{formatDayOf(row.dueOn)}</Text>
                </Table.Td>
                <Table.Td><Text size="sm">{row.files || "—"}</Text></Table.Td>
                <Table.Td>
                  {!editable ? ( // S65: Preopsis support reads the list and keeps no record
                    row.held ? <Text size="sm" style={{ whiteSpace: "pre-wrap", wordBreak: "break-word" }}>{row.holdReason}</Text> : <Text size="sm" c="dimmed">—</Text>
                  ) : row.held ? (
                    <Stack gap={4}>
                      <Text size="sm" style={{ whiteSpace: "pre-wrap", wordBreak: "break-word" }}>{row.holdReason}</Text>
                      <Text size="xs" c="dimmed">Kept by {row.heldBy || "a trust admin"}</Text>
                      <Button size="xs" variant="default" loading={busy === row.episodeId}
                        onClick={() => change(row, false)}>
                        Stop keeping
                      </Button>
                      {changeError?.episodeId === row.episodeId && (
                        <Text size="xs" c="red" role="alert">{changeError.message}</Text>
                      )}
                    </Stack>
                  ) : keeping === row.episodeId ? (
                    <Paper withBorder p="xs">
                      <Stack gap="xs">
                        <Textarea label="Why is this record being kept?" autosize minRows={2} maxRows={6} value={reason}
                          onChange={(e) => setReason(e.currentTarget.value)} />
                        <Group gap="xs">
                          <Button size="xs" disabled={!reason.trim()} loading={busy === row.episodeId}
                            onClick={() => change(row, true)}>
                            Keep this record
                          </Button>
                          <Button size="xs" variant="subtle"
                            onClick={() => { setKeeping(""); setReason(""); setChangeError(null); }}>
                            Cancel
                          </Button>
                        </Group>
                        {changeError?.episodeId === row.episodeId && (
                          <Text size="xs" c="red" role="alert">{changeError.message}</Text>
                        )}
                      </Stack>
                    </Paper>
                  ) : (
                    <Button size="xs" variant="default"
                      onClick={() => { setKeeping(row.episodeId); setReason(""); setChangeError(null); }}>
                      Keep this record
                    </Button>
                  )}
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      )}
    </Stack>
  );
}
