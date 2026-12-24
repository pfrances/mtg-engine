package cards

import "mtg-engine/model"

func harmlessOffering() *model.OracleCard {
	return model.Sorcery(face("Harmless Offering", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.OnTwo(model.TargetOpponent(), model.TargetPermanent(youControl(model.ObjectFilter{})),
				func(ctx model.Ctx, opponents []model.PlayerID, offered []model.ObjectID) {
					for _, p := range opponents { // none if the opponent is an illegal target (608.2b)
						ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(offered), Mods: []model.Mod{model.PlayerGainsControl{Player: p}}})
					}
				})},
		},
	}))
}
