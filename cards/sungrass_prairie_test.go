package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSungrassPrairieTurnsOneManaIntoGreenAndWhite checks "{1}, {T}: Add {G}{W}.".
func TestSungrassPrairieTurnsOneManaIntoGreenAndWhite(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Sungrass Prairie", "Island")...))
	prairie := g.Permanents(0)[0]

	if err := g.TapForMana(0, prairie, engine.ManaChoice{}); err == nil {
		t.Error("TapForMana(0, Sungrass Prairie) with an empty pool returned no error, want one: it costs {1}")
	}
	mustTapAbility(t, g, g.Permanents(0)[1], 0)
	mustTapAbility(t, g, prairie, 0)

	if got, want := mustPlayer(t, g, 0).ManaPool, (model.Mana{model.ColorGreen: 1, model.ColorWhite: 1}); got != want {
		t.Errorf("player 0's pool = %v, want %v", got, want)
	}
}
