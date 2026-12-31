// FRM-01 list, FRM-04 create, FRM-06 delete. Laid out like the incumbent's questionnaire list.
import { useCallback, useEffect, useRef, useState } from "react";
import { Link, useNavigate } from "react-router";
import { useDebouncedValue } from "@mantine/hooks";
import {
  ActionIcon, Alert, Anchor, Badge, Button, Drawer, Group, Menu, Modal, Pagination, Stack, Table, Text, Textarea, TextInput, Title,
} from "@mantine/core";
import { IconDots, IconEye, IconPencil, IconPlus, IconSearch, IconTrash } from "@tabler/icons-react";
import { api } from "@/lib/api";
import { canChange, useHospital, useMe } from "@/lib/auth";
import { formatDateTime } from "@/lib/format";
import { rowOpens } from "@/lib/rows";

type Row = {
  id: string;
  hospitalId: string | null; // null: the trust's, for every hospital
  name: string;
  description: string;
  createdBy: string;
  createdAt: string;
  createdByName: string;
  versionNo: number;
  status: string;
  updatedAt: string;
  updatedByName: string;
  /** A trust's recovery check-in (S56), not an HQ. */
  checkin: boolean;
};
/** newCheckIn: PROMs are on for the trust and the user may make one (S56). */
type ListResponse = { items: Row[]; total: number; page: number; pageSize: number; newCheckIn?: boolean };
type Kind = "hq" | "checkin";

export function QuestionnaireList({ base }: { base: string }) {
  const me = useMe();
  const here = useHospital();
  const navigate = useNavigate();
  const [search, setSearch] = useState("");
  const [debounced] = useDebouncedValue(search, 250);
  const [page, setPage] = useState(1);
  const [data, setData] = useState<ListResponse | null>(null);
  const [error, setError] = useState("");
  const [creating, setCreating] = useState<Kind | null>(null);
  const [deleting, setDeleting] = useState<Row | null>(null);
  // New questionnaires are the trust's, so creating one needs a whole-trust role.
  const isAuthor = canChange(here, null, "super_clinician");
  const canEdit = (q: Row) => canChange(here, q.hospitalId, "super_clinician");

  // Only the newest search's answer is kept, whichever comes back last (as EpisodeList).
  const asked = useRef(0);

  const load = useCallback(() => {
    const mine = ++asked.current;
    const params = new URLSearchParams({ q: debounced, page: String(page) });
    api<ListResponse>(`${base}/questionnaires?${params}`)
      .then((d) => {
        if (mine !== asked.current) return;
        setData(d);
        setError("");
      })
      .catch((e: Error) => {
        if (mine === asked.current) setError(e.message);
      });
  }, [base, debounced, page]);

  useEffect(load, [load]);
  useEffect(() => setPage(1), [debounced]);

  return (
    <Stack>
      <Group justify="space-between">
        <Title order={3}>Questionnaires</Title>
        <Group gap="xs">
          {isAuthor && data?.newCheckIn && (
            <Button variant="light" leftSection={<IconPlus size={16} />} onClick={() => setCreating("checkin")}>New check-in</Button>
          )}
          {isAuthor && <Button leftSection={<IconPlus size={16} />} onClick={() => setCreating("hq")}>New Questionnaire</Button>}
        </Group>
      </Group>
      <TextInput
        leftSection={<IconSearch size={16} />}
        placeholder="Search by name or description"
        value={search}
        onChange={(e) => setSearch(e.currentTarget.value)}
        maw={400}
      />
      {error && <Alert color="red">{error}</Alert>}
      {data && data.items.length === 0 && <Text c="dimmed">No questionnaires found.</Text>}
      {data && data.items.length > 0 && (
        <Table highlightOnHover verticalSpacing="sm">
          <Table.Thead>
            <Table.Tr>
              <Table.Th>Name</Table.Th>
              <Table.Th>Version</Table.Th>
              <Table.Th>Last Modified</Table.Th>
              <Table.Th>State</Table.Th>
              <Table.Th>Created By</Table.Th>
              <Table.Th w={50} />
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {data.items.map((q) => {
              const open = () => navigate(`${base}/questionnaires/${q.id}`);
              const canDelete =
                q.status === "draft" && ((q.createdBy === me.user.id && canEdit(q)) || canChange(here, q.hospitalId, "admin"));
              const editing = q.status === "draft" && canEdit(q);
              return (
                // The row opens with the mouse, and its name is a real link, so a keyboard
                // reaches it too (S67 test report 1, F1; WCAG 2.1.1).
                <Table.Tr key={q.id} onClick={(ev) => { if (rowOpens(ev.target as HTMLElement)) open(); }} style={{ cursor: "pointer" }}>
                  <Table.Td>
                    <Group gap="xs">
                      <Anchor component={Link} to={`${base}/questionnaires/${q.id}`} fw={700}>{q.name}</Anchor>
                      {q.checkin && <Badge variant="outline" color="grape" size="sm">Check-in</Badge>}
                    </Group>
                    {q.description && <Text size="sm" c="dimmed">{q.description}</Text>}
                  </Table.Td>
                  <Table.Td>{q.versionNo}</Table.Td>
                  <Table.Td>{formatDateTime(q.updatedAt)} by {q.updatedByName}</Table.Td>
                  <Table.Td>
                    <Badge variant="light" color={q.status === "draft" ? "gray" : "green"}>{q.status}</Badge>
                  </Table.Td>
                  <Table.Td>{q.createdByName}</Table.Td>
                  <Table.Td onClick={(e) => e.stopPropagation()}>
                    <Menu position="bottom-end">
                      <Menu.Target>
                        <ActionIcon variant="subtle" color="gray" aria-label={`${q.name} options`}>
                          <IconDots size={16} />
                        </ActionIcon>
                      </Menu.Target>
                      <Menu.Dropdown>
                        <Menu.Item leftSection={editing ? <IconPencil size={14} /> : <IconEye size={14} />} onClick={open}>
                          {editing ? "Edit" : "View"}
                        </Menu.Item>
                        {canDelete && (
                          <Menu.Item color="red" leftSection={<IconTrash size={14} />} onClick={() => setDeleting(q)}>
                            Delete
                          </Menu.Item>
                        )}
                      </Menu.Dropdown>
                    </Menu>
                  </Table.Td>
                </Table.Tr>
              );
            })}
          </Table.Tbody>
        </Table>
      )}
      {data && data.total > data.pageSize && (
        <Pagination total={Math.ceil(data.total / data.pageSize)} value={page} onChange={setPage} />
      )}

      <CreateModal
        kind={creating}
        onClose={() => setCreating(null)}
        base={base}
        onCreated={(id) => navigate(`${base}/questionnaires/${id}`)}
      />
      <DeleteModal
        row={deleting}
        base={base}
        onClose={() => setDeleting(null)}
        onDeleted={() => {
          setDeleting(null);
          load();
        }}
      />
    </Stack>
  );
}

function CreateModal(props: { kind: Kind | null; onClose: () => void; base: string; onCreated: (id: string) => void }) {
  // The kind stays while the drawer slides away, so its title doesn't change on the way out.
  const [kind, setKind] = useState<Kind>("hq");
  if (props.kind && props.kind !== kind) setKind(props.kind);
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setError("");
    try {
      const res = await api<{ id: string }>(`${props.base}/questionnaires`, {
        method: "POST",
        body: JSON.stringify({ name, description, kind }),
      });
      props.onCreated(res.id);
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setSaving(false);
    }
  };

  return (
    <Drawer opened={props.kind !== null} onClose={props.onClose} position="right" title={kind === "checkin" ? "New check-in" : "New Questionnaire"}>
      <form onSubmit={submit}>
        <Stack>
          {kind === "checkin" && (
            <Text size="sm" c="dimmed">
              A recovery check-in: the trust's own questions for patients after their operation. Built like a health
              questionnaire, for patients only, with no ASA rules. A score is optional.
            </Text>
          )}
          {error && <Alert color="red">{error}</Alert>}
          <TextInput label="Name" required value={name} onChange={(e) => setName(e.currentTarget.value)} data-autofocus />
          <Textarea label="Description" required value={description} onChange={(e) => setDescription(e.currentTarget.value)} />
          <Group justify="flex-end">
            <Button variant="default" onClick={props.onClose}>Cancel</Button>
            <Button type="submit" loading={saving}>Save</Button>
          </Group>
        </Stack>
      </form>
    </Drawer>
  );
}

function DeleteModal(props: { row: Row | null; base: string; onClose: () => void; onDeleted: () => void }) {
  const [error, setError] = useState("");
  // The name stays while the modal fades out after a delete, instead of flashing "".
  const [name, setName] = useState("");
  if (props.row && props.row.name !== name) setName(props.row.name);
  const confirm = async () => {
    if (!props.row) return;
    try {
      await api(`${props.base}/questionnaires/${props.row.id}`, { method: "DELETE" });
      setError("");
      props.onDeleted();
    } catch (err) {
      setError((err as Error).message);
    }
  };
  return (
    <Modal opened={!!props.row} onClose={props.onClose} title="Delete questionnaire?">
      <Stack>
        {error && <Alert color="red">{error}</Alert>}
        <Text>
          “{name}” and all its Question Sets will be deleted. This can&apos;t be undone.
        </Text>
        <Group justify="flex-end">
          <Button variant="default" onClick={props.onClose}>Cancel</Button>
          <Button color="red" onClick={confirm}>Delete</Button>
        </Group>
      </Stack>
    </Modal>
  );
}
