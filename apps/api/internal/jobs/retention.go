package jobs

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/rlamba89/poised/apps/api/internal/auth"
	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/episode"
	"github.com/rlamba89/poised/apps/api/internal/settings"
	"github.com/rlamba89/poised/apps/api/internal/storage"
)

// Deleting old records, and the daily housekeeping (plan C10, session S64; EPI-06).
//
// retention runs once a day at each hospital and deletes the episodes episode.DeleteDue says are
// due: the stored files first, then the row (which takes its answers, notes, status history, tasks,
// grades, observations, messages, forms, flags, information, jobs, invite links and file rows with
// it), then a tombstone. Files first on purpose: a run that dies half-way is safe to run again,
// because a missing object is no error, while a row deleted before its files would leave the files
// with nothing naming them.
//
// housekeeping runs once a day for the deployment: objects in storage with no files row that are
// over a day old (S53's gap: an upload never recorded, or a staging copy a move couldn't delete),
// the audit log's exports past their day, and the staff_sessions rows nothing would accept any more
// (S63 left them for ever).

// RetentionHour is when the retention runs at each hospital: 03:00 there, an hour after the
// auto-archive, so the run that archives an episode is never the run that could delete it.
const RetentionHour = 3

// HousekeepingHour is when the housekeeping runs, in the deployment's own zone (A-20).
const HousekeepingHour = 4

// maxDeletesPerRun bounds one hospital's retention run, so a backlog can't run past a Lambda's
// time limit; the rest wait for the next run, which is minutes away while there is a backlog.
const maxDeletesPerRun = 50

// maxSweepPerRun is how many objects one housekeeping run looks at, and listPage how many it lists
// at a time.
const (
	maxSweepPerRun = 5000
	listPage       = 500
)

// addRetentions gives each hospital that has none its retention job, first due at its next 03:00,
// and the deployment its one housekeeping job: a new hospital, or a fresh database, needs nothing
// else (as addAutoArchives does for S22's).
func (r Runner) addRetentions(ctx context.Context, now time.Time) error {
	q := db.New(r.Pool)
	missing, err := q.HospitalsWithoutRetention(ctx)
	if err != nil {
		return err
	}
	for _, h := range missing {
		zone, err := r.zone(h.Timezone)
		if err != nil {
			return err
		}
		if err := q.AddRetentionJob(ctx, db.AddRetentionJobParams{HospitalID: uuid.NullUUID{UUID: h.ID, Valid: true},
			RunAt: nextRunAt(now, zone, RetentionHour)}); err != nil {
			return err
		}
	}
	zone, err := r.zone(nil)
	if err != nil {
		return err
	}
	return q.AddHousekeepingJob(ctx, nextRunAt(now, zone, HousekeepingHour))
}

// nextRunAt is the next hour o'clock in zone after now: today if it's still to come, else tomorrow
// (episode.NextArchiveRun's rule, for the other daily jobs).
func nextRunAt(now time.Time, zone *time.Location, hour int) time.Time {
	local := now.In(zone)
	y, m, d := local.Date()
	next := time.Date(y, m, d, hour, 0, 0, 0, zone)
	if !next.After(now) {
		next = time.Date(y, m, d+1, hour, 0, 0, 0, zone)
	}
	return next
}

// retention deletes the hospital's episodes that are due, and returns its next run: 03:00 tomorrow
// there, or in a few minutes while a backlog is left. While its trust or the hospital is suspended
// nothing is deleted (ORG-03), as nothing is archived.
func (r Runner) retention(ctx context.Context, hospitalID uuid.UUID, now time.Time, sum *Summary) (time.Time, error) {
	q := db.New(r.Pool)
	h, err := q.GetArchivePolicy(ctx, hospitalID)
	if err != nil {
		return time.Time{}, err
	}
	zone, err := r.zone(h.Timezone)
	if err != nil {
		return time.Time{}, err
	}
	next := nextRunAt(now, zone, RetentionHour)
	if !h.Open {
		return next, nil
	}
	v, err := effective(h.OrgSettings, h.HospitalSettings)
	if err != nil {
		return time.Time{}, err
	}
	var years int
	if err := settings.Get(v, "retentionYears", &years); err != nil {
		return time.Time{}, err
	}
	candidates, err := q.ListRetentionCandidates(ctx, hospitalID)
	if err != nil {
		return time.Time{}, err
	}
	done := 0
	for _, e := range candidates {
		f := episode.DeleteFacts{Status: e.Status, Held: e.RetentionHoldAt.Valid}
		if e.ArchivedAt.Valid {
			f.ArchivedAt = e.ArchivedAt.Time
		}
		reason, due := episode.DeleteDue(f, years, zone, now)
		if !due {
			continue
		}
		if done == maxDeletesPerRun {
			return now.Add(5 * time.Minute), nil // the rest on the next run, minutes away
		}
		if err := r.deleteEpisode(ctx, e.ID, f.ArchivedAt, years, reason, now, sum); err != nil {
			return time.Time{}, fmt.Errorf("episode %s: %w", e.ID, err)
		}
		done++
	}
	return next, nil
}

// deleteEpisode deletes one episode's files, then the episode, then writes its tombstone. The row
// and the tombstone are one transaction, so a tombstone never names an episode that is still there
// and an episode never goes without one.
//
// The lock comes first and is held throughout: the run read the episode as due a moment ago, and
// Keep this record or an un-archive since then must save its files too, which no rollback could
// bring back (S64 verification 2). archivedAt is what the run judged it by; an episode un-archived
// and archived again has a new clock. A run that dies between the files and the commit leaves the
// episode due, and the next run finishes it.
func (r Runner) deleteEpisode(ctx context.Context, id uuid.UUID, archivedAt time.Time, years int, reason string, now time.Time, sum *Summary) error {
	if r.Storage == nil {
		return errors.New("jobs: no storage, so an episode's files can't be deleted")
	}
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	qtx := db.New(tx)
	e, err := qtx.LockEpisodeForDelete(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // it went some other way (a trust's own deletion); nothing to do
	}
	if err != nil {
		return err
	}
	if e.Status != episode.Archived || e.RetentionHoldAt.Valid || !e.ArchivedAt.Valid || !e.ArchivedAt.Time.Equal(archivedAt) {
		return nil // it changed since it was read; the next run decides again
	}
	keys, err := qtx.EpisodeFileKeys(ctx, id)
	if err != nil {
		return err
	}
	for _, key := range keys {
		if err := r.Storage.Delete(ctx, key); err != nil && !errors.Is(err, storage.ErrNotFound) {
			return fmt.Errorf("file %s: %w", key, err)
		}
	}
	rows, err := qtx.DeleteEpisode(ctx, db.DeleteEpisodeParams{ID: id, ArchivedAt: e.ArchivedAt})
	if err != nil {
		return err
	}
	if rows == 0 {
		return nil
	}
	// The patient's record goes with their last episode at the trust, and their account when no
	// trust has a record left (Rahul's answer 2, 24 Dec).
	accounts, err := qtx.DeletePatientIfLast(ctx, db.DeletePatientIfLastParams{ID: e.PatientID, OrgID: e.OrgID})
	if err != nil {
		return err
	}
	for _, account := range accounts {
		sum.PatientsDeleted++
		if !account.Valid {
			continue
		}
		left, err := qtx.AccountRecordsLeft(ctx, account)
		if err != nil {
			return err
		}
		if left {
			continue
		}
		if err := qtx.DeleteAccountSessions(ctx, account.UUID); err != nil {
			return err
		}
		if err := qtx.DeleteAccountLinks(ctx, account); err != nil {
			return err
		}
		gone, err := qtx.DeleteAccountIfNoRecords(ctx, account.UUID)
		if err != nil {
			return err
		}
		sum.AccountsDeleted += int(gone)
	}
	if err := qtx.AddTombstone(ctx, db.AddTombstoneParams{EpisodeID: id, OrgID: e.OrgID, HospitalID: e.HospitalID,
		PatientID: e.PatientID, PatientDeleted: len(accounts) == 1, CreatedAt: e.CreatedAt, ArchivedAt: e.ArchivedAt.Time,
		DeletedAt: now, Reason: reason, RetentionYears: int32(years), Files: int32(len(keys))}); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	sum.Deleted++
	sum.FilesDeleted += len(keys)
	return nil
}

// housekeeping clears what nothing points at any more, and returns its next run: 04:00 tomorrow in
// the deployment's zone.
func (r Runner) housekeeping(ctx context.Context, now time.Time, sum *Summary) (time.Time, error) {
	zone, err := r.zone(nil)
	if err != nil {
		return time.Time{}, err
	}
	next := nextRunAt(now, zone, HousekeepingHour)
	q := db.New(r.Pool)
	// The staff sessions are swept by the real clock, not the run's: requireUser judges them by the
	// real clock too (TouchStaffSession), and a tester's "run the jobs as of 2035" would otherwise
	// delete the session they are signed in with, which is live.
	real := time.Now()
	dead, err := q.DeleteDeadStaffSessions(ctx, db.DeleteDeadStaffSessionsParams{Now: real, IdleSince: real.Add(-auth.StaffIdle)})
	if err != nil {
		return time.Time{}, err
	}
	sum.StaleSessions = int(dead)
	gone, err := r.sweepStorage(ctx, now)
	if err != nil {
		return time.Time{}, err
	}
	sum.OrphanFiles = gone
	return next, nil
}

// sweepStorage removes the objects nothing names any more: an export past its day, and anything
// else over a day old with no files row. An object younger than a day is left alone, because an
// upload being recorded right now has no row yet.
//
// This one does follow the run's clock, unlike the staff sessions above: an object's age is exactly
// what a tester's "run the jobs as of a later date" is meant to move on, and sweeping an export
// early only removes a file that had already been downloaded.
func (r Runner) sweepStorage(ctx context.Context, now time.Time) (int, error) {
	if r.Storage == nil {
		return 0, nil // nothing to sweep
	}
	q := db.New(r.Pool)
	after, looked, gone := "", 0, 0
	for looked < maxSweepPerRun {
		page, err := r.Storage.List(ctx, "", after, listPage)
		if err != nil {
			return gone, err
		}
		if len(page) == 0 {
			return gone, nil
		}
		var old []string
		for _, e := range page {
			after = e.Key
			looked++
			if now.Sub(e.Modified) < storage.ExportKept {
				continue
			}
			old = append(old, e.Key)
		}
		if len(old) == 0 {
			continue
		}
		recorded, err := q.RecordedFileKeys(ctx, old)
		if err != nil {
			return gone, err
		}
		keep := make(map[string]bool, len(recorded))
		for _, k := range recorded {
			keep[k] = true
		}
		for _, key := range old {
			// One rule covers all three: no files row, over a day old, so nothing names it. An
			// export never has a row (it is a file the API wrote for someone to download, kept a
			// day because it holds patients' names), and nor does a staging key (the row names the
			// final key the upload was moved to).
			if keep[key] {
				continue
			}
			if err := r.Storage.Delete(ctx, key); err != nil && !errors.Is(err, storage.ErrNotFound) {
				log.Printf("jobs: housekeeping couldn't remove %s: %v", key, err)
				continue
			}
			gone++
		}
	}
	return gone, nil
}
