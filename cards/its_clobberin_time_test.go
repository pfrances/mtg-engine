package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestItsClobberinTimeHasYourCreatureDamageAnOpponents checks "Target creature you control deals damage equal to its power to target creature an opponent controls.".
func TestItsClobberinTimeHasYourCreatureDamageAnOpponents(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"It's Clobberin' Time!"}, with(theirs("Steel Hellkite"), "Forest", "Forest", "Forest", "Hill Giant")...))
	yours := model.TargetObject(mustPermanentNamed(t, g, 0, "Hill Giant").ID)
	theirsT := model.TargetObject(mustPermanentNamed(t, g, 1, "Steel Hellkite").ID)
	cast := func(one, other model.Target) error {
		return g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{0}, Targets: [][]model.Target{{one}, {other}}})
	}

	for name, illegal := range map[string][2]model.Target{"an opponent's creature to deal it": {theirsT, theirsT}, "your creature to be dealt it": {yours, yours}} {
		if err := cast(illegal[0], illegal[1]); err == nil {
			t.Fatalf("CastSpell targeting %s returned no error", name)
		}
	}
	if err := cast(yours, theirsT); err != nil {
		t.Fatalf("CastSpell(0, It's Clobberin' Time!) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := [2]int{mustPermanentNamed(t, g, 1, "Steel Hellkite").Damage, mustPermanentNamed(t, g, 0, "Hill Giant").Damage}; got != [2]int{3, 0} {
		t.Errorf("damage on the Hellkite and the Giant = %v, want [3 0]", got)
	}
}

// TestItsClobberinTimeDestroysAnArtifactOrEnchantment checks "Destroy target artifact or enchantment.".
func TestItsClobberinTimeDestroysAnArtifactOrEnchantment(t *testing.T) {
	t.Parallel()

	for _, target := range []string{"Mind Stone", "Monologue Tax", "Hill Giant"} {
		g := mustGameAt(t, mainPhase([]string{"It's Clobberin' Time!"}, with(theirs(target), "Forest", "Forest", "Forest")...))

		err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{1}, Targets: [][]model.Target{{model.TargetObject(mustPermanentNamed(t, g, 1, target).ID)}}})

		if target == "Hill Giant" {
			if err == nil {
				t.Error("CastSpell targeting a creature to destroy returned no error")
			}
			continue
		}
		if err != nil {
			t.Fatalf("CastSpell targeting %s returned unexpected error: %v", target, err)
		}
		mustResolveStack(t, g)
		if got := countNamed(g, 1, target); got != 0 {
			t.Errorf("%s: %d left, want 0", target, got)
		}
	}
}
