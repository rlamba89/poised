package httpapi

import (
	"strconv"
	"testing"

	"github.com/google/uuid"
)

// The cap on "Due for deletion" (S64, verification 1 F-2). Both lists are capped — a big trust can
// have more than 200 episodes due inside the 90 days — but each keeps its own order, and the page
// is told how many matched in all, so its note can say how many more there are and how to reach
// them instead of describing the other list's box.
func TestCapRetention(t *testing.T) {
	rowsOf := func(n int) []retentionRow {
		out := make([]retentionRow, n)
		for i := range out {
			out[i] = retentionRow{EpisodeID: uuid.New(), DueOn: "2035-01-" + strconv.Itoa(i%28+1)}
		}
		return out
	}
	t.Run("the 90-day list is capped, closest to deletion first, and says how many are due", func(t *testing.T) {
		in := rowsOf(retentionShowAll + 1)
		first := in[0].EpisodeID
		rows, matched, more := capRetention(in, false)
		if len(rows) != retentionShowAll || matched != retentionShowAll+1 || !more {
			t.Fatalf("rows %d, matched %d, more %v", len(rows), matched, more)
		}
		if rows[0].EpisodeID != first {
			t.Error("the default list keeps the query's order: closest to deletion first")
		}
	})
	t.Run("every archived episode is capped, newest archive first", func(t *testing.T) {
		in := rowsOf(retentionShowAll + 5)
		newest := in[len(in)-1].EpisodeID
		rows, matched, more := capRetention(in, true)
		if len(rows) != retentionShowAll || matched != retentionShowAll+5 || !more {
			t.Fatalf("rows %d, matched %d, more %v", len(rows), matched, more)
		}
		if rows[0].EpisodeID != newest {
			t.Error("newest archive first")
		}
	})
	t.Run("a short list is whole, and says so", func(t *testing.T) {
		for _, all := range []bool{false, true} {
			rows, matched, more := capRetention(rowsOf(3), all)
			if len(rows) != 3 || matched != 3 || more {
				t.Errorf("all=%v: rows %d, matched %d, more %v", all, len(rows), matched, more)
			}
		}
	})
	t.Run("nothing matched", func(t *testing.T) {
		rows, matched, more := capRetention([]retentionRow{}, true)
		if len(rows) != 0 || matched != 0 || more {
			t.Errorf("rows %d, matched %d, more %v", len(rows), matched, more)
		}
	})
}
