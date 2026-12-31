// Package loyalty holds the Mysstika Rewards program rules shared by the
// Lambdas, so each service renders the same tier for the same cycle.
package loyalty

import (
	"fmt"
)

// FirstCycle is the cycle every customer starts in.
const FirstCycle = 1

type tierGroup struct {
	MinCycle int
	Name     string
}

// tierGroups is ascending by MinCycle and starts at FirstCycle. The tier
// is computed on read and never stored in DynamoDB, but Google objects store
// the rendered name, so renaming a tier or moving a MinCycle means re-patching
// them.
var tierGroups = []tierGroup{
	{MinCycle: 1, Name: "Insider"},
	{MinCycle: 2, Name: "VIM"},
	{MinCycle: 5, Name: "Ad Astra"},
}

// TierFor returns the tier name for a cycle. Cycles below FirstCycle (a legacy
// pass with no currentCycle reads as 0) get the first tier.
func TierFor(cycle int) string {
	name := tierGroups[0].Name
	for _, g := range tierGroups {
		if cycle >= g.MinCycle {
			name = g.Name
		}
	}
	return name
}

func TierWithSubCycle(cycle int) string {
	name := tierGroups[0].Name
	for i, g := range tierGroups {
		if cycle >= g.MinCycle {
			prevTier := i - 1
			if prevTier < 0 {
				name = g.Name
			} else if cycle-tierGroups[prevTier].MinCycle >= 1 {
				name = fmt.Sprintf("%s - %d", g.Name, cycle-g.MinCycle+1)
			} else {
				name = g.Name
			}
		}
	}
	return name
}
