package cards

import "mtg-engine/model"

func cutADeal() *model.OracleCard {
	return model.Sorcery(face("Cut a Deal", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			// A card drawn is its owner's library's: the owners are the opponents who drew.
			drew := map[model.PlayerID]bool{}
			for _, card := range ctx.Draw(1, ctx.Opponents()...) {
				drew[ctx.Object(card.Object).Owner] = true
			}
			ctx.Draw(len(drew), ctx.You())
		})}},
	}))
}
