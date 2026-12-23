package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule608_2h_PermanentsDestroyedTogetherAreKnownAsTheyAllWere checks 608.2h, 603.10a: the permanents Rout destroys leave the battlefield at once, so each is known
// as it last existed with all the others still there. Kudo, King Among Bears, which entered first, makes Hill Giant a 2/2 Bear, which it is last known as.
func TestRule608_2h_PermanentsDestroyedTogetherAreKnownAsTheyAllWere(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Kudo, King Among Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	white := model.ColorWhite
	mustCastWith(t, g, 0, "Rout", engine.CastChoices{}, model.ColorColorless, model.ColorColorless, model.ColorColorless, white, white)
	resolveStack(t, g)
	if got := permanentNames(g, 1); len(got) != 0 {
		t.Fatalf("Permanents(1) after Rout = %q, want none", got)
	}

	if got, want := []int{g.Power(giant), g.Toughness(giant)}, []int{2, 2}; !slices.Equal(got, want) || !engine.HasSubtype(g, giant, "Bear") {
		t.Errorf("the Hill Giant Rout destroyed is last %v, Bear %t, want a 2/2 Bear: it was destroyed with Kudo", got, engine.HasSubtype(g, giant, "Bear"))
	}
}

// TestRule608_2h_CardsPutOntoTheBattlefieldTogetherAreKnownAsTheyAllWere checks 608.2h, 603.10a: Open the Vaults returns player 0's Biotransference and Nyxborn Rollicker,
// an enchantment creature card, from their graveyard at once, so the Rollicker card is known as it left the graveyard with Biotransference still there, not an artifact,
// in whichever order the cards were put into the graveyard.
func TestRule608_2h_CardsPutOntoTheBattlefieldTogetherAreKnownAsTheyAllWere(t *testing.T) {
	t.Parallel()

	for _, order := range [][]string{{"Biotransference", "Nyxborn Rollicker"}, {"Nyxborn Rollicker", "Biotransference"}} {
		g := mustNewGameInMainPhase(t)
		for _, name := range order {
			engine.PutInGraveyard(g, 0, name)
		}
		card := g.Graveyard(0)[slices.Index(order, "Nyxborn Rollicker")]
		mustCastOpenTheVaults(t, g)

		if engine.HasType(g, card, model.CardTypeArtifact) {
			t.Errorf("put into the graveyard in the order %q, the Nyxborn Rollicker card that left it is last an artifact, want not: Biotransference left the graveyard with it", order)
		}
	}
}
