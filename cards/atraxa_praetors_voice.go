package cards

import "mtg-engine/model"

// Flying, vigilance, deathtouch, lifelink. At the beginning of your end step, proliferate.
func atraxaPraetorsVoice() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:       "Atraxa, Praetors' Voice",
		ManaCost:   model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1, model.ColorBlack: 1, model.ColorGreen: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: []string{phyrexian, "Angel", "Horror"},
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordVigilance, model.KeywordDeathtouch, model.KeywordLifelink),
		Power:    4, Toughness: 4,
		Triggered: []model.TriggeredAbility{proliferateAt{atYour{step: model.StepEnd}}},
	})
}

type proliferateAt struct{ atYour }

func (proliferateAt) Resolve(ctx model.Ctx) { ctx.Proliferate() }
