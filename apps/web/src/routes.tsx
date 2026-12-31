// Every page and its URL. Each route has an id for routes.test.ts. A hospital's pages are under
// /o/<trust>/h/<hospital> (plan C1, S08).
// Each page's code loads when it's first opened (`lazy`), so the patient's link doesn't download the editor.
import type { RouteObject } from "react-router";
import { Root } from "@/pages/Root";
import { NotFound } from "@/pages/NotFound";
import { RouteError } from "@/pages/RouteError";
import { HospitalLayout } from "@/pages/hospital/HospitalLayout";
import { AdminLayout } from "@/pages/admin/AdminLayout";

const h = "/o/:orgId/h/:hospitalId";

export const routes: RouteObject[] = [
  {
    id: "root",
    element: <Root />,
    // Shown while the first page's code loads: nothing, as before.
    HydrateFallback: () => null,
    // Any page that fails to load or crashes: reload once if its code is missing, else a message.
    ErrorBoundary: RouteError,
    children: [
      { id: "home", path: "/", lazy: async () => ({ Component: (await import("@/pages/Home")).Home }) },
      { id: "login", path: "/login", lazy: async () => ({ Component: (await import("@/pages/Login")).Login }) },
      // Cognito's managed login comes back here with the sign-in's code (S12).
      { id: "auth-callback", path: "/auth/callback", lazy: async () => ({ Component: (await import("@/pages/AuthCallback")).AuthCallback }) },
      // The patient's invite link (S14): Continue, then their date of birth, then their questionnaire.
      { id: "invite", path: "/i/:token", lazy: async () => ({ Component: (await import("@/pages/InviteLinkPage")).InviteLinkPage }) },
      {
        id: "patient-episode",
        path: "/home/episodes/:eid",
        lazy: async () => ({ Component: (await import("@/pages/PatientEpisode")).PatientEpisode }),
      },
      {
        // A baseline PROMs form on its own (S57): asked separately, or not started before the HQ was sent.
        id: "patient-proms",
        path: "/home/episodes/:eid/proms/:pfid",
        lazy: async () => ({ Component: (await import("@/pages/PatientEpisode")).PatientProms }),
      },
      // A returning patient (S15): a sign-in link by mobile or email, then their home, every
      // trust's questionnaires; and the link that confirms a new mobile or email.
      { id: "patient-home", path: "/home", lazy: async () => ({ Component: (await import("@/pages/PatientHomePage")).PatientHomePage }) },
      { id: "patient-signin", path: "/signin", lazy: async () => ({ Component: (await import("@/pages/PatientSignin")).PatientSignin }) },
      { id: "signin-link", path: "/s/:token", lazy: async () => ({ Component: (await import("@/pages/SigninLinkPage")).SigninLinkPage }) },
      { id: "verify-contact", path: "/v/:token", lazy: async () => ({ Component: (await import("@/pages/VerifyContact")).VerifyContact }) },
      // The captured texts and emails (MESSAGING=capture: local and QA only).
      { id: "qa-messages", path: "/qa/messages", lazy: async () => ({ Component: (await import("@/pages/QaMessages")).QaMessages }) },
      // The scheduled jobs (S16): run them as of a later time, or move the timer's clock (capture mode only).
      { id: "qa-jobs", path: "/qa/jobs", lazy: async () => ({ Component: (await import("@/pages/QaJobs")).QaJobs }) },
      {
        // No path of its own, so /o/:orgId/h/:hospitalId alone isn't a page.
        id: "hospital",
        element: <HospitalLayout />,
        children: [
          {
            id: "questionnaires",
            path: `${h}/questionnaires`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Questionnaires")).Questionnaires }),
          },
          {
            id: "editor",
            path: `${h}/questionnaires/:qid`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Editor")).Editor }),
          },
          {
            // An HQ's ASA rules (S40), and testing them on the whole HQ.
            id: "rules",
            path: `${h}/questionnaires/:qid/rules`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Rules")).Rules }),
          },
          {
            id: "rules-test",
            path: `${h}/questionnaires/:qid/rules/test`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Rules")).RulesTest }),
          },
          {
            id: "preview",
            path: `${h}/chapters/:cid/preview`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Preview")).Preview }),
          },
          {
            id: "episodes",
            path: `${h}/episodes`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Episodes")).Episodes }),
          },
          {
            // The New episode page (S13): find the patient, or type their details, then the episode.
            id: "new-episode",
            path: `${h}/episodes/new`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/NewEpisode")).NewEpisode }),
          },
          {
            id: "episode",
            path: `${h}/episodes/:eid`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Episode")).Episode }),
          },
          {
            // A patient's page: the trust's record and their episodes at this hospital only (S13).
            id: "patient-record",
            path: `${h}/patients/:pid`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Patient")).Patient }),
          },
          {
            id: "poa",
            path: `${h}/episodes/:eid/poa`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Poa")).Poa }),
          },
          {
            id: "staff",
            path: `${h}/staff`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Staff")).Staff }),
          },
          {
            id: "settings",
            path: `${h}/settings`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Settings")).Settings }),
          },
          {
            id: "audit",
            path: `${h}/audit`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Audit")).Audit }),
          },
          {
            // What's due for deletion (S64, EPI-06): whole-trust admins, linked from Settings.
            id: "retention",
            path: `${h}/retention`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Retention")).Retention }),
          },
          {
            // The trust's procedure list (S19): whole-trust super clinicians and admins.
            id: "procedures",
            path: `${h}/procedures`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Procedures")).Procedures }),
          },
          {
            // The trust's care pathways (S60, PB-741): whole-trust super clinicians and admins.
            id: "pathways",
            path: `${h}/pathways`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Pathways")).Pathways }),
          },
          {
            // The trust's own clinical record boxes (S74): whole-trust admins, from Settings.
            id: "record-boxes",
            path: `${h}/record-boxes`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/RecordBoxes")).RecordBoxes }),
          },
          {
            // The trust's content library (S33): videos and leaflets; whole-trust super clinicians read it, admins change it.
            id: "content",
            path: `${h}/content`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Content")).Content }),
          },
          {
            // The trust's document templates (S54): admins of the whole trust, or of this hospital.
            id: "document-templates",
            path: `${h}/document-templates`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/DocumentTemplates")).DocumentTemplates }),
          },
          {
            id: "document-template",
            path: `${h}/document-templates/:tid`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/DocumentTemplates")).DocumentTemplate }),
          },
          {
            // A document for one episode (S54): a template's blocks, in order, read-only.
            id: "document",
            path: `${h}/episodes/:eid/documents/:tid`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Document")).Document }),
          },
          {
            // The trust's PROMs (S56): the licensed instruments, who may use each, and the trust's
            // check-ins; whole-trust super clinicians and admins, while PROMs are on.
            id: "proms",
            path: `${h}/proms`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Proms")).Proms }),
          },
          {
            // The PROMs report (S59, PRM-06): counts and averages per hospital and time point.
            id: "proms-report",
            path: `${h}/proms/report`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Proms")).PromsReport }),
          },
          {
            // One instrument's preview (S56): fill it in and see the score.
            id: "proms-preview",
            path: `${h}/proms/:pid`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/Proms")).PromsPreview }),
          },
          {
            // Staff filling in the patient's HQ for them (PAT-09, S14).
            id: "patient-form",
            path: `${h}/episodes/:eid/patient-form`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/PatientForm")).PatientForm }),
          },
          {
            // Staff filling in one of the patient's PROMs forms for them (S57 answers 6).
            id: "patient-form-proms",
            path: `${h}/episodes/:eid/patient-form/proms/:pfid`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/PatientForm")).PatientPromsForm }),
          },
          {
            id: "validate",
            path: `${h}/episodes/:eid/sets/:cid`,
            lazy: async () => ({ Component: (await import("@/pages/hospital/ValidateSetPage")).ValidateSetPage }),
          },
        ],
      },
      {
        // The platform admin's console (S10): trusts and their hospitals; the content library (S33). No patient data (OPS-06).
        id: "admin",
        element: <AdminLayout />,
        children: [
          { id: "admin-trusts", path: "/admin", lazy: async () => ({ Component: (await import("@/pages/admin/Trusts")).Trusts }) },
          {
            id: "admin-new-trust",
            path: "/admin/trusts/new",
            lazy: async () => ({ Component: (await import("@/pages/admin/NewTrust")).NewTrust }),
          },
          {
            id: "admin-trust",
            path: "/admin/trusts/:orgId",
            lazy: async () => ({ Component: (await import("@/pages/admin/Trust")).Trust }),
          },
          {
            // Preopsis's content library and the platform's starter questions (S33).
            id: "admin-content",
            path: "/admin/content",
            lazy: async () => ({ Component: (await import("@/pages/admin/Content")).Content }),
          },
          {
            // Preopsis's ready-made document templates (S54, DOC-03).
            id: "admin-document-templates",
            path: "/admin/document-templates",
            lazy: async () => ({ Component: (await import("@/pages/admin/DocumentTemplates")).DocumentTemplates }),
          },
          {
            id: "admin-document-template",
            path: "/admin/document-templates/:tid",
            lazy: async () => ({ Component: (await import("@/pages/admin/DocumentTemplates")).DocumentTemplate }),
          },
        ],
      },
      { id: "not-found", path: "*", element: <NotFound /> },
    ],
  },
];
