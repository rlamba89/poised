package episode

import (
	"testing"
	"time"
)

func TestDeleteDue(t *testing.T) {
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	day := func(s string) time.Time {
		d, err := time.Parse("2006-01-02", s)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	archived := DeleteFacts{Status: Archived, ArchivedAt: day("2027-04-10")}

	cases := []struct {
		name   string
		facts  DeleteFacts
		years  int
		now    string
		reason string
	}{
		{"the day it falls due", archived, 8, "2035-04-10T00:01:00Z", "Retention: 8 years after it was archived"},
		{"later still", archived, 8, "2040-01-01T09:00:00Z", "Retention: 8 years after it was archived"},
		{"the day before", archived, 8, "2035-04-09T12:00:00Z", ""},
		{"one year, for a trust that says so", archived, 1, "2028-04-10T00:00:00Z", "Retention: 1 year after it was archived"},
		{"not archived: the clock hasn't started", DeleteFacts{Status: Discharged}, 8, "2099-01-01T00:00:00Z", ""},
		{"un-archived: the clock stopped", DeleteFacts{Status: POAComplete}, 8, "2099-01-01T00:00:00Z", ""},
		{"held by an admin", DeleteFacts{Status: Archived, ArchivedAt: day("2027-04-10"), Held: true}, 8, "2099-01-01T00:00:00Z", ""},
		{"no years set: nothing is deleted", archived, 0, "2099-01-01T00:00:00Z", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			now, err := time.Parse(time.RFC3339, c.now)
			if err != nil {
				t.Fatal(err)
			}
			reason, due := DeleteDue(c.facts, c.years, london, now)
			if reason != c.reason || due != (c.reason != "") {
				t.Errorf("got %q, %v; want %q", reason, due, c.reason)
			}
		})
	}
}

// The day is worked out at the hospital, so an episode archived late at night there isn't deleted
// a day early (or late) because the server's own day has turned.
func TestDeleteDayAtTheHospital(t *testing.T) {
	auckland, err := time.LoadLocation("Pacific/Auckland")
	if err != nil {
		t.Fatal(err)
	}
	// 23:30 on 10 April at the hospital is 11:30 UTC the same day; and 00:30 on 11 April there is
	// 12:30 UTC on 10 April.
	late := time.Date(2027, 4, 10, 11, 30, 0, 0, time.UTC)
	nextDay := time.Date(2027, 4, 10, 12, 30, 0, 0, time.UTC)
	if got := DeleteDay(late, 8, auckland); !got.Equal(time.Date(2035, 4, 10, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("late: %v", got)
	}
	if got := DeleteDay(nextDay, 8, auckland); !got.Equal(time.Date(2035, 4, 11, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("next day: %v", got)
	}
	if got := DeleteDay(time.Time{}, 8, auckland); !got.IsZero() {
		t.Errorf("not archived: %v", got)
	}
	if got := DeleteDay(late, 0, auckland); !got.IsZero() {
		t.Errorf("no years: %v", got)
	}
}

// 29 February plus a year is 1 March, as Go's AddDate gives it: a day either way is of no clinical
// consequence, and never earlier than the years asked for.
func TestDeleteDayLeapDay(t *testing.T) {
	leap := time.Date(2028, 2, 29, 12, 0, 0, 0, time.UTC)
	if got := DeleteDay(leap, 1, time.UTC); !got.Equal(time.Date(2029, 3, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("a year on: %v", got)
	}
	if got := DeleteDay(leap, 8, time.UTC); !got.Equal(time.Date(2036, 2, 29, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("eight years on, itself a leap year: %v", got)
	}
}

// DeleteSoon is what the "Due for deletion" screen lists: due now, or within the next 90 days.
func TestDeleteSoon(t *testing.T) {
	now := time.Date(2035, 1, 15, 9, 0, 0, 0, time.UTC)
	if DueWithin(time.Date(2035, 4, 14, 0, 0, 0, 0, time.UTC), 90, now) != true {
		t.Error("89 days away: want listed")
	}
	if DueWithin(time.Date(2035, 4, 16, 0, 0, 0, 0, time.UTC), 90, now) != false {
		t.Error("91 days away: want not listed")
	}
	if DueWithin(time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC), 90, now) != true {
		t.Error("overdue: want listed")
	}
	if DueWithin(time.Time{}, 90, now) != false {
		t.Error("no date: want not listed")
	}
}
