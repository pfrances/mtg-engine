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

// onceEachTurn is "{0}: Do nothing. Activate only once each turn.".
func onceEachTurn() model.ActivatedAbility {
	return model.ActivatedAbility{OncePerTurn: true, Effect: model.Do(func(model.Ctx) {})}
}

// TestRule602_5b_OnceEachTurnStaysWithTheObjectAsItsControllerChanges checks 602.5b: an ability activated this turn can't be activated again, even by a new
// controller of the object, and it can on the next turn.
func TestRule602_5b_OnceEachTurnStaysWithTheObjectAsItsControllerChanges(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, restricted("Test Sage", onceEachTurn()))
	sage := engine.PutOntoBattlefield(g, 0, "Test Sage")
	mustActivateAbility(t, g, sage, 0)
	resolveStack(t, g)

	if err := g.ActivateAbility(0, sage, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility() a second time = %v, want %v", err, engine.ErrCantActivateNow)
	}
	if listsActivation(g, 0, sage) {
		t.Errorf("Actions(0) lists the ability activated this turn, want it left out")
	}
	engine.Create(g, sage, 1, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{sage}, Mods: []model.Mod{model.GainControl{}}})
	mustPassToPlayer(t, g, 1)
	if err := g.ActivateAbility(1, sage, 0, engine.CastChoices{}); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility() by the new controller = %v, want %v", err, engine.ErrCantActivateNow)
	}
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 1)
	mustActivateAbility(t, g, sage, 0)
}

// TestRule602_5c_EachInstanceOfARestrictedAbilityHasItsOwnUse checks 602.5c: of two identically worded abilities of an object, activating one leaves the other to be activated.
func TestRule602_5c_EachInstanceOfARestrictedAbilityHasItsOwnUse(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, restricted("Test Twin", onceEachTurn(), onceEachTurn()))
	twin := engine.PutOntoBattlefield(g, 0, "Test Twin")
	mustActivateAbility(t, g, twin, 0)
	resolveStack(t, g)

	mustActivateAbility(t, g, twin, 1)
	resolveStack(t, g)

	for i := range 2 {
		if err := g.ActivateAbility(0, twin, i, engine.CastChoices{}); !errors.Is(err, engine.ErrCantActivateNow) {
			t.Errorf("ActivateAbility(%d) a second time = %v, want %v", i, err, engine.ErrCantActivateNow)
		}
	}
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	mustActivateAbility(t, g, twin, 1)
	resolveStack(t, g)
	mustPassToPlayer(t, g, 0)
	mustActivateAbility(t, g, twin, 0) // its use was of the last turn
}
