package cards

import (
	"mtg-engine/engine"
	"mtg-engine/model"
)

// Exile target creature. Its controller gains life equal to its power.
func swordsToPlowshares() *engine.OracleCard {
	return engine.Instant(engine.CopiableValues{
		Name: "Swords to Plowshares", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
	}, engine.NewSpellAbility(func(ctx engine.Ctx) {
		target := ctx.Target(0).Object
		ctx.Exile(target)
		creature := ctx.Object(target) // as it last was (608.2h)
		ctx.GainLife(creature.Power, creature.Controller)
	}).Targeting(engine.TargetSpec{Kind: model.TargetKindPermanent, Filter: creature()}))
}
