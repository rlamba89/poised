import { Link, Outlet, useLocation, useNavigate, useParams } from "react-router";
import { Alert, Anchor, AppShell, Badge, Button, Center, Group, Loader, Select, Text, Title } from "@mantine/core";
import { api } from "@/lib/api";
import { Logo } from "@/features/brand/Logo";
import { signOut as signOutStaff } from "@/lib/signin";
import { SupportBanner } from "@/features/support/SupportBanner";
import { supportNeeded, useSupport } from "@/features/support/support";
import { AuthProvider, HospitalContext, canBuildTemplates, canManageProcedures, canSeeProms, canManageSettings, canManageStaff, canSeeAudit, canSeeContent, findHospital, hospitalBase, roleLabel, switchPath, useMe, type Here, type Trust } from "@/lib/auth";

function NoAccess() {
  return (
    <Alert color="red" m="md" title="You don't have access to this hospital">
      <Anchor component={Link} to="/">Choose a hospital</Anchor>
    </Alert>
  );
}

function Shell({ children }: { children: React.ReactNode }) {
  const me = useMe();
  const navigate = useNavigate();
  const { pathname } = useLocation();
  const { orgId, hospitalId } = useParams() as { orgId: string; hospitalId: string };
  const found = findHospital(me, orgId, hospitalId);
  // S65: a platform admin opening a trust they aren't a member of is Preopsis support, and the
  // trust comes from the console's own route instead of /api/me.
  const support = useSupport(orgId, hospitalId, supportNeeded(me, orgId, hospitalId));
  const here: Here | null = found
    ? { ...found, role: found.hospital.role, base: hospitalBase(orgId, hospitalId) }
    : support.here;
  // Every hospital the user can work in, grouped by trust (STF-03), plus the trust being supported.
  // Hospital ids are unique. Switching keeps you in the same section (switchPath).
  // The support trust replaces the user's own entry for it, so the picker never lists it twice (a
  // platform admin may be a member of some of its hospitals and support at the others).
  const trusts: Trust[] = here?.trust.support
    ? [...me.trusts.filter((t) => t.id !== here.trust.id), here.trust]
    : me.trusts;
  const switchHospital = (id: string | null) => {
    for (const t of trusts) {
      const h = t.hospitals.find((x) => x.id === id);
      if (h && h.id !== hospitalId) navigate(switchPath(pathname, t, h));
    }
  };
  // `also`: other sections highlighted as this one (a patient's page is under Episodes).
  const nav = (href: string, label: string, also: string[] = []) => (
    <Button component={Link} to={href} size="xs" variant={[href, ...also].some((p) => pathname.startsWith(p)) ? "light" : "subtle"}>
      {label}
    </Button>
  );
  const signOut = () => signOutStaff(() => navigate("/login", { replace: true }), () => api("/logout", { method: "POST" }));
  const page = here ? (
    <HospitalContext.Provider value={here}>
      {here.support && <SupportBanner here={here} />}
      {children}
    </HospitalContext.Provider>
  ) : support.loading ? (
    <Center h={200}><Loader /></Center>
  ) : (
    <NoAccess />
  );
  // The questionnaire editor has its own header (incumbent layout), so it gets the whole screen.
  if (/\/questionnaires\/[^/]+$/.test(pathname)) return page;
  // The preview needs the full width and height, so it gets no page padding.
  const fullBleed = pathname.includes("/preview");

  return (
    <AppShell header={{ height: 56 }} padding={fullBleed ? 0 : "md"}>
      <AppShell.Header px="md">
        {/* In a narrow window the header scrolls sideways rather than pushing Episodes and Sign out
            out of reach (S08 test report 2). */}
        <Group h="100%" justify="space-between" wrap="nowrap" style={{ overflowX: "auto", overflowY: "hidden" }}>
          <Group wrap="nowrap" style={{ flexShrink: 0 }}>
            <Title order={4}><Logo /></Title>
            {here && (
              <Text fw={500} size="sm" aria-label="Trust">
                {here.trust.name}
              </Text>
            )}
            <Select
              aria-label="Hospital"
              data={trusts.map((t) => ({ group: t.name, items: t.hospitals.map((h) => ({ value: h.id, label: h.name })) }))}
              value={here ? hospitalId : null}
              placeholder="Choose a hospital"
              onChange={switchHospital}
              allowDeselect={false}
              w={{ base: 150, sm: 200 }}
            />
            {/* The links sit close together (their own padding spaces them), so a whole-trust admin's
                nine still fit a 1400px window with Templates added (S54). */}
            <Group gap={0} wrap="nowrap">
              {here && nav(`${here.base}/questionnaires`, "Questionnaires")}
              {here && nav(`${here.base}/episodes`, "Episodes", [`${here.base}/patients`])}
              {here && canManageProcedures(here.trust) && nav(`${here.base}/procedures`, "Procedures")}
              {here && canManageProcedures(here.trust) && nav(`${here.base}/pathways`, "Care pathways")}
              {here && canSeeContent(here.trust) && nav(`${here.base}/content`, "Content library")}
              {here && canSeeProms(here.trust) && nav(`${here.base}/proms`, "PROMs")}
              {here && canBuildTemplates(here) && nav(`${here.base}/document-templates`, "Templates")}
              {here && canManageStaff(here.trust) && nav(`${here.base}/staff`, "Staff")}
              {here && canManageSettings(here.trust) && nav(`${here.base}/settings`, "Settings")}
              {here && canSeeAudit(here.trust) && nav(`${here.base}/audit`, "Audit")}
              {me.platformAdmin && nav("/admin", "Platform admin")}
            </Group>
          </Group>
          {/* The name, the badge and Sign out stay at the right edge while the links scroll under
              them (S65 test report 1, finding 1: support has the most links and the longest badge,
              so Sign out was off the screen with nothing on the page to say it was there). */}
          <Group
            wrap="nowrap"
            pl="sm"
            style={{ flexShrink: 0, position: "sticky", right: 0, background: "var(--mantine-color-body)" }}
          >
            <Text size="sm" visibleFrom="md">{me.user.name}</Text>
            {here && (
              <Badge variant="light" color={here.support ? "grape" : undefined} aria-label="Your role here">
                {here.support ? "Preopsis support" : roleLabel[here.role]}
              </Badge>
            )}
            <Button variant="default" size="xs" onClick={signOut}>Sign out</Button>
          </Group>
        </Group>
      </AppShell.Header>
      <AppShell.Main>{page}</AppShell.Main>
    </AppShell>
  );
}

// Every /o/:orgId/h/:hospitalId/… page. Keyed by hospital, so switching hospitals starts afresh, and
// /api/me is read again, so a changed membership shows at once.
export function HospitalLayout() {
  const { hospitalId } = useParams() as { hospitalId: string };
  return (
    <AuthProvider key={hospitalId}>
      <Shell>
        <Outlet />
      </Shell>
    </AuthProvider>
  );
}
