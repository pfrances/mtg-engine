package engine_test

// What an attacking creature attacks, as the layers read it (506.4c, 611.3a).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule506_4c_WhatAStaticAbilityReadsIsComputedAgainOnceTheAttackedPlaneswalkerIsRemovedFromCombat checks 506.4c and 611.3a: a creature that gets +5/+0 while it
// attacks something no longer does once its planeswalker changes controllers.
func TestRule506_4c_WhatAStaticAbilityReadsIsComputedAgainOnceTheAttackedPlaneswalkerIsRemovedFromCombat(t *testing.T) {
	t.Parallel()

	whileAttacking := model.Dynamic(func(v model.View, o model.Object) model.PT {
		if _, ok := v.Attacked(o.ID); ok {
			return model.PT{Power: 5}
		}
		return model.PT{}
	})
	raider := model.Permanent(model.CopiableValues{Name: "Raider", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 9, Abilities: []model.Ability{
		model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{This: true}}, Mods: []model.Mod{model.ModifyPT{PT: whileAttacking}}}},
	}})
	walker := model.Permanent(model.CopiableValues{Name: "Test Walker", Types: model.NewTypeSet(model.CardTypePlaneswalker), Loyalty: 3})
	seize := instant("Seize", model.On(anyPermanent(), func(ctx model.Ctx, ids []model.ObjectID) {
		ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(ids), Mods: []model.Mod{model.GainControl{}}})
	}))
	cfg, decks := testConfig(t, raider, walker, seize)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	r := engine.PutOntoBattlefield(g, 0, "Raider")
	w := engine.PutOntoBattlefield(g, 1, "Test Walker")
	engine.PutCounters(g, w, model.CounterKindLoyalty, 3)
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: r, Defender: 1, Planeswalker: w})
	if o, _ := g.Object(r); o.Power != 6 {
		t.Fatalf("power of the attacking Raider = %d, want 6", o.Power)
	}

	mustCastWith(t, g, 0, "Seize", engine.CastChoices{Targets: oneEach(model.TargetObject(w))})
	mustResolveStack(t, g)

	if o, _ := g.Object(r); o.Power != 1 {
		t.Errorf("power once it attacks nothing = %d, want 1", o.Power)
	}
}
