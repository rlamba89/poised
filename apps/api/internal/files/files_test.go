package files

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestTypeOf(t *testing.T) {
	for name, want := range map[string]string{
		"ECG.pdf":              "application/pdf",
		"scan.PDF":             "application/pdf",
		"photo.jpg":            "image/jpeg",
		"photo.JPEG":           "image/jpeg",
		"x-ray.png":            "image/png",
		"IMG_0001.HEIC":        "image/heic",
		"letter.doc":           "application/msword",
		"letter.final.docx":    "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"Résumé médical.pdf":   "application/pdf",
		"  spaced name .pdf  ": "application/pdf",
	} {
		ft, ok := TypeOf(name)
		if !ok || ft.ContentType != want {
			t.Errorf("TypeOf(%q) = %+v, %v; want %s", name, ft, ok, want)
		}
	}
	for _, name := range []string{"setup.exe", "notes.txt", "pdf", ".pdf.exe", "archive.zip", "noextension", "image.heif", "page.html", "x.svg"} {
		if ft, ok := TypeOf(name); ok {
			t.Errorf("TypeOf(%q) = %+v, want not allowed", name, ft)
		}
	}
}

func TestCheckName(t *testing.T) {
	for in, want := range map[string]string{
		"ECG.pdf":                     "ECG.pdf",
		"  ECG.pdf ":                  "ECG.pdf",
		`C:\Users\me\Desktop\ECG.pdf`: "ECG.pdf", // an old browser's full path
		"folder/ECG.pdf":              "ECG.pdf",
	} {
		got, msg := CheckName(in)
		if msg != "" || got != want {
			t.Errorf("CheckName(%q) = %q, %q; want %q", in, got, msg, want)
		}
	}
	for _, in := range []string{"", "   ", ".pdf", "bad\x00name.pdf", "tab\tname.pdf", strings.Repeat("a", 252) + ".pdf", "folder/"} {
		if got, msg := CheckName(in); msg == "" {
			t.Errorf("CheckName(%q) = %q, want refused", in, got)
		}
	}
	if _, msg := CheckName(strings.Repeat("é", 120) + ".pdf"); msg != "" { // 124 characters, 244 bytes
		t.Errorf("a long accented name is refused: %s", msg)
	}
}

func TestCheckUpload(t *testing.T) {
	pdf := "application/pdf"
	cases := []struct {
		name, contentType string
		size              int64
		want              string // "" = allowed; else part of the refusal
	}{
		{"ECG.pdf", pdf, 1200, ""},
		{"ECG.pdf", pdf, MaxSize, ""},
		{"photo.jpeg", "image/jpeg", 10, ""},
		{"ECG.pdf", pdf, MaxSize + 1, "larger than 25 MB"},
		{"ECG.pdf", pdf, 0, "empty"},
		{"ECG.pdf", pdf, -5, "empty"},
		{"setup.exe", "application/x-msdownload", 10, "PDF, JPG, PNG, HEIC, DOC or DOCX"},
		{"ECG.pdf", "image/png", 10, "PDF, JPG, PNG, HEIC, DOC or DOCX"}, // the type isn't the name's
		{"ECG.pdf", "", 10, "PDF, JPG, PNG, HEIC, DOC or DOCX"},
		{"", pdf, 10, "Give the file a name"},
	}
	for _, c := range cases {
		_, msg := CheckUpload(c.name, c.contentType, c.size)
		if c.want == "" && msg != "" || c.want != "" && !strings.Contains(msg, c.want) {
			t.Errorf("CheckUpload(%q, %q, %d) = %q, want %q", c.name, c.contentType, c.size, msg, c.want)
		}
	}
}

func TestMatchesSignature(t *testing.T) {
	zip := []byte("PK\x03\x04\x14\x00\x06\x00")
	ole := []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1, 0, 0}
	heic := []byte("\x00\x00\x00\x18ftypheic\x00\x00\x00\x00")
	mif1 := []byte("\x00\x00\x00\x1cftypmif1\x00\x00\x00\x00")
	ok := map[string][]byte{
		"application/pdf":    []byte("%PDF-1.7\n%âãÏÓ"),
		"image/jpeg":         {0xFF, 0xD8, 0xFF, 0xE0, 0, 0x10, 'J', 'F', 'I', 'F'},
		"image/png":          {0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n', 0, 0},
		"image/heic":         heic,
		"application/msword": ole,
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": zip,
	}
	for ct, head := range ok {
		if !Matches(ct, head) {
			t.Errorf("Matches(%s, %q) = false", ct, head)
		}
	}
	if !Matches("image/heic", mif1) {
		t.Error("an HEIF still (mif1) is an HEIC photo")
	}
	for _, c := range []struct {
		ct   string
		head []byte
	}{
		{"application/pdf", []byte("just some text, renamed .pdf")},
		{"application/pdf", []byte("%PD")},
		{"application/pdf", nil},
		{"image/jpeg", []byte("%PDF-1.7")},
		{"image/png", []byte{0xFF, 0xD8, 0xFF}},
		{"image/heic", []byte("\x00\x00\x00\x18ftypisom\x00\x00\x00\x00")}, // an MP4 video
		{"application/msword", zip},
		{"application/vnd.openxmlformats-officedocument.wordprocessingml.document", ole},
		{"text/plain", []byte("hello")},
	} {
		if Matches(c.ct, c.head) {
			t.Errorf("Matches(%s, %q) = true", c.ct, c.head)
		}
	}
}

func TestKey(t *testing.T) {
	org, ep, id := uuid.New(), uuid.New(), uuid.New()
	k := Key(org, ep, id)
	if k != org.String()+"/"+ep.String()+"/"+id.String() {
		t.Errorf("Key = %s", k)
	}
	if !KeyOf(k, org, ep) {
		t.Error("KeyOf refuses its own key")
	}
	for _, bad := range []string{
		Key(uuid.New(), ep, id), // another trust
		Key(org, uuid.New(), id),
		org.String() + "/" + ep.String() + "/../" + id.String(),
		org.String() + "/" + ep.String() + "/" + id.String() + "/x",
		org.String() + "/" + ep.String() + "/not-a-uuid",
		org.String() + "/" + ep.String() + "/" + strings.ToUpper(id.String()),
		"",
	} {
		if KeyOf(bad, org, ep) {
			t.Errorf("KeyOf(%q) = true", bad)
		}
	}
}

func TestStagingKey(t *testing.T) {
	org, ep, id := uuid.New(), uuid.New(), uuid.New()
	s := StagingKey(org, ep, id)
	if s != "uploads/"+Key(org, ep, id) {
		t.Errorf("StagingKey = %s", s)
	}
	final, ok := FinalKeyOf(s, org, ep)
	if !ok || final != Key(org, ep, id) {
		t.Errorf("FinalKeyOf(%s) = %s, %v", s, final, ok)
	}
	for _, bad := range []string{
		Key(org, ep, id), // a final key: no form ever writes there
		StagingKey(uuid.New(), ep, id),
		StagingKey(org, uuid.New(), id),
		"uploads/" + org.String() + "/" + ep.String() + "/../x",
		"uploads/uploads/" + Key(org, ep, id),
		"",
	} {
		if _, ok := FinalKeyOf(bad, org, ep); ok {
			t.Errorf("FinalKeyOf(%q) = ok", bad)
		}
	}
}
