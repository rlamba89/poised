// Package document holds the document templates' shape check (plan C9, session S54; DOC-01).
//
// A template is an ordered list of blocks from a fixed list, each with its own options. What a
// document shows is worked out in the browser (packages/clinical's documents.ts): Go only stores a
// template, and checks that it holds known blocks and options. The list is list.json, written by
// packages/clinical (npm run documents -w packages/clinical; its test fails if the two differ), as
// internal/assessment's is. testdata/cases.json is checked by both sides.
package document

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

//go:embed list.json
var listJSON []byte

//go:embed defaults.json
var defaultsJSON []byte

// option is one option of a block: "list" (several of Values, at least one, none twice), "choice"
// (one of Values) or "text" (up to Max characters).
type option struct {
	Type   string   `json:"type"`
	Label  string   `json:"label"`
	Values []string `json:"values"`
	Max    int      `json:"max"`
}

type blockDef struct {
	Kind    string            `json:"kind"`
	Label   string            `json:"label"`
	Options map[string]option `json:"options"`
}

var list = load[struct {
	MaxBlocks int        `json:"maxBlocks"`
	Blocks    []blockDef `json:"blocks"`
}](listJSON)

// Template is one of the platform's ready-made templates (DOC-03).
type Template struct {
	Name   string          `json:"name"`
	Blocks json.RawMessage `json:"blocks"`
}

// Defaults are Preopsis's ready-made templates (S54 answers 2: "Full POA", "Anaesthetist summary",
// "GP letter"), which the seed adds; a hospital with no template of its own is offered them.
var Defaults = load[[]Template](defaultsJSON)

// DefaultName is the platform template a hospital's default document is until an admin chooses
// one, or when the one chosen is retired (S55 answers 2): Preopsis's first, "Full POA".
var DefaultName = Defaults[0].Name

func load[T any](b []byte) T {
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		panic(err)
	}
	return v
}

// MaxName is the longest name a template may have.
const MaxName = 100

// CheckName returns what's wrong with a template's (trimmed) name, or "".
func CheckName(name string) string {
	switch {
	case name == "":
		return "Enter a name for the template."
	case utf8.RuneCountInString(name) > MaxName:
		return fmt.Sprintf("The name is too long (%d characters at most).", MaxName)
	}
	return ""
}

// RecordBoxes is the Clinical records block's option whose values a trust may add to: its own
// clinical record boxes (S74), named by their ids, beside Preopsis's two.
const (
	recordsBlock = "observations"
	RecordBoxes  = "boxes"
)

// Check returns the first thing wrong with a template's blocks, in plain words, or "".
func Check(blocks json.RawMessage) string {
	return CheckWith(blocks, nil)
}

// CheckWith is Check with the trust's own clinical record boxes allowed in the Clinical records
// block (S74): boxes are the ids of the boxes the template's hospital may use. A Preopsis template
// passes none, so it offers ours only.
func CheckWith(blocks json.RawMessage, boxes []string) string {
	var items []json.RawMessage
	if err := json.Unmarshal(blocks, &items); err != nil || items == nil {
		return "The template's blocks couldn't be read."
	}
	if len(items) == 0 {
		return "Add at least one block."
	}
	if len(items) > list.MaxBlocks {
		return fmt.Sprintf("A template holds %d blocks at most.", list.MaxBlocks)
	}
	for i, item := range items {
		n := fmt.Sprintf("Block %d", i+1)
		var b map[string]json.RawMessage
		if err := json.Unmarshal(item, &b); err != nil || b == nil {
			return n + " couldn't be read."
		}
		var kind string
		_ = json.Unmarshal(b["kind"], &kind) // not text: no such block
		at := slices.IndexFunc(list.Blocks, func(d blockDef) bool { return d.Kind == kind })
		if at < 0 {
			return fmt.Sprintf("%s: “%s” isn't a block a document can hold.", n, kind)
		}
		def := list.Blocks[at]
		names := make([]string, 0, len(b))
		for name := range b {
			names = append(names, name)
		}
		slices.Sort(names) // the same refusal each time
		for _, name := range names {
			if name == "kind" {
				continue
			}
			o, ok := def.Options[name]
			if !ok {
				return fmt.Sprintf("%s (%s): “%s” isn't one of its options.", n, def.Label, name)
			}
			if def.Kind == recordsBlock && name == RecordBoxes {
				o.Values = append(slices.Clone(o.Values), boxes...)
			}
			if msg := o.check(b[name]); msg != "" {
				return fmt.Sprintf("%s (%s): %s", n, def.Label, msg)
			}
		}
	}
	return ""
}

func (o option) check(raw json.RawMessage) string {
	unreadable := fmt.Sprintf("“%s” couldn't be read.", o.Label)
	if strings.TrimSpace(string(raw)) == "null" {
		return unreadable
	}
	if o.Type == "list" {
		var values []string
		if err := json.Unmarshal(raw, &values); err != nil {
			return unreadable
		}
		if len(values) == 0 {
			return fmt.Sprintf("choose at least one of “%s”.", o.Label)
		}
		for i, v := range values {
			if !slices.Contains(o.Values, v) {
				return fmt.Sprintf("“%s” isn't one of “%s”.", v, o.Label)
			}
			if slices.Contains(values[:i], v) {
				return fmt.Sprintf("“%s” is in “%s” twice.", v, o.Label)
			}
		}
		return ""
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return unreadable
	}
	if o.Type == "text" {
		if utf8.RuneCountInString(value) > o.Max {
			return fmt.Sprintf("“%s” is too long (%d characters at most).", o.Label, o.Max)
		}
		return ""
	}
	if !slices.Contains(o.Values, value) {
		return fmt.Sprintf("“%s” isn't one of “%s”.", value, o.Label)
	}
	return ""
}
