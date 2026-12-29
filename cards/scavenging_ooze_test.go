package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestScavengingOozeExilesACardFromAnyGraveyardAndGrowsForACreatureCard checks "Exile target card from a graveyard. If it was a creature card".
func TestScavengingOozeExilesACardFromAnyGraveyardAndGrowsForACreatureCard(t *testing.T) {
	t.Parallel()

	for card, want := range map[string]int{"Hill Giant": 1, "Island": 0} {
		s := mainPhase(nil, with(forests(1), "Scavenging Ooze")...)
		s.Players[1].Graveyard = []string{card}
		g := mustGameAt(t, s)
		ooze := mustPermanentNamed(t, g, 0, "Scavenging Ooze").ID

		if err := g.ActivateAbility(0, ooze, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Graveyard(1)[0])}}}); err != nil {
			t.Fatalf("ActivateAbility(0, Scavenging Ooze) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		if got := mustPermanentNamed(t, g, 0, "Scavenging Ooze").Counters.Of(model.CounterKindPlusOnePlusOne); got != want {
			t.Errorf("counters after exiling %s = %d, want %d", card, got, want)
		}
		if got := mustPlayer(t, g, 0).Life; got != 20+want {
			t.Errorf("Player(0).Life after exiling %s = %d, want %d", card, got, 20+want)
		}
	}
}
