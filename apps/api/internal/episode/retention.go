package episode

import "time"

// Deleting old records (plan C10, session S64; EPI-06, NFR-07). An episode's data is deleted once
// the trust's retentionYears are up, counted from the day it was archived (Rahul's answer, 24 Dec:
// every finished episode ends up archived, one date that is always there and never earlier than
// the discharge). It happens by itself: nobody approves each deletion, because records would stay
// too long if nobody looked at a list.
//
//   - Un-archiving stops the clock: episodes.archived_at is cleared, so DeleteDue says no until
//     the episode is archived again, and the years then run from that day.
//   - A whole-trust admin can keep one record ("Keep this record", with a reason), for a complaint
//     or a court case: Held, and nothing deletes it until the hold is lifted.
//
// These functions are pure: the job reads the episode, asks, then deletes.

// DeleteFacts is what DeleteDue needs to know about one episode.
type DeleteFacts struct {
	Status string
	// ArchivedAt is when it was archived (episodes.archived_at); zero: it isn't archived now.
	ArchivedAt time.Time
	// Held: a whole-trust admin asked for this record to be kept.
	Held bool
}

// DueSoonDays is how far ahead the "Due for deletion" screen looks (Rahul's answer, 24 Dec: the
// admin sees what's due in the next 90 days before it goes).
const DueSoonDays = 90

// DeleteDue says whether the episode's data is due to be deleted at now, and the reason the
// tombstone records ("Retention: 8 years after it was archived"), as ArchiveDue names its rule.
func DeleteDue(f DeleteFacts, years int, zone *time.Location, now time.Time) (string, bool) {
	if f.Held || f.Status != Archived {
		return "", false
	}
	due := DeleteDay(f.ArchivedAt, years, zone)
	if due.IsZero() || today(now, zone).Before(due) {
		return "", false
	}
	return "Retention: " + plural(years, "year") + " after it was archived", true
}

// DeleteDay is the date the episode's data falls due, as a date (midnight UTC, as the discharge
// date is kept): the day it was archived at the hospital, plus years. Zero if it isn't archived or
// the trust keeps nothing (years is 0, which no setting allows).
func DeleteDay(archivedAt time.Time, years int, zone *time.Location) time.Time {
	if archivedAt.IsZero() || years <= 0 {
		return time.Time{}
	}
	return today(archivedAt, zone).AddDate(years, 0, 0)
}

// DueWithin: the due date is today or within the next days days at the hospital. An overdue one
// (the job hasn't run, or the record is held) is within it too.
func DueWithin(due time.Time, days int, now time.Time) bool {
	if due.IsZero() {
		return false
	}
	return due.Before(today(now, time.UTC).AddDate(0, 0, days))
}

// today is at's date in zone (nil: UTC), as midnight UTC, so dates can be compared with the
// discharge and planned dates, which are kept that way.
func today(at time.Time, zone *time.Location) time.Time {
	if zone == nil {
		zone = time.UTC
	}
	y, m, d := at.In(zone).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
