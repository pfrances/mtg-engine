package cards

import "mtg-engine/model"

// Flying, vigilance, deathtouch, lifelink.
func atraxaPraetorsVoice() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:       "Atraxa, Praetors' Voice",
		ManaCost:   model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1, model.ColorBlack: 1, model.ColorGreen: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Angel", "Horror"),
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordVigilance, model.KeywordDeathtouch, model.KeywordLifelink),
		Power:    4, Toughness: 4,
		Triggered: []model.TriggeredAbility{model.NewTriggeredAbility(atraxaProliferates{})},
	})
}

// At the beginning of your end step, proliferate.
type atraxaProliferates struct {
	model.BeginningOfYour[model.EndStep]
	proliferates[model.StepBegan]
}
