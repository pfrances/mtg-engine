package cards

import "mtg-engine/model"

func photonMightyMarvel() *model.OracleCard {
	return model.Permanent(face("Photon, Mighty Marvel", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.WheneverThat(model.DealCombatDamage(model.This(), model.APlayer()), model.DoThat(func(ctx model.Ctx, dealt model.List[model.CombatDamage]) {
				color := ctx.ChooseColor(ctx.You(), model.Purpose{Action: model.ActionChooseColor}) // 608.2d: chosen as the ability resolves
				var mana model.Mana
				mana[color] = combatDamageDealt(dealt)
				ctx.AddMana(ctx.You(), mana, model.ManaTerms{UntilEndOfTurn: true})
			})).Paragraph(2),
		},
	}))
}
