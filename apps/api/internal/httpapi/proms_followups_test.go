package httpapi

import "testing"

// The General notes line a discharge writes about the follow-ups it scheduled (S58).
//
// Verification 6, finding 2: two instruments at the same time point — the seed's own Total hip
// plan, EQ-5D-5L and the Oxford Hip Score both at 180 days — used to write "180 and 180 days
// after discharge", which reads as a mistake. The days are a list of time points, so they are
// said once, and how many forms were scheduled is said as every other follow-up line says it
// (proms.FormsNote): "2 PROMs follow-ups scheduled: 180 days after discharge".
func TestFollowupsScheduledNote(t *testing.T) {
	cases := []struct {
		name    string
		days    []int
		stopped bool
		want    string
	}{
		{"nothing scheduled", nil, false, ""},
		{"one", []int{14}, false, "PROMs follow-up scheduled: 14 days after discharge"},
		{"two at the same time point", []int{180, 180}, false,
			"2 PROMs follow-ups scheduled: 180 days after discharge"},
		{"three time points", []int{7, 90, 180}, false,
			"3 PROMs follow-ups scheduled: 7, 90 and 180 days after discharge"},
		{"two time points, one of them twice", []int{7, 180, 180}, false,
			"3 PROMs follow-ups scheduled: 7 and 180 days after discharge"},
		{"made while they're stopped", []int{7, 7}, true,
			"2 PROMs follow-ups made, but stopped, so nothing will be asked for: 7 days after discharge"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := followupsScheduledNote(c.days, c.stopped); got != c.want {
				t.Errorf("followupsScheduledNote(%v, %v) = %q, want %q", c.days, c.stopped, got, c.want)
			}
		})
	}
}
