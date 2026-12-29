package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestAlwaysWatchingRaisesYourNontokenCreatures checks "Nontoken creatures you control get +1/+1 and have vigilance.": neither a token nor an opponent's creature.
func TestAlwaysWatchingRaisesYourNontokenCreatures(t *testing.T) {
	t.Parallel()

	permanents := with(theirs("Hill Giant"), "Always Watching", "Grizzly Bears")
	g := mustGameAt(t, mainPhase(nil, append(permanents, severedLegionToken())...))

	wantStats(t, g, model.KeywordVigilance,
		stats{0, "Grizzly Bears", 3, 3, true},
		stats{0, "Severed Legion", 2, 2, false},
		stats{1, "Hill Giant", 3, 3, false},
	)
}
