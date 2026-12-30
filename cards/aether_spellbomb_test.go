package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"

	"mtg-engine/model"
)

// TestAetherSpellbombReturnsACreature checks "{U}, Sacrifice this artifact: Return target creature to its owner's hand.".
func TestAetherSpellbombReturnsACreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Aether Spellbomb", "Island"), theirs("Grizzly Bears")...)...))

	mustActivateAndResolve(t, g, "Aether Spellbomb", 0, model.TargetObject(g.Permanents(1)[0]))

	if got := names(g, g.Hand(1)); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("Hand(1) = %q, want Grizzly Bears", got)
	}
	if got := countNamed(g, 0, "Aether Spellbomb"); got != 0 {
		t.Error("Aether Spellbomb is still there, want it sacrificed")
	}
}

// TestAetherSpellbombDrawsACard checks "{1}, Sacrifice this artifact: Draw a card.".
func TestAetherSpellbombDrawsACard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Aether Spellbomb", "Forest")...))

	mustActivateAndResolve(t, g, "Aether Spellbomb", 1)

	if got := handSize(g); got != 1 {
		t.Errorf("hand = %d cards, want 1", got)
	}
}

// TestAetherSpellbombReturnsNothingWithoutBlueMana checks "{U}": a Forest doesn't pay it.
func TestAetherSpellbombReturnsNothingWithoutBlueMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed("Aether Spellbomb", "Forest"), theirs("Grizzly Bears")...)...))

	assertCantActivate(t, g, "Aether Spellbomb", 0, targetingObject(g.Permanents(1)[0]))
}

// TestAetherSpellbombDrawsNothingWithoutMana checks "{1}".
func TestAetherSpellbombDrawsNothingWithoutMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Aether Spellbomb")...))

	assertCantActivate(t, g, "Aether Spellbomb", 1, engine.CastChoices{})
}
