package httpapi

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/pathway"
	"github.com/rlamba89/poised/apps/api/internal/proms"
)

// The PROMs report (plan C9, session S59; PRM-06, S59 answers 4): for one procedure and a range of
// discharge dates, per hospital and time point, how many patients were asked, how many answered,
// how many Missed or opted out, the completion rate, and the average baseline, follow-up and
// change. For the trust's whole-trust super clinicians and admins, while PROMs are on; a
// hospital-scoped user is refused, as the PROMs page refuses them.
//
// **A group of fewer than five patients shows nothing but "fewer than 5"** (answers 4), and that is
// decided here, not in the browser, so the CSV can never carry the numbers either. The reply holds
// grouped rows only — never a patient, never an episode — so it stays small (Lambda's 6 MB limit).
//
// **Per hospital only, not per consultant:** an episode's consultant is free text, so "Mr Shah" and
// "Shah" would be two people (answers 4).

// MinReportGroup is the fewest patients a group may have before its numbers are shown.
const MinReportGroup = 5

const (
	reportProcedure = "Choose a procedure."
	reportDates     = "Give the discharge dates as from and to, for example 2026-01-01."
	reportOrder     = "The “from” date must be on or before the “to” date."
	reportRange     = "Choose a range of 5 years or less."
)

// maxReportDays keeps one request's work bounded; the page asks for a range, not all of history.
const maxReportDays = 5 * 366

// promsReportRow is one hospital's one time point. Every number is a pointer: a suppressed group
// sends none of them at all.
type promsReportRow struct {
	HospitalID uuid.UUID `json:"hospitalId"`
	Hospital   string    `json:"hospital"`
	Instrument string    `json:"instrument"` // the stored key: an instrument's id, or "checkin:<id>"
	Name       string    `json:"name"`
	At         string    `json:"at"`   // what the days count from: discharge, or the operation (S62)
	Days       int32     `json:"days"` // days after it
	// Suppressed: fewer than MinReportGroup patients, so the row says "fewer than 5" and no more.
	Suppressed bool `json:"suppressed"`
	Patients   *int `json:"patients"`
	// Sent: the patient was asked for it (the job opened it and dealt with its message).
	Sent      *int `json:"sent"`
	Completed *int `json:"completed"`
	Missed    *int `json:"missed"`
	OptedOut  *int `json:"optedOut"`
	// NotSent is Patients − Sent: the window closed, the episode ended or the follow-ups were
	// stopped before the patient was ever asked, or it isn't due yet. Never asked, so never counted
	// against the completion rate.
	NotSent *int `json:"notSent"`
	// Rate is completed ÷ sent as a percentage; null with nobody asked.
	Rate *float64 `json:"rate"`
	// Scored is how many patients have both a baseline and a follow-up score: what the averages are
	// over. Null for a questionnaire with no measure (a trust's own check-in).
	Scored      *int     `json:"scored"`
	AvgBaseline *float64 `json:"avgBaseline"`
	AvgFollowUp *float64 `json:"avgFollowUp"`
	AvgChange   *float64 `json:"avgChange"`
}

// reportGroup gathers one group's rows before it becomes a promsReportRow.
type reportGroup struct {
	row                      promsReportRow
	patients                 map[uuid.UUID]bool
	sent, completed          int
	missed, optedOut         int
	scored                   int
	sumBaseline, sumFollowUp float64
}

// getPromsReport is the report, as JSON or (…/report.csv) a CSV download.
func (s *server) getPromsReport(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.promsAccess(w, r); !ok {
		return
	}
	// S65: Preopsis support reads the report on screen but doesn't download it.
	if strings.HasSuffix(r.URL.Path, ".csv") && supportCannotExport(w, r) {
		return
	}
	q := r.URL.Query()
	procedure, err := uuid.Parse(q.Get("procedureId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, reportProcedure)
		return
	}
	from, errFrom := time.Parse(time.DateOnly, q.Get("from"))
	to, errTo := time.Parse(time.DateOnly, q.Get("to"))
	switch {
	case errFrom != nil || errTo != nil:
		writeError(w, http.StatusBadRequest, reportDates)
		return
	case to.Before(from):
		writeError(w, http.StatusBadRequest, reportOrder)
		return
	case to.Sub(from) > maxReportDays*24*time.Hour:
		writeError(w, http.StatusBadRequest, reportRange)
		return
	}
	ctx, org := r.Context(), orgID(r)
	// The procedure must be the trust's own, so a report can't be asked for another trust's id.
	proc, err := s.q.GetProcedure(ctx, db.GetProcedureParams{ID: procedure, OrgID: org})
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Procedure not found.")
		return
	}
	if err != nil {
		serverError(w, "procedure", err)
		return
	}
	rows, err := s.q.PromsReportForms(ctx, db.PromsReportFormsParams{OrgID: org, ProcedureID: uuid.NullUUID{UUID: procedure, Valid: true},
		FromDay: pgtype.Date{Time: from, Valid: true}, ToDay: pgtype.Date{Time: to, Valid: true}})
	if err != nil {
		serverError(w, "PROMs report", err)
		return
	}
	out := promsReport(rows)
	if strings.HasSuffix(r.URL.Path, ".csv") {
		s.writePromsReportCSV(w, r, proc.Name, from, to, out)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"procedure": proc.Name, "from": from.Format(time.DateOnly), "to": to.Format(time.DateOnly),
		"minGroup": MinReportGroup, "rows": out,
	})
}

// promsReport groups the forms per hospital and time point, in the query's order (hospital name,
// then the time point, then the questionnaire), and suppresses any group of fewer than five
// patients.
func promsReport(rows []db.PromsReportFormsRow) []promsReportRow {
	type key struct {
		hospital   uuid.UUID
		at         string
		days       int32
		instrument string
	}
	groups := map[key]*reportGroup{}
	var order []key
	for _, f := range rows {
		k := key{f.HospitalID, f.PromsAt, f.Days, f.Proms}
		g := groups[k]
		if g == nil {
			g = &reportGroup{row: promsReportRow{HospitalID: f.HospitalID, Hospital: f.HospitalName,
				Instrument: f.Proms, Name: f.Name, At: f.PromsAt, Days: f.Days}, patients: map[uuid.UUID]bool{}}
			groups[k] = g
			order = append(order, k)
		}
		g.patients[f.EpisodeID] = true
		if f.Asked {
			g.sent++
		}
		// A follow-up can only be answered once it has been asked for (followupOpen), so Completed
		// is always within Sent. One never asked for is counted in neither: it says nothing about
		// whether patients answer.
		switch {
		case f.Status == proms.FormSubmitted:
			g.completed++
		case !f.Asked: // not due yet, or it ended before the patient could be asked
		case f.Status == proms.FormMissed:
			g.missed++
		case f.Status == proms.FormOptedOut:
			g.optedOut++
		}
		baseline, okB := proms.Value(f.Proms, f.BaselineResult)
		value, okV := proms.Value(f.Proms, f.Result)
		if f.Status == proms.FormSubmitted && okB && okV {
			g.scored++
			g.sumBaseline += baseline
			g.sumFollowUp += value
		}
	}
	out := make([]promsReportRow, 0, len(order))
	for _, k := range order {
		out = append(out, groups[k].finish())
	}
	return out
}

// finish turns a group into its row: nothing but "fewer than 5" for a small one.
func (g *reportGroup) finish() promsReportRow {
	row := g.row
	n := len(g.patients)
	if n < MinReportGroup {
		row.Suppressed = true
		return row
	}
	notSent := n - g.sent
	row.Patients, row.Sent, row.Completed = &n, &g.sent, &g.completed
	row.Missed, row.OptedOut, row.NotSent = &g.missed, &g.optedOut, &notSent
	if g.sent > 0 {
		rate := round(float64(g.completed)*100/float64(g.sent), 1)
		row.Rate = &rate
	}
	m, ok := proms.MeasureOf(g.row.Instrument)
	if !ok {
		return row // a trust's own check-in: counted, never compared
	}
	scored := g.scored
	row.Scored = &scored
	if scored == 0 {
		return row
	}
	// One place more than the measure itself, so an average of whole Oxford scores isn't rounded
	// away; the change is the two averages' difference, so the three numbers always agree.
	places := max(m.Places, 1)
	b := round(g.sumBaseline/float64(scored), places)
	f := round(g.sumFollowUp/float64(scored), places)
	change := round(f-b, places)
	row.AvgBaseline, row.AvgFollowUp, row.AvgChange = &b, &f, &change
	return row
}

func round(n float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(n*p) / p
}

// writePromsReportCSV writes the same rows as a CSV download: never a patient, and "fewer than 5"
// in every number of a suppressed group.
func (s *server) writePromsReportCSV(w http.ResponseWriter, r *http.Request, procedure string, from, to time.Time, rows []promsReportRow) {
	var buf bytes.Buffer
	cw := csv.NewWriter(&buf)
	cw.Write([]string{"Procedure", "Discharged from", "Discharged to", "Hospital", "Questionnaire", "Time point",
		"Patients", "Sent to the patient", "Completed", "Missed", "Opted out", "Not sent", "Completion rate %",
		"Patients with both scores", "Average baseline", "Average follow-up", "Average change"})
	small := fmt.Sprintf("fewer than %d", MinReportGroup)
	for _, row := range rows {
		cell := func(n *int) string {
			if row.Suppressed {
				return small
			}
			if n == nil {
				return ""
			}
			return strconv.Itoa(*n)
		}
		number := func(f *float64, places int) string {
			if row.Suppressed {
				return small
			}
			if f == nil {
				return ""
			}
			return strconv.FormatFloat(*f, 'f', places, 64)
		}
		places := 1
		if m, ok := proms.MeasureOf(row.Instrument); ok {
			places = max(m.Places, 1)
		}
		cw.Write(csvSafe(
			procedure, from.Format(time.DateOnly), to.Format(time.DateOnly), row.Hospital, row.Name, pathway.TimeWords(row.At, int(row.Days)),
			cell(row.Patients), cell(row.Sent), cell(row.Completed), cell(row.Missed), cell(row.OptedOut), cell(row.NotSent),
			number(row.Rate, 1), cell(row.Scored), number(row.AvgBaseline, places), number(row.AvgFollowUp, places), number(row.AvgChange, places),
		))
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		serverError(w, "PROMs report csv", err)
		return
	}
	// Named with the deployment's own date and time (A-20), as the audit log's export is.
	name := fmt.Sprintf("proms-report-%s.csv", s.today(nil).Format("2006-01-02-150405"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.WriteHeader(http.StatusOK)
	w.Write(buf.Bytes())
}
