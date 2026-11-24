package cards

import "mtg-engine/model"

// Whenever Zulaport Cutthroat or another creature you control dies, each opponent loses 1 life and you gain 1 life.
func zulaportCutthroat() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Zulaport Cutthroat", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Human", "Rogue", "Ally"), Power: 1, Toughness: 1,
		Triggered: []model.TriggeredAbility{
			model.Whenever(aCreatureYouControlDies(), func(ctx model.Ctx, _ model.LeftZone) {
				for _, p := range ctx.Opponents() {
					ctx.LoseLife(p, 1)
				}
				ctx.GainLife(ctx.You(), 1)
			}),
		},
	})
}
