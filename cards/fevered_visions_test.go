package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFeveredVisionsDrawsAndDamagesAnOpponentWithFourCards checks "At the beginning of each player's end step, that player draws a card. If the player is your opponent and has four or more cards in hand, this enchantment deals 2 damage to that player.".
func TestFeveredVisionsDrawsAndDamagesAnOpponentWithFourCards(t *testing.T) {
	t.Parallel()

	for held, want := range map[int]int{1: 20, 2: 18} {
		hand := slices.Repeat([]string{"Island"}, held)
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players: []engine.PlayerStart{
				{Life: 20, Hand: []string{"Island", "Island", "Island", "Island"}, Library: engine.NewLibrary("Island")},
				{Life: 20, Hand: hand, Library: engine.NewLibrary("Island", "Island")},
			},
			Battlefield: permanentsNamed("Fevered Visions"),
		})

		mustPassTo(t, g, 4, model.StepUpkeep)
		if got, want := [2]int{mustPlayer(t, g, 0).Life, len(g.Hand(0))}, [2]int{20, 5}; got != want {
			t.Errorf("player 0's life and cards in hand = %v, want %v: they are not their own opponent", got, want)
		}

		mustPassTo(t, g, 4, model.StepEnd)
		mustResolveStack(t, g)

		if got := mustPlayer(t, g, 1).Life; got != want {
			t.Errorf("with %d cards held, Player(1).Life = %d, want %d", held, got, want)
		}
	}
}
