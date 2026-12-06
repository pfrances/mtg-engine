package cards

import "mtg-engine/model"

// Toxic 1.
// Whenever a creature you control becomes the target of a spell, target opponent gets a poison counter.
func veneratedRotpriest() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Venerated Rotpriest", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}},
		Oracle: "Toxic 1 (Players dealt combat damage by this creature also get a poison counter.)\nWhenever a creature you control becomes the target of a spell, target opponent gets a poison counter.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, druid), Toxic: 1, Power: 1, Toughness: 2,
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.BecomesTheTargetOf(model.A(creatureYouControl()), model.A(model.ObjectFilter{})), model.On(model.TargetOpponent(), func(ctx model.Ctx, opponents []model.PlayerID) {
				ctx.GetCounters(model.CounterKindPoison, 1, opponents...)
			})).Paragraph(2),
		},
	})
}
