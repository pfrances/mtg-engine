package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestConsumingCorruptionDealsAsMuchAsYourSwamps checks "Consuming Corruption deals X damage to target creature or planeswalker and you gain X life, where X is the
// number of Swamps you control.".
func TestConsumingCorruptionDealsAsMuchAsYourSwamps(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Consuming Corruption"}, with(theirs("Hill Giant", "Swamp"), "Swamp", "Swamp")...))

	mustCastAt(t, g, mustPermanentNamed(t, g, 1, "Hill Giant").ID)

	if got := mustPermanentNamed(t, g, 1, "Hill Giant").Damage; got != 2 {
		t.Errorf("Hill Giant has %d damage, want 2", got)
	}
	if got, want := lifeOfEach(g), []int{22, 20}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}

// TestConsumingCorruptionTargetsACreatureOrPlaneswalker checks what it can target.
func TestConsumingCorruptionTargetsACreatureOrPlaneswalker(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Consuming Corruption"}, with(append(theirs("Hill Giant", "Sol Ring"), lilianaOfTheirs()), "Swamp", "Swamp")...))

	got := targetNames(g, g.Hand(0)[0])
	slices.Sort(got)

	if want := []string{"Hill Giant", "Liliana, the Last Hope"}; !slices.Equal(got, want) {
		t.Errorf("targets = %q, want %q", got, want)
	}
}

// lilianaOfTheirs is Liliana, the Last Hope, a planeswalker of player 1's with loyalty.
func lilianaOfTheirs() engine.Permanent {
	return engine.Permanent{Card: "Liliana, the Last Hope", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindLoyalty, 3)}
}
