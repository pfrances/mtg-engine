package world

// Checks is what the fast paths of a game read of its checks: how often each is computed again the long way, who is told of a difference, and the reads each has had.
type Checks struct {
	// RecomputeEvery has one read in RecomputeEvery from each cache and fast path computed again; less than 1 checks none.
	RecomputeEvery int
	// Report is told of a difference.
	Report func(err error)

	// The reads of each fast path, from the game's start, those of the layers aside, which they count themselves. A clone copies them, so that it checks the reads its original would.

	// Together counts the characteristics read together with others leaving (zonechange.KnowTogether).
	Together int
	// ControlChanges counts the control changes not looked for (permanents.Permanents.NoteControlChanges).
	ControlChanges int
	// Sources counts the permanents left out of the search for what triggers (triggering's possibleSources).
	Sources int
	// Tapping counts what tapping for mana leaves a cost naming, not asked or asked once of sources alike (paying's namedLimit), and what a cost that taps could name and be paid with,
	// searched for with the payment of its mana (paying's payableNaming), compared with each naming tried in turn.
	Tapping int
}

// Sampled counts a read in n, one of the counts of c, and reports whether RecomputeEvery samples it.
func (c *Checks) Sampled(n *int) bool {
	if c.RecomputeEvery < 1 {
		return false
	}
	*n++
	return *n%c.RecomputeEvery == 0
}
