package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestIchorWellspringDrawsAsItEnters checks "When this artifact enters".
func TestIchorWellspringDrawsAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Ichor Wellspring"}, forests(2)...))

	if got := mustCastAndCount(t, g); got != 1 {
		t.Errorf("hand = %d cards, want 1", got)
	}
}

// TestIchorWellspringDrawsAsItIsPutIntoAGraveyardFromTheBattlefield checks "or is put into a graveyard from the battlefield".
func TestIchorWellspringDrawsAsItIsPutIntoAGraveyardFromTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Cleansing Nova"}, permanentsNamed("Ichor Wellspring", "Plains", "Plains", "Plains", "Plains", "Plains")...))
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{1}}); err != nil {
		t.Fatalf("CastSpell(0, Cleansing Nova) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := handSize(g); got != 1 {
		t.Errorf("hand = %d cards, want 1", got)
	}
}

// TestIchorWellspringDrawsNothingAsItIsExiled checks that leaving the battlefield for another zone than the graveyard isn't it.
func TestIchorWellspringDrawsNothingAsItIsExiled(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Anguished Unmaking"}, permanentsNamed("Ichor Wellspring", "Plains", "Swamp", "Plains")...))

	mustCast(t, g, "Anguished Unmaking", model.TargetObject(g.Permanents(0)[0]))
	mustResolveStack(t, g)

	if got := handSize(g); got != 0 {
		t.Errorf("hand = %d cards, want 0", got)
	}
}
