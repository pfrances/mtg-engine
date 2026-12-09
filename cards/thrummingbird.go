package cards

import "mtg-engine/model"

func thrummingbird() *model.OracleCard {
	return model.Permanent(face("Thrummingbird", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), model.Do(model.Ctx.Proliferate)).Paragraph(2),
		},
	}))
}
