package cards

import "mtg-engine/model"

// Toxic 1.
// Whenever a creature you control becomes the target of a spell, target opponent gets a poison counter.
func veneratedRotpriest() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Venerated Rotpriest", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, druid), Toxic: 1, Power: 1, Toughness: 2,
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.BecomesTargetOfASpell(creatureYouControl()), func(ctx model.Ctx) {
				ctx.GetCounters(model.CounterKindPoison, 1, ctx.Target(0).Player)
			}).Targeting(model.TargetSpec{Kind: model.TargetKindPlayer, Filter: model.ObjectFilter{Controller: model.ControllerOpponent}}),
		},
	})
}
