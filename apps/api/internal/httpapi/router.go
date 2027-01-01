// Package httpapi holds the HTTP router, middleware and handlers.
package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rlamba89/poised/apps/api/internal/auth"
	"github.com/rlamba89/poised/apps/api/internal/clock"
	"github.com/rlamba89/poised/apps/api/internal/cognito"
	"github.com/rlamba89/poised/apps/api/internal/config"
	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/evaluate"
	"github.com/rlamba89/poised/apps/api/internal/invite"
	"github.com/rlamba89/poised/apps/api/internal/jobs"
	"github.com/rlamba89/poised/apps/api/internal/logic"
	"github.com/rlamba89/poised/apps/api/internal/messaging"
	"github.com/rlamba89/poised/apps/api/internal/storage"
)

// Deps is what the routers need; tests pass fakes.
type Deps struct {
	Pool    *pgxpool.Pool
	Config  config.Config  // the token secret, DEV_LOGIN, MESSAGING and the per-country values
	Cognito cognito.Client // staff accounts, their invitations and the sign-in's code exchange (S09, S12)
	// CognitoKeys check the pool's ID tokens (S12). nil: the pool's own published keys (JWKS);
	// tests pass a fixed set.
	CognitoKeys cognito.Keys
	Clock       clock.Clock     // nil: the system clock
	SMS         messaging.SMS   // patients' texts (S14): captured until S17
	Email       messaging.Email // patients' emails (S14): captured until S17
	// Evaluator is the evaluate service (S41, D-1): an HQ's results when it's sent, and the publish
	// checks. Locally npm run evaluate (make dev starts it); evaluate.Recorder in tests.
	Evaluator evaluate.Evaluator
	// Logic is the clinical logic number a publish stamps on a version (S66): nil is this build's
	// own (internal/logic), which is what every deployment uses; a test plays a release with it.
	Logic func() int
	// Storage keeps the episodes' files (S50): a local folder (make dev), the S3 bucket on AWS
	// (S53), storage.Recorder in tests. A local store's dev-only upload and download routes are
	// served too.
	Storage storage.Storage
}

type server struct {
	pool    *pgxpool.Pool // for transactions; queries inside them use db.New(tx)
	q       db.Querier
	secret  []byte
	cfg     config.Config
	cognito cognito.Client
	clock   clock.Clock
	sms     messaging.SMS
	email   messaging.Email
	eval    evaluate.Evaluator
	logic   func() int // the clinical logic number a publish stamps on a version (S66)
	storage storage.Storage
	inviter invite.Sender    // the patient's invites and Resend (S14); reminders use it too (S16)
	jobs    jobs.Runner      // the scheduled jobs, for the QA "run jobs as of" route (S16)
	idToken cognito.Verifier // checks the ID token at the Cognito sign-in (S12), when there's a pool

	published publishedCache // published versions' questions, each read once (question_keys.go)
}

func newServer(d Deps) *server {
	if d.Cognito == nil {
		panic("httpapi: Deps.Cognito is not set") // a missing one would lose every invitation
	}
	if d.SMS == nil || d.Email == nil {
		panic("httpapi: Deps.SMS or Deps.Email is not set") // a missing one would lose every invite
	}
	if d.Evaluator == nil {
		panic("httpapi: Deps.Evaluator is not set") // a missing one would leave every sent HQ unchecked
	}
	if d.Storage == nil {
		panic("httpapi: Deps.Storage is not set") // a missing one would lose every file
	}
	if d.Clock == nil {
		d.Clock = clock.Real{}
	}
	if d.Logic == nil {
		d.Logic = logic.Current
	}
	inviter := invite.Sender{Pool: d.Pool, SMS: d.SMS, Email: d.Email, Clock: d.Clock,
		AppURL: d.Config.Country.AppURL, PhoneCountry: d.Config.Country.PhoneCountry}
	s := &server{pool: d.Pool, q: db.New(d.Pool), secret: []byte(d.Config.TokenSecret), cfg: d.Config,
		cognito: d.Cognito, clock: d.Clock, sms: d.SMS, email: d.Email, eval: d.Evaluator, logic: d.Logic, storage: d.Storage, inviter: inviter,
		jobs: jobs.Runner{Pool: d.Pool, Inviter: inviter, DefaultZone: d.Config.Country.TimeZone, Storage: d.Storage}}
	if pool := d.Config.Cognito; pool.Enabled() {
		keys := d.CognitoKeys
		if keys == nil {
			keys = &cognito.JWKS{URL: cognito.JWKSURL(pool.Issuer())}
		}
		s.idToken = cognito.Verifier{Issuer: pool.Issuer(), ClientID: pool.ClientID, Keys: keys}
	}
	return s
}

// NewStaffRouter serves the staff API: /api/o/…, /api/me, /api/codes, /api/categories,
// /api/logout, and the dev login when DEV_LOGIN=true. On AWS it's the staff-api Lambda (D-4).
func NewStaffRouter(d Deps) http.Handler { return mount(newServer(d), (*server).staffRoutes) }

// NewPatientRouter serves only the patient's link, /api/p/…: the patient-api Lambda (D-4).
func NewPatientRouter(d Deps) http.Handler { return mount(newServer(d), (*server).patientRoutes) }

// NewRouter mounts both on one mux, for the local all-in-one server (cmd/api) and the tests.
func NewRouter(d Deps) http.Handler { return routes(newServer(d)) }

func routes(s *server) http.Handler {
	return mount(s, (*server).staffRoutes, (*server).patientRoutes)
}

// mount builds a mux with the routes every function serves, plus the given groups.
// Paths use Go 1.22+ method and wildcard patterns.
func mount(s *server, groups ...func(*server, *http.ServeMux)) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.health)
	mux.HandleFunc("GET /api/config", s.publicConfig)
	if s.cfg.Messaging == config.MessagingCapture { // the captured SMS and email (local and QA only)
		qa := s.qaTool
		mux.HandleFunc("GET /api/qa/messages", qa(s.qaMessages))
		mux.HandleFunc("DELETE /api/qa/rate-limits", qa(s.qaResetRateLimits)) // a tester's fresh start (S15)
		mux.HandleFunc("GET /api/qa/client", qa(noStore(s.qaClient)))         // the address rate limits count (S06)
		// The scheduled jobs (S16): run them as of a later time, or move the local timer's clock.
		mux.HandleFunc("GET /api/qa/jobs", qa(s.qaJobs))
		mux.HandleFunc("POST /api/qa/jobs/run", qa(s.qaRunJobs))
		mux.HandleFunc("PUT /api/qa/jobs/clock", qa(s.qaSetJobsClock))
	}
	// The local store's upload and download (S50; STORAGE=local, never on AWS): what S3's presigned
	// POST and GET are there. Each request carries its own signature, so no sign-in.
	if local, ok := s.storage.(*storage.Local); ok { // only the local store; config refuses it on AWS
		local.Routes(mux)
	}
	for _, add := range groups {
		add(s, mux)
	}
	return recoverPanics(mux)
}

func (s *server) staffRoutes(mux *http.ServeMux) {
	user := s.requireUser
	// Every trust's data is under /api/o/{oid}: a hospital's under /api/o/{oid}/h/{hid}.
	hosp := func(h http.HandlerFunc) http.HandlerFunc { return s.requireUser(s.requireHospital(h)) }
	org := func(h http.HandlerFunc) http.HandlerFunc { return s.requireUser(s.requireOrg(h)) }

	if s.cfg.DevLogin { // the stub sign-in: local only (config refuses it on AWS, S12)
		mux.HandleFunc("GET /api/dev/users", s.devUsers)
		mux.HandleFunc("POST /api/dev/login", s.devLogin)
	}
	if s.cfg.Cognito.Enabled() { // Cognito's managed login sends the browser back with a code (S12)
		mux.HandleFunc("POST /api/auth/callback", noStore(s.cognitoCallback))
	}
	mux.HandleFunc("POST /api/logout", s.logout)
	mux.HandleFunc("GET /api/me", user(s.me))
	mux.HandleFunc("GET /api/codes", user(s.searchCodes))
	mux.HandleFunc("GET /api/categories", user(s.listCategories))

	// The superadmin console (S10): platform admins only (A-21). Since S65 a platform admin may
	// also view every trust's own data through the routes above, as Preopsis support (OPS-06).
	admin := func(h http.HandlerFunc) http.HandlerFunc { return s.requireUser(requirePlatformAdmin(s.q, h)) }
	mux.HandleFunc("GET /api/admin/opt-ins", admin(s.adminOptInDefs))
	mux.HandleFunc("GET /api/admin/orgs", admin(s.adminListOrgs))
	mux.HandleFunc("POST /api/admin/orgs", admin(s.adminCreateOrg))
	mux.HandleFunc("GET /api/admin/orgs/{oid}", admin(s.adminGetOrg))
	mux.HandleFunc("PATCH /api/admin/orgs/{oid}", admin(s.adminUpdateOrg)) // suspend, re-activate, opt-ins
	mux.HandleFunc("POST /api/admin/orgs/{oid}/hospitals", admin(s.adminAddHospital))
	mux.HandleFunc("PATCH /api/admin/orgs/{oid}/hospitals/{hid}", admin(s.adminUpdateHospital))
	mux.HandleFunc("POST /api/admin/orgs/{oid}/admins", admin(s.adminInviteAdmin))
	// The content library (S33): Preopsis's videos and leaflets, and the platform's starter
	// questions, which a platform admin retires or offers again (content.go).
	mux.HandleFunc("GET /api/admin/content", admin(s.adminListContent))
	mux.HandleFunc("POST /api/admin/content", admin(s.adminAddContent))
	mux.HandleFunc("PATCH /api/admin/content/{cid}", admin(s.adminChangeContent))
	// Document templates (S54, DOC-03): Preopsis's ready-made ones (document_templates.go).
	mux.HandleFunc("GET /api/admin/document-templates", admin(s.adminListTemplates))
	mux.HandleFunc("POST /api/admin/document-templates", admin(s.adminAddTemplate))
	mux.HandleFunc("PATCH /api/admin/document-templates/{tid}", admin(s.adminChangeTemplate))
	mux.HandleFunc("GET /api/admin/library-questions", admin(s.adminListStarterQuestions))
	mux.HandleFunc("PATCH /api/admin/library-questions/{lid}", admin(s.adminRetireStarterQuestion))

	// The trust's settings and each hospital's (S10): whole-trust admins only.
	mux.HandleFunc("GET /api/o/{oid}/settings", org(s.getTrustSettings))
	mux.HandleFunc("PATCH /api/o/{oid}/settings", org(s.patchTrustSettings))

	// The trust's staff (S09): whole-trust admins only.
	mux.HandleFunc("GET /api/o/{oid}/staff", org(s.listStaff))
	mux.HandleFunc("POST /api/o/{oid}/staff/invites", org(s.inviteStaff))
	mux.HandleFunc("DELETE /api/o/{oid}/staff/{uid}", org(s.removeStaff)) // all their access to the trust
	// One membership: {scope} is "trust" (the whole trust) or a hospital id.
	mux.HandleFunc("PATCH /api/o/{oid}/staff/{uid}/access/{scope}", org(s.updateStaffAccess))
	mux.HandleFunc("DELETE /api/o/{oid}/staff/{uid}/access/{scope}", org(s.removeStaffAccess))
	// S63: end every session the person has open, wherever they are signed in (NFR-04).
	mux.HandleFunc("POST /api/o/{oid}/staff/{uid}/sign-out", org(s.audited("session.end_all", s.signOutStaffEverywhere)))

	// Due for deletion (S64, EPI-06): whole-trust admins only; reading it and keeping a record are
	// audited, because both name patients. The deletion itself is the job's, and its record is the
	// tombstone.
	mux.HandleFunc("GET /api/o/{oid}/retention", org(retentionAdmin(s.audited("retention.list", s.listRetention))))
	mux.HandleFunc("POST /api/o/{oid}/retention/{eid}/hold", org(retentionAdmin(s.audited("retention.hold", s.holdRetention))))
	mux.HandleFunc("DELETE /api/o/{oid}/retention/{eid}/hold", org(retentionAdmin(s.audited("retention.release", s.releaseRetention))))

	// The audit log (S11): whole-trust admins only; ?format=csv exports it. Reading it is audited too.
	mux.HandleFunc("GET /api/o/{oid}/audit", org(auditAdmin(s.audited("audit.view", s.listAudit))))

	// The trust's procedure list (S19, PRC-01): everyone in the trust reads it; whole-trust super
	// clinicians and admins change it, and each change is in the audit log.
	mux.HandleFunc("GET /api/o/{oid}/procedures", org(s.listProcedures))
	mux.HandleFunc("POST /api/o/{oid}/procedures", org(s.audited("procedure.create", s.createProcedure)))
	mux.HandleFunc("PATCH /api/o/{oid}/procedures/{prid}", org(s.audited("procedure.update", s.updateProcedure)))

	// The trust's care pathways (S60, PB-741): everyone in the trust reads them; whole-trust super
	// clinicians and admins change them. No patient data, so not audited (as S54's templates).
	mux.HandleFunc("GET /api/o/{oid}/pathways", org(s.listPathways))
	mux.HandleFunc("POST /api/o/{oid}/pathways", org(s.createPathway))
	mux.HandleFunc("PATCH /api/o/{oid}/pathways/{wid}", org(s.updatePathway))

	// The trust's own clinical record boxes and lines (S74): everyone in the trust reads them;
	// whole-trust admins change them. No patient data, so not audited (as S60's pathways).
	mux.HandleFunc("GET /api/o/{oid}/record-boxes", org(s.listRecordBoxes))
	mux.HandleFunc("POST /api/o/{oid}/record-boxes", org(s.createRecordBox))
	mux.HandleFunc("PATCH /api/o/{oid}/record-boxes/{bid}", org(s.updateRecordBox))

	// The question library (S24): the platform's starter set and the trust's own, for whole-trust
	// super clinicians and admins; no patient data (library.go).
	mux.HandleFunc("GET /api/o/{oid}/library-questions", org(s.listLibrary))
	mux.HandleFunc("POST /api/o/{oid}/library-questions", org(s.saveToLibrary))
	mux.HandleFunc("DELETE /api/o/{oid}/library-questions/{lid}", org(s.removeFromLibrary))

	// The content library (S33): the trust's own videos and leaflets, changed by its whole-trust
	// admins and read by its whole-trust super clinicians, with Preopsis's; the search is what an
	// author may pick (S34). No patient data (content.go).
	mux.HandleFunc("GET /api/o/{oid}/content", org(s.listContent))
	mux.HandleFunc("POST /api/o/{oid}/content", org(s.addTrustContent))
	mux.HandleFunc("GET /api/o/{oid}/content/search", org(s.searchContent))
	mux.HandleFunc("PATCH /api/o/{oid}/content/{cid}", org(s.changeTrustContent))

	// Document templates (S54, DOC-01): the trust's own, built by its whole-trust admins (for every
	// hospital or one) and by an admin of one hospital (that hospital's); a hospital's list is what
	// anyone there may open a document with. No patient data (document_templates.go).
	mux.HandleFunc("GET /api/o/{oid}/document-templates", org(s.listTrustTemplates))
	mux.HandleFunc("POST /api/o/{oid}/document-templates", org(s.addTrustTemplate))
	mux.HandleFunc("PATCH /api/o/{oid}/document-templates/{tid}", org(s.changeTrustTemplate))
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/document-templates", hosp(s.listHospitalTemplates))

	// The trust's PROMs (S56, PRM-07/08): the licensed instruments, who may use each, a preview of
	// each, and the trust's check-ins; whole-trust super clinicians and admins (proms.go).
	mux.HandleFunc("GET /api/o/{oid}/proms", org(s.getProms))
	// The PROMs report (S59, PRM-06): counts and averages per hospital and time point, with a CSV
	// download; a group of fewer than five patients is suppressed in Go (proms_report.go). It reads
	// over patient data, so it's audited, as the audit log's own export is. These two literal paths
	// win over {pid} below.
	mux.HandleFunc("GET /api/o/{oid}/proms/report", org(s.audited("proms.report", s.getPromsReport)))
	mux.HandleFunc("GET /api/o/{oid}/proms/report.csv", org(s.audited("proms.report", s.getPromsReport)))
	mux.HandleFunc("GET /api/o/{oid}/proms/{pid}", org(s.getPromsInstrument))

	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/questionnaires", hosp(s.listQuestionnaires))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/questionnaires", hosp(s.createQuestionnaire))
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/questionnaires/{qid}", hosp(s.getQuestionnaire))
	mux.HandleFunc("DELETE /api/o/{oid}/h/{hid}/questionnaires/{qid}", hosp(s.deleteQuestionnaire))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/questionnaires/{qid}/chapters", hosp(s.addChapter))
	mux.HandleFunc("PUT /api/o/{oid}/h/{hid}/questionnaires/{qid}/chapter-order", hosp(s.reorderChapters))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/questionnaires/{qid}/publish", hosp(s.publishQuestionnaire))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/questionnaires/{qid}/versions", hosp(s.createVersion))
	mux.HandleFunc("PUT /api/o/{oid}/h/{hid}/questionnaires/{qid}/rules", hosp(s.saveRules)) // S40: the draft's ASA rules
	// Where the trust uses each question key (S23): the editor's pre-fill label and option lock (question_keys.go).
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/questionnaires/{qid}/question-keys", hosp(s.questionKeys))
	// "Same as…" (S24): the keys a question could take, each with whether it's compatible (question_keys.go).
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/questionnaires/{qid}/question-keys/search", hosp(s.searchQuestionKeys))

	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/chapters/{cid}", hosp(s.getChapter))
	mux.HandleFunc("PATCH /api/o/{oid}/h/{hid}/chapters/{cid}", hosp(s.updateChapter))
	mux.HandleFunc("DELETE /api/o/{oid}/h/{hid}/chapters/{cid}", hosp(s.deleteChapter))
	mux.HandleFunc("PUT /api/o/{oid}/h/{hid}/chapters/{cid}/content", hosp(s.saveContent))

	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/option-lists", hosp(s.listOptionLists))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/option-lists", hosp(s.createOptionList))
	mux.HandleFunc("PUT /api/o/{oid}/h/{hid}/option-lists/{lid}", hosp(s.updateOptionList))
	mux.HandleFunc("DELETE /api/o/{oid}/h/{hid}/option-lists/{lid}", hosp(s.deleteOptionList))

	// Patient data: each request writes one audit row (audited, S11; STF-06).
	// Patients (S13): this hospital's only. A new patient is created with their first episode.
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/patients", hosp(s.audited("patient.search", s.searchPatients)))
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/patients/{pid}", hosp(s.audited("patient.view", s.getPatient)))
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/published-hqs", hosp(s.listPublishedHQs))
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/episodes", hosp(s.audited("episode.list", s.listEpisodes)))
	mux.HandleFunc("GET /api/o/{oid}/episodes", org(s.audited("episode.list_trust", s.listTrustEpisodes))) // "All hospitals" (STF-03)
	// The worklists' tabs (S21, EPI-02): their labels and counts; the lists are ?worklist= above (worklists.go).
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/worklists", hosp(s.listWorklists))
	mux.HandleFunc("GET /api/o/{oid}/worklists", org(s.listTrustWorklists))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes", hosp(s.audited("episode.create", s.createEpisode)))
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/episodes/{eid}", hosp(s.audited("episode.view", s.getEpisode)))
	mux.HandleFunc("PATCH /api/o/{oid}/h/{hid}/episodes/{eid}", hosp(s.audited("episode.update", s.updateEpisode)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/notes", hosp(s.audited("episode.note", s.addEpisodeNote)))
	// The status (S20): the transition table's moves, cancel, re-open and undo (statuses.go).
	mux.HandleFunc("PATCH /api/o/{oid}/h/{hid}/episodes/{eid}/status", hosp(s.audited("episode.status", s.changeStatus)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/cancel", hosp(s.audited("episode.cancel", s.cancelEpisode)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/reopen", hosp(s.audited("episode.reopen", s.reopenReview)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/undo", hosp(s.audited("episode.undo", s.undoStatus)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/triage-checked", hosp(s.audited("triage.checked", s.triageChecked))) // S42
	// Archive and un-archive (S22, EPI-04): a super clinician's; an archived episode is read-only.
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/archive", hosp(s.audited("episode.archive", s.archiveEpisode)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/unarchive", hosp(s.audited("episode.unarchive", s.unarchiveEpisode)))
	// Tasks (S21, TSK-01): anyone at the hospital adds, completes or re-opens one (tasks.go).
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/episodes/{eid}/tasks", hosp(s.audited("task.list", s.listTasks)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/tasks", hosp(s.audited("task.create", s.createTask)))
	mux.HandleFunc("PATCH /api/o/{oid}/h/{hid}/episodes/{eid}/tasks/{tid}", hosp(s.audited("task.update", s.updateTask)))
	// A rule's flag (S43): any clinician at the hospital clears it with a reason (flags.go).
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/flags/{fid}/clear", hosp(s.audited("flag.clear", s.clearFlag)))
	// Clinical records (S46, S73; OBS-01–03): any clinician at the hospital adds an entry to a box,
	// corrects one value or marks one value — or a whole entry — entered in error, each with a
	// reason; never edited or deleted (observations.go).
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/episodes/{eid}/observations", hosp(s.audited("observation.list", s.listObservations)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/observations", hosp(s.audited("observation.add", s.addObservationEntry)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/observations/entries/{entryid}/entered-in-error",
		hosp(s.audited("observation.entryError", s.markEntryInError)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/observations/{obsid}/correct",
		hosp(s.audited("observation.correct", s.correctObservation)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/observations/{obsid}/entered-in-error",
		hosp(s.audited("observation.error", s.markObservationInError)))
	// Assessments (S47; §9): any clinician at the hospital adds one (STOP-Bang), saves its answers
	// and confirms it; the browser pre-fills and scores it (assessments.go).
	// S57: the episode's PROMs panel (its baselines, their state and result; the plan's lines).
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/episodes/{eid}/proms", hosp(s.audited("proms.list", s.getEpisodeProms)))
	// S58 (PRM-04): staff stop an episode's PROMs follow-ups on the patient's behalf, with a
	// reason, and start them again at the patient's request.
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/proms/opt-out", hosp(s.audited("proms.opt_out", s.staffOptOutProms)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/proms/resume", hosp(s.audited("proms.resume", s.staffResumeProms)))
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/episodes/{eid}/assessments", hosp(s.audited("assessment.list", s.listAssessments)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/assessments", hosp(s.audited("assessment.add", s.addAssessment)))
	mux.HandleFunc("PUT /api/o/{oid}/h/{hid}/episodes/{eid}/assessments/{fid}", hosp(s.audited("assessment.save", s.saveAssessment)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/assessments/{fid}/confirm",
		hosp(s.audited("assessment.confirm", s.confirmAssessment)))
	// The anaesthetist's ASA grades (S44b): a history, never edited or deleted (asa_grades.go). Any
	// clinician at the hospital adds one, or marks one entered in error.
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/anaesthetist-asa", hosp(s.audited("asa.add", s.addAnaesthetistGrade)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/anaesthetist-asa/{gid}/entered-in-error",
		hosp(s.audited("asa.error", s.markAnaesthetistGradeInError)))
	// The patient's Information for the episode (S36, INF-04): its videos and leaflets, copied from
	// its procedure and added to by anyone at the hospital (information.go).
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/episodes/{eid}/information", hosp(s.audited("information.list", s.listEpisodeInfo)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/information", hosp(s.audited("information.add", s.addEpisodeInfo)))
	mux.HandleFunc("DELETE /api/o/{oid}/h/{hid}/episodes/{eid}/information/{cid}", hosp(s.audited("information.remove", s.removeEpisodeInfo)))
	// Files (S50, FIL-01): any clinician at the hospital uploads one, hospital only or shared with
	// the patient, shares or unshares it, or marks it removed with a reason; the browser uploads to
	// and downloads from storage itself (files.go).
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/episodes/{eid}/files", hosp(s.audited("file.list", s.listFiles)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/files/upload-url", hosp(s.audited("file.upload_url", s.fileUploadURL)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/files", hosp(s.audited("file.upload", s.recordFile)))
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/episodes/{eid}/files/{fid}/download", hosp(s.audited("file.download", s.downloadFile)))
	mux.HandleFunc("PUT /api/o/{oid}/h/{hid}/episodes/{eid}/files/{fid}/visibility", hosp(s.audited("file.visibility", s.changeFileVisibility)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/files/{fid}/remove", hosp(s.audited("file.remove", s.removeFile)))
	// A document's Print or Download PDF (S55 answers 3): one row naming the episode and template;
	// the browser makes the PDF itself (document_templates.go).
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/documents/{tid}/printed",
		hosp(s.audited("document.print", s.documentPrinted)))
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/episodes/{eid}/hq", hosp(s.audited("answers.view", s.episodeHQ)))
	mux.HandleFunc("PUT /api/o/{oid}/h/{hid}/episodes/{eid}/answers/{cid}", hosp(s.audited("answers.save", s.saveClinicianAnswers)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/complete-review", hosp(s.audited("review.complete", s.completeReview)))
	// The patient's invite (S14): a new link by SMS and email, replacing the old one.
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/resend-invite", hosp(s.audited("invite.resend", s.resendInvite)))
	// S61 answers 1: the pathway's HQ step is still to come, and staff send the invitation now.
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/send-invite", hosp(s.audited("invite.send", s.sendInviteNow)))
	// Completing the HQ on the patient's behalf (PAT-09): their form, answers marked "entered by".
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/episodes/{eid}/patient-form", hosp(s.audited("behalf.view", s.staffPatientForm)))
	mux.HandleFunc("PUT /api/o/{oid}/h/{hid}/episodes/{eid}/patient-form/answers/{cid}", hosp(s.audited("behalf.save", s.staffSavePatientForm)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/patient-form/submit", hosp(s.audited("behalf.submit", s.staffSubmitPatientForm)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/patient-form/prefill/{cid}", hosp(s.audited("behalf.prefill", s.staffPrefillChoice)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/patient-form/files/upload-url", hosp(s.audited("behalf.file_upload_url", s.behalfFileUploadURL)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/patient-form/files", hosp(s.audited("behalf.file_upload", s.behalfRecordFile)))
	// S57 (PRM-02, answers 6): a baseline PROMs form filled in for the patient, by the same handlers.
	mux.HandleFunc("GET /api/o/{oid}/h/{hid}/episodes/{eid}/patient-form/proms/{pfid}", hosp(s.audited("behalf.proms_view", s.staffPatientForm)))
	mux.HandleFunc("PUT /api/o/{oid}/h/{hid}/episodes/{eid}/patient-form/proms/{pfid}/answers/{cid}", hosp(s.audited("behalf.proms_save", s.staffSavePatientForm)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/patient-form/proms/{pfid}/submit", hosp(s.audited("behalf.proms_submit", s.staffSubmitPatientForm)))
	mux.HandleFunc("POST /api/o/{oid}/h/{hid}/episodes/{eid}/patient-form/proms/{pfid}/prefill/{cid}", hosp(s.audited("behalf.prefill", s.staffPrefillChoice)))
}

// patientRoutes are the patient's (S14, A-4): their link's Continue and date of birth, which
// start a session, then their episodes' HQs with that session. There's no GET on a link: the link
// alone returns nothing. Each request is audited with the patient as the actor (S11).
func (s *server) patientRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/p/links/{token}/continue", noStore(s.audited("link.open", s.linkContinue)))
	mux.HandleFunc("POST /api/p/links/{token}/dob", noStore(s.audited("link.dob", s.linkDob)))
	mux.HandleFunc("POST /api/p/logout", noStore(s.patientLogout))
	// A session held in the database (patient_sessions), checked on every request.
	session := func(h http.HandlerFunc) http.HandlerFunc { return noStore(s.requirePatient(h)) }
	mux.HandleFunc("GET /api/p/episodes/{eid}", session(s.audited("link.view", s.patientForm)))
	mux.HandleFunc("PUT /api/p/episodes/{eid}/answers/{cid}", session(s.audited("link.save", s.savePatientForm)))
	mux.HandleFunc("POST /api/p/episodes/{eid}/submit", session(s.audited("link.submit", s.submitPatientForm)))
	mux.HandleFunc("POST /api/p/episodes/{eid}/prefill/{cid}", session(s.audited("link.prefill", s.patientPrefillChoice)))
	// S57 (PRM-02): a baseline PROMs form, by the HQ's own handlers.
	// S58 (PRM-04): "Stop these follow-up questionnaires" on the patient's home.
	mux.HandleFunc("POST /api/p/episodes/{eid}/proms/opt-out", session(s.audited("link.proms_opt_out", s.patientOptOutProms)))
	mux.HandleFunc("GET /api/p/episodes/{eid}/proms/{pfid}", session(s.audited("link.proms_view", s.patientForm)))
	mux.HandleFunc("PUT /api/p/episodes/{eid}/proms/{pfid}/answers/{cid}", session(s.audited("link.proms_save", s.savePatientForm)))
	mux.HandleFunc("POST /api/p/episodes/{eid}/proms/{pfid}/submit", session(s.audited("link.proms_submit", s.submitPatientForm)))
	mux.HandleFunc("POST /api/p/episodes/{eid}/proms/{pfid}/prefill/{cid}", session(s.audited("link.prefill", s.patientPrefillChoice)))
	// The episode's Information (S36, INF-04): its videos and leaflets, and the hospital's phone and email.
	mux.HandleFunc("GET /api/p/episodes/{eid}/information", session(s.audited("link.information", s.patientInfo)))
	// The episode's files (S51, FIL-02): those shared with the patient and their own uploads.
	mux.HandleFunc("GET /api/p/episodes/{eid}/files", session(s.audited("link.files", s.patientFiles)))
	mux.HandleFunc("POST /api/p/episodes/{eid}/files/upload-url", session(s.audited("link.file_upload_url", s.patientFileUploadURL)))
	mux.HandleFunc("POST /api/p/episodes/{eid}/files", session(s.audited("link.file_upload", s.patientRecordFile)))
	mux.HandleFunc("GET /api/p/episodes/{eid}/files/{fid}/download", session(s.audited("link.file_download", s.patientDownloadFile)))

	// Accounts across trusts (S15): a returning patient's sign-in link (by mobile or email, then
	// Continue and their date of birth, as an invite), their home, and changing a contact. The
	// home and the changes write a row to each trust's log whose records they read or changed.
	mux.HandleFunc("POST /api/p/signin", noStore(s.requestSignin))
	mux.HandleFunc("POST /api/p/signin/{token}/continue", noStore(s.signinContinue))
	mux.HandleFunc("POST /api/p/signin/{token}/dob", noStore(s.audited("account.join", s.signinDob)))
	mux.HandleFunc("GET /api/p/home", session(s.audited("home.view", s.patientHome)))
	mux.HandleFunc("POST /api/p/contact", session(s.requestContactChange))
	mux.HandleFunc("POST /api/p/contact/{token}/confirm", noStore(s.audited("contact.update", s.confirmContact)))
	// Closing the account (S22, EPI-09): the login goes; every trust's records and episodes stay.
	mux.HandleFunc("POST /api/p/account/close", session(s.audited("account.close", s.closeAccount)))
}

// qaTool guards a tester's tool (S12). With the dev login on (local) anyone can sign in as
// anyone, the platform admin included, so a check would add nothing and the tools stay open;
// without it (QA) they need a signed-in platform admin, so nothing on QA works without credentials.
func (s *server) qaTool(h http.HandlerFunc) http.HandlerFunc {
	if s.cfg.DevLogin {
		return h
	}
	return s.requireUser(requirePlatformAdmin(s.q, h))
}

// publicConfig is the deployment's public per-country values (A-20), read once by the web app.
// No sign-in: the sign-in page and the patient's link need it first.
func (s *server) publicConfig(w http.ResponseWriter, r *http.Request) {
	p := s.cfg.Public()
	// How long a staff session may sit idle (S63): the web app warns two minutes before it ends,
	// so the number lives in auth alone and the browser is told it rather than holding its own.
	p.StaffIdleSeconds = int(auth.StaffIdle.Seconds())
	writeJSON(w, http.StatusOK, p)
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	if _, err := s.q.Ping(r.Context()); err != nil {
		log.Printf("health: %v", err)
		writeError(w, http.StatusServiceUnavailable, "The database is not reachable.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// readJSON decodes the body into v, answering 400 itself when it can't.
func readJSON(w http.ResponseWriter, r *http.Request, maxBytes int64, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBytes)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "The request could not be read.")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

// writeError sends the plain-language error shape used by every endpoint (DSG-04).
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
