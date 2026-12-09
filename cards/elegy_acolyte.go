package cards

import "mtg-engine/model"

// Lifelink.
// Whenever one or more creatures you control deal combat damage to a player, you draw a card and lose 1 life.
// Void — At the beginning of your end step, if a nonland permanent left the battlefield this turn or a spell was warped this turn,
// create a 2/2 colorless Robot artifact creature token.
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
