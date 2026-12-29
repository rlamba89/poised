// Package logic is the clinical logic number (plan C10, session S66; OPS-04, NFR-14): which
// release's clinical rules a published questionnaire version is worked out with.
//
// Our clinical logic lives in packages/clinical, so a release can change what a live HQ gives. Each
// version is stamped at publish with the number of the logic it was published with
// (questionnaire_versions.logic), and keeps it until its trust publishes again — except for a rule
// of ours found to be unsafe, which reaches every live HQ at once (Rahul, 29 Dec; S66 answers 1).
//
// The number is written from packages/clinical (src/logicVersion.ts) by
// `npm run logic -w packages/clinical`; the Vitest test logicVersion.test.ts fails if this copy
// differs, so Go and the evaluate service always stamp the same number. Go never decides anything
// from it: it stores it, sends it to the evaluate service and gives it to the browser.
package logic

import (
	_ "embed"
	"encoding/json"
)

//go:embed logic.json
var raw []byte

var numbers = load()

func load() struct {
	Current int `json:"current"`
	First   int `json:"first"`
} {
	var n struct {
		Current int `json:"current"`
		First   int `json:"first"`
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		panic("logic: logic.json: " + err.Error())
	}
	if n.First < 1 || n.Current < n.First {
		panic("logic: logic.json: the numbers make no sense")
	}
	return n
}

// Current is the number a publish stamps on a version today.
func Current() int { return numbers.Current }

// First is what a version published before the number existed counts as (migration 00055 gave them
// 1), and what a stored number that makes no sense is read as.
func First() int { return numbers.First }

// Of is the logic number to work a version out with: the one stored, or First for anything else.
func Of(logic int) int {
	if logic < numbers.First {
		return numbers.First
	}
	return logic
}
