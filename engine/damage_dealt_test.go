package engine_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule611_3a_AStaticAbilityFollowsTheDamageAPlayerWasDealt checks 611.3a, 120.3b: an effect of a static ability that reads the damage dealt to a player this turn
// applies as soon as infect damage is dealt, which changes no life total.
func TestRule611_3a_AStaticAbilityFollowsTheDamageAPlayerWasDealt(t *testing.T) {
	t.Parallel()

	wounded := func(v model.View, o model.Object) bool { return o.ID == v.Source() && v.DamageDealtTo(1) > 0 }
	witness := model.Permanent(model.CopiableValues{
		Name: "Test Witness", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Where: wounded}},
			Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2})}},
		}}},
	})
	poisoner := model.Permanent(model.CopiableValues{
		Name: "Test Poisoner", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Keywords: model.NewKeywordSet(model.KeywordInfect),
	})
	g := mustPerformStart(t, mustCatalog(t, witness, poisoner), nil, nil, []string{"Test Witness", "Test Poisoner"}, nil)
	id := g.Permanents(0)[0]
	if got, _ := g.Object(id); got.Power != 1 {
		t.Fatalf("Test Witness' power = %d before any damage, want 1", got.Power)
	}

	mustAttackUnblocked(t, g, model.Attack{Attacker: g.Permanents(0)[1], Defender: 1})
	mustDealCombatDamage(t, g)

	if got, _ := g.Object(id); got.Power != 3 {
		t.Errorf("Test Witness' power = %d once player 1 was dealt infect damage, want 3", got.Power)
	}
}
