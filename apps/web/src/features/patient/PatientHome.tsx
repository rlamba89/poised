// The signed-in patient's home, /home (S15; PAT-06, PX-08): every questionnaire from every
// hospital, in every trust, that holds a record of them, newest first, each with its hospital's
// name and whether it's to do, in progress or sent. Their own contact details are shown in part
// (the last digits, the first letter and the domain), with Change (PAT-10): a link goes to the new
// mobile or email, and nothing changes until it's opened there.
//
// Information (S36, INF-04): each questionnaire's card opens its videos and leaflets and the
// hospital's phone and email (features/information/PatientInformation.tsx).
//
// Files (S51, FIL-02): under it, the files the hospital shared and the patient's own, with Add a
// file (PatientFiles.tsx), while the episode is open and the hospital has files (filesOn).
//
// PROMs (S57, answers 4): once the HQ is sent, the card lists its questionnaires about how they
// are (Go's `proms`): one to do opens on its own (/home/episodes/<id>/proms/<form>); one sent says so.
//
// PROMs follow-ups (S58; PRM-03, PRM-04): a questionnaire the hospital has asked for after the
// operation sits at the top of the card's PROMs, with the day to answer by; a Missed one says so
// and can't be opened. **Stop these follow-up questionnaires** is under them, behind a
// confirmation (POST /p/episodes/<id>/proms/opt-out): nothing more is sent, and only the hospital
// can start them again.
//
// Close my account (S22, EPI-09): at the bottom, behind an inline confirmation that warns about
// any questionnaire not yet sent. The login goes; the hospitals keep their records.
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { Link } from "react-router";
import { Alert, Badge, Button, Card, Center, Group, Loader, Stack, Text, TextInput, Title } from "@mantine/core";
import { ApiError, api } from "@/lib/api";
import { formatDayOf, formatShortDate } from "@/lib/format";
import { closedText, stateOf, unsentWarning, type EpisodeState } from "./home";
import { afterOperationWords, baselineTitle, comingNote, comingTitle, followupNote, followupTitle, isFollowUp, stoppedNote, type HomeProm } from "./followups";
import { PatientFrame, SignedOut } from "./PatientHQ";
import { PatientInformation } from "@/features/information/PatientInformation";
import { PatientFiles } from "./PatientFiles";

type HomeEpisode = { id: string; patientName: string; hospital: string; questionnaireName: string; procedure: string; createdAt: string; state: EpisodeState;
  /** The patient sent it (S28: a cancelled one they'd sent says so). */
  sent: boolean;
  /** The card shows its Files (S51): the hospital has files, and the episode isn't cancelled or archived. */
  filesOn: boolean;
  /** Its PROMs once the HQ is sent (S57), and each follow-up the hospital has asked for (S58). */
  proms?: HomeProm[];
  /** S58 (PRM-04): the episode has follow-ups, so the card offers to stop them; and whether they're stopped. */
  promsFollowUps?: boolean;
  /** S60: anything the opt-out would stop is waiting, so the card offers to stop them (F3). */
  promsStoppable?: boolean;
  promsStopped?: boolean;
};
type Home = { firstName: string; episodes: HomeEpisode[]; contacts: { mobile: string; email: string } };

export function PatientHome() {
  const [home, setHome] = useState<Home | null>(null);
  const [error, setError] = useState("");
  const [ended, setEnded] = useState("");

  const load = useCallback(() => {
    api<Home>("/p/home")
      .then(setHome)
      .catch((e: Error) => (e instanceof ApiError && e.status === 401 ? setEnded(e.message) : setError(e.message)));
  }, []);
  useEffect(load, [load]);

  const signOut = async () => {
    await api("/p/logout", { method: "POST" }).catch(() => undefined);
    setEnded("You've signed out. To come back, open the link in your text message or email again.");
  };

  if (ended === CLOSED) return <PatientFrame><AccountClosed /></PatientFrame>;
  if (ended) return <PatientFrame><SignedOut message={ended} /></PatientFrame>;
  if (!home) {
    return (
      <PatientFrame>
        {error ? <Alert color="red">{error}</Alert> : <Center h="40vh"><Loader /></Center>}
      </PatientFrame>
    );
  }
  return (
    <PatientFrame onSignOut={signOut}>
      <Stack>
        <div>
          <Title order={2}>{home.firstName ? `Hello ${home.firstName}` : "Your health questionnaires"}</Title>
          <Text c="dimmed">Your health questionnaires from every hospital that has sent you one.</Text>
        </div>
        {home.episodes.length === 0 && (
          <Card withBorder p="lg"><Text>You have no health questionnaires at the moment.</Text></Card>
        )}
        {home.episodes.map((e) => {
          const s = stateOf(e.state);
          return (
            <Card key={e.id} withBorder data-testid="home-episode">
              <Stack gap={6}>
                <Group justify="space-between" wrap="nowrap" align="flex-start">
                  <Text fw={700}>{e.hospital}</Text>
                  <Badge color={s.color} variant="light" style={{ flexShrink: 0 }}>{s.label}</Badge>
                </Group>
                <Text>{e.questionnaireName}</Text>
                <Text size="sm">For {e.patientName}</Text>
                {e.procedure && <Text size="sm" c="dimmed">Procedure: {e.procedure}</Text>}
                {closedText(e.state, e.sent) && <Text size="sm" data-testid="home-closed-text">{closedText(e.state, e.sent)}</Text>}
                <Group justify="space-between">
                  <Text size="sm" c="dimmed">Sent to you {formatShortDate(e.createdAt)}</Text>
                  {s.action && (
                    <Button component={Link} to={`/home/episodes/${e.id}`} variant={e.state === "sent" ? "default" : "filled"}>
                      {s.action}
                    </Button>
                  )}
                </Group>
                {/* S57, S58: its questionnaires about how they are, and the follow-ups after the operation. */}
                {((e.proms?.length ?? 0) > 0 || e.promsFollowUps || e.promsStoppable || e.promsStopped) && (
                  <HomeProms episodeId={e.id} proms={e.proms ?? []} followUps={e.promsFollowUps ?? false}
                    stoppable={e.promsStoppable ?? false} stopped={e.promsStopped ?? false} onChange={load} />
                )}
                {/* S36 (INF-04): the episode's videos, leaflets and the hospital's contact details; none once cancelled or closed. */}
                {e.state !== "cancelled" && e.state !== "closed" && <PatientInformation episodeId={e.id} />}
                {/* S51 (FIL-02): the files shared with them and their own, while it's open (Go's filesOn). */}
                {e.filesOn && <PatientFiles episodeId={e.id} hospital={e.hospital} />}
              </Stack>
            </Card>
          );
        })}
        <Contacts contacts={home.contacts} />
        <CloseAccount episodes={home.episodes} onClosed={() => setEnded(CLOSED)} />
      </Stack>
    </PatientFrame>
  );
}

/**
 * The episode's PROMs: the follow-ups the hospital has asked for since the operation first (S58),
 * then the ones asked before it (S57), each group under its own heading, and last the line that
 * says more are coming (verification 4, finding 3). Each one to do or in progress has Start or Continue; a sent one
 * is marked; one that's over says why and has no button.
 */
function HomeProms({ episodeId, proms, followUps, stoppable, stopped, onChange }: {
  episodeId: string; proms: HomeProm[]; followUps: boolean; stoppable: boolean; stopped: boolean; onChange: () => void;
}) {
  const after = proms.filter(isFollowUp);
  const before = proms.filter((p) => !isFollowUp(p));
  const coming = comingNote(proms, followUps);
  const row = (p: HomeProm) => {
    const note = followupNote(p, formatDayOf);
    const open = p.state === "to_do" || p.state === "in_progress";
    return (
      <div key={p.id} data-testid={`home-proms-${p.name}`}>
        <Group justify="space-between" wrap="nowrap">
          <Text size="sm" style={{ minWidth: 0 }}>{p.name}</Text>
          {open ? (
            <Button size="compact-sm" component={Link} to={`/home/episodes/${episodeId}/proms/${p.id}`} style={{ flexShrink: 0 }}>
              {p.state === "in_progress" ? "Continue" : "Start"}
            </Button>
          ) : (
            <Badge color={p.state === "sent" ? "green" : "gray"} variant="light" style={{ flexShrink: 0 }}>
              {p.state === "sent" ? "Sent" : p.state === "missed" ? "Not answered" : "Stopped"}
            </Badge>
          )}
        </Group>
        {note && <Text size="xs" c="dimmed">{note}</Text>}
      </div>
    );
  };
  return (
    <Stack gap={6} mt={4} data-testid="home-proms">
      {after.length > 0 && (
        <>
          <Text size="sm" fw={600} data-testid="home-followups-title">
            {followupTitle(proms, afterOperationWords)}
          </Text>
          {after.map(row)}
        </>
      )}
      {before.length > 0 && (
        <>
          <Text size="sm" fw={600} data-testid="home-baselines-title">{baselineTitle(proms)}</Text>
          {before.map(row)}
        </>
      )}
      {/* A follow-up is listed only once the hospital has asked for it, so while none is the
          patient's to answer the card says they're coming rather than offering to stop nothing
          (verification 2, finding 3; test report 7, "found while exploring" 2: a listed one
          already over doesn't silence it). It has its own heading, so questionnaires already
          answered before the operation aren't read as the ones still to come (verification 4,
          finding 3). */}
      {coming && (
        <>
          <Text size="sm" fw={600}>{comingTitle}</Text>
          <Text size="xs" c="dimmed" data-testid="home-followups-coming">{coming}</Text>
        </>
      )}
      {/* Only while something the stop would reach is still waiting (Go's promsStoppable), or to
          say they're already stopped (S58 test report 1, "found while exploring" 3). S60 test
          report 1, F3: that includes a questionnaire the pathway asked before the operation — the
          message sent for it tells the patient to stop them here, and there was no other way. */}
      {(stoppable || stopped) && <StopFollowUps episodeId={episodeId} stopped={stopped} onChange={onChange} />}
    </Stack>
  );
}

/**
 * "Stop these questionnaires" (PRM-04, S58 question 4), behind a confirmation. Only the hospital can
 * start them again, at the patient's request, so the confirmation says so. The words name no point
 * in the care, because one switch stops every questionnaire the pathway asks for, before the
 * operation as well as after discharge (S60 test report 1, F3), and the hospital's message tells
 * the patient to choose this by name.
 */
function StopFollowUps({ episodeId, stopped, onChange }: { episodeId: string; stopped: boolean; onChange: () => void }) {
  const [confirming, setConfirming] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const stop = async () => {
    setBusy(true);
    setError("");
    try {
      await api(`/p/episodes/${episodeId}/proms/opt-out`, { method: "POST" });
      onChange();
    } catch (e) {
      setError((e as Error).message);
      setBusy(false);
    }
  };
  if (stopped) {
    return (
      <Text size="xs" c="dimmed" data-testid="home-followups-stopped">{stoppedNote}</Text>
    );
  }
  return (
    <div data-testid="home-stop-followups">
      {!confirming ? (
        <Button size="compact-xs" variant="subtle" onClick={() => setConfirming(true)}>Stop these questionnaires</Button>
      ) : (
        <Stack gap="xs" mt={4}>
          <Text size="xs">
            We&apos;ll stop sending you these questionnaires about how you are. Your care isn&apos;t affected. If you change your mind,
            please contact the hospital.
          </Text>
          {error && <Alert color="red" p="xs">{error}</Alert>}
          <Group gap="xs">
            <Button size="compact-sm" color="red" onClick={stop} loading={busy}>Stop them</Button>
            <Button size="compact-sm" variant="subtle" onClick={() => { setConfirming(false); setError(""); }} disabled={busy}>Keep them</Button>
          </Group>
        </Stack>
      )}
    </div>
  );
}

/** Their contact details, in part, with Change for each. */
function Contacts({ contacts }: { contacts: Home["contacts"] }) {
  return (
    <Card withBorder data-testid="home-contacts">
      <Title order={4}>Your contact details</Title>
      <Text size="sm" c="dimmed" mb="sm">We send your links and reminders here.</Text>
      <Stack gap="md">
        <ContactRow label="Mobile number" shown={contacts.mobile} email={false} />
        <ContactRow label="Email address" shown={contacts.email} email />
      </Stack>
      <Text size="xs" c="dimmed" mt="md">To change your name or date of birth, please contact your hospital.</Text>
    </Card>
  );
}

function ContactRow({ label, shown, email }: { label: string; shown: string; email: boolean }) {
  const [editing, setEditing] = useState(false);
  const [value, setValue] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [sentTo, setSentTo] = useState("");

  const send = async (ev: FormEvent) => {
    ev.preventDefault();
    setBusy(true);
    setError("");
    try {
      // The box's kind goes too: the email box takes only an email address, the mobile box only a mobile.
      await api("/p/contact", { method: "POST", body: JSON.stringify({ contact: value, kind: email ? "email" : "mobile" }) });
      setSentTo(value.trim());
      setEditing(false);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const what = email ? "email address" : "mobile number";
  return (
    <div data-testid={email ? "contact-email" : "contact-mobile"}>
      <Group justify="space-between" wrap="nowrap">
        <div style={{ minWidth: 0 }}>
          <Text size="sm" fw={600}>{label}</Text>
          <Text size="sm" truncate>{shown || "Not given"}</Text>
        </div>
        {!editing && (
          <Button size="compact-sm" variant="default" onClick={() => { setEditing(true); setSentTo(""); setValue(""); }}>
            {shown ? "Change" : "Add"}
          </Button>
        )}
      </Group>
      {editing && (
        <form onSubmit={send} noValidate>
          <Stack gap="xs" mt="xs">
            <TextInput label={`New ${what}`} inputMode={email ? "email" : "tel"} autoComplete={email ? "email" : "tel"}
              value={value} onChange={(e) => setValue(e.currentTarget.value)} />
            {error && <Alert color="red" p="xs">{error}</Alert>}
            <Group gap="xs">
              <Button type="submit" size="sm" loading={busy}>Send a link to confirm</Button>
              <Button size="sm" variant="subtle" onClick={() => { setEditing(false); setError(""); }}>Cancel</Button>
            </Group>
          </Stack>
        </form>
      )}
      {sentTo && (
        <Alert color="green" mt="xs" p="xs" data-testid="contact-sent">
          {shown
            ? <>We&apos;ve sent a link to {sentTo}. Open it to finish the change. Until then, we&apos;ll keep using your current {what}.</>
            : <>We&apos;ve sent a link to {sentTo}. Open it to finish adding your {what}.</>}
        </Alert>
      )}
    </div>
  );
}

/** The `ended` value for a closed account: the page then says so, not "signed out". */
const CLOSED = "closed";

/**
 * Close my account (S22, EPI-09): an inline confirmation (no modal), which warns about any
 * questionnaire not yet sent. The server ends the session with it.
 */
function CloseAccount({ episodes, onClosed }: { episodes: HomeEpisode[]; onClosed: () => void }) {
  const [confirming, setConfirming] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const warning = unsentWarning(episodes);
  const close = async () => {
    setBusy(true);
    setError("");
    try {
      await api("/p/account/close", { method: "POST" });
      onClosed();
    } catch (e) {
      setError((e as Error).message);
      setBusy(false);
    }
  };
  return (
    <Card withBorder data-testid="close-account">
      <Title order={4}>Close your account</Title>
      {!confirming ? (
        <>
          <Text size="sm" c="dimmed" mb="sm">Stop signing in to Preopsis. Your hospitals keep their records of you.</Text>
          <Button variant="light" color="red" onClick={() => setConfirming(true)} w="fit-content">Close my account</Button>
        </>
      ) : (
        <Stack gap="sm" mt="xs">
          <Text size="sm">
            If you close your account, you can&apos;t sign in any more, and your sign-in links stop working. Your hospitals keep their records
            of you and your questionnaires. If a hospital sends you a new questionnaire, its link starts a new account.
          </Text>
          {warning && <Alert color="orange" p="xs" data-testid="close-account-unsent">{warning}</Alert>}
          {error && <Alert color="red" p="xs">{error}</Alert>}
          <Group gap="xs">
            <Button color="red" onClick={close} loading={busy}>Close my account</Button>
            <Button variant="subtle" onClick={() => { setConfirming(false); setError(""); }} disabled={busy}>Keep my account</Button>
          </Group>
        </Stack>
      )}
    </Card>
  );
}

/** After closing: the account is gone, so there's nothing to sign in to. */
function AccountClosed() {
  return (
    <Card withBorder p="xl" data-testid="account-closed">
      <Title order={3}>Your account is closed</Title>
      <Text mt="xs">You&apos;ve been signed out, and you can&apos;t sign in with this account any more. Your hospitals keep their records of you.</Text>
      <Text mt="xs" size="sm" c="dimmed">If a hospital sends you a new questionnaire, open the link in its text message or email to start again.</Text>
    </Card>
  );
}
