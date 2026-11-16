package chapter

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"
)

const withFiles = `{
  "pages": [{
    "name": "p_1",
    "elements": [
      {"type": "file", "name": "q_photo", "title": "A photo of your wound"},
      {"type": "radiogroup", "name": "q_smokes", "title": "Do you smoke?"},
      {"type": "panel", "name": "g_1", "elements": [
        {"type": "file", "name": "q_letter", "title": {"default": "Your letter", "de": "Ihr Brief"}}
      ]},
      {"type": "paneldynamic", "name": "q_ops", "title": "Operations", "templateElements": [
        {"type": "file", "name": "q_op_note", "title": "The discharge note"}
      ]},
      {"type": "file", "name": "q_nurse", "title": "For nurses", "clinicianOnly": true}
    ]
  }]
}`

// FileQuestions finds every file question, at any depth (S52), with its title.
func TestFileQuestions(t *testing.T) {
	got, err := FileQuestions(json.RawMessage(withFiles))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"q_photo": "A photo of your wound", "q_letter": "Your letter", "q_op_note": "The discharge note", "q_nurse": "For nurses"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FileQuestions = %v, want %v", got, want)
	}
	if _, err := FileQuestions(json.RawMessage(`[`)); !errors.Is(err, ErrBadContent) {
		t.Errorf("bad JSON: %v", err)
	}
	none, _ := FileQuestions(json.RawMessage(videos))
	if len(none) != 0 {
		t.Errorf("no file questions: %v", none)
	}
}

func raw(m map[string]string) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	for k, v := range m {
		out[k] = json.RawMessage(v)
	}
	return out
}

// FileRefs reads the files an answer names (S52): a file question's answer is a list of {fileId,
// name}; a repeating group's file answers are found anywhere by their fileId. Anything else is refused.
func TestFileRefs(t *testing.T) {
	qs, _ := FileQuestions(json.RawMessage(withFiles))
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	good := raw(map[string]string{
		"q_photo":  `[{"fileId": "` + a.String() + `", "name": "IMG_1.jpg"}, {"fileId": "` + b.String() + `", "name": "IMG_2.jpg"}]`,
		"q_smokes": `"o_yes"`,
		"q_letter": `[]`,
		"q_ops":    `[{"q_op_note": [{"fileId": "` + c.String() + `", "name": "Note.pdf"}]}, {}]`,
	})
	got, err := FileRefs(good, qs)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[uuid.UUID]FileRef{}
	for _, r := range got {
		ids[r.ID] = r
	}
	if len(got) != 3 || ids[a] != (FileRef{ID: a, Name: "IMG_1.jpg", Question: "q_photo"}) || ids[b].Name != "IMG_2.jpg" ||
		ids[c] != (FileRef{ID: c, Name: "Note.pdf", Question: "q_op_note"}) {
		t.Errorf("FileRefs = %+v", got)
	}
	if got, err := FileRefs(raw(map[string]string{"q_photo": `null`, "q_smokes": `"o_no"`}), qs); err != nil || len(got) != 0 {
		t.Errorf("no files: %v %v", got, err)
	}

	for name, data := range map[string]map[string]string{
		"the old base64 answer":      {"q_photo": `[{"name": "IMG.jpg", "type": "image/jpeg", "content": "data:image/jpeg;base64,AAAA"}]`},
		"a file id that isn't one":   {"q_photo": `[{"fileId": "abc", "name": "IMG.jpg"}]`},
		"no name":                    {"q_photo": `[{"fileId": "` + a.String() + `"}]`},
		"an empty name":              {"q_photo": `[{"fileId": "` + a.String() + `", "name": " "}]`},
		"a long name":                {"q_photo": `[{"fileId": "` + a.String() + `", "name": "` + long + `"}]`},
		"something more":             {"q_photo": `[{"fileId": "` + a.String() + `", "name": "IMG.jpg", "content": "AAAA"}]`},
		"not a list":                 {"q_photo": `{"fileId": "` + a.String() + `", "name": "IMG.jpg"}`},
		"text":                       {"q_photo": `"IMG.jpg"`},
		"a nested one with more":     {"q_ops": `[{"q_op_note": [{"fileId": "` + c.String() + `", "name": "Note.pdf", "type": "x"}]}]`},
		"a nested old base64 answer": {"q_ops": `[{"q_op_note": [{"name": "Note.pdf", "content": "data:application/pdf;base64,AAAA"}]}]`},
		"the same file twice":        {"q_photo": `[{"fileId": "` + a.String() + `", "name": "IMG.jpg"}]`, "q_letter": `[{"fileId": "` + a.String() + `", "name": "IMG.jpg"}]`},
	} {
		if _, err := FileRefs(raw(data), qs); !errors.Is(err, ErrBadFileAnswer) {
			t.Errorf("%s: err = %v, want ErrBadFileAnswer", name, err)
		}
	}

	// Only a file question's answer is read (S52 verification 1, N1): a repeating group's own
	// columns named name and content, or fileId, aren't files.
	for name, data := range map[string]map[string]string{
		"a fileId in another answer":        {"q_smokes": `{"fileId": "nope"}`},
		"a row's columns named like a file": {"q_ops": `[{"name": "Hip", "content": "Left side", "fileId": "x"}]`},
	} {
		if got, err := FileRefs(raw(data), qs); err != nil || len(got) != 0 {
			t.Errorf("%s: %v %v", name, got, err)
		}
	}
}

// HeldFileRefs reads the files saved answers name, skipping what isn't one (S52 verification 1, N2):
// an old base64 item doesn't hide the good ones from the take-out check.
func TestHeldFileRefs(t *testing.T) {
	qs, _ := FileQuestions(json.RawMessage(withFiles))
	a, c := uuid.New(), uuid.New()
	got := HeldFileRefs(raw(map[string]string{
		"q_photo":  `[{"name": "Old.jpg", "type": "image/jpeg", "content": "data:,AAAA"}, {"fileId": "` + a.String() + `", "name": "IMG.jpg"}]`,
		"q_ops":    `[{"q_op_note": [{"fileId": "` + c.String() + `", "name": "Note.pdf"}, {"fileId": "` + c.String() + `", "name": "Note.pdf"}]}]`,
		"q_letter": `"junk"`,
	}), qs)
	if len(got) != 2 {
		t.Errorf("HeldFileRefs = %+v", got)
	}
}

var long = func() string {
	b := make([]byte, 201)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}()

// FilterAnswers keeps a file question's answer as it is, like any other (S52).
func TestFilterAnswersKeepsFileAnswers(t *testing.T) {
	_, names, err := ForPatient(json.RawMessage(withFiles))
	if err != nil {
		t.Fatal(err)
	}
	in := raw(map[string]string{"q_photo": `[{"fileId": "` + uuid.NewString() + `", "name": "IMG.jpg"}]`, "q_nurse": `[]`})
	got, dropped := FilterAnswers(in, names)
	if !dropped || string(got["q_photo"]) != string(in["q_photo"]) || got["q_nurse"] != nil {
		t.Errorf("FilterAnswers = %v (dropped %v)", got, dropped)
	}
}
