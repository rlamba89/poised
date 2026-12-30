// Package settings is a trust's and its hospitals' settings (ORG-04, ORG-05; plan C1, S10).
//
// Settings resolve platform default → trust → hospital (Effective). Each setting is either
// trust-only, or one a hospital can override; a hospital that sets nothing follows its trust.
// The values are stored as flat JSON objects, {"contact.phone": "0100 …", "feature.proms": true},
// in orgs.settings and hospitals.settings; a key that isn't stored is "not set here".
//
// Every ORG-04 setting is defined now, though most are read only by later sessions (Rahul,
// 12 Oct, S10 answers 2): reminders (S16), auto-archive (C3), "what happens next" and the patient
// message templates (S14–S16), the default HQ (S13), retention (C3/C10). Pre-fill's
// crossTrustPrefill (S10, read by S26) was removed in S27: another trust's answers are always copied.
//
// The opt-ins (feature switches and licensed instruments) are set by the platform admin only
// (PRM-08: they can be sold as add-ons); trust admins see them but can't change them.
package settings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"net/mail"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/episode"
	"github.com/rlamba89/poised/apps/api/internal/files"
	"github.com/rlamba89/poised/apps/api/internal/observation"
)

// Level says where a setting can be set.
type Level int

const (
	TrustOnly Level = iota // set for the whole trust only
	Hospital               // the trust sets a default; each hospital may set its own
)

// MarshalJSON writes the level as "trust" or "hospital", for the web app.
func (l Level) MarshalJSON() ([]byte, error) {
	if l == TrustOnly {
		return []byte(`"trust"`), nil
	}
	return []byte(`"hospital"`), nil
}

// Kind is a setting's type: what Validate accepts and which field the web app shows.
type Kind string

const (
	Bool          Kind = "bool"
	Int           Kind = "int"           // a whole number from Min to Max
	DayList       Kind = "dayList"       // up to 5 different whole numbers from Min to Max, kept in order
	Text          Kind = "text"          // up to Max characters, trimmed
	URL           Kind = "url"           // "" or an http(s) address
	Email         Kind = "email"         // "" or an email address, kept in lower case
	Phone         Kind = "phone"         // "" or a phone number: digits, spaces, + ( ) -
	Questionnaire Kind = "questionnaire" // "" or the id of one of the trust's questionnaires
	// DocumentTemplate is "" or the id of a document template the hospital may use (S55): which ones,
	// the settings route checks.
	DocumentTemplate Kind = "documentTemplate"
	Template         Kind = "template" // patient message text with {{placeholders}}; must hold {{link}} unless LinkOptional
	// ObsRanges is the observations' soft ranges and hard limits by measure (S46), checked by
	// internal/observation: the measures not given keep the platform's.
	ObsRanges Kind = "obsRanges"
	// Licence is a licensed instrument's licence note (S56 answers 4, PRM-08): who holds it and until
	// when, {"holder": "…", "until": "2027-03-31"}, either may be "". A note, never a switch: a past
	// date only warns.
	Licence Kind = "licence"
	// PromsThresholds is PRM-05's "much worse than baseline", one number per instrument (S59 answers
	// 1): {"oxfordhip": 8, "eq5d5l": 0.07}; an instrument it doesn't name keeps the platform's figure.
	// Only its shape is checked here, because internal/proms (which holds each instrument's limits)
	// imports this package; the route calls proms.CheckThresholds, as it checks a default document.
	PromsThresholds Kind = "promsThresholds"
	// Team is one of the three task teams (S21): a choice from Choices.
	Team Kind = "team"
)

// Choice is one value a choice setting may hold, with its label for the screen.
type Choice struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Def is one setting.
type Def struct {
	Key     string          `json:"key"`
	Label   string          `json:"label"`
	Help    string          `json:"help,omitempty"`
	Group   string          `json:"group"` // the heading it's shown under
	Level   Level           `json:"level"`
	Kind    Kind            `json:"kind"`
	OptIn   bool            `json:"optIn"` // set by the platform admin only (ORG-05, PRM-08)
	Default json.RawMessage `json:"default"`
	Min     int             `json:"min,omitempty"`
	Max     int             `json:"max,omitempty"` // for text: the most characters
	// LinkOptional: a template that needn't hold {{link}} (a status message, S21 answers 4). An
	// invite's and a reminder's must: the link is the point of them.
	LinkOptional bool `json:"-"`
	// LinkFor finishes "the message must include {{link}}, so the patient can …" for a template
	// that needs it ("" : "open their questionnaire", an invite's and a reminder's).
	LinkFor string `json:"-"`
	// Measures are what an obsRanges setting covers, for its editor (labels, units, decimals).
	Measures []observation.Measure `json:"measures,omitempty"`
	// For is the opt-in a licence note belongs to ("instrument.eq5d5l").
	For string `json:"for,omitempty"`
	// Choices are the values a Team setting may hold, for its editor.
	Choices []Choice `json:"choices,omitempty"`
	// Changed names this setting in the "someone else changed …" refusal of a stale save (S46 test
	// report 5), for the kinds that are a table in one setting: a lower-case phrase with "the".
	Changed string `json:"-"`
}

// Table reports whether a setting is a whole table in one value, so a page left open must send what
// it loaded and a stale save is refused (ObsRanges, S46; PromsThresholds, S59).
func (d Def) Table() bool { return d.Kind == ObsRanges || d.Kind == PromsThresholds }

// Placeholders are the names a message template may use.
var Placeholders = []string{"firstName", "hospital", "link"}

const (
	gTrust     = "Whole trust"
	gOptIns    = "Features and opt-ins"
	gPatients  = "What patients see"
	gWorkflow  = "Reminders and archiving"
	gTemplates = "Patient messages"
	gWorklists = "Worklists"
	gStatus    = "Messages when the status changes"
	gFiles     = "Message when a file is shared"
	gProms     = "Messages for PROMs follow-ups"
	gObs       = "Clinical records"
	gDocs      = "Documents"
	gPromsOut  = "PROMs results"
)

// fileLinkFor is why the file message needs {{link}} (S51 test report 1).
const fileLinkFor = "sign in to see the document"

// fileMessageHelp is the file message's switches' help (S51).
var fileMessageHelp = fmt.Sprintf("Several files shared within %d minutes send one message. It never names the file.", int(files.MessageWindow.Minutes()))

// promsLinkFor is why a PROMs follow-up message needs {{link}} (S58).
const promsLinkFor = "sign in to answer the questions"

// promsTemplateHelp is the follow-up messages' help (S58 question 3 and 4).
const promsTemplateHelp = "Use {{firstName}}, {{hospital}} and {{link}}. {{link}} is required: it opens the patient's sign-in page. " +
	"The message can't name the procedure or the questionnaire, and it should say how to stop these questionnaires. " +
	"A pathway asks some of them before the operation, so the words shouldn't assume the patient has had it."

const (
	templateHelp       = "Use {{firstName}}, {{hospital}} and {{link}}. {{link}} is required."
	statusTemplateHelp = "Use {{firstName}}, {{hospital}} and {{link}}. {{link}} is optional: it opens the patient's sign-in page."
)

// Defs is every setting, in the order screens show them.
var Defs = []Def{
	{Key: "retentionYears", Label: "Keep episode data for (years)", Group: gTrust, Level: TrustOnly, Kind: Int,
		// S64 (Rahul, 24 Dec): the clock starts the day the episode was archived, and no one
		// approves each deletion. The old wording promised a confirmation step that never comes.
		Help:    "An episode's data is deleted automatically once this many years have passed since the day it was archived (EPI-06). The trust, as controller, chooses the number; to stop one record going, keep it on the Due for deletion screen.",
		Default: j(8), Min: 1, Max: 100},

	// S46 answers 1: the platform's ranges until the trust's admins set their own (hospitals follow).
	{Key: "observations.ranges", Label: "Clinical record ranges", Group: gObs, Level: TrustOnly, Kind: ObsRanges,
		// S73 answers 2: haemoglobin, ferritin and creatinine have a usual range for men and one for women.
		Help:     "Outside the usual range, a value is saved with a warning and marked High or Low; outside the hard limits, it's refused. Some lines have a usual range for men and one for women.",
		Default:  j(observation.Defaults()),
		Changed:  "the clinical record ranges",
		Measures: observation.Measures},
	// OBS-04 (S47 answers 3): which BMI an assessment's score uses, e.g. STOP-Bang's "over 35".
	{Key: "observations.precedence", Label: "Clinical records take precedence in scores", Group: gObs, Level: TrustOnly, Kind: Bool,
		Help:    "On: a score uses the hospital's measurement (such as the hospital BMI) when there is one, else the patient's own answer. Off: the patient's own answer, else the hospital's.",
		Default: j(true)},
	{Key: "feature.assessments", Label: "Assessments", Group: gOptIns, Level: Hospital, Kind: Bool, OptIn: true, Default: j(true)},
	{Key: "feature.proms", Label: "PROMs", Group: gOptIns, Level: Hospital, Kind: Bool, OptIn: true, Default: j(false)},
	{Key: "feature.files", Label: "Files", Group: gOptIns, Level: Hospital, Kind: Bool, OptIn: true, Default: j(true)},
	// S73: the switch for every clinical record box (Vital signs and Blood results).
	{Key: "feature.observations", Label: "Clinical records", Group: gOptIns, Level: Hospital, Kind: Bool, OptIn: true, Default: j(true)},
	// S61 answers 5: the care pathway's own switch. Off, a pathway's questionnaires still run (they
	// follow PROMs and each instrument's opt-in), but nothing else does: the HQ goes out when the
	// episode is made, as it always has, and no message, information, task or missed-form flag
	// comes from the pathway.
	{Key: "feature.pathways", Label: "Care pathways", Group: gOptIns, Level: Hospital, Kind: Bool, OptIn: true, Default: j(false),
		Help: "The pathway's messages, the HQ sent on its day, information, tasks and missed-questionnaire flags. PROMs questionnaires follow the PROMs switch, not this one."},
	{Key: "instrument.eq5d5l", Label: "EQ-5D-5L (licensed)", Group: gOptIns, Level: Hospital, Kind: Bool, OptIn: true, Default: j(false)},
	{Key: "instrument.oxfordHip", Label: "Oxford Hip Score (licensed)", Group: gOptIns, Level: Hospital, Kind: Bool, OptIn: true, Default: j(false)},
	{Key: "instrument.oxfordKnee", Label: "Oxford Knee Score (licensed)", Group: gOptIns, Level: Hospital, Kind: Bool, OptIn: true, Default: j(false)},
	// S56 answers 4: each instrument's licence note, set where its opt-in is (the platform admin's).
	licence("instrument.eq5d5l", "EQ-5D-5L licence"),
	licence("instrument.oxfordHip", "Oxford Hip Score licence"),
	licence("instrument.oxfordKnee", "Oxford Knee Score licence"),

	{Key: "branding.logoUrl", Label: "Logo web address", Group: gPatients, Level: Hospital, Kind: URL,
		Help: "A link to the logo image. Uploading a file comes later.", Default: j(""), Max: 2000},
	{Key: "contact.phone", Label: "Phone number for patients", Group: gPatients, Level: Hospital, Kind: Phone, Default: j("")},
	{Key: "contact.email", Label: "Email address for patients", Group: gPatients, Level: Hospital, Kind: Email, Default: j("")},
	{Key: "defaultHq", Label: "Default health questionnaire", Group: gPatients, Level: Hospital, Kind: Questionnaire,
		Help: "Chosen first when a new episode is created.", Default: j("")},
	{Key: "whatHappensNext", Label: "\"What happens next\" text", Group: gPatients, Level: Hospital, Kind: Text,
		Help:    "Shown to the patient after they send their answers.",
		Default: j("Thank you. Your answers have been sent to the pre-operative assessment team. They will contact you if they need anything else."),
		Max:     2000},

	{Key: "reminders.days", Label: "Send reminders on these days after the invite", Group: gWorkflow, Level: Hospital, Kind: DayList,
		Default: j([]int{2, 5}), Min: 1, Max: 60},
	{Key: "reminders.notRespondingDay", Label: "Mark \"not responding\" on day", Group: gWorkflow, Level: Hospital, Kind: Int,
		Default: j(7), Min: 1, Max: 90},
	{Key: "autoArchive.afterDischargeDays", Label: "Archive episodes this many days after discharge", Group: gWorkflow, Level: Hospital, Kind: Int,
		Default: j(30), Min: 1, Max: 365},
	{Key: "autoArchive.inactiveMonths", Label: "Archive pre-op episodes with no activity for (months)", Group: gWorkflow, Level: Hospital, Kind: Int,
		Default: j(6), Min: 1, Max: 36},

	{Key: "templates.inviteSms", Label: "Invitation text message", Group: gTemplates, Level: Hospital, Kind: Template, Help: templateHelp,
		Default: j("{{hospital}}: please complete your pre-op health questionnaire: {{link}}"), // PAT-03's wording (S14)
		Max:     600},
	{Key: "templates.inviteEmail", Label: "Invitation email", Group: gTemplates, Level: Hospital, Kind: Template, Help: templateHelp,
		Default: j("Hello {{firstName}},\n\n{{hospital}} needs some health information before your operation. Please fill in your health questionnaire:\n\n{{link}}"),
		Max:     5000},
	{Key: "templates.reminderSms", Label: "Reminder text message", Group: gTemplates, Level: Hospital, Kind: Template, Help: templateHelp,
		Default: j("Hello {{firstName}}, a reminder from {{hospital}}: please fill in your health questionnaire: {{link}}"),
		Max:     600},
	{Key: "templates.reminderEmail", Label: "Reminder email", Group: gTemplates, Level: Hospital, Kind: Template, Help: templateHelp,
		Default: j("Hello {{firstName}},\n\nThis is a reminder from {{hospital}}: please fill in your health questionnaire before your operation:\n\n{{link}}"),
		Max:     5000},

	// S21 (EPI-02, answers 3): the "procedure within N days" worklist.
	{Key: "worklists.soonDays", Label: "\"Procedure within N days\" worklist: number of days", Group: gWorklists, Level: Hospital, Kind: Int,
		Help:    "Episodes with a planned procedure date from today to this many days ahead, and not yet Ready for admission.",
		Default: j(14), Min: 1, Max: 365},

	// S21 (EPI-08, answers 4): a message to the patient when the status changes, by text and by
	// email, each with its own switch, off until the hospital turns it on.
	{Key: "statusMessages.readyForAdmissionSms", Label: "Text the patient when the episode is Ready for admission", Group: gStatus,
		Level: Hospital, Kind: Bool, Default: j(false)},
	{Key: "templates.readyForAdmissionSms", Label: "Ready for admission text message", Group: gStatus, Level: Hospital, Kind: Template,
		Help: statusTemplateHelp, LinkOptional: true, Max: 600,
		Default: j("Hello {{firstName}}, {{hospital}}: your pre-operative assessment is complete and you are ready for your operation. The hospital will contact you about your admission.")},
	{Key: "statusMessages.readyForAdmissionEmail", Label: "Email the patient when the episode is Ready for admission", Group: gStatus,
		Level: Hospital, Kind: Bool, Default: j(false)},
	{Key: "templates.readyForAdmissionEmail", Label: "Ready for admission email", Group: gStatus, Level: Hospital, Kind: Template,
		Help: statusTemplateHelp, LinkOptional: true, Max: 5000,
		Default: j("Hello {{firstName}},\n\nYour pre-operative assessment at {{hospital}} is complete, and you are ready for your operation. The hospital will contact you about your admission date and what to bring.")},
	{Key: "statusMessages.cancelledSms", Label: "Text the patient when the episode is cancelled", Group: gStatus,
		Level: Hospital, Kind: Bool, Default: j(false)},
	{Key: "templates.cancelledSms", Label: "Cancelled text message", Group: gStatus, Level: Hospital, Kind: Template,
		Help: statusTemplateHelp, LinkOptional: true, Max: 600,
		Default: j("Hello {{firstName}}, {{hospital}} has cancelled your pre-operative assessment. Please contact the hospital if you have any questions.")},
	{Key: "statusMessages.cancelledEmail", Label: "Email the patient when the episode is cancelled", Group: gStatus,
		Level: Hospital, Kind: Bool, Default: j(false)},
	{Key: "templates.cancelledEmail", Label: "Cancelled email", Group: gStatus, Level: Hospital, Kind: Template,
		Help: statusTemplateHelp, LinkOptional: true, Max: 5000,
		Default: j("Hello {{firstName}},\n\n{{hospital}} has cancelled your pre-operative assessment. Please contact the hospital if you have any questions.")},

	// S51 (FIL-01, answers 1): a message to the patient when staff share a file with them, on for
	// every hospital by default. It never says which file: no placeholder names it, and {{link}}
	// (the patient's sign-in page) is required, as that's where they see it.
	{Key: "fileMessages.sharedSms", Label: "Text the patient when a file is shared with them", Group: gFiles,
		Level: Hospital, Kind: Bool, Default: j(true),
		Help: fileMessageHelp},
	{Key: "templates.fileSharedSms", Label: "File shared text message", Group: gFiles, Level: Hospital, Kind: Template,
		Help: templateHelp + " It opens the patient's sign-in page.", Max: 600, LinkFor: fileLinkFor,
		Default: j("Hello {{firstName}}, {{hospital}} has shared a document with you. Sign in to see it: {{link}}")},
	{Key: "fileMessages.sharedEmail", Label: "Email the patient when a file is shared with them", Group: gFiles,
		Level: Hospital, Kind: Bool, Default: j(true),
		Help: fileMessageHelp},
	{Key: "templates.fileSharedEmail", Label: "File shared email", Group: gFiles, Level: Hospital, Kind: Template,
		Help: templateHelp + " It opens the patient's sign-in page.", Max: 5000, LinkFor: fileLinkFor,
		Default: j("Hello {{firstName}},\n\n{{hospital}} has shared a document with you. To see it, sign in here:\n{{link}}\n\nIf you have any questions, please contact the hospital.")},
	// S58 (PRM-03, answers 3): the messages for a questionnaire the pathway asks for. Two each,
	// "due" (sent on the due day) and "reminder" (7 days later), by text and by email, editable per
	// hospital. They have no switch: a questionnaire the hospital asked for is always sent, and it's
	// the patient who stops them (PRM-04). {{link}} (the sign-in page) is required, and there's no
	// placeholder for the procedure or the instrument, so a message can never name either.
	//
	// S60 (test report 1, F2 and F3): a pathway asks questionnaires **before** the operation too, and
	// the same message is sent for every one of them, so the words name no point in the care at all —
	// "since your operation" was sent a fortnight before it — and they point at the patient's own
	// button by the name it really has ("Stop these questionnaires").
	{Key: "templates.promsDueSms", Label: "PROMs follow-up text message", Group: gProms, Level: Hospital, Kind: Template,
		Help: promsTemplateHelp, Max: 600, LinkFor: promsLinkFor,
		Default: j("Hello {{firstName}}, {{hospital}} would like to know how you are getting on. Please answer a few short questions: {{link}} " +
			"To stop these questionnaires, sign in and choose Stop these questionnaires.")},
	{Key: "templates.promsDueEmail", Label: "PROMs follow-up email", Group: gProms, Level: Hospital, Kind: Template,
		Help: promsTemplateHelp, Max: 5000, LinkFor: promsLinkFor,
		Default: j("Hello {{firstName}},\n\n{{hospital}} would like to know how you are getting on. " +
			"Please sign in and answer a few short questions:\n\n{{link}}\n\n" +
			"If you would rather not answer any more of these, sign in and choose Stop these questionnaires. " +
			"If you have any questions, please contact the hospital.")},
	{Key: "templates.promsReminderSms", Label: "PROMs follow-up reminder text message", Group: gProms, Level: Hospital, Kind: Template,
		Help: promsTemplateHelp, Max: 600, LinkFor: promsLinkFor,
		Default: j("Hello {{firstName}}, a reminder from {{hospital}}: there are still a few short questions waiting for you: {{link}} " +
			"To stop these questionnaires, sign in and choose Stop these questionnaires.")},
	{Key: "templates.promsReminderEmail", Label: "PROMs follow-up reminder email", Group: gProms, Level: Hospital, Kind: Template,
		Help: promsTemplateHelp, Max: 5000, LinkFor: promsLinkFor,
		Default: j("Hello {{firstName}},\n\nThis is a reminder from {{hospital}}: there are still a few short questions waiting for you " +
			"about how you are getting on. Please sign in to answer them:\n\n{{link}}\n\n" +
			"If you would rather not answer any more of these, sign in and choose Stop these questionnaires.")},
	// S59 (PRM-05, answers 1 and 2): when a follow-up is much worse than the patient's baseline, and
	// who is asked to look at it. The thresholds are the trust's (its admins may change Preopsis's
	// figures); the team is each hospital's.
	{Key: "proms.thresholds", Label: promsThresholdsLabel, Group: gPromsOut, Level: TrustOnly, Kind: PromsThresholds,
		Help:    "A fall of this much or more from the patient's baseline adds a task for the review team. Preopsis's figures are made up for testing until a clinician confirms them.",
		Changed: "the PROMs thresholds",
		Default: j(map[string]float64{})},
	{Key: "proms.reviewTeam", Label: "PROMs review team", Group: gPromsOut, Level: Hospital, Kind: Team,
		Help:    "Who gets the task when a PROMs follow-up is much worse than the patient's baseline.",
		Default: j(episode.Nurse), Choices: teamChoices()},

	// S55 answers 2: what the POA Summary's Print opens.
	{Key: "documents.default", Label: "Default document", Group: gDocs, Level: Hospital, Kind: DocumentTemplate,
		Help:    "What the POA Summary's Print opens. Until you choose one, or if the one chosen is retired, it's Preopsis's default document.",
		Default: j("")},
}

// promsThresholdsLabel is the thresholds setting's label; internal/proms says it in its own
// refusals (proms.ThresholdsLabel), which this test keeps in step.
const promsThresholdsLabel = "Much worse than baseline"

// teamChoices are the three task teams, for the review team's editor.
func teamChoices() []Choice {
	out := make([]Choice, 0, len(episode.Teams))
	for _, t := range episode.Teams {
		out = append(out, Choice{Value: t, Label: episode.TeamLabels[t]})
	}
	return out
}

// licence is the licence note beside an instrument's opt-in.
func licence(instrument, label string) Def {
	return Def{Key: "licence." + strings.TrimPrefix(instrument, "instrument."), Label: label, Group: gOptIns, Level: Hospital,
		Kind: Licence, OptIn: true, For: instrument, Default: j(LicenceNote{})}
}

// LicenceKey is the licence note's key for an instrument's opt-in ("instrument.eq5d5l" →
// "licence.eq5d5l"), or "" for a key that has none.
func LicenceKey(optIn string) string {
	for _, d := range Defs {
		if d.Kind == Licence && d.For == optIn {
			return d.Key
		}
	}
	return ""
}

// LicenceNote is who holds an instrument's licence and until when (a date, YYYY-MM-DD); either may
// be "".
type LicenceNote struct {
	Holder string `json:"holder"`
	Until  string `json:"until"`
}

// Expired says whether the licence ran out before today (YYYY-MM-DD, in the hospital's or the
// deployment's time zone): it's good to the end of its day. No date: never.
func (l LicenceNote) Expired(today string) bool { return l.Until != "" && l.Until < today }

// LicenceOf reads a licence note from settings values; false when there's none, or it's empty.
func LicenceOf(v Values, key string) (LicenceNote, bool) {
	var l LicenceNote
	if !strict(v[key], &l) || l == (LicenceNote{}) {
		return LicenceNote{}, false
	}
	return l, true
}

const maxHolder = 200

func j(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

// Values are settings as stored: a key that's missing isn't set at that level.
type Values map[string]json.RawMessage

// Lookup finds a setting by key.
func Lookup(key string) (Def, bool) {
	i := slices.IndexFunc(Defs, func(d Def) bool { return d.Key == key })
	if i < 0 {
		return Def{}, false
	}
	return Defs[i], true
}

// IsOptIn reports whether key is a feature switch or licensed instrument (ORG-05).
func IsOptIn(key string) bool {
	d, ok := Lookup(key)
	return ok && d.OptIn
}

// Platform is the platform's defaults: every setting's value when nobody has set it.
func Platform() Values {
	v := Values{}
	for _, d := range Defs {
		v[d.Key] = d.Default
	}
	return v
}

// Effective is every setting's value at a hospital (or, with hospital nil, for the trust
// itself): the hospital's own value where it may override and has set one, else the trust's,
// else the platform's. Keys that aren't settings are ignored.
func Effective(platform, org, hospital Values) Values {
	out := Values{}
	for _, d := range Defs {
		if v, ok := hospital[d.Key]; ok && d.Level == Hospital {
			out[d.Key] = v
		} else if v, ok := org[d.Key]; ok {
			out[d.Key] = v
		} else {
			out[d.Key] = platform[d.Key]
		}
	}
	return out
}

var (
	phoneFormat = regexp.MustCompile(`^\+?[0-9 ()\-]{6,30}$`)
	placeholder = regexp.MustCompile(`\{\{([^{}]*)\}\}`)
)

// Validate checks a value for key and returns it in its stored form (trimmed, sorted, lower
// case where that applies), or a plain-language refusal.
func Validate(key string, raw json.RawMessage) (json.RawMessage, string) {
	d, ok := Lookup(key)
	if !ok {
		return nil, fmt.Sprintf("%q isn't a setting.", key)
	}
	raw = bytes.TrimSpace(raw)
	switch d.Kind {
	case Bool:
		var b bool
		if !strict(raw, &b) {
			return nil, d.Label + ": choose on or off."
		}
		return j(b), ""
	case Int:
		var n int
		if !strict(raw, &n) || n < d.Min || n > d.Max {
			return nil, fmt.Sprintf("%s: enter a whole number from %d to %d.", d.Label, d.Min, d.Max)
		}
		return j(n), ""
	case Licence:
		return validLicence(d, raw)
	case PromsThresholds:
		// The shape only: a JSON object. Each instrument's limits are proms.CheckThresholds's, which
		// the route applies next, because that package reads this one.
		var in map[string]json.RawMessage
		if len(raw) == 0 || raw[0] != '{' || json.Unmarshal(raw, &in) != nil {
			return nil, d.Label + ": give a number for each instrument."
		}
		return j(in), ""
	case ObsRanges:
		r, msg := parseRanges(d, raw)
		if msg != "" {
			return nil, msg
		}
		if msg := observation.CheckRanges(r); msg != "" {
			return nil, msg
		}
		return j(r), ""
	case DayList:
		var days []int
		bad := fmt.Sprintf("%s: enter up to 5 different days, each from %d to %d.", d.Label, d.Min, d.Max)
		if !strict(raw, &days) || days == nil || len(days) > 5 {
			return nil, bad
		}
		slices.Sort(days)
		for i, n := range days {
			if n < d.Min || n > d.Max || (i > 0 && days[i-1] == n) {
				return nil, bad
			}
		}
		return j(days), ""
	}

	var s string
	if !strict(raw, &s) {
		return nil, d.Label + ": enter some text."
	}
	s = strings.TrimSpace(s)
	switch d.Kind {
	case Text:
		if utf8.RuneCountInString(s) > d.Max {
			return nil, fmt.Sprintf("%s: use %d characters or fewer.", d.Label, d.Max)
		}
	case URL:
		if s != "" {
			u, err := url.Parse(s)
			if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || len(s) > d.Max {
				return nil, d.Label + ": enter a web address starting with https://, or leave it empty."
			}
		}
	case Email:
		s = strings.ToLower(s)
		if s != "" {
			a, err := mail.ParseAddress(s)
			if err != nil || a.Address != s || !strings.Contains(s[strings.LastIndex(s, "@"):], ".") {
				return nil, d.Label + ": enter a valid email address, or leave it empty."
			}
		}
	case Phone:
		if s != "" && !phoneFormat.MatchString(s) {
			return nil, d.Label + ": enter a phone number (digits, spaces and + ( ) - only), or leave it empty."
		}
	case Team:
		if !slices.ContainsFunc(d.Choices, func(c Choice) bool { return c.Value == s }) {
			var labels []string
			for _, c := range d.Choices {
				labels = append(labels, c.Label)
			}
			return nil, fmt.Sprintf("%s: choose the team: %s.", d.Label, strings.Join(labels, ", "))
		}
	case Questionnaire:
		if s != "" {
			if _, err := uuid.Parse(s); err != nil {
				return nil, d.Label + ": choose one of the trust's questionnaires."
			}
		}
	case DocumentTemplate:
		if s != "" {
			if _, err := uuid.Parse(s); err != nil {
				return nil, d.Label + ": choose one of the document templates."
			}
		}
	case Template:
		if s == "" || utf8.RuneCountInString(s) > d.Max {
			return nil, fmt.Sprintf("%s: enter the message, in %d characters or fewer.", d.Label, d.Max)
		}
		hasLink := false
		for _, m := range placeholder.FindAllStringSubmatch(s, -1) {
			if !slices.Contains(Placeholders, m[1]) {
				return nil, fmt.Sprintf("%s: {{%s}} isn't a placeholder. %s", d.Label, m[1], d.Help)
			}
			hasLink = hasLink || m[1] == "link"
		}
		if !hasLink && !d.LinkOptional {
			why := d.LinkFor
			if why == "" {
				why = "open their questionnaire"
			}
			return nil, d.Label + ": the message must include {{link}}, so the patient can " + why + "."
		}
	}
	return j(s), ""
}

// validLicence checks a licence note: exactly a holder and a date, each text, the date a real one.
func validLicence(d Def, raw json.RawMessage) (json.RawMessage, string) {
	var in map[string]json.RawMessage
	if len(raw) == 0 || raw[0] != '{' || json.Unmarshal(raw, &in) != nil || len(in) != 2 {
		return nil, d.Label + ": give the holder and the date."
	}
	var l LicenceNote
	if !strict(in["holder"], &l.Holder) || !strict(in["until"], &l.Until) {
		return nil, d.Label + ": give the holder and the date."
	}
	l.Holder, l.Until = strings.TrimSpace(l.Holder), strings.TrimSpace(l.Until)
	if utf8.RuneCountInString(l.Holder) > maxHolder {
		return nil, fmt.Sprintf("%s: the holder must be %d characters or fewer.", d.Label, maxHolder)
	}
	if l.Until != "" {
		if _, err := time.Parse(time.DateOnly, l.Until); err != nil {
			return nil, d.Label + ": the date must be a real date, such as 2027-03-31."
		}
	}
	return j(l), ""
}

// parseRanges reads an obsRanges value. A limit missing, null or not a number would read as 0, so
// it's refused, naming the measurement.
func parseRanges(d Def, raw json.RawMessage) (observation.Ranges, string) {
	bad := d.Label + ": give each measurement's four limits as numbers."
	var all map[string]map[string]json.RawMessage
	if len(raw) == 0 || raw[0] != '{' || json.Unmarshal(raw, &all) != nil {
		return nil, bad
	}
	out := observation.Ranges{}
	for _, key := range slices.Sorted(maps.Keys(all)) {
		m, known := observation.MeasureOf(key)
		r, ok := rangeOf(m, all[key])
		if !ok {
			if !known {
				return nil, bad
			}
			// Names the row (S46 test report 2), and how many limits it takes: a line with a usual
			// range per sex takes six, not four (S73 answers 2).
			if m.BySex {
				return nil, m.Label + ": give its six limits as numbers."
			}
			return nil, m.Label + ": give all four limits as numbers."
		}
		out[key] = r
	}
	observation.Normalise(out)
	return out, ""
}

// rangeOf reads one measure's limits: exactly the ones its line takes (observation.Limits), each a
// number. A line with a usual range per sex may also carry the plain usual range it works out from
// its two bands, which is ignored here and set again by Normalise.
func rangeOf(m observation.Measure, row map[string]json.RawMessage) (observation.Range, bool) {
	var r observation.Range
	var male, maleMax, female, femaleMax float64
	into := map[string]*float64{
		"softMin": &r.SoftMin, "softMax": &r.SoftMax, "hardMin": &r.HardMin, "hardMax": &r.HardMax,
		"maleMin": &male, "maleMax": &maleMax, "femaleMin": &female, "femaleMax": &femaleMax,
	}
	need := observation.Limits(m)
	for k := range row {
		if !slices.Contains(need, k) && !(m.BySex && (k == "softMin" || k == "softMax")) {
			return r, false
		}
	}
	for _, k := range need {
		v, ok := row[k]
		if !ok || string(v) == "null" || json.Unmarshal(v, into[k]) != nil {
			return r, false
		}
	}
	if m.BySex {
		r.MaleMin, r.MaleMax, r.FemaleMin, r.FemaleMax = &male, &maleMax, &female, &femaleMax
	}
	return r, true
}

// Fill is the message from the template setting key in v (the effective values), with each
// {{placeholder}} replaced by vars[name]. Placeholders are replaced in one pass, so a value that
// itself looks like a placeholder (a first name typed as "{{link}}") stays as typed.
func Fill(v Values, key string, vars map[string]string) (string, error) {
	var tmpl string
	if !strict(v[key], &tmpl) || tmpl == "" {
		return "", fmt.Errorf("settings: %s is not a message template", key)
	}
	return placeholder.ReplaceAllStringFunc(tmpl, func(m string) string {
		return vars[placeholder.FindStringSubmatch(m)[1]]
	}), nil
}

// FillText is Fill for a message that isn't a template setting: a care-pathway message step's own
// words (S61 answers 2), which the trust writes in the pathway editor. The same one pass, so a
// value that itself looks like a placeholder stays as typed.
func FillText(tmpl string, vars map[string]string) string {
	return placeholder.ReplaceAllStringFunc(tmpl, func(m string) string {
		return vars[placeholder.FindStringSubmatch(m)[1]]
	})
}

// BadPlaceholder is the name of the first {{placeholder}} in text that isn't one of Placeholders,
// or "" when every one is known. internal/pathway checks a message step's words with it, as
// Validate checks a template setting's.
func BadPlaceholder(text string) string {
	for _, m := range placeholder.FindAllStringSubmatch(text, -1) {
		if !slices.Contains(Placeholders, m[1]) {
			return m[1]
		}
	}
	return ""
}

// Get decodes the setting key in v (the effective values) into dst, e.g. reminders.days into an
// []int. An error means the stored value isn't of the setting's type.
func Get(v Values, key string, dst any) error {
	if !strict(v[key], dst) {
		return fmt.Errorf("settings: %s is %s, which can't be read", key, v[key])
	}
	return nil
}

// strict decodes raw into v, refusing null and anything of another type.
func strict(raw json.RawMessage, v any) bool {
	if len(raw) == 0 || string(raw) == "null" {
		return false
	}
	return json.Unmarshal(raw, v) == nil
}

// PhoneOK reports whether s looks like a phone number of any country: 6 to 30 digits, spaces and
// + ( ) -. It isn't checked against a numbering plan (A-20: nothing country-specific here).
func PhoneOK(s string) bool { return phoneFormat.MatchString(s) }

// Decode reads stored settings (a JSON object), keeping only known keys, each in compact form
// (Postgres writes jsonb arrays as [1, 5]).
func Decode(raw json.RawMessage) (Values, error) {
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, err
	}
	out := Values{}
	for k, v := range all {
		if _, ok := Lookup(k); !ok {
			continue
		}
		var b bytes.Buffer
		if err := json.Compact(&b, v); err != nil {
			return nil, err
		}
		out[k] = b.Bytes()
	}
	return out, nil
}

// Apply returns stored with changes made: a nil value removes the key ("not set here"). Changes
// must have been checked with Validate.
func Apply(stored Values, changes map[string]json.RawMessage) Values {
	out := Values{}
	for k, v := range stored {
		out[k] = v
	}
	for k, v := range changes {
		if v == nil {
			delete(out, k)
		} else {
			out[k] = v
		}
	}
	return out
}
