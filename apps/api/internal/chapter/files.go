package chapter

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// FileType is SurveyJS's file question: the HQ's "Upload a file" (S52). Its file goes into the
// episode's files (the patient's own upload), and its answer is a list of {fileId, name}: the file's
// id and its name, never the file itself.
const FileType = "file"

// ErrBadFileAnswer is an answer that names a file in any other shape.
var ErrBadFileAnswer = errors.New("a file answer isn't one the form sends")

// maxFileName is the files table's limit on a name (internal/files cleans a name to it).
const maxFileName = 200

// FileQuestions are the chapter's file questions, by name, with their titles (in the default
// language), at any depth: in groups, and in a repeating group's rows.
func FileQuestions(raw json.RawMessage) (map[string]string, error) {
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, ErrBadContent
	}
	out := map[string]string{}
	var walk func(v any)
	walk = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			if x["type"] == FileType {
				if name, _ := x["name"].(string); name != "" {
					out[name] = textOf(x["title"])
				}
			}
			for k, child := range x {
				if elementLists[k] {
					walk(child)
				}
			}
		case []any:
			for _, item := range x {
				walk(item)
			}
		}
	}
	walk(doc)
	return out, nil
}

// FileRef is a file an answer names, and the file question whose answer it's in (at the top level,
// or a repeating group's child).
type FileRef struct {
	ID       uuid.UUID
	Name     string
	Question string
}

// FileRefs reads the files the answers name: only a file question's answer (questions, from
// FileQuestions), at the top level or in a repeating group's rows, is read (S52 verification 1,
// N1: another answer holding a "fileId", or a row's own columns named name and content, isn't a
// file). It must be null or a list of {fileId, name}; anything else, the old base64 answer
// ({name, type, content}) included, and a file named twice, is ErrBadFileAnswer. It walks the
// JSON only.
func FileRefs(data map[string]json.RawMessage, questions map[string]string) ([]FileRef, error) {
	return fileRefs(data, questions, true)
}

// HeldFileRefs reads the files saved answers name as FileRefs does, but skips what isn't one (an old
// base64 item, junk, a repeat) instead of refusing it, so a bad item doesn't hide the others
// (S52 verification 1, N2).
func HeldFileRefs(data map[string]json.RawMessage, questions map[string]string) []FileRef {
	refs, _ := fileRefs(data, questions, false)
	return refs
}

func fileRefs(data map[string]json.RawMessage, questions map[string]string, strict bool) ([]FileRef, error) {
	var refs []FileRef
	seen := map[uuid.UUID]bool{}
	// answer reads one file question's answer; false: it isn't one (strict only).
	answer := func(v any, question string) bool {
		if v == nil {
			return true
		}
		list, ok := v.([]any)
		if !ok {
			return !strict
		}
		for _, item := range list {
			r, ok := fileRef(item)
			if !ok || seen[r.ID] {
				if strict {
					return false
				}
				continue
			}
			seen[r.ID] = true
			r.Question = question
			refs = append(refs, r)
		}
		return true
	}
	// walk looks for file questions' answers in a repeating group's rows (objects by question name).
	var walk func(v any) bool
	walk = func(v any) bool {
		switch x := v.(type) {
		case map[string]any:
			for k, child := range x {
				if _, isFile := questions[k]; isFile {
					if !answer(child, k) {
						return false
					}
				} else if !walk(child) {
					return false
				}
			}
		case []any:
			for _, item := range x {
				if !walk(item) {
					return false
				}
			}
		}
		return true
	}
	for k, rawValue := range data {
		var v any
		if err := json.Unmarshal(rawValue, &v); err != nil {
			if strict {
				return nil, ErrBadFileAnswer
			}
			continue
		}
		if !walk(map[string]any{k: v}) {
			return nil, ErrBadFileAnswer
		}
	}
	return refs, nil
}

// fileRef is {fileId, name}, exactly: a file id and a name of 1 to 200 characters.
func fileRef(item any) (FileRef, bool) {
	m, ok := item.(map[string]any)
	if !ok || len(m) != 2 {
		return FileRef{}, false
	}
	idText, _ := m["fileId"].(string)
	name, _ := m["name"].(string)
	id, err := uuid.Parse(idText)
	if err != nil || len(idText) != 36 || strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > maxFileName {
		return FileRef{}, false
	}
	return FileRef{ID: id, Name: name}, true
}
