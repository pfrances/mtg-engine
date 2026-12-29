package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestLyraDawnbringerRaisesYourOtherAngels checks "Other Angels you control get +1/+1 and have lifelink.": not herself, a creature that is no Angel
// nor an opponent's Angel.
func TestLyraDawnbringerRaisesYourOtherAngels(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(theirs("Serra Angel"), "Lyra Dawnbringer", "Segovian Angel", "Grizzly Bears")...))

	wantStats(t, g, model.KeywordLifelink,
		stats{0, "Segovian Angel", 2, 2, true},
		stats{0, "Lyra Dawnbringer", 5, 5, true}, // her own lifelink
		stats{0, "Grizzly Bears", 2, 2, false},
		stats{1, "Serra Angel", 4, 4, false},
	)
}
