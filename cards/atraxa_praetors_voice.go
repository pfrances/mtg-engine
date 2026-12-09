package cards

import "mtg-engine/model"

// Flying, vigilance, deathtouch, lifelink. At the beginning of your end step, proliferate.
func atraxaPraetorsVoice() *model.OracleCard {
	return model.Permanent(face("Atraxa, Praetors' Voice", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordVigilance, model.KeywordDeathtouch, model.KeywordLifelink),
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(model.Ctx.Proliferate)).Paragraph(2),
		},
	}))
}
