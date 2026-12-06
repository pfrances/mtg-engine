package cards

import "mtg-engine/model"

// Flying, vigilance, deathtouch, lifelink. At the beginning of your end step, proliferate.
func atraxaPraetorsVoice() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:       "Atraxa, Praetors' Voice",
		Oracle:     "Flying, vigilance, deathtouch, lifelink\nAt the beginning of your end step, proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
		ManaCost:   model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1, model.ColorBlack: 1, model.ColorGreen: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Angel", "Horror"),
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordVigilance, model.KeywordDeathtouch, model.KeywordLifelink),
		Power:    4, Toughness: 4,
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(model.Ctx.Proliferate)).Paragraph(2),
		},
	})
}
