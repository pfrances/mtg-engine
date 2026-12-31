package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestMadameHydraMakesAVillainForAVillainSpell checks "Whenever you cast a Villain spell, create a 2/1 black Villain creature token with menace.".
func TestMadameHydraMakesAVillainForAVillainSpell(t *testing.T) {
	t.Parallel()

	for spell, want := range map[string]int{"The Frightful Four": 1, "Grizzly Bears": 0} {
		g := mustGameAt(t, mainPhase([]string{spell}, with(with(lands("Swamp", 4), "Forest"), "Madame Hydra")...))

		mustCast(t, g, spell)
		mustResolveStack(t, g)

		if got := countNamed(g, 0, "Villain Token"); got != want {
			t.Errorf("after %s, Villain tokens = %d, want %d", spell, got, want)
		}
		if want == 0 {
			continue
		}
		token := mustPermanentNamed(t, g, 0, "Villain Token")
		if !token.Keywords.Has(model.KeywordMenace) || !token.Subtypes.Has("Villain") || !token.Colors.Has(model.ColorBlack) || token.Power != 2 || token.Toughness != 1 {
			t.Errorf("the token is %d/%d %v %v %v, want a 2/1 black Villain with menace", token.Power, token.Toughness, token.Colors, token.Subtypes, token.Keywords)
		}
	}
}

// TestMadameHydraSeesNoVillainSpellOfAnOpponents checks the "you cast".
func TestMadameHydraSeesNoVillainSpellOfAnOpponents(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("The Frightful Four", []string{"Swamp", "Swamp", "Swamp", "Swamp"}, "Madame Hydra"))

	mustOpponentCastAndResolve(t, g)

	if got := countNamed(g, 0, "Villain Token"); got != 0 {
		t.Errorf("Villain tokens = %d, want 0", got)
	}
}
