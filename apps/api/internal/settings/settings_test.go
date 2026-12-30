package settings

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func raw(s string) json.RawMessage { return json.RawMessage(s) }

func TestEveryKeyHasAValidDefault(t *testing.T) {
	seen := map[string]bool{}
	for _, d := range Defs {
		if seen[d.Key] {
			t.Errorf("%s is defined twice", d.Key)
		}
		seen[d.Key] = true
		if d.Label == "" || d.Group == "" {
			t.Errorf("%s needs a label and a group", d.Key)
		}
		if _, msg := Validate(d.Key, d.Default); msg != "" {
			t.Errorf("%s: its default %s is refused: %s", d.Key, d.Default, msg)
		}
		if d.OptIn && d.Level != Hospital {
			t.Errorf("%s: opt-ins are set per hospital too (ORG-05)", d.Key)
		}
	}
	// ORG-04's list, by level.
	for _, k := range []string{"retentionYears", "observations.ranges", "observations.precedence"} {
		if d, ok := Lookup(k); !ok || d.Level != TrustOnly {
			t.Errorf("%s should be trust-only", k)
		}
	}
	for _, k := range []string{"feature.assessments", "feature.proms", "feature.files", "feature.observations",
		"instrument.eq5d5l", "instrument.oxfordHip", "instrument.oxfordKnee", "branding.logoUrl", "contact.phone",
		"contact.email", "defaultHq", "reminders.days", "reminders.notRespondingDay", "autoArchive.afterDischargeDays",
		"autoArchive.inactiveMonths", "whatHappensNext", "templates.inviteSms", "templates.inviteEmail",
		"templates.reminderSms", "templates.reminderEmail",
		// S21: the worklist's days, and each status message's switch and template (answers 3, 4).
		"worklists.soonDays", "statusMessages.readyForAdmissionSms", "statusMessages.readyForAdmissionEmail",
		"statusMessages.cancelledSms", "statusMessages.cancelledEmail", "templates.readyForAdmissionSms",
		"templates.readyForAdmissionEmail", "templates.cancelledSms", "templates.cancelledEmail",
		// S51: the "file shared" message's switches and templates.
		"fileMessages.sharedSms", "fileMessages.sharedEmail", "templates.fileSharedSms", "templates.fileSharedEmail",
		// S58: the PROMs follow-up messages' templates (question 3).
		"templates.promsDueSms", "templates.promsDueEmail", "templates.promsReminderSms", "templates.promsReminderEmail"} {
		if d, ok := Lookup(k); !ok || d.Level != Hospital {
			t.Errorf("%s should be a setting a hospital can override", k)
		}
	}
}

func TestEffective(t *testing.T) {
	platform := Platform()
	t.Run("nothing set: the platform defaults", func(t *testing.T) {
		got := Effective(platform, nil, nil)
		if string(got["retentionYears"]) != "8" || string(got["reminders.days"]) != "[2,5]" || string(got["feature.proms"]) != "false" {
			t.Errorf("got %v", got)
		}
		if len(got) != len(Defs) {
			t.Errorf("every key should have a value: got %d of %d", len(got), len(Defs))
		}
	})
	t.Run("the trust's value beats the default", func(t *testing.T) {
		got := Effective(platform, Values{"retentionYears": raw("10"), "contact.phone": raw(`"0100"`)}, nil)
		if string(got["retentionYears"]) != "10" || string(got["contact.phone"]) != `"0100"` {
			t.Errorf("got %v", got)
		}
	})
	t.Run("a hospital overrides only what it may", func(t *testing.T) {
		org := Values{"retentionYears": raw("10"), "contact.phone": raw(`"0100"`)}
		hosp := Values{"retentionYears": raw("2"), "contact.phone": raw(`"0200"`)}
		got := Effective(platform, org, hosp)
		if string(got["retentionYears"]) != "10" {
			t.Errorf("trust-only settings must come from the trust: %v", got)
		}
		if string(got["contact.phone"]) != `"0200"` {
			t.Errorf("the hospital's phone should win: %v", got)
		}
	})
	t.Run("a hospital that sets nothing follows the trust", func(t *testing.T) {
		got := Effective(platform, Values{"contact.email": raw(`"a@t.example"`)}, Values{})
		if string(got["contact.email"]) != `"a@t.example"` {
			t.Errorf("got %v", got)
		}
	})
	t.Run("opt-in inheritance (ORG-05): trust off with a hospital on, and the reverse", func(t *testing.T) {
		got := Effective(platform, Values{"feature.proms": raw("false")}, Values{"feature.proms": raw("true")})
		if string(got["feature.proms"]) != "true" {
			t.Errorf("hospital on should win over trust off: %v", got["feature.proms"])
		}
		got = Effective(platform, Values{"instrument.eq5d5l": raw("true")}, Values{"instrument.eq5d5l": raw("false")})
		if string(got["instrument.eq5d5l"]) != "false" {
			t.Errorf("hospital off should win over trust on: %v", got["instrument.eq5d5l"])
		}
		got = Effective(platform, Values{"instrument.eq5d5l": raw("true")}, Values{})
		if string(got["instrument.eq5d5l"]) != "true" {
			t.Errorf("a hospital that follows the trust should get its on: %v", got["instrument.eq5d5l"])
		}
	})
	t.Run("unknown keys are ignored", func(t *testing.T) {
		got := Effective(platform, Values{"nope": raw("1")}, Values{"nope2": raw("1")})
		if _, ok := got["nope"]; ok {
			t.Errorf("got %v", got)
		}
		if _, ok := got["nope2"]; ok {
			t.Errorf("got %v", got)
		}
	})
	t.Run("the platform defaults are a parameter", func(t *testing.T) {
		p := Platform()
		p["retentionYears"] = raw("9")
		if got := Effective(p, nil, nil); string(got["retentionYears"]) != "9" {
			t.Errorf("got %v", got["retentionYears"])
		}
	})
}

func TestValidate(t *testing.T) {
	ok := []struct{ key, in, want string }{
		{"retentionYears", "8", "8"},
		{"feature.proms", "false", "false"},
		{"branding.logoUrl", `" https://cdn.example/logo.png "`, `"https://cdn.example/logo.png"`},
		{"branding.logoUrl", `""`, `""`},
		{"contact.phone", `" 0100 000 0000 "`, `"0100 000 0000"`},
		{"contact.email", `" POA@Hospital.Example "`, `"poa@hospital.example"`},
		{"contact.email", `""`, `""`},
		{"defaultHq", `""`, `""`},
		{"defaultHq", `"6f1c2c1e-1111-4a6b-9c1d-000000000001"`, `"6f1c2c1e-1111-4a6b-9c1d-000000000001"`},
		// S55: the default document; "" is Preopsis's Full POA. Which templates it may name is the route's check.
		{"documents.default", `""`, `""`},
		{"documents.default", `" 6f1c2c1e-1111-4a6b-9c1d-000000000002 "`, `"6f1c2c1e-1111-4a6b-9c1d-000000000002"`},
		{"reminders.days", "[5, 2]", "[2,5]"},
		{"reminders.days", "[]", "[]"},
		{"reminders.notRespondingDay", "7", "7"},
		{"autoArchive.afterDischargeDays", "30", "30"},
		{"autoArchive.inactiveMonths", "6", "6"},
		{"whatHappensNext", `"  Thanks.  "`, `"Thanks."`},
		{"templates.inviteSms", `"Hi {{firstName}}, {{hospital}}: {{link}}"`, `"Hi {{firstName}}, {{hospital}}: {{link}}"`},
		// S21: a status message needn't hold {{link}} (answers 4), but may.
		{"worklists.soonDays", "14", "14"},
		{"statusMessages.cancelledSms", "true", "true"},
		{"templates.readyForAdmissionSms", `" Hi {{firstName}}, {{hospital}} is ready for you. "`, `"Hi {{firstName}}, {{hospital}} is ready for you."`},
		{"templates.cancelledEmail", `"Sign in: {{link}}"`, `"Sign in: {{link}}"`},
	}
	for _, c := range ok {
		got, msg := Validate(c.key, raw(c.in))
		if msg != "" || string(got) != c.want {
			t.Errorf("Validate(%s, %s) = %s, %q; want %s", c.key, c.in, got, msg, c.want)
		}
	}
	bad := []struct{ key, in string }{
		{"nope", "1"},
		{"retentionYears", "0"},
		{"retentionYears", "101"},
		{"retentionYears", "2.5"},
		{"retentionYears", `"8"`},
		{"crossTrustPrefill", "true"}, // S27: removed (another trust's answers are always copied)
		{"feature.proms", "1"},
		{"branding.logoUrl", `"javascript:alert(1)"`},
		{"branding.logoUrl", `"logo.png"`},
		{"branding.logoUrl", `"https://` + strings.Repeat("a", 2000) + `"`},
		{"contact.phone", `"call us"`},
		{"documents.default", `"Full POA"`},
		{"documents.default", "7"},
		{"contact.phone", "123"},
		{"contact.email", `"not-an-email"`},
		{"defaultHq", `"not-a-uuid"`},
		{"reminders.days", "[0]"},
		{"reminders.days", "[61]"},
		{"reminders.days", "[2, 2]"},
		{"reminders.days", "[1,2,3,4,5,6]"},
		{"reminders.days", `"2,5"`},
		{"reminders.notRespondingDay", "0"},
		{"autoArchive.afterDischargeDays", "366"},
		{"autoArchive.inactiveMonths", "0"},
		{"whatHappensNext", `"` + strings.Repeat("a", 2001) + `"`},
		{"whatHappensNext", "null"},
		{"templates.inviteSms", `"Hi {{firstName}}"`},            // no link
		{"templates.inviteSms", `"Hi {{name}} {{link}}"`},        // unknown placeholder
		{"templates.reminderEmail", `""`},                        // empty
		{"templates.reminderEmail", `"{{link}} {{ hospital }}"`}, // a placeholder written oddly
		{"templates.reminderSms", `"Hi {{firstName}}"`},          // invites and reminders still need {{link}}
		{"templates.inviteEmail", `"Hi {{firstName}}"`},
		{"templates.readyForAdmissionSms", `""`},    // empty
		{"templates.cancelledSms", `"Hi {{name}}"`}, // unknown placeholder
		{"templates.cancelledSms", `"` + strings.Repeat("a", 601) + `"`},
		{"autoArchive.afterDischargeDays", "7.5"}, // S22 test report 2: a decimal is refused, not rounded
		{"worklists.soonDays", "0"},
		{"worklists.soonDays", "366"},
		{"statusMessages.readyForAdmissionEmail", `"on"`},
	}
	for _, c := range bad {
		if got, msg := Validate(c.key, raw(c.in)); msg == "" {
			t.Errorf("Validate(%s, %s) = %s; want a refusal", c.key, c.in, got)
		}
	}
}

// Each status message is off by default (S21 answers 4), and its help says {{link}} is optional.
func TestStatusMessagesAreOffByDefault(t *testing.T) {
	for _, stem := range []string{"readyForAdmission", "cancelled"} {
		for _, ch := range []string{"Sms", "Email"} {
			sw, ok := Lookup("statusMessages." + stem + ch)
			if !ok || sw.Kind != Bool || string(sw.Default) != "false" {
				t.Errorf("statusMessages.%s%s = %+v, want a switch, off by default", stem, ch, sw)
			}
			tmpl, ok := Lookup("templates." + stem + ch)
			if !ok || tmpl.Kind != Template || !strings.Contains(tmpl.Help, "optional") || tmpl.Group != sw.Group {
				t.Errorf("templates.%s%s = %+v, want a template beside its switch, with {{link}} optional", stem, ch, tmpl)
			}
		}
	}
	// S27 (pending.md, S21): Cancel is allowed from any status, so the default wording doesn't
	// assume a questionnaire still to fill in.
	for _, ch := range []string{"Sms", "Email"} {
		d, _ := Lookup("templates.cancelled" + ch)
		if s := string(d.Default); !strings.Contains(s, "has cancelled your pre-operative assessment") || strings.Contains(s, "fill it in") || strings.Contains(s, "questionnaire") {
			t.Errorf("templates.cancelled%s default %s, want neutral wording", ch, s)
		}
	}
	if d, _ := Lookup("worklists.soonDays"); string(d.Default) != "14" {
		t.Errorf("worklists.soonDays defaults to %s, want 14 (S21 answers 3)", d.Default)
	}
}

// The "file shared" message (S51 answers 1, FIL-01): on for every hospital by default, by text and
// by email, each template beside its switch and right after the status messages. The link (the
// sign-in page) is required, and the file can't be named: no placeholder says what it is.
func TestFileSharedMessage(t *testing.T) {
	status, _ := Lookup("templates.cancelledEmail")
	vars := map[string]string{"firstName": "Sam", "hospital": "Hospital A1", "link": "https://app.example/signin"}
	for _, ch := range []string{"Sms", "Email"} {
		sw, ok := Lookup("fileMessages.shared" + ch)
		if !ok || sw.Kind != Bool || string(sw.Default) != "true" || sw.Level != Hospital || sw.OptIn {
			t.Errorf("fileMessages.shared%s = %+v, want a hospital switch, on by default", ch, sw)
		}
		tmpl, ok := Lookup("templates.fileShared" + ch)
		if !ok || tmpl.Kind != Template || tmpl.LinkOptional || tmpl.Group != sw.Group || sw.Group == status.Group {
			t.Errorf("templates.fileShared%s = %+v, want a template needing {{link}}, beside its switch, in its own group", ch, tmpl)
		}
		got, err := Fill(Platform(), "templates.fileShared"+ch, vars)
		if err != nil || !strings.Contains(got, "Hello Sam") || !strings.Contains(got, "Hospital A1 has shared a document with you") ||
			!strings.Contains(got, "https://app.example/signin") {
			t.Errorf("templates.fileShared%s filled = %q, %v", ch, got, err)
		}
		if _, msg := Validate("templates.fileShared"+ch, raw(`"{{hospital}} has shared {{fileName}}: {{link}}"`)); msg == "" {
			t.Errorf("templates.fileShared%s took a placeholder for the file's name", ch)
		}
		// Without {{link}}: refused, saying why in this message's terms (S51 test report 1, note 1).
		if _, msg := Validate("templates.fileShared"+ch, raw(`"{{hospital}} has shared a document."`)); !strings.HasSuffix(msg,
			"the message must include {{link}}, so the patient can sign in to see the document.") {
			t.Errorf("templates.fileShared%s without {{link}}: %q", ch, msg)
		}
	}
	// An invite's wording is unchanged.
	if _, msg := Validate("templates.inviteSms", raw(`"Hello {{firstName}}"`)); !strings.HasSuffix(msg, "so the patient can open their questionnaire.") {
		t.Errorf("templates.inviteSms without {{link}}: %q", msg)
	}
	// Right after the status messages, so the Settings page shows them side by side.
	i := slices.IndexFunc(Defs, func(d Def) bool { return d.Key == "templates.cancelledEmail" })
	if i < 0 || i+1 >= len(Defs) || Defs[i+1].Key != "fileMessages.sharedSms" {
		t.Error("the file message's settings should follow the status messages'")
	}
}

// The PROMs follow-up messages (S58 question 3, PRM-03): a "follow-up due" and a "follow-up
// reminder", each by text and by email, editable per hospital. They always go (the patient opts
// out instead, PRM-04), so they have no switch. Each must hold {{link}}, the sign-in page, and
// none of them can name the procedure or the instrument: there's no placeholder for either, and
// the defaults say how to stop (question 4).
func TestPromsFollowupMessages(t *testing.T) {
	file, _ := Lookup("templates.fileSharedEmail")
	vars := map[string]string{"firstName": "Sam", "hospital": "Hospital A1", "link": "https://app.example/signin"}
	for _, key := range []string{"templates.promsDueSms", "templates.promsDueEmail", "templates.promsReminderSms", "templates.promsReminderEmail"} {
		d, ok := Lookup(key)
		if !ok || d.Kind != Template || d.LinkOptional || d.Level != Hospital || d.OptIn {
			t.Errorf("%s = %+v, want a hospital template needing {{link}}", key, d)
		}
		if d.Group == file.Group || d.Group == "" {
			t.Errorf("%s group = %q, want its own", key, d.Group)
		}
		got, err := Fill(Platform(), key, vars)
		if err != nil || !strings.Contains(got, "Hello Sam") || !strings.Contains(got, "Hospital A1") ||
			!strings.Contains(got, "https://app.example/signin") {
			t.Errorf("%s filled = %q, %v", key, got, err)
		}
		// Every message says how to stop them (question 4).
		if !strings.Contains(strings.ToLower(got), "stop") {
			t.Errorf("%s filled = %q, want it to say how to stop these questionnaires", key, got)
		}
		// It never names the procedure or the instrument.
		for _, bad := range []string{"hip", "knee", "EQ-5D", "Oxford"} {
			if strings.Contains(got, bad) {
				t.Errorf("%s names %q", key, bad)
			}
		}
		if _, msg := Validate(key, raw(`"{{hospital}}: your {{procedure}} questions: {{link}}"`)); msg == "" {
			t.Errorf("%s took a placeholder for the procedure", key)
		}
		if _, msg := Validate(key, raw(`"{{hospital}} would like to know how you are."`)); !strings.HasSuffix(msg,
			"the message must include {{link}}, so the patient can sign in to answer the questions.") {
			t.Errorf("%s without {{link}}: %q", key, msg)
		}
	}
	// The reminder's wording is a reminder's, and it differs from the first message.
	due, _ := Fill(Platform(), "templates.promsDueSms", vars)
	again, _ := Fill(Platform(), "templates.promsReminderSms", vars)
	if due == again || !strings.Contains(strings.ToLower(again), "reminder") {
		t.Errorf("the reminder text %q should differ from the first %q and read as a reminder", again, due)
	}
	// After the file message, so the Settings page keeps the patient messages together.
	i := slices.IndexFunc(Defs, func(d Def) bool { return d.Key == "templates.fileSharedEmail" })
	if i < 0 || i+1 >= len(Defs) || Defs[i+1].Key != "templates.promsDueSms" {
		t.Error("the PROMs follow-up templates should follow the file message's")
	}
}

func TestOptInKeys(t *testing.T) {
	for _, d := range Defs {
		want := strings.HasPrefix(d.Key, "feature.") || strings.HasPrefix(d.Key, "instrument.") || strings.HasPrefix(d.Key, "licence.")
		if d.OptIn != want {
			t.Errorf("%s: OptIn = %v", d.Key, d.OptIn)
		}
	}
	if !IsOptIn("feature.proms") || IsOptIn("contact.phone") || IsOptIn("nope") {
		t.Error("IsOptIn is wrong")
	}
}

func TestDecodeAndApply(t *testing.T) {
	v, err := Decode(raw(`{"reminders.days": [1, 5], "nope": 1, "contact.phone": "0100"}`))
	if err != nil || len(v) != 2 || string(v["reminders.days"]) != "[1,5]" || string(v["contact.phone"]) != `"0100"` {
		t.Fatalf("Decode = %v, %v", v, err)
	}
	if _, err := Decode(raw(`[]`)); err == nil {
		t.Error("an array isn't settings")
	}
	got := Apply(v, map[string]json.RawMessage{"contact.phone": nil, "retentionYears": raw("9")})
	if len(got) != 2 || string(got["retentionYears"]) != "9" || got["contact.phone"] != nil {
		t.Errorf("Apply = %v", got)
	}
	if len(v) != 2 || string(v["contact.phone"]) != `"0100"` {
		t.Error("Apply changed what it was given")
	}
}

func TestFill(t *testing.T) {
	vars := map[string]string{"firstName": "Sam", "hospital": "St Mary's Hospital", "link": "https://app.example/i/tok"}
	t.Run("the default invite text follows PAT-03's wording", func(t *testing.T) {
		v := Effective(Platform(), nil, nil)
		got, err := Fill(v, "templates.inviteSms", vars)
		want := "St Mary's Hospital: please complete your pre-op health questionnaire: https://app.example/i/tok"
		if err != nil || got != want {
			t.Fatalf("got %q, %v; want %q", got, err, want)
		}
	})
	t.Run("a hospital's own template, every placeholder filled once each", func(t *testing.T) {
		v := Values{"templates.inviteEmail": raw(`"Hi {{firstName}} from {{hospital}}: {{link}} ({{link}})"`)}
		got, err := Fill(v, "templates.inviteEmail", vars)
		if err != nil || got != "Hi Sam from St Mary's Hospital: https://app.example/i/tok (https://app.example/i/tok)" {
			t.Fatalf("got %q, %v", got, err)
		}
	})
	t.Run("a value can't add a placeholder of its own", func(t *testing.T) {
		v := Values{"templates.inviteSms": raw(`"{{firstName}}: {{link}}"`)}
		got, _ := Fill(v, "templates.inviteSms", map[string]string{"firstName": "{{link}}", "link": "L"})
		if got != "{{link}}: L" {
			t.Fatalf("got %q", got)
		}
	})
	t.Run("a missing or broken template is an error, not an empty message", func(t *testing.T) {
		if _, err := Fill(Values{}, "templates.inviteSms", vars); err == nil {
			t.Error("missing: no error")
		}
		if _, err := Fill(Values{"templates.inviteSms": raw(`42`)}, "templates.inviteSms", vars); err == nil {
			t.Error("not a string: no error")
		}
	})
}

func TestGet(t *testing.T) {
	v := Platform()
	var days []int
	if err := Get(v, "reminders.days", &days); err != nil || len(days) != 2 || days[0] != 2 || days[1] != 5 {
		t.Errorf("reminders.days = %v, %v", days, err)
	}
	var n int
	if err := Get(v, "reminders.notRespondingDay", &n); err != nil || n != 7 {
		t.Errorf("reminders.notRespondingDay = %v, %v", n, err)
	}
	if err := Get(Values{"reminders.days": raw(`"2,5"`)}, "reminders.days", &days); err == nil {
		t.Error("a string read as a day list")
	}
	if err := Get(Values{}, "reminders.days", &days); err == nil {
		t.Error("a missing value read")
	}
}

// The observations' ranges (S46 answers 1): the platform's by default, a trust's own if its admins
// set them, always within the rules no trust can change (internal/observation's CheckRanges).
func TestObservationRanges(t *testing.T) {
	d, ok := Lookup("observations.ranges")
	if !ok || d.Kind != ObsRanges || d.OptIn {
		t.Fatalf("observations.ranges = %+v, want a trust setting of kind %q", d, ObsRanges)
	}
	if d.Measures == nil {
		t.Error("the editor needs the measures (labels, units, decimals) with the definition")
	}
	for _, c := range []struct {
		name, in string
		want     string // "" or part of the refusal
	}{
		{"one measure", `{"heartRate": {"softMin": 50, "softMax": 110, "hardMin": 25, "hardMax": 250}}`, ""},
		{"none: the platform's", `{}`, ""},
		{"not an object", `[1]`, "Clinical record ranges"},
		// A missing or non-number limit names its measurement (S46 test report 2).
		{"a missing limit", `{"heartRate": {"softMin": 50, "softMax": 110, "hardMin": 25}}`, "Heart rate: give all four limits as numbers."},
		{"text for a number", `{"heartRate": {"softMin": "50", "softMax": 110, "hardMin": 25, "hardMax": 250}}`, "Heart rate: give all four limits as numbers."},
		{"an empty box", `{"heartRate": {"softMin": 50, "softMax": 110, "hardMin": 25, "hardMax": 250}, "weight": {"softMin": "", "softMax": 200, "hardMin": 1, "hardMax": 400}}`, "Weight: give all four limits as numbers."},
		{"null", `{"spo2": {"softMin": null, "softMax": 100, "hardMin": 50, "hardMax": 100}}`, "SpO₂: give all four limits as numbers."},
		{"an unknown field", `{"heartRate": {"softMin": 50, "softMax": 110, "hardMin": 25, "hardMax": 250, "x": 1}}`, "Heart rate: give all four limits as numbers."},
		{"a fixed rule", `{"heartRate": {"softMin": 50, "softMax": 110, "hardMin": -1, "hardMax": 250}}`, "below 0"},
		{"an unknown measure", `{"pulse": {"softMin": 50, "softMax": 110, "hardMin": 25, "hardMax": 250}}`, "isn't a measurement"},
		// S73 answers 2: a line with a usual range per sex takes six limits, not four.
		{"a line by sex", `{"haemoglobin": {"maleMin": 130, "maleMax": 170, "femaleMin": 120, "femaleMax": 150, "hardMin": 20, "hardMax": 250}}`, ""},
		{"a line by sex, with the usual range it works out", `{"haemoglobin": {"softMin": 120, "softMax": 170, "maleMin": 130, "maleMax": 170, "femaleMin": 120, "femaleMax": 150, "hardMin": 20, "hardMax": 250}}`, ""},
		{"a band missing", `{"haemoglobin": {"maleMin": 130, "maleMax": 170, "femaleMin": 120, "hardMin": 20, "hardMax": 250}}`, "Haemoglobin: give its six limits as numbers."},
		{"one range for everyone on a line by sex", `{"haemoglobin": {"softMin": 120, "softMax": 170, "hardMin": 20, "hardMax": 250}}`, "Haemoglobin: give its six limits as numbers."},
		{"bands on a line that has one range for everyone", `{"weight": {"softMin": 35, "softMax": 200, "hardMin": 1, "hardMax": 400, "maleMin": 40, "maleMax": 90, "femaleMin": 35, "femaleMax": 80}}`, "Weight: give all four limits as numbers."},
		{"a band outside the hard limits", `{"haemoglobin": {"maleMin": 130, "maleMax": 900, "femaleMin": 120, "femaleMax": 150, "hardMin": 20, "hardMax": 250}}`, "lowest first"},
	} {
		v, msg := Validate("observations.ranges", raw(c.in))
		if (c.want == "") != (msg == "") || !strings.Contains(msg, c.want) {
			t.Errorf("%s: %q, want %q", c.name, msg, c.want)
		}
		if c.want == "" && v == nil {
			t.Errorf("%s: no stored value", c.name)
		}
	}
	var got map[string]map[string]float64
	if err := Get(Effective(Platform(), Values{"observations.ranges": raw(`{"heartRate": {"softMin": 50, "softMax": 110, "hardMin": 25, "hardMax": 250}}`)}, nil), "observations.ranges", &got); err != nil {
		t.Fatal(err)
	}
	if got["heartRate"]["hardMax"] != 250 {
		t.Errorf("the trust's value: %v", got)
	}
}

// OBS-04 (S47 answers 3): whether a score uses the hospital's measurement first; on by default.
func TestObservationsPrecedence(t *testing.T) {
	d, ok := Lookup("observations.precedence")
	if !ok || d.Kind != Bool || d.OptIn || string(d.Default) != "true" {
		t.Fatalf("observations.precedence = %+v, want a trust Bool on by default", d)
	}
	var on bool
	if err := Get(Effective(Platform(), Values{"observations.precedence": raw(`false`)}, nil), "observations.precedence", &on); err != nil || on {
		t.Errorf("the trust's value: %v, %v", on, err)
	}
}

// S55 answers 2: the POA Summary's Print opens the hospital's default document, which each
// hospital may choose; nothing set is Preopsis's default document. The help says so without naming
// it: a platform admin may rename it, and the box itself names the one used (test report 4, X-1).
func TestDefaultDocumentSetting(t *testing.T) {
	d, ok := Lookup("documents.default")
	if !ok || d.Kind != DocumentTemplate || d.Level != Hospital || d.OptIn || string(d.Default) != `""` {
		t.Fatalf("documents.default = %+v, %v", d, ok)
	}
	if !strings.Contains(d.Help, "Preopsis's default document") || strings.Contains(d.Help, "Full POA") {
		t.Errorf("help %q should say nothing chosen is Preopsis's default document, without naming it", d.Help)
	}
}

// S56 answers 4 (PRM-08): beside each licensed instrument's opt-in, who holds its licence and until
// when, set by the platform admin like the opt-in, for the trust or a hospital.
func TestLicenceNotes(t *testing.T) {
	for _, instrument := range []string{"instrument.eq5d5l", "instrument.oxfordHip", "instrument.oxfordKnee"} {
		key := LicenceKey(instrument)
		d, ok := Lookup(key)
		if !ok || d.Kind != Licence || !d.OptIn || d.Level != Hospital || d.For != instrument {
			t.Errorf("%s = %+v, %v", key, d, ok)
		}
	}
	if LicenceKey("feature.proms") != "" {
		t.Error("only an instrument has a licence")
	}
	ok := []struct{ in, want string }{
		{`{"holder": "  Trust A NHS  ", "until": "2027-03-31"}`, `{"holder":"Trust A NHS","until":"2027-03-31"}`},
		{`{"holder": "Trust A", "until": ""}`, `{"holder":"Trust A","until":""}`},
		{`{"holder": "", "until": "2027-03-31"}`, `{"holder":"","until":"2027-03-31"}`},
		{`{"holder": "", "until": ""}`, `{"holder":"","until":""}`},
	}
	for _, c := range ok {
		got, msg := Validate("licence.eq5d5l", raw(c.in))
		if msg != "" || string(got) != c.want {
			t.Errorf("%s: got %s, %q; want %s", c.in, got, msg, c.want)
		}
	}
	for _, bad := range []string{
		`{"holder": "A", "until": "31/03/2027"}`, `{"holder": "A", "until": "2027-02-30"}`, `{"holder": 1, "until": ""}`,
		`{"holder": "A"}`, `{"holder": "A", "until": "", "extra": 1}`, `"Trust A"`, `null`,
		`{"holder": "` + strings.Repeat("x", 201) + `", "until": ""}`,
	} {
		if _, msg := Validate("licence.eq5d5l", raw(bad)); msg == "" {
			t.Errorf("%s should be refused", bad)
		}
	}
}

func TestLicenceExpired(t *testing.T) {
	l := LicenceNote{Holder: "Trust A", Until: "2027-03-31"}
	if l.Expired("2027-03-31") || !l.Expired("2027-04-01") || l.Expired("2026-11-28") {
		t.Error("a licence is good to the end of its day")
	}
	if (LicenceNote{Holder: "Trust A"}).Expired("2099-01-01") {
		t.Error("no date: never expired")
	}
	got, ok := LicenceOf(Values{"licence.eq5d5l": raw(`{"holder":"Trust A","until":"2027-03-31"}`)}, "licence.eq5d5l")
	if !ok || got != l {
		t.Errorf("LicenceOf = %+v, %v", got, ok)
	}
	if _, ok := LicenceOf(Values{"licence.eq5d5l": raw(`{"holder":"","until":""}`)}, "licence.eq5d5l"); ok {
		t.Error("an empty note is no note")
	}
}

// S59 (PRM-05, answers 1 and 2): the thresholds' shape, and the review team's choice.

func TestPromsThresholdsCheckOnlyTheShapeHere(t *testing.T) {
	// Each instrument's limits are internal/proms's (CheckThresholds), because that package reads
	// this one; here only "is it an object" is checked, so the route's refusal names the instrument.
	for _, in := range []string{`{}`, `{"oxfordhip":8}`, `{"oxfordhip":"8"}`, `{"shoeSize":9}`} {
		if got, msg := Validate("proms.thresholds", raw(in)); msg != "" || string(got) == "" {
			t.Errorf("%s: got %s, %q", in, got, msg)
		}
	}
	for _, bad := range []string{`[]`, `"x"`, `8`, `null`} {
		if _, msg := Validate("proms.thresholds", raw(bad)); msg != "Much worse than baseline: give a number for each instrument." {
			t.Errorf("%s: %q", bad, msg)
		}
	}
	d, _ := Lookup("proms.thresholds")
	if d.Level != TrustOnly || d.Kind != PromsThresholds || string(d.Default) != "{}" {
		t.Errorf("the thresholds are the trust's, and an instrument not named keeps the platform's: %+v", d)
	}
}

func TestReviewTeamIsOneOfTheThreeTeams(t *testing.T) {
	d, _ := Lookup("proms.reviewTeam")
	if d.Level != Hospital || d.Kind != Team || string(d.Default) != `"nurse"` {
		t.Errorf("each hospital chooses its review team, nurse by default: %+v", d)
	}
	if len(d.Choices) != 3 || d.Choices[0] != (Choice{Value: "nurse", Label: "Nurse"}) {
		t.Errorf("the editor is given the three teams: %+v", d.Choices)
	}
	for _, in := range []string{"nurse", "anaesthetist", "admin"} {
		if got, msg := Validate("proms.reviewTeam", raw(`"`+in+`"`)); msg != "" || string(got) != `"`+in+`"` {
			t.Errorf("%s: got %s, %q", in, got, msg)
		}
	}
	for _, bad := range []string{`"porters"`, `""`, `"Nurse"`, `1`, `null`} {
		if _, msg := Validate("proms.reviewTeam", raw(bad)); msg == "" {
			t.Errorf("%s should be refused", bad)
		}
	}
	if _, msg := Validate("proms.reviewTeam", raw(`"porters"`)); msg != "PROMs review team: choose the team: Nurse, Anaesthetist, Admin." {
		t.Errorf("the refusal names the teams: %q", msg)
	}
}

// S64 test report 1, F1: the help text sat right above the new "See what's due for deletion" link
// and still described the pre-S64 rule — "from the end of an episode", and a confirmation step
// that doesn't exist (Rahul, 24 Dec: no one approves each deletion).
func TestRetentionYearsHelpSaysTheS64Rule(t *testing.T) {
	d, ok := Lookup("retentionYears")
	if !ok {
		t.Fatal("retentionYears is missing")
	}
	if !strings.Contains(d.Help, "archived") {
		t.Errorf("the years are counted from the day the episode was archived: %q", d.Help)
	}
	if !strings.Contains(d.Help, "automatically") {
		t.Errorf("the deletion is automatic, and the help should say so: %q", d.Help)
	}
	for _, wrong := range []string{"from the end of an episode", "confirms it"} {
		if strings.Contains(d.Help, wrong) {
			t.Errorf("the help still says %q: %q", wrong, d.Help)
		}
	}
}
