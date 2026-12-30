package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// ignitionStart is player 0's main phase in a game of three players, with Chandra's Ignition in hand, five Mountains and the permanents.
func ignitionStart(permanents ...engine.Permanent) engine.Start {
	s := threePlayers(append(lands("Mountain", 5), permanents...)...)
	s.Players[0].Hand = []string{"Chandra's Ignition"}
	return s
}

// TestChandrasIgnitionHasTheCreatureDamageEachOtherCreatureAndEachOpponent checks "Target creature you control deals damage equal to its power to each other
// creature and each opponent.": it, its controller and planeswalkers take none, and the creature is the source, so its lifelink gains for all of it (120.1).
func TestChandrasIgnitionHasTheCreatureDamageEachOtherCreatureAndEachOpponent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		extra []engine.Permanent
		lives []int
	}{
		{name: "alone", lives: []int{20, 14, 14}},
		{name: "with_lifelink", extra: []engine.Permanent{{Card: "Basilisk Collar", AttachedTo: 6}}, // on the Giant, after the five Mountains
			lives: []int{20 + 4*6, 14, 14}}, // two creatures and two opponents
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			permanents := append(permanentsNamed("Craw Giant", "Segovian Angel"), opponents("Scourge of Valkas")...)
			permanents = append(permanents, engine.Permanent{Card: "Liliana, the Last Hope", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindLoyalty, 3)})
			g := mustGameAt(t, ignitionStart(append(permanents, tc.extra...)...))

			mustCastAt(t, g, mustPermanentNamed(t, g, 0, "Craw Giant").ID)

			if got := lifeOfEach(g); !slices.Equal(got, tc.lives) {
				t.Errorf("life totals = %v, want %v", got, tc.lives)
			}
			if got := mustPermanentNamed(t, g, 0, "Craw Giant").Damage; got != 0 {
				t.Errorf("damage on Craw Giant = %d, want 0", got)
			}
			if got := countNamed(g, 0, "Segovian Angel") + countNamed(g, 1, "Scourge of Valkas"); got != 0 {
				t.Errorf("other creatures left = %d, want 0", got)
			}
			if got := mustPermanentNamed(t, g, 1, "Liliana, the Last Hope").Counters.Of(model.CounterKindLoyalty); got != 3 {
				t.Errorf("Liliana's loyalty = %d, want 3", got)
			}
		})
	}
}

// TestChandrasIgnitionTargetsOnlyACreatureYouControl checks "target creature you control".
func TestChandrasIgnitionTargetsOnlyACreatureYouControl(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, ignitionStart(append(permanentsNamed("Craw Giant"), opponents("Hill Giant")...)...))

	if got := targetNames(g, g.Hand(0)[0]); !slices.Equal(got, []string{"Craw Giant"}) {
		t.Errorf("targets offered = %q, want Craw Giant alone", got)
	}
}
