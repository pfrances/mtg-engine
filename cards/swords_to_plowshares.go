package cards

import "mtg-engine/model"

// Exile target creature. Its controller gains life equal to its power.
func swordsToPlowshares() *model.OracleCard {
	return model.Instant(model.Characteristics{
		Name: "Swords to Plowshares", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
	}, exileForLife{})
}

type exileForLife struct{}

func (exileForLife) Targets() []model.TargetSpec {
	return []model.TargetSpec{{Kind: model.TargetKindPermanent, Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}}
}

func (exileForLife) Resolve(ctx model.Ctx) {
	target := ctx.Target(0).Object
	ctx.Exile(target)
	creature := ctx.Object(target) // as it last was (608.2h)
	ctx.GainLife(creature.Controller, max(creature.Power, 0))
}
