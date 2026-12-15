package pathway_test

import (
	"encoding/json"
	"fmt"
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
		{"an unknown kind", `[{"kind":"message","anchor":"listing","days":1}]`, "Pathway, step 1: choose a questionnaire, information or a task."},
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
	off := pathway.ForEpisode(steps, settings.Values{})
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
