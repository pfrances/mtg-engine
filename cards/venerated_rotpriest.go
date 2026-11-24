package cards

import "mtg-engine/model"

// Toxic 1.
func veneratedRotpriest() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Venerated Rotpriest", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, druid), Toxic: 1, Power: 1, Toughness: 2,
		Triggered: []model.TriggeredAbility{model.NewTriggeredAbility(rotpriestPoisons{})},
	})
}

// Whenever a creature you control becomes the target of a spell, target opponent gets a poison counter.
type rotpriestPoisons struct {
	model.BecomesTargetOfASpell[creatureYouControl]
}

func (rotpriestPoisons) Targets() []model.TargetSpec {
	return []model.TargetSpec{{Kind: model.TargetKindPlayer, Filter: model.ObjectFilter{Controller: model.ControllerOpponent}}}
}

func (rotpriestPoisons) Resolve(ctx model.Ctx, _ model.BecameTarget) {
	ctx.GetCounters(model.CounterKindPoison, 1, ctx.Target(0).Player)
}
