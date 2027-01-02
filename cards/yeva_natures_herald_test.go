package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestYevaLetsYouCastGreenCreatureSpellsAsThoughTheyHadFlash checks "You may cast green creature spells as though they had flash.": of green creature spells alone, and yours.
func TestYevaLetsYouCastGreenCreatureSpellsAsThoughTheyHadFlash(t *testing.T) {
	t.Parallel()

	for card, want := range map[string]bool{"Grizzly Bears": true, "Youthful Knight": false} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Active: 1, Step: model.StepUpkeep,
			Players:     []engine.PlayerStart{{Life: 20, Hand: []string{card}}, {Life: 20, Library: engine.NewLibrary("Island")}},
			Battlefield: permanentsNamed("Yeva, Nature's Herald", "Forest", "Forest", "Plains", "Plains"),
		})
		mustPass(t, g, 1)

		if got := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}) == nil; got != want {
			t.Errorf("player 0 casts %s on an opponent's upkeep: %v, want %v", card, got, want)
		}
	}
}

// TestYevaGivesAnOpponentNoFlash checks "You may cast": an opponent can't cast a green creature spell on your turn.
func TestYevaGivesAnOpponentNoFlash(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20, Hand: []string{"Grizzly Bears"}}},
		Battlefield: append(permanentsNamed("Yeva, Nature's Herald"), opponents("Forest", "Forest")...),
	})
	mustPass(t, g, 0)

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err == nil {
		t.Error("CastSpell(1, Grizzly Bears) on player 0's upkeep returned no error")
	}
}
