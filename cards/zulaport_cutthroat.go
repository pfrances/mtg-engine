package cards

import (
	"mtg-engine/engine"
	"mtg-engine/model"
	"mtg-engine/trigger"
)

// Whenever Zulaport Cutthroat or another creature you control dies, each opponent loses 1 life and you gain 1 life.
func zulaportCutthroat() *engine.OracleCard {
	return engine.Permanent(engine.CopiableValues{
		Name: "Zulaport Cutthroat", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Rogue", "Ally"), Power: 1, Toughness: 1,
		Triggered: []engine.TriggeredAbility{
			engine.Whenever(trigger.Dies(creatureYouControl()), func(ctx engine.Ctx) { // this one included
				ctx.LoseLife(1, ctx.Opponents()...)
				ctx.GainLife(1, ctx.You())
			}),
		},
	})
}
