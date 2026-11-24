package cards

import "mtg-engine/model"

func zulaportCutthroat() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Zulaport Cutthroat", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Rogue", "Ally"), Power: 1, Toughness: 1,
		Triggered: []model.TriggeredAbility{model.NewTriggeredAbility(zulaportDrains{})},
	})
}

// Whenever Zulaport Cutthroat or another creature you control dies, each opponent loses 1 life and you gain 1 life.
type zulaportDrains struct {
	model.Dies[creatureYouControl] // this one included
}

func (zulaportDrains) Resolve(ctx model.Ctx, _ model.LeftZone) {
	ctx.LoseLife(1, ctx.Opponents()...)
	ctx.GainLife(1, ctx.You())
}
