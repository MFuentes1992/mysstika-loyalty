package loyalty

// StampsPerCard is how many stamps fill a card and complete a cycle.
const StampsPerCard = 10

// CycleFor returns the cycle a lifetime stamp total falls in. A full card
// stays in its cycle until the next stamp: 10 is cycle 1, 11 is cycle 2.
func CycleFor(totalStamps int) int {
	if totalStamps <= 0 {
		return FirstCycle
	}
	return (totalStamps-1)/StampsPerCard + FirstCycle
}

// NormalizeStamps returns the stamps shown on the current card for a lifetime
// total, 0 to StampsPerCard: 10 is a full card, 11 is 1.
func NormalizeStamps(totalStamps int) int {
	if totalStamps <= 0 {
		return 0
	}
	return (totalStamps-1)%StampsPerCard + 1
}
