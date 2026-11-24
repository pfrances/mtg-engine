package cards

import (
	"mtg-engine/engine"
	"mtg-engine/model"
	"mtg-engine/trigger"
)

// Flying, vigilance, deathtouch, lifelink. At the beginning of your end step, proliferate.
func atraxaPraetorsVoice() *engine.OracleCard {
	return engine.Permanent(engine.CopiableValues{
		Name:       "Atraxa, Praetors' Voice",
		ManaCost:   model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1, model.ColorBlack: 1, model.ColorGreen: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Angel", "Horror"),
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordVigilance, model.KeywordDeathtouch, model.KeywordLifelink),
		Power:    4, Toughness: 4,
		Triggered: []engine.TriggeredAbility{
			engine.Whenever(trigger.BeginningOfYour(model.StepEnd), engine.Ctx.Proliferate),
		},
	})
}
