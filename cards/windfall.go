package cards

import "mtg-engine/model"

func windfall() *model.OracleCard {
	return model.Sorcery(face("Windfall", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			discarded := map[model.PlayerID]int{}
			most := 0
			for _, card := range ctx.Discard(model.Discarding{Hand: true}, ctx.Players()...) {
				owner := ctx.Object(card.Became).Owner
				discarded[owner]++
				most = max(most, discarded[owner])
			}
			ctx.Draw(most, ctx.Players()...)
		})}},
	}))
}
