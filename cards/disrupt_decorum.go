package cards

import "mtg-engine/model"

func disruptDecorum() *model.OracleCard {
	notYours := creature()
	notYours.Controller = model.AnOpponent() // "you don't control": every other player is an opponent
	return model.Sorcery(face("Disrupt Decorum", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Goad(ctx.Permanents(notYours)...) })},
		},
	}))
}
