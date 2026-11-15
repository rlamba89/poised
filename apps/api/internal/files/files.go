// Package files holds the rules for the files on an episode (plan C8, session S50; FIL-01, FIL-03,
// A-14, A-15): which types may be added, the size limit, a file's name, where it's kept in
// storage, and the check that its first bytes are what its type says.
//
// There's no virus scan (A-14), so the type list is the main guard, checked twice (S50 answers 3):
//   - before an upload is signed, the name's extension and the declared type must be on the list
//     and agree (CheckUpload); the upload's policy then pins that type and the size limit;
//   - when the upload is recorded, its first bytes must carry the type's signature (Matches), so a
//     text file renamed .pdf is refused.
//
// Every download is an attachment (never shown inside our site; internal/storage).
package files

import (
	"bytes"
	"fmt"
	"path"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

// MaxSize is A-15's 25 MB, counted as a Mac's Finder counts (25,000,000 bytes), so a file the
// patient's or clinician's computer says is over 25 MB is refused.
const MaxSize int64 = 25_000_000

// MessageWindow: files shared with the patient within this long of the last "file shared" message
// send no other (S51 answers 1: several files shared at once send one message).
const MessageWindow = 15 * time.Minute

// MaxName is the longest name kept, in characters.
const MaxName = 200

// Type is one kind of file that may be added.
type Type struct {
	Label       string   `json:"label"`       // "PDF": how a refusal names it
	ContentType string   `json:"contentType"` // what the upload is declared and stored as
	Extensions  []string `json:"extensions"`  // ".pdf", lower case
}

// Types are FIL-03's: pdf, jpg, png, heic, doc, docx.
var Types = []Type{
	{Label: "PDF", ContentType: "application/pdf", Extensions: []string{".pdf"}},
	{Label: "JPG", ContentType: "image/jpeg", Extensions: []string{".jpg", ".jpeg"}},
	{Label: "PNG", ContentType: "image/png", Extensions: []string{".png"}},
	{Label: "HEIC", ContentType: "image/heic", Extensions: []string{".heic"}},
	{Label: "DOC", ContentType: "application/msword", Extensions: []string{".doc"}},
	{Label: "DOCX", ContentType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document", Extensions: []string{".docx"}},
}

// TypesText is the list as a refusal says it: "PDF, JPG, PNG, HEIC, DOC or DOCX".
func TypesText() string {
	labels := make([]string, len(Types))
	for i, t := range Types {
		labels[i] = t.Label
	}
	return strings.Join(labels[:len(labels)-1], ", ") + " or " + labels[len(labels)-1]
}

// TypeOf is the type a file's name says, by its extension (any case).
func TypeOf(name string) (Type, bool) {
	ext := strings.ToLower(path.Ext(strings.TrimSpace(name)))
	for _, t := range Types {
		for _, e := range t.Extensions {
			if e == ext {
				return t, true
			}
		}
	}
	return Type{}, false
}

// CheckName is the name kept for a file: the last part of what the browser sent (an old browser
// sends the whole path), trimmed. A refusal is a plain-language message; "" means it's fine.
func CheckName(name string) (string, string) {
	name = strings.TrimSpace(name)
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = strings.TrimSpace(name[i+1:])
	}
	if name == "" || strings.HasPrefix(name, ".") && path.Ext(name) == name {
		return "", "Give the file a name."
	}
	if !utf8.ValidString(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return "", "The file's name has characters that can't be kept. Rename it and try again."
	}
	if utf8.RuneCountInString(name) > MaxName {
		return "", fmt.Sprintf("The file's name is too long (%d characters at most). Rename it and try again.", MaxName)
	}
	return name, ""
}

// CheckUpload checks a file before its upload is signed: its name, that its extension and the
// declared type are on the list and agree, and its size. It returns the name to keep.
func CheckUpload(name, contentType string, size int64) (string, string) {
	name, msg := CheckName(name)
	if msg != "" {
		return "", msg
	}
	t, ok := TypeOf(name)
	if !ok || t.ContentType != contentType {
		return "", "Only " + TypesText() + " files can be added."
	}
	if size <= 0 {
		return "", "The file is empty."
	}
	if size > MaxSize {
		return "", fmt.Sprintf("The file is larger than %d MB. Make it smaller and try again.", MaxSize/1_000_000)
	}
	return name, ""
}

// HeadSize is how many first bytes Matches needs.
const HeadSize = 16

// Matches reports whether a file's first bytes carry its type's signature (S50 answers 3). A DOCX is
// a zip, so any zip passes as one: that's as far as its first bytes tell.
func Matches(contentType string, head []byte) bool {
	switch contentType {
	case "application/pdf":
		return bytes.HasPrefix(head, []byte("%PDF-"))
	case "image/jpeg":
		return bytes.HasPrefix(head, []byte{0xFF, 0xD8, 0xFF})
	case "image/png":
		return bytes.HasPrefix(head, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'})
	case "image/heic":
		// An ISO media file ("ftyp" at byte 4) whose brand is one of HEIF's image brands.
		if len(head) < 12 || string(head[4:8]) != "ftyp" {
			return false
		}
		switch string(head[8:12]) {
		case "heic", "heix", "hevc", "hevx", "heim", "heis", "mif1", "msf1":
			return true
		}
		return false
	case "application/msword":
		return bytes.HasPrefix(head, []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1})
	case "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return bytes.HasPrefix(head, []byte("PK\x03\x04"))
	}
	return false
}

// Key is where a file is kept in storage: {org_id}/{episode_id}/{uuid} (plan C8).
func Key(org, episode, id uuid.UUID) string {
	return org.String() + "/" + episode.String() + "/" + id.String()
}

// StagingPrefix starts every upload form's key. A form only ever writes there: recording a file
// checks the staging object, then moves it to its final Key, which no form can write to, so a form
// posted again after the check can't change a recorded file's bytes (S50 verification 1). On AWS a
// lifecycle rule expires what's left under it (uploads never recorded; S53).
const StagingPrefix = "uploads/"

// StagingKey is where an upload form puts the file: StagingPrefix + Key.
func StagingKey(org, episode, id uuid.UUID) string { return StagingPrefix + Key(org, episode, id) }

// FinalKeyOf is the final Key for a StagingKey of this trust's episode; false for anything else.
func FinalKeyOf(staging string, org, episode uuid.UUID) (string, bool) {
	final, ok := strings.CutPrefix(staging, StagingPrefix)
	if !ok || !KeyOf(final, org, episode) {
		return "", false
	}
	return final, true
}

// KeyOf reports whether key is one Key makes for this trust's episode, exactly.
func KeyOf(key string, org, episode uuid.UUID) bool {
	prefix := org.String() + "/" + episode.String() + "/"
	rest, ok := strings.CutPrefix(key, prefix)
	if !ok {
		return false
	}
	id, err := uuid.Parse(rest)
	return err == nil && id.String() == rest
}
