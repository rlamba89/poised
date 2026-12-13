// The trust's PROMs page (S56; PRM-07, PRM-08), read-only: each licensed instrument with its owner,
// licence, and at each hospital whether it may be used and the licence note, with a Preview; and the
// trust's own recovery check-ins. Opt-ins and licence notes are the platform admin's (the console).
import { useEffect, useState } from "react";
import { Link } from "react-router";
import { Alert, Anchor, Badge, Button, Card, Group, Loader, Stack, Table, Text, Title } from "@mantine/core";
import { IconChartBar, IconEye } from "@tabler/icons-react";
import { api } from "@/lib/api";
import { useHospital } from "@/lib/auth";
import { formatDate } from "@/lib/format";
import { licenceLine, type PromsPageData } from "./proms";

export function PromsPage() {
  const { trust, base } = useHospital();
  const [data, setData] = useState<PromsPageData | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    api<PromsPageData>(`/o/${trust.id}/proms`).then(setData).catch((e: Error) => setError(e.message));
  }, [trust.id]);

  if (error) return <Alert color="red">{error}</Alert>;
  if (!data) return <Loader />;
  const hospitalName = (id: string | null) => (id ? data.hospitals.find((h) => h.id === id)?.name ?? "One hospital" : "Every hospital");

  return (
    <Stack>
      <Group justify="space-between" align="flex-start" wrap="wrap">
        <div style={{ maxWidth: 720 }}>
          <Title order={3}>PROMs</Title>
          <Text size="sm" c="dimmed">
            Questionnaires a patient fills in before and after their operation. Each licensed one is used only where Preopsis's
            platform admin has opted the hospital in; ask them to change it.
          </Text>
        </div>
        {/* S59 (PRM-06): the report of how patients answered and how their scores changed. */}
        <Button component={Link} to={`${base}/proms/report`} variant="light" leftSection={<IconChartBar size={16} />}>
          PROMs report
        </Button>
      </Group>

      {data.instruments.map((ins) => {
        const anywhere = ins.hospitals.some((h) => h.allowed);
        return (
          <Card key={ins.id} withBorder aria-label={ins.name}>
            <Group justify="space-between" align="flex-start">
              <Stack gap={4} maw={720}>
                <Title order={4}>{ins.name}</Title>
                <Text size="sm"><b>Owner:</b> {ins.owner}</Text>
                <Text size="sm"><b>Licence:</b> {ins.licence}</Text>
                <Text size="xs" c="dimmed">{ins.source}</Text>
              </Stack>
              {anywhere ? (
                <Button component={Link} to={`${base}/proms/${ins.id}`} variant="light" leftSection={<IconEye size={16} />}>
                  Preview
                </Button>
              ) : (
                <Text size="sm" c="dimmed">No hospital has opted in</Text>
              )}
            </Group>
            {/* Fixed columns, so every instrument's table lines up (S56 test report 1). */}
            <Table mt="sm" verticalSpacing={6} layout="fixed">
              <Table.Thead>
                <Table.Tr>
                  <Table.Th>Hospital</Table.Th>
                  <Table.Th>Opted in</Table.Th>
                  <Table.Th>Licence note</Table.Th>
                </Table.Tr>
              </Table.Thead>
              <Table.Tbody>
                {ins.hospitals.map((h) => {
                  const note = licenceLine(h.licence, formatDate);
                  return (
                    <Table.Tr key={h.id} aria-label={`${ins.name} at ${hospitalName(h.id)}`}>
                      <Table.Td>{hospitalName(h.id)}</Table.Td>
                      <Table.Td>
                        <Badge variant="light" color={h.allowed ? "green" : "gray"}>{h.allowed ? "Yes" : "No"}</Badge>
                      </Table.Td>
                      <Table.Td>
                        <Group gap="xs">
                          <Text size="sm" c={note.expired ? "orange.8" : undefined}>{note.text}</Text>
                          {note.expired && <Badge color="orange" variant="light">Licence date passed: still in use</Badge>}
                        </Group>
                      </Table.Td>
                    </Table.Tr>
                  );
                })}
              </Table.Tbody>
            </Table>
          </Card>
        );
      })}

      <Title order={4} mt="md">The trust's check-ins</Title>
      <Text size="sm" c="dimmed">
        Your own recovery questions, free to use. Make one with <b>New check-in</b> on the{" "}
        <Anchor component={Link} to={`${base}/questionnaires`}>Questionnaires</Anchor> page.
      </Text>
      {data.checkIns.length === 0 ? (
        <Text size="sm">No check-ins yet.</Text>
      ) : (
        <Table verticalSpacing={6}>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>Name</Table.Th>
              <Table.Th>For</Table.Th>
              <Table.Th>Version</Table.Th>
              <Table.Th>State</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {data.checkIns.map((c) => (
              <Table.Tr key={c.id}>
                <Table.Td>
                  <Anchor component={Link} to={`${base}/questionnaires/${c.id}`}>{c.name}</Anchor>
                </Table.Td>
                <Table.Td>{hospitalName(c.hospitalId)}</Table.Td>
                <Table.Td>{c.versionNo}</Table.Td>
                <Table.Td>
                  <Badge variant="light" color={c.status === "published" ? "green" : "gray"}>{c.status}</Badge>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      )}
    </Stack>
  );
}
