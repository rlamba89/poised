package pathway_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/rlamba89/poised/apps/api/internal/pathway"
	"github.com/rlamba89/poised/apps/api/internal/settings"
)

// The care-pathway timeline (session S60; PB-741): the steps' shape, the four anchors with
// offsets either side, a step whose anchor date isn't known yet, and the words a clinician reads.

var (
	checkIn = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	video   = uuid.MustParse("22222222-2222-2222-2222-222222222222")
)

func known() (map[uuid.UUID]bool, map[uuid.UUID]bool) {
	return map[uuid.UUID]bool{checkIn: true}, map[uuid.UUID]bool{video: true}
}

func read(t *testing.T, body string) ([]pathway.Step, string) {
	t.Helper()
	c, i := known()
	return pathway.Read(json.RawMessage(body), c, i)
}

func TestReadStepsOfEveryKind(t *testing.T) {
	steps, problem := read(t, fmt.Sprintf(`[
		{"kind":"form","anchor":"baseline","instrument":"eq5d5l"},
		{"kind":"form","anchor":"operation","days":-14,"window":14,"checkIn":%q},
		{"kind":"information","anchor":"operation","days":-7,"content":%q},
		{"kind":"task","anchor":"discharge","days":2,"team":"nurse","title":"Ring the patient"},
		{"kind":"form","anchor":"discharge","days":180,"window":28,"instrument":"oxfordhip"}
	]`, checkIn, video))
	if problem != "" {
		t.Fatalf("problem: %s", problem)
	}
	if len(steps) != 5 {
		t.Fatalf("got %d steps, want 5", len(steps))
	}
	for i, s := range steps {
		if s.ID == uuid.Nil {
			t.Errorf("step %d has no id", i+1)
		}
	}
	if steps[1].Key() != "checkin:"+checkIn.String() {
		t.Errorf("check-in key %q", steps[1].Key())
	}
	if steps[4].Key() != "oxfordhip" {
		t.Errorf("instrument key %q", steps[4].Key())
	}
}

func TestReadKeepsTheIdItIsGiven(t *testing.T) {
	id := uuid.New()
	steps, problem := read(t, fmt.Sprintf(`[{"id":%q,"kind":"task","anchor":"poa","days":-1,"team":"admin","title":"Book transport"}]`, id))
	if problem != "" {
		t.Fatalf("problem: %s", problem)
	}
	if steps[0].ID != id {
		t.Errorf("id %s, want %s", steps[0].ID, id)
	}
}

func TestReadRefusesBadSteps(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"not a list", `{}`, "Pathway: the request could not be read."},
		{"an unknown anchor", `[{"kind":"task","anchor":"admission","days":1,"team":"nurse","title":"x"}]`, "Pathway, step 1: choose when it happens."},
		{"information with the HQ", `[{"kind":"information","anchor":"baseline"}]`,
			"Pathway, step 1: only a questionnaire can be asked with the HQ; choose a date to count from."},
		{"a baseline with days", `[{"kind":"form","anchor":"baseline","days":3,"instrument":"eq5d5l"}]`,
			"Pathway, step 1: a questionnaire asked with the HQ has no days or window."},
		{"too far out", `[{"kind":"task","anchor":"discharge","days":900,"team":"nurse","title":"x"}]`,
			"Pathway, step 1: the days must be from 730 before to 730 after."},
		{"no window", `[{"kind":"form","anchor":"discharge","days":180,"instrument":"eq5d5l"}]`,
			"Pathway, step 1: the window must be from 1 to 90 days."},
		{"a window on a task", `[{"kind":"task","anchor":"discharge","days":2,"window":5,"team":"nurse","title":"x"}]`,
			"Pathway, step 1: only a questionnaire stays open for a window of days."},
		{"an unknown instrument", `[{"kind":"form","anchor":"baseline","instrument":"nothing"}]`,
			"Pathway, step 1: choose an instrument or one of the trust's check-ins."},
		{"both", `[{"kind":"form","anchor":"baseline","instrument":"eq5d5l","checkIn":"11111111-1111-1111-1111-111111111111"}]`,
			"Pathway, step 1: choose an instrument or one of the trust's check-ins."},
		{"another trust's check-in", `[{"kind":"form","anchor":"discharge","days":90,"window":28,"checkIn":"33333333-3333-3333-3333-333333333333"}]`,
			"Pathway, step 1: choose one of the trust's published check-ins."},
		{"a check-in with the HQ", `[{"kind":"form","anchor":"baseline","checkIn":"11111111-1111-1111-1111-111111111111"}]`,
			"Pathway, step 1: a check-in is asked after the operation, not with the HQ."},
		{"no content item", `[{"kind":"information","anchor":"operation","days":-7}]`, "Pathway, step 1: choose one video or leaflet."},
		{"another trust's item", `[{"kind":"information","anchor":"operation","days":-7,"content":"44444444-4444-4444-4444-444444444444"}]`,
			"Pathway, step 1: choose a video or leaflet from the trust's content library."},
		{"no team", `[{"kind":"task","anchor":"discharge","days":2,"title":"x"}]`, "Pathway, step 1: choose the team the task is for."},
		{"no title", `[{"kind":"task","anchor":"discharge","days":2,"team":"nurse","title":"  "}]`, "Pathway, step 1: enter what the task says."},
		{"an unknown field", `[{"kind":"task","anchor":"discharge","days":2,"team":"nurse","title":"x","colour":"red"}]`,
			"Pathway, step 1: the step could not be read."},
		{"the same twice", `[{"kind":"form","anchor":"discharge","days":180,"window":28,"instrument":"eq5d5l"},
			{"kind":"form","anchor":"discharge","days":180,"window":7,"instrument":"eq5d5l"}]`, "Pathway, step 2: the same as step 1."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, problem := read(t, c.body); problem != c.want {
				t.Errorf("problem %q, want %q", problem, c.want)
			}
		})
	}
}

func TestReadRefusesTheSameIdTwice(t *testing.T) {
	id := uuid.New()
	body := fmt.Sprintf(`[{"id":%q,"kind":"task","anchor":"poa","days":0,"team":"nurse","title":"a"},
		{"id":%q,"kind":"task","anchor":"poa","days":0,"team":"nurse","title":"b"}]`, id, id)
	if _, problem := read(t, body); problem != "Pathway, step 2: the same step as step 1." {
		t.Errorf("problem %q", problem)
	}
}

func TestReadRefusesTooManySteps(t *testing.T) {
	one := `{"kind":"task","anchor":"listing","days":%d,"team":"nurse","title":"x"}`
	body := "["
	for i := 0; i <= pathway.MaxSteps; i++ {
		if i > 0 {
			body += ","
		}
		body += fmt.Sprintf(one, i)
	}
	body += "]"
	if _, problem := read(t, body); problem != "Pathway: 50 steps at most." {
		t.Errorf("problem %q", problem)
	}
}

// --- The dates ---

func day(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return d
}

func anchors() pathway.Anchors {
	return pathway.Anchors{Listing: day("2027-01-05"), Poa: day("2027-02-01"), Operation: day("2027-03-01"), Discharge: day("2027-03-04")}
}

func TestDatesForEveryAnchor(t *testing.T) {
	zone, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Skip("no zone data")
	}
	a := anchors()
	cases := []struct {
		anchor, want string
		days         int
	}{
		{pathway.Listing, "2027-01-05 09:00", 0},
		{pathway.Poa, "2027-01-25 09:00", -7},
		{pathway.Operation, "2027-02-15 09:00", -14},
		{pathway.Discharge, "2027-08-31 09:00", 180},
	}
	for _, c := range cases {
		t.Run(c.anchor, func(t *testing.T) {
			due, closes, known := a.Dates(pathway.Step{Kind: pathway.Form, Anchor: c.anchor, Days: c.days, Window: 28}, zone)
			if !known {
				t.Fatal("the anchor date is known")
			}
			if got := due.In(zone).Format("2006-01-02 15:04"); got != c.want {
				t.Errorf("due %s, want %s", got, c.want)
			}
			if !closes.After(due) {
				t.Errorf("closes %s is not after due %s", closes, due)
			}
		})
	}
}

func TestADateNotKnownYetWaits(t *testing.T) {
	a := pathway.Anchors{Listing: day("2027-01-05")}
	for _, anchor := range []string{pathway.Poa, pathway.Operation, pathway.Discharge} {
		if _, _, known := a.Dates(pathway.Step{Kind: pathway.Form, Anchor: anchor, Days: -7, Window: 14}, time.UTC); known {
			t.Errorf("%s: known with no date", anchor)
		}
		if _, ok := a.Day(pathway.Step{Kind: pathway.Information, Anchor: anchor, Days: -7}); ok {
			t.Errorf("%s: a day with no date", anchor)
		}
	}
	if _, ok := a.Day(pathway.Step{Kind: pathway.Information, Anchor: pathway.Listing, Days: 2}); !ok {
		t.Error("listing is always known")
	}
}

func TestDayIsTheAnchorDatePlusTheOffset(t *testing.T) {
	a := anchors()
	got, _ := a.Day(pathway.Step{Kind: pathway.Information, Anchor: pathway.Operation, Days: -7})
	if want := day("2027-02-22"); !got.Equal(want) {
		t.Errorf("day %s, want %s", got.Format(time.DateOnly), want.Format(time.DateOnly))
	}
	got, _ = a.Day(pathway.Step{Kind: pathway.Information, Anchor: pathway.Listing})
	if want := day("2027-01-05"); !got.Equal(want) {
		t.Errorf("day %s, want %s", got.Format(time.DateOnly), want.Format(time.DateOnly))
	}
}

func TestAMovedAnchorDateMovesTheStep(t *testing.T) {
	a := anchors()
	s := pathway.Step{Kind: pathway.Form, Anchor: pathway.Operation, Days: -14, Window: 14}
	before, _, _ := a.Dates(s, time.UTC)
	a.Operation = day("2027-04-01")
	after, _, _ := a.Dates(s, time.UTC)
	if !after.After(before) {
		t.Errorf("the step did not move: %s then %s", before, after)
	}
	if got := after.Format("2006-01-02"); got != "2027-03-18" {
		t.Errorf("due %s, want 2027-03-18", got)
	}
}

// --- Copying onto an episode ---

func TestOnlyAFormIsHeldBackByTheOptIn(t *testing.T) {
	steps := []pathway.Step{
		{ID: uuid.New(), Kind: pathway.Form, Anchor: pathway.Baseline, Instrument: "eq5d5l"},
		{ID: uuid.New(), Kind: pathway.Form, Anchor: pathway.Discharge, Days: 180, Window: 28, Instrument: "oxfordhip"},
		{ID: uuid.New(), Kind: pathway.Information, Anchor: pathway.Operation, Days: -7, Content: &video},
		{ID: uuid.New(), Kind: pathway.Task, Anchor: pathway.Discharge, Days: 2, Team: "nurse", Title: "Ring the patient"},
	}
	// Care pathways are on here, so only the instruments' own opt-ins hold a step back (S61).
	off := pathway.ForEpisode(steps, settings.Values{"feature.pathways": json.RawMessage("true")})
	for i, s := range off {
		if want := s.Kind == pathway.Form; s.NotAllowed != want {
			t.Errorf("step %d (%s): notAllowed %v, want %v", i+1, s.Kind, s.NotAllowed, want)
		}
	}
	if got := pathway.Allowed(off, pathway.Information); len(got) != 1 {
		t.Errorf("%d information steps, want 1", len(got))
	}
	if got := pathway.Allowed(off, pathway.Task); len(got) != 1 {
		t.Errorf("%d task steps, want 1", len(got))
	}
	if got := pathway.Baselines(off); len(got) != 0 {
		t.Errorf("%d baselines with PROMs off, want 0", len(got))
	}
	if got := pathway.FormSteps(off); len(got) != 0 {
		t.Errorf("%d form steps with PROMs off, want 0", len(got))
	}
}

func TestFormStepsAreInTimeOrderWithoutTheBaseline(t *testing.T) {
	on := settings.Values{"feature.proms": json.RawMessage("true"), "instrument.eq5d5l": json.RawMessage("true"), "instrument.oxfordHip": json.RawMessage("true")}
	steps := []pathway.Step{
		{ID: uuid.New(), Kind: pathway.Form, Anchor: pathway.Discharge, Days: 180, Window: 28, Instrument: "eq5d5l"},
		{ID: uuid.New(), Kind: pathway.Form, Anchor: pathway.Baseline, Instrument: "eq5d5l"},
		{ID: uuid.New(), Kind: pathway.Form, Anchor: pathway.Operation, Days: -14, Window: 14, Instrument: "oxfordhip"},
	}
	got := pathway.FormSteps(pathway.ForEpisode(steps, on))
	if len(got) != 2 {
		t.Fatalf("%d form steps, want 2", len(got))
	}
	if got[0].Days != -14 || got[1].Days != 180 {
		t.Errorf("out of order: %d then %d", got[0].Days, got[1].Days)
	}
	if n := len(pathway.Baselines(pathway.ForEpisode(steps, on))); n != 1 {
		t.Errorf("%d baselines, want 1", n)
	}
}

// --- The words ---

func TestTimeWords(t *testing.T) {
	cases := []struct {
		anchor string
		days   int
		want   string
	}{
		{pathway.Baseline, 0, "with the HQ"},
		{pathway.Operation, -14, "14 days before the operation"},
		{pathway.Operation, -1, "1 day before the operation"},
		{pathway.Operation, 0, "on the day of the operation"},
		{pathway.Discharge, 180, "180 days after discharge"},
		{pathway.Poa, -7, "7 days before the POA date"},
		{pathway.Listing, 2, "2 days after listing"},
	}
	for _, c := range cases {
		if got := pathway.TimeWords(c.anchor, c.days); got != c.want {
			t.Errorf("TimeWords(%s, %d) = %q, want %q", c.anchor, c.days, got, c.want)
		}
	}
}

func TestWaitsFor(t *testing.T) {
	if got := pathway.WaitsFor(pathway.Operation); got != "Waits for the operation date" {
		t.Errorf("%q", got)
	}
	if got := pathway.WaitsFor(pathway.Discharge); got != "Waits for discharge" {
		t.Errorf("%q", got)
	}
}

// --- S61: the message and HQ kinds, "flag if not answered", and the pathway's own switch ---

func TestReadStepsOfTheNewKinds(t *testing.T) {
	steps, problem := read(t, `[
		{"kind":"hq","anchor":"operation","days":-42},
		{"kind":"message","anchor":"operation","days":-14,"sms":"Hello {{firstName}}, {{hospital}} has a video for you: {{link}}",
		 "subject":"A video from {{hospital}}","email":"Hello {{firstName}},\n\nPlease watch this: {{link}}"},
		{"kind":"form","anchor":"operation","days":-21,"window":14,"instrument":"eq5d5l","flagIfMissed":true}
	]`)
	if problem != "" {
		t.Fatalf("problem: %s", problem)
	}
	if len(steps) != 3 {
		t.Fatalf("got %d steps, want 3", len(steps))
	}
	if steps[0].Kind != pathway.HQ || steps[0].Days != -42 {
		t.Errorf("the HQ step: %+v", steps[0])
	}
	if steps[1].Subject != "A video from {{hospital}}" || steps[1].SMS == "" || steps[1].Email == "" {
		t.Errorf("the message step: %+v", steps[1])
	}
	if !steps[2].FlagIfMissed {
		t.Error("flagIfMissed was dropped")
	}
}

func TestReadRefusesTheNewKindsWrong(t *testing.T) {
	msg := `"sms":"Hi {{firstName}}","subject":"Hi","email":"Hi {{firstName}}"`
	cases := []struct{ name, body, want string }{
		{"an unknown kind", `[{"kind":"reminder","anchor":"listing","days":1}]`,
			"Pathway, step 1: choose a questionnaire, information, a task, a message or the HQ."},
		{"two HQ steps", `[{"kind":"hq","anchor":"listing","days":1},{"kind":"hq","anchor":"poa","days":-7}]`,
			"Pathway, step 2: a pathway can send the HQ once only."},
		{"the HQ with the HQ", `[{"kind":"hq","anchor":"baseline"}]`,
			"Pathway, step 1: only a questionnaire can be asked with the HQ; choose a date to count from."},
		{"the HQ after the operation", `[{"kind":"hq","anchor":"operation","days":1}]`,
			"Pathway, step 1: the HQ is sent before the operation, so choose the operation or earlier."},
		{"the HQ after discharge", `[{"kind":"hq","anchor":"discharge","days":2}]`,
			"Pathway, step 1: the HQ is sent before the operation, so choose the operation or earlier."},
		{"the HQ with words", `[{"kind":"hq","anchor":"listing","days":1,"sms":"Hi"}]`,
			"Pathway, step 1: the HQ step has a date only; its words are the hospital's invitation message."},
		{"a message with the HQ", `[{"kind":"message","anchor":"baseline"}]`,
			"Pathway, step 1: only a questionnaire can be asked with the HQ; choose a date to count from."},
		{"a message with no words", `[{"kind":"message","anchor":"listing","days":1,"sms":" ","subject":"Hi","email":"Hi"}]`,
			"Pathway, step 1: write the text message, the subject and the email."},
		{"a message with no subject", `[{"kind":"message","anchor":"listing","days":1,"sms":"Hi","subject":"","email":"Hi"}]`,
			"Pathway, step 1: write the text message, the subject and the email."},
		{"an unknown placeholder", `[{"kind":"message","anchor":"listing","days":1,"sms":"Hi {{name}}","subject":"Hi","email":"Hi"}]`,
			"Pathway, step 1: {{name}} isn't a placeholder. Use {{firstName}}, {{hospital}} and {{link}}."},
		{"a message with a team", `[{"kind":"message","anchor":"listing","days":1,` + msg + `,"team":"nurse"}]`,
			"Pathway, step 1: a message has its own text message and email only."},
		{"a flag on information", `[{"kind":"information","anchor":"operation","days":-7,"content":"22222222-2222-2222-2222-222222222222","flagIfMissed":true}]`,
			"Pathway, step 1: only a questionnaire before the operation can be flagged when it isn't answered."},
		{"a flag after discharge", `[{"kind":"form","anchor":"discharge","days":180,"window":28,"instrument":"eq5d5l","flagIfMissed":true}]`,
			"Pathway, step 1: only a questionnaire before the operation can be flagged when it isn't answered."},
		{"a flag on the operation day", `[{"kind":"form","anchor":"operation","days":0,"window":7,"instrument":"eq5d5l","flagIfMissed":true}]`,
			"Pathway, step 1: only a questionnaire before the operation can be flagged when it isn't answered."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, problem := read(t, c.body); problem != c.want {
				t.Errorf("problem %q, want %q", problem, c.want)
			}
		})
	}
}

func TestReadRefusesAMessageTooLong(t *testing.T) {
	long := strings.Repeat("a", pathway.MaxSMS+1)
	body := fmt.Sprintf(`[{"kind":"message","anchor":"listing","days":1,"sms":%q,"subject":"Hi","email":"Hi"}]`, long)
	want := fmt.Sprintf("Pathway, step 1: the text message is too long (%d characters at most).", pathway.MaxSMS)
	if _, problem := read(t, body); problem != want {
		t.Errorf("problem %q, want %q", problem, want)
	}
}

func TestTwoMessagesOnOneDayAreAllowedUnlessTheyAreTheSame(t *testing.T) {
	two := `[{"kind":"message","anchor":"listing","days":1,"sms":"One {{firstName}}","subject":"One","email":"One"},
		{"kind":"message","anchor":"listing","days":1,"sms":"Two {{firstName}}","subject":"Two","email":"Two"}]`
	if _, problem := read(t, two); problem != "" {
		t.Errorf("two different messages on one day: %s", problem)
	}
	same := `[{"kind":"message","anchor":"listing","days":1,"sms":"One","subject":"One","email":"One"},
		{"kind":"message","anchor":"listing","days":1,"sms":"One","subject":"One","email":"One"}]`
	if _, problem := read(t, same); problem != "Pathway, step 2: the same as step 1." {
		t.Errorf("problem %q", problem)
	}
}

func TestBeforeTheOperation(t *testing.T) {
	cases := []struct {
		anchor string
		days   int
		want   bool
	}{
		{pathway.Listing, 0, true},
		{pathway.Listing, 30, true},
		{pathway.Poa, -7, true},
		{pathway.Operation, -14, true},
		{pathway.Operation, 0, false},
		{pathway.Operation, 1, false},
		{pathway.Discharge, 180, false},
		{pathway.Baseline, 0, false},
	}
	for _, c := range cases {
		if got := pathway.BeforeOperation(c.anchor, c.days); got != c.want {
			t.Errorf("BeforeOperation(%s, %d) = %v, want %v", c.anchor, c.days, got, c.want)
		}
	}
}

// The switch (S61 answers 5): with care pathways off at the hospital, nothing but the
// questionnaires runs — no HQ step, no messages, no information and no tasks. The questionnaires
// keep following PROMs and the instrument's own opt-in, exactly as before, because S60 moved every
// PROMs plan onto a pathway.
func TestThePathwaySwitchHoldsBackEverythingButTheQuestionnaires(t *testing.T) {
	proms := settings.Values{"feature.proms": json.RawMessage("true"), "instrument.eq5d5l": json.RawMessage("true")}
	withPathways := settings.Values{"feature.proms": json.RawMessage("true"), "instrument.eq5d5l": json.RawMessage("true"),
		"feature.pathways": json.RawMessage("true")}
	steps := []pathway.Step{
		{ID: uuid.New(), Kind: pathway.Form, Anchor: pathway.Discharge, Days: 180, Window: 28, Instrument: "eq5d5l"},
		{ID: uuid.New(), Kind: pathway.Information, Anchor: pathway.Operation, Days: -7, Content: &video},
		{ID: uuid.New(), Kind: pathway.Task, Anchor: pathway.Discharge, Days: 2, Team: "nurse", Title: "Ring the patient"},
		{ID: uuid.New(), Kind: pathway.Message, Anchor: pathway.Operation, Days: -14, SMS: "Hi", Subject: "Hi", Email: "Hi"},
		{ID: uuid.New(), Kind: pathway.HQ, Anchor: pathway.Operation, Days: -42},
	}
	off := pathway.ForEpisode(steps, proms)
	if n := len(pathway.FormSteps(off)); n != 1 {
		t.Errorf("%d questionnaire steps with the pathway off, want 1", n)
	}
	for _, kind := range []string{pathway.Information, pathway.Task, pathway.Message, pathway.HQ} {
		if n := len(pathway.Allowed(off, kind)); n != 0 {
			t.Errorf("%d %s steps with the pathway off, want 0", n, kind)
		}
	}
	if _, ok := pathway.HQStep(off); ok {
		t.Error("an HQ step with the pathway off")
	}
	on := pathway.ForEpisode(steps, withPathways)
	for _, kind := range []string{pathway.Information, pathway.Task, pathway.Message, pathway.HQ} {
		if n := len(pathway.Allowed(on, kind)); n != 1 {
			t.Errorf("%d %s steps with the pathway on, want 1", n, kind)
		}
	}
	step, ok := pathway.HQStep(on)
	if !ok || step.Days != -42 {
		t.Errorf("the HQ step: %+v, %v", step, ok)
	}
	if !pathway.On(withPathways) || pathway.On(proms) {
		t.Error("On read the switch wrongly")
	}
}

// With care pathways on but PROMs off, the questionnaire steps are the only ones held back: the
// card then shows them as "not used here" (S61 answers 5).
func TestWithPathwaysOnAndPromsOffOnlyTheQuestionnairesAreHeldBack(t *testing.T) {
	v := settings.Values{"feature.pathways": json.RawMessage("true")}
	steps := []pathway.Step{
		{ID: uuid.New(), Kind: pathway.Form, Anchor: pathway.Discharge, Days: 180, Window: 28, Instrument: "eq5d5l"},
		{ID: uuid.New(), Kind: pathway.Message, Anchor: pathway.Operation, Days: -14, SMS: "Hi", Subject: "Hi", Email: "Hi"},
	}
	got := pathway.ForEpisode(steps, v)
	if !got[0].NotAllowed {
		t.Error("the questionnaire step should be held back with PROMs off")
	}
	if got[1].NotAllowed {
		t.Error("the message step should run with care pathways on")
	}
}

// The HQ step's day: at once when it has passed, waiting while the operation date isn't known.
func TestTheHQStepsDay(t *testing.T) {
	a := anchors()
	step := pathway.Step{Kind: pathway.HQ, Anchor: pathway.Operation, Days: -42}
	due, _, known := a.Dates(step, time.UTC)
	if !known {
		t.Fatal("the operation date is known")
	}
	if got := due.Format("2006-01-02 15:04"); got != "2027-01-18 09:00" {
		t.Errorf("due %s, want 2027-01-18 09:00", got)
	}
	none := pathway.Anchors{Listing: day("2027-01-05")}
	if _, _, known := none.Dates(step, time.UTC); known {
		t.Error("the HQ step should wait while the operation date isn't known")
	}
}

func TestStepWords(t *testing.T) {
	if got := pathway.KindWords(pathway.Message); got != "Message" {
		t.Errorf("%q", got)
	}
	if got := pathway.KindWords(pathway.HQ); got != "The HQ" {
		t.Errorf("%q", got)
	}
}
