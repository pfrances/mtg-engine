package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule603_7b_ADelayedTriggeredAbilityWithAStatedDurationTriggersEachTime checks 603.7b, 514.2: a delayed triggered ability that lasts this turn triggers
// each time its event happens, and no more once the turn's cleanup step has ended it.
func TestRule603_7b_ADelayedTriggeredAbilityWithAStatedDurationTriggersEachTime(t *testing.T) {
	t.Parallel()

	welcome := model.Instant(model.CopiableValues{
		Name: "Test Welcome", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}}, Types: model.NewTypeSet(model.CardTypeInstant),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			creature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
			ctx.CreateDelayedTriggerThisTurn(model.Whenever(model.Enters(model.A(creature)), gainLife(1)))
		})}},
	})
	g := mustNewGameInMainPhase(t)
	engine.AddMana(g, 0, model.ColorGreen)
	if err := g.CastSpell(0, engine.PutCardInHand(g, 0, welcome), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Test Welcome) returned unexpected error: %v", err)
	}
	passAll(t, g)

	life := g.Life(0)

	for range 2 {
		mustCastDef(t, g, healerDef(), model.ColorGreen)
		mustResolveStack(t, g)
	}
	if got := g.Life(0); got != life+2 {
		t.Errorf("Life(0) = %d after two creatures entered this turn, want %d", got, life+2)
	}

	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustCastDef(t, g, healerDef(), model.ColorGreen)
	mustResolveStack(t, g)
	if got := g.Life(0); got != life+2 {
		t.Errorf("Life(0) = %d after a creature entered the next turn, want %d", got, life+2)
	}
}
