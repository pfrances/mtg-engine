package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGrandColiseumDealsDamageForColoredManaOnly checks "{T}: Add {C}." and "{T}: Add one mana of any color. This land deals 1 damage to you.".
func TestGrandColiseumDealsDamageForColoredManaOnly(t *testing.T) {
	t.Parallel()

	for ability, want := range map[int]int{1: 20, 2: 19} {
		g := mustGameAt(t, mainPhase(nil, permanentsNamed("Grand Coliseum")...))

		if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Ability: ability, Color: model.ColorBlack}); err != nil {
			t.Fatalf("TapForMana(0, Grand Coliseum, ability %d) returned unexpected error: %v", ability, err)
		}

		if got := mustPlayer(t, g, 0).Life; got != want {
			t.Errorf("after ability %d, Player(0).Life = %d, want %d", ability, got, want)
		}
	}
}
