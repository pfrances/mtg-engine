package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule606_2_AProhibitionOfLoyaltyAbilitiesLeavesOtherAbilities checks 606.2, 602.5: a loyalty ability is an activated ability with a loyalty symbol in its cost,
// and a prohibition of activating loyalty abilities forbids no other of the same permanent.
func TestRule606_2_AProhibitionOfLoyaltyAbilitiesLeavesOtherAbilities(t *testing.T) {
	t.Parallel()

	ban := model.Permanent(model.CopiableValues{
		Name: "Test Ban", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
			Scope: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypePlaneswalker)}},
			Mod:   model.ActivationProhibition{LoyaltyAbilities: true, Text: "Players can't activate planeswalkers' loyalty abilities."},
		}}}}},
	})
	walker := model.Permanent(model.CopiableValues{
		Name: "Test Walker", Types: model.NewTypeSet(model.CardTypePlaneswalker), Loyalty: 3,
		Abilities: []model.Ability{
			model.LoyaltyAbility(1, gainLife(1)),
			model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: gainLife(1)},
		},
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, ban, walker)}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Test Ban"},
		engine.Permanent{Card: "Test Walker", Counters: model.CountersOf(model.CounterKindLoyalty, 3)}))
	id := g.Permanents(0)[1]

	if err := g.ActivateAbility(0, id, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrCantActivate) {
		t.Errorf("ActivateAbility(0, Test Walker, 0) = %v, want %v", err, engine.ErrCantActivate)
	}
	if err := g.ActivateAbility(0, id, 1, engine.CastChoices{}); err != nil {
		t.Errorf("ActivateAbility(0, Test Walker, 1) returned unexpected error: %v", err)
	}
}
