package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLokiCreatesATappedAndAttackingIllusionOfAnotherVillain checks "Whenever Loki attacks, create a tapped and attacking token that's a copy of another target
// Villain you control, except it isn't legendary and it's an Illusion in addition to its other types. Sacrifice that token at the beginning of the next end step.":
// the token is put onto the battlefield attacking (508.4), so it deals combat damage, and the exceptions are its copiable values (707.9b).
func TestLokiCreatesATappedAndAttackingIllusionOfAnotherVillain(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 30, Library: engine.NewLibrary("Island", "Island")}, {Life: 30, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{{Card: "Loki, the Deceiver"}, {Card: "Abomination, World Ravager"}},
	})
	mustAttackWithFirstAndResolve(t, g)

	permanents := g.Permanents(0)
	token := mustObject(t, g, permanents[len(permanents)-1])
	if !token.Token || token.Name != "Abomination, World Ravager" || !token.Tapped {
		t.Fatalf("Permanents(0) = %q, want a tapped token copy of Abomination last", names(g, permanents))
	}
	if token.Supertypes.Has(model.SupertypeLegendary) || !token.Subtypes.Has("Illusion") || !token.Subtypes.Has("Villain") {
		t.Errorf("the token is %v %v, want a nonlegendary Illusion Villain", token.Supertypes, token.Subtypes)
	}

	mustPassTo(t, g, 3, model.StepPostcombatMain)
	if player, _ := g.Player(1); player.Life != 30-4-10 {
		t.Errorf("Player(1).Life = %d after combat, want %d: Loki and the attacking token", player.Life, 30-4-10)
	}

	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)
	for _, id := range g.Permanents(0) {
		if mustObject(t, g, id).Token {
			t.Errorf("Permanents(0) = %q at the end step, want the token sacrificed", names(g, g.Permanents(0)))
		}
	}
}

// TestLokiCopiesOnlyAnotherVillainYouControl checks "another target Villain you control": not Loki, not a creature that is no Villain, and not an opponent's Villain.
func TestLokiCopiesOnlyAnotherVillainYouControl(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 30, Library: engine.NewLibrary("Island", "Island")}, {Life: 30, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{
			{Card: "Loki, the Deceiver"}, {Card: "Grizzly Bears"},
			{Card: "Abomination, World Ravager", Owner: 1, EnteredUnder: 1},
		},
	})
	mustAttackWithFirstAndResolve(t, g)

	if permanents := g.Permanents(0); len(permanents) != 2 {
		t.Errorf("Permanents(0) = %q, want no token", names(g, permanents))
	}
}

// TestLokiDrawsOnceAsVillainsYouControlDealCombatDamage checks "Whenever one or more Villains you control deal combat damage to a player, draw a card.": one card for
// both Loki and the token.
func TestLokiDrawsOnceAsVillainsYouControlDealCombatDamage(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 30, Library: engine.NewLibrary("Island", "Island")}, {Life: 30, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{{Card: "Loki, the Deceiver"}, {Card: "Abomination, World Ravager"}},
	})
	mustAttackWithFirstAndResolve(t, g)
	mustPassTo(t, g, 3, model.StepCombatDamage)
	mustResolveStack(t, g)

	if hand := g.Hand(0); len(hand) != 1 {
		t.Errorf("Hand(0) = %q after combat damage, want one card drawn", names(g, hand))
	}
}
