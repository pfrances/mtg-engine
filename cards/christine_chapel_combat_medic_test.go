package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestChristineChapelGainsLifeForLandNamesAndGrowsAsHerControllerGainsLife checks "When Christine Chapel enters, you gain life equal to the number of differently named
// lands you control." and "Whenever you gain life, put two +1/+1 counters on Christine Chapel.": two Forests and a Plains are two names.
func TestChristineChapelGainsLifeForLandNamesAndGrowsAsHerControllerGainsLife(t *testing.T) {
	t.Parallel()

	const chapel = "Christine Chapel, Combat Medic"
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{chapel}}, {Life: 20}},
		Battlefield: permanentsNamed("Forest", "Forest", "Plains", "Forest"),
	})

	mustCastFromHandAndResolve(t, g)

	id := mustPermanentNamed(t, g, 0, chapel).ID
	if life, counters := mustPlayer(t, g, 0).Life, mustObject(t, g, id).Counters.Of(model.CounterKindPlusOnePlusOne); life != 22 || counters != 2 {
		t.Errorf("Player(0).Life = %d and Christine Chapel has %d counters, want 22 and 2", life, counters)
	}
}
