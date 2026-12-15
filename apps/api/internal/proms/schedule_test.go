package proms

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// London is a zone with a clock change, to show a due day keeps its local date across one.
func zone(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Skipf("time zone %s: %v", name, err)
	}
	return loc
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// Dates is the one place "discharge + N days, open for a window" becomes real moments (S58
// question 2): SendHour on the due day at the place, and the local start of the day the window
// closes.
//
// The hour matters because the due moment is when the patient is texted and emailed (answer 10,
// 7 Dec): at the local start of the day they would be woken in the middle of the night.
func TestDates(t *testing.T) {
	uk := zone(t, "Europe/London")
	nz := zone(t, "Pacific/Auckland")
	cases := []struct {
		name         string
		anchor       time.Time
		days, window int
		zone         *time.Location
		due, closes  string // the moments, in UTC
	}{
		{"7 days, a 14-day window, in winter", day(2027, time.January, 10), 7, 14, uk, "2027-01-17T09:00:00Z", "2027-01-31T00:00:00Z"},
		{"a due day in summer time keeps its local hour", day(2027, time.March, 1), 60, 28, uk, "2027-04-30T08:00:00Z", "2027-05-27T23:00:00Z"},
		{"a window that ends after the clock goes back", day(2027, time.October, 1), 20, 28, uk, "2027-10-21T08:00:00Z", "2027-11-18T00:00:00Z"},
		{"the other side of the world", day(2027, time.January, 10), 7, 14, nz, "2027-01-16T20:00:00Z", "2027-01-30T11:00:00Z"},
		{"no zone is UTC", day(2027, time.June, 1), 180, 28, nil, "2027-11-28T09:00:00Z", "2027-12-26T00:00:00Z"},
		{"a one-day window", day(2027, time.June, 1), 1, 1, uk, "2027-06-02T08:00:00Z", "2027-06-02T23:00:00Z"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			due, closes := Dates(c.anchor, c.days, c.window, c.zone)
			if got := due.UTC().Format(time.RFC3339); got != c.due {
				t.Errorf("due = %s, want %s", got, c.due)
			}
			if got := closes.UTC().Format(time.RFC3339); got != c.closes {
				t.Errorf("closes = %s, want %s", got, c.closes)
			}
		})
	}
}

// one is a follow-up as the job reads it.
func one(id uuid.UUID, due, closes time.Time, opened, reminded bool) Followup {
	f := Followup{ID: id, Status: FormOpen, DueAt: due, ClosesAt: closes}
	if opened {
		f.OpenedAt = due
	}
	if reminded {
		f.RemindedAt = due.AddDate(0, 0, ReminderAfter)
	}
	return f
}

// Decide is the whole follow-up schedule (PRM-03): open on the due day with its message, one
// reminder 7 days later, Missed when the window closes, and nothing once the patient has opted out.
func TestDecide(t *testing.T) {
	id, other := uuid.New(), uuid.New()
	uk := zone(t, "Europe/London")
	due, closes := Dates(day(2027, time.January, 10), 180, 28, uk)  // 9 July 2027, closing 6 August
	due1, closes1 := Dates(day(2027, time.January, 10), 180, 1, uk) // the same day, open for one day only
	at := func(s string) time.Time {
		t.Helper()
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	cases := []struct {
		name      string
		followups []Followup
		optedOut  bool
		now       string
		want      []Action
		next      string // "": nothing left to do
	}{
		{name: "before the due day, nothing happens", followups: []Followup{one(id, due, closes, false, false)},
			now: "2027-07-08T22:59:00Z", next: due.UTC().Format(time.RFC3339)},
		// Verification 3, finding 2 (answer 10): the due moment is SendHour at the hospital, not the
		// start of the day, so a run just after local midnight sends nothing and waits for the hour.
		{name: "earlier on the due day, nothing: the message waits for the hour",
			followups: []Followup{one(id, due, closes, false, false)},
			now:       "2027-07-08T23:00:00Z", // local midnight on 9 July
			next:      due.UTC().Format(time.RFC3339)},
		{name: "on the due day at the hour it opens, with its message", followups: []Followup{one(id, due, closes, false, false)},
			now:  due.UTC().Format(time.RFC3339), // 09:00 at the hospital on 9 July
			want: []Action{{ID: id, Open: true, Send: MessageDue}}, next: due.AddDate(0, 0, ReminderAfter).UTC().Format(time.RFC3339)},
		{name: "a day later, nothing again", followups: []Followup{one(id, due, closes, true, false)},
			now: "2027-07-10T09:00:00Z", next: due.AddDate(0, 0, ReminderAfter).UTC().Format(time.RFC3339)},
		{name: "the day before the reminder, nothing", followups: []Followup{one(id, due, closes, true, false)},
			now: "2027-07-15T22:59:00Z", next: due.AddDate(0, 0, ReminderAfter).UTC().Format(time.RFC3339)},
		{name: "7 days on, at the same hour, one reminder", followups: []Followup{one(id, due, closes, true, false)},
			now:  due.AddDate(0, 0, ReminderAfter).UTC().Format(time.RFC3339),
			want: []Action{{ID: id, Reminded: true, Send: MessageReminder}}, next: closes.UTC().Format(time.RFC3339)},
		{name: "and no second reminder", followups: []Followup{one(id, due, closes, true, true)},
			now: "2027-07-30T09:00:00Z", next: closes.UTC().Format(time.RFC3339)},
		{name: "the day before it closes, nothing", followups: []Followup{one(id, due, closes, true, true)},
			now: "2027-08-05T22:59:00Z", next: closes.UTC().Format(time.RFC3339)},
		{name: "when the window closes, Missed", followups: []Followup{one(id, due, closes, true, true)},
			now: "2027-08-05T23:00:00Z", want: []Action{{ID: id, Miss: true}}},
		{name: "Missed even if the job never ran before", followups: []Followup{one(id, due, closes, false, false)},
			now: "2027-09-01T09:00:00Z", want: []Action{{ID: id, Miss: true}}},
		{name: "opened late, after the reminder day: one message, not two",
			followups: []Followup{one(id, due, closes, false, false)}, now: "2027-07-20T09:00:00Z",
			want: []Action{{ID: id, Open: true, Reminded: true, Send: MessageDue}}, next: closes.UTC().Format(time.RFC3339)},
		// Test report 1, F-1: a first look so late that less than a day of the window is left. The
		// patient would be sent to a questionnaire that shuts before they could answer it, so it's
		// Missed instead of being asked for.
		{name: "a day before it closes it still opens, with its one message",
			followups: []Followup{one(id, due, closes, false, false)}, now: "2027-08-04T22:00:00Z",
			want: []Action{{ID: id, Open: true, Reminded: true, Send: MessageDue}}, next: closes.UTC().Format(time.RFC3339)},
		{name: "less than a day left and never asked for: Missed, not opened",
			followups: []Followup{one(id, due, closes, false, false)}, now: "2027-08-05T00:00:00Z",
			want: []Action{{ID: id, Miss: true}}},
		{name: "a one-day window still opens on its one day",
			followups: []Followup{one(id, due1, closes1, false, false)}, now: due1.UTC().Format(time.RFC3339),
			want: []Action{{ID: id, Open: true, Send: MessageDue}}, next: closes1.UTC().Format(time.RFC3339)},
		{name: "opted out: nothing, ever", followups: []Followup{one(id, due, closes, false, false)}, optedOut: true,
			now: "2027-07-20T09:00:00Z"},
		{name: "a form already sent, Missed or closed is left alone",
			followups: []Followup{{ID: id, Status: FormSubmitted, DueAt: due, ClosesAt: closes},
				{ID: other, Status: FormMissed, DueAt: due, ClosesAt: closes}},
			now: "2027-09-01T09:00:00Z"},
		{name: "two time points: each at its own moment",
			followups: []Followup{one(id, due, closes, false, false), one(other, due.AddDate(0, 0, 60), closes.AddDate(0, 0, 60), false, false)},
			now:       due.UTC().Format(time.RFC3339),
			want:      []Action{{ID: id, Open: true, Send: MessageDue}}, next: due.AddDate(0, 0, ReminderAfter).UTC().Format(time.RFC3339)},
		{name: "nothing scheduled: nothing to look at again", followups: nil, now: "2027-07-08T23:00:00Z"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			acts, next := Decide(c.followups, c.optedOut, at(c.now))
			if len(acts) != len(c.want) {
				t.Fatalf("actions = %+v, want %+v", acts, c.want)
			}
			for i, a := range acts {
				if a != c.want[i] {
					t.Errorf("action %d = %+v, want %+v", i, a, c.want[i])
				}
			}
			got := ""
			if !next.IsZero() {
				got = next.UTC().Format(time.RFC3339)
			}
			if got != c.next {
				t.Errorf("next = %q, want %q", got, c.next)
			}
			if !next.IsZero() && !next.After(at(c.now)) {
				t.Errorf("next = %s, want it after now", got)
			}
		})
	}
}

// A changed discharge date moves a follow-up that hasn't opened yet (S58 question 2): Dates is
// worked out again from the new date, so the schedule follows it.
func TestDatesFollowANewDischargeDate(t *testing.T) {
	uk := zone(t, "Europe/London")
	first, _ := Dates(day(2027, time.January, 10), 30, 28, uk)
	again, _ := Dates(day(2027, time.January, 17), 30, 28, uk)
	if !again.Equal(first.AddDate(0, 0, 7)) {
		t.Errorf("a week later discharged = %s, want %s", again, first.AddDate(0, 0, 7))
	}
}

// NextSend is the next morning the job looks again while a follow-up is held back because the
// hospital may not ask for its instrument now (PRM-08; verification 4, finding 1). The opt-ins are
// meant to be switched (ORG-05), so a day's "off" must not lose the whole window: nothing else
// ever wakes this job.
func TestNextSend(t *testing.T) {
	uk := zone(t, "Europe/London")
	cases := []struct {
		name string
		now  string // UTC
		zone *time.Location
		want string // UTC
	}{
		{"before the hour: later today", "2027-01-17T06:30:00Z", uk, "2027-01-17T09:00:00Z"},
		{"after the hour: tomorrow morning", "2027-01-17T12:00:00Z", uk, "2027-01-18T09:00:00Z"},
		{"on the hour: tomorrow, never now", "2027-01-17T09:00:00Z", uk, "2027-01-18T09:00:00Z"},
		{"the local hour across a clock change", "2027-03-27T12:00:00Z", uk, "2027-03-28T08:00:00Z"},
		{"no zone: UTC", "2027-01-17T12:00:00Z", nil, "2027-01-18T09:00:00Z"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			now, err := time.Parse(time.RFC3339, c.now)
			if err != nil {
				t.Fatal(err)
			}
			got := NextSend(now, c.zone)
			if got.UTC().Format(time.RFC3339) != c.want {
				t.Errorf("NextSend(%s) = %s, want %s", c.now, got.UTC().Format(time.RFC3339), c.want)
			}
			if !got.After(now) {
				t.Errorf("NextSend(%s) = %s, want a moment still to come", c.now, got)
			}
		})
	}
}

// The reasons a questionnaire ended without an answer are shown to staff and to the patient, and
// a pathway asks some of these before the operation (S60), so none of them may call one a
// "follow-up" (test report 2, "found while exploring" 2: an episode whose only dated questionnaire
// was 14 days before the operation read "Opted out: the patient stopped the follow-up
// questionnaires"). The same rule as the four templates' (S60 test report 1, F2): no point in the
// care is named.
func TestReasonsNameNoPointInTheCare(t *testing.T) {
	reasons := map[string]string{
		"missed":        ReasonMissed,
		"not asked":     ReasonNotAsked,
		"patient":       ReasonPatientOptOut,
		"staff":         ReasonStaffOptOut,
		"cancelled":     ReasonCancelled,
		"archived":      ReasonArchived,
		"account":       ReasonAccountClosed,
		"not used here": ReasonNotUsedHere,
	}
	for name, reason := range reasons {
		for _, bad := range []string{"follow-up", "follow up", "operation", "discharge", "recovery"} {
			if strings.Contains(strings.ToLower(reason), bad) {
				t.Errorf("the %s reason %q names %q", name, reason, bad)
			}
		}
	}
	// The two opt-out reasons still say who stopped them, because the panel and the patient's
	// home say them as they are.
	if !strings.Contains(ReasonPatientOptOut, "patient") || !strings.Contains(ReasonStaffOptOut, "hospital") {
		t.Errorf("the opt-out reasons should still say who stopped them: %q, %q", ReasonPatientOptOut, ReasonStaffOptOut)
	}
}
