package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBiteDownHasYourCreatureDealDamageEqualToItsPower checks "Target creature you control deals damage equal to its power to target creature or planeswalker you don't control.".
func TestBiteDownHasYourCreatureDealDamageEqualToItsPower(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Bite Down"}, with(append(forests(2), opponents("Gigantosaurus")...), "Hill Giant")...))
	yours := mustPermanentNamed(t, g, 0, "Hill Giant").ID
	theirs := mustPermanentNamed(t, g, 1, "Gigantosaurus").ID

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(yours)}, {model.TargetObject(theirs)}}}); err != nil {
		t.Fatalf("CastSpell(0, Bite Down) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 1, "Gigantosaurus").Damage; got != 3 {
		t.Errorf("damage on Gigantosaurus = %d, want 3", got)
	}
}

// TestBiteDownTargetsNoCreatureOfYoursToDealDamageTo checks "creature or planeswalker you don't control".
func TestBiteDownTargetsNoCreatureOfYoursToDealDamageTo(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Bite Down"}, with(forests(2), "Hill Giant", "Grizzly Bears")...))

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{
		{model.TargetObject(mustPermanentNamed(t, g, 0, "Hill Giant").ID)}, {model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID)},
	}}); err == nil {
		t.Error("CastSpell(0, Bite Down) at a creature of yours returned no error")
	}
}

// TestBiteDownHasNoCreatureOfAnOpponentsDealDamage checks "target creature you control".
func TestBiteDownHasNoCreatureOfAnOpponentsDealDamage(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Bite Down"}, append(forests(2), opponents("Hill Giant", "Grizzly Bears")...)...))

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{
		{model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID)}, {model.TargetObject(mustPermanentNamed(t, g, 1, "Grizzly Bears").ID)},
	}}); err == nil {
		t.Error("CastSpell(0, Bite Down) with an opponent's creature to deal the damage returned no error")
	}
}
