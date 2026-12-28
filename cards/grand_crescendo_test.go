package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGrandCrescendoCreatesXCitizensAndMakesCreaturesIndestructible checks "Create X 1/1 green and white Citizen creature tokens. Creatures you control gain indestructible until end of turn.".
func TestGrandCrescendoCreatesXCitizensAndMakesCreaturesIndestructible(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Grand Crescendo"}}, {Life: 20}},
		Battlefield: append(permanentsNamed("Plains", "Plains", "Plains", "Plains", "Grizzly Bears"),
			engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}),
	})

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{X: 2}); err != nil {
		t.Fatalf("CastSpell(0, Grand Crescendo, {X: 2}) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := permanentsCount(g, "Citizen Token"); got != 2 {
		t.Errorf("%d Citizen tokens, want 2", got)
	}
	citizen := mustPermanentNamed(t, g, 0, "Citizen Token")
	if want := model.NewColors(model.ColorGreen, model.ColorWhite); citizen.Colors != want || citizen.Power != 1 || citizen.Toughness != 1 {
		t.Errorf("Citizen token is %d/%d %v, want 1/1 %v", citizen.Power, citizen.Toughness, citizen.Colors, want)
	}
	for _, p := range []model.PlayerID{0, 1} {
		bears := mustPermanentNamed(t, g, p, "Grizzly Bears")
		if got := bears.Keywords.Has(model.KeywordIndestructible); got != (p == 0) {
			t.Errorf("player %d's Grizzly Bears indestructible = %t, want %t", p, got, p == 0)
		}
	}
	if !citizen.Keywords.Has(model.KeywordIndestructible) {
		t.Error("the Citizen token isn't indestructible, want it to be: it is there as the spell has creatures gain it")
	}
}
