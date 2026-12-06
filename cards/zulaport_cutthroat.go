package cards

import "mtg-engine/model"

// Whenever Zulaport Cutthroat or another creature you control dies, each opponent loses 1 life and you gain 1 life.
func zulaportCutthroat() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Zulaport Cutthroat", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 1},
		Oracle: "Whenever this creature or another creature you control dies, each opponent loses 1 life and you gain 1 life.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Rogue", "Ally"), Power: 1, Toughness: 1,
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.Dies(model.A(creatureYouControl())), model.Do(func(ctx model.Ctx) {
				ctx.LoseLife(1, ctx.Opponents()...)
				ctx.GainLife(1, ctx.You())
			})).Paragraph(1),
		},
	})
}
