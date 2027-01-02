package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSakuraTribeElderIsSacrificedForABasicLand checks "Sacrifice this creature: Search your library for a basic land card, put that card onto the battlefield tapped, then shuffle.".
func TestSakuraTribeElderIsSacrificedForABasicLand(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest", "Opt")}, {Life: 20}},
		Battlefield: permanentsNamed("Sakura-Tribe Elder"),
	})

	mustActivate(t, g, "Sakura-Tribe Elder", 0, engine.CastChoices{})
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, "Forest"); !got.Tapped {
		t.Errorf("Forest entered untapped")
	}
}
