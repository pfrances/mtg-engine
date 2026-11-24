package cards

import "mtg-engine/model"

func swordsToPlowshares() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Swords to Plowshares", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
	}, swordsExiles{})
}

// Exile target creature. Its controller gains life equal to its power.
type swordsExiles struct{ model.Spell }

func (swordsExiles) Targets() []model.TargetSpec {
	return []model.TargetSpec{{Kind: model.TargetKindPermanent, Filter: filter[creature]()}}
}

func (swordsExiles) Resolve(ctx model.Ctx) {
	target := ctx.Target(0).Object
	ctx.Exile(target)
	exiled := ctx.Object(target) // as it last was (608.2h)
	ctx.GainLife(exiled.Power, exiled.Controller)
}
