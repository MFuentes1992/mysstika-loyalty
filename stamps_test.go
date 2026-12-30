package loyalty

import "testing"

func TestCycleForAndNormalizeStamps(t *testing.T) {
	cases := []struct {
		total, cycle, card int
	}{
		{total: -1, cycle: 1, card: 0},
		{total: 0, cycle: 1, card: 0},
		{total: 1, cycle: 1, card: 1},
		{total: 9, cycle: 1, card: 9},
		{total: 10, cycle: 1, card: 10}, // a full card stays full until the next stamp
		{total: 11, cycle: 2, card: 1},
		{total: 20, cycle: 2, card: 10},
		{total: 21, cycle: 3, card: 1},
		{total: 41, cycle: 5, card: 1},
		{total: 255, cycle: 26, card: 5},
	}
	for _, c := range cases {
		if got := CycleFor(c.total); got != c.cycle {
			t.Errorf("CycleFor(%d) = %d, want %d", c.total, got, c.cycle)
		}
		if got := NormalizeStamps(c.total); got != c.card {
			t.Errorf("NormalizeStamps(%d) = %d, want %d", c.total, got, c.card)
		}
	}
}
