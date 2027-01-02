package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
)

// TestAbundantCountrysideManaOfAnyColorCastsCreatureSpellsOnly checks "{T}: Add one mana of any color. Spend this mana only to cast a creature spell.".
func TestAbundantCountrysideManaOfAnyColorCastsCreatureSpellsOnly(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Opt", "Llanowar Elves"}, permanentsNamed("Abundant Countryside")...))

	err := g.CastSpell(0, mustInHand(t, g, "Opt"), engine.CastChoices{})
	if !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(0, Opt) error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	mustCast(t, g, "Llanowar Elves")
}

// TestAbundantCountrysideCreatesAShapeshifter checks "{6}, {T}: Create a 1/1 colorless Shapeshifter creature token with changeling.".
func TestAbundantCountrysideCreatesAShapeshifter(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Abundant Countryside", "Island", "Island", "Island", "Island", "Island", "Island")...))

	mustActivate(t, g, "Abundant Countryside", 2, engine.CastChoices{})
	mustResolveStack(t, g)

	token := mustPermanentNamed(t, g, 0, "Shapeshifter Token")
	if token.Power != 1 || token.Toughness != 1 || !token.Subtypes.Has("Goblin") {
		t.Errorf("Shapeshifter is %d/%d, a Goblin %t, want a 1/1 of every creature type", token.Power, token.Toughness, token.Subtypes.Has("Goblin"))
	}
}
