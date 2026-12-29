package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// restricted returns a 1/1 creature with the activated abilities, for a restriction no card of package cards has on a free ability.
func restricted(name string, abilities ...model.ActivatedAbility) *model.OracleCard {
	all := make([]model.Ability, len(abilities))
	for i, a := range abilities {
		all[i] = a
	}
	return model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Abilities: all,
	})
}

// TestRule602_5b_ActivationOnlyIfAConditionHolds checks 602.5, 602.5b: an ability whose condition doesn't hold can't begin to be activated and isn't listed,
// and it can once the condition holds.
func TestRule602_5b_ActivationOnlyIfAConditionHolds(t *testing.T) {
	t.Parallel()

	lifeAtLeast21 := model.ActivatedAbility{
		Condition: func(v model.View) bool { return v.Life(v.You()) >= 41 },
		Effect:    model.Do(func(model.Ctx) {}),
	}
	g := newPlayerGame(t, 0, nil, restricted("Test Sage", lifeAtLeast21))
	sage := engine.PutOntoBattlefield(g, 0, "Test Sage")

	if err := g.ActivateAbility(0, sage, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility() at 40 life = %v, want %v", err, engine.ErrCantActivateNow)
	}
	if listsActivation(g, 0, sage) {
		t.Errorf("Actions(0) at 40 life lists the ability, want it left out")
	}
	engine.SetLife(g, 0, 41)
	if !listsActivation(g, 0, sage) {
		t.Errorf("Actions(0) at 41 life leaves the ability out, want it listed")
	}
	mustActivateAbility(t, g, sage, 0)
}
