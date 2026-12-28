package cards

import (
	"slices"

	"mtg-engine/model"
)

func promiseOfLoyalty() *model.OracleCard {
	return model.Sorcery(face("Promise of Loyalty", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				vowed := vowOneCreatureEach(ctx)
				theRest := where(creature(), func(_ model.View, o model.Object) bool { return !slices.Contains(vowed, o.ID) })
				ctx.SacrificeChosen(len(ctx.Permanents(theRest)), theRest, ctx.Players()...)
				for _, id := range vowed {
					ctx.Create(model.ForAsLongAs(hasVowCounter(id)), model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects{id}, Mod: model.CantAttackYou{}}}})
				}
			})},
		},
	}))
}

// vowOneCreatureEach has each player choose a creature they control, in APNAP order (101.4), puts a vow counter on each of those at once and returns them.
func vowOneCreatureEach(ctx model.Ctx) []model.ObjectID {
	var vowed []model.ObjectID
	for _, p := range ctx.Players() {
		if id, ok := ctx.Choose(p, model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindVow}, ctx.Permanents(controlledBy(p, creature()))); ok {
			vowed = append(vowed, id)
		}
	}
	ctx.ControllersPutCounters(model.CounterKindVow, 1, vowed...)
	return vowed
}

func hasVowCounter(id model.ObjectID) func(v model.View) bool {
	return func(v model.View) bool { return v.Object(id).Counters.Of(model.CounterKindVow) > 0 }
}
