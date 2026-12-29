package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"runtime/debug"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/auth"
	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/role"
)

type ctxKey int

const (
	userKey ctxKey = iota
	placeKey
	patientKey
)

// place is where a request works, and the caller's role there.
type place struct {
	Org      uuid.UUID
	Hospital uuid.UUID // uuid.Nil on a trust route (/api/o/{oid}/…)
	// Role is the caller's role at Hospital: the higher of their trust-wide role and their role
	// at that hospital. On a trust route it's their trust-wide role, or None if they have none.
	Role role.Role
	// TrustRole is the caller's whole-trust role, or None if they belong to some hospitals only.
	// Changing the trust's shared content needs it (S08 answers, 5).
	TrustRole role.Role
	// Hospitals, on a trust route, are the hospitals the caller is a member of one by one.
	Hospitals []uuid.UUID
	// HospitalRoles, on a trust route, is the caller's own role at each of those hospitals (S54: an
	// admin of one hospital builds that hospital's document templates).
	HospitalRoles map[uuid.UUID]role.Role
	// Support: the caller is Preopsis support here (S65, OPS-06) — a platform admin with no
	// membership of this trust. They see what a whole-trust admin sees (Role and TrustRole are
	// role.Admin) and may change nothing: the access check itself refuses every request that
	// isn't a read, so no handler has to remember.
	Support bool
}

// recoverPanics answers a handler's panic with the plain-language 500 and logs it with its
// stack. Without it, Go's server drops the connection and the browser gets no response.
//   - The log names the route pattern, never the path: a patient's path holds their link token.
//   - A response that has already started can't become a 500, so it is aborted instead.
//   - http.ErrAbortHandler is passed on: it is the standard way to abort a response on purpose.
func recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &startedWriter{ResponseWriter: w}
		defer func() {
			err := recover()
			if err == nil {
				return
			}
			if err == http.ErrAbortHandler {
				panic(err)
			}
			if sw.started {
				log.Printf("panic in %s, after the response started: %v\n%s", r.Pattern, err, debug.Stack())
				panic(http.ErrAbortHandler)
			}
			serverError(w, "panic in "+r.Pattern, fmt.Errorf("%v\n%s", err, debug.Stack()))
		}()
		next.ServeHTTP(sw, r)
	})
}

// startedWriter notes whether the handler has started its response.
type startedWriter struct {
	http.ResponseWriter
	started bool
}

func (s *startedWriter) WriteHeader(code int) {
	s.started = true
	s.ResponseWriter.WriteHeader(code)
}

func (s *startedWriter) Write(b []byte) (int, error) {
	s.started = true
	return s.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the real writer.
func (s *startedWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// staffSessionEnded is what a staff request with no live session is told. The page empties itself and
// goes to /login on any 401 (S63), so the wording is only ever read for a moment.
const staffSessionEnded = "Your session has expired. Please sign in again."

// requireUser rejects requests without a live staff session and puts the user in the context.
// Since S63 a session is a staff_sessions row: the cookie carries a random token, and one query
// checks the row is open, was seen within auth.StaffIdle and hasn't passed auth.StaffLife, and
// counts this request as activity. A cookie whose row has ended — Sign out, an admin's "Sign out
// everywhere", or losing the last access — is refused even when somebody copied it (NFR-04).
func (s *server) requireUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(auth.CookieName)
		if err != nil || c.Value == "" {
			writeError(w, http.StatusUnauthorized, "Please sign in.")
			return
		}
		now := s.clock.Now()
		row, err := s.q.TouchStaffSession(r.Context(), db.TouchStaffSessionParams{
			TokenHash: auth.HashSessionToken(c.Value), Now: now, IdleSince: now.Add(-auth.StaffIdle),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, staffSessionEnded)
			return
		}
		if err != nil {
			serverError(w, "staff session", err)
			return
		}
		u := auth.User{ID: row.UserID, Name: row.Name}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey, u)))
	}
}

// supportViewOnly is what Preopsis support is told when it tries to change something (S65,
// OPS-06). The access check itself answers it, so no route can forget.
const supportViewOnly = "Preopsis support can look but not change anything."

// supportNoExport is what Preopsis support is told when it asks for a bulk export (S65): looking
// into one hospital's problem doesn't need the whole audit log or the whole PROMs report.
const supportNoExport = "Preopsis support can't download exports."

// requireHospital puts the caller's place in the context for a route under
// /api/o/{oid}/h/{hid}: they must be a member of the whole trust or of that hospital, and the
// hospital must be in the trust. Anyone else gets 404, so trusts and hospitals can't be probed
// (NFR-04) — except Preopsis support (S65), who gets in with a whole-trust admin's view.
// It must run inside requireUser.
func (s *server) requireHospital(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		oid, errO := uuid.Parse(r.PathValue("oid"))
		hid, errH := uuid.Parse(r.PathValue("hid"))
		if errO != nil || errH != nil {
			writeError(w, http.StatusNotFound, "Hospital not found.")
			return
		}
		rows, err := s.q.RolesAtHospital(r.Context(), db.RolesAtHospitalParams{UserID: currentUser(r).ID, OrgID: oid, HospitalID: hid})
		if err != nil {
			serverError(w, "load roles", err)
			return
		}
		p := place{Org: oid, Hospital: hid}
		for _, row := range rows {
			got := role.Highest(row.Role)
			p.Role = max(p.Role, got)
			if !row.HospitalID.Valid {
				p.TrustRole = max(p.TrustRole, got)
			}
		}
		if p.Role == role.None {
			// S65: Preopsis support. RolesAtHospital answers nothing both for a hospital that
			// isn't the trust's and for a caller with no membership, so the hospital is checked
			// here for itself: a made-up id stays a 404.
			support, err := s.isSupport(r)
			if err != nil {
				serverError(w, "support", err)
				return
			}
			if support {
				in, err := s.q.HospitalInOrg(r.Context(), db.HospitalInOrgParams{OrgID: oid, ID: hid})
				if err != nil {
					serverError(w, "hospital in trust", err)
					return
				}
				support = in
			}
			if !support {
				writeError(w, http.StatusNotFound, "Hospital not found.")
				return
			}
			p.Support, p.Role, p.TrustRole = true, role.Admin, role.Admin
		}
		s.inPlace(w, r, p, next)
	}
}

// requireOrg is requireHospital for a trust route, /api/o/{oid}/…: the caller must be a member
// of the trust or of one of its hospitals. Non-members get 404, Preopsis support a whole-trust
// admin's view (S65).
func (s *server) requireOrg(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		oid, err := uuid.Parse(r.PathValue("oid"))
		if err != nil {
			writeError(w, http.StatusNotFound, orgNotFound)
			return
		}
		rows, err := s.q.ListOrgMemberships(r.Context(), db.ListOrgMembershipsParams{UserID: currentUser(r).ID, OrgID: oid})
		if err != nil {
			serverError(w, "load memberships", err)
			return
		}
		p := place{Org: oid, HospitalRoles: map[uuid.UUID]role.Role{}}
		if len(rows) == 0 {
			support, err := s.isSupport(r) // S65
			if err != nil {
				serverError(w, "support", err)
				return
			}
			if support {
				if support, err = s.q.OrgExists(r.Context(), oid); err != nil {
					serverError(w, "trust exists", err)
					return
				}
			}
			if !support {
				writeError(w, http.StatusNotFound, orgNotFound)
				return
			}
			p.Support, p.Role, p.TrustRole = true, role.Admin, role.Admin
		}
		for _, row := range rows {
			if !row.HospitalID.Valid {
				p.Role = max(p.Role, role.Highest(row.Role))
				p.TrustRole = p.Role
			} else {
				p.Hospitals = append(p.Hospitals, row.HospitalID.UUID)
				p.HospitalRoles[row.HospitalID.UUID] = max(p.HospitalRoles[row.HospitalID.UUID], role.Highest(row.Role))
			}
		}
		s.inPlace(w, r, p, next)
	}
}

// isSupport: the caller is a platform admin, read on every request, so losing the row takes
// effect at their next click (as requirePlatformAdmin does, A-21).
func (s *server) isSupport(r *http.Request) (bool, error) {
	return s.q.IsPlatformAdmin(r.Context(), currentUser(r).ID)
}

// inPlace runs the handler with p in the context — unless p is Preopsis support and the request
// would change something, which is refused here, in the access check, and nowhere else (S65).
// The refusal is written to the trust's own log too: a trust must be able to see that we tried.
func (s *server) inPlace(w http.ResponseWriter, r *http.Request, p place, next http.HandlerFunc) {
	r = r.WithContext(context.WithValue(r.Context(), placeKey, p))
	if p.Support && r.Method != http.MethodGet {
		if err := s.writeAudit(r, &auditEntry{action: supportRefused, org: p.Org, hospital: p.Hospital},
			http.StatusForbidden); err != nil {
			serverError(w, "audit "+supportRefused, err)
			return
		}
		writeError(w, http.StatusForbidden, supportViewOnly)
		return
	}
	next(w, r)
}

// supportCannotExport refuses Preopsis support a bulk export, and says so in the trust's log
// (the route is audited, so the refusal is a row of its own action). The handlers for the audit
// log's CSV and the PROMs report's CSV ask it; everything else support reads is one record at a
// time.
func supportCannotExport(w http.ResponseWriter, r *http.Request) bool {
	if !here(r).Support {
		return false
	}
	writeError(w, http.StatusForbidden, supportNoExport)
	return true
}

// isSupportHere: the request is Preopsis support's (S65). Handlers use it only to leave a read a
// read — a first open that would pre-fill a form, say — never for access.
func isSupportHere(r *http.Request) bool { return here(r).Support }

func currentUser(r *http.Request) auth.User {
	u, _ := r.Context().Value(userKey).(auth.User)
	return u
}

// withAccount puts the signed-in patient's account (their session's, S15) in the context.
func withAccount(ctx context.Context, account uuid.UUID) context.Context {
	return context.WithValue(ctx, patientKey, account)
}

// accountOf is the signed-in patient's account (requirePatient): every trust's record of them
// has joined it. uuid.Nil on other routes.
func accountOf(r *http.Request) uuid.UUID {
	p, _ := r.Context().Value(patientKey).(uuid.UUID)
	return p
}

// here is the request's place; requireHospital or requireOrg has put it there.
func here(r *http.Request) place {
	p, _ := r.Context().Value(placeKey).(place)
	return p
}

// can reports whether the caller's role here is at least need (A-5).
func can(r *http.Request, need role.Role) bool {
	return here(r).Role.AtLeast(need)
}

// canChange reports whether the caller's role is at least need for changing content owned by
// owner: one hospital's own content (owner set) needs that role here; the trust's shared content
// (owner NULL) needs it as a whole-trust role (S08 answers, 5: Rahul, 12 Oct).
func canChange(r *http.Request, owner uuid.NullUUID, need role.Role) bool {
	if owner.Valid {
		return can(r, need)
	}
	return here(r).TrustRole.AtLeast(need)
}

// orgID and hospitalID are the request's trust and hospital, checked by the middleware.
func orgID(r *http.Request) uuid.UUID      { return here(r).Org }
func hospitalID(r *http.Request) uuid.UUID { return here(r).Hospital }

// pathID parses a uuid path value, writing a 404 with notFound when it isn't one.
func pathID(w http.ResponseWriter, r *http.Request, name, notFound string) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue(name))
	if err != nil {
		writeError(w, http.StatusNotFound, notFound)
		return uuid.Nil, false
	}
	return id, true
}

func serverError(w http.ResponseWriter, what string, err error) {
	log.Printf("%s: %v", what, err)
	writeError(w, http.StatusInternalServerError, "Something went wrong. Please try again.")
}
