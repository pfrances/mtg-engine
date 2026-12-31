package cards

import "mtg-engine/model"

func endlessRanksOfHYDRA() *model.OracleCard {
	yourCommander := youOwn(commander())
	back := model.Do(func(ctx model.Ctx) {
		if ctx.MayPayMana(ctx.You(), cost(1, black)) {
			ctx.ReturnToHand(ctx.Source())
		}
	})
	return model.Sorcery(face("Endless Ranks of HYDRA", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.CreateTokens(villainToken(), len(ctx.Opponents())) })},
			// "Enters or attacks" is two trigger events, so two abilities of one paragraph (603.2).
			model.Whenever(model.Enters(model.A(yourCommander)), back).Paragraph(2).FunctioningIn(model.ZoneGraveyard),
			model.Whenever(model.Attacks(model.A(yourCommander)), back).Paragraph(2).FunctioningIn(model.ZoneGraveyard),
		},
	}))
}
