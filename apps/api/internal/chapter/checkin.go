package chapter

import "encoding/json"

// CheckInProblems lists why a Question Set can't be published in a trust's recovery check-in (S56):
// a check-in is for patients only, so a clinicians' set, a clinician-only page, question or group,
// or a Clinical Summary is refused. A Calculation (its optional score, clinician-only by default)
// is allowed (S56 answers 5): the patient never sees it, and staff see the score. It walks the JSON
// only; it never evaluates.
func CheckInProblems(audience string, content json.RawMessage) []string {
	if audience != "patient" {
		return []string{"This Question Set is for clinicians. A check-in is for patients only: make it a patient Question Set or remove it."}
	}
	var doc struct {
		Pages []checkInElement `json:"pages"`
	}
	if json.Unmarshal(content, &doc) != nil {
		return []string{"This Question Set can't be read."}
	}
	var out []string
	var walk func([]checkInElement)
	walk = func(els []checkInElement) {
		for _, el := range els {
			switch {
			case el.Type == SummaryType:
				out = append(out, "A Clinical Summary is for clinicians only. A check-in is for patients: remove it.")
			case el.ClinicianOnly && el.Type != "expression":
				out = append(out, "“"+el.label()+"” is for clinicians only. A check-in is for patients: make it a patient question or remove it.")
			default:
				walk(el.Elements)
				walk(el.TemplateElements)
			}
		}
	}
	for _, p := range doc.Pages {
		if p.ClinicianOnly {
			out = append(out, "The page “"+p.label()+"” is for clinicians only. A check-in is for patients: make it a patient page or remove it.")
			continue
		}
		walk(p.Elements)
	}
	return out
}

type checkInElement struct {
	Type             string           `json:"type"`
	Name             string           `json:"name"`
	Title            json.RawMessage  `json:"title"` // text, or per language once translated
	ClinicianOnly    bool             `json:"clinicianOnly"`
	Elements         []checkInElement `json:"elements"`
	TemplateElements []checkInElement `json:"templateElements"`
}

// label is the element's title (its default language's), else its name.
func (e checkInElement) label() string {
	var s string
	if json.Unmarshal(e.Title, &s) == nil && s != "" {
		return s
	}
	var m map[string]string
	if json.Unmarshal(e.Title, &m) == nil && m["default"] != "" {
		return m["default"]
	}
	return e.Name
}
