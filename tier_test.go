package loyalty

import "testing"

func TestTierFor(t *testing.T) {
	cases := map[int]string{
		0:  "Insider", // absent currentCycle on legacy passes
		1:  "Insider",
		2:  "VIM",
		4:  "VIM",
		6:  "Ad Astra",
		57: "Ad Astra",
	}
	for cycle, want := range cases {
		if got := TierFor(cycle); got != want {
			t.Errorf("TierFor(%d) = %q, want %q", cycle, got, want)
		}
	}
}

func TestTierWithSubCycles(t *testing.T) {
	cases := map[int]string{
		0:  "Insider", // absent currentCycle on legacy passes
		1:  "Insider",
		2:  "VIM - 1",
		3:  "VIM - 2",
		4:  "VIM - 3",
		6:  "Ad Astra - 2",
		10: "Ad Astra - 6",
		57: "Ad Astra - 53",
	}
	for cycle, want := range cases {
		if got := TierWithSubCycle(cycle); got != want {
			t.Errorf("TierFor(%d) = %q, want %q", cycle, got, want)
		}
	}
}

func TestTierGroupsAscendingFromFirstCycle(t *testing.T) {
	if len(tierGroups) == 0 || tierGroups[0].MinCycle != FirstCycle {
		t.Fatalf("tierGroups must start at FirstCycle so every cycle has a tier")
	}
	for i := 1; i < len(tierGroups); i++ {
		if tierGroups[i].MinCycle <= tierGroups[i-1].MinCycle {
			t.Errorf("tierGroups[%d].MinCycle %d is not above %d", i, tierGroups[i].MinCycle, tierGroups[i-1].MinCycle)
		}
	}
}
