package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAlchemistsRefugeLetsYouCastSpellsAsThoughTheyHadFlashThisTurn checks "{G}{U}, {T}: You may cast spells this turn as though they had flash.".
func TestAlchemistsRefugeLetsYouCastSpellsAsThoughTheyHadFlashThisTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepEnd,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Sol Ring", "Mind Stone"}, Library: engine.NewLibrary("Forest", "Forest")}, {Life: 20, Library: engine.NewLibrary("Forest", "Forest")}},
		Battlefield: permanentsNamed("Alchemist's Refuge", "Forest", "Island", "Island", "Island"),
	})

	mustActivate(t, g, "Alchemist's Refuge", 1, engine.CastChoices{})
	mustResolveStack(t, g)

	mustCast(t, g, "Sol Ring")
	mustResolveStack(t, g)
	mustPassTo(t, g, 4, model.StepUpkeep)
	g.PassPriority()
	err := g.CastSpell(0, mustInHand(t, g, "Mind Stone"), engine.CastChoices{})
	if !errors.Is(err, engine.ErrCantCastNow) {
		t.Errorf("CastSpell(0, Mind Stone) the next turn error = %v, want %v", err, engine.ErrCantCastNow)
	}
}
