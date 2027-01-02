package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
)

// TestAncientZigguratManaCastsCreatureSpellsOnly checks "{T}: Add one mana of any color. Spend this mana only to cast a creature spell.".
func TestAncientZigguratManaCastsCreatureSpellsOnly(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Sol Ring", "Llanowar Elves"}, permanentsNamed("Ancient Ziggurat")...))

	if err := g.CastSpell(0, mustInHand(t, g, "Sol Ring"), engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(0, Sol Ring) error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
	mustCast(t, g, "Llanowar Elves")
}
