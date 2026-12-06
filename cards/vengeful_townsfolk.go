package cards

import "mtg-engine/model"

func vengefulTownsfolk() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Vengeful Townsfolk", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 2},
		Oracle: "Whenever one or more other creatures you control die, put a +1/+1 counter on this creature.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Citizen"), Power: 3, Toughness: 3,
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.Dies(model.OneOrMore(another(creature())).ControlledBy(model.You())), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(1),
		},
	})
}
