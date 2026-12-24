package cards

import "mtg-engine/model"

func relentlessDrednok() *model.OracleCard {
	return creatureCard(face("Relentless Drednok", model.CopiableValues{
		Keywords: keywords(model.KeywordLifelink),
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(2, model.ColorBlack), ExileFromGraveyard: true}, Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(1, ctx.You())
				ctx.LoseLife(1, ctx.You())
			})},
		},
	}))
}
