package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMonstrousOnslaughtDividesTheGreatestPowerAsItIsCast checks "X damage divided as you choose among any number of target creatures, where X is the greatest power".
func TestMonstrousOnslaughtDividesTheGreatestPowerAsItIsCast(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Monstrous Onslaught"}, with(append(forests(5), opponents("Gigantosaurus")...), "Hill Giant")...))

	if got := g.CastOptions(0, g.Hand(0)[0], engine.CastChoices{}).Modes[0].Targets[0].Divide; got != 3 {
		t.Errorf("damage divided = %d, want 3", got)
	}
}

// TestMonstrousOnslaughtDealsTheDamageAsDivided checks "Monstrous Onslaught deals X damage divided as you choose".
func TestMonstrousOnslaughtDealsTheDamageAsDivided(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Monstrous Onslaught"}, with(append(forests(5), opponents("Gigantosaurus")...), "Hill Giant")...))
	theirs := mustPermanentNamed(t, g, 1, "Gigantosaurus").ID

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(theirs)}}, Division: [][]int{{3}}}); err != nil {
		t.Fatalf("CastSpell(0, Monstrous Onslaught) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 1, "Gigantosaurus").Damage; got != 3 {
		t.Errorf("damage on Gigantosaurus = %d, want 3", got)
	}
}
