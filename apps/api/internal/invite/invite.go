// Package invite texts and emails a patient a new link to their episode's HQ (plan C2; PAT-03):
// the invite when the episode is created and staff's Resend (S14), and the reminders the jobs
// send (S16). The wording is the hospital's message templates (settings, S10). It moved here from
// internal/httpapi in S16 so the jobs (internal/jobs), which have no HTTP request, can use it too.
//
// A message that can't be sent is reported, never retried: the caller writes what went, and what
// didn't, to the episode's General notes, where staff see it and can resend.
package invite

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rlamba89/poised/apps/api/internal/auth"
	"github.com/rlamba89/poised/apps/api/internal/clock"
	"github.com/rlamba89/poised/apps/api/internal/db"
	"github.com/rlamba89/poised/apps/api/internal/messaging"
	"github.com/rlamba89/poised/apps/api/internal/patient"
	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// Kind is why a link is sent.
type Kind int

const (
	First    Kind = iota // creating the episode
	Again                // staff's Resend: the new link replaces the old ones (S14)
	Reminder             // a reminder (S16): the patient's earlier links keep working
)

// Sender sends the links. Its zero value isn't usable: every field is needed.
type Sender struct {
	Pool         *pgxpool.Pool
	SMS          messaging.SMS
	Email        messaging.Email
	Clock        clock.Clock
	AppURL       string // the deployment's web address (config.Country.AppURL)
	PhoneCountry string // texts go only to this country's mobiles (PAT-11)
}

// Result is what a send did.
type Result struct {
	Tried    bool     // the patient can be reached, so a link was made and sent
	Sent     bool     // at least one message went
	SentBy   []string // "text message", "email"
	Problems []string // sentences for the General notes: what didn't go, and why
}

// Note describes the result for the General notes: "<sent> by text message and email." or
// "<notSent>.", then any problems.
func (r Result) Note(sent, notSent string) string {
	note := notSent + "."
	if r.Sent {
		note = sent + " by " + strings.Join(r.SentBy, " and ") + "."
	}
	if len(r.Problems) > 0 {
		note += " " + strings.Join(r.Problems, " ")
	}
	return note
}

// Send sends the episode's patient a new link by SMS and email, by whichever their record has
// now. by is the staff member (uuid.Nil for the jobs). It returns an error only when something
// other than a message failed (the database); then nothing may have been sent.
//
// The first invite that goes starts the episode's follow-up (reminders and "not responding",
// S16), counted from now.
func (s Sender) Send(ctx context.Context, episodeID, by uuid.UUID, kind Kind) (Result, error) {
	q := db.New(s.Pool)
	d, err := q.GetInviteDetails(ctx, episodeID)
	if err != nil {
		return Result{}, err
	}
	var res Result
	useSMS := d.Mobile != "" && patient.SMSAllowed(d.Mobile, s.PhoneCountry)
	if d.Mobile != "" && !useSMS { // PAT-11: texts only to the deployment's country (SMS pumping)
		res.Problems = append(res.Problems, "No text message: texts go only to mobile numbers in this country.")
	}
	if !useSMS && d.Email == "" {
		if d.Mobile == "" {
			res.Problems = append(res.Problems, "The patient has no mobile or email.")
		}
		return res, nil // Tried: false
	}
	res.Tried = true

	// The order matters (S14 verification 1): the messages are built first, then the new link is
	// stored (so it works the moment a message arrives), then they're sent, and only then does
	// the new link replace the old ones. If nothing went, the new link is dropped and the old one,
	// with any session opened from it, carries on.
	token, err := auth.NewLinkToken()
	if err != nil {
		return Result{}, err
	}
	msgs, err := messages(d, s.AppURL+"/i/"+token, kind)
	if err != nil {
		return Result{}, err
	}
	link, err := q.CreateInviteLink(ctx, db.CreateInviteLinkParams{
		TokenHash: auth.HashLinkToken(token), PatientID: uuid.NullUUID{UUID: d.PatientID, Valid: true},
		EpisodeID: uuid.NullUUID{UUID: d.ID, Valid: true}, CreatedBy: uuid.NullUUID{UUID: by, Valid: by != uuid.Nil},
	})
	if err != nil {
		return Result{}, err
	}

	now := s.now() // one time for the send's text and email: the episode's undelivered list groups by it
	if useSMS {
		id, err := s.SMS.SendSMS(ctx, d.Mobile, msgs.sms)
		if err != nil {
			log.Printf("invite for episode %s: text message: %v", episodeID, err)
			res.Problems = append(res.Problems, "The text message couldn't be sent.")
		} else {
			res.SentBy = append(res.SentBy, "text message")
		}
		s.record(ctx, q, d.ID, kind.name(), nil, "sms", id, err, now)
	}
	if d.Email != "" {
		id, err := s.Email.SendEmail(ctx, d.Email, msgs.subject, msgs.email)
		if err != nil {
			log.Printf("invite for episode %s: email: %v", episodeID, err)
			res.Problems = append(res.Problems, "The email couldn't be sent.")
		} else {
			res.SentBy = append(res.SentBy, "email")
		}
		s.record(ctx, q, d.ID, kind.name(), nil, "email", id, err, now)
	}
	res.Sent = len(res.SentBy) > 0
	if err := s.settle(ctx, d.ID, link, res.Sent, kind); err != nil {
		return Result{}, err
	}
	return res, nil
}

// settle, once the messages have been tried, drops the new link if none went. If one did:
//   - an invite or Resend makes it the episode's only working link (revoking only the links older
//     than it, so of two resends that cross, the newer wins), with the episode's five
//     date-of-birth tries again (clearing a lock), and the first starts the follow-up;
//   - a reminder's link is added beside the patient's earlier ones, which keep working, so the
//     invite they already have still opens their HQ (S16).
//
// The episode's row is locked meanwhile, so two sends are settled one after the other.
func (s Sender) settle(ctx context.Context, episodeID uuid.UUID, link db.CreateInviteLinkRow, sent bool, kind Kind) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)
	if _, err := q.LockEpisode(ctx, episodeID); err != nil {
		return err
	}
	switch {
	case !sent:
		err = q.RevokeLink(ctx, link.ID)
	case kind == Reminder:
	default:
		err = q.RevokeOlderInviteLinks(ctx, db.RevokeOlderInviteLinksParams{
			EpisodeID: uuid.NullUUID{UUID: episodeID, Valid: true}, CreatedAt: link.CreatedAt, ID: link.ID})
		if err == nil { // the new link has the episode's five tries again: this is what clears a lock
			err = q.ResetEpisodeDob(ctx, episodeID)
		}
		if err == nil {
			err = q.StartFollowup(ctx, db.StartFollowupParams{EpisodeID: episodeID, Now: s.now()})
		}
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// name is the kind as episode_messages records it.
func (k Kind) name() string {
	if k == Reminder {
		return "reminder"
	}
	return "invite"
}

// record notes one message on the episode (S17), with its ID, which AWS's delivery events name
// (internal/delivery), or as not sent. kind is "invite", "reminder", "file" (S51) or "status" (S21, with the
// status it was sent for). The message is already sent, so a failure here is only logged: it
// costs the message's place in the undelivered list, not the message.
func (s Sender) record(ctx context.Context, q *db.Queries, episodeID uuid.UUID, kind string, status *string, channel, id string, sendErr error, now time.Time) {
	row := db.RecordEpisodeMessageParams{EpisodeID: episodeID, Kind: kind, Status: status, Channel: channel, Now: now}
	if sendErr != nil {
		row.FailedAt = pgtype.Timestamptz{Time: now, Valid: true}
		row.Failure = "it couldn't be sent"
	} else {
		row.ProviderID = &id
	}
	if err := q.RecordEpisodeMessage(ctx, row); err != nil {
		log.Printf("invite for episode %s: record the %s: %v", episodeID, channel, err)
	}
}

func (s Sender) now() time.Time {
	if s.Clock == nil {
		return time.Now()
	}
	return s.Clock.Now()
}

type texts struct{ sms, subject, email string }

// messages fills in the hospital's templates (its trust's, or Preopsis's defaults): the invitation
// for an invite or Resend, the reminder for a reminder.
func messages(d db.GetInviteDetailsRow, link string, kind Kind) (texts, error) {
	v, err := effective(d) // a hospital's value counts only where it may override
	if err != nil {
		return texts{}, err
	}
	vars := map[string]string{"firstName": d.FirstName, "hospital": d.HospitalName, "link": link}
	smsKey, emailKey, subject := "templates.inviteSms", "templates.inviteEmail", d.HospitalName+": your health questionnaire"
	if kind == Reminder {
		smsKey, emailKey, subject = "templates.reminderSms", "templates.reminderEmail", d.HospitalName+": a reminder about your health questionnaire"
	}
	var m texts
	if m.sms, err = settings.Fill(v, smsKey, vars); err != nil {
		return m, err
	}
	if m.email, err = settings.Fill(v, emailKey, vars); err != nil {
		return m, err
	}
	m.subject = subject
	return m, nil
}

// SendStatus sends the patient the hospital's message about their episode's new status (EPI-08,
// S21 answers 4): stem is episode.StatusMessage's ("readyForAdmission", "cancelled"), status the
// status it's for. The text and the email each go only if the hospital's switch for it is on
// (statusMessages.<stem>Sms / Email, off by default), with templates.<stem>Sms / Email. There's
// no new link: {{link}}, if the template has it, is the patient's sign-in page (S15).
//
// on is false when both switches are off: then nothing was tried, and there's nothing to note.
// It returns an error only when something other than a message failed (the database).
func (s Sender) SendStatus(ctx context.Context, episodeID uuid.UUID, stem, status string) (res Result, on bool, err error) {
	return s.sendNotice(ctx, episodeID, notice{
		switches: "statusMessages." + stem, templates: "templates." + stem, kind: "status", status: &status,
		subject: func(hospital string) string {
			if status != "ready_for_admission" {
				// Neutral, as the body is (S27): Cancel is allowed from any status, long after the HQ was sent.
				return hospital + ": your pre-operative assessment was cancelled"
			}
			return hospital + ": ready for your operation"
		},
	})
}

// SendFileShared tells the patient the hospital has shared a document with them (S51, FIL-01),
// never which: fileMessages.sharedSms / Email (on by default) with templates.fileSharedSms /
// Email, whose {{link}} is the sign-in page. on and the error are as SendStatus's.
func (s Sender) SendFileShared(ctx context.Context, episodeID uuid.UUID) (res Result, on bool, err error) {
	return s.sendNotice(ctx, episodeID, notice{
		switches: "fileMessages.shared", anyContact: true, templates: "templates.fileShared", kind: "file",
		subject: func(hospital string) string { return hospital + ": a document has been shared with you" },
	})
}

// SendPromsFollowUp asks the patient to answer a PROMs follow-up questionnaire (S58, PRM-03):
// the message on its due day, or, with reminder, the one reminder 7 days later. It never names
// the procedure or the instrument (S58 answers 3), and its {{link}} is the sign-in page.
//
// It has no switch: a follow-up the hospital asked for is always sent, and it's the patient who
// stops them (PRM-04), so on is always true. The error is as SendStatus's.
func (s Sender) SendPromsFollowUp(ctx context.Context, episodeID uuid.UUID, reminder bool) (res Result, on bool, err error) {
	n := notice{always: true, anyContact: true, templates: "templates.promsDue", kind: "proms",
		subject: func(hospital string) string { return hospital + ": how are you getting on?" }}
	if reminder {
		n.templates, n.subject = "templates.promsReminder",
			func(hospital string) string { return hospital + ": a reminder about your questions" }
	}
	return s.sendNotice(ctx, episodeID, n)
}

// SendPathwayMessage sends a care pathway's message step, in the pathway's own words (S61 answers
// 2): the trust writes the text and the email in the pathway editor, with {{firstName}},
// {{hospital}} and an optional {{link}} (the sign-in page), so there is no template setting and no
// switch. It goes by whichever contacts the patient's record has, and a text only to the country's
// own mobiles (PAT-11). on is always true; the error is as SendStatus's.
func (s Sender) SendPathwayMessage(ctx context.Context, episodeID uuid.UUID, sms, subject, email string) (res Result, on bool, err error) {
	return s.sendNotice(ctx, episodeID, notice{always: true, anyContact: true, kind: "pathway",
		words: &words{sms: sms, subject: subject, email: email}})
}

// notice is a message to the patient about their episode that carries no new link: a status
// message (S21), the "file shared" message (S51), a PROMs follow-up (S58) or a care pathway's
// message step (S61).
type notice struct {
	switches   string // the setting keys of its switches, without "Sms" / "Email"; "" with always
	always     bool   // it has no switch: it is always sent (S58's PROMs follow-ups)
	anyContact bool   // one contact is enough: the other's absence isn't a problem (S51, S58)
	templates  string // the setting keys of its templates; "" when the words come with the message
	kind       string // as episode_messages records it
	status     *string
	subject    func(hospital string) string
	// words are the message's own text and email, in place of the hospital's templates: a care
	// pathway's message step carries its own (S61 answers 2). The subject comes with them too.
	words *words
}

// words are a message's own text, subject and email, with the same {{placeholders}} as a template.
type words struct{ sms, subject, email string }

// body is the notice's text or email, filled in: its own words, or the hospital's template.
func (n notice) body(v settings.Values, email bool, vars map[string]string) (string, error) {
	if n.words != nil {
		text := n.words.sms
		if email {
			text = n.words.email
		}
		return settings.FillText(text, vars), nil
	}
	key := n.templates + "Sms"
	if email {
		key = n.templates + "Email"
	}
	return settings.Fill(v, key, vars)
}

func (s Sender) sendNotice(ctx context.Context, episodeID uuid.UUID, n notice) (res Result, on bool, err error) {
	q := db.New(s.Pool)
	d, err := q.GetInviteDetails(ctx, episodeID)
	if err != nil {
		return Result{}, false, err
	}
	v, err := effective(d)
	if err != nil {
		return Result{}, false, err
	}
	smsOn, emailOn := n.always, n.always
	if !n.always {
		if err := settings.Get(v, n.switches+"Sms", &smsOn); err != nil {
			return Result{}, false, err
		}
		if err := settings.Get(v, n.switches+"Email", &emailOn); err != nil {
			return Result{}, false, err
		}
		if !smsOn && !emailOn {
			return Result{}, false, nil
		}
	}
	useSMS := smsOn && d.Mobile != "" && patient.SMSAllowed(d.Mobile, s.PhoneCountry)
	useEmail := emailOn && d.Email != ""
	if smsOn && d.Mobile != "" && !useSMS { // PAT-11: texts only to the deployment's country
		res.Problems = append(res.Problems, "No text message: texts go only to mobile numbers in this country.")
	}
	switch noMobile, noEmail := smsOn && d.Mobile == "", emailOn && d.Email == ""; {
	case noMobile && noEmail:
		res.Problems = append(res.Problems, "The patient has no mobile or email.")
	case n.anyContact && (useSMS || useEmail):
		// These go "to whichever contacts the patient has" (the file message, S51 answers 1; a PROMs
		// follow-up, S58): one contact is enough, so the other's absence isn't a problem. A status
		// message's switches are each the hospital's own choice, so it is.
	case noMobile:
		res.Problems = append(res.Problems, "The patient has no mobile.")
	case noEmail:
		res.Problems = append(res.Problems, "The patient has no email address.")
	}
	if !useSMS && !useEmail {
		return res, true, nil
	}
	res.Tried = true
	vars := map[string]string{"firstName": d.FirstName, "hospital": d.HospitalName, "link": s.AppURL + "/signin"}
	subject := ""
	if n.subject != nil {
		subject = n.subject(d.HospitalName)
	} else if n.words != nil { // the message's own subject, with the same placeholders (S61)
		subject = settings.FillText(n.words.subject, vars)
	}
	now := s.now()
	if useSMS {
		body, err := n.body(v, false, vars)
		if err != nil {
			return Result{}, true, err
		}
		id, err := s.SMS.SendSMS(ctx, d.Mobile, body)
		if err != nil {
			log.Printf("%s message for episode %s: text message: %v", n.kind, episodeID, err)
			res.Problems = append(res.Problems, "The text message couldn't be sent.")
		} else {
			res.SentBy = append(res.SentBy, "text message")
		}
		s.record(ctx, q, d.ID, n.kind, n.status, "sms", id, err, now)
	}
	if useEmail {
		body, err := n.body(v, true, vars)
		if err != nil {
			return Result{}, true, err
		}
		id, err := s.Email.SendEmail(ctx, d.Email, subject, body)
		if err != nil {
			log.Printf("%s message for episode %s: email: %v", n.kind, episodeID, err)
			res.Problems = append(res.Problems, "The email couldn't be sent.")
		} else {
			res.SentBy = append(res.SentBy, "email")
		}
		s.record(ctx, q, d.ID, n.kind, n.status, "email", id, err, now)
	}
	res.Sent = len(res.SentBy) > 0
	return res, true, nil
}

// effective is the hospital's settings: its own where it may override, else its trust's, else
// Preopsis's defaults.
func effective(d db.GetInviteDetailsRow) (settings.Values, error) {
	org, err := settings.Decode(d.OrgSettings)
	if err != nil {
		return nil, fmt.Errorf("trust settings: %w", err)
	}
	own, err := settings.Decode(d.HospitalSettings)
	if err != nil {
		return nil, fmt.Errorf("hospital settings: %w", err)
	}
	return settings.Effective(settings.Platform(), org, own), nil
}
