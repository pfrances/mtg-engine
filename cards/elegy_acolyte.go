package cards

import "mtg-engine/model"

func elegyAcolyte() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Elegy Acolyte", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordLifelink),
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(model.OneOrMore(creature()).ControlledBy(model.You()), model.APlayer()), model.Do(func(ctx model.Ctx) {
				ctx.Draw(1, ctx.You())
				ctx.LoseLife(1, ctx.You())
			})).Paragraph(2),
		},
	})), "its void ability: the engine doesn't record what left the battlefield or was warped this turn")
}
