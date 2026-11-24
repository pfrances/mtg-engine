package cards

import "mtg-engine/model"

// Exile target creature. Its controller gains life equal to its power.
func swordsToPlowshares() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Swords to Plowshares", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
	}, model.NewSpellAbility(func(ctx model.Ctx) {
		target := ctx.Target(0).Object
		ctx.Exile(target)
		creature := ctx.Object(target) // as it last was (608.2h)
		ctx.GainLife(creature.Controller, max(creature.Power, 0))
	}).Targeting(model.TargetSpec{Kind: model.TargetKindPermanent, Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}))
}
