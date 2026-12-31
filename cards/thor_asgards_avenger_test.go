package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const thor = "Thor, Asgard's Avenger"

// TestThorAddsOneDamageToAnOpponentAndTheirPermanents checks "Flying" and "If another source you control would deal damage to an opponent or a permanent an
// opponent controls, it deals that much damage plus 1 instead.".
func TestThorAddsOneDamageToAnOpponentAndTheirPermanents(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Lightning Bolt", "Lightning Bolt", "Lightning Bolt"}, with(theirs("Serra Angel"), thor, "Mountain", "Mountain", "Mountain")...))
	if !mustPermanentNamed(t, g, 0, thor).Keywords.Has(model.KeywordFlying) {
		t.Errorf("%s doesn't have flying", thor)
	}

	mustCast(t, g, "Lightning Bolt", model.TargetPlayer(1))
	mustResolveStack(t, g)
	mustCast(t, g, "Lightning Bolt", model.TargetObject(mustPermanentNamed(t, g, 1, "Serra Angel").ID))
	mustResolveStack(t, g)
	mustCast(t, g, "Lightning Bolt", model.TargetPlayer(0))
	mustResolveStack(t, g)

	if got := lifeOfEach(g); got[0] != 17 || got[1] != 16 {
		t.Errorf("life = %v, want 17 and 16", got)
	}
	if got := countNamed(g, 1, "Serra Angel"); got != 0 {
		t.Errorf("Serra Angel permanents = %d, want 0: 4 damage is lethal", got)
	}
}

// TestThorDoesNotAddToHisOwnDamageNorAnOpponentsSource checks "another source you control".
func TestThorDoesNotAddToHisOwnDamageNorAnOpponentsSource(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed(thor)...))
	mustAttackWith(t, g, []string{thor}, []model.PlayerID{1})
	if got := mustPlayer(t, g, 1).Life; got != 16 {
		t.Errorf("Life(1) = %d, want 16", got)
	}

	s := opponentsTurn("Lightning Bolt", []string{"Mountain"}, thor)
	other := mustGameChoosingAt(t, targeting{}, s)
	if err := other.CastSpell(1, other.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err != nil {
		t.Fatalf("CastSpell(1, Lightning Bolt) returned unexpected error: %v", err)
	}
	mustResolveStack(t, other)
	if got := mustPlayer(t, other, 1).Life; got != 17 {
		t.Errorf("Life(1) = %d, want 17", got)
	}
}

// TestThorAddsNoDamageToYourOwnPermanents checks "an opponent or a permanent an opponent controls": your Angel survives your Bolt.
func TestThorAddsNoDamageToYourOwnPermanents(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Lightning Bolt"}, permanentsNamed(thor, "Serra Angel", "Mountain")...))

	mustCast(t, g, "Lightning Bolt", model.TargetObject(mustPermanentNamed(t, g, 0, "Serra Angel").ID))
	mustResolveStack(t, g)

	mustPermanentNamed(t, g, 0, "Serra Angel")
}
