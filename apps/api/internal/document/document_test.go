package document

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The shared cases (testdata/cases.json): packages/clinical's checkTemplate reads them too
// (documents.test.ts), so the browser and Go agree on what a template may hold.
func TestCheckAgreesWithTheBrowserOnTheSharedCases(t *testing.T) {
	b, err := os.ReadFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name   string
		Blocks json.RawMessage
		OK     bool `json:"ok"`
	}
	if err := json.Unmarshal(b, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 10 {
		t.Fatalf("%d cases", len(cases))
	}
	for _, c := range cases {
		if msg := Check(c.Blocks); (msg == "") != c.OK {
			t.Errorf("%s: Check = %q, want ok %v", c.Name, msg, c.OK)
		}
	}
}

func TestCheckSaysWhatIsWrongInPlainWords(t *testing.T) {
	for blocks, want := range map[string]string{
		`[]`:                                  "Add at least one block.",
		`"x"`:                                 "The template's blocks couldn't be read.",
		`[{"kind":"header"},{"kind":"logo"}]`: "Block 2: “logo” isn't a block a document can hold.",
		`[{"kind":"header","colour":"red"}]`:  "Block 1 (Header): “colour” isn't one of its options.",
		`[{"kind":"patientDetails","fields":[]}]`:                             "Block 1 (Patient details): choose at least one of “Fields”.",
		`[{"kind":"patientDetails","fields":["name","shoeSize"]}]`:            "Block 1 (Patient details): “shoeSize” isn't one of “Fields”.",
		`[{"kind":"patientDetails","fields":["name","name"]}]`:                "Block 1 (Patient details): “name” is in “Fields” twice.",
		`[{"kind":"questionSet","answers":"all"}]`:                            "Block 1 (Question Set summary): “all” isn't one of “Answers”.",
		`[{"kind":"questionSet","set":"` + strings.Repeat("é", 201) + `"}]`:   "Block 1 (Question Set summary): “Question Set” is too long (200 characters at most).",
		`[` + strings.Repeat(`{"kind":"header"},`, 40) + `{"kind":"header"}]`: "A template holds 40 blocks at most.",
	} {
		if got := Check(json.RawMessage(blocks)); got != want {
			t.Errorf("Check(%.60s) = %q, want %q", blocks, got, want)
		}
	}
	if got := Check(json.RawMessage(`[{"kind":"questionSet","set":"` + strings.Repeat("é", 200) + `"}]`)); got != "" {
		t.Errorf("200 characters: %q", got)
	}
}

// DOC-01's ten blocks (the sign-off one was removed on 21 Nov: the app records who did what), plus
// S59's PROMs block, which isn't in Preopsis's templates.
func TestTheListHoldsTheBlocks(t *testing.T) {
	if len(list.Blocks) != 11 || list.MaxBlocks != 40 {
		t.Errorf("%d blocks, at most %d", len(list.Blocks), list.MaxBlocks)
	}
	if msg := Check(json.RawMessage(`[{"kind":"proms"}]`)); msg != "" {
		t.Errorf("the PROMs block: %q", msg)
	}
	for _, d := range Defaults {
		if strings.Contains(string(d.Blocks), `"proms"`) {
			t.Errorf("%s holds the PROMs block, which is after the operation (S59 answers 5)", d.Name)
		}
	}
}

func TestThePlatformTemplatesPassTheCheck(t *testing.T) {
	if len(Defaults) != 3 || Defaults[0].Name != "Full POA" {
		t.Fatalf("defaults = %+v", Defaults)
	}
	for _, d := range Defaults {
		if msg := Check(d.Blocks); msg != "" {
			t.Errorf("%s: %s", d.Name, msg)
		}
		if msg := CheckName(d.Name); msg != "" {
			t.Errorf("%s: %s", d.Name, msg)
		}
	}
}

func TestCheckName(t *testing.T) {
	if CheckName("GP letter") != "" {
		t.Error("a plain name is refused")
	}
	if CheckName("") == "" || CheckName(strings.Repeat("x", MaxName+1)) == "" {
		t.Error("an empty or too-long name is allowed")
	}
}

// S55 answers 2: the POA Summary's Print opens Preopsis's "Full POA" until an admin chooses a
// hospital's default document.
func TestTheDefaultDocumentIsFullPOA(t *testing.T) {
	if DefaultName != "Full POA" {
		t.Errorf("DefaultName = %q", DefaultName)
	}
}
