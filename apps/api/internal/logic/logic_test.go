package logic_test

import (
	"testing"

	"github.com/rlamba89/poised/apps/api/internal/logic"
)

func TestNumbers(t *testing.T) {
	if logic.First() != 1 {
		t.Errorf("First() = %d, want 1 (migration 00055 gave every version 1)", logic.First())
	}
	if logic.Current() < logic.First() {
		t.Errorf("Current() = %d, below First() = %d", logic.Current(), logic.First())
	}
}

func TestOfFallsBackToTheFirstNumber(t *testing.T) {
	for _, c := range []struct{ in, want int }{{0, 1}, {-3, 1}, {1, 1}, {2, 2}, {99, 99}} {
		if got := logic.Of(c.in); got != c.want {
			t.Errorf("Of(%d) = %d, want %d", c.in, got, c.want)
		}
	}
}
